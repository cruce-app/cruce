package apns

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joanrojas/cruce/backend/internal/notify"
)

const device = "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899"

func newKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return private, encodeKey(t, private)
}

func encodeKey(t *testing.T, private any) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

type request struct {
	proto, path string
	header      http.Header
	body        []byte
}

// fakeApple responde como APNs, por HTTP/2 y TLS.
type fakeApple struct {
	*httptest.Server
	mu       sync.Mutex
	requests []request
	status   int
	reason   string
}

func newFakeApple(t *testing.T, status int, reason string) *fakeApple {
	t.Helper()
	f := &fakeApple{status: status, reason: reason}
	f.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests = append(f.requests, request{r.Proto, r.URL.Path, r.Header.Clone(), body})
		w.WriteHeader(f.status)
		if f.reason != "" {
			_ = json.NewEncoder(w).Encode(map[string]string{"reason": f.reason})
		}
	}))
	f.EnableHTTP2 = true
	f.StartTLS()
	t.Cleanup(f.Close)
	return f
}

func newClient(t *testing.T, key Key, apples ...*fakeApple) *Client {
	t.Helper()
	var environments []Environment
	for _, a := range apples {
		environments = append(environments, Environment{Name: "falso", URL: a.URL, Key: key})
	}
	c := New("TEAM123456", environments...)
	c.http = apples[0].Client()
	if len(apples) > 1 {
		pool := x509.NewCertPool()
		for _, a := range apples {
			pool.AddCert(a.Certificate())
		}
		transport := apples[0].Client().Transport.(*http.Transport).Clone()
		transport.TLSClientConfig.RootCAs = pool
		c.http = &http.Client{Transport: transport}
	}
	return c
}

var message = notify.Message{Body: "Jesús anotó Mercado Éxito · $100.000", LedgerID: "l1", MovementID: "m1"}
var phone = notify.Device{Token: device, Topic: "com.joanrojas.cruce"}

func testKey(t *testing.T) (Key, *ecdsa.PrivateKey) {
	t.Helper()
	private, encoded := newKey(t)
	key, err := ParseKey("KEY1234567", encoded)
	if err != nil {
		t.Fatal(err)
	}
	return key, private
}

func TestSend(t *testing.T) {
	apple := newFakeApple(t, http.StatusOK, "")
	key, private := testKey(t)
	c := newClient(t, key, apple)
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	if err := c.Send(context.Background(), phone, message); err != nil {
		t.Fatal(err)
	}

	r := apple.requests[0]
	if r.proto != "HTTP/2.0" {
		t.Errorf("APNs exige HTTP/2, llegó %s", r.proto)
	}
	if r.path != "/3/device/"+device {
		t.Errorf("ruta inesperada: %s", r.path)
	}
	for header, want := range map[string]string{
		"apns-topic": "com.joanrojas.cruce", "apns-push-type": "alert", "apns-priority": "10",
		"apns-collapse-id": "m1", "apns-expiration": "1798200000",
	} {
		if got := r.header.Get(header); got != want {
			t.Errorf("%s: esperaba %q, llegó %q", header, want, got)
		}
	}
	var payload struct {
		Aps struct {
			Alert    struct{ Body string }
			Sound    string
			ThreadID string `json:"thread-id"`
		}
		LedgerID string `json:"ledger_id"`
	}
	if err := json.Unmarshal(r.body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Aps.Alert.Body != message.Body || payload.Aps.Sound != "default" || payload.Aps.ThreadID != "l1" || payload.LedgerID != "l1" {
		t.Errorf("aviso inesperado: %s", r.body)
	}
	verifyToken(t, r.header.Get("Authorization"), &private.PublicKey, now)
}

func verifyToken(t *testing.T, authorization string, public *ecdsa.PublicKey, now time.Time) {
	t.Helper()
	token, ok := strings.CutPrefix(authorization, "bearer ")
	parts := strings.Split(token, ".")
	if !ok || len(parts) != 3 {
		t.Fatalf("token mal formado")
	}
	var header struct{ Alg, Kid string }
	var claims struct {
		Iss string
		Iat int64
	}
	for i, out := range []any{&header, &claims} {
		raw, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatal(err)
		}
	}
	if header.Alg != "ES256" || header.Kid != "KEY1234567" || claims.Iss != "TEAM123456" || claims.Iat != now.Unix() {
		t.Errorf("token inesperado: %+v %+v", header, claims)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		t.Fatalf("la firma tiene que ser r||s de 64 bytes, llegaron %d (%v)", len(signature), err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(public, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Error("la firma no corresponde a la llave")
	}
}

// Apple rechaza un token renovado antes de 20 minutos y uno de más de 60.
func TestTokenIsReusedFor40Minutes(t *testing.T) {
	apple := newFakeApple(t, http.StatusOK, "")
	key, _ := testKey(t)
	c := newClient(t, key, apple)
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	for _, step := range []time.Duration{0, 39 * time.Minute, 2 * time.Minute} {
		now = now.Add(step)
		if err := c.Send(context.Background(), phone, message); err != nil {
			t.Fatal(err)
		}
	}
	token := func(i int) string { return apple.requests[i].header.Get("Authorization") }
	if token(0) != token(1) {
		t.Error("a los 39 minutos debía usar el mismo token")
	}
	if token(1) == token(2) {
		t.Error("a los 41 minutos debía renovar el token")
	}
}

func TestResponses(t *testing.T) {
	key, _ := testKey(t)
	cases := []struct {
		name    string
		status  int
		reason  string
		gone    bool
		message string
	}{
		{"ya no recibe", http.StatusGone, "Unregistered", true, ""},
		{"no existe en ningún entorno", http.StatusBadRequest, "BadDeviceToken", true, ""},
		{"otra app", http.StatusBadRequest, "DeviceTokenNotForTopic", false, "400 DeviceTokenNotForTopic"},
		{"llave de otro entorno", http.StatusForbidden, "BadEnvironmentKeyIdInToken", false, "403 BadEnvironmentKeyIdInToken"},
		{"Apple caído", http.StatusServiceUnavailable, "ServiceUnavailable", false, "503 ServiceUnavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := newClient(t, key, newFakeApple(t, c.status, c.reason)).Send(context.Background(), phone, message)
			if err == nil || errors.Is(err, notify.ErrDeviceGone) != c.gone || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("error inesperado: %v", err)
			}
		})
	}
}

func TestTriesTheOtherEnvironment(t *testing.T) {
	key, _ := testKey(t)
	first := newFakeApple(t, http.StatusBadRequest, "BadDeviceToken")
	second := newFakeApple(t, http.StatusOK, "")
	if err := newClient(t, key, first, second).Send(context.Background(), phone, message); err != nil {
		t.Fatal(err)
	}
	if len(first.requests) != 1 || len(second.requests) != 1 {
		t.Fatalf("peticiones: %d y %d", len(first.requests), len(second.requests))
	}
	third := newFakeApple(t, http.StatusBadRequest, "BadDeviceToken")
	if err := newClient(t, key, first, third).Send(context.Background(), phone, message); !errors.Is(err, notify.ErrDeviceGone) {
		t.Fatalf("sin ningún entorno que lo conozca debía olvidarse: %v", err)
	}
	// Si un entorno no contestó bien, no se sabe si el teléfono sirve: no se borra.
	down := newFakeApple(t, http.StatusServiceUnavailable, "ServiceUnavailable")
	if err := newClient(t, key, first, down).Send(context.Background(), phone, message); err == nil || errors.Is(err, notify.ErrDeviceGone) {
		t.Fatalf("con un entorno caído no debía olvidarse: %v", err)
	}
}

// Una llave revocada o un entorno caído no puede callar a los teléfonos del otro entorno.
func TestAFailingEnvironmentDoesNotBlockTheOther(t *testing.T) {
	key, _ := testKey(t)
	for _, c := range []struct {
		status int
		reason string
	}{{http.StatusForbidden, "InvalidProviderToken"}, {http.StatusServiceUnavailable, "ServiceUnavailable"}} {
		broken := newFakeApple(t, c.status, c.reason)
		if err := newClient(t, key, broken, newFakeApple(t, http.StatusOK, "")).Send(context.Background(), phone, message); err != nil {
			t.Fatalf("%s: debía enviarse por el otro entorno: %v", c.reason, err)
		}
		unknown := newFakeApple(t, http.StatusBadRequest, "BadDeviceToken")
		err := newClient(t, key, broken, unknown).Send(context.Background(), phone, message)
		if err == nil || errors.Is(err, notify.ErrDeviceGone) || !strings.Contains(err.Error(), c.reason) {
			t.Fatalf("%s: debía informarse sin olvidar el teléfono: %v", c.reason, err)
		}
	}
}

// La URL lleva el identificador del teléfono: un error de red no puede mostrarla.
func TestNetworkErrorsHideTheDevice(t *testing.T) {
	key, _ := testKey(t)
	apple := newFakeApple(t, http.StatusOK, "")
	c := newClient(t, key, apple)
	apple.Close()
	err := c.Send(context.Background(), phone, message)
	if err == nil {
		t.Fatal("esperaba un error")
	}
	if strings.Contains(err.Error(), device) || strings.Contains(err.Error(), "Mercado") {
		t.Fatalf("el error muestra el teléfono o el texto: %v", err)
	}
}

func TestParseKey(t *testing.T) {
	_, good := newKey(t)
	if _, err := ParseKey("KEY1234567", " "+good+"\n"); err != nil {
		t.Errorf("espacios alrededor: %v", err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ id, key string }{
		"sin base64":     {"KEY1234567", "-----BEGIN PRIVATE KEY-----"},
		"sin PEM":        {"KEY1234567", base64.StdEncoding.EncodeToString([]byte("hola"))},
		"RSA":            {"KEY1234567", encodeKey(t, other)},
		"otra curva":     {"KEY1234567", encodeKey(t, p384)},
		"identificador":  {"corto", good},
		"sin contenido":  {"KEY1234567", ""},
		"minúsculas":     {"key1234567", good},
		"id con espacio": {"KEY 123456", good},
	} {
		if _, err := ParseKey(c.id, c.key); err == nil {
			t.Errorf("%s: esperaba un error", name)
		} else if c.key != "" && strings.Contains(err.Error(), c.key) {
			t.Errorf("%s: el error muestra la llave", name)
		}
	}
}

package supabase

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const jwtKey = "eyJhbGciOiJIUzI1NiJ9.eyJyb2xlIjoic2VydmljZV9yb2xlIn0.firma"

func TestPushTargets(t *testing.T) {
	for name, c := range map[string]struct{ key, authorization string }{
		"llave JWT":     {jwtKey, "Bearer " + jwtKey},
		"llave secreta": {"sb_secret_abc", ""},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/rest/v1/rpc/push_targets" {
					t.Errorf("petición inesperada: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("apikey") != c.key || r.Header.Get("Authorization") != c.authorization {
					t.Errorf("encabezados inesperados: %q %q", r.Header.Get("apikey"), r.Header.Get("Authorization"))
				}
				var body map[string]string
				_ = json.NewDecoder(r.Body).Decode(&body)
				if body["p_ledger"] != "l1" || body["p_actor"] != "u1" {
					t.Errorf("cuerpo inesperado: %v", body)
				}
				_, _ = io.WriteString(w, `{"actor_name":"Jesús","net":-20000,"devices":[{"token":"aa","topic":"com.joanrojas.cruce"}]}`)
			}))
			defer server.Close()
			got, err := New(server.URL, c.key).PushTargets(context.Background(), "l1", "u1")
			if err != nil {
				t.Fatal(err)
			}
			if got.ActorName != "Jesús" || got.Net != -20000 || len(got.Devices) != 1 ||
				got.Devices[0].Token != "aa" || got.Devices[0].Topic != "com.joanrojas.cruce" {
				t.Fatalf("respuesta inesperada: %+v", got)
			}
		})
	}
}

func TestPushTargetsNull(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "null") }))
	defer server.Close()
	got, err := New(server.URL, jwtKey).PushTargets(context.Background(), "l1", "u1")
	if err != nil || got != nil {
		t.Fatalf("esperaba nil sin error, llegó %+v, %v", got, err)
	}
}

func TestForgetDevice(t *testing.T) {
	var token string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/rpc/forget_device" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		token = body["p_token"]
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	if err := New(server.URL+"/", jwtKey).ForgetDevice(context.Background(), "aa"); err != nil || token != "aa" {
		t.Fatalf("token %q, error %v", token, err)
	}
}

// Un error dice el estado y el código, nunca el cuerpo (puede traer datos) ni la llave.
func TestErrorsHideDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"code":"42501","message":"permiso negado para Jesús"}`)
	}))
	_, err := New(server.URL, jwtKey).PushTargets(context.Background(), "l1", "u1")
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "42501") {
		t.Fatalf("error inesperado: %v", err)
	}
	server.Close()
	_, down := New(server.URL, jwtKey).PushTargets(context.Background(), "l1", "u1")
	if down == nil {
		t.Fatal("esperaba un error con el servidor apagado")
	}
	for _, e := range []error{err, down} {
		if strings.Contains(e.Error(), "Jesús") || strings.Contains(e.Error(), jwtKey) {
			t.Errorf("el error muestra datos: %v", e)
		}
	}
}

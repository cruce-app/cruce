// Package apns envía avisos por el servicio de notificaciones de Apple (APNs), solo con la librería estándar.
//
// La autenticación es un JWT firmado con ES256; el envío, un POST por HTTP/2. Referencia:
// https://developer.apple.com/documentation/usernotifications/sending-notification-requests-to-apns
package apns

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/joanrojas/cruce/backend/internal/notify"
)

const (
	SandboxURL    = "https://api.sandbox.push.apple.com"
	ProductionURL = "https://api.push.apple.com"

	// Apple pide renovar el token entre cada 20 y cada 60 minutos.
	tokenLifetime = 40 * time.Minute
	// Hasta cuándo guarda Apple un aviso para un teléfono apagado o sin red.
	messageLifetime = 24 * time.Hour
	maxResponse     = 4 << 10
)

// Environment es un entorno de Apple con su llave. Una app instalada desde Xcode usa sandbox; una de TestFlight o de la
// App Store, producción.
type Environment struct {
	Name string
	URL  string
	Key  Key
}

// Client envía a los entornos configurados, en orden: un teléfono solo existe en uno de ellos.
type Client struct {
	teamID       string
	environments []Environment
	http         *http.Client
	now          func() time.Time

	mu     sync.Mutex
	tokens map[string]providerToken // por identificador de llave
}

type providerToken struct {
	value    string
	issuedAt time.Time
}

func New(teamID string, environments ...Environment) *Client {
	return &Client{
		teamID:       teamID,
		environments: environments,
		// Con poco tráfico, una conexión que quedó abierta puede morir sin avisar: se cierra tras un minuto sin uso.
		http: &http.Client{Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: 5 * time.Second,
			IdleConnTimeout:     time.Minute,
		}},
		now:    time.Now,
		tokens: map[string]providerToken{},
	}
}

var errBadDeviceToken = errors.New("400 BadDeviceToken")

// Send envía el aviso. Devuelve notify.ErrDeviceGone si Apple ya no reconoce el teléfono en ningún entorno.
func (c *Client) Send(ctx context.Context, device notify.Device, message notify.Message) error {
	payload, err := json.Marshal(map[string]any{
		"aps": map[string]any{
			"alert":     map[string]string{"body": message.Body},
			"sound":     "default",
			"thread-id": message.LedgerID,
		},
		"ledger_id": message.LedgerID,
	})
	if err != nil {
		return err
	}
	// Un teléfono es de un solo entorno, y no se sabe de cuál. Si uno falla por otra cosa, como una llave revocada, se
	// prueba el siguiente; el fallo se informa solo si nadie recibió el aviso.
	var failure error
	for _, environment := range c.environments {
		err := c.post(ctx, environment, device, message.MovementID, payload)
		switch {
		case err == nil, errors.Is(err, notify.ErrDeviceGone):
			return err
		case !errors.Is(err, errBadDeviceToken) && failure == nil:
			failure = err
		}
	}
	if failure != nil {
		return failure
	}
	return fmt.Errorf("%w: %w", notify.ErrDeviceGone, errBadDeviceToken)
}

func (c *Client) post(
	ctx context.Context, environment Environment, device notify.Device, collapseID string, payload []byte,
) error {
	token, err := c.providerToken(environment.Key)
	if err != nil {
		return err
	}
	target := environment.URL + "/3/device/" + url.PathEscape(device.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return errors.New("no se pudo armar la petición a Apple")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("apns-topic", device.Topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	// Eliminar un movimiento reemplaza su aviso anterior, si todavía está en pantalla.
	req.Header.Set("apns-collapse-id", collapseID)
	req.Header.Set("apns-expiration", strconv.FormatInt(c.now().Add(messageLifetime).Unix(), 10))

	res, err := c.http.Do(req)
	if err != nil {
		// url.Error muestra la URL, que lleva el identificador del teléfono.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("apns (%s): %w", environment.Name, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusOK {
		return nil
	}

	var problem struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, maxResponse)).Decode(&problem)
	switch {
	case res.StatusCode == http.StatusGone:
		return fmt.Errorf("%w: 410 %s", notify.ErrDeviceGone, problem.Reason)
	case problem.Reason == "BadDeviceToken":
		return errBadDeviceToken
	default:
		return fmt.Errorf("apns (%s): %d %s", environment.Name, res.StatusCode, problem.Reason)
	}
}

// providerToken es el JWT con el que Cruce se identifica ante Apple. Se reutiliza mientras sirva.
func (c *Client) providerToken(key Key) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if saved, ok := c.tokens[key.ID]; ok && now.Sub(saved.issuedAt) < tokenLifetime {
		return saved.value, nil
	}
	value, err := sign(key, c.teamID, now)
	if err != nil {
		return "", err
	}
	c.tokens[key.ID] = providerToken{value: value, issuedAt: now}
	return value, nil
}

func sign(key Key, teamID string, now time.Time) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "ES256", "kid": key.ID})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"iss": teamID, "iat": now.Unix()})
	if err != nil {
		return "", err
	}
	encode := base64.RawURLEncoding.EncodeToString
	unsigned := encode(header) + "." + encode(claims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, key.private, digest[:])
	if err != nil {
		return "", errors.New("no se pudo firmar el token de Apple")
	}
	// ES256 pide r y s seguidos, de 32 bytes cada uno, no la firma en ASN.1.
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return unsigned + "." + encode(signature), nil
}

// Package supabase llama las dos funciones de la base que usa el backend para avisar. Es lo único que hace con la
// llave del servidor (service_role): no lee ni escribe tablas.
package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/joanrojas/cruce/backend/internal/notify"
)

const maxResponse = 1 << 20 // 1 MB

type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

// New recibe la URL del proyecto y la llave del servidor: la secreta nueva (sb_secret_…) o la service_role anterior (un
// JWT). La nueva no es un JWT y solo va en apikey.
func New(baseURL, serverKey string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), key: serverKey, http: &http.Client{}}
}

// PushTargets busca a quién avisarle de un cambio que hizo actorID. Devuelve nil si esa persona no es del cruce.
func (c *Client) PushTargets(ctx context.Context, ledgerID, actorID string) (*notify.Targets, error) {
	var targets *notify.Targets
	err := c.call(ctx, "push_targets", map[string]string{"p_ledger": ledgerID, "p_actor": actorID}, &targets)
	return targets, err
}

// ForgetDevice borra un teléfono que ya no recibe avisos.
func (c *Client) ForgetDevice(ctx context.Context, token string) error {
	return c.call(ctx, "forget_device", map[string]string{"p_token": token}, nil)
}

func (c *Client) call(ctx context.Context, function string, args map[string]string, out any) error {
	body, err := json.Marshal(args)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/rest/v1/rpc/"+function, bytes.NewReader(body))
	if err != nil {
		return errors.New("SUPABASE_URL no es válida")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.key)
	if !strings.HasPrefix(c.key, "sb_") {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}

	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("%s: %w", function, err)
	}
	defer func() { _ = res.Body.Close() }()
	reader := io.LimitReader(res.Body, maxResponse)
	if res.StatusCode >= http.StatusMultipleChoices {
		// Solo el código: el mensaje de la base puede traer datos.
		var problem struct {
			Code string `json:"code"`
		}
		_ = json.NewDecoder(reader).Decode(&problem)
		return fmt.Errorf("%s: la base respondió %d %s", function, res.StatusCode, problem.Code)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(reader).Decode(out); err != nil {
		return fmt.Errorf("%s: respuesta inesperada de la base", function)
	}
	return nil
}

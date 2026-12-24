// Package config lee la configuración del servicio desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joanrojas/cruce/backend/internal/apns"
)

type Config struct {
	// Puerto HTTP. Por defecto 8080.
	Port string
	// URL del proyecto de Supabase (https://xxxx.supabase.co).
	SupabaseURL string
	// Clave anónima (o publicable) del ambiente. Es pública por diseño: la usan las páginas de OAuth en el navegador.
	SupabaseAnonKey string
	// Llave del servidor (service_role o sb_secret_…). Solo vive aquí, nunca en la app ni en una página: con ella se
	// busca a quién avisarle.
	SupabaseServiceRoleKey string
	// Secreto compartido con los Database Webhooks de Supabase.
	WebhookSecret string
	// Las llaves de Apple para las notificaciones push. Es nil si no hay ninguna: los cambios solo quedan en el log.
	APNs *APNs
}

// APNs es la cuenta de Apple y los entornos con llave: sandbox, producción o los dos, en ese orden.
type APNs struct {
	TeamID       string
	Environments []apns.Environment
}

// Load falla si falta algo, con el nombre de la variable y nunca con su valor.
func Load() (Config, error) {
	cfg := Config{
		Port:                   getenv("PORT", "8080"),
		SupabaseURL:            os.Getenv("SUPABASE_URL"),
		SupabaseAnonKey:        os.Getenv("SUPABASE_ANON_KEY"),
		SupabaseServiceRoleKey: strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		WebhookSecret:          os.Getenv("WEBHOOK_SECRET"),
	}
	if cfg.WebhookSecret == "" {
		return cfg, errors.New("falta WEBHOOK_SECRET")
	}
	var err error
	if cfg.APNs, err = loadAPNs(); err != nil || cfg.APNs == nil {
		return cfg, err
	}
	if !validSupabaseURL(cfg.SupabaseURL) {
		return cfg, errors.New("falta SUPABASE_URL o no es https://…: hace falta para las notificaciones push")
	}
	if cfg.SupabaseServiceRoleKey == "" || strings.HasPrefix(cfg.SupabaseServiceRoleKey, "sb_publishable_") {
		return cfg, errors.New("falta SUPABASE_SERVICE_ROLE_KEY o es la llave pública: hace falta la secreta para las notificaciones push")
	}
	return cfg, nil
}

func loadAPNs() (*APNs, error) {
	teamID := strings.TrimSpace(os.Getenv("APNS_TEAM_ID"))
	var environments []apns.Environment
	for _, e := range []struct{ name, prefix, url string }{
		{"sandbox", "APNS_SANDBOX", apns.SandboxURL},
		{"producción", "APNS_PRODUCTION", apns.ProductionURL},
	} {
		id, encoded := strings.TrimSpace(os.Getenv(e.prefix+"_KEY_ID")), os.Getenv(e.prefix+"_KEY")
		switch {
		case id == "" && encoded == "":
			continue
		case id == "":
			return nil, fmt.Errorf("falta %s_KEY_ID", e.prefix)
		case encoded == "":
			return nil, fmt.Errorf("falta %s_KEY", e.prefix)
		}
		key, err := apns.ParseKey(id, encoded)
		if err != nil {
			return nil, fmt.Errorf("%s_KEY_ID o %s_KEY: %w", e.prefix, e.prefix, err)
		}
		environments = append(environments, apns.Environment{Name: e.name, URL: e.url, Key: key})
	}
	switch {
	case teamID == "" && len(environments) == 0:
		return nil, nil
	case !apns.ValidIdentifier(teamID):
		return nil, errors.New("falta APNS_TEAM_ID o no tiene 10 letras mayúsculas o números")
	case len(environments) == 0:
		return nil, errors.New("hay APNS_TEAM_ID, pero falta APNS_SANDBOX_KEY o APNS_PRODUCTION_KEY")
	}
	return &APNs{TeamID: teamID, Environments: environments}, nil
}

// validSupabaseURL exige https para no mandar la llave del servidor sin cifrar; http solo hacia esta misma máquina.
func validSupabaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	local := u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"
	return u.Scheme == "https" || (u.Scheme == "http" && local)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

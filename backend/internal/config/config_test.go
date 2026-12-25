package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/joanrojas/cruce/backend/internal/apns"
)

func p8(t *testing.T) string {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

// setenv deja solo estas variables: las de la terminal de quien corre las pruebas no cuentan.
func setenv(t *testing.T, vars map[string]string) {
	t.Helper()
	for _, name := range []string{
		"PORT", "SUPABASE_URL", "SUPABASE_ANON_KEY", "SUPABASE_SERVICE_ROLE_KEY", "WEBHOOK_SECRET", "APNS_TEAM_ID",
		"APNS_SANDBOX_KEY_ID", "APNS_SANDBOX_KEY", "APNS_PRODUCTION_KEY_ID", "APNS_PRODUCTION_KEY",
	} {
		t.Setenv(name, vars[name])
	}
}

func complete(t *testing.T) map[string]string {
	return map[string]string{
		"WEBHOOK_SECRET": "secreto", "SUPABASE_URL": "https://abc.supabase.co", "SUPABASE_SERVICE_ROLE_KEY": "sb_secret_valor",
		"APNS_TEAM_ID": "TEAM123456", "APNS_SANDBOX_KEY_ID": "SAND123456", "APNS_SANDBOX_KEY": p8(t),
	}
}

func TestWithoutApple(t *testing.T) {
	setenv(t, map[string]string{"WEBHOOK_SECRET": "secreto", "SUPABASE_SERVICE_ROLE_KEY": "sb_secret_valor"})
	cfg, err := Load()
	if err != nil || cfg.APNs != nil || cfg.Port != "8080" {
		t.Fatalf("sin la llave de Apple debía arrancar sin push: %+v, %v", cfg, err)
	}
}

func TestEnvironments(t *testing.T) {
	vars := complete(t)
	setenv(t, vars)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APNs == nil || cfg.APNs.TeamID != "TEAM123456" || len(cfg.APNs.Environments) != 1 ||
		cfg.APNs.Environments[0].URL != apns.SandboxURL || cfg.APNs.Environments[0].Key.ID != "SAND123456" {
		t.Fatalf("configuración inesperada: %+v", cfg.APNs)
	}

	vars["APNS_PRODUCTION_KEY_ID"], vars["APNS_PRODUCTION_KEY"] = "PROD123456", p8(t)
	setenv(t, vars)
	if cfg, err = Load(); err != nil || len(cfg.APNs.Environments) != 2 || cfg.APNs.Environments[1].URL != apns.ProductionURL {
		t.Fatalf("con las dos llaves debía haber dos entornos: %+v, %v", cfg.APNs, err)
	}

	delete(vars, "APNS_SANDBOX_KEY_ID")
	delete(vars, "APNS_SANDBOX_KEY")
	setenv(t, vars)
	if cfg, err = Load(); err != nil || len(cfg.APNs.Environments) != 1 || cfg.APNs.Environments[0].URL != apns.ProductionURL {
		t.Fatalf("solo producción: %+v, %v", cfg.APNs, err)
	}
}

// "Con una configuración de Apple incompleta o inválida MUST detenerse al arrancar y decir qué dato falla, sin mostrar su valor."
func TestInvalidConfiguration(t *testing.T) {
	cases := []struct{ name, variable, value, want string }{
		{"sin secreto del webhook", "WEBHOOK_SECRET", "", "WEBHOOK_SECRET"},
		{"sin equipo", "APNS_TEAM_ID", "", "APNS_TEAM_ID"},
		{"equipo inválido", "APNS_TEAM_ID", "equipo-malo", "APNS_TEAM_ID"},
		{"sin la llave", "APNS_SANDBOX_KEY", "", "APNS_SANDBOX_KEY"},
		{"sin el identificador", "APNS_SANDBOX_KEY_ID", "", "APNS_SANDBOX_KEY_ID"},
		{"llave inválida", "APNS_SANDBOX_KEY", "valor-malo", "APNS_SANDBOX_KEY"},
		{"producción a medias", "APNS_PRODUCTION_KEY_ID", "PROD123456", "APNS_PRODUCTION_KEY"},
		{"sin la base", "SUPABASE_URL", "", "SUPABASE_URL"},
		{"base sin https", "SUPABASE_URL", "http://abc.supabase.co", "SUPABASE_URL"},
		{"sin la llave del servidor", "SUPABASE_SERVICE_ROLE_KEY", "", "SUPABASE_SERVICE_ROLE_KEY"},
		{"la llave pública", "SUPABASE_SERVICE_ROLE_KEY", "sb_publishable_valor", "SUPABASE_SERVICE_ROLE_KEY"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vars := complete(t)
			vars[c.variable] = c.value
			setenv(t, vars)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("esperaba un error sobre %s, llegó %v", c.want, err)
			}
			for name, value := range vars {
				if value != "" && strings.Contains(err.Error(), value) {
					t.Fatalf("el error muestra el valor de %s: %v", name, err)
				}
			}
		})
	}
}

func TestOnlyTeamID(t *testing.T) {
	vars := complete(t)
	vars["APNS_SANDBOX_KEY_ID"], vars["APNS_SANDBOX_KEY"] = "", ""
	setenv(t, vars)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "APNS_SANDBOX_KEY") {
		t.Fatalf("un equipo sin ninguna llave está incompleto: %v", err)
	}
}

func TestLocalSupabase(t *testing.T) {
	vars := complete(t)
	vars["SUPABASE_URL"] = "http://127.0.0.1:54321"
	setenv(t, vars)
	if _, err := Load(); err != nil {
		t.Fatalf("Supabase local va por http: %v", err)
	}
}

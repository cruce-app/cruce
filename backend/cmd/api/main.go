// Servicio de Cruce: webhooks de Supabase, notificaciones y tareas programadas.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joanrojas/cruce/backend/internal/apns"
	"github.com/joanrojas/cruce/backend/internal/config"
	"github.com/joanrojas/cruce/backend/internal/httpapi"
	"github.com/joanrojas/cruce/backend/internal/notify"
	"github.com/joanrojas/cruce/backend/internal/supabase"
)

// Lo que se esperan los avisos en curso al apagar. Fly corta el proceso a los 20 segundos (kill_timeout en fly.toml).
const drainTimeout = 12 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuración incompleta", "err", err)
		os.Exit(1)
	}

	var notifier notify.Notifier = notify.LogNotifier{Logger: logger}
	waitForPushes := func(context.Context) error { return nil }
	if cfg.APNs == nil {
		logger.Warn("sin la llave de Apple: los cambios solo quedan en el log, sin notificaciones push")
	} else {
		push := notify.NewPushNotifier(
			supabase.New(cfg.SupabaseURL, cfg.SupabaseServiceRoleKey),
			apns.New(cfg.APNs.TeamID, cfg.APNs.Environments...),
			logger,
		)
		notifier, waitForPushes = push, push.Wait
		for _, environment := range cfg.APNs.Environments {
			logger.Info("notificaciones push activas", "entorno", environment.Name)
		}
	}

	// Las páginas de OAuth (conectar Claude) solo reciben la URL y la clave anónima: nunca la service_role.
	server := httpapi.NewServer(cfg.WebhookSecret, notifier, logger).
		WithConsent(httpapi.ConsentConfig{SupabaseURL: cfg.SupabaseURL, AnonKey: cfg.SupabaseAnonKey})
	if cfg.SupabaseURL == "" || cfg.SupabaseAnonKey == "" {
		logger.Warn("sin SUPABASE_URL o SUPABASE_ANON_KEY: las páginas de OAuth responden 503")
	}
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("escuchando", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("el servidor se detuvo", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	drainCtx, cancelDrain := context.WithTimeout(context.Background(), drainTimeout)
	defer cancelDrain()
	if err := waitForPushes(drainCtx); err != nil {
		logger.Warn("se apagó con avisos sin enviar", "err", err)
	}
	logger.Info("apagado")
}

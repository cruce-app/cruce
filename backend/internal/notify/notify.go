// Package notify envía avisos a los celulares (notificaciones push).
package notify

import (
	"context"
	"log/slog"
)

// MovementEvent es lo mínimo que hace falta para avisarle a la otra persona.
type MovementEvent struct {
	Type       string // INSERT, UPDATE o DELETE
	LedgerID   string
	MovementID string
	PayerID    string
	CreatedBy  string
	UpdatedBy  string // quien hizo este cambio; vacío si se hizo sin sesión (desde el panel)
	Concept    string
	Amount     int64
	Kind       string // expense o settlement
	// Deleted: el movimiento está eliminado (borrado suave). JustDeleted: este cambio lo eliminó.
	Deleted     bool
	JustDeleted bool
}

// Notifier avisa a la otra persona de la cuenta cuando algo cambia.
type Notifier interface {
	MovementChanged(ctx context.Context, event MovementEvent) error
}

// LogNotifier solo escribe en el log. Es lo que usa un backend sin la llave de Apple (por ejemplo, en local); con ella,
// PushNotifier además envía el aviso.
type LogNotifier struct {
	Logger *slog.Logger
}

func (n LogNotifier) MovementChanged(_ context.Context, e MovementEvent) error {
	n.Logger.Info("movimiento cambió",
		"type", e.Type,
		"ledger", e.LedgerID,
		"movement", e.MovementID,
		"kind", e.Kind,
		"amount", e.Amount,
		"created_by", e.CreatedBy,
		"updated_by", e.UpdatedBy,
	)
	return nil
}

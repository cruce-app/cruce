package notify

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

const (
	// Lo que puede tardar avisar un cambio, con la consulta a la base y todos los teléfonos.
	sendTimeout = 15 * time.Second
	// Cambios que se avisan a la vez; los demás esperan su turno dentro de su límite de tiempo.
	maxConcurrent = 16
)

// ErrDeviceGone lo devuelve un Sender cuando Apple ya no reconoce el teléfono: hay que olvidarlo.
var ErrDeviceGone = errors.New("el teléfono ya no recibe avisos")

// Device es un teléfono registrado. Token es un dato privado: nunca va al log.
type Device struct {
	Token string `json:"token"`
	Topic string `json:"topic"`
}

// Targets es a quién avisarle: los teléfonos de la otra persona y los datos de quien hizo el cambio.
type Targets struct {
	ActorName string   `json:"actor_name"`
	Net       int64    `json:"net"`
	Devices   []Device `json:"devices"`
}

// Message es un aviso listo para enviar.
type Message struct {
	Body       string
	LedgerID   string
	MovementID string
}

// Directory busca y olvida teléfonos. PushTargets devuelve nil si no hay a quién avisarle.
type Directory interface {
	PushTargets(ctx context.Context, ledgerID, actorID string) (*Targets, error)
	ForgetDevice(ctx context.Context, token string) error
}

// Sender envía un aviso a un teléfono.
type Sender interface {
	Send(ctx context.Context, device Device, message Message) error
}

// PushNotifier deja cada cambio en el log, como LogNotifier, y le avisa a la otra persona sin hacer esperar a quien llama.
type PushNotifier struct {
	log       LogNotifier
	directory Directory
	sender    Sender
	slots     chan struct{}
	running   sync.WaitGroup
}

func NewPushNotifier(directory Directory, sender Sender, logger *slog.Logger) *PushNotifier {
	return &PushNotifier{
		log:       LogNotifier{Logger: logger},
		directory: directory,
		sender:    sender,
		slots:     make(chan struct{}, maxConcurrent),
	}
}

func (n *PushNotifier) MovementChanged(ctx context.Context, e MovementEvent) error {
	if err := n.log.MovementChanged(ctx, e); err != nil {
		return err
	}
	if !shouldNotify(e) {
		return nil
	}
	// El envío no depende de la petición del webhook, que termina enseguida.
	background := context.WithoutCancel(ctx)
	n.running.Go(func() {
		ctx, cancel := context.WithTimeout(background, sendTimeout)
		defer cancel()
		n.deliver(ctx, e)
	})
	return nil
}

// Wait espera los envíos en curso, hasta que venza ctx. Se llama al apagar, cuando ya no entran cambios.
func (n *PushNotifier) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		n.running.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (n *PushNotifier) deliver(ctx context.Context, e MovementEvent) {
	logger := n.log.Logger.With("movement", e.MovementID)
	select {
	case n.slots <- struct{}{}:
		defer func() { <-n.slots }()
	case <-ctx.Done():
		logger.Error("no se pudo avisar", "err", "demasiados avisos a la vez")
		return
	}

	targets, err := n.directory.PushTargets(ctx, e.LedgerID, e.UpdatedBy)
	if err != nil {
		logger.Error("no se pudo buscar a quién avisarle", "err", err)
		return
	}
	if targets == nil || len(targets.Devices) == 0 {
		return
	}

	message := Message{Body: body(e, targets.ActorName, targets.Net), LedgerID: e.LedgerID, MovementID: e.MovementID}
	results := make(chan error, len(targets.Devices))
	for _, device := range targets.Devices {
		go func() { results <- n.send(ctx, logger, device, message) }()
	}
	sent := 0
	for range targets.Devices {
		if <-results == nil {
			sent++
		}
	}
	logger.Info("aviso enviado", "enviados", sent, "teléfonos", len(targets.Devices))
}

func (n *PushNotifier) send(ctx context.Context, logger *slog.Logger, device Device, message Message) error {
	err := n.sender.Send(ctx, device, message)
	switch {
	case err == nil:
	case errors.Is(err, ErrDeviceGone):
		logger.Info("teléfono olvidado", "motivo", err)
		if forgetErr := n.directory.ForgetDevice(ctx, device.Token); forgetErr != nil {
			logger.Error("no se pudo olvidar un teléfono", "err", forgetErr)
		}
	default:
		logger.Error("no se pudo avisar", "err", err)
	}
	return err
}

package notify

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeDirectory struct {
	mu      sync.Mutex
	targets *Targets
	err     error
	asked   []string
	forgot  []string
}

func (d *fakeDirectory) PushTargets(_ context.Context, ledger, actor string) (*Targets, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.asked = append(d.asked, ledger+"/"+actor)
	return d.targets, d.err
}

func (d *fakeDirectory) ForgetDevice(_ context.Context, token string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.forgot = append(d.forgot, token)
	return nil
}

type fakeSender struct {
	mu     sync.Mutex
	sent   map[string]Message
	errors map[string]error
	block  chan struct{}
}

func (s *fakeSender) Send(ctx context.Context, device Device, message Message) error {
	if s.block != nil {
		select {
		case <-s.block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.errors[device.Token]; err != nil {
		return err
	}
	if s.sent == nil {
		s.sent = map[string]Message{}
	}
	s.sent[device.Token] = message
	return nil
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

var expenseEvent = MovementEvent{
	Type: "INSERT", LedgerID: "l1", MovementID: "m1", CreatedBy: "id-jesus", UpdatedBy: "id-jesus",
	Concept: "Mercado Éxito", Amount: 100000, Kind: "expense",
}

func newPush(d *fakeDirectory, s *fakeSender) (*PushNotifier, *syncBuffer) {
	logs := &syncBuffer{}
	return NewPushNotifier(d, s, slog.New(slog.NewJSONHandler(logs, nil))), logs
}

func wait(t *testing.T, n *PushNotifier) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := n.Wait(ctx); err != nil {
		t.Fatalf("los envíos no terminaron: %v", err)
	}
}

func TestPushSendsToEveryDevice(t *testing.T) {
	d := &fakeDirectory{targets: &Targets{ActorName: "Jesús", Net: 50000, Devices: []Device{{"tok-a", "app"}, {"tok-b", "app"}}}}
	s := &fakeSender{}
	n, _ := newPush(d, s)
	if err := n.MovementChanged(context.Background(), expenseEvent); err != nil {
		t.Fatal(err)
	}
	wait(t, n)
	want := Message{Body: "Jesús anotó Mercado Éxito · $100.000", LedgerID: "l1", MovementID: "m1"}
	if len(s.sent) != 2 || s.sent["tok-a"] != want || s.sent["tok-b"] != want {
		t.Fatalf("envíos inesperados: %+v", s.sent)
	}
	if len(d.asked) != 1 || d.asked[0] != "l1/id-jesus" {
		t.Fatalf("preguntó por %v", d.asked)
	}
}

// Quien elimina no siempre es quien anotó: se pregunta por quien hizo el cambio.
func TestPushAsksForWhoeverChangedIt(t *testing.T) {
	d := &fakeDirectory{targets: &Targets{ActorName: "Joan", Devices: []Device{{"tok-a", "app"}}}}
	s := &fakeSender{}
	n, _ := newPush(d, s)
	event := expenseEvent
	event.Type, event.JustDeleted, event.Deleted, event.UpdatedBy = "UPDATE", true, true, "id-joan"
	_ = n.MovementChanged(context.Background(), event)
	wait(t, n)
	if len(d.asked) != 1 || d.asked[0] != "l1/id-joan" {
		t.Fatalf("preguntó por %v", d.asked)
	}
	if s.sent["tok-a"].Body != "Joan eliminó Mercado Éxito" {
		t.Fatalf("texto inesperado: %+v", s.sent)
	}
}

func TestPushIgnoresEdits(t *testing.T) {
	d := &fakeDirectory{}
	n, _ := newPush(d, &fakeSender{})
	event := expenseEvent
	event.Type = "UPDATE"
	_ = n.MovementChanged(context.Background(), event)
	wait(t, n)
	if len(d.asked) != 0 {
		t.Fatal("una edición no debía buscar teléfonos")
	}
}

func TestPushForgetsGoneDevicesAndKeepsSending(t *testing.T) {
	d := &fakeDirectory{targets: &Targets{ActorName: "Jesús", Devices: []Device{{"tok-viejo", "app"}, {"tok-bueno", "app"}, {"tok-falla", "app"}}}}
	s := &fakeSender{errors: map[string]error{"tok-viejo": ErrDeviceGone, "tok-falla": errors.New("503 ServiceUnavailable")}}
	n, _ := newPush(d, s)
	_ = n.MovementChanged(context.Background(), expenseEvent)
	wait(t, n)
	if len(d.forgot) != 1 || d.forgot[0] != "tok-viejo" {
		t.Fatalf("olvidó %v", d.forgot)
	}
	if _, ok := s.sent["tok-bueno"]; !ok {
		t.Fatal("el teléfono que sirve debía recibir el aviso")
	}
}

// "El backend SHALL responder a la base apenas acepta un aviso, sin esperar el envío a los teléfonos."
func TestPushDoesNotWaitForApple(t *testing.T) {
	d := &fakeDirectory{targets: &Targets{ActorName: "Jesús", Devices: []Device{{"tok-a", "app"}}}}
	s := &fakeSender{block: make(chan struct{})}
	n, _ := newPush(d, s)
	ctx, cancel := context.WithCancel(context.Background())
	start := time.Now()
	if err := n.MovementChanged(ctx, expenseEvent); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("esperó el envío: %v", elapsed)
	}
	cancel() // la petición del webhook ya terminó: el envío sigue.

	short, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if err := n.Wait(short); err == nil {
		t.Fatal("Wait debía cortar en su límite con un envío en curso")
	}
	close(s.block)
	wait(t, n)
	if len(s.sent) != 1 {
		t.Fatal("el envío debía terminar aunque la petición ya no exista")
	}
}

// "MUST NOT incluir el concepto de un movimiento, nombres, correos, el texto de un aviso, identificadores de teléfonos."
func TestPushLogsNoPersonalData(t *testing.T) {
	d := &fakeDirectory{targets: &Targets{ActorName: "Jesús", Devices: []Device{{"tok-viejo", "app"}, {"tok-bueno", "app"}, {"tok-falla", "app"}}}}
	s := &fakeSender{errors: map[string]error{"tok-viejo": ErrDeviceGone, "tok-falla": errors.New("503 ServiceUnavailable")}}
	n, logs := newPush(d, s)
	_ = n.MovementChanged(context.Background(), expenseEvent)
	wait(t, n)
	d.err = errors.New("la base respondió 500")
	_ = n.MovementChanged(context.Background(), expenseEvent)
	wait(t, n)

	out := logs.String()
	for _, secret := range []string{"Mercado", "Éxito", "Jesús", "anotó", "tok-"} {
		if strings.Contains(out, secret) {
			t.Errorf("el log no debía contener %q:\n%s", secret, out)
		}
	}
	for _, want := range []string{"movimiento cambió", "503 ServiceUnavailable", "la base respondió 500", `"movement":"m1"`, `"enviados":1`} {
		if !strings.Contains(out, want) {
			t.Errorf("faltaba %q en el log:\n%s", want, out)
		}
	}
}

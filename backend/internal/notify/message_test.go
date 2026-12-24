package notify

import "testing"

func TestBody(t *testing.T) {
	expense := MovementEvent{Type: "INSERT", Kind: "expense", Concept: "Mercado Éxito", Amount: 100000, UpdatedBy: "jesus"}
	payment := MovementEvent{Type: "INSERT", Kind: "settlement", Concept: "Saldar cuentas", Amount: 20000, UpdatedBy: "joan"}
	deleted := MovementEvent{Type: "UPDATE", Kind: "expense", Concept: "Almuerzo", Amount: 36000, UpdatedBy: "jesus", JustDeleted: true}
	deletedPayment := payment
	deletedPayment.Type, deletedPayment.JustDeleted = "UPDATE", true
	multiline := expense
	multiline.Concept = " Mercado\n  Éxito "

	cases := []struct {
		name  string
		event MovementEvent
		actor string
		net   int64
		want  string
	}{
		{"gasto", expense, "Jesús", 50000, "Jesús anotó Mercado Éxito · $100.000"},
		{"pago que deja el saldo en cero", payment, "Joan", 0, "Joan saldó las cuentas"},
		{"pago parcial", payment, "Joan", -30000, "Joan anotó un pago de $20.000"},
		{"gasto eliminado", deleted, "Jesús", 0, "Jesús eliminó Almuerzo"},
		{"pago eliminado", deletedPayment, "Jesús", 0, "Jesús eliminó un pago de $20.000"},
		{"un concepto con saltos de línea va en una sola", multiline, "Jesús", 1, "Jesús anotó Mercado Éxito · $100.000"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := body(c.event, c.actor, c.net); got != c.want {
				t.Fatalf("esperaba %q, llegó %q", c.want, got)
			}
		})
	}
}

func TestShouldNotify(t *testing.T) {
	cases := []struct {
		name  string
		event MovementEvent
		want  bool
	}{
		{"gasto nuevo", MovementEvent{Type: "INSERT", Kind: "expense", UpdatedBy: "u"}, true},
		{"pago nuevo", MovementEvent{Type: "INSERT", Kind: "settlement", UpdatedBy: "u"}, true},
		{"eliminado", MovementEvent{Type: "UPDATE", Kind: "expense", UpdatedBy: "u", JustDeleted: true}, true},
		{"editar o reenviar", MovementEvent{Type: "UPDATE", Kind: "expense", UpdatedBy: "u"}, false},
		{"sin autor", MovementEvent{Type: "INSERT", Kind: "expense"}, false},
		{"borrado físico", MovementEvent{Type: "DELETE", Kind: "expense", UpdatedBy: "u"}, false},
		{"llega ya eliminado", MovementEvent{Type: "INSERT", Kind: "expense", UpdatedBy: "u", Deleted: true}, false},
		{"tipo desconocido", MovementEvent{Type: "INSERT", Kind: "otro", UpdatedBy: "u"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := shouldNotify(c.event); got != c.want {
				t.Fatalf("esperaba %v, llegó %v", c.want, got)
			}
		})
	}
}

func TestFormatPesos(t *testing.T) {
	for value, want := range map[int64]string{
		0: "$0", 500: "$500", 1000: "$1.000", 30000: "$30.000", 1800000: "$1.800.000", 999999999: "$999.999.999",
	} {
		if got := formatPesos(value); got != want {
			t.Errorf("%d: esperaba %q, llegó %q", value, want, got)
		}
	}
}

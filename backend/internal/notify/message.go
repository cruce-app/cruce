package notify

import (
	"fmt"
	"strconv"
	"strings"
)

// shouldNotify dice si un cambio le avisa a la otra persona: gastos y pagos nuevos, y movimientos que se acaban de
// eliminar. Editar no avisa; el reintento de la cola sin conexión llega como un UPDATE sin cambios y tampoco.
func shouldNotify(e MovementEvent) bool {
	if e.UpdatedBy == "" || (e.Kind != "expense" && e.Kind != "settlement") {
		return false
	}
	switch e.Type {
	case "INSERT":
		return !e.Deleted
	case "UPDATE":
		return e.JustDeleted
	default:
		return false
	}
}

// body es el texto del aviso. net es el saldo de quien hizo el cambio después de hacerlo.
func body(e MovementEvent, actor string, net int64) string {
	payment := e.Kind == "settlement"
	switch {
	case e.JustDeleted && payment:
		return fmt.Sprintf("%s eliminó un pago de %s", actor, formatPesos(e.Amount))
	case e.JustDeleted:
		return fmt.Sprintf("%s eliminó %s", actor, oneLine(e.Concept))
	case payment && net == 0:
		return fmt.Sprintf("%s saldó las cuentas", actor)
	case payment:
		return fmt.Sprintf("%s anotó un pago de %s", actor, formatPesos(e.Amount))
	default:
		return fmt.Sprintf("%s anotó %s · %s", actor, oneLine(e.Concept), formatPesos(e.Amount))
	}
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// formatPesos escribe un monto como la app (Money.format en CruceCore): $1.800.000. Los montos siempre son positivos.
func formatPesos(value int64) string {
	digits := strconv.FormatInt(value, 10)
	var b strings.Builder
	b.WriteByte('$')
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(digit)
	}
	return b.String()
}

# Proposal

## Why

Hoy, cuando Jesús anota un gasto, Joan solo se entera si abre Cruce. El backend ya recibe cada cambio de `movements` (CP8), pero solo lo escribe en el log, y el switch "Cuando alguien anote un gasto" de Ajustes no hace nada. Joan pagó la membresía de Apple Developer el 24 dic 2026, que era lo que faltaba para el CP9.

## What Changes

- **Tres avisos, solo a la otra persona del cruce** (textos del roadmap): "Jesús anotó Mercado Éxito · $100.000", "Joan saldó las cuentas" y "Jesús eliminó Almuerzo". Con un pago parcial, "Joan anotó un pago de $20.000"; al eliminar un pago, "Jesús eliminó un pago de $20.000".
- **La base guarda quién hizo el último cambio** de cada movimiento (`movements.updated_by`). Hoy solo sabe quién lo creó, y cualquiera de los dos puede eliminarlo: sin este dato no se sabe a quién avisar ni qué nombre poner.
- **Permiso de iOS:** la app lo pide una vez, al llegar al inicio con un cruce abierto; no al arrancar ni en el onboarding.
- **El switch de Ajustes funciona:** se guarda por cuenta y vale en todos sus teléfonos. Si el permiso está negado en iOS, la fila lo dice y abre los Ajustes del iPhone.
- **Tocar el aviso** abre el cruce de ese movimiento.
- **Cerrar sesión o borrar la cuenta** deja de mandar avisos a ese teléfono.
- **El backend envía a APNs** solo con la librería estándar de Go, con una llave por entorno de Apple.

Fuera de este cambio: avisos de parches, avisar cuando alguien edita un movimiento, "Recordarme saldar" (CP10), el contador en el ícono y botones dentro del aviso.

## Capabilities

### New Capabilities
- `notificaciones-push`: a quién se le avisa de un cambio en un cruce y con qué texto, cuándo se pide el permiso, cómo se apagan los avisos y qué pasa con los teléfonos registrados al cerrar sesión o borrar la cuenta.

### Modified Capabilities
- `avisos-backend`: el log tampoco puede tener tokens de teléfonos ni el texto del aviso, y el backend responde a la base sin esperar a Apple.

## Impact

- **Base de datos:** una migración aditiva, `20261224100000_notificaciones_push.sql` (`movements.updated_by`, `device_tokens`, `notification_preferences` y sus funciones), y `supabase/tests/24_notificaciones_push.sql`.
- **Backend:** `internal/notify` (APNs y textos), un cliente mínimo de la base, `internal/config` y el webhook. Secretos nuevos en Fly: `SUPABASE_SERVICE_ROLE_KEY` y los de APNs.
- **App:** lógica en CruceCore (con pruebas), un `UIApplicationDelegate` mínimo para recibir el token, Ajustes y la capacidad Push Notifications.
- **Versiones anteriores de la app:** siguen igual. No registran su teléfono, así que no reciben avisos, pero lo que anoten sí le avisa a la otra persona.
- **Apple:** la capacidad, la llave `.p8` y la prueba en los iPhone necesitan la membresía activa. Lo demás se hace y se prueba antes.
- **Dependencias nuevas:** ninguna.

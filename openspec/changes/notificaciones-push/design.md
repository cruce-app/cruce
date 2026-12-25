# Design

## Context

- El Database Webhook de `movements` (insert y update) ya llega al backend con `record` y `old_record`. `notify.LogNotifier` solo escribe en el log.
- La fila dice quién creó el movimiento (`created_by`), no quién lo cambió. Los dos miembros pueden editar y eliminar.
- Un token de Claude (con `client_id`) puede hacer GET sobre cualquier tabla que RLS le deje ver a esa persona (`20261123100000`).
- El backend todavía no llama a nadie: no usa la `service_role`. El mismo proceso sirve las páginas públicas de OAuth.
- La app usa identificadores distintos por ambiente. "Cruce Test" instalada desde Xcode usa el sandbox de Apple; con TestFlight usaría producción.
- La capacidad Push Notifications rompe la firma con la cuenta gratuita, así que entra cuando la membresía esté activa.

Datos de la documentación de Apple (24 dic 2026):
- El JWT usa ES256 y se renueva entre cada 20 y cada 60 minutos.
- El envío va por HTTP/2, con un payload de hasta 4 KB y `apns-collapse-id` de hasta 64 bytes.
- El token se pide en cada arranque y no se guarda en el teléfono.
- La `.p8` se descarga una sola vez.
- Las llaves nuevas "Team Scoped" se crean por entorno. Otra página de ayuda dice que una sola sirve para los dos, así que el diseño admite ambos casos.

## Goals / Non-Goals

**Goals:**
- Que un gasto en el iPhone de Joan avise en el de Jesús, y al revés.
- Probar todo lo posible antes de tener la llave: base, textos, envío contra un servidor falso y la pantalla en el simulador.
- Exponer lo mínimo: ni la app ni Claude leen tokens, y el backend solo usa dos funciones de la base.

**Non-Goals:**
- Garantizar la entrega. `pg_net` no reintenta y APNs tampoco la asegura; el movimiento siempre se ve al abrir la app.
- Avisos de parches, de ediciones, recordatorios (CP10), contador en el ícono y botones en el aviso.

## Decisions

### D1. `movements.updated_by`, puesto por un trigger
Un trigger `before insert or update` escribe `auth.uid()` siempre, sin importar lo que mande el cliente. La otra persona es el miembro del cruce distinto de `updated_by`. Si queda en null (un cambio desde el panel), no se avisa.

Alternativa descartada: usar `created_by`. Al eliminar un movimiento ajeno, le avisaría a la persona equivocada.

### D2. `device_tokens` sin lectura para nadie
Columnas: `token` (llave primaria), `user_id` → `auth.users` con borrado en cascada, `session_id` (la sesión con la que se registró), `topic` (el identificador de la app), `created_at` y `updated_at`. RLS activa, sin políticas y sin permisos para `anon` ni `authenticated`.

- `register_device(p_token, p_topic)`: guarda o reasigna el teléfono a quien tiene la sesión. Valida el formato y que el `topic` sea uno de los tres de Cruce. Se quedan los diez más recientes de cada persona, para que nadie multiplique los envíos.
- La sesión tiene que existir en `auth.sessions`, al registrar y al avisar: cerrar sesión en un teléfono la cierra en todos (supabase-swift usa el alcance global) y los demás no alcanzan a borrarse.
- `unregister_device(p_token)`: borra el teléfono solo si es de quien llama.

La llave apunta a `auth.users` y no a `profiles`, porque el perfil de una cuenta borrada se conserva como lápida. Con un token de Claude, la pre-request ya rechaza las dos funciones (403).

### D3. Preferencia en su propia tabla
`notification_preferences` (`user_id`, `movements boolean default true`) con RLS para leer y cambiar solo la propia. Sin fila equivale a encendido. No va en `profiles` porque ese perfil lo ve la otra persona. El CP10 puede agregar ahí la frecuencia del recordatorio.

### D4. El backend pide todo en una función
`push_targets(p_ledger, p_actor)` devuelve el nombre de quien hizo el cambio, su saldo en el cruce y los teléfonos de la otra persona, ya filtrados por la preferencia y por la sesión abierta. `forget_device(p_token)` borra uno. Solo `service_role` puede ejecutarlas.

Go las llama por PostgREST con `SUPABASE_SERVICE_ROLE_KEY`, que nunca pasa a `ConsentConfig`. Acepta la llave secreta nueva (`sb_secret_…`, solo en `apikey`) y la JWT anterior.

Alternativa descartada: que un trigger arme el texto y los teléfonos en el webhook. Dejaría los tokens guardados en las tablas de `pg_net`.

### D5. Qué cambio avisa
| Evento | Condición | Aviso |
|---|---|---|
| `INSERT` | gasto | "… anotó <concepto> · <monto>" |
| `INSERT` | pago y saldo $0 | "… saldó las cuentas" |
| `INSERT` | pago y saldo distinto de $0 | "… anotó un pago de <monto>" |
| `UPDATE` | `deleted_at` pasa de null a una fecha | "… eliminó <concepto>" o "… eliminó un pago de <monto>" |
| Otro | — | ninguno |

El `upsert` que reenvía la cola sin conexión llega como `UPDATE` sin cambio en `deleted_at`: no avisa.

### D6. Envío a APNs con la librería estándar
- `net/http` ya negocia HTTP/2; el JWT se firma con `crypto/ecdsa` (firma `r||s` de 64 bytes, no ASN.1) y se guarda 40 minutos.
- El aviso lleva el texto, `thread-id` con el cruce, `apns-collapse-id` con el movimiento y `ledger_id` para abrirlo. Vence en 24 horas.
- El webhook responde 202 y el envío sigue aparte, con su propio límite de 15 segundos. Al apagar, el servidor espera los envíos en curso.
- `410`, o `BadDeviceToken` en todos los entornos configurados: se borra el teléfono. Otros errores solo quedan en el log. No hay reintentos.

### D7. Una llave por entorno, y probar en orden
Variables: `APNS_TEAM_ID`, `APNS_SANDBOX_KEY_ID` y `APNS_SANDBOX_KEY`, `APNS_PRODUCTION_KEY_ID` y `APNS_PRODUCTION_KEY` (el `.p8` en base64, en una línea). Basta con un entorno. Con los dos, si uno falla por cualquier motivo se prueba el otro; el teléfono se olvida solo si ninguno lo reconoce.

- Testing arranca con sandbox; producción se agrega con TestFlight.
- Prod usa solo producción.

Alternativa descartada: que la app diga su entorno leyendo el perfil de firma. Es más código, y un dato equivocado perdería el aviso.

### D8. La app
- **CruceCore:** `NotificationStore` (permiso, registro, preferencia y cruce por abrir) con los protocolos `PushPermission` y `DeviceDirectory`, y dobles en memoria. Se prueba con `swift test`.
- **App:** un `UIApplicationDelegate` mínimo, porque iOS entrega el token solo ahí; `SupabaseDeviceDirectory` y la implementación con `UNUserNotificationCenter`.
- El token vive en memoria. Se registra en cada arranque con sesión y permiso.
- **Cerrar sesión:** borra el registro en la base, desregistra el teléfono en iOS (sirve también sin red) y luego cierra la sesión.
- **Tocar el aviso:** el cruce espera en el store hasta que la sesión esté lista, como `pendingCode`.
- Con la app abierta no se muestra el aviso: el tiempo real ya cambia la pantalla.
- `-screen` de Debug no pide permiso ni registra nada.

### D9. Sonido del aviso
El aviso usa el sonido del sistema, que respeta el modo silencio. La regla de los seis momentos es para los sonidos dentro de la app. Confirmado por Joan el 24 dic 2026 ("Sí, con sonido").

## Risks / Trade-offs

- **El concepto y el monto pasan por Apple y salen en la pantalla bloqueada** → iOS deja ocultar las vistas previas y el switch los apaga. No se cifran aparte.
- **La `service_role` entra al backend, que también sirve páginas públicas** → solo la recibe el cliente de la base, que solo llama dos funciones; una prueba revisa que no salga en ninguna página ni en el log.
- **`authenticator` tiene una pre-request** (`oauth_request_guard`) → una prueba confirma que `service_role` puede llamar las funciones por la API, no solo por SQL.
- **Un aviso puede perderse** si el backend está caído → aceptado; el movimiento está en la app.
- **Los avisos de un mismo movimiento no llevan orden** → si alguien anota y elimina sin conexión y todo sale a la vez, puede quedar en pantalla "anotó" en vez de "eliminó". Aceptado: la ventana es mínima y la app muestra lo correcto.
- **Que un token de otro entorno responda `BadDeviceToken`** no lo dice Apple de forma explícita → se comprueba en la tarea 5.4.
- **Agregar la capacidad antes de la activación rompe la firma** en el iPhone → va en el grupo 5.

## Migration Plan

1. Migración a testing. Es aditiva: la app instalada y el backend actual siguen igual.
2. Secretos y despliegue de `cruce-api-testing`. Sin las variables de APNs se comporta como hoy.
3. "Cruce Test" con la capacidad en los dos iPhone.
4. Prod, cuando exista `cruce-api-prod` (tarea 6.3 de `mcp-cruce`).

Para volver atrás: quitar las variables de APNs en Fly. La migración puede quedarse.

## Open Questions

Ninguna.

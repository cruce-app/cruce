# Cruce · backend (Go)

Servicio pequeño que acompaña a Supabase. La app **no** pasa por aquí para leer o escribir movimientos: eso lo hace directo contra Supabase, con permisos por usuario (RLS) y tiempo real.

Este servicio se encarga de lo que Supabase no resuelve solo:

| Tarea | Estado |
|---|---|
| Recibir los Database Webhooks de `movements` | Listo (`POST /webhooks/movements`), desplegado en Fly.io (CP8) |
| Páginas de OAuth para conectar Claude (`GET /oauth/consent` y `GET /oauth/conexiones`) | Listo en local (cambio `mcp-cruce`); ver "Conectar Claude" |
| Avisarle a la otra persona con una notificación push (APNs) | Listo en testing (cambio `notificaciones-push`); ver "Notificaciones push" |
| Recordatorio mensual para saldar | Pendiente |

Solo usa la librería estándar de Go.

## Logs

- **Formato:** una línea JSON por evento (`slog`).
- **Cada aviso de Supabase** deja `movimiento cambió` con `type` (`INSERT` o `UPDATE`; un borrado suave llega como `UPDATE`), `ledger`, `movement`, `kind`, `amount`, `created_by` y `updated_by`.
- **Con push activo**, además: `aviso enviado` (`enviados` de `teléfonos`), `teléfono olvidado` cuando Apple ya no lo reconoce, y `no se pudo avisar` con el motivo de Apple.
- **Un aviso rechazado** deja `webhook rechazado` con `motivo` (`no autorizado`, `JSON inválido`, `tabla inesperada` o `sin registro`) y `status`.
- **Lo que nunca se escribe:** el concepto, los nombres, el texto del aviso, el identificador de un teléfono, el header `Authorization` ni el cuerpo que llegó.

## Correr en local

```bash
cp .env.example .env    # llena WEBHOOK_SECRET
set -a; source .env; set +a
go run ./cmd/api
curl localhost:8080/healthz
```

### El webhook en Supabase local

1. **Levanta el backend** en el puerto 8088, porque el 8080 suele estar ocupado en la Mac, con el secreto `dev`:

   ```bash
   PORT=8088 WEBHOOK_SECRET=dev go run ./cmd/api
   ```

2. **Crea el webhook.** Con Supabase local prendido, desde la raíz del repo:

   ```bash
   scripts/webhook-local.sh
   ```

   - Crea el mismo trigger que crea el panel en la nube (`supabase_functions.http_request` con `pg_net`), apuntando a `http://host.docker.internal:8088/webhooks/movements`.
   - Hay que volver a correrlo después de cada `supabase db reset`.
   - `BACKEND_PORT` y `WEBHOOK_SECRET` cambian el puerto y el secreto (solo letras, números, `-` y `_`).

3. **Comprueba:** anotar, editar o eliminar un gasto (en la app "Cruce Dev" o por la API) deja una línea en la terminal del backend. Lo que respondió el backend queda en `net._http_response`.

## Notificaciones push

Cuando alguien anota un gasto o un pago, o elimina un movimiento, el backend le avisa a la otra persona del cruce:

1. El webhook trae el cambio y quién lo hizo (`movements.updated_by`). El backend responde 202 y sigue aparte.
2. `push_targets` (función de la base, solo para la llave del servidor) da el nombre, el saldo y los teléfonos de la otra persona, si tiene los avisos encendidos.
3. `internal/apns` firma un JWT ES256 y envía el aviso por HTTP/2. Si Apple ya no reconoce un teléfono, `forget_device` lo borra.

Editar un movimiento no avisa. No hay reintentos: el movimiento siempre se ve al abrir la app.

**Variables.** Sin ninguna `APNS_*`, el backend arranca con una advertencia y solo escribe en el log. Con alguna, tienen que estar completas o no arranca (dice cuál falta, nunca su valor):

| Variable | Qué es |
|---|---|
| `APNS_TEAM_ID` | El Team ID de Apple Developer (10 caracteres) |
| `APNS_SANDBOX_KEY_ID` y `APNS_SANDBOX_KEY` | La llave para apps instaladas desde Xcode |
| `APNS_PRODUCTION_KEY_ID` y `APNS_PRODUCTION_KEY` | La llave para TestFlight y la App Store |
| `SUPABASE_URL` y `SUPABASE_SERVICE_ROLE_KEY` | El proyecto y su llave secreta (`sb_secret_…`, o la `service_role` anterior) |

- `APNS_…_KEY` es el archivo `.p8` en base64, en una sola línea (`base64 -i AuthKey_XXXXXXXXXX.p8`).
- Basta con un entorno. Con los dos, cada teléfono se prueba en sandbox y después en producción.
- El `.p8` se descarga una sola vez. Nunca va al repo ni al chat.

**La llave** la crea Joan en developer.apple.com → Certificates, Identifiers & Profiles → **Keys** → **+**, con Apple Push Notifications service (APNs), el entorno (Sandbox para testing) y **Team Scoped**. Para ponerla en Fly desde Nushell, sin que quede en el historial (la llave de Supabase se pega cuando la pide):

```nu
["APNS_TEAM_ID=<Team ID>" "APNS_SANDBOX_KEY_ID=<Key ID>" $"APNS_SANDBOX_KEY=(open --raw <ruta del .p8> | encode base64)" $"SUPABASE_SERVICE_ROLE_KEY=(input --suppress-output 'Llave secreta de Supabase: ')"] | str join "\n" | fly secrets import --stage -a cruce-api-testing
```

`--stage` los guarda sin reiniciar; se activan con el siguiente `fly deploy`. Al arrancar, el log dice `notificaciones push activas` con el entorno.

## Conectar Claude: páginas de OAuth

Supabase Auth es el servidor de autorización del MCP de Cruce (`supabase/functions/mcp`) y redirige a `site_url` + `/oauth/consent?authorization_id=…`. El backend sirve dos páginas con HTML, CSS y JS embebidos (`internal/httpapi/oauth/`):

- **`GET /oauth/consent`**: sin sesión pide el correo y el código de 6 dígitos (`shouldCreateUser: false`: un correo sin cuenta no crea ninguna); con sesión muestra "<aplicación> quiere ver tus cruces y parches y anotar gastos en tus cruces." con "Permitir" y "No permitir", y vuelve a la aplicación con la `redirect_url` que devuelve Supabase.
- **`GET /oauth/conexiones`** ("Tus conexiones"): las aplicaciones con acceso y "Quitar acceso" en cada una. Quitarlo borra sus sesiones: el MCP responde 401 desde la siguiente petición.
- **`GET /oauth/static/{archivo}`**: `cruce.css`, `sesion.js`, `consentimiento.js` y `conexiones.js`.

Todo corre en el navegador con `@supabase/supabase-js` 2.119.0 desde jsDelivr (versión fija y SRI). El servidor solo pone la configuración pública (`SUPABASE_URL` y `SUPABASE_ANON_KEY`) en atributos del `<body>`, escapados con `html/template`; nunca la `service_role`. Si falta alguna de las dos, si la URL no es un origen `http(s)` o si la clave es secreta (`sb_secret_…` o un JWT con `role: service_role`), las páginas responden 503 y el webhook sigue igual.

Encabezados: `Content-Security-Policy` (`script-src 'self' https://cdn.jsdelivr.net`, `connect-src` solo el Supabase del ambiente, `frame-ancestors 'none'`, sin código en línea), `Referrer-Policy: no-referrer`, `Cache-Control: no-store` y `X-Content-Type-Options: nosniff`.

En local, con Supabase corriendo (`site_url` ya apunta a `http://127.0.0.1:8088`):

```bash
PORT=8088 WEBHOOK_SECRET=dev SUPABASE_URL=http://127.0.0.1:54321 \
  SUPABASE_ANON_KEY="$(supabase status -o env | sed -n 's/^ANON_KEY="\(.*\)"$/\1/p')" go run ./cmd/api
claude mcp add --transport http cruce-local http://127.0.0.1:54321/functions/v1/mcp
```

## Pruebas

```bash
gofmt -l .          # no debe imprimir nada (lista los archivos sin formato)
go vet ./...
staticcheck ./...   # análisis estático; no es dependencia del módulo
go test ./...
```

`staticcheck` se instala una vez con `go install honnef.co/go/tools/cmd/staticcheck@2026.2.2` (queda en `$(go env GOPATH)/bin`). La CI corre los mismos cuatro comandos.

## Desplegar en Fly.io

Hay una app de Fly por ambiente, todas con la misma máquina:
- **La máquina:** una `shared-cpu-1x` de 256 MB, siempre prendida, en San José (`sjc`), descrita en `fly.toml`. Cuesta unos US$2 al mes.
- **El nombre:** se pasa con `-a`. Aquí se usa `cruce-api-testing`; si ese nombre ya está tomado en Fly, usa otro y cámbialo en los comandos.
- **Prod:** todavía no tiene app. La necesita el MCP de Cruce (cambio `mcp-cruce`): la página de consentimiento de prod vive en `cruce-api-prod` (`https://cruce-api-prod.fly.dev`, que va como Site URL del proyecto de prod). Se crea igual (`fly apps create cruce-api-prod`), con sus secretos (`SUPABASE_URL` y `SUPABASE_ANON_KEY` de prod y su `WEBHOOK_SECRET`) y el webhook de `movements` apuntando a ella.

### Una sola vez

```bash
brew install flyctl
fly auth login                                  # tu cuenta de Fly.io (pide tarjeta)
fly apps create cruce-api-testing
```

### Secretos

Escríbelos tú, en tu terminal. Nunca van al repo ni al chat.

```bash
openssl rand -hex 32                            # genera el WEBHOOK_SECRET; guárdalo para el webhook
fly secrets import -a cruce-api-testing         # lee de la entrada: pega las dos líneas y termina con Ctrl-D
```

Las dos líneas que pegas (así el secreto no queda en el historial de la terminal):

```
WEBHOOK_SECRET=<el secreto>
SUPABASE_URL=https://pqdjiecynyjnianslikp.supabase.co
```

Para las páginas de OAuth (cambio `mcp-cruce`) se agrega `SUPABASE_ANON_KEY=<la clave anónima o publicable de ese proyecto>`. Es pública por diseño, pero se pone con `fly secrets import` como las demás.

- Para las notificaciones push se agregan `SUPABASE_SERVICE_ROLE_KEY` y las `APNS_*` (ver "Notificaciones push"), también con `fly secrets import`.
- Para rotar el secreto, vuelve a correr `fly secrets import` y edita el header del webhook en Supabase.

### Desplegar y revisar

Desde `backend/`:

```bash
fly deploy -a cruce-api-testing --ha=false      # --ha=false: una sola máquina (por defecto Fly crea dos)
fly scale show -a cruce-api-testing             # debe mostrar 1 máquina de 256 MB
curl https://cruce-api-testing.fly.dev/healthz  # {"status":"ok"}
fly logs -a cruce-api-testing                   # los logs en vivo
```

- **Qué sube `fly deploy`:** esta carpeta, a un builder remoto.
- **Qué no sube:** `.dockerignore` deja fuera `.env`.

## Conectar con Supabase (testing y prod)

En el panel del proyecto: **Integrations → Database Webhooks** (pestaña **Webhooks**) → **Create a new hook**.
- **Nombre:** `cruce_backend_movements`.
- **Tabla:** `movements`; eventos: **Insert** y **Update**. Update también cubre el borrado suave.
- **Tipo:** HTTP Request, método `POST`, URL `https://cruce-api-testing.fly.dev/webhooks/movements`, tiempo de espera de 5000 ms.
- **Headers:** `Content-Type: application/json` y `Authorization: Bearer <WEBHOOK_SECRET>`.

Si es la primera vez, el panel ofrece activar los webhooks (activa `pg_net`).

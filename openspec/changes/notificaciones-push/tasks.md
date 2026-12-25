# Tasks

Los grupos 1 a 4 no necesitan la membresía activa. El 5 y el 6 sí.

## 1. Base de datos

- [x] 1.1 pgTAP `24_notificaciones_push.sql`, en rojo antes de la migración: `updated_by` lo pone la base aunque el cliente mande otro; registrar, reasignar y borrar un teléfono; token o `topic` inválido; nadie lee `device_tokens`; la preferencia solo la ve y cambia su dueña; `push_targets` devuelve solo a la otra persona, respeta la preferencia y solo la ejecuta `service_role`; borrar la cuenta borra teléfonos y preferencia; un token de Claude no registra teléfonos
- [x] 1.2 Migración `20261224100000_notificaciones_push.sql` (D1 a D4). Se verifica con `supabase db reset --local` y `supabase test db --local`; las 595 pruebas de antes siguen en verde
- [x] 1.3 Comprobar por la API local que `service_role` ejecuta `push_targets` y que `anon` y `authenticated` reciben un rechazo

## 2. Backend

- [x] 2.1 Textos y reglas de D5, con pruebas de cada fila de la tabla: los cinco textos, editar, reenviar y `updated_by` en null
- [x] 2.2 Cliente de la base: `push_targets` y `forget_device`, con los dos formatos de llave, contra un servidor falso
- [x] 2.3 Cliente de APNs (JWT, encabezados, payload y respuestas), contra un servidor falso con HTTP/2: envío correcto, `410`, `BadDeviceToken` con uno y dos entornos, y la firma verificada con la llave pública
- [x] 2.4 Configuración de D7: sin variables usa `LogNotifier`; incompleta o inválida no arranca y no muestra valores
- [x] 2.5 Webhook: lee `updated_by` y `deleted_at`, responde sin esperar el envío y espera los envíos en curso al apagar
- [x] 2.6 Pruebas de que el log y las páginas de OAuth no contienen concepto, nombres, teléfonos ni secretos; `gofmt`, `go vet`, `staticcheck` y `go test -race` en verde

## 3. CruceCore

- [x] 3.1 `NotificationStore`, sus protocolos y los dobles en memoria, con pruebas: cuándo pide el permiso, registro en cada arranque, preferencia que vuelve atrás si falla, cerrar sesión con y sin red, y cambio de cuenta en el mismo teléfono
- [x] 3.2 Abrir el cruce de un aviso: con un cruce, con varios, antes de tener la sesión lista y con un cruce que ya no está; pruebas
- [x] 3.3 `swift test` y `swift format lint --strict` en verde

## 4. App

- [x] 4.1 `UIApplicationDelegate`, `UNUserNotificationCenter` y `SupabaseDeviceDirectory`; conectarlos en `AppStores.live()`, en cerrar sesión y en borrar la cuenta
- [x] 4.2 Ajustes: el switch real y la fila para el permiso negado; `-screen settingsNotificationsOff`, su vista previa y su fila en `CLAUDE.md` §5
- [x] 4.3 Compilar `Cruce`, `Cruce Test` y `Cruce Prod`, y probar en el simulador con `xcrun simctl push` que el aviso se ve y abre el cruce correcto con la app cerrada, en segundo plano y abierta
- [x] 4.4 Recorrido local: anotar, saldar, pagar una parte y eliminar, con el backend enviando a un APNs falso

## 5. Con la membresía activa: testing

- [x] 5.1 Joan crea la llave de APNs para sandbox y guarda el `.p8` fuera del repo
- [x] 5.2 Agregar la capacidad Push Notifications en `project.yml` y el Team ID en `ios/Config.xcconfig`, para que `xcodegen` no lo borre; compilar en el iPhone
- [x] 5.3 Joan corre `scripts/db-push.sh testing`, pone los secretos en Fly y despliega `cruce-api-testing`
- [x] 5.4 Con "Cruce Test" en el iPhone de Joan y en el de Jesús: los tres avisos, el switch apagado, tocar el aviso y cerrar sesión
- [ ] 5.4b En iPhones reales: cerrar sesión en modo avión, dos teléfonos en la misma cuenta y el rechazo de un token de otro entorno
- [x] 5.5 Revisar `fly logs`: sin conceptos, nombres ni teléfonos

## 6. Prod y documentación

- [x] 6.1 Documentar las variables, la llave y el recorrido en `backend/README.md`, `supabase/README.md`, `ios/README.md` y `docs/arquitectura.md`
- [x] 6.2 `CLAUDE.md` y `docs/ROADMAP.md` (membresía y CP9)
- [x] 6.3 Repetir 5.1 y 5.3 en prod con una llave de producción (hecho en el cambio `testflight`, 25 dic 2026)

## Workflow follow-up

- Archivar con `openspec archive notificaciones-push` cuando testing y prod estén probados.

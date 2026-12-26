# Roadmap de Cruce

Se trabaja **un checkpoint a la vez, en orden**. Cada uno termina con sus pruebas en verde y un commit.
Marca `[x]` cuando una tarea esté hecha y actualiza la sección "Estado actual" de `CLAUDE.md`.
Cada checkpoint se lleva como un cambio de OpenSpec en `openspec/changes/` (ver `CLAUDE.md` §9); al cerrarlo se archiva y sus requisitos pasan a `openspec/specs/`.

---

## Decisiones abiertas (las toma Joan)

- [x] **Membresía de Apple Developer:** ¿se paga ya? La necesitan Sign in with Apple, las notificaciones push (CP9) y TestFlight (CP13). Por ahora no se paga: el CP3 se hizo con inicio de sesión por correo (código de 6 dígitos) y Sign in with Apple queda como función posterior. *30 oct 2026: queda para más adelante (ver "Para más adelante"). 24 dic 2026: Joan la pagó (individual); falta que Apple la active.*
- [x] **Hosting del backend de Go:** *Decidido el 27 oct 2026: **Fly.io**, una máquina pequeña siempre prendida (unos US$2 al mes). Render gratis se duerme a los 15 minutos y perdería los webhooks de Supabase; Railway cuesta US$5 al mes como mínimo.*
- [x] **Persistencia local para el modo sin conexión:** *Decidido el 27 oct 2026: archivo JSON (`Application Support/Cruce/movimientos.json`), con el mismo patrón que la cola de parches.*
- [x] **Pago parcial ("Cambiar monto" en Saldar):** ¿se permite pagar menos del total? *Decidido el 27 oct 2026: **sí, de $1 hasta el total**; queda como un pago más y la pantalla dice "Pago anotado". Implementado en el CP11.*
- [x] **Desvincular:** ¿qué pasa con el cruce y su historial? *Decidido el 27 oct 2026: **se cierra para los dos**; nadie anota ni salda, los dos ven y exportan el historial, y para volver se vinculan con un código nuevo (un cruce nuevo). Implementado en el CP11. El 29 oct 2026 Joan la confirmó otra vez ("sigamos con esa misma decision del 27 de octubre": un cruce cerrado no acepta gastos ni pagos) y se agregó "Saldar primero" en la confirmación cuando el saldo no es $0 (`correcciones-diseno`).*
- [ ] **Pruebas de captura:** ¿se agrega `swift-snapshot-testing`? (CP12).
- [x] **Una cuenta por persona:** ¿una persona puede pertenecer a más de una cuenta compartida? *Decidido el 27 oct 2026: **varios cruces, uno por pareja**. Con uno solo el inicio es ese cruce; con varios, el inicio muestra "Tus cruces". La regla va en el CP4 y la lista en el CP4b.*
- [x] **Borrar la cuenta de usuario:** *Decidido el 30 oct 2026 (cambio `usuarios-y-cuenta`): se borran el perfil, el correo, el @usuario y el color; sus cruces se cierran y la otra persona conserva el historial con "Cuenta borrada"; en los parches su lugar y sus gastos quedan como "Cuenta borrada" sin descuadrar a nadie. El trigger `parche_participants_before_update` deja pasar `user_id` a null solo si ese usuario ya no existe. Si vuelve con el mismo correo es una cuenta nueva, y el @usuario se libera de inmediato.*
- [x] **Intentos con códigos de parche:** *Decidido el 30 oct 2026 (cambio `usuarios-y-cuenta`): `join_parche` y `claim_parche_place` también cuentan los intentos fallidos, en el mismo límite de 5 por hora.*
- [x] **Nombres repetidos:** *Decidido el 30 oct 2026 (cambio `usuarios-y-cuenta`): cada persona tiene un **@usuario único** (3 a 20 caracteres: minúsculas, números, `.` y `_`), que elige al registrarse y cambia en Tu perfil; se ve en la vista previa del código, en Tus cruces y en los parches. A los perfiles que ya existían se les asignó uno desde su nombre.*
- [x] **Teclado de montos:** *Decidido el 30 oct 2026 (cambio `teclado-de-montos`): el monto principal se escribe con el teclado de Cruce, acoplado abajo en todas las pantallas; los montos secundarios, con el del sistema.*
- [x] **Cómo pagarle a cada quien (Nequi o llave):** *Decidido el 18 nov 2026 (cambio `como-pagarme`): se guarda en el perfil y sale en el ticket. Cada quien elige Nequi o llave Bre-B en Tu perfil ("Cómo te pagan", opcional); lo ven su pareja de cruce y los del parche, sale en Saldar (cuando debes, con un botón para copiar), en "Para saldar" y en el ticket personal de quien debe. Llenarlo basta como permiso para los tickets ("Sí, basta"). Se borra con la lápida al borrar la cuenta.*

---

## Para más adelante (decidido el 30 oct 2026)

Joan los deja para cuando la app se abra a más personas:

- [ ] **Correo de prod con dominio propio:** hoy el código sale de Gmail (unos 500 al día, puede caer en spam); para el público hace falta un proveedor transaccional.
- [x] **Membresía de Apple Developer** (activa desde el 24 dic 2026)**:** TestFlight, App Store, notificaciones push, Sign in with Apple y enlaces universales.
- [ ] **Política de privacidad:** la pide la App Store.
- [ ] **Otras monedas e idiomas:** hoy solo pesos colombianos y español de Colombia.

---

## Parches · grupos con inicio y fin
*Hecho en el cambio `parches` (26 oct 2026), fuera del orden de los checkpoints. Migración `20261026095551_parches.sql` aplicada en local y en la nube.*
- [x] Reparto en pesos enteros (iguales, por consumo con ítems, por partes, por porcentaje y propina) y saldos, mínimo de transferencias y deuda directa entre dos, en CruceCore.
- [x] Base de datos: tablas, RLS (solo los del parche ven el parche), validación de sumas, actividad y funciones (`create_parche`, `join_parche`, `add_parche_participant`, `claim_parche_place`, `save_parche_expense`, `record_parche_payment`, `confirm_parche_payment`, `close_parche`, `move_parche_debt_to_cruce`, `mark_parche_seen`…), con pgTAP (`06_parches.sql`).
- [x] Pantallas: "Tus parches", nuevo parche, "Tengo un código" (`PCH-`, `SOY-`), detalle, anotar gasto y pago, cerrar con "¿Lo pasas a tu cruce?" y tickets para compartir.
- [x] `SupabaseParcheRepository` en `AppStores.live()`, con la cola sin conexión guardada en disco.
- [x] Probado contra Supabase local con tres cuentas y en el simulador.

**Límites conocidos:** sin tiempo real (lo de los demás se ve al abrir el parche o al recargar); el movimiento que deja "pasar al cruce" está en `movements` pero la app solo lo muestra cuando llegue el CP5; sin notificaciones push (los avisos son dentro de la app); la cola sin conexión es del teléfono, no de la cuenta.

## Correcciones de la revisión de diseño
*Hecho en el cambio `correcciones-diseno` (29 oct 2026), fuera del orden de los checkpoints, con las decisiones D1–D8 de Joan (en `openspec/changes/correcciones-diseno/brief.md`). Probado en local: 374 pruebas pgTAP y 321 de Swift en verde. Las siete migraciones (`20261029100000` a `20261029160000`) están en local, testing y prod desde el 30 oct 2026.*
- [x] Pasar al cruce solo desde "Para saldar", entre dos personas con un cruce abierto, con propuesta, aceptar o rechazar (`parche_cruce_transfers.status`; pgTAP `10_pasar_al_cruce`).
- [x] Desvincular ofrece "Saldar primero" cuando el saldo no es $0; un cruce cerrado sigue sin aceptar gastos ni pagos (D4).
- [x] Color fijo por persona (`profiles.avatar_color`, paleta de 6) y para quien está sin la app (`parche_participants.avatar_color`); el recibo rosa o verde sigue por cruce (pgTAP `11_colores`). `my_cruces()` conserva los colores por rol para las versiones anteriores y agrega `my_color` y `partner_color`.
- [x] Varios pagadores con monto por cada uno ("¿Cuánto puso cada uno?", partes iguales por defecto, "Faltan $X" o "Sobran $X"), con la prueba del Hospedaje de Santa Marta.
- [x] Aviso de pago de más al anotar y al confirmar; quien pagó no aparece en "¿A quién le pagó?".
- [x] Solo quien creó el parche lo cierra (`parches.created_by`; pgTAP `12_cerrar_parche`).
- [x] Una sola pantalla "Tengo un código" con errores separados (vencido, ya usado, tuyo, inexistente), `preview_parche_code` (pgTAP `13_codigos`) y enlace `<esquema>://codigo/<CÓDIGO>` por ambiente (`cruce-dev`, `cruce-test`, `cruce`).
- [x] Ajustes de la cuenta y Ajustes del cruce (D3); detalle del parche más corto con la hoja de "Los del parche" y la actividad aparte; llegada con `PCH-` y `SOY-`; cruces cerrados en "Cerrados"; el cruce abierto desde la lista no repite "Tus parches" (D8).
- [x] Un solo aviso sin conexión y "Sin enviar"; ítems con nombre (pgTAP `14_items`); formas de reparto con ejemplo; deshacer al borrar un gasto (5 s); espera de 30 s para pedir otro código; enlace `SOY-` en el ticket.
- [x] 15 espacios de ilustración (`il-09` a `il-21`) con respaldo a la ilustración de antes.
- [x] Recorrido de los flujos pedidos (tarea 5.1 del cambio): lo hicieron Joan y Jesús en "Cruce Test" el 18 nov 2026.
- [x] Subir las siete migraciones a testing y a prod con `scripts/db-push.sh` (30 oct 2026).
- [x] Probar la app en "Cruce Test" con Joan, Jesús y una tercera cuenta (18 nov 2026, sin errores).
- [x] Probar `usuarios-y-cuenta` y `teclado-de-montos` en "Cruce Test" (18 nov 2026, sin errores): elegir y cambiar el @usuario, borrar una cuenta de prueba (también una que esté en un parche) y anotar montos con el teclado acoplado.
- [x] Agregar las imágenes de `il-09` a `il-21` (PNG @2x y @3x), el 30 oct 2026.

**Límites conocidos:** con una versión anterior de la app, lo que se pasa al cruce queda "por confirmar" hasta que alguien con la versión nueva lo acepte, y editar un gasto con ítems con nombre los guarda sin nombre. El enlace universal (`https://`) queda para el CP13. "Cómo pagarle a cada quien" e "Intentos con códigos de parche" ya se decidieron (ver las decisiones).

## MCP de Cruce para Claude
*Cambio `mcp-cruce` (desde el 22 nov 2026), fuera del orden de los checkpoints: Claude ve los cruces, los movimientos y los parches de quien lo conecta y anota gastos en sus cruces, con pantallas de Cruce dentro del chat. Cerrado el 25 dic 2026: funciona en testing y en prod. Archivado en `2026-12-25-mcp-cruce`.*
- [x] `parche_summary` para leer un parche (pgTAP `22_mcp_lectura_parches`) y OAuth 2.1 de Supabase Auth con clave de firma ES256 en local.
- [x] Edge Function `mcp`: `ver_cruces`, `ver_movimientos`, `ver_parches`, `ver_parche`, `abrir_anotar` y `anotar_gasto` (la única que escribe), con las frases de la app y RLS con el token de la persona.
- [x] Página de consentimiento y "Tus conexiones" en el backend de Go.
- [x] Pantallas de MCP Apps (Tus cruces, movimientos y anotar), probadas en `basic-host` de ext-apps contra la función local.
- [x] Recorrido completo con Claude: autorizar, pedir el saldo, anotar un gasto que se ve en la app y quitar el acceso. *Se hizo en la nube y no en local con Claude Code, como decía el plan.*
- [x] CI en verde en el PR (trabajo `functions`, con la revisión de `ui_bundle.ts`), el 23 nov 2026.
- [x] Testing: claves asimétricas, servidor OAuth, Site URL, migración, función y backend; Joan lo conectó en Claude (27 nov 2026).
- [x] Prod: app `cruce-api-prod` en Fly, lo mismo que en testing y Claude conectado a la cuenta real de Joan (25 dic 2026).

**Hecho cuando:** Joan y Jesús ven sus cruces y anotan un gasto desde Claude contra prod, y el gasto aparece en la app.

## CP0 · Levantar el proyecto y compilar
- [x] `git init`, primer commit con todo lo que hay.
- [x] `cd ios && xcodegen` genera el proyecto sin errores.
- [x] Corregir los errores de compilación de Swift (el código nunca se ha compilado; ver CLAUDE.md §8). *Compiló sin errores. Se corrigió `NeoSurface`: con `shadow: 0` pintaba un bloque de tinta detrás, y las tarjetas punteadas transparentes ("Antes", "Esperando a tu amigo…") se veían negras.*
- [x] `xcodebuild … build test` pasa en el simulador, con `BalanceCalculatorTests` y `MoneyTests` en verde.
- [x] Verificar que las fuentes Archivo cargan (no debe verse la fuente del sistema).
- [x] Verificar que las ilustraciones y el ícono aparecen.
- [x] Recorrer el flujo completo en el simulador: onboarding → crear cuenta → invitar → conectados → inicio → agregar → gasto guardado → historial → detalle → eliminar → saldar → a paz y salvo → ajustes → cerrar sesión.
- [x] `cd backend && go test ./...` en verde.

**Hecho cuando:** la app corre en el simulador, todas las pruebas pasan y el flujo se recorre sin crashes.

## CP1 · Fidelidad visual contra el diseño
*Cambio de OpenSpec archivado en `openspec/changes/archive/2026-10-23-fidelidad-visual/`.*
- [x] Comparar cada pantalla con su captura en `docs/design/screens/` y anotar diferencias. *Lista en `openspec/changes/fidelidad-visual/tasks.md`.*
- [x] Corregir espaciados, tamaños y colores que no coincidan (usando solo los tokens de `DesignSystem`).
- [x] Recuperar el gesto de deslizar para volver con la barra de navegación oculta.
- [x] Revisar en iPhone SE (pantalla pequeña) e iPhone Pro Max: nada cortado y con scroll donde haga falta.
- [x] Definir el límite de Dynamic Type (por ejemplo, hasta `.accessibility1`) y probarlo. *Decidido: `.accessibility1`.*
- [x] Animación de presionar en los botones (la sombra baja a 0), verificada en un dispositivo. *En un iPhone 17 Pro; el botón queda hundido al menos 120 ms para que se vea en toques rápidos.*

Diferencias vistas en el recorrido del CP0 (punto de partida, no la lista completa):
- Inicio: el botón de ajustes usa un engranaje y el diseño un sol; "Ver todo" va subrayado en el diseño; "Domicilio Rappi" usa ícono de comida y el diseño una bolsa en durazno; el subtítulo de las filas parte la fecha en dos líneas.
- Agregar movimiento: la vista previa "Ahora: …" queda tapada por el teclado numérico; con el teclado del sistema abierto (concepto) el teclado numérico sigue visible y la pantalla se comprime.
- A paz y salvo: el texto de "Compartir con Jesús" dice "$20.000 el hoy, vie 23 de oct".

**Hecho cuando:** cada pantalla se ve como su captura en un iPhone de tamaño estándar y no se rompe en los extremos.

## CP2 · Supabase en local y base de datos validada
*Cambio de OpenSpec archivado en `openspec/changes/archive/2026-10-23-base-de-datos/`. 54 pruebas pgTAP en `supabase/tests/`.*
- [x] `supabase init`, `supabase start` y `supabase db reset` aplican la migración sin errores.
- [x] Script de pruebas SQL (pgTAP o un `.sql` con asserts) que cubra:
  - [x] `owed_by_other` con 50/50, porcentaje y "todo es del otro", incluido el redondeo de impares;
  - [x] la vista `ledger_balances` con el ejemplo canónico (−20.000 / +20.000);
  - [x] el máximo de dos miembros por cuenta;
  - [x] que quien paga sea miembro;
  - [x] RLS: un tercer usuario no ve nada; cada uno ve solo su cuenta;
  - [x] `create_ledger_with_invite` devuelve `CRZ-####`, el creador queda rosa y amarillo;
  - [x] `redeem_invite` une a la segunda persona en verde y violeta, y rechaza códigos vencidos, usados o propios.
- [x] Crear el proyecto de Supabase en la nube y `supabase db push`. *Proyecto `cruce` en West US (Oregon).*
- [x] Revisión independiente de seguridad. *Se corrigieron 6 hallazgos, incluido el código de invitación adivinable: ahora hay máximo 5 intentos fallidos por hora.*

**Hecho cuando:** las pruebas SQL pasan en local y la migración está aplicada en la nube.

## CP3 · Inicio de sesión
*Hecho por correo en el cambio `inicio-sesion-correo` (26 oct 2026), sin membresía de Apple. En testing (27 oct 2026) se configuró SMTP de Gmail y la plantilla, y Joan y Jesús entraron en "Cruce Test" con el código del correo (cerrado).*
- [x] Agregar `supabase-swift` vía SPM en `project.yml`. *Versión fija 2.55.4, solo en el target de la app.*
- [x] Configuración en `Config.xcconfig` (no en el código): `SUPABASE_URL` y `SUPABASE_ANON_KEY`.
- [x] Protocolo `AuthService` y su implementación con Supabase; sesión persistente entre aperturas.
- [x] Inicio por correo con un código de 6 dígitos (sin enlace mágico ni contraseña).
- [ ] *Función posterior, con la membresía de Apple:* `SignInWithAppleButton` oficial y la capacidad Sign in with Apple.
- [x] Crear el perfil (`profiles`) con el nombre de `SignUpView`.
- [x] `RootView` decide la etapa según la sesión real: sin sesión → onboarding; sin perfil → pedir el nombre; con sesión y sin cuenta → invitar; con cuenta → inicio.

**Hecho cuando:** Joan y Jesús pueden iniciar sesión en dos simuladores y la sesión sobrevive a cerrar la app.

## CP4 · Vincular a los dos
*Hecho en local en el cambio `vincular-cruces` (27 oct 2026). En vez de tiempo real, la pantalla de invitar revisa cada 3 segundos (el tiempo real llega en el CP6). La migración está en testing y Joan y Jesús se vincularon en "Cruce Test" desde sus iPhone (27 oct 2026, cerrado).*
- [x] Regla en la base: dos personas tienen como máximo un cruce entre ellas (migración nueva; `redeem_invite` responde con un error claro si ya existe ese cruce).
- [x] `InviteView` llama a `create_ledger_with_invite()` y muestra el código real.
- [x] `JoinView` valida con `redeem_invite(code)` y muestra el nombre real de quien invitó.
- [x] `InviteView` pasa a "Conectados" sola cuando el otro se une (tiempo real sobre `ledger_members`).
- [x] `Member.tikeVariant` y `avatarColor` salen de `ledger_members` (regla rosa y verde de verdad).
- [x] Mensajes de error en español: código vencido, usado o inválido.

**Hecho cuando:** con dos simuladores, uno invita, el otro se une y los dos llegan al inicio vacío.

## CP4b · Varios cruces
*Hecho en local en el cambio `varios-cruces` (27 oct 2026). "¿Lo pasas a tu cruce?" ya ofrecía el cruce con cada persona desde los parches; la deuda que se pasa se verá en el cruce cuando los movimientos estén en Supabase (CP5). Probado en "Cruce Test" el 18 nov 2026, sin errores.*
- [x] La sesión conoce todos los cruces de quien entró (con quién, colores y recibo de cada uno), no un solo `partner`.
- [x] El inicio: con un cruce, ese cruce (el diseño actual); con dos o más, "Tus cruces" con el saldo de cada uno, y al tocar uno se abre su inicio.
- [x] "Invitar a alguien" desde el inicio y desde Ajustes crea un cruce nuevo con su código `CRZ-`; "Tengo un código" también acepta `CRZ-`.
- [x] Los movimientos, el historial, saldar y Ajustes trabajan sobre el cruce abierto.
- [x] "¿Lo pasas a tu cruce?" al cerrar un parche ofrece el cruce con cada persona que tenga la app.
- [x] Pruebas de los stores con dos cruces y capturas de "Tus cruces".

**Hecho cuando:** Joan tiene un cruce con Jesús y otro con una tercera cuenta, ve los dos en "Tus cruces" con su saldo, y lo que anota en uno no aparece en el otro.

## CP5 · Movimientos contra Supabase
*Hecho en local en el cambio `movimientos-supabase` (27 oct 2026): también deslizar para recargar, recarga al volver a la app y la deuda de los parches en el cruce. Probado en "Cruce Test" el 18 nov 2026, sin errores. Lo no guardado sin conexión se pierde al recargar hasta el CP7.*
- [x] `SupabaseLedgerRepository: LedgerRepository` con cargar, guardar (insert/update) y eliminar (borrado suave), siempre sobre el cruce abierto.
- [x] Mapeo de `SplitRule` ↔ `split_type` + `other_share_percent`, y de `Movement.Kind` ↔ `kind`.
- [x] El saldo se sigue calculando en la app; agregar una verificación en debug contra `ledger_balances`.
- [x] Pruebas del mapeo (Codable) con JSON de ejemplo.
- [x] Inyectar el repositorio real en `AppStores.live()` (raíz de composición en `CruceApp`); los datos de ejemplo ya quedan solo para Debug y las vistas previas (`AppStores.sample`).

**Hecho cuando:** lo que anota uno aparece en el otro al recargar, y el saldo coincide en los dos.

## CP6 · Tiempo real
*Hecho en local en el cambio `tiempo-real` (27 oct 2026): un canal de Realtime por cruce y cambios aplicados por `id`. Probado en "Cruce Test" el 18 nov 2026, sin errores.*
- [x] Suscripción a `movements` del ledger (insert, update y delete suave).
- [x] `LedgerStore` aplica los cambios sin recargar todo y sin duplicados.
- [x] Reconexión cuando la app vuelve al primer plano.

**Hecho cuando:** si Jesús anota un gasto, el inicio de Joan cambia en segundos sin tocar nada.

## CP7 · Modo sin conexión
*Hecho en local en el cambio `sin-conexion` (27 oct 2026), con archivo JSON en el teléfono. También abre la app sin red (la sesión se guarda en `sesion.json`). Probado en "Cruce Test" el 18 nov 2026, sin errores, también en modo avión.*
- [x] Detectar la red con `NWPathMonitor`; `LedgerStore.isOffline` refleja la realidad.
- [x] Persistencia local de los movimientos (según la decisión abierta) y cola de pendientes.
- [x] Reintentar automáticamente al volver la red; "Reintentar" en `OfflineView` fuerza el envío.
- [x] Conflictos: si se editó en los dos lados, gana el último cambio que llega a la base (decisión del cambio `sin-conexion`: no se comparan `updated_at`).

**Hecho cuando:** en modo avión se pueden anotar gastos, y al volver la red se sincronizan sin perder ni duplicar nada.

## CP8 · Backend desplegado
*Hecho en testing en el cambio `backend-desplegado` (27 oct 2026): app `cruce-api-testing` en Fly.io, una máquina de 256 MB siempre prendida en `sjc`. El backend de prod se despliega igual cuando exista su proyecto de Supabase.*
- [x] Desplegar `backend/` con su Dockerfile en el hosting elegido.
- [x] Variables `WEBHOOK_SECRET` y `SUPABASE_URL` configuradas como secretos (`fly secrets import`). `SUPABASE_SERVICE_ROLE_KEY` se agrega en el CP9, cuando el backend la use.
- [x] Database Webhook de `movements` (insert y update) apuntando a `/webhooks/movements` con `Authorization: Bearer`.
- [x] Logs visibles con cada movimiento recibido (`fly logs -a cruce-api-testing`), sin concepto ni nombres; los rechazos dejan una advertencia.

**Hecho cuando:** anotar un gasto en la app deja una línea en el log del backend en producción.

## CP9 · Notificaciones push
*Cambio `notificaciones-push` (24 dic 2026): hecho y probado en local, con un servidor de Apple falso. Apple activó la membresía ese mismo día y los avisos llegan en testing entre el iPhone de Joan y el de Jesús. En prod llegan desde el 25 dic 2026, con la app de TestFlight.*

- [x] Migración nueva: tabla `device_tokens` con RLS (nadie la lee con una sesión), `notification_preferences` y `movements.updated_by`.
- [x] La app pide permiso al tener un cruce, registra el token en cada arranque y lo guarda en la base. El registro real con Apple se prueba con la membresía activa.
- [x] El backend firma un JWT ES256 con la llave de APNs (librería estándar `crypto/ecdsa`) y envía por HTTP/2.
- [x] Avisar **solo a la otra persona**: "Jesús anotó Mercado Éxito · $100.000", "Joan saldó las cuentas" y "Jesús eliminó Almuerzo".
- [x] Respetar el switch "Cuando alguien anote un gasto" de Ajustes (tabla `notification_preferences`).
- [x] Llave de APNs (sandbox) y avisos entre los dos iPhone en "Cruce Test" (24 dic 2026).
- [ ] Cerrar sesión en modo avión y dos teléfonos en la misma cuenta, en iPhones reales.
- [x] Prod, con una llave de producción (25 dic 2026, cambio `testflight`).

**Hecho cuando:** un gasto en el iPhone de Joan genera una notificación en el iPhone de Jesús.

## CP10 · Tareas programadas
- [ ] Recordatorio mensual para saldar si el saldo es distinto de $0 (en Go con un ticker, o con `pg_cron`).
- [x] Limpieza diaria de invitaciones vencidas: `pg_cron` en la base, no en Go (cambio `limpiar-invitaciones`, 18 nov 2026). Borra las vencidas hace más de 30 días y los intentos fallidos de más de un día.
- [ ] Ajustes → "Recordarme saldar": nunca, cada semana o cada mes.

**Hecho cuando:** las dos tareas corren solas y dejan un registro.

## CP11 · Funciones pendientes de la interfaz
*Hecho en el cambio `funciones-pendientes` (27 oct 2026): probado en local y con la migración aplicada en testing; probado en "Cruce Test" el 18 nov 2026, sin errores. Quedan sin acción el switch de notificaciones (CP9) y "Recordarme saldar" (CP10).*
- [x] "Cambiar monto" en Saldar (pago parcial), según la decisión abierta.
- [x] Exportar el historial a CSV (ShareLink con el archivo).
- [x] Desvincular a la otra persona, con confirmación y explicación de qué pasa con el historial.
- [x] Editar el perfil (nombre).
- [x] Reparto por defecto (`ledgers.default_other_percent`) usado en "Nuevo movimiento".
- [x] Filas del historial: deslizar para eliminar, con confirmación.

**Hecho cuando:** ningún botón de la app está vacío.

## CP12 · Calidad
- [ ] Pruebas de captura de las pantallas principales (si se aprueba la dependencia).
- [ ] Recorrido completo con VoiceOver: la revisión en el código y sus arreglos están hechos (cambio `calidad-cp12`, 18 nov 2026); falta que Joan siga en el teléfono la lista de `docs/accesibilidad.md`.
- [x] Pruebas de la cola sin conexión de `LedgerStore` con un repositorio falso: orden de envío, cortes de red, rechazos a mitad de la cola, cruce cerrado, editar y borrar sin enviar y volver a abrir la app (`LedgerQueueTests`, 18 nov 2026). No apareció ningún error.
- [x] CI en GitHub Actions: `go test`, pruebas SQL y `swift test` en Linux; `xcodebuild` se corre a mano con `ios.yml` (hecho en `base-de-calidad`).

**Hecho cuando:** cada PR corre las pruebas automáticamente y VoiceOver lee bien todo el flujo.

## CP13 · TestFlight
*Hecho en el cambio `testflight` (25 dic 2026), solo con probadores internos: Joan y Jesús usan la versión 1.0 (1) desde TestFlight y los avisos de un gasto llegan. Pasos en [`testflight.md`](testflight.md).*
- [x] Bundle ID definitivo (`com.joanrojas.cruce`), equipo y firma de distribución.
- [x] `PrivacyInfo.xcprivacy` y declaración de cifrado. El permiso de notificaciones no lleva un texto propio en iOS.
- [x] Ícono final y pantalla de arranque.
- [x] Prod: migraciones, correo, llave de APNs de producción, `cruce-api-prod` y webhook.
- [x] Subir el build a App Store Connect e invitar a Jesús como probador.
- [ ] Enlace universal (`https://…/codigo/<CÓDIGO>`) para los códigos, con un dominio propio y el archivo `apple-app-site-association`; hoy se usa el esquema propio `cruce://codigo/…` (D5 de `correcciones-diseno`).

**Hecho cuando:** Joan y Jesús tienen Cruce instalada desde TestFlight y llevan sus cuentas reales.

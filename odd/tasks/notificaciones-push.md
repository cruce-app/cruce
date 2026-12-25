# Notificaciones push (CP9)
Objetivo: que un gasto en el iPhone de Joan avise en el de Jesús, y al revés. Cambio de OpenSpec `notificaciones-push`. Rama: `feat/notificaciones-push`, un PR; estrategia `ask-on-risk` cuando Joan pida publicar.
Pruebas: pgTAP (`supabase test db --local`, Docker de Kiri en `~/.kiri/bin`), Go (`go test -race ./...` en `backend`) y Swift (`swift test` en `ios/Packages/CruceCore`).

## Specs

Las specs están en `openspec/changes/notificaciones-push/specs/` y las decisiones D1 a D9 en su `design.md`.

- **S1:** "Avisar **solo a la otra persona**: "Jesús anotó Mercado Éxito · $100.000", "Joan saldó las cuentas" y "Jesús eliminó Almuerzo"."
- **S2:** "Respetar el switch "Cuando … anote un gasto" de Ajustes".
- **S3:** el aviso suena con el sonido del sistema ("Sí, con sonido").
- **S4:** nadie lee los teléfonos registrados con su sesión; el log no lleva conceptos, nombres, teléfonos ni secretos.
- **S5:** los grupos 5 y 6 de `tasks.md` esperan la membresía de Apple y a Joan.

## Tasks

| ID | Specs | Ruta | Estado |
|---|---|---|---|
| T1 base (1.1–1.3) | S1, S2, S4 | en línea | hecho |
| T2 backend (2.1–2.6) | S1, S3, S4 | en línea | hecho |
| T3 CruceCore (3.1–3.3) | S2 | en línea | hecho |
| T4 app (4.1–4.4) | S1–S3 | en línea | hecho |
| T5 verificador independiente (Riesgo: ítem 2, permisos y secretos) | S1–S4 | delegado | hecho |
| T6 nube y iPhone (grupos 5 y 6) | S1–S5 | Joan | falta 5.4b |

Ruta: en línea, porque cada unidad depende de la anterior.

## Log

- **L1 (24 dic 2026), Joan:** "Sí, prepáralo" (el plan) y después "Sí, con sonido" (arrancar con la parte que no depende de Apple, y D9).
- **L2:** T1. Rojo: `push_targets` no existe. Verde: 56 de 56. Las otras 23 suites se corrieron sobre una copia vacía del esquema, porque la base local ya tiene `@joan` y `@jesus`; las 2 de `pg_cron` pasan en la base principal. Por la API, `service_role` y la llave secreta ejecutan `push_targets` y `forget_device`; la anónima y la publicable reciben 401.
- **L3:** Supabase local apuntaba a la ruta anterior del repo (`Projects/personal`) y `kong` no arrancaba; se recreó con `supabase stop` y `supabase start`, con los mismos datos.
- **L4:** T2. Las pruebas de cada paquete no compilaban antes del código (rojo). Verde con `go test -race`, `go vet`, `staticcheck` y `gofmt`. El APNs falso habla HTTP/2 con TLS y la firma se verifica con la llave pública. Fly espera 20 s al apagar (`kill_timeout`).
- **L5:** T3 (`087a02c`). Rojo: los tipos no existen. Verde: 25 pruebas nuevas; `swift test` completo, 432 en 41 suites; formato en verde.
- **L6:** T4. Los tres esquemas compilan. En el simulador (iPhone 17 Pro, iOS 27), contra Supabase local, el backend real y un APNs falso, con el aviso que armó el backend entregado por `simctl push`: el permiso se pide en el inicio y no en "Conectados"; el aviso se ve con la app cerrada y en segundo plano, y al tocarlo abre su cruce (también uno que la app no conocía y estando en otro); con la app abierta no se muestra y el saldo cambia solo; el switch se guarda en la base y apagado no sale el aviso; sin red vuelve atrás y lo dice; cerrar sesión funciona. El registro real con Apple falla por falta de la capacidad ("no valid aps-environment entitlement"), que se agrega en 5.2.
- **L7:** T5. El verificador encontró: (1) con dos teléfonos en una cuenta, cerrar sesión en uno dejaba al otro recibiendo avisos; (2) una lectura vieja devolvía el switch; (3) una llave de Apple mala callaba al otro entorno; (4) sin orden entre avisos del mismo movimiento. Corregidos 1 a 3 y el límite de 3 s al cerrar sesión, que no se cumplía si la base ignoraba la cancelación; el 4 queda aceptado en `design.md`. Rojo visto en las pruebas nuevas de los tres lenguajes. Verde: pgTAP 61 de 61, `swift test` 434, Go con `-race`; con dos sesiones reales de Supabase, tras el cierre reciben 0 y al volver a entrar 1. La segunda revisión los dio por cerrados.
- **L8 (24 dic 2026):** Apple activó la membresía; el Team ID es el mismo del equipo gratuito, así que los identificadores siguen sirviendo. 5.2: `aps-environment` en `project.yml` y `DEVELOPMENT_TEAM` en `ios/Config.xcconfig` (lo pone Joan); comprobado en una copia que el equipo llega a los ajustes de firma. Los tres esquemas compilan para el simulador y el binario lleva `aps-environment = development`. Falta compilar en el iPhone.
- **L9 (24 dic 2026):** 5.2 hecha. Joan compiló e instaló "Cruce Test" en su iPhone; el binario lleva `aps-environment = development`, el equipo de pago y un perfil que vence el 25 dic 2027.
- **L10 (24 dic 2026):** 5.1 y 5.3 hechas por Joan: llave de sandbox (Team Scoped), la migración en testing, los secretos en Fly y `cruce-api-testing` desplegado. El log de arranque dice `notificaciones push activas` con `entorno: sandbox` y `/healthz` responde. Todavía no se ha enviado ningún aviso real.
- **L11 (24 dic 2026), Joan:** "Sí, me llegó el aviso, ya llegan notificaciones". Primeros avisos reales en testing: tres gastos y un pago, de las dos cuentas; Apple aceptó los cuatro (`aviso enviado`, `enviados` 1 de 1) en menos de 1 s, también los dos que llegaron juntos. El log no lleva conceptos, nombres ni teléfonos. Falta de 5.4: eliminar, switch apagado, tocar el aviso, cerrar sesión (también en modo avión y con dos teléfonos en la misma cuenta) y el token de otro entorno.
- **L12 (24 dic 2026), Joan:** "Sí, los dos gastos aparecen en mi app, tranqui confirmamos que funciona perfecto". 5.4 se cierra con su confirmación. El aviso de eliminar se ve en el log. Los dos gastos del switch apagado y de la sesión cerrada no se vieron en `fly logs` mientras se miraba (hasta las 22:33): esas dos pruebas quedan por lo que vio Joan, además de las de local con sesiones reales. 5.5: ninguna línea lleva conceptos, nombres ni teléfonos. 6.1 y 6.2 al día.
- **L13 (25 dic 2026), Joan:** "funciona perfecto, ya llegan las notificaciones push, cuando se anota un gasto, estamos probando entre jesus y yo". 6.3 hecha en prod con la app de TestFlight, la llave de producción y `cruce-api-prod`. En prod solo consta el aviso de un gasto; no se revisó `fly logs`.

Riesgo: ítem 2 (permisos y secretos). Siguiente: 5.4b.

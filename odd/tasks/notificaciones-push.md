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
| T3 CruceCore (3.1–3.3) | S2 | en línea | pendiente |
| T4 app (4.1–4.4) | S1–S3 | en línea | pendiente |
| T5 verificador independiente (Riesgo: ítem 2, permisos y secretos) | S1–S4 | delegado | pendiente |
| T6 nube y iPhone (grupos 5 y 6) | S1–S5 | Joan | espera a Apple |

Ruta: en línea, porque cada unidad depende de la anterior.

## Log

- **L1 (24 dic 2026), Joan:** "Sí, prepáralo" (el plan) y después "Sí, con sonido" (arrancar con la parte que no depende de Apple, y D9).
- **L2:** T1. Rojo: `push_targets` no existe. Verde: 56 de 56. Las otras 23 suites se corrieron sobre una copia vacía del esquema, porque la base local ya tiene `@joan` y `@jesus`; las 2 de `pg_cron` pasan en la base principal. Por la API, `service_role` y la llave secreta ejecutan `push_targets` y `forget_device`; la anónima y la publicable reciben 401.
- **L3:** Supabase local apuntaba a la ruta anterior del repo (`Projects/personal`) y `kong` no arrancaba; se recreó con `supabase stop` y `supabase start`, con los mismos datos.
- **L4:** T2. Las pruebas de cada paquete no compilaban antes del código (rojo). Verde con `go test -race`, `go vet`, `staticcheck` y `gofmt`. El APNs falso habla HTTP/2 con TLS y la firma se verifica con la llave pública. Fly espera 20 s al apagar (`kill_timeout`).

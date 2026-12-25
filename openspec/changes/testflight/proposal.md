# Proposal

## Why

La membresía de Apple Developer está activa desde el 24 dic 2026 y la app funciona en testing. Joan pidió subir prod a TestFlight (CP13) para llevar con Jesús sus cuentas reales, sin instalar desde Xcode.

## What Changes

- **Manifiesto de privacidad** (`PrivacyInfo.xcprivacy`): los datos que guarda la app, sin rastreo, y el uso de `UserDefaults`.
- **Cifrado:** `ITSAppUsesNonExemptEncryption = NO`. La app solo usa el cifrado del sistema (HTTPS, llavero y CryptoKit).
- **Guía** `docs/testflight.md`: prod (migraciones, correo, llave de APNs, `cruce-api-prod` y webhook) y Apple (archivo, ficha, subida y probadores).
- **Solo probadores internos:** Joan y Jesús.
- **Fuera de este cambio:** probadores externos, Términos y Política de privacidad, correo con dominio propio, enlaces universales y el MCP de Claude en prod.

## Capabilities

### New Capabilities

(ninguna)

### Modified Capabilities

(ninguna: la app se comporta igual)

## Impact

- App: un recurso nuevo y una clave en `project.yml`. Sin cambios de comportamiento.
- Prod: tres migraciones pendientes, una app nueva en Fly (unos US$2 al mes) y un webhook. Lo hace Joan.
- Cubre de `notificaciones-push` la tarea 6.3, y de `mcp-cruce` 6.3 la creación de `cruce-api-prod`.

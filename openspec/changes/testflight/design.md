# Design

## Decisions

**D1. Solo probadores internos.** La guía de Apple ata la revisión a los probadores externos. Con una membresía individual, Jesús entra como usuario de App Store Connect.

**D2. El MCP de Claude en prod queda aparte.** TestFlight no lo necesita. `cruce-api-prod` nace sin `SUPABASE_ANON_KEY`: las páginas de OAuth responden 503 y el webhook funciona.

**D3. Una sola llave de APNs en prod, la de producción.** Una app de prod instalada desde Xcode usa sandbox y no recibe avisos; la de TestFlight sí.

**D4. El cifrado se declara exento.** El binario de Release enlaza CryptoKit del sistema y no trae BoringSSL (`swift-crypto` lo deja fuera en iOS). Si entra una librería con cifrado propio, hay que revisarlo.

**D5. El manifiesto declara lo que se guarda en Supabase,** también lo opcional (Nequi, llave Bre-B) y el token de notificaciones. "App Privacy" de App Store Connect debe coincidir.

## Risks

- El plan gratis de Supabase pausa un proyecto tras una semana sin uso: con prod en uso real no debería pasar, pero si nadie entra, la app deja de responder.
- El correo de prod con Gmail puede caer en spam. Para dos personas alcanza.

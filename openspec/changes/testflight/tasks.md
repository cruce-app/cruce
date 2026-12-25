# Tasks

## 1. La app

- [x] 1.1 `PrivacyInfo.xcprivacy` y `ITSAppUsesNonExemptEncryption`; verificar que quedan en el binario
- [x] 1.2 Archivar `Cruce Prod` sin firma y revisar identificador, ambiente, versión y que no traiga cifrado propio
- [x] 1.3 Guía `docs/testflight.md`

## 2. Prod (con Joan)

- [x] 2.1 Reactivar el proyecto si está pausado y `scripts/db-push.sh prod`
- [x] 2.2 SMTP, plantilla, código de 6 dígitos y "Confirm email"; entrar en `Cruce Prod` con el código que llega
- [ ] 2.3 Llave de APNs de producción, `cruce-api-prod` en Fly con sus secretos y el webhook de `movements`

## 3. Apple (con Joan)

- [ ] 3.1 Archivar con firma, crear la ficha en App Store Connect y subir la versión
- [ ] 3.2 Invitar a Jesús y crear el grupo interno

## 4. Comprobar

- [ ] 4.1 Los dos instalan desde TestFlight, entran, se vinculan, anotan un gasto y llega el aviso en los dos sentidos
- [ ] 4.2 `docs/ROADMAP.md` (CP13) y `CLAUDE.md` al día

## Workflow follow-up

- Archivar con `openspec archive testflight` y cerrar la 6.3 de `notificaciones-push` cuando 4.1 pase.

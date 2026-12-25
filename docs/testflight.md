# Subir Cruce a TestFlight

*Hecho el 25 dic 2026 con la versión 1.0 (1). Para subir otra, ve a "Después".*

La app de prod (`Cruce Prod`, `com.joanrojas.cruce`) para Joan y Jesús, como probadores internos. Los pasos van en orden: primero prod, después Apple. Los secretos los escribe Joan; nunca van al repo ni al chat. Los comandos son para Nushell, desde la raíz del repo.

**Prod es otra base y ya tiene datos reales:** 5 cuentas y 23 movimientos (respaldo del 24 dic 2026). Quien ya tenía cuenta en prod entra con el mismo correo y ve sus cruces. Los de "Cruce Test" no pasan.

## 1. La base

*Hecho el 24 dic 2026.*

1. En el panel de Supabase, abre el proyecto de prod (`xykjqysqfgsfqgslieds`). Si está pausado (el plan gratis pausa tras una semana sin uso), reactívalo con **Restore** y espera unos minutos.
2. Sube las migraciones. El script pide escribir `prod` y respalda antes:

   ```nu
   scripts/db-push.sh prod
   ```

   Deben ser tres: `20261122100000_mcp_lectura_parches`, `20261123100000_limitar_tokens_oauth` y `20261224100000_notificaciones_push`.

## 2. El correo con el código

En el panel de prod, **Authentication** (detalle en [supabase/README.md](../supabase/README.md), "Correo con el código"):

- **SMTP propio** activo. Para dos personas basta la cuenta de Gmail de testing, con otra contraseña de aplicación.
- **Plantilla** `codigo.html` en "Magic link or OTP" y en "Confirm signup".
- **Email OTP Length** en 6, y **Confirm email** y **Secure email change** activos.

Ya funcionó antes: hubo sesiones nuevas en prod hasta el 2 dic 2026. **Para probarlo** antes de subir nada: en Xcode, esquema **Cruce Prod**, ▶ en el iPhone, y entra con tu correo de prod (si ya estás adentro, cierra la sesión y vuelve a entrar). Tiene que llegar un código de 6 dígitos.

## 3. Las notificaciones

Las apps de TestFlight usan el entorno de producción de Apple, así que la llave de sandbox no sirve.

1. **La llave:** igual que la de sandbox ([backend/README.md](../backend/README.md), "Notificaciones push"), con el nombre `Cruce APNs Production` y el entorno **Production**. Guarda el `.p8` fuera del repo.
2. **El servidor:**

   ```nu
   fly apps create cruce-api-prod
   ```

3. **El secreto del webhook:** genera uno nuevo y guárdalo en tu gestor de contraseñas. Se usa dos veces, aquí y en el paso 6.

   ```nu
   openssl rand -hex 32
   ```

4. **Los secretos.** Cambia `<KEY_ID>` por el de la llave de producción. Pide el secreto del webhook y después la llave `sb_secret_…` de **prod**; no se ve nada al pegar.

   ```nu
   ["SUPABASE_URL=https://xykjqysqfgsfqgslieds.supabase.co" "APNS_TEAM_ID=<TEAM_ID>" "APNS_PRODUCTION_KEY_ID=<KEY_ID>" $"APNS_PRODUCTION_KEY=(open --raw ~/Downloads/AuthKey_<KEY_ID>.p8 | encode base64)" $"WEBHOOK_SECRET=(input --suppress-output 'Secreto del webhook: ')" $"SUPABASE_SERVICE_ROLE_KEY=(input --suppress-output 'Llave secreta de Supabase de prod: ')"] | str join "\n" | fly secrets import --stage -a cruce-api-prod
   ```

5. **Desplegar.** El log debe decir `notificaciones push activas` con `entorno: producción`.

   ```nu
   fly deploy backend -a cruce-api-prod --ha=false
   ```

6. **El webhook**, en el panel de prod, como el de testing ([backend/README.md](../backend/README.md), "Conectar con Supabase") pero con la URL `https://cruce-api-prod.fly.dev/webhooks/movements` y el secreto del paso 3.

Sin esta sección la app funciona igual, pero no llegan avisos. Una app instalada desde Xcode usa sandbox: los avisos de prod solo llegan a la de TestFlight.

## 4. La app en Apple

**Con el Xcode de la App Store, no con una beta** (`Xcode-beta.app`): App Store Connect rechaza la subida con "Unsupported SDK or Xcode version" si la beta quedó vieja. Pasó el 24 dic 2026 con Xcode 27.0 beta (27A5194q); la versión publicada era la 27.3.

1. **Archivar:** en Xcode, esquema **Cruce Prod**, destino **Any iOS Device (arm64)**, **Product → Archive**. La primera vez, Xcode registra `com.joanrojas.cruce` en la cuenta.
2. **La ficha:** en [App Store Connect](https://appstoreconnect.apple.com/apps) → **+** → **New App**: iOS, idioma español, bundle ID `com.joanrojas.cruce`, SKU `cruce-ios`. "Cruce" ya estaba en uso, así que la ficha se llama "Cruce: cuentas claras" (creada el 24 dic 2026); en el iPhone la app se sigue llamando "Cruce".
3. **Subir:** en el Organizer de Xcode, el archivo recién creado → **Distribute App** → **App Store Connect**. La firma automática cambia las notificaciones a producción.
4. **Esperar** a que Apple la procese: aparece en la pestaña **TestFlight**. No debe pedir el cifrado (`ITSAppUsesNonExemptEncryption`).

## 5. Los probadores

1. **Users and Access → +:** invita a Jesús con su correo de Apple y acceso a la app. La invitación vence a los 3 días.
2. **TestFlight → Internal Testing → +:** crea el grupo "Cruce", agrega a Joan y a Jesús y elige la versión.
3. Cada quien instala **TestFlight** en el iPhone y acepta la invitación.

**Comprobar:** los dos entran, ven su cruce (o se vinculan con un código `CRZ-`), anotan un gasto y llega el aviso.

## Después

- **Cada versión dura 90 días.** Para subir otra: aumenta `CURRENT_PROJECT_VERSION` en `ios/project.yml`, corre `xcodegen` y repite "Archivar" y "Subir".
- **Más gente (probadores externos):** Apple revisa la app. Antes hacen falta los Términos y la Política de privacidad (la pantalla de entrada ya los menciona, pero no existen ni tienen enlace), un correo con dominio propio y una forma de que el revisor entre, porque la app pide un código por correo.
- **Datos que declara la app:** `ios/Cruce/Resources/PrivacyInfo.xcprivacy`. La sección "App Privacy" de App Store Connect debe decir lo mismo.

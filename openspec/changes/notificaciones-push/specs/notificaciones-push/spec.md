# Spec Delta

## Purpose
Definir a quién le llega un aviso en el teléfono cuando cambia algo en un cruce, qué dice ese aviso y cómo cada persona lo activa o lo apaga.

## ADDED Requirements

### Requirement: Avisar solo a la otra persona
Cuando alguien anota un gasto o un pago, o elimina un movimiento, Cruce SHALL avisar en los teléfonos registrados de la otra persona de ese cruce. Quien hizo el cambio MUST NOT recibir el aviso en ninguno de sus teléfonos, y nadie fuera de ese cruce SHALL recibirlo.

#### Scenario: Jesús anota un gasto
- **WHEN** Jesús anota un gasto en su cruce con Joan
- **THEN** a Joan le llega un aviso, y a Jesús no

#### Scenario: Elimina quien no lo anotó
- **WHEN** Joan anotó el almuerzo y Jesús lo elimina
- **THEN** a Joan le llega "Jesús eliminó Almuerzo", y a Jesús no le llega nada

#### Scenario: Joan tiene otro cruce
- **WHEN** Joan anota un gasto en su cruce con Ana
- **THEN** a Ana le llega el aviso, y a Jesús no

#### Scenario: Un gasto anotado desde Claude
- **WHEN** Jesús anota un gasto desde Claude en su cruce con Joan
- **THEN** a Joan le llega el mismo aviso que si lo hubiera anotado en la app

### Requirement: Texto del aviso
El aviso SHALL decir quién hizo el cambio y qué cambió, con el formato de pesos de Cruce:
- gasto: "Jesús anotó Mercado Éxito · $100.000";
- pago que deja el saldo en $0: "Joan saldó las cuentas";
- pago que no lo deja en $0: "Joan anotó un pago de $20.000";
- gasto eliminado: "Jesús eliminó Almuerzo";
- pago eliminado: "Jesús eliminó un pago de $20.000".

#### Scenario: Gasto nuevo
- **WHEN** Jesús anota "Mercado Éxito" por 100000 pesos
- **THEN** el aviso de Joan dice "Jesús anotó Mercado Éxito · $100.000"

#### Scenario: Pago total
- **WHEN** Joan le debe $20.000 a Jesús y salda el total
- **THEN** el aviso de Jesús dice "Joan saldó las cuentas"

#### Scenario: Pago parcial
- **WHEN** Joan le debe $50.000 a Jesús y paga $20.000
- **THEN** el aviso de Jesús dice "Joan anotó un pago de $20.000"

### Requirement: Un aviso por cambio
Cruce MUST NOT avisar cuando un movimiento se edita, ni otra vez cuando la app reenvía un cambio que la base ya tenía. Si un movimiento se anota y se elimina antes de que la otra persona vea el aviso, el segundo aviso SHALL reemplazar al primero.

#### Scenario: Editar el concepto
- **WHEN** Jesús cambia el concepto de un gasto
- **THEN** a Joan no le llega ningún aviso

#### Scenario: Reintento sin conexión
- **WHEN** la app de Jesús reenvía un gasto que la base ya había guardado
- **THEN** a Joan no le llega un segundo aviso

### Requirement: Permiso para avisar
La app SHALL pedir el permiso de iOS la primera vez que la persona llega al inicio con un cruce abierto. MUST NOT pedirlo durante el onboarding, al entrar ni mientras invita. Si la persona lo niega, la app MUST seguir funcionando igual y no volver a pedirlo.

#### Scenario: Primera vez en el inicio
- **WHEN** Joan se vincula con Jesús y llega al inicio
- **THEN** iOS le pregunta si Cruce puede enviarle notificaciones

#### Scenario: Lo niega
- **WHEN** Joan toca "No permitir"
- **THEN** sigue en el inicio, puede anotar gastos y la app no vuelve a preguntar

### Requirement: Apagar los avisos
"Cuando alguien anote un gasto", en Ajustes, SHALL encender o apagar los tres avisos para toda la cuenta: todos sus cruces y todos sus teléfonos. SHALL empezar encendido. Si el permiso de iOS está negado, Ajustes MUST decirlo y ofrecer abrir los Ajustes del iPhone. Si el cambio no se puede guardar, el switch MUST volver a su valor anterior y mostrar un error.

#### Scenario: Joan los apaga
- **WHEN** Joan apaga el switch y luego Jesús anota un gasto
- **THEN** a Joan no le llega ningún aviso, y el gasto aparece igual en su app

#### Scenario: El permiso está negado
- **WHEN** Joan negó las notificaciones en iOS y abre Ajustes
- **THEN** ve que las notificaciones están apagadas en el iPhone y puede abrir sus Ajustes desde ahí

#### Scenario: Sin conexión
- **WHEN** Joan cambia el switch sin conexión
- **THEN** el switch vuelve a como estaba y la app muestra un error

### Requirement: Tocar el aviso abre su cruce
Al tocar un aviso, la app SHALL abrir el inicio del cruce de ese movimiento, también si estaba cerrada. Si ese cruce ya no está en la cuenta, SHALL abrir el inicio normal.

#### Scenario: Joan tiene dos cruces
- **WHEN** Joan tiene cruces con Jesús y con Ana, y toca un aviso de Ana con la app cerrada
- **THEN** la app abre el inicio de su cruce con Ana

### Requirement: Un teléfono recibe solo lo de su sesión
Un teléfono SHALL recibir avisos únicamente de la cuenta que tiene la sesión abierta en él. Al cerrar sesión, o al borrar la cuenta, ese teléfono MUST dejar de recibir los avisos de esa cuenta, aunque se cierre la sesión sin conexión.

#### Scenario: Cerrar sesión
- **WHEN** Joan cierra sesión y Jesús anota un gasto
- **THEN** a ese teléfono no le llega ningún aviso

#### Scenario: Cerrar sesión con otro teléfono en la misma cuenta
- **WHEN** Joan usa Cruce en dos teléfonos, cierra sesión en uno (lo que la cierra en los dos) y Jesús anota un gasto
- **THEN** a ninguno de los dos le llega el aviso hasta que Joan vuelva a entrar en él

#### Scenario: Otra persona entra en el mismo teléfono
- **WHEN** Joan cierra sesión y Ana entra en ese teléfono
- **THEN** el teléfono recibe los avisos de Ana y ninguno de Joan

#### Scenario: Borrar la cuenta
- **WHEN** Joan borra su cuenta
- **THEN** la base no conserva ningún teléfono ni preferencia de Joan

### Requirement: Los teléfonos registrados son privados
El identificador de avisos de un teléfono MUST NOT poder leerse desde la app, desde Claude ni por la otra persona del cruce. Solo el backend SHALL usarlo. La preferencia de avisos SHALL verla y cambiarla solo su dueña o dueño.

#### Scenario: Jesús busca los teléfonos de Joan
- **WHEN** Jesús, con su sesión, consulta los teléfonos registrados o la preferencia de Joan
- **THEN** no recibe ningún dato

### Requirement: Un teléfono que ya no existe se olvida
Cuando Apple responde que un teléfono ya no recibe avisos de Cruce, el backend SHALL borrarlo y seguir avisando a los demás teléfonos de esa persona.

#### Scenario: Joan borró la app de un teléfono
- **WHEN** Joan tiene dos teléfonos registrados, borró Cruce de uno y Jesús anota un gasto
- **THEN** el aviso llega al otro teléfono, y el primero queda borrado

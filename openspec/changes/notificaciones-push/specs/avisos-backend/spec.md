# Spec Delta

## ADDED Requirements

### Requirement: Responder sin esperar a Apple
El backend SHALL responder a la base apenas acepta un aviso, sin esperar el envío a los teléfonos. Si el envío falla, MUST dejar un error en el log con el motivo y MUST NOT afectar el movimiento, que ya está guardado. Al apagarse, SHALL terminar los envíos en curso dentro de un límite de tiempo.

#### Scenario: Apple no responde
- **WHEN** Jesús anota un gasto y el servicio de Apple no responde
- **THEN** la base recibe la respuesta del backend enseguida, el gasto queda guardado y el log muestra el error

### Requirement: Funcionar sin la llave de Apple
Un backend sin la llave de Apple SHALL arrancar y registrar cada aviso en el log como hasta ahora, con una advertencia al arrancar. Con una configuración de Apple incompleta o inválida MUST detenerse al arrancar y decir qué dato falla, sin mostrar su valor.

#### Scenario: Backend local
- **WHEN** el backend arranca en la Mac sin la llave de Apple
- **THEN** recibe los avisos, los deja en el log y no intenta enviar nada

## MODIFIED Requirements

### Requirement: El log no guarda datos personales
El log del backend MUST NOT incluir el concepto de un movimiento, nombres, correos, el texto de un aviso, identificadores de teléfonos ni secretos. Solo SHALL incluir ids, tipos, montos, cantidades y el motivo que da Apple cuando un envío falla.

#### Scenario: Gasto con concepto
- **WHEN** llega el aviso de un gasto con el concepto "Mercado Éxito"
- **THEN** la línea del log no contiene "Mercado Éxito"

#### Scenario: Envío rechazado
- **WHEN** Apple rechaza el envío a un teléfono
- **THEN** el log muestra el motivo y el id del movimiento, sin el identificador del teléfono ni el texto del aviso

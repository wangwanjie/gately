# Monitorización de disponibilidad

La monitorización de disponibilidad comprueba periódicamente direcciones HTTP/HTTPS, puertos TCP y la conectividad ICMP de hosts, registra cada resultado y la disponibilidad de las últimas 24 horas, y avisa mediante el [Centro de notificaciones](/es/docs/modules/notify) cuando un destino falla o se recupera. La página de administración está en la barra lateral, grupo "Monitorización y diagnóstico" → "Monitorización de disponibilidad". Las compilaciones personalizadas pueden omitir el módulo (tag `no_uptime`, véase [Compilación personalizada](/es/docs/modules/#custom-build)).

El módulo está desactivado de forma predeterminada. El muestreo empieza al activar el interruptor "Activar" en la parte superior de la página.

## Tipos de monitor

| Tipo | Qué se comprueba |
| --- | --- |
| HTTP / HTTPS | Envía una petición GET o HEAD; un código de estado dentro del rango esperado (por ejemplo `200-399`) cuenta como éxito. Se puede indicar una palabra clave que debe aparecer en el cuerpo de la respuesta (solo con GET) y omitir la verificación del certificado |
| TCP | Una conexión correcta a `host:puerto` cuenta como éxito |
| ICMP | Envía un ping al host. Enviar ICMP requiere permiso del sistema; sin él la comprobación falla y se muestra el motivo |

## Parámetros de comprobación

| Campo | Descripción |
| --- | --- |
| Intervalo | De 10 segundos a 1 día, 60 segundos por defecto |
| Tiempo de espera | De 1 a 60 segundos, 10 por defecto, debe ser menor que el intervalo |
| Fallos consecutivos | 2 por defecto. El destino se declara caído solo tras ese número de fallos seguidos; basta un éxito para recuperarlo |

Las comprobaciones de un mismo monitor no se solapan. "Comprobar ahora" ejecuta un monitor de inmediato. Al editar, "Probar" ejecuta una vez el contenido actual del formulario (los puntos de comprobación inmediata y de prueba solo admiten sesiones iniciadas; los tokens de API no pueden llamarlos). Por el mismo motivo, los tokens de API no pueden crear ni copiar monitores, ni cambiar su tipo, destino, método de solicitud, códigos de estado esperados, palabra clave o verificación del certificado. Sí pueden cambiar otros ajustes, como el nombre, el intervalo y las notificaciones, y activar, desactivar o eliminar monitores.

## Ajustes globales

| Ajuste | Valor por defecto | Máximo |
| --- | --- | --- |
| Comprobaciones simultáneas | 4 | 32 |
| Días de retención de muestras | 7 | 90 |
| Límite de almacenamiento | 64 MB | 1024 MB |

Se admiten hasta 200 monitores y 100 ventanas de mantenimiento. Las muestras se guardan en `uptime/` dentro del directorio de configuración. Tras un reinicio se restaura el último estado y los destinos que siguen caídos no generan una segunda alerta.

## Alertas

Los cambios de estado publican los eventos `uptime.down` y `uptime.up`, que el Centro de notificaciones envía según sus reglas: marque ambos eventos en una regla de notificación. Las notificaciones se pueden desactivar por monitor; en ese caso los cambios de estado solo se registran.

Si el Centro de notificaciones no está compilado o está desactivado, la página lo indica y los cambios de estado solo aparecen en la [cronología de incidencias](/es/docs/guide/timeline).

## Ventanas de mantenimiento

Las ventanas de mantenimiento cubren paradas planificadas y pueden aplicarse solo a algunos monitores. Hay tres programaciones:

- Única: una hora de inicio y una de fin;
- Diaria: una hora de inicio `HH:MM` (en la zona horaria de la instancia) y una duración en minutos;
- Semanal: la configuración diaria más los días de la semana.

Durante la ventana el muestreo y el registro continúan. Las muestras se marcan como en mantenimiento, no cuentan para la disponibilidad de 24 horas y no se envía ninguna alerta. Al terminar la ventana, si el estado del monitor difiere del último estado notificado (por ejemplo, sigue caído), se envía un aviso.

## Relación con la cronología de incidencias

Los detalles de un monitor enlazan con sus registros en la [cronología de incidencias](/es/docs/guide/timeline), y sus caídas y recuperaciones se integran en la cronología del objeto correspondiente.

## API

Los puntos de acceso para leer y modificar monitores y ventanas de mantenimiento figuran en la [referencia de la API](/es/docs/reference/api-reference).

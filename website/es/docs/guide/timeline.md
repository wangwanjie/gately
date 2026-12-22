# Cronología de incidencias e instancias guardadas

## Cronología de incidencias {#timeline}

Cuando algo falla, la primera pregunta es qué le ocurrió antes a ese objeto. La cronología de incidencias reúne las fuentes siguientes en un único registro cronológico por objeto. Está en la barra lateral, "Monitorización y diagnóstico → Registros", pestaña "Cronología de incidencias" (ruta `/logs/timeline`):

| Fuente | Contenido |
| --- | --- |
| Cambios de configuración | El objeto, la acción (creado, modificado, eliminado, activado, desactivado) y los nombres de los campos modificados |
| Eventos de alerta | Eventos publicados por los módulos, como alertas de rendimiento, fallos de certificados y DDNS, bloqueos de protección contra intrusiones |
| Auditoría | Inicios de sesión, cambios y accesos sensibles, véase [Auditoría e historial de configuración](/es/docs/guide/audit) |
| Registros de ejecución | Al seleccionar un módulo, el registro de ejecución de ese módulo; sin seleccionar módulo, se combinan los de todos los módulos a los que tienes acceso |
| Monitorización de disponibilidad | Caídas y recuperaciones de monitores, véase [Monitorización de disponibilidad](/es/docs/modules/uptime) |

### Identificación de objetos

Los objetos se identifican con una ruta "nombre de lista/clave estable". Por ejemplo, un sitio bajo un listener del servicio web es `listeners/<clave del listener>/sites/<clave del sitio>`. Los sitios con el mismo nombre en dos listeners se distinguen: la interfaz muestra el nombre superior y el ID. Los objetos eliminados siguen pudiendo seleccionarse para consultar su historial.

### Qué se registra

- Un cambio de configuración guarda solo el objeto, la acción y los nombres de los campos modificados, nunca sus valores, de modo que las contraseñas y los tokens no llegan a la cronología;
- Los campos de los eventos que parecen credenciales se eliminan;
- Los eventos de alta frecuencia, como los bloqueos del WAF, se registran como máximo 30 veces por tipo y minuto; el exceso solo se cuenta.

Las horas se muestran en la zona horaria de la instancia, que la página indica.

### Cómo se combinan los registros de ejecución

Por defecto, los registros de ejecución solo incluyen avisos y niveles superiores; en los filtros se puede cambiar explícitamente a «información y superiores» o «depuración y superiores». Al seleccionar un módulo se toman hasta 200 entradas de ese módulo; sin seleccionar módulo se toman hasta 50 de cada módulo con permiso de lectura. Encima de la cronología se indica cuántos módulos se consultaron realmente, el nivel mínimo, el límite por módulo y si se alcanzó ese límite, para no confundir un resultado vacío con la ausencia de problemas. Los listeners y sitios del servicio web se asocian exactamente por listener; los demás objetos se asocian por el ID estable que llevan los registros, y los registros antiguos sin ID se asocian por nombre de origen, con el aviso correspondiente en la interfaz. Cada registro de ejecución, cambio o evento tiene un enlace «Registros sin procesar» que abre los registros originales del módulo en los 2 minutos antes y después (hora absoluta, en la misma zona horaria que esta página); los cambios de configuración tienen además «Versión de configuración correspondiente», que lleva al historial de configuración y señala la versión más cercana. Los registros de auditoría y de ejecución se combinan al consultar y no se guardan dos veces.

### Permisos

| Identidad | Contenido visible |
| --- | --- |
| Administrador | Todo, incluidos los registros de auditoría y el operador e IP de origen de los cambios |
| Cuenta de solo lectura | Cambios y eventos, sin registros de auditoría ni operadores |
| Token de API | Requiere `logs:read` y solo ve los módulos que puede leer |

Los fallos de inicio de sesión en la administración, los bloqueos y otros eventos de autenticación incluyen la IP de origen y el nombre de usuario intentado, por lo que solo los ven los administradores; los fallos de inicio de sesión en los servicios de archivos (WebDAV, FTP, SMB) pertenecen a los usuarios compartidos y siguen su permiso de lectura.

### Retención

Los registros de cambios y eventos se guardan en `timeline/` dentro del directorio de configuración, divididos por día, con un máximo de 30 días y 32 MiB en total.

### Puntos de acceso

| Punto de acceso | Descripción |
| --- | --- |
| `GET /api/logs/timeline` | Consulta la cronología de un objeto |
| `GET /api/logs/timeline/objects` | Lista los objetos seleccionables |

## Instancias guardadas {#instances}

Si gestiona varias instancias de Gately, "Monitorización y diagnóstico → Instancias guardadas" (ruta `/instances`) almacena sus direcciones de administración con alias, grupo y nota. Busque y pulse Intro para abrir una en una pestaña nueva.

- Solo se guardan la dirección y el alias, nunca la cuenta, la contraseña ni el token del otro lado;
- La dirección debe ser http o https y no puede contener usuario, contraseña ni parámetros de consulta, lo que evita guardar tokens en la configuración;
- Los datos se guardan en el archivo de configuración local `instances.json`, hasta 100 entradas;
- Las cuentas de solo lectura y los tokens de lectura solo ven el esquema y el host de cada dirección; la ruta (que puede ser la entrada segura de la otra instancia) se sustituye por una máscara;
- Punto de acceso: `GET/PUT /api/instances`.

Las instancias guardadas ofrecen almacenamiento y navegación; los datos no se agregan entre instancias.

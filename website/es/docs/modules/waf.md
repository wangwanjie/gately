# Cortafuegos WAF

Un cortafuegos de aplicaciones web basado en [Coraza](https://coraza.io/) y OWASP CRS v4, que se puede asociar a los sitios de [Servicios web](/es/docs/modules/web).

## Capacidades

- Conjunto de reglas OWASP CRS v4 integrado, en el que puedes activar solo los archivos de reglas seleccionados o excluir algunos y mantener todos los demás;
- Reglas SecLang personalizadas; las compilaciones oficiales omiten el operador `@validateSchema` para ocupar menos, y una regla que lo use se señala para que la quites o la reescribas;
- Los grupos de reglas se pueden reordenar; los registros de coincidencias guardan la IP del cliente, el dominio, la ruta y el ID de regla, y se pueden filtrar por dominio, IP o palabras clave;
- Modo de bloqueo y modo de solo detección;
- Límite de inspección del cuerpo de la solicitud ajustable: al superarlo se rechaza la solicitud o se inspecciona solo la primera parte; también se puede omitir la inspección del cuerpo por ruta;
- Modo de compatibilidad con WebDAV: permite los métodos, las cabeceras y cualquier tipo de contenido de subida que usan las nubes personales y WebDAV;
- Puede usar un motor de detección SafeLine autoalojado, solo o junto con grupos de reglas;
- Varias instancias, a las que los sitios hacen referencia según necesiten.

## Referencias antes de eliminar o desactivar una instancia

Antes de eliminar o desactivar una instancia de WAF, el cuadro de confirmación enumera los sitios que la referencian (incluidos los sitios por defecto, con la indicación de si el sitio y su listener están activados). Si la instancia no existe o está desactivada, las solicitudes a esos sitios pasan directamente sin ninguna inspección. Al desactivar, el cuadro aparece solo si hay referencias. Las referencias se comprueban una vez más al confirmar; si la configuración cambió entretanto, la lista se actualiza y se pide una segunda confirmación. Las cuentas de solo lectura pueden ver las referencias mediante `GET /api/system/refs/waf/<clave de la instancia>`.

## Recomendaciones

1. En un sitio nuevo, empieza con «Solo detectar» y observa los registros durante un tiempo para confirmar que no hay falsos positivos;
2. Ante falsos positivos, excluye archivos de reglas o añade excepciones personalizadas: si falla toda una categoría (como la inyección SQL), cambia el grupo de reglas a «Todos menos los seleccionados» y selecciona su archivo (`REQUEST-942-APPLICATION-ATTACK-SQLI.conf`); si solo fallan reglas concretas, toma el ID de regla del registro y añade después del grupo CRS un grupo «SecLang personalizado» con `SecRuleRemoveById 942100`, las demás comprobaciones siguen activas;
3. Después cambia a «Bloquear».

## Prefiltro de expresiones regulares

Cada instancia tiene un interruptor «Prefiltro de expresiones regulares», activado por defecto (las instancias existentes antes de la actualización cuentan como activadas). Al activarlo, el WAF descarta primero, con palabras clave literales de las reglas, las expresiones que no pueden coincidir, y reduce la CPU de detección en torno a un 16 %.

## Solicitudes del panel de administración

Cuando el panel de administración se publica mediante proxy inverso a través de un sitio con WAF, las solicitudes con una sesión de administrador válida de esta instancia no pasan por el WAF (SafeLine incluido). Las configuraciones guardadas suelen contener rutas de archivo (como las notas que escribe la importación de nginx), HTML (páginas de error personalizadas) y scripts (despliegue de certificados), que las reglas de CRS contra recorrido de rutas, XSS e inyección de comandos bloquearían con 403. La sesión está firmada por el servidor y solo cuenta el rol de administrador; las solicitudes de cuentas de solo lectura, visitantes y paneles de otras instancias se siguen comprobando.

## Usuarios autenticados

Cuando un sitio activa «Confiar en usuarios autenticados» (consulte [Servicio web](./web)), los visitantes autenticados por la autenticación de Gately de ese sitio (autenticación web, identidades de inicio de sesión de terceros enumeradas una a una en la lista de permitidos, inicio de sesión único de usuarios compartidos, administradores admitidos por «Omitir autenticación con sesión de administración», autenticación básica verificada) omiten el WAF. Los visitantes sin sesión, las solicitudes a la propia página de inicio de sesión, las identidades de terceros permitidas mediante un comodín como `github:*`, la autenticación delegada y los enlaces compartidos se siguen comprobando.

Con Gately en dos niveles (la instancia externa solo hace WAF y la interna gestiona el inicio de sesión), cuando el sitio externo activa «Confiar en la marca de autenticación del backend» y ambas usan la misma clave, los usuarios que la instancia interna confirma como autenticados también omiten el WAF externo; consulte [Servicio web](./web).

## Orden de los grupos de reglas

Los grupos de reglas de una instancia se cargan de arriba abajo; usa los botones subir y bajar para reordenarlos. Dentro de la misma fase, las reglas anteriores se ejecutan primero:

- Las reglas de bloqueo (deny y similares) funcionan en cualquier posición;
- Las reglas con la acción `drop` también bloquean la solicitud: el sitio responde según su propio modo de denegación (403, o cierra la conexión si «Cerrar la conexión al denegar» está activado), y el bloqueo se cuenta como bloqueo de WAF y se escribe en el registro de acceso;
- Las reglas de permiso o exclusión en tiempo de ejecución (`allow`, `ctl:ruleRemoveById`, `ctl:ruleRemoveTargetById`, etc.) deben ir encima del grupo OWASP CRS, o CRS puede bloquear la solicitud antes;
- Las directivas de configuración como `SecRuleRemoveById` y `SecRuleUpdateTargetById` solo afectan a reglas ya cargadas, así que deben ir debajo del grupo CRS; encima no tienen efecto.

En las reglas personalizadas, `REQUEST_URI` es la dirección tras una decodificación de porcentajes, por lo que `/%61dmin` se compara como `/admin`. Para comparar el texto codificado (como `%2e%2e`), use `REQUEST_URI_RAW`.

## Sitios con subidas de archivos grandes

Por defecto, el WAF solo inspecciona cuerpos de solicitud de hasta 12,5 MB y rechaza las solicitudes mayores (413), por lo que las nubes personales, WebDAV y los gestores de archivos no pueden recibir archivos grandes. Puedes ajustarlo en la sección «Inspección del cuerpo de la solicitud» de la instancia:

- **Límite de inspección**: 0 significa el valor predeterminado de 12,5 MB; el máximo es 1024 MB;
- **Al superar el límite**: «Rechazar la solicitud» mantiene el comportamiento anterior; «Inspeccionar solo la primera parte» inspecciona solo la parte dentro del límite y reenvía el resto al backend sin cambios, lo adecuado para sitios con subidas grandes;
- **Compatible con WebDAV y subidas**: por defecto, OWASP CRS solo permite GET, HEAD, POST y OPTIONS, y bloquea las cabeceras `Lock-Token`, `If` y `Content-Range` y los tipos de contenido fuera de su lista permitida, por lo que los clientes WebDAV no pueden listar carpetas, subir archivos ni bloquearlos. Al activarlo se permiten PUT, DELETE, PROPFIND, PROPPATCH, MKCOL, COPY, MOVE, LOCK, UNLOCK y otros métodos, además de esas cabeceras, y se deja de restringir el tipo de contenido de las subidas; el cuerpo de PUT y de `application/octet-stream` se trata como contenido de archivo y ya no se inspecciona como parámetros de formulario. Las comprobaciones de inyección, path traversal y otros ataques siguen activas;
- **Rutas sin inspección del cuerpo**: un prefijo de ruta por línea (como `/api/upload` o `/remote.php/dav/`); en las solicitudes coincidentes se omite la inspección del cuerpo, y las cabeceras, la URL y los parámetros se siguen inspeccionando con normalidad.

Se recomienda crear una instancia aparte para las nubes personales y los sitios WebDAV: activa «Compatible con WebDAV y subidas» y elige «Inspeccionar solo la primera parte»; si hace falta, añade las rutas de subida a las rutas sin inspección. Los demás sitios siguen con los ajustes predeterminados.

curl, rclone y otros clientes envían la cabecera `Expect: 100-continue` al subir contenido de cierto tamaño, y CRS 4 la bloquea por defecto. Todas las instancias de Gately permiten esa cabecera (Gately gestiona el 100-continue por su cuenta), así que no hace falta configurar nada.

Cada petición admite hasta 5000 argumentos (parámetros de consulta, campos de formulario o valores en JSON y XML) y 1000 archivos subidos; si se superan, el WAF responde 400. Si una interfaz como una importación masiva necesita más, añada un grupo de reglas SecLang personalizado con `SecArgumentsLimit 10000` (`SecUploadFileLimit` para el número de archivos) o añada su ruta a las rutas cuyo cuerpo no se inspecciona. El tiempo de inspección crece con el número de argumentos, así que aumente el límite solo lo necesario.

## Usar SafeLine

[SafeLine](https://waf.chaitin.com/) es un firewall de aplicaciones web de Chaitin Tech que detecta ataques con un motor de análisis semántico y genera pocos falsos positivos. Gately puede enviar las solicitudes a tu motor de detección SafeLine autoalojado (safeline-detector) y permitirlas o bloquearlas según el resultado; los puntos de entrada, los certificados, la autenticación y los bloqueos siguen en Gately, así que SafeLine ya no necesita ser una capa más de proxy inverso.

1. Instala SafeLine Community Edition siguiendo su documentación oficial; el directorio de instalación predeterminado es `/data/safeline`.
2. Elige cómo conectar con el motor de detección:
   - **Socket Unix** (Gately y SafeLine en la misma máquina): el motor escucha por defecto en `/data/safeline/resources/detector/snserver.sock`, así que usa la dirección `unix:/data/safeline/resources/detector/snserver.sock`. Si Gately se ejecuta en Docker, monta el directorio `/data/safeline/resources/detector` en el contenedor de Gately y usa la ruta dentro del contenedor.
   - **TCP**: añade las dos líneas siguientes a `/data/safeline/resources/detector/detector.yml` y ejecuta `docker restart safeline-detector`. Tras pasar a TCP, el motor deja de escuchar en el socket Unix.

     ```yaml
     bind_addr: 0.0.0.0
     listen_port: 8000
     ```

     Usa como dirección la IP y el puerto del contenedor safeline-detector, por ejemplo `172.22.222.5:8000`; `docker inspect safeline-detector | grep IPAddress` muestra la IP del contenedor. Si Gately se ejecuta en una red bridge de Docker, únelo a la red de SafeLine con `docker network connect safeline-ce <nombre del contenedor de Gately>`. El motor de detección no tiene autenticación: no expongas el puerto 8000 a Internet.
3. En la instancia de WAF, activa "Usar SafeLine", introduce la dirección y pulsa "Probar conexión". Gately envía un latido y después una solicitud de inyección SQL de ejemplo para inspección; "se detectó el ataque de ejemplo" indica que el motor funciona. Este ataque de ejemplo aparece en los registros de ataques de la consola de SafeLine con origen 127.0.0.1 y dominio gately-test.invalid.
4. Haz referencia a la instancia desde un sitio del Servicio web.

Notas:

- Con SafeLine conectado, los grupos de reglas pueden quedar vacíos; si los mantienes, las solicitudes pasan primero por SafeLine y después por los grupos de reglas. En el modo "Solo detectar", los ataques detectados por SafeLine solo se registran y la solicitud continúa.
- Solicitudes bloqueadas: los navegadores ven una página de bloqueo con el ID de evento y los demás clientes reciben el mismo JSON que los plugins oficiales de SafeLine (con `event_id`). El código de estado es el que indica el motor, normalmente 403. Los bloqueos cuentan en los registros de acceso (`deny=waf`), las estadísticas del sitio y los eventos de bloqueo del WAF, y el preajuste "Bloqueos del WAF" de la Protección contra intrusiones también se aplica.
- Los ataques también quedan registrados en la consola de SafeLine y se pueden buscar por ID de evento; estos registros no pertenecen a ningún sitio de SafeLine.
- Por defecto se envían a inspección hasta 1024 KB del cuerpo de la solicitud; el resto no se inspecciona y se reenvía al backend sin cambios. "Rutas sin inspección del cuerpo" y "Compatible con WebDAV y subidas" también se aplican a SafeLine; los cuerpos gRPC sobre HTTP/2 de longitud desconocida no se inspeccionan.
- El tiempo de espera de detección es de 1 segundo por defecto. Si el motor no está disponible (fallo de conexión o tiempo agotado), las solicitudes se permiten por defecto, la instancia muestra "SafeLine caído" y se registra un error; con "Rechazar solicitudes" esas solicitudes reciben 503. Justo después de arrancar, el motor puede devolver resultados no reconocidos durante unos segundos, que se tratan igual.
- Solo se inspeccionan las solicitudes; las respuestas no se envían a SafeLine.

## Pruebas

El WAF se prueba con cargas de ataque reales, que cubren el bloqueo de path traversal y ataques similares.

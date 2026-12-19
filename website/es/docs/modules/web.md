# Servicios web

Sirve proxy inverso, redirecciones, archivos estáticos y texto fijo por dominio. Es el punto de entrada web unificado de Gately. Ubicación en el menú: barra lateral «Web → Servicios web».

## Sitio rápido {#quick-site}

«Sitio rápido» en la cabecera de la página (también en la página vacía cuando no hay listeners) crea un sitio de proxy inverso en tres pasos, sin necesidad de conocer antes la relación entre listeners y sitios:

1. Dominio: el dominio que se escribe en el navegador; admite `*.example.com`.
2. Dirección del backend: sin protocolo se usa `http://`, o `https://` para el puerto 443. «Probar» hace una única conexión TCP o una única petición HEAD que no sigue redirecciones y muestra si el backend es accesible y su código de estado; si el backend usa un certificado autofirmado, se marca automáticamente «Omitir la verificación del certificado del backend». Las plantillas de aplicaciones habituales (Home Assistant, Jellyfin, Emby, Vaultwarden, Nextcloud, Immich, Proxmox VE, Synology DSM, fnOS) rellenan el puerto y las opciones recomendadas, como tiempos de inactividad de visitantes más largos para aplicaciones de medios y fotos y la verificación del certificado del backend omitida para Proxmox y DSM, y explican qué falta por configurar en la propia aplicación. WebSocket se reenvía automáticamente.
3. HTTP o HTTPS: por defecto se reutiliza un listener existente con el mismo protocolo en el puerto 443 o 80; también se puede elegir otro listener o crear uno nuevo (con puerto personalizado). Un nuevo listener HTTPS recibe además el puerto HTTP 80, que redirige a HTTPS, cuando el puerto 80 está libre. Con HTTPS se usa un certificado existente que cubra el dominio; si no lo hay, elige validación DNS (proveedor y credenciales, con el enlace «Obtener credenciales») o validación HTTP e indica el correo de la cuenta ACME (se rellena con el correo predeterminado de los ajustes de renovación del módulo de certificados). Tras publicar, el certificado se solicita en segundo plano y el último paso enlaza con la página de certificados para seguir el progreso.

El último paso muestra la dirección en la que se puede hacer clic y qué hacer si el dominio aún no apunta a este dispositivo (registro DNS, DNS dinámico, archivo hosts local). Después se pueden editar en la lista, como siempre, todas las opciones del sitio.

## Estructura: listeners, sitios y sitio por defecto

La configuración tiene tres niveles:

1. Listener: un puerto de escucha. Sus campos incluyen la red (`tcp` doble pila, `tcp4`, `tcp6`), la dirección de escucha (vacía para todas las direcciones), el puerto, el interruptor de HTTPS, la versión mínima de TLS (1.0 / 1.1 / 1.2 / 1.3) y si acepta el protocolo PROXY.
2. Sitio: un sitio dentro de un listener, que se selecciona por dominio. Los dominios pueden ser un dominio exacto, `*.example.com` (coincide con subdominios de cualquier profundidad), `api-*.example.com` (un `*` dentro de la primera etiqueta coincide con cero o más caracteres de esa etiqueta y se queda dentro de ella; también puede ir en una etiqueta posterior, como `a.api-*.example.com`), `audiobook.*.example.com` (un `*` como etiqueta completa en medio coincide con exactamente una etiqueta), `audiobook.*` (un `*` como etiqueta completa al final coincide con una o más etiquetas finales, como `audiobook.example.com` o `audiobook.home.lan`) o `*` (coincide con todo); cada dominio admite un solo `*`. La prioridad de coincidencia es dominio exacto, comodín y después `*`. Si coinciden varios comodines, gana la regla más larga; con reglas de igual longitud, gana el sitio que aparece primero en la lista. Estas formas de comodín también funcionan con importaciones, edición por lotes y la variable de redirección `{1}`. Los sitios HTTPS necesitan un certificado que cubra los nombres reales, como `*.example.com` (con `audiobook.*` el sufijo varía, así que el certificado se elige por cada nombre visitado); las autoridades de certificación solo emiten comodines con la forma `*.example.com`. Como `audiobook.*` también coincide con nombres que cualquiera puede registrar (por ejemplo `audiobook.attacker.com`), las direcciones de retorno del inicio de sesión de terceros, los orígenes CORS con credenciales y las sondas de acceso por knock no tratan esos nombres como propios del sitio; use un dominio con sufijo fijo cuando necesite estas funciones.
3. Sitio por defecto: se usa cuando ningún sitio coincide. Si no está activado, se devuelve un 404. El sitio por defecto también puede ser de tipo «Cerrar conexión», para que las peticiones a dominios desconocidos no reciban ninguna respuesta. Una vez configurado, el sitio por defecto aparece al final de la lista de sitios; si aún no está configurado, haz clic en «Configurar sitio por defecto» en la tarjeta del listener para configurarlo.

Al guardar un cambio en un sitio o en el sitio por defecto, la lista de sitios se sustituye en caliente: el listener sigue funcionando, las conexiones abiertas (incluido WebSocket) se mantienen y cada sitio conserva sus estadísticas. Si la nueva configuración no es válida, los sitios anteriores siguen sirviendo. Cambiar los ajustes propios del listener (red, dirección, puerto, HTTPS, TLS mínimo, HTTP/3, protocolo PROXY) reinicia ese listener.

Cada dominio exacto de la lista de sitios es una URL completa en la que se puede hacer clic y que se abre en una pestaña nueva, con un botón al lado que copia la URL; los dominios comodín (`*.example.com`, `*`) siguen mostrándose como texto. La URL se deduce del listener: `https` si HTTPS está activado y `http` si no, con el puerto del listener, omitiendo puertos por defecto como 443 y 80, por ejemplo `https://example.com:8443`. Cuando el puerto de acceso del listener está vacío y una regla activada de Enrutamiento por protocolo o Reenvío de puertos reenvía a este listener, los enlaces de los sitios usan automáticamente el puerto de entrada (de escucha) de la regla, por ejemplo 443 para un listener en 8443 al que Enrutamiento por protocolo entrega desde 443. La dirección de destino de la regla debe llegar al listener: una dirección de loopback o no especificada para un listener en todas las direcciones, y la misma dirección para un listener en una dirección concreta. Enrutamiento por protocolo se evalúa por dominio en el mismo orden con que enruta (dominio exacto, luego el comodín más específico, luego `*` y luego el destino predeterminado), omitiendo las rutas desactivadas y las que solo aceptan ALPN ajenos al navegador como `acme-tls/1`; las reglas de Reenvío de puertos que solo reenvían UDP no cuentan; los rangos de puertos se corresponden uno a uno; gana la primera regla activada que coincide. La cabecera del listener muestra el puerto detectado y la regla de la que procede, y el campo **Dirección de acceso** lo usa como texto de ejemplo; un puerto de acceso indicado a mano sigue teniendo prioridad. Cuando los visitantes llegan a través de una asignación de puertos del router, frp o una CDN (o una regla reenvía a una dirección de la LAN de este equipo), el esquema o el puerto públicos pueden ser distintos; indíquelos en la **Dirección de acceso** del listener (por ejemplo https y 443 cuando una CDN obtiene el contenido por http en 8080). La dirección de acceso solo sirve para los enlaces y cambiarla no reinicia el listener. Al guardar, los dominios se almacenan tal como los envían los navegadores: en minúsculas, IPv6 sin corchetes y los dominios internacionalizados en punycode (`中文.com` se guarda como `xn--fiq228c.com`); se rechazan los valores que nunca pueden coincidir, como los que llevan puerto, ruta o `@`. Las importaciones desde Lucky o nginx solo omiten los dominios no válidos y lo indican.

En los listeners con HTTPS, las filas de sitio muestran el certificado con el que coincide cada dominio (con la misma coincidencia que el handshake TLS y el autodiagnóstico) y los días que le quedan, con un aviso si caduca en 14 días o ya caducó. Los dominios sin certificado quedan marcados; «Obtener certificado» abre el formulario de nuevo certificado de la página SSL con esos dominios ya rellenados.

Un sitio puede tener un «Grupo» (hasta 64 caracteres; el sitio por defecto no se puede agrupar). Bajo cada listener, la lista muestra los grupos como secciones plegables: los grupos aparecen en el orden en que se encuentran por primera vez, los sitios sin grupo van a continuación y el sitio por defecto queda siempre al final. El estado plegado de cada grupo se guarda en el navegador. Pulsa «Ordenar y lotes» para entrar en el modo de ordenación, donde puedes subir y bajar sitios, arrastrarlos dentro de su grupo, mover grupos enteros y reordenar los listeners. El orden solo afecta a la lista: la coincidencia de dominios sigue la prioridad anterior sea cual sea el orden de los sitios, y al guardar el nuevo orden la lista de sitios se sustituye en caliente sin cortar conexiones. El cuadro de búsqueda de la parte superior de la página filtra los sitios por dominio, nombre, grupo, backend o nota; durante la búsqueda, las tarjetas de listener plegadas se despliegan automáticamente.

En el modo de orden también puede marcar varios sitios (la casilla del encabezado de un grupo selecciona el grupo entero). Al arrastrar cualquier sitio marcado se mueven todos, y al soltarlos sobre un sitio o el encabezado de otro grupo pasan a ese grupo. La barra de herramientas mueve de una vez los sitios marcados a un grupo, o los saca de su grupo si deja el nombre vacío; los sitios marcados de distintos listeners se guardan por listener.

Pase el ratón por el encabezado de un grupo y pulse el lápiz para renombrarlo: todos sus elementos pasan al nuevo nombre y conservan su posición y orden. Si elige un nombre ya usado, tras confirmar se fusionan los dos grupos.

### Mover sitios {#move-sites}

Un sitio se puede mover a otro listener con toda su configuración:

- Al editar un sitio, cambia **Listener**; al guardar se guardan primero los cambios y luego se mueve el sitio. Al añadir un sitio, este campo elige en qué listener se crea.
- En el modo de orden, marca sitios (también de varios listeners), pulsa **Mover a listener** en la barra de herramientas y elige el listener y el grupo de destino (por defecto cada sitio conserva su grupo). Los sitios se colocan al final del listener de destino o al final del grupo elegido; los que ya están en el listener de destino no cambian.
- En el modo de orden, arrastra sitios encima o debajo de un sitio de otro listener para insertarlos ahí y unirlos a su grupo, o sobre el título de un grupo para ponerlos al final de ese grupo. Al arrastrar, los listeners sin sitios normales muestran una zona para soltar. Al soltar se pide confirmación.

Cada movimiento es una sola petición: el listener de origen y el de destino se recargan una vez cada uno y su lista de sitios se reemplaza en el sitio, de modo que las conexiones a otros sitios siguen abiertas. Si el listener de destino ya tiene un sitio con el mismo dominio, el movimiento se rechaza y no se modifica ningún listener; el sitio predeterminado pertenece a su listener y no se puede mover. Si la clave de un sitio ya está ocupada en el listener de destino, recibe una clave nueva, y las reglas de alerta de la monitorización de rendimiento que lo referencian se actualizan. Las sesiones están aisladas por listener y sitio, así que los visitantes con sesión iniciada deberán volver a iniciarla tras el movimiento; los contadores de uso de los enlaces compartidos se trasladan con el sitio, por lo que un enlace limitado no vuelve a ser utilizable; las estadísticas y conexiones en vivo del sitio empiezan de cero. Al mover un sitio con inicio de sesión de un listener HTTPS a uno HTTP sin cifrar se avisa de que las contraseñas y cookies de sesión se enviarán en texto plano.

### Operaciones en lote

Al marcar sitios en el modo de ordenación (también de distintos listeners), la barra de herramientas ofrece las operaciones en lote siguientes. Cada operación se envía de una vez: solo se guarda cuando todos los sitios superan la validación, y si alguno falla no se modifica nada y se indica qué sitio ha fallado. Cada listener afectado se recarga una sola vez y sustituye su lista de sitios en caliente, sin cortar conexiones.

- **Activar / Desactivar**: los sitios que ya están en el estado deseado no cambian.
- **Eliminar**: elimina los sitios marcados tras confirmar; el sitio por defecto no se puede eliminar.
- **Dominios en lote**:
  - Añadir dominios: uno por línea (también separados por comas); los dominios que el sitio ya tiene se omiten y los nuevos se añaden al final;
  - Quitar dominios: se comparan por dominio completo; los dominios que el sitio no tiene se ignoran, y un sitio no puede quedarse sin dominios;
  - Reemplazar dominio principal: cambia el sufijo de dominio por uno nuevo. Se reemplazan el dominio original y sus subdominios (incluido el comodín `*.dominio-original`); por ejemplo, al cambiar `old.com` por `new.com`, `www.old.com` pasa a ser `www.new.com`. Los dominios duplicados tras el reemplazo se fusionan, y los sitios que no coinciden quedan igual.

  Un dominio recién añadido se rechaza si aparece en varios sitios del mismo listener, ya que dentro de un listener solo el primer sitio puede coincidir con él; listeners distintos pueden usar el mismo dominio.
- **Opciones en lote**: activa o desactiva en lote Compresión, Registro de acceso, CORS, Cabeceras reenviadas y Cerrar la conexión al denegar, y asigna o quita el WAF. Los elementos que se dejan en «No cambiar» conservan la configuración propia de cada sitio. Los ajustes que afectan al acceso, como la autenticación, el control de acceso o las direcciones de backend, se cambian sitio por sitio.
- **Mover a listener**: mueve los sitios marcados a otro listener, consulta [Mover sitios](#move-sites).

El endpoint correspondiente es `POST /api/webservice/sites/batch`, con el cuerpo `{"sites": [{"listener": "clave del listener", "site": "clave del sitio"}], "action": "...", ...}`. `action` es `enable`, `disable`, `delete`, `addDomains`, `removeDomains` (con `domains`), `replaceDomain` (con `from` y `to`) o `set` (con `options`, que solo acepta los campos de opciones anteriores). La respuesta indica cuántos sitios se modificaron y cuántos no necesitaban cambios. Una petición admite hasta 500 sitios y 100 dominios. Los listeners también admiten los endpoints genéricos `PUT /api/webservice/listeners-enable` y `POST /api/webservice/listeners-delete`. Con `move`, `move` indica el destino, por ejemplo `{"listener": "clave del listener de destino"}`, y opcionalmente `group` (grupo donde poner los sitios; una cadena vacía significa sin grupo, omitirlo conserva el grupo de cada sitio) o `before` / `after` (clave de un sitio del listener de destino antes o después del cual insertar, uniéndose a su grupo). `moved` en la respuesta enumera la clave de cada sitio antes y después del movimiento.

## Tipos de sitio

| Tipo | Descripción |
| --- | --- |
| Proxy inverso | Reenvía a uno o varios backends. Las direcciones de backend tienen la forma `http(s)://host:port` y se admite WebSocket |
| Redirección | Redirige a una URL completa con código de estado 301 / 302 / 307 / 308 (por defecto 302), conservando opcionalmente la ruta y la cadena de consulta originales. La URL puede contener `{host}`, que se sustituye por el dominio que usó el visitante: `https://{host}` con «Conservar ruta y consulta» envía todas las peticiones HTTP a HTTPS en el mismo dominio. También admite variables como `{path}`, `{1}` y `{STUN_NombreRegla_PORT}`; consulta [Variables de redirección](#redirect-vars). |
| Archivos estáticos | El directorio debe ser una ruta absoluta. Con «Listado de directorios» desactivado, una petición a un directorio solo devuelve respuesta si existe `index.html`. «URL sin extensión» prueba `ruta.html` y `ruta/index.html` cuando falta un archivo (para VitePress y generadores similares, como `try_files $uri $uri.html $uri/index.html` de nginx). «Respaldo para aplicaciones de una página» devuelve el `index.html` de la raíz con estado 200 cuando falta el archivo y la URL no es un recurso estático habitual (las rutas de front-end con punto, como `/u/john.doe`, también recurren al respaldo) (Vue, React y otras SPA, como `try_files $uri /index.html` de nginx); los scripts, estilos, imágenes, fuentes y otros recursos estáticos ausentes, como `/app.js` o `/logo.png`, siguen devolviendo 404, y la respuesta de respaldo conserva la cabecera `Cache-Control` propia del sitio si la tiene, si no usa `no-cache`. «Página 404» es una ruta dentro del directorio, como `404.html`, que se devuelve con estado 404; no puede ser el directorio de configuración de Gately ni un directorio dentro de él; un directorio que lo contenga (por ejemplo, un volumen de datos completo) sí se puede usar y el directorio de configuración se oculta automáticamente |
| Panel de navegación | Muestra un panel de la biblioteca de [paneles de navegación](#nav-panel): los enlaces a tus servicios agrupados en una página; los visitantes de la LAN reciben las direcciones LAN automáticamente |
| Texto fijo | Contenido personalizado, `Content-Type` (por defecto `text/plain; charset=utf-8`) y código de estado (100-599, por defecto 200) |
| Cerrar conexión | No envía nada y cierra la conexión, como `return 444` de nginx. Se usa sobre todo como sitio por defecto para que las peticiones que escanean dominios desconocidos no reciban respuesta; el registro de acceso las anota como 444; no pasa por la autenticación, el control de acceso, el WAF ni las reescrituras, así que el resto de ajustes del sitio no tiene efecto |

Los sitios de cualquier tipo pueden definir un registro de acceso, orígenes cruzados (CORS), cabeceras de petición y respuesta personalizadas (un `Clave: Valor` por línea; un Valor vacío elimina esa cabecera) y pueden hacer referencia a una instancia de [Cortafuegos WAF](/es/docs/modules/waf) (si la instancia no existe o está desactivada, las peticiones pasan sin filtrar). Consulta [Cabeceras de petición y de respuesta](#headers) para ver cómo se editan las cabeceras de petición, las de respuesta y el Content-Type.

Con los orígenes cruzados activados, Gately devuelve el `Origin` de la petición en `Access-Control-Allow-Origin` y permite credenciales. Cuando el sitio restringe quién puede visitarlo (autenticación básica, autenticación web, autenticación reenviada, reenvío de las cookies de inicio de sesión de Gately, confianza en la marca de autenticación del backend, lista de IP permitidas en el sitio o en una regla de ruta, o requisito de knock), solo se aceptan como origen los dominios del propio sitio, de modo que otras páginas no pueden leer el sitio aprovechando la sesión o la red del visitante; el resto de sitios aceptan cualquier origen.

Las entradas del registro de acceso guardan la IP del cliente, el método, el dominio y la ruta, el código de estado, la duración y el nombre del sitio, seguidos del Referer y el User-Agent en formato nginx (`-` si faltan), de modo que los distintos dispositivos detrás de una misma IP pública se distinguen por el User-Agent. El registro se puede filtrar por sitio, código de estado, IP de origen y más; consulte [ver y filtrar los registros de ejecución](/es/docs/guide/configuration#log-filter).

### Variables de redirección {#redirect-vars}

El destino de un sitio de redirección puede usar las siguientes variables:

| Variable | Significado |
| --- | --- |
| `{host}` | Dominio solicitado por el visitante, sin puerto; una dirección IPv6 conserva los corchetes, p. ej. `[2001:db8::1]` |
| `{port}` | Puerto por el que llegó la solicitud |
| `{hostAndPort}` | Dominio y puerto, igual que el Host de la solicitud |
| `{path}` / `{PATH}` | Ruta de la solicitud; `{PATH}` sin la `/` inicial |
| `{args}` / `{Args}` | Cadena de consulta; `{args}` incluye el `?` inicial (vacía si no hay consulta), `{Args}` no |
| `{domainPartN}` / `{pathPartN}` | La parte N del dominio (separado por `.`) o de la ruta (separada por `/`), contando desde 1 |
| `{ClientIP}` / `{RemoteIP}` | IP del cliente |
| `{time}` | Hora actual con el formato `2006-01-02 15:04:05`, con el espacio escrito como `%20` (`2006-01-02%2015:04:05`) para que la dirección de destino sea una URL válida |
| `{1}` | La parte que coincide con `*` en un dominio del sitio como `*.example.com`; vacía si coincidió un dominio exacto, el dominio completo si coincidió `*` o el sitio predeterminado |
| `{STUN_NombreRegla_PORT}` / `{STUN_NombreRegla_IP}` / `{STUN_NombreRegla_ADDR}` | Puerto, IP e `IP:puerto` públicos actuales de una regla de [Travesía STUN](/es/docs/modules/stun); el nombre es el que aparece en la lista y puede contener guiones bajos |

- Con «Conservar ruta» activado, si el destino contiene `{path}`, `{PATH}` o `{pathPartN}` ya no se añade la ruta original, y si contiene `{args}`, `{Args}` o su propia cadena de consulta ya no se añade la consulta original; la otra parte se sigue añadiendo;
- Cuando cambia el puerto STUN no hay que editar el sitio: la siguiente solicitud va al puerto nuevo. Si la regla referenciada no existe, está desactivada, aún no ha completado la travesía o está reintentando, el sitio devuelve 503 y el registro de ejecución indica el motivo;
- Si tras sustituir las variables el destino no tiene host (por ejemplo, `{1}` queda vacío porque coincidió un dominio exacto y el destino es solo `https://{1}`), el sitio devuelve 503; si el host del visitante contiene caracteres que nunca aparecen en un dominio, como `&`, `=`, `/` o `@`, devuelve 400 y no lo inserta en el destino; cuando el destino usa `{host}`, `{hostAndPort}`, `{1}` o `{domainPartN}`, las peticiones sin cabecera Host (sondeos HTTP/1.0, etc.) también reciben 400;
- Los dominios del sitio admiten un solo `*`, por lo que solo existe `{1}`;
- Los destinos de redirección de las reglas de reescritura de rutas siguen admitiendo solo `{host}`; un `{xxx}` desconocido se conserva tal cual.

Ejemplo: la CDN de Cloudflare envía `*.example.com` al puerto 2053 de este equipo, y ese escucha tiene un sitio de redirección para `*.example.com` con el destino `https://{1}.v4.example.com:{STUN_web_PORT}{path}{args}`. Visitar `zly.example.com/a?b=1` redirige a `https://zly.v4.example.com:<puerto STUN>/a?b=1`; la regla STUN web reenvía a otro escucha, donde se crean sitios de proxy inverso para los dominios bajo `*.v4.example.com`.

### Variables del texto fijo y de las cabeceras de petición {#text-vars}

El contenido y las cabeceras de respuesta de los sitios de texto fijo, y las cabeceras de petición de los sitios de proxy inverso (incluidas las reglas de ruta), admiten las mismas variables que las [variables de redirección](#redirect-vars), sustituidas en cada petición. Por ejemplo, la cabecera `X-Tenant: {1}` entrega al backend el subdominio cubierto por el dominio comodín `*.app.example.com`.

- La dirección del backend del proxy inverso es fija y no admite variables: dejar que un fragmento del dominio elija el backend permitiría a cualquier visitante señalar un destino de conexión interno, y las comprobaciones de salud y el balanceo necesitan direcciones conocidas de antemano. Para enviar cada subdominio a un backend distinto, cree un sitio por subdominio o use reglas de ruta;
- El contenido del texto fijo escapa los valores según el Content-Type: `text/html`, XML y SVG escapan `< > & " '`, JSON escapa para usarse dentro de una cadena y los demás tipos se escriben tal cual;
- Si una regla STUN referenciada aún no tiene dirección pública, el texto fijo devuelve 503 y la línea de cabecera de petición se omite; un dominio de visitante con caracteres no válidos devuelve 400 en el texto fijo, con el estilo de la pestaña [Página de error](#error-pages) del sitio;
- Los `{xxx}` desconocidos y los números desde `{2}` se conservan tal cual, así que regex de JS como `a{2}` y el contenido JSON no se ven afectados.

### Opciones del proxy inverso {#proxy-options}

Son las «Opciones» de la pestaña «Básico» del editor de sitios. El icono de interrogación junto a ellas muestra una explicación breve en la interfaz y enlaza con esta sección.

| Opción | Qué hace | Cuándo activarla |
| --- | --- | --- |
| Omitir verificación del certificado del backend | No verifica el certificado al conectar con un backend HTTPS | El backend usa un certificado autofirmado o caducado, como el puerto https de un NAS o del panel de un router. Ya no se puede confirmar la identidad del backend, así que úsala solo con backends de la red local |
| Usar la dirección del backend como Host | Cambia la cabecera Host enviada al backend por la dirección del backend; desactivada (por defecto) se conserva el Host de la petición del visitante | El backend solo acepta su propia dirección, p. ej. devuelve 400 / 403, redirige a una dirección errónea o indica que el Host no coincide; suele hacer falta con sitios públicos o CDN. Mantenla desactivada si el backend separa sitios por dominio o genera enlaces con el dominio visitado |
| Desactivar reutilización de conexiones | Abre una conexión nueva con el backend en cada petición (Keep-Alive desactivado) | El backend a veces reinicia conexiones, las peticiones se quedan colgadas o no admite conexiones persistentes. Añade algo de latencia; normalmente mantenla desactivada |
| Añadir X-Forwarded-* | Escribe `X-Forwarded-For` / `X-Forwarded-Proto` / `X-Forwarded-Host` / `X-Forwarded-Port` y `X-Real-IP` para indicar al backend la IP real, el protocolo original, el dominio y el puerto del visitante; el puerto de origen del visitante se escribe en `X-Real-Port` y `X-Forwarded-For-Port` (`X-Forwarded-Port` es el puerto que usó el visitante para llegar a Gately) | El backend registra IP reales o necesita saber que fuera se usa HTTPS para generar enlaces correctos (si no, puede volver a http o entrar en un bucle tras iniciar sesión). Recomendada para la mayoría de aplicaciones |
| Enviar PROXY v2 al backend | Antepone a la conexión TCP una cabecera del protocolo PROXY v2 para pasar la IP real del cliente. Al activarla, cada solicitud abre una conexión nueva y no se usa HTTP/2 hacia el backend. Si el backend es Gately, activa la recepción del protocolo PROXY en su escucha y añade este equipo a sus orígenes PROXY de confianza. | El backend no lee cabeceras HTTP pero admite el protocolo PROXY, como otro Gately, haproxy o nginx con `proxy_protocol`. Si el backend no está configurado para aceptarla, todas las peticiones fallan; si dudas, déjala desactivada |
| Usar el dominio visitado como SNI | Solo backends HTTPS: envía en el handshake el dominio que usó el visitante y verifica el certificado con él, como nginx `proxy_ssl_server_name on; proxy_ssl_name $host` | El backend elige certificado o enrutamiento por dominio en un mismo puerto, como frp `vhost_https` o un nginx con varios sitios HTTPS. Cada backend tiene su propio pool de conexiones, que nunca se reutilizan entre dominios |
| HTTP/2 sin cifrar (h2c) para backends http:// | Solo backends http://: se conecta al backend con HTTP/2 sin cifrar (h2c); el streaming gRPC y los trailers pasan sin cambios y muchos visitantes comparten una conexión con el backend. Se aplica a todos los backends http:// del sitio, incluidos los de backends por ruta y por usuario; las solicitudes de actualización de protocolo, como WebSocket, pasan automáticamente por una conexión HTTP/1.1. Los backends HTTPS negocian HTTP/2 automáticamente y las comprobaciones de estado también usan h2c | El backend es un servicio gRPC que solo habla h2c, como NetBird gestión/señalización (el relay WebSocket en el mismo puerto también funciona) o un xray solo gRPC. Si el backend no admite h2c, las solicitudes devuelven 502 |
| Conectar a los backends mediante un proxy | Dirección que empieza por `http://`, `https://` o `socks5://` (`socks5h://`), opcionalmente con `usuario:contraseña@`; vacío = directo; `update` usa el proxy de actualización de la página Acerca de. Los proxys HTTP y HTTPS usan un túnel CONNECT y el proxy resuelve los nombres de dominio. Todos los backends del sitio (incluidos los de ruta y de usuario) y las comprobaciones de estado pasan por él; la IP del visitante y la cabecera PROXY no cambian | El backend solo es accesible a través de un proxy, por ejemplo al hacer proxy inverso de un sitio extranjero (`https://www.google.com`) al que este equipo no llega directamente. Los visitantes reciben 502 si el proxy no responde o falla la autenticación |
| Reenviar las cookies de inicio de sesión de Gately | Pasa sin cambios al backend las cookies de inicio de sesión propias de Gately (inicio de sesión único `gately_sso`, sesión del sitio, nonce del inicio de sesión de terceros); desactivado (por defecto) no se envían al backend para no filtrar credenciales. Las cookies de inicio de sesión de la propia interfaz de administración (`gately_token` y otras) no dependen de esta opción: solo se reenvían a sitios que hacen de proxy inverso hacia el puerto de escucha de la interfaz de administración de esta instancia, y ningún otro backend ni servicio de autenticación reenviada las recibe. Solo se quitan las cookies de administración que esta instancia emitió y sigue aceptando: cuando el backend es otro Gately, las cookies del mismo nombre que el navegador envía para ese dominio las emitió el backend y se reenvían. Con esta opción activada, una `gately_admin` que esta instancia no puede verificar (la credencial de «Omitir autenticación con sesión de administración» del Gately backend) también se reenvía tal cual, para que el Gately interior de un despliegue de dos capas pueda usar esa opción; una `gately_admin` emitida por esta instancia nunca se reenvía. | El backend es otro Gately que se encarga de la autenticación y este sitio no tiene ninguna. Por ejemplo, un Gately público que solo hace WAF y control de acceso y hace de proxy hacia un Gately de la LAN, que gestiona la autenticación web y el inicio de sesión único. No disponible mientras este sitio tenga autenticación; úsalo solo si el backend es tu propio Gately |
| Reenviar las cookies de administración | Pasa sin cambios al backend las cookies de administración de esta instancia (sesión `gately_token`, marca de entrada segura `gately_entry`, nonce de inicio de sesión de terceros). Por defecto solo se reenvían cuando la dirección del backend es el panel de administración de esta instancia (o uno de sus listeners web); a cualquier otro backend se le eliminan. | Actívelo cuando el sitio llega al panel de esta instancia a través de otro programa, por ejemplo sitio de dominio → SafeLine → panel de Gately: si no, el panel no recibe la marca ni la sesión y sigue pidiendo la entrada segura o un inicio de sesión. Úselo solo cuando toda la cadena termine en su propio panel de Gately: una aplicación ordinaria que reciba estas cookies podría reutilizar la sesión del administrador |

Combinaciones habituales:

- Proxy hacia una aplicación web de la red local (p. ej. `http://192.168.1.10:5000`): activa solo «Añadir X-Forwarded-*»;
- El backend es una dirección https con certificado autofirmado: activa también «Omitir verificación del certificado del backend»;
- Proxy hacia un sitio público o un servicio de terceros: activa «Usar la dirección del backend como Host»;
- Delante del backend hay un servicio que enruta por SNI (p. ej. frp `vhost_https`): activa «Usar el dominio visitado como SNI».
- El backend es un servicio gRPC en un puerto en claro (p. ej. NetBird): activa «HTTP/2 sin cifrar (h2c) para backends http://» y usa el modo TCP en la comprobación de estado.
- Un dominio sirve páginas web y gRPC (por ejemplo un NetBird autoalojado): use el dashboard como backend del sitio (p. ej. `http://127.0.0.1:8080`, solo HTTP/1.1) y deje h2c del sitio desactivado; en «Backends por ruta» añada las seis rutas `/signalexchange.SignalExchange/`, `/management.ManagementService/`, `/api`, `/oauth2`, `/relay` y `/ws-proxy`, todas hacia el servidor combinado (p. ej. `http://127.0.0.1:8081`), y ponga «h2c para esta ruta» en Activado en las dos rutas gRPC.
- Gately público solo para WAF y Gately de la LAN a cargo del inicio de sesión: sin autenticación en el sitio público, activa «Reenviar las cookies de inicio de sesión de Gately» y, si necesitas la IP real, también «Enviar PROXY v2 al backend», con el Gately de la LAN aceptando el protocolo PROXY y confiando en el Gately público.

Cuando el visitante usa HTTPS y el backend redirige (`Location`) a una dirección absoluta `http://` del mismo dominio y puerto, Gately la cambia a `https://` antes de pasarla al navegador, como `proxy_redirect http:// https://` de nginx. Así, los backends que no leen `X-Forwarded-Proto` (como aplicaciones Spring Boot / Tomcat sin el manejo de cabeceras reenviadas) siguen en HTTPS tras los callbacks de inicio de sesión y redirecciones similares; las redirecciones a otros dominios o puertos se pasan sin cambios.

### Cabeceras de petición y de respuesta {#headers}

Se configuran en la pestaña «Cabeceras» del editor de sitios. Las cabeceras de petición se envían al backend y solo se aplican a sitios de proxy inverso; las de respuesta se devuelven al cliente y se aplican a sitios de cualquier tipo.

- Edición por filas: al hacer clic en el campo del nombre se listan las cabeceras habituales y su uso; al elegir una se rellena un valor habitual, y el campo de valor ofrece otros valores habituales. Ambos campos admiten también texto libre. Un valor vacío elimina la cabecera, y una línea `Key: Value` pegada en el campo del nombre se separa automáticamente;
- «Añadir cabeceras de seguridad comunes» añade `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN` y `Referrer-Policy: strict-origin-when-cross-origin`, sin duplicar las que ya existen;
- El «Modo texto» permite pegar varias líneas `Key: Value` de una vez; el contenido se conserva al volver a la edición por filas;
- Las cabeceras de petición adicionales de cada ruta en «Backends por ruta» se editan igual y se aplican después de las del sitio; con el mismo nombre prevalece la de la ruta.

Cada fila recibe información al instante. El rojo indica que el guardado fallará o la cabecera no surtirá efecto, como un nombre ausente, un nombre con espacios, dos puntos u otros caracteres no válidos, o la falta de dos puntos en el modo texto. El naranja indica que se puede guardar pero el resultado quizá no sea el esperado:

- `Host` definido como cabecera de petición no tiene efecto; para reescribirlo, activa «Usar la dirección del backend como Host»;
- Un valor fijo en `X-Forwarded-For` o `X-Real-IP` sobrescribe la IP real del cliente; para pasarla, activa «Añadir X-Forwarded-*»;
- `Content-Length`, `Connection`, `Transfer-Encoding` y similares los gestiona la conexión; definirlos a mano se ignora o rompe la transferencia;
- Los valores se envían tal cual y no se admiten variables de nginx como `$host`; los marcadores como `<token>` de los valores sugeridos deben sustituirse;
- Las cabeceras con el mismo nombre se aplican en orden y prevalece la última.

En los sitios de «Texto fijo», el `Content-Type` se elige entre los tipos habituales o se escribe a mano. La interfaz comprueba el formato `tipo/subtipo; parámetro=valor`, avisa de que un `text/*` sin `charset` puede mostrar mal el texto no inglés y usa `text/plain; charset=utf-8` si se deja vacío.

### robots.txt e icono del sitio {#site-files}

Se configura debajo de las cabeceras en el diálogo de edición del sitio y vale para todos los tipos de sitio salvo «Cerrar conexión».

- **robots.txt**: «Sin cambios» deja lo que sirva el sitio; «Bloquear rastreadores» hace que Gately responda `User-agent: *` / `Disallow: /`; «Personalizado» admite el contenido completo (hasta 16 KB).
- **Icono del sitio**: sube una imagen y Gately responde `/favicon.ico` por sí mismo, sustituyendo el archivo del mismo nombre del backend. Útil para sitios que no pueden cambiar su icono. PNG, ICO, JPEG, GIF, WebP y SVG de hasta 64 KB (los mapas de bits se reducen a 128 píxeles como máximo al subirlos). Los iconos a los que apunta una página con `<link rel="icon">` no se ven afectados.

Ambos archivos responden solo a `GET` y `HEAD` en la ruta exacta, nunca llegan al backend y no exigen inicio de sesión (los rastreadores y navegadores los piden sin credenciales); el control de acceso y el WAF siguen aplicándose. robots.txt es solo una petición a los rastreadores que la respetan y no detiene a otros clientes; para restringir el acceso usa autenticación o control de acceso.

### Paneles de navegación {#nav-panel}

La pestaña «Paneles de navegación» (`#/web/panels`), en la parte superior de la página «Web → Servicios web» de la barra lateral, gestiona la biblioteca de paneles. Cada panel es un conjunto de enlaces agrupados. Añade un sitio del servicio web de tipo «Panel de navegación», elige el panel y la ruta raíz del sitio (`/` o `/index.html`) mostrará la página; las demás rutas devuelven 404. La autenticación, el control de acceso por IP, el filtro por país y el WAF del sitio se aplican como siempre. Una página de inicio suele ser solo para ti, así que activa la autenticación web o una lista blanca de IP. Los cambios del panel surten efecto al guardarlos, sin reiniciar el oyente.

La lista de paneles se puede agrupar: rellena «Grupo» en la pestaña «Página» del editor. El grupo solo afecta a la lista de paneles de la interfaz de administración y es independiente de los grupos de enlaces dentro de un panel. La cabecera permite buscar por nombre, título, grupo o nota, y «Ordenar y lotes» funciona como en las demás listas: arrastra o sube y baja para reordenar (flechas en el móvil) y marca varios paneles para moverlos a un grupo, activarlos, desactivarlos o eliminarlos. Un borrado en lote no elimina nada si algún panel sigue en uso por un sitio, e indica qué sitios lo usan.

- **Enlaces**: cada enlace tiene nombre, grupo, descripción, dirección de Internet y dirección LAN opcional, icono y color, y puede abrirse en la misma pestaña u ocultarse. Los grupos aparecen en el orden en que aparecen por primera vez en la lista; el editor puede subir o bajar un grupo entero. «Añadir desde sitios del servicio web» muestra los sitios con una dirección concreta (el primer dominio sin comodín, con el esquema y puerto de acceso del oyente; los oyentes alcanzados mediante enrutamiento por protocolo o reenvío de puertos usan el puerto de entrada del reenvío) y añade los marcados como enlaces, con el grupo del sitio como grupo del enlace. Las direcciones en el puerto 80 (HTTP) o 443 (HTTPS) nunca llevan puerto. Si los dominios se acceden por el puerto predeterminado mediante redirección de puertos del router o un proxy superior y el oyente usa otro puerto, marque «Enlaces sin número de puerto» en el diálogo para generar las direcciones con el puerto predeterminado del esquema; la elección se recuerda en este navegador. También puede indicar el puerto público en la dirección de acceso del oyente, lo que corrige además los enlaces de la lista de sitios. En los sitios con backends por ruta o reglas por ruta, cada ruta aparece además sangrada bajo el sitio (por ejemplo `https://nas.example.com/photos/`, con el nombre «nombre del sitio /photos» y una etiqueta que indica de dónde sale la ruta); marque las que quiera y cada una se convierte en un enlace. Un backend por ruta que quita el prefijo se sigue visitando con el prefijo original, así que la dirección lo conserva. Las rutas terminan en `/`, un prefijo repetido se muestra una vez y las reescrituras de ruta con expresiones regulares no cambian la dirección pública, por lo que no se listan aparte.
- **Orden**: mantén pulsada el asa a la izquierda de un enlace y arrástrala (funciona con ratón y con pantalla táctil). Suéltala sobre la mitad superior o inferior de otro enlace para colocarlo antes o después de él, o sobre el título de un grupo para moverlo al final de ese grupo; un enlace soltado en otro grupo pasa a ese grupo. La lista se desplaza sola cerca de sus bordes superior e inferior, y `Esc` cancela el arrastre. «Seleccionar» permite marcar varios enlaces, también de grupos distintos (la casilla del título de un grupo marca el grupo entero); al arrastrar cualquiera de ellos, todos los marcados se mueven juntos en su orden actual. La barra de herramientas también puede mover los enlaces marcados a un grupo (vacío para sacarlos de su grupo) o eliminarlos. Los cambios se aplican al pulsar «Guardar».
- **Importar de Sun-Panel**: «Importar de Sun-Panel» en la lista de paneles crea un panel nuevo, y el botón del mismo nombre en la pestaña Enlaces del editor añade los enlaces al panel actual. Admite el `.sun-panel.json` de la edición de código abierto 1.x (p. ej. 1.3) obtenido con «Exportar/Importar → Exportar configuración» y el `.zip` de 2.x obtenido con «Ajustes → Exportar/Importar → Exportar». Se conservan grupos, títulos, descripciones, direcciones públicas y LAN, el modo de apertura (las ventanas emergentes pasan a pestaña nueva), las direcciones personalizadas de 2.x (como otras formas de acceso) y el tamaño de las tarjetas (1x1, 1x2 y 2x2 corresponden a los tamaños del mismo nombre). Los iconos de texto se mantienen; los iconos en línea usan un icono integrado si coincide y, si no, se cargan desde `api.iconify.design` (igual que en Sun-Panel). Los iconos subidos se incrustan si la exportación de 2.x marca «Incluir archivos de iconos locales»; si no, indica la dirección de Sun-Panel para cargarlos desde allí, o se muestra la inicial del nombre. Las direcciones no admitidas, como `javascript:`, se omiten, se quitan usuario y contraseña de las direcciones, y las exportaciones de 2.x no incluyen descripciones de tarjeta ni notas privadas. El resultado muestra primero estadísticas y notas de conversión; al confirmarlo pasa al editor para revisarlo antes de guardar. Al añadir a un panel existente se pueden omitir los enlaces con la misma dirección. Los archivos están limitados a 16 MB; la API es `POST /api/webservice/panels/sunpanel` (solo convierte, no guarda).
- **Otras formas de acceso**: un servicio suele tener varias entradas, como IPv6 directo, frp, STUN o un túnel de Cloudflare. Cada enlace admite hasta 8 formas de acceso adicionales (nombres de hasta 20 caracteres; direcciones y variables como arriba). Se muestran a visitantes de la LAN y de Internet. Al pulsar un enlace que tiene otras formas de acceso se abre un selector con la «Dirección predeterminada» y cada forma de acceso con su host; al elegir una se abre en una pestaña nueva (en «Diseño» se puede hacer que el clic abra directamente la dirección predeterminada, ver más abajo), y las entradas cuya variable aún no tiene valor aparecen tachadas como «No disponible». En el escritorio el selector es una ventana emergente junto al enlace y en el móvil una hoja inferior. Ctrl/⌘ + clic o el clic central mantienen el comportamiento del navegador y abren la dirección predeterminada. Aunque la dirección principal no esté disponible, al pulsar el enlace se abre el selector para elegir otra dirección, y la búsqueda también tiene en cuenta los nombres.
- **Direcciones**: se admiten `http`, `https`, `ftp`, `ftps`, `sftp`, `ssh`, `smb`, `afp`, `nfs`, `vnc`, `rdp` y `mailto`; no se permiten contraseñas. Se pueden usar `{host}`, `{port}`, `{hostAndPort}` (el dominio y puerto con que el visitante abrió el panel), `{1}`, `{domainPartN}` y `{STUN_regla_PORT}`, `{STUN_regla_IP}`, `{STUN_regla_ADDR}`, con la misma sintaxis que las [variables de redirección](#redirect-vars), por ejemplo `https://{host}:8443` o `http://{STUN_web_ADDR}/`. Mientras una regla STUN no tenga dirección pública, el enlace aparece como no disponible. Las variables tomadas de la ruta y la consulta de la petición, como `{path}` y `{args}`, no se pueden usar: de lo contrario cualquiera podría crear una URL del panel con una consulta que cambie el destino de un enlace. Mientras `{1}` no tenga valor (el dominio del sitio del panel no es comodín, o en la vista previa), los enlaces que lo usan aparecen como no disponibles. Cuando el panel se abre por una dirección IPv6, `{host}` se expande con corchetes, por ejemplo `[2001:db8::1]`.
- **LAN e Internet**: si la dirección del visitante es de bucle local, privada (10/8, 172.16/12, 192.168/16, fc00::/7) o de enlace local, o está en «Ajustes globales → Rangos de LAN» del servicio web o en las «Direcciones LAN adicionales» del panel (por ejemplo `100.64.0.0/10` para Tailscale), los enlaces usan su dirección LAN; los que no tienen una mantienen la de Internet. Detrás de una CDN o un proxy inverso configura los [proxies de confianza](#real-ip); si no, la dirección del visitante será la del proxy. Cuando algún enlace tiene dirección LAN, el visitante puede alternar entre LAN e Internet en la esquina superior derecha; la elección se guarda en una cookie y «Automático» restablece la detección.
- **Detección de LAN y visibilidad**: LAN o Internet se decide por la dirección directa del visitante. Cuando los visitantes de Internet llegan a través de frpc, cloudflared o un mapeo de puertos de Docker en esta máquina, la dirección directa es esta máquina o una red de contenedores, y se tratan como visitantes de LAN. En esos casos haz que el reenviador envíe una cabecera PROXY y activa el protocolo PROXY en el listener, o configura los [proxies de confianza](#real-ip) si hay un proxy HTTP delante. Las direcciones LAN son visibles para todo visitante que pueda abrir el panel, y cualquiera puede cambiar a la vista LAN con `?net=lan`; para mantenerlas privadas, activa la autenticación o el control de acceso por IP en el sitio.
- **Iconos**: un emoji o texto de hasta 8 caracteres, una URL de imagen `http(s)` o una imagen subida (PNG, JPEG, GIF y WebP se reducen a 256 píxeles, o a 128 píxeles si así superan el límite; SVG e ICO se guardan tal cual; hasta 96 KB cada una y 3 MB por panel). Vacío muestra la inicial del nombre. «Obtener icono» en el editor del enlace hace que Gately pruebe por orden la dirección LAN, la dirección de Internet y las otras formas de acceso del enlace (se omiten las direcciones con variables) y tome el icono que declara la página (primero los nítidos, como SVG y apple-touch-icon; también lee el Web App Manifest), o `/favicon.ico` si no encuentra ninguno; el resultado se guarda con las mismas reglas que una imagen subida. La obtención se hace en el servidor, así que a un servicio de la LAN basta con que Gately pueda llegar. Solo se acepta contenido de imagen, con límites de cantidad leída, número de redirecciones y tiempo, y «Límites de solicitudes salientes» se aplica cuando está activado. La API es `POST /api/webservice/panels/favicon` (solo devuelve la imagen, no guarda). «Sitios de iconos» lista Dashboard Icons, selfh.st/icons, Seeklogo e Iconify y los abre en una pestaña nueva; copia la dirección de la imagen de un icono y pégala, o descárgala y súbela. Cuando el icono es una imagen, «Recortar márgenes» recorta en el navegador los márgenes transparentes o de color sólido para que el logotipo quede centrado y llene el icono (los SVG solo cambian su viewBox y siguen siendo vectoriales; los mapas de bits pasan a un PNG cuadrado; una dirección de imagen se descarga primero mediante el endpoint anterior y el resultado se guarda en la configuración; si las cuatro esquinas tienen colores distintos no se puede determinar el margen y el icono no cambia). Los iconos de texto pueden tener color de fondo; si está vacío se elige según el nombre. También puedes pulsar Elegir para usar un icono integrado: módulos de Gately y herramientas relacionadas como frp, Tailscale, NetBird y Cloudflare, aplicaciones como Jellyfin, Home Assistant y qBittorrent, sistemas como OpenWrt, Synology y Proxmox, e iconos generales como router y servidor (iconos de marca de Simple Icons, generales de Lucide); se guardan como `builtin:id`. Los iconos integrados se dibujan sobre un recuadro del color propio del icono; puedes cambiarlo y, en colores claros, el dibujo pasa a ser oscuro.
- **Página**: título (el nombre del panel si está vacío), subtítulo, icono de la página y tema (sistema, claro, oscuro). La página tiene buscador: `/` lo enfoca, las palabras se separan con espacios y se buscan en nombres, descripciones, direcciones y grupos; Intro abre el primer resultado y `Esc` borra. La vista previa del editor genera la página para un visitante de Internet o de la LAN, con `{host}` sustituido por el dominio de la interfaz de administración. «Título de la pestaña» e «Icono de la pestaña» (se escribe como el icono de la página) usan el título y el icono de la página cuando están vacíos; la «Descripción de la página» va a la meta description para buscadores y vistas previas al compartir y no se muestra en la página; el pie de página muestra el logotipo y el nombre de Gately cuando está vacío, se puede cambiar por un texto propio con un enlace `http(s)` opcional o desactivar con «Ocultar pie de página». Los grupos con nombre se pliegan al pulsar su título, y el estado se guarda por nombre de grupo en el navegador del visitante; un enlace pulsado al menos dos veces aparece en el grupo «Frecuentes» arriba de la página (hasta 6, ordenados por los clics contados en ese navegador).
- **Icono de pantalla de inicio**: las páginas del panel incluyen un `apple-touch-icon` y un Web App Manifest (con iconos de 192/512 px y enmascarable), de modo que los visitantes pueden añadir la página a la pantalla de inicio en iOS o Android. El campo «Icono de pantalla de inicio» de la pestaña «Página» del editor admite PNG, JPEG, GIF, WebP, SVG o ICO y lo convierte en el navegador en un PNG cuadrado, con «Imagen completa» o «Rellenar y recortar» y un color de fondo; una vista previa en vivo muestra el icono efectivo y «Restaurar predeterminado» borra el icono propio. Orden de uso: el icono de pantalla de inicio propio, después el icono de la página o de la pestaña (mapas de bits, sobre un cuadrado blanco) y por último el icono predeterminado integrado. Si el panel tiene la autenticación web activada, el icono y el manifest se obtienen igualmente sin iniciar sesión (solo contienen la imagen del icono y el nombre del panel).
- **Buscadores**: la pestaña «Búsqueda» del editor admite hasta 12 buscadores (nombres de hasta 20 caracteres, o elegidos en «Buscadores habituales»); la dirección empieza por `http://` o `https://` y usa `{q}` para las palabras clave, que solo pueden ir en la ruta, la consulta o el fragmento, por ejemplo `https://www.google.com/search?q={q}`. El «Ámbito de búsqueda predeterminado» es «Esta página» o uno de los buscadores. En la página del visitante, el botón a la izquierda del cuadro de búsqueda cambia el ámbito: «Esta página» solo filtra los enlaces de la página; con un buscador elegido, Intro o el botón de flecha buscan con él en una pestaña nueva, y lo que se escribe sigue filtrando la página. La elección del visitante se guarda en el navegador.
- **Buscadores visibles tras iniciar sesión**: cada buscador tiene la casilla «Visible tras iniciar sesión». Un buscador marcado aparece en el menú de búsqueda solo para visitantes con sesión iniciada; para el resto, su nombre y dirección no están en la página. Si el buscador predeterminado queda oculto, la opción predeterminada de los visitantes sin sesión vuelve a «Esta página». Rigen las mismas condiciones que para los enlaces visibles tras iniciar sesión.
- **Fondo**: «Imagen de fondo» admite una dirección de imagen `http(s)` o una imagen subida (se comprime automáticamente, como máximo 1 MB, cuenta para el total de imágenes del panel); vacío usa el degradado predeterminado. «Desenfoque del fondo» va de 0 a 20 píxeles y «Capa sobre el fondo» de 0 a 90: cuanto más densa la capa sobre la imagen, más legible el texto. La «Vista previa» de debajo muestra la página reducida con los colores del panel y se actualiza al mover los controles. «Restaurar fondo predeterminado» quita la imagen. Una imagen subida se sirve aparte desde la ruta `/__gately_panel/bg` del sitio y el navegador puede guardarla en caché; la página no lleva los datos de la imagen.
- **Tamaño**: cada enlace puede ser 1×1, 1×2 o 2×2 (filas × columnas). En el estilo de tarjetas, 1×1 muestra solo el icono (el nombre aparece al pasar el ratón), 1×2 es el icono con título y descripción (por defecto) y 2×2 es un bloque grande de dos por dos con el icono ampliado y el título y la descripción debajo; en el estilo de iconos, 1×1 es el icono con su nombre (por defecto), 1×2 es un bloque ancho (icono a la izquierda, nombre y descripción a la derecha) y 2×2 es un icono grande de dos por dos. Los enlaces sin tamaño propio usan el tamaño predeterminado de cada estilo, también cuando el visitante cambia de estilo. Los tamaños distintos de 1×1 pueden desmarcar «Mostrar título» y «Mostrar descripción» por separado, y ocultar la descripción oculta también la dirección que se muestra en su lugar.
- **Diseño**: la pestaña Diseño del editor define el estilo de los enlaces: Tarjetas (icono a la izquierda; nombre y descripción a la derecha; predeterminado) o Iconos (como las apps de escritorio: icono grande con el nombre debajo y sin descripción). También define el tamaño de icono (24 a 128 px; por defecto 40 en tarjetas y 64 en iconos, 34 y 56 en móviles; si se define, se usa en escritorio y en móviles), el máximo de enlaces por fila en pantallas anchas (1 a 12, menos al estrechar la ventana; en tarjetas cuenta tarjetas grandes y una pequeña ocupa media), los enlaces por fila en móviles (1 a 8, con 640 px de ancho o menos; los iconos se reducen si no caben), el espaciado (4 a 48 px) y el ancho máximo del contenido (640 a 3840 px, por defecto 1200); vacío es el valor predeterminado. Vista previa alterna entre ancho de escritorio y de móvil. Dos interruptores, ambos desactivados por defecto, activan Recuento por grupo (el número de enlaces junto al título de cada grupo) e Insignia de direcciones (los enlaces con otras formas de acceso muestran el total de direcciones en una insignia pequeña en la esquina superior derecha del icono). «Clic en enlaces con varias direcciones» es «Mostrar lista de direcciones» por defecto; con «Abrir directamente», un clic abre en el acto la dirección de la red actual (LAN o Internet), y el clic derecho (o la tecla de menú) en el ordenador o una pulsación larga sobre el enlace en el móvil abre el selector de direcciones, sin la vista previa de enlace del sistema. «Nombres de iconos» está activado por defecto; desactivado, el estilo de iconos no muestra el nombre bajo los iconos (los nombres dentro de los bloques anchos 1×2 se siguen mostrando). Los visitantes también pueden cambiar entre tarjetas e iconos y el tamaño de icono en Ajustes de la página; la elección se guarda solo en su navegador y Restaurar valores predeterminados vuelve a los ajustes del panel.
- **Visible tras iniciar sesión**: los enlaces marcados solo los ven los visitantes con sesión. Para los demás no están en la página (no se envían ni el nombre ni la dirección) y la cabecera tiene un botón de inicio de sesión y la página solo indica «Inicie sesión para ver más enlaces» cuando de otro modo quedaría vacía porque todos los enlaces exigen sesión; con sesión iniciada las tarjetas llevan un candado, que el interruptor «Marca de candado» de la pestaña Diseño puede desactivar. Los visitantes admitidos por un enlace compartido no cuentan como sesión iniciada. El sitio necesita autenticación web con «Ámbito de autenticación» (`authOptional`) para que la página de inicio del panel sea pública; entonces la cabecera muestra un botón de inicio de sesión que vuelve al panel. Si todo el sitio exige autenticación, todos los visitantes ya tienen sesión, y en sitios sin autenticación estos enlaces nunca se muestran.
- **Anunciar en la red local**: los enlaces marcados se anuncian en la red local (mDNS / Bonjour) con el nombre del enlace como nombre de servicio, mediante el mismo respondedor que el [descubrimiento LAN de los servicios de archivos](/es/docs/modules/tools#discovery). Se usa la dirección LAN o, si no hay, la dirección; debe ser fija y sin variables. El esquema determina el tipo de servicio (`http` es `_http._tcp`, `https` es `_https._tcp`, igual para `ftp`, `sftp`, `ssh`, `smb`, `afp`, `nfs`, `vnc` y `rdp`) y la ruta va en la entrada TXT `path`. Si el host es una dirección IP, Gately responde por ella (nombre de host como `gately-192-168-1-20.local`); un nombre de dominio lo resuelve el cliente. Los enlaces visibles solo tras iniciar sesión (incluidos los de un grupo configurado así) no se anuncian, y los anuncios se retiran al desactivar el panel o el servicio Web. Los navegadores habituales no muestran estos anuncios; se ven sobre todo en apps de exploración Bonjour y gestores de archivos de Linux (para enlaces de archivos como `smb`, `ftp` y `sftp`).
- **Grupo visible tras iniciar sesión**: cada cabecera de grupo en la lista de enlaces tiene un candado. Al activarlo, todos los enlaces del grupo se tratan como visibles tras iniciar sesión, también los que se añadan después, sin marcarlos uno a uno; los enlaces sin grupo se configuran igual. En el editor de esos enlaces la opción aparece marcada y no se puede cambiar; otro clic en el candado vuelve a mostrar el grupo a todos. Se guarda en `authGroups` del panel (cadena vacía = sin grupo); un grupo sin enlaces se quita al guardar.
- **Renombrar un grupo**: el botón de lápiz en la cabecera de un grupo de la lista de enlaces cambia su nombre; sus enlaces se renombran con él y conservan su orden y posición. Si el nuevo nombre coincide con un grupo existente, ambos grupos se combinan tras confirmarlo. La opción de visible tras iniciar sesión del grupo se mantiene; al combinar un grupo así con uno visible para todos, sus enlaces reciben «Visible tras iniciar sesión» uno a uno, de modo que el cambio de nombre nunca los muestra a visitantes sin sesión.
- **Idioma y ajustes del visitante**: la página usa por defecto el idioma del navegador del visitante. Con «Selector de idioma» activado en la pestaña Página, la cabecera muestra un menú de idioma y la elección se guarda en la cookie `gately_panel_lang` (la cookie deja de aplicarse al desactivar el selector). En «Ajustes de la página» el visitante puede usar su propia imagen de fondo (guardada solo en su navegador), ajustar el desenfoque y la capa, o desmarcar «Mostrar enlaces frecuentes». Los visitantes con sesión ven en la cabecera un menú de usuario con los ajustes de la página y el cierre de sesión, que pide confirmación. Los ajustes de la página también permiten ocultar el título y el icono de la cabecera (el cuadro de búsqueda pasa entonces a la izquierda), ocultar el botón de búsqueda junto al cuadro (basta con pulsar Intro) y contraer el selector de red (solo se muestra la red actual y las demás aparecen al pasar el ratón o hacer clic); estas elecciones también se guardan solo en el navegador local. Los administradores pueden fijar estas tres opciones como aspecto predeterminado en Cabecera, en la pestaña de ajustes de la página del panel; los visitantes aún pueden cambiarlas en la página.
- **Tema**: las mismas paletas que el selector de tema de la interfaz de administración (originales de Gately y paletas clásicas), Esmeralda por defecto; el editor define el tema predeterminado del panel. Los visitantes cambian el tema con el botón de paleta arriba a la derecha: modo claro, oscuro o del sistema, una paleta (vista previa al pasar el ratón, y se expande desde el punto del clic al elegirla) y un color de acento y redondeo personalizados; en el móvil el selector se abre desde abajo. La elección se guarda en el navegador del visitante, mientras no elija se aplica la del panel, y se comparte con la interfaz de administración cuando ambas están en el mismo dominio. El interruptor «Botón de tema» está activado por defecto; desactivado, la página no muestra el botón de paleta y usa siempre el tema y el modo claro u oscuro del panel, y las elecciones guardadas antes por el visitante dejan de aplicarse. La vista previa del editor usa el ajuste del panel y no tiene botón de tema.
- **Seguridad**: la página se genera en el servidor con nombres y descripciones escapados. Solo se ejecutan los estilos y el script integrados con un nonce aleatorio (`Content-Security-Policy`), otros sitios no pueden incrustarla y las imágenes de los iconos se cargan con `no-referrer`. La página depende de la dirección del visitante, por lo que las respuestas llevan `Cache-Control: no-store`. Las imágenes de fondo subidas se versionan por una huella del contenido y se sirven con `Cache-Control: private, max-age=86400`, `X-Content-Type-Options: nosniff` y `Content-Security-Policy: sandbox`, así que los scripts dentro de un SVG nunca se ejecutan.

Una instancia admite hasta 50 paneles con hasta 500 enlaces cada uno; no se puede eliminar un panel que aún usa un sitio. Las cuentas y tokens de solo lectura pueden verlos. API: `GET|POST /api/webservice/panels`, `PUT|DELETE /api/webservice/panels/{key}`, `PUT /api/webservice/panels/{key}/enable`, `POST /api/webservice/panels/preview` y `POST /api/webservice/panels/favicon`.

## Transporte y protocolos

- HTTPS: usa un certificado del módulo [Certificados SSL](/es/docs/modules/ssl) que cubra el dominio;
- HTTP en el mismo puerto: un listener con HTTPS también puede aceptar HTTP sin cifrar; el protocolo se distingue por el primer byte de cada conexión. *Redirigir a HTTPS* envía `http://host:puerto` a `https://host:puerto` (301 para GET/HEAD, 308 para otros métodos), útil cuando solo hay un puerto disponible y los visitantes pueden escribir el esquema equivocado; *Servir* responde con HTTP sin cifrar. Las validaciones ACME HTTP-01 se siguen respondiendo y cambiar esta opción reinicia el listener;
- Puerto HTTP: un listener puede añadir un puerto HTTP sin cifrar (por ejemplo 80 junto a un listener HTTPS en 443) que comparte todos los sitios y ajustes con el puerto principal, sin crear otro listener para HTTP con los mismos sitios. Con HTTPS activado se elige *Redirigir a HTTPS* (predeterminado) o *Servir*: la redirección conserva el dominio, la ruta y la consulta del visitante y cambia el puerto al de *Dirección de acceso* (el de escucha si está vacío; se omite si es 443), con 301 para GET/HEAD y 308 para los demás métodos; *Servir* responde por HTTP, útil si alternas entre `http://` y `https://`. Los dominios sin sitio correspondiente no se redirigen: sin sitio predeterminado reciben el 404 de dominio desconocido, y un sitio predeterminado «cerrar conexión» la cierra, igual que por HTTPS (también en la redirección HTTP del mismo puerto). Las validaciones ACME HTTP-01 se siguen respondiendo, y el protocolo PROXY y la apertura automática del firewall también se aplican a este puerto. Si el puerto HTTP está ocupado, el principal sigue funcionando y el estado del listener muestra el motivo;
- HTTP/3 (QUIC): actívalo en un listener con HTTPS para servir también HTTP/3 por UDP en el mismo número de puerto; se anuncia al navegador con la cabecera de respuesta `Alt-Svc`. Hay que permitir ese puerto UDP en el cortafuegos y en el reenvío de puertos;
- WebSocket: el proxy inverso lo admite automáticamente;
- Protocolo PROXY: un listener puede aceptar cabeceras PROXY enviadas por componentes situados antes (como haproxy y frp). Solo confía en las IP o subredes indicadas en «Ajustes globales → Orígenes PROXY de confianza»; si se deja vacío, no confía en ningún origen. El proxy inverso puede enviar cabeceras PROXY al backend. También se acepta `X-Forwarded-Proto: https` en las conexiones de un origen de confianza: las cookies de sesión llevan Secure, los puertos que redirigen HTTP en claro dejan de redirigir y, con «Añadir X-Forwarded-*» activado, se pasa https al backend.
- Rangos de LAN: en «Ajustes globales → Rangos de LAN» se indican las IP o subredes que se consideran LAN además de las habituales, por ejemplo `100.64.0.0/10` de redes superpuestas como Tailscale y NetBird. Las direcciones de bucle local, privadas y de enlace local siempre cuentan como LAN. Estos rangos se aplican tanto a la detección de LAN/Internet de los paneles de navegación como a «Las direcciones LAN no necesitan permiso» de la [admisión por llamada](#knock) de los sitios, de modo que un mismo visitante recibe el mismo resultado en todas partes. Los prefijos IPv4 deben ser como mínimo /8 y los IPv6 como mínimo /16. Con CGNAT otros clientes del mismo proveedor también pueden usar 100.64.0.0/10, así que pon solo los rangos que usa tu red superpuesta.

### SNI cifrado (ECH) {#ech}

ECH (Encrypted Client Hello, RFC 9849) cifra el nombre real del servidor (SNI) en el handshake TLS. Los dispositivos intermedios solo ven un nombre público, así que escáneres y sondas no pueden deducir por el SNI qué sitios aloja este servidor. Activa «ECH» en un listener HTTPS y rellena el «Nombre público»:

1. El nombre público es el que aparece en el handshake externo, por ejemplo `public.example.com`. Debe existir en el módulo de certificados uno que lo cubra: cuando la configuración ECH del visitante está obsoleta o no se puede descifrar, el servidor completa el handshake con el certificado de este nombre y devuelve la configuración actual para que el visitante reintente;
2. Al guardar, Gately genera un par de claves X25519 para el listener y muestra la ECHConfigList (base64). Publícala en el parámetro `ech` del registro HTTPS del dominio del sitio, por ejemplo `example.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" ech="..."`; el botón «Copiar registro HTTPS» da una línea lista para adaptar;
3. Cuando el navegador encuentra el registro HTTPS por DNS, cifra el nombre real en el ClientHello. Los clientes sin ECH y los visitantes sin el registro siguen conectando con SNI en claro, y los clientes TLS 1.2 no se ven afectados;
4. «Rotar clave» crea una nueva clave actual que se aplica de inmediato, mientras la anterior sigue descifrando hasta la próxima rotación, así que los visitantes con la configuración antigua en caché siguen funcionando mientras se actualiza el DNS. Cambiar el nombre público también crea una clave nueva y conserva la anterior; desactivar ECH descarta todas las claves; al desactivar HTTPS también se desactiva ECH y se descartan sus claves;
5. La clave privada permanece en el servidor, la API nunca la devuelve y no se copia al duplicar un listener (la copia genera las suyas). Cambiar los ajustes de ECH no reinicia el listener ni corta las conexiones existentes.

ECH solo protege el handshake TLS sobre TCP; el handshake de HTTP/3 (QUIC) sigue llevando un SNI en claro. Los visitantes también necesitan un resolvedor DNS que devuelva registros HTTPS (se recomiendan resolvedores DoH/DoT; de lo contrario la propia consulta revela el nombre).

### IP real del visitante (detrás de una CDN / WAF) {#real-ip}

Cuando un sitio está detrás de un proxy HTTP como Cloudflare, Alibaba Cloud CDN o Tencent Cloud CDN, las conexiones llegan desde las direcciones de origen del proxy. Indica los proxies de confianza (las IP o rangos de origen del proxy; se admiten varios proveedores) en **Configuración global → IP real del visitante** y elige los encabezados de IP real. Gately toma entonces la dirección del visitante de los encabezados y la usa en los registros de acceso, listas de IP permitidas/bloqueadas, acceso solo LAN, filtro por país, bloqueos por fallos de autenticación, estadísticas, sondeo de rutas y en los `X-Real-IP` / `X-Forwarded-For` enviados a los backends.

- Los encabezados solo se leen cuando el par original es un proxy de confianza. El par original es la dirección tras procesar el protocolo PROXY: la del encabezado PROXY en conexiones desde un origen PROXY de confianza y, si no, el par TCP. Los encabezados de clientes que se conectan directamente siempre se ignoran;
- Los encabezados se revisan en el orden elegido y gana el primero que da una dirección válida; sin elección se usa `X-Forwarded-For`. Los encabezados de varios valores como `X-Forwarded-For` se leen de derecha a izquierda saltando los proxies de confianza y se usa la primera dirección no confiable, así que nunca se toman valores falsificados a la izquierda por el cliente;
- Elige solo encabezados que tu proxy sobrescribe. Cloudflare sobrescribe `CF-Connecting-IP`, por ejemplo, mientras que otros proxies suelen reenviar tal cual un encabezado del mismo nombre enviado por el cliente; ahí `X-Forwarded-For` es más seguro;
- Con Cloudflare conviene usar `CF-Connecting-IP` como encabezado de IP real: Cloudflare escribe en él directamente la dirección del visitante. `X-Forwarded-For` se lee de derecha a izquierda saltando los proxies de confianza, así que si los proxies de confianza incluyen los rangos completos de Cloudflare, una solicitud enviada a través de la salida propia de Cloudflare (como Workers) puede llevar una dirección falsificada a la izquierda;
- `0.0.0.0/0` y `::/0` se rechazan al guardar;
- Si el Enrutamiento por protocolo entrega conexiones a los Servicios web por loopback, activa el envío del encabezado PROXY en el Enrutamiento por protocolo y su recepción en el listener en lugar de añadir `127.0.0.1` a los proxies de confianza; de lo contrario, quien se conecte directamente al Enrutamiento por protocolo podría falsificar los encabezados. Las rutas de paso del Enrutamiento por protocolo siguen siendo reenvío TCP puro y no se ven afectadas;
- Las solicitudes de un proxy de confianza con `X-Forwarded-Proto: https` se tratan como HTTPS;
- En las solicitudes de un proxy de confianza, su `X-Forwarded-Host` (el elemento situado más a la derecha, solo `host[:port]` válido) se pasa al backend como el dominio que usó el visitante, de modo que con proxies inversos encadenados que usan «Usar host del backend» la aplicación sigue viendo el dominio más externo. Los orígenes no fiables y los valores no válidos conservan el Host de esta capa; el enrutamiento y las variables `{host}` no cambian;
- Cuando se usa el `X-Forwarded-Host` de un proxy de confianza, el `X-Forwarded-Port` enviado al backend pasa a ser el puerto que usó originalmente el visitante: el puerto incluido en `X-Forwarded-Host`; si no lo hay, el `X-Forwarded-Port` del proxy de confianza (el elemento más a la derecha); y si tampoco, 443 u 80 según el protocolo, de modo que ambas cabeceras apuntan a la misma dirección;
- Puerto de origen del visitante: cuando la dirección del visitante se obtiene de una cabecera, el puerto de origen solo se toma de la cabecera configurada en «Cabecera del puerto real» (por ejemplo `X-Real-Port`, escrita por el proxy con `proxy_set_header X-Real-Port $remote_port`; el elemento más a la derecha si hay varios). Si no está configurada o falta, el puerto es desconocido: los sitios con «Añadir X-Forwarded-*» no envían `X-Real-Port` / `X-Forwarded-For-Port` al backend y las conexiones en vivo solo muestran la dirección. Indica solo una cabecera que tu proxy sobrescriba; de lo contrario, los visitantes pueden falsificar el puerto;
- Sin proxies de confianza el comportamiento no cambia. Los bloqueos a nivel de conexión (reglas de cortafuegos de la Prevención de intrusiones) se aplican al origen TCP y no afectan a visitantes detrás de una CDN; los bloqueos propios de los Servicios web se aplican a la dirección real.

## Autenticación

Se configura en la página «Seguridad» del editor del sitio:

- Autenticación web: el navegador muestra una página de inicio de sesión;
- Autenticación básica: HTTP Basic;
- Usuarios: un `usuario:contraseña` por línea, y la contraseña puede ser un hash bcrypt. Las contraseñas en texto plano se convierten en hash bcrypt al guardar; la API y la interfaz solo muestran `********` y la contraseña original ya no se puede ver. Al editar, deja `usuario:********` o escribe solo `usuario:` para no cambiar la contraseña de ese usuario. Las contraseñas en texto plano guardadas por versiones anteriores siguen funcionando y se convierten la próxima vez que se guarde su escucha; después, los visitantes con sesión iniciada como esos usuarios deben iniciar sesión una vez más. La autenticación básica necesita al menos un usuario cuando está activada; la autenticación web necesita al menos un usuario o una identidad de inicio de sesión de terceros cuando está activada;
- Inicio de sesión de terceros: se admiten GitHub, Google, QQ y OIDC, con tus propias aplicaciones OAuth. Las identidades permitidas se escriben una por línea con la forma `proveedor:cuenta`, por ejemplo `github:octocat` y `google:me@gmail.com`. Un `#` al final de una línea añade un comentario, y `github:*` significa cualquier cuenta de ese proveedor. Si el «campo de identidad» de OIDC es «preferred_username», el proveedor de identidad no debe permitir que los usuarios cambien su propio nombre de usuario; de lo contrario, un usuario podría renombrarse con el nombre de otra persona de la lista de permitidos. Un nombre de usuario con forma de correo solo se acepta si coincide con el correo verificado del propio usuario, y uno compuesto solo por dígitos solo si coincide con su propio `sub`; en otro caso se rechaza el inicio de sesión, así nadie puede hacerse pasar por la entrada de correo o de `sub` numérico de otra persona. Google no proporciona nombre de usuario, por lo que esta opción no está disponible para él.

Los proveedores de inicio de sesión de terceros se configuran en «Ajustes globales»: introduce tu propio Client ID / Secret y, al guardar, el proveedor ya se puede usar en los sitios (el proveedor no tiene un interruptor de activación propio; si no lo usas, bórralo), y define también una dirección de callback (debe ser atendida por uno de los listeners de Gately, por ejemplo `https://auth.example.com`). La URL de callback que debes registrar en GitHub / Google / QQ es:

```text
https://auth.example.com/__gately_auth/oauth/callback
```

Al terminar el inicio de sesión, el navegador vuelve a la dirección del sitio desde la que se inició, con un ticket de un solo uso, por lo que el inicio de sesión de terceros solo puede iniciarse desde direcciones que apunten a esta instancia: el dominio debe coincidir con un dominio indicado en el sitio (exacto o comodín). El sitio predeterminado y los sitios con el dominio `*` reciben cualquier dominio y solo aceptan dominios indicados en los sitios de cualquier escucha, el dominio de la dirección de retorno, dominios con certificado en el módulo de certificados o la IP local a la que llegó la conexión. Si la dirección incluye un puerto, debe ser el puerto de la escucha, el puerto HTTP o el indicado en «Dirección de acceso»; si los visitantes llegan por otro puerto mediante asignación de puertos del router, separación por protocolo o reenvío de puertos, indica el puerto externo en la dirección de acceso de la escucha. En otro caso se rechaza el inicio y el motivo se escribe en el registro de ejecución de la escucha.

El inicio de sesión de terceros de la propia interfaz de administración se configura por separado en «Ajustes → Cuenta y seguridad».

### Autenticación delegada (Authelia y similares)

Delega la autenticación en un servicio externo, como `auth_request` de nginx o `forwardAuth` de Traefik. Marca «Autenticación delegada» en la página «Seguridad». No se puede combinar con la autenticación básica o web en el mismo sitio.

| Campo | Descripción |
| --- | --- |
| `url` | El endpoint de comprobación, como el de Authelia, `http://127.0.0.1:9091/api/authz/auth-request` |
| `loginUrl` | Adónde enviar a los visitantes cuando el endpoint responde 401, como `https://auth.example.com/?rd={url}&rm={method}`. `{url}` es la dirección original (codificada como URL) y `{method}` el método de la petición. Si está vacío, se devuelve tal cual la respuesta del endpoint |
| `loginFromLocation` | Si `loginUrl` está vacío y el endpoint responde 401 con una única `Location` http(s) absoluta, redirige al visitante allí con 302 y transmite `Set-Cookie` y `Cache-Control`. Pensado para servicios que incluyen una dirección de inicio de sesión dinámica en el 401, como el `/api/forward-auth` nativo de Casdoor; cualquier otra `Location` se ignora y el 401 se devuelve tal cual. Desactivado por defecto |
| `copyHeaders` | Cabeceras de identidad que se copian de la respuesta del endpoint a la petición al backend; por defecto son `Remote-User`, `Remote-Groups`, `Remote-Email` y `Remote-Name` |

Cómo funciona:

- Cada petición va primero a `url` como un GET sin cuerpo, con las cabeceras del visitante (cookies, `Authorization`, etc.) más `X-Original-Method`, `X-Original-URL`, `X-Original-URI`, `X-Forwarded-Method`, `X-Forwarded-Proto`, `X-Forwarded-Host`, `X-Forwarded-Uri`, `X-Forwarded-For` y `X-Real-Ip`. El tiempo de espera es de 10 segundos;
- Una respuesta 2xx deja pasar la petición, con las cabeceras de identidad añadidas; un 401 redirige a `loginUrl` (estado 302); otras respuestas, como 403 o una redirección, se devuelven al visitante; un servicio inalcanzable produce 502;
- Las cabeceras de identidad enviadas por los visitantes se eliminan siempre, por lo que no se pueden falsificar;
- Funciona con las reglas por ruta y el «Ámbito de autenticación», de modo que solo algunas rutas (por ejemplo `/admin`) requieran inicio de sesión, y con los enlaces temporales para compartir.

### Usuarios compartidos: TOTP e inicio de sesión único {#shared-users}

Define las cuentas una sola vez y úsalas en varios sitios, con verificación en dos pasos TOTP opcional. Cubre lo que muchas personas buscan al ejecutar Authelia.

En la página «Web → Usuarios de autenticación» de la barra lateral (el diálogo de ajustes globales del servicio web solo muestra un resumen y un enlace):

- Añade usuarios con un nombre de usuario y una contraseña. Las contraseñas se guardan como hashes bcrypt y la API nunca las devuelve. Para añadir TOTP, pulsa «Activar TOTP», escanea el código QR con una app de autenticación (Google Authenticator, 1Password, etc.) y guarda. Regenerar la clave invalida la anterior;
- Opcionalmente, indica un correo, un nombre visible y grupos; el [inicio de sesión único OIDC](/es/docs/modules/oidc) los entrega a las aplicaciones como las notificaciones `email`, `name` y `groups`, y los usuarios permitidos de un cliente OIDC pueden autorizar por grupo con `group:nombre`;
- Dominio de SSO, como `example.com`: tras iniciar sesión en cualquier sitio de ese dominio o de sus subdominios, los demás sitios no piden volver a iniciar sesión. Usa una cookie de dominio padre (`gately_sso`, válida durante 7 días) que nunca se reenvía a los backends. Déjalo vacío para iniciar sesión en cada sitio por separado. Se pueden indicar varios dominios de SSO (como `example.com` y `example.org`); los sitios de cada dominio comparten la sesión dentro de ese dominio, los dominios son independientes y no pueden contenerse entre sí (como `example.com` y `a.example.com`).

En un sitio, marca «Usar usuarios compartidos» junto a la autenticación web o básica. Los usuarios propios del sitio siguen funcionando también. También puedes marcar sitios en bloque en la lista de sitios de la página Usuarios de autenticación, agrupada por escucha y con filtro: al marcar un sitio sin autenticación también se activa la autenticación web; al desmarcar un sitio que solo se autentica con usuarios compartidos se indica «Sin autenticación al guardar», y Guardar lista esos sitios para confirmarlos; tras confirmar, su autenticación se desactiva y se puede acceder sin iniciar sesión; los sitios con autenticación delegada no pueden usar usuarios compartidos. Los cambios de usuarios, OIDC y sitios de la página se aplican juntos al pulsar Guardar abajo; si alguno no pasa la validación no se guarda nada, y salir de la página con cambios sin guardar pide confirmación.

Comportamiento:

- La página de inicio de sesión muestra un campo de código de verificación cuando algún usuario compartido tiene TOTP. Cada código sirve una sola vez;
- Cambiar la contraseña o la clave TOTP de un usuario cierra las sesiones de ese usuario;
- La autenticación básica solo acepta usuarios compartidos sin TOTP, porque el aviso de contraseña del navegador no tiene dónde introducir un código;
- Los intentos fallidos cuentan para el mismo límite de intentos y bloqueo automático que los demás inicios de sesión.

Para que Gitea, OpenList, Grafana y otras aplicaciones sepan qué usuario ha iniciado sesión, ofrece los usuarios compartidos mediante el [inicio de sesión único OIDC](/es/docs/modules/oidc).

### Cambio de contraseña por el usuario {#self-service-password}

Activa Cambio de contraseña por el usuario en la página Usuarios de autenticación y los usuarios compartidos podrán cambiar su contraseña sin pedírselo al administrador:

- Visita `https://dominio-del-sitio/__gately_auth/password` en un sitio con Usar usuarios compartidos activado; la página de inicio de sesión también muestra el enlace Cambiar contraseña. Los usuarios de [inicio de sesión único OIDC](/es/docs/modules/oidc) pueden usar `/__gately_oidc/password` en el dominio emisor;
- Introduce el nombre de usuario, la contraseña actual y dos veces la nueva (de 8 a 128 caracteres y distinta de la actual); los usuarios con TOTP también indican un código de verificación;
- Después, las sesiones del usuario en todos los sitios terminan de inmediato y debe iniciar sesión con la nueva contraseña; los tokens de actualización OIDC emitidos se revocan y los Access Tokens antiguos ya no pueden leer la información del usuario; los tokens que las aplicaciones validan por su cuenta siguen siendo válidos hasta que caducan, y las sesiones propias de las aplicaciones se mantienen;
- Tras un cambio correcto, la misma cuenta no puede volver a cambiar la contraseña durante 1 minuto, para que los cambios repetidos no hagan que FTP y SMB se recarguen una y otra vez y corten las conexiones de otras personas; si una comprobación del servicio rechaza el guardado, el motivo detallado solo se escribe en el registro del servicio web y la página pide contactar con el administrador;
- Una contraseña actual o un código incorrectos cuentan para el mismo límite de intentos y bloqueo automático que los inicios de sesión fallidos, y se rechazan los formularios enviados desde otros sitios web; el registro del servicio web anota el usuario y la IP de origen;
- La misma página también cambia la contraseña de los [usuarios de archivos compartidos](/es/docs/modules/tools#shared-users). Cada tipo de cuenta tiene su propio interruptor; con ambos activados, la página permite elegir el tipo de cuenta. Las cuentas de ambos tipos con el mismo nombre son independientes.

### Inicio de sesión con Passkey {#passkey}

Al activar Inicio de sesión con Passkey en la página Usuarios de autenticación, los usuarios compartidos pueden iniciar sesión con huella, rostro o PIN del dispositivo en lugar de escribir la contraseña:

- Visite `https://dominio-del-sitio/__gately_auth/passkey` en un sitio con Usar usuarios compartidos activado (el enlace Administrar Passkeys de la página de acceso apunta aquí); los usuarios de [OIDC con inicio de sesión único](/es/docs/modules/oidc) usan `/__gately_oidc/passkey` en el dominio emisor. Primero verifique su identidad con usuario y contraseña (con TOTP, también el código de verificación) y luego añada, consulte o elimine sus Passkeys, hasta 10 por usuario;
- Después pulse Iniciar sesión con Passkey en la página de acceso, deje que el navegador liste las Passkeys disponibles y confirme con huella, rostro o PIN. No se pide contraseña ni código de verificación (la Passkey ya incluye verificación del usuario). La página de acceso del dominio emisor de OIDC funciona igual y continúa la autorización original;
- Con un dominio de inicio de sesión único configurado, la Passkey pertenece a ese dominio: se registra una vez en cualquier sitio bajo él y sirve en todos. Sin él, solo es válida en el dominio del sitio donde se registró. Si el dominio de inicio de sesión único cambia, hay que registrar de nuevo las Passkeys antiguas. Con varios dominios de inicio de sesión único, cada Passkey sirve en el dominio del sitio donde se registró;
- Las Passkeys solo se ofrecen en los dominios exactos indicados en el sitio y en el dominio emisor de OIDC; los sitios con dominio comodín (como `*.example.com`) y el sitio predeterminado no ofrecen registro ni inicio de sesión con Passkey;
- Se requiere HTTPS (o localhost) y acceso por nombre de dominio; las direcciones IP no funcionan. Si el navegador no admite Passkeys, la página de acceso oculta la entrada;
- Solo se guarda la clave pública; la clave privada permanece en el dispositivo del usuario. Registrar, consultar y eliminar exigen verificar antes la contraseña, los autenticadores que informan de un contador de firmas se comprueban contra la clonación, los accesos fallidos comparten el límite de intentos y el bloqueo automático con los accesos por contraseña, y se rechazan las solicitudes de otros sitios web;
- Si se pierde un dispositivo, un administrador puede editar al usuario en la página Usuarios de autenticación y eliminar su Passkey (efecto inmediato). Las Passkeys solo las registran los propios usuarios. Cuando un administrador cambia la contraseña o la clave TOTP de un usuario en la página Usuarios de autenticación y guarda, se eliminan todas las Passkeys de ese usuario, que tendrá que registrarlas de nuevo; el cambio de contraseña hecho por el propio usuario no elimina las Passkeys;
- El registro del servicio web anota el alta, la eliminación y el inicio de sesión con Passkey, así como los intentos fallidos con la IP de origen.

### Apariencia de la página de inicio de sesión {#login-page}

Las páginas de inicio de sesión, cambio de contraseña y gestión de Passkey de la autenticación web (incluida la página de inicio de sesión del dominio emisor [OIDC](/es/docs/modules/oidc)) pueden cambiar de apariencia. En la página «Usuarios de autenticación», abre «Apariencia de la página de inicio de sesión → Personalizar»:

- **Estilo**: además del predeterminado hay 9 estilos integrados: Pantalla de bloqueo, Dividido, Minimalista, Terminal, Carta, Brutalista, Aurora, Píxel y Plano. Predeterminado, Dividido, Minimalista y Carta siguen el modo claro u oscuro del visitante, Brutalista solo es claro y el resto solo oscuro. Cada sitio puede elegir su propio estilo en «Seguridad → Estilo de la página de inicio de sesión»; si se deja vacío, sigue la configuración global;
- **Marca**: color principal, imagen de fondo (URL de imagen o subida de hasta 1 MB, con oscurecimiento ajustable), logotipo (sustituye el icono de candado, hasta 256 KB), título y descripción (se muestran tal cual, sin traducir para los visitantes) y ocultar la marca de Gately en el pie. La marca se aplica a todos los estilos;
- **CSS personalizado**: se añade después del estilo elegido, hasta 32 KB. La estructura de la página es la misma en todos los estilos; las clases más usadas son `body.skin-<estilo>`, `.bg`, `.card`, `.icon`, `.fields`, `.btn.primary`, `.btn.ghost`, `.otp`, `.modal` y `.foot`. El carácter `<` del CSS se escapa, así que no puede insertar etiquetas ni scripts. Las imágenes y fuentes externas referenciadas desde el CSS las carga directamente el navegador del visitante y revelan su IP a ese servidor; es preferible usar data URLs o direcciones del mismo sitio;
- La vista previa de la derecha alterna entre los estados de inicio de sesión, verificación en dos pasos y error, entre claro y oscuro y un tamaño de móvil, y no ejecuta scripts. Al guardar, la apariencia se aplica de inmediato a todos los sitios con autenticación web; la lógica de inicio de sesión y la limitación de intentos son iguales en todos los estilos.

## Control de acceso

### Listas de IP permitidas y bloqueadas

El «Control de acceso por IP» de la página «Seguridad» del sitio puede estar desactivado, en modo lista de permitidas o en modo lista de bloqueadas. La lista admite una IP o subred por línea (como `192.168.1.0/24`) y además puede hacer referencia a listas de IP suscritas.

La «Lista de denegación prioritaria» (`ipDenyList` / `ipDenySets`) de la página «Seguridad» del sitio funciona con independencia del modo de acceso: un origen que coincide se rechaza siempre, se comprueba antes de la lista de permitidos y de bloqueados, y las reglas de ruta no pueden anularla; una dirección que también esté en la lista de permitidos se rechaza igualmente. Para denegar primero, pon una lista suscrita de IP maliciosas en la lista de denegación prioritaria y deja pasar tus propias subredes con la lista de permitidos.

### Al denegar

**Al denegar**, en la pestaña Seguridad del sitio, decide qué pasa con las solicitudes rechazadas por un bloqueo, el control de acceso por IP (incluidas las reglas de ruta) o el filtro de países: por defecto **Devolver 403**; **Cerrar conexión** no envía nada y corta la solicitud, registrada como 444, igual que un sitio Cerrar conexión. Con una lista de permitidos deja pasar tus propias IP y corta al resto. La limitación de tasa (429) y los bloqueos del WAF no cambian.

El sitio predeterminado se configura igual: elige el tipo **Proxy inverso** con un backend, una lista de permitidos o de bloqueados en Control de acceso por IP (se pueden usar las listas de IP suscritas descritas más abajo) y pon **Al denegar** en **Cerrar conexión**. Las solicitudes que coinciden con la lista de permitidos, o no coinciden con la de bloqueados, se envían al backend y el resto se corta; una lista suscrita actualizada surte efecto al instante. El tipo de sitio Cerrar conexión no tiene backend y corta todas las solicitudes.

Cerrar la conexión, como tipo de sitio o como acción al denegar, solo evita la respuesta HTTP y no oculta que el servicio está activo:

- el handshake TCP ya se completó, así que el cliente sabe que el puerto escucha;
- HTTP/1.x cierra la conexión, mientras que HTTP/2 y HTTP/3 solo reinician la solicitud y mantienen la conexión abierta para reutilizarla;
- en HTTPS, los dominios sin certificado ya fallan durante el handshake TLS, así que las solicitudes que llegan al sitio por defecto ya recibieron el certificado y los dominios que contiene.

Para que los escáneres solo vean tiempos de espera después, bloquea sus direcciones en [Prevención de intrusiones](/es/docs/modules/guard); con la sincronización del cortafuegos activada, su tráfico se descarta en el kernel.

### Admisión por llamada y permiso tras iniciar sesión {#knock}

La página «Seguridad» del sitio puede usar reglas de [Port Knocking](/es/docs/modules/knock) de dos formas:

- **«Admisión por llamada»**: solo las direcciones de origen con un permiso vigente de la regla de Port Knocking seleccionada pueden acceder a este sitio; el resto de solicitudes se tratan según **Al denegar** (devolver 403 o cerrar la conexión), igual que un rechazo del control de acceso por IP. Los permisos se obtienen con paquetes de llamada o iniciando sesión en un sitio de entrada de permiso. Opcionalmente, «Las direcciones LAN no necesitan permiso»: las direcciones privadas y de enlace local pasan directamente (excepto loopback). Con la opción activada también puedes rellenar «Rangos LAN adicionales», por ejemplo `100.64.0.0/10` para visitantes que llegan por Tailscale, NetBird u otra red superpuesta (modo de interfaz del kernel); esas direcciones, igual que las de «Ajustes globales → Rangos de LAN», tampoco necesitan permiso. Con CGNAT otros clientes del mismo proveedor también pueden usar 100.64.0.0/10, así que pon solo los rangos que usa tu red superpuesta. La admisión solo decide quién puede conectarse al sitio; el inicio de sesión del sitio y de la aplicación sigue aplicándose, y otras personas detrás de la misma IP pública también pueden conectarse, pero deben iniciar sesión. Se recomienda poner además **Al denegar** en **Cerrar conexión**, para que los visitantes no permitidos y los escáneres no vean este sitio;
- **«Permitir tras iniciar sesión»** (`knockGrant`): este sitio actúa como entrada de permiso. Cuando un visitante supera la autenticación básica o web de este sitio, su IP de origen recibe un permiso de la regla de Port Knocking seleccionada, y los sitios, reenvíos de puertos, enrutamientos por protocolo y demás entradas que usan esa regla dejan pasar esa IP de inmediato. La duración predeterminada es de 360 minutos (de 5 minutos a 7 días); en IPv4 se permite una sola dirección y en IPv6, por defecto, todo su /64 (cubre la rotación de direcciones temporales; se puede ajustar de /48 a /128). Los visitantes con sesión iniciada que siguen usando este sitio renuevan el permiso automáticamente. El sitio predeterminado no puede ser entrada de permiso, y una entrada de permiso no puede exigir admisión por la misma regla (los visitantes aún no permitidos no podrían iniciar sesión).

La página de permiso `https://dominio-de-entrada/__gately_knock` (requiere iniciar sesión) muestra las direcciones permitidas y su caducidad, y permite revocar la red actual o todos los permisos. En el móvil, el navegador suele iniciar sesión por IPv6 mientras la app se conecta por IPv4: si en «Sondeo de doble pila» indicas dos dominios de este sitio, uno que solo resuelve a IPv4 (solo registro A) y otro que solo resuelve a IPv6 (solo registro AAAA), ambos añadidos al sitio y cubiertos por su certificado, la página de permiso visita cada uno una vez mediante un enlace firmado de un solo uso y permite también la otra familia de direcciones.

Los permisos se revocan automáticamente cuando:

- se cierra la sesión en el sitio de entrada: se revoca la red actual;
- el usuario se elimina o cambia su contraseña, o una identidad de inicio de sesión de terceros sale de la lista de permitidos;
- el sitio de entrada se desactiva o deja de ser entrada de permiso; los permisos que un administrador obtuvo mediante «Omitir autenticación con sesión de administración» se revocan cuando el sitio de entrada desactiva esa opción;
- la regla de Port Knocking se desactiva o se elimina. Modificar una regla que sigue activa (nombre, puertos, etc.) solo revoca los permisos obtenidos con paquetes de llamada y conserva los obtenidos por inicio de sesión web.

A tener en cuenta:

- Las direcciones de loopback, internas, de enlace local y de CGNAT (100.64.0.0/10, que usan Tailscale y NetBird) nunca se permiten: a través de esos túneles todos los visitantes aparecen con la misma dirección, y permitirla equivaldría a permitir a todos. La página de permisos explica el motivo: las direcciones LAN (incluidas las de «Ajustes globales → Rangos de LAN») no necesitan permiso y los sitios con admisión por llamada y «Las direcciones LAN no necesitan permiso» activado se abren directamente; ante una dirección 100.64.0.0/10 que no está en los rangos de LAN, se indica al administrador que añada los rangos de la red superpuesta a los rangos de LAN;
- Si delante de Gately hay una CDN o un proxy inverso, hay que configurar los [proxies de confianza](#real-ip) para obtener la IP real del visitante; de lo contrario se permite la dirección del proxy;
- Si Gately se ejecuta en una red bridge de Docker, los visitantes externos pueden aparecer con la dirección del puente (172.x), y activar «Las direcciones LAN no necesitan permiso» dejaría pasar a todos; lo mismo ocurre con el tráfico reenviado por frp, túneles y similares sin la IP real;
- Cada usuario puede tener como máximo 16 permisos simultáneos por regla; al superarlos se sustituye el que caduca antes;
- Los permisos se guardan en memoria; tras reiniciar Gately hay que volver a abrir la página de permiso (o cualquier página autenticada del sitio de entrada) para obtenerlos de nuevo.

Si la regla de Port Knocking tiene activado el bloqueo en el cortafuegos, los permisos obtenidos al iniciar sesión también se escriben en el conjunto de aperturas del cortafuegos del sistema; por ejemplo, tras iniciar sesión se puede conectar directamente al puerto SSH protegido. Consulta [Port Knocking](/es/docs/modules/knock#web-grant).

### Listas de IP suscritas

Añade listas en «Ajustes globales → Listas de IP suscritas»: indica la URL de descarga y el intervalo de actualización (24 horas por defecto); si la URL (por ejemplo, GitHub) no es accesible directamente, elige el proxy global de actualizaciones o indica una dirección de proxy en «Proxy de descarga». Gately las descarga periódicamente y las guarda en caché en el directorio de configuración, de modo que tras un reinicio se pueden usar sin conexión a Internet. El contenido admite una IP, un CIDR o un rango `inicio-fin` por línea; lo que va detrás de `#`, `;` o `//` es un comentario. Por ejemplo, para los rangos de IP de provincias y ciudades chinas puedes usar `https://metowolf.github.io/iplist/data/cncity/440000.txt` (provincia de Guangdong) de [metowolf/iplist](https://github.com/metowolf/iplist).

- Las listas de IP permitidas y bloqueadas de los sitios y de las reglas por ruta pueden hacer referencia a varias listas, que se comprueban junto con los rangos escritos a mano; coincidir con cualquiera cuenta como estar en la lista;
- Si el contenido descargado no se puede analizar (por ejemplo, se recibe una página de error), se conserva la lista anterior, se muestra el motivo en la lista y se reintenta al cabo de una hora;
- Hasta que la lista se descarga correctamente cuenta como vacía: una lista de IP permitidas deniega por tanto el acceso y una lista de IP bloqueadas no bloquea nada adicional;
- Al desactivar una lista que sigue referenciada, las listas de IP permitidas que la usan deniegan todos los orígenes y las listas de IP bloqueadas que la usan ya no bloquean ninguno;
- Se rechaza la eliminación de una lista referenciada.

### Reglas por ruta

En «Reglas por ruta», dentro de la página «Seguridad», sobrescribe la autenticación y la configuración de IP del sitio según el prefijo de ruta:

| Campo | Valores |
| --- | --- |
| `prefix` | Un prefijo de ruta que empieza por `/`, como `/admin` |
| `auth` | Heredar del sitio (vacío), `off` (sin autenticación), `on` (autenticación obligatoria) |
| `ipMode` / `ipList` | Heredar del sitio (vacío), `whitelist` o `blacklist`, con una lista de IP o subredes |

Reglas de coincidencia:

- Gana el prefijo más largo;
- La coincidencia respeta los límites de segmento de ruta: `/admin` coincide con `/admin` y `/admin/x`, pero no con `/administrator`;
- La ruta de la petición se normaliza primero (se eliminan `.`, `..` y las barras duplicadas) y después se compara, así que `/public/../admin` se trata como `/admin`;
- Solo se puede configurar una regla para el mismo prefijo.

La opción «Ámbito de autenticación» (`authOptional`): cuando está marcada, la autenticación solo se aplica a las rutas marcadas como «Obligatoria» en las reglas, y el resto de rutas son públicas. Esta opción requiere activar antes la autenticación básica o web.

La opción «Omitir autenticación con sesión de administración» (`adminPass`): al activarla, los administradores con sesión en la consola de Gately dejan de autenticarse en este sitio (autenticación básica o web). Requiere un dominio de inicio de sesión único en [usuarios compartidos](#shared-users) y abrir la consola por HTTPS a través de un sitio de ese dominio (abrirla directamente por IP y puerto, o por HTTP, no genera credencial): cuando el administrador visita la consola, el sitio escribe en el dominio una credencial `gately_admin` que solo vale para la autenticación de sitios, no se reenvía a las aplicaciones de backend y no permite llamar a las API de administración. La credencial está ligada a esa sesión y deja de valer al instante al cerrar sesión, cerrar sesión en todos los dispositivos, cambiar la contraseña o caducar la sesión; las cuentas de solo lectura no la reciben. La identidad del visitante se registra como `gately:usuario` y las cuentas propias del sitio siguen funcionando.

Con varios dominios de inicio de sesión único, la credencial solo se escribe en el dominio del sitio por el que el administrador abrió la administración; para que los sitios de otro dominio tampoco pidan autenticación, abre la administración una vez a través de un sitio de ese dominio. Los sitios fuera de todos los dominios de inicio de sesión único (por ejemplo la administración en `vanjay.cn`, el sitio en `thevast.uk` y solo `vanjay.cn` configurado) no se ven afectados por la opción y mantienen su propia autenticación.

La opción «Confiar en usuarios autenticados» (`trustAuthUsers`): cuando está marcada, los visitantes autenticados por la autenticación de Gately de este sitio omiten el WAF y sus solicitudes no cuentan en el sondeo de rutas web de la prevención de intrusiones. Sirve para cuando el WAF o las reglas de 404 / rutas señuelo bloquean por error a sus propios usuarios. Solo cuentan las credenciales emitidas por Gately: sesiones de autenticación web y de inicio de sesión de terceros, inicio de sesión único de usuarios compartidos, administradores con sesión iniciada en la administración cuando «Omitir autenticación con sesión de administración» está activado (credencial puente) y autenticación básica (las credenciales básicas solo se consideran de confianza tras verificarse por primera vez y dejan de serlo en cuanto cambia la contraseña o se elimina el usuario); la autenticación delegada y los enlaces compartidos no cuentan. En el inicio de sesión de terceros solo son de confianza las identidades que la lista de permitidos enumera una a una (se comparan con la cuenta o uno de sus alias, como el ID numérico de GitHub o el sub de OIDC); las identidades permitidas mediante un comodín como `github:*` inician sesión y acceden con normalidad, pero sus solicitudes siguen pasando por el WAF y el sondeo de rutas, porque un comodín admite a cualquiera que pueda registrar una cuenta en ese proveedor. Las direcciones bloqueadas, el control de acceso por IP y país y el límite de velocidad siguen aplicándose, y los inicios de sesión fallidos se siguen contando. Esta opción requiere activar antes la autenticación básica o web; las solicitudes de usuarios autenticados dejan de estar protegidas por el WAF, así que actívela solo si los usuarios son de confianza.

Con Gately en dos niveles (un Gately externo, por ejemplo en un VPS, solo hace WAF y proxy inverso, y un Gately interno gestiona el inicio de sesión), la instancia externa no puede verificar las sesiones emitidas por la interna, así que use la marca de autenticación: introduzca la misma «Clave de la marca de autenticación» en la configuración global del servicio web de ambas (al menos 16 caracteres; pulse «Generar» y cópiela al otro lado), active «Confiar en usuarios autenticados» en el sitio interno y marque «Reenviar las cookies de inicio de sesión de Gately» y «Confiar en la marca de autenticación del backend» (`trustBackendAuth`, disponible cuando el sitio no activa autenticación propia) en el sitio de proxy inverso externo. Para usuarios autenticados de confianza, la instancia interna devuelve una marca firmada en la cabecera de respuesta `X-Gately-Auth`, vinculada a un hash de la credencial que usó la solicitud (cookie de sesión o cabecera Authorization), válida 5 minutos y renovada en cada respuesta. Cuando la instancia externa verifica la firma y confirma que la marca está vinculada a la credencial de la solicitud actual, las solicitudes posteriores con esa credencial omiten el WAF externo y no cuentan en el sondeo de rutas. La primera solicitud con una credencial sigue pasando por el WAF externo (el WAF revisa la solicitud antes de reenviarla al backend). Un Gately con clave configurada elimina la cabecera del mismo nombre escrita por las aplicaciones backend, y la marca nunca se devuelve al visitante; una marca interceptada o reproducida desde una caché no puede dejar pasar otra credencial. Cambiar o vaciar la clave anula de inmediato lo que la instancia externa dejaba pasar; tras terminar una sesión interna, la instancia externa puede seguir omitiendo el WAF para esa credencial hasta 5 minutos, pero la solicitud en sí la rechaza la autenticación interna.

### Enlaces temporales para compartir

Cuando la autenticación básica o web está activada, puedes crear enlaces para compartir de un sitio, de modo que los visitantes accedan sin cuenta:

| Campo | Descripción |
| --- | --- |
| Nombre | Una etiqueta, como «Para Alice» |
| Caducidad | Vacío para que no caduque |
| Usos `maxUses` | Número máximo de veces que se puede canjear el enlace; 0 significa sin límite. El contador se reinicia tras un reinicio |
| Límite de ruta `pathPrefix` | Si no está vacío, el enlace solo puede acceder a las rutas bajo este prefijo; debe empezar por `/` |

Un visitante abre `https://dominio/cualquier-ruta?_gs=token` para canjear una sesión. Tras un canje correcto, el servidor establece una cookie de acceso sin inicio de sesión y redirige a la dirección sin el parámetro `_gs`. La sesión dura como máximo 24 horas y nunca más allá de la caducidad del enlace. Un token no válido se trata como una visita normal y no revela el motivo del fallo. Las sesiones ya emitidas dejan de ser válidas de inmediato al eliminar el enlace. El token se genera al guardar (de al menos 16 caracteres) y el enlace completo se puede copiar desde la interfaz.

### Límite de intentos de autenticación y bloqueo automático

- Tras 10 autenticaciones fallidas desde la misma IP de origen en 15 minutos, los intentos posteriores se rechazan durante un tiempo;
- En «Ajustes globales → Bloqueo automático → Bloquear por fallos de autenticación», introduce un número de minutos (de 0 a 43200); la IP de origen se bloquea al llegar a 10 fallos. 0 significa sin bloqueo, solo limitación de intentos;
- Cuando se activa un bloqueo automático se publica un evento `AuthBanned`, que se puede enviar por el [Centro de notificaciones](/es/docs/modules/notify);
- Las direcciones IPv6 se cuentan y se bloquean por subred /64.

### Lista de bloqueos

La lista de bloqueos de «Ajustes globales» muestra las IP bloqueadas actualmente, el motivo (fallos de autenticación repetidos o bloqueo manual) y la hora de expiración, y cada entrada se puede levantar con «Desbloquear». También puedes bloquear manualmente: introduce una IP y un número de horas (de 1 a 720, es decir, 30 días como máximo); la API usa 24 horas por defecto. Las direcciones de loopback y las de los proxies de confianza no se pueden bloquear manualmente, por el motivo indicado más abajo en **Cerrar y bloquear**. Marca **Permanente** para bloquear sin caducidad (seconds -1 en la API).

La lista de bloqueos se comparte con [Prevención de intrusiones](/es/docs/modules/guard): con el módulo activado, aquí solo se muestra el número de bloqueos y un enlace a su página para gestionarlos. Los bloqueos también afectan al reenvío de puertos, STUN y otros servicios, y se descartan en el cortafuegos del sistema si la sincronización está activada; con «Ignorar direcciones de la LAN» activado, esas direcciones nunca se bloquean automáticamente.

### Filtro de países con GeoIP

El «Filtro de países» de un sitio tiene tres modos: desactivado, permitir solo y denegar. Introduce códigos de país ISO de dos letras separados por comas, como `CN, HK, US`. Cuando está activado se requiere al menos un país.

- El filtrado depende de una base de datos GeoIP, que debes importar antes en «Ajustes globales → Base de datos GeoIP»: sube un archivo `.mmdb` (también sirve un `.mmdb.gz` o el archivo `.tar.gz` que ofrece MaxMind) o introduce una URL de descarga («Proxy de descarga» usa por defecto el proxy global de actualizaciones; sin proxy de actualizaciones configurado, la conexión es directa). Se admiten MaxMind GeoLite2, DB-IP y otras bases de datos de países o ciudades; el límite de subida es de 257 MB, y la base descomprimida puede ocupar hasta 256 MB;
- Si no hay ninguna base de datos cargada, el filtrado no tiene efecto (todos los visitantes pasan) y la interfaz muestra un aviso;
- Las direcciones de redes privadas siempre se permiten, incluido el rango CGNAT 100.64.0.0/10 que usan Tailscale, NetBird, Cloudflare WARP y redes superpuestas similares;
- En el modo «Denegar», se permiten las direcciones cuyo país no se encuentra en la base de datos.

### Ubicación de IP {#ip-geo}

Con una base GeoIP importada, la interfaz de administración muestra la ubicación de las direcciones IP allí donde las lista: auditoría de visitantes, IP de origen principales en las estadísticas del sitio, conexiones en vivo, listas de bloqueo (también en la protección contra intrusiones), registros de los módulos, IP activas en la topología de red (ocultas mientras el enmascarado está activo), la auditoría de operaciones y las direcciones permitidas por el golpeo de puertos.

- Una base de países muestra solo el país; una base de ciudades (como DB-IP City Lite o MaxMind GeoLite2-City) muestra además la región y la ciudad. Los nombres siguen el idioma de la interfaz y, si la base no lo tiene, se usa el inglés. La base de ciudades de DB-IP solo trae nombres en inglés; en la interfaz en chino, las provincias y ciudades (y distritos y calles frecuentes) de China continental, Hong Kong, Macao y Taiwán se muestran en chino mediante una tabla integrada, y los nombres que no están en ella quedan en inglés;
- Las direcciones privadas y locales se marcan como «LAN» sin necesidad de base; en los registros no se marcan;
- Las consultas usan solo la base importada en esta máquina; las direcciones de los visitantes no se envían a terceros;
- Se desactiva en «Ajustes globales → Mostrar ubicación de IP»; el ajuste solo afecta a este navegador;
- La región y la ciudad proceden de bases de direcciones públicas. Las direcciones IPv6 y de redes móviles suelen ubicarse donde las registró el operador, así que tómalas como orientación.

## Backends por ruta

Para un sitio de proxy inverso, envía las peticiones bajo un prefijo de ruta a otros backends, como `location /api/ { proxy_pass ...; }` de nginx. Añádelos en «Backends por ruta», en la página «Básico» del editor del sitio.

| Campo | Descripción |
| --- | --- |
| `prefix` | Un prefijo de ruta como `/api/`. La coincidencia respeta los límites de segmento de ruta: `/api` y `/api/` coinciden ambos con `/api` y `/api/x`, pero no con `/apix` |
| `targets` | Los backends de esta ruta, escritos como los backends del sitio. Si está vacío, se usan los del sitio y solo se añaden las cabeceras siguientes |
| `requestHeaders` | Cabeceras de petición añadidas para esta ruta, una `Clave: Valor` por línea. Se aplican después de las del sitio, y una cabecera con el mismo nombre sustituye a la del sitio |
| `stripPrefix` | Si está activo, el prefijo de la ruta se elimina antes de reenviar: `/api/zyqd/abc` llega al backend como `/abc`, igual que nginx `proxy_pass http://backend/;`. La ruta de la dirección del backend se antepone a la ruta restante; la query se conserva. Desactivado por defecto |
| `upstreamH2c` | Indica si esta ruta conecta con los backends http:// mediante HTTP/2 en claro (h2c): sin definir sigue el ajuste del sitio, `true` lo activa y `false` lo desactiva. Cuando un dominio sirve páginas web y gRPC (como NetBird), deje el ajuste del sitio desactivado y ponga `true` solo en las rutas gRPC. Una ruta que sigue el backend del sitio y solo cambia h2c abre sus propias conexiones al mismo backend |

- Gana el prefijo más largo. Por defecto la ruta se reenvía sin cambios; con `stripPrefix` se elimina antes el prefijo (la ruta se normaliza para `//`, `.` y `..` antes de quitar el prefijo, por lo que los segmentos con punto no pueden saltarse el prefijo);
- Al importar nginx, un `proxy_pass` con URI como `location /api/ { proxy_pass http://backend/; }` se convierte en una regla con `stripPrefix` activo; si el URI coincide con el prefijo o no hay URI, la ruta se reenvía sin cambios;
- Los demás ajustes del sitio, como la opción de Host, las comprobaciones de certificado, las cabeceras reenviadas, el protocolo PROXY, la política de balanceo de carga y las comprobaciones de estado, se aplican a todos los backends por ruta;
- La compresión, el límite de peticiones, la caché y las reescrituras se aplican a todo el sitio.

## Repartir por usuario {#user-routes}

Para un sitio de proxy inverso, envía las peticiones de cada usuario con sesión iniciada a sus propios backends, como `map $remote_user $backend` de nginx. Primero el sitio necesita autenticación básica, autenticación web o autenticación delegada. Después añade reglas en «Repartir por usuario», en la página «Seguridad» del editor del sitio: cada regla indica un conjunto de usuarios y los backends de esos usuarios, escritos como los backends del sitio.

Los sitios de redirección, archivos estáticos, panel de navegación y texto fijo también pueden enrutar por usuario: los usuarios que coinciden con una regla pasan por proxy inverso a los backends de esa regla, y los usuarios no listados y los visitantes sin sesión en rutas públicas reciben la respuesta normal del tipo de sitio. Por ejemplo, los administradores llegan al backend de administración y los demás usuarios con sesión se redirigen a una página de ayuda o ven un texto fijo de «sin acceso». En ese caso, las opciones de backend de la pestaña Básico y el balanceo de carga, los tiempos de espera del backend y las comprobaciones de salud de la pestaña Tráfico se aplican a los backends por usuario; la caché de respuestas sigue siendo solo para sitios de proxy inverso. Los sitios que cierran la conexión no pasan por la autenticación y no pueden enrutar por usuario.

Los usuarios se reconocen por estos identificadores:

- El nombre de un usuario del sitio o de un [usuario compartido](#shared-users);
- En el inicio de sesión de terceros, `proveedor-key:identificador`, por ejemplo `github:octocat`; los demás identificadores de esa identidad también coinciden;
- En la autenticación delegada, el `Remote-User` copiado de la respuesta del servicio de autenticación.

Reparto:

- Los usuarios no listados, y los visitantes sin sesión en rutas públicas (rutas que no requieren autenticación), usan los backends del sitio. En las rutas públicas, un visitante que ya inició sesión con la autenticación web también se reparte según su identidad, de modo que las páginas de una misma aplicación llegan al mismo backend;
- Los backends por ruta con backends propios (consulta la sección anterior) tienen prioridad; los que solo añaden cabeceras usan los backends del usuario;
- Con la caché de respuestas en memoria activada, la clave de caché incluye la regla de usuario elegida y, si se configura [Pasar identidad](#identity-headers), también la identidad enviada al backend, de modo que no se mezclan respuestas de backends o usuarios distintos.

Al guardar se comprueba que el sitio tiene la autenticación activada, que cada regla tiene al menos un usuario y backends válidos y que ningún usuario aparece en dos reglas. En la lista de sitios, un sitio con reglas por usuario muestra una etiqueta con el número de reglas.

### Pasar identidad {#identity-headers}

«Pasar identidad» envía la identidad del usuario con sesión iniciada al backend en cabeceras de petición, para apps que identifican a los usuarios por cabecera; Firefly III, por ejemplo, identifica las cuentas por `Remote-Email`. Cada fila elige un campo y un nombre de cabecera:

| Campo | Cabecera habitual | Origen |
|---|---|---|
| Nombre de usuario | `Remote-User` | El nombre del usuario del sitio o del usuario compartido; `clave-de-proveedor:id` para el inicio de sesión de terceros; `Remote-User` para la autenticación reenviada |
| Correo | `Remote-Email` | El correo del usuario compartido, o el `Remote-Email` copiado por la autenticación reenviada |
| Nombre visible | `Remote-Name` | El nombre visible del usuario compartido, o el `Remote-Name` copiado por la autenticación reenviada |
| Grupos | `Remote-Groups` | Los grupos del usuario compartido (separados por comas), o el `Remote-Groups` copiado por la autenticación reenviada |

- «Añadir cabeceras Remote-* habituales» añade de una vez las filas de la tabla para los campos que aporta el método de inicio de sesión actual;
- El correo, el nombre visible y los grupos solo se pueden elegir en sitios con [usuarios compartidos](#shared-users) o autenticación reenviada; los usuarios del sitio y el inicio de sesión de terceros solo tienen nombre de usuario. Al cambiar los datos de un usuario compartido, las sesiones abiertas envían los valores nuevos al instante; un usuario del sitio con el mismo nombre que un usuario compartido solo envía el nombre de usuario cuando inicia sesión con la contraseña del usuario del sitio;
- La autenticación reenviada solo confía en las cabeceras que copia: si `Remote-Email` y similares no están en la lista de copia, las mismas cabeceras enviadas por el visitante nunca se toman como identidad; si el servicio de autenticación no devuelve `Remote-User`, tampoco se envía nada más;
- Las mismas cabeceras enviadas por el visitante se eliminan siempre, también las escritas con guion bajo en lugar de guion (como `Remote_Email`), así que no se pueden falsificar; los visitantes sin sesión o que llegan por un enlace compartido no reciben ninguna identidad, y una cabecera no se envía si su valor está vacío;
- Al guardar se comprueba que los nombres de cabecera son válidos y no se repiten (sin distinguir mayúsculas, `-` y `_` cuentan como iguales), que no son cabeceras que afectan al reenvío o a la autenticación, como `Host`, `Cookie`, `Authorization` o `X-Forwarded-For`, y que no coinciden con las cabeceras de petición del sitio o de una regla de ruta, que sobrescribirían el resultado de la autenticación; como máximo 16 filas;
- «Pasar nombre de usuario» de versiones anteriores aparece como una fila de nombre de usuario al editar el sitio y pasa a esta lista al guardar.

## Mejoras del proxy inverso

Estas opciones están en la página «Tráfico» del editor del sitio.

### Backends, peso y reserva

La lista de backends admite una dirección por línea, seguida opcionalmente de parámetros:

```text
http://10.0.0.2:8080 weight=3
http://10.0.0.3:8080 backup
```

- `weight=N`: peso, un entero de 1 a 100, por defecto 1;
- `backup`: un backend de reserva que solo se usa cuando todos los backends que no son de reserva no están disponibles. Cuando todos los backends no están disponibles, se vuelven a probar los que no son de reserva.
- Cuando no se puede conectar con un backend (conexión rechazada, inalcanzable o tiempo de conexión agotado), la misma petición se reintenta al momento en el siguiente backend, primero en otros backends principales y después en los de respaldo, con un máximo de 3 backends. En ese punto la petición aún no se ha enviado, así que reenviar POST y peticiones similares es seguro. Los fallos tras establecer la conexión no se reintentan, y el backend fallido sigue contando para la comprobación pasiva.

### Política de balanceo de carga

| Opción de la interfaz | `lbPolicy` | Descripción |
| --- | --- | --- |
| Round robin (ponderado) | Vacío | Por defecto |
| Aleatorio (ponderado) | `random` | |
| Hash de IP (sesiones persistentes) | `ip_hash` | La misma IP de cliente siempre va al mismo backend |
| Menos conexiones | `least_conn` | Elige el menor valor de conexiones / peso |

### Comprobaciones de estado

El interruptor de comprobación activa está desactivado por defecto. Campos y valores por defecto una vez activado:

| Campo | Por defecto | Rango |
| --- | --- | --- |
| Modo `mode` | `http` | `http` (solicita la ruta de comprobación; un código de estado inferior a 400 cuenta como saludable) o `tcp` (solo prueba la conexión) |
| Ruta `path` | `/` | Empieza por `/`, solo en modo http |
| Intervalo `interval` | 10 segundos | De 1 a 3600 |
| Tiempo de espera `timeout` | 3 segundos | De 1 a 60 |
| Fallos consecutivos `fails` | 3 fallos lo marcan como no disponible | De 1 a 20 |
| Éxitos consecutivos `passes` | 2 éxitos lo recuperan | De 1 a 20 |

Si está activado el envío del protocolo PROXY al backend, las comprobaciones HTTP cambian automáticamente a TCP.

Las comprobaciones pasivas siempre están activas: entre varios backends, uno con 3 fallos de conexión consecutivos se pausa durante 30 segundos antes de volver a sondearlo (un backend único sin comprobación activa nunca se retira). Una vez activadas las comprobaciones activas, la recuperación se decide por completo según sus resultados. Cuando cambia el estado de un backend, se publican los eventos de backend caído y backend recuperado, que se pueden enviar por el [Centro de notificaciones](/es/docs/modules/notify).

### Tiempos de espera del backend {#backend-timeouts}

Tiempos de espera de las conexiones de un sitio de proxy inverso con sus backends, en segundos; 0 usa el valor predeterminado. Los backends por ruta y por usuario usan los mismos ajustes.

| Campo | Predeterminado | Rango | Significado |
| --- | --- | --- | --- |
| Conexión `timeouts.connect` | 10 s | 1 a 300 | Establecer la conexión TCP con el backend |
| Negociación TLS `timeouts.tlsHandshake` | 10 s | 1 a 300 | Completar la negociación TLS con un backend HTTPS |
| Cabeceras de respuesta `timeouts.responseHeader` | Sin límite | 1 a 86400 | Esperar las cabeceras de respuesta del backend una vez enviada la petición con su cuerpo |

- El tiempo de espera de cabeceras solo cubre la espera hasta que llegan; el cuerpo de la respuesta, las descargas y las conexiones largas como WebSocket y SSE no se ven afectados después. En subidas grandes el tiempo empieza a contar cuando el cuerpo de la petición se ha enviado por completo;
- Al agotarse se devuelve 504 (Gateway Timeout); otros errores, como una conexión rechazada, devuelven 502. Los tiempos agotados cuentan para la comprobación pasiva igual que los fallos de conexión;
- Aumenta el tiempo de conexión para backends que arrancan despacio o están detrás de enlaces lentos; fija un tiempo de cabeceras cuando un backend bloqueado deba fallar pronto.

### Tiempos de espera del visitante {#client-timeouts}

Tiempos de inactividad hacia los visitantes, en segundos; 0 usa el valor predeterminado de 60 segundos (igual que los valores predeterminados de `client_body_timeout` y `send_timeout` en nginx). Todos los tipos de sitio salvo Cerrar conexión pueden configurarlos.

| Campo | Predeterminado | Rango | Significado |
| --- | --- | --- | --- |
| Cuerpo de la petición `clientTimeouts.readIdle` | 60 s | 1 a 3600 | Espera máxima de una sola lectura del cuerpo de la petición |
| Respuesta `clientTimeouts.writeIdle` | 60 s | 1 a 3600 | Espera máxima de una sola escritura de la respuesta |

- Solo se mide una lectura o escritura que se queda bloqueada, así que las subidas y descargas grandes que avanzan, el tiempo de espera al backend y las conexiones largas como WebSocket no se ven afectados;
- Corta a los visitantes que envían el cuerpo o leen la respuesta de forma extremadamente lenta (slowloris, slow read) para que no ocupen conexiones durante mucho tiempo;
- Agotar la lectura del cuerpo devuelve 408 y cierra la conexión sin contar para la comprobación pasiva del backend; agotar la escritura cierra la conexión;
- Se aplica a HTTP/1, HTTP/2 y HTTP/3.

### Compresión

La compresión se puede activar en los sitios de proxy inverso, archivos estáticos y texto fijo (no en los de redirección). Según `Accept-Encoding`, se prefiere `br` y después `gzip`.

- Solo se comprime el contenido de tipo texto: `text/*`, JSON, JavaScript, XML, XHTML, RSS / Atom, WebAssembly y SVG; se excluye `text/event-stream`;
- Las respuestas cuyo `Content-Length` declarado es inferior a 256 bytes se dejan tal cual;
- Las respuestas que ya tienen un `Content-Encoding` se dejan tal cual; las peticiones de actualización a WebSocket pasan directamente;
- Tras la compresión, los ETag fuertes se convierten en ETag débiles.

### Límite de peticiones por IP

Limitación de peticiones con token bucket por IP de cliente. Campos:

| Campo | Descripción |
| --- | --- |
| `rate` | Peticiones permitidas por segundo |
| `burst` | Capacidad de ráfaga. Cuando se define `rate` y `burst` es 0, por defecto vale `rate` redondeado hacia abajo más 1 |
| `maxConns` | Máximo de peticiones simultáneas por IP; 0 significa sin límite |

Cuando el límite de peticiones está activado, se debe definir al menos uno de `rate` y `maxConns`.

### Caché de respuestas en memoria

Se aplica solo a los sitios de proxy inverso. La caché vive en memoria y usa expulsión LRU.

| Campo | Por defecto | Rango |
| --- | --- | --- |
| Duración por defecto `ttl` | 0 | De 0 a 30 días (en segundos). Cuando el origen no declara ninguna directiva de caché, las respuestas 200 se almacenan durante este tiempo; 0 significa que solo se almacenan las respuestas que el origen permite explícitamente |
| Capacidad de la caché `maxMb` | 64 | De 1 a 4096 MB |

Reglas de caché:

- Solo se almacenan las peticiones GET, y la petición no debe contener la cabecera `Range` ni `Cache-Control: no-cache`;
- Las peticiones con credenciales no se almacenan: una cabecera entre `Authorization`, `Proxy-Authorization`, `Cookie`, `X-Api-Key`, `X-Auth-Token`, `X-Access-Token`, `X-CSRF-Token`, `X-Emby-Token`, `X-Emby-Authorization`, `X-MediaBrowser-Token`, `X-Plex-Token`, `X-Jellyfin-Token`, o un parámetro de consulta `api_key`, `X-Plex-Token`, `token`, `access_token` (los nombres de parámetro no distinguen mayúsculas);
- Una cabecera `Cookie` que solo lleva las cookies de inicio de sesión propias de Gately no cuenta como credencial y se almacena como siempre: siempre para la cookie `gately_admin` de la sesión de administración emitida por esta instancia (con el reenvío de cookies de inicio de sesión de Gately activado, una credencial del mismo nombre que esta instancia no puede verificar se reenvía al backend y cuenta como credencial), y para `gately_sso` del inicio de sesión único, la sesión del sitio `gately_site_*` emitida por esta instancia (una cookie con ese nombre no emitida por esta instancia llega intacta al backend y sigue contando como credencial) y `gately_oauth_nonce` del inicio de sesión de terceros cuando el sitio no activa «Reenviar las cookies de inicio de sesión de Gately» (la caché está después de la autenticación, así que los visitantes sin sesión nunca llegan a ella); cualquier otra cookie o una cabecera ilegible sigue impidiendo el almacenamiento;
- Las peticiones cuya ruta original contiene `;`, `\`, `%2F`, `%5C` (sin distinguir mayúsculas) no se almacenan, porque tras la normalización el backend puede interpretar esas rutas de otra forma;
- Solo se almacenan las respuestas con estado 200; se omite una respuesta si contiene `Set-Cookie`, `Vary: *` o un `Cache-Control` con `no-store` / `private` / `no-cache`;
- El `Vary` de la respuesta solo puede incluir `Accept-Encoding`, y además `Origin` cuando el sitio tiene CORS activado; cualquier otra cabecera en `Vary` deja la respuesta fuera de la caché, igual que un `Access-Control-Allow-Origin` del backend distinto de `*`;
- Con CORS activado en el sitio, las entradas en caché no guardan las cabeceras CORS que Gately escribió para el origen del visitante; en un acierto se generan de nuevo a partir del `Origin` de la petición actual;
- Se respeta primero `s-maxage` y después `max-age`;
- Una entrada individual está limitada a 4 MB y también a un máximo de una cuarta parte de la capacidad total;
- Un acierto devuelve las cabeceras `X-Cache: HIT` y `Age`, y un fallo devuelve `X-Cache: MISS`;
- La clave de caché incluye el Host, la URI completa de la petición y `Accept-Encoding`; con el [reparto por usuario](#user-routes), incluye también la regla de usuario elegida, y la identidad enviada al backend cuando se configura [Pasar identidad](#identity-headers).

Caché por ruta (`rules`, «Caché por ruta» en la pestaña «Tráfico» del editor del sitio, hasta 200 reglas):

| Campo | Descripción |
| --- | --- |
| `path` | Ruta que se compara. Empieza por `/`, no contiene espacios, `?` ni `#`, ni segmentos `.` o `..` ni `/` consecutivas, y es única dentro del sitio. No puede contener `%` (escribe la ruta decodificada, como `/中文/*`) y distingue mayúsculas de minúsculas. Sin `*` se compara como prefijo en límites de segmento: `/api` coincide con `/api` y `/api/x`, y deja fuera `/apix`; con `*` se compara la ruta completa como comodín, y `*` coincide con cualquier carácter, incluida `/`, como `/api/products/*` o `/static/*.js` |
| `noCache` | Activado equivale a «No cachear»: la ruta no lee ni escribe la caché |
| `ttl` | Duración de la caché, de 0 a 30 días (en segundos); 0 usa la duración por defecto del sitio |
| `override` | Activado equivale a «Forzar caché»: se ignoran `no-store`, `no-cache` y `max-age` del `Cache-Control` del backend y las respuestas 200 se almacenan durante la duración indicada; si el backend declara `private`, no se almacenan; la regla o el sitio necesitan una duración mayor que 0 |

- La interfaz ofrece tres modos: «Cachear» respeta el `Cache-Control` del backend y usa la duración cuando el backend no declara nada; «Forzar caché» corresponde a `override`; «No cachear» corresponde a `noCache`;
- Gana la regla más específica: se comparan primero las reglas con más caracteres al quitar `*`, y en caso de empate se mantiene el orden configurado; las rutas que no coinciden con ninguna regla usan los valores por defecto del sitio. Para cachear solo ciertas rutas, configura `/` como no cachear;
- Las reglas comparan la ruta de la petición normalizada, así que `//api` y `/x/../api` se tratan como `/api`;
- En cualquier modo, las peticiones con credenciales indicadas arriba, las peticiones cuya ruta contiene `;` y similares, y las respuestas con `Set-Cookie`, `Vary: *` o `Cache-Control: private` nunca se almacenan;
- Las respuestas con caché forzada se comparten entre todos los visitantes; úsala solo para contenido igual para todos, como recursos estáticos. No la uses si el backend omite la autenticación según la IP de origen (por ejemplo, sin inicio de sesión desde la LAN), o el contenido visto por visitantes de la LAN se serviría desde la caché a visitantes de Internet.

Ver y vaciar la caché: al editar un sitio guardado, la pestaña «Tráfico» muestra el número de entradas y el tamaño de la caché en ejecución del sitio («Caché actual»), con «Actualizar» y «Vaciar todo», y cada regla puede vaciar la caché de su ruta. La API correspondiente:

- `GET /api/webservice/cache?listener=&site=` devuelve `enabled`, `entries`, `bytes` y `maxBytes`; `site` es la clave del sitio, `default` para el sitio por defecto; devuelve 404 si el sitio no existe o su listener no está en ejecución;
- `POST /api/webservice/cache/purge` con el cuerpo `{"listener", "site", "path"}`: un `path` vacío vacía toda la caché del sitio; con un valor, solo las entradas cuya ruta coincide, con la misma sintaxis y comparación que el `path` de una regla; devuelve el número de entradas eliminadas `removed` y el estado posterior, y 400 si el sitio no tiene la caché activada.

### Reescritura y redirección de rutas

Las reglas se evalúan en orden y la evaluación se detiene en la primera coincidencia.

| Campo | Descripción |
| --- | --- |
| `pattern` | Una expresión regular que se compara con la ruta de la petición, como `^/old/(.*)$` |
| `to` | El resultado de la sustitución; usa `$1` para referirte a los grupos |
| `redirect` | Desactivado para una reescritura interna (la ruta reescrita se envía al backend y el destino debe empezar por `/`); activado para una redirección |
| `code` | Código de estado de la redirección 301 / 302 / 307 / 308, por defecto 302 |

Las redirecciones conservan los parámetros de consulta originales. El destino de una redirección puede contener `{host}`, el dominio que usó el visitante. Las reglas de redirección se ejecutan antes de la autenticación, como `location = / { return 302 ...; }` de nginx, de modo que una ruta como `/` puede enviar a los visitantes a otro sitio sin pedirles que inicien sesión.

## Páginas de error {#error-pages}

La pestaña «Páginas de error» del editor de sitios define las páginas 404 y 5xx que ven los visitantes. Por defecto se usa el estilo propio de Gately; puedes cambiarlo por uno de los 10 estilos integrados (Minimalista, Terminal, Neón, Cielo estrellado, Periódico, Brutalista, Aurora, Píxel, Plano, Cadena de estado) o usar una página propia. Todos los estilos se adaptan a pantallas de móvil, el texto sigue el idioma del navegador del visitante y el botón con forma de ojo, abajo a la derecha de la tarjeta, permite previsualizar distintos códigos de estado en tamaño de escritorio y de móvil.

- Alcance: las páginas 404 y 5xx que Gately genera para un sitio, por ejemplo el 502 cuando no se alcanza el backend, el 404 cuando no existe un archivo estático, el 503 cuando el destino de una redirección no está disponible temporalmente y el error cuando el servicio de autenticación de reenvío no está disponible. Si un sitio estático tiene una «Página 404», esta sigue teniendo prioridad cuando falta un archivo. El 403 del control de acceso y el 429 de la limitación de tasa no se ven afectados.
- Sitio predeterminado: su configuración se aplica también al 404 que se muestra cuando ningún sitio coincide con el dominio solicitado, incluso si el sitio predeterminado está desactivado.
- Los clientes que no son navegadores (`curl`, llamadas a la API, etc.) siguen recibiendo un error en texto plano, como antes.

### Interceptar errores del backend {#intercept-errors}

Un sitio de proxy inverso puede activar «Interceptar errores del backend» para sustituir los códigos de estado indicados que devuelve el backend por la página seleccionada arriba, como `proxy_intercept_errors on` más `error_page` en nginx. Separa los códigos con comas; se admiten rangos y abreviaturas, por ejemplo `404, 500-599` o `5xx`, y solo se aceptan valores de 400 a 599.

- Solo se sustituyen las peticiones con las que el navegador abre una página (`Accept` contiene `text/html`). Las peticiones de API, imágenes, scripts, etc. conservan la respuesta del backend, así que el 404 en JSON de una aplicación de una sola página nunca se cambia por una página web.
- Se conservan el código de estado y cabeceras como `Set-Cookie` y `Retry-After`; se eliminan las cabeceras que describen el cuerpo original (codificación de contenido, `ETag`, etc.). Las peticiones `HEAD` devuelven solo cabeceras.
- «Opciones en lote» permite cambiar el estilo de la página de error de varios sitios a la vez; la configuración de intercepción de cada sitio no cambia.

### Páginas personalizadas {#custom-error-pages}

Las páginas personalizadas se guardan en una biblioteca de páginas que se gestiona en «Ajustes globales → Páginas de error personalizadas» o con «Gestionar páginas personalizadas» en la pestaña «Páginas de error» de un sitio; varios sitios pueden compartir la misma página. Una página puede tener dos orígenes:

- Subida o pegado: elige un archivo `.html` / `.htm` (UTF-8, hasta 256 KB) o pega el código directamente. El contenido se guarda en la configuración y se puede seguir editando.
- Archivo del servidor: indica la ruta absoluta de un archivo `.html` / `.htm` (en Docker, una ruta dentro del contenedor). En cada uso se comprueba si el archivo ha cambiado. Un enlace simbólico también debe apuntar a un archivo HTML, y se rechazan los archivos cuyo contenido no parezca HTML. Si el archivo se elimina o su contenido deja de ser válido, los visitantes ven el estilo predeterminado y la página aparece como no disponible en la biblioteca.

Las páginas pueden usar marcadores de posición, que se sustituyen por los datos del error actual y se escapan como HTML al generar la salida:

| Marcador | Contenido |
| --- | --- |
| `{code}` | Código de estado, como 502 |
| `{status}` | Frase de estado en inglés, como Bad Gateway |
| `{title}`, `{detail}` | Título y descripción del error, en el idioma del visitante |
| `{host}`, `{path}` | Dominio y ruta solicitados |
| `{time}` | Hora del error (UTC) |

Antes de guardar se comprueban automáticamente la seguridad y la usabilidad, y se muestra una vista previa:

- Una página de error comparte origen con el sitio. Para evitar que se use para robar cookies o falsificar acciones, al guardar se eliminan scripts, atributos de evento como `onclick`, enlaces `javascript:`, iframes, objetos de plugin, formularios, `<base>`, `<meta http-equiv>` (redirecciones automáticas, etc.) y construcciones de estilo peligrosas; el resultado de la comprobación enumera lo que se ha eliminado.
- La salida lleva `Content-Security-Policy: sandbox; default-src 'none'; ...`: la página se ejecuta en un sandbox aislado, por lo que los scripts inyectados no pueden ejecutarse, y solo se cargan los estilos en línea y las imágenes o fuentes incrustadas como `data:`, de modo que la dirección del visitante no se filtra a terceros. Las hojas de estilo, imágenes y fuentes externas y las direcciones relativas del sitio no se cargan, y la comprobación lo advierte; escribe los estilos en `<style>` e incrusta imágenes y fuentes como `data:`.
- Se rechaza guardar si el contenido está vacío, no es UTF-8, supera el tamaño máximo o no es HTML. Si falta `viewport`, la declaración de codificación no es UTF-8 o no se usa ningún marcador, se muestra una sugerencia.

## Estadísticas de acceso y monitorización

### Estadísticas del sitio {#site-stats}

En un listener en ejecución, pulsa «Estadísticas» en la fila de un sitio para abrir la ventana de estadísticas, donde puedes elegir la última hora, las últimas 6 horas o las últimas 24 horas:

- Estadísticas de acceso por minuto: un punto por minuto, conservadas durante las últimas 24 horas, con una curva de número de peticiones y curvas de errores 4xx / 5xx;
- Tiempo hasta el primer byte: P50 / P95 por minuto y el P95 máximo del rango elegido. La latencia va desde la llegada de la petición hasta el envío de las cabeceras de respuesta, sin la transferencia del cuerpo; WebSocket y otras peticiones con cambio de protocolo, así como las peticiones cortadas, no se cuentan, y los percentiles se estiman con el tiempo medio de cada tramo fino. Para alertas por umbral consulta [Rendimiento](/es/docs/modules/perf);
- Distribución de códigos de estado (2xx / 3xx / 4xx / 5xx) y tráfico de respuesta acumulado;
- Las 10 IP de origen y los 10 países principales (las estadísticas por país requieren una base de datos GeoIP importada);
- Los sitios de proxy inverso muestran el estado de salud, el peso, la marca de reserva, el número actual de conexiones y el número de peticiones reenviadas de cada backend, incluidos los backends por ruta y por usuario (marcados con su ruta o sus usuarios);
- Si hubo peticiones bloqueadas, los totales por motivo: bloqueo de IP, lista de IP, filtro de país, límite de tasa y WAF (los inicios de sesión fallidos no cuentan).

Las estadísticas se guardan en memoria y vuelven a empezar a contarse tras un reinicio o tras cambiar los ajustes propios del listener. Editar un sitio conserva sus contadores. Las clasificaciones siguen como máximo 5000 orígenes distintos.

### Conexiones en vivo {#connections}

En un listener en ejecución, cada fila de sitio (incluido el sitio predeterminado) muestra «N activas» tras sus estadísticas: las solicitudes que el sitio atiende en este momento, actualizadas al refrescar la página. Haz clic en **Conexiones** para abrir la ventana de conexiones; se actualiza cada 2 segundos y permite buscar por IP:

- **En vivo**: dirección y puerto de origen, protocolo (h1 / h2 / h3, WebSocket marcado como WS), solicitud (método, host y ruta, sin la cadena de consulta), hora de inicio, duración hasta ahora y tráfico (↑ subida son los datos enviados al visitante; si hay cuerpo de solicitud o WebSocket, también ↓ bajada, los datos que envió el visitante). Ordenadas de mayor a menor duración, hasta 500 filas. Con [proxies de confianza](#real-ip) configurados el origen es la dirección real del visitante y se indica el proxy por el que llegó.
- **Historial**: conexiones terminadas recientemente con hora de inicio y fin, duración, tráfico y resultado (completada / cerrada). Solo se guardan las que duraron al menos 1 segundo o se cerraron manualmente, las 200 más recientes por sitio, y se vacía al reiniciar; consulta el registro de acceso para solicitudes cortas.

La lista cuenta solicitudes en curso: una conexión HTTP/1.1 persistente no pertenece a ningún sitio entre solicitudes, y una conexión HTTP/2 o HTTP/3 puede llevar varias solicitudes a la vez, así que la solicitud es la unidad que corresponde exactamente a un sitio. Un WebSocket actualizado sigue en la lista hasta que se cierra la conexión.

**Cerrar** en una fila termina esa solicitud en cuanto confirmas: en HTTP/1.x se cierra toda la conexión; en HTTP/2 y HTTP/3 solo se reinicia esa solicitud y las demás de la misma conexión continúan; un WebSocket actualizado se cierra junto con su conexión al backend. También surte efecto de inmediato cuando el visitante deja de leer y el envío queda bloqueado. Una solicitud cerrada se registra como 444 en el registro de acceso (o conserva su código si la respuesta ya había empezado) y no cuenta como error del backend ni para la detección de rutas. El visitante puede reconectarse al instante; para impedirlo usa **Cerrar y bloquear**, que añade la dirección de origen (su rango /64 en IPv6) a la [lista de bloqueos](#lista-de-bloqueos) y cierra sus solicitudes en curso en todos los listeners y sitios. No se pueden bloquear las direcciones de loopback (todas las solicitudes que llegan por frp o por un reenvío local sin protocolo PROXY aparecen con ellas) ni las direcciones incluidas en los proxies de confianza (en IPv6 se comprueba por /64), porque bloquearlas cortaría el paso a muchos visitantes ajenos; cerrar sin bloquear no tiene esta restricción. El bloqueo dura de 1 a 720 horas, o marca **Permanente**.

Las cuentas y tokens de solo lectura pueden ver la lista; cerrar y bloquear requieren permiso de escritura y quedan en el registro de auditoría.

### Topología de red {#topology}

La pestaña **Topología** (`#/web/topology`), en la parte superior de la página **Web → Servicios web** de la barra lateral, abre el diagrama; el botón **Topología** de la cabecera de Servicios web también la abre. Muestra Internet → Gately → listeners → sitios / acciones del listener → backends / destinos, se actualiza cada 2 segundos, se pausa mientras la página está en segundo plano y el lienzo sigue el modo claro u oscuro del tema actual:

- **Nodos**: los listeners muestran su dirección y su estado de ejecución, en rojo si no pudieron arrancar; los sitios muestran cómo coinciden (exacto, comodín, cualquier dominio, sitio por defecto), las QPS y las peticiones en curso; los sitios de proxy inverso se despliegan en todos sus backends, incluidos los backends por ruta y por usuario (marcados con su ruta o sus usuarios), con los backends no disponibles en rojo; los sitios de redirección, archivos estáticos, texto fijo y cierre de conexión llevan cada uno a un nodo de destino. Un sitio por defecto que cierra conexiones, las peticiones HTTP sin cifrar redirigidas en un puerto HTTPS (301 / 308) y el 404 devuelto cuando ningún sitio coincide y no hay un sitio por defecto activado son comportamientos esperados y se muestran en gris. Los listeners y sitios desactivados también aparecen, marcados como detenidos.
- **Enlaces**: el grosor crece con las QPS y los enlaces con tráfico muestran una animación de flujo. Con más de 120 enlaces solo se anima la ruta resaltada, y no se anima nada cuando el sistema pide reducir el movimiento.
- **Resaltado**: al pasar el ratón por un nodo o hacer clic en él se resalta toda su ruta, hacia arriba hasta Internet y hacia abajo hasta los backends, los enlaces de esa ruta muestran QPS y tráfico y el resto se atenúa; haz clic en una zona vacía para restablecer.
- **Panel de detalles**: para el nodo seleccionado, las QPS y el tráfico de subida y bajada (media de los últimos 10 segundos por defecto; **Periodo de promedio** en la parte superior del panel cambia a los últimos 1, 5, 10, 30 o 60 segundos y se recuerda por dispositivo, mientras que la reproducción usa siempre 10 segundos), las peticiones en curso, el total de peticiones, los errores de backend, las peticiones bloqueadas por motivo, la distribución de códigos de estado, las curvas por segundo de peticiones y tráfico de subida y bajada de los últimos 60 segundos y las IP activas que pasaron por él. El ⓘ junto a cada métrica explica cómo se mide. Para un sitio, el panel también abre sus ventanas de estadísticas, conexiones, registro de acceso y edición; un backend abre el registro de acceso y el editor de su sitio, y un listener se edita directamente. Subida y bajada se cuentan desde el punto de vista de Gately: la subida son los datos que Gately envía (respuestas a los visitantes) y la bajada los que recibe (cuerpos de solicitud y lo que envían los visitantes tras una actualización a WebSocket u otro protocolo); en un nodo de backend, subida y bajada son los cuerpos de solicitud enviados al backend y los cuerpos de respuesta que devuelve.
- **Ver el registro de acceso**: tras seleccionar un nodo de sitio o de backend, **Registro de acceso** abre el registro de acceso solo de ese sitio (con coincidencia exacta del nombre del sitio). Si ya filtraste por una IP en la parte superior, el botón pasa a ser **Registro de acceso de esta IP** y filtra además por esa dirección. El icono de registro a la derecha de cada IP activa del panel muestra el registro de acceso de esa dirección en el sitio seleccionado; si el nodo seleccionado no es de la familia de sitios, lo muestra en todos los sitios. Las condiciones de filtro de la ventana de registro se pueden seguir modificando, y la condición de sitio aparece como una etiqueta «Sitio: …» que se puede quitar. La ventana muestra además solo los visitantes del listener del propio sitio, de modo que un sitio con el mismo nombre en otro listener (por ejemplo, listeners IPv4 e IPv6 separados que se llaman ambos HTTPS) no se mezcla; esta condición aparece como una etiqueta «Listener: …» que se puede quitar. Solo los sitios con el registro de acceso activado tienen un historial completo; si está desactivado, la ventana lo indica en la parte superior. Un sitio sin nombre se filtra por su primer dominio. El botón **Registros** de cada fila de sitio en la página Servicios web abre la misma ventana.
- **IP activas**: direcciones de visitantes con peticiones en los últimos 60 segundos, más las que aún tienen peticiones en curso. El lienzo solo muestra recuentos; las direcciones completas aparecen en el panel de detalles. Escribe o elige una dirección arriba (o haz clic en una del panel) para resaltar solo la ruta que siguió, hasta el backend exacto; **Quitar filtro** lo restablece. Cada sitio, backend y acción del listener recuerda hasta 1024 direcciones recientes y la API devuelve como máximo 500, así que con demasiados orígenes el panel indica que la lista está incompleta. Con [proxies de confianza](#real-ip) configurados son las direcciones reales de los visitantes.
- **Ocultar**: con el interruptor activado, las categorías elegidas se muestran con `*` para compartir capturas; solo afecta a esta página y la búsqueda sigue usando el texto completo. Las categorías son IP de visitantes (lista de IP activas y filtro; la última parte de IPv4, los últimos 64 bits de IPv6), direcciones de backend (IP y nombres de host de backends y destinos de redirección), direcciones de escucha (IP de escucha, mensajes de error del listener y sitios que usan una IP como dominio) y dominios (dominios de los sitios y dominios en sus nombres; se conservan la primera etiqueta y el sufijo, como `nas.***.com`). Las tres primeras están marcadas por defecto y la elección se recuerda.
- **Modo de ocultación**: arriba del menú Ocultar se elige **Asteriscos** o **Alias**. Los asteriscos ocultan parte del valor y conservan la red y los extremos; los alias sustituyen el valor completo por un número constante en esta página: las IP de visitantes pasan a `Visitor-01`, las IP de backends y destinos de redirección a `Backend-01`, las direcciones de escucha a `Listen-01`, y los dominios conservan solo el sufijo con la parte registrable y la parte de host numeradas por separado, de modo que `nas.home.example.com` pasa a `host-01.domain-01.com` y los subdominios de un mismo dominio comparten su número `domain`. Los valores iguales reciben siempre el mismo alias y los distintos, alias distintos, así que se sigue viendo qué nodos son el mismo. Los números se asignan por orden de aparición, solo se guardan en la página abierta y se renumeran al recargar.
- **Filtrar**: **Filtrar**, arriba a la derecha, limita la vista a algunos listeners; **Solo problemas** muestra los listeners que no arrancaron (con todos sus sitios), los sitios habilitados que no están en marcha y los sitios con algún backend no saludable, mientras que los listeners y sitios deshabilitados se consideran esperados; **Con bloqueos** muestra, por motivo (bloqueado, lista de IP, filtro por país, límite de tasa, WAF), solo los sitios que han bloqueado peticiones por ese motivo desde que arrancó Gately. Las condiciones se aplican a la vez y se combinan con la búsqueda de la cabecera; al filtrar por problemas o bloqueos se ocultan las acciones a nivel de listener y los listeners sin sitios restantes. Los filtros duran mientras la página esté abierta.
- **Solo activos**: con muchos servicios, pulsa **Solo activos** arriba a la derecha para ver solo los sitios y acciones de listener con peticiones en los últimos 60 segundos, peticiones en curso o IP activas que pasan por ellos; los sitios proxy conservan solo sus backends activos (un sitio cuyos backends no recibieron peticiones, por ejemplo porque el control de acceso las bloqueó, se muestra como nodo final) y los listeners sin actividad se ocultan. En este modo no se aplican el plegado de listeners ni los nodos de resumen "N más", y el lienzo se ajusta solo para mostrar estos nodos completos (al menos al 50 % en Árbol, Vertical y Sankey), actualizándose cuando los servicios empiezan o dejan de estar activos. El número del botón indica cuántos sitios están activos ahora, sigue al filtro y la búsqueda y se muestra aunque el modo esté desactivado. Funciona junto con el filtro, la búsqueda, el resaltado por IP y todos los diseños, y se recuerda por dispositivo; si nada ha recibido peticiones en los últimos 60 segundos, el lienzo lo indica y **Mostrar todo** sale del modo.
- **Reproducir**: pulsa **Reproducir** arriba a la derecha para abrir una línea de tiempo y ver la topología en un momento anterior. La grabación está desactivada por defecto; un administrador la activa con **Empezar a grabar** en la línea de tiempo o en **Ajustes de grabación**. Una vez activada, toda la topología (tasas, contadores, salud de los backends, IP activas) se graba como un fotograma cada 5 segundos, comprimido y guardado solo en memoria hasta el **Límite de memoria** (8 MiB por defecto, de 1 a 256), descartando los fotogramas más antiguos al superarlo; los fotogramas consecutivos idénticos (por ejemplo sin tráfico) se guardan una sola vez, así que con poco tráfico se puede retroceder mucho y con mucho tráfico, menos. La línea de tiempo dibuja el tráfico como un gráfico de área, marca en rojo abajo los periodos con un listener que no arrancó o un backend no saludable y sombrea los periodos sin grabación (módulo desactivado o ningún listener en marcha). Haz clic o arrastra la línea de tiempo para ir a un momento y pasa el ratón para ver las QPS y las IP activas de entonces; avanza fotograma a fotograma con los botones o ← →, pulsa Espacio para reproducir o pausar, elige una velocidad de 1× a 60× y marca **Saltar inactividad** para saltar los periodos sin tráfico ni visitantes; la línea de tiempo puede mostrar todo lo grabado o los últimos 15 minutos hasta 24 horas, y se recuerda por dispositivo. Durante la reproducción funcionan como siempre los siete diseños, el filtro, Solo activos, el enmascarado y el resaltado por IP, y la curva del panel de detalles abarca los 60 segundos anteriores al momento elegido (un punto cada 5 segundos); **Conexiones** muestra el estado actual, por eso se oculta durante la reproducción. Pulsa **Volver a en vivo** para salir. Los datos grabados incluyen IP de visitantes y se borran al reiniciar Gately o al desactivar la grabación; grabar un fotograma tarda unos 0,4 ms (medido con 40 sitios y 200 IP activas) y ocupa unos 1–2 KB comprimido.
- **Diseño**: el menú de diseño de arriba a la derecha ofrece siete; la elección se recuerda, y al cambiar hay un fundido y el lienzo se reajusta. **Árbol** dispone cinco columnas de izquierda a derecha con el mayor detalle; **Vertical** se despliega de arriba abajo como un organigrama, se abre centrado en Gately y se recorre arrastrando a los lados; **Radial** pone Gately en el centro con listeners, sitios y backends en tres anillos concéntricos y los nombres a lo largo del radio; **Sankey** dibuja cada nodo como una barra y cada enlace como una banda, divide la barra del padre según la parte de QPS de cada hijo, y la altura de las barras y el ancho de las bandas siguen al tráfico mientras los nodos no se mueven; **Sunburst** pone Gately en el centro con listeners, sitios y backends como tres anillos de segmentos; **Treemap** y **Burbujas** anidan Gately, listeners, sitios y backends como bloques o círculos, con la misma área para cada backend (o destino). Sunburst, Treemap y Burbujas no tienen enlaces y son más oscuros cuanto más tráfico, útiles para ver muchos sitios de un vistazo. Sankey, Sunburst, Treemap y Burbujas no tienen botones de plegado en el lienzo; pliega o expande un listener desde su panel de detalles.
- **Nodos sobrantes contraídos**: por defecto cada listener muestra sus primeros 8 sitios y cada sitio sus primeros 6 backends; el resto se agrupa en un nodo «N sitios / backends más» con su QPS total y las solicitudes en curso. Haz clic para expandirlos todos y en el nodo **Contraer** añadido al final para volver a agruparlos. Las IP activas de los nodos contraídos cuentan en este nodo y el resaltado por IP se detiene en él. Los sitios y backends con peticiones en los últimos 60 segundos o en curso nunca se contraen: siguen visibles en su orden original aunque superen el límite, de modo que el nodo de resumen solo agrupa los inactivos y su subtítulo dice "Sin solicitudes en los últimos 60 segundos".
- **Desplazar, zoom y tamaño del lienzo**: arrastra el lienzo para desplazarlo y usa la rueda para moverte arriba y abajo (la página se desplaza al llegar al borde); mantén Ctrl/⌘ al desplazar, o pellizca en el trackpad o la pantalla táctil, para hacer zoom entre 15 % y 250 % alrededor del puntero o del centro del pellizco. Los controles de abajo a la derecha acercan, alejan, vuelven al 100 % y ajustan al lienzo (ver todo, icono de diana); el botón del extremo derecho hace que el lienzo ocupe toda la ventana del navegador, y Esc o el mismo botón lo devuelven. Arrastra la barra bajo el lienzo para cambiar su altura (también en pantallas táctiles); la altura se recuerda por dispositivo, y un doble clic en la barra o **Altura automática** vuelve al ajuste automático.
- El cuadro de búsqueda de la cabecera filtra los sitios en la topología (nombre, dominio, grupo, dirección de backend); los listeners se pueden plegar uno a uno o todos a la vez. El botón de plegado de cada listener apunta hacia donde van sus hijos al pulsarlo: en el árbol apunta a la izquierda cuando está desplegado (plegar) y a la derecha cuando está plegado (desplegar), en el vertical hacia arriba y hacia abajo, y en el radial muestra menos y más. **Editar** y **Editar escucha** en el panel de detalles abren en esta página el mismo editor que la página Servicios web; al guardar, la topología se actualiza al instante sin salir de la página. Los diálogos de estadísticas, conexiones y registro de acceso también se abren aquí.

Todos los números salen de los contadores en memoria de esta instancia: se reinician al reiniciar, editar un sitio conserva sus contadores, cambiar ajustes del listener como el puerto reinicia los contadores de ese listener y no se suman otras instancias de Gately. La vista lee `GET /api/webservice/topology`, accesible para cuentas y tokens de solo lectura. La reproducción lee `GET /api/webservice/topology/replay` (resumen y línea de tiempo) y `GET /api/webservice/topology/replay/frame` (la instantánea de un momento), también accesibles con cuentas de solo lectura; cambiar los ajustes de grabación es `PUT /api/webservice/topology/replay/settings` y requiere permiso de escritura.

### Auditoría de visitantes {#visitor-audit}

La pestaña «Auditoría de visitantes» (`#/web/visitors`), en la parte superior de la página «Web → Servicios web» de la barra lateral, resume los accesos a todos los sitios por dirección del visitante: quién visitó qué sitios y rutas, cuándo, con qué identidad y cuántas veces fue bloqueado. Se cuentan todos los sitios, incluidos el sitio predeterminado y las solicitudes que no coinciden con ningún sitio, tenga o no el sitio activado el registro de acceso; con [proxies de confianza](#real-ip) configurados se registra la dirección real del visitante.

- **Resumen y tendencia**: elija el rango en la cabecera (hoy, 7 días, 30 días, todo el período de retención). Las tarjetas muestran visitantes (y nuevos), solicitudes, bloqueos y su proporción, visitantes que pasaron la autenticación del sitio, visitantes bloqueados actualmente y direcciones tipo escáner; haga clic en una tarjeta para filtrar por ella y otra vez para quitar el filtro. En el gráfico diario la altura de la barra es el número de solicitudes y la parte roja los bloqueos; haga clic o pase el cursor sobre un día para ver sus visitantes, solicitudes y bloqueos.
- **Lista**: cada visitante muestra su [ubicación](#ip-geo) (las direcciones privadas y locales muestran «LAN»), solicitudes y bloqueos del rango, los sitios más visitados, identidades, primera y última visita y la última solicitud (estado, método, ruta, dominio y User-Agent). Puede buscar por dirección, identidad, sitio, dominio, ruta o User-Agent; filtrar por «Con bloqueos», «Autenticados», «Administradores», «Bloqueados», «Tipo escáner» y sitio; y ordenar por última visita, más solicitudes, más bloqueos o primera visita. Los sitios con el mismo nombre en dos escuchas llevan el nombre de la escucha.
- **Identidad**: tras una autenticación correcta en el sitio (inicio de sesión web, autenticación básica, usuarios compartidos, inicio de sesión de terceros, autenticación delegada) se registra el nombre de usuario; las solicitudes con sesión de la consola de administración de esta instancia se registran como «admin». Los intentos con contraseña incorrecta y las solicitudes bloqueadas no registran identidad.
- **Tipo escáner**: direcciones que solo fueron bloqueadas o solo visitaron sitios sin coincidencia y nunca se autenticaron.
- **Detalle**: haga clic en una fila para abrir el visitante: primera y última visita, solicitudes totales, bloqueos, bytes enviados a este visitante, conexiones cerradas (444), gráfico diario del período de retención, distribución de estados y motivos de bloqueo (bloqueo, lista de IP, filtro de país, límite de tasa, WAF), sitios visitados, rutas más solicitadas (hasta 10), identidades y User-Agent. Desde aquí puede bloquear o desbloquear (IPv6 se bloquea por /64), ver el registro de acceso de esta dirección o eliminar su registro.

**Qué se guarda y dónde**: solo se guardan recuentos agregados por visitante, nunca solicitudes individuales; solo se registra la parte de la ruta, y las cadenas de consulta, los cuerpos de solicitud, las cookies y las credenciales quedan siempre fuera. Cada visitante conserva hasta 12 sitios, 10 rutas, 6 identidades y 4 User-Agent; al superarlo se sustituye la entrada con menos solicitudes. Para ver solicitudes individuales, active el registro de acceso del sitio. Los datos están en `visitors/visitors.jsonl.gz` dentro del directorio de configuración (permisos 0600), se escriben unos 10 minutos después de los cambios y de inmediato al salir, y no forman parte de las copias de seguridad de la configuración.

**Configuración**: «Configuración» en la cabecera desactiva el registro (se conservan los datos existentes), fija la retención en días (1-180, por defecto 30) y el máximo de visitantes (100-100000, por defecto 10000), y permite borrar todos los datos. Los visitantes cuya última visita supera la retención se eliminan automáticamente; acortar la retención elimina los datos sobrantes de inmediato, tras una confirmación. Al superar el límite se eliminan primero las direcciones tipo escáner y luego las que llevan más tiempo sin aparecer. Las cuentas y tokens de solo lectura pueden consultar; bloquear, eliminar y cambiar la configuración requieren permiso de escritura. API: `GET /api/webservice/visitors`, `GET /api/webservice/visitors/detail`, `POST /api/webservice/visitors/delete` y `GET|PUT /api/webservice/visitors/settings`.

### Métricas de Prometheus

El endpoint global `GET /api/metrics` reúne las métricas de todos los módulos; consulta [Métricas de monitorización](/es/docs/reference/monitoring). El endpoint del módulo que se describe a continuación solo incluye las métricas de los servicios web.

El endpoint de métricas es `GET /api/webservice/metrics`, en formato de texto de Prometheus, y requiere credenciales de inicio de sesión o un [token de API](/en/docs/reference/api-reference).

```bash
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/webservice/metrics
```

| Métrica | Tipo | Descripción |
| --- | --- | --- |
| `gately_site_requests_total` | counter | Peticiones acumuladas de un sitio |
| `gately_site_errors_total` | counter | Errores de backend de un sitio |
| `gately_site_active_requests` | gauge | Peticiones en curso |
| `gately_site_response_bytes_total` | counter | Bytes de respuesta acumulados |
| `gately_site_responses_total` | counter | Respuestas contadas por clase de estado (etiqueta `class`: de `2xx` a `5xx`) |
| `gately_site_blocked_total` | counter | Peticiones bloqueadas por motivo (etiqueta `reason`: `ban` bloqueo de IP, `ip` lista de IP, `country` filtro de país, `rateLimit` límite de tasa, `waf`) |
| `gately_upstream_up` | gauge | Si un backend está saludable: 1 saludable, 0 no disponible (con la etiqueta `upstream`) |
| `gately_upstream_requests_total` | counter | Peticiones reenviadas a un backend (con la etiqueta `upstream`) |
| `gately_upstream_response_bytes_total` | counter | Bytes del cuerpo de respuesta devueltos por un backend, sin los datos tras una actualización a WebSocket (con la etiqueta `upstream`) |
| `gately_listener_requests_total` | counter | Peticiones que el listener atiende por sí mismo sin un sitio, etiqueta `action`: `https_redirect` (HTTP sin cifrar redirigido en un puerto HTTPS) o `not_found` (404 cuando ningún sitio coincide); solo lleva la etiqueta `listener` |

Salvo `gately_listener_requests_total`, las métricas llevan las etiquetas `listener` (nombre del listener#clave del listener) y `site` (nombre del sitio o, si no tiene, el primer dominio). Los backends por ruta y por usuario llevan además una etiqueta `route` en `gately_upstream_*`: el prefijo de ruta, o `@` seguido de la lista de usuarios. La etiqueta `upstream` es la dirección del backend, con el usuario, la contraseña y la cadena de consulta eliminados.

## Importar configuración de nginx {#import-nginx}

El botón «Importar nginx» de la parte superior de la página convierte sitios de nginx existentes en listeners y sitios de Gately. Se recomienda ejecutar `nginx -T` en el host de nginx y pegar la salida completa: incluye todos los archivos de include, y Gately los expande igual que nginx.

- Primero la vista previa: agrupados por puerto de escucha, se muestran el tipo de cada sitio, su backend o directorio, el archivo de origen y el número de línea, y los puntos a revisar (directivas que usan variables, location con expresiones regulares, dominios sin certificado, etc.); para los sitios que no se pueden convertir se indica el motivo;
- Los sitios de un mismo puerto se añaden al listener existente o, si no hay ninguno, se crea un listener nuevo; los dominios que ya existen se omiten, así que se puede importar varias veces;
- Por defecto se importan desactivados, para revisarlos uno a uno en paralelo con nginx antes de activarlos; con «Activar tras importar» marcado se aplican de inmediato (si nginx sigue ocupando el mismo puerto, el listener nuevo no podrá iniciarse);
- Se convierten: `proxy_pass` (incluidos el peso, la reserva y la política de balanceo de carga de upstream), directorios estáticos `root` / `alias` (`autoindex`, `try_files $uri.html`, `error_page 404`), redirecciones y contenido fijo con `return`, redirecciones `rewrite` de todo el sitio, `add_header`, `proxy_set_header`, `gzip`, `allow` / `deny`, backends por ruta, control de acceso y redirecciones a nivel de location, y `listen ... proxy_protocol` y `quic`;
- `proxy_connect_timeout` y `proxy_read_timeout` se convierten en los [tiempos de conexión y de cabeceras de respuesta](#backend-timeouts) del sitio; el valor de location / tiene prioridad sobre el nivel server y los valores por encima del límite se importan con el límite. Los valores distintos en otras locations no se importan y la vista previa lo indica;
- `client_body_timeout` y `send_timeout` se convierten en los [tiempos de espera del visitante](#client-timeouts) del sitio, para todos los tipos de sitio;
- `auth_request` se convierte en autenticación delegada: el endpoint de autenticación se toma del `proxy_pass` de la location de la subpetición de autenticación (admite variables con `set`) y la redirección de inicio de sesión de `error_page 401 =302`, por lo que la configuración habitual de Authelia se convierte directamente; si solo está activado en algunas location, se convierte en un «Ámbito de autenticación» limitado a esas rutas;
- `auth_basic` se convierte en autenticación básica con usuarios compartidos; el archivo de usuarios de nginx no se lee, así que nadie podrá pasar hasta que añadas los usuarios;
- Las variables definidas con `set` en `proxy_pass` y en los destinos de redirección se sustituyen; un `set` en la location tiene prioridad sobre uno en el server, y un `$request_uri` final equivale a reenviar la ruta sin cambios. Las variables asignadas dentro de `if` o cuyo valor depende de la petición siguen sin poder convertirse, y la vista previa lo indica;
- El reenvío TCP/UDP de `stream` se configura en [Reenvío de puertos](/es/docs/modules/portforward). Los certificados no se importan: si a un sitio HTTPS le falta el certificado, la vista previa muestra los archivos de certificado que usa nginx, y puedes añadirlos por ruta de archivo en la página de [Certificados](/es/docs/modules/ssl).

### Importar Nginx Proxy Manager {#import-npm}

La configuración generada por Nginx Proxy Manager (NPM) se importa directamente. En el host de NPM ejecuta el siguiente comando (con el nombre del contenedor de NPM) y pega la salida completa en «Importar nginx»:

```bash
docker exec <contenedor-npm> nginx -T
```

También puedes pegar solo los archivos de sitio del directorio de datos de NPM, como `nginx/proxy_host/*.conf` y `nginx/redirection_host/*.conf`; los fragmentos propios de NPM que faltan se completan automáticamente.

- Los proxy hosts se convierten en sitios de proxy inverso con el backend tomado de `set $forward_scheme`, `set $server` y `set $port`; los redirection hosts, en sitios de redirección; los 404 hosts, en sitios de contenido fijo que devuelven 404; y las locations personalizadas, en backends por ruta.
- Force SSL se convierte en un sitio en el puerto HTTP que redirige a HTTPS, HSTS en una cabecera de respuesta y Cache Assets en una caché de 30 minutos para recursos estáticos (las demás rutas no se cachean); Websockets Support y HTTP/2 no necesitan ajustes.
- Las reglas IP de Access List se convierten en una lista de permitidos o bloqueados, y los usuarios y contraseñas en autenticación básica con usuarios compartidos; vuelve a añadir los usuarios en Gately. «Satisfy Any» deja entrar sin contraseña a las IP de la lista en nginx; Gately no permite eximir IP de la autenticación, así que solo se importa la autenticación y la vista previa muestra esas IP.
- Block Common Exploits no se importa y la vista previa lo avisa una vez; para una protección similar elige una [instancia WAF](/es/docs/modules/waf) en la pestaña Seguridad del sitio. Se omiten la página predeterminada, el servidor de reserva del 443 y la interfaz de administración (puerto 81) de NPM. Los Streams se configuran en [Reenvío de puertos](/es/docs/modules/portforward).
- Los certificados no se importan. Los archivos están dentro del contenedor de NPM en `/etc/letsencrypt/live/npm-N/` (Let's Encrypt) o `/data/custom_ssl/npm-N/` (certificados personalizados), que en el host son los directorios `letsencrypt` y `data` que monta NPM. Añádelos en la página de [Certificados](/es/docs/modules/ssl) con el origen «Leer desde archivo» (si Gately se ejecuta en Docker, monta antes esos directorios) o emite unos nuevos.

## Sustituir haproxy y nginx

El enrutamiento por protocolo y los servicios web juntos pueden sustituir la pareja haproxy + nginx. Una disposición habitual es una regla de [Enrutamiento por protocolo](/es/docs/modules/protoroute) en el puerto 443 que envía la VPN y otros servicios TLS directamente a sus backends y todo lo demás a un listener de servicios web que acepta el protocolo PROXY, más un listener de servicios web en el puerto 80 con un sitio de redirección (`https://{host}`).

Conversión de ajustes de nginx:

| nginx | Gately |
| --- | --- |
| `server` con `server_name` | un sitio con esos dominios |
| `location` con otro `proxy_pass` | backends por ruta |
| `auth_request` (Authelia) | autenticación delegada, o usuarios compartidos con TOTP |
| `proxy_ssl_name $host` | usar el dominio visitado como SNI |
| `return 301 https://$host$request_uri` | un sitio de redirección con `https://{host}` y «Conservar ruta y consulta» |
| `return 302 /admin` en `location = /` | una reescritura con «Redirección» activada y patrón `^/$` |
| `try_files $uri $uri.html $uri/index.html` y `error_page 404` | archivos estáticos con URL sin extensión y página 404 |
| `try_files $uri $uri/ /index.html` | Archivos estáticos: respaldo para aplicaciones de una página |
| `error_page 502 503 504 /50x.html` y `proxy_intercept_errors on` | la configuración de [páginas de error](#error-pages) del sitio e interceptar errores del backend |
| `add_header` | cabeceras de respuesta |
| `return 444` | un sitio Cerrar conexión |
| `error_page 497 https://$host:$server_port$request_uri` en un server HTTPS | «HTTP en el mismo puerto» de un listener nuevo en «Redirigir a HTTPS»; al fusionarse con un listener existente solo se muestra un aviso y su configuración no cambia |

## Abrir puerto en el cortafuegos {#auto-firewall}

Cuando Gately se ejecuta en un router como OpenWrt o en un host Linux con cortafuegos, el cortafuegos del sistema bloquea por defecto las conexiones que llegan desde fuera, y el puerto de una escucha debe estar permitido para poder acceder. Con «Abrir puerto en el cortafuegos» activado en una escucha, Gately permite en el cortafuegos de este host solo el puerto de esa escucha:

- Solo se permiten los puertos que escuchan de verdad. Si el puerto lo ocupa otro programa y la escucha no arranca, no se permite nada, de modo que ese programa (por ejemplo, la página de administración del router) sigue cerrado al exterior.
- La red de la escucha decide la familia de direcciones: «Solo IPv6» permite IPv6, «Solo IPv4» permite IPv4 y doble pila permite ambas. Con una dirección de escucha indicada, solo se permiten las conexiones a esa dirección. Las escuchas en 127.0.0.1 o ::1 no necesitan nada.
- Con HTTP/3 activado también se permite el puerto UDP con el mismo número.
- La regla se retira al desactivar, eliminar o fallar el arranque de la escucha, al apagar el interruptor y cuando Gately se cierra.
- nftables (OpenWrt fw4 y otros): la regla se inserta al principio de las cadenas de filtro input. iptables / ip6tables (OpenWrt fw3, ufw y otros): al principio de la cadena INPUT. Las reglas llevan el comentario `gately-open:` y se restauran en menos de 30 segundos tras recargar el cortafuegos.
- firewalld (Fedora, la familia RHEL y Debian / Ubuntu con firewalld activado): la tabla nftables de firewalld no admite escrituras de otros programas, así que Gately usa `firewall-cmd` para permitir en tiempo de ejecución y no escribe configuración permanente: los puertos se añaden como reglas enriquecidas (rich rules) a la zona predeterminada y a las zonas activas, y las interfaces virtuales se añaden a la zona trusted. Las reglas escritas se anotan en `fwopen-firewalld.json` en el directorio de configuración y se restauran en menos de 30 segundos tras `firewall-cmd --reload`. Si Gately se ejecuta en un contenedor y no encuentra `firewall-cmd`, no puede abrir nada y la tarjeta explica el motivo; permite el puerto con `firewall-cmd` en el host.
- Los kernels sin nf_tables (como Synology DSM) usan iptables (legacy): las reglas van en una cadena filter propia de Gately (que empieza por `GTLY_OPEN_`) y la primera regla de INPUT salta a ella; si el cortafuegos del sistema pone sus reglas delante, el salto vuelve al primer puesto en menos de 30 segundos. La imagen Docker incluye iptables (legacy).
- Solo Linux. En Docker hacen falta la red host y `cap_add: NET_ADMIN`. La tarjeta de la escucha muestra el resultado; si falla, la etiqueta «Cortafuegos» se vuelve naranja.

Las reglas de [Reenvío de puertos](/es/docs/modules/portforward#auto-firewall) y de [Enrutamiento por protocolo](/es/docs/modules/protoroute#auto-firewall) tienen el mismo interruptor, y las reglas de [STUN](/es/docs/modules/stun#auto-firewall) permiten su puerto de canal.

### Permitir puertos a mano {#manual-firewall}

Para permitir puertos a mano, añade una regla por cada puerto que deba ser accesible y deja rechazada la entrada de la zona wan. Poner en aceptar toda la entrada de la zona wan expone también a Internet la página de administración del router (80 / 443), SSH y otros servicios. En OpenWrt se añade en Red → Cortafuegos → Reglas de tráfico, o en `/etc/config/firewall`:

```
config rule
	option name 'Allow-Gately-HTTPS'
	option src 'wan'
	option family 'ipv6'
	option proto 'tcp'
	option dest_port '50663'
	option target 'ACCEPT'
```

- Si Gately se ejecuta con la red bridge de Docker, el contenedor no ve el cortafuegos del router; permite el puerto mapeado en el host o en el router.
- Si Gately se ejecuta en otro dispositivo de la LAN (por ejemplo, un contenedor con su propia dirección IPv6 mediante macvlan), el router reenvía el tráfico, así que añade en el router una regla de reenvío con lan como zona de destino, la dirección del dispositivo y los puertos usados. El prefijo IPv6 del proveedor cambia; haz coincidir la dirección por su sufijo, por ejemplo `option dest_ip '::1234/::ffff:ffff:ffff:ffff'`.

## Consejo de despliegue

Los servicios web necesitan escuchar en puertos del host como el 80 / 443. En despliegues con Docker se recomienda `--network host`.

# Centro de notificaciones

El Centro de notificaciones se suscribe al bus de eventos interno de Gately y, según tus reglas, envía eventos como cambios de DDNS, caducidad de certificados, bloqueos del WAF y fallos de procesos a Webhook, Telegram, Bark, ntfy, Gotify, Pushover, Discord, Slack, ServerChan, PushPlus, WPush, WeCom, DingTalk, Feishu y correo electrónico. La interfaz de administración está en el grupo «Sistema» de la barra lateral → «Notificaciones».

## Cómo funciona

1. Cada módulo publica eventos en el bus de eventos del proceso cuando cambia su estado. La publicación nunca bloquea la lógica de negocio.
2. Cuando el Centro de notificaciones recibe un evento, comprueba las reglas una a una: la regla está activada, el nivel del evento no es inferior al nivel mínimo de la regla y el tipo de evento coincide con la lista de eventos de la regla.
3. Cuando una regla coincidente supera la deduplicación por silenciamiento, el mensaje se entrega a los canales activados que la regla haya seleccionado. Si un evento coincide con varias reglas, cada canal recibe el envío una sola vez.
4. El resultado de cada entrega (éxito o motivo del fallo) se escribe en «Envíos recientes», que conserva en memoria las últimas 200 entradas. Los fallos también se escriben en el registro del módulo.

Una entrega individual agota el tiempo a los 45 segundos.

## Reintentos y reenvío {#retry}

Los envíos pueden fallar si la red es inestable. El centro de notificaciones reintenta automáticamente y reenvía cuando el canal se recupera; ambos se ajustan en «Ajustes de notificación» en la cabecera de la página:

- **Reintentos si falla**: 3 por defecto, a los 10, 30 y 60 segundos de un fallo (a partir del cuarto, cada 60 segundos), hasta 10; 0 desactiva los reintentos. Al pasar el cursor por el resultado de una entrada reintentada en «Envíos recientes» se ve el número de intentos.
- **Plazo de reenvío**: 24 horas por defecto, hasta 168; 0 desactiva el reenvío. Una notificación que sigue fallando tras los reintentos aparece como «Pendiente de reenvío» y se guarda en `notify/pending.json` dentro del directorio de configuración, así que sobrevive a un reinicio. Después se reenvía por canal: primero el mensaje más antiguo; si falla, espera 1 minuto y duplica la espera tras cada fallo, hasta 15 minutos; si sale bien, envía en orden el resto pendiente de ese canal. Cuando una notificación nueva en ese canal se envía con éxito, el reenvío empieza de inmediato. El mensaje reenviado termina con «Reenvío: el primer envío falló y se volvió a enviar al recuperarse el canal», la hora del texto sigue siendo la del evento y los reenvíos correctos aparecen como «Reenviado». Si un canal ya tiene notificaciones pendientes de reenvío, una nueva se intenta una sola vez y, si falla, se pone en cola tras ellas sin esperar sus propios reintentos.
- Se guardan hasta 100 mensajes por canal; los más antiguos se descartan por encima de ese límite. Los que superan el plazo o cuyo canal se eliminó o desactivó se descartan y dejan una entrada fallida en «Envíos recientes». Mientras haya mensajes pendientes, encima de «Envíos recientes» se muestran el número y sus canales, con «Borrar» para descartarlos todos.
- Las notificaciones de prueba se envían una sola vez, sin reintentos ni reenvío.

API: `GET /api/notify/pending` lista las notificaciones pendientes y `DELETE /api/notify/pending` las borra; los campos de ajustes son `retries` y `backfillHours`, con valores por defecto si no se indican.

## Idioma de las notificaciones

El contenido de las notificaciones y los registros usan el idioma del servidor definido en «Ajustes del sistema». Cuando el idioma del servidor es «Seguir el sistema», se toma el idioma indicado por la variable de entorno `GATELY_LANG` y después por `LANG`. Los servicios en Docker, fnOS y OpenWrt normalmente no definen ninguna de las dos; en ese caso se sigue el idioma de la interfaz que el administrador usó en su último inicio de sesión o al cambiarlo en la barra superior, y si no hay ninguno se usa el inglés. Los inicios de sesión de cuentas de solo lectura no cambian este idioma. El «Origen» de una notificación se traduce cuando es un nombre generado por el programa (como «Panel de administración»); los nombres de tareas y otros nombres escritos por el usuario se mantienen tal cual.

## Nombre del servidor {#server-name}

Cada notificación incluye el nombre del servidor que la envió: el título tiene la forma `[Gately · fnOS-B760] Certificado a punto de caducar` y el cuerpo incluye la línea «Servidor: fnOS-B760», de modo que las notificaciones de varios servidores que llegan al mismo buzón o grupo se distinguen fácilmente. El nombre es el nombre global del servidor de Gately: se cambia con el botón del lápiz junto al nombre del servidor en la parte superior de la página Resumen y lo usan las notificaciones, los correos y las copias; si se deja vacío se usa el nombre de host de la máquina (el del host cuando Docker usa la red host), y si no se puede obtener el título sigue siendo `[Gately]`. El nombre admite hasta 64 caracteres y no puede contener caracteres de control como saltos de línea.

## Canales

Pulsa «Añadir canal», elige un tipo y rellena los campos. Todos los canales tienen un nombre (obligatorio), una nota y un interruptor de activación. Los campos secretos no se vuelven a mostrar tras guardar; si los dejas vacíos al editar, se conserva el valor original.

| Tipo | Campos obligatorios | Campos opcionales |
| --- | --- | --- |
| Webhook | URL de la petición | Método de la petición (al crearlo en la interfaz, POST por defecto; GET, POST, PUT o PATCH; si se crea mediante la API sin indicarlo, se usa GET), cabeceras (un `Clave: Valor` por línea), cuerpo (con GET no se muestra ni se envía). El contenido de coincidencia de éxito, el tiempo de espera (segundos, por defecto 20) y omitir la verificación del certificado solo se pueden establecer mediante la API (`webhook.successContent`, `webhook.timeout`, `webhook.insecureSkipVerify`) y la interfaz no los muestra |
| Telegram | Bot Token, Chat ID | URL de la API (déjala vacía para usar `https://api.telegram.org`) |
| Bark | Device Key | URL del servidor (déjala vacía para usar `https://api.day.app`), cifrado de notificaciones (GCM, CBC o ECB con una clave de cifrado, ver más abajo) |
| WeCom | URL del bot | Ninguno |
| DingTalk | URL del bot | Secreto de firma (rellénalo cuando el bot tenga activada la «firma») |
| Feishu | URL del bot | Secreto de firma (rellénalo cuando el bot tenga activada la «verificación de firma») |
| Aplicación propia de Feishu | App ID, App Secret, destinatarios | URL de la API (vacía usa `https://open.feishu.cn`; para Lark escribe `https://open.larksuite.com`) |
| Correo | Servidor, destinatarios y al menos uno entre remitente o usuario | Cifrado, puerto, usuario, contraseña |
| ntfy | Tema | URL del servidor (déjala vacía para usar `https://ntfy.sh`), token de acceso |
| Gotify | URL del servidor, token de la aplicación | Ninguno |
| Pushover | Token de la aplicación, User Key | Ninguno |
| Discord | URL del webhook | Ninguno |
| Slack | URL del webhook | Ninguno |
| ServerChan | SendKey | Ninguno |
| PushPlus | Token | Ninguno |
| WPush | API Key | Canales de recepción (vacío es wechat; puedes elegir varios como app, dingtalk, feishu) |

Los campos de URL requieren una dirección completa que empiece por `http://` o `https://`.

### Variables de plantilla del webhook

Las siguientes variables se pueden usar en la URL de la petición y en el cuerpo, escritas como el nombre de la variable entre llaves (también se acepta la forma con el prefijo `#`):

| Variable | Contenido |
| --- | --- |
| `title` | Título, con la forma `[Gately · nombre del servidor] Título del evento` |
| `server` | Nombre del servidor, consulte [Nombre del servidor](#server-name) |
| `message` | Descripción detallada del evento |
| `text` | Cuerpo completo, con descripción, origen, nivel y hora |
| `type` | Tipo de evento, como `ddns.changed` |
| `source` | Origen del evento |
| `level` | Nivel: `info`, `warn` o `error` |
| `time` | Hora en formato RFC 3339 |

Los campos adicionales que lleva un evento (como `ip` y `container`) también se pueden usar como variables. Si un nombre coincide con los de la tabla anterior, prevalece la tabla anterior. Los valores de las variables en la URL se escapan para URL. Cuando el cuerpo es un objeto o array JSON (sin Content-Type o con un tipo JSON), los valores de variables dentro de cadenas JSON se escapan como JSON (comillas, barras invertidas, saltos de línea, etc.), mientras que las variables fuera de cadenas y los cuerpos en otros formatos se sustituyen tal cual; en las cabeceras se eliminan los saltos de línea de los valores.

### Correo

| Cifrado | Valor | Puerto por defecto |
| --- | --- | --- |
| STARTTLS | `starttls` | 587 |
| SSL/TLS | `tls` | 465 |
| Ninguno | `none` | 25 |

Un puerto 0 usa el puerto por defecto del cifrado elegido. Puedes introducir varios destinatarios separados por comas. Los correos se envían como texto plano UTF-8. Se usa la autenticación PLAIN cuando el servidor admite AUTH y se ha definido un usuario; cuando el remitente está vacío, se usa el usuario. También puedes definir un nombre de remitente (por ejemplo Gately); la bandeja de entrada mostrará «`Gately <dirección del remitente>`», lo que facilita reconocer los correos de notificación.

Con STARTTLS o SSL/TLS el certificado del servidor se verifica por defecto. Si un servidor de correo propio usa un certificado autofirmado, o el nombre del certificado no coincide con la dirección introducida (por ejemplo, un certificado válido solo para `localhost`), marque «Omitir verificación del certificado» (`insecureSkipVerify`). La conexión puede ser interceptada por un intermediario; corrija el certificado cuando pueda.

### Firmas y códigos de respuesta

- DingTalk: una vez definido un secreto de firma, las peticiones llevan automáticamente `timestamp` y `sign`.
- Feishu: una vez definido un secreto de firma, el cuerpo de la petición lleva automáticamente `timestamp` y `sign`.
- WeCom, DingTalk, Feishu y Bark comprueban el código de retorno de negocio de la respuesta. Un HTTP 200 con un fallo de negocio también se registra como una entrega fallida.

### Bot de una aplicación propia de Feishu {#feishu-app}

El canal «Feishu» es para los bots personalizados de un grupo. Para enviar notificaciones con el bot de una aplicación propia de tu empresa, elige el tipo «Aplicación propia de Feishu»:

1. Crea una aplicación propia en la [plataforma abierta de Feishu](https://open.feishu.cn/app) y copia su App ID y App Secret.
2. Añade la función de bot a la aplicación, concede el permiso `im:message:send_as_bot` y después crea y publica una versión.
3. Para enviar a un grupo, añade el bot al grupo e indica el chat_id del grupo como destinatario. Para enviar a una persona, el usuario debe estar dentro del ámbito de disponibilidad de la aplicación; indica su ID o su correo.

Puedes indicar hasta 20 destinatarios separados por comas. El tipo de ID se reconoce por su formato: `oc_` es el chat_id de un grupo, `ou_` un open_id, `on_` un union_id, lo que contiene `@` es un correo y el resto se trata como user_id.

Si falla un destinatario, los demás reciben el mensaje igualmente. La entrega se registra como fallida e indica el destinatario y el error devuelto por Feishu. Al reintentar, quienes ya recibieron el mensaje en la última hora no lo reciben de nuevo.

### Cifrado de notificaciones de Bark {#bark-encryption}

Si en un canal eliges «Cifrado de notificaciones» GCM, CBC o ECB e introduces una clave de cifrado, Gately cifra primero toda la notificación (título, cuerpo y grupo) y envía solo `ciphertext` e `iv`, de modo que el título y el cuerpo nunca pasan en texto plano por el servidor Bark ni por ningún proxy inverso intermedio.

- El modo y la clave de «Cifrado de notificaciones» en la app Bark deben coincidir exactamente; de lo contrario el teléfono no podrá descifrar la notificación.
- La clave se mide en bytes y su longitud determina el algoritmo: 16 bytes es AES-128, 24 bytes es AES-192 y 32 bytes es AES-256. Debajo del campo se muestra el algoritmo en uso.
- Cada notificación usa un IV aleatorio (12 caracteres en GCM, 16 en CBC, ninguno en ECB); el relleno es PKCS7 (GCM no lo necesita). Se recomienda GCM, ya que ECB produce el mismo texto cifrado para el mismo contenido.
- La clave de cifrado se oculta igual que la Device Key; pulsa el icono del ojo para verla. Guardar sin tocar el campo conserva el valor guardado, y volver a «Sin cifrado» también borra la clave guardada.
- Los campos de la API son `cipherMode` (`GCM`, `CBC`, `ECB`; vacío significa sin cifrado) y `cipherKey`.

### Proxy {#proxy}

Cuando el servicio de notificación no es accesible directamente y solo se llega a él mediante un proxy (por ejemplo Telegram, Discord o Slack), las notificaciones pueden salir por un proxy:

- **Proxy global**: en «Ajustes de notificación», en la cabecera de la página, se define el proxy que usan por defecto todos los canales: «Sin proxy», «Usar el proxy global de actualizaciones» (reutiliza el proxy de comprobación de actualizaciones del [proxy de actualización](/es/docs/guide/install#online-upgrade) de la página Acerca de; el cambio se aplica al instante y, si ese proxy está vacío, equivale a no usar proxy) o «Proxy personalizado».
- **Proxy por canal**: el campo «Proxy» de la ventana de edición de cada canal tiene por defecto «Según los ajustes de notificación»; también se puede elegir «Directo (sin proxy)», «Usar el proxy global de actualizaciones» o un proxy personalizado, que sustituye al ajuste global. Los servicios autoalojados en la LAN, como ntfy o Gotify, pueden ir en directo.
- Las direcciones de proxy admiten `http://`, `https://`, `socks5://` y `socks5h://`, con usuario y contraseña opcionales, por ejemplo `http://user:pass@127.0.0.1:7890`; las tarjetas de canal ocultan la contraseña al mostrar el proxy.
- Con «Sin proxy», los canales HTTP respetan variables de entorno como `HTTPS_PROXY` y `NO_PROXY` y el correo se conecta directamente, igual que antes; «Directo» ignora además las variables de entorno.
- El correo también admite proxy: con un proxy `http(s)://` se abre un túnel con el método CONNECT hasta el puerto del servidor de correo (el proxy debe permitir conectar a ese puerto; los proxies habituales como Clash lo permiten por defecto), y con un proxy `socks5://` es el proxy quien resuelve el dominio del servidor. STARTTLS / SSL y la autenticación se completan después dentro del túnel, de modo que el proxy no ve el contenido del correo.
- Si falla la conexión con el proxy, el registro de envíos y el mensaje de la prueba muestran «Falló la conexión a través del proxy …», con la contraseña del proxy sustituida por `xxxxx`.

## Servidor push ntfy {#ntfy}

Se configura en **Servidor push ntfy**, dentro del grupo Automatización. Gately aloja [ntfy](https://ntfy.sh), un servicio push propio: instala la app ntfy en el móvil, suscríbete a un tema y recibe lo que envía el Centro de notificaciones, sin depender de servidores de terceros.

El programa no viene integrado en Gately. La tarjeta **Instalación en línea** de la parte inferior descarga ntfy desde GitHub a `bin/ntfy` en el directorio de configuración, con actualización, versión concreta, proxy de descarga propio, reversión y desinstalación; el servidor se reinicia tras actualizar o revertir. Consulta [Instalación en línea, actualización y reversión](/es/docs/modules/tunnels#install). También puedes colocar el programa tú mismo e indicar su ruta. El paquete de ntfy para macOS solo contiene el cliente, sin servidor, por lo que no se puede alojar en macOS.

| Campo | Valor por defecto | Descripción |
| --- | --- | --- |
| `enable` | desactivado | Si está activo, Gately inicia y supervisa el proceso ntfy |
| `listenIp` / `port` | vacío / 2586 | Dirección y puerto de escucha; usa `127.0.0.1` en `listenIp` si solo se accede mediante el proxy inverso del servicio Web |
| `baseUrl` | vacío | URL externa con la que los clientes acceden a ntfy, como `https://ntfy.example.com`. Necesaria para adjuntos y para push en iOS y navegador |
| `behindProxy` | desactivado | Confía en `X-Forwarded-For`; actívalo detrás de un proxy inverso |
| `adminUser` / `adminPassword` | `admin` / generada | Cuenta de administrador. La contraseña tiene al menos 8 caracteres, se genera si se deja vacía al guardar y se sincroniza con ntfy en cada inicio |

- ntfy rechaza el acceso anónimo por defecto (`auth-default-access: deny-all`), así que publicar y suscribirse requiere una cuenta o un token de acceso. Gately genera un token de acceso para el administrador; el valor se puede ver en **Token de acceso**.
- En la tarjeta **Canal del Centro de notificaciones**, escribe un tema y pulsa **Añadir como canal de notificación** para crear en el Centro de notificaciones un canal ntfy que apunta al ntfy local y usa el token de acceso anterior. En la app ntfy del móvil añade tu propio servidor (URL externa y cuenta de administrador) y suscríbete al mismo tema para recibir los mensajes.
- El archivo de configuración, la base de usuarios y la caché de mensajes están en `ntfy/` dentro del directorio de configuración, y el archivo de configuración tiene modo 0600; la contraseña de administrador se escribe como hash bcrypt, nunca en texto claro. **Restablecer valores predeterminados** en la cabecera elimina este directorio; consulta [Restablecer valores predeterminados](/es/docs/modules/tunnels#reset).
- Para el acceso desde fuera, añade un sitio de proxy inverso en el [servicio Web](/es/docs/modules/web) que apunte a `http://127.0.0.1:2586`, protégelo con HTTPS y activa **Detrás de un proxy inverso**. El WebSocket y las suscripciones largas de ntfy requieren que los tiempos de lectura y escritura del sitio sean suficientemente largos.
- **Configuración adicional**: la **Configuración adicional** admite parámetros que el formulario no tiene, en el formato YAML del `server.yml` de ntfy. Al guardar se fusiona en la configuración generada, y un parámetro con el mismo nombre toma el valor de la configuración adicional, por ejemplo el límite de peticiones de visitantes y las notificaciones por correo:

  ```yaml
  visitor-request-limit-burst: 120
  smtp-sender-addr: smtp.example.com:587
  smtp-sender-from: ntfy@example.com
  ```

  La dirección de escucha, la dirección externa, los ajustes del proxy inverso, las rutas de los archivos de datos, la cuenta de administrador (`auth-users`) y los tokens de acceso (`auth-tokens`) los gestionan el formulario o Gately y no se pueden escribir aquí. Los parámetros disponibles están en la [documentación de configuración de ntfy](https://docs.ntfy.sh/config/). La configuración adicional puede contener secretos (como `smtp-sender-pass`); las cuentas y tokens de solo lectura no ven su contenido.

## Reglas

Pulsa «Añadir regla»:

| Campo | Descripción |
| --- | --- |
| Nombre | Obligatorio |
| Eventos | Al menos uno. Elige tipos de evento concretos, `*` para todos los eventos, o introduce un comodín como `ddns.*`. Los comodines usan la sintaxis `path.Match` de Go |
| Nivel mínimo | `info`, `warn` o `error`; vacío significa info. Los eventos por debajo de este nivel no se envían |
| Canales | Al menos uno |
| Silencio (s) | Dentro de una misma regla, los eventos del mismo tipo y del mismo origen se envían una sola vez en este periodo y las repeticiones se descartan. 0 desactiva la deduplicación |
| Activada | Interruptor |

::: tip
Los bloqueos del WAF y los cambios de estado de los backends pueden ocurrir con mucha frecuencia. En las reglas que los cubran, define un tiempo de silenciamiento de 300 segundos o más.
:::

### Referencias antes de eliminar o desactivar un canal

Antes de eliminar o desactivar un canal, el cuadro de confirmación enumera las reglas que lo usan. Si la regla tiene otros canales activados, simplemente pierde este; si es el único canal activado de la regla, los eventos que coincidan con ella dejarán de enviar notificaciones. Al desactivar, el cuadro aparece solo si hay referencias. Las referencias se comprueban una vez más al confirmar; si la configuración cambió entretanto, la lista se actualiza y se pide una segunda confirmación. El endpoint es `GET /api/system/refs/channel/<clave del canal>`.

### Impacto antes de eliminar o desactivar una regla

Antes de eliminar o desactivar una regla, el cuadro de confirmación enumera los eventos que ninguna regla enviará: según el nivel típico de cada evento, son los que esta regla envía y ninguna de las demás reglas activadas con un canal activado enviaría. Al desactivar, el cuadro solo aparece si hay eventos de este tipo; si la regla ya está desactivada o no tiene ningún canal activado, ahora no envía nada y no se enumeran eventos. El endpoint es `GET /api/system/refs/notifyRule/<key de la regla>`.

## Plantillas de reglas

Al crear una regla, puedes pulsar una plantilla para rellenar los eventos, el nivel y el tiempo de silenciamiento, y luego elegir los canales y guardar:

| Plantilla | Eventos |
| --- | --- |
| Fallos críticos | Fallo de actualización de DDNS, fallo de renovación de certificado, backend no disponible, salida anómala de un subproceso, fallo de copia de seguridad, salida de contenedor |
| Caducidad de certificados | Certificado a punto de caducar, fallo de renovación (silenciamiento de 24 horas) |
| Cambios de dirección | Actualización de registro DDNS, cambio de dirección STUN |
| Estado de servicios | Backend no disponible y recuperado, salida de contenedor, salida de subproceso |
| Seguridad e inicios de sesión | Inicio de sesión fallido, IP bloqueada, inicio de sesión correcto, inicio de sesión desde una dirección nueva, acceso a contenido sensible |
| Alertas de rendimiento | Activación y recuperación de alertas de rendimiento (sin silencio) |
| Cambios de configuración | Cada cambio de configuración hecho en la interfaz de administración |
| Actualizaciones | Actualizaciones de seguridad y nuevas versiones de Gately, nuevas versiones de programas gestionados e imágenes de contenedores (sin silencio) |

## Tipos de evento

| Tipo de evento | Nombre | Nivel | Desencadenante |
| --- | --- | --- | --- |
| `ddns.changed` | DNS dinámico: registro actualizado | Info | Una tarea DDNS actualizó su registro correctamente |
| `ddns.failed` | DNS dinámico: fallo de actualización | Error | Una tarea DDNS falló varias rondas seguidas (3 consecutivas, o 2 que abarcan más de 5 minutos); se envía una vez por racha de fallos |
| `stun.changed` | STUN: dirección de traversal modificada | Info | Cambió la dirección de traversal de una regla STUN |
| `ssl.expiring` | Certificado: caduca pronto | Advertencia | Quedan menos de 7 días de validez; cada certificado se recuerda como máximo una vez cada 24 horas |
| `ssl.renew_failed` | Certificado: fallo de renovación | Error | Falló la emisión o la renovación de un certificado |
| `ssl.deploy_failed` | Certificado: fallo de despliegue | Error | Falló el despliegue de un certificado en uno de sus destinos (directorio, SSH o comando local); Gately lo reintenta más tarde |
| `waf.blocked` | WAF: petición bloqueada | Advertencia | El WAF bloqueó una petición, con los campos `ip`, `host` y `path`; también se emite cuando el prefiltro de solicitudes de un sitio detecta un sondeo, con `reason` adicional |
| `upstream.down` | Proxy inverso: backend caído | Error | Un backend de un servicio web se consideró no disponible |
| `upstream.up` | Proxy inverso: backend recuperado | Info | Un backend no disponible se recuperó |
| `docker.exited` | Docker: contenedor terminado | Advertencia o Error | Un contenedor terminó con un código de salida distinto de cero (advertencia) o fue terminado por quedarse sin memoria (error) |
| `process.exited` | Subproceso terminado de forma anómala | Error | Un subproceso gestionado por Gately terminó de forma anómala y se reiniciará automáticamente; el origen es el nombre de registro de ese proceso |
| `backup.done` | Copia de seguridad: completada | Info | Una copia programada o manual se realizó correctamente en todos los destinos; consulta [Copia de seguridad de la configuración](/es/docs/modules/backup) |
| `backup.failed` | Copia de seguridad: fallida | Error | Falló el empaquetado de la copia o la escritura en algún destino |
| `cron.failed` | Tarea programada: ejecución fallida | Error | Una ejecución programada de una tarea sigue fallando tras agotar los reintentos. El origen es el nombre de la tarea, con los campos `task`, `attempts` y `error`; las ejecuciones manuales no lo publican. Véase [Herramientas](/docs/modules/tools) |
| `auth.failed` | Autenticación: fallos repetidos | Advertencia | Se publica con cada fallo de inicio de sesión en la interfaz de administración (contraseña, código de dos factores o passkey rechazados), con el campo `ip`. Si no quieres recibirlo cada vez, define «Silencio (s)» en la regla o deja que la prevención de intrusiones bloquee según el número de fallos |
| `fileauth.failed` | Servicios de archivos: inicio de sesión fallido | Advertencia | Falló un inicio de sesión en WebDAV, FTP o SMB, o fue rechazado por exceso de fallos. El origen es el nombre del servicio; el evento incluye los campos `ip` y `service` (`WebDAV`, `FTP` o `SMB`), y `user` cuando se envió un nombre de usuario. Como máximo un evento por origen cada 5 segundos; la prevención de intrusiones puede contarlo para bloquear el origen, véase [Prevención de intrusiones](/es/docs/modules/guard) |
| `auth.banned` | Autenticación: IP bloqueada | Advertencia | Los fallos repetidos de autenticación de un servicio web activaron un bloqueo automático |
| `auth.flood` | Autenticación: posible fuerza bruta distribuida | Advertencia | En 10 minutos, los fallos de inicio de sesión en la interfaz de administración desde direcciones desconocidas (que nunca han iniciado sesión con éxito) alcanzaron el «Presupuesto de fallos de direcciones desconocidas» (20 por defecto). A partir de entonces, el inicio de sesión con contraseña desde direcciones desconocidas queda limitado temporalmente, y las direcciones que ya iniciaron sesión con éxito no se ven afectadas. Se publica una sola vez por ventana; véase [Modelo de seguridad](/es/docs/guide/security) |
| `guard.banned` | Prevención de intrusiones: IP bloqueada | Advertencia | Una regla de registros, un puerto trampa o la detección de escaneos de puertos bloqueó una IP o una red, con los campos `ip` y `reason` (y `count` cuando se bloquean varias direcciones a la vez) |
| `knock.opened` | Port knocking: knock correcto | Info | Un knock superó la autenticación y se permitió la dirección de origen, con los campos `ip`, `rule` y `ports`; consulta [Port Knocking](/es/docs/modules/knock) |
| `knock.failed` | Port knocking: knock rechazado | Advertencia | Un paquete enviado por una conexión TCP del enrutamiento de protocolos no superó la autenticación o la regla lo rechazó (repetición, marca de tiempo caducada, puerto no permitido, usuario incorrecto, etc.). Incluye los campos `ip`, `reason` y `via` (`tcp`); se registra como máximo una vez cada 5 segundos por origen y la prevención de intrusiones puede contarlo para bloquear. Las direcciones de origen UDP se pueden falsificar (incluidas repeticiones de paquetes válidos), así que los toques UDP rechazados solo se cuentan y registran, sin este evento |
| `login.success` | Interfaz de administración: inicio de sesión correcto | Info | Un inicio de sesión en la interfaz de administración se realizó correctamente, con los campos `ip` y `user` |
| `login.newip` | Interfaz de administración: inicio de sesión desde una dirección nueva | Advertencia | Un inicio de sesión en la interfaz de administración se realizó correctamente desde una dirección de origen que nunca antes había iniciado sesión con éxito, con los campos `ip` y `user`. Se comprueban los inicios con contraseña, Passkey, terceros y la pasarela unificada de fnOS; el primer inicio solo crea la referencia y no notifica; las direcciones IPv6 se agrupan por /64; se registran como máximo 200 orígenes y, al superarlos, se elimina el que lleva más tiempo sin aparecer |
| `audit.change` | Interfaz de administración: cambio de configuración | Info | Cualquier operación de cambio en la interfaz de administración, con los campos `actor`, `ip`, `method` y `path`; consulta [Auditoría e historial de configuración](/es/docs/guide/audit) |
| `audit.access` | Interfaz de administración: acceso a contenido sensible | Advertencia | Descarga de copias de seguridad, paquetes de diagnóstico o claves privadas de certificados, apertura de terminales, etc.; mismos campos que el anterior |
| `config.rolledback` | Panel de administración: configuración revertida automáticamente | Advertencia | Tras guardar el reenvío de puertos, el enrutamiento por protocolo, el servicio web o los ajustes globales no se confirmó el acceso a tiempo (o se revirtió a mano, o Gately arrancó varias veces seguidas), así que Gately se reinició con la configuración anterior. Véase [Confirmación tras guardar y reversión automática](/es/docs/guide/configuration#confirm) |
| `perf.alert` | Rendimiento: alerta activada | Aviso o error | La condición de una regla de alerta de rendimiento se ha mantenido durante su duración; el nivel lo fija la regla, con los campos `rule`, `metric`, `target`, `value` y `condition`; consulta [Rendimiento](/es/docs/modules/perf) |
| `perf.recovered` | Rendimiento: alerta recuperada | Información | La condición de una alerta de rendimiento activa ha dejado de cumplirse; mismos campos |
| `system.update` | Gately: nueva versión disponible | Información | Una comprobación automática o manual encontró una versión nueva; campos `current`, `latest`, `url`; cada versión se notifica una vez, consulta [Comprobación automática de actualizaciones](/es/docs/guide/install#update-check) |
| `system.security` | Gately: actualización de seguridad | Error | La versión actual está afectada por un aviso de seguridad publicado, o una versión más reciente incluye correcciones de seguridad; campos `current`, `latest`, `url`, `advisories`, `securityReleases`; se vuelve a notificar si aparece un problema nuevo |
| `program.update` | Programas gestionados: nueva versión disponible | Información | La comprobación automática encontró una versión nueva de frp, cloudflared, Tailscale, NetBird o File Browser instalados; el origen es el nombre del programa; campos `program`, `current`, `latest` |
| `docker.update` | Docker: imagen más reciente disponible | Información | La comprobación programada de Docker encontró imágenes más recientes; un aviso por comprobación y una sola vez por imagen nueva; campo `count` |
| `notify.test` | Notificación de prueba | Info | Generada por el botón «Probar» del canal; no participa en la coincidencia con las reglas |

## Enviar una prueba

El botón «Probar» de la tarjeta de un canal envía un mensaje titulado «Notificación de prueba» directamente a ese canal. Se salta las reglas y funciona incluso si el canal no está activado. Si se completa, se muestra «Notificación de prueba enviada»; si falla, se muestra el error concreto. Los resultados de las pruebas también aparecen en «Envíos recientes», con «Prueba» en la columna de la regla.

La API correspondiente es `POST /api/notify/channels/{key}/test`. Requiere una sesión iniciada: envía una solicitud a cualquier dirección indicada en el canal, por lo que los tokens de API no pueden usarla.

El diálogo de edición del canal webhook también tiene **Enviar prueba**: envía una notificación de prueba con lo que está rellenado ahora (sin necesidad de guardar) y la ventana de resultado muestra los valores de `{title}` y demás variables, la solicitud realmente enviada y la respuesta, y señala los nombres de variable de la plantilla que no existen; esta prueba no se añade a las entregas recientes. El endpoint es `POST /api/notify/channels/test-webhook` (solo con sesión iniciada; los tokens de API reciben 403).

# Archivos y herramientas de operación

## WebDAV

Se configura en la pestaña «WebDAV» de la página «Servicios de archivos → Compartir archivos» de la barra lateral.

| Campo | Por defecto | Descripción |
| --- | --- | --- |
| `enable` | Desactivado | Activa el servicio; cuando está activado se requiere al menos un usuario |
| `listenIp` | Vacío | Dirección de escucha; déjalo vacío para escuchar en todas las direcciones |
| `port` | 18800 | Puerto de escucha |
| `tls` | Desactivado | Activa HTTPS; el certificado lo proporciona por SNI el módulo [Certificados SSL](/es/docs/modules/ssl) |
| `mdns` | Desactivado | Anuncia este servicio en la red local (`_webdav._tcp`, o `_webdavs._tcp` con HTTPS); consulta [Descubrimiento LAN](#discovery) |
| `mdnsName` | Vacío | Nombre mostrado en el anuncio; vacío para «nombre de host (Gately)». Máximo 63 bytes, sin puntos |
| `users` | Ninguno | Varios usuarios. Cada uno tiene `name`, `password`, `root` (una ruta de directorio absoluta) y `readOnly`, o usa `mounts` para montar varios directorios |
| `sharedUsers` | Desactivado | Permite que los [usuarios compartidos](#shared-users) inicien sesión en este servicio |

Cada usuario puede apuntar a un directorio o montar varios directorios:

- **Un solo directorio**: define `root` y `readOnly`. Tras iniciar sesión, la raíz es ese directorio.
- **Varios directorios**: pulsa «Montar varios directorios» en la interfaz, o rellena varias entradas en `mounts`. Cada entrada tiene `name` (nombre visible, no puede contener `/` y es único dentro de un mismo usuario), `path` (una ruta absoluta) y `readOnly`. Tras iniciar sesión, la raíz lista los directorios por nombre. La propia raíz no admite escritura y los archivos no se pueden mover entre directorios distintos.
- Los directorios (`root` y el `path` de `mounts`) no pueden ser el directorio de configuración de Gately ni un directorio dentro de él: ese directorio guarda las claves de inicio de sesión, y un usuario del servicio de archivos que pueda leerlo puede convertirse en administrador. Los directorios de este tipo guardados antes de la actualización dejan de servir contenido, el resto de directorios y usuarios sigue funcionando y el registro de ejecución pide que los cambies. Un directorio que contenga el directorio de configuración (por ejemplo, compartir todo el volumen `/vol1` con el directorio de datos de Gately dentro) funciona con normalidad y el directorio de configuración se oculta automáticamente: no aparece en los listados, no se puede alcanzar por ruta, con `..`, enlaces simbólicos ni otra combinación de mayúsculas, los archivos no se pueden renombrar, mover ni copiar hacia dentro o hacia fuera de él, y los directorios que lo contienen no se pueden renombrar ni eliminar. Lo mismo se aplica a los [usuarios compartidos](#shared-users), a los directorios locales de los montajes de almacenamiento y a los directorios de los sitios estáticos de los servicios web. File Browser lee los directorios directamente como programa externo y no puede ocultar el directorio de configuración, así que sus directorios compartidos se rechazan siempre que se solapen con él, incluso cuando lo contienen.
- **Nota**: `remark` indica para qué sirve la cuenta (por ejemplo «TV del salón» o «Copia del móvil»), hasta 200 caracteres, y solo se muestra en la interfaz de administración; los [usuarios compartidos](#shared-users) también la tienen.
- **Activar y desactivar**: cada usuario (incluidos los [usuarios compartidos](#shared-users)) tiene un interruptor; el campo `disabled` en `true` significa desactivado, y las configuraciones antiguas sin ese campo están activadas. Un usuario desactivado conserva toda su configuración pero no puede iniciar sesión aunque la contraseña sea correcta; un usuario local desactivado sigue ocupando su nombre, así que un usuario compartido con el mismo nombre tampoco puede iniciar sesión en ese servicio. Las conexiones existentes se cortan al reiniciarse el servicio tras el cambio (para usuarios compartidos, WebDAV rechaza desde la siguiente petición). Los usuarios desactivados siguen contando como añadidos, por lo que el servicio sigue activado aunque todos estén desactivados.
- **Elegir un directorio de los montajes de almacenamiento**: el botón de disco a la derecha del campo de directorio lista los directorios locales de los montajes de almacenamiento activados; al elegir uno se rellena la ruta (con varios directorios, un nombre vacío toma el nombre del montaje). Los directorios compartidos de File Browser se eligen igual. Los montajes remotos WebDAV y SMB no son directorios locales y no aparecen.

**Limitación de inicios de sesión**: WebDAV, FTP y SMB limitan las contraseñas erróneas por dirección de origen. Tras 10 fallos en 15 minutos, todos los inicios de sesión de ese origen se rechazan hasta que termine la ventana (WebDAV devuelve `429`, FTP y SMB devuelven un fallo de inicio de sesión y SMB además registra "demasiados inicios de sesión fallidos, rechazado" en el registro), incluso con la contraseña correcta. Un inicio de sesión correcto no reinicia el contador y los orígenes IPv6 se cuentan por /64. Si WebDAV está detrás de un proxy inverso local como el servicio web de Gately, se usa la dirección del visitante que transmite el proxy. El contador de fallos lo conserva el módulo, así que reiniciar un servicio tras cambiar su configuración o los usuarios compartidos no lo reinicia. Cada inicio de sesión fallido (también los rechazados) publica además un evento `fileauth.failed`; en [Prevención de intrusiones](/es/docs/modules/guard) la plantilla «Inicios de sesión fallidos en servicios de archivos» puede bloquear orígenes por número de fallos, y el evento figura en el [Centro de notificaciones](/es/docs/modules/notify).

**Tiempos de espera de conexión**: una conexión keep-alive inactiva se cierra a los 2 minutos y el cliente se reconecta en su siguiente petición; una subida se corta si durante 2 minutos no llegan datos del cuerpo de la petición. Las subidas lentas pero constantes y las transferencias largas no se ven afectadas.

**Enlaces simbólicos**: el directorio compartido se abre mediante os.Root. Un enlace simbólico dentro del directorio que apunte fuera de él no se puede seguir, así que leer, escribir, listar, renombrar, copiar y mover nunca salen del directorio compartido y el acceso se rechaza; los enlaces que apuntan dentro del recurso funcionan como siempre.

## FTP

Se configura en la pestaña «FTP» de la página «Servicios de archivos → Compartir archivos». Se admiten FTP y FTPS.

| Campo | Por defecto | Descripción |
| --- | --- | --- |
| `enable` | Desactivado | Activa el servicio; cuando está activado se requiere al menos un usuario |
| `listenIp` | Vacío | Dirección de escucha; déjalo vacío para escuchar en todas las direcciones |
| `port` | 2121 | Puerto de escucha |
| `passiveStart` / `passiveEnd` | 0 | Rango de puertos de datos del modo pasivo. Cuando ambos son 0, el sistema asigna los puertos al azar; cuando se definen, debe cumplirse 1 ≤ start ≤ end ≤ 65535, y el rango debe estar permitido en el cortafuegos y en los mapeos de puertos |
| `publicHost` | Vacío | IP que se anuncia al exterior en modo pasivo. Detrás de un NAT, introduce la IP pública o reenviada. Solo se admiten direcciones IP; déjalo vacío para usar automáticamente la dirección de la conexión |
| `tlsMode` | 0 | 0 permite tanto texto plano como FTPS, 1 exige FTPS explícito (`AUTH TLS`), 2 es FTPS implícito (cifrado desde la conexión). Cuando no es 0, el certificado lo proporciona por SNI el módulo [Certificados SSL](/es/docs/modules/ssl) |
| `mdns` | Desactivado | Anuncia este servicio en la red local (`_ftp._tcp`); consulta [Descubrimiento LAN](#discovery). El FTPS implícito no tiene tipo de descubrimiento y no se anuncia |
| `mdnsName` | Vacío | Nombre mostrado en el anuncio; vacío para «nombre de host (Gately)». Máximo 63 bytes, sin puntos |
| `idleTimeout` | 900 | Segundos de inactividad antes de cerrar una conexión |
| `connectionTimeout` | 30 | Tiempo de espera, en segundos, para establecer una conexión de datos |
| `disableActiveMode` | Desactivado | Usa solo el modo pasivo, más adecuado para entornos con NAT |
| `users` | Ninguno | Varios usuarios, con los mismos campos que WebDAV: `name`, `password`, `root`, `readOnly` o `mounts`; los nombres de usuario deben ser únicos |
| `sharedUsers` | Desactivado | Permite que los [usuarios compartidos](#shared-users) inicien sesión en este servicio |

**Enlaces simbólicos y propietario**: el directorio del usuario también se abre mediante os.Root, por lo que un enlace simbólico que apunte fuera de él no se puede seguir (los enlaces dentro del directorio funcionan como siempre); `SITE CHOWN` se rechaza siempre.

## SMB

Se configura en la pestaña «SMB» de la página «Servicios de archivos → Compartir archivos», y comparte directorios locales con el Explorador de Windows, el Finder de macOS, Linux y los clientes SMB de móviles y televisores. La implementación del protocolo viene integrada en Gately (basada en [gosamba](https://github.com/ahmetozer/gosamba)) y admite SMB 2.0.2 a 3.1.1, autenticación NTLMv2 y firma, con cifrado SMB 3 obligatorio opcional; SMB 1 no se admite. Solo está disponible en Linux y macOS.

| Campo | Por defecto | Descripción |
| --- | --- | --- |
| `enable` | Desactivado | Activa el servicio; cuando está activado se requiere al menos un usuario |
| `listenIp` | Vacío | Dirección de escucha; déjalo vacío para escuchar en todas las direcciones |
| `port` | 445 | Puerto de escucha. Windows solo se conecta al 445; si el Samba incluido en un NAS como fnOS o Synology ya usa el 445, elige otro puerto, que macOS, Linux y la mayoría de reproductores pueden indicar en la dirección |
| `requireEncryption` | Desactivado | Exige cifrado SMB 3 en todas las conexiones; los dispositivos antiguos y algunos televisores que solo admiten SMB 2 no podrán conectarse |
| `mdns` | Desactivado | Anuncia este servicio en la red local (`_smb._tcp`) para que aparezca en Red del Finder de macOS; consulta [Descubrimiento LAN](#discovery) |
| `mdnsName` | Vacío | Nombre mostrado en el anuncio; vacío para «nombre de host (Gately)». Máximo 63 bytes, sin puntos |
| `users` | Ninguno | Varios usuarios con los mismos campos que WebDAV: `name`, `password`, `root`, `readOnly` o `mounts`; los nombres de usuario no distinguen mayúsculas y no pueden repetirse |
| `sharedUsers` | Desactivado | Permite que los [usuarios compartidos](#shared-users) inicien sesión en este servicio |

Los recursos compartidos pertenecen a cada usuario, y un usuario conectado solo ve y abre los suyos:

- **Un solo directorio**: el recurso compartido lleva el nombre del usuario, por ejemplo `\\192.168.1.2\alice` para el usuario `alice`.
- **Varios directorios**: cada directorio es un recurso compartido cuyo nombre es `name` (sin distinguir mayúsculas y único por usuario), y cada uno puede ser de solo lectura. Usuarios distintos pueden tener recursos con el mismo nombre, cada uno apuntando a su propio directorio.

Los nombres de usuario y de recurso no pueden contener `" / \ [ ] : ; | = , + * ? < >` ni empezar o terminar en `.`. La autenticación NTLM necesita la contraseña en texto plano, así que los usuarios cuya contraseña esté guardada como hash bcrypt deben volver a establecerla. Los archivos se leen y escriben con la identidad del proceso de Gately.

**Límites antes de iniciar sesión**: las conexiones que aún no han iniciado sesión están limitadas para que las conexiones vacías y las peticiones maliciosas no acaparen recursos. La conexión se cierra si no llega la siguiente petición en 30 segundos (incluida una conexión que nunca envía la negociación) o si 60 segundos después de conectar todavía no ha iniciado sesión. Una petición anterior al inicio de sesión no puede superar 128 KiB; si lo hace, se cierra la conexión. Puede haber como máximo 256 conexiones sin sesión en total y 32 por origen (IPv6 contado por /64); las nuevas conexiones que lo superen se cierran de inmediato y los rechazos se anotan en el registro como mucho una vez cada 30 segundos. Los límites se levantan al iniciar sesión, así que las transferencias grandes no se ven afectadas.

«Direcciones de conexión», al final de la página, muestra la dirección de cada recurso según la configuración guardada:

- Windows: escribe `\\host\recurso` en la barra de direcciones del Explorador o ejecuta `net use Z: \\host\recurso /user:usuario`
- macOS: en el Finder elige Ir → Conectarse al servidor e introduce `smb://host:puerto/recurso` (el puerto 445 puede omitirse)
- Linux: `mount -t cifs //host/recurso /mnt -o username=usuario,port=puerto`

Para diagnosticar clientes que no conectan o fallan al autenticarse, define la variable de entorno `GATELY_SMB_DEBUG=1` y reinicia Gately; los registros de depuración del protocolo se escriben en el registro de ejecución. Quita la variable al terminar.

## Descubrimiento LAN {#discovery}

WebDAV, FTP y SMB pueden activar «Descubrimiento LAN», que anuncia el servicio en la red local mediante mDNS (Bonjour / DNS-SD) para que los clientes compatibles lo vean y lo abran sin escribir una dirección:

- **SMB**: Red en la barra lateral del Finder de macOS, gestores de archivos de Linux (como Otras ubicaciones en Nautilus) y la mayoría de los clientes SMB en Android y televisores. Red en el Explorador de Windows usa otro protocolo de descubrimiento y no ve los anuncios mDNS.
- **WebDAV / FTP**: gestores de archivos de Linux (Otras ubicaciones en Nautilus y otros basados en GVfs) y apps compatibles con Bonjour (algunos gestores de archivos y reproductores de Android). El Finder de macOS y Windows no muestran estos dos tipos de servicio.

El nombre mostrado es «nombre de host (Gately)» por defecto, para distinguirlo de los servicios del mismo tipo del propio NAS, y se puede cambiar por cualquier nombre en «Nombre mostrado»; los servicios del mismo tipo con el mismo nombre reciben un sufijo como « (2)». Con la dirección de escucha vacía, el anuncio lleva las direcciones IPv4 de esta máquina en la interfaz por la que llegó la consulta (nunca las de puentes de Docker u otras interfaces); con una dirección concreta, esa dirección; con una dirección de loopback no se anuncia nada. Los enlaces de un [panel de navegación](/es/docs/modules/web#nav-panel) también se pueden anunciar con «Anunciar en la red local».

Todos los anuncios comparten un único respondedor, que comparte el puerto 5353 con avahi o mDNSResponder del sistema y solo responde a consultas de las subredes de la propia máquina. En Docker se necesita la red host; los anuncios desde una red bridge no llegan a la LAN.

## Usuarios compartidos {#shared-users}

WebDAV, FTP y SMB comparten una lista de «usuarios compartidos» con los mismos campos que los usuarios locales de cada servicio (nombre, contraseña, `root` y `readOnly`, o `mounts`), guardada en `fileusers.json` en el directorio de configuración. Se gestionan en la pestaña «Usuarios compartidos» de la página «Servicios de archivos → Compartir archivos» de la barra lateral y, al guardar, se aplican a los tres servicios; los usuarios locales de cada servicio no cambian. La parte superior de la página muestra si cada servicio permite usuarios compartidos y los usuarios compartidos con el mismo nombre que un usuario local o que SMB no puede usar.

- Cada servicio decide por su cuenta si acepta usuarios compartidos: active «Permitir usuarios compartidos» en la tarjeta «Usuarios compartidos» de la pestaña del servicio (campo `sharedUsers`) y guarde, y los usuarios compartidos podrán iniciar sesión en ese servicio; la tarjeta también muestra los usuarios compartidos guardados con su nota, su estado, sus rutas de acceso y su permiso (solo lectura o lectura y escritura), y «Gestionar usuarios compartidos» abre la pestaña «Usuarios compartidos»;
- Si un usuario local tiene el mismo nombre, solo se comprueba el usuario local (sin distinguir mayúsculas en SMB);
- Los nombres de usuarios compartidos no se pueden repetir aunque cambien las mayúsculas y no pueden contener dos puntos;
- Los cambios en los usuarios compartidos se aplican al momento: WebDAV usa la nueva configuración en la siguiente petición; si solo cambian contraseñas, FTP y SMB siguen en marcha y solo cierran las conexiones de los usuarios cuya contraseña cambió (esos clientes se reconectan con la nueva contraseña y los demás usuarios no se ven afectados); añadir o quitar usuarios o cambiar directorios o el modo de solo lectura reinicia FTP y SMB, y los clientes conectados deben volver a conectarse;
- Con el interruptor activado y al menos un usuario compartido, el servicio se puede activar sin usuarios locales;
- Un servicio activado solo con usuarios compartidos debe conservar tras el cambio un usuario compartido que pueda iniciar sesión (en SMB, uno que SMB pueda usar); si no, el cambio se rechaza;
- Si `fileusers.json` se estropea a mano (por ejemplo, una contraseña vacía o un directorio que no es ruta absoluta), ningún usuario compartido puede iniciar sesión y la página lo avisa; corríjalo y guarde para restaurarlos;
- SMB solo acepta contraseñas en texto plano y los nombres de usuario y de recurso deben cumplir las reglas de caracteres de SMB; los usuarios compartidos que no las cumplen se indican en la pestaña «Usuarios compartidos», en la pestaña «SMB» y en el registro de ejecución y se omiten, mientras que WebDAV y FTP pueden seguir usándolos.

La API es `GET` / `PUT /api/fileusers`, que requiere el permiso `fileusers:read` / `fileusers:write` para los tokens de API; `services` en la respuesta muestra cómo los usa cada servicio. Los anteriores `GET` / `PUT /api/<servicio>/shared-users` de cada servicio están obsoletos pero siguen funcionando y leen y escriben la misma lista: la lectura usa el permiso de lectura de ese servicio y un cambio necesita `webdav:write`, `ftp:write` y `smb:write` a la vez.

**Cambio de contraseña por el usuario**: activa Cambio de contraseña por el usuario en la pestaña «Usuarios compartidos» de la página «Compartir archivos» y guarda; los usuarios compartidos podrán cambiar su contraseña en `https://dominio-del-sitio/__gately_auth/password` de cualquier sitio del servicio web con autenticación web, indicando el nombre de usuario, la contraseña actual y la nueva (de 8 a 128 caracteres). WebDAV, FTP y SMB usan la nueva contraseña de inmediato (FTP y SMB no se reinician, solo cierran las conexiones abiertas de ese usuario y el cliente se reconecta con la nueva contraseña). Las contraseñas en texto plano siguen en texto plano y los hashes bcrypt siguen como hash; una contraseña actual incorrecta cuenta para el mismo límite de intentos y bloqueo automático que el inicio de sesión web. El interruptor se guarda como `selfService` en `fileusers.json`, con el mismo nombre de campo en la API. Para los usuarios compartidos de inicio de sesión web, consulta [cambio de contraseña en el servicio web](/es/docs/modules/web#self-service-password).

## File Browser {#filebrowser}

Se configura en «File Browser», dentro del grupo «Servicios de archivos». Gately aloja [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser), un gestor de archivos web que previsualiza imágenes, vídeos y documentos, sube y descarga archivos, crea enlaces para compartir y tiene sus propios usuarios y permisos. El filebrowser/filebrowser original se archivó en 2026 y ya no recibe correcciones de seguridad, por eso Gately aloja la bifurcación Quantum, que sigue mantenida.

El programa no viene incluido en Gately. La tarjeta «Instalación en línea» al pie de la página descarga FileBrowser Quantum de GitHub en `bin/filebrowser` dentro del directorio de configuración y permite actualizar, instalar una versión concreta, usar un proxy de descarga propio, revertir y desinstalar; tras actualizar o revertir, las instancias activas se reinician. Consulta [Instalación, actualización y reversión en línea](/es/docs/modules/tunnels#install). El botón «Restaurar valores predeterminados» de la cabecera borra todas las instancias y sus datos; consulta [Restaurar valores predeterminados](/es/docs/modules/tunnels#reset). También puedes colocar el programa tú mismo e indicar su ruta. El programa se busca en este orden: la ruta indicada, `bin/` en el directorio de configuración y `PATH`; la página avisa si el programa encontrado no es Quantum (por ejemplo, el original en `PATH`).

Cada instancia es un proceso de File Browser independiente:

| Campo | Predeterminado | Descripción |
| --- | --- | --- |
| `listenIp` | vacío | Dirección de escucha; vacío escucha en todas las direcciones IPv4. Usa `127.0.0.1` si solo se accede a través de un proxy inverso del Servicio web |
| `port` | 8080 | Puerto de escucha |
| `baseUrl` | `/` | Ruta base; si usas un proxy inverso por ruta en el Servicio web (por ejemplo `/files`), introduce la misma ruta |
| `accessUrls` | Vacío | URL de acceso, admite varias, como `https://files.example.com/` con proxy inverso del servicio web; se muestran en la tarjeta de la instancia. Si está vacío, se deduce de la dirección y el puerto de escucha. El esquema, host y puerto de la primera URL se escriben en `http.externalUrl` de File Browser, que usan los enlaces compartidos |
| `sources` | ninguno | Directorios compartidos, cada uno con `path` (absoluta), `name` (nombre visible, por defecto el del directorio) y `readOnly`; los usuarios nuevos acceden a todos por defecto; no pueden solaparse con el directorio de configuración de Gately (serlo, estar dentro ni contenerlo), porque File Browser lee los directorios directamente y no puede ocultarlo |
| `authMethod` | `password` | Inicio de sesión: `password` con usuario y contraseña, `proxy` confía en la cabecera de usuario del proxy inverso, `noauth` sin inicio de sesión |
| `proxyHeader` | `Remote-User` | Cabecera con el nombre de usuario para `proxy`; los usuarios que no existen se crean automáticamente |
| `adminUser` | `admin` | Usuario administrador |
| `adminPassword` | ninguno | Contraseña del administrador, al menos 8 caracteres, obligatoria con `password` |
| `trustProxyHeaders` | desactivado | Confía en `X-Forwarded-*` y `X-Real-IP`; actívalo detrás de un proxy inverso |
| `disableWebDav` | desactivado | Desactiva la interfaz WebDAV integrada en File Browser |
| `locale` | vacío | Idioma de la interfaz para usuarios nuevos, como `es`; vacío es inglés |
| `tokenHours` | 2 | Duración de la sesión en horas |

- La contraseña del administrador se sincroniza con File Browser en cada inicio, así que prevalece el valor de Gately; los demás usuarios, enlaces compartidos y preferencias se gestionan en File Browser y se guardan en la base de datos de la instancia.
- El archivo de configuración, la base de datos y la caché se guardan en `filebrowser/<clave de la instancia>/` dentro del directorio de configuración, con el archivo de configuración en 0600; la contraseña del administrador llega al proceso mediante una variable de entorno y nunca se escribe en un archivo. Al eliminar una instancia se elimina este directorio, y los archivos de los directorios compartidos se conservan tal cual.
- Una instancia cuyo directorio compartido no existe no se inicia, y su tarjeta muestra el motivo.
- Para el acceso desde fuera, añade en el [Servicio web](/es/docs/modules/web) un sitio de proxy inverso hacia `http://127.0.0.1:puerto`, protégelo con HTTPS y control de acceso y activa «Confiar en cabeceras del proxy». El método `proxy` necesita la autenticación delegada del Servicio web para poner el nombre de usuario en la cabecera, y el puerto de File Browser debe quedar cerrado al exterior, ya que de lo contrario se podría falsificar la cabecera para iniciar sesión.
- Los archivos se leen y escriben con la identidad del proceso de Gately.
- **Configuración adicional**: la **Configuración adicional** de la ventana de edición admite parámetros que el formulario no tiene, en el formato YAML del `config.yaml` de FileBrowser Quantum. Al guardar se fusiona nivel por nivel en la configuración generada, y un parámetro con el mismo nombre toma el valor de la configuración adicional, por ejemplo para cambiar el nombre del sitio, abrir el registro o activar el inicio de sesión OIDC:

  ```yaml
  frontend:
    name: Archivos de casa
  auth:
    methods:
      password:
        signup: true
  ```

  Los parámetros que corresponden a los campos anteriores, la base de datos, el directorio de caché, los registros y el directorio compartido `server.sources` (Gately comprueba que el directorio compartido no se solape con el directorio de configuración) no se pueden escribir aquí; al guardar se listan los nombres de parámetros en conflicto. Los parámetros disponibles están en la [documentación de configuración de FileBrowser Quantum](https://filebrowserquantum.com/en/docs/configuration/). La configuración adicional puede contener secretos (como el `clientSecret` de OIDC); las cuentas y tokens de solo lectura no ven su contenido.

## Montajes de almacenamiento

Añade montajes en «Montajes de almacenamiento», dentro del grupo «Servicios de archivos», y administra los archivos en línea desde la página.

| Campo | Descripción |
| --- | --- |
| `name`, `remark`, `enable` | Nombre, nota e interruptor de activación |
| `type` | `local` (directorio local), `webdav` (WebDAV remoto) o `smb` (recurso compartido SMB) |
| `path` | Directorio local, debe ser una ruta absoluta existente (lo usa `local`); no puede ser el directorio de configuración de Gately ni un directorio dentro de él; un directorio que lo contenga (por ejemplo, un volumen de datos completo) sí se puede usar y el directorio de configuración se oculta automáticamente |
| `url`, `username`, `password` | Dirección remota y cuenta; la contraseña se enmascara en la interfaz (lo usan `webdav` y `smb`). La dirección WebDAV empieza por `http://` o `https://`; la dirección SMB tiene la forma `smb://host[:puerto]/recurso[/subdirectorio]`, admite SMB2/3 y con el usuario vacío se conecta como invitado |
| `skipVerify` | Omite la verificación del certificado HTTPS (lo usa `webdav`) |
| `domain` | Dominio o grupo de trabajo para la autenticación SMB, normalmente vacío (lo usa `smb`) |
| `readOnly` | Montaje de solo lectura; el gestor de archivos rechaza cualquier operación de escritura |

El gestor de archivos en línea permite explorar directorios, descargar archivos, subir en streaming (el archivo completo no se carga en memoria), crear directorios, renombrar y eliminar. Un montaje puede servir como ubicación de destino de una tarea de copia de seguridad: los archivos de copia se escriben en el directorio indicado del montaje y los archivos antiguos se eliminan según la política de retención.

Antes de eliminar o desactivar un montaje, el cuadro de confirmación lista los objetos afectados: los destinos de copia de seguridad que lo usan y los despliegues de certificados «escribir en un montaje de almacenamiento»; en los montajes de tipo directorio local, también los usuarios y recursos compartidos de WebDAV, FTP y SMB, los directorios compartidos de File Browser, las raíces de sitios estáticos y los despliegues locales de certificados cuyo directorio se solapa con el suyo (marcados como coincidencia por directorio), con una explicación del impacto. Las cuentas de solo lectura pueden consultarlo con la API `GET /api/system/refs/storage/<clave del montaje>`.

## Montajes de rclone {#rclone}

Se configura en «Montajes de rclone», dentro del grupo «Servicios de archivos». Gately aloja [rclone](https://rclone.org) y monta un almacenamiento en la nube WebDAV remoto como disco local (letra de unidad en Windows) o como directorio. Después, los programas locales, WebDAV, FTP, SMB y File Browser de Gately, y los [montajes de almacenamiento](#montajes-de-almacenamiento) pueden usar ese almacenamiento como un directorio local, por ejemplo montar OpenList, Nextcloud u otro servicio WebDAV en `/mnt/cloud` y compartirlo en la red local por SMB.

El programa no viene incluido en Gately. La tarjeta «Instalación en línea» al pie de la página descarga la versión oficial de rclone de GitHub en `bin/rclone` dentro del directorio de configuración, verifica la suma SHA-256 y permite actualizar, instalar una versión concreta, usar un proxy de descarga propio, revertir y desinstalar; tras actualizar o revertir, los puntos de montaje activos se vuelven a montar automáticamente. Consulta [Instalación, actualización y reversión en línea](/es/docs/modules/tunnels#install). El botón «Restaurar valores predeterminados» de la cabecera desmonta y elimina todos los puntos de montaje junto con su caché; consulta [Restaurar valores predeterminados](/es/docs/modules/tunnels#reset). También puedes colocar el programa tú mismo e indicar su ruta. El programa se busca en este orden: la ruta indicada, `bin/` en el directorio de configuración y `PATH`. Hay versiones oficiales para Linux (amd64, arm64, armv5 a v7, mips, mipsle), Windows (amd64), macOS (Intel, Apple Silicon) y FreeBSD (amd64); riscv64 no tiene paquete oficial, instala rclone por tu cuenta e indica la ruta.

**Dependencias del sistema**: en la parte superior de la página, Gately comprueba qué le falta al sistema y muestra indicaciones de instalación.

| Sistema | Tipo de montaje | Necesario |
| --- | --- | --- |
| Linux (incluidos NAS como fnOS y Synology) | FUSE | El dispositivo `/dev/fuse` y `fusermount3` (o `fusermount`). Debian, Ubuntu: `apt install fuse3`; normalmente ya viene incluido |
| OpenWrt | FUSE | `kmod-fuse` y `fuse3-utils`: `opkg install kmod-fuse fuse3-utils` (desde OpenWrt 25.12, `apk add kmod-fuse fuse3-utils`) |
| Docker | FUSE | La imagen oficial de Gately incluye `fusermount3`; el contenedor necesita `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor:unconfined`, y el directorio del punto de montaje se monta en el contenedor con `:rshared` para que el anfitrión y otros contenedores vean el contenido montado (véase el ejemplo siguiente); este directorio ya es un punto de montaje dentro del contenedor, por lo que debe activar «Permitir directorio no vacío» en los parámetros avanzados |
| macOS | NFS (predeterminado) o FUSE | Por defecto rclone usa su método NFS (`nfsmount`), no hace falta instalar ningún controlador; si hay macFUSE o FUSE-T instalado, se usa FUSE automáticamente. El «tipo de montaje» también se puede indicar manualmente |
| Windows | WinFsp | Instala [WinFsp](https://winfsp.dev); el punto de montaje puede ser una letra de unidad (por ejemplo `X:`, `*` para asignación automática) o un directorio que no exista; una letra de unidad solo es visible en la sesión de inicio de sesión que lanzó Gately, por lo que no aparece en el Explorador cuando Gately se ejecuta como servicio de Windows; en ese caso use como punto de montaje un directorio que no exista |
| FreeBSD | FUSE | Carga el módulo del kernel `fuse` (`kldload fuse`) e instala `fusermount` |

Ejemplo de Docker Compose (monta el almacenamiento en la nube en `/mnt/cloud` del anfitrión):

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    network_mode: host
    stop_grace_period: 40s
    devices:
      - /dev/fuse:/dev/fuse
    cap_add:
      - SYS_ADMIN
    security_opt:
      - apparmor:unconfined
    volumes:
      - ./gately-data:/etc/gately
      - /mnt/cloud:/mnt/cloud:rshared
```

Cada punto de montaje es un proceso rclone independiente:

| Campo | Predeterminado | Descripción |
| --- | --- | --- |
| `name`, `remark`, `group`, `enable` | ninguno | Nombre, nota, grupo e interruptor de activación; al activarse se monta, al desactivarse o eliminarse se desmonta; cambiar solo el nombre, la nota o el grupo no vuelve a montar |
| `url` | ninguno | Dirección WebDAV, empieza por `http://` o `https://`, sin credenciales, parámetros de consulta ni ancla |
| `username`, `password` | vacío | Cuenta y contraseña, vacío para acceso anónimo; la contraseña se enmascara en la interfaz y «Mostrar» revela el texto en claro |
| `vendor` | vacío | Tipo de servicio WebDAV: `nextcloud`, `owncloud`, `sharepoint`, `sharepoint-ntlm`, `fastmail`, `rclone`; vacío para WebDAV genérico |
| `skipVerify` | desactivado | Omite la verificación del certificado HTTPS, para certificados autofirmados |
| `rootPath` | vacío | Monta solo un subdirectorio del remoto, vacío monta la raíz |
| `mountPoint` | ninguno | Punto de montaje. En Linux y macOS, una ruta absoluta que se crea automáticamente si no existe; un directorio existente debe estar vacío (salvo con «Permitir directorio no vacío»); en Windows, una letra de unidad o un directorio que no exista; no puede ser el directorio raíz ni solaparse con el directorio de configuración de Gately; los puntos de montaje activos no pueden ser iguales ni estar anidados; no puede estar dentro de directorios del sistema como `/etc`, `/usr`, `/boot`, `/proc` o `/var/spool`, ni dentro de un directorio `.ssh`, ni solaparse con el directorio raíz de caché; el nombre del sistema de archivos que muestran `df` y `mount` sigue el nombre del punto de montaje, y se sustituyen los caracteres que las opciones de FUSE no admiten |
| `mountMode` | `auto` | `auto` elige según el sistema, `fuse` usa FUSE / WinFsp, `nfs` usa NFS (no compatible con Windows) |
| `readOnly` | desactivado | Montaje de solo lectura |
| `preset` | `standard` | Preajuste de parámetros, véase la tabla siguiente |
| `options` | vacío | Parámetros avanzados, los campos vacíos usan el preajuste: `vfsCacheMode` (`off`, `minimal`, `writes`, `full`), `vfsCacheMaxSize`, `vfsCacheMaxAge`, `dirCacheTime`, `readAhead`, `bufferSize`, `readChunkSize`, `attrTimeout`, `uid`, `gid`, `umask`, `allowOther`, `allowNonEmpty`, `noModTime`, `volName` (Windows, macOS), `networkMode` (Windows) |
| `extraArgs` | vacío | Se añade tal cual a la línea de comandos de rclone, con soporte de comillas y escapes con barra invertida; las opciones que gestiona Gately o que suponen un riesgo de seguridad, como `--rc`, `--config`, `--daemon`, `--password-command` y `--cache-dir`, se rechazan; también se rechazan las opciones que abren servicios de red, leen o escriben archivos arbitrarios o escriben credenciales en el registro, como `--addr`, `--metrics-addr`, `--cpuprofile`, `--temp-dir`, `--ca-cert` y `--dump` |

| Preajuste | Uso | Parámetros |
| --- | --- | --- |
| `standard` | Documentos cotidianos y la mayoría de servicios WebDAV | `vfsCacheMode=writes`, `dirCacheTime=5m` |
| `media` | Reproducir vídeo y música | `vfsCacheMode=full`, `vfsCacheMaxSize=10G`, `vfsCacheMaxAge=12h`, `dirCacheTime=30m`, `readAhead=128M`, `bufferSize=32M` |
| `lowmem` | Dispositivos con poca memoria y flash, como routers | `vfsCacheMode=minimal`, `dirCacheTime=5m`, `bufferSize=4M`, `readChunkSize=8M` |
| `custom` | Rellenarlo todo uno mismo | Sin valores de preajuste, los campos vacíos usan los valores predeterminados de rclone |

- La cuenta, la contraseña y el interruptor del certificado llegan a rclone mediante variables de entorno y no se ven en la línea de comandos; la contraseña se pasa en el formato oculto de rclone, el archivo de configuración que usa rclone está vacío y no se lee ningún `rclone.conf` existente en la máquina.
- Si rclone termina de forma anómala, Gately lo reinicia automáticamente tras limpiar los montajes huérfanos (en Linux `Transport endpoint is not connected`); al salir Gately, y al desactivar o eliminar un punto de montaje, se desmonta. Gately solo desmonta los montajes del propio rclone, no toca otros sistemas de archivos. El estado de la tarjeta muestra «Montado», «Huérfano» o el motivo del error.
- La caché se guarda por defecto en `rclone/<clave del punto de montaje>/cache` dentro del directorio de configuración. El preajuste `media` y el modo de caché `full` ocupan mucho espacio; en dispositivos con flash pequeño como los routers, indica en el campo «Directorio raíz de la caché» de la página una ruta absoluta en un disco externo; la categoría rclone de «Uso de almacenamiento» en los ajustes cuenta ese espacio. Al eliminar un punto de montaje se elimina también su caché. El directorio raíz de caché no puede estar dentro de un directorio del sistema, del directorio de configuración de Gately ni de ningún punto de montaje.
- En los modos de caché `writes` y `full`, los archivos escritos en el almacenamiento en la nube se escriben primero en la caché local y, por defecto, se suben unos 5 segundos después. Al desactivar, reiniciar o salir, rclone desmonta primero y después sube el contenido pendiente de la caché; Gately espera como máximo 30 segundos y luego fuerza el cierre, así que no desactives un punto de montaje en mitad de una subida grande. Si necesitas que la escritura llegue de inmediato al disco, usa el modo de caché `off`. En Windows rclone se termina de inmediato al desactivar el montaje o al salir Gately, sin esperar a las subidas; Docker mata el proceso 10 segundos después de detener un contenedor por defecto, así que con caché de escritura configura `stop_grace_period: 40s` en Compose (`docker stop -t 40`); si no, lo que quede en la caché se sube en el siguiente montaje.
- Los almacenamientos WebDAV con «Montar en el sistema» activado en Lucky reciben también un punto de montaje de rclone al importar `lucky_storagemanagement.lkcf` (desactivado por defecto, actívalo tras confirmar las dependencias; si eliges «Conservar el estado de activación» al importar, se usa el estado de Lucky), véase [Migrar desde Lucky](/es/docs/guide/migration).
- Antes de eliminar o desactivar un punto de montaje, el cuadro de confirmación lista los objetos cuyo directorio se solapa con el del punto de montaje: usuarios y recursos compartidos de WebDAV, FTP y SMB, directorios compartidos de File Browser, raíces de sitios estáticos, despliegues locales de certificados y montajes de almacenamiento de tipo directorio local, con una explicación del impacto; la API es `GET /api/system/refs/rclone/<clave del punto de montaje>`.
- Un token de API con permiso de escritura puede montar el almacenamiento en la nube en cualquier directorio del servidor y ejecutar parámetros de línea de comandos de rclone, lo que equivale a permiso de escritura sobre archivos y comandos; concédelo solo a scripts de total confianza.

## Wake-on-LAN

Gestiona los dispositivos en «Wake-on-LAN» y envíales paquetes mágicos (6 bytes de `0xFF` seguidos de la MAC repetida 16 veces).

| Campo | Por defecto | Descripción |
| --- | --- | --- |
| `name` | Ninguno | Nombre del dispositivo, obligatorio |
| `macs` | Ninguno | Direcciones MAC, una por línea, al menos una; puedes introducir varias para un mismo dispositivo |
| `broadcastIps` | Vacío | Direcciones de difusión IPv4. Cuando está vacío, los paquetes se envían a `255.255.255.255` y a la dirección de difusión de cada interfaz de red activada |
| `port` | 9 | Puerto UDP de destino |
| `repeat` | 3 | Número de veces que se envía a cada MAC, hasta 20 |
| `checkAddr` | Vacío | Dirección de comprobación de conexión con la forma `host:port`, por ejemplo `192.168.1.10:3389`; déjalo vacío para omitir la comprobación |
| `shutdownMode` | Vacío | Método de apagado remoto: `agent` (agente en el dispositivo), `ssh` (comando SSH) o `http` (petición HTTP); vacío para no permitir apagado |
| `shutdownConn` | Vacío | Conexión SSH de la [terminal web](/es/docs/modules/terminal) que usa el método `ssh` |
| `shutdownCommand` | Ninguno | Comando de apagado del método `ssh`, de una sola línea, como `shutdown -h now` o `shutdown /s /t 0` |
| `agentToken` | Generado automáticamente | Token del agente del método `agent`, enmascarado en la API |
| `shutdownHttp` | Vacío | Petición del método `http`: `method`, `url`, `headers`, `body`, `insecure` |
| `bemfaTopic` | Vacío | Tema de Bemfa; vacío para no usar control por voz; no puede repetirse entre dispositivos |
| `remark` | Vacío | Nota |

Pulsa Encender en la lista de dispositivos para enviar el paquete mágico, y la página muestra si el dispositivo está conectado según `checkAddr`.

### Apagado remoto

Elige un método en *Apagado remoto* del dispositivo y la tarjeta del dispositivo mostrará un botón de apagado; la API es `POST /api/wol/devices/{key}/shutdown`. El cuerpo de la petición puede omitirse, o usar `{"action": "reboot"}` o `{"action": "sleep"}` para reiniciar o suspender (solo con el método de agente). Solo se ejecuta una acción a la vez por dispositivo, con un máximo de 30 segundos; tras un apagado o suspensión correctos, el estado del interruptor de Bemfa se escribe como apagado.

| Método | Cuándo usarlo | Acciones admitidas |
| --- | --- | --- |
| Agente | Windows, Linux, macOS y OpenWrt; el dispositivo no necesita abrir puertos ni activar SSH | Apagar, reiniciar, suspender |
| Comando SSH | Hosts con el servicio SSH activado y ya guardados en la terminal web | Apagar |
| Petición HTTP | Servicios con interfaz HTTP, como Home Assistant, enchufes inteligentes o una herramienta de apagado que ya exista en el dispositivo | Apagar |

#### Agente {#agent}

En el dispositivo controlado se ejecuta un script de agente que se conecta por su cuenta a Gately, consulta las instrucciones con long polling y, al recibir una, apaga, reinicia o suspende el equipo localmente. El agente solo acepta estas tres acciones fijas, así que Gately no puede hacerle ejecutar ningún otro comando; el dispositivo no necesita abrir ningún puerto y Gately no guarda sus credenciales de acceso.

1. Establece el método de apagado del dispositivo en *Agente* y guarda; Gately genera un token para el dispositivo y abre las instrucciones de instalación (después puedes volver a abrirlas desde *Agente* en la tarjeta del dispositivo);
2. Comprueba que *Dirección de Gately* es una dirección de administración a la que el dispositivo puede llegar (por defecto la dirección actual del navegador; al acceder a través de la pasarela unificada de fnOS, cámbiala por la dirección directa) y activa *No verificar el certificado* si Gately usa un certificado autofirmado;
3. Selecciona el sistema del dispositivo, copia el comando de instalación y ejecútalo en el dispositivo:

| Sistema | Dónde ejecutarlo | Se instala como | Registro |
| --- | --- | --- | --- |
| Windows | PowerShell ejecutado como administrador | Tarea programada de inicio «Gately Agent» de la cuenta SYSTEM | `C:\ProgramData\GatelyAgent\agent.log` |
| Linux | Terminal (requiere sudo, y curl o wget) | Servicio de systemd o OpenRC `gately-agent` | `journalctl -u gately-agent` o `/var/log/gately-agent.log` |
| macOS | Terminal (requiere la contraseña de administrador) | Daemon de launchd `cn.gately.agent` | `/var/log/gately-agent.log` |
| OpenWrt | SSH (root), con curl o el wget del sistema | Servicio de procd `gately-agent`; la configuración se conserva al actualizar el sistema | `logread -e gately-agent` |

El comando de instalación descarga el script desde Gately (también puede descargarse directamente desde las instrucciones de instalación) y primero comprueba su SHA-256 (`sha256sum` en Linux y OpenWrt, `shasum -a 256` en macOS, `Get-FileHash` en Windows); si no coincide con la suma que indica Gately, muestra `gately-agent: checksum mismatch` y se detiene, y si coincide instala ese mismo script ya verificado. El token se envía en el cuerpo de la petición y en una variable de entorno, nunca en la URL ni en los argumentos de línea de comandos de ningún proceso: curl y wget lo leen de un archivo temporal creado con `mktemp`, y sudo pasa las variables de entorno con `--preserve-env`. Así, aunque el script se descargue por HTTP sin cifrar o con *No verificar el certificado*, un script alterado nunca se ejecuta; el token, en cambio, viaja en claro, por lo que se recomienda una dirección HTTPS. Cuando el agente se conecta, la tarjeta del dispositivo muestra que está en línea, junto con el nombre de host, el sistema y la dirección de origen que informa el agente; los dispositivos con el método de agente no necesitan dirección de comprobación de conexión.

- El token equivale al interruptor de encendido del dispositivo. El archivo de configuración solo lo puede leer root (en Windows, SYSTEM y los administradores). Un mismo token solo sirve para un dispositivo: si otra máquina se conecta con el mismo token, se rechaza y aparece un aviso en el registro;
- Una instrucción solo es válida durante los 10 segundos posteriores a su emisión: el agente confirma primero y la ejecuta cuando Gately responde. Si el agente está desconectado se devuelve un error de inmediato y la instrucción no queda en cola hasta la próxima conexión;
- Tras *Regenerar* el token o cambiar el método de apagado a otro, el agente antiguo se desconecta de inmediato y hay que reinstalarlo con el comando nuevo;
- El agente consulta cada 25 segundos y, tras una desconexión, reintenta con intervalos desde 5 segundos hasta 60 segundos;
- Ubicación de instalación: `/usr/local/bin/gately-agent` en Linux, `/Library/Gately/gately-agent` en macOS (Homebrew suele dejar `/usr/local/bin` en manos de un usuario normal) y `/usr/bin/gately-agent` en OpenWrt; el directorio de instalación debe pertenecer a root y no admitir escritura de otros usuarios, o la instalación se rechaza. En Windows es `C:\ProgramData\GatelyAgent`, cuyos permisos se sustituyen por completo para que solo SYSTEM y los administradores puedan acceder; si el directorio ya existe pero es un enlace (unión o enlace simbólico) o su propietario no es SYSTEM ni los administradores, la instalación se rechaza y pide comprobarlo y borrar el directorio;
- Desinstalación: copia el comando de desinstalación de las instrucciones de instalación. En Windows es `powershell -ExecutionPolicy Bypass -File "$env:ProgramData\GatelyAgent\gately-agent.ps1" uninstall`, en Linux `sudo sh /usr/local/bin/gately-agent uninstall`, en macOS `sudo sh /Library/Gately/gately-agent uninstall`, y en OpenWrt `sh /usr/bin/gately-agent uninstall`;
- Suspensión: Windows suspende en memoria (una máquina con la suspensión desactivada falla y el registro lo indica), Linux usa `systemctl suspend` y macOS usa `pmset sleepnow`; para despertar con Wake-on-LAN un dispositivo suspendido, permite Wake-on-LAN en el adaptador de red o en el sistema.

Las interfaces del agente están bajo `/api/wol/public/agent/`. No requieren inicio de sesión y solo aceptan el token del dispositivo; si se ha definido una ruta de acceso segura, las peticiones con un token válido también pueden acceder, y «Acceso solo desde la red local» y la lista de bloqueos siguen aplicándose. La interfaz de administración `GET /api/wol/agent-scripts` devuelve el SHA-256 de cada script del agente, indexado por nombre de archivo.

#### Comando SSH

Elige una conexión SSH de la terminal web y escribe un comando de apagado:

- La conexión debe haberse abierto una vez en la terminal web para registrar la clave del host; Gately nunca confía en hosts desconocidos sin supervisión;
- Cada apagado abre una conexión SSH nueva y la cierra al terminar, así que nunca se reutiliza una conexión caducada de antes de reiniciar el dispositivo;
- Apagar suele cortar la conexión SSH antes de devolver el código de salida; en ese caso se considera que el apagado empezó;
- El formulario ofrece comandos habituales para Linux (`shutdown -h now`), Windows (`shutdown /s /t 0`) y macOS (`sudo -n shutdown -h now`). Windows necesita el servidor OpenSSH activado; en Linux, los usuarios no root pueden usar `sudo -n shutdown -h now` con sudo sin contraseña para ese comando.

#### Petición HTTP

Escribe la URL de la petición (`http://` o `https://`), el método, las cabeceras y el cuerpo; un código de estado 2xx en la respuesta se considera correcto y el contenido de la respuesta se muestra en el resultado. Con el método en *Automático*, una petición con cuerpo usa `POST` y, si no, `GET`; un cuerpo que empieza por `{` o `[` sin `Content-Type` especificado se envía como JSON. Pon las credenciales (como `Authorization: Bearer …`) en las cabeceras; las cuentas de solo lectura ven los valores enmascarados, y la dirección que aparece en los registros no incluye parámetros de consulta. Si el destino usa un certificado autofirmado, activa *No verificar el certificado*.

Los tokens de API necesitan `webterminal:write` además de `wol:write` para crear, editar o copiar dispositivos o iniciar un apagado (el método SSH puede definir o ejecutar comandos por una conexión SSH); listar las conexiones SSH disponibles requiere `wol:read` y `webterminal:read`; ver el token del agente (`GET /api/wol/devices/{key}/secrets`) y regenerarlo (`POST /api/wol/devices/{key}/agent-token`) requiere `wol:write`.

### Control por voz con Bemfa {#bemfa}

Con [Bemfa](https://cloud.bemfa.com) conectado, asistentes de voz como Xiao AI, Xiaodu o Google Assistant pueden encender y apagar dispositivos:

1. En la consola de Bemfa, crea un tema en la nube de dispositivos MQTT cuyo nombre termine en `001` (enchufe) o `006` (interruptor), por ejemplo `pc001`;
2. Escribe el mismo tema en el dispositivo y, en *Wake-on-LAN → Bemfa*, la clave privada de usuario de la consola, y actívalo;
3. Vincula tu cuenta de Bemfa en Mi Home (Xiao AI), Xiaodu o Google Home y sincroniza los dispositivos.

Después, «encender» despierta el dispositivo y «apagar» lo apaga (con el apagado remoto configurado); tras una acción correcta el estado se escribe de vuelta en Bemfa. Gately se conecta a `bemfa.com:9503` con MQTT 3.1.1 sobre TLS y verifica el certificado; la clave privada es el ID de cliente, solo se usa en esta conexión cifrada y aparece enmascarada en la API. Tras una desconexión reintenta desde 5 segundos hasta cada 5 minutos; el estado anterior que el servidor reenvía al suscribirse (mensajes retenidos y todo lo recibido en los 3 segundos siguientes a la suscripción) no se ejecuta, y la misma orden repetida en 10 segundos se ejecuta una vez; despertar o apagar con éxito desde la interfaz o la API también escribe el estado de vuelta. Solo puede haber un cliente en línea por clave privada: si otro programa u otro Gately se conecta con la misma clave, ambos se desconectan mutuamente.

## Tareas programadas

Ejecuta comandos o envía peticiones HTTP según una programación cron.

- `spec` admite expresiones estándar de 5 campos, un campo de segundos opcional (6 campos, como `*/30 * * * * *`) y descriptores como `@every 10m` y `@daily`;
- Cuando `type` es `command`, `command` se ejecuta mediante `sh -c` (un `.bat` temporal en Windows), y el entorno recibe `taskName` más una variable en mayúsculas con el mismo nombre y el prefijo `GATELY_`;
- Cuando `type` es `http`, se envía una petición según la configuración `http`, con los campos `url`, `method` (GET, POST, PUT, PATCH, DELETE), `headers` (cada uno como `Clave: Valor`), `body`, `successContent` (el cuerpo de la respuesta debe contener cualquiera de sus entradas para contar como éxito; cuando está vacío, solo se comprueba un estado 2xx), `timeout`, `insecureSkipVerify` y `proxy` (vacío para no indicar proxy, `update` para usar el proxy global de actualizaciones, o una dirección de proxy `http://`, `https://` o `socks5://`);
- Las tareas se pueden activar o desactivar, la página muestra la hora de la próxima ejecución y una tarea se puede ejecutar de inmediato a mano;
- Si la ejecución anterior de la misma tarea no ha terminado, se omite el nuevo disparo;
- Cada tarea conserva sus últimos 20 registros de ejecución, con la hora de inicio, la duración, éxito o fallo, si se activó manualmente y la salida (un resumen de hasta 4000 caracteres);
- Una tarea puede reintentar al fallar: `retries` (0 a 5) y `retryInterval` (segundos, 1 a 3600; 10 si se activan los reintentos sin indicar intervalo). La tarea sigue en ejecución mientras reintenta, por lo que los disparos que lleguen entretanto también se omiten; cada ejecución ocupa una sola entrada del historial con el número de intentos;
- Si una ejecución programada sigue fallando tras agotar los reintentos, se publica el evento `cron.failed`. Añada en el centro de notificaciones una regla que lo suscriba (o `cron.*`) para recibirlo por el canal elegido; los fallos de ejecuciones manuales no notifican. El interruptor «Aviso de fallo» del editor de tareas está activado por defecto; al desactivarlo solo se silencia esa tarea (campo `muteFail`) y las demás no cambian.
- «Salida de registros» en el editor de tareas (campo `logOutput`) decide si las ejecuciones de la tarea escriben registros de ejecución: `all` (todo, valor predeterminado); `failure` (solo fallos: cada intento fallido, el fallo final y el resultado cuando un reintento tiene éxito; las ejecuciones correctas a la primera no escriben nada); `none` (ninguna). Solo afecta a los registros de ejecución: el historial, los avisos de fallo y el estado de la última ejecución no cambian, y una tarea que no se puede programar siempre se registra. El nivel de registro global sigue vigente. Las ejecuciones que no escribieron registros no muestran el botón «Registros de esta ejecución» en el historial, y una línea en la parte superior lo explica (campo `logged` con valor `false`). «Solo fallos» es adecuado para tareas que se ejecutan cada minuto;
- **Ejecutar prueba** / **Enviar prueba** en el diálogo de edición ejecuta la tarea una vez con lo que está rellenado ahora (sin necesidad de guardar): los comandos muestran el código de salida y la salida, las solicitudes HTTP muestran los valores de las variables, la solicitud real y la respuesta; las pruebas no se registran en el historial, no se reintentan ni envían avisos de fallo. El endpoint es `POST /api/cron/test` (solo con sesión iniciada; los tokens de API reciben 403);
- El formulario de creación valida e interpreta la expresión.

## Resumen y registros de ejecución

- En la parte superior de la página «Resumen», «Requiere atención» reúne las advertencias y errores de todos los módulos (primero los errores; al pulsar se abre el módulo correspondiente; se muestran 5 por defecto y se puede ampliar) y, cuando no hay problemas, muestra una sola línea «Todo en orden»; «Ignorar» oculta un elemento que no piensa atender, que vuelve a aparecer si cambia o si se repite tras recuperarse, y «Mostrar de nuevo» restaura todos los ignorados (se guarda en el navegador actual); junto a ella, la tarjeta «Eventos recientes» muestra las 5 últimas advertencias y errores de las últimas 24 horas, tomados de la [cronología de incidencias](/es/docs/guide/timeline) y actualizados cada minuto con el estado;
- La página «Resumen» muestra la información del host: modelo de CPU, uso y carga, memoria, disco, direcciones de las interfaces de red y velocidades en vivo, IPv4 e IPv6 públicas (pulsa para copiar; se toman de las direcciones obtenidas por las tareas DDNS y, sin tarea DDNS, pulsa «Obtener IP pública» para consultarlas una vez bajo demanda; las direcciones halladas por el autodiagnóstico de red también aparecen aquí), el estado del servicio de cada módulo y, para el proceso de Gately, su versión, commit, hora de compilación, hora de inicio, PID, CPU, memoria residente, heap de Go y número de goroutines;
- Cuando Gately gestiona programas externos (frp, Tailscale, NetBird, túnel de Cloudflare, File Browser), la página «Resumen» incluye además la tarjeta «Procesos gestionados», que lista cada proceso con su módulo e instancia, nombre del programa, PID, tiempo activo, número de reinicios, CPU y memoria residente, con los totales en la cabecera; pulsa una fila para abrir su módulo. Solo se cuenta el propio proceso, no los hijos que inicia, y no se muestran rutas ni argumentos de arranque;
- La pestaña «Registros de ejecución» de la página «Registros» reúne los registros de ejecución del sistema y de los módulos, incluidos los de módulos como Docker, FTP y Tareas programadas, y permite verlos combinados entre módulos; véase [Registros de ejecución](/es/docs/guide/configuration#log-filter).

## Temas

La interfaz ofrece 15 paletas en dos grupos, originales de Gately (Esmeralda, Océano, Fresco, Sakura, Atardecer, Medianoche, Punk) y clásicas (GitHub, Nord, Dracula, Catppuccin, Tokyo Night, Gruvbox, Rosé Pine, Solarized), y cada paleta tiene variante clara y oscura. El modo puede ser claro, oscuro o seguir el sistema, que usa la variante clara u oscura de la paleta actual. Cualquier paleta admite uno de 10 colores de acento predefinidos o uno elegido con el selector del sistema, y el logotipo y el degradado de la página de inicio de sesión lo siguen; volver a elegir una paleta quita el acento personalizado. Las esquinas pueden ser rectas, las de la paleta o redondeadas. Las preferencias del tema (paleta, claro/oscuro, color de acento y esquinas) se guardan en el servidor, por lo que la misma dirección de administración se ve igual en el ordenador y en el móvil. Si el servidor aún no tiene nada guardado, se usa la elección del dispositivo actual como valor inicial; las cuentas de solo lectura usan el tema guardado.

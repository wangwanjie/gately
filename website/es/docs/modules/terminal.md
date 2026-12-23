# Terminal web

Conéctate desde el navegador a servidores SSH y Telnet o al shell local. Las sesiones se conservan en el servidor y se pueden volver a conectar tras una desconexión. El punto de entrada es «Equipos → Terminal web» en la barra lateral.

## Tipos de conexión

| Tipo | Descripción |
| --- | --- |
| SSH | Admite autenticación por contraseña y por clave privada (pega una clave privada o indica una ruta `keyFile` en el servidor; se admiten frases de contraseña de las claves). Puedes definir el `workDir` al que entrar tras iniciar sesión, `keepAlive`, el tiempo de espera de la conexión (de 1 a 120 segundos, por defecto 15) y un proxy |
| Telnet | Puerto por defecto 23. Cuando se detectan indicaciones como `login:`, `username:` y `password:`, el campo correspondiente se rellena automáticamente una vez cada uno. Se puede definir un proxy |
| Shell local | Abre un shell directamente en el dispositivo donde se ejecuta Gately. Puedes indicar la ruta del shell, el directorio de trabajo y variables de entorno adicionales |

Cada conexión puede tener una nota. La lista de conexiones admite ordenar arrastrando y «Probar conexión»: para SSH devuelve la versión del servidor y la latencia, para Telnet solo verifica la accesibilidad TCP (también a través del proxy), y las conexiones de shell local no se pueden probar. Al editar una conexión, la contraseña, la clave privada, la frase de contraseña de la clave y la contraseña del proxy se muestran enmascaradas, y se conservan los valores originales si no se modifican; el directorio de trabajo, el tiempo de espera, el keepAlive, el proxy y los directorios de acceso rápido están agrupados en «Configuración avanzada», que se despliega solo cuando alguno tiene un valor distinto del predeterminado.

La lista de conexiones tiene siempre arriba un cuadro de búsqueda que busca palabra por palabra en el nombre, el grupo, la nota y la dirección; al escribir se despliegan los grupos con coincidencias y al borrar se restaura el estado plegado anterior; las flechas mueven el resaltado, Intro abre y Esc borra. La primera línea de cada fila muestra el nombre y el número de pestañas abiertas en esta página, la segunda el protocolo, el usuario y la dirección, y la tercera la nota; cuando varios nombres comparten el mismo prefijo se conserva el final que los distingue (por ejemplo `prod-guangzhou…-02`), y al pasar el cursor se ven el nombre completo y la dirección. La columna de conexiones se puede ocultar en la cabecera del espacio de trabajo.

En «Ajustes» puedes gestionar los «preajustes de credenciales SSH» (contraseña o clave privada, con nombre de usuario predeterminado opcional). Al añadir o editar una conexión SSH, elige un preajuste para reutilizarlo: varias conexiones pueden compartir la misma credencial y los cambios del preajuste se aplican en la siguiente conexión. Un preajuste que aún usa alguna conexión no se puede eliminar.

### Proxy

Las conexiones SSH y Telnet pueden usar cada una su propio proxy de salida de tipo `socks5` o `http`, con usuario y contraseña de proxy opcionales.

### Confianza en el primer uso para las claves del host

Cuando se establece por primera vez una conexión SSH, se registra y se confía en la huella del host del servidor, y se verifica en cada conexión posterior. Tras reinstalar un servidor o cambiar sus claves, ejecuta «Restablecer huella del host» en la conexión para volver a confiar en él.

- Junto con la huella se registra el tipo de clave (`hostKeyType`). El editor de la conexión, el aviso de primera confianza y el error de discrepancia lo muestran como `ECDSA SHA256:...`, con la misma notación que `ssh-keygen -l`, para compararlo con la salida de `ssh-keyscan`;
- Con un tipo registrado, la conexión negocia solo ese tipo de clave del host. Si falta el tipo, es desconocido o el servidor ya no lo ofrece, se prueban los demás tipos con un handshake cada uno, solo se acepta una clave cuya huella coincida con la registrada y después se completa el tipo;
- Los servidores suelen tener varias claves de host (ECDSA, RSA, Ed25519, etc.), así que también se puede introducir directamente una huella de otro tipo obtenida con `ssh-keyscan` u otra herramienta;
- La comprobación de la clave del host ocurre antes de la autenticación: si ninguna clave del servidor coincide con la registrada, la conexión informa de que la clave del host cambió, muestra el tipo y la huella registrados y actuales, y no envía contraseña ni firma;
- «Probar conexión» muestra la huella y el tipo del servidor en una primera conexión y no registra nada; al editar una conexión se conserva el tipo registrado, mientras que cambiar el host o el puerto, reescribir la huella a mano o «Restablecer huella del host» lo borran.

## Sesiones

- Las sesiones se conservan en el servidor. Tras actualizar el navegador o desconectarte, puedes volver a conectarte desde la lista de sesiones; al conectar se reproduce primero el búfer de salida y después se transmite la salida en vivo;
- Varios clientes pueden conectarse a la misma sesión a la vez, con entrada compartida y salida difundida;
- Las sesiones pueden tener una nota. La lista de sesiones muestra la hora de creación, la hora de la última actividad, el tamaño de la ventana y los bytes enviados y recibidos;
- Tras actualizar la página, las sesiones que siguen activas se restauran como pestañas, junto con la disposición dividida;
- Cuando no hay ninguna pestaña abierta, el espacio de trabajo lista hasta 3 sesiones conservadas en el servidor (destino, nota, hora de la última actividad y otros clientes conectados); «Continuar» se conecta a la sesión original sin crear una nueva y «Nueva sesión» abre otra; el menú de la fila de conexión también tiene «Volver a la sesión abierta», mientras que el botón de conexión y el doble clic siguen creando una sesión nueva;
- Antes de cerrar una pestaña se comprueban los demás clientes conectados a la sesión y `sessionKeepAlive`: con un tiempo de conservación definido se cierra directamente y el aviso ofrece «Recuperar» (válido durante ese tiempo y sujeto al tiempo de inactividad, a los reinicios y a la salida remota); si el tiempo de conservación es 0 y esta página es el último cliente, o no se puede leer el ajuste, se pide confirmación; si hay otros clientes conectados o la sesión ya terminó, se cierra directamente. Si se cierran varias pestañas seguidas solo se conserva el aviso más reciente. «Terminar sesión» desconecta a todos los clientes conectados y, si falla, conserva la pestaña y muestra el motivo. Un panel que se está reconectando ofrece «Reintentar ahora», y el menú de la pestaña de una sesión terminada muestra «Nueva sesión»;
- Los atajos indican «Rellenar», «Enviar + Intro» o «N líneas, una a una»; los atajos de varias líneas y el pegado de varias líneas indican antes de enviar la pestaña de destino y el número de líneas. La pestaña y la conexión de destino se anotan antes de leer el portapapeles o de confirmar y se comprueban de nuevo después; si entretanto se cambió de pestaña, se reconectó o se desconectó, no se envía nada ni se reenvía más tarde;
- Los registros de sesión solo guardan metadatos: inicio de la sesión, conexiones de clientes y fin de la sesión, con el destino de conexión (host y puerto en SSH y Telnet, `local` en el shell local), el usuario autenticado que actuó y la dirección de origen (la dirección real del cliente detrás de proxies de confianza); al terminar se añaden además la duración y el motivo. Las entradas de una misma sesión usan el ID de la sesión como ID de correlación. Los comandos, la entrada, las contraseñas, el portapapeles y el contenido de la pantalla nunca se registran. «Más → Registros» en la lista de conexiones abre los registros de sesión de esa conexión;
- El terminal incluye búsqueda (escribe una palabra clave, pulsa Intro para la siguiente coincidencia y Mayús+Intro para la anterior), copiar, pegar, borrar pantalla, ajuste del tamaño de fuente, pantalla completa y varios esquemas de color de terminal (por defecto sigue el tema de la interfaz, o se fija uno).

### Ajustes

Se ajustan en «Ajustes», arriba a la derecha de la página:

| Campo | Por defecto | Descripción |
| --- | --- | --- |
| `allowLocalShell` | Desactivado | Si se permite abrir el shell local |
| `maxSessions` | 20 | Máximo de sesiones simultáneas, hasta 1000. Crear una sesión por encima del límite devuelve HTTP 429 |
| `idleTimeout` | 0 | Una sesión termina automáticamente tras estos minutos sin entrada ni salida; 0 significa sin límite |
| `bufferSize` | 256 | Búfer de reproducción que se conserva por sesión (KB), hasta 16384 |
| `heartbeatInterval` | 30 | Intervalo de latido de WebSocket (segundos), hasta 600 |
| `sessionKeepAlive` | 0 | Minutos que se conserva una sesión tras desconectarse el navegador; 0 la termina inmediatamente al desconectar, hasta 10080 |

::: tip
Para poder volver a conectarte tras una desconexión, define `sessionKeepAlive` con un valor mayor que 0. Con 0, la sesión termina en cuanto se desconecta el navegador.
:::

## Gestor de archivos SFTP

El icono de carpeta de la barra de herramientas del terminal abre el panel del gestor de archivos. Las conexiones SSH operan sobre los archivos remotos mediante SFTP, y las conexiones de shell local operan directamente sobre el sistema de archivos del dispositivo donde se ejecuta Gately. Las conexiones Telnet no tienen gestor de archivos. El gestor de archivos local requiere que «Permitir shell local» esté activado.

| Capacidad | Descripción |
| --- | --- |
| Explorar | Navegación con ruta de migas y directorio superior, directorios primero y ordenados por nombre, con orden conmutable; muestra permisos, tamaño, fecha de modificación y propietario |
| Crear | Nueva carpeta, nuevo archivo vacío |
| Subir | Subida de varios archivos; en escritorio se pueden subir carpetas completas (se conserva la estructura de subdirectorios). Los archivos con el mismo nombre se sobrescriben y el panel muestra el progreso de la subida |
| Descargar | Descarga en streaming con reanudación (`Range`) |
| Edición en línea | Vista previa y guardado de archivos de texto; los archivos de más de 1 MB o binarios no se pueden previsualizar; si falla el guardado se conservan el texto, el cursor y la posición de desplazamiento, y al cambiar de ruta, cerrar el panel o abrir otro archivo se pregunta antes si se descartan los cambios |
| Renombrar, copiar, pegar | Al copiar en el mismo directorio, el archivo se renombra automáticamente a `nombre copia.ext`, `nombre copia 2.ext` |
| Eliminar | Eliminación por lotes con selección múltiple; los directorios se eliminan de forma recursiva; el directorio raíz está protegido |
| Comprimir y extraer | Comprime a `zip` o `tar.gz`; extrae `zip`, `tar`, `tar.gz` y `tgz`; el contenido del archivo (hasta 10000 entradas) se puede previsualizar antes de extraer. La compresión y la extracción las hace el propio Gately, por lo que no hace falta instalar comandos en el host remoto |
| Cambiar permisos | Permisos octales (de 0 a 7777), con una opción recursiva para directorios |
| Acceso rápido | Guarda los directorios más usados de cada conexión y salta a ellos con un clic |
| Copiar ruta, insertar en el terminal | «Copiar ruta completa» en el menú del archivo; cuando el terminal activo está conectado al mismo host también aparece «Insertar en el terminal», que escribe en el terminal sin pulsar Intro la ruta entrecomillada según las reglas del shell, tras mostrarla en una vista previa; las rutas con caracteres de control como saltos de línea solo se pueden copiar |

Al extraer, se rechaza por completo un archivo que contenga cualquier entrada con `..` para evitar el recorrido de directorios, se omiten las entradas de enlaces simbólicos y enlaces duros, y solo se conservan los bits rwx de los permisos de archivo. En móvil, el panel ofrece un modo de selección múltiple y una hoja de acciones.

Cada lote de subida fija al crearse la conexión, el directorio de destino y la lista de archivos, sube los archivos uno a uno y muestra «Subiendo a 〈host〉 · 〈directorio〉 · 3/8» y el error de cada archivo; se puede reintentar un archivo o solo los fallidos, detener los archivos en cola o cancelar el archivo actual (un archivo a medio subir puede quedar en el host, y tras cancelar se vuelve a leer el directorio para comprobarlo). Cerrar el panel o abrir los archivos de otro host no afecta a las subidas en curso; con el panel cerrado se muestra una marca con el destino y el progreso, y al pulsarla se vuelve al host correspondiente; salir de la página durante una subida pide confirmación antes. El panel del gestor de archivos solo se carga la primera vez que se abre.

## Atajos

El desplegable «Atajos» lista los atajos globales, y al pulsar uno se envía al terminal actual. Cada atajo tiene un `name`, un `command` y `sendEnter` (si se pulsa Intro automáticamente tras enviarlo). Añade, edita y elimina atajos con «Gestionar atajos», en la parte inferior del desplegable.

## Vista dividida

El menú «Dividir» de la barra de herramientas ofrece disposiciones en paralelo, apiladas y en cuadrícula, con hasta 4 paneles a la vez. Con la vista dividida activada, cualquier conexión que abras se une automáticamente a la división, y también puedes pulsar otra pestaña para añadirla. La barra de título de un panel permite quitar una sesión de la división. La disposición dividida se guarda en el servidor y se restaura tras actualizar la página. En pantallas estrechas, la vista dividida se desactiva automáticamente y la disposición guardada no se elimina.

## Compatibilidad con móviles

- En pantallas estrechas, la lista de conexiones y el terminal son vistas separadas, y el botón de volver, arriba a la izquierda de la vista del terminal, regresa a la lista; la cabecera de la vista del terminal tiene el botón de volver, el nombre y el número de la sesión actual, archivos y «Más»; al pulsar el nombre de la sesión se abre una lista de sesiones con búsqueda, y cambiar y cerrar son botones distintos; buscar en la salida del terminal es el primer elemento de «Más». La cabecera de la página solo conserva «Añadir conexión», y las sesiones, los atajos y los ajustes están en «Más»;
- El área del terminal sigue el viewport visual y se reduce cuando aparece el teclado en pantalla;
- La barra de teclas virtuales es una sola fila que se desliza lateralmente. Ofrece `Esc`, `Tab`, `Ctrl`, `Alt` (persistentes), teclas de flecha (mantén pulsado para repetir), símbolos habituales y un acceso a los atajos, con un botón de teclado fijo a la derecha que muestra u oculta el teclado. Por defecto la barra aparece y desaparece con el teclado en pantalla; con el teclado cerrado, un botón flotante en la esquina inferior derecha lo vuelve a mostrar. Para usar flechas, paginación y otras teclas sin el teclado, activa **Mostrar siempre la barra de teclas** en el menú **Más**.
- Copiar y pegar: mantén pulsado un dedo sobre la terminal para entrar en el modo de selección. Se selecciona la palabra bajo el dedo; ajusta la selección con los controladores del sistema, desplázate por el historial y pulsa **Copiar** arriba, o usa **Seleccionar todo** y **Pegar**. Las líneas largas partidas por el ajuste automático se copian como una sola línea. **Seleccionar y copiar** en el menú **Más** entra en el modo de selección con la pantalla actual seleccionada. A la derecha de la barra de teclas hay una tecla de pegar fija: con HTTPS lee directamente el portapapeles del sistema; con HTTP, o si el navegador lo rechaza, abre un panel donde puedes pegar a mano o enviar con un toque un elemento de **Copiado recientemente** (se guarda solo en la pestaña actual del navegador, hasta 10 elementos; también se abre con **Historial del portapapeles** en el menú **Más**). Al pegar varias líneas cuando el programa remoto no ha activado el pegado entre corchetes, se pide confirmación para que cada línea no se ejecute como un comando por accidente. Con el teclado en pantalla abierto, el panel de pegado queda pegado encima del teclado y, si el contenido es largo, se desplaza dentro del panel. En Android, con Gboard y otros teclados, al escribir rápido cada carácter se envía una sola vez; la entrada por composición, como el pinyin, no se ve afectada.

## Seguridad

Un terminal equivale a ejecutar comandos arbitrarios en el host de destino, por lo que Gately aplica estas restricciones por defecto:

- **El shell local está desactivado por defecto** y debe activarse explícitamente en los ajustes;
- **Shell local dentro del contenedor**: en un despliegue con Docker, el shell local se ejecuta dentro del contenedor de Gately, así que detener o recrear ese contenedor desde ahí se interrumpe a mitad y lo deja a medio hacer; para actualizar Gately usa la acción de actualizar en la lista de contenedores de [Gestión de Docker](/es/docs/modules/docker#contenedores);
- **Confirmación del acuerdo**: la primera vez que activas el shell local, creas una sesión, te conectas a una sesión o usas el gestor de archivos, aparece un acuerdo de usuario que debes marcar para continuar;
- **Autenticación de dos factores (2FA)**: tras vincular un autenticador TOTP escaneando el código QR en los ajustes de seguridad, las acciones anteriores requieren un código de 6 dígitos. Tras la verificación, el token de inicio de sesión actual no necesita volver a verificarse durante 30 minutos; tras 5 códigos erróneos consecutivos, ese token de inicio de sesión se bloquea durante 1 minuto;
- Las contraseñas de conexión, las claves privadas y las contraseñas de proxy se enmascaran en las respuestas de la API.

::: warning
Antes de activar el shell local, activa la autenticación de dos factores en la interfaz de administración y úsalo junto con «Acceso solo desde la red local» o una VPN.
:::

## API

Consulta la [API del terminal web](/es/docs/reference/webterminal-api) para ver la referencia completa de la API.

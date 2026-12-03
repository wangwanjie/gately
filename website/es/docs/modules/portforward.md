# Reenvío de puertos

Reenvía un puerto en el que escucha Gately a otro dispositivo o servicio.

## Capacidades

- TCP y UDP;
- IPv4 e IPv6, con reenvío entre v4 y v6;
- Rangos de puertos y varios puertos;
- Varios destinos con conmutación por error;
- Límites de conexiones;
- Estadísticas de tráfico y registros de ejecución;
- Envío del protocolo PROXY (v1 / v2) al destino, para entregar la dirección real del cliente al siguiente salto;
- Control de acceso por IP de origen (lista de permitidos / de bloqueo), que puede usar las listas de IP suscritas de Servicios web;
- Para que varios servicios compartan un puerto como el 443 por dominio o protocolo, usa [Enrutamiento por protocolo](/es/docs/modules/protoroute).

## Protocolo PROXY

El reenvío de puertos solo retransmite TCP, así que por defecto el servicio de destino solo ve la dirección de Gately. Si en una regla defines «Protocolo PROXY» como v1 o v2, Gately envía primero una cabecera PROXY tras conectar con el destino, y este obtiene la dirección real del cliente para sus registros, límites de peticiones y control de acceso.

El destino debe tener activada la opción de recepción correspondiente; de lo contrario, rechazará la conexión. Por ejemplo:

- haproxy: `bind 192.168.1.8:4434 accept-proxy`;
- nginx: `listen 4435 ssl proxy_protocol;`;
- Servicio web de Gately: activa «Aceptar protocolo PROXY» en el listener y añade el origen a los orígenes PROXY de confianza.

Esta opción solo afecta a TCP; el reenvío UDP no cambia.

## Conectar a los destinos mediante un proxy {#upstream-proxy}

Cuando un destino solo es accesible a través de un proxy, escriba la dirección del proxy en el campo «Conectar a los destinos mediante un proxy» de la regla: admite direcciones `http://`, `https://` y `socks5://` (`socks5h://`), con `usuario:contraseña@` opcional; déjelo vacío para conectar directamente; escriba `update` para usar el proxy de actualización de Ajustes. Los proxies HTTP y HTTPS usan un túnel CONNECT y el proxy resuelve los nombres de dominio. La contraseña de la dirección del proxy se enmascara en la interfaz y en la API, y enviar la máscara sin cambios conserva la contraseña guardada.

La opción solo se aplica a TCP; el reenvío UDP sigue conectando directamente con el destino. Si el proxy no está disponible o rechaza la conexión, se cierra la conexión del visitante y el motivo queda en el registro.

## Control de acceso por IP de origen

Cada regla puede usar una lista de permitidos o de bloqueo que decide por IP de origen si se reenvía el tráfico. La lista se compone de IP / subredes escritas a mano y de las listas de IP suscritas de Servicios web; coincidir con cualquiera cuenta como estar en la lista. El módulo Servicios web descarga las listas suscritas periódicamente, una actualización se aplica al instante y una lista cuenta como vacía hasta su primera descarga correcta. Cada regla también puede tener una **Lista de denegación prioritaria** (`ipDenyList` / `ipDenySets`) que funciona con independencia del modo de lista de permitidos o bloqueados: un origen que coincide se rechaza siempre, se comprueba antes de ambas listas, y una dirección que también esté en la lista de permitidos se rechaza igualmente. Admite IP o subredes manuales y listas suscritas, para configuraciones de denegar primero, como suscribirse a una lista de IP maliciosas y admitir solo tus propias subredes.

- La comprobación se hace antes de conectar con el destino: una conexión TCP que no la supera se cierra, y UDP se comprueba por paquete, así que los paquetes que no la superan se descartan y los paquetes que envían los clientes en sesiones existentes siguen al instante la lista modificada;
- Los bloqueos de Prevención de intrusiones tienen prioridad: una dirección bloqueada se rechaza aunque esté dentro de una subred permitida;
- Editar la lista no interrumpe la escucha y las conexiones TCP establecidas no se ven afectadas;
- La tarjeta de la regla muestra cuántas veces se rechazó un origen desde que arrancó Gately (conexiones en TCP, paquetes en UDP), y el nivel de depuración del registro anota cada rechazo;
- Si hay un proxy inverso u otro reenvío delante de la regla, el origen que ve Gately es su dirección;
- Se puede elegir además una regla de Port Knocking como «Requerir llamada»: la dirección de origen debe llamar antes con éxito con fwknop para poder establecer nuevas conexiones durante la duración del acceso; si también hay lista, deben cumplirse ambas, y no se necesitan permisos de cortafuegos. Véase [Port Knocking](/es/docs/modules/knock#gately-entries).

Al importar desde Lucky también se convierte el modo seguro de la regla: el modo de lista de permitidos toma las IP / subredes de la «lista blanca» del filtro IP de Lucky, y el modo de bloqueo toma la «lista negra» y la «lista negra global». Suba `lucky_ipfilter.lkcf` (o una copia completa) en la misma importación; las entradas de base de datos IP, registro automático o rango de direcciones no se pueden importar y el resultado lo indica. Si el modo seguro está desactivado no se define ninguna lista; si apunta a una regla de filtro IP propia, decide su acción: aceptar se importa como lista de permitidos y denegar como lista de bloqueo (también combinada con la lista negra global).

## Escenarios típicos

- Exponer los puertos de los servicios de un NAS a través de un único punto de entrada;
- Conectar el tráfico IPv6 con IPv4;
- Configurar un backend principal y otro de reserva para un mismo servicio.

Con la lista de reglas vacía puedes empezar desde un caso común: «SSH a un NAS», «Escritorio remoto de Windows» o «Página de administración web de un dispositivo»; cada uno abre un formulario de regla ya rellenado.

## Abrir puerto en el cortafuegos {#auto-firewall}

Con «Abrir puerto en el cortafuegos» activado, Gately permite en el cortafuegos de este host solo los puertos en los que la regla escucha: los puertos consecutivos se unen en una sola regla, TCP / UDP e IPv4 / IPv6 siguen los protocolos de la regla y, con una dirección de escucha indicada, solo se permiten las conexiones a esa dirección. Se retira al desactivar o eliminar la regla. Consulta [Servicios web · Abrir puerto en el cortafuegos](/es/docs/modules/web#auto-firewall) para saber cuándo usarlo, los cortafuegos compatibles y cómo permitir puertos a mano.

## Consejo de despliegue

El reenvío de puertos escucha directamente en puertos del host. En despliegues con Docker se recomienda `--network host`.

## Grupos y orden

Puede asignar a las reglas un «Grupo» (hasta 64 caracteres). La lista muestra los grupos como secciones plegables: los grupos aparecen en el orden en que surgen por primera vez, las reglas sin grupo van al final y el estado plegado se guarda en el navegador. El cuadro de búsqueda de la parte superior filtra por nombre, grupo, puerto de escucha o destino.

Pulse «Ordenar» para entrar en el modo de orden. Use las flechas para subir o bajar las reglas o mover grupos enteros. Marque varias y arrastre cualquiera de ellas para moverlas juntas; al soltarlas sobre un elemento o el encabezado de otro grupo pasan a ese grupo. La barra de herramientas mueve de una vez los elementos marcados a un grupo, o los saca de su grupo si deja el nombre vacío. El orden y los grupos solo afectan a la lista, y al cambiarlos el reenvío no se reinicia y las conexiones abiertas se mantienen.

Pase el ratón por el encabezado de un grupo y pulse el lápiz para renombrarlo: todos sus elementos pasan al nuevo nombre y conservan su posición y orden. Si elige un nombre ya usado, tras confirmar se fusionan los dos grupos.

## Límites de conexiones y conexiones vacías

Además del «Máx. de conexiones», cada puerto TCP limita las conexiones simultáneas de un solo origen (una dirección IPv4 o un /64 IPv6): por defecto la mitad del máximo de conexiones (128 con el valor por defecto de 256); puedes indicar «Máx. de conexiones por origen» en la regla o cambiar el valor por defecto en la configuración global. Las direcciones de loopback y privadas no se limitan. Las conexiones que superan el límite se cierran al instante y el registro lo anota como máximo una vez cada 10 segundos. Si un relé público o un proxy frontal hace que todos los visitantes aparezcan como el mismo origen, añada su dirección (IP o CIDR) a «Orígenes sin límite por origen» en la configuración global.

Se cierra la conexión TCP en la que ningún extremo envía datos dentro del «Tiempo para los primeros datos» (configuración global, 60 segundos por defecto), liberando las plazas ocupadas por conexiones vacías; los protocolos en que habla primero el servidor (SSH, FTP, MySQL) y en que habla primero el cliente (HTTP, TLS) envían datos de inmediato y no se ven afectados. Aumenta el valor (hasta 3600 segundos) para protocolos en que ambos extremos callan mucho tiempo tras conectar.

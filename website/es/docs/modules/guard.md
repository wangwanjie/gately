# Prevención de intrusiones

Prevención de intrusiones al estilo de fail2ban: Gately detecta ataques de fuerza bruta en los registros, coloca trampas en puertos sin usar, cuenta los escaneos de puertos, añade las IP maliciosas a una lista de bloqueos y la sincroniza con el cortafuegos del sistema (nftables / iptables + ipset), que descarta en el kernel todo su tráfico.

## Funciones

- **Reglas de registros**: leen archivos de registro, el diario de systemd, la salida de un comando (como `logread -f` en OpenWrt) o los registros de un contenedor Docker, buscan fallos con expresiones regulares y bloquean la IP que alcanza el número de fallos en la ventana de tiempo. Incluye plantillas para SSH, Dropbear, Nginx, Vaultwarden, Home Assistant, Proxmox VE y otros, y en el editor puedes pegar líneas de ejemplo para probar los filtros;
- **Eventos de Gately**: los inicios de sesión fallidos en el panel, los bloqueos del WAF, las llamadas rechazadas de [Port Knocking](/es/docs/modules/knock) y los inicios de sesión fallidos en WebDAV / FTP / SMB también pueden alimentar una regla, sin expresiones regulares;
- **Sondeo de rutas web**: cuenta directamente las solicitudes que atiende el servicio web por escucha, ruta y código de estado, sin leer registros; se bloquean los orígenes que piden rutas señuelo como `/.env` o `/.git`, o que escanean una y otra vez dominios desconocidos;
- **Fallos de handshake TLS**: cuenta los fallos de handshake en los listeners HTTPS del servicio web por tipo de fallo (corte a mitad, reinicio, tiempo agotado, no es TLS o error de protocolo, no negociable, dominio desconocido y más), listener y número de veces; detiene escaneos que cortan durante el handshake y nunca envían una petición HTTP;
- **Puertos señuelo**: pon señuelos en puertos que el equipo no usa (por defecto 23, 135, 1433, 3389, 5900, 6379, etc.); el origen se bloquea en cuanto su conexión completa el handshake TCP;
- **Detección de escaneo de puertos**: se bloquea el origen cuyas conexiones completadas a puertos cerrados superan el umbral en un minuto;
- **Solo cuentan los handshakes completos**: las reglas del kernel nunca bloquean por un SYN (su dirección de origen se puede falsificar); redirigen a Gately las conexiones a puertos señuelo y las conexiones posteriores de los orígenes que superaron el umbral, y Gately solo las cuenta al completarse el handshake, así que una dirección falsificada no puede hacer bloquear a nadie; los escaneos que solo envían SYN (como masscan) ven esos puertos abiertos pero no se bloquean; el motivo del bloqueo, el registro y la notificación indican los puertos alcanzados;
- **Una sola lista de bloqueos**: aquí se gestionan los bloqueos manuales (incluidas redes CIDR y bloqueos permanentes) y los bloqueos automáticos por fallos de autenticación del servicio web. Los bloqueos manuales no pueden incluir direcciones de loopback, porque todas las conexiones reenviadas a través de esta máquina aparecen con esa dirección. Los bloqueos se guardan y se restauran tras reinicios y actualizaciones. Un bloqueo manual es permanente salvo que elijas otra opción y dura hasta que lo desbloquees; con «Predeterminada» (la duración predeterminada de los ajustes, inicialmente 1 hora) o una duración personalizada se levanta automáticamente;
- **Límite de tamaño y exención al iniciar sesión**: la lista de bloqueos admite como máximo 32768 entradas; llena, un nuevo bloqueo automático expulsa primero una entrada caducada y después el bloqueo temporal automático más antiguo, nunca los bloqueos permanentes ni manuales; una dirección que inicia sesión correctamente en el panel de administración queda exenta durante 24 horas de los bloqueos por puertos señuelo y por escaneo de puertos (IPv6 por su /64); las reglas de registro, el sondeo de rutas web, los fallos de handshake TLS, los fallos de llamada, los fallos de inicio de sesión del servicio de archivos y los bloqueos manuales siguen aplicándose;
- **Bloqueos progresivos**: si una dirección vuelve a bloquearse en 30 días, la duración se duplica hasta un máximo;
- **Lista blanca**: por defecto se ignoran las direcciones de la LAN, de loopback, de 100.64.0.0/10 (Tailscale) y las redes IPv6 /64 de las interfaces de este equipo (los bloqueos son por /64, así que los dispositivos con IPv6 pública de la misma LAN no caen junto con el infractor), y puedes añadir IP, redes o dominios (hasta 64). Si tu IP pública cambia, indica un dominio DDNS: se resuelve cada minuto, se permite la dirección actual y se levanta cualquier bloqueo automático sobre ella; si la resolución falla, las direcciones anteriores se mantienen hasta 24 horas. Quien pueda cambiar ese registro DNS puede cambiar la lista blanca, y un dominio detrás de una CDN permite los nodos de la CDN: indica solo dominios que controles y que apunten directamente a tu conexión. Una sola dirección IPv6 de la lista blanca protege todo su /64.

## Dónde se aplican los bloqueos

| Entorno | Efecto de un bloqueo | Puertos trampa | Detección de escaneos |
| --- | --- | --- | --- |
| Linux (root o `CAP_NET_ADMIN`, nftables instalado) | Se descarta todo el tráfico en el kernel, incluidos SSH, otros programas y el tráfico reenviado a contenedores Docker y dispositivos de la LAN | El kernel lo redirige a Gately, que bloquea al completarse el handshake (requiere Linux 5.2 o posterior; en kernels anteriores escucha Gately directamente) | Disponible (requiere Linux 5.2 o posterior) |
| Docker (red host + `cap_add: NET_ADMIN`) | Igual que arriba; las reglas se escriben en el anfitrión | Igual | Disponible |
| Paquete de fnOS, OpenWrt 22.03 y posteriores | Igual que arriba (se ejecuta como root y nftables viene incluido) | Igual | Disponible |
| Synology DSM y otros Linux cuyo kernel no tiene nf_tables (Docker con red host + `NET_ADMIN`; una instalación directa necesita ipset e iptables legacy) | Igual que arriba, con la tabla mangle de iptables e ipset | Igual que arriba | Disponible (umbral máximo de 255 por minuto) |
| Resto de casos (Windows, macOS, FreeBSD, Linux sin nftables ni iptables (legacy) con ipset, o sin permisos) | Solo los servicios de Gately: reenvío de puertos, servicio web, STUN, WebDAV, FTP, SMB, el inicio de sesión de frps y el panel | Escucha Gately; solo detecta conexiones que completan el saludo TCP | No disponible |

La parte superior de la página muestra el estado de la sincronización con el cortafuegos y, si no está disponible, el motivo y cómo solucionarlo.

## Reglas del cortafuegos

Con «Sincronizar con el cortafuegos» activado, Gately crea su propia tabla `inet gately` en nftables y no toca las reglas del sistema (fw4, Docker, ufw, etc.):

- La cadena `prerouting` (prioridad -190, después del seguimiento de conexiones y antes del NAT de destino) descarta los paquetes que llegan de direcciones bloqueadas, tanto los dirigidos a este equipo como los reenviados a contenedores o dispositivos de la LAN. Las respuestas a las conexiones que abre este equipo (DNS, repositorios, etc.) siguen pasando aunque el otro extremo esté bloqueado. En IPv6 se bloquea por /64;
- la cadena `redir` (nat, prioridad -90, después de la traducción de destino de Docker, los reenvíos de puertos de OpenWrt, etc.) solo mira las conexiones TCP nuevas al equipo y omite las direcciones de la lista blanca: las conexiones a puertos señuelo y, durante 10 minutos, las de los orígenes sospechosos que en un minuto superaron el umbral de conexiones a puertos cerrados (la primera vez en el modo estricto IPv6) se redirigen a escuchas de Gately en puertos aleatorios y solo cuentan al completarse el handshake; los conjuntos de conteo y de orígenes sospechosos, como `meter4` / `sus4`, admiten como máximo 65536 elementos cada uno, igual que los de bloqueo `ban4` / `ban6`;
- La tabla completa se elimina al desactivar la sincronización o al detener Gately. Si otro programa la borra, Gately la vuelve a escribir en menos de 10 segundos.

Si el kernel no tiene nf_tables (por ejemplo Synology DSM), Gately usa iptables (legacy) e ipset, también sin tocar las reglas existentes: la primera regla de `PREROUTING` de la tabla mangle salta a la cadena propia `GATELY_PRE`, que hace lo mismo que la cadena `pre`; las direcciones bloqueadas sueltas van a los conjuntos ipset `gately_ban4` / `gately_ban6` (IPv6 por /64, como máximo 65536 cada uno) y los rangos y bloqueos permanentes se escriben como reglas de la cadena `GATELY_DENY`; el final de `PREROUTING` de la tabla nat salta a `GATELY_NAT`, que hace lo mismo que la cadena `redir`, con los orígenes sospechosos en `gately_sus4` / `gately_sus6`. Si programas como el cortafuegos de Synology insertan sus reglas delante, el salto vuelve al principio en 10 segundos; las cadenas borradas se reescriben solas. La detección de escaneos cuenta con el módulo recent y los umbrales superiores a 255 por minuto se tratan como 255. Las cadenas y conjuntos que versiones anteriores dejaban en `INPUT` de la tabla mangle se eliminan al escribir las reglas tras actualizar.

Si el kernel no admite la redirección (nftables necesita la nat de la familia inet de Linux 5.2, iptables el destino `REDIRECT` de la tabla nat), Gately no escribe reglas de redirección y lo indica en el registro y en la página: Gately escucha directamente en los puertos señuelo (hasta 64), la detección de escaneos no está disponible y los demás bloqueos siguen funcionando; cada vez que se reescriben las reglas se vuelve a intentar.

«Ver reglas» en la página muestra todas las reglas vigentes.

::: tip Docker
Usa `network_mode: host` y concede `NET_ADMIN` para que las reglas se escriban en el anfitrión:

```yaml
    network_mode: host
    cap_add:
      - NET_ADMIN
```

Sin ello, los bloqueos siguen aplicándose a los servicios de Gately. Para leer registros del anfitrión, monta el directorio de registros en el contenedor, por ejemplo `- /var/log:/var/log/host:ro`, e indica `/var/log/host/auth.log` en la regla. El origen «diario de systemd» no está disponible dentro de un contenedor.

La imagen usa nftables 1.1.1 de forma predeterminada, así que las tablas que escribe se pueden listar con la versión 1.0.6 incluida en hosts como Debian 12 y fnOS. Cuando el nft del host es 1.1.2 o posterior y ya ha creado conjuntos (por ejemplo, el backend nftables de Docker 29 o Debian 13), 1.1.1 falla al leer esos conjuntos; Gately lo detecta, cambia al nftables 1.1.5 incluido en la imagen (`/usr/lib/gately/nft/nft`) y registra el cambio una vez.
:::

## Reglas de registros

| Origen | Qué indicar | Notas |
| --- | --- | --- |
| Archivo de registro | Rutas de archivo, una por línea | Lee las líneas nuevas desde el final del archivo y sigue la rotación (renombrado o truncado) |
| Diario de systemd | Unidades de servicio como `ssh.service` | Se lee con `journalctl -f` |
| Salida de un comando | Un comando como `logread -f` | Se reinicia si termina |
| Contenedor Docker | Nombre del contenedor | Se lee a través de la conexión a Docker del módulo Docker |
| Evento de Gately | Inicio de sesión fallido / bloqueo del WAF / llamada de Port Knocking rechazada / inicio de sesión fallido en servicios de archivos | Los eventos incluyen la IP de origen; deja los filtros y exclusiones vacíos para coincidir con todos, o indica una palabra clave o `campo=palabra` por línea (como `service=FTP`, `host=example.com`, `path=/api/login`), hasta 50 líneas y 200 caracteres cada una |
| Sondeo de rutas web | Escuchas (opcional) y reglas de ruta | Cuenta las solicitudes del servicio web, ver más abajo |
| Fallos de handshake TLS | Listeners (opcional) y tipos de fallo | Cuenta los fallos de handshake en los listeners HTTPS del servicio web, ver abajo |

Los filtros son expresiones regulares de Go (sintaxis RE2), una por línea, y `<HOST>` representa la dirección de origen, por ejemplo:

```
Failed password for (?:invalid user )?\S* ?from <HOST>
```

Las líneas que coinciden con «Excluir» no se cuentan. La ventana de tiempo, el número de fallos y la duración del bloqueo se configuran por regla; la duración puede ser la predeterminada, personalizada o permanente. Con el «Modo de observación» activo, al alcanzar el umbral solo se registra una advertencia sin bloquear la IP ni incrementar el contador de bloqueos, y cada origen se registra como máximo una vez por ventana (al menos 60 s) para probar reglas nuevas sin riesgo.

Campos disponibles en `campo=palabra`: `host`, `path`, `reason` para bloqueos del WAF; `reason`, `via` e `identity` para llamadas de Port Knocking rechazadas; `service` (`WebDAV`, `FTP`, `SMB`) y `user` para inicios de sesión fallidos en servicios de archivos. Los inicios de sesión fallidos en la administración no tienen campos: indica una palabra clave. Una palabra clave sola se compara con el motivo, la ruta de la petición o el texto del mensaje. No se distinguen mayúsculas y minúsculas.

El origen de eventos de Gately incluye la plantilla «Inicios de sesión fallidos en servicios de archivos» (preajuste `gately-files`). Los inicios de sesión fallidos en WebDAV, FTP y SMB, y los intentos rechazados por exceso de fallos, se cuentan por IP de origen; por defecto 10 en 10 minutos bloquean el origen, con la duración de bloqueo por defecto. Un origen se cuenta como máximo una vez cada 5 segundos, así que un cliente que envía varias peticiones o reintenta con una contraseña incorrecta cuenta una sola vez. La dirección de origen sale de la conexión TCP (WebDAV solo usa las cabeceras reenviadas si hay un proxy de confianza configurado). Las peticiones sin credenciales no se cuentan (WebDAV a la espera del desafío 401, la prueba anónima del Explorador de Windows en SMB).

## Sondeo de rutas web

Con el origen «Sondeo de rutas web», la regla cuenta directamente las solicitudes que atiende el servicio web, sin leer registros:

- **Escuchas**: elija una o varias; vacío para todas;
- **Rutas**: una por línea; vacío para todas. `*` coincide con cualquier carácter (incluido `/`), se compara la ruta completa sin distinguir mayúsculas. Por ejemplo, `*/.env` coincide con `/.env` y `/api/.env`. Las líneas que empiezan por `~` son expresiones regulares de Go. Variantes como `//.env` o `/a/../.env` también coinciden mediante la ruta normalizada;
- **Rutas excluidas**: misma sintaxis; las solicitudes que coincidan no se cuentan;
- **Qué se cuenta**: por defecto solo 404 y 444 (contenido inexistente, o conexión cerrada por un sitio «Cerrar conexión»); las peticiones a páginas que existen no cuentan. Con «Cualquier código de estado» cuenta toda respuesta, lo que conviene a las rutas señuelo porque las aplicaciones de una sola página devuelven 200 para cualquier ruta. «Cualquier código de estado» requiere reglas de ruta o «Solo dominios desconocidos»; si no, se rechaza al guardar;
- **Denegaciones del control de acceso**: si un sitio tiene Al denegar en Cerrar conexión, las peticiones rechazadas por un bloqueo, el control de acceso por IP o el filtro de países cuentan como 403 en los sitios normales, para no bloquear a visitantes legítimos fuera de la lista, y como 444 en el sitio predeterminado, igual que un sitio predeterminado «Cerrar conexión»; si el sitio predeterminado usa un proxy inverso con lista de permitidos para tus IP, los escaneos de dominios desconocidos se siguen contando;
- **Solo dominios desconocidos**: cuenta solo las solicitudes cuyo dominio no coincide con ningún sitio, es decir, las atendidas por el sitio predeterminado o, si no lo hay, respondidas con 404 por la escucha.

Se incluyen tres plantillas:

| Plantilla | Condición | Notas |
| --- | --- | --- |
| Rutas señuelo web | `/.env`, `/.git`, `wp-login.php`, `phpinfo.php`, `phpmyadmin` y otras, cualquier código de estado, 1 vez | Bloquea 1 día. Si un sitio usa realmente WordPress, phpMyAdmin u otros similares, elimine antes las líneas correspondientes |
| Escaneo de dominios desconocidos | Solo dominios desconocidos, 5 veces en 1 minuto | Bloquea 1 día. Combina con un sitio predeterminado «Cerrar conexión»: el escáner queda bloqueado tras unos pocos 444 y, con la sincronización del cortafuegos, las conexiones posteriores se descartan |
| Sondeo web 404 | Todas las rutas, 10 veces en 1 minuto | Se excluyen las rutas que los navegadores piden por sí solos, como favicon, robots.txt y archivos `.map`. También cuentan los 404 que devuelven los backends del proxy: miniaturas de galería ausentes o una aplicación que consulta un endpoint inexistente pueden activarla; revise el registro de acceso antes de activarla y suba el número o añada rutas excluidas si hace falta |

«Bloqueo de sondeos» en la tarjeta de una escucha del servicio web abre esta página con esa escucha elegida y la plantilla de señuelos aplicada; la regla se guarda y se aplica en la protección contra intrusiones. Al editar una regla puede pegar rutas de solicitud para probar las reglas de ruta.

Cuando un sitio activa «Confiar en usuarios autenticados» (consulte [Servicio web](./web)), las solicitudes de visitantes autenticados por la autenticación de Gately de ese sitio no cuentan en el sondeo de rutas. Las solicitudes a dominios desconocidos que atiende el sitio predeterminado y los visitantes sin sesión se siguen contando; las demás reglas, como escaneos de puertos, puertos señuelo e inicios de sesión fallidos, no se ven afectadas.

Cuando un sitio externo de un Gately en dos niveles activa «Confiar en la marca de autenticación del backend», las solicitudes de usuarios que la instancia interna confirma como autenticados tampoco cuentan en el sondeo de rutas de la instancia externa.

::: warning Alcance del bloqueo
Sea cual sea la escucha que lo active, el bloqueo entra en la misma lista y se aplica a todas las escuchas, sitios y demás servicios de Gately; con la sincronización del cortafuegos activa, el cortafuegos del sistema también descarta todo el tráfico de esa dirección.
:::

La dirección de origen es la misma del registro de acceso: se restaura mediante el protocolo PROXY y, en sitios detrás de una CDN, mediante la [IP real del visitante](/es/docs/modules/web#real-ip) del servicio web (proxies de confianza y cabecera de IP real). Si hay una CDN pero no se han configurado proxies de confianza, se bloquearía el nodo de la CDN; en esas escuchas configure primero los proxies de confianza y después active el sondeo de rutas. Si Gately está detrás de otro proxy inverso en el mismo equipo, el origen es una dirección de bucle local: con «Ignorar direcciones de la LAN» nunca se bloquea, y la regla no tiene efecto.

## Fallos de handshake TLS

Con el origen «Fallos de handshake TLS», la regla cuenta los fallos de handshake TLS en los listeners HTTPS del servicio web. Los sondeos que cortan durante el handshake nunca envían una petición HTTP, así que el «Sondeo de rutas web» no los ve; este origen se encarga de ellos:

- **Listeners**: elige uno o varios; vacío significa todos.
- **Tipos de fallo**: elige al menos uno; solo cuentan los marcados:

| Tipo | Significado |
| --- | --- |
| Corte a mitad del handshake (EOF) | El otro extremo se conecta y cierra, o corta a mitad del handshake. Común en sondeos de puertos; las preconexiones del navegador también |
| Conexión reiniciada | El otro extremo reinició la conexión (connection reset, broken pipe) |
| Tiempo de handshake agotado | El otro extremo se conecta pero nunca completa el handshake |
| No es TLS / error de protocolo | Envía HTTP en claro, SSLv2, basura o una versión de protocolo demasiado antigua. Un navegador normal nunca lo hace |
| No se pueden negociar parámetros | No hay suite de cifrado, intercambio de claves, curva ni protocolo de aplicación en común |
| Dominio desconocido (sin certificado) | El dominio solicitado no pertenece a ningún sitio. Un sitio con el dominio indicado pero sin certificado es un problema de configuración y no se cuenta |
| Cliente abortó (alerta TLS) | El otro extremo aborta con una alerta TLS, p. ej. no confía en el certificado. Suele ser su propia configuración; no se recomienda bloquear por esto |
| Otro | Fallos que no encajan en ningún tipo anterior |

Cada fallo de handshake cuenta, sin verse afectado por la limitación del registro. La dirección de origen ya se restaura mediante el protocolo PROXY; durante el handshake todavía no hay cabeceras de petición, por lo que las direcciones de los «proxies de confianza» del servicio web (nodos de recuperación de origen del CDN) no cuentan, para evitar que alguien use un CDN para provocar fallos de handshake y que esos nodos sean bloqueados; las direcciones de la lista de permitidos no cuentan y las ya bloqueadas dejan de acumular. En el editor de la regla, pega un motivo de fallo (el motivo en inglés tras «Fallo de handshake TLS» en el registro) para ver en qué tipo cae.

Hay dos plantillas incluidas:

| Plantilla | Condición | Notas |
| --- | --- | --- |
| Handshake TLS anómalo | No es TLS / error de protocolo, no negociable, 5 veces en 1 minuto | Bloquea 1 día. Un navegador normal nunca causa estos fallos |
| Handshake TLS interrumpido | Corte a mitad, reinicio, tiempo agotado, 20 veces en 1 minuto | Usa la duración de bloqueo por defecto. Las preconexiones del navegador y las redes inestables también los causan; no bajes el número |

## Compromisos de la detección de escaneos

La detección cuenta las conexiones nuevas a puertos **en los que este equipo no escucha**. Los puertos TCP en escucha se consideran abiertos: los de los módulos de Gately se registran en cuanto la escucha tiene éxito y surten efecto en 300 milisegundos, y los de otros programas se actualizan cada 10 segundos; los puertos que otras reglas del cortafuegos reenvían no pasan por la cadena `input` y no se cuentan. El umbral predeterminado es 12 por minuto. Un cliente normal reintenta un puerto cerrado unas 5 veces por minuto, así que no conviene bajar de 10.

Los puertos trampa que están en uso se excluyen automáticamente para no bloquear a visitantes legítimos.

Se registran automáticamente como abiertos: las escuchas del servicio web (incluido el puerto HTTP adicional), el reenvío de puertos, el enrutamiento por protocolo, SMB, WebDAV, el puerto de control de FTP con su rango de puertos pasivos y los puertos TCP de STUN; de frps, el puerto de enlace, los puertos vhost, el puerto del dashboard expuesto al exterior y los rangos allowPorts de hasta 1024 puertos, además de los puertos remotos TCP que frpc solicita tras iniciar sesión (hasta 4096 por instancia, que se borran al detener la instancia); las escuchas TCP de las instancias de EasyTier y los reenvíos de puertos TCP enlazados a direcciones que no son de loopback; los puertos SOCKS5 que Tailscale y NetBird escuchan hacia el exterior.

Los frpc que han iniciado sesión en frps quedan fuera de los puertos señuelo y de la detección de escaneos: cuando un frpc inicia sesión en frps con el token correcto, Gately añade su dirección de origen al conjunto de permitidos de la cadena `input` (IPv6 por /64). La exención dura 10 minutos tras el inicio de sesión y mientras el cliente mantenga una conexión con el puerto de enlace de frps; si esa conexión se cierra pasados los 10 minutos, la exención caduca hasta que el frpc vuelva a iniciar sesión; se retira cuando la instancia se detiene o cambian su token o su puerto de enlace, y cada instancia recuerda como máximo 32 direcciones. La dirección pública de un hogar suele compartirla muchos dispositivos, y cuando uno de ellos ejecuta una VPN en malla que hace perforación de NAT por TCP (por ejemplo, una cuya dirección pública se detectó a través de un proxy y resultó ser el propio servidor), se conecta en pocos segundos a muchos puertos cerrados del servidor; sin esta exención toda la dirección quedaría bloqueada como escáner y el frpc detrás de ella se desconectaría sin poder volver a conectarse. Las reglas de registro, los bloqueos manuales y el control de acceso siguen aplicándose a estas direcciones; las instancias de frps sin token no tienen exención.

## Modo estricto IPv6

IPv6 no tiene NAT, cada dispositivo tiene una dirección pública y, cuando esa dirección aparece en el DNS o en los registros de transparencia de certificados, los escáneres pueden conectarse a ella directamente. La opción «Modo estricto IPv6» de la detección de escaneo de puertos pasa IPv6 a una lista de permitidos: los orígenes IPv6 solo pueden conectarse a puertos abiertos (puertos en escucha más «Puertos abiertos adicionales») y la primera conexión a cualquier otro puerto provoca el bloqueo, sin contar umbral. IPv4 sigue usando el umbral.

- El bloqueo se aplica a todo el /64, así que los demás dispositivos del mismo /64 también quedan bloqueados. Las direcciones de la lista blanca y las cubiertas por «Ignorar direcciones privadas» no se ven afectadas.
- Un puerto en el que empieza a escuchar un módulo de Gately se considera abierto de inmediato, y uno de otro programa en unos 10 segundos, y el modo surte efecto unos 15 segundos después de activarlo o de reiniciar; hasta entonces se aplica el umbral. El umbral también se aplica cuando no se pueden leer los puertos en escucha.
- Un puerto que deja de escuchar sigue contando como abierto durante 10 minutos, para que no se bloquee a los visitantes que reintentan mientras frps se reconecta, frpc vuelve a iniciar sesión tras una caída o se reinicia un programa o una escucha. Si el servicio FTP tiene un rango de puertos pasivos, todo el rango cuenta como abierto; si el sistema asigna los puertos pasivos al azar, no se pueden listar de antemano, las conexiones de datos IPv6 se bloquearían como escaneos y el registro de ejecución lo avisa: configure un rango de puertos pasivos en el servicio FTP.
- Los puertos que otros programas usan mediante reglas del cortafuegos deben añadirse antes a «Puertos abiertos adicionales»; de lo contrario, los orígenes que se conecten a ellos serán bloqueados.
- Solo se cuentan las conexiones TCP nuevas. La sincronización con el cortafuegos debe estar activa y la detección de escaneo de puertos habilitada.

## Relación con el servicio web

Los bloqueos de «Bloquear tras fallos de autenticación» del servicio web van a la misma lista, por lo que con la sincronización activada afectan a todo el equipo y no solo a los sitios web. Con «Ignorar direcciones de la LAN» activado, las direcciones de la LAN nunca se bloquean automáticamente.

El servicio web y el WAF obtienen la dirección real del cliente mediante el protocolo PROXY y la [IP real del visitante](/es/docs/modules/web#real-ip) de los ajustes globales del servicio web (proxies de confianza y cabecera de IP real). En sitios detrás de una CDN, introduce primero en «IP real del visitante (detrás de una CDN / WAF)» las direcciones de recuperación de origen de la CDN y elige la cabecera de IP real; solo así los bloqueos por fallos de autenticación y la regla «Bloqueos del WAF» bloquean a los visitantes. Sin esa configuración se bloquearían los nodos de la CDN.

## Notificaciones

Los bloqueos generan el evento `Prevención de intrusiones: IP bloqueada`, al que puedes suscribirte en el [Centro de notificaciones](/es/docs/modules/notify). Las direcciones que los puertos trampa y la detección de escaneos bloquean en una misma comprobación se agrupan en una sola notificación, que también enumera los puertos alcanzados cuando se han registrado.

## Verificación

Verificado en espacios de nombres de red aislados en fnOS (Debian 12, nftables 1.0.6) e iStoreOS 24.10 (nftables 1.1.1): los puertos trampa y la detección de escaneos (IPv4 e IPv6) bloquean en el kernel y se importan a la lista de bloqueos; los archivos de registro (con rotación), el diario de systemd, los registros de contenedores Docker y los inicios de sesión fallidos en el panel activan bloqueos; los bloqueos manuales de redes y permanentes, el desbloqueo, las duraciones progresivas, la restauración tras reiniciar, la reescritura tras borrar la tabla desde fuera y la limpieza al detener funcionan como se espera; un contenedor Docker sin `NET_ADMIN` se detecta como sin permisos y pasa a usar puertos trampa en espacio de usuario.

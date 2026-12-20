# Resumen de módulos

Cada capacidad de Gately es un módulo independiente. Cada uno se puede activar, desactivar y configurar por separado, y guarda su configuración en un archivo JSON de texto plano.

Puedes desactivar un módulo completo en «Ajustes → Módulos». Un módulo desactivado sigue cargando su configuración, pero no inicia servicios, no ofrece API de administración (sus endpoints devuelven 403) y se oculta de la interfaz; su configuración se conserva y vuelve a aplicarse cuando lo reactivas. Los módulos de los que dependen otros no se pueden desactivar, y los cambios se aplican tras un reinicio. Al guardar, si hay módulos recién desactivados, se listan primero y se pide confirmación.

## Compilación personalizada {#custom-build}

Salvo los tres módulos principales (Reenvío de puertos, Servicios web y Certificados SSL), todos los módulos se pueden quitar al compilar, y los idiomas de la interfaz se pueden limitar a chino simplificado o a chino simplificado, chino tradicional e inglés; el paquete y el uso de memoria se reducen en consecuencia, lo que viene bien en routers con poco almacenamiento. En [build.gately.cn](https://build.gately.cn) marcas los módulos y los idiomas y se genera en línea un binario, un paquete de OpenWrt o de fnOS, o una imagen Docker multiarquitectura, con una estimación del tamaño; también puedes compilarlo tú mismo según [Compilar desde el código fuente](/es/download#custom-build).

Para los módulos que no se compilaron en una compilación personalizada, sus archivos de configuración se conservan intactos y sus interruptores en Ajustes y los permisos de los tokens de API siguen siendo válidos; sus API devuelven 404 indicando que el módulo no está incluido en esta compilación, y la interfaz oculta sus páginas y las opciones relacionadas (como el WAF de los sitios o el despliegue de certificados por SSH o en Docker); todo vuelve al pasar a la edición completa. La página Acerca de enumera los módulos que faltan en esta compilación y enlaza al generador con las mismas opciones. Una compilación personalizada no puede actualizarse en línea (la actualización en línea descarga la edición completa): cuando salga una versión nueva, vuelve a generarla en el generador con las mismas opciones y usa «Subir paquete de actualización».

| Módulo | Capacidades | Documentación |
| --- | --- | --- |
| DNS dinámico | 11 proveedores DNS, IP obtenida por URL / interfaz de red / comando, IPv4 / IPv6, webhook | [Ver](/es/docs/modules/ddns) |
| Traversal STUN | TCP / UDP, mantenimiento de la conexión, UPnP / NAT-PMP, reenvío integrado, webhooks y scripts al producirse cambios | [Ver](/es/docs/modules/stun) |
| Reenvío de puertos | TCP / UDP, IPv4 / IPv6, rangos de puertos, conmutación por error entre varios destinos, límites de conexiones, estadísticas de tráfico | [Ver](/es/docs/modules/portforward) |
| Enrutamiento por protocolo | Varios servicios comparten un puerto: TLS por SNI y ALPN, HTTP por Host, Minecraft por dirección del servidor, además de SSH, RDP, SOCKS, OpenVPN, RTSP, SIP, XMPP, MQTT, AMQP, PostgreSQL, Redis, SMB, Git, IRC, ADB, BitTorrent y una ruta de tiempo de espera para VNC y similares | [Ver](/es/docs/modules/protoroute) |
| Certificados SSL | Emisión y renovación automáticas con ACME DNS-01, subida de certificados, exportación a un directorio con scripts | [Ver](/es/docs/modules/ssl) |
| Servicios web | Proxy inverso, redirecciones, archivos estáticos, HTTPS, autenticación, control de acceso, balanceo de carga y comprobaciones de estado, caché y límite de peticiones, estadísticas de acceso, paneles de navegación, auditoría de visitantes, topología de red | [Ver](/es/docs/modules/web) |
| Inicio de sesión único OIDC | Ofrece los usuarios compartidos a Gitea, OpenList, Grafana y otras apps mediante OpenID Connect; sustituye al OIDC de Authelia | [Ver](/es/docs/modules/oidc) |
| Cortafuegos WAF | Coraza + OWASP CRS v4 | [Ver](/es/docs/modules/waf) |
| Prevención de intrusiones | Reglas de registros (al estilo fail2ban), puertos trampa y detección de escaneos, con bloqueos sincronizados en nftables | [Ver](/es/docs/modules/guard) |
| Port Knocking | Autorización de paquete único (SPA) compatible con fwknop: el cortafuegos bloquea puertos como SSH, y Reenvío de puertos, Enrutamiento por protocolo y STUN abren según la llamada | [Ver](/es/docs/modules/knock) |
| Tailscale / NetBird / EasyTier / frp / cloudflared | Redes y traversal NAT con binarios oficiales gestionados | [Ver](/es/docs/modules/tunnels) |
| WireGuard | Interfaces WireGuard integradas, como servidor o cliente, para conectar servidores, routers y redes internas de varios sitios | [Ver](/es/docs/modules/tunnels#wireguard) |
| Docker | Creación y edición de contenedores, registros y terminal, Compose, actualización de imágenes, redes y volúmenes | [Ver](/es/docs/modules/docker) |
| Terminal web | SSH, Telnet, shell local, gestor de archivos SFTP, sesiones persistentes | [Ver](/es/docs/modules/terminal) |
| Diagnóstico de red | Ping, traceroute, sondeo de puertos, consultas DNS, prueba de velocidad, escaneo de la red local | [Ver](/es/docs/modules/nettools) |
| Centro de notificaciones | Envío de eventos por varios canales y reglas | [Ver](/es/docs/modules/notify) |
| Rendimiento | Tendencias del host, el proceso y los sitios (incluido el tiempo hasta el primer byte), alertas por umbral y duración | [Ver](/es/docs/modules/perf) |
| Monitorización de disponibilidad | Comprobaciones de disponibilidad HTTP, TCP e ICMP, fallo tras varios intentos, ventanas de mantenimiento y avisos de recuperación | [Ver](/es/docs/modules/uptime) |
| Copia de seguridad de la configuración | Copias cifradas, política de retención, copia programada y restauración | [Ver](/es/docs/modules/backup) |
| Archivos y herramientas de operación | WebDAV, FTP, SMB, File Browser, montajes de almacenamiento, Wake-on-LAN, tareas programadas | [Ver](/es/docs/modules/tools) |

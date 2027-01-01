---
title: Registro de cambios
description: Anuncios y notas de cada versión de Gately.
---

# Registro de cambios

A continuación se listan los anuncios de las versiones principales. Consulta [GitHub Releases](https://github.com/wangwanjie/gately/releases) para ver todos los cambios y las descargas de cada versión.

## [v0.8.4](/es/news/v0.8.4)

2 de enero de 2027 · Los usuarios compartidos pueden iniciar sesión solo con Passkey; las definiciones de Tailscale Services se crean, actualizan y eliminan automáticamente; los registros de acceso pueden incluir encabezados adicionales; la topología de red combina los dominios iguales en varios puertos; los certificados tienen un nombre visible libre; un cliente SMB desconectado ya no bloquea archivos; corregido: los tokens de API podían sondear la red interna mediante la supervisión de disponibilidad.

## [v0.8.3](/es/news/v0.8.3)

31 de diciembre de 2026 · Corrige dos vulnerabilidades de gravedad alta (suplantación en el inicio de sesión con GitHub y elusión de la autenticación de sitios mediante variantes de ruta), actualice cuanto antes; límites de tasa por ruta, filtro ASN y prefiltro de solicitudes para los sitios; las reglas de ruta pueden servir un panel de navegación, una redirección o archivos estáticos; Tailscale Services da a cada aplicación su propio nombre; los registros de ejecución se pueden reenviar a syslog; certificados comodín con DuckDNS; las actualizaciones por lotes de Docker descargan en paralelo y muestran cada contenedor; el motor del WAF se actualiza a coraza 3.9.0.

## [v0.8.2](/es/news/v0.8.2)

26 de diciembre de 2026 · Los planes de mantenimiento muestran una página de mantenimiento durante las paradas programadas; las reglas de ruta pueden rechazar una ruta; las instancias favoritas resumen el estado de varios equipos mediante tokens de solo lectura; la búsqueda de actualizaciones de Docker ya no descarga imágenes; la verificación en dos pasos puede confiar en un dispositivo; un canal de aplicación propia de Feishu y nombres de dominio en la lista blanca de la prevención de intrusiones.

## [v0.8.1](/es/news/v0.8.1)

24 de diciembre de 2026 · El servicio web incorpora un filtro de países en el listener que cierra las conexiones antes del handshake TLS; los sitios de archivos estáticos admiten backends por ruta; las credenciales DNS se guardan una vez y se reutilizan en DDNS, certificados y sitio rápido; la topología une los backends idénticos; el callback del inicio de sesión de terceros ya no se solicita dos veces.

## [v0.8.0](/es/news/v0.8.0)

23 de diciembre de 2026 · Registros de ejecución renovados: contexto, vista y exportación entre módulos, compartir con datos ocultos, depuración temporal y registros por objeto; Docker y el terminal web rediseñados, con una entrada más fiable en el móvil; interfaz de administración pulida, con menos memoria y un binario más pequeño.

## [v0.7.9](/es/news/v0.7.9)

20 de diciembre de 2026 · Nuevo módulo de monitorización de disponibilidad y cronología de incidencias; el diagnóstico del sitio revisa dominio, certificado, backends y autenticación con un clic; prueba de ruta de solicitudes; referencias e impacto listados antes de eliminar, desactivar o restaurar la configuración; los diálogos de edición evitan perder cambios y las cuentas de solo lectura pueden ver toda la configuración; listas en el móvil, acciones por lotes y búsqueda global más cómodas.

## [v0.7.8](/es/news/v0.7.8)

19 de diciembre de 2026 · Módulo de red WireGuard integrado; DDNS puede fijar el estado del proxy de Cloudflare registro por registro; nuevo canal de notificación WPush; apertura automática en el cortafuegos del sistema de fnOS; GeoIP muestra nombres chinos de provincias y ciudades; los administradores que entran omitiendo la autenticación con sesión de administración se tratan como usuarios autenticados; los usuarios de autenticación pasan a ser una pestaña de la página de servicios web, y las tareas de Docker se pueden detener de nuevo.

## [v0.7.7](/es/news/v0.7.7)

14 de diciembre de 2026 · Las instancias de Tailscale pueden gestionar reglas de Serve / Funnel; DDNS puede tomar la dirección IPv6 de un dispositivo de la LAN de las concesiones DHCPv6 en OpenWrt; el servicio Web añade rangos de LAN globales; Wake-on-LAN admite la comprobación de conexión por ICMP; las páginas de Docker y almacenamiento son más cómodas; corrige problemas de seguridad como el número ilimitado de sesiones UDP de STUN, además del fallo de nft con Docker 29, las devoluciones de llamada duplicadas del inicio de sesión de terceros y más.

## [v0.7.6](/es/news/v0.7.6)

9 de diciembre de 2026 · Nuevo punto de comprobación de estado y guía de alta disponibilidad activo-pasivo; EasyTier y Tailscale abren el cortafuegos automáticamente, con compatibilidad con firewalld; WebDAV, FTP y los enlaces del panel de navegación pueden descubrirse en la red local; frp muestra el estado de proxies y conexiones; los webhooks y los scripts pueden probarse antes de guardar; la puntuación de seguridad permite ignorar los avisos de refuerzo; corrige falsos avisos de la autocomprobación de DDNS con comodín, X-Forwarded-Port tras varias capas de proxy inverso y más.

## [v0.7.5](/es/news/v0.7.5)

7 de diciembre de 2026 · Nuevas formas de instalación con Homebrew y apt (Debian / Ubuntu); la interfaz de administración puede instalarse como aplicación (PWA); frp, File Browser, ntfy y cloudflared admiten configuración adicional; los proyectos de Docker Compose pueden usar un directorio propio; el panel de navegación incorpora opciones de visualización para visitantes y buscadores visibles tras iniciar sesión; las notificaciones por correo admiten un nombre de remitente; corrige que WAF drop devolviera 200, que la aplicación apareciera detenida tras reiniciar fnOS y más.

## [v0.7.4](/es/news/v0.7.4)

4 de diciembre de 2026 · Nuevos montajes de rclone que montan una unidad WebDAV como disco local; el servicio web incorpora SNI cifrado (ECH) y respaldo para aplicaciones de una página; el enrutamiento por protocolo puede enrutar por cabecera de solicitud y entregar las conexiones directamente a un oyente web local; el reenvío de puertos y el enrutamiento por protocolo pueden conectar a los destinos mediante un proxy; los certificados pueden obtenerse periódicamente desde una URL ascendente; cifrado de notificaciones de Bark; el inicio de sesión OIDC permite elegir el campo de identidad; corrige que el cuadro de progreso de la actualización en línea se quede bloqueado.

## [v0.7.2](/es/news/v0.7.2)

3 de diciembre de 2026 · Alojamiento del servicio push ntfy; nombre de servidor global y nombres de archivo de copia con identificador de servidor, para que varios servidores compartan un directorio de copias; despliegue de certificados en puntos de montaje de almacenamiento; proxy de red de Docker; preferencias de tema sincronizadas entre ordenador y móvil; el panel de navegación se puede añadir a la pantalla de inicio del móvil; los paquetes de OpenWrt se actualizan en línea; corrige el 403 de la interfaz de administración tras importar una copia de Lucky.

## [v0.7.0](/es/news/v0.7.0)

1 de diciembre de 2026 · La barra lateral de la interfaz de administración se reagrupa por finalidad y se añade una página de Diagnóstico; estadísticas de tráfico de las tarjetas de red en el resumen; proxy de salida para sitios web, robots.txt y favicon propios de cada sitio, variables en el texto fijo y en las cabeceras de petición; copia de seguridad por correo; banner de progreso de actualizaciones de Docker y uso de disco rediseñado; los webhooks STUN global y propio actúan a la vez; interruptor de aviso de fallo por tarea programada; la búsqueda global lleva directamente a los ajustes.

## [v0.6.9](/es/news/v0.6.9)

29 de noviembre de 2026 · Los usuarios de los servicios de archivos ganan nota, interruptor de activación y selección de directorio desde los montajes de almacenamiento; las tareas programadas reintentan al fallar y avisan si siguen fallando; las reglas de ruta pueden fijar h2c por separado; interruptores de cifrado y compresión de frpc; los sitios pueden reenviar las cookies de administración y los proxies de confianza pueden tratarse como HTTPS; corrige el registro AAAA de dynv6 que no se actualizaba, el error al guardar el WAF en Windows, el inicio de sesión por FN Connect en fnOS y más.

## [v0.6.8.8](/es/news/v0.6.8.8)

25 de noviembre de 2026 · Los dominios de sitio admiten un comodín en cualquier segmento (audiobook.*); los grupos del panel de navegación pueden hacerse visibles tras iniciar sesión y renombrarse, y los iconos de enlace incorporan Sitios de iconos y Recortar márgenes; la vista general puede obtener la IP pública; la subida y la bajada siguen en todas partes el punto de vista de Gately; corrige que el proxy inverso perdía parámetros de consulta con punto y coma y que el backend redirigía a http bajo HTTPS.

## [v0.6.8.6](/es/news/v0.6.8.6)

23 de noviembre de 2026 · La topología de red muestra las tasas de subida con un periodo de promedio seleccionable; las notificaciones SMTP pueden omitir la verificación del certificado; la vista general de Windows muestra la información completa de recursos; corrige el recuento en la vista general de los contenedores Docker cuya comprobación de estado falla y el sentido de la flecha de plegado de la topología.

## [v0.6.8.5](/es/news/v0.6.8.5)

23 de noviembre de 2026 · Ubicación de las IP de los visitantes, bases GeoIP en .mmdb.gz y .tar.gz, varios dominios de inicio de sesión único, 9 estilos integrados para las páginas de acceso de la autenticación Web; corrige el guardado rechazado por HTTP en la pasarela fnOS y el panel de tareas de Docker que tapaba botones.

## [v0.6.8.4](/es/news/v0.6.8.4)

19 de noviembre de 2026 · Corrección de seguridad: las claves de los canales de notificación podían aparecer en los errores de entrega; los cambios en reenvío de puertos, enrutamiento por protocolo, servicios web y ajustes globales solo se mantienen si una conexión nueva los confirma y, si no, se revierten automáticamente; las notificaciones fallidas se reintentan y se reenvían cuando el canal se recupera; los certificados pueden usar el certificado del sistema fnOS; los ajustes del sistema muestran el uso de almacenamiento; corrige que los puertos trampa de la prevención de intrusiones ocuparan el puerto de administración y Gately se cerrara al reiniciar.

## [v0.6.8.2](/es/news/v0.6.8.2)

18 de noviembre de 2026 · El port knocking admite una clave por persona; el reenvío de puertos y el enrutamiento por protocolo pueden eximir orígenes del límite por origen; al hacer proxy a otro Gately ya no se eliminan las cookies de inicio de sesión y de entrada segura del propio backend, lo que también corrige el 421 de la v0.6.8.1 detrás de un proxy inverso; los paneles de navegación se ordenan arrastrando y admiten grupos; los proxies inversos comparten el pool de conexiones del backend y con mil sitios la memoria se reduce a la mitad.

## [v0.6.8.1](/es/news/v0.6.8.1)

17 de noviembre de 2026 · Corrige el error de formato de siteCerts al añadir o editar un sitio en v0.6.8; cuando un certificado comodín cubre varios dominios que el enrutamiento por protocolo envía a distintos Gately, el «Sitio no encontrado» causado por la reutilización de conexión del navegador pasa a devolver 421 para que el navegador vuelva a conectarse; el panel de navegación incorpora los tamaños de enlace 1×1 / 1×2 / 2×2, la apertura directa de enlaces con varias direcciones, la obtención de iconos de enlace e interruptores de página.

## [v0.6.8](/es/news/v0.6.8)

17 de noviembre de 2026 · Correcciones de seguridad (tokens de escritura que leían el directorio de configuración, redirección del inicio de sesión de terceros en sitios, bloqueo de SMB antes de autenticar y más) y firma de las versiones; búsqueda global, guía de primer uso y asistente rápido de sitios con la barra lateral reducida a 27 entradas; importación de Nginx Proxy Manager y Sun-Panel; diseño del panel de navegación y selector de direcciones; prevención de intrusiones, límite de conexiones en el reenvío de puertos, KCP/QUIC en frps, consultas DNS en paralelo y nivel de registro.

## [v0.6.6.6](/es/news/v0.6.6.6)

15 de noviembre de 2026 · El panel de navegación incorpora motores de búsqueda, enlaces visibles solo tras iniciar sesión, imagen de fondo y más; el DNS dinámico añade 16 proveedores DNS y mejora el TTL y el estado de proxy de Cloudflare; los orígenes de confianza evitan que la detección de escaneos bloquee a frpc; la omisión de autenticación con sesión de administración la inicia el administrador; correcciones de la caché de respuestas.

## [v0.6.6.4](/es/news/v0.6.6.4)

14 de noviembre de 2026 · Inicio de sesión de administración reforzado con puntuación de seguridad; lista de denegación prioritaria en el control de acceso por IP; admisión por llamada y permiso tras iniciar sesión, omisión de autenticación con sesión de administración, Passkeys para usuarios compartidos y backends HTTP/2 sin cifrar en los sitios web; los motivos de bloqueo incluyen el puerto afectado.

## [v0.6.6.2](/es/news/v0.6.6.2)

14 de noviembre de 2026 · Gestión de la red EasyTier; la prevención de intrusiones incorpora la regla de fallos de handshake TLS y la detección de escaneo de puertos reconoce los puertos abiertos de cada módulo; aviso de inicio de sesión desde una dirección nueva.

## [v0.6.6](/es/news/v0.6.6)

12 de noviembre de 2026 · Refuerzo de seguridad: corregidas las cabeceras de origen falsificadas y los intentos de inicio de sesión ilimitados en servicios de archivos; revocación de sesiones en el servidor con cierre de sesión en todos los dispositivos; límites de solicitudes salientes; los backends por ruta pueden quitar el prefijo de ruta; puerto de origen del visitante enviado al backend; la restauración puede conservar la cuenta de administrador actual; marca de autenticación para Gately de dos niveles.

## [v0.6.5.5](/es/news/v0.6.5.5)

11 de noviembre de 2026 · Port Knocking; apagado remoto de Wake-on-LAN mediante un agente y peticiones HTTP; confiar en usuarios autenticados en el servicio web; reparto por usuario en más tipos de sitio; las solicitudes de administradores omiten el WAF del sitio; el apk de OpenWrt ya no sustituye el programa por uno de otra arquitectura.

## [v0.6.5.4](/es/news/v0.6.5.4)

11 de noviembre de 2026 · Apagado remoto y control por voz con Bemfa en Wake-on-LAN; puerto HTTP adicional en los listeners del servicio web; temas de los paneles de navegación.

## [v0.6.5.3](/es/news/v0.6.5.3)

10 de noviembre de 2026 · Corrección de seguridad (caché de respuestas); paneles de navegación; auditoría de visitantes; reproducción de la topología de red; reglas de caché por ruta; el terminal web comprueba las huellas de host según el tipo de clave; altura ajustable del panel de registros.

## [v0.6.5.2](/es/news/v0.6.5.2)

8 de noviembre de 2026 · Prevención de intrusiones y apertura automática del cortafuegos en Synology DSM y otros kernels sin nf_tables; comodines en la primera etiqueta de los sitios; la autenticación delegada sigue redirecciones 401; corrige un cierre con solicitudes HTTP/2.

## [v0.6.5.1](/es/news/v0.6.5.1)

7 de noviembre de 2026 · Inicio automático con gately service; listas largas paginadas; añadir registros DDNS en bloque; crash.log; binarios de macOS firmados y notarizados.

## [v0.6.5](/es/news/v0.6.5)

6 de noviembre de 2026 · Tiempos de espera del backend y del visitante con reintento automático para sitios de proxy inverso; pasar la identidad a los backends; apertura automática del cortafuegos para listeners y reglas de reenvío; archivos diarios y exportación de los registros de acceso; modo estricto IPv6 en la Prevención de intrusiones; recursos de los procesos gestionados.

## [v0.6.4.1](/es/news/v0.6.4.1)

4 de noviembre de 2026 · Varias instancias de Tailscale y NetBird; las notificaciones incluyen el nombre del servidor; las rutas del enrutamiento por protocolo pueden desactivarse; corrige la sincronización y validación de certificados de DNSPod y la consulta de IP pública tras la caída de ipw.cn.

## [v0.6.4](/es/news/v0.6.4)

3 de noviembre de 2026 · Compilaciones personalizadas: en build.gately.cn se marcan solo los módulos e idiomas de interfaz necesarios y se generan en línea paquetes e imágenes Docker más pequeños; la consola de administración puede ocultar los rasgos que delatan el acceso no autorizado; los sitios web pueden elegir entre 10 estilos de página de error o una página personalizada, y reemplazar las páginas de error del backend.

## [v0.6.3.5](/es/news/v0.6.3.5)

3 de noviembre de 2026 · Nueva red con NetBird; comprobación automática de nuevas versiones y avisos de seguridad, con alertas; cualquier elemento de las listas se puede copiar; los sitios web pueden moverse a otro listener; las cabeceras de página y las barras de herramientas de las listas siguen visibles al desplazarse; las notificaciones, los Webhooks y las listas de IP pueden usar un proxy; las tareas de Docker en segundo plano se pueden interrumpir; incluye correcciones de seguridad, se recomienda actualizar.

## [v0.6.3](/es/news/v0.6.3)

2 de noviembre de 2026 · Nueva supervisión del rendimiento (tendencias, tiempo hasta el primer byte y alertas por umbral); el WAF puede usar un motor de detección SafeLine autoalojado; las listas y los sitios de Servicios web admiten operaciones por lotes; las reglas STUN pueden abrir automáticamente los puertos del cortafuegos de esta máquina; corrige los fallos de emisión DNS-01 causados por CNAME comodín; los registros de Servicios web pueden ocultar los orígenes bloqueados y las solicitudes de la propia consola.

## [v0.6.2.3](/es/news/v0.6.2.3)

2 de noviembre de 2026 · La topología de red pasa a tener su propia página con siete diseños, zoom y modo ventana completa, y categorías de ocultación a elegir; la página de inicio y los README muestran capturas en cada idioma, con un vídeo de recorrido de 2 minutos.

## [v0.6.2.2](/es/news/v0.6.2.2)

1 de noviembre de 2026 · Servicios web gana una vista de topología, puede tomar la IP real del visitante desde proxies de confianza y muestra las conexiones en vivo de cada sitio con opciones para cerrarlas y bloquearlas; Reenvío de puertos, Enrutamiento por protocolo, STUN y frps admiten listas de permitidos y de bloqueo por IP de origen; el DNS dinámico escribe las notas en el proveedor y puede eliminar allí los registros; Gately puede actualizar su propio contenedor desde la página Docker; la Terminal web permite seleccionar con una pulsación larga en el móvil.

## [v0.6.2](/es/news/v0.6.2)

31 de octubre de 2026 · El nuevo módulo Enrutamiento por protocolo permite que HTTPS, SSH, RDP, OpenVPN y otros compartan un mismo puerto; todas las listas largas se pueden agrupar y ordenar; el DNS dinámico puede usar direcciones públicas de STUN; STUN funciona detrás de varios NAT; varias mejoras de seguridad.

## [v0.6.1.1](/es/news/v0.6.1.1)

30 de octubre de 2026 · La prevención de intrusiones bloquea el sondeo de rutas web; una nueva página Usuarios de autenticación gestiona los usuarios compartidos y OIDC; los usuarios compartidos pueden cambiar su propia contraseña; los sitios pueden cerrar la conexión al denegar el acceso; las rutas de los túneles de Cloudflare con token se editan en Gately; los registros incorporan un filtro Excluir.

## [v0.6.1](/es/news/v0.6.1)

30 de octubre de 2026 · Corrección de seguridad: las cuentas y los tokens de API de solo lectura ya no pueden leer en texto plano las variables de entorno ni los comandos de inicio de los contenedores; los certificados pueden emitirse solo por IPv4 o solo por IPv6; la página de Docker ya no actualiza ni recrea el propio contenedor de Gately; las notificaciones y los registros siguen el idioma de la interfaz de administración.

## [v0.6.0.4](/es/news/v0.6.0.4)

29 de octubre de 2026 · Añade una aplicación LuCI para OpenWrt que permite ver el estado, iniciar y detener el servicio y definir el puerto de administración desde LuCI; los sitios de redirección admiten variables como `{path}`, `{1}` y `{STUN_NombreRegla_PORT}`; los usuarios compartidos y los clientes OIDC de los ajustes globales se muestran como resúmenes y se editan en un cuadro de diálogo.

## [v0.6.0.3](/es/news/v0.6.0.3)

28 de octubre de 2026 · Corrige que un Gately de la LAN que recibe HTTP en claro desde un origen PROXY de confianza no reconociera que el visitante usaba HTTPS, lo que hacía fallar el inicio de sesión OIDC con emisor https, dejaba cookies sin Secure y provocaba bucles de redirección.

## [v0.6.0.2](/es/news/v0.6.0.2)

28 de octubre de 2026 · Corrige que el terminal web se quedara en «Conectando» al abrirlo desde el escritorio de fnOS, que File Browser no arrancara con un directorio de configuración relativo y que las respuestas de la API en idiomas distintos del chino simplificado tradujeran en parte el texto chino introducido por los usuarios.

## [v0.6.0.1](/es/news/v0.6.0.1)

27 de octubre de 2026 · El DNS dinámico y el reenvío de puertos admiten grupos, orden y búsqueda; las páginas del Servicio web, DNS dinámico y reenvío de puertos permiten asignar grupo en lote, arrastrar varios elementos marcados a la vez y renombrar grupos.

## [v0.6.0](/es/news/v0.6.0)

27 de octubre de 2026 · Varias instancias de frpc y frps; el Servicio web envía a los usuarios con sesión iniciada a sus propios backends, agrupa, ordena y busca sitios, y puede reenviar las cookies de inicio de sesión de Gately; los certificados detectan la zona DNS de los subdominios delegados; las contraseñas y claves guardadas pueden mostrarse a petición.

## [v0.5.9.1](/es/news/v0.5.9.1)

26 de octubre de 2026 · Los listeners HTTPS del Servicio web pueden aceptar HTTP en el mismo puerto (redirigir o servir); las instancias de File Browser admiten URL de acceso; guardar una instancia de File Browser o un túnel de Cloudflare editados ya no falla.

## [v0.5.9](/es/news/v0.5.9)

26 de octubre de 2026 · File Browser gestionado por Gately; certificados de dirección IP y de corta duración; instalación, actualización, reversión y desinstalación en línea de frp, cloudflared, Tailscale y File Browser; los usuarios compartidos de los servicios de archivos pasan a una página propia.

## [v0.5.8.1](/es/news/v0.5.8.1)

26 de octubre de 2026 · WebDAV, FTP y SMB comparten una lista de usuarios compartidos; el Servicio web gana el tipo de sitio Cerrar conexión y registra Referer y User-Agent; frps puede escuchar en direcciones elegidas; los botones de copiar funcionan por HTTP.

## [v0.5.8](/es/news/v0.5.8)

25 de octubre de 2026 · Proveedor de identidad OIDC integrado para que los usuarios compartidos inicien sesión en Gitea, Grafana y otras aplicaciones; nuevo Servicio SMB; todos los registros se pueden filtrar; los grupos de reglas del WAF se pueden reordenar; las cabeceras de los sitios se pueden elegir entre entradas comunes.

## [v0.5.7](/es/news/v0.5.7)

24 de octubre de 2026 · Montajes de almacenamiento se conecta a recursos compartidos SMB; los temas pasan a ser 15 paletas con claro y oscuro, acento y esquinas personalizables; la interfaz de administración se transfiere comprimida y el binario es un 11 % más pequeño.

## [v0.5.6.4](/es/news/v0.5.6.4)

23 de octubre de 2026 · El despliegue automático de certificados copia a varios directorios locales, cada uno con su comando, y admite nombres de archivo personalizados para el certificado y la clave.

## [v0.5.6.3](/es/news/v0.5.6.3)

23 de octubre de 2026 · Corrige que el resumen ocultara la interfaz br-lan en OpenWrt y que la zona horaria no pudiera configurarse, con la hora siempre en UTC.

## [v0.5.6.2](/es/news/v0.5.6.2)

23 de octubre de 2026 · Nuevo diseño de las páginas de inicio de sesión y de error del servicio web, con la verificación en dos pasos en una ventana emergente. Corrige que el módulo Docker no pudiera conectarse con Docker 29, que el resumen apareciera un instante antes de la página de inicio de sesión y que las credenciales de Cloudflare y los registros DDNS renombrados importados de Lucky no se sincronizaran.

## [v0.5.6.1](/es/news/v0.5.6.1)

22 de octubre de 2026 · Corrige que las reglas del cortafuegos escritas por la imagen Docker hicieran fallar un nft antiguo en el anfitrión.

## [v0.5.6](/es/news/v0.5.6)

22 de octubre de 2026 · Añade prevención de intrusiones: reglas de registros al estilo fail2ban, puertos trampa y detección de escaneos, con bloqueos sincronizados en nftables.

## [v0.5.5.2](/es/news/v0.5.5.2)

22 de octubre de 2026 · Corrige que otros usuarios locales pudieran leer archivos sensibles del directorio de configuración en fnOS y sistemas de archivos similares.

## [v0.5.5.1](/es/news/v0.5.5.1)

21 de octubre de 2026 · Los registros de ejecución se escriben en disco y se conservan tras reinicios y actualizaciones.

## [v0.5.5](/es/news/v0.5.5)

21 de octubre de 2026 · Importación de configuraciones de nginx, despliegue automático de certificados en otros hosts y contenedores, subidas grandes y WebDAV en el WAF, listas de IP suscritas, y el autodiagnóstico comprueba ahora la cobertura de certificados y los conflictos de frp.

## [v0.5.4](/es/news/v0.5.4)

21 de octubre de 2026 · Actualización en línea para las instalaciones binarias en Linux, de modo que ya no hay que recrear los contenedores LXC de PVE; nuevos paquetes para OpenWrt (.ipk / .apk).

## [v0.5.3](/es/news/v0.5.3)

21 de octubre de 2026 · Aplicación nativa para fnOS que se integra en la pasarela unificada de fnOS e inicia la sesión de los administradores de fnOS con su sesión de fnOS; los módulos se pueden activar o desactivar.

## [v0.5.2](/es/news/v0.5.2)

20 de octubre de 2026 · El enrutamiento SNI permite que varios servicios compartan el puerto 443, Servicios web puede sustituir a nginx, los usuarios compartidos añaden TOTP e inicio de sesión único, y una comparativa de rendimiento con haproxy + nginx.

## [v0.5.0](/es/news/v0.5.0)

19 de octubre de 2026 · Registro de auditoría, historial de configuración y reversión, passkey, cuentas de solo lectura, ACME HTTP-01, HTTP/3, protocolo PROXY, métricas globales de Prometheus, autodiagnóstico de red y versiones firmadas.

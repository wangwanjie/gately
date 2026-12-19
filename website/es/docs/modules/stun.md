# Traversal STUN

Cuando tu operador no ofrece un puerto público fijo, el traversal STUN usa la perforación de NAT para obtener una dirección y un puerto públicos mapeados, de modo que los servicios de tu red local sean accesibles desde Internet.

## Capacidades

- Traversal TCP / UDP con mantenimiento de la conexión;
- UPnP / NAT-PMP crea automáticamente mapeos de puertos en el router;
- El reenvío integrado envía el puerto público obtenido mediante el traversal directamente a un destino de la red local;
- Webhooks y scripts se disparan cuando cambia la dirección o el puerto públicos, y puedes usarlos para actualizar el DNS, avisar a los clientes, etc.; el webhook puede enviarse a través de un proxy (el proxy global de actualizaciones o uno personalizado).
- El webhook y el script de la regla y el webhook global tienen **Enviar prueba** / **Ejecutar prueba**: se ejecutan una vez con lo que está rellenado ahora (sin necesidad de guardar) y muestran los valores de las variables, la solicitud y respuesta reales o el código de salida y la salida del script; si la regla ya tiene dirección pública las variables la usan, si no se usa una dirección de ejemplo marcada como tal.
- Control de acceso por IP de origen (lista de permitidos / de bloqueo) para el reenvío integrado.

## Uso junto con otros módulos

El puerto público obtenido con STUN suele cambiar. Combínalo con:

- [DNS dinámico](/es/docs/modules/ddns) o un webhook / script para sincronizar la nueva dirección con tus registros DNS; los valores de registro del DNS dinámico también pueden usar `{STUN_nombre de regla_PORT}` y variables similares, que se sincronizan en cuanto cambia la dirección de la regla, consulta [Variables del valor del registro](/es/docs/modules/ddns#record-vars);
- [Servicios web](/es/docs/modules/web) para ofrecer un punto de entrada HTTPS.
- Los sitios de redirección de los Servicios web pueden referenciar la dirección pública actual de la regla con variables como `{STUN_NombreRegla_PORT}` y seguir el puerto nuevo automáticamente cuando cambia; consulta [Variables de redirección](/es/docs/modules/web#redirect-vars).

## Limitaciones y NAT de varios niveles

- **NAT de operador (CGNAT)**: cuando el WAN del router recibe una dirección interna como `100.64.0.0/10`, la traversía depende del tipo de NAT del operador. Con cono completo (cualquier dirección externa llega al puerto mapeado) funciona; con NAT de puerto restringido o simétrico no, y en ese caso usa [Tailscale, frp o Cloudflare Tunnel](/es/docs/modules/tunnels).
- **UPnP detrás de varios NAT**: con UPnP / NAT-PMP activado, Gately mapea en el router el puerto del túnel a este equipo. Si la dirección externa del router difiere de la dirección pública que obtiene STUN, hay otro NAT por fuera y el puerto público pertenece a ese NAT exterior, así que Gately conserva solo el mapeo del puerto del túnel y deja de añadir un mapeo para el puerto público.
- **Fija el puerto local y permítelo en el cortafuegos**: si dejas vacío el puerto local, se elige al azar en cada arranque. Si el equipo usa un cortafuegos (por ejemplo el cortafuegos del sistema de fnOS), fija el puerto local de la regla y permítelo en el cortafuegos (puedes reservar un rango de puertos para las reglas STUN); si no, el cortafuegos descarta las conexiones entrantes y la dirección no es accesible. En la app nativa de fnOS puedes activar la apertura automática del cortafuegos.
- **TCP y el NAT de cono del router**: en algunos routers «NAT1 / cono completo» solo se aplica a UDP y en TCP se reescribe el puerto de origen al salir. Las reglas TCP necesitan UPnP o un mapeo del puerto del túnel a este equipo en el router.

## Abrir puerto en el cortafuegos {#auto-firewall}

Con «Abrir puerto en el cortafuegos» activado en una regla, Gately permite el puerto del canal en el cortafuegos de este equipo (y el puerto interno de UPnP / NAT-PMP si se indica) y elimina el permiso cuando la regla se detiene o se borra. Sirve cuando Gately se ejecuta en un router como OpenWrt o en un equipo Linux con cortafuegos activo. Solo Linux.

- nftables: se inserta una regla de permiso al principio de cada cadena de filtrado en el hook input (por ejemplo, OpenWrt fw4);
- iptables: se inserta una regla de permiso al principio de la cadena INPUT de la tabla filter (por ejemplo, OpenWrt fw3 y ufw);
- firewalld: se usa `firewall-cmd` para permitir en tiempo de ejecución (reglas enriquecidas en la zona predeterminada y las zonas activas), consulta [Servicios web · Abrir puerto en el cortafuegos](/es/docs/modules/web#auto-firewall);
- las reglas llevan el comentario `gately-open:`; recargar el cortafuegos las borra, y Gately comprueba cada 30 segundos y las vuelve a añadir;
- los kernels sin nf_tables (como Synology DSM) usan iptables (legacy): las reglas van en una cadena filter propia de Gately (que empieza por `GTLY_OPEN_`) y la primera regla de INPUT salta a ella; si el cortafuegos del sistema pone sus reglas delante, el salto vuelve al primer puesto en menos de 30 segundos. La imagen Docker incluye iptables (legacy);
- en Docker hacen falta la red host y `cap_add: NET_ADMIN`; la tarjeta de la regla muestra el resultado o el motivo del fallo;
- App nativa de fnOS (fpk): la apertura automática escribe el puerto del canal en el cortafuegos del sistema de fnOS y recarga sus reglas (unos 3 segundos), y lo retira al detener o eliminar la regla; Gately en Docker no ve el cortafuegos del sistema de fnOS, así que hay que permitir el puerto a mano en los ajustes del sistema.

## Control de acceso por IP de origen

Con el reenvío integrado, cada regla puede usar una lista de permitidos o de bloqueo que decide por IP de origen si el tráfico se reenvía al destino. Las listas y las listas de IP suscritas funcionan igual que en [Reenvío de puertos](/es/docs/modules/portforward#control-de-acceso-por-ip-de-origen), y los bloqueos de Prevención de intrusiones también tienen prioridad. La lista solo afecta al reenvío; las consultas STUN y la comprobación del canal no cambian. Editar la lista no repite la travesía, así que el puerto público se mantiene. UDP se comprueba por paquete. Sin el reenvío integrado, las conexiones externas no pasan por Gately y la lista no tiene efecto. También se puede elegir «Requerir llamada»: solo se reenvía el tráfico de los orígenes que han llamado con éxito con fwknop; véase [Port Knocking](/es/docs/modules/knock#gately-entries). Cada regla también puede tener una **Lista de denegación prioritaria** (`ipDenyList` / `ipDenySets`) que funciona con independencia del modo de lista de permitidos o bloqueados: un origen que coincide se rechaza siempre, se comprueba antes de ambas listas, y una dirección que también esté en la lista de permitidos se rechaza igualmente. Admite IP o subredes manuales y listas suscritas, para configuraciones de denegar primero, como suscribirse a una lista de IP maliciosas y admitir solo tus propias subredes.

## Consejo de despliegue

STUN necesita escuchar directamente en puertos del host. En despliegues con Docker se recomienda `--network host`.

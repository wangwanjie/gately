# DNS dinámico (DDNS)

La IP pública de una conexión de banda ancha doméstica cambia con el tiempo. El DDNS actualiza automáticamente tus registros DNS tras un cambio de IP, de modo que tu dominio siempre apunte a tu dirección actual.

## Proveedores compatibles

Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod, Huawei Cloud, GoDaddy, Porkbun, dynv6, DuckDNS, Amazon Route 53, OVHcloud, Gandi, NS1, Bunny DNS, Namecheap, DynDNS2, Tencent Cloud EdgeOne, Alibaba Cloud ESA, Baidu AI Cloud, Volcano Engine, DNS.LA, Rainyun, Now.cn, Eranet, Tnet.hk, HiPM DNSMgr, Vercel, NameSilo, Dynadot, Spaceship, Name.com, Gcore, ClouDNS, deSEC y una devolución de llamada personalizada (para proveedores que no están integrados o para endpoints autoalojados).

| Proveedor | Credenciales | Válido para la validación DNS de certificados |
| --- | --- | --- |
| DuckDNS | Token | Sí |
| Amazon Route 53 | Access Key ID / Secret Access Key, ID de zona alojada opcional | Sí |
| OVHcloud | Application Key / Secret y Consumer Key, endpoint ovh-eu / ovh-ca / ovh-us | Sí |
| Gandi | Personal Access Token | Sí |
| NS1 | API Key | Sí |
| Bunny DNS | Account API Key | Sí |
| Tencent Cloud EdgeOne | SecretId / SecretKey | Sí |
| Alibaba Cloud ESA | AccessKey ID / AccessKey Secret | Sí |
| Baidu AI Cloud | AccessKey ID / SecretAccessKey | Sí |
| Volcano Engine | Access Key ID / Secret Access Key | Sí |
| DNS.LA | APIID / APISecret | Sí |
| Rainyun | API Key | Sí |
| Now.cn | AccessInstanceID / AccessKeySecret | Sí |
| Eranet | AccessInstanceID / AccessKeySecret | Sí |
| Tnet.hk | AccessInstanceID / AccessKeySecret | Sí |
| HiPM DNSMgr | Base URL / API Token | Sí |
| Vercel | Access Token | Sí |
| NameSilo | API Key | Sí |
| Dynadot | Contraseña de Dynamic DNS | No |
| Spaceship | API Key / API Secret | Sí |
| Name.com | Username / API Token | Sí |
| Gcore | Permanent API Token | Sí |
| ClouDNS | Auth ID / Auth Password | Sí |
| deSEC | API Token | Sí |
| Namecheap | Contraseña de Dynamic DNS del dominio (solo registros A) | No |
| DynDNS2 | Usuario, contraseña y URL de actualización; para No-IP, Dynu y otros servicios compatibles con el protocolo dyndns2 | No |

## Credenciales guardadas {#saved-credentials}

Guarda una vez las credenciales de un proveedor DNS y reutilízalas en tareas DDNS, certificados y Sitio rápido. Añádelas en «Más → Credenciales DNS» de la página DNS dinámico o en «Credenciales DNS» de la página Certificados SSL, con un nombre, el proveedor y las credenciales API.

- Al editar una tarea DDNS o un certificado, elige «Credencial guardada» en «Credencial» y selecciona una; el proveedor sigue a la credencial elegida. «Escribir a mano» mantiene los campos en el formulario, como antes.
- Cuando hay credenciales, las nuevas tareas, certificados y Sitio rápido preseleccionan la primera utilizable. Los certificados y Sitio rápido solo muestran proveedores con validación DNS.
- En modo manual, «Guardar como credencial» guarda lo introducido (incluido un secreto ya guardado) como credencial y cambia el formulario a ella.
- Al modificar una credencial, las tareas DDNS que la usan se resincronizan con ella de inmediato y los certificados la usan en su próxima emisión o renovación. El «Estado del proxy» de Cloudflare a nivel de tarea también se guarda en la credencial.
- La lista muestra cuántas tareas o certificados usan cada credencial. Una credencial en uso no se puede eliminar ni cambiar de proveedor.
- Las credenciales se guardan en `dnscreds.json` en el directorio de configuración y se incluyen en las copias de seguridad. Los tokens API necesitan el permiso `dnscreds` para leerlas o modificarlas; ver un secreto requiere permiso de escritura.

## TTL, estado del proxy de Cloudflare y callback personalizado {#ttl}

- **TTL**: con TTL 0, los registros nuevos reciben el valor predeterminado del proveedor (varía según el proveedor, por ejemplo 1, es decir «Automático», en Cloudflare), y las actualizaciones conservan el TTL existente o usan el predeterminado según la API del proveedor; con TTL 0, un registro cuyo valor no ha cambiado no se reescribe solo porque su TTL sea distinto en el proveedor.
- **Estado del proxy de Cloudflare**: con Cloudflare como proveedor, «Estado del proxy» en la pestaña Básico ofrece «No cambiar», «Con proxy (nube naranja)» y «Solo DNS (nube gris)». Con proxy o Solo DNS pone los registros existentes en ese estado en cada sincronización; «No cambiar» deja sin tocar el estado del proxy de los registros existentes, y los nuevos se crean sin proxy. En la pestaña Registros cada registro A, AAAA o CNAME puede ponerse además en Con proxy o Solo DNS, por encima del ajuste de la tarea; el valor predeterminado es «Según tarea». Con el proxy activo los visitantes llegan a Cloudflare y solo funcionan los puertos HTTP/HTTPS habituales; para un NAS personal lo normal es Solo DNS. Tras cambiarlo y guardar, la siguiente comprobación vuelve a sincronizar. Los registros con proxy usan siempre TTL 1 (Automático).
- **Callback personalizado**: la dirección de callback, las cabeceras y el cuerpo pueden usar las variables `{ip}`, `{domain}` (dominio completo), `{subDomain}` (registro de host), `{zone}` (dominio raíz), `{recordType}`, `{ttl}` (600 cuando el TTL es 0) y `{timestamp}` (hora Unix actual en segundos); los valores que van en la dirección se codifican como URL.

## Cómo se obtiene la IP

- **URL**: solicita una dirección de consulta de IP pública (sustitúyela por el servicio que prefieras o aloja el tuyo);
- **Interfaz de red**: lee directamente la dirección de una interfaz de red concreta, adecuado para dispositivos que tienen IP pública;
- **Comando**: ejecuta un comando y usa su salida, adecuado para configuraciones de red poco habituales;
- **Concesión DHCPv6** (solo IPv6): cuando Gately se ejecuta en un router OpenWrt, toma la dirección IPv6 actual de un dispositivo de la LAN de las concesiones DHCPv6 de odhcpd según su DUID, para crear registros AAAA de dispositivos de la LAN. Al editar la tarea, elige el dispositivo en la lista de concesiones (muestra nombre de host, DUID y dirección actual) o introduce el DUID directamente si el dispositivo está desconectado. Las concesiones se leen primero con `ubus call dhcp ipv6leases` y, si no es posible, del archivo de concesiones de odhcpd (`dhcp.odhcpd.leasefile`, por defecto `/tmp/odhcpd.leases`). Con la expresión regular de filtro vacía solo se usan direcciones públicas; para usar una ULA (`fd00::/8`) o una dirección de enlace local, selecciónala con una expresión como `^fd`. Si el dispositivo tiene varias direcciones, se prefiere la de mayor vigencia restante.

Se admiten tanto IPv4 como IPv6.

## Variables del valor del registro {#record-vars}

Los valores de registro pueden usar estas variables, que se sustituyen por los valores actuales en cada sincronización:

- `{ipv4Addr}`, `{ipv6Addr}`: las direcciones IPv4 e IPv6 que obtiene la tarea (se usan por defecto si el valor de un registro A o AAAA queda vacío);
- `{STUN_nombre de regla_PORT}`, `{STUN_nombre de regla_IP}`, `{STUN_nombre de regla_ADDR}`: puerto público, IP e IP:puerto actuales de una regla STUN; el nombre de la regla puede contener guiones bajos. Por ejemplo, un registro TXT `port={STUN_ssh_PORT}` o un registro A `{STUN_ssh_IP}`.

Cuando cambia la dirección pública de una regla STUN, las tareas que la usan se sincronizan al momento, sin esperar a la siguiente comprobación. Mientras la regla esté desactivada o aún no haya atravesado el NAT, el registro se omite en esa ronda y su estado indica el motivo. Las variables STUN también pueden usarse en el Webhook de la tarea. Si solo aparecen en el Webhook, este se llama igualmente una vez tras el cambio de dirección. Puede usarse la clave (key) de la regla en lugar de su nombre.

## Añadir registros en lote {#batch}

En la pestaña de registros del editor de tareas, pulse **Añadir en lote** e introduzca un dominio por línea:

- Un dominio completo, o solo el host (como `emby`), que se añade bajo la **zona predeterminada**;
- Los dominios completos se dividen primero por la zona predeterminada y las zonas de los registros existentes; si no, por el sufijo público (como `example.com.cn`). Compruebe la división en la vista previa;
- Tras el dominio puede ir el tipo y el valor. Sin tipo se añade un registro por cada tipo marcado (A, AAAA) con el valor `{ipv4Addr}` o `{ipv6Addr}`; una dirección IP sola se añade como A o AAAA según la dirección;
- TTL, línea y nota se aplican a todos los registros añadidos. Se ignoran las líneas vacías y las que empiezan por `#`, y se quitan `https://`, puerto y ruta pegados por error.

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

Las líneas que duplican registros existentes se omiten. Las líneas no válidas se listan con su número y deben corregirse antes de añadir. Los registros aparecen en la tabla del editor y se aplican al guardar la tarea.

## Notificaciones

Se puede llamar a un webhook cuando cambia la IP o falla una sincronización. Si la dirección de retorno no es accesible directamente, en «Proxy» del webhook se puede elegir el proxy global de actualizaciones o indicar una dirección de proxy `http://`, `https://` o `socks5://`; las peticiones HTTP del traversal STUN y de las tareas programadas tienen la misma opción.

**Enviar prueba**, bajo la pestaña Webhook, lo llama una vez con lo que está rellenado ahora (sin necesidad de guardarlo ni activarlo): IPv4 / IPv6 se obtienen de las fuentes de IP de la tarea y las variables de dominio como `{successDomains}` usan como ejemplo los registros activados de la tarea. La ventana de resultado muestra el valor de cada variable (los que aún no pueden obtenerse se marcan como «Ejemplo»), la solicitud realmente enviada (URL, cabeceras y cuerpo tras la sustitución) y la respuesta, y señala los nombres de variable mal escritos y las reglas STUN referenciadas que aún no tienen dirección pública.

La notificación de fallo de sincronización (`ddns.failed`) solo se envía tras 3 rondas fallidas consecutivas, o 2 rondas fallidas que abarquen más de 5 minutos, y solo una vez por racha de fallos; una sincronización correcta reinicia la cuenta. El registro sigue anotando todos los fallos. Las llamadas a la API del proveedor DNS que fallan con HTTP 5xx, tiempo de espera o error de conexión se reintentan en el momento hasta 2 veces con una breve espera; los 4xx no se reintentan.

## Notas {#remark}

Los registros pueden tener una nota, que se escribe en el proveedor DNS al sincronizar y se ve en la lista de registros del panel del proveedor. Si la nota del registro está vacía se usa la de la tarea; si ambas están vacías no se modifica la nota que ya exista en el proveedor. Cambiar solo la nota también lanza una sincronización. Lo que pase de 100 caracteres no se escribe (el límite del plan gratuito de Cloudflare). En Alibaba Cloud la nota admite 50 caracteres entre chino, letras inglesas, dígitos y `_ - , . ，。`; los espacios y otros símbolos se cambian por guiones bajos.

Proveedores que reciben notas: Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod (China e internacional) y Huawei Cloud. En los demás, la nota solo se guarda en Gately.

## Eliminar registros y tareas {#delete}

Al eliminar un registro (el icono de eliminar a la derecha del registro en la lista, o quitar un registro guardado en el editor y guardar) o una tarea, un diálogo de confirmación permite marcar «Eliminar también en el proveedor DNS»:

- Si se marca, primero se eliminan los registros en el proveedor y la configuración de Gately solo se borra si todos tienen éxito; si alguno falla se muestra el motivo y la configuración de Gately no cambia, así que puedes reintentar o desmarcar la opción;
- Solo se elimina el registro que sincroniza Gately: el que tiene el mismo nombre y tipo (y línea) y el valor de la última sincronización de Gately;
- No se elimina nada, y se indica el motivo, cuando Gately todavía no ha sincronizado el registro (su valor es desconocido), cuando el valor en el proveedor difiere de la última sincronización (por ejemplo, tras cambiarlo en la consola) o cuando un proveedor que gestiona conjuntos de registros (Huawei Cloud, Route 53, Gandi, NS1, GoDaddy) aún tiene otros valores en el conjunto; sincroniza una vez antes o resuélvelo en la consola del proveedor;
- Un registro que ya no existe en el proveedor cuenta como éxito;
- Si quitas un registro al editar una tarea y marcas la opción, primero se valida la configuración que se va a guardar, y si la validación falla no se eliminan los registros en el proveedor;
- DuckDNS solo puede borrar A y AAAA a la vez. Si se elimina solo uno, Gately vuelve a escribir la otra dirección justo después, así que el dominio queda sin registros durante un momento. Antes se comprueba la dirección actual en el DNS autoritativo de DuckDNS; si la red local intercepta el DNS saliente y no se puede comprobar, no se elimina nada;
- Namecheap, DynDNS2 y la devolución de llamada personalizada no tienen API de eliminación, así que la opción no aparece y el registro del proveedor se borra a mano.

El estado predeterminado de la casilla se define en Ajustes globales.

## Ajustes globales {#settings}

Los Ajustes globales del menú «Más» de la cabecera de la página contienen:

- **Activar módulo**: mientras está desactivado no se comprueba la IP ni se actualiza ningún registro DNS;
- **Eliminar también en el proveedor**: estado predeterminado de la casilla «Eliminar también en el proveedor DNS» al borrar un registro o una tarea. Está desmarcada por defecto y se puede cambiar cada vez.

## Recomendaciones

- Crea en tu proveedor DNS una clave de subcuenta limitada a la edición de registros DNS. Evita usar la clave de la cuenta principal;
- Tras crear una tarea, pulsa «Forzar sincronización» para confirmar que el registro se ha actualizado;
- Para quitar un registro que ya no necesitas, pulsa el icono de eliminar a la derecha de ese registro en la lista, sin abrir el editor; la tarea mantiene al menos un registro, y cómo eliminar también el registro en el proveedor se explica en [Eliminar registros y tareas](#delete);
- Con la lista de tareas vacía puedes empezar desde un caso común: «Cloudflare, IPv4 doméstica», «Alibaba Cloud, IPv4 + IPv6» o «DNSPod, solo IPv6»; cada uno abre un formulario de tarea ya rellenado;
- Los registros de host se guardan y se envían a los proveedores en minúsculas (también en configuraciones antiguas); los valores A / AAAA se comparan como direcciones, así que una IPv6 devuelta en forma expandida o en mayúsculas no cuenta como cambio;
- La dirección de consulta de IP pública ya no depende de ningún servicio operado por el proyecto y puedes cambiarla en una tarea en cualquier momento.

## Grupos y orden

Puede asignar a las tareas un «Grupo» (hasta 64 caracteres). La lista muestra los grupos como secciones plegables: los grupos aparecen en el orden en que surgen por primera vez, las tareas sin grupo van al final y el estado plegado se guarda en el navegador. El cuadro de búsqueda de la parte superior filtra tareas y registros: si coincide el nombre, el grupo, la nota o el proveedor de una tarea, se muestran todos sus registros; si no, solo se listan los registros cuyo dominio, tipo, grupo, nota o valor actual coincidan. Durante la búsqueda, las tarjetas de tareas y los grupos de registros plegados se despliegan automáticamente.

Pulse «Ordenar» para entrar en el modo de orden. Use las flechas para subir o bajar las tareas o mover grupos enteros. Marque varias y arrastre cualquiera de ellas para moverlas juntas; al soltarlas sobre un elemento o el encabezado de otro grupo pasan a ese grupo. La barra de herramientas mueve de una vez los elementos marcados a un grupo, o los saca de su grupo si deja el nombre vacío. El orden y los grupos solo afectan a la lista, y al cambiarlos las tareas no se reinician.

Pase el ratón por el encabezado de un grupo y pulse el lápiz para renombrarlo: todos sus elementos pasan al nuevo nombre y conservan su posición y orden. Si elige un nombre ya usado, tras confirmar se fusionan los dos grupos.

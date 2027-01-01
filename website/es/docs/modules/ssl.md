# Certificados SSL

Emite y renueva certificados automáticamente para que los usen los [Servicios web](/es/docs/modules/web), o expórtalos a otro software.

Cuando varios certificados cubren el mismo dominio, se usa el que vence más tarde; el orden y los grupos de la lista de certificados solo afectan a cómo se muestra.

## Capacidades

- Emisión y renovación automáticas con **ACME DNS-01**, reutilizando los proveedores DNS de [DNS dinámico](/es/docs/modules/ddns), sin necesidad de abrir los puertos 80 / 443;
- **ACME HTTP-01**: no necesita proveedor DNS, pero el puerto 80 de cada dominio debe ser accesible desde Internet; no admite comodines;
- Certificados comodín y EAB (por ejemplo, ZeroSSL);
- **Certificados de corta duración y para direcciones IP**: con el perfil de corta duración de Let's Encrypt (validez de unos 6 días) se pueden emitir certificados para direcciones IP públicas;
- Subida de un certificado existente o lectura desde archivos;
- **Certificados del sistema fnOS**: usar un certificado solicitado o importado en fnOS y seguir sus renovaciones;
- Exportación a un directorio: cuando cambia un certificado, los archivos se escriben en el directorio indicado y se ejecuta un script, para que otros servicios puedan recargarlo;
- Despliegue automático: cuando cambia un certificado, se copia a varios directorios locales, se envía por SSH a otros hosts y se ejecuta un comando, o se reinician los contenedores Docker que lo usan.

## Certificados del sistema fnOS {#fnos}

Cuando Gately se ejecuta en fnOS, elija «Certificado del sistema fnOS» como origen y seleccione un certificado de Ajustes → Seguridad → Certificados de fnOS. fnOS registra sus certificados en `/usr/trim/etc/network_cert_all.conf` y guarda cada renovación en un directorio nuevo, así que Gately busca los archivos actuales por dominio cada 30 minutos, carga el certificado cuando cambia y ejecuta la asignación y el despliegue automático como siempre. Si fnOS registra la cadena completa (fullchain), se usa esa.

- **Aplicación de fnOS (fpk)**: se ejecuta como root y lee los archivos directamente, sin verse afectada por las ACL que fnOS activa por defecto; no requiere más configuración;
- **Docker**: monte ambas rutas en solo lectura en las mismas rutas del contenedor, por ejemplo añada `/usr/trim/etc/network_cert_all.conf:/usr/trim/etc/network_cert_all.conf:ro` y `/usr/trim/var/trim_connect/ssls:/usr/trim/var/trim_connect/ssls:ro` a `volumes` en compose. Los archivos pertenecen a root con modo 0660, por lo que el contenedor debe ejecutarse como root (lo predeterminado en la imagen oficial).

La opción no aparece si Gately no está en fnOS o los archivos no están montados. Si el certificado se elimina en fnOS, Gately conserva el último certificado cargado y muestra el error en su estado.

## Obtener desde URL {#url}

Pensado para equipos secundarios que toman los certificados de un servidor ascendente que los emite de forma centralizada: elige **Obtener desde URL** como origen e introduce las URL de descarga del certificado y de la clave privada. Gately las descarga cada 30 minutos y solo sustituye el certificado local si la clave coincide y no ha caducado; después se ejecutan como siempre la asignación de certificados y el despliegue automático. Mientras el servidor ascendente esté sin conexión se sigue usando el certificado actual y el estado muestra el error. Puede ser otro Gately (URL como `https://ascendente/api/ssl/certs/<clave>/download?type=pem` y `?type=key`, con la cabecera `Authorization: Bearer <token de API>`; como la descarga incluye la clave privada, el token necesita permiso de escritura en el módulo de certificados), WebDAV o un enlace de descarga de OpenList (los parámetros de firma van en la URL). Una cabecera por línea; se ocultan tras guardar. También puede fijarse un proxy de salida solo para la descarga.

Las cabeceras de la solicitud y las contraseñas de la URL solo se envían al host que indicaste: se quitan cuando una redirección va a otro host y no se siguen redirecciones de https a http. Con cabeceras o contraseña, `http://` solo se admite para direcciones de la red local (loopback, IP privadas y nombres locales como `.lan` o `.local`); los hosts públicos necesitan `https://`. Tras cambiar el esquema o el host de una URL de descarga, vuelve a introducir las cabeceras.

## Validación DNS-01

Elige DNS-01 en el «Método» del certificado y selecciona un proveedor de DNS. Durante la emisión, Gately añade el registro TXT `_acme-challenge` mediante la API del proveedor y lo elimina al terminar la validación.

Las credenciales del proveedor DNS pueden ser una [credencial guardada](./ddns#saved-credentials): varios certificados y tareas DDNS comparten una, y los cambios se aplican en la siguiente emisión.

El «Dominio raíz» es la zona DNS que contiene el registro. Si se deja vacío, Gately busca la zona autoritativa del registro de validación con una consulta SOA, de modo que se detectan correctamente un subdominio delegado a otro proveedor de DNS (por ejemplo, `web.example.com` alojado aparte de `example.com`) y los sufijos de varios niveles como `example.com.cn`. Si la consulta falla, la zona se deduce del nombre de dominio y el motivo queda registrado en el log. También puedes indicar el dominio raíz manualmente, por ejemplo `web.example.com`.

DuckDNS guarda un solo registro TXT por dominio y cada valor nuevo sustituye al anterior. Cuando un certificado incluye varios nombres (por ejemplo `example.duckdns.org` y `*.example.duckdns.org`), Gately los valida uno a uno y espera 60 segundos entre ellos para que caduque el valor en caché, por lo que la emisión tarda más. Deja vacío «Dominio raíz».

Cuando `_acme-challenge` tiene un CNAME, Gately lo sigue por defecto y escribe el registro TXT en el nombre al que apunta, para poder delegar la validación a otro dominio. Un CNAME que proviene de un registro comodín (por ejemplo `*.example.com` apuntando a `example.com`) se detecta automáticamente: es solo un efecto secundario del comodín, así que Gately no lo sigue, escribe el TXT en `_acme-challenge.example.com` y lo indica en el registro. Para escribir siempre en `_acme-challenge`, marque «No seguir el CNAME de _acme-challenge» en «CNAME».

## Red de emisión

La opción «Red» del certificado limita la red de salida usada durante la emisión: «Automática» deja la elección al sistema, y «Solo IPv4» o «Solo IPv6» hace que el acceso a la CA, las llamadas a la API del proveedor DNS y la comprobación de propagación del registro TXT usen únicamente esa familia de direcciones. Si el host tiene dirección IPv6 pero IPv6 no funciona realmente, la comprobación de propagación en modo automático puede agotar el tiempo de espera al consultar los servidores DNS autoritativos; en ese caso, elige «Solo IPv4».

## Validación HTTP-01

Elige HTTP-01 en el «Método» del certificado. Durante la emisión, la CA accede a `http://<dominio>/.well-known/acme-challenge/<token>`:

- Si un [servicio web](/es/docs/modules/web) ya escucha en el puerto 80, responde él directamente sin afectar a los sitios existentes;
- Si el puerto 80 está libre, Gately escucha temporalmente en él durante la emisión y lo cierra en cuanto termina;
- Si el router reenvía el puerto público 80 a otro puerto de este equipo, indica ese puerto en «Puerto temporal».

Muchas conexiones domésticas (por ejemplo, en China continental) bloquean el puerto 80 entrante; en ese caso, usa DNS-01.

## Certificados de corta duración y para direcciones IP

«Perfil de certificado» corresponde al profile de ACME:

- **Predeterminado**: lo decide la CA; en Let's Encrypt son 90 días;
- **Corta duración (certificado IP)**: el perfil `shortlived` de Let's Encrypt, con una validez de unos 6 días. Gately lo renueva automáticamente antes de que caduque según «Horas de antelación para certificados de corta duración» en «Ajustes de renovación» (24 horas por defecto) y, si falla, lo reintenta cada hora;
- También puedes escribir otro nombre de perfil que admita la CA.

Para solicitar un certificado de dirección IP, escribe una dirección IP pública (IPv4 o IPv6, por ejemplo `203.0.113.10` o `2001:db8::1`) entre los dominios; un mismo certificado puede incluir direcciones IP y dominios. Requisitos:

- Usar Let's Encrypt y elegir el perfil de corta duración y HTTP-01 en «Método». La CA accede a `http://<IP>/.well-known/acme-challenge/<token>`, así que el puerto 80 de esa IP debe ser accesible desde Internet. Al escribir una IP, el editor muestra un aviso: basta con pulsar «Configurar automáticamente»;
- Las direcciones privadas, las de loopback y `100.64.0.0/10` no pueden superar la validación de una CA pública; una CA personalizada (como un servidor ACME propio en la red local) no tiene estas restricciones;
- ZeroSSL y Google Trust Services no emiten certificados de dirección IP por ACME.

Al acceder por HTTPS mediante una dirección IP, el navegador no envía nombre de dominio (SNI), así que Gately elige el certificado IP que corresponde a la dirección local de la conexión; tras NAT o reenvío de puertos, cuando la dirección local difiere de la IP pública del certificado, se usa el certificado IP que vence más tarde.

Al cambiar el perfil de un certificado ya emitido entre predeterminado y corta duración, se vuelve a emitir de inmediato con el nuevo perfil. En los certificados de corta duración, el aviso de caducidad solo se envía cuando el tiempo restante baja de la mitad de las horas de antelación, lo que indica que la renovación ha fallado varias veces.

## Mapeo de certificados

Cuando un certificado está activado, Gately escribe `.crt`, `.key`, `.pem` y `_issuerCertificate.crt` en el directorio de mapeo y ejecuta el script de cambio.

Un certificado tiene dos nombres, ambos opcionales. El **nombre visible** admite cualquier carácter (hasta 64) y se muestra en la lista de certificados, los registros y las notificaciones. El **nombre de archivo** solo admite letras, números y `. _ - * @` y se usa al escribir en un directorio o desplegar. Sin nombre visible se muestra el nombre de archivo. El mapeo de certificados requiere un nombre de archivo.

**Ejecutar prueba**, bajo el directorio de mapeo, ejecuta el script una vez con las mismas variables de entorno que tras actualizar los archivos del certificado (`$certName`, `$certDir`, `$certFile`, `$keyFile` y sus formas en mayúsculas con prefijo `GATELY_`) y muestra el código de salida y la salida, sin guardar antes; mientras los archivos del certificado aún no se han escrito en el directorio, `$certFile` y `$keyFile` se marcan como ejemplo. El script se ejecuta de verdad, por lo que pide confirmación.

## Despliegue automático

En el «Despliegue automático» del certificado puedes añadir varios destinos de despliegue, que se ejecutan automáticamente cada vez que el certificado se emite, se renueva o se actualiza:

- **Copiar a directorio local**: escribe el certificado en un directorio de esta máquina y ejecuta allí el comando "Ejecutar tras copiar". Puedes añadir varios directorios, cada uno con un comando distinto. Si los archivos de un directorio se borran o cambian, la siguiente comprobación los vuelve a copiar. Si Gately se ejecuta en Docker, el directorio y el comando están dentro del contenedor;
- **Subir a host SSH**: elige una conexión SSH ya existente en el [Terminal web](/es/docs/modules/terminal) y se reutilizan su dirección, su método de autenticación y su proxy. Los archivos del certificado (`<archivo>.crt`, `.key`, `.pem` y `_issuerCertificate.crt`, igual que en el mapeo de certificados, por lo que el nombre de archivo es obligatorio) se escriben en el «Directorio remoto» y después se ejecuta en el host remoto el comando de «Ejecutar tras subir», por ejemplo `systemctl reload nginx`; el comando puede usar `$certName`, `$certDir`, `$certFile` y `$keyFile`. Cada archivo se escribe primero en un archivo temporal con los permisos ya ajustados y luego se renombra para sustituir al anterior; la clave privada queda con permisos 0600;
- **Reiniciar contenedores locales**: cuando cambia el certificado, los contenedores Docker elegidos se reinician uno tras otro; útil para servicios en contenedores que montan el directorio de mapeo y necesitan reiniciarse para cargar el certificado nuevo.
- **Escribir en un punto de montaje de almacenamiento**: escribe el certificado en un punto de Almacenamiento (directorio local, WebDAV, etc.). El directorio es relativo al punto de montaje y se crea si no existe. Sirve para sincronizar certificados entre varias instancias de Gately: despliegue en WebDAV desde la instancia que obtiene el certificado y léalo del mismo almacenamiento en las demás. La clave privada se escribe en texto plano, así que confirme que el almacenamiento y las cuentas con acceso son de confianza y use WebDAV sobre HTTPS.

"Copiar a directorio local" y "Subir a host SSH" admiten nombres de archivo para el certificado (cadena completa) y la clave privada, como `fullchain.pem` y `privkey.pem`. Con ambos indicados solo se escriben esos dos archivos y el nombre de archivo del certificado puede quedar vacío; si se dejan vacíos se usan los nombres del mapeo de certificados. `$certFile` y `$keyFile` apuntan a los archivos realmente escritos.

El despliegue automático nunca confía en un host desconocido: la conexión SSH elegida debe haberse abierto una vez desde el Terminal web para registrar la clave del host antes de que se envíe nada. Si un despliegue falla, se reintenta cada hora y se emite el evento «Certificado: despliegue fallido», al que puedes suscribirte en el [Centro de notificaciones](/es/docs/modules/notify). El botón «Desplegar ahora» de la tarjeta del certificado ignora el intervalo de reintento, despliega de inmediato en todos los destinos activados y muestra el resultado de cada uno.

Al editar un certificado, los despliegues cuyos ajustes de destino no han cambiado no se repiten; si cambias el directorio remoto, el comando o los contenedores, se vuelve a desplegar una vez.

## Impacto antes de eliminar o desactivar un certificado {#impact}

Antes de eliminar o desactivar un certificado (el módulo de servicio web debe estar activado), el cuadro de confirmación enumera los dominios de sitios que obtienen HTTPS de este certificado y el certificado que usará el handshake en su lugar cuando desaparezca. Los dominios sin certificado de sustitución aparecen marcados y dejarán de poder establecer conexiones HTTPS. El certificado de sustitución se calcula con las mismas reglas que el handshake: gana el dominio exacto, después el certificado comodín del nivel superior y, cuando varios certificados cubren el mismo dominio, se elige el que caduca más tarde. Al desactivar, el cuadro aparece solo si hay referencias. Las referencias se comprueban una vez más al confirmar; si la configuración cambió entretanto, la lista se actualiza y se pide una segunda confirmación. El endpoint es `GET /api/webservice/cert-impact?cert=<clave del certificado>`.

## Nota de seguridad

Las claves privadas se guardan en `ssl.json` dentro del directorio de configuración. Guarda ese archivo con cuidado y, si lo pones bajo control de versiones, asegúrate de que el repositorio sea privado.

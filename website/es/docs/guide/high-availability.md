# Alta disponibilidad

Gately no incluye funciones de clúster. Para evitar un punto único de fallo puedes usar dos Gately con [keepalived](https://www.keepalived.org/) en modo activo/pasivo: keepalived mueve una IP virtual (VIP) entre las dos máquinas y el mapeo de puertos del router o el DNS apunta a esa VIP. Si el nodo principal falla, la VIP pasa al nodo de respaldo en unos segundos. También puedes sustituir keepalived por un balanceador de carga que ya tengas (HAProxy, balanceadores de proveedores de nube, etc.).

La solución consta de tres partes:

1. **Comprobación de salud**: `/api/health` indica a keepalived o al balanceador si esta máquina puede seguir dando servicio.
2. **Sincronización de la configuración**: el nodo principal copia periódicamente al de respaldo la configuración compartida (sitios, reenvío de puertos, etc.), y el nodo de respaldo la aplica al reiniciarse mediante la [configuración declarativa](/es/docs/guide/configuration#apply).
3. **Certificados**: el nodo de respaldo [obtiene los certificados](/es/docs/modules/ssl#url) del principal; solo el principal los emite y renueva.

## Comprobación de salud {#health}

`GET /api/health` no requiere inicio de sesión. Si esta máquina funciona con normalidad devuelve 200 y `{"status":"ok"}`; en caso contrario, 503 y `{"status":"unavailable"}`. La respuesta no contiene más información.

- Por defecto comprueba el servicio web, el reenvío de puertos y el enrutamiento por protocolo (los módulos desactivados se omiten); si algún módulo no consigue iniciar un listener (puerto ocupado, certificado no válido, etc.) se considera no disponible, igual que el estado en rojo de la página de resumen.
- `?modules=webservice,portforward` comprueba solo los módulos indicados; si alguno está desactivado o no existe, el resultado es no disponible. Con `?modules=` vacío solo se comprueba que el proceso y la interfaz de administración respondan. Sin iniciar sesión solo se admiten `webservice`, `portforward` y `protoroute`, y los demás módulos devuelven 400; con cualquier token de API válido o una sesión iniciada se puede indicar cualquier módulo (por ejemplo `?modules=webservice,frp`).
- La API usa el puerto de administración, por lo que los bloqueos, el acceso solo desde la red local y el puerto de administración oculto se aplican igual. Si has definido una [«Entrada segura»](/es/docs/guide/hardening), la solicitud debe incluir un [token de API](/es/docs/reference/api) válido (`Authorization: Bearer gtl_xxxx`); se recomienda crear uno exclusivo con solo el permiso de lectura de «Métricas (Prometheus)».

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

En Docker Compose puede usarse como comprobación de salud del contenedor (la imagen incluye curl):

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker solo marca el contenedor como unhealthy y no lo reinicia automáticamente; si necesitas reinicio automático, combínalo con herramientas como autoheal.

## Pasos del despliegue

El ejemplo usa dos equipos de la red local: nodo principal `192.168.1.11`, nodo de respaldo `192.168.1.12`, VIP `192.168.1.10`, interfaz `eth0` y puerto de administración por defecto 16680.

### 1. Instalar Gately en cada máquina

Instala Gately en cada una e inicia sesión por primera vez; la cuenta de administrador, los tokens de API y los ajustes globales son independientes en cada máquina. Con Docker se recomienda `network_mode: host`, o al menos publicar los puertos del plano de datos (80, 443, etc.) en todas las direcciones del host.

Deja vacía la dirección de escucha del servicio web (todas las direcciones) y no introduzcas la VIP ni la IP de una máquina concreta: el nodo de respaldo debe poder escuchar aunque no tenga la VIP; de lo contrario la comprobación de salud quedará siempre en no disponible. En los backends de los sitios usa una dirección accesible desde ambas máquinas; `127.0.0.1` solo sirve si el servicio de backend existe en las dos.

### 2. Sincronización de la configuración

Modifica la configuración compartida solo en el nodo principal. El siguiente script se ejecuta en el principal, compara el contenido de los archivos y, si hay cambios, los copia al directorio de configuración declarativa del nodo de respaldo y reinicia allí Gately. El principal debe poder entrar por SSH con clave en el nodo de respaldo y ambos deben tener rsync instalado.

```bash
#!/bin/sh
# Se ejecuta en el nodo principal: sincroniza la configuración compartida con el nodo de respaldo y reinicia Gately allí si el contenido cambia
set -eu
SRC_DIR=/etc/gately                     # directorio de configuración del nodo principal
PEER=root@192.168.1.12                  # dirección SSH del nodo de respaldo
APPLY_DIR=/etc/gately-shared            # directorio de configuración declarativa del nodo de respaldo
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # en despliegues con Docker, usa docker restart gately

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c compara por contenido; -i solo muestra salida si algún archivo cambió
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

Crea antes el directorio en el nodo de respaldo: `install -d -m 700 /etc/gately-shared`. Basta con ejecutar el script cada minuto con cron o un temporizador de systemd. El nodo de respaldo se inicia con `-apply /etc/gately-shared` (en Docker, define la variable de entorno `GATELY_APPLY_DIR` y monta el directorio); en cada arranque sobrescribe los archivos del directorio de configuración con los de ese directorio y el contenido anterior queda en el historial de configuración. `APPLY_DIR` contiene claves igual que el directorio de configuración, así que mantén sus permisos en 0700.

Archivos que se sincronizan:

| Archivo | Contenido |
| --- | --- |
| `webservice.json` | Listeners, sitios, control de acceso, usuarios de sitios y paneles de navegación del servicio web; también contiene la clave de firma de la autenticación web, por lo que las sesiones de visitantes iniciadas en los sitios del nodo principal siguen siendo válidas en el de respaldo |
| `portforward.json` | Reglas de reenvío de puertos |
| `protoroute.json` | Reglas de enrutamiento por protocolo |
| `waf.json` | Instancias y reglas de WAF |

Archivos que se pueden sincronizar según necesidad: `guard.json` (reglas de protección contra intrusiones), `knock.json` (port knocking), `fileusers.json` y la configuración de los servicios de archivos, etc. Los siguientes archivos deben seguir siendo independientes en cada máquina y no se sincronizan:

- `account.json`, `tokens.json`, `gately.json`: cuenta de administrador, tokens y ajustes globales (incluido el puerto de administración); además, `-apply` ya se niega a sobrescribir los dos primeros.
- `ssl.json`: los certificados los emite el nodo principal y el de respaldo los obtiene como se describe en el siguiente paso.
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json`: tareas programadas y acciones hacia el exterior; si las dos máquinas las ejecutan a la vez se duplican, así que configúralas solo en el principal.
- Configuración de redes superpuestas como Tailscale, NetBird, EasyTier, frp y cloudflared: contiene la identidad del nodo y al copiarla las dos máquinas entrarían en conflicto.
- Datos de ejecución: registros, auditoría de visitantes, lista de bloqueos, estadísticas de tráfico, `fwopen-*.json`, etc.

Los cambios hechos en el nodo de respaldo sobre los archivos sincronizados se sobrescribirán en la siguiente sincronización; modifícalos en el principal y espera a que se sincronicen.

### 3. Certificados

El nodo principal emite y renueva los certificados como siempre; se recomienda la validación DNS-01, porque HTTP-01 exige que la VIP esté justo en el principal. En el nodo de respaldo añade, por cada certificado, un certificado con el origen «Obtener desde URL» y la dirección del principal:

```text
http://192.168.1.11:16680/api/ssl/certs/<clave>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<clave>/download?type=key
```

En las cabeceras de la solicitud indica `Authorization: Bearer <token de API del nodo principal>`; como la descarga incluye la clave privada, el token necesita permiso de escritura en el módulo de certificados. El nodo de respaldo descarga cada 30 minutos y, si el principal está sin conexión, sigue usando el certificado que ya tiene. Los sitios eligen el certificado por dominio, así que la clave del certificado no tiene por qué ser la misma en ambas máquinas. Si el nodo principal tiene activado [HTTPS en la administración](/es/docs/guide/hardening), usa la dirección `https://`; la descarga incluye la clave privada, así que usa siempre HTTPS cuando las dos máquinas no estén en una red local de confianza.

### 4. keepalived

Instala keepalived en ambas máquinas (Debian/Ubuntu: `apt install keepalived`). `/etc/keepalived/keepalived.conf` del nodo principal:

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

El nodo de respaldo usa lo mismo, cambiando `state` a `BACKUP` y `priority` a `100`. Si has definido una «Entrada segura», añade `-H 'Authorization: Bearer gtl_xxxx'` al comando curl. Sin el token, la comprobación de salud devuelve siempre 404, así que ese nodo se queda en FAULT y nunca toma la VIP.

Tras 2 fallos consecutivos de la comprobación (unos 4 segundos), el nodo principal pasa al estado FAULT y libera la VIP, y el de respaldo la asume; cuando el principal se recupera, la VIP vuelve automáticamente. Por último, haz que el mapeo de puertos del router, el DNS interno o el registro DDNS apunten a la VIP `192.168.1.10`.

### Usar un balanceador de carga

Si ya dispones de un balanceador como HAProxy no necesitas keepalived: pon los dos Gately como backends y usa la API de salud para saber si están disponibles. Ejemplo con HTTPS terminado en Gately:

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` transmite la IP real del visitante, por lo que en el listener de Gately debes activar «Aceptar protocolo PROXY» y añadir el balanceador a «Orígenes PROXY de confianza». Sin `backup`, ambas máquinas reciben tráfico a la vez; en ese caso el estado como los fallos de inicio de sesión, los bloqueos o los contadores del WAF no se comparte entre ellas, y conviene fijar las solicitudes de un mismo visitante a una sola máquina con persistencia de sesión.

## Efectos durante la conmutación

- Las conexiones establecidas (descargas, WebSocket, reenvío TCP) se cortan; al reconectar, el cliente llega al nuevo nodo.
- Las sesiones de autenticación web de los sitios siguen siendo válidas; las sesiones de la interfaz de administración son independientes en cada máquina, así que administra cada una con su propia dirección.
- Mientras el nodo de respaldo asume el servicio, las funciones configuradas solo en el principal (DDNS, emisión de certificados, tareas programadas, notificaciones) no se ejecutan y continúan con normalidad cuando el principal se recupera.
- Las contraseñas que los usuarios compartidos cambien por sí mismos en el nodo de respaldo y los Passkey que registren se guardan localmente en él, y la primera sincronización tras la recuperación del principal los sobrescribirá.
- La auditoría de visitantes, los registros y las estadísticas de tráfico se almacenan por separado en cada máquina.

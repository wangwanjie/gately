# Instalación

## Docker

Imagen: `ghcr.io/wangwanjie/gately`, publicada también en Docker Hub como `vanjayak/gately` (la misma imagen con las mismas etiquetas), disponible para amd64, arm64 y arm/v7. Si GHCR te resulta difícil de alcanzar, sustituye el nombre de la imagen de abajo por `vanjayak/gately:latest`; también funciona con los espejos de registro de Docker.

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Para gestionar Docker desde Gately, añade `-v /var/run/docker.sock:/var/run/docker.sock` al comando.

### Docker Compose

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    container_name: gately
    restart: unless-stopped
    # El reenvío de puertos, el traversal STUN y los servicios web escuchan directamente en puertos del host
    network_mode: host
    # Prevención de intrusiones escribe los bloqueos en el cortafuegos del anfitrión (elimínalo si no lo necesitas)
    cap_add:
      - NET_ADMIN
    volumes:
      # Directorio de configuración (JSON plano, se puede guardar en git; ssl.json contiene claves privadas de certificados)
      - ./data:/etc/gately
      # Gestión de Docker: quita el comentario de la línea siguiente si la necesitas
      # - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - TZ=Europe/Madrid
    # Limita el tamaño del registro del contenedor (docker logs); Docker no pone límite de forma predeterminada
    logging:
      options:
        max-size: "10m"
        max-file: "3"
```

`--cap-add NET_ADMIN` y `cap_add` permiten que [Prevención de intrusiones](/es/docs/modules/guard) escriba los bloqueos en el cortafuegos nftables del anfitrión. Puedes quitarlos; los bloqueos seguirán aplicándose a los servicios de Gately.

La imagen incluye `sh`, `bash` y `curl`, así que los scripts de notificación habituales funcionan sin cambios.

## Debian / Ubuntu (apt) {#apt}

Debian, Ubuntu y sus derivadas (amd64, arm64, armhf, riscv64) pueden instalar Gately desde el repositorio apt. Un solo comando añade el repositorio e instala Gately:

```bash
curl -fsSL https://gately.cn/apt/setup.sh | sudo sh
```

El script guarda la clave pública de firma del repositorio en `/etc/apt/keyrings/gately.gpg`, escribe `/etc/apt/sources.list.d/gately.list` y después ejecuta `apt-get install gately`. Con la variable de entorno `GATELY_NO_INSTALL=1` (`curl ... | sudo GATELY_NO_INSTALL=1 sh`) solo se añade el repositorio. También puedes añadirlo a mano:

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://gately.cn/apt/gately.gpg | sudo tee /etc/apt/keyrings/gately.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/gately.gpg] https://gately.cn/apt stable main" | sudo tee /etc/apt/sources.list.d/gately.list
sudo apt update && sudo apt install gately
```

- Tras la instalación se registra el servicio systemd `gately`, que arranca de inmediato y se inicia con el sistema; el panel de administración está en `http://<dirección del servidor>:16680`. El programa está en `/usr/bin/gately` y el directorio de configuración es `/etc/gately`; consulta el estado y los registros con `systemctl status gately` y `journalctl -u gately`;
- Actualizar: `sudo apt update && sudo apt upgrade`. Un servicio en ejecución se reinicia automáticamente, y un servicio con el inicio automático desactivado sigue desactivado. También puedes [actualizar en línea](#online-upgrade) desde la página Acerca de;
- Desinstalar: `sudo apt remove gately` detiene el servicio y elimina el programa. El directorio de configuración `/etc/gately` contiene las claves privadas de los certificados y toda la configuración, y tanto `apt remove` como `apt purge` lo conservan; ejecuta `sudo rm -rf /etc/gately` cuando ya no lo necesites;
- Si prefieres no añadir el repositorio, descarga `gately_<versión>_linux_<arquitectura>.deb` del grupo Debian / Ubuntu de la [página de descargas](/es/download) (`arm` corresponde a armhf) e instálalo con `sudo apt install ./gately_<versión>_linux_amd64.deb`;
- Si antes registraste un servicio con `gately service install`, la instalación te pide eliminar `/etc/systemd/system/gately.service`; mientras exista, ese archivo de unidad tiene prioridad y sigue ejecutando el programa de su ubicación original;
- Los entornos sin systemd, como contenedores y WSL, solo reciben el programa; ejecuta `gately -c /etc/gately` tú mismo.

El repositorio conserva solo las 3 versiones más recientes de cada arquitectura. Para volver a una versión anterior, descarga el `.deb` desde [GitHub Releases](https://github.com/wangwanjie/gately/releases) e instálalo.

## Binario

1. Descarga el archivo para tu plataforma desde la [página de descargas](/es/download): Linux (amd64 / arm64 / arm / mips / mipsle / riscv64), macOS, Windows o FreeBSD.
2. Descomprímelo y ejecuta:

```bash
./gately -c /etc/gately
```

### Inicio automático (gately service) {#service}

Tras descomprimir, mueva el binario a su ubicación definitiva (el servicio apunta a la ruta del ejecutable actual) y ejecute:

```bash
sudo ./gately service install
```

En Windows, ejecute `.\gately.exe service install` en una terminal de administrador. En Linux se registra una unidad systemd, en macOS un daemon de launchd (añada `-user` para registrar un elemento de inicio de sesión del usuario actual sin sudo) y en Windows un servicio del sistema; Gately arranca de inmediato y se reinicia tras un fallo. El directorio de configuración por defecto es `/etc/gately`, `/usr/local/etc/gately` o `%ProgramData%\Gately`; `-c` indica otro, `-listen` la dirección de escucha de la interfaz de administración y `-no-start` solo registra el servicio sin iniciarlo. Después, adminístrelo con `gately service uninstall|start|stop|restart|status`; al desinstalar se conserva el directorio de configuración.

Para personalizar el archivo de unidad, use la plantilla de systemd de abajo.

### systemd

El repositorio incluye un archivo de servicio completo, [deploy/systemd/gately.service](https://github.com/wangwanjie/gately/blob/main/deploy/systemd/gately.service), que ya concede las capacidades necesarias para escuchar en puertos bajos:

```bash
sudo install -m 0755 gately /usr/local/bin/gately
sudo install -m 0644 gately.service /etc/systemd/system/gately.service
sudo systemctl daemon-reload && sudo systemctl enable --now gately
```

### OpenWrt {#openwrt}

Cada versión incluye paquetes para OpenWrt con el binario, el script de arranque de procd y una regla que conserva tu configuración al actualizar el firmware:

- OpenWrt 24.10 y anteriores (incluidos iStoreOS y otros firmwares basados en 24.10) usan el `.ipk`, que se instala con `opkg install`;
- OpenWrt 25.12 y posteriores usan el `.apk`, que se instala con `apk add --allow-untrusted` (los paquetes no están firmados, así que `--allow-untrusted` es obligatorio).

Ejecuta `grep DISTRIB_ARCH /etc/openwrt_release` para conocer la arquitectura del dispositivo y elige el paquete en el grupo OpenWrt de la [página de descargas](/es/download):

| DISTRIB_ARCH | Paquete |
| --- | --- |
| `x86_64` | `gately_<version>_openwrt_amd64` |
| `aarch64_*` | `gately_<version>_openwrt_arm64` |
| `arm_cortex-a*_*` (ARMv7 con VFP / NEON) | `gately_<version>_openwrt_arm` |
| `mipsel_*` | `gately_<version>_openwrt_mipsle` |
| `mips_*` | `gately_<version>_openwrt_mips` |
| `riscv64_*` | `gately_<version>_openwrt_riscv64` |

```bash
cd /tmp
# OpenWrt 24.10 / iStoreOS (ejemplo con x86_64)
opkg install ./gately_<version>_openwrt_amd64.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./gately_<version>_openwrt_amd64.apk
```

- El servicio se activa en el arranque y se inicia justo después de instalar; la interfaz de administración está en `http://<dirección del router>:16680`. La configuración se guarda en `/etc/gately` y se conserva al actualizar el firmware (sysupgrade);
- Actualizar: descarga el paquete más reciente y vuelve a ejecutar `opkg install` o `apk add --allow-untrusted`; tu configuración se conserva. Si desactivaste el inicio del servicio en el arranque, seguirá desactivado tras la actualización;
- Desinstalar: `opkg remove gately` o `apk del gately`. El directorio de configuración se conserva; ejecuta `rm -rf /etc/gately` para eliminarlo también;
- Antes de instalar se comprueba la arquitectura del dispositivo. opkg cancela la instalación si la arquitectura no coincide. El apk de OpenWrt 25.12 continúa con la instalación: si ya hay un gately instalado que funciona (actualización o reinstalación), conserva el programa existente, el servicio queda como estaba y un mensaje indica que se ha conservado; en una primera instalación instala el paquete pero deja el servicio detenido, así que ejecuta `apk del gately` e instala el paquete correcto;
- Si inyectas paquetes en una imagen de firmware o instalas desde una carpeta sin conexión, deja en ella solo el paquete gately de la arquitectura del dispositivo (`luci-app-gately` sirve para todas las arquitecturas y puede ir junto a él);
- El binario ocupa unos 32 MB y necesita la misma cantidad de espacio libre (compruébalo con `df -h /overlay`), por lo que es adecuado para routers software x86, equipos ARM64 y otros dispositivos con almacenamiento amplio; los routers con 16 MB / 32 MB de flash se quedan cortos;
- El paquete arm requiere ARMv7 con coma flotante por hardware. Los dispositivos ARMv5 / ARMv6 y los núcleos sin FPU como `arm_cortex-a9` todavía no son compatibles.

También puedes desplegarlo manualmente: descarga el archivo para Linux y usa el script de arranque de procd [deploy/openwrt/gately.init](https://github.com/wangwanjie/gately/blob/main/deploy/openwrt/gately.init):

```bash
cp gately /usr/bin/gately && chmod +x /usr/bin/gately
cp gately.init /etc/init.d/gately && chmod +x /etc/init.d/gately
/etc/init.d/gately enable && /etc/init.d/gately start
```

#### Aplicación LuCI {#openwrt-luci}

Cada versión incluye además una aplicación LuCI independiente de la arquitectura, `luci-app-gately_<versión>_openwrt_all.ipk` / `.apk`. Instálala después de Gately:

```bash
# OpenWrt 24.10 / iStoreOS
opkg install ./luci-app-gately_<versión>_openwrt_all.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./luci-app-gately_<versión>_openwrt_all.apk
```

Después abre **Servicios → Gately** en LuCI para:

- ver el estado del servicio, la versión, la memoria usada y si arranca al iniciar;
- iniciar, detener y reiniciar el servicio, y activar o desactivar el inicio automático;
- abrir la interfaz de administración de Gately con un clic, con la entrada segura de la configuración global ya incluida en el enlace;
- definir el puerto de la interfaz de administración. Se guarda en `/etc/config/gately` y, si se indica, sustituye el puerto de la dirección de escucha de la configuración global de Gately (se conserva la parte de host, como una dirección de loopback o de LAN), lo que sirve cuando la interfaz no abre por un conflicto de puertos o un puerto equivocado; déjalo vacío para seguir la configuración global.
- definir la entrada de seguridad. Si se indica, sustituye la entrada de seguridad de la configuración global de Gately y los visitantes deben abrir esa ruta antes de llegar a la página de inicio de sesión; déjalo vacío para seguir la configuración global. La página muestra siempre la entrada en vigor, y la entrada cambiada dentro de Gately se guarda y surte efecto al vaciar este campo.

Todo lo demás se sigue configurando en la interfaz de administración de Gately. La aplicación sigue el idioma de LuCI y está traducida al chino simplificado y tradicional, inglés, japonés, coreano, alemán, francés, español, ruso y portugués (Brasil). Para desinstalar, quita primero `luci-app-gately` (`opkg remove luci-app-gately` o `apk del luci-app-gately`) y luego gately.

## Homebrew (macOS / Linux) {#homebrew}

En macOS (Apple silicon e Intel) y Linux (x86_64 / arm64), Gately puede instalarse con Homebrew y ejecutarse como servicio en segundo plano:

```bash
brew install vanjayak/tap/gately
brew services start gately
```

- `brew services` ejecuta Gately con tu usuario, lo inicia al iniciar sesión y lo levanta de nuevo tras un fallo. La interfaz de administración está en `http://localhost:16680`; la cuenta por defecto es `admin` con la contraseña `gately.cn`.
- El directorio de configuración es `$(brew --prefix)/var/gately` y la salida del servicio va a `$(brew --prefix)/var/log/gately.log`. Para ejecutarlo sin el servicio, usa `gately -c "$(brew --prefix)/var/gately"`.
- La fórmula instala el mismo binario que la página de versiones; la compilación de macOS está firmada con un Developer ID y notarizada por Apple.
- Para actualizar, ejecuta `brew upgrade gately` y después `brew services restart gately`; tu configuración se conserva. La actualización en línea y «Subir paquete de actualización» de la página Acerca de no se aplican a las instalaciones con Homebrew y te indican que uses brew.
- Para desinstalar, ejecuta `brew services stop gately` y `brew uninstall gately`. El directorio de configuración se conserva; elimínalo tú mismo cuando ya no lo necesites.
- En macOS un usuario normal puede escuchar en puertos como 80 y 443. En Linux, los puertos por debajo de 1024 requieren una capability; vuelve a ejecutar esto después de cada actualización:

```bash
sudo setcap cap_net_bind_service=+ep "$(readlink -f "$(brew --prefix)/opt/gately/bin/gately")"
```

Para ejecutarlo como root, registra un servicio del sistema con `sudo gately service install` (consulta [Inicio automático](#service)). El servicio apunta a `$(brew --prefix)/opt/gately/bin/gately`, que no cambia entre versiones, así que sigue funcionando tras las actualizaciones. El directorio de Homebrew pertenece a tu usuario, por lo que el comando avisa de un riesgo de escalada de privilegios; para la mayoría de los casos `brew services` es la mejor opción.

## Aplicación nativa para fnOS {#fnos}

Cada versión incluye paquetes sin conexión para fnOS: `gately_<version>_fnos_x86.fpk` (Intel / AMD) y `gately_<version>_fnos_arm.fpk` (ARM). No figuran en el Centro de aplicaciones oficial, así que debes instalarlos manualmente:

1. Descarga el `.fpk` correspondiente a la arquitectura de tu dispositivo desde la [página de descargas](/es/download#fnos);
2. En fnOS, abre «Centro de aplicaciones → Instalación manual» (el botón de la esquina inferior izquierda), elige el archivo y completa el asistente;
3. Haz clic en el icono de Gately del escritorio de fnOS para abrir la interfaz de administración.

### Funciona con la pasarela unificada de fnOS

El icono del escritorio abre la interfaz de administración a través de la pasarela unificada de fnOS en `/app/gately/` de la dirección que usas para fnOS, compartiendo el mismo punto de entrada. Funcionan tanto la dirección de la red local como tu dominio remoto de fnOS, sin necesidad de abrir ni redirigir el puerto 16680.

El acceso a través de la pasarela lo controla fnOS, y solo los administradores de fnOS pueden abrirla. La ruta de acceso segura y «Acceso solo desde la red local» se aplican únicamente al acceso directo por el puerto 16680. En la red local, `http://<dirección del NAS>:16680` sigue funcionando.

Cuando un sitio del mismo Gately actúa como proxy inverso de la interfaz de fnOS, también puedes abrir Gately desde el icono del escritorio e iniciar sesión sin ajustes adicionales. La versión v0.8.1 y anteriores se quedan en la página de inicio de sesión: activa en ellas «Reenviar las cookies de administración» en las opciones de backend de ese sitio.

### Iniciar sesión con tu sesión de administrador de fnOS

Activa «Iniciar sesión con fnOS» en «Ajustes → Acceso de administración» y los administradores que tengan la sesión iniciada en fnOS entrarán en Gately directamente desde el icono del escritorio, sin contraseña ni código de verificación en dos pasos:

- Solo los administradores de fnOS inician sesión de esta forma, como administrador de Gately; los usuarios normales de fnOS siguen introduciendo usuario y contraseña;
- Solo se aplica al acceso a través de la pasarela unificada; el acceso directo por el puerto 16680 sigue requiriendo un inicio de sesión normal;
- Tras cerrar la sesión, Gately espera a que vuelvas a entrar tú mismo: la página de inicio de sesión muestra el botón «Iniciar sesión como usuario de fnOS &lt;nombre&gt;»;
- El ajuste está desactivado por defecto y solo aparece en el paquete de fnOS.

### Notas

- La aplicación se ejecuta como `root`, de modo que puede escuchar en 80/443, gestionar Docker mediante `docker.sock` y abrir un terminal web real. Instálala solo en un NAS que controles.
- La configuración se guarda en el directorio `var` de la aplicación y se conserva al desinstalar, salvo que elijas «Eliminar todo» en el asistente de desinstalación.
- El paquete también añade el comando `/usr/local/bin/gately` para `gately ctl`, `gately mcp` y `gately reset-password`.
- El puerto 16680 se comparte con la imagen de Docker. Detén el contenedor `gately` antes de iniciar la aplicación nativa.

## Primer inicio de sesión

La interfaz de administración escucha por defecto en el puerto `16680`. El usuario predeterminado es `admin` y la contraseña predeterminada, `gately.cn`. En despliegues automatizados puedes fijar otra contraseña inicial con la variable de entorno `GATELY_INITIAL_PASSWORD`.

La contraseña predeterminada es pública. Al iniciar sesión con ella o con una contraseña poco segura, primero aparece un diálogo de cambio de contraseña que no se puede cerrar; para continuar hay que elegir una nueva que cumpla las reglas (de 10 a 72 bytes, que no sea una contraseña débil común ni contenga gately o el nombre de usuario, etc.), consulta el [Modelo de seguridad](/es/docs/guide/security). Después aparece «¿Para qué vas a usar Gately?», donde puedes elegir varios escenarios de uso (publicar servicios internos, reenvío de puertos, DNS dinámico, redes entre ubicaciones, uso compartido de archivos, entrada VPS, etc.) y mantener solo los módulos relacionados; al guardar, Gately se reinicia automáticamente una vez. Si omites el paso o eliges «Todas las funciones», se mantienen todos los módulos, y también puedes ajustarlos después en «Ajustes → Módulos». Al entrar en el resumen, la lista «Primeros pasos» de la parte superior muestra los siguientes pasos según los escenarios elegidos, por ejemplo publicar el primer sitio, activar HTTPS, añadir un dominio dinámico, activar la autenticación de dos factores o una passkey, ejecutar el autodiagnóstico de red, importar la configuración existente y configurar las notificaciones; los elementos completados se marcan automáticamente.

## Restablecer la contraseña y la autenticación de dos factores {#reset}

Si olvidas la contraseña del administrador o pierdes el autenticador (TOTP), restablécelos con un comando en el servidor donde se ejecuta Gately. El comando necesita leer y escribir el directorio de configuración, lo que equivale a tener acceso al servidor, por lo que no se puede usar a través de la red:

- `gately reset-password`: restablece la contraseña del administrador a la predeterminada, `gately.cn`; con `-p <nueva contraseña>` puedes fijar directamente una nueva;
- `gately reset-totp`: desactiva la autenticación de dos factores del administrador; puedes volver a activarla después de iniciar sesión.

Antes de ejecutarse, el comando muestra el nombre del administrador y la operación que va a realizar, y pide escribir `yes` para confirmar y evitar errores; en scripts y otros entornos no interactivos, añade `-y` para omitir la confirmación. Una instancia de Gately en ejecución aplica el cambio en pocos segundos sin reiniciarse; si no está en ejecución, se aplica en el siguiente arranque. Tras el restablecimiento se invalidan todas las sesiones iniciadas y se levantan los bloqueos por intentos fallidos; el nombre de usuario, las passkeys, las cuentas de solo lectura y el resto de la configuración no cambian.

| Tipo de instalación | Comando |
| --- | --- |
| Docker | `docker exec -it gately gately reset-password` |
| systemd / apt | `sudo gately reset-password` |
| OpenWrt / iStoreOS | `gately reset-password` |
| fnOS | `sudo gately reset-password` |
| Otros | `./gately reset-password -c <directorio de configuración>` |

Sin `-c`, el comando busca por orden en `GATELY_CONFIG_DIR`, en `data` dentro del directorio actual, en `/etc/gately` y en el directorio de configuración del paquete de fnOS, `/var/apps/gately/var/config`, y muestra el directorio que usa. Cada restablecimiento queda registrado en el registro del sistema y en el registro de auditoría.

## Actualización

### Comprobación automática de actualizaciones y avisos de seguridad {#update-check}

Por defecto, Gately consulta GitHub cada 12 horas para leer la lista de versiones de Gately y los [avisos de seguridad publicados](https://github.com/wangwanjie/gately/security/advisories), y comprueba la última versión de los programas gestionados instalados en línea (frp, túnel de Cloudflare, Tailscale, NetBird, File Browser). Todas las solicitudes son GET anónimas y no incluyen información del dispositivo, la configuración ni el uso.

- **Nueva versión**: aparece un aviso en la parte superior de la interfaz; puedes ver las novedades u omitir esa versión;
- **Actualización de seguridad**: si la versión actual está dentro del rango afectado de un aviso, o una versión más reciente incluye en sus notas una sección de correcciones de seguridad, un aviso rojo en la parte superior enumera los avisos y versiones. El aviso de seguridad solo se puede posponer 24 horas y vuelve de inmediato si aparece un problema de seguridad nuevo;
- **Notificaciones**: una versión nueva o un problema de seguridad nuevo publica el evento `system.update` / `system.security`, y una versión nueva de un programa gestionado publica `program.update`. Añade una regla con la plantilla «Actualizaciones» en [Notificaciones](/es/docs/modules/notify) para recibirlas. Cada versión y cada problema de seguridad se notifica una sola vez, también tras reiniciar.

El resultado se guarda en `update-check.json` en el directorio de configuración y, tras actualizar, se vuelve a evaluar para la nueva versión sin otra comprobación. La primera comprobación se hace unos 3 minutos después del arranque (o espera hasta que pasen 12 horas desde la última correcta) y, si falla, se reintenta al cabo de una hora; GitHub se consulta a través del proxy de actualización descrito abajo. Puedes desactivarla en la página Acerca de; entonces GitHub solo se consulta al pulsar «Buscar actualizaciones». La comprobación automática solo avisa: nunca descarga ni instala nada. El botón **Buscar actualizaciones** solo se muestra a los administradores; las cuentas de solo lectura y los tokens de API con solo permisos de lectura que llaman a la API de comprobación reciben el último resultado sin contactar con GitHub.

### Actualización en línea {#online-upgrade}

Las instalaciones binarias en Linux (systemd, contenedores LXC de PVE, OpenWrt desplegado manualmente, etc.) pueden actualizarse en línea desde la página Acerca de del panel: pulsa «Buscar actualizaciones» y, si hay una versión nueva, «Actualizar ahora». También sirve para los contenedores LXC creados en PVE a partir de la imagen OCI, sin necesidad de borrarlos y recrearlos. Gately hará lo siguiente:

1. Descargar desde GitHub el `gately_<versión>_linux_<arquitectura>.tar.gz` de esta plataforma;
2. Descargar `checksums.txt` y `checksums.txt.minisig` de la misma versión, verificar la firma con la clave pública integrada en el programa y después comprobar el SHA-256. Una firma no válida o de una clave desconocida rechaza la actualización; las versiones publicadas antes de introducir la firma no tienen archivo de firma y se actualizan con un aviso de que no están firmadas (consulta [Verificar versiones](/es/docs/guide/verify));
3. Probar el nuevo binario con `-version` para confirmar que se ejecuta en esta máquina;
4. Reemplazar el ejecutable y reiniciar con los mismos argumentos, conservando la versión anterior como `gately.old` en el mismo directorio.

Todo ocurre en un cuadro de diálogo: primero muestra las notas de la versión y, al empezar, el paso actual, el progreso y la velocidad de descarga. Hasta que se reemplaza el binario (obtención, descarga y verificación) puedes pulsar «Cancelar actualización» en cualquier momento, sin que el binario actual cambie.

Si cuesta acceder a GitHub, configura un **proxy de actualización** en la página Acerca de. Admite `http://`, `https://` y `socks5://`, y tanto la búsqueda como la descarga pasan por él. Si está vacío, Gately conecta directamente y sigue respetando la variable de entorno `HTTPS_PROXY`.

Sin acceso a internet, descarga el tar.gz desde la [página de descargas](/es/download) y pulsa «Subir paquete de actualización» en la página Acerca de. Se acepta cualquier versión, así que también sirve para volver a una anterior.

Gately instalado desde el paquete `.ipk` / `.apk` de OpenWrt también se actualiza en línea: descarga `gately_<versión>_openwrt_<arquitectura>.ipk` o `.apk`, verifica la firma y el SHA-256 igual que arriba y entrega el paquete a `opkg install` o `apk add --allow-untrusted`. El script del paquete reinicia el servicio, la versión registrada por el gestor de paquetes sigue siendo correcta y la configuración se conserva. Estas instalaciones no tienen «Subir paquete de actualización»; sin conexión, descarga el paquete y instálalo con el gestor de paquetes.

Gately instalado desde un paquete deb ([repositorio apt](#apt) o un `.deb` descargado) también se actualiza en línea: descarga `gately_<versión>_linux_<arquitectura>.deb`, verifica la firma y el SHA-256 igual que arriba y entrega el paquete a `dpkg -i`. El servicio se reinicia automáticamente tras la instalación, la versión registrada por apt coincide con la que se ejecuta y la configuración se conserva. Estas instalaciones tampoco tienen «Subir paquete de actualización»; sin conexión, descarga el `.deb` e instálalo con `sudo apt install ./<nombre del archivo>`.

Las [compilaciones personalizadas](/es/docs/modules/#custom-build) no ofrecen actualización en línea: esta descarga la edición completa y volvería a instalar los módulos que quitaste. Cuando salga una versión nueva, vuelve a generarla en [build.gately.cn](https://build.gately.cn) con las mismas opciones (el enlace de la página Acerca de ya las incluye) y sube el paquete de actualización; con una imagen Docker personalizada, basta con descargar la nueva etiqueta.

La actualización en línea solo se ejecuta cuando un administrador la inicia; Gately nunca descarga ni instala versiones por su cuenta. Si la nueva versión no arranca, vuelve atrás manualmente con la copia conservada (ejemplo con systemd):

```bash
mv /usr/local/bin/gately.old /usr/local/bin/gately
systemctl restart gately
```

Si concediste al binario permiso para puertos bajos con `setcap`, vuelve a ejecutar `setcap` tras actualizar.

### Otros despliegues

- Docker: ejecuta `docker pull` con la nueva imagen y recrea el contenedor (mantén montado el directorio de configuración);
- fnOS: instala manualmente el `.fpk` más reciente desde el Centro de aplicaciones; tu configuración se conserva;
- Debian / Ubuntu (apt): ejecuta `sudo apt update && sudo apt upgrade`; tu configuración se conserva (consulta [Debian / Ubuntu](#apt));
- Homebrew: ejecuta `brew upgrade gately` y después `brew services restart gately`; tu configuración se conserva (consulta [Homebrew](#homebrew));
- Paquetes de OpenWrt: descarga el `.ipk` / `.apk` más reciente y ejecuta `opkg install` / `apk add --allow-untrusted`; tu configuración se conserva (consulta [OpenWrt](#openwrt));
- Windows, macOS, FreeBSD: sustituye el ejecutable y reinicia el servicio.

Antes de actualizar, exporta una copia de seguridad de la configuración o guarda el directorio de configuración en git. Puedes comprobar la firma de los archivos e imágenes descargados según [Verificar versiones](/es/docs/guide/verify).

## Publicar una demostración en línea {#demo}

`gately -demo` (o `GATELY_DEMO=1`) inicia una instancia de demostración de solo lectura. No arranca ningún servicio del plano de datos y el proceso solo escucha en el puerto de administración. La página de inicio de sesión ofrece una cuenta de demostración de un clic y una franja superior avisa de que es una demostración. Para cualquier cuenta no están disponibles las escrituras, el terminal web, la gestión de Docker, el acceso a archivos, la ejecución de scripts, las actualizaciones en línea, la restauración de copias ni ninguna petición saliente, y los datos vuelven cada hora a la instantánea del arranque. Genera los datos con `go run ./tools/demo -out <directorio>`; solo usa direcciones y dominios reservados para documentación. El directorio `deploy/demo` del repositorio contiene los archivos de despliegue con Docker. Use un directorio de configuración aparte para una instancia de demostración; si ese mismo directorio se inicia después en modo normal, la cuenta `demo` que conserve la contraseña pública se elimina automáticamente.

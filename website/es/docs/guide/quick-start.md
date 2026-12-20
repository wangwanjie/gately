# Inicio rápido

Despliega, inicia sesión y crea tu primera regla en cinco minutos.

## 1. Arrancar

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Para gestionar Docker desde Gately, añade `-v /var/run/docker.sock:/var/run/docker.sock` al comando. `--cap-add NET_ADMIN` permite que Prevención de intrusiones escriba los bloqueos en el cortafuegos del anfitrión. El reenvío de puertos, STUN y los servicios web escuchan en puertos del host, por lo que se recomienda `--network host`.

Si GHCR te resulta lento, usa en su lugar `vanjayak/gately:latest` de Docker Hub; es la misma imagen.

::: tip Usuarios de fnOS
Te recomendamos instalar la aplicación nativa: se abre desde el icono del escritorio a través de la pasarela unificada de fnOS y puede iniciar la sesión de los administradores de fnOS con su sesión de fnOS. Consulta [Aplicación nativa para fnOS](/es/docs/guide/install#fnos).
:::

## 2. Iniciar sesión

Abre `http://<ip-del-dispositivo>:16680` en un navegador. El usuario es `admin` y la contraseña predeterminada es `gately.cn`. Esta contraseña es pública: al iniciar sesión aparece un diálogo de cambio de contraseña, y para continuar hay que elegir una nueva de al menos 10 caracteres y difícil de adivinar.

En una instalación nueva, tras cambiar la contraseña, Gately pregunta primero «¿Para qué vas a usar Gately?»: puedes elegir varias de «Publicar servicios internos con un dominio», «Reenvío de puertos / perforación de NAT», «DNS dinámico», «Red entre sedes», «Compartir archivos», «Punto de entrada VPS» o «Todas las funciones». Solo se mantienen los módulos de los casos elegidos, los demás se desactivan (su configuración se conserva) y Gately se reinicia una vez; puedes activarlos cuando quieras en «Ajustes → Módulos» o con «Añadir más funciones» al final de la barra lateral. «Omitir» mantiene todo activado. Las instancias actualizadas no ven este paso. La lista «Primeros pasos» de la parte superior de la vista general muestra los siguientes pasos de los casos elegidos y los marca según la configuración real; se puede contraer o cerrar.

La barra lateral de la interfaz de administración lista todas las páginas por grupos. Pulsa Ctrl+K (⌘K en macOS) o el cuadro de búsqueda de la parte superior de la barra lateral para abrir la búsqueda global: lleva por nombre a una página o a una pestaña dentro de ella, y también busca dominios de sitios, reglas de reenvío de puertos, registros DDNS y dominios de certificados. En el móvil, pulsa el icono de búsqueda de la barra superior. Con el campo vacío, el panel lista primero los favoritos y las visitas recientes: pulsa Ctrl/⌘+D o la estrella de una fila de resultado para marcar el resultado actual como favorito (hasta 30) y se conservan las 8 visitas más recientes. Ambos se guardan en el navegador por cada usuario con sesión iniciada, y las visitas recientes se pueden borrar en cualquier momento. Los objetos con el mismo nombre se distinguen por un texto secundario que indica su listener o tarea. El interruptor «Ocultar información sensible» del panel enmascara las IP y los nombres de host de las direcciones en los resultados, útil al compartir pantalla. El contraste de texto y botones de las 15 combinaciones de color cumple WCAG 2.1 AA en modo claro y oscuro; con un color de acento personalizado, el texto del botón elige automáticamente entre blanco y oscuro el que sea legible.

## 3. Aplicar un refuerzo básico

Nada más iniciar sesión, ve a «Ajustes» y:

1. Activa la autenticación de dos factores (TOTP) o registra una passkey;
2. Configura una ruta de acceso segura, el acceso solo desde la red local o HTTPS para la interfaz de administración según lo necesites;
3. Revisa la puntuación de seguridad en la parte superior de «Ajustes → Cuenta y seguridad» y resuelve los puntos que restan.

Consulta la [Guía de refuerzo](/es/docs/guide/hardening) para más recomendaciones.

## 4. Añadir tu primera regla

«Sitio rápido» en la página de Servicios web publica un sitio en tres pasos: indica el dominio y la dirección del backend (con «Probar», o rellenada desde las plantillas de Home Assistant, Jellyfin, Emby, Vaultwarden, Nextcloud, Immich, Proxmox VE, Synology DSM, fnOS) y elige HTTP o HTTPS. El listener se reutiliza o se crea automáticamente; consulta [Servicios web · Sitio rápido](/es/docs/modules/web#quick-site).

Elige el módulo que se ajuste a tu necesidad:

| Necesidad | Módulo |
| --- | --- |
| La IP pública de tu casa cambia constantemente y quieres un nombre de dominio estable | [DNS dinámico](/es/docs/modules/ddns) |
| Tu operador no te da un puerto público fijo y quieres acceder desde fuera a los servicios de casa | [Traversal STUN](/es/docs/modules/stun) |
| Reenviar un puerto a otro dispositivo de tu red local | [Reenvío de puertos](/es/docs/modules/portforward) |
| Acceder a varios servicios de la red local con un solo dominio y HTTPS | [Certificados SSL](/es/docs/modules/ssl) + [Servicios web](/es/docs/modules/web) |
| Conectar redes en ubicaciones distintas | [Tailscale / frp](/es/docs/modules/tunnels) |

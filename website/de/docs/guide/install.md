# Installation

## Docker

Image: `ghcr.io/wangwanjie/gately`, zusätzlich auf Docker Hub als `vanjayak/gately` veröffentlicht (dasselbe Image mit denselben Tags), verfügbar für amd64, arm64 und arm/v7. Ist GHCR schwer erreichbar, ersetzen Sie den Image-Namen unten durch `vanjayak/gately:latest`; Docker-Registry-Mirrors funktionieren damit ebenfalls.

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Um Docker aus Gately zu verwalten, ergänzen Sie den Befehl um `-v /var/run/docker.sock:/var/run/docker.sock`.

### Docker Compose

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    container_name: gately
    restart: unless-stopped
    # Portweiterleitung, STUN-Traversal und Web-Dienste lauschen direkt auf Ports des Hosts
    network_mode: host
    # Der Einbruchschutz schreibt Sperren in die Firewall des Hosts (bei Bedarf entfernen)
    cap_add:
      - NET_ADMIN
    volumes:
      # Konfigurationsverzeichnis (einfaches JSON, kann in Git gesichert werden; ssl.json enthält private Zertifikatsschlüssel)
      - ./data:/etc/gately
      # Docker-Verwaltung: bei Bedarf die nächste Zeile einkommentieren
      # - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - TZ=Europe/Berlin
    # Begrenzt die Größe des Container-Protokolls (docker logs); Docker setzt standardmäßig keine Grenze
    logging:
      options:
        max-size: "10m"
        max-file: "3"
```

`--cap-add NET_ADMIN` und `cap_add` erlauben dem [Einbruchschutz](/de/docs/modules/guard), Sperren in die nftables-Firewall des Hosts zu schreiben. Sie können sie weglassen; Sperren gelten dann weiterhin für Gatelys eigene Dienste.

Das Image enthält `sh`, `bash` und `curl`, sodass gängige Benachrichtigungsskripte direkt laufen.

## Debian / Ubuntu (apt) {#apt}

Debian, Ubuntu und davon abgeleitete Distributionen (amd64, arm64, armhf, riscv64) installieren Gately aus dem apt-Repository. Ein Befehl fügt das Repository hinzu und installiert Gately:

```bash
curl -fsSL https://gately.cn/apt/setup.sh | sudo sh
```

Das Skript legt den Signaturschlüssel des Repositorys unter `/etc/apt/keyrings/gately.gpg` ab, schreibt `/etc/apt/sources.list.d/gately.list` und führt anschließend `apt-get install gately` aus. Mit der Umgebungsvariable `GATELY_NO_INSTALL=1` (`curl ... | sudo GATELY_NO_INSTALL=1 sh`) wird nur das Repository hinzugefügt. Sie können es auch von Hand einrichten:

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://gately.cn/apt/gately.gpg | sudo tee /etc/apt/keyrings/gately.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/gately.gpg] https://gately.cn/apt stable main" | sudo tee /etc/apt/sources.list.d/gately.list
sudo apt update && sudo apt install gately
```

- Nach der Installation ist der systemd-Dienst `gately` registriert, startet sofort und läuft beim Systemstart automatisch; die Verwaltungsoberfläche erreichen Sie unter `http://<Serveradresse>:16680`. Das Programm liegt unter `/usr/bin/gately`, das Konfigurationsverzeichnis ist `/etc/gately`; Status und Logs zeigen `systemctl status gately` und `journalctl -u gately`;
- Upgrade: `sudo apt update && sudo apt upgrade`. Ein laufender Dienst wird automatisch neu gestartet, ein Dienst mit deaktiviertem Autostart bleibt deaktiviert. Auf der Seite „Über“ ist außerdem ein [Online-Upgrade](#online-upgrade) möglich;
- Deinstallation: `sudo apt remove gately` stoppt den Dienst und entfernt das Programm. Das Konfigurationsverzeichnis `/etc/gately` enthält private Zertifikatsschlüssel und alle Einstellungen und bleibt bei `apt remove` und `apt purge` erhalten; führen Sie `sudo rm -rf /etc/gately` aus, sobald Sie es nicht mehr benötigen;
- Wer das Repository nicht hinzufügen möchte, lädt `gately_<Version>_linux_<Architektur>.deb` aus der Gruppe Debian / Ubuntu auf der [Download-Seite](/de/download) herunter (`arm` entspricht armhf) und installiert es mit `sudo apt install ./gately_<Version>_linux_amd64.deb`;
- Haben Sie früher einen Dienst mit `gately service install` registriert, fordert der Installer Sie auf, `/etc/systemd/system/gately.service` zu löschen; bis dahin hat diese Unit-Datei Vorrang und startet weiterhin das Programm am ursprünglichen Ort;
- In Umgebungen ohne systemd, etwa Containern und WSL, wird nur das Programm installiert; starten Sie `gately -c /etc/gately` selbst.

Das Repository behält pro Architektur nur die neuesten 3 Versionen. Für ein Rollback auf eine ältere Version laden Sie die `.deb` von [GitHub Releases](https://github.com/wangwanjie/gately/releases) herunter und installieren sie.

## Binärdatei

1. Laden Sie das Archiv für Ihre Plattform von der [Download-Seite](/de/download) herunter: Linux (amd64 / arm64 / arm / mips / mipsle / riscv64), macOS, Windows oder FreeBSD.
2. Entpacken Sie es und starten Sie:

```bash
./gately -c /etc/gately
```

### Autostart (gately service) {#service}

Legen Sie das Programm nach dem Entpacken an seinen endgültigen Ort (der Dienst verweist auf den Pfad der aktuellen ausführbaren Datei) und führen Sie dann aus:

```bash
sudo ./gately service install
```

Unter Windows führen Sie `.\gately.exe service install` in einem Administrator-Terminal aus. Unter Linux wird eine systemd-Unit, unter macOS ein launchd-Daemon (mit `-user` ein Anmeldeobjekt des aktuellen Benutzers ohne sudo) und unter Windows ein Systemdienst registriert; Gately startet sofort und wird nach einem Absturz neu gestartet. Das Konfigurationsverzeichnis ist standardmäßig `/etc/gately`, `/usr/local/etc/gately` bzw. `%ProgramData%\Gately`; `-c` legt ein anderes fest, `-listen` die Listen-Adresse der Verwaltungsoberfläche und `-no-start` registriert den Dienst, ohne ihn zu starten. Danach verwalten Sie ihn mit `gately service uninstall|start|stop|restart|status`; beim Deinstallieren bleibt das Konfigurationsverzeichnis erhalten.

Um die Unit-Datei anzupassen, können Sie die systemd-Vorlage unten verwenden.

### systemd

Das Repository enthält eine vollständige Unit-Datei [deploy/systemd/gately.service](https://github.com/wangwanjie/gately/blob/main/deploy/systemd/gately.service), die bereits die nötigen Capabilities zum Lauschen auf privilegierten Ports gewährt:

```bash
sudo install -m 0755 gately /usr/local/bin/gately
sudo install -m 0644 gately.service /etc/systemd/system/gately.service
sudo systemctl daemon-reload && sudo systemctl enable --now gately
```

### OpenWrt {#openwrt}

Jedes Release enthält OpenWrt-Pakete mit der Binärdatei, dem procd-Init-Skript und einer Regel, die Ihre Konfiguration bei Firmware-Upgrades erhält:

- OpenWrt 24.10 und älter (einschließlich iStoreOS und anderer Firmware auf Basis von 24.10) verwendet die `.ipk`, installiert mit `opkg install`;
- OpenWrt 25.12 und neuer verwendet die `.apk`, installiert mit `apk add --allow-untrusted` (die Pakete sind unsigniert, daher ist `--allow-untrusted` erforderlich).

Ermitteln Sie die Gerätearchitektur mit `grep DISTRIB_ARCH /etc/openwrt_release` und wählen Sie dann das Paket aus der OpenWrt-Gruppe auf der [Download-Seite](/de/download):

| DISTRIB_ARCH | Paket |
| --- | --- |
| `x86_64` | `gately_<version>_openwrt_amd64` |
| `aarch64_*` | `gately_<version>_openwrt_arm64` |
| `arm_cortex-a*_*` (ARMv7 mit VFP / NEON) | `gately_<version>_openwrt_arm` |
| `mipsel_*` | `gately_<version>_openwrt_mipsle` |
| `mips_*` | `gately_<version>_openwrt_mips` |
| `riscv64_*` | `gately_<version>_openwrt_riscv64` |

```bash
cd /tmp
# OpenWrt 24.10 / iStoreOS (Beispiel: x86_64)
opkg install ./gately_<version>_openwrt_amd64.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./gately_<version>_openwrt_amd64.apk
```

- Der Dienst wird für den Systemstart aktiviert und direkt nach der Installation gestartet; die Verwaltungsoberfläche ist unter `http://<Router-Adresse>:16680` erreichbar. Die Konfiguration liegt in `/etc/gately` und bleibt bei Firmware-Upgrades (sysupgrade) erhalten;
- Upgrade: das neuere Paket herunterladen und erneut `opkg install` bzw. `apk add --allow-untrusted` ausführen; Ihre Konfiguration bleibt erhalten. Haben Sie den Autostart deaktiviert, bleibt er nach dem Upgrade deaktiviert;
- Deinstallation: `opkg remove gately` oder `apk del gately`. Das Konfigurationsverzeichnis bleibt erhalten; mit `rm -rf /etc/gately` entfernen Sie es ebenfalls;
- Vor der Installation wird die Gerätearchitektur geprüft. Passt sie nicht, bricht opkg die Installation ab. apk in OpenWrt 25.12 setzt die Installation fort: Ist bereits ein lauffähiges gately installiert (Upgrade oder erneute Installation), bleibt das vorhandene Programm erhalten, der Dienst bleibt unverändert und eine Meldung weist darauf hin; bei einer Erstinstallation wird das Paket installiert, der Dienst aber nicht gestartet. Führen Sie dann `apk del gately` aus und installieren Sie das richtige Paket;
- Wenn Sie Pakete in ein Firmware-Image einbinden oder aus einem Offline-Verzeichnis installieren, legen Sie dort nur das gately-Paket für die Gerätearchitektur ab (`luci-app-gately` ist architekturunabhängig und kann dazu);
- Die Binärdatei ist etwa 32 MB groß und benötigt ebenso viel freien Speicher (prüfen mit `df -h /overlay`). Das passt zu x86-Soft-Routern, ARM64-Boxen und anderen Geräten mit reichlich Speicher; Router mit 16 MB / 32 MB Flash sind zu klein;
- Das arm-Paket erfordert ARMv7 mit Hardware-Gleitkommaeinheit. ARMv5- / ARMv6-Geräte und Kerne ohne FPU wie `arm_cortex-a9` werden noch nicht unterstützt.

Sie können Gately auch manuell bereitstellen: Laden Sie das Linux-Archiv herunter und verwenden Sie das procd-Init-Skript [deploy/openwrt/gately.init](https://github.com/wangwanjie/gately/blob/main/deploy/openwrt/gately.init):

```bash
cp gately /usr/bin/gately && chmod +x /usr/bin/gately
cp gately.init /etc/init.d/gately && chmod +x /etc/init.d/gately
/etc/init.d/gately enable && /etc/init.d/gately start
```

#### LuCI-App {#openwrt-luci}

Jede Version enthält zusätzlich eine architekturunabhängige LuCI-App, `luci-app-gately_<Version>_openwrt_all.ipk` / `.apk`. Installieren Sie sie nach Gately:

```bash
# OpenWrt 24.10 / iStoreOS
opkg install ./luci-app-gately_<Version>_openwrt_all.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./luci-app-gately_<Version>_openwrt_all.apk
```

Danach können Sie in LuCI unter **Dienste → Gately**:

- Dienststatus, Version, Speicherverbrauch und Autostart einsehen;
- den Dienst starten, stoppen und neu starten sowie den Autostart ein- oder ausschalten;
- die Gately-Verwaltungsoberfläche mit einem Klick öffnen, der sichere Einstiegspfad aus den globalen Einstellungen ist bereits im Link enthalten;
- den Port der Verwaltungsoberfläche festlegen. Er wird in `/etc/config/gately` gespeichert und ersetzt, wenn gesetzt, den Port der Listen-Adresse aus den globalen Gately-Einstellungen (ein Host-Teil wie eine Loopback- oder LAN-Adresse bleibt erhalten). Das hilft, wenn die Oberfläche wegen eines Portkonflikts oder eines falschen Ports nicht erreichbar ist; leer gelassen gelten die globalen Einstellungen.
- den Sicherheitseingang festlegen. Wenn gesetzt, ersetzt er den Sicherheitseingang aus den globalen Gately-Einstellungen, und Besucher müssen zuerst diesen Pfad öffnen, um zur Anmeldeseite zu gelangen; leer gelassen gelten die globalen Einstellungen. Die Seite zeigt stets den wirksamen Eingang; in Gately geänderte Eingänge werden gespeichert und wirken, sobald dieses Feld geleert wird.

Alles Weitere wird wie bisher in der Gately-Verwaltungsoberfläche eingestellt. Die App folgt der LuCI-Sprache und ist auf Chinesisch (vereinfacht und traditionell), Englisch, Japanisch, Koreanisch, Deutsch, Französisch, Spanisch, Russisch und Portugiesisch (Brasilien) übersetzt. Zum Deinstallieren entfernen Sie zuerst `luci-app-gately` (`opkg remove luci-app-gately` bzw. `apk del luci-app-gately`) und danach gately.

## Homebrew (macOS / Linux) {#homebrew}

Unter macOS (Apple Silicon und Intel) und Linux (x86_64 / arm64) lässt sich Gately mit Homebrew installieren und als Hintergrunddienst betreiben:

```bash
brew install vanjayak/tap/gately
brew services start gately
```

- `brew services` führt Gately unter Ihrem Benutzer aus, startet es bei der Anmeldung und bringt es nach einem Absturz wieder hoch. Die Verwaltungsoberfläche ist unter `http://localhost:16680` erreichbar; das Standardkonto ist `admin` mit dem Passwort `gately.cn`.
- Das Konfigurationsverzeichnis ist `$(brew --prefix)/var/gately`, die Ausgabe des Dienstes landet in `$(brew --prefix)/var/log/gately.log`. Ohne den Dienst starten Sie Gately mit `gately -c "$(brew --prefix)/var/gately"`.
- Die Formula installiert dieselbe Binärdatei wie die Release-Seite; der macOS-Build ist mit einer Developer ID signiert und von Apple notarisiert.
- Zum Upgrade führen Sie `brew upgrade gately` und danach `brew services restart gately` aus; Ihre Konfiguration bleibt erhalten. Das Online-Upgrade und „Upgrade-Paket hochladen“ auf der Seite „Über“ gelten nicht für Homebrew-Installationen und verweisen auf brew.
- Zum Deinstallieren führen Sie `brew services stop gately` und `brew uninstall gately` aus. Das Konfigurationsverzeichnis bleibt erhalten; löschen Sie es selbst, wenn Sie es nicht mehr brauchen.
- Unter macOS darf ein normaler Benutzer Ports wie 80 und 443 abhören. Unter Linux benötigen Ports unter 1024 eine Capability; führen Sie dies nach jedem Upgrade erneut aus:

```bash
sudo setcap cap_net_bind_service=+ep "$(readlink -f "$(brew --prefix)/opt/gately/bin/gately")"
```

Um Gately als root zu betreiben, registrieren Sie mit `sudo gately service install` einen Systemdienst (siehe [Autostart](#service)). Der Dienst zeigt auf `$(brew --prefix)/opt/gately/bin/gately`, das sich zwischen Versionen nicht ändert und deshalb nach Upgrades weiter funktioniert. Das Homebrew-Verzeichnis gehört Ihrem Benutzer, daher warnt der Befehl vor einem Risiko der Rechteausweitung; für die meisten Setups ist `brew services` die bessere Wahl.

## Native fnOS-App {#fnos}

Jedes Release enthält Offline-Pakete für fnOS: `gately_<version>_fnos_x86.fpk` (Intel / AMD) und `gately_<version>_fnos_arm.fpk` (ARM). Sie stehen nicht im offiziellen App Center und werden daher manuell installiert:

1. Laden Sie die `.fpk` für die Architektur Ihres Geräts von der [Download-Seite](/de/download#fnos) herunter;
2. Öffnen Sie in fnOS „App Center → Manuelle Installation“ (Schaltfläche unten links), wählen Sie die Datei aus und schließen Sie den Assistenten ab;
3. Klicken Sie auf das Gately-Symbol auf dem fnOS-Desktop, um die Verwaltungsoberfläche zu öffnen.

### Funktioniert mit dem einheitlichen fnOS-Gateway

Das Desktop-Symbol öffnet die Verwaltungsoberfläche über das einheitliche fnOS-Gateway unter `/app/gately/` auf der Adresse, die Sie für fnOS verwenden – über denselben Zugang. Sowohl die LAN-Adresse als auch Ihre Remote-Domain von fnOS funktionieren, ohne Port 16680 freizugeben oder weiterzuleiten.

Den Zugriff über das Gateway kontrolliert fnOS; nur fnOS-Administratoren können es öffnen. „Sicherer Einstieg“ und „Nur LAN-Zugriff“ gelten nur für den direkten Zugriff auf Port 16680. Im LAN funktioniert `http://<NAS-Adresse>:16680` weiterhin.

Auch wenn eine Site desselben Gately die fnOS-Oberfläche als Reverse-Proxy bereitstellt, können Sie Gately über das Desktop-Symbol öffnen und sich ohne weitere Einstellungen anmelden. v0.8.1 und älter bleiben auf der Anmeldeseite; aktivieren Sie dort „Admin-Cookies weiterleiten“ in den Backend-Optionen dieser Site.

### Anmeldung mit der fnOS-Administratorsitzung

Aktivieren Sie „Mit fnOS anmelden“ unter „Einstellungen → Verwaltungszugang“, dann gelangen bei fnOS angemeldete Administratoren über das Desktop-Symbol direkt in Gately, ohne Passwort und Bestätigungscode:

- Angemeldet werden nur fnOS-Administratoren, und zwar als Gately-Administrator; normale fnOS-Benutzer geben weiterhin Benutzername und Passwort ein;
- Es gilt nur für den Zugriff über das einheitliche Gateway; der direkte Zugriff auf Port 16680 erfordert weiterhin eine normale Anmeldung;
- Nach dem Abmelden meldet Gately Sie nicht stillschweigend wieder an; stattdessen zeigt die Anmeldeseite eine Schaltfläche „Als fnOS-Benutzer &lt;Name&gt; anmelden“;
- Die Einstellung ist standardmäßig aus und wird nur im fnOS-Paket angezeigt.

### Hinweise

- Die App läuft als `root`, damit sie auf 80/443 lauschen, Docker über `docker.sock` verwalten und ein echtes Web-Terminal öffnen kann. Installieren Sie sie nur auf einem NAS, das Sie selbst kontrollieren.
- Die Konfiguration liegt im `var`-Verzeichnis der App und bleibt bei der Deinstallation erhalten, sofern Sie im Deinstallationsassistenten nicht „Alles löschen“ wählen.
- Das Paket installiert außerdem einen Befehl `/usr/local/bin/gately` für `gately ctl`, `gately mcp` und `gately reset-password`.
- Port 16680 wird mit dem Docker-Image geteilt. Stoppen Sie den `gately`-Container, bevor Sie die native App starten.

## Erste Anmeldung

Die Verwaltungsoberfläche lauscht standardmäßig auf Port `16680`. Das Standardkonto ist `admin`, das Standardpasswort `gately.cn`. Bei automatisierten Bereitstellungen können Sie über die Umgebungsvariable `GATELY_INITIAL_PASSWORD` ein eigenes Initialpasswort anstelle des Standardpassworts vorgeben.

Das Standardpasswort ist öffentlich bekannt. Bei der Anmeldung mit dem Standardpasswort oder einem zu schwachen Passwort erscheint zuerst ein Dialog zur Passwortänderung, der sich nicht schließen lässt; erst nach dem Wechsel auf ein regelkonformes neues Passwort (10 bis 72 Byte, kein gängiges schwaches Passwort, ohne gately oder den Benutzernamen usw.) können Sie weiterarbeiten, siehe [Sicherheitsmodell](/de/docs/guide/security). Danach erscheint die Frage „Wofür möchten Sie Gately nutzen?“; dort können Sie mehrere Einsatzszenarien auswählen (interne Dienste veröffentlichen, Portweiterleitung, dynamisches DNS, Netzwerkverbund über Standorte, Dateifreigabe, VPS als Zugang usw.) und nur die passenden Funktionsmodule behalten. Nach dem Speichern startet Gately einmal automatisch neu; beim Überspringen oder bei „Alle Funktionen“ bleiben alle Module erhalten, und Sie können sie später unter „Einstellungen → Module“ anpassen. Auf der Übersicht listet die Checkliste „Erste Schritte“ oben die nächsten Schritte passend zu den gewählten Szenarien, zum Beispiel die erste Site veröffentlichen, HTTPS aktivieren, eine dynamische Domain hinzufügen sowie Zwei-Faktor-Authentifizierung oder einen Passkey aktivieren, den Netzwerk-Selbsttest ausführen, eine bestehende Konfiguration importieren und Benachrichtigungen einrichten; erledigte Punkte werden automatisch abgehakt.

## Passwort und Zwei-Faktor-Authentifizierung zurücksetzen {#reset}

Wenn Sie das Administratorpasswort vergessen oder den Zwei-Faktor-Authenticator (TOTP) verloren haben, setzen Sie es per Befehl auf dem Server zurück, auf dem Gately läuft. Der Befehl liest und schreibt das Konfigurationsverzeichnis, setzt also Zugriff auf den Server voraus und lässt sich deshalb nicht über das Netzwerk verwenden:

- `gately reset-password`: setzt das Administratorpasswort auf das Standardpasswort `gately.cn` zurück; mit `-p <neues Passwort>` legen Sie direkt ein neues Passwort fest;
- `gately reset-totp`: schaltet die Zwei-Faktor-Authentifizierung des Administrators ab; nach der Anmeldung können Sie sie erneut aktivieren.

Vorher zeigt der Befehl den Benutzernamen des Administrators und die geplante Aktion an und verlangt zur Bestätigung die Eingabe von `yes`, damit nichts versehentlich passiert; in Skripten und anderen nicht interaktiven Umgebungen überspringt `-y` die Bestätigung. Ein laufendes Gately übernimmt die Änderung innerhalb weniger Sekunden ohne Neustart; läuft es gerade nicht, greift sie beim nächsten Start. Anschließend sind alle angemeldeten Sitzungen ungültig und Anmeldesperren aufgehoben; Benutzername, Passkeys, Nur-Lese-Konten und die übrige Konfiguration bleiben unverändert.

| Installationsart | Befehl |
| --- | --- |
| Docker | `docker exec -it gately gately reset-password` |
| systemd / apt | `sudo gately reset-password` |
| OpenWrt / iStoreOS | `gately reset-password` |
| fnOS | `sudo gately reset-password` |
| Sonstige | `./gately reset-password -c <Konfigurationsverzeichnis>` |

Ohne `-c` sucht der Befehl nacheinander in `GATELY_CONFIG_DIR`, im Verzeichnis `data` des aktuellen Verzeichnisses, in `/etc/gately` und im Konfigurationsverzeichnis des fnOS-Pakets `/var/apps/gately/var/config` und zeigt das tatsächlich verwendete Verzeichnis an. Jedes Zurücksetzen wird im Systemlog und im Audit-Protokoll festgehalten.

## Upgrade

### Automatische Update-Prüfung und Sicherheitswarnungen {#update-check}

Standardmäßig ruft Gately alle 12 Stunden GitHub ab, liest die Release-Liste von Gately und die [veröffentlichten Sicherheitshinweise](https://github.com/wangwanjie/gately/security/advisories) und fragt die neueste Version der online installierten verwalteten Programme ab (frp, Cloudflare-Tunnel, Tailscale, NetBird, File Browser). Alle Anfragen sind anonyme GET-Anfragen ohne Geräte-, Konfigurations- oder Nutzungsdaten.

- **Neue Version**: Oben in der Oberfläche erscheint ein Hinweis; Sie können die Änderungen ansehen oder diese Version überspringen;
- **Sicherheitsupdate**: Liegt die aktuelle Version im betroffenen Bereich eines Hinweises oder enthält eine neuere Version in ihren Release Notes einen Abschnitt mit Sicherheitskorrekturen, listet ein roter Hinweis oben die Hinweise und Versionen auf. Ein Sicherheitshinweis lässt sich nur um 24 Stunden verschieben und erscheint sofort wieder, wenn ein neues Sicherheitsproblem auftaucht;
- **Benachrichtigungen**: Eine neue Version oder ein neues Sicherheitsproblem veröffentlicht das Ereignis `system.update` / `system.security`, eine neue Version eines verwalteten Programms `program.update`. Legen Sie unter [Benachrichtigungen](/de/docs/modules/notify) eine Regel mit der Vorlage „Updates“ an, um sie zu erhalten. Jede Version und jedes Sicherheitsproblem wird nur einmal gemeldet, auch nach einem Neustart.

Das Ergebnis wird in `update-check.json` im Konfigurationsverzeichnis gespeichert und nach einem Upgrade ohne erneute Prüfung für die neue Version neu bewertet. Die erste Prüfung erfolgt etwa 3 Minuten nach dem Start (oder wartet, bis 12 Stunden seit der letzten erfolgreichen Prüfung vergangen sind); eine fehlgeschlagene Prüfung wird nach einer Stunde wiederholt. GitHub wird über den unten beschriebenen Update-Proxy erreicht. Die automatische Prüfung lässt sich auf der Seite „Über“ abschalten; dann wird GitHub nur beim Klick auf „Nach Updates suchen“ kontaktiert. Die automatische Prüfung meldet nur und lädt oder installiert nie etwas. Die Schaltfläche **Nach Updates suchen** sehen nur Administratoren; schreibgeschützte Konten und API-Tokens mit nur Leserechten erhalten beim Aufruf der Prüfschnittstelle das letzte Ergebnis, ohne GitHub abzufragen.

### Online-Upgrade {#online-upgrade}

Linux-Binärinstallationen (systemd, PVE-LXC-Container, manuell eingerichtetes OpenWrt usw.) lassen sich auf der Seite „Über“ der Verwaltungsoberfläche online aktualisieren: Klicken Sie auf „Nach Updates suchen“ und bei einer neuen Version auf „Jetzt aktualisieren“. Das gilt auch für LXC-Container, die in PVE aus dem OCI-Image erstellt wurden; Löschen und Neuanlegen ist nicht nötig. Gately geht so vor:

1. `gately_<Version>_linux_<Architektur>.tar.gz` für diese Plattform von GitHub herunterladen;
2. `checksums.txt` und `checksums.txt.minisig` desselben Releases herunterladen, die Signatur mit dem im Programm eingebauten öffentlichen Schlüssel prüfen und danach die SHA-256 abgleichen. Eine ungültige Signatur oder eine Signatur eines unbekannten Schlüssels lehnt das Upgrade ab; Versionen, die vor Einführung der Signatur erschienen sind, haben keine Signaturdatei und werden mit einem Hinweis auf die fehlende Signatur aktualisiert (siehe [Releases verifizieren](/de/docs/guide/verify));
3. die neue Binärdatei mit `-version` testweise starten, um sicherzustellen, dass sie auf diesem Rechner läuft;
4. die ausführbare Datei ersetzen und mit denselben Argumenten neu starten; die vorherige Version bleibt als `gately.old` im selben Verzeichnis.

Alles läuft in einem Dialog ab: Er zeigt zuerst die Versionshinweise und nach dem Start den aktuellen Schritt sowie Fortschritt und Geschwindigkeit des Downloads. Bis die Binärdatei ersetzt wird (Abruf, Download und Prüfung), können Sie jederzeit auf „Upgrade abbrechen“ klicken; die aktuelle Binärdatei bleibt dabei unverändert.

Ist GitHub schlecht erreichbar, legen Sie auf der Seite „Über“ einen **Update-Proxy** fest. Unterstützt werden `http://`, `https://` und `socks5://`; Update-Prüfung und Download laufen beide darüber. Ist das Feld leer, verbindet Gately direkt und beachtet weiterhin die Umgebungsvariable `HTTPS_PROXY`.

Ohne Internetzugang laden Sie das tar.gz von der [Download-Seite](/de/download) und klicken auf der Seite „Über“ auf „Upgrade-Paket hochladen“. Jede Version wird akzeptiert, sodass Sie auch auf eine ältere zurückgehen können.

Ein über das OpenWrt-Paket (`.ipk` / `.apk`) installiertes Gately lässt sich ebenfalls online aktualisieren: Gately lädt `gately_<Version>_openwrt_<Architektur>.ipk` bzw. `.apk` herunter, prüft Signatur und SHA-256 wie oben und übergibt das Paket an `opkg install` bzw. `apk add --allow-untrusted`. Das Paketskript startet den Dienst neu, die vom Paketmanager gespeicherte Version bleibt korrekt und die Konfiguration bleibt erhalten. Für solche Installationen gibt es kein „Upgrade-Paket hochladen“; offline laden Sie das Paket selbst herunter und installieren es mit dem Paketmanager.

Ein über ein deb-Paket ([apt-Repository](#apt) oder heruntergeladene `.deb`) installiertes Gately lässt sich ebenfalls online aktualisieren: Gately lädt `gately_<Version>_linux_<Architektur>.deb` herunter, prüft Signatur und SHA-256 wie oben und übergibt das Paket an `dpkg -i`. Nach der Installation startet der Dienst automatisch neu, die in apt eingetragene Version entspricht der laufenden Version und die Konfiguration bleibt erhalten. Auch hier gibt es kein „Upgrade-Paket hochladen“; offline laden Sie die `.deb` selbst herunter und installieren sie mit `sudo apt install ./<Dateiname>`.

[Benutzerdefinierte Builds](/de/docs/modules/#custom-build) bieten kein Online-Upgrade: Es lädt die Vollversion herunter und würde die weggelassenen Module zurückbringen. Erzeugen Sie nach einem neuen Release auf [build.gately.cn](https://build.gately.cn) eine neue Version mit denselben Optionen (der Link auf der Seite „Über“ enthält sie bereits) und laden Sie sie als Upgrade-Paket hoch; benutzerdefinierte Docker-Images ziehen Sie einfach mit dem neuen Tag.

Online-Upgrades laufen nur, wenn ein Administrator sie startet; Gately lädt oder installiert nie von selbst eine Version. Startet die neue Version nicht, gehen Sie mit der behaltenen Kopie manuell zurück (Beispiel mit systemd):

```bash
mv /usr/local/bin/gately.old /usr/local/bin/gately
systemctl restart gately
```

Haben Sie der Binärdatei mit `setcap` Zugriff auf niedrige Ports gegeben, führen Sie `setcap` nach dem Upgrade erneut aus.

### Andere Bereitstellungen

- Docker: das neue Image mit `docker pull` laden und den Container neu erstellen (das Konfigurationsverzeichnis bleibt eingebunden);
- fnOS: die neuere `.fpk` manuell über das App Center installieren; Ihre Konfiguration bleibt erhalten;
- Debian / Ubuntu (apt): `sudo apt update && sudo apt upgrade` ausführen; Ihre Konfiguration bleibt erhalten (siehe [Debian / Ubuntu](#apt));
- Homebrew: `brew upgrade gately` und danach `brew services restart gately` ausführen; Ihre Konfiguration bleibt erhalten (siehe [Homebrew](#homebrew));
- OpenWrt-Pakete: die neuere `.ipk` / `.apk` herunterladen und `opkg install` / `apk add --allow-untrusted` ausführen; Ihre Konfiguration bleibt erhalten (siehe [OpenWrt](#openwrt));
- Windows, macOS, FreeBSD: die ausführbare Datei ersetzen und den Dienst neu starten.

Exportieren Sie vor dem Upgrade eine Konfigurationssicherung oder legen Sie das Konfigurationsverzeichnis in Git ab. Die Signaturen heruntergeladener Archive und Images können Sie gemäß [Releases verifizieren](/de/docs/guide/verify) prüfen.

## Eine Online-Demo betreiben {#demo}

`gately -demo` (oder `GATELY_DEMO=1`) startet eine schreibgeschützte Demo-Instanz. Es startet kein Datenebenen-Dienst, der Prozess lauscht nur auf dem Verwaltungsport. Die Anmeldeseite bietet ein Demo-Konto mit einem Klick, oben auf der Seite weist ein Banner auf die Demo hin. Für jedes Konto sind Schreibzugriffe, das Web-Terminal, die Docker-Verwaltung, Dateizugriffe, Skriptausführung, Online-Upgrades, das Wiederherstellen von Sicherungen und alle ausgehenden Anfragen nicht verfügbar; die Daten kehren stündlich zum Snapshot beim Start zurück. Die Demo-Daten erzeugt `go run ./tools/demo -out <Verzeichnis>`; sie verwenden nur für Dokumentation reservierte Adressen und Domains. Im Verzeichnis `deploy/demo` des Repositorys liegen die Docker-Dateien. Verwenden Sie für eine Demo-Instanz ein eigenes Konfigurationsverzeichnis; wird dasselbe Verzeichnis später normal gestartet, wird ein Konto `demo`, das noch das öffentliche Demo-Passwort hat, automatisch gelöscht.

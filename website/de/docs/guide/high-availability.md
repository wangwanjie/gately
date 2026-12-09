# Hochverfügbarkeit

Gately hat keine eingebaute Cluster-Funktion. Zur Vermeidung eines Single Point of Failure lassen sich zwei Gately-Instanzen mit [keepalived](https://www.keepalived.org/) als Primär/Sekundär-Paar betreiben: keepalived lässt eine virtuelle IP (VIP) zwischen den beiden Rechnern wandern, die Portfreigabe des Routers oder der DNS-Eintrag zeigt auf diese VIP, und fällt der Primärknoten aus, wechselt die VIP innerhalb weniger Sekunden zum Sekundärknoten. Statt keepalived kann auch ein vorhandener Load Balancer (HAProxy, Load Balancer eines Cloud-Anbieters usw.) dienen.

Das Verfahren besteht aus drei Teilen:

1. **Health-Check**: `/api/health` teilt keepalived oder dem Load Balancer mit, ob dieser Rechner weiter Dienst leisten kann;
2. **Konfigurationsabgleich**: Der Primärknoten kopiert regelmäßig die gemeinsame Konfiguration (Sites, Portweiterleitung usw.) auf den Sekundärknoten, der sie beim Neustart über die [deklarative Konfiguration](/de/docs/guide/configuration#apply) übernimmt;
3. **Zertifikate**: Der Sekundärknoten [ruft die Zertifikate](/de/docs/modules/ssl#url) vom Primärknoten ab; nur der Primärknoten stellt aus und erneuert.

## Health-Check {#health}

`GET /api/health` erfordert keine Anmeldung. Ist der Rechner in Ordnung, antwortet er mit 200 und `{"status":"ok"}`, sonst mit 503 und `{"status":"unavailable"}`; die Antwort enthält keine weiteren Angaben.

- Standardmäßig werden Web-Dienst, Portweiterleitung und Protokoll-Routing geprüft (nicht aktivierte Module werden übersprungen). Ist bei einem Modul der Start eines Listeners fehlgeschlagen (Port belegt, ungültiges Zertifikat usw.), gilt der Rechner als nicht verfügbar, übereinstimmend mit dem roten Status auf der Übersichtsseite;
- Mit `?modules=webservice,portforward` werden stattdessen die aufgeführten Module geprüft; ist ein aufgeführtes Modul nicht aktiviert oder unbekannt, gilt der Rechner als nicht verfügbar. Bleibt `?modules=` leer, wird nur geprüft, ob der Prozess und die Verwaltungsoberfläche antworten. Ohne Anmeldung dürfen nur `webservice`, `portforward` und `protoroute` aufgeführt werden, andere Module ergeben 400; mit einem beliebigen gültigen API-Token oder einer Anmeldesitzung ist jedes Modul erlaubt (z. B. `?modules=webservice,frp`);
- Die Schnittstelle läuft über den Verwaltungsport; Sperren, die Beschränkung auf das lokale Netz und der verborgene Verwaltungsport gelten wie gewohnt. Ist ein [„Sicherer Einstieg“](/de/docs/guide/hardening) festgelegt, muss die Anfrage ein beliebiges gültiges [API-Token](/de/docs/reference/api) mitführen (`Authorization: Bearer gtl_xxxx`); am besten legen Sie dafür ein eigenes Token an, bei dem nur die Leseberechtigung „Metriken (Prometheus)“ angehakt ist.

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

In Docker Compose lässt sich der Aufruf als Container-Health-Check verwenden (das Image enthält curl):

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker markiert den Container damit nur als unhealthy und startet ihn nicht neu; für automatische Neustarts kombinieren Sie ihn mit einem Werkzeug wie autoheal.

## Einrichtung

Das Beispiel nutzt zwei Rechner im lokalen Netz: Primärknoten `192.168.1.11`, Sekundärknoten `192.168.1.12`, VIP `192.168.1.10`, Netzwerkschnittstelle `eth0`, Verwaltungsport der Standardwert 16680.

### 1. Gately auf beiden Rechnern installieren

Installieren Sie Gately auf beiden Rechnern und schließen Sie die erste Anmeldung ab; Administratorkonto, API-Tokens und globale Einstellungen sind auf jedem Rechner unabhängig. Bei Docker empfiehlt sich `network_mode: host`, mindestens aber sollten Datenebenen-Ports wie 80 und 443 auf alle Adressen des Hosts abgebildet werden.

Lassen Sie die Listen-Adresse des Web-Dienstes leer (alle Adressen) und tragen Sie weder die VIP noch die IP eines der Rechner ein: Der Sekundärknoten muss auch ohne VIP erfolgreich lauschen können, sonst bleibt der Health-Check dauerhaft auf „nicht verfügbar“. Tragen Sie als Site-Backend eine Adresse ein, die von beiden Rechnern erreichbar ist; `127.0.0.1` funktioniert nur, wenn das Backend-Programm auf beiden Rechnern läuft.

### 2. Konfigurationsabgleich

Ändern Sie die gemeinsame Konfiguration nur auf dem Primärknoten. Das folgende Skript läuft auf dem Primärknoten, vergleicht die Dateiinhalte, kopiert bei Änderungen in das Verzeichnis für die deklarative Konfiguration des Sekundärknotens und startet dort Gately neu. Der Primärknoten muss sich per SSH-Schlüssel am Sekundärknoten anmelden können, und auf beiden Seiten muss rsync installiert sein.

```bash
#!/bin/sh
# Läuft auf dem Primärknoten: synchronisiert die gemeinsame Konfiguration zum Sekundärknoten und startet dort Gately neu, wenn sich der Inhalt geändert hat
set -eu
SRC_DIR=/etc/gately                     # Konfigurationsverzeichnis des Primärknotens
PEER=root@192.168.1.12                  # SSH-Adresse des Sekundärknotens
APPLY_DIR=/etc/gately-shared            # Verzeichnis für die deklarative Konfiguration des Sekundärknotens
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Bei Docker-Betrieb: docker restart gately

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
# -c vergleicht nach Inhalt, -i gibt nur bei Dateiänderungen etwas aus
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

Legen Sie das Verzeichnis zuvor auf dem Sekundärknoten an: `install -d -m 700 /etc/gately-shared`. Das Skript läuft einmal pro Minute per cron oder systemd-Timer. Der Sekundärknoten startet mit `-apply /etc/gately-shared` (bei Docker die Umgebungsvariable `GATELY_APPLY_DIR` setzen und das Verzeichnis einbinden) und überschreibt bei jedem Start die Dateien im Konfigurationsverzeichnis mit denen aus diesem Verzeichnis; der alte Inhalt bleibt im Konfigurationsverlauf erhalten. `APPLY_DIR` enthält wie das Konfigurationsverzeichnis Schlüssel, die Berechtigung bleibt daher 0700.

Abgeglichene Dateien:

| Datei | Inhalt |
| --- | --- |
| `webservice.json` | Listener, Sites, Zugriffskontrolle, Site-Benutzer und Navigationspanels des Web-Dienstes; auch der Signaturschlüssel der Web-Authentifizierung steckt darin, sodass die Anmeldung von Besuchern an einer Site des Primärknotens nach dem Wechsel zum Sekundärknoten gültig bleibt |
| `portforward.json` | Regeln der Portweiterleitung |
| `protoroute.json` | Regeln des Protokoll-Routings |
| `waf.json` | WAF-Instanzen und Regeln |

Je nach Bedarf abzugleichen sind `guard.json` (Regeln des Eindringschutzes), `knock.json` (Port-Knocking), `fileusers.json` und die Konfiguration der Dateidienste. Die folgenden Dateien bleiben auf jedem Rechner unabhängig und werden nicht abgeglichen:

- `account.json`, `tokens.json`, `gately.json`: Administratorkonto, Tokens und globale Einstellungen (einschließlich Verwaltungsport); `-apply` weigert sich ohnehin, die ersten beiden zu überschreiben;
- `ssl.json`: Zertifikate stellt der Primärknoten aus, der Sekundärknoten bezieht sie wie im nächsten Schritt beschrieben;
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json`: geplante Aufgaben und Aktionen nach außen würden auf beiden Rechnern doppelt ausgeführt; konfigurieren Sie sie nur auf dem Primärknoten;
- Netzwerkkonfigurationen wie Tailscale, NetBird, EasyTier, frp und cloudflared: Sie enthalten die Knotenidentität, nach dem Kopieren geraten die beiden Rechner in Konflikt;
- Laufzeitdaten: Protokolle, Besucher-Audit, Sperrliste, Verkehrsstatistik, `fwopen-*.json` usw.

Änderungen an abgeglichenen Dateien auf dem Sekundärknoten werden beim nächsten Abgleich überschrieben; ändern Sie auf dem Primärknoten und warten Sie auf den Abgleich.

### 3. Zertifikate

Der Primärknoten stellt Zertifikate wie gewohnt aus und erneuert sie; empfohlen ist die DNS-01-Validierung, da HTTP-01 voraussetzt, dass die VIP gerade auf dem Primärknoten liegt. Fügen Sie auf dem Sekundärknoten für jedes Zertifikat ein Zertifikat mit der Quelle „Von URL abrufen“ hinzu und tragen Sie die Adressen des Primärknotens ein:

```text
http://192.168.1.11:16680/api/ssl/certs/<Schlüssel>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<Schlüssel>/download?type=key
```

Als Anfrage-Header tragen Sie `Authorization: Bearer <API-Token auf dem Primärknoten>` ein; das Token benötigt die Schreibberechtigung des Zertifikatsmoduls (der Download enthält den privaten Schlüssel). Der Sekundärknoten ruft alle 30 Minuten ab und verwendet bei offline befindlichem Primärknoten die vorhandenen Zertifikate weiter. Sites ordnen Zertifikate über die Domain zu, die Zertifikatskennungen der beiden Rechner müssen nicht übereinstimmen. Ist auf dem Primärknoten [HTTPS für die Verwaltung](/de/docs/guide/hardening) aktiviert, verwenden Sie die `https://`-Adresse; der Download enthält den privaten Schlüssel, verwenden Sie daher immer HTTPS, wenn die beiden Rechner nicht in einem vertrauenswürdigen lokalen Netz stehen.

### 4. keepalived

Installieren Sie keepalived auf beiden Rechnern (Debian/Ubuntu: `apt install keepalived`). `/etc/keepalived/keepalived.conf` des Primärknotens:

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

Auf dem Sekundärknoten ist die Datei gleich, nur `state` lautet `BACKUP` und `priority` ist `100`. Ist ein „Sicherer Einstieg“ festgelegt, ergänzen Sie im curl-Befehl `-H 'Authorization: Bearer gtl_xxxx'`. Fehlt das Token, liefert der Healthcheck dauerhaft 404; der Knoten bleibt dann im Zustand FAULT und übernimmt die VIP nie.

Schlägt der Health-Check zweimal in Folge fehl (nach etwa 4 Sekunden), wechselt der Primärknoten in den Zustand FAULT und gibt die VIP frei, der Sekundärknoten übernimmt; nach der Wiederherstellung des Primärknotens kehrt die VIP automatisch zurück. Richten Sie zum Schluss die Portfreigabe des Routers, den internen DNS oder den DDNS-Eintrag auf die VIP `192.168.1.10`.

### Load Balancer verwenden

Mit einem vorhandenen Load Balancer wie HAProxy benötigen Sie kein keepalived: Tragen Sie die beiden Gately als Backends ein und prüfen Sie ihre Verfügbarkeit über die Health-Check-Schnittstelle. Beispiel für HTTPS, das von Gately terminiert wird:

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` übergibt die echte Besucher-IP; aktivieren Sie dafür am Listener von Gately „PROXY-Protokoll akzeptieren“ und nehmen Sie den Load Balancer unter „Vertrauenswürdige PROXY-Quellen“ ein. Ohne `backup` nehmen beide Rechner gleichzeitig Verkehr an; Zustände wie Zähler fehlgeschlagener Anmeldungen, Sperren und WAF-Zähler werden dann nicht zwischen den Rechnern geteilt, und Anfragen desselben Besuchers sollten per Sitzungsbindung an einen Rechner gebunden werden.

## Auswirkungen beim Wechsel

- Bestehende Verbindungen (Downloads, WebSocket, TCP-Weiterleitung) werden getrennt; nach dem erneuten Verbinden erreicht der Client den neuen Knoten;
- Die Anmeldung der Web-Authentifizierung an Sites bleibt gültig; die Anmeldung an der Verwaltungsoberfläche ist auf jedem Rechner unabhängig, verwalten Sie daher jeden über seine eigene Adresse;
- Solange der Sekundärknoten übernommen hat, laufen nur auf dem Primärknoten konfigurierte Funktionen wie DDNS, Zertifikatsausstellung, geplante Aufgaben und Benachrichtigungen nicht; nach der Wiederherstellung des Primärknotens laufen sie normal weiter;
- Passwörter, die gemeinsame Benutzer auf dem Sekundärknoten selbst ändern, und dort registrierte Passkeys werden lokal auf dem Sekundärknoten gespeichert und beim nächsten Abgleich nach der Wiederherstellung des Primärknotens überschrieben;
- Besucher-Audit, Protokolle und Verkehrsstatistik werden jeweils auf dem eigenen Rechner aufgezeichnet.

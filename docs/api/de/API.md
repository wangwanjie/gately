# Gately Verwaltungs-API

Die Gately Verwaltungs-API dient der Stapelverwaltung per Skript und Automatisierung.

Authentifizierung: Erstellen Sie auf der Seite „API-Tokens“ der Verwaltungsoberfläche ein Token und senden Sie im Request-Header `Authorization: Bearer gtl_xxxx`.

Berechtigungen: Jedes Token besitzt nur die bei der Erstellung ausgewählten Berechtigungen im Format `<Modul>:read` oder `<Modul>:write`, wobei Schreibrechte Leserechte einschließen. Schnittstellen für Konto, Zwei-Faktor-Authentifizierung, Token-Verwaltung sowie Backup, Wiederherstellung, Neustart und Systemeinstellungen sind nur mit einer Anmeldesitzung nutzbar.

Der Anfragekörper verwendet `Content-Type: application/json`, Fehler werden einheitlich als `{"error": "Beschreibung"}` zurückgegeben.

Unter „Einstellungen → Module“ deaktivierte Module stellen keine API bereit: Ihre Endpunkte liefern 403 und erscheinen nicht mehr in der API-Dokumentation der laufenden Instanz. Module, die nicht in einen benutzerdefinierten Build (build.gately.cn) einkompiliert sind, liefern an ihren Endpunkten 404 mit dem Hinweis, dass das Modul in diesem Build nicht enthalten ist, und erscheinen ebenfalls nicht in der API-Dokumentation der laufenden Instanz.

Website: https://gately.cn

Die maschinenlesbare Beschreibung befindet sich im selben Verzeichnis in `openapi.json` (OpenAPI 3.0).

## Schnellstart

```bash
# Systemstatus anzeigen (erfordert status:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# Alle DDNS-Aufgaben auflisten (erfordert ddns:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# Eine DDNS-Aufgabe sofort synchronisieren (erfordert ddns:write, key stammt aus der Liste des vorherigen Schritts)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## Berechtigungen

| Berechtigungsbereich | Name | Verfügbare Berechtigungen |
| --- | --- | --- |
| `portforward` | Portweiterleitung | `portforward:read`、`portforward:write` |
| `protoroute` | Protokoll-Routing | `protoroute:read`、`protoroute:write` |
| `ddns` | Dynamisches DNS | `ddns:read`、`ddns:write` |
| `stun` | STUN-Durchleitung | `stun:read`、`stun:write` |
| `tailscale` | Tailscale-Netzwerk | `tailscale:read`、`tailscale:write` |
| `netbird` | NetBird-Netzwerk | `netbird:read`、`netbird:write` |
| `easytier` | EasyTier-Netzwerk | `easytier:read`、`easytier:write` |
| `wireguard` | WireGuard-Netzwerk | `wireguard:read`、`wireguard:write` |
| `frp` | frp-Intranet-Durchleitung | `frp:read`、`frp:write` |
| `cloudflared` | Cloudflare-Tunnel | `cloudflared:read`、`cloudflared:write` |
| `ssl` | SSL-Zertifikate | `ssl:read`、`ssl:write` |
| `waf` | WAF-Firewall | `waf:read`、`waf:write` |
| `webservice` | Web-Dienst | `webservice:read`、`webservice:write` |
| `guard` | Einbruchschutz | `guard:read`、`guard:write` |
| `knock` | Port-Knocking | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Web-Terminal | `webterminal:read`、`webterminal:write` |
| `cron` | Geplante Aufgaben | `cron:read`、`cron:write` |
| `docker` | Docker-Verwaltung | `docker:read`、`docker:write` |
| `webdav` | WebDAV-Dienst | `webdav:read`、`webdav:write` |
| `ftp` | FTP-Dienst | `ftp:read`、`ftp:write` |
| `smb` | SMB-Dienst | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | Speicher-Einbindungen | `storage:read`、`storage:write` |
| `rclone` | rclone-Mount | `rclone:read`、`rclone:write` |
| `notify` | Benachrichtigungszentrale | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | Leistung | `perf:read`、`perf:write` |
| `uptime` | Verfügbarkeitsüberwachung | `uptime:read`、`uptime:write` |
| `nettools` | Netzwerkdiagnose | `nettools:read`、`nettools:write` |
| `backup` | Konfigurations-Backup | `backup:read`、`backup:write` |
| `status` | Systemstatus | `status:read` |
| `logs` | Systemprotokolle | `logs:read` |
| `metrics` | Metriken (Prometheus) | `metrics:read` |
| `import` | Lucky-Konfigurationsimport | `import:write` |
| `fileusers` | Gemeinsame Benutzer der Dateidienste | `fileusers:read`、`fileusers:write` |
| `dnscreds` | DNS-Anbieter-Zugangsdaten | `dnscreds:read`、`dnscreds:write` |

Wildcard-Schreibweise: `*:read` bedeutet Lesezugriff auf alle Module, `*:write` oder `*` bedeutet Lese- und Schreibzugriff auf alle Module.

## Portweiterleitung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/portforward/logs/sources` | `portforward:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/portforward/logs/export` | `portforward:read` | Modulprotokolle exportieren |
| GET | `/api/portforward/logs/context` | `portforward:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/portforward/logs/stats` | `portforward:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/portforward/logs/debug` | `portforward:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/portforward/logs/debug` | `portforward:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/portforward/logs` | `portforward:write` | Modulprotokolle leeren |
| GET | `/api/portforward/rules` | `portforward:read` | Portweiterleitungsregeln auflisten |
| POST | `/api/portforward/rules` | `portforward:write` | Portweiterleitungsregeln hinzufügen |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | Portweiterleitungsregeln duplizieren |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | Portweiterleitungsregeln ändern |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | Portweiterleitungsregeln löschen |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | Portweiterleitungsregeln aktivieren oder deaktivieren |
| PUT | `/api/portforward/rules-order` | `portforward:write` | Portweiterleitungsregeln neu anordnen |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | Im Stapel aktivieren oder deaktivieren: Portweiterleitungsregeln |
| POST | `/api/portforward/rules-delete` | `portforward:write` | Im Stapel löschen: Portweiterleitungsregeln |
| PUT | `/api/portforward/rules-group` | `portforward:write` | Gruppe mehrerer Einträge festlegen: Portweiterleitungsregeln |
| GET | `/api/portforward/settings` | `portforward:read` | Globale Portweiterleitungs-Einstellungen lesen |
| PUT | `/api/portforward/settings` | `portforward:write` | Globale Portweiterleitungs-Einstellungen speichern |

## Protokoll-Routing

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | Modulprotokolle exportieren |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | Modulprotokolle leeren |
| GET | `/api/protoroute/rules` | `protoroute:read` | Protokoll-Routing-Regel auflisten |
| POST | `/api/protoroute/rules` | `protoroute:write` | Protokoll-Routing-Regel hinzufügen |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | Protokoll-Routing-Regel duplizieren |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | Protokoll-Routing-Regel ändern |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | Protokoll-Routing-Regel löschen |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | Protokoll-Routing-Regel aktivieren oder deaktivieren |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | Protokoll-Routing-Regel neu anordnen |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | Im Stapel aktivieren oder deaktivieren: Protokoll-Routing-Regel |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | Im Stapel löschen: Protokoll-Routing-Regel |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | Gruppe mehrerer Einträge festlegen: Protokoll-Routing-Regel |
| GET | `/api/protoroute/settings` | `protoroute:read` | Einstellungen für Protokoll-Routing lesen |
| PUT | `/api/protoroute/settings` | `protoroute:write` | Einstellungen für Protokoll-Routing speichern |

## Dynamisches DNS

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/ddns/logs/sources` | `ddns:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/ddns/logs/export` | `ddns:read` | Modulprotokolle exportieren |
| GET | `/api/ddns/logs/context` | `ddns:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/ddns/logs/stats` | `ddns:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/ddns/logs/debug` | `ddns:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/ddns/logs/debug` | `ddns:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/ddns/logs` | `ddns:write` | Modulprotokolle leeren |
| GET | `/api/ddns/tasks` | `ddns:read` | DDNS-Aufgaben auflisten |
| POST | `/api/ddns/tasks` | `ddns:write` | DDNS-Aufgaben hinzufügen |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | DDNS-Aufgaben duplizieren |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | DDNS-Aufgaben ändern |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | DDNS-Aufgaben löschen |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | DDNS-Aufgaben aktivieren oder deaktivieren |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | DDNS-Aufgaben neu anordnen |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | Im Stapel aktivieren oder deaktivieren: DDNS-Aufgaben |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | Im Stapel löschen: DDNS-Aufgaben |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | Gruppe mehrerer Einträge festlegen: DDNS-Aufgaben |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | Eine DDNS-Aufgabe sofort synchronisieren |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | Einen Eintrag einer DDNS-Aufgabe löschen |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | DNS-Einträge einer DDNS-Aufgabe beim DNS-Anbieter löschen |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | DNS-Einträge einer Aufgabe neu anordnen und gruppieren |
| GET | `/api/ddns/providers` | `ddns:read` | Unterstützte DNS-Anbieter und ihre erforderlichen Parameter auflisten |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | Netzwerkschnittstellen und Adressen dieses Rechners auflisten |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | Geräte mit aktuellen DHCPv6-Leases von odhcpd auf OpenWrt auflisten (nach DUID gruppiert) |
| POST | `/api/ddns/iptest` | `ddns:write` | Ermittlung der öffentlichen IP testen |
| POST | `/api/ddns/test-webhook` | Nur Anmeldesitzung | Ruft den Webhook einmal mit der (ggf. noch nicht gespeicherten) Aufgabenkonfiguration auf; liefert Variablenwerte, die erzeugte Anfrage und die Antwort |
| GET | `/api/ddns/defaults` | `ddns:read` | DDNS-Standardwerte lesen |
| GET | `/api/ddns/settings` | `ddns:read` | Globale DDNS-Einstellungen lesen |
| PUT | `/api/ddns/settings` | `ddns:write` | Globale DDNS-Einstellungen speichern |

## STUN-Durchleitung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/stun/logs/sources` | `stun:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/stun/logs/export` | `stun:read` | Modulprotokolle exportieren |
| GET | `/api/stun/logs/context` | `stun:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/stun/logs/stats` | `stun:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/stun/logs/debug` | `stun:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/stun/logs/debug` | `stun:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/stun/logs/debug` | `stun:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/stun/logs` | `stun:write` | Modulprotokolle leeren |
| GET | `/api/stun/rules` | `stun:read` | STUN-Regeln auflisten |
| POST | `/api/stun/rules` | `stun:write` | STUN-Regeln hinzufügen |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | STUN-Regeln duplizieren |
| PUT | `/api/stun/rules/{key}` | `stun:write` | STUN-Regeln ändern |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | STUN-Regeln löschen |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | STUN-Regeln aktivieren oder deaktivieren |
| PUT | `/api/stun/rules-order` | `stun:write` | STUN-Regeln neu anordnen |
| PUT | `/api/stun/rules-enable` | `stun:write` | Im Stapel aktivieren oder deaktivieren: STUN-Regeln |
| POST | `/api/stun/rules-delete` | `stun:write` | Im Stapel löschen: STUN-Regeln |
| PUT | `/api/stun/rules-group` | `stun:write` | Gruppe mehrerer Einträge festlegen: STUN-Regeln |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | Eine STUN-Regel neu starten |
| GET | `/api/stun/netinterfaces` | `stun:read` | Netzwerkschnittstellen und Adressen dieses Rechners auflisten |
| GET | `/api/stun/settings` | `stun:read` | Globale STUN-Einstellungen lesen |
| PUT | `/api/stun/settings` | `stun:write` | Globale STUN-Einstellungen speichern |
| POST | `/api/stun/test-hook` | Nur Anmeldesitzung | Ruft den Webhook einmal auf oder führt das Skript einmal aus, mit einer (ggf. noch nicht gespeicherten) Konfiguration; liefert Variablenwerte und Anfrage und Antwort bzw. die Skriptausgabe |

## Tailscale-Netzwerk

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | Modulprotokolle exportieren |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | Modulprotokolle leeren |
| GET | `/api/tailscale/instances` | `tailscale:read` | Tailscale-Instanz auflisten |
| POST | `/api/tailscale/instances` | `tailscale:write` | Tailscale-Instanz hinzufügen |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Tailscale-Instanz duplizieren |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Tailscale-Instanz ändern |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Tailscale-Instanz löschen |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Tailscale-Instanz aktivieren oder deaktivieren |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Tailscale-Instanz neu anordnen |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Im Stapel aktivieren oder deaktivieren: Tailscale-Instanz |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Im Stapel löschen: Tailscale-Instanz |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Gruppe mehrerer Einträge festlegen: Tailscale-Instanz |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/tailscale/status` | `tailscale:read` | Verbindungsstatus aller Tailscale-Instanzen anzeigen |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | Verbindungsstatus einer Tailscale-Instanz anzeigen |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Tailscale-Instanz neu starten |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Tailscale-Instanz abmelden |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | Serve-/Funnel-Regeln einer Instanz und ihren Status anzeigen |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | Serve-/Funnel-Regeln einer Instanz speichern und anwenden |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | Die von einer Instanz bereitgestellten Tailscale Services und ihren Status anzeigen |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | Die von einer Instanz bereitgestellten Tailscale Services speichern und anwenden |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | Service-Definitionen jetzt erneut synchronisieren, einschließlich fehlgeschlagener Löschvorgänge |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | Eine vorhandene gleichnamige Service-Definition übernehmen; die Instanz aktualisiert sie danach und löscht sie zusammen mit dem Service |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Das Löschen einer Service-Definition aufgeben und sie im Tailnet behalten |
| GET | `/api/tailscale/settings` | `tailscale:read` | Tailscale-Programmeinstellungen lesen |
| PUT | `/api/tailscale/settings` | Nur Anmeldesitzung | Tailscale-Programmeinstellungen speichern |
| GET | `/api/tailscale/install` | `tailscale:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/tailscale/install` | `tailscale:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/tailscale/install/check` | `tailscale:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/tailscale/install` | `tailscale:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | Gespeicherte frühere Version löschen |
| POST | `/api/tailscale/reset` | `tailscale:write` | Standardeinstellungen des Moduls wiederherstellen |

## NetBird-Netzwerk

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/netbird/logs/sources` | `netbird:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/netbird/logs/export` | `netbird:read` | Modulprotokolle exportieren |
| GET | `/api/netbird/logs/context` | `netbird:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/netbird/logs/stats` | `netbird:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/netbird/logs/debug` | `netbird:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/netbird/logs/debug` | `netbird:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/netbird/logs` | `netbird:write` | Modulprotokolle leeren |
| GET | `/api/netbird/instances` | `netbird:read` | NetBird-Instanz auflisten |
| POST | `/api/netbird/instances` | `netbird:write` | NetBird-Instanz hinzufügen |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | NetBird-Instanz duplizieren |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | NetBird-Instanz ändern |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | NetBird-Instanz löschen |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | NetBird-Instanz aktivieren oder deaktivieren |
| PUT | `/api/netbird/instances-order` | `netbird:write` | NetBird-Instanz neu anordnen |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | Im Stapel aktivieren oder deaktivieren: NetBird-Instanz |
| POST | `/api/netbird/instances-delete` | `netbird:write` | Im Stapel löschen: NetBird-Instanz |
| PUT | `/api/netbird/instances-group` | `netbird:write` | Gruppe mehrerer Einträge festlegen: NetBird-Instanz |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/netbird/status` | `netbird:read` | Verbindungsstatus aller NetBird-Instanzen anzeigen |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | Verbindungsstatus einer NetBird-Instanz anzeigen |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | NetBird-Instanz neu starten |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | Von einer NetBird-Instanz abmelden |
| GET | `/api/netbird/settings` | `netbird:read` | NetBird-Programmeinstellungen lesen |
| PUT | `/api/netbird/settings` | Nur Anmeldesitzung | NetBird-Programmeinstellungen speichern |
| GET | `/api/netbird/install` | `netbird:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/netbird/install` | `netbird:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/netbird/install/check` | `netbird:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/netbird/install/rollback` | `netbird:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/netbird/install` | `netbird:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | Gespeicherte frühere Version löschen |
| POST | `/api/netbird/reset` | `netbird:write` | Standardeinstellungen des Moduls wiederherstellen |

## EasyTier-Netzwerk

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/easytier/logs/sources` | `easytier:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/easytier/logs/export` | `easytier:read` | Modulprotokolle exportieren |
| GET | `/api/easytier/logs/context` | `easytier:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/easytier/logs/stats` | `easytier:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/easytier/logs/debug` | `easytier:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/easytier/logs/debug` | `easytier:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/easytier/logs` | `easytier:write` | Modulprotokolle leeren |
| GET | `/api/easytier/instances` | `easytier:read` | EasyTier-Instanz auflisten |
| POST | `/api/easytier/instances` | `easytier:write` | EasyTier-Instanz hinzufügen |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | EasyTier-Instanz duplizieren |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | EasyTier-Instanz ändern |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | EasyTier-Instanz löschen |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | EasyTier-Instanz aktivieren oder deaktivieren |
| PUT | `/api/easytier/instances-order` | `easytier:write` | EasyTier-Instanz neu anordnen |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | Im Stapel aktivieren oder deaktivieren: EasyTier-Instanz |
| POST | `/api/easytier/instances-delete` | `easytier:write` | Im Stapel löschen: EasyTier-Instanz |
| PUT | `/api/easytier/instances-group` | `easytier:write` | Gruppe mehrerer Einträge festlegen: EasyTier-Instanz |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/easytier/status` | `easytier:read` | Laufstatus aller EasyTier-Instanzen anzeigen |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | Laufstatus einer EasyTier-Instanz anzeigen |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | EasyTier-Instanz neu starten |
| GET | `/api/easytier/settings` | `easytier:read` | EasyTier-Programmeinstellungen lesen |
| PUT | `/api/easytier/settings` | Nur Anmeldesitzung | EasyTier-Programmeinstellungen speichern |
| GET | `/api/easytier/install` | `easytier:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/easytier/install` | `easytier:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/easytier/install/check` | `easytier:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/easytier/install/rollback` | `easytier:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/easytier/install` | `easytier:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | Gespeicherte frühere Version löschen |
| POST | `/api/easytier/reset` | `easytier:write` | Standardeinstellungen des Moduls wiederherstellen |

## WireGuard-Netzwerk

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | Modulprotokolle exportieren |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | Modulprotokolle leeren |
| GET | `/api/wireguard/instances` | `wireguard:read` | WireGuard-Schnittstellen auflisten |
| POST | `/api/wireguard/instances` | `wireguard:write` | WireGuard-Schnittstelle hinzufügen |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | WireGuard-Schnittstellen duplizieren |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | WireGuard-Schnittstellen ändern |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | WireGuard-Schnittstellen löschen |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | WireGuard-Schnittstellen aktivieren oder deaktivieren |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | WireGuard-Schnittstellen neu anordnen |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | Im Stapel aktivieren oder deaktivieren: WireGuard-Schnittstellen |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | Im Stapel löschen: WireGuard-Schnittstellen |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | Gruppe mehrerer Einträge festlegen: WireGuard-Schnittstellen |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/wireguard/status` | `wireguard:read` | Laufzeitstatus aller WireGuard-Schnittstellen anzeigen |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | Laufzeitstatus einer WireGuard-Schnittstelle anzeigen |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | WireGuard-Schnittstelle neu erstellen |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | Konfigurationsdatei des Peers exportieren |
| POST | `/api/wireguard/keypair` | `wireguard:write` | WireGuard-Schlüsselpaar erzeugen |
| POST | `/api/wireguard/psk` | `wireguard:write` | Pre-Shared Key erzeugen |
| POST | `/api/wireguard/reset` | `wireguard:write` | Standardeinstellungen des Moduls wiederherstellen |

## frp-Intranet-Durchleitung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/frp/logs/sources` | `frp:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/frp/logs/export` | `frp:read` | Modulprotokolle exportieren |
| GET | `/api/frp/logs/context` | `frp:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/frp/logs/stats` | `frp:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/frp/logs/debug` | `frp:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/frp/logs/debug` | `frp:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/frp/logs/debug` | `frp:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/frp/logs` | `frp:write` | Modulprotokolle leeren |
| GET | `/api/frp/clients` | `frp:read` | frp-Client auflisten |
| POST | `/api/frp/clients` | `frp:write` | frp-Client hinzufügen |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | frp-Client duplizieren |
| PUT | `/api/frp/clients/{key}` | `frp:write` | frp-Client ändern |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | frp-Client löschen |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | frp-Client aktivieren oder deaktivieren |
| PUT | `/api/frp/clients-order` | `frp:write` | frp-Client neu anordnen |
| PUT | `/api/frp/clients-enable` | `frp:write` | Im Stapel aktivieren oder deaktivieren: frp-Client |
| POST | `/api/frp/clients-delete` | `frp:write` | Im Stapel löschen: frp-Client |
| PUT | `/api/frp/clients-group` | `frp:write` | Gruppe mehrerer Einträge festlegen: frp-Client |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/frp/servers` | `frp:read` | frp-Server auflisten |
| POST | `/api/frp/servers` | `frp:write` | frp-Server hinzufügen |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | frp-Server duplizieren |
| PUT | `/api/frp/servers/{key}` | `frp:write` | frp-Server ändern |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | frp-Server löschen |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | frp-Server aktivieren oder deaktivieren |
| PUT | `/api/frp/servers-order` | `frp:write` | frp-Server neu anordnen |
| PUT | `/api/frp/servers-enable` | `frp:write` | Im Stapel aktivieren oder deaktivieren: frp-Server |
| POST | `/api/frp/servers-delete` | `frp:write` | Im Stapel löschen: frp-Server |
| PUT | `/api/frp/servers-group` | `frp:write` | Gruppe mehrerer Einträge festlegen: frp-Server |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/frp/proxies` | `frp:read` | frp-Proxys auflisten |
| POST | `/api/frp/proxies` | `frp:write` | frp-Proxys hinzufügen |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | frp-Proxys duplizieren |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | frp-Proxys ändern |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | frp-Proxys löschen |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | frp-Proxys aktivieren oder deaktivieren |
| PUT | `/api/frp/proxies-order` | `frp:write` | frp-Proxys neu anordnen |
| PUT | `/api/frp/proxies-enable` | `frp:write` | Im Stapel aktivieren oder deaktivieren: frp-Proxys |
| POST | `/api/frp/proxies-delete` | `frp:write` | Im Stapel löschen: frp-Proxys |
| PUT | `/api/frp/proxies-group` | `frp:write` | Gruppe mehrerer Einträge festlegen: frp-Proxys |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/frp/import` | `frp:write` | Vorhandene frpc-/frps-Konfiguration importieren (unterstützt altes ini und neues toml); bei apply false nur Vorschau |
| GET | `/api/frp/status` | `frp:read` | Status aller aktivierten Instanzen abrufen (Proxy-Status von frpc und Übersicht von frps) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | Proxys, Clients und Verbindungsquellen einer frps-Instanz abrufen |
| GET | `/api/frp/install` | `frp:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/frp/install` | `frp:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/frp/install/check` | `frp:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/frp/install/rollback` | `frp:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/frp/install` | `frp:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | Gespeicherte frühere Version löschen |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | frpc-Instanz neu starten |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | frps-Instanz neu starten |
| GET | `/api/frp/settings` | `frp:read` | Programmpfade und Versionen abrufen |
| PUT | `/api/frp/settings` | `frp:write` | Programmpfade speichern |
| POST | `/api/frp/reset` | `frp:write` | Standardeinstellungen des Moduls wiederherstellen |

## Cloudflare-Tunnel

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | Modulprotokolle exportieren |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | Modulprotokolle leeren |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | Cloudflare-Tunnel auflisten |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Cloudflare-Tunnel hinzufügen |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Cloudflare-Tunnel duplizieren |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Cloudflare-Tunnel ändern |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Cloudflare-Tunnel löschen |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Cloudflare-Tunnel aktivieren oder deaktivieren |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Cloudflare-Tunnel neu anordnen |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Im Stapel aktivieren oder deaktivieren: Cloudflare-Tunnel |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Im Stapel löschen: Cloudflare-Tunnel |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Gruppe mehrerer Einträge festlegen: Cloudflare-Tunnel |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Einen Cloudflare-Tunnel neu starten |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | Routen eines Token-Tunnels lesen |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | Routen eines Token-Tunnels speichern |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Cloudflare-Tunnel-Einstellungen lesen |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Cloudflare-Tunnel-Einstellungen speichern |
| GET | `/api/cloudflared/install` | `cloudflared:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/cloudflared/install` | `cloudflared:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | Gespeicherte frühere Version löschen |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | Standardeinstellungen des Moduls wiederherstellen |

## SSL-Zertifikate

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/ssl/logs/sources` | `ssl:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/ssl/logs/export` | `ssl:read` | Modulprotokolle exportieren |
| GET | `/api/ssl/logs/context` | `ssl:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/ssl/logs/stats` | `ssl:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/ssl/logs/debug` | `ssl:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/ssl/logs/debug` | `ssl:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/ssl/logs` | `ssl:write` | Modulprotokolle leeren |
| GET | `/api/ssl/certs` | `ssl:read` | Zertifikate auflisten |
| POST | `/api/ssl/certs` | `ssl:write` | Zertifikate hinzufügen |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | Zertifikate duplizieren |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | Zertifikate ändern |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | Zertifikate löschen |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | Zertifikate aktivieren oder deaktivieren |
| PUT | `/api/ssl/certs-order` | `ssl:write` | Zertifikate neu anordnen |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | Im Stapel aktivieren oder deaktivieren: Zertifikate |
| POST | `/api/ssl/certs-delete` | `ssl:write` | Im Stapel löschen: Zertifikate |
| PUT | `/api/ssl/certs-group` | `ssl:write` | Gruppe mehrerer Einträge festlegen: Zertifikate |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | Zertifikat sofort ausstellen oder erneuern |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | Zertifikat und privaten Schlüssel herunterladen |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | Zertifikat jetzt bereitstellen |
| POST | `/api/ssl/test-script` | `ssl:write` | Führt das Zertifikatsänderungs-Skript einmal mit den (ggf. noch nicht gespeicherten) Ablage-Einstellungen aus; liefert Variablenwerte, Exit-Code und Ausgabe |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | Verfügbare Bereitstellungsziele auflisten |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | fnOS-Systemzertifikate auflisten |
| GET | `/api/ssl/providers` | `ssl:read` | Unterstützte DNS-Validierungsanbieter auflisten |
| GET | `/api/ssl/settings` | `ssl:read` | Globale Zertifikatseinstellungen lesen |
| PUT | `/api/ssl/settings` | `ssl:write` | Globale Zertifikatseinstellungen speichern |

## WAF-Firewall

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/waf/logs/sources` | `waf:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/waf/logs/export` | `waf:read` | Modulprotokolle exportieren |
| GET | `/api/waf/logs/context` | `waf:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/waf/logs/stats` | `waf:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/waf/logs/debug` | `waf:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/waf/logs/debug` | `waf:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/waf/logs/debug` | `waf:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/waf/logs` | `waf:write` | Modulprotokolle leeren |
| GET | `/api/waf/instances` | `waf:read` | WAF-Instanzen auflisten |
| POST | `/api/waf/instances` | `waf:write` | WAF-Instanzen hinzufügen |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | WAF-Instanzen duplizieren |
| PUT | `/api/waf/instances/{key}` | `waf:write` | WAF-Instanzen ändern |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | WAF-Instanzen löschen |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | WAF-Instanzen aktivieren oder deaktivieren |
| PUT | `/api/waf/instances-order` | `waf:write` | WAF-Instanzen neu anordnen |
| PUT | `/api/waf/instances-enable` | `waf:write` | Im Stapel aktivieren oder deaktivieren: WAF-Instanzen |
| POST | `/api/waf/instances-delete` | `waf:write` | Im Stapel löschen: WAF-Instanzen |
| PUT | `/api/waf/instances-group` | `waf:write` | Gruppe mehrerer Einträge festlegen: WAF-Instanzen |
| POST | `/api/waf/safeline/test` | `waf:write` | SafeLine-Erkennungs-Engine testen |
| GET | `/api/waf/crs` | `waf:read` | OWASP-CRS-Regeldateien auflisten |
| GET | `/api/waf/crs/{file}` | `waf:read` | Eine CRS-Regeldatei lesen |

## Web-Dienst

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/webservice/logs/sources` | `webservice:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/webservice/logs/export` | `webservice:read` | Modulprotokolle exportieren |
| GET | `/api/webservice/logs/context` | `webservice:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/webservice/logs/stats` | `webservice:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/webservice/logs/debug` | `webservice:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/webservice/logs/debug` | `webservice:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/webservice/logs` | `webservice:write` | Modulprotokolle leeren |
| GET | `/api/webservice/listeners` | `webservice:read` | Web-Dienst lauscht auflisten |
| POST | `/api/webservice/listeners` | `webservice:write` | Web-Dienst lauscht hinzufügen |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Web-Dienst lauscht duplizieren |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Web-Dienst lauscht ändern |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Web-Dienst lauscht löschen |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Web-Dienst lauscht aktivieren oder deaktivieren |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Web-Dienst lauscht neu anordnen |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Im Stapel aktivieren oder deaktivieren: Web-Dienst lauscht |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Im Stapel löschen: Web-Dienst lauscht |
| GET | `/api/webservice/iplists` | `webservice:read` | Abonnierte IP-Listen auflisten |
| POST | `/api/webservice/iplists` | `webservice:write` | Abonnierte IP-Liste hinzufügen |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | Abonnierte IP-Liste duplizieren |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | Abonnierte IP-Liste ändern |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | Abonnierte IP-Liste löschen |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | Abonnierte IP-Liste aktivieren oder deaktivieren |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | Abonnierte IP-Liste neu anordnen |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | Im Stapel aktivieren oder deaktivieren: Abonnierte IP-Liste |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | Im Stapel löschen: Abonnierte IP-Liste |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | Abonnierte IP-Liste jetzt aktualisieren |
| GET | `/api/webservice/errorpages` | `webservice:read` | Liste der benutzerdefinierten Fehlerseiten (ohne Seiteninhalt) |
| POST | `/api/webservice/errorpages` | `webservice:write` | Benutzerdefinierte Fehlerseite hinzufügen: Hochgeladene Seiten werden vor dem Speichern bereinigt; bei Dateiseiten wird geprüft, ob die Datei verfügbar ist |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | Benutzerdefinierte Fehlerseite lesen (einschließlich Seiteninhalt) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | Benutzerdefinierte Fehlerseite ändern |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | Benutzerdefinierte Fehlerseite löschen (abgelehnt, solange Seiten sie noch verwenden) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | Prüft Sicherheit und Verwendbarkeit einer Seite und erzeugt eine Vorschau, ohne zu speichern |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | Vorschau des Standardstils und aller integrierten Stile; ?code= legt den Statuscode fest (Standard 502) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | Vorschau einer benutzerdefinierten Fehlerseite; ?code= legt den Statuscode fest (Standard 502) |
| GET | `/api/webservice/panels` | `webservice:read` | Navigationspanels auflisten |
| POST | `/api/webservice/panels` | `webservice:write` | Navigationspanels hinzufügen |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | Navigationspanels duplizieren |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | Navigationspanels ändern |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | Navigationspanels löschen |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | Navigationspanels aktivieren oder deaktivieren |
| PUT | `/api/webservice/panels-order` | `webservice:write` | Navigationspanels neu anordnen |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | Im Stapel aktivieren oder deaktivieren: Navigationspanels |
| POST | `/api/webservice/panels-delete` | `webservice:write` | Im Stapel löschen: Navigationspanels |
| PUT | `/api/webservice/panels-group` | `webservice:write` | Gruppe mehrerer Einträge festlegen: Navigationspanels |
| POST | `/api/webservice/panels/preview` | `webservice:write` | Vorschau des Navigationspanels |
| GET | `/api/webservice/panels/icons` | `webservice:read` | Eingebaute Symbole für Navigationspanels |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Sun-Panel-Konfiguration umwandeln |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | Ruft ein Website-Symbol über die Link-Adressen ab: probiert die Adressen der Reihe nach, liest die in der Seite und ihrem Web App Manifest angegebenen Symbole, greift sonst auf /favicon.ico zurück und gibt ein data:image-Bild zurück, ohne zu speichern. Adressen müssen http/https sein und dürfen keine Variablen enthalten |
| GET | `/api/webservice/maintenance` | `webservice:read` | Wartungspläne auflisten |
| POST | `/api/webservice/maintenance` | `webservice:write` | Wartungspläne hinzufügen |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | Wartungspläne duplizieren |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | Wartungspläne ändern |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | Wartungspläne löschen |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | Wartungspläne aktivieren oder deaktivieren |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | Wartungspläne neu anordnen |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | Im Stapel aktivieren oder deaktivieren: Wartungspläne |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | Im Stapel löschen: Wartungspläne |
| GET | `/api/webservice/users` | `webservice:read` | Gemeinsame Benutzer und OIDC-Identitätsanbieter lesen |
| PUT | `/api/webservice/users` | `webservice:write` | Gemeinsame Benutzer und OIDC-Identitätsanbieter speichern, Sites gesammelt einstellen |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | Löscht einen Passkey eines gemeinsamen Benutzers (id ist die ID des Benutzers, cred die Passkey-ID); Passkeys können nur vom Benutzer selbst registriert werden, Administratoren können sie nur löschen, z. B. bei Geräteverlust |
| POST | `/api/webservice/sites/batch` | `webservice:write` | Sammelaktionen für Sites: aktivieren, deaktivieren, löschen, Domains hinzufügen, entfernen oder ersetzen, einige Optionen ändern oder zu einem anderen Listener verschieben; gespeichert wird nur, wenn alle Sites die Prüfung bestehen, schlägt eine fehl, wird nichts geändert |
| GET | `/api/webservice/cache` | `webservice:read` | Anzahl der Einträge und Größe des Antwort-Caches der Site (?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | Leert den Antwort-Cache der Site: path leer lassen, um alles zu leeren, sonst nur Einträge, deren Pfad passt (gleiche Schreibweise wie Pfade von Cache-Regeln, * wird unterstützt) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | Rotiert den ECH-Schlüssel des Listeners: Der neue Schlüssel gilt sofort, der vorherige entschlüsselt weiter; liefert die Listener-Ansicht, in der ech.configList die neue, im HTTPS-Eintrag zu veröffentlichende Konfiguration ist |
| POST | `/api/webservice/import/nginx` | `webservice:write` | nginx-Konfiguration importieren |
| GET | `/api/webservice/settings` | `webservice:read` | Globale Web-Dienst-Einstellungen lesen |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | TOTP-Geheimnisse der gemeinsamen Benutzer im Klartext anzeigen (nach Benutzername) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | Client Secrets der Drittanbieter-Anmeldungen im Klartext anzeigen (nach Kennung der Anmeldemethode) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | Auth-Markierungsschlüssel im Klartext anzeigen (authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | Neuen TOTP-Schlüssel für einen gemeinsamen Benutzer erzeugen (nicht gespeichert; wirksam nach dem Speichern) |
| PUT | `/api/webservice/settings` | `webservice:write` | Globale Web-Dienst-Einstellungen speichern |
| GET | `/api/webservice/stats` | `webservice:read` | Minutenstatistik einer Site (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Metriken im Prometheus-Textformat |
| GET | `/api/webservice/topology` | `webservice:read` | Topologie-Snapshot der Webdienste |
| GET | `/api/webservice/route-match` | `webservice:read` | Probeabgleich der Anfrageroute: Zu einer Zugriffsadresse (?url=&method=&listener=&ip=) werden Listener, Site, Pfadregel und Grund geliefert, in die eine Anfrage laufen würde; das Ergebnis stammt von den laufenden Listenern und entspricht der tatsächlichen Verarbeitung, Schritte, die von Besucheradresse, Anmeldestatus usw. abhängen, sind als zur Laufzeit entschieden markiert |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | Auswirkung einer Zertifikatsänderung (?cert=Zertifikat-key): listet die Site-Domains auf, die aktuell über dieses Zertifikat per HTTPS bedient werden, sowie die Zertifikate, die der Handshake nach dem Löschen oder Deaktivieren stattdessen verwenden würde (leer, wenn es keinen Ersatz gibt) |
| GET | `/api/webservice/site-templates` | `webservice:read` | Eine vorhandene Site als Vorlage verwenden: listet die Einstellungen auf, die eine Reverse-Proxy-Site übernehmen kann (site, gleiche Struktur wie die Site-Konfiguration); key, Name, Domains, Backends, Notizen, Konten und Passwörter, Freigabelinks, Backends pro Pfad, „Nach Benutzer verteilen“, ausgehender Proxy, Site-Symbol und Eintrag „Nach Anmeldung freigeben“ sind entfernt; omitted nennt die Felder, die die Site setzt, die Vorlage aber nicht übernimmt |
| GET | `/api/webservice/visitors` | `webservice:read` | Liste der Besucherprüfung |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | Prüfeintrag eines Besuchers |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | Einträge der Besucherprüfung löschen |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | Einstellungen und Speicherstatus der Besucherprüfung lesen |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | Einstellungen der Besucherprüfung speichern |
| GET | `/api/webservice/topology/replay` | `webservice:read` | Übersicht der Topologie-Wiedergabe |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | Topologie-Wiedergabe zu einem Zeitpunkt |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | Einstellungen der Topologie-Wiedergabe ändern |
| GET | `/api/webservice/loginpage` | `webservice:read` | Erscheinungsbild der Web-Authentifizierungsseiten (Anmeldung, Passwortänderung, Passkey-Verwaltung) und Liste der integrierten Stile lesen |
| PUT | `/api/webservice/loginpage` | `webservice:write` | Erscheinungsbild der Web-Authentifizierungsseiten speichern: Stil, Akzentfarbe, Hintergrundbild, Logo, Titel, Beschreibung, Branding in der Fußzeile und eigenes CSS |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | Vorschauen der Anmeldeseite für ein (auch noch nicht gespeichertes) Erscheinungsbild erzeugen; ist styles leer, werden der Standardstil und alle integrierten Stile erzeugt |
| POST | `/api/webservice/diagnose` | `webservice:write` | Website-Prüfung |
| GET | `/api/webservice/connections` | `webservice:read` | Laufende und kürzlich beendete lange Anfragen einer Site (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | Eine laufende Anfrage einer Website trennen und optional ihre Quelladresse sperren (banSeconds -1 bedeutet dauerhaft) |
| GET | `/api/webservice/bans` | `webservice:read` | Aktuell gesperrte IPs |
| POST | `/api/webservice/bans` | `webservice:write` | IP manuell sperren (seconds: 0 bedeutet 24 Stunden, -1 bedeutet dauerhaft) |
| DELETE | `/api/webservice/bans` | `webservice:write` | Sperre aufheben (body ist {"key": Adresse}) |
| GET | `/api/webservice/geoip` | `webservice:read` | GeoIP-Datenbankstatus |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | GeoIP-Datenbank hochladen (multipart-Feld file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | GeoIP-Datenbank (.mmdb) von einer Adresse herunterladen |
| DELETE | `/api/webservice/geoip` | `webservice:write` | GeoIP-Datenbank entfernen |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | ASN-Datenbankstatus |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | Alle ASN-Nummern und Organisationen in der geladenen ASN-Datenbank durchsuchen (?q=Suchbegriff&ids=Liste&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | ASN-Datenbank hochladen (multipart-Feld file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | ASN-Datenbank (.mmdb) von URL herunterladen |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | ASN-Datenbank entfernen |

## Einbruchschutz

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/guard/logs/sources` | `guard:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/guard/logs/export` | `guard:read` | Modulprotokolle exportieren |
| GET | `/api/guard/logs/context` | `guard:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/guard/logs/stats` | `guard:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/guard/logs/debug` | `guard:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/guard/logs/debug` | `guard:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/guard/logs/debug` | `guard:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/guard/logs` | `guard:write` | Modulprotokolle leeren |
| GET | `/api/guard/jails` | `guard:read` | Einbruchschutz-Regel auflisten |
| POST | `/api/guard/jails` | `guard:write` | Einbruchschutz-Regel hinzufügen |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | Einbruchschutz-Regel duplizieren |
| PUT | `/api/guard/jails/{key}` | `guard:write` | Einbruchschutz-Regel ändern |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | Einbruchschutz-Regel löschen |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | Einbruchschutz-Regel aktivieren oder deaktivieren |
| PUT | `/api/guard/jails-order` | `guard:write` | Einbruchschutz-Regel neu anordnen |
| PUT | `/api/guard/jails-enable` | `guard:write` | Im Stapel aktivieren oder deaktivieren: Einbruchschutz-Regel |
| POST | `/api/guard/jails-delete` | `guard:write` | Im Stapel löschen: Einbruchschutz-Regel |
| PUT | `/api/guard/jails-group` | `guard:write` | Gruppe mehrerer Einträge festlegen: Einbruchschutz-Regel |
| GET | `/api/guard/presets` | `guard:read` | Regelvorlagen für gängige Dienste |
| POST | `/api/guard/jails/test` | `guard:write` | Protokollregel mit Beispielen testen |
| GET | `/api/guard/status` | `guard:read` | Status der Firewall-Synchronisierung und Umgebung |
| GET | `/api/guard/settings` | `guard:read` | Globale Einstellungen |
| PUT | `/api/guard/settings` | `guard:write` | Globale Einstellungen ändern |
| GET | `/api/guard/bans` | `guard:read` | Derzeit gesperrte IPs |
| POST | `/api/guard/bans` | `guard:write` | IP oder Netzwerk manuell sperren (seconds: 0 verwendet die Standarddauer, -1 bedeutet dauerhaft) |
| DELETE | `/api/guard/bans` | `guard:write` | Sperre aufheben (body ist {"key": Adresse}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Von Gately in die System-Firewall geschriebene Regeln (Text) |

## Port-Knocking

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/knock/logs/sources` | `knock:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/knock/logs/export` | `knock:read` | Modulprotokolle exportieren |
| GET | `/api/knock/logs/context` | `knock:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/knock/logs/stats` | `knock:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/knock/logs/debug` | `knock:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/knock/logs/debug` | `knock:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/knock/logs/debug` | `knock:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/knock/logs` | `knock:write` | Modulprotokolle leeren |
| GET | `/api/knock/rules` | `knock:read` | Port-Knocking-Regeln auflisten |
| POST | `/api/knock/rules` | `knock:write` | Port-Knocking-Regeln hinzufügen |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | Port-Knocking-Regeln duplizieren |
| PUT | `/api/knock/rules/{key}` | `knock:write` | Port-Knocking-Regeln ändern |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | Port-Knocking-Regeln löschen |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | Port-Knocking-Regeln aktivieren oder deaktivieren |
| PUT | `/api/knock/rules-order` | `knock:write` | Port-Knocking-Regeln neu anordnen |
| PUT | `/api/knock/rules-enable` | `knock:write` | Im Stapel aktivieren oder deaktivieren: Port-Knocking-Regeln |
| POST | `/api/knock/rules-delete` | `knock:write` | Im Stapel löschen: Port-Knocking-Regeln |
| PUT | `/api/knock/rules-group` | `knock:write` | Gruppe mehrerer Einträge festlegen: Port-Knocking-Regeln |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/knock/settings` | `knock:read` | Globale Einstellungen |
| PUT | `/api/knock/settings` | `knock:write` | Globale Einstellungen ändern |
| GET | `/api/knock/status` | `knock:read` | Lauschen, Firewall-Sperrstatus und aktuell gültige Berechtigungen |
| DELETE | `/api/knock/grants` | `knock:write` | Freigabe widerrufen (body ist {"addr": Adresse, "rule": Regel-Key}; bei leerem rule werden alle Freigaben dieser Adresse widerrufen; die Adresse einer Netzfreigabe wird als Adresse/Präfixlänge angegeben) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Von Gately in die System-Firewall geschriebene Sperrregeln (Text) |

## Wake-on-LAN

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/wol/logs/sources` | `wol:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/wol/logs/export` | `wol:read` | Modulprotokolle exportieren |
| GET | `/api/wol/logs/context` | `wol:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/wol/logs/stats` | `wol:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/wol/logs/debug` | `wol:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/wol/logs/debug` | `wol:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/wol/logs/debug` | `wol:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/wol/logs` | `wol:write` | Modulprotokolle leeren |
| GET | `/api/wol/devices` | `wol:read` | Gerät aufwecken auflisten |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | Gerät aufwecken hinzufügen |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | Gerät aufwecken duplizieren |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | Gerät aufwecken ändern |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | Gerät aufwecken löschen |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | Gerät aufwecken aktivieren oder deaktivieren |
| PUT | `/api/wol/devices-order` | `wol:write` | Gerät aufwecken neu anordnen |
| PUT | `/api/wol/devices-enable` | `wol:write` | Im Stapel aktivieren oder deaktivieren: Gerät aufwecken |
| POST | `/api/wol/devices-delete` | `wol:write` | Im Stapel löschen: Gerät aufwecken |
| PUT | `/api/wol/devices-group` | `wol:write` | Gruppe mehrerer Einträge festlegen: Gerät aufwecken |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | Wake-on-LAN-Magic-Packet an ein Gerät senden |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | Fernabschaltung (die Agent-Methode kann auch neu starten und in den Ruhezustand versetzen) |
| GET | `/api/wol/agents` | `wol:read` | Verbindungsinformationen der Agents, indiziert nach Geräte-key |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | Agent-Token neu generieren; verbundene Agents werden sofort getrennt |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | Agent-Skript herunterladen (gately-agent.sh oder gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | SHA-256 der Agent-Skripte nach Dateiname; Installationsbefehle prüfen damit das heruntergeladene Skript |
| GET | `/api/wol/status` | `wol:read` | Online-Status eines Geräts anzeigen |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | SSH-Verbindungen für Fern-Herunterfahren auflisten |
| GET | `/api/wol/bemfa` | `wol:read` | Bemfa-Einstellungen und Verbindungsstatus |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Privaten Bemfa-Schlüssel anzeigen |
| PUT | `/api/wol/bemfa` | `wol:write` | Bemfa-Einstellungen ändern |
| POST | `/api/wol/public/agent/poll` | Ohne Anmeldung | Long Polling des Wake-on-LAN-Agents nach Befehlen |
| POST | `/api/wol/public/agent/ack` | Ohne Anmeldung | Wake-on-LAN-Agent bestätigt einen Befehl oder meldet sein Ergebnis |
| GET | `/api/wol/public/agent/{name}` | Ohne Anmeldung | Wake-on-LAN-Agent-Skript herunterladen |
| POST | `/api/wol/public/agent/{name}` | Ohne Anmeldung | Wake-on-LAN-Agent-Skript herunterladen |

## Web-Terminal

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | Modulprotokolle exportieren |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | Modulprotokolle leeren |
| GET | `/api/webterminal/connections` | `webterminal:read` | Terminalverbindungen auflisten |
| POST | `/api/webterminal/connections` | `webterminal:write` | Terminalverbindungen hinzufügen |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | Terminalverbindungen duplizieren |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | Terminalverbindungen ändern |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | Terminalverbindungen löschen |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | Terminalverbindungen aktivieren oder deaktivieren |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | Terminalverbindungen neu anordnen |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | Im Stapel aktivieren oder deaktivieren: Terminalverbindungen |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | Im Stapel löschen: Terminalverbindungen |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | Gruppe mehrerer Einträge festlegen: Terminalverbindungen |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | Geheimnisse im Klartext anzeigen |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | Gespeicherten Host-Schlüssel löschen |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | Gespeicherte Verbindung testen |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | Temporäre Verbindungsparameter testen |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | Schnellzugriff für Verbindungen festlegen |
| GET | `/api/webterminal/credentials` | `webterminal:read` | Terminal-Anmeldevorlage auflisten |
| POST | `/api/webterminal/credentials` | `webterminal:write` | Terminal-Anmeldevorlage hinzufügen |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | Terminal-Anmeldevorlage duplizieren |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | Terminal-Anmeldevorlage ändern |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | Terminal-Anmeldevorlage löschen |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | Terminal-Anmeldevorlage aktivieren oder deaktivieren |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | Terminal-Anmeldevorlage neu anordnen |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | Im Stapel aktivieren oder deaktivieren: Terminal-Anmeldevorlage |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | Im Stapel löschen: Terminal-Anmeldevorlage |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | Terminalsitzung öffnen (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | An bestehende Terminalsitzung anbinden (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | Terminalsitzungen auflisten |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | Details einer Terminalsitzung anzeigen |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | Notiz einer Terminalsitzung ändern |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | Statistik der Terminalsitzungen anzeigen |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | Terminalsitzung schließen |
| GET | `/api/webterminal/security` | Nur Anmeldesitzung | Status der Terminal-Sicherheitseinstellungen anzeigen |
| POST | `/api/webterminal/security/agreement` | Nur Anmeldesitzung | Terminal-Nutzungsvereinbarung bestätigen |
| POST | `/api/webterminal/security/2fa/setup` | Nur Anmeldesitzung | Schlüssel für Zwei-Faktor-Authentifizierung des Terminals erzeugen |
| POST | `/api/webterminal/security/2fa/enable` | Nur Anmeldesitzung | Zwei-Faktor-Authentifizierung des Terminals aktivieren |
| POST | `/api/webterminal/security/2fa/disable` | Nur Anmeldesitzung | Zwei-Faktor-Authentifizierung des Terminals deaktivieren |
| POST | `/api/webterminal/security/verify2fa` | Nur Anmeldesitzung | Code der Zwei-Faktor-Authentifizierung des Terminals prüfen |
| GET | `/api/webterminal/security/check2fa` | Nur Anmeldesitzung | Prüfen, ob die Zwei-Faktor-Authentifizierung des Terminals bestanden wurde |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | Remote-Verzeichnis auflisten |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | Remote-Datei lesen |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | Remote-Datei schreiben |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | Datei auf den Remote-Host hochladen |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | Remote-Verzeichnis erstellen |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | Leere Remote-Datei erstellen |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | Remote-Datei umbenennen oder verschieben |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | Remote-Datei kopieren |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | Berechtigungen einer Remote-Datei ändern |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | Remote-Datei löschen |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | Datei auf dem Remote-Host komprimieren |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | Datei auf dem Remote-Host entpacken |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | Inhalt eines Remote-Archivs in der Vorschau anzeigen |
| GET | `/api/webterminal/settings` | `webterminal:read` | Web-Terminal-Einstellungen lesen |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Web-Terminal-Einstellungen speichern |
| GET | `/api/webterminal/shells` | `webterminal:read` | Auf diesem Rechner verfügbare Shells auflisten |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | Globale Schnellbefehle lesen |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | Globale Schnellbefehle speichern |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | Split-Layout lesen |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | Split-Layout speichern |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | Split-Layout zurücksetzen |

## Geplante Aufgaben

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/cron/logs/sources` | `cron:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/cron/logs/export` | `cron:read` | Modulprotokolle exportieren |
| GET | `/api/cron/logs/context` | `cron:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/cron/logs/stats` | `cron:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/cron/logs/debug` | `cron:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/cron/logs/debug` | `cron:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/cron/logs/debug` | `cron:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/cron/logs` | `cron:write` | Modulprotokolle leeren |
| GET | `/api/cron/tasks` | `cron:read` | Geplante Aufgaben auflisten |
| POST | `/api/cron/tasks` | `cron:write` | Geplante Aufgaben hinzufügen |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | Geplante Aufgaben duplizieren |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | Geplante Aufgaben ändern |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | Geplante Aufgaben löschen |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | Geplante Aufgaben aktivieren oder deaktivieren |
| PUT | `/api/cron/tasks-order` | `cron:write` | Geplante Aufgaben neu anordnen |
| PUT | `/api/cron/tasks-enable` | `cron:write` | Im Stapel aktivieren oder deaktivieren: Geplante Aufgaben |
| POST | `/api/cron/tasks-delete` | `cron:write` | Im Stapel löschen: Geplante Aufgaben |
| PUT | `/api/cron/tasks-group` | `cron:write` | Gruppe mehrerer Einträge festlegen: Geplante Aufgaben |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | Eine geplante Aufgabe sofort ausführen |
| POST | `/api/cron/test` | Nur Anmeldesitzung | Führt eine (ggf. noch nicht gespeicherte) Aufgabe einmal testweise aus (ohne Verlaufseintrag und Wiederholung); liefert Variablenwerte und Anfrage und Antwort bzw. die Befehlsausgabe |
| POST | `/api/cron/parse` | `cron:write` | Cron-Ausdruck parsen und Vorschau anzeigen |

## Docker-Verwaltung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/docker/logs/sources` | `docker:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/docker/logs/export` | `docker:read` | Modulprotokolle exportieren |
| GET | `/api/docker/logs/context` | `docker:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/docker/logs/stats` | `docker:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/docker/logs/debug` | `docker:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/docker/logs/debug` | `docker:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/docker/logs/debug` | `docker:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/docker/logs` | `docker:write` | Modulprotokolle leeren |
| GET | `/api/docker/tasks` | `docker:read` | Hintergrundaufgaben auflisten |
| GET | `/api/docker/tasks/{id}` | `docker:read` | Fortschritt und Ausgabe einer Hintergrundaufgabe anzeigen |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | Laufende Hintergrundaufgabe abbrechen |
| DELETE | `/api/docker/tasks` | `docker:write` | Beendete Hintergrundaufgaben bereinigen |
| GET | `/api/docker/images` | `docker:read` | Images auflisten |
| POST | `/api/docker/images/pull` | `docker:write` | Image pullen |
| POST | `/api/docker/images/push` | `docker:write` | Image pushen |
| POST | `/api/docker/images/search` | `docker:write` | Images suchen |
| POST | `/api/docker/images/load` | `docker:write` | Image-Datei importieren |
| POST | `/api/docker/images/build` | `docker:write` | Image bauen |
| GET | `/api/docker/images/{id}` | `docker:read` | Image-Details anzeigen |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | Image taggen |
| DELETE | `/api/docker/images/{id}` | `docker:write` | Image löschen |
| GET | `/api/docker/images/{id}/export` | `docker:write` | Image exportieren |
| GET | `/api/docker/networks` | `docker:read` | Netzwerke auflisten |
| POST | `/api/docker/networks` | `docker:write` | Netzwerk erstellen |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | Netzwerk löschen |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | Container mit einem Netzwerk verbinden |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | Container vom Netzwerk trennen |
| GET | `/api/docker/volumes` | `docker:read` | Volumes auflisten |
| POST | `/api/docker/volumes` | `docker:write` | Volume erstellen |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | Volume löschen |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | Volume exportieren |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | Daten in ein Volume importieren |
| GET | `/api/docker/compose/projects` | `docker:read` | Compose-Projekte auflisten |
| POST | `/api/docker/compose/projects` | `docker:write` | Compose-Projekt erstellen |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Compose-Projekt starten |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Images eines Compose-Projekts pullen |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Aktion auf Compose-Projekt ausführen |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Compose-Konfigurationsdatei lesen |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Compose-Konfigurationsdatei speichern |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | Protokolle eines Compose-Projekts anzeigen |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Compose-Projekt löschen |
| GET | `/api/docker/info` | `docker:read` | Docker-Engine-Informationen anzeigen |
| GET | `/api/docker/disk-usage` | `docker:read` | Docker-Speicherbelegung anzeigen |
| POST | `/api/docker/prune` | `docker:write` | Ungenutzte Docker-Ressourcen bereinigen |
| GET | `/api/docker/settings` | `docker:read` | Docker-Moduleinstellungen lesen |
| PUT | `/api/docker/settings` | `docker:write` | Docker-Moduleinstellungen speichern |
| GET | `/api/docker/settings/secrets` | `docker:write` | Registry-Passwörter im Klartext anzeigen (Schlüssel `registry:<Registry-Adresse>`) |
| GET | `/api/docker/containers` | `docker:read` | Container auflisten |
| POST | `/api/docker/containers` | `docker:write` | Container erstellen |
| POST | `/api/docker/containers/check-all` | `docker:write` | Alle Container-Images auf Updates prüfen |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | Container gesammelt aktualisieren |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | Prüfen, ob für ein Image eine neue Version vorliegt |
| GET | `/api/docker/containers/{id}` | `docker:read` | Container-Details anzeigen |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | Umgebungsvariablen und Startbefehl eines Containers im Klartext anzeigen |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | Container löschen |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | Container-Konfiguration ändern und neu erstellen |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | Container umbenennen |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | Container als Image committen |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | Prüfen, ob für ein Container-Image Updates vorliegen |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | Container-Image aktualisieren und neu erstellen |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | Aktion auf Container ausführen |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | Container-Protokolle anzeigen |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | Ressourcenverbrauch des Containers anzeigen |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | Prozesse im Container anzeigen |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | Verzeichnis im Container auflisten |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | Datei im Container lesen |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | Datei aus dem Container herunterladen |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | Datei im Container schreiben |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | Verzeichnis im Container erstellen |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | Datei im Container umbenennen |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | Datei in den Container hochladen |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | Datei im Container löschen |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | Terminal im Container öffnen (WebSocket) |

## WebDAV-Dienst

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/webdav/logs/sources` | `webdav:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/webdav/logs/export` | `webdav:read` | Modulprotokolle exportieren |
| GET | `/api/webdav/logs/context` | `webdav:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/webdav/logs/stats` | `webdav:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/webdav/logs/debug` | `webdav:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/webdav/logs/debug` | `webdav:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/webdav/logs` | `webdav:write` | Modulprotokolle leeren |
| GET | `/api/webdav/settings` | `webdav:read` | WebDAV-Einstellungen lesen |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | Passwörter der lokalen Benutzer im Klartext anzeigen |
| GET | `/api/webdav/shared-users` | `webdav:read` | Gemeinsame Benutzer der Dateidienste lesen (alter Endpunkt) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | Gemeinsame Benutzer der Dateidienste speichern (alter Endpunkt) |
| PUT | `/api/webdav/settings` | `webdav:write` | WebDAV-Einstellungen speichern |

## FTP-Dienst

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/ftp/logs/sources` | `ftp:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/ftp/logs/export` | `ftp:read` | Modulprotokolle exportieren |
| GET | `/api/ftp/logs/context` | `ftp:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/ftp/logs/stats` | `ftp:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/ftp/logs/debug` | `ftp:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/ftp/logs/debug` | `ftp:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/ftp/logs` | `ftp:write` | Modulprotokolle leeren |
| GET | `/api/ftp/settings` | `ftp:read` | FTP-Einstellungen lesen |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | Passwörter der lokalen Benutzer im Klartext anzeigen |
| GET | `/api/ftp/shared-users` | `ftp:read` | Gemeinsame Benutzer der Dateidienste lesen (alter Endpunkt) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | Gemeinsame Benutzer der Dateidienste speichern (alter Endpunkt) |
| PUT | `/api/ftp/settings` | `ftp:write` | FTP-Einstellungen speichern |

## SMB-Dienst

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/smb/logs/sources` | `smb:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/smb/logs/export` | `smb:read` | Modulprotokolle exportieren |
| GET | `/api/smb/logs/context` | `smb:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/smb/logs/stats` | `smb:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/smb/logs/debug` | `smb:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/smb/logs/debug` | `smb:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/smb/logs/debug` | `smb:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/smb/logs` | `smb:write` | Modulprotokolle leeren |
| GET | `/api/smb/settings` | `smb:read` | SMB-Einstellungen abrufen |
| GET | `/api/smb/settings/secrets` | `smb:write` | Passwörter der lokalen Benutzer im Klartext anzeigen |
| GET | `/api/smb/shared-users` | `smb:read` | Gemeinsame Benutzer der Dateidienste lesen (alter Endpunkt) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | Gemeinsame Benutzer der Dateidienste speichern (alter Endpunkt) |
| PUT | `/api/smb/settings` | `smb:write` | SMB-Einstellungen speichern |

## File Browser

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | Modulprotokolle exportieren |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | Modulprotokolle leeren |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | File-Browser-Instanz auflisten |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | File-Browser-Instanz hinzufügen |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | File-Browser-Instanz duplizieren |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | File-Browser-Instanz ändern |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | File-Browser-Instanz löschen |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | File-Browser-Instanz aktivieren oder deaktivieren |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | File-Browser-Instanz neu anordnen |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | Im Stapel aktivieren oder deaktivieren: File-Browser-Instanz |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | Im Stapel löschen: File-Browser-Instanz |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | Gruppe mehrerer Einträge festlegen: File-Browser-Instanz |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | Eine File-Browser-Instanz neu starten |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | File-Browser-Programmeinstellungen lesen |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | File-Browser-Programmeinstellungen speichern |
| GET | `/api/filebrowser/install` | `filebrowser:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/filebrowser/install` | `filebrowser:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | Gespeicherte frühere Version löschen |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | Standardeinstellungen des Moduls wiederherstellen |

## Speicher-Einbindungen

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/storage/logs/sources` | `storage:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/storage/logs/export` | `storage:read` | Modulprotokolle exportieren |
| GET | `/api/storage/logs/context` | `storage:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/storage/logs/stats` | `storage:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/storage/logs/debug` | `storage:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/storage/logs/debug` | `storage:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/storage/logs/debug` | `storage:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/storage/logs` | `storage:write` | Modulprotokolle leeren |
| GET | `/api/storage/mounts` | `storage:read` | Speicher-Einbindungen auflisten |
| POST | `/api/storage/mounts` | `storage:write` | Speicher-Einbindungen hinzufügen |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | Speicher-Einbindungen duplizieren |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | Speicher-Einbindungen ändern |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | Speicher-Einbindungen löschen |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | Speicher-Einbindungen aktivieren oder deaktivieren |
| PUT | `/api/storage/mounts-order` | `storage:write` | Speicher-Einbindungen neu anordnen |
| PUT | `/api/storage/mounts-enable` | `storage:write` | Im Stapel aktivieren oder deaktivieren: Speicher-Einbindungen |
| POST | `/api/storage/mounts-delete` | `storage:write` | Im Stapel löschen: Speicher-Einbindungen |
| PUT | `/api/storage/mounts-group` | `storage:write` | Gruppe mehrerer Einträge festlegen: Speicher-Einbindungen |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/storage/files/{key}/list` | `storage:write` | Speicherverzeichnis auflisten |
| GET | `/api/storage/files/{key}/download` | `storage:write` | Speicherdatei herunterladen |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | Datei in den Speicher hochladen |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | Speicherverzeichnis erstellen |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | Speicherdatei umbenennen oder verschieben |
| DELETE | `/api/storage/files/{key}` | `storage:write` | Speicherdatei löschen |

## rclone-Mount

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/rclone/logs/sources` | `rclone:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/rclone/logs/export` | `rclone:read` | Modulprotokolle exportieren |
| GET | `/api/rclone/logs/context` | `rclone:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/rclone/logs/stats` | `rclone:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/rclone/logs/debug` | `rclone:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/rclone/logs/debug` | `rclone:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/rclone/logs` | `rclone:write` | Modulprotokolle leeren |
| GET | `/api/rclone/mounts` | `rclone:read` | Einträge auflisten |
| POST | `/api/rclone/mounts` | `rclone:write` | Einträge hinzufügen |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | Einträge duplizieren |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | Einträge ändern |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | Einträge löschen |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | Einträge aktivieren oder deaktivieren |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | Einträge neu anordnen |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | Im Stapel aktivieren oder deaktivieren: Einträge |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | Im Stapel löschen: Einträge |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | Gruppe mehrerer Einträge festlegen: Einträge |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | Geheimnisse im Klartext anzeigen |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | Einen rclone-Mountpunkt neu starten |
| GET | `/api/rclone/settings` | `rclone:read` | rclone-Programmeinstellungen lesen |
| PUT | `/api/rclone/settings` | `rclone:write` | rclone-Programmeinstellungen speichern |
| GET | `/api/rclone/install` | `rclone:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/rclone/install` | `rclone:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/rclone/install/check` | `rclone:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/rclone/install/rollback` | `rclone:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/rclone/install` | `rclone:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | Gespeicherte frühere Version löschen |
| POST | `/api/rclone/reset` | `rclone:write` | Standardeinstellungen des Moduls wiederherstellen |

## Benachrichtigungszentrale

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/notify/logs/sources` | `notify:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/notify/logs/export` | `notify:read` | Modulprotokolle exportieren |
| GET | `/api/notify/logs/context` | `notify:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/notify/logs/stats` | `notify:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/notify/logs/debug` | `notify:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/notify/logs/debug` | `notify:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/notify/logs/debug` | `notify:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/notify/logs` | `notify:write` | Modulprotokolle leeren |
| GET | `/api/notify/channels` | `notify:read` | Benachrichtigungskanäle auflisten |
| POST | `/api/notify/channels` | `notify:write` | Benachrichtigungskanäle hinzufügen |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | Benachrichtigungskanäle duplizieren |
| PUT | `/api/notify/channels/{key}` | `notify:write` | Benachrichtigungskanäle ändern |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | Benachrichtigungskanäle löschen |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | Benachrichtigungskanäle aktivieren oder deaktivieren |
| PUT | `/api/notify/channels-order` | `notify:write` | Benachrichtigungskanäle neu anordnen |
| PUT | `/api/notify/channels-enable` | `notify:write` | Im Stapel aktivieren oder deaktivieren: Benachrichtigungskanäle |
| POST | `/api/notify/channels-delete` | `notify:write` | Im Stapel löschen: Benachrichtigungskanäle |
| PUT | `/api/notify/channels-group` | `notify:write` | Gruppe mehrerer Einträge festlegen: Benachrichtigungskanäle |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/notify/rules` | `notify:read` | Benachrichtigungsregeln auflisten |
| POST | `/api/notify/rules` | `notify:write` | Benachrichtigungsregeln hinzufügen |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | Benachrichtigungsregeln duplizieren |
| PUT | `/api/notify/rules/{key}` | `notify:write` | Benachrichtigungsregeln ändern |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | Benachrichtigungsregeln löschen |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | Benachrichtigungsregeln aktivieren oder deaktivieren |
| PUT | `/api/notify/rules-order` | `notify:write` | Benachrichtigungsregeln neu anordnen |
| PUT | `/api/notify/rules-enable` | `notify:write` | Im Stapel aktivieren oder deaktivieren: Benachrichtigungsregeln |
| POST | `/api/notify/rules-delete` | `notify:write` | Im Stapel löschen: Benachrichtigungsregeln |
| PUT | `/api/notify/rules-group` | `notify:write` | Gruppe mehrerer Einträge festlegen: Benachrichtigungsregeln |
| GET | `/api/notify/settings` | `notify:read` | Benachrichtigungseinstellungen abrufen |
| PUT | `/api/notify/settings` | `notify:write` | Benachrichtigungseinstellungen speichern |
| GET | `/api/notify/event-types` | `notify:read` | Abonnierbare Ereignistypen |
| GET | `/api/notify/history` | `notify:read` | Letzte Zustellungsprotokolle |
| POST | `/api/notify/channels/{key}/test` | Nur Anmeldesitzung | Testbenachrichtigung an einen Kanal senden |
| POST | `/api/notify/channels/test-webhook` | Nur Anmeldesitzung | Sendet eine Testbenachrichtigung mit der (ggf. noch nicht gespeicherten) Webhook-Kanalkonfiguration; liefert Variablenwerte, die erzeugte Anfrage und die Antwort |
| GET | `/api/notify/pending` | `notify:read` | Ausstehende Benachrichtigungen |
| DELETE | `/api/notify/pending` | `notify:write` | Ausstehende Benachrichtigungen löschen |

## ntfy

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | Modulprotokolle exportieren |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | Modulprotokolle leeren |
| GET | `/api/ntfy/server` | `ntfy:read` | ntfy-Serverkonfiguration und Status lesen |
| PUT | `/api/ntfy/server` | `ntfy:write` | ntfy-Serverkonfiguration speichern und bei Bedarf starten oder stoppen |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | Admin-Passwort und Zugriffstoken im Klartext anzeigen |
| POST | `/api/ntfy/restart` | `ntfy:write` | ntfy-Server neu starten |
| GET | `/api/ntfy/settings` | `ntfy:read` | ntfy-Programmeinstellungen lesen |
| PUT | `/api/ntfy/settings` | `ntfy:write` | ntfy-Programmeinstellungen speichern |
| GET | `/api/ntfy/install` | `ntfy:read` | Installationsinfo und Fortschritt eines verwalteten Programms anzeigen |
| POST | `/api/ntfy/install` | `ntfy:write` | Verwaltetes Programm online installieren oder aktualisieren |
| POST | `/api/ntfy/install/check` | `ntfy:write` | Verwaltetes Programm auf Updates prüfen |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | Zu einer gespeicherten früheren Version wechseln |
| DELETE | `/api/ntfy/install` | `ntfy:write` | Verwaltetes Programm deinstallieren |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | Gespeicherte frühere Version löschen |
| POST | `/api/ntfy/reset` | `ntfy:write` | Standardeinstellungen des Moduls wiederherstellen |

## Leistung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/perf/logs/sources` | `perf:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/perf/logs/export` | `perf:read` | Modulprotokolle exportieren |
| GET | `/api/perf/logs/context` | `perf:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/perf/logs/stats` | `perf:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/perf/logs/debug` | `perf:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/perf/logs/debug` | `perf:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/perf/logs/debug` | `perf:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/perf/logs` | `perf:write` | Modulprotokolle leeren |
| GET | `/api/perf/rules` | `perf:read` | Leistungs-Warnregeln auflisten |
| POST | `/api/perf/rules` | `perf:write` | Leistungs-Warnregeln hinzufügen |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | Leistungs-Warnregeln duplizieren |
| PUT | `/api/perf/rules/{key}` | `perf:write` | Leistungs-Warnregeln ändern |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | Leistungs-Warnregeln löschen |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | Leistungs-Warnregeln aktivieren oder deaktivieren |
| PUT | `/api/perf/rules-order` | `perf:write` | Leistungs-Warnregeln neu anordnen |
| PUT | `/api/perf/rules-enable` | `perf:write` | Im Stapel aktivieren oder deaktivieren: Leistungs-Warnregeln |
| POST | `/api/perf/rules-delete` | `perf:write` | Im Stapel löschen: Leistungs-Warnregeln |
| PUT | `/api/perf/rules-group` | `perf:write` | Gruppe mehrerer Einträge festlegen: Leistungs-Warnregeln |
| GET | `/api/perf/metrics` | `perf:read` | Für Warnungen verfügbare Messwerte |
| GET | `/api/perf/overview` | `perf:read` | Verlauf von Host und Prozess (?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | Messwerte jeder Website über etwa die letzten 60 Sekunden |
| GET | `/api/perf/alerts` | `perf:read` | Laufende Warnungen (ausstehend und ausgelöst) |
| GET | `/api/perf/processes` | `perf:read` | Verwaltete Prozesse (frpc, tailscaled usw.) mit aktuellem Ressourcenverbrauch und dem der letzten etwa 60 Sekunden |

## Verfügbarkeitsüberwachung

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/uptime/logs/sources` | `uptime:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/uptime/logs/export` | `uptime:read` | Modulprotokolle exportieren |
| GET | `/api/uptime/logs/context` | `uptime:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/uptime/logs/stats` | `uptime:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/uptime/logs/debug` | `uptime:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/uptime/logs/debug` | `uptime:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/uptime/logs` | `uptime:write` | Modulprotokolle leeren |
| GET | `/api/uptime/monitors` | `uptime:read` | Ziele der Verfügbarkeitsüberwachung auflisten |
| POST | `/api/uptime/monitors` | Nur Anmeldesitzung | Ziele der Verfügbarkeitsüberwachung hinzufügen |
| POST | `/api/uptime/monitors/{key}/copy` | Nur Anmeldesitzung | Ziele der Verfügbarkeitsüberwachung duplizieren |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | Ziele der Verfügbarkeitsüberwachung ändern |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | Ziele der Verfügbarkeitsüberwachung löschen |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | Ziele der Verfügbarkeitsüberwachung aktivieren oder deaktivieren |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | Ziele der Verfügbarkeitsüberwachung neu anordnen |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | Im Stapel aktivieren oder deaktivieren: Ziele der Verfügbarkeitsüberwachung |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | Im Stapel löschen: Ziele der Verfügbarkeitsüberwachung |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | Gruppe mehrerer Einträge festlegen: Ziele der Verfügbarkeitsüberwachung |
| GET | `/api/uptime/windows` | `uptime:read` | Wartungsfenster auflisten |
| POST | `/api/uptime/windows` | `uptime:write` | Wartungsfenster hinzufügen |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | Wartungsfenster duplizieren |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | Wartungsfenster ändern |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | Wartungsfenster löschen |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | Wartungsfenster aktivieren oder deaktivieren |
| PUT | `/api/uptime/windows-order` | `uptime:write` | Wartungsfenster neu anordnen |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | Im Stapel aktivieren oder deaktivieren: Wartungsfenster |
| POST | `/api/uptime/windows-delete` | `uptime:write` | Im Stapel löschen: Wartungsfenster |
| GET | `/api/uptime/settings` | `uptime:read` | Einstellungen der Verfügbarkeitsüberwachung lesen |
| PUT | `/api/uptime/settings` | `uptime:write` | Einstellungen der Verfügbarkeitsüberwachung speichern |
| GET | `/api/uptime/status` | `uptime:read` | Gesamtstatus der Verfügbarkeitsüberwachung |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | Stichprobeneinträge der Überwachung |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | Jetzt einmal prüfen |
| GET | `/api/uptime/incidents` | `uptime:read` | Letzte Ausfall- und Wiederherstellungseinträge |
| POST | `/api/uptime/test` | `uptime:write` | Einmal mit der nicht gespeicherten Konfiguration testen |

## Netzwerkdiagnose

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/nettools/logs/sources` | `nettools:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/nettools/logs/export` | `nettools:read` | Modulprotokolle exportieren |
| GET | `/api/nettools/logs/context` | `nettools:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/nettools/logs/stats` | `nettools:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/nettools/logs/debug` | `nettools:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/nettools/logs/debug` | `nettools:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/nettools/logs` | `nettools:write` | Modulprotokolle leeren |
| POST | `/api/nettools/run` | `nettools:write` | Diagnosewerkzeug ausführen und Aufgabe zurückgeben (tool: ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | Letzte Diagnoseaufgaben |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | Aufgabendetails und Ausgabe |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | Laufende Aufgabe abbrechen oder beendete Aufgabe löschen |
| GET | `/api/nettools/settings` | `nettools:read` | Diagnoseeinstellungen |
| PUT | `/api/nettools/settings` | `nettools:write` | Liste gesperrter Scan-Ziele ändern |
| GET | `/api/nettools/networks` | `nettools:read` | Lokale Netzsegmente, die für den LAN-Scan verwendet werden können |

## Konfigurations-Backup

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | Laufzeitprotokolle eines Moduls anzeigen |
| GET | `/api/backup/logs/sources` | `backup:read` | Alle Quellen der Modulprotokolle auflisten |
| GET | `/api/backup/logs/export` | `backup:read` | Modulprotokolle exportieren |
| GET | `/api/backup/logs/context` | `backup:read` | Kontext eines Modul-Logeintrags anzeigen |
| GET | `/api/backup/logs/stats` | `backup:read` | Übersicht der Protokollanomalien des Moduls |
| GET | `/api/backup/logs/debug` | `backup:read` | Status des temporären Debuggings der Modulprotokolle anzeigen |
| POST | `/api/backup/logs/debug` | `backup:write` | Debug-Stufe der Modulprotokolle vorübergehend aktivieren |
| DELETE | `/api/backup/logs/debug` | `backup:write` | Temporäres Debugging der Modulprotokolle beenden |
| DELETE | `/api/backup/logs` | `backup:write` | Modulprotokolle leeren |
| GET | `/api/backup/targets` | `backup:read` | Backup-Ziele auflisten |
| POST | `/api/backup/targets` | `backup:write` | Backup-Ziele hinzufügen |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | Backup-Ziele duplizieren |
| PUT | `/api/backup/targets/{key}` | `backup:write` | Backup-Ziele ändern |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | Backup-Ziele löschen |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | Backup-Ziele aktivieren oder deaktivieren |
| PUT | `/api/backup/targets-order` | `backup:write` | Backup-Ziele neu anordnen |
| PUT | `/api/backup/targets-enable` | `backup:write` | Im Stapel aktivieren oder deaktivieren: Backup-Ziele |
| POST | `/api/backup/targets-delete` | `backup:write` | Im Stapel löschen: Backup-Ziele |
| GET | `/api/backup/settings` | `backup:read` | Backup-Einstellungen |
| PUT | `/api/backup/settings` | `backup:write` | Backup-Einstellungen ändern (Passphrase als Platzhalter übergeben, um sie beizubehalten) |
| GET | `/api/backup/secrets` | Nur Anmeldesitzung | Geheimnisse im Klartext anzeigen |
| POST | `/api/backup/run` | `backup:write` | Sofort ein Backup ausführen |
| GET | `/api/backup/status` | `backup:read` | Ergebnis des letzten Backups und nächster Ausführungszeitpunkt |
| GET | `/api/backup/mounts` | `backup:read` | Speicher-Mountpunkte, die als Backup-Ziel dienen können |
| GET | `/api/backup/mail-channels` | `backup:read` | Als Backup-Ziel nutzbare E-Mail-Kanäle (aus dem Benachrichtigungscenter) |
| GET | `/api/backup/local` | Nur Anmeldesitzung | Liste lokaler Backup-Dateien |
| GET | `/api/backup/local/{name}` | Nur Anmeldesitzung | Lokale Backup-Datei herunterladen |

## DNS-Anbieter-Zugangsdaten

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | DNS-Anbieter-Zugangsdaten auflisten |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten hinzufügen |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten duplizieren |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten ändern |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten löschen |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten aktivieren oder deaktivieren |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | DNS-Anbieter-Zugangsdaten neu anordnen |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | Im Stapel aktivieren oder deaktivieren: DNS-Anbieter-Zugangsdaten |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | Im Stapel löschen: DNS-Anbieter-Zugangsdaten |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | Geheimnisse im Klartext anzeigen |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | DNS-Anbieter auflisten |

## Gemeinsame Benutzer der Dateidienste

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | Gemeinsame Benutzer der Dateidienste lesen |
| PUT | `/api/fileusers` | `fileusers:write` | Gemeinsame Benutzer der Dateidienste speichern |
| GET | `/api/fileusers/secrets` | `fileusers:write` | Passwörter der gemeinsamen Benutzer im Klartext anzeigen |

## System

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/health` | Ohne Anmeldung | Healthcheck |
| GET | `/api/session` | Beliebiges gültiges Token | Aktuelle Authentifizierungsidentität anzeigen |
| GET | `/api/status` | `status:read` | System- und Modulstatus anzeigen |
| PUT | `/api/system/server-name` | Nur Anmeldesitzung | Servernamen festlegen |
| GET | `/api/system/security` | `system:read` | Sicherheitsbewertung der Verwaltung abrufen |
| PUT | `/api/system/security/ack` | Nur Anmeldesitzung | Härtungserinnerungen ignorieren oder wiederherstellen |
| GET | `/api/logs` | `logs:read` | Systemprotokolle anzeigen |
| GET | `/api/logs/sources` | `logs:read` | Alle Quellen der Systemprotokolle auflisten |
| GET | `/api/logs/export` | `logs:read` | Systemprotokolle exportieren |
| GET | `/api/logs/context` | `logs:read` | Kontext eines System-Logeintrags anzeigen |
| GET | `/api/logs/multi` | `logs:read` | Laufzeitprotokolle modulübergreifend abfragen |
| GET | `/api/logs/multi/export` | `logs:read` | Laufzeitprotokolle modulübergreifend exportieren |
| GET | `/api/logs/stats` | `logs:read` | Übersicht der Systemprotokollanomalien |
| GET | `/api/logs/storage` | `logs:read` | Speicherstatus der Laufzeitprotokolle anzeigen |
| GET | `/api/logs/debug` | `logs:read` | Status des temporären Debuggings der Systemprotokolle anzeigen |
| POST | `/api/logs/debug` | `logs:write` | Debug-Stufe der Systemprotokolle vorübergehend aktivieren |
| DELETE | `/api/logs/debug` | `logs:write` | Temporäres Debugging der Systemprotokolle beenden |
| POST | `/api/logs/redact` | `logs:read` | Log-Ausschnitte anonymisieren |
| GET | `/api/logs/timeline` | `logs:read` | Störungszeitleiste abfragen |
| GET | `/api/logs/timeline/objects` | `logs:read` | Für die Störungszeitleiste wählbare Objekte auflisten |
| GET | `/api/instances` | `instances:read` | Instanz-Favoriten lesen |
| PUT | `/api/instances` | `instances:write` | Instanz-Favoriten speichern |
| GET | `/api/instances/status` | `instances:read` | Status der verknüpften Instanzen zusammenfassen |
| PUT | `/api/instances/{key}/binding` | Nur Anmeldesitzung | Instanz mit einem schreibgeschützten Token verknüpfen |
| DELETE | `/api/instances/{key}/binding` | Nur Anmeldesitzung | Verknüpfung einer Instanz aufheben |
| GET | `/api/system/settings` | Nur Anmeldesitzung | Globale Einstellungen lesen |
| PUT | `/api/system/settings` | Nur Anmeldesitzung | Globale Einstellungen speichern |
| GET | `/api/system/settings/secrets` | Nur Anmeldesitzung | Client Secrets der Drittanbieter-Anmeldung im Klartext anzeigen |
| POST | `/api/system/settings/syslog-test` | Nur Anmeldesitzung | Syslog-Testprotokoll senden |
| GET | `/api/system/info` | `status:read` | Systeminformationen anzeigen |
| GET | `/api/system/storage` | `system:read` | Speicherbelegung anzeigen |
| GET | `/api/system/nettraffic` | `status:read` | Verkehrsstatistik der Netzwerkschnittstellen abfragen |
| DELETE | `/api/system/nettraffic` | Nur Anmeldesitzung | Verkehrsstatistik der Netzwerkschnittstellen leeren |
| GET | `/api/system/update` | `status:read` | Nach neuen Versionen und Sicherheitshinweisen suchen |
| GET | `/api/system/update/state` | `status:read` | Ergebnis der letzten Update-Prüfung anzeigen |
| POST | `/api/system/upgrade` | Nur Anmeldesitzung | Online auf die neueste Version aktualisieren |
| GET | `/api/system/upgrade/status` | Nur Anmeldesitzung | Fortschritt des Online-Upgrades anzeigen |
| POST | `/api/system/upgrade/cancel` | Nur Anmeldesitzung | Online-Upgrade abbrechen |
| POST | `/api/system/upgrade/upload` | Nur Anmeldesitzung | Mit hochgeladenem Paket aktualisieren |
| GET | `/api/system/backup` | Nur Anmeldesitzung | Konfigurations-Backup herunterladen |
| GET | `/api/system/diagnostics` | Nur Anmeldesitzung | Anonymisiertes Diagnosepaket exportieren |
| GET | `/api/audit` | Nur Anmeldesitzung | Audit-Protokoll abfragen |
| GET | `/api/metrics` | `metrics:read` | Globale Prometheus-Metriken |
| GET | `/api/history` | Nur Anmeldesitzung | Verlaufsversionen der Konfiguration auflisten |
| GET | `/api/history/{name}/{id}/diff` | Nur Anmeldesitzung | Verlaufsversion mit der aktuellen Konfiguration vergleichen |
| GET | `/api/history/{name}/{id}/changes` | Nur Anmeldesitzung | Änderungen auf Objektebene beim Zurücksetzen auf eine frühere Version |
| POST | `/api/history/{name}/{id}/restore` | Nur Anmeldesitzung | Konfiguration auf eine Verlaufsversion zurücksetzen |
| POST | `/api/system/restore` | Nur Anmeldesitzung | Konfiguration aus Backup wiederherstellen |
| POST | `/api/system/restore/check` | Nur Anmeldesitzung | Prüfung vor der Wiederherstellung |
| POST | `/api/system/restart` | Nur Anmeldesitzung | Gately neu starten |
| GET | `/api/system/confirm` | Nur Anmeldesitzung | Ausstehende Konfigurationsänderung anzeigen |
| GET | `/api/system/confirm/connect` | Nur Anmeldesitzung | Konfigurationsänderung bestätigen |
| POST | `/api/system/confirm/rollback` | Nur Anmeldesitzung | Ausstehende Konfigurationsänderung jetzt zurücksetzen |
| POST | `/api/system/changeset/begin` | Nur Anmeldesitzung | Sammeländerung starten |
| POST | `/api/system/changeset/check` | Nur Anmeldesitzung | Prüfen, ob die Sammeländerung angewendet werden kann |
| POST | `/api/system/changeset/apply` | Nur Anmeldesitzung | Sammeländerung anwenden |
| POST | `/api/system/changeset/discard` | Nur Anmeldesitzung | Sammeländerung verwerfen |
| GET | `/api/system/access-path` | Nur Anmeldesitzung | Aktuellen Zugriffsweg anzeigen |
| GET | `/api/system/refs/{kind}/{key}` | Nur Anmeldesitzung | Verweise und Änderungsauswirkungen eines Objekts anzeigen |
| POST | `/api/system/access-path/check` | Nur Anmeldesitzung | Prüfen, ob eine Änderung den aktuellen Zugriffsweg betrifft |
| POST | `/api/system/selfcheck` | Nur Anmeldesitzung | Selbsttest von Netzwerk und Konfiguration |
| PUT | `/api/system/selfcheck/ignore` | Nur Anmeldesitzung | Punkt des Selbsttests ignorieren oder wieder melden |
| GET | `/api/system/public-ip` | `status:read` | Öffentliche IP-Adressen anzeigen |
| POST | `/api/system/public-ip` | Nur Anmeldesitzung | Öffentliche IP-Adressen abfragen |
| GET | `/api/system/onboarding` | Nur Anmeldesitzung | Status der Einführung beim ersten Start |
| POST | `/api/system/onboarding/dismiss` | Nur Anmeldesitzung | Einführung beim ersten Start abschließen oder schließen |
| POST | `/api/system/onboarding/scenes` | Nur Anmeldesitzung | Gewählte Einsatzzwecke speichern |
| POST | `/api/system/onboarding/done` | Nur Anmeldesitzung | Punkt der Checkliste „Erste Schritte“ als erledigt markieren |
| POST | `/api/system/probe` | Nur Anmeldesitzung | Testen, ob eine Backend-Adresse erreichbar ist |
| GET | `/api/geoip/lookup` | Beliebiges gültiges Token | Standort von IP-Adressen abfragen |
| GET | `/api/openapi.json` | Beliebiges gültiges Token | OpenAPI-Beschreibung dieser API abrufen |

## Konfigurationsimport

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Lucky-Konfiguration importieren |

## API-Token

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| GET | `/api/tokens` | Nur Anmeldesitzung | API-Tokens auflisten |
| GET | `/api/tokens/scopes` | Nur Anmeldesitzung | Autorisierbare Berechtigungsbereiche auflisten |
| POST | `/api/tokens` | Nur Anmeldesitzung | API-Token erstellen |
| PUT | `/api/tokens/order` | Nur Anmeldesitzung | API-Tokens neu anordnen |
| PUT | `/api/tokens/group` | Nur Anmeldesitzung | Gruppe mehrerer API-Tokens festlegen |
| PUT | `/api/tokens/{id}` | Nur Anmeldesitzung | Name, Gruppe, Berechtigungen, Ablauf und Status eines API-Tokens ändern |
| POST | `/api/tokens/{id}/regenerate` | Nur Anmeldesitzung | Token-Klartext neu generieren |
| DELETE | `/api/tokens/{id}` | Nur Anmeldesitzung | API-Token löschen |

## Konto

| Methode | Pfad | Erforderliche Berechtigung | Beschreibung |
| --- | --- | --- | --- |
| PUT | `/api/account` | Nur Anmeldesitzung | Administrator-Benutzername und -Passwort ändern |
| POST | `/api/account/sessions/revoke` | Nur Anmeldesitzung | Von allen Geräten abmelden |
| PUT | `/api/account/ui-language` | Nur Anmeldesitzung | Sprache der Verwaltungsoberfläche speichern |
| GET | `/api/account/ui-theme` | Nur Anmeldesitzung | Design-Einstellungen der Verwaltungsoberfläche lesen |
| PUT | `/api/account/ui-theme` | Nur Anmeldesitzung | Design-Einstellungen der Verwaltungsoberfläche speichern |
| POST | `/api/account/password-check` | Nur Anmeldesitzung | Passwortstärke vorab prüfen |
| GET | `/api/account/password-login` | Nur Anmeldesitzung | Prüfen, ob die Passwortanmeldung deaktiviert ist |
| PUT | `/api/account/password-login` | Nur Anmeldesitzung | Passwortanmeldung des Administrators deaktivieren oder aktivieren |
| GET | `/api/account/passkeys` | Nur Anmeldesitzung | Registrierte Passkeys auflisten |
| POST | `/api/account/passkeys/begin` | Nur Anmeldesitzung | Passkey-Registrierung starten |
| POST | `/api/account/passkeys` | Nur Anmeldesitzung | Passkey-Registrierung abschließen |
| DELETE | `/api/account/passkeys/{id}` | Nur Anmeldesitzung | Passkey löschen |
| GET | `/api/account/users` | Nur Anmeldesitzung | Schreibgeschützte Konten auflisten |
| POST | `/api/account/users` | Nur Anmeldesitzung | Schreibgeschütztes Konto erstellen |
| PUT | `/api/account/users/{name}` | Nur Anmeldesitzung | Passwort eines schreibgeschützten Kontos zurücksetzen |
| DELETE | `/api/account/users/{name}` | Nur Anmeldesitzung | Schreibgeschütztes Konto löschen |
| GET | `/api/account/totp` | Nur Anmeldesitzung | Status der Zwei-Faktor-Authentifizierung anzeigen |
| POST | `/api/account/totp/setup` | Nur Anmeldesitzung | Schlüssel für Zwei-Faktor-Authentifizierung erzeugen |
| POST | `/api/account/totp/enable` | Nur Anmeldesitzung | Zwei-Faktor-Authentifizierung aktivieren |
| POST | `/api/account/totp/disable` | Nur Anmeldesitzung | Zwei-Faktor-Authentifizierung deaktivieren |

## Datenstrukturen

### app.healthResp

| Feld | Typ |
| --- | --- |
| `status` | string |

### backup.LocalFile

| Feld | Typ |
| --- | --- |
| `modTime` | Zeit (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| Feld | Typ |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| Feld | Typ |
| --- | --- |
| `lastRun` | Zeit (RFC 3339) |
| `manual` | boolean |
| `nextRun` | Zeit (RFC 3339) |
| `results` | Array von `backup.Result` |
| `running` | boolean |

### backup.Target

| Feld | Typ |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| Feld | Typ |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| Feld | Typ |
| --- | --- |
| `count` | integer |
| `created` | Zeit (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Zeit (RFC 3339) |

### cloudflared.Tunnel

| Feld | Typ |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| Feld | Typ |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| Feld | Typ |
| --- | --- |
| `keys` | Array von string |

### crud.batchEnableRequest

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `keys` | Array von string |

### crud.enableRequest

| Feld | Typ |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| Feld | Typ |
| --- | --- |
| `group` | string |
| `keys` | Array von string |

### crud.orderRequest

| Feld | Typ |
| --- | --- |
| `keys` | Array von string |

### ddns.Record

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| Feld | Typ |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| Feld | Typ |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Array von `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| Feld | Typ |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| Feld | Typ |
| --- | --- |
| `records` | Array von `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| Feld | Typ |
| --- | --- |
| `records` | Array von string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| Feld | Typ |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| Feld | Typ |
| --- | --- |
| `extra` | Map von string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| Feld | Typ |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Array von `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| Feld | Typ |
| --- | --- |
| `docUrl` | string |
| `extra` | Array von `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| Feld | Typ |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| Feld | Typ |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| Feld | Typ |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| Feld | Typ |
| --- | --- |
| `ip` | string |
| `listeners` | Array von string |
| `name` | string |
| `nat` | string |
| `publicIps` | Array von string |

### easytier.Settings

| Feld | Typ |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| Feld | Typ |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| Feld | Typ |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Array von `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| Feld | Typ |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| Feld | Typ |
| --- | --- |
| `accessUrls` | Array von string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Array von `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| Feld | Typ |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| Feld | Typ |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| Feld | Typ |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| Feld | Typ |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| Feld | Typ |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| Feld | Typ |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| Feld | Typ |
| --- | --- |
| `error` | string |
| `proxies` | Array von `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| Feld | Typ |
| --- | --- |
| `count` | integer |
| `first` | Zeit (RFC 3339) |
| `ip` | string |
| `last` | Zeit (RFC 3339) |

### frp.ImportRequest

| Feld | Typ |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| Feld | Typ |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Array von `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Array von string |

### frp.Proxy

| Feld | Typ |
| --- | --- |
| `client` | string |
| `customDomains` | Array von string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| Feld | Typ |
| --- | --- |
| `last` | Zeit (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Array von integer |
| `recent` | integer |
| `sources` | Array von `frp.ConnSource` |
| `total` | integer |

### frp.Server

| Feld | Typ |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| Feld | Typ |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| Feld | Typ |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Array von string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| Feld | Typ |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| Feld | Typ |
| --- | --- |
| `clientList` | Array von `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Array von `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| Feld | Typ |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| Feld | Typ |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| Feld | Typ |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| Feld | Typ |
| --- | --- |
| `clients` | Map von `frp.ClientStatus` |
| `servers` | Map von `frp.ServerSummary` |

### geoip.ASNResult

| Feld | Typ |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| Feld | Typ |
| --- | --- |
| `buildTime` | Zeit (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| Feld | Typ |
| --- | --- |
| `addresses` | Array von string |
| `error` | string |
| `host` | string |
| `updatedAt` | Zeit (RFC 3339) |

### guard.BanView

| Feld | Typ |
| --- | --- |
| `count` | integer |
| `created` | Zeit (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Zeit (RFC 3339) |

### guard.FirewallStatus

| Feld | Typ |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | Zeit (RFC 3339) |
| `dropped` | Map von integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Map von integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Array von integer |
| `version` | string |

### guard.Jail

| Feld | Typ |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| Feld | Typ |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| Feld | Typ |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| Feld | Typ |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Array von string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| Feld | Typ |
| --- | --- |
| `allowHosts` | Array von `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Array von integer |

### guard.TestResult

| Feld | Typ |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| Feld | Typ |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| Feld | Typ |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| Feld | Typ |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| Feld | Typ |
| --- | --- |
| `missingStunRules` | Array von string |
| `script` | `script.Trial` |
| `vars` | Array von `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| Feld | Typ |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| Feld | Typ |
| --- | --- |
| `address` | string |
| `addrs` | Array von string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| Feld | Typ |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Array von string |

### knock.Counters

| Feld | Typ |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| Feld | Typ |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | Zeit (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Array von string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| Feld | Typ |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Array von string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | Zeit (RFC 3339) |
| `user` | string |

### knock.Identity

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Array von `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Array von string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| Feld | Typ |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Array von string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| Feld | Typ |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Array von `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | Zeit (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| Feld | Typ |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| Feld | Typ |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| Feld | Typ |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| Feld | Typ |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| Feld | Typ |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Array von string |
| `lastSeen` | Zeit (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Array von string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| Feld | Typ |
| --- | --- |
| `fqdn` | string |
| `ips` | Array von string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| Feld | Typ |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| Feld | Typ |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| Feld | Typ |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Array von `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| Feld | Typ |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| Feld | Typ |
| --- | --- |
| `deny` | Array von string |

### nettools.Task

| Feld | Typ |
| --- | --- |
| `error` | string |
| `finished` | Zeit (RFC 3339) |
| `id` | string |
| `lines` | Array von string |
| `result` | Beliebig |
| `started` | Zeit (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| Feld | Typ |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| Feld | Typ |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | Zeit (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| Feld | Typ |
| --- | --- |
| `channels` | Array von string |
| `enable` | boolean |
| `events` | Array von string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| Feld | Typ |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| Feld | Typ |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | Zeit (RFC 3339) |
| `queued` | Zeit (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| Feld | Typ |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| Feld | Typ |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| Feld | Typ |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| Feld | Typ |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| Feld | Typ |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Array von `perf.Point` |
| `step` | integer |

### perf.Point

| Feld | Typ |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| Feld | Typ |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| Feld | Typ |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Array von `perf.ProcSample` |
| `since` | Zeit (RFC 3339) |
| `threads` | integer |

### perf.Rule

| Feld | Typ |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Array von string |
| `threshold` | number |

### perf.SiteView

| Feld | Typ |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Array von `perf.UpstreamView` |

### perf.UpstreamView

| Feld | Typ |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| Feld | Typ |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Array von string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Array von string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| Feld | Typ |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | Zeit (RFC 3339) |

### protoroute.HeaderMatch

| Feld | Typ |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| Feld | Typ |
| --- | --- |
| `alpn` | Array von string |
| `disabled` | boolean |
| `domains` | Array von string |
| `headers` | Array von `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Array von string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| Feld | Typ |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Array von string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Array von `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Array von string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| Feld | Typ |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| Feld | Typ |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| Feld | Typ |
| --- | --- |
| `at` | Zeit (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Array von `sitediag.Evidence` |
| `id` | string |
| `links` | Array von `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| Feld | Typ |
| --- | --- |
| `code` | string |
| `params` | Map von string |
| `status` | string |

### sitediag.External

| Feld | Typ |
| --- | --- |
| `configured` | boolean |
| `evidence` | Array von `sitediag.Evidence` |

### sitediag.Link

| Feld | Typ |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| Feld | Typ |
| --- | --- |
| `checks` | Array von `sitediag.Check` |
| `domain` | string |
| `domains` | Array von string |
| `external` | `sitediag.External` |
| `finishedAt` | Zeit (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | Zeit (RFC 3339) |
| `status` | string |
| `trust` | Array von string |
| `vantage` | string |

### ssl.ACMEConfig

| Feld | Typ |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Array von string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Array von string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| Feld | Typ |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Array von `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Zeit (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| Feld | Typ |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| Feld | Typ |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Array von string |
| `deployedAt` | Zeit (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| Feld | Typ |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| Feld | Typ |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| Feld | Typ |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| Feld | Typ |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| Feld | Typ |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `keepAliveServers` | Array von string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Array von string |
| `stunTimeout` | integer |
| `targetAddresses` | Array von string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| Feld | Typ |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| Feld | Typ |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Array von string |
| `advertiseTags` | Array von string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Array von string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Map von `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Array von string |
| `serves` | Array von `tailscale.ServeRule` |
| `services` | Array von `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| Feld | Typ |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Array von string |
| `lastSeen` | Zeit (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Array von string |
| `rxBytes` | integer |
| `tags` | Array von string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| Feld | Typ |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| Feld | Typ |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| Feld | Typ |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| Feld | Typ |
| --- | --- |
| `applied` | Array von `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Array von `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Array von `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Array von string |

### tailscale.ServiceEndpoint

| Feld | Typ |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| Feld | Typ |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| Feld | Typ |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Array von `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Array von string |
| `id` | string |
| `ips` | Array von string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Array von string |

### tailscale.ServicesView

| Feld | Typ |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Array von string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Array von `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Array von `tailscale.ServiceView` |
| `tagSuggestions` | Array von string |
| `tagged` | boolean |

### tailscale.Settings

| Feld | Typ |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| Feld | Typ |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| Feld | Typ |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Array von string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Array von `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| Feld | Typ |
| --- | --- |
| `id` | string |
| `tags` | Array von string |

### thirdauth.Provider

| Feld | Typ |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| Feld | Typ |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | Zeit (RFC 3339) |

### uptime.Monitor

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| Feld | Typ |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| Feld | Typ |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | Zeit (RFC 3339) |

### uptime.SamplesResp

| Feld | Typ |
| --- | --- |
| `samples` | Array von `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| Feld | Typ |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| Feld | Typ |
| --- | --- |
| `activeWindows` | Array von string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| Feld | Typ |
| --- | --- |
| `days` | Array von integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Array von string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| Feld | Typ |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Array von `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| Feld | Typ |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| Feld | Typ |
| --- | --- |
| `createdAt` | Zeit (RFC 3339) |
| `id` | string |
| `lastUsed` | Zeit (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| Feld | Typ |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Array von string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Array von string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| Feld | Typ |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Array von string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| Feld | Typ |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Array von string |
| `removed` | Array von string |
| `size` | integer |
| `warnings` | Array von string |

### webservice.AuthUser

| Feld | Typ |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Array von string |
| `id` | string |
| `name` | string |
| `passkeys` | Array von `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| Feld | Typ |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| Feld | Typ |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | Zeit (RFC 3339) |

### webservice.CacheConfig

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Array von `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| Feld | Typ |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| Feld | Typ |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| Feld | Typ |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Array von `webservice.CertImpactSite` |

### webservice.CertImpactSite

| Feld | Typ |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| Feld | Typ |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| Feld | Typ |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | Zeit (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | Zeit (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| Feld | Typ |
| --- | --- |
| `active` | Array von `webservice.ConnView` |
| `closed` | integer |
| `history` | Array von `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| Feld | Typ |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| Feld | Typ |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Array von `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| Feld | Typ |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Zeit (RFC 3339) |

### webservice.ErrorPageCheckRequest

| Feld | Typ |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| Feld | Typ |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| Feld | Typ |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| Feld | Typ |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| Feld | Typ |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| Feld | Typ |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | Zeit (RFC 3339) |
| `usedBy` | Array von string |

### webservice.ErrorStylePreview

| Feld | Typ |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| Feld | Typ |
| --- | --- |
| `copyHeaders` | Array von string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| Feld | Typ |
| --- | --- |
| `exemptMethods` | Array von string |
| `exemptPaths` | Array von string |
| `methods` | Array von string |
| `path` | string |
| `requiredHeaders` | Array von string |

### webservice.HealthCheck

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| Feld | Typ |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | Zeit (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| Feld | Typ |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| Feld | Typ |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| Feld | Typ |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array von string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Array von `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| Feld | Typ |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array von string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Map von Array von `webservice.SiteCert` |
| `sites` | Array von `webservice.Site` |
| `stats` | Map von Map von integer |
| `tls` | boolean |
| `upstreams` | Map von Array von `webservice.UpstreamStatus` |

### webservice.Location

| Feld | Typ |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Array von string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Array von string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| Feld | Typ |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| Feld | Typ |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Map von integer |
| `styles` | Array von string |

### webservice.LoginPreviewRequest

| Feld | Typ |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Array von string |

### webservice.LoginStylePreview

| Feld | Typ |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| Feld | Typ |
| --- | --- |
| `backends` | Array von string |
| `days` | Array von integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Array von string |
| `start` | string |

### webservice.OIDCClient

| Feld | Typ |
| --- | --- |
| `allow` | Array von string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Array von string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| Feld | Typ |
| --- | --- |
| `clients` | Array von `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| Feld | Typ |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Array von string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Array von `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Array von string |
| `links` | Array von `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| Feld | Typ |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| Feld | Typ |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| Feld | Typ |
| --- | --- |
| `urls` | Array von string |

### webservice.PanelFaviconResult

| Feld | Typ |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| Feld | Typ |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| Feld | Typ |
| --- | --- |
| `alts` | Array von `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| Feld | Typ |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| Feld | Typ |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| Feld | Typ |
| --- | --- |
| `auth` | string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `prefix` | string |

### webservice.Point

| Feld | Typ |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| Feld | Typ |
| --- | --- |
| `action` | string |
| `denyPaths` | Array von string |
| `denySubstrings` | Array von string |
| `denyUserAgents` | Array von string |
| `enable` | boolean |
| `headerRules` | Array von `webservice.HeaderCheckRule` |

### webservice.Rate

| Feld | Typ |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| Feld | Typ |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Array von `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| Feld | Typ |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Array von string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| Feld | Typ |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| Feld | Typ |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| Feld | Typ |
| --- | --- |
| `bucket` | integer |
| `buckets` | Array von `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| Feld | Typ |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| Feld | Typ |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| Feld | Typ |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Array von `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| Feld | Typ |
| --- | --- |
| `candidates` | Array von `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| Feld | Typ |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| Feld | Typ |
| --- | --- |
| `code` | string |
| `params` | Map von string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| Feld | Typ |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Array von `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Array von string |
| `logRequestHeaders` | Array von string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Array von `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Array von string |
| `realIPHeaders` | Array von string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Array von string |
| `trustedProxies` | Array von string |

### webservice.ShareLink

| Feld | Typ |
| --- | --- |
| `expiresAt` | Zeit (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| Feld | Typ |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Array von integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Array von string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Array von string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Array von `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Array von string |
| `ipDenySets` | Array von string |
| `ipList` | Array von string |
| `ipMode` | string |
| `ipSets` | Array von string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Array von string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Array von `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Array von string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Array von string |
| `responseHeaders` | Array von string |
| `rewrites` | Array von `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Array von `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Array von `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Array von string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Array von `webservice.UserRoute` |
| `users` | Array von string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| Feld | Typ |
| --- | --- |
| `countries` | Array von string |
| `mode` | string |

### webservice.SiteBatchOptions

| Feld | Typ |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| Feld | Typ |
| --- | --- |
| `action` | string |
| `domains` | Array von string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Array von `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| Feld | Typ |
| --- | --- |
| `changed` | integer |
| `moved` | Array von `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| Feld | Typ |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | Zeit (RFC 3339) |

### webservice.SiteMoveTarget

| Feld | Typ |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| Feld | Typ |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| Feld | Typ |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| Feld | Typ |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| Feld | Typ |
| --- | --- |
| `blocked` | Map von integer |
| `bytesOut` | integer |
| `series` | Array von `webservice.Point` |
| `status` | Map von integer |
| `topCountries` | Array von `webservice.TopItem` |
| `topIps` | Array von `webservice.TopItem` |
| `upstreams` | Array von `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| Feld | Typ |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Array von string |
| `site` | Map von Beliebig |

### webservice.SunPanelIconStats

| Feld | Typ |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| Feld | Typ |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Array von `webservice.PanelLink` |
| `notes` | Array von `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| Feld | Typ |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| Feld | Typ |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| Feld | Typ |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| Feld | Typ |
| --- | --- |
| `active` | integer |
| `activeAt` | Map von integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Array von string |

### webservice.TopoListener

| Feld | Typ |
| --- | --- |
| `actions` | Array von `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Array von `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| Feld | Typ |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| Feld | Typ |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Map von integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Array von string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Array von string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Array von `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Map von integer |
| `target` | string |
| `type` | string |
| `upstreams` | Array von `webservice.TopoUpstream` |

### webservice.TopoUpstream

| Feld | Typ |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| Feld | Typ |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Array von `webservice.TopoIP` |
| `listeners` | Array von `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Array von `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| Feld | Typ |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| Feld | Typ |
| --- | --- |
| `targets` | Array von string |
| `users` | Array von string |

### webservice.UserSite

| Feld | Typ |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Array von string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| Feld | Typ |
| --- | --- |
| `authUsers` | Array von `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array von `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Array von string |

### webservice.UsersView

| Feld | Typ |
| --- | --- |
| `authUsers` | Array von `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array von `webservice.UserSite` |
| `ssoDomains` | Array von string |

### webservice.asnSearchResult

| Feld | Typ |
| --- | --- |
| `items` | Array von `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| Feld | Typ |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| Feld | Typ |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| Feld | Typ |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| Feld | Typ |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| Feld | Typ |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| Feld | Typ |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Array von string |
| `site` | string |

### webservice.geoipDownload

| Feld | Typ |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| Feld | Typ |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| Feld | Typ |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Array von string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| Feld | Typ |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| Feld | Typ |
| --- | --- |
| `env` | Map von string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| Feld | Typ |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| Feld | Typ |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| Feld | Typ |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| Feld | Typ |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Array von `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| Feld | Typ |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| Feld | Typ |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| Feld | Typ |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| Feld | Typ |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | Zeit (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Array von string |
| `online` | integer |
| `peers` | Array von `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| Feld | Typ |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| Feld | Typ |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| Feld | Typ |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| Feld | Typ |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Array von string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Array von string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| Feld | Typ |
| --- | --- |
| `body` | string |
| `headers` | Array von string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| Feld | Typ |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| Feld | Typ |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| Feld | Typ |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| Feld | Typ |
| --- | --- |
| `output` | string |


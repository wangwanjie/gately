# Konfiguration & Laufzeitoptionen

## Kommandozeilen-Parameter

| Parameter | Beschreibung |
| --- | --- |
| `-c` | Konfigurationsverzeichnis; lässt sich auch über die Umgebungsvariable `GATELY_CONFIG_DIR` setzen |
| `-listen` | Überschreibt die Listen-Adresse der Verwaltungsoberfläche, z. B. `:16680` |
| `-safe-path` | Überschreibt den Sicherheitseingang der Verwaltungsoberfläche, z. B. `-safe-path /x7k2`. Er hat Vorrang vor dem Wert in der Konfigurationsdatei; beim Speichern anderer Einstellungen bleibt der Dateiwert erhalten, und ein in der Oberfläche geänderter Eingang gilt, sobald der Parameter entfernt ist. Ein ungültiger Wert wird mit einer Warnung im Systemprotokoll ignoriert. Das OpenWrt-LuCI-Plugin setzt damit den Sicherheitseingang |
| `-apply` | Verzeichnis für deklarative Konfiguration; lässt sich auch über die Umgebungsvariable `GATELY_APPLY_DIR` setzen, siehe unten |
| `-gateway-socket` | Stellt die Verwaltungsoberfläche zusätzlich auf diesem Unix-Socket bereit, zum Beispiel für das einheitliche fnOS-Gateway |
| `-gateway-prefix` | Pfadpräfix beim Zugriff über das Gateway, zum Beispiel `/app/gately` |
| `-api-docs` | Exportiert die API-Dokumentation (`openapi.json` und `API.md`) in das angegebene Verzeichnis und beendet das Programm |
| `-version` | Gibt die Versionsinformationen aus |

| Umgebungsvariable | Beschreibung |
| --- | --- |
| `GATELY_INITIAL_PASSWORD` | Initialpasswort des Administrators beim ersten Start (mindestens 8 Zeichen), ohne Angabe gilt das Standardpasswort `gately.cn`; ohne Wirkung, wenn das Konto bereits existiert. Ist es kürzer als 10 Zeichen oder zu schwach, muss es bei der ersten Anmeldung geändert werden |
| `GATELY_LANG` | Sprachcode, der zuerst gelesen wird, wenn die Serversprache auf „System folgen“ steht; danach folgen `LC_ALL`, `LC_MESSAGES` und `LANG` in dieser Reihenfolge |
| `GATELY_LOG_LEVEL` | Niedrigste Stufe der aufgezeichneten Laufzeitprotokolle: `debug`, `info`, `warn` oder `error`. Gilt, wenn „Protokollstufe“ unter „Protokolleinstellungen“ auf der Seite „Protokolle“ auf „Standard“ steht; ohne Angabe `info` |
| `GOMEMLIMIT` | Weiches Speicherlimit der Go-Laufzeit. Ist es nicht gesetzt und der cgroup des Containers begrenzt den Speicher (etwa mit `docker run --memory`), setzt Gately es beim Start automatisch auf 90 % dieses Limits, damit die Garbage Collection früher greift, bevor der Kernel den Prozess wegen OOM beendet. Eine ausdrückliche Einstellung (auch `off`) hat Vorrang; auf Hosts ohne Speicherlimit bleibt das Go-Standardverhalten erhalten |

## Konfigurationsverzeichnis

Die gesamte Konfiguration liegt im Konfigurationsverzeichnis, mit einer einfachen `<name>.json`-Textdatei pro Modul, atomar geschrieben und mit Dateirechten 0600. Damit können Sie:

- sie mit jedem Texteditor einsehen;
- das Verzeichnis in Git ablegen, jede Änderung per Diff prüfen und jederzeit zurückrollen;
- sichern, indem Sie einfach das Verzeichnis kopieren.

::: warning Hinweis
`ssl.json` enthält private Zertifikatsschlüssel. Stellen Sie vor dem Einchecken in die Versionsverwaltung sicher, dass das Repository privat ist, oder nehmen Sie die Datei in Ihre Ignore-Liste auf.
:::

**Einstellungen → Allgemein → Speicherbelegung** zeigt die Kapazität der Partition mit dem Konfigurationsverzeichnis, die Gesamtgröße des Konfigurationsverzeichnisses und die Belegung nach Zweck: Laufzeitprotokolle, Besucher-Audit, Audit-Protokoll der Vorgänge, Konfigurationsverlauf, Konfigurationssicherungen, Schutzdaten, Warteschlange für erneute Benachrichtigungen (`notify/`), Overlay-Netzwerkdaten, IP-Listen, Zertifikate, GeoIP-Datenbank, verwaltete Programme (`bin/`), File-Browser-Daten (`filebrowser/`), rclone-Mount-Daten und -Cache (`rclone/`), Konfigurationsdateien (einschließlich Docker-Compose-Projekte in `compose/`) und Sonstiges, damit Sie sehen, was den Datenträger füllt. Es werden nur Größen gezählt, symbolischen Links wird nicht gefolgt; ein **Protokollverzeichnis** außerhalb des Konfigurationsverzeichnisses wird separat aufgeführt und nicht zu dessen Größe gezählt. Gezählt wird beim Öffnen des Tabs; **Aktualisieren** zählt erneut.

## Deklarative Konfiguration {#apply}

Mit `-apply <Verzeichnis>` kopiert Gately bei jedem Start die Dateien `<Name>.json` aus diesem Verzeichnis in das Konfigurationsverzeichnis; Dateien mit identischem Inhalt werden nicht neu geschrieben. So lässt sich die Konfiguration zentral aus einem Git-Repository, einer Kubernetes-ConfigMap oder einem Deployment-Skript ausrollen.

- Vor dem Schreiben wird geprüft, ob jede Datei gültiges JSON ist; ist eine Datei ungültig, verweigert Gately den Start;
- `account.json` und `tokens.json` dürfen nicht überschrieben werden; Konten und Token werden ausschließlich in der Verwaltungsoberfläche verwaltet;
- Der überschriebene alte Inhalt landet im [Konfigurationsverlauf](/de/docs/guide/audit) und lässt sich jederzeit zurücksetzen.

## Verzeichnis für externe Programme

Tailscale, frp, cloudflared, File Browser und rclone betreiben die offiziellen externen Programme. Gately sucht die ausführbare Datei in dieser Reihenfolge:

1. dem in den Moduleinstellungen angegebenen Pfad;
2. dem Unterverzeichnis `bin/` des Konfigurationsverzeichnisses;
3. `PATH`.

Auf jeder Modulseite lassen sich die Programme online installieren, aktualisieren und zurücksetzen. Sie werden unter `bin/` installiert, frühere Versionen liegen in `bin/.versions/`; Details unter [Online installieren, aktualisieren und zurücksetzen](/de/docs/modules/tunnels#install). Sie können die Binärdateien auch selbst in das Konfigurationsverzeichnis legen, bei Docker-Bereitstellungen zum Beispiel `./gately-data/bin/frpc`; Tailscale benötigt sowohl `tailscale` als auch `tailscaled`.

## Laufzeitprotokolle {#runtime-logs}

Die Laufzeitprotokolle des Systems und aller Module werden standardmäßig nach `logs/` im Konfigurationsverzeichnis geschrieben und sind daher nach einem Neustart oder Upgrade weiterhin im Tab „Laufzeitprotokolle” der Seite „Überwachung & Diagnose → Protokolle” und in jedem Modul sichtbar:

- Eine JSON-Lines-Datei pro Quelle: `logs/<Modul-ID>.log`, Systemprotokolle in `logs/gately.log`. Beim Start werden die neuesten Einträge, bis zu „Aufbewahrte Protokollzeilen“, aus der Datei wiederhergestellt;
- Neue Einträge werden gebündelt mit höchstens 1 Sekunde Verzögerung geschrieben. Überschreitet eine Datei das Limit (standardmäßig 2 MB), wird sie nach `.1` rotiert und nur diese eine ältere Datei behalten, jede Quelle belegt also höchstens das Doppelte des Limits;
- Zugriffsprotokolle des Webdienstes sind umfangreich und werden oft nachträglich geprüft, daher werden sie tageweise archiviert: Wechselt die aktuelle Datei den Tag (oder überschreitet sie ein Viertel der Gesamtgröße, höchstens 16 MB), wird sie in `logs/webservice.<Startzeit>.log` umbenannt und im Hintergrund zu `.log.gz` komprimiert; die ältesten Archive werden gemäß „Aufbewahrung Zugriffsprotokolle (Tage)“ (standardmäßig 7) und „Gesamtgröße Zugriffsprotokolle (MB)“ (aktuelle Datei plus alle komprimierten Archive, standardmäßig 32 MB und höchstens 5 % der Partition mit den Protokollen) gelöscht;
- Jedes Modul speichert die aufgetretenen Protokollquellen in `logs/<Modul-ID>.sources`, die Liste bleibt über Neustarts erhalten;
- Die protokollbezogenen Einstellungen stehen unter „Protokolleinstellungen” oben rechts im Tab „Laufzeitprotokolle” (auf dem Smartphone über „Mehr” im Protokollbereich): Dort lässt sich „Protokolle speichern” abschalten, „Protokolldatei-Limit”, „Aufbewahrung Zugriffsprotokolle (Tage)” und „Gesamtgröße Zugriffsprotokolle (MB)” ändern oder das „Protokollverzeichnis” auf einen anderen absoluten Pfad legen (etwa ein Verzeichnis auf einer externen Festplatte; fehlt es, wird es angelegt und ist nur für den Benutzer zugänglich, unter dem Gately läuft), sofort wirksam. Nach einem Wechsel des Protokollverzeichnisses landen neue Protokolle im neuen Verzeichnis, die Dateien im alten bleiben liegen. Abgeschaltet bleiben Protokolle nur im Arbeitsspeicher und werden beim Neustart gelöscht;
- „Protokollstufe“ legt fest, welche Laufzeitprotokolle aufgezeichnet werden. Standard ist „Info und höher“: Debug-Protokolle werden nicht aufgezeichnet und gelangen weder auf die Protokollseiten noch in die Protokolldateien oder die Standardfehlerausgabe. Die Zeile pro Verbindung der Portweiterleitung und des Protokoll-Routings, Verbindungsabbrüche von Clients und fehlgeschlagene TLS-Handshakes für fremde Domains haben die Stufe Debug; um sie zu sehen, „Protokollstufe“ unter „Protokolleinstellungen“ auf „Debug und höher (alles)“ stellen. Die Änderung wirkt sofort nach dem Speichern und verursacht bei vielen Verbindungen spürbaren Mehraufwand. Zugriffsprotokolle der Webdienste haben die Stufe Info und werden mit „Warnung und höher“ oder „Nur Fehler“ nicht mehr aufgezeichnet. Die Umgebungsvariable `GATELY_LOG_LEVEL` legt die Stufe ebenfalls fest; eine in den Protokolleinstellungen gewählte Stufe hat Vorrang;
- Laufzeitprotokolle werden außerdem in der Serversprache auf die Standardfehlerausgabe geschrieben (das, was `docker logs` und `journalctl` zeigen). Diese Ausgabe wird im Hintergrund gebündelt geschrieben und vor dem normalen Beenden oder Neustart des Prozesses abgeschlossen; ist die Standardfehlerausgabe blockiert oder zu langsam und stehen mehr als 1 MB aus, werden neue Zeilen verworfen und eine Zeile nennt ihre Anzahl, Protokollseiten und Protokolldateien sind davon nicht betroffen. Dockers Standard-Logging-Treiber begrenzt die Größe der Container-Protokolle nicht; das Bereitstellungsbeispiel [docker-compose.yml](https://github.com/wangwanjie/gately/blob/main/deploy/docker-compose.yml) setzt mit `max-size` und `max-file` unter `logging.options` eine Grenze;
- Leeren steht unten im Menü „Mehr" im Protokollbereich als „Alle Logs von 〈Modul〉 löschen": Es löscht die Einträge aller Objekte dieses Moduls im Speicher sowie dessen Protokolldateien, rotierte Dateien, komprimierte Archive und die Quellenliste; die aktuellen Filter wirken sich nicht auf den Löschumfang aus. Der Bestätigungsdialog ist standardmäßig auf „Abbrechen" fokussiert; für Systemprotokolle, Nur-Lese-Konten und den Website-Protokolldialog wird kein Leeren angeboten. Für einen erneuten Test genügt „Ab jetzt" weiter unten, ohne zu leeren;
- Der Tab „Speicher" in den „Protokolleinstellungen" zeigt den tatsächlichen Stand auf der Festplatte: freien Speicher von Protokollverzeichnis und Partition (Hinweis unter 5 % oder 200 MB), die Anzahl der Einträge je Modul im Speicher, die Größe der Protokolldateien, den ältesten und neuesten Eintrag, die tatsächlich geltende Stufe, die Archivierungsrichtlinie sowie den Grund des letzten Schreibfehlers; außerdem erklärt er die möglichen Gründe, warum Protokolle nicht gefunden werden (nicht erfasst, abgelaufen, herausgefiltert, Abfrage fehlgeschlagen);
- Bei der Fehlersuche lässt sich im Protokollbereich über „Mehr" die Option „Debug-Protokolle vorübergehend aktivieren" nutzen: Sie gilt nur für das aktuelle Modul, standardmäßig 30 Minuten, und kehrt danach serverseitig automatisch zur in den Einstellungen gewählten Stufe zurück, ebenso nach einem Neustart; Änderungen an den Protokolleinstellungen während dieser Zeit betreffen dieses Modul nicht;
- Konfigurationssicherungen enthalten weder `logs/` noch das Audit-Protokoll `audit.log`.

### Anzeigen und filtern {#log-filter}

Der Tab „Laufzeitprotokolle” der Seite „Protokolle”, die Protokollkarte unten auf jeder Modulseite und das Protokoll-Popup eines Objekts verwenden denselben Protokollbetrachter. Die folgenden Bedingungen lassen sich kombinieren; Änderungen wirken sofort, und neue Einträge werden nur angehängt, wenn sie zutreffen:

- Stufe und Quelle (die Auswahlliste enthält alle Quellen aus der Modulkonfiguration und alle in den Protokollen aufgetretenen, etwa sämtliche Listener des Webdienstes, auch solche ohne bisherige Zugriffe oder mit Protokollen nur auf der Festplatte; eine Eingabe ist weiterhin möglich);
- Suchbegriffe: durch Leerzeichen getrennte Begriffe müssen alle zutreffen, doppelte Anführungszeichen fassen eine Phrase zusammen, ein vorangestelltes `-` schließt einen Begriff aus, z. B. `GET "timeout" -debug`; Treffer werden hervorgehoben. Ist die Oberfläche in einer anderen Sprache, suchen Sie mit dem übersetzten Text, den Sie auf dem Bildschirm sehen;
- Ausschließen: Einträge mit einem der Begriffe werden ausgeblendet, zusammen mit den Suchbegriffen; die Schreibweise ist dieselbe (durch Leerzeichen getrennt, doppelte Anführungszeichen für Phrasen), z. B. `debug "health check"`. Um einen Begriff auszuschließen, der selbst mit `-` beginnt, setzen Sie ihn in doppelte Anführungszeichen, etwa `"-v"`;
- IP unter Weitere Filter: vollständige Adresse, Bereich (z. B. `10.0.0.0/8`) oder Adressteil, durch Kommas getrennt; hat ein Eintrag kein eigenes IP-Feld, werden Adressen im Protokolltext erkannt, sodass auch fehlgeschlagene Anmeldungen und Einbruchschutz-Protokolle funktionieren; das Präfix `!` oder `-` schließt aus, z. B. blendet `!1.2.3.4, !10.0.0.0/8` diese Quellen aus, und es lässt sich mit eingeschlossenen Einträgen kombinieren (`10.0.0.0/8, !10.0.0.5`);
- Zeitraum unter Weitere Filter: von den letzten 15 Minuten bis zu den letzten 7 Tagen oder benutzerdefinierter Beginn und Ende;
- Die Werkzeugleiste des Web-Service hat außerdem zwei Anzeigeschalter, die nur die Anzeige betreffen (die Protokolle bleiben erhalten, die Auswahl merkt sich der Browser): Gesperrte Quellen ausblenden blendet Anfragen aus, die abgelehnt wurden, weil die Quelle gesperrt ist (hinter einem CDN greifen Kernel-Sperren nicht für die Verbindungen des CDN, gesperrte Besucher werden daher auf der Web-Ebene abgelehnt und hinterlassen 403- / 444-Einträge) sowie alle Anfragen von Quellen, die noch gesperrt sind, einschließlich der Anfragen, die die Sperre ausgelöst haben (sie erscheinen wieder, sobald die Sperre aufgehoben wird oder abläuft). Konsolenanfragen ausblenden blendet Anfragen mit einer Sitzung der Verwaltungsoberfläche dieser Instanz aus, etwa das Abfragen der Protokollseite, wenn Sie die Oberfläche über eine Web-Service-Site öffnen, und ist standardmäßig an. Diese Einträge tragen das Etikett „Blockiert durch=Gesperrt“ bzw. „Konsolenbenutzer=…“, die API-Parameter lauten `hideBanned=1` und `hideAdmin=1` (nur Administratorsitzungen zählen, schreibgeschützte Konten nicht; blockierte Anfragen erhalten nie die Konsolenbenutzer-Markierung);
- Protokolle des Webdienstes lassen sich zusätzlich nach Site-Name oder Domain und Statuscode (`404`, `4xx`, `500-599`, durch Kommas getrennt) filtern; die der WAF-Firewall nach Domain, und Treffer enthalten Domain und Regel-ID.

Ein Klick auf eine Quelle im Protokoll oder auf ein Tag wie „Site=…“ oder „Domain=…“ am Zeilenende filtert nach diesem Wert; ein Klick auf „Site=…“ in den Webdienst-Protokollen vergleicht den Site-Namen vollständig, die Symbolleiste zeigt ein entfernbares Tag „Site: …“ (API-Parameter `site`), und Sites mit ähnlichem Namen werden nicht eingemischt. Die API akzeptiert außerdem den Parameter `listener` (Listener-Schlüssel, exakter Vergleich); teilen sich zwei Listener einen Namen, erhalten ihre Protokollquellen die Listen-Adresse, etwa `HTTPS (0.0.0.0:443)` und `HTTPS ([::]:443)`, eindeutige Namen bleiben unverändert. Reichen die Einträge im Speicher nicht aus, setzt Ältere Protokolle laden die Suche im Verlauf der Protokolldateien fort (einschließlich der komprimierten Archive des Webdienstes; bei einem Zeitraumfilter werden Archive außerhalb des Zeitraums übersprungen); bei aktivierter Protokollspeicherung ist das Filtern daher nicht durch die Anzahl der aufbewahrten Protokollzeilen begrenzt. `GET /api/logs` und `GET /api/<Modul>/logs` akzeptieren dieselben Filterparameter, siehe [API-Referenz](/de/docs/reference/api-reference).

Die Höhe des Protokollbereichs lässt sich anpassen: Ziehen Sie die Leiste darunter (auf Touchscreens gedrückt halten und ziehen), ein Doppelklick auf die Leiste stellt die Standardhöhe wieder her, mit Fokus auf der Leiste funktionieren auch die Pfeiltasten. Protokollkarten auf Seiten und der Website-Protokolldialog merken sich ihre Höhe getrennt im aktuellen Browser. Die Vollbild-Schaltfläche rechts in der Werkzeugleiste lässt das Protokoll das ganze Fenster füllen; ein erneuter Klick oder Esc beendet den Vollbildmodus. Wenn Sie im Verlauf nach oben scrollen, werden neue Protokolle weiterhin angehängt, ziehen die Ansicht aber nicht mehr nach unten; unten rechts im Protokollbereich erscheint „Zum neuesten“ mit der Anzahl der inzwischen eingetroffenen Protokolle. Zurückscrollen ans Ende oder ein Klick auf die Schaltfläche setzt das automatische Scrollen fort.

### Erneut testen, Live-Status und Lesen {#log-reading}

- „Ab jetzt”: Setzt die Grenze auf den aktuell neuesten Eintrag dieses Moduls (ohne Filter) und zeigt nur neue Einträge danach; unter der Werkzeugleiste erscheint „Nur nach hh:mm:ss · Verlauf anzeigen”. Filtern, Blättern, Kopieren und Exportieren halten sich an diese Grenze, die Protokolle selbst bleiben unverändert; ein Klick auf „Verlauf anzeigen” hebt sie wieder auf. Lässt sich die Sequenzgrenze nach einem Dienstneustart nicht fortsetzen, wird stattdessen nach dem Zeitpunkt gefiltert, zu dem die Grenze gesetzt wurde, mit entsprechendem Hinweis. „Mehr → Test-Trennlinie einfügen” fügt an der aktuellen Stelle eine benennbare, entfernbare Trennlinie ein, die nur für diese Ansicht besteht;
- Rechts in der Werkzeugleiste zeigt der Status „Live / Stöbern / Pausiert / Verlaufsabfrage / Aktualisierung fehlgeschlagen” an; ein Klick pausiert, wobei Ansicht und Auswahl eingefroren bleiben und neue Protokolle zunächst zwischengespeichert werden (mit Anzahl; über 2000 Einträgen erfolgt ein Hinweis, und beim Fortsetzen wird die neueste Seite nachgeladen, mit einer anklickbaren Lücke für den Rest); bei einem festen historischen Zeitraum wird nicht mehr abgefragt; bei einer Netzwerkunterbrechung bleibt der vorhandene Inhalt erhalten und der Zeitpunkt des letzten Erfolgs sowie ein Wiederholungsversuch werden angezeigt, nach der Wiederherstellung wird dedupliziert angeschlossen;
- Unter „Mehr” lässt sich zwischen den Anzeigearten Komfortabel, Kompakt und Rohtext wechseln (beim Web-Dienst zusätzlich „Anfragetabelle” mit Spalten für Statuscode, Methode, Adresse, Dauer, Backend und Besucher) sowie Zeilenumbruch, Millisekunden anzeigen und Benachbarte Duplikate zusammenfassen aktivieren (zusammengefasst wird nur, wenn Quelle, Stufe, Nachricht und alle Felder übereinstimmen; Anzahl sowie Start- und Endzeit werden angezeigt, einzelne oder die ganze Gruppe lassen sich aufklappen oder kopieren). Der Rohtext-Modus zeigt den vom Server gespeicherten Originaltext ohne Übersetzung. Lange Nachrichten sind standardmäßig eingeklappt, Nachrichten mit JSON oder Stack-Trace sind markiert und lassen sich in den Details formatiert ansehen;
- Ein Klick auf die Detail-Schaltfläche am Zeilenende (auf dem Smartphone direkt auf die Zeile) öffnet die Details: Zeit (lokale Zeitzone und UTC), Stufe, Quelle und alle Felder, mit der Möglichkeit, Text, vollständigen Eintrag, JSON oder ein einzelnes Feld zu kopieren, sowie je 20 frühere und spätere Einträge (nur innerhalb des Objektumfangs, Stichwörter und Stufe werden gelockert; lässt sich auf „nur Einträge, die den aktuellen Filtern entsprechen” umschalten und weiterblättern). Einträge mit Korrelations-ID bieten „Zugehörige Einträge anzeigen”: modulübergreifend werden Zugriffsprotokolle, Backend-Fehler, WAF-Treffer und Einbruchschutz-Einträge derselben Webanfrage aufgelistet, oder derselbe geplante Lauf, dieselbe Zertifikatsausstellung und die davon ausgelöste Benachrichtigung;
- Shift oder Strg/Cmd beim Klicken gedrückt halten (auf dem Smartphone lange drücken) wählt mehrere aus: Auswahl kopieren, mit je 5 Zeilen Kontext oben und unten kopieren, oder „Anonymisiert kopieren”: der Server ersetzt nach den Regeln des Diagnosepakets IPs, Domains, Benutzer, Pfade, URL-Parameter, Zugangsdaten, Cookies und Authorization, gleiche Werte im selben Stapel erhalten denselben Platzhalter, und die Vorschau entspricht genau dem kopierten Inhalt;
- „Gespeicherte Abfragen” werden je Konto in diesem Browser gespeichert; standardmäßig nur Modul, Stufe, Zeitraum und Statuscode, vollständige Bedingungen wie Stichwort und IP nur nach ausdrücklicher Auswahl. „Abfragelink kopieren” enthält nur diese sicheren Felder;
- Auf dem Desktop gibt es oben Schnellzugriffe für „System” und zuletzt angesehene Module sowie eine durchsuchbare, nach der Navigation gruppierte Modulauswahl; beim Wechsel des Moduls bleiben Zeitraum, Stichwort, IP und Stufe erhalten, Bedingungen, die das neue Modul nicht unterstützt, werden mit Hinweis entfernt, und beim Zurückwechseln bleiben Ergebnis und Scrollposition erhalten. „Modulübergreifend” führt mehrere Module auf einer Zeitleiste zusammen (jeder Eintrag zeigt sein Modul, ein Klick auf das Modul-Tag springt dorthin), „Anomalieübersicht” fasst die neuesten Protokolle, die den aktuellen Filtern entsprechen, nach Stufenverteilung, Zeitverlauf, Rangliste der Quellen und häufigen Fehlern zusammen und nennt den Umfang und ob abgeschnitten wurde;
- Bei Objekten der einzelnen Module (Regeln, Aufgaben, Instanzen, Zertifikate, Listener usw.) öffnet „Mehr → Protokolle” direkt die Protokolle dieses Objekts: Neue Einträge werden über eine stabile ID zugeordnet und bleiben nach einer Umbenennung auffindbar; ältere Einträge werden über den Namen zugeordnet, mit entsprechendem Hinweis. Die Zertifikatskarte listet unter „Letzte Ausstellung” nach Lauf-ID Ausstellung, Speicherung und jedes Deploy-Ziel auf, wobei eine erfolgreiche Ausstellung und ein fehlgeschlagenes Deploy getrennt gekennzeichnet werden; bei geplanten Aufgaben lassen sich die „Protokolle dieses Laufs” ansehen; bei Benachrichtigungszustellungen lässt sich die auslösende Aufgabe oder Anfrage sowie Wiederholungen, Warteschlange und Nachsendungen einsehen.

### Exportieren {#log-export}

Über „Mehr → Exportieren…” im Protokollbereich lässt sich der Bereich wählen: der gesamte Verlauf, der den aktuellen Filtern entspricht (einschließlich Protokolldateien und komprimierter Archive, unter Beachtung der Anzeigegrenze, vom Server im Stream erzeugt, vom ältesten zum neuesten), die aktuell angezeigten Einträge oder die ausgewählten Einträge (optional mit je 5 Zeilen Kontext); als Format TXT, CSV oder JSON Lines, mit der Möglichkeit „Anonymisierter Export” zu wählen (dieselben Regeln wie bei „Anonymisiert kopieren”); der Dateiname enthält Modul und Zeitpunkt:

- CSV (Tabellenkalkulation): UTF-8 mit BOM, lässt sich direkt in Excel öffnen; die Spalten sind Zeit, Stufe, Quelle, Meldung sowie Felder wie IP, Domain, Site und Statuscode; Zellen, die mit `=`, `+`, `-` oder `@` beginnen, erhalten ein vorangestelltes einfaches Anführungszeichen, damit die Tabellenkalkulation von Besuchern übermittelte Pfade nie als Formeln ausführt;
- JSON Lines: ein Eintrag pro Zeile, mit denselben Feldern wie die Protokoll-API;
- Meldungen werden in der Oberflächensprache exportiert; auch Nur-Lese-Konten und API-Tokens mit reiner Leseberechtigung können exportieren, und Passwörter und Tokens in Adressen werden wie bei der Anzeige ausgeblendet;
- TXT: ein vollständiger Datensatz pro Zeile (Zeit mit Zeitzone, Stufe, Quelle, Nachricht und Felder), Zeilenumbrüche in der Nachricht werden escaped;
- Bei modulübergreifender Ansicht lassen sich die zusammengeführten Protokolle der ausgewählten Module exportieren (mit einer zusätzlichen Spalte für das Modul, bis zu 200.000 Einträge);
- Die API ist `GET /api/logs/export` und `GET /api/<Modul>/logs/export`, mit `format` gleich `txt`, `csv` oder `jsonl` und `redact=share` für den anonymisierten Export, die übrigen Filterparameter wie beim Anzeigen der Protokolle; der modulübergreifende Export läuft über `GET /api/logs/multi/export`; die API für die Quellenliste ist `GET /api/logs/sources` und `GET /api/<Modul>/logs/sources`.

## Verkehrsstatistik der Netzwerkschnittstellen {#net-traffic}

Die Karte Netzwerk in der Übersicht hat die Schaltfläche Verkehrsstatistik, die den Schnittstellenverkehr nach Tag oder Stunde zeigt:

- Einmal pro Minute liest Gately die kumulierten empfangenen und gesendeten Bytes der in der Übersicht angezeigten Schnittstellen, summiert sie stundenweise und hängt sie an `nettraffic.jsonl` im Konfigurationsverzeichnis an (geschrieben alle 10 Minuten und beim Beenden). Virtuelle Schnittstellen wie docker und veth sind wie in der Übersicht ausgeblendet; gezählt wird der gesamte Verkehr, auch der, der nicht über den Proxy von Gately läuft;
- Standardmäßig werden die letzten 30 Tage mit einem Balken pro Tag gezeigt (7 bis 365 Tage wählbar). Ein Klick auf einen Tag oder die Auswahl eines Tages im Datumsfeld zeigt den Stundenverkehr dieses Tages; bei mehreren Schnittstellen lässt sich eine einzelne ansehen;
- Tage und Stunden richten sich nach der aktuellen Zeitzone des Servers. Nach einem Systemneustart beginnen die Zähler bei 0 und der neue Wert wird unverändert gezählt; Verkehr, während Gately nicht läuft, wird nicht nachgetragen; kann das System die Zähler nicht lesen (zum Beispiel macOS), weist das Fenster darauf hin;
- Die Einträge werden standardmäßig 90 Tage aufbewahrt und belegen sehr wenig Platz (etwa 100 Byte pro Stunde und Schnittstelle). Schalter und Aufbewahrung (bis 365 Tage) stehen für Administratoren unten im Statistikfenster; im ausgeschalteten Zustand wird nichts Neues erfasst und vorhandene Einträge bleiben erhalten, und das Fenster bietet Einträge leeren;
- Die API ist `GET /api/system/nettraffic` (Parameter `days`, `date` und `nic`); Leeren erfolgt mit `DELETE /api/system/nettraffic`. Siehe die [API-Referenz](/de/docs/reference/api-reference).

## Bestätigung nach dem Speichern und automatische Rücksetzung {#confirm}

Wenn Sie Gately aus der Ferne über eine Domain verwalten, können Änderungen an Portweiterleitung, Protokoll-Routing, Webdienst oder globalen Einstellungen genau den Weg kappen, über den die Verwaltungsoberfläche läuft. Deshalb prüft die Oberfläche nach dem Speichern dieser Einstellungen über eine neu geöffnete Verbindung, ob Gately noch erreichbar ist:

- Funktioniert der Zugriff, wird still im Hintergrund bestätigt;
- lässt er sich nicht bestätigen, erscheint ein Dialog mit Countdown, der automatisch bestätigt, sobald der Zugriff zurückkommt; „Jetzt zurücksetzen“ gibt es, solange Gately noch erreichbar ist, sonst kommt auch diese Anfrage nicht durch – warten Sie den Countdown ab oder führen Sie `gately rollback -pending` auf dem Server aus;
- ist bei Fristende noch nichts bestätigt, startet Gately neu und stellt beim Start die vorherige Konfiguration wieder her. Die geänderte Fassung bleibt im [Konfigurationsverlauf](/de/docs/guide/audit). Die Seite lädt neu, sobald Gately wieder da ist, und zeigt an, welche Änderungen zurückgesetzt wurden.

Die Bestätigung läuft über einen WebSocket: Der Browser öffnet dafür immer eine neue Verbindung, die also über die geänderte Weiterleitung und die Listener geht. Vor der Änderung geöffnete langlebige Verbindungen erreichen nach einem Hot-Update weiterhin das alte Ziel und beweisen nichts über die neue Konfiguration.

Schlägt der WebSocket für die Bestätigung fehl, sendet die Seite eine gewöhnliche Anfrage, um zu prüfen, ob Gately erreichbar ist. Ist es erreichbar, ist nur die neue WebSocket-Verbindung gescheitert, und der Dialog weist darauf hin, dass ein vorgeschalteter Proxy oder CDN, die Proxy-Einstellungen des Browsers oder Erweiterungen WebSockets blockieren könnten (außer die Änderung betrifft Zertifikate, TLS-Versionen oder Ports, die neue Verbindungen von sich aus scheitern lassen können). „Behalten“ zeigt dann einen passenden Hinweis.

Einstellungen, die erst nach einem Neustart wirken (Listen-Adressen der Oberfläche, Modulschalter), werden beim Neustart aus der Verwaltungsoberfläche erfasst, und die Frist beginnt nach dem Neustart. Startet Gately 3-mal hintereinander ohne Bestätigung (etwa weil die neue Konfiguration den Betrieb verhindert), wird ebenfalls zurückgesetzt. Öffnen Sie die Oberfläche unter einer neuen Adresse, während eine Änderung aussteht, fragt ein Dialog „Behalten“ oder „Jetzt zurücksetzen“.

Die Frist stellen Sie unter „Einstellungen → Verwaltungszugang → Konsolen-Listener → Nach dem Speichern bestätigen“ ein (30–600 Sekunden, Standard 90) oder schalten die Funktion ab. Sie gilt nur für Speichervorgänge in der Verwaltungsoberfläche; Änderungen per API-Token und Skript sind nicht betroffen. Die API ist `GET /api/system/confirm`.

### Warnung vor dem Speichern: aktueller Zugriffsweg {#access-path}

Gately erkennt, über welche seiner eigenen Weiterleitungen Ihre Verbindung zur Verwaltungsoberfläche läuft: Portweiterleitung und Protokoll-Routing erfassen einen Sprung, wenn sie sich mit einem Ziel auf diesem Rechner verbinden, und der Webdienst fügt beim Weiterleiten an die Oberfläche signierte Weginformationen hinzu (von außen nicht fälschbar). Die Karte „Aktueller Zugriffsweg“ oben unter „Einstellungen → Verwaltungszugang“ zeigt den Weg, etwa `Besucher → Protokoll-Routing „vps-443“ → Webdienst „main“ › Site „admin.example.com“ → Verwaltungsoberfläche`. Programme auf diesem Rechner wie frp oder Cloudflare Tunnel erscheinen als „Dieser Rechner“.

Vor dem Speichern fragt die Oberfläche den Server, ob die Änderung diesen Weg betrifft. Wenn ja, nennt ein Dialog die Gründe und hebt den betroffenen Sprung hervor; Sie können abbrechen oder „Trotzdem speichern“:

- Weiterleitungseinstellungen einer Regel, eines Listeners oder einer Site auf dem Weg ändern (nur Name, Gruppe oder Notiz zählt nicht), sie deaktivieren oder löschen oder die Site in einen anderen Listener verschieben;
- ein Modul auf dem Weg abschalten (seinen Hauptschalter oder die Einstellung „Module“);
- die genutzte Listen-Adresse der Oberfläche ändern;
- „Nur LAN“ einschalten, während Sie von außen verbunden sind, oder „HTTPS erzwingen“ bei HTTP.

Neben der Warnung bleiben Bestätigung und automatische Rücksetzung oben aktiv, sodass auch Wege geschützt sind, die Gately nicht sieht (etwa ein weiterer Reverse-Proxy davor). Die API ist `GET /api/system/access-path` und `POST /api/system/access-path/check`.

### Sammeländerung: mehrere Änderungen, die nur zusammen funktionieren {#changeset}

Manche Änderungen funktionieren nur zusammen, etwa den Port, an den das Protokoll-Routing zum Webdienst weiterleitet, auf 18081 zu ändern und dann den Listener des Webdiensts auf 18081 zu verlegen. Speichern Sie nur die erste, bricht Ihr aktueller Zugriff ab und die zweite ist nicht mehr möglich. Nutzen Sie dafür eine Sammeländerung:

1. Wählen Sie in der Warnung vor dem Speichern „Zurückhalten, später gemeinsam anwenden“ oder klicken Sie in der Karte „Aktueller Zugriffsweg“ unter „Einstellungen → Verwaltungszugang“ auf „Sammeländerung starten“;
2. Ab dann schreiben Speichervorgänge bei Portweiterleitung, Protokoll-Routing und Webdienst nur die Konfiguration: Die Seiten zeigen die neuen Werte, laufende Regeln und Listener bleiben aber unverändert und Ihr aktueller Zugriffsweg bleibt nutzbar. Ein Banner oben auf der Seite listet die zurückgehaltenen Regeln und Listener auf, Warnungen vor dem Speichern entfallen in dieser Zeit;
3. Sind Sie fertig, klicken Sie im Banner auf „Alle anwenden“: Die zurückgehaltenen Änderungen werden auf einmal in Speicherreihenfolge wirksam und wie ein einzelnes Speichern über eine neue Verbindung bestätigt; gelingt das nicht, wird die ganze Sammeländerung auf die Konfiguration von vor ihrem Start zurückgesetzt;
4. Zum Verwerfen klicken Sie auf „Änderungen verwerfen“: Gately stellt die Konfiguration von vor der Sammeländerung wieder her und startet neu.

Vor „Alle anwenden“ prüft Gately, ob die Listen-Adressen der zurückgehaltenen Regeln und Listener auf diesem Rechner nutzbar sind, und listet andernfalls die betroffenen mit dem Grund des Systems auf, damit Sie entscheiden können; auch die Warnung vor dem Speichern weist auf eine nicht nutzbare neue Listen-Adresse hin. Lässt sich die Änderung nicht bestätigen oder wurde sie zurückgesetzt, zeigen Dialog und Rücksetzhinweis die Fehler, die die Module in der Zwischenzeit gemeldet haben, etwa einen Listener, der nicht startet. Beachten Sie, dass macOS standardmäßig nur 127.0.0.1 einrichtet; für 127.0.0.2 oder eine andere Loopback-Adresse zuerst `sudo ifconfig lo0 alias 127.0.0.2` ausführen. Unter Linux ist der ganze Bereich 127.0.0.0/8 direkt nutzbar.

Globale Einstellungen gehören nicht zur Sammeländerung und wirken weiterhin sofort. Startet Gately während einer Sammeländerung neu, startet es mit der neuen Konfiguration und wartet wie bei einem einzelnen Speichern auf Bestätigung. Die API ist `POST /api/system/changeset/begin`, `/apply` und `/discard`.

### Rücksetzung per Befehlszeile {#rollback-cli}

Ist die Verwaltungsoberfläche bereits unerreichbar, führen Sie auf dem Server `gately rollback` aus (Docker: `docker exec -it gately gately rollback`). Der Befehl listet die ausstehende Änderung und die letzten Speichervorgänge auf und lässt Sie per Nummer einen rückgängig machen, oder Sie nutzen Optionen:

| Befehl | Wirkung |
| --- | --- |
| `gately rollback -list` | Nur auflisten, nichts ändern |
| `gately rollback -last` | Letztes Speichern rückgängig machen: die Konfiguration erhält ihren Inhalt von davor zurück |
| `gately rollback -pending` | Ausstehende Konfigurationsänderung sofort zurücksetzen |
| `gately rollback -config portforward -version <Version>` | Eine Konfiguration auf eine Verlaufsversion zurücksetzen (siehe `-list`) |

Bestätigt wird durch Eingabe von `yes`; in Skripten `-y` anhängen. Läuft Gately, übernimmt es die Rücksetzung und startet neu; sonst werden die Konfigurationsdateien direkt umgeschrieben und gelten ab dem nächsten Start. Der vorherige Inhalt landet ebenfalls im [Konfigurationsverlauf](/de/docs/guide/audit), die Rücksetzung lässt sich also selbst rückgängig machen. Mit `-c` geben Sie ein nicht standardmäßiges Konfigurationsverzeichnis an.

## Sicherung und Wiederherstellung

Unter „Einstellungen“ finden Sie Konfigurationssicherung und -wiederherstellung; dort liegt auch der Einstieg für den Import von Lucky-Konfigurationen.

Beim Wiederherstellen können Sie „Aktuelles Administratorkonto beibehalten“ aktivieren (API-Parameter `keepAccount=1`): `account.json`, `tokens.json` und die Drittanbieter-Anmeldung der Systemeinstellungen aus der Sicherung werden ignoriert; aktuelles Konto, Passwort, Zwei-Faktor-Authentifizierung, Nur-Lese-Benutzer, API-Token und die Drittanbieter-Anmeldung an der Verwaltungsoberfläche bleiben unverändert, die übrigen Einstellungen stammen aus der Sicherung, und auch eine Sicherung ohne `account.json` lässt sich wiederherstellen – passend, um die Konfiguration einer anderen Instanz zu übernehmen. Solange das Standardpasswort verwendet wird, wird die Wiederherstellung abgelehnt; ändern Sie zuerst das Passwort.

# Web-Terminal

Verbinden Sie sich aus dem Browser mit SSH- und Telnet-Servern oder der lokalen Shell. Sitzungen bleiben auf dem Server erhalten und lassen sich nach einem Verbindungsabbruch wieder anbinden. Der Einstieg ist „Hosts → Web-Terminal“ in der Seitenleiste.

## Verbindungstypen

| Typ | Beschreibung |
| --- | --- |
| SSH | Unterstützt Passwort- und Private-Key-Authentifizierung (privaten Schlüssel einfügen oder einen `keyFile`-Pfad auf dem Server angeben; Passphrasen für Schlüssel werden unterstützt). Einstellbar sind das `workDir`, in das nach der Anmeldung gewechselt wird, `keepAlive`, das Verbindungs-Timeout (1 bis 120 Sekunden, Standard 15) und ein Proxy |
| Telnet | Standardport 23. Werden Eingabeaufforderungen wie `login:`, `username:` und `password:` erkannt, wird das jeweilige Feld einmalig automatisch ausgefüllt. Ein Proxy ist einstellbar |
| Lokale Shell | Öffnet direkt eine Shell auf dem Gerät, auf dem Gately läuft. Shell-Pfad, Arbeitsverzeichnis und zusätzliche Umgebungsvariablen sind angebbar |

Jede Verbindung kann eine Bemerkung haben. Die Verbindungsliste unterstützt Sortieren per Drag-and-drop und „Verbindung testen“: Bei SSH werden Serverversion und Latenz zurückgegeben, bei Telnet wird nur die TCP-Erreichbarkeit geprüft (auch über den Proxy), und Verbindungen zur lokalen Shell lassen sich nicht testen. Beim Bearbeiten einer Verbindung werden Passwort, privater Schlüssel, Schlüssel-Passphrase und Proxy-Passwort maskiert angezeigt, und die ursprünglichen Werte bleiben erhalten, wenn Sie sie nicht ändern. Arbeitsverzeichnis, Timeout, Keepalive, Proxy und Schnellzugriffs-Verzeichnisse stehen unter „Erweiterte Einstellungen“, die sich bei nicht standardmäßigen Werten automatisch aufklappt.

Über der Verbindungsliste steht immer ein Suchfeld, das Namen, Gruppe, Bemerkung und Adresse wortweise abgleicht; Treffergruppen klappen beim Tippen automatisch auf, nach dem Leeren kehrt der vorherige Zustand zurück. Mit den Pfeiltasten wird die Markierung bewegt, Enter öffnet, Esc leert. Die erste Zeile jeder Verbindung zeigt den Namen und die Zahl der auf dieser Seite geöffneten Tabs, die zweite Protokoll, Benutzer und Adresse, die dritte die Bemerkung. Haben Namen dasselbe Präfix, bleibt das unterscheidende Ende erhalten (etwa `prod-gz…-02`), und beim Überfahren erscheinen vollständiger Name und Adresse. Die Verbindungsspalte lässt sich in der Kopfzeile des Arbeitsbereichs ausblenden.

Unter „Einstellungen“ lassen sich „SSH-Zugangsdaten-Vorlagen“ verwalten (Passwort oder privater Schlüssel, optional mit Standard-Benutzername). Beim Hinzufügen oder Bearbeiten einer SSH-Verbindung wählen Sie eine Vorlage, um sie wiederzuverwenden. Mehrere Verbindungen können dieselben Zugangsdaten nutzen, Änderungen an der Vorlage gelten beim nächsten Verbindungsaufbau. Eine Vorlage, die noch von einer Verbindung verwendet wird, lässt sich nicht löschen.

### Proxy

SSH- und Telnet-Verbindungen können jeweils einen eigenen ausgehenden Proxy vom Typ `socks5` oder `http` nutzen, mit optionalem Proxy-Benutzernamen und -Passwort.

### Trust on first use für Host-Schlüssel

Beim ersten Aufbau einer SSH-Verbindung wird der Host-Fingerabdruck des Servers gespeichert und als vertrauenswürdig behandelt; bei jeder späteren Verbindung wird er geprüft. Nach einer Neuinstallation des Servers oder wenn sich seine Schlüssel ändern, führen Sie an der Verbindung „Host-Fingerabdruck zurücksetzen“ aus, um ihm erneut zu vertrauen.

- Zusammen mit dem Fingerabdruck wird der Schlüsseltyp gespeichert (`hostKeyType`). Verbindungseditor, Hinweis beim ersten Vertrauen und Fehlermeldung bei Abweichung zeigen ihn als `ECDSA SHA256:...`, in der Schreibweise von `ssh-keygen -l`, damit er sich mit der Ausgabe von `ssh-keyscan` vergleichen lässt;
- Ist ein Typ gespeichert, handelt die Verbindung nur diesen Host-Schlüsseltyp aus. Fehlt der Typ, ist er unbekannt oder bietet der Server ihn nicht mehr an, werden die übrigen Typen mit je einem Handshake versucht; akzeptiert wird nur ein Schlüssel, dessen Fingerabdruck zum gespeicherten passt, anschließend wird der Typ nachgetragen;
- Server haben meist mehrere Host-Schlüssel (ECDSA, RSA, Ed25519 usw.), daher lässt sich auch ein Fingerabdruck eines anderen Typs aus `ssh-keyscan` oder einem anderen Werkzeug direkt eintragen;
- Die Prüfung des Host-Schlüssels erfolgt vor der Authentifizierung: Passen alle Host-Schlüssel des Servers nicht zum gespeicherten Wert, meldet die Verbindung einen geänderten Host-Schlüssel, zeigt gespeicherten und aktuellen Typ samt Fingerabdruck und sendet weder Passwort noch Signatur;
- „Verbindung testen“ zeigt bei einer ersten Verbindung Fingerabdruck und Typ des Servers an und speichert nichts; beim Bearbeiten einer Verbindung bleibt der gespeicherte Typ erhalten, das Ändern von Host oder Port, das manuelle Überschreiben des Fingerabdrucks und „Host-Fingerabdruck zurücksetzen“ löschen ihn.

## Sitzungen

- Sitzungen bleiben auf dem Server erhalten. Nach einem Neuladen des Browsers oder einem Verbindungsabbruch binden Sie sich aus der Sitzungsliste wieder an; beim Anbinden wird zuerst der Ausgabepuffer erneut abgespielt, danach die Ausgabe live gestreamt;
- Mehrere Clients können sich gleichzeitig an dieselbe Sitzung anbinden, mit gemeinsamer Eingabe und per Broadcast verteilter Ausgabe;
- Sitzungen können eine Bemerkung haben. Die Sitzungsliste zeigt Erstellungszeit, Zeit der letzten Aktivität, Fenstergröße sowie gesendete und empfangene Bytes;
- Nach dem Neuladen der Seite werden noch aktive Sitzungen als Tabs samt geteiltem Layout wiederhergestellt;
- Ohne geöffneten Tab listet der Arbeitsbereich bis zu 3 vom Server aufbewahrte Sitzungen auf (Ziel, Bemerkung, Zeit der letzten Aktivität und weitere angebundene Clients); „Fortsetzen“ bindet sich an die ursprüngliche Sitzung an, ohne eine neue anzulegen, „Neue Sitzung“ startet eine weitere. Das Menü der Verbindungszeile bietet ebenfalls „Zur offenen Sitzung zurück“, während die Verbindungsschaltfläche und ein Doppelklick weiterhin eine neue Sitzung anlegen;
- Vor dem Schließen eines Tabs entscheiden die weiteren angebundenen Clients der Sitzung und `sessionKeepAlive`: Ist eine Aufbewahrungszeit gesetzt, wird direkt geschlossen und im Hinweis „Wiederherstellen“ angeboten (gültig innerhalb der Aufbewahrungszeit und weiterhin abhängig von Leerlauf-Timeout, Neustart und Beenden auf der Gegenseite); ist sie 0 und diese Seite der letzte Client, oder lässt sich die Einstellung nicht lesen, wird zuerst bestätigt. Sind weitere Clients angebunden oder ist die Sitzung bereits beendet, wird direkt geschlossen. Beim Schließen mehrerer Tabs hintereinander bleibt nur der neueste Hinweis. „Sitzung beenden“ trennt alle angebundenen Clients; scheitert das Beenden, bleibt der Tab erhalten und der Grund wird angezeigt. Bereiche, die gerade neu verbinden, bieten „Jetzt erneut versuchen“, und das Tab-Menü beendeter Sitzungen zeigt „Neue Sitzung“;
- Kurzbefehle sind mit „Nur einfügen“, „Senden + Enter“ oder „N Zeilen, nacheinander“ gekennzeichnet; mehrzeilige Kurzbefehle und mehrzeiliges Einfügen nennen vor dem Senden den Ziel-Tab und die Zeilenzahl. Vor dem Lesen der Zwischenablage oder der Bestätigung werden Ziel-Tab und Verbindung notiert und danach noch einmal geprüft; wurde in der Zwischenzeit der Tab gewechselt, neu verbunden oder getrennt, wird nichts gesendet und auch nicht später nachgeholt;
- Sitzungsprotokolle erfassen nur Metadaten: Sitzungsstart, Client-Anbindungen und Sitzungsende, mit dem Verbindungsziel (Host und Port bei SSH und Telnet, `local` bei der lokalen Shell), dem angemeldeten Benutzer, der gehandelt hat, und der Quelladresse (hinter vertrauenswürdigen Proxys die echte Client-Adresse); der Endeintrag enthält zusätzlich Dauer und Grund. Die Einträge einer Sitzung verwenden die Sitzungs-ID als Korrelations-ID. Befehle, Eingaben, Passwörter, Zwischenablage und Bildschirminhalt werden nie protokolliert. „Mehr → Protokolle“ in der Verbindungsliste öffnet die Sitzungsprotokolle dieser Verbindung;
- Das Terminal hat eine eingebaute Suche (Stichwort eingeben, mit Enter zum nächsten Treffer, mit Shift+Enter zum vorherigen), Kopieren, Einfügen, Bildschirm löschen, Schriftgröße anpassen, Vollbild und mehrere Farbschemata (standardmäßig passend zum Oberflächendesign, oder fest eingestellt).

### Einstellungen

Passen Sie diese unter „Einstellungen“ oben rechts auf der Seite an:

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `allowLocalShell` | Aus | Ob das Öffnen der lokalen Shell erlaubt ist |
| `maxSessions` | 20 | Maximale Anzahl gleichzeitiger Sitzungen, bis zu 1000. Wird darüber hinaus eine Sitzung erstellt, kommt HTTP 429 zurück |
| `idleTimeout` | 0 | Eine Sitzung endet automatisch, wenn so viele Minuten lang weder Ein- noch Ausgabe erfolgt; 0 bedeutet unbegrenzt |
| `bufferSize` | 256 | Pro Sitzung vorgehaltener Wiedergabepuffer (KB), bis zu 16384 |
| `heartbeatInterval` | 30 | Intervall des WebSocket-Heartbeats (Sekunden), bis zu 600 |
| `sessionKeepAlive` | 0 | Minuten, die eine Sitzung nach dem Trennen des Browsers erhalten bleibt; 0 beendet sie sofort beim Trennen, bis zu 10080 |

::: tip
Damit Sie sich nach einem Verbindungsabbruch wieder verbinden können, setzen Sie `sessionKeepAlive` auf einen Wert größer als 0. Bei 0 endet die Sitzung, sobald der Browser die Verbindung trennt.
:::

## SFTP-Dateimanager

Das Ordnersymbol in der Terminal-Werkzeugleiste öffnet das Panel des Dateimanagers. SSH-Verbindungen bearbeiten entfernte Dateien über SFTP, Verbindungen zur lokalen Shell arbeiten direkt auf dem Dateisystem des Geräts, auf dem Gately läuft. Telnet-Verbindungen haben keinen Dateimanager. Der lokale Dateimanager setzt voraus, dass „Lokale Shell erlauben“ aktiviert ist.

| Funktion | Beschreibung |
| --- | --- |
| Durchsuchen | Brotkrumen- und Übergeordnet-Navigation, Verzeichnisse zuerst und nach Namen sortiert, mit umschaltbarer Sortierung; zeigt Berechtigungen, Größe, Änderungszeit und Besitzer |
| Erstellen | Neuer Ordner, neue leere Datei |
| Hochladen | Upload mehrerer Dateien; auf dem Desktop lassen sich ganze Ordner hochladen (die Unterverzeichnisstruktur bleibt erhalten). Dateien mit gleichem Namen werden überschrieben, und das Panel zeigt den Upload-Fortschritt |
| Herunterladen | Streaming-Download mit Unterstützung für Fortsetzen (`Range`) |
| Online bearbeiten | Textdateien ansehen und speichern; Dateien über 1 MB oder Binärdateien lassen sich nicht ansehen; bei einem Speicherfehler bleiben Text, Cursor und Scrollposition erhalten, und vor dem Wechsel der Route, dem Schließen des Panels oder dem Öffnen einer anderen Datei wird gefragt, ob die Änderungen verworfen werden sollen |
| Umbenennen, kopieren, einfügen | Beim Kopieren in dasselbe Verzeichnis wird die Datei automatisch in `name copy.ext`, `name copy 2.ext` umbenannt |
| Löschen | Mehrfachauswahl für Sammellöschung; Verzeichnisse werden rekursiv gelöscht; das Wurzelverzeichnis ist geschützt |
| Komprimieren und entpacken | Komprimieren als `zip` oder `tar.gz`; Entpacken von `zip`, `tar`, `tar.gz` und `tgz`; der Archivinhalt (bis zu 10000 Einträge) lässt sich vor dem Entpacken ansehen. Komprimieren und Entpacken übernimmt Gately selbst, auf dem entfernten Host müssen also keine Befehle installiert sein |
| Berechtigungen ändern | Oktale Berechtigungen (0 bis 7777), bei Verzeichnissen mit Option für rekursives Anwenden |
| Schnellzugriff | Häufig genutzte Verzeichnisse pro Verbindung speichern und mit einem Klick ansteuern |
| Pfad kopieren, ins Terminal einfügen | „Vollständigen Pfad kopieren“ im Dateimenü; ist das aktive Terminal mit demselben Host verbunden, gibt es zusätzlich „Ins Terminal einfügen“, das den nach Shell-Regeln in Anführungszeichen gesetzten Pfad vorab anzeigt und ohne Enter im Terminal eingibt; Pfade mit Steuerzeichen wie Zeilenumbrüchen lassen sich nur kopieren |

Beim Entpacken wird ein Archiv, das einen Eintrag mit `..` enthält, zum Schutz vor Directory Traversal als Ganzes abgelehnt, Einträge für symbolische und harte Links werden übersprungen, und von den Dateiberechtigungen bleiben nur die rwx-Bits erhalten. Auf Mobilgeräten bietet das Panel einen Mehrfachauswahl-Modus und ein Aktionsmenü.

Jeder Upload-Stapel legt beim Erstellen Verbindung, Zielverzeichnis und Dateiliste fest und lädt die Dateien nacheinander hoch. Angezeigt werden „Upload nach 〈Host〉 · 〈Verzeichnis〉 · 3/8“ und die Fehler je Datei; einzelne Dateien oder nur die fehlgeschlagenen lassen sich wiederholen, wartende Dateien stoppen und die aktuelle Datei abbrechen (nicht fertig übertragene Dateien können zurückbleiben; nach dem Abbruch wird das Verzeichnis zur Kontrolle neu gelesen). Das Schließen des Panels oder das Öffnen von Dateien eines anderen Hosts stört laufende Uploads nicht; bei geschlossenem Panel zeigt ein Chip Ziel und Fortschritt, ein Klick führt zurück zum jeweiligen Host. Beim Verlassen der Seite während eines Uploads wird zuerst nachgefragt. Das Dateimanager-Panel wird erst beim ersten Öffnen geladen.

## Kurzbefehle

Das Dropdown „Kurzbefehle“ listet die globalen Kurzbefehle auf; ein Klick sendet den Kurzbefehl an das aktuelle Terminal. Jeder Kurzbefehl hat einen `name`, einen `command` und `sendEnter` (ob nach dem Senden automatisch Enter gedrückt wird). Kurzbefehle hinzufügen, bearbeiten und löschen Sie über „Kurzbefehle verwalten“ am Ende des Dropdowns.

## Geteilte Ansicht

Das Menü „Teilen“ in der Werkzeugleiste bietet nebeneinander, untereinander und als Raster angeordnete Layouts mit bis zu 4 Bereichen gleichzeitig. Ist die geteilte Ansicht aktiv, schließt sich jede Verbindung, die Sie öffnen, automatisch der Teilung an; Sie können auch auf einen anderen Tab klicken, um ihn hinzuzufügen. Über die Titelleiste eines Bereichs entfernen Sie eine Sitzung aus der Teilung. Das geteilte Layout wird auf dem Server gespeichert und nach dem Neuladen der Seite wiederhergestellt. Auf schmalen Bildschirmen wird die geteilte Ansicht automatisch abgeschaltet, das gespeicherte Layout bleibt erhalten.

## Mobile Unterstützung

- Auf schmalen Bildschirmen sind Verbindungsliste und Terminal getrennte Ansichten, und die Zurück-Schaltfläche oben links in der Terminalansicht führt zur Liste zurück; die Kopfzeile der Terminalansicht besteht aus Zurück, Name und Nummer der aktuellen Sitzung, Dateien und „Mehr“; ein Tipp auf den Sitzungsnamen öffnet eine durchsuchbare Sitzungsliste, Wechseln und Schließen sind getrennte Schaltflächen; die Suche in der Terminalausgabe ist der erste Eintrag unter „Mehr“. Die Seitenkopfzeile enthält nur noch „Verbindung hinzufügen“, Sitzungen, Kurzbefehle und Einstellungen liegen unter „Mehr“;
- Der Terminalbereich folgt dem sichtbaren Viewport und wird kleiner, wenn die Bildschirmtastatur erscheint;
- Die virtuelle Tastenleiste ist eine einzelne, seitlich wischbare Zeile. Sie bietet `Esc`, `Tab`, `Ctrl`, `Alt` (einrastend), Pfeiltasten (gedrückt halten wiederholt), gängige Sonderzeichen und einen Zugang zu den Kurzbefehlen; rechts ist eine Tastatur-Schaltfläche fixiert, die die Tastatur ein- oder ausblendet. Standardmäßig erscheint und verschwindet die Leiste mit der Bildschirmtastatur; ist die Tastatur geschlossen, holt eine schwebende Schaltfläche unten rechts sie zurück. Wer Pfeiltasten, Blättern und andere Tasten ohne Tastatur nutzen möchte, aktiviert im Menü **Mehr** die Option **Tastenleiste immer anzeigen**.
- Kopieren und Einfügen: Mit einem Finger lange auf das Terminal drücken öffnet den Auswahlmodus. Das Wort unter dem Finger wird ausgewählt; die Auswahl lässt sich mit den Ziehpunkten des Systems anpassen, der Verlauf durchscrollen, danach oben auf **Kopieren** tippen, alternativ **Alles auswählen** oder **Einfügen**. Lange, automatisch umbrochene Zeilen werden als eine Zeile kopiert. **Auswählen und kopieren** im Menü **Mehr** öffnet den Auswahlmodus mit dem aktuellen Bildschirm ausgewählt. Rechts in der Tastenleiste ist eine Einfügen-Taste fixiert: Über HTTPS liest sie die Zwischenablage des Systems direkt; über HTTP oder wenn der Browser ablehnt, öffnet sie ein Einfügefeld zum manuellen Einfügen oder zum Senden eines Eintrags aus **Zuletzt kopiert** mit einem Tipp (nur im aktuellen Browser-Tab gespeichert, höchstens 10 Einträge; auch über **Zwischenablage-Verlauf** im Menü **Mehr** erreichbar). Beim Einfügen mehrerer Zeilen, während das entfernte Programm Bracketed Paste nicht aktiviert hat, wird zuerst nachgefragt, damit nicht jede Zeile versehentlich als Befehl ausgeführt wird. Bei geöffneter Bildschirmtastatur sitzt das Einfügefeld direkt über der Tastatur und scrollt bei viel Inhalt in sich selbst. Auf Android wird bei schneller Eingabe mit Gboard und ähnlichen Tastaturen jedes Zeichen nur einmal gesendet; Kompositionseingaben wie Pinyin bleiben unberührt.

## Sicherheit

Ein Terminal entspricht der Ausführung beliebiger Befehle auf dem Zielhost, daher setzt Gately standardmäßig diese Einschränkungen:

- **Die lokale Shell ist standardmäßig aus** und muss in den Einstellungen ausdrücklich aktiviert werden;
- **Lokale Shell im Container**: Bei einer Docker-Bereitstellung läuft die lokale Shell im Gately-Container; diesen Container von dort aus zu stoppen oder neu zu erstellen bricht mittendrin ab und hinterlässt einen halb fertigen Zustand. Zum Aktualisieren von Gately die Aktualisierungsaktion in der Containerliste der [Docker-Verwaltung](/de/docs/modules/docker#container) verwenden;
- **Zustimmung zur Nutzungsvereinbarung**: Beim ersten Aktivieren der lokalen Shell, Erstellen einer Sitzung, Anbinden an eine Sitzung oder Nutzen des Dateimanagers erscheint eine Nutzungsvereinbarung, der Sie zustimmen müssen, um fortzufahren;
- **Zwei-Faktor-Authentifizierung (2FA)**: Nachdem Sie in den Sicherheitseinstellungen per QR-Code eine TOTP-Authenticator-App gekoppelt haben, verlangen die genannten Aktionen einen 6-stelligen Code. Nach erfolgreicher Prüfung muss das aktuelle Anmeldetoken 30 Minuten lang nicht erneut verifiziert werden; nach 5 aufeinanderfolgenden falschen Codes wird dieses Anmeldetoken für 1 Minute gesperrt;
- Verbindungspasswörter, private Schlüssel und Proxy-Passwörter werden in der API-Ausgabe maskiert.

::: warning
Aktivieren Sie vor dem Einschalten der lokalen Shell die Zwei-Faktor-Authentifizierung für die Verwaltungsoberfläche und kombinieren Sie sie mit „Zugriff nur aus dem LAN“ oder einem VPN.
:::

## API

Die vollständige API-Referenz finden Sie in der [Web-Terminal-API](/de/docs/reference/webterminal-api).

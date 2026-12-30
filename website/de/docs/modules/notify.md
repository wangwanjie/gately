# Benachrichtigungszentrale

Die Benachrichtigungszentrale abonniert den internen Ereignisbus von Gately und sendet nach Ihren Regeln Ereignisse wie DDNS-Änderungen, ablaufende Zertifikate, WAF-Blockierungen und Prozessausfälle an Webhook, Telegram, Bark, ntfy, Gotify, Pushover, Discord, Slack, ServerChan, PushPlus, WPush, WeCom, DingTalk, Feishu und E-Mail. Die Verwaltung finden Sie in der Seitenleiste unter der Gruppe „System“ → „Benachrichtigungen“.

## Funktionsweise

1. Jedes Modul veröffentlicht bei Statusänderungen Ereignisse auf dem prozessinternen Ereignisbus. Das Veröffentlichen blockiert nie die Geschäftslogik.
2. Erhält die Benachrichtigungszentrale ein Ereignis, prüft sie die Regeln nacheinander: Die Regel ist aktiviert, die Ereignisstufe ist nicht niedriger als die Mindeststufe der Regel, und der Ereignistyp passt zur Ereignisliste der Regel.
3. Nachdem eine passende Regel die Deduplizierung per Ruhezeit passiert hat, wird die Nachricht an die in der Regel gewählten, aktivierten Kanäle zugestellt. Passt ein Ereignis auf mehrere Regeln, wird an jeden Kanal nur einmal gesendet.
4. Das Ergebnis jeder Zustellung (Erfolg oder Fehlergrund) wird in „Letzte Zustellungen“ geschrieben, das die letzten 200 Einträge im Arbeitsspeicher hält. Fehler werden zusätzlich ins Modul-Log geschrieben.

Eine einzelne Zustellung läuft nach 45 Sekunden in ein Timeout.

## Wiederholungen und erneutes Senden {#retry}

Bei instabilem Netz kann ein Versand fehlschlagen. Die Benachrichtigungszentrale wiederholt automatisch und sendet erneut, sobald der Kanal wieder erreichbar ist; beides wird unter „Benachrichtigungseinstellungen“ in der Kopfzeile eingestellt:

- **Wiederholungen bei Fehler**: standardmäßig 3, jeweils 10, 30 und 60 Sekunden nach einem Fehler (ab der vierten alle 60 Sekunden), höchstens 10; 0 schaltet sie aus. Wer in „Letzte Zustellungen“ mit der Maus über das Ergebnis eines wiederholten Eintrags fährt, sieht die Zahl der Versuche.
- **Aufbewahrung für erneutes Senden**: standardmäßig 24 Stunden, höchstens 168; 0 schaltet es aus. Eine Benachrichtigung, die nach allen Wiederholungen weiter fehlschlägt, wird als „Ausstehend“ angezeigt und in `notify/pending.json` im Konfigurationsverzeichnis gespeichert, übersteht also einen Neustart. Danach sendet Gately pro Kanal erneut: zuerst die älteste Nachricht; bei einem Fehler wartet es 1 Minute und verdoppelt die Wartezeit nach jedem Fehler bis 15 Minuten; bei Erfolg folgen die übrigen ausstehenden Nachrichten dieses Kanals der Reihe nach. Geht auf dem Kanal eine neue Benachrichtigung durch, beginnt das erneute Senden sofort. Erneut gesendete Nachrichten enden mit „Erneut gesendet: Der erste Versand ist fehlgeschlagen, nach Wiederherstellung des Kanals erneut gesendet“, die Zeit im Text bleibt die des Ereignisses, erfolgreiche Wiederholungen erscheinen als „Erneut gesendet“. Hat ein Kanal bereits Benachrichtigungen, die auf erneutes Senden warten, wird eine neue nur einmal versucht und bei einem Fehler hinten angestellt, ohne eigene Wiederholungen abzuwarten.
- Pro Kanal werden bis zu 100 Nachrichten aufbewahrt, darüber hinaus wird die älteste verworfen. Nachrichten nach Ablauf der Dauer oder deren Kanal gelöscht oder deaktiviert wurde, werden verworfen und hinterlassen einen fehlgeschlagenen Eintrag in „Letzte Zustellungen“. Solange Nachrichten warten, stehen ihre Anzahl und Kanäle über „Letzte Zustellungen“, mit „Löschen“ werden alle verworfen.
- Testbenachrichtigungen werden einmal gesendet, ohne Wiederholung und ohne erneutes Senden.

API: `GET /api/notify/pending` listet ausstehende Benachrichtigungen, `DELETE /api/notify/pending` löscht sie; die Einstellungsfelder heißen `retries` und `backfillHours`, ohne Angabe gelten die Standardwerte.

## Sprache der Benachrichtigungen

Benachrichtigungen und Logs verwenden die Serversprache aus den „Systemeinstellungen“. Steht die Serversprache auf „Systemeinstellung folgen“, nimmt Gately die Sprache aus der Umgebungsvariable `GATELY_LANG`, danach aus `LANG`. Dienste unter Docker, fnOS und OpenWrt setzen meist keine der beiden Variablen; dann gilt die Oberflächensprache, die der Administrator bei der letzten Anmeldung oder beim letzten Umschalten in der oberen Leiste verwendet hat, und fehlt auch diese, Englisch. Anmeldungen mit Nur-Lese-Konten ändern diese Sprache nicht. Die „Quelle“ einer Benachrichtigung wird übersetzt, wenn es sich um einen vom Programm erzeugten Namen handelt (etwa „Verwaltungsoberfläche“); Aufgabennamen und andere vom Benutzer eingegebene Namen bleiben unverändert.

## Servername {#server-name}

Jede Benachrichtigung enthält den Namen des sendenden Servers: Der Titel lautet etwa `[Gately · fnOS-B760] Zertifikat läuft bald ab`, und der Text enthält die Zeile „Server: fnOS-B760“. So lassen sich Benachrichtigungen mehrerer Server im selben Postfach oder Chat leicht unterscheiden. Der Name ist der globale Servername von Gately: Er wird über die Stift-Schaltfläche neben dem Servernamen oben auf der Übersichtsseite geändert und von Benachrichtigungen, E-Mails und Sicherungen gemeinsam verwendet; bleibt er leer, wird der Hostname des Rechners verwendet (bei Docker mit Host-Netzwerk der Hostname des Hosts), und ohne Hostnamen bleibt der Titel `[Gately]`. Der Name darf höchstens 64 Zeichen lang sein und keine Steuerzeichen wie Zeilenumbrüche enthalten.

## Kanäle

Klicken Sie auf „Kanal hinzufügen“, wählen Sie einen Typ und füllen Sie die Felder aus. Jeder Kanal hat einen Namen (Pflicht), eine Bemerkung und einen Aktivierungsschalter. Geheime Felder werden nach dem Speichern nicht erneut angezeigt; lassen Sie sie beim Bearbeiten leer, bleibt der ursprüngliche Wert erhalten.

| Typ | Pflichtfelder | Optionale Felder |
| --- | --- | --- |
| Webhook | Anfrage-URL | Anfragemethode (beim Anlegen in der Oberfläche standardmäßig POST; GET, POST, PUT oder PATCH; über die API ohne Angabe GET), Header (je Zeile ein `Key: Value`), Body (bei GET weder angezeigt noch gesendet). Erfolgs-Abgleichstext, Timeout (Sekunden, Standard 20) und Zertifikatsprüfung überspringen lassen sich nur über die API setzen (`webhook.successContent`, `webhook.timeout`, `webhook.insecureSkipVerify`) und erscheinen nicht in der Oberfläche |
| Telegram | Bot-Token, Chat-ID | API-URL (leer lassen für `https://api.telegram.org`) |
| Bark | Device Key | Server-URL (leer lassen für `https://api.day.app`), Push-Verschlüsselung (GCM, CBC oder ECB mit einem Verschlüsselungsschlüssel, siehe unten) |
| WeCom | Bot-URL | Keine |
| DingTalk | Bot-URL | Signatur-Secret (eintragen, wenn beim Bot „Signatur“ aktiviert ist) |
| Feishu | Bot-URL | Signatur-Secret (eintragen, wenn beim Bot „Signaturprüfung“ aktiviert ist) |
| Feishu-App (Eigenentwicklung) | App ID, App Secret, Empfänger | API-URL (leer: `https://open.feishu.cn`; für Lark `https://open.larksuite.com` eintragen) |
| E-Mail | Server, Empfänger sowie mindestens eines von Absender oder Benutzername | Verschlüsselung, Port, Benutzername, Passwort |
| ntfy | Topic | Server-URL (leer lassen für `https://ntfy.sh`), Zugriffstoken |
| Gotify | Server-URL, App-Token | Keine |
| Pushover | App-Token, User Key | Keine |
| Discord | Webhook-URL | Keine |
| Slack | Webhook-URL | Keine |
| ServerChan | SendKey | Keine |
| PushPlus | Token | Keine |
| WPush | API Key | Empfangskanäle (leer = wechat; mehrere wie app, dingtalk, feishu möglich) |

URL-Felder brauchen eine vollständige Adresse, die mit `http://` oder `https://` beginnt.

### Template-Variablen für Webhooks

In Anfrage-URL und Body lassen sich die folgenden Variablen verwenden, geschrieben als Variablenname in geschweiften Klammern (die Form mit dem Präfix `#` wird ebenfalls akzeptiert):

| Variable | Inhalt |
| --- | --- |
| `title` | Titel in der Form `[Gately · Servername] Ereignistitel` |
| `server` | Servername, siehe [Servername](#server-name) |
| `message` | Ausführliche Beschreibung des Ereignisses |
| `text` | Vollständiger Text einschließlich Beschreibung, Quelle, Stufe und Zeit |
| `type` | Ereignistyp, etwa `ddns.changed` |
| `source` | Ereignisquelle |
| `level` | Stufe: `info`, `warn` oder `error` |
| `time` | Zeit im Format RFC 3339 |

Zusätzliche Felder, die ein Ereignis mitführt (etwa `ip` und `container`), lassen sich ebenfalls als Variablen nutzen. Kollidiert ein Name mit der Tabelle oben, hat die Tabelle Vorrang. Variablenwerte in der URL werden URL-escaped. Ist der Body ein JSON-Objekt oder -Array (kein Content-Type oder ein JSON-Typ), werden Variablenwerte innerhalb von JSON-Strings JSON-maskiert (Anführungszeichen, Backslashes, Zeilenumbrüche usw.); Variablen außerhalb von Strings und Bodies in anderen Formaten werden unverändert eingesetzt. In Request-Headern werden Zeilenumbrüche aus den Werten entfernt.

### E-Mail

| Verschlüsselung | Wert | Standardport |
| --- | --- | --- |
| STARTTLS | `starttls` | 587 |
| SSL/TLS | `tls` | 465 |
| Keine | `none` | 25 |

Bei Port 0 wird der Standardport der gewählten Verschlüsselung verwendet. Mehrere Empfänger können Sie kommagetrennt eingeben. E-Mails werden als UTF-8-Klartext gesendet. PLAIN-Authentifizierung wird verwendet, wenn der Server AUTH unterstützt und ein Benutzername gesetzt ist; ist der Absender leer, wird der Benutzername verwendet. Zusätzlich lässt sich ein Absendername eintragen (z. B. Gately); im Posteingang erscheint dann „`Gately <Absenderadresse>`“, sodass sich Benachrichtigungen leicht erkennen lassen.

Bei STARTTLS oder SSL/TLS wird das Serverzertifikat standardmäßig geprüft. Verwendet ein selbst betriebener Mailserver ein selbstsigniertes Zertifikat oder passt der Zertifikatsname nicht zur eingetragenen Serveradresse (etwa ein nur für `localhost` gültiges Zertifikat), aktivieren Sie „Zertifikatsprüfung überspringen“ (`insecureSkipVerify`). Die Verbindung kann dann von einem Man-in-the-Middle abgefangen werden; korrigieren Sie nach Möglichkeit das Zertifikat.

### Signaturen und Antwortcodes

- DingTalk: Ist ein Signatur-Secret gesetzt, tragen Anfragen automatisch `timestamp` und `sign`.
- Feishu: Ist ein Signatur-Secret gesetzt, trägt der Anfragekörper automatisch `timestamp` und `sign`.
- WeCom, DingTalk, Feishu und Bark prüfen den fachlichen Rückgabecode in der Antwort. Auch ein HTTP 200 mit fachlichem Fehler wird als fehlgeschlagene Zustellung erfasst.

### Bot einer eigenen Feishu-App {#feishu-app}

Der Kanal „Feishu“ ist für benutzerdefinierte Bots in einer Gruppe gedacht. Um Benachrichtigungen über den Bot einer eigenen Unternehmens-App zu senden, wähle den Typ „Feishu-App (Eigenentwicklung)“:

1. Erstelle auf der [Feishu Open Platform](https://open.feishu.cn/app) eine eigene App und kopiere App ID und App Secret.
2. Füge der App die Bot-Funktion hinzu, erteile die Berechtigung `im:message:send_as_bot` und veröffentliche anschließend eine Version.
3. Für eine Gruppe: Füge den Bot zur Gruppe hinzu und trage die chat_id der Gruppe als Empfänger ein. Für eine Person: Der Benutzer muss im Verfügbarkeitsbereich der App liegen; trage seine ID oder E-Mail-Adresse ein.

Bis zu 20 Empfänger sind möglich, durch Kommas getrennt. Der ID-Typ wird am Format erkannt: `oc_` ist die chat_id einer Gruppe, `ou_` eine open_id, `on_` eine union_id, Einträge mit `@` sind E-Mail-Adressen, alles andere ist eine user_id.

Schlägt ein Empfänger fehl, erhalten die übrigen die Nachricht trotzdem. Die Zustellung wird als fehlgeschlagen erfasst, mit Empfänger und Fehlermeldung von Feishu. Bei einer Wiederholung erhalten Empfänger, die die Nachricht in der letzten Stunde bekommen haben, sie nicht erneut.

### Bark-Push-Verschlüsselung {#bark-encryption}

Wenn Sie bei einem Kanal „Push-Verschlüsselung“ auf GCM, CBC oder ECB stellen und einen Verschlüsselungsschlüssel eintragen, verschlüsselt Gately die gesamte Nachricht (Titel, Text und Gruppe) und sendet nur `ciphertext` und `iv`. Titel und Text laufen so nie im Klartext über den Bark-Server oder einen vorgeschalteten Reverse-Proxy.

- Modus und Schlüssel unter „Push-Verschlüsselung“ in der Bark-App müssen exakt übereinstimmen, sonst kann das Telefon die Nachricht nicht entschlüsseln.
- Der Schlüssel wird in Byte gezählt, seine Länge bestimmt den Algorithmus: 16 Byte AES-128, 24 Byte AES-192, 32 Byte AES-256. Unter dem Eingabefeld wird der aktuelle Algorithmus angezeigt.
- Jede Nachricht verwendet einen zufälligen IV (GCM 12 Zeichen, CBC 16 Zeichen, ECB keinen); das Padding ist PKCS7 (bei GCM entfällt es). GCM wird empfohlen, da ECB bei gleichem Inhalt denselben Geheimtext erzeugt.
- Der Verschlüsselungsschlüssel wird wie der Device Key maskiert; über das Augensymbol lässt er sich anzeigen. Speichern ohne Änderung behält den gespeicherten Wert, und das Zurückstellen auf „Aus“ löscht auch den gespeicherten Schlüssel.
- Die API-Felder lauten `cipherMode` (`GCM`, `CBC`, `ECB`; leer bedeutet keine Verschlüsselung) und `cipherKey`.

### Proxy {#proxy}

Ist ein Benachrichtigungsdienst direkt nicht erreichbar und nur über einen Proxy zugänglich (etwa Telegram, Discord, Slack), können Benachrichtigungen über einen Proxy laufen:

- **Globaler Proxy**: Unter „Benachrichtigungseinstellungen“ im Seitenkopf legen Sie den Standard-Proxy aller Kanäle fest. Zur Wahl stehen „Kein Proxy“, „Globalen Update-Proxy verwenden“ (der [Update-Proxy](/de/docs/guide/install#online-upgrade) für die Update-Prüfung auf der Seite „Über“; Änderungen gelten sofort, ist er leer, entspricht das „Kein Proxy“) und „Eigener Proxy“.
- **Kanal-Proxy**: Im Bearbeitungsfenster jedes Kanals steht „Proxy“ standardmäßig auf „Benachrichtigungseinstellungen folgen“. Sie können dort einzeln „Direkt (ohne Proxy)“, „Globalen Update-Proxy verwenden“ oder einen eigenen Proxy wählen, was die globale Einstellung überschreibt. Selbst gehostete Dienste im LAN wie ntfy oder Gotify lassen sich auf direkt stellen.
- Proxy-Adressen unterstützen `http://`, `https://`, `socks5://` und `socks5h://`, optional mit Benutzername und Passwort, etwa `http://user:pass@127.0.0.1:7890`; auf der Kanalkarte wird das Passwort ausgeblendet.
- Bei „Kein Proxy“ befolgen HTTP-Kanäle Umgebungsvariablen wie `HTTPS_PROXY` und `NO_PROXY`, E-Mail verbindet direkt, wie bisher; „Direkt“ liest auch die Umgebungsvariablen nicht.
- E-Mail unterstützt ebenfalls Proxys: Über einen `http(s)://`-Proxy wird per CONNECT ein Tunnel zum Port des Mailservers aufgebaut (der Proxy muss diesen Port erlauben, gängige Proxys wie Clash tun das standardmäßig), über einen `socks5://`-Proxy löst der Proxy den Servernamen auf. STARTTLS / SSL und Authentifizierung laufen anschließend im Tunnel ab, der Proxy sieht den Inhalt der E-Mail nicht.
- Schlägt die Proxy-Verbindung fehl, zeigen Zustellprotokoll und Testmeldung „Verbindung über Proxy … fehlgeschlagen“, das Proxy-Passwort wird durch `xxxxx` ersetzt.

## ntfy-Push-Server {#ntfy}

Die Einstellungen finden Sie unter **ntfy-Push-Server** in der Gruppe Automatisierung. Gately betreibt [ntfy](https://ntfy.sh), einen selbst gehosteten Push-Dienst: Installieren Sie die ntfy-App auf dem Handy, abonnieren Sie ein Thema und empfangen Sie die Meldungen des Benachrichtigungszentrums, ganz ohne Drittserver.

Das Programm ist nicht in Gately eingebaut. Die Karte **Online-Installation** am Seitenende lädt ntfy von GitHub nach `bin/ntfy` im Konfigurationsverzeichnis herunter und unterstützt Updates, bestimmte Versionen, einen eigenen Download-Proxy, Rollback und Deinstallation; nach Update oder Rollback startet der Server neu. Siehe [Online-Installation, Update und Rollback](/de/docs/modules/tunnels#install). Sie können das Programm auch selbst ablegen und den Pfad eintragen. Das macOS-Paket von ntfy enthält nur den Client und keinen Server, daher ist der Betrieb unter macOS nicht möglich.

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `enable` | aus | Wenn aktiv, startet und überwacht Gately den ntfy-Prozess |
| `listenIp` / `port` | leer / 2586 | Lauschadresse und Port; bei Zugriff nur über den Reverse-Proxy des Web-Dienstes kann `listenIp` auf `127.0.0.1` stehen |
| `baseUrl` | leer | Externe URL, unter der Clients ntfy erreichen, z. B. `https://ntfy.example.com`. Erforderlich für Anhänge sowie iOS- und Browser-Push |
| `behindProxy` | aus | Vertraut `X-Forwarded-For`; hinter einem Reverse-Proxy aktivieren |
| `adminUser` / `adminPassword` | `admin` / erzeugt | Admin-Konto. Das Passwort hat mindestens 8 Zeichen, wird beim Speichern erzeugt, wenn es leer ist, und bei jedem Start mit ntfy abgeglichen |

- ntfy verweigert standardmäßig anonymen Zugriff (`auth-default-access: deny-all`); Veröffentlichen und Abonnieren erfordern ein Konto oder ein Zugriffstoken. Gately erzeugt ein Zugriffstoken für den Admin; der Klartext lässt sich unter **Zugriffstoken** anzeigen.
- In der Karte **Kanal im Benachrichtigungszentrum** ein Thema eingeben und **Als Benachrichtigungskanal hinzufügen** klicken: Im Benachrichtigungszentrum entsteht ein ntfy-Kanal, der auf das lokale ntfy zeigt und das obige Zugriffstoken verwendet. In der ntfy-App auf dem Handy den eigenen Server (externe URL und Admin-Konto) hinzufügen und dasselbe Thema abonnieren, um Meldungen zu erhalten.
- Konfigurationsdatei, Benutzerdatenbank und Nachrichten-Cache liegen unter `ntfy/` im Konfigurationsverzeichnis, die Konfigurationsdatei hat Modus 0600; das Admin-Passwort wird als bcrypt-Hash geschrieben, nie im Klartext. **Auf Standard zurücksetzen** in der Kopfzeile löscht dieses Verzeichnis; siehe [Auf Standard zurücksetzen](/de/docs/modules/tunnels#reset).
- Für den Zugriff von außen im [Web-Dienst](/de/docs/modules/web) eine Reverse-Proxy-Site auf `http://127.0.0.1:2586` anlegen, mit HTTPS schützen und **Hinter einem Reverse-Proxy** aktivieren. WebSocket und lange Abonnements von ntfy brauchen ausreichend lange Lese- und Schreib-Timeouts der Site.
- **Zusätzliche Konfiguration**: Unter **Zusätzliche Konfiguration** lassen sich Parameter ergänzen, die das Formular nicht hat, im YAML-Format der ntfy-`server.yml`. Beim Speichern wird sie in die erzeugte Konfiguration eingemischt, bei gleichnamigen Parametern gilt der Wert der zusätzlichen Konfiguration, zum Beispiel für Besucher-Ratenbegrenzung und E-Mail-Benachrichtigungen:

  ```yaml
  visitor-request-limit-burst: 120
  smtp-sender-addr: smtp.example.com:587
  smtp-sender-from: ntfy@example.com
  ```

  Lauschadresse, externe Adresse, Reverse-Proxy-Einstellungen, Datenpfade, Admin-Konto (`auth-users`) und Zugriffstokens (`auth-tokens`) verwalten das Formular oder Gately, sie lassen sich hier nicht schreiben. Die verfügbaren Parameter stehen in der [ntfy-Konfigurationsdokumentation](https://docs.ntfy.sh/config/). Die zusätzliche Konfiguration kann Geheimnisse enthalten (etwa `smtp-sender-pass`); schreibgeschützte Konten und schreibgeschützte Tokens sehen ihren Inhalt nicht.

## Regeln

Klicken Sie auf „Regel hinzufügen“:

| Feld | Beschreibung |
| --- | --- |
| Name | Pflicht |
| Ereignisse | Mindestens eines. Wählen Sie bestimmte Ereignistypen, `*` für alle Ereignisse oder geben Sie einen Platzhalter wie `ddns.*` ein. Platzhalter verwenden die Syntax von Go `path.Match` |
| Mindeststufe | `info`, `warn` oder `error`; leer bedeutet info. Ereignisse unterhalb dieser Stufe werden nicht gesendet |
| Kanäle | Mindestens einer |
| Ruhezeit (Sekunden) | Innerhalb einer Regel werden Ereignisse desselben Typs aus derselben Quelle in diesem Zeitraum nur einmal gesendet, Wiederholungen werden verworfen. 0 schaltet die Deduplizierung ab |
| Aktiviert | Schalter |

::: tip
WAF-Blockierungen und Statusänderungen von Upstreams können häufig auftreten. Setzen Sie bei Regeln, die sie abdecken, eine Ruhezeit von 300 Sekunden oder mehr.
:::

### Referenzen vor dem Löschen oder Deaktivieren eines Kanals

Vor dem Löschen oder Deaktivieren eines Kanals listet der Bestätigungsdialog die Regeln auf, die ihn verwenden. Hat die Regel noch andere aktivierte Kanäle, verliert sie lediglich diesen; ist er der einzige aktivierte Kanal der Regel, senden Ereignisse, die zu dieser Regel passen, keine Benachrichtigung mehr. Beim Deaktivieren erscheint der Dialog nur, wenn Referenzen existieren. Die Referenzen werden bei der Bestätigung noch einmal geprüft; hat sich die Konfiguration in der Zwischenzeit geändert, wird die Liste aktualisiert und eine erneute Bestätigung verlangt. Der Endpunkt ist `GET /api/system/refs/channel/<Kanal-Key>`.

### Auswirkungen vor dem Löschen oder Deaktivieren einer Regel

Vor dem Löschen oder Deaktivieren einer Regel listet der Bestätigungsdialog die Ereignisse auf, die keine Regel mehr sendet: Anhand der typischen Stufe jedes Ereignisses sind das die Ereignisse, die diese Regel sendet und keine der übrigen aktivierten Regeln mit aktiviertem Kanal senden würde. Beim Deaktivieren erscheint der Dialog nur, wenn es solche Ereignisse gibt; ist die Regel bereits deaktiviert oder hat sie keinen aktivierten Kanal, sendet sie schon jetzt nichts und es werden keine Ereignisse aufgeführt. Der Endpunkt ist `GET /api/system/refs/notifyRule/<Regel-key>`.

## Regelvorlagen

Beim Anlegen einer Regel können Sie eine Vorlage anklicken, die Ereignisse, Stufe und Ruhezeit vorbelegt; danach wählen Sie die Kanäle und speichern:

| Vorlage | Ereignisse |
| --- | --- |
| Kritische Ausfälle | DDNS-Aktualisierung fehlgeschlagen, Zertifikatserneuerung fehlgeschlagen, Upstream ausgefallen, Kindprozess abnormal beendet, Sicherung fehlgeschlagen, Container beendet |
| Zertifikatsablauf | Zertifikat läuft bald ab, Erneuerung fehlgeschlagen (Ruhezeit 24 Stunden) |
| Adressänderungen | DDNS-Eintrag aktualisiert, STUN-Adresse geändert |
| Dienstzustand | Upstream ausgefallen und wiederhergestellt, Container beendet, Kindprozess beendet |
| Sicherheit & Anmeldungen | Anmeldung fehlgeschlagen, IP gesperrt, Anmeldung erfolgreich, Anmeldung von neuer Adresse, Zugriff auf sensible Inhalte |
| Leistungswarnungen | Auslösen und Aufheben von Leistungswarnungen (ohne Stummschaltung) |
| Konfigurationsänderungen | Jede Konfigurationsänderung in der Verwaltungsoberfläche |
| Updates | Sicherheitsupdates und neue Versionen von Gately, neue Versionen verwalteter Programme und Container-Images (keine Stummschaltung) |

## Ereignistypen

| Ereignistyp | Name | Stufe | Auslöser |
| --- | --- | --- | --- |
| `ddns.changed` | Dynamisches DNS: Eintrag aktualisiert | Info | Eine DDNS-Aufgabe hat ihren Eintrag erfolgreich aktualisiert |
| `ddns.failed` | Dynamisches DNS: Aktualisierung fehlgeschlagen | Fehler | Eine DDNS-Aufgabe scheiterte über mehrere Durchläufe in Folge (3 hintereinander oder 2 über mehr als 5 Minuten); einmal pro Fehlerserie |
| `stun.changed` | STUN: Traversal-Adresse geändert | Info | Die Traversal-Adresse einer STUN-Regel hat sich geändert |
| `ssl.expiring` | Zertifikat: läuft bald ab | Warnung | Weniger als 7 Tage Gültigkeit übrig; pro Zertifikat wird höchstens alle 24 Stunden erinnert |
| `ssl.renew_failed` | Zertifikat: Erneuerung fehlgeschlagen | Fehler | Ausstellung oder Erneuerung des Zertifikats ist fehlgeschlagen |
| `ssl.deploy_failed` | Zertifikat: Bereitstellung fehlgeschlagen | Fehler | Die Bereitstellung eines Zertifikats an eines seiner Ziele (Verzeichnis, SSH oder lokaler Befehl) ist fehlgeschlagen; Gately versucht es später erneut |
| `waf.blocked` | WAF: Anfrage blockiert | Warnung | Die WAF hat eine Anfrage blockiert, mit den Feldern `ip`, `host` und `path`; wird auch gesendet, wenn der Anfrage-Vorfilter einer Website eine Probe erkennt, zusätzlich mit `reason` |
| `upstream.down` | Reverse Proxy: Upstream ausgefallen | Fehler | Ein Backend eines Web-Dienstes wurde als nicht verfügbar eingestuft |
| `upstream.up` | Reverse Proxy: Upstream wiederhergestellt | Info | Ein nicht verfügbares Backend ist wieder erreichbar |
| `docker.exited` | Docker: Container beendet | Warnung oder Fehler | Ein Container wurde mit einem Exit-Code ungleich 0 beendet (Warnung) oder wegen Speichermangels beendet (Fehler) |
| `process.exited` | Kindprozess abnormal beendet | Fehler | Ein von Gately verwalteter Kindprozess wurde abnormal beendet und wird automatisch neu gestartet; die Quelle ist der Log-Name dieses Prozesses |
| `backup.done` | Sicherung: abgeschlossen | Info | Eine geplante oder manuelle Sicherung war für alle Ziele erfolgreich; siehe [Konfigurationssicherung](/de/docs/modules/backup) |
| `backup.failed` | Sicherung: fehlgeschlagen | Fehler | Das Packen der Sicherung oder das Schreiben auf irgendein Ziel ist fehlgeschlagen |
| `cron.failed` | Geplante Aufgabe: Ausführung fehlgeschlagen | Fehler | Ein geplanter Lauf einer Aufgabe ist nach allen Wiederholungen weiter fehlgeschlagen. Quelle ist der Aufgabenname, mit den Feldern `task`, `attempts` und `error`; manuelle Läufe veröffentlichen es nicht. Siehe [Werkzeuge](/docs/modules/tools) |
| `auth.failed` | Authentifizierung: wiederholte Fehlschläge | Warnung | Jeder fehlgeschlagene Anmeldeversuch an der Verwaltungsoberfläche (Passwort, Zwei-Faktor-Code oder Passkey nicht bestanden) löst das Ereignis aus, mit dem Feld `ip`; wenn Sie nicht jedes Mal benachrichtigt werden möchten, setzen Sie in der Regel „Ruhezeit (s)“ oder lassen Sie die Intrusionsprävention nach Anzahl sperren |
| `fileauth.failed` | Dateidienste: Anmeldung fehlgeschlagen | Warnung | Eine Anmeldung bei WebDAV, FTP oder SMB ist fehlgeschlagen oder wurde nach zu vielen Fehlversuchen abgelehnt. Die Quelle ist der Dienstname; das Ereignis enthält die Felder `ip` und `service` (`WebDAV`, `FTP` oder `SMB`) sowie `user`, wenn ein Benutzername übermittelt wurde. Höchstens ein Ereignis pro Quelle alle 5 Sekunden; der Einbruchschutz kann es zählen und die Quelle sperren, siehe [Einbruchschutz](/de/docs/modules/guard) |
| `auth.banned` | Authentifizierung: IP gesperrt | Warnung | Wiederholte Authentifizierungsfehler bei Web-Diensten haben eine automatische Sperre ausgelöst |
| `auth.flood` | Authentifizierung: vermutlich verteilter Brute-Force-Angriff | Warnung | Erreichen die Anmeldefehler an der Verwaltungsoberfläche von unbekannten Adressen (Adressen, die sich noch nie erfolgreich angemeldet haben) innerhalb von 10 Minuten das „Fehlerbudget für unbekannte Adressen“ (Standard 20), wird die Passwort-Anmeldung von unbekannten Adressen vorübergehend eingeschränkt; Adressen mit früherer erfolgreicher Anmeldung bleiben unberührt. Pro Zeitfenster wird das Ereignis nur einmal ausgelöst, siehe [Sicherheitsmodell](/de/docs/guide/security) |
| `guard.banned` | Einbruchschutz: IP gesperrt | Warnung | Eine Protokollregel, ein Köderport oder die Portscan-Erkennung hat eine IP-Adresse oder ein Netz gesperrt, mit den Feldern `ip` und `reason` (und `count`, wenn mehrere Adressen zusammen gesperrt wurden) |
| `knock.opened` | Port-Knocking: Knock erfolgreich | Info | Ein Knock wurde authentifiziert und die Quelladresse freigegeben, mit den Feldern `ip`, `rule` und `ports`; siehe [Port-Knocking](/de/docs/modules/knock) |
| `knock.failed` | Port-Knocking: Knock abgelehnt | Warnung | Ein über eine TCP-Verbindung des Protokoll-Routings eingereichtes Klopfpaket hat die Authentifizierung nicht bestanden oder wurde von der Regel abgelehnt (Wiederholung, abgelaufener Zeitstempel, nicht erlaubter Port, falscher Benutzer usw.). Mit den Feldern `ip`, `reason` und `via` (`tcp`); je Quelle höchstens alle 5 Sekunden erfasst, der Einbruchschutz kann es für Sperren zählen. UDP-Absenderadressen lassen sich fälschen (auch durch Wiederholen gültiger Pakete), über UDP abgelehnte Knocks werden daher nur gezählt und protokolliert, ohne dieses Ereignis |
| `login.success` | Verwaltungsoberfläche: Anmeldung erfolgreich | Info | Eine Anmeldung an der Verwaltungsoberfläche war erfolgreich, mit den Feldern `ip` und `user` |
| `login.newip` | Verwaltungsoberfläche: Anmeldung von neuer Adresse | Warnung | Eine Anmeldung an der Verwaltungsoberfläche war erfolgreich, und die Quelladresse hatte sich zuvor noch nie erfolgreich angemeldet, mit den Feldern `ip` und `user`. Anmeldungen per Passwort, Passkey, Drittanbieter und fnOS-Gateway werden alle geprüft; die erste Anmeldung legt nur die Basis an und löst keine Benachrichtigung aus; IPv6 wird je /64 zusammengefasst; höchstens 200 Quellen werden gespeichert, beim Überschreiten fällt die am längsten nicht gesehene heraus |
| `audit.change` | Verwaltungsoberfläche: Konfiguration geändert | Info | Jede ändernde Aktion in der Verwaltungsoberfläche, mit den Feldern `actor`, `ip`, `method` und `path`; siehe [Audit und Konfigurationsverlauf](/de/docs/guide/audit) |
| `audit.access` | Verwaltungsoberfläche: Zugriff auf sensible Inhalte | Warnung | Herunterladen von Sicherungen, Diagnosepaketen oder privaten Zertifikatsschlüsseln, Öffnen eines Terminals und Ähnliches; Felder wie oben |
| `config.rolledback` | Verwaltungsoberfläche: Konfiguration automatisch zurückgesetzt | Warnung | Nach dem Speichern von Portweiterleitung, Protokoll-Routing, Webdienst oder globalen Einstellungen wurde der Zugriff nicht rechtzeitig bestätigt (oder manuell zurückgesetzt, oder Gately startete mehrmals hintereinander); Gately hat mit der vorherigen Konfiguration neu gestartet. Siehe [Bestätigung nach dem Speichern und automatische Rücksetzung](/de/docs/guide/configuration#confirm) |
| `perf.alert` | Leistung: Warnung ausgelöst | Warnung oder Fehler | Die Bedingung einer Leistungs-Warnregel hat für die eingestellte Dauer angehalten; die Stufe kommt aus der Regel, mit den Feldern `rule`, `metric`, `target`, `value` und `condition`; siehe [Leistung](/de/docs/modules/perf) |
| `perf.recovered` | Leistung: Warnung aufgehoben | Info | Die Bedingung einer ausgelösten Leistungswarnung besteht nicht mehr; Felder wie oben |
| `system.update` | Gately: neue Version verfügbar | Info | Eine automatische oder manuelle Update-Prüfung hat eine neue Version gefunden; Felder `current`, `latest`, `url`; jede Version wird einmal gemeldet, siehe [Automatische Update-Prüfung](/de/docs/guide/install#update-check) |
| `system.security` | Gately: Sicherheitsupdate | Fehler | Die aktuelle Version ist von einem veröffentlichten Sicherheitshinweis betroffen oder eine neuere Version enthält Sicherheitskorrekturen; Felder `current`, `latest`, `url`, `advisories`, `securityReleases`; erneute Meldung bei einem neuen Sicherheitsproblem |
| `program.update` | Verwaltete Programme: neue Version verfügbar | Info | Die automatische Prüfung hat eine neue Version des installierten frp, cloudflared, Tailscale, NetBird oder File Browser gefunden; Quelle ist der Programmname; Felder `program`, `current`, `latest` |
| `docker.update` | Docker: neueres Image verfügbar | Info | Die geplante Docker-Prüfung hat neuere Container-Images gefunden; eine Meldung pro Prüfung, jedes neue Image nur einmal; Feld `count` |
| `notify.test` | Testbenachrichtigung | Info | Wird von der Schaltfläche „Testen“ des Kanals erzeugt und nimmt nicht am Regelabgleich teil |

## Test senden

Die Schaltfläche „Testen“ auf der Kanalkarte sendet eine Nachricht mit dem Titel „Testbenachrichtigung“ direkt an diesen Kanal. Sie umgeht die Regeln und funktioniert auch bei einem nicht aktivierten Kanal. Bei Erfolg erscheint „Testbenachrichtigung gesendet“, bei einem Fehler der konkrete Fehler. Testergebnisse erscheinen ebenfalls in „Letzte Zustellungen“, mit „Test“ in der Regelspalte.

Die zugehörige API ist `POST /api/notify/channels/{key}/test`. Sie erfordert eine angemeldete Sitzung: Sie ruft die im Kanal eingetragene beliebige Adresse auf und ist deshalb mit API-Tokens nicht nutzbar.

Der Bearbeitungsdialog des Webhook-Kanals hat zusätzlich **Test senden**: Er sendet mit den aktuellen Eingaben (ohne vorher zu speichern) eine Testbenachrichtigung; das Ergebnisfenster zeigt die Werte von `{title}` und den übrigen Variablen, die tatsächlich gesendete Anfrage und die Antwort und weist auf nicht vorhandene Variablennamen in der Vorlage hin. Dieser Test erscheint nicht unter den letzten Zustellungen. Der Endpunkt ist `POST /api/notify/channels/test-webhook` (nur mit Anmeldesitzung; API-Tokens erhalten 403).

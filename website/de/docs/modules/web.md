# Web-Dienste

Stellen Sie Reverse Proxy, Weiterleitungen, statische Dateien und festen Text pro Domain bereit. Das ist der einheitliche Web-Einstiegspunkt von Gately. Menüpunkt: Seitenleiste „Web → Web-Dienste“.

## Schnell-Website {#quick-site}

„Schnell-Website“ in der Seitenkopfzeile (auch auf der leeren Seite, wenn es keine Listener gibt) richtet in drei Schritten eine Reverse-Proxy-Website ein, ohne dass Sie zuvor den Zusammenhang von Listenern und Websites kennen müssen:

1. Domain: die Domain, die Sie im Browser eingeben; `*.example.com` wird unterstützt.
2. Backend-Adresse: Ohne Schema wird `http://` verwendet, bei Port 443 `https://`. „Testen“ baut eine einzelne TCP-Verbindung auf oder sendet eine einzelne HEAD-Anfrage, die Weiterleitungen nicht folgt, und zeigt, ob das Backend erreichbar ist, samt Statuscode; bei einem selbstsignierten Backend-Zertifikat wird „Zertifikatsprüfung des Backends überspringen“ automatisch angehakt. Vorlagen für gängige Anwendungen (Home Assistant, Jellyfin, Emby, Vaultwarden, Nextcloud, Immich, Proxmox VE, Synology DSM, fnOS) füllen Port und empfohlene Optionen vor, etwa längere Leerlauf-Timeouts für Besucher bei Medien- und Foto-Anwendungen und übersprungene Zertifikatsprüfung des Backends bei Proxmox und DSM, und erklären, was in der Anwendung selbst noch eingestellt werden muss. WebSocket wird automatisch weitergeleitet.
3. HTTP oder HTTPS: Standardmäßig wird ein vorhandener Listener mit demselben Protokoll auf Port 443 oder 80 wiederverwendet; Sie können auch einen anderen Listener wählen oder einen neuen anlegen (mit eigenem Port). Ein neuer HTTPS-Listener erhält zusätzlich den HTTP-Port 80, der auf HTTPS umleitet, sofern Port 80 frei ist. Bei HTTPS wird ein vorhandenes Zertifikat verwendet, das die Domain abdeckt; andernfalls wählen Sie die DNS-Validierung (Anbieter und Zugangsdaten, mit dem Link „Zugangsdaten abrufen“) oder die HTTP-Validierung und geben die E-Mail-Adresse des ACME-Kontos ein (vorausgefüllt mit der Standard-E-Mail aus den Verlängerungseinstellungen des Zertifikatsmoduls). Nach dem Veröffentlichen wird das Zertifikat im Hintergrund angefordert, und der letzte Schritt verlinkt auf die Zertifikatsseite, um den Fortschritt zu verfolgen.

Der letzte Schritt zeigt die anklickbare Adresse und was zu tun ist, wenn die Domain noch nicht auf dieses Gerät zeigt (DNS-Eintrag, dynamisches DNS, lokale hosts-Datei). Danach lassen sich alle Optionen der Website wie gewohnt in der Liste bearbeiten.

## Aufbau: Listener, Sites und Standard-Site

Die Konfiguration hat drei Ebenen:

1. Listener: ein Listen-Port. Zu den Feldern gehören Netzwerk (`tcp` Dual-Stack, `tcp4`, `tcp6`), Listen-Adresse (leer für alle Adressen), Port, HTTPS-Schalter, minimale TLS-Version (1.0 / 1.1 / 1.2 / 1.3) und ob das PROXY-Protokoll akzeptiert wird.
2. Site: eine Site unter einem Listener, die über die Domain zugeordnet wird. Domains können eine exakte Domain, `*.example.com` (trifft Subdomains beliebiger Tiefe), `api-*.example.com` (ein `*` im ersten Label trifft null oder mehr Zeichen innerhalb dieses Labels und bleibt darin; es darf auch in einem späteren Label stehen, etwa `a.api-*.example.com`), `audiobook.*.example.com` (ein ganzes Label `*` in der Mitte trifft genau ein Label), `audiobook.*` (ein ganzes Label `*` am Ende trifft ein oder mehrere folgende Labels, etwa `audiobook.example.com` oder `audiobook.home.lan`) oder `*` (trifft alles) sein; jede Domain darf nur ein `*` enthalten. Die Zuordnungspriorität lautet: exakte Domain, Wildcard, dann `*`. Treffen mehrere Wildcards zu, gewinnt die längere Regel; bei gleicher Länge gewinnt die Site, die in der Liste zuerst steht. Diese Wildcard-Formen funktionieren auch beim Import, bei der Stapelbearbeitung und mit der Weiterleitungsvariable `{1}`. HTTPS-Sites brauchen ein Zertifikat, das die tatsächlich aufgerufenen Namen abdeckt, etwa `*.example.com` (bei `audiobook.*` ist das Suffix variabel, Zertifikate werden je aufgerufenem Namen zugeordnet); Zertifizierungsstellen stellen Wildcard-Zertifikate nur in der Form `*.example.com` aus. Da `audiobook.*` auch Namen trifft, die jeder registrieren kann (etwa `audiobook.attacker.com`), gelten solche Namen bei Rücksprungadressen der Drittanbieter-Anmeldung, CORS-Ursprüngen mit Anmeldedaten und Knock-Freigabe-Proben nicht als eigene Domain der Site; verwenden Sie für diese Funktionen eine Domain mit festem Suffix.
3. Standard-Site: wird verwendet, wenn keine Site passt. Ist sie nicht aktiviert, wird 404 zurückgegeben. Die Standard-Site kann auch den Typ „Verbindung schließen“ haben, damit Anfragen an unbekannte Domains gar keine Antwort erhalten. Eine konfigurierte Standard-Site steht am Ende der Site-Liste; ist noch keine konfiguriert, klicken Sie auf der Listener-Karte auf „Standard-Website festlegen“.

Das Deaktivieren eines Listeners macht alle Sites darunter unerreichbar: Hat der Listener aktivierte Sites, zeigt das Ausschalten des Schalters zuerst die Anzahl der Sites an und verlangt eine Bestätigung; auch die Bestätigung beim Löschen eines Listeners nennt Listener-Namen und Anzahl der Sites.

Wird eine Site oder die Standard-Site gespeichert, wird die Site-Liste an Ort und Stelle ausgetauscht: Der Listener läuft weiter, offene Verbindungen (auch WebSocket) bleiben bestehen, und jede Site behält ihre Statistik. Ist die neue Konfiguration ungültig, bedienen weiterhin die bisherigen Sites. Eine Änderung der Einstellungen des Listeners selbst (Netzwerk, Adresse, Port, HTTPS, minimale TLS-Version, HTTP/3, PROXY-Protokoll) startet diesen Listener neu.

Jede konkrete Domain in der Seitenliste ist eine vollständige, anklickbare URL, die sich in einem neuen Tab öffnet; daneben kopiert eine Schaltfläche die URL. Wildcard-Domains (`*.example.com`, `*`) bleiben Text. Die URL wird aus dem Listener abgeleitet: `https` bei aktiviertem HTTPS, sonst `http`, mit dem Listener-Port, wobei Standardports wie 443 und 80 entfallen, zum Beispiel `https://example.com:8443`. Ist im Listener kein Zugriffsport eingetragen und leitet eine aktivierte Regel von Protokoll-Routing oder Portweiterleitung an diesen Listener weiter, verwenden Seitenlinks automatisch den Eingangsport (Listen-Port) der Regel, zum Beispiel 443 für einen Listener auf 8443, den Protokoll-Routing von 443 aus beliefert. Die Zieladresse der Regel muss den Listener erreichen: eine Loopback- oder unspezifizierte Adresse für einen Listener auf allen Adressen, dieselbe Adresse für einen Listener auf einer bestimmten Adresse. Protokoll-Routing wird pro Domain in derselben Reihenfolge wie beim Routing abgeglichen (exakte Domain, dann die spezifischste Wildcard, dann `*`, dann das Standardziel); deaktivierte Routen und Routen, die nur Nicht-Browser-ALPN wie `acme-tls/1` annehmen, werden übersprungen. Portweiterleitungsregeln, die nur UDP weiterleiten, zählen nicht; Portbereiche werden eins zu eins umgerechnet; die erste passende aktivierte Regel gewinnt. Der Listener-Kopf zeigt den erkannten Port und die zugehörige Regel, und das Feld **Zugriffsadresse** nutzt ihn als Platzhalter; ein selbst eingetragener Zugriffsport hat weiterhin Vorrang. Kommen Besucher über eine Portweiterleitung im Router, frp oder ein CDN (oder leitet eine Regel an eine LAN-Adresse dieses Hosts weiter), können Schema oder Port nach außen vom Listener abweichen; legen Sie sie in der **Zugriffsadresse** des Listeners fest (zum Beispiel https und 443, wenn ein CDN per http von Port 8080 abruft). Die Zugriffsadresse bestimmt nur die Links, eine Änderung startet den Listener nicht neu. Beim Speichern werden Domains so abgelegt, wie Browser sie senden: kleingeschrieben, IPv6 ohne eckige Klammern, internationalisierte Domains als Punycode (`中文.com` wird zu `xn--fiq228c.com`); Werte, die nie passen können, etwa mit Port, Pfad oder `@`, werden abgelehnt. Importe aus Lucky oder nginx überspringen nur die ungültigen Domains und weisen darauf hin.

Bei Listenern mit HTTPS zeigen die Site-Zeilen das Zertifikat, zu dem jede Domain passt (mit derselben Zuordnung wie TLS-Handshake und Selbsttest), und seine Restlaufzeit, mit einer Warnung, wenn es innerhalb von 14 Tagen abläuft oder abgelaufen ist. Domains ohne Zertifikat werden markiert; „Zertifikat anfordern“ öffnet das Formular für ein neues Zertifikat auf der SSL-Seite mit diesen Domains.

Eine Site kann eine „Gruppe“ erhalten (bis zu 64 Zeichen; die Standard-Site lässt sich keiner Gruppe zuordnen). Unter jedem Listener zeigt die Liste die Gruppen als einklappbare Abschnitte: Gruppen erscheinen in der Reihenfolge ihres ersten Auftretens, Sites ohne Gruppe folgen danach, und die Standard-Site steht immer am Ende. Der Klappzustand jeder Gruppe wird im Browser gespeichert. Mit „Sortieren“ wechseln Sie in den Sortiermodus: Dort verschieben Sie Sites nach oben und unten, ziehen sie innerhalb ihrer Gruppe, verschieben ganze Gruppen und ändern die Reihenfolge der Listener. Die Reihenfolge wirkt sich nur auf die Liste aus; die Domain-Zuordnung folgt unabhängig davon der oben genannten Priorität, und auch das Speichern der Reihenfolge tauscht die Site-Liste an Ort und Stelle aus, ohne Verbindungen zu trennen. Das Suchfeld oben auf der Seite filtert Sites nach Domain, Name, Gruppe, Backend oder Bemerkung; während der Suche werden eingeklappte Listener-Karten automatisch aufgeklappt.

Im Sortiermodus können Sie auch mehrere Sites markieren (das Kontrollkästchen im Gruppenkopf wählt die ganze Gruppe). Ziehen Sie eine markierte Site, werden alle verschoben; auf einer Site oder dem Kopf einer anderen Gruppe abgelegt, wechseln sie in diese Gruppe. Die Werkzeugleiste verschiebt die markierten Sites in einem Schritt in eine Gruppe oder entfernt sie aus ihrer Gruppe, wenn der Name leer bleibt; markierte Sites verschiedener Listener werden je Listener gespeichert.

Fahren Sie über einen Gruppenkopf und klicken Sie auf den Stift, um die Gruppe umzubenennen: Alle Einträge erhalten den neuen Namen und behalten Position und Reihenfolge. Ein bereits verwendeter Name führt die beiden Gruppen nach einer Bestätigung zusammen.

### Sites verschieben {#move-sites}

Eine Site lässt sich mit allen Einstellungen in einen anderen Listener verschieben:

- Beim Bearbeiten einer Site **Listener** ändern; beim Speichern werden zuerst die Änderungen gespeichert, dann wird verschoben. Beim Anlegen einer Site wählt das Feld, in welchem Listener sie entsteht.
- Im Mehrfachauswahlmodus Sites ankreuzen (auch über Listener hinweg), in der Werkzeugleiste **Zu Listener verschieben** wählen und Ziel-Listener sowie Gruppe festlegen (standardmäßig behält jede Site ihre Gruppe). Die Sites landen am Ende des Ziel-Listeners oder am Ende der gewählten Gruppe; Sites, die schon im Ziel-Listener sind, bleiben unverändert.
- Im Sortiermodus Sites über oder unter eine Site eines anderen Listeners ziehen, um sie dort einzufügen und in deren Gruppe aufzunehmen, oder auf eine Gruppenüberschrift, um sie ans Ende dieser Gruppe zu stellen. Listener ohne normale Sites zeigen beim Ziehen eine Ablagefläche. Nach dem Ablegen wird nachgefragt.

Jede Verschiebung ist eine einzige Anfrage: Quell- und Ziel-Listener werden je einmal neu geladen und ihre Site-Listen direkt ersetzt, Verbindungen zu anderen Sites bleiben bestehen. Hat der Ziel-Listener bereits eine Site mit derselben Domain, wird die Verschiebung abgelehnt und kein Listener geändert; die Standard-Site gehört zu ihrem Listener und lässt sich nicht verschieben. Ist der Schlüssel einer Site im Ziel-Listener schon vergeben, erhält sie einen neuen Schlüssel, und Alarmregeln der Leistungsüberwachung, die auf die Site verweisen, werden angepasst. Anmeldesitzungen sind pro Listener und Site getrennt, angemeldete Besucher müssen sich nach dem Verschieben erneut anmelden; die Einlösezähler von Freigabelinks wandern mit der Site, ein begrenzter Link wird also nicht wieder nutzbar; Statistik und Live-Verbindungen der Site beginnen neu. Wird eine Site mit Anmeldung von einem HTTPS-Listener in einen unverschlüsselten HTTP-Listener verschoben, erscheint ein Hinweis, dass Passwörter und Anmelde-Cookies im Klartext übertragen werden.

### Stapelverarbeitung

Markieren Sie im Mehrfachauswahlmodus Sites (auch über mehrere Listener hinweg), bietet die Werkzeugleiste die folgenden Stapeloperationen. Jede Operation wird in einem Schritt übermittelt: Gespeichert wird nur, wenn alle Sites die Prüfung bestehen; schlägt eine fehl, bleibt alles unverändert, und die betroffene Site wird genannt. Jeder betroffene Listener lädt nur einmal neu und tauscht seine Site-Liste an Ort und Stelle aus, ohne Verbindungen zu trennen.

- **Aktivieren / Deaktivieren**: Sites, die bereits den Zielzustand haben, bleiben unberührt.
- **Löschen**: löscht die markierten Sites nach einer Bestätigung; die Standard-Site lässt sich nicht löschen.
- **Domains im Stapel**:
  - Domains hinzufügen: eine pro Zeile (Kommas gehen auch); Domains, die eine Site bereits hat, werden übersprungen, neue Domains werden ans Ende angehängt;
  - Domains entfernen: Abgleich über die vollständige Domain; Domains, die eine Site nicht hat, werden ignoriert, und eine Site kann nicht alle ihre Domains verlieren;
  - Hauptdomain ersetzen: tauscht ein Domain-Suffix gegen ein neues. Ersetzt werden die ursprüngliche Domain selbst und ihre Subdomains (einschließlich des Platzhalters `*.alte-domain`); mit `old.com` → `new.com` wird etwa `www.old.com` zu `www.new.com`. Doppelte Domains nach dem Ersetzen werden zusammengeführt, Sites ohne Treffer bleiben unverändert.

  Eine neu hinzugefügte Domain wird abgelehnt, wenn sie auf mehreren Sites desselben Listeners vorkäme, da innerhalb eines Listeners nur die erste dieser Sites sie jemals treffen würde; verschiedene Listener können dieselbe Domain verwenden.
- **Optionen im Stapel**: schaltet Kompression, Zugriffslog, CORS, Weitergeleitete Header und Verbindung bei Ablehnung trennen gesammelt ein oder aus und setzt oder entfernt den WAF. Punkte, die auf „Unverändert“ stehen, behalten die Einstellung jeder Site. Einstellungen, die den Zugriff betreffen, etwa Authentifizierung, Zugriffskontrolle und Backend-Adressen, ändern Sie Site für Site.
- **Zu Listener verschieben**: verschiebt die angekreuzten Sites in einen anderen Listener, siehe [Sites verschieben](#move-sites).

Der zugehörige Endpunkt ist `POST /api/webservice/sites/batch` mit dem Body `{"sites": [{"listener": "Listener-Key", "site": "Site-Key"}], "action": "...", ...}`. `action` ist `enable`, `disable`, `delete`, `addDomains`, `removeDomains` (mit `domains`), `replaceDomain` (mit `from` und `to`) oder `set` (mit `options`, das nur die oben genannten Optionsfelder annimmt). Die Antwort nennt die Zahl der geänderten Sites und die Zahl der Sites, die keine Änderung brauchten. Eine Anfrage verarbeitet bis zu 500 Sites und 100 Domains. Listener selbst unterstützen außerdem die allgemeinen Endpunkte `PUT /api/webservice/listeners-enable` und `POST /api/webservice/listeners-delete`. Bei `move` gibt `move` das Ziel an, etwa `{"listener": "Schlüssel des Ziel-Listeners"}`, optional mit `group` (Gruppe für die Sites; leere Zeichenkette bedeutet ohne Gruppe, weglassen behält die Gruppe jeder Site) oder `before` / `after` (Site-Schlüssel im Ziel-Listener, davor bzw. danach einfügen und dessen Gruppe übernehmen). `moved` in der Antwort listet die Schlüssel jeder Site vor und nach dem Verschieben.

## Site-Typen

| Typ | Beschreibung |
| --- | --- |
| Reverse Proxy | Leitet an ein oder mehrere Backends weiter. Backend-Adressen haben die Form `http(s)://host:port`, WebSocket wird unterstützt |
| Weiterleitung | Leitet mit Statuscode 301 / 302 / 307 / 308 (Standard 302) auf eine vollständige URL um, wahlweise unter Beibehaltung von ursprünglichem Pfad und Query-String. Die URL darf `{host}` enthalten, das durch die vom Besucher verwendete Domain ersetzt wird: `https://{host}` mit „Pfad und Query beibehalten“ leitet jede HTTP-Anfrage auf HTTPS derselben Domain um. Variablen wie `{path}`, `{1}` und `{STUN_Regelname_PORT}` sind ebenfalls verfügbar; siehe [Weiterleitungsvariablen](#redirect-vars). |
| Statische Dateien | Das Verzeichnis muss ein absoluter Pfad sein. Ist „Verzeichnisauflistung“ aus, liefert eine Verzeichnisanfrage nur dann eine Antwort, wenn `index.html` existiert. „URLs ohne Endung“ probiert `path.html` und `path/index.html`, wenn eine Datei fehlt (für VitePress und ähnliche Generatoren, wie nginx `try_files $uri $uri.html $uri/index.html`). „Single-Page-App-Fallback“ liefert die index.html im Stammverzeichnis mit Status 200, wenn die Datei fehlt und die URL keine übliche statische Ressource ist (Frontend-Routen mit Punkt wie `/u/john.doe` fallen ebenfalls zurück) (Vue, React und ähnliche SPAs, wie nginx `try_files $uri /index.html`); fehlende Skripte, Stylesheets, Bilder, Schriften und andere statische Ressourcen wie `/app.js` oder `/logo.png` bleiben 404, und die Fallback-Antwort übernimmt einen vom Site gesetzten `Cache-Control`-Header, sonst `no-cache`. „404-Seite“ ist ein Pfad innerhalb des Verzeichnisses, etwa `404.html`, der mit Status 404 ausgeliefert wird; es darf weder das Konfigurationsverzeichnis von Gately sein noch darin liegen; ein Verzeichnis, das es enthält (etwa ein ganzes Datenvolume), kann verwendet werden, das Konfigurationsverzeichnis wird dann automatisch ausgeblendet |
| Navigationspanel | Zeigt ein Panel aus der Bibliothek der [Navigationspanels](#nav-panel): Links zu Ihren Diensten gruppiert auf einer Seite; Besucher aus dem LAN erhalten automatisch die LAN-Adressen |
| Fester Text | Eigener Inhalt, `Content-Type` (Standard `text/plain; charset=utf-8`) und Statuscode (100-599, Standard 200) |
| Verbindung schließen | Sendet nichts und schließt die Verbindung, wie nginx `return 444`. Meist als Standard-Site genutzt, damit Anfragen, die unbekannte Domains abtasten, keine Antwort erhalten; im Zugriffslog erscheinen sie als 444; Authentifizierung, Zugriffskontrolle, WAF und Umschreibungen werden übersprungen, die übrigen Site-Einstellungen wirken nicht |

Sites jedes Typs können ein Zugriffslog, Cross-Origin (CORS) sowie eigene Request- und Response-Header festlegen (je Zeile ein `Key: Value`; ein leerer Value entfernt den Header) und auf eine Instanz der [WAF-Firewall](/de/docs/modules/waf) verweisen (existiert die Instanz nicht oder ist sie deaktiviert, werden Anfragen durchgelassen). Wie Anfrage-Header, Antwort-Header und Content-Type bearbeitet werden, steht unter [Anfrage- und Antwort-Header](#headers).

Bei aktiviertem Cross-Origin gibt Gately das `Origin` der Anfrage in `Access-Control-Allow-Origin` zurück und erlaubt Anmeldedaten. Schränkt die Site ein, wer sie besuchen darf (Basic-Authentifizierung, Web-Authentifizierung, Forward-Authentifizierung, Weiterleiten der Gately-Anmelde-Cookies, Vertrauen in die Authentifizierungsmarkierung des Backends, IP-Allowlist der Site oder einer Pfadregel, Knock-Pflicht), werden nur die eigenen Domains der Site als Origin akzeptiert, sodass andere Webseiten die Site nicht über die Anmeldung oder das Netzwerk eines Besuchers auslesen können; andere Sites akzeptieren jedes Origin.

Einträge im Zugriffslog enthalten Client-IP, Methode, Domain und Pfad, Statuscode, Dauer und Site-Name, gefolgt von Referer und User-Agent im nginx-Format (`-`, wenn sie fehlen); so lassen sich verschiedene Geräte hinter derselben öffentlichen IP am User-Agent unterscheiden. Das Protokoll lässt sich nach Site, Statuscode, Quell-IP und mehr filtern; siehe [Laufzeitprotokolle anzeigen und filtern](/de/docs/guide/configuration#log-filter).

### Weiterleitungsvariablen {#redirect-vars}

Das Ziel einer Weiterleitungs-Site kann die folgenden Variablen verwenden:

| Variable | Bedeutung |
| --- | --- |
| `{host}` | Vom Besucher angefragte Domain ohne Port; eine IPv6-Adresse behält die eckigen Klammern, z. B. `[2001:db8::1]` |
| `{port}` | Port, über den die Anfrage kam |
| `{hostAndPort}` | Domain und Port, wie im Host der Anfrage |
| `{path}` / `{PATH}` | Anfragepfad; `{PATH}` ohne führendes `/` |
| `{args}` / `{Args}` | Query-String; `{args}` mit führendem `?` (leer ohne Query-String), `{Args}` ohne |
| `{domainPartN}` / `{pathPartN}` | Der N-te Teil der Domain (durch `.` getrennt) oder des Pfads (durch `/` getrennt), gezählt ab 1 |
| `{ClientIP}` / `{RemoteIP}` | Client-IP |
| `{time}` | Aktuelle Zeit im Format `2006-01-02 15:04:05`, das Leerzeichen wird als `%20` geschrieben (`2006-01-02%2015:04:05`), damit die Zieladresse eine gültige URL bleibt |
| `{1}` | Der von `*` erfasste Teil einer Site-Domain wie `*.example.com`; leer bei exakter Domain, die vollständige Domain bei `*` oder der Standard-Site |
| `{STUN_Regelname_PORT}` / `{STUN_Regelname_IP}` / `{STUN_Regelname_ADDR}` | Aktueller öffentlicher Port, IP und `IP:Port` einer [STUN-Traversal](/de/docs/modules/stun)-Regel; der Regelname ist der in der Liste angezeigte Name und darf Unterstriche enthalten |

- Bei aktivem „Pfad beibehalten“ wird der ursprüngliche Pfad nicht mehr angehängt, wenn das Ziel `{path}`, `{PATH}` oder `{pathPartN}` enthält, und die ursprüngliche Query nicht mehr, wenn das Ziel `{args}`, `{Args}` oder eine eigene Query enthält; der jeweils andere Teil wird weiterhin angehängt;
- Ändert sich der STUN-Port, muss die Site nicht bearbeitet werden: Die nächste Anfrage geht an den neuen Port. Existiert die referenzierte Regel nicht, ist sie deaktiviert, hat das Traversal noch nicht geklappt oder läuft gerade ein automatischer Neuversuch, antwortet die Site mit 503 und das Laufzeitprotokoll nennt den Grund;
- Hat das Ziel nach dem Einsetzen der Variablen keinen Host (etwa wenn `{1}` bei einer exakten Domain leer ist und das Ziel nur `https://{1}` lautet), antwortet die Site mit 503; enthält der Host des Besuchers Zeichen, die in Domains nicht vorkommen, etwa `&`, `=`, `/` oder `@`, antwortet sie mit 400 und setzt ihn nicht ins Ziel ein; nutzt das Ziel `{host}`, `{hostAndPort}`, `{1}` oder `{domainPartN}`, erhalten auch Anfragen ohne Host-Header (etwa HTTP/1.0-Probes) 400;
- Site-Domains unterstützen nur ein `*`, daher gibt es nur `{1}`;
- Weiterleitungsziele in Pfad-Umschreiberegeln unterstützen weiterhin nur `{host}`; unbekannte `{xxx}` bleiben unverändert.

Beispiel: Das Cloudflare-CDN leitet `*.example.com` an Port 2053 dieses Rechners, und dieser Listener hat eine Weiterleitungs-Site für `*.example.com` mit dem Ziel `https://{1}.v4.example.com:{STUN_web_PORT}{path}{args}`. Ein Aufruf von `zly.example.com/a?b=1` wird an `https://zly.v4.example.com:<STUN-Port>/a?b=1` weitergeleitet; die STUN-Regel web leitet an einen anderen Listener weiter, der Reverse-Proxy-Sites für die Domains unter `*.v4.example.com` hat.

### Variablen in festem Text und Anfrage-Headern {#text-vars}

Inhalt und Antwort-Header von Festtext-Sites sowie die Anfrage-Header von Reverse-Proxy-Sites (einschließlich Pfadregeln) akzeptieren dieselben Variablen wie die [Weiterleitungsvariablen](#redirect-vars) und werden je Anfrage ersetzt. Der Anfrage-Header `X-Tenant: {1}` reicht zum Beispiel die von der Wildcard-Domain `*.app.example.com` erfasste Subdomain an das Backend weiter.

- Die Backend-Adresse des Reverse-Proxys bleibt fest und nimmt keine Variablen: Bestimmte ein Domain-Fragment das Backend, könnte jeder Besucher ein internes Verbindungsziel wählen, und Health-Checks wie Lastverteilung brauchen vorab bekannte Adressen. Für unterschiedliche Backends je Subdomain legen Sie je Subdomain eine Site an oder nutzen Pfadregeln;
- Der Inhalt fester Texte maskiert Variablenwerte nach Content-Type: `text/html`, XML und SVG maskieren `< > & " '`, JSON maskiert für die Verwendung in einem String, andere Typen bleiben unverändert;
- Hat eine referenzierte STUN-Regel noch keine öffentliche Adresse, liefert der feste Text 503 und die Anfrage-Header-Zeile wird übersprungen; eine Besucher-Domain mit unzulässigen Zeichen ergibt beim festen Text 400, im Stil aus dem Reiter [Fehlerseite](#error-pages) der Site;
- Unbekannte `{xxx}` und `{2}` ff. bleiben unverändert, JS-Regex wie `a{2}` und JSON-Inhalte sind also nicht betroffen.

### Reverse-Proxy-Optionen {#proxy-options}

Das sind die „Optionen“ im Tab „Allgemein“ des Site-Editors. Das Fragezeichen daneben zeigt in der Oberfläche eine Kurzbeschreibung und verlinkt auf diesen Abschnitt.

| Option | Wirkung | Wann einschalten |
| --- | --- | --- |
| Zertifikatsprüfung des Backends überspringen | Prüft das Zertifikat beim Verbinden mit einem HTTPS-Backend nicht | Das Backend nutzt ein selbstsigniertes oder abgelaufenes Zertifikat, etwa der https-Port eines NAS oder Router-Menüs. Die Identität des Backends lässt sich dann nicht mehr bestätigen, daher nur für Backends im LAN verwenden |
| Backend-Adresse als Host verwenden | Setzt den an das Backend gesendeten Host-Header auf die Backend-Adresse; ausgeschaltet (Standard) bleibt der Host der Besucheranfrage erhalten | Das Backend akzeptiert nur seine eigene Adresse, z. B. bei 400 / 403, Weiterleitung auf eine falsche Adresse oder Host-Fehlern; bei öffentlichen Websites oder CDNs meist nötig. Ausgeschaltet lassen, wenn das Backend Sites nach Domain trennt oder Links mit der aufgerufenen Domain erzeugt |
| Verbindungswiederverwendung deaktivieren | Baut für jede Anfrage eine neue Verbindung zum Backend auf (Keep-Alive aus) | Das Backend setzt gelegentlich Verbindungen zurück, Anfragen hängen oder es unterstützt keine dauerhaften Verbindungen. Erhöht die Latenz etwas, daher normalerweise ausgeschaltet lassen |
| X-Forwarded-* hinzufügen | Schreibt `X-Forwarded-For` / `X-Forwarded-Proto` / `X-Forwarded-Host` / `X-Forwarded-Port` und `X-Real-IP` und teilt dem Backend echte IP, ursprüngliches Protokoll, Domain und Port des Besuchers mit; der Quellport des Besuchers steht in `X-Real-Port` und `X-Forwarded-For-Port` (`X-Forwarded-Port` ist der Port, über den der Besucher Gately erreicht hat) | Das Backend protokolliert echte IPs oder muss wissen, dass außen HTTPS genutzt wird, um korrekte Links zu erzeugen (sonst springt es auf http zurück oder leitet nach dem Login endlos um). Für die meisten Anwendungen empfohlen |
| PROXY v2 an das Backend senden | Stellt der TCP-Verbindung einen PROXY-Protokoll-v2-Header voran, um die echte Client-IP zu übergeben. Wenn aktiv, öffnet jede Anfrage eine neue Verbindung und HTTP/2 zum Backend wird nicht genutzt. Ist das Backend Gately, dort am Listener den Empfang des PROXY-Protokolls aktivieren und diesen Host zu den vertrauenswürdigen PROXY-Quellen hinzufügen. | Das Backend liest keine HTTP-Header, unterstützt aber das PROXY-Protokoll, etwa ein weiteres Gately, haproxy oder nginx mit `proxy_protocol`. Ist das Backend nicht dafür konfiguriert, schlägt jede Anfrage fehl; im Zweifel ausgeschaltet lassen |
| Aufgerufene Domain als SNI verwenden | Nur HTTPS-Backends: sendet beim Handshake die vom Besucher verwendete Domain und prüft das Zertifikat dagegen, wie nginx `proxy_ssl_server_name on; proxy_ssl_name $host` | Das Backend wählt auf einem Port Zertifikat oder Weiterleitung nach Domain, etwa frp `vhost_https` oder ein nginx mit mehreren HTTPS-Sites. Jedes Backend hat einen eigenen Verbindungspool, Verbindungen werden nie domainübergreifend wiederverwendet |
| Unverschlüsseltes HTTP/2 (h2c) für http://-Backends | Nur http://-Backends: verbindet sich per unverschlüsseltem HTTP/2 (h2c) mit dem Backend; gRPC-Streaming und Trailer werden unverändert durchgereicht, viele Besucher teilen sich eine Backend-Verbindung. Gilt für alle http://-Backends der Site, einschließlich der Backends pro Pfad und pro Benutzer; Protokoll-Upgrades wie WebSocket nutzen automatisch eine HTTP/1.1-Verbindung. HTTPS-Backends handeln HTTP/2 automatisch aus, Health-Checks nutzen ebenfalls h2c | Das Backend ist ein gRPC-Dienst, der nur h2c spricht, etwa NetBird Management/Signal (auch das WebSocket-Relay auf demselben Port funktioniert) oder ein nur-gRPC-xray. Unterstützt das Backend h2c nicht, antworten Anfragen mit 502 |
| Backends über einen Proxy verbinden | Adresse mit `http://`, `https://` oder `socks5://` (`socks5h://`), optional mit `Benutzer:Passwort@`; leer = direkt; `update` nutzt den Update-Proxy von der Seite „Über“. HTTP- und HTTPS-Proxys verwenden einen CONNECT-Tunnel, Domainnamen löst der Proxy auf. Alle Backends der Site (auch pfad- und benutzerbezogene) und die Health-Checks laufen darüber; Besucher-IP und PROXY-Protokoll-Header bleiben unberührt | Das Backend ist nur über einen Proxy erreichbar, z. B. beim Reverse-Proxy einer Auslandsseite (`https://www.google.com`), die dieser Rechner nicht direkt erreicht. Ist der Proxy nicht erreichbar oder schlägt die Anmeldung fehl, erhalten Besucher 502 |
| Gately-Anmelde-Cookies weiterleiten | Reicht Gatelys eigene Anmelde-Cookies (Single Sign-on `gately_sso`, Site-Sitzung, Nonce der Drittanbieter-Anmeldung) unverändert an das Backend weiter; ausgeschaltet (Standard) werden sie nicht an das Backend gesendet, damit keine Anmeldedaten durchsickern. Die Anmelde-Cookies der Verwaltungsoberfläche selbst (`gately_token` u. a.) hängen nicht von dieser Option ab: Sie werden nur an Sites weitergereicht, die per Reverse-Proxy auf den Listening-Port der Verwaltungsoberfläche dieser Instanz zeigen; andere Backends und Forward-Auth-Dienste erhalten sie nie. Entfernt werden nur Verwaltungs-Cookies, die diese Instanz ausgestellt hat und noch akzeptiert: Ist das Backend ein anderes Gately, stammen gleichnamige Cookies, die der Browser für diese Domain mitschickt, vom Backend und werden weitergereicht. Mit dieser Option wird auch ein `gately_admin`, das diese Instanz nicht prüfen kann (die Zugangsdaten von „Anmeldung an der Verwaltung überspringt Authentifizierung“ des Backend-Gately), unverändert weitergereicht, damit das innere Gately einer zweistufigen Einrichtung diese Option selbst nutzen kann; ein von dieser Instanz ausgestelltes `gately_admin` wird nie weitergereicht. | Das Backend ist ein weiteres Gately, das die Authentifizierung übernimmt, und diese Site hat keine. Zum Beispiel ein öffentliches Gately nur mit WAF und Zugriffskontrolle, das an ein Gately im LAN weiterleitet, welches Web-Authentifizierung und Single Sign-on übernimmt. Nicht verfügbar, solange diese Site eine Authentifizierung hat; nur verwenden, wenn das Backend Ihr eigenes Gately ist |
| Admin-Cookies weiterleiten | Reicht die Admin-Cookies dieser Instanz (Sitzung `gately_token`, Marke des sicheren Eingangs `gately_entry`, Nonce der Drittanbieter-Anmeldung) unverändert an das Backend weiter. Standardmäßig nur, wenn die Backend-Adresse die Verwaltung dieser Instanz (oder einer ihrer Web-Listener) ist; jedem anderen Backend werden sie entzogen. | Aktivieren, wenn die Site die Verwaltung dieser Instanz über ein anderes Programm erreicht, z. B. Domain-Site → SafeLine → Gately-Verwaltung: Sonst erhält die Verwaltung weder Marke noch Sitzung und verlangt immer wieder den sicheren Eingang oder eine Anmeldung. Nur verwenden, wenn die ganze Kette bei Ihrer eigenen Gately-Verwaltung endet: Eine gewöhnliche App, die diese Cookies erhält, könnte die Anmeldung des Administrators missbrauchen |

Typische Kombinationen:

- Web-App im LAN (z. B. `http://192.168.1.10:5000`) weiterleiten: nur „X-Forwarded-* hinzufügen“ einschalten;
- Das Backend ist eine https-Adresse mit selbstsigniertem Zertifikat: zusätzlich „Zertifikatsprüfung des Backends überspringen“;
- Öffentliche Website oder fremden Dienst weiterleiten: „Backend-Adresse als Host verwenden“ einschalten;
- Vor dem Backend sitzt ein Dienst, der nach SNI verteilt (z. B. frp `vhost_https`): „Aufgerufene Domain als SNI verwenden“ einschalten.
- Das Backend ist ein gRPC-Dienst auf einem Klartext-Port (z. B. NetBird): „Unverschlüsseltes HTTP/2 (h2c) für http://-Backends“ aktivieren und für den Health-Check den TCP-Modus wählen.
- Eine Domain liefert Webseiten und gRPC (z. B. selbst gehostetes NetBird): Das Dashboard (z. B. `http://127.0.0.1:8080`, nur HTTP/1.1) ist das Site-Backend, h2c der Site bleibt aus; unter „Backends pro Pfad“ die sechs Pfade `/signalexchange.SignalExchange/`, `/management.ManagementService/`, `/api`, `/oauth2`, `/relay` und `/ws-proxy` anlegen, alle mit dem kombinierten Server (z. B. `http://127.0.0.1:8081`) als Backend, und bei den beiden gRPC-Pfaden „h2c für diesen Pfad“ auf An setzen.
- Öffentliches Gately nur für die WAF, Gately im LAN übernimmt die Anmeldung: keine Authentifizierung auf der öffentlichen Site, „Gately-Anmelde-Cookies weiterleiten“ einschalten und für echte Client-IPs zusätzlich „PROXY v2 an das Backend senden“; das Gately im LAN nimmt das PROXY-Protokoll an und vertraut dem öffentlichen Gately.

Greift der Besucher per HTTPS zu und leitet das Backend (`Location`) auf eine absolute `http://`-Adresse mit derselben Domain und demselben Port um, ändert Gately sie in `https://`, bevor sie an den Browser geht – wie nginx' `proxy_redirect http:// https://`. Backends, die `X-Forwarded-Proto` nicht auswerten (etwa Spring-Boot-/Tomcat-Apps ohne Forwarded-Header-Verarbeitung), bleiben so nach Anmelde-Callbacks und ähnlichen Weiterleitungen bei HTTPS; Weiterleitungen auf andere Domains oder Ports bleiben unverändert.

### Anfrage- und Antwort-Header {#headers}

Werden im Tab „Header“ des Site-Editors eingestellt. Anfrage-Header gehen an das Backend und wirken nur bei Reverse-Proxy-Sites; Antwort-Header gehen an den Client und wirken bei Sites jedes Typs.

- Zeilenweise Bearbeitung: Ein Klick ins Namensfeld listet gängige Header mit ihrem Zweck; nach der Auswahl wird ein typischer Wert eingetragen, und das Wertfeld bietet weitere typische Werte an. Beide Felder erlauben auch freie Eingabe. Ein leerer Wert entfernt den Header, und eine ganze Zeile `Key: Value` im Namensfeld wird automatisch aufgeteilt;
- „Gängige Sicherheits-Header hinzufügen“ ergänzt `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN` und `Referrer-Policy: strict-origin-when-cross-origin`; bereits vorhandene Header werden übersprungen;
- Im „Textmodus“ lassen sich mehrere Zeilen `Key: Value` auf einmal einfügen; beim Zurückwechseln zur zeilenweisen Bearbeitung bleibt der Inhalt erhalten;
- Die zusätzlichen Anfrage-Header der einzelnen Pfade unter „Backends pro Pfad“ werden genauso bearbeitet und nach den Anfrage-Headern der Site angewendet; bei gleichem Namen gilt der Pfad.

Unter jeder Zeile erscheint sofort eine Rückmeldung. Rot heißt, dass das Speichern fehlschlägt oder der Header nicht wirken kann, etwa ein fehlender Name, ein Name mit Leerzeichen, Doppelpunkten oder anderen unzulässigen Zeichen oder ein fehlender Doppelpunkt im Textmodus. Orange heißt, dass gespeichert werden kann, das Ergebnis aber vielleicht nicht den Erwartungen entspricht:

- `Host` als Anfrage-Header wirkt nicht; zum Umschreiben „Backend-Adresse als Host verwenden“ einschalten;
- Ein fester `X-Forwarded-For`- oder `X-Real-IP`-Wert überschreibt die echte Client-IP; um sie weiterzugeben, „X-Forwarded-* hinzufügen“ einschalten;
- `Content-Length`, `Connection`, `Transfer-Encoding` und ähnliche Header verwaltet die Verbindung; manuelles Setzen wird ignoriert oder stört die Übertragung;
- Werte werden unverändert gesendet, nginx-Variablen wie `$host` werden nicht unterstützt; Platzhalter wie `<token>` in Vorgabewerten müssen ersetzt werden;
- Gleichnamige Header werden der Reihe nach gesetzt, der spätere gilt.

Bei „Fester Text“-Sites lässt sich `Content-Type` aus gängigen Typen wählen oder frei eingeben. Die Oberfläche prüft das Format `Typ/Subtyp; Parameter=Wert`, weist bei `text/*` ohne `charset` auf mögliche Darstellungsfehler nicht-englischer Texte hin und verwendet bei leerem Feld `text/plain; charset=utf-8`.

### robots.txt und Site-Symbol {#site-files}

Wird in der Bearbeitung der Site unterhalb der Header eingestellt und gilt für alle Site-Typen außer „Verbindung trennen“.

- **robots.txt**: „Unverändert“ belässt, was die Site ausliefert; „Crawler sperren“ lässt Gately `User-agent: *` / `Disallow: /` ausliefern; „Benutzerdefiniert“ nimmt den vollständigen Inhalt (bis 16 KB).
- **Site-Symbol**: Bild hochladen, Gately beantwortet `/favicon.ico` selbst und ersetzt die gleichnamige Datei des Backends. Nützlich für Sites, die ihr Symbol nicht ändern können. PNG, ICO, JPEG, GIF, WebP und SVG bis 64 KB (Bitmaps werden beim Hochladen auf höchstens 128 Pixel verkleinert). Symbole, auf die eine Seite per `<link rel="icon">` verweist, bleiben unberührt.

Beide Dateien beantworten nur `GET` und `HEAD` auf dem exakten Pfad, erreichen nie das Backend und brauchen keine Anmeldung (Crawler und Browser fragen sie ohne Zugangsdaten ab); Zugriffskontrolle und WAF gelten weiterhin. robots.txt ist nur eine Bitte an Crawler, die sich daran halten, und hält andere Clients nicht auf; zur Zugriffsbeschränkung Authentifizierung oder Zugriffskontrolle verwenden.

### Navigationspanels {#nav-panel}

Der Tab „Navigationspanels“ oben auf der Seite „Web → Web-Dienste“ in der Seitenleiste (`#/web/panels`) verwaltet die Panel-Bibliothek. Ein Panel ist eine Sammlung gruppierter Links. Fügen Sie im Webdienst eine Site vom Typ „Navigationspanel“ hinzu und wählen Sie das Panel; der Stammpfad der Site (`/` oder `/index.html`) zeigt dann die Seite, andere Pfade liefern 404. Authentifizierung, IP-Zugriffskontrolle, Länderfilter und WAF der Site gelten wie gewohnt. Eine Startseite ist meist nur für Sie selbst gedacht, aktivieren Sie daher Web-Authentifizierung oder eine IP-Allowlist. Änderungen an einem Panel wirken sofort nach dem Speichern, ohne Neustart des Listeners.

Die Panel-Liste lässt sich gruppieren: „Gruppe“ im Tab „Seite“ des Editors ausfüllen. Die Gruppe wirkt nur auf die Panel-Liste der Verwaltungsoberfläche und ist unabhängig von den Linkgruppen innerhalb eines Panels. Im Kopfbereich kann nach Name, Titel, Gruppe oder Notiz gesucht werden, und „Sortieren / Mehrfachauswahl“ funktioniert wie in den anderen Listen: per Ziehen oder Auf/Ab sortieren (auf dem Handy mit Pfeilen) und mehrere Panels ankreuzen, um sie in eine Gruppe zu verschieben, zu aktivieren, zu deaktivieren oder zu löschen. Ein Stapel-Löschen entfernt nichts, solange eines der Panels noch von einer Site verwendet wird, und nennt diese Sites.

- **Links**: Jeder Link hat Name, Gruppe, Beschreibung, Internetadresse und optionale LAN-Adresse, Symbol und Farbe und kann im selben Tab geöffnet oder ausgeblendet werden. Gruppen erscheinen in der Reihenfolge ihres ersten Vorkommens in der Liste; im Editor lässt sich eine ganze Gruppe nach oben oder unten verschieben. „Aus Webdienst-Sites hinzufügen“ listet Sites mit einer konkreten Adresse (erste Domain ohne Platzhalter mit Zugriffsschema und -port des Listeners; über Protokoll-Routing oder Portweiterleitung erreichte Listener verwenden den Eingangsport der Weiterleitung) und fügt die markierten als Links hinzu, wobei die Gruppe der Site übernommen wird. Adressen auf Port 80 (HTTP) oder 443 (HTTPS) enthalten nie einen Port. Sind die Domains über Router-Portweiterleitung oder einen vorgelagerten Proxy auf dem Standardport erreichbar, während der Listener einen anderen Port nutzt, „Links ohne Portnummer“ im Dialog aktivieren: Die Adressen verwenden dann den Standardport des Schemas; die Auswahl merkt sich dieser Browser. Alternativ den öffentlichen Port unter „Zugriffsadresse“ des Listeners eintragen – dann stimmen auch die Links in der Site-Liste. Bei Sites mit Backends pro Pfad oder Pfadregeln wird zusätzlich jeder Pfad eingerückt unter der Site aufgeführt (zum Beispiel `https://nas.example.com/photos/`, benannt „Site-Name /photos“ und mit der Herkunft des Pfads gekennzeichnet); markierte Pfade werden jeweils zu einem eigenen Link. Ein Backend pro Pfad, das das Präfix entfernt, wird im Browser weiterhin unter dem ursprünglichen Präfix aufgerufen, die Adresse behält es also. Pfade enden auf `/`, ein doppelt vorkommendes Präfix erscheint einmal, und Pfad-Umschreibungen per regulärem Ausdruck ändern die öffentliche Adresse nicht und werden nicht eigens aufgeführt.
- **Reihenfolge**: Den Griff links neben einem Link gedrückt halten und ziehen (mit Maus und Touch). Auf der oberen oder unteren Hälfte eines anderen Links ablegen, um davor oder dahinter einzufügen, oder auf einem Gruppentitel, um ans Ende dieser Gruppe zu verschieben; ein Link, der in einer anderen Gruppe abgelegt wird, gehört danach zu dieser Gruppe. Am oberen und unteren Rand der Liste wird automatisch gescrollt, `Esc` bricht das Ziehen ab. Mit „Auswählen“ lassen sich mehrere Links ankreuzen, auch gruppenübergreifend (das Kästchen am Gruppentitel wählt die ganze Gruppe); zieht man einen davon, wandern alle angekreuzten Links in ihrer bisherigen Reihenfolge mit. Über die Werkzeugleiste lassen sich die angekreuzten Links auch in eine Gruppe verschieben (leer lassen, um sie aus ihrer Gruppe zu nehmen) oder löschen. Änderungen gelten nach „Speichern“.
- **Aus Sun-Panel importieren**: „Aus Sun-Panel importieren“ in der Panel-Liste erstellt ein neues Panel, die gleichnamige Schaltfläche im Tab „Links“ des Editors übernimmt Links in das aktuelle Panel. Unterstützt werden die `.sun-panel.json` der Open-Source-Version 1.x (z. B. 1.3) über „Export/Import → Konfiguration exportieren“ und die `.zip` von 2.x über „Einstellungen → Export/Import → Exportieren“. Gruppen, Titel, Beschreibungen, öffentliche und LAN-Adressen, die Öffnungsart (Pop-ups werden zu neuen Tabs), benutzerdefinierte Adressen aus 2.x (als weitere Zugriffswege) und Kartengrößen (1x1, 1x2 und 2x2 entsprechen den gleichnamigen Größen) bleiben erhalten. Textsymbole bleiben unverändert; Online-Symbole nutzen nach Möglichkeit ein integriertes Symbol, sonst werden sie von `api.iconify.design` geladen (wie in Sun-Panel). Hochgeladene Symbole werden eingebettet, wenn beim 2.x-Export „Lokale Symboldateien einschließen“ gewählt ist; andernfalls die Sun-Panel-Adresse angeben, um sie von dort zu laden, sonst wird der Anfangsbuchstabe angezeigt. Nicht unterstützte Adressen wie `javascript:` werden übersprungen, Benutzername und Passwort aus Adressen entfernt; 2.x-Exporte enthalten keine Kartenbeschreibungen und privaten Notizen. Das Ergebnis zeigt zuerst Statistiken und Umwandlungshinweise; nach Bestätigung landet es zur Prüfung im Editor und wird dann gespeichert. Beim Übernehmen in ein bestehendes Panel lassen sich Links mit gleicher Adresse überspringen. Dateien dürfen höchstens 16 MB groß sein; die API ist `POST /api/webservice/panels/sunpanel` (nur Umwandlung, es wird nichts gespeichert).
- **Weitere Zugriffswege**: Ein Dienst hat oft mehrere Zugänge, etwa direktes IPv6, frp, STUN oder einen Cloudflare-Tunnel. Jeder Link kann bis zu 8 weitere Zugriffswege haben (Namen bis zu 20 Zeichen; Adressen und Variablen wie oben). Sie werden Besuchern aus LAN und Internet angezeigt. Ein Klick auf einen Link mit weiteren Zugriffswegen öffnet eine Auswahl mit der „Standardadresse“ und jedem Zugriffsweg samt Host; die gewählte Adresse öffnet sich in einem neuen Tab (im Tab „Layout“ lässt sich einstellen, dass ein Klick die Standardadresse direkt öffnet, siehe unten), und Einträge, deren Variable noch keinen Wert hat, erscheinen durchgestrichen als „Nicht verfügbar“. Am Desktop ist die Auswahl ein Popover neben dem Link, auf Smartphones ein Bottom-Sheet. Strg/⌘-Klick oder Mittelklick behält das Standardverhalten des Browsers bei und öffnet die Standardadresse. Ist die Hauptadresse nicht verfügbar, öffnet der Klick auf den Link trotzdem die Auswahl, sodass eine andere Adresse gewählt werden kann; die Suche berücksichtigt auch die Namen.
- **Adressen**: Unterstützt werden `http`, `https`, `ftp`, `ftps`, `sftp`, `ssh`, `smb`, `afp`, `nfs`, `vnc`, `rdp` und `mailto`; Passwörter sind nicht erlaubt. Adressen können `{host}`, `{port}`, `{hostAndPort}` (Domain und Port, mit denen der Besucher das Panel geöffnet hat), `{1}`, `{domainPartN}` sowie `{STUN_Regel_PORT}`, `{STUN_Regel_IP}`, `{STUN_Regel_ADDR}` enthalten, geschrieben wie die [Weiterleitungsvariablen](#redirect-vars), z. B. `https://{host}:8443` oder `http://{STUN_web_ADDR}/`. Solange eine STUN-Regel keine öffentliche Adresse hat, wird der Link als nicht verfügbar angezeigt. Variablen aus Pfad und Query der Anfrage wie `{path}` und `{args}` sind nicht erlaubt, sonst könnte jeder eine Panel-URL mit Query bauen, die das Ziel eines Links ändert. Solange `{1}` keinen Wert hat (die Domain der Panel-Site ist kein Platzhalter, oder in der Vorschau), werden Links, die es verwenden, als nicht verfügbar angezeigt. Wird das Panel über eine IPv6-Adresse geöffnet, wird `{host}` mit eckigen Klammern eingesetzt, z. B. `[2001:db8::1]`.
- **LAN und Internet**: Ist die Besucheradresse eine Loopback-, private (10/8, 172.16/12, 192.168/16, fc00::/7) oder Link-Local-Adresse oder liegt sie in „Globale Einstellungen → LAN-Bereiche“ des Web-Dienstes oder in den „Zusätzlichen LAN-Adressen“ des Panels (z. B. `100.64.0.0/10` für Tailscale), verwenden Links ihre LAN-Adresse; Links ohne LAN-Adresse behalten die Internetadresse. Hinter einem CDN oder Reverse-Proxy richten Sie [vertrauenswürdige Proxys](#real-ip) ein, sonst ist die Besucheradresse die des Proxys. Hat ein Link eine LAN-Adresse, kann der Besucher oben rechts zwischen LAN und Internet wechseln; die Wahl wird in einem Cookie gespeichert, „Automatisch“ stellt die Erkennung wieder her.
- **LAN-Erkennung und Sichtbarkeit**: LAN oder Internet wird anhand der direkten Adresse des Besuchers bestimmt. Kommen Internet-Besucher über frpc, cloudflared oder eine Docker-Portweiterleitung auf diesem Rechner, ist die direkte Adresse dieser Rechner oder ein Container-Netz, und sie werden als LAN-Besucher behandelt. Lassen Sie in solchen Setups den Weiterleiter einen PROXY-Header senden und aktivieren Sie das PROXY-Protokoll am Listener, oder richten Sie hinter einem HTTP-Proxy [vertrauenswürdige Proxys](#real-ip) ein. LAN-Adressen sind für jeden sichtbar, der das Panel öffnen kann, und Besucher können mit `?net=lan` zur LAN-Ansicht wechseln; um LAN-Adressen zu verbergen, aktivieren Sie Authentifizierung oder IP-Zugriffskontrolle für die Site.
- **Symbole**: ein Emoji oder Text mit bis zu 8 Zeichen, eine `http(s)`-Bild-URL oder ein hochgeladenes Bild (PNG, JPEG, GIF und WebP werden auf 256 Pixel verkleinert, bei Überschreiten des Limits auf 128 Pixel, SVG und ICO bleiben unverändert; je höchstens 96 KB, insgesamt 3 MB pro Panel). Leer zeigt den Anfangsbuchstaben des Namens. „Symbol abrufen“ im Link-Editor lässt Gately nacheinander die LAN-Adresse, die Internetadresse und die weiteren Zugriffswege des Links aufrufen (Adressen mit Variablen werden übersprungen) und das von der Seite angegebene Symbol übernehmen (scharfe Symbole wie SVG und apple-touch-icon zuerst, auch das Web App Manifest wird gelesen), ersatzweise `/favicon.ico`; das Ergebnis wird nach denselben Regeln wie ein Upload gespeichert. Der Abruf läuft auf dem Server, ein LAN-Dienst muss also nur von Gately aus erreichbar sein. Angenommen werden nur Bildinhalte, gelesene Menge, Zahl der Weiterleitungen und Dauer sind begrenzt, und „Beschränkung ausgehender Anfragen“ gilt, wenn sie eingeschaltet ist. Die API ist `POST /api/webservice/panels/favicon` (liefert nur das Bild, es wird nichts gespeichert). „Symbol-Websites“ listet Dashboard Icons, selfh.st/icons, Seeklogo und Iconify und öffnet sie in einem neuen Tab; Bildadresse eines Symbols kopieren und einfügen oder herunterladen und hochladen. Ist das Symbol ein Bild, schneidet „Ränder entfernen“ im Browser transparente oder einfarbige Ränder ab, sodass das Logo zentriert ist und das Symbol ausfüllt (SVGs erhalten nur eine neue viewBox und bleiben Vektorgrafiken; Rastergrafiken werden zu einem quadratischen PNG; eine Bildadresse wird zuerst über den obigen Endpunkt heruntergeladen, das Ergebnis in der Konfiguration gespeichert; haben die vier Ecken unterschiedliche Farben, lässt sich der Rand nicht bestimmen und das Symbol bleibt unverändert). Textsymbole können eine Hintergrundfarbe haben; leer wird sie aus dem Namen gewählt. Über „Wählen“ lässt sich auch ein eingebautes Symbol verwenden: Gately-Module und verwandte Werkzeuge wie frp, Tailscale, NetBird und Cloudflare, Apps wie Jellyfin, Home Assistant und qBittorrent, Systeme wie OpenWrt, Synology und Proxmox sowie allgemeine Symbole wie Router und Server (Markensymbole von Simple Icons, allgemeine von Lucide), gespeichert als `builtin:id`. Eingebaute Symbole werden auf einer Kachel in ihrer eigenen Farbe gezeichnet; die Farbe lässt sich ändern, auf hellen Farben wird das Motiv dunkel.
- **Seite**: Titel (leer: Panelname), Untertitel, Seitensymbol und Design (System, hell, dunkel). Die Seite hat eine Suche: `/` setzt den Fokus, mehrere Suchbegriffe werden durch Leerzeichen getrennt und in Namen, Beschreibungen, Adressen und Gruppen gesucht; Enter öffnet das erste Ergebnis, `Esc` leert die Suche. Die Vorschau im Editor erzeugt die Seite für einen Besucher aus dem Internet oder LAN, `{host}` wird durch die Domain der Verwaltung ersetzt. „Tab-Titel“ und „Tab-Symbol“ (Schreibweise wie das Seitensymbol) verwenden leer den Seitentitel bzw. das Seitensymbol; die „Seitenbeschreibung“ landet in der Meta-Description für Suchmaschinen und Link-Vorschauen und erscheint nicht auf der Seite; die Fußzeile zeigt leer das Gately-Logo mit Namen, lässt sich durch eigenen Text mit optionalem `http(s)`-Link ersetzen oder mit „Fußzeile ausblenden“ abschalten. Benannte Gruppen klappen per Klick auf den Titel zu, der Zustand wird pro Gruppenname im Browser des Besuchers gespeichert; ein mindestens zweimal angeklickter Link erscheint oben in der Gruppe „Häufig“ (höchstens 6, sortiert nach den in diesem Browser gezählten Klicks).
- **Startbildschirm-Symbol**: Panel-Seiten enthalten ein `apple-touch-icon` und ein Web App Manifest (mit Symbolen in 192/512 px und maskierbarem Symbol), sodass Besucher die Seite unter iOS oder Android zum Startbildschirm hinzufügen können. Das Feld „Startbildschirm-Symbol“ auf dem Tab „Seite“ des Editors nimmt PNG, JPEG, GIF, WebP, SVG oder ICO an und wandelt die Datei im Browser in ein quadratisches PNG um, wahlweise „Ganzes Bild“ oder „Füllen und zuschneiden“ mit Hintergrundfarbe; eine Live-Vorschau zeigt das wirksame Symbol, „Standard wiederherstellen“ entfernt das eigene Symbol. Reihenfolge: eigenes Startbildschirm-Symbol, dann Seitensymbol oder Tab-Symbol (Bitmaps, auf weißem Quadrat), zuletzt das integrierte Standardsymbol. Ist für das Panel die Web-Authentifizierung aktiv, sind Symbol und Manifest auch ohne Anmeldung abrufbar (sie enthalten nur das Symbolbild und den Panelnamen).
- **Suchmaschinen**: Der Reiter „Suche“ im Editor nimmt bis zu 12 Suchmaschinen auf (Namen bis 20 Zeichen, auch aus „Gängige Suchmaschinen“ wählbar); die Adresse beginnt mit `http://` oder `https://` und steht mit `{q}` für die Suchbegriffe, die nur in Pfad, Query oder Fragment stehen dürfen, z. B. `https://www.google.com/search?q={q}`. „Standard-Suchbereich“ ist „Diese Seite“ oder eine der Suchmaschinen. Auf der Besucherseite wechselt die Schaltfläche links vom Suchfeld den Bereich: „Diese Seite“ filtert nur die Links der Seite; mit gewählter Suchmaschine sucht Enter oder die Pfeiltaste in einem neuen Tab, während die Eingabe weiter die Seite filtert. Die Wahl des Besuchers bleibt im Browser gespeichert.
- **Suchmaschinen nur nach Anmeldung**: Jede Suchmaschine hat das Kontrollkästchen „Nur nach Anmeldung sichtbar“. Eine markierte Suchmaschine erscheint nur für angemeldete Besucher im Suchmenü; für alle anderen stehen weder Name noch Adresse in der Seite. Ist die Standardsuchmaschine verborgen, fällt die Vorauswahl für nicht angemeldete Besucher auf „Diese Seite“ zurück. Es gelten dieselben Bedingungen wie bei Links, die nur nach Anmeldung sichtbar sind.
- **Hintergrund**: „Hintergrundbild“ nimmt eine `http(s)`-Bildadresse oder ein hochgeladenes Bild (automatisch komprimiert, höchstens 1 MB, zählt zur Bildgesamtgröße des Panels); leer gilt der Standardverlauf. „Hintergrundunschärfe“ reicht von 0 bis 20 Pixel, „Hintergrund-Überlagerung“ von 0 bis 90: Je stärker die Überlagerung, desto besser lesbar der Text. Die „Vorschau“ darunter zeigt die Seite verkleinert in den Farben des Panels und ändert sich sofort beim Ziehen der Regler. „Standardhintergrund wiederherstellen“ entfernt das Bild. Ein hochgeladenes Bild wird separat über den Pfad `/__gately_panel/bg` der Website ausgeliefert und kann vom Browser gecacht werden; die Seite selbst enthält keine Bilddaten.
- **Größe**: Jeder Link kann 1×1, 1×2 oder 2×2 (Zeilen × Spalten) groß sein. Im Kartenstil zeigt 1×1 nur das Symbol (der Name erscheint beim Überfahren), 1×2 ist das Symbol mit Titel und Beschreibung (Standard) und 2×2 eine große Kachel über zwei Zeilen und zwei Spalten mit vergrößertem Symbol und Titel und Beschreibung darunter; im Symbolstil ist 1×1 das Symbol mit Namen (Standard), 1×2 eine breite Kachel (Symbol links, Name und Beschreibung rechts) und 2×2 ein großes Symbol über zwei Zeilen und zwei Spalten. Links ohne eigene Größe nutzen in jedem Stil dessen Standardgröße, auch wenn Besucher den Stil wechseln. Bei anderen Größen als 1×1 lassen sich „Titel anzeigen“ und „Beschreibung anzeigen“ einzeln abwählen, ohne Beschreibung entfällt auch die ersatzweise angezeigte Adresse.
- **Layout**: Der Tab „Layout“ im Editor legt den Linkstil fest: Karten (Symbol links, rechts Name und Beschreibung; Standard) oder Symbole (wie Desktop-Apps: großes Symbol mit dem Namen darunter, ohne Beschreibung). Außerdem die Symbolgröße (24 bis 128 px; Standard 40 für Karten und 64 für Symbole, auf Smartphones 34 und 56; ein gesetzter Wert gilt auf Desktop und Smartphone), wie viele Links eine Zeile auf breiten Bildschirmen höchstens zeigt (1 bis 12, bei schmalerem Fenster weniger; im Kartenstil in großen Karten gezählt, eine kleine Karte belegt die Hälfte), wie viele pro Zeile auf Smartphones (1 bis 8, bis 640 px Breite; Symbole werden kleiner, wenn sie nicht passen), den Abstand (4 bis 48 px) und die maximale Inhaltsbreite (640 bis 3840 px, Standard 1200); leer bedeutet Standard. Die Vorschau wechselt zwischen Desktop- und Smartphone-Breite. Zwei Schalter, beide standardmäßig aus, zeigen Anzahl pro Gruppe (die Zahl der Links neben dem Titel jeder Gruppe) und Adressen-Badge (Links mit weiteren Zugriffswegen zeigen die Gesamtzahl der Adressen als kleines Badge an der oberen rechten Symbolecke). „Klick auf Links mit mehreren Adressen“ steht standardmäßig auf „Adressliste anzeigen“; mit „Direkt öffnen“ öffnet ein Klick sofort die Adresse für das aktuelle Netz (LAN oder Internet), und Rechtsklick (oder die Menütaste) am Computer bzw. langes Drücken auf den Link am Smartphone öffnet die Adressauswahl, ohne dass beim langen Drücken die Linkvorschau des Systems erscheint. „Symbolnamen“ ist standardmäßig an; ausgeschaltet zeigt der Symbolstil keinen Namen unter den Symbolen (Namen in breiten 1×2-Kacheln bleiben sichtbar). Besucher können unter Seiteneinstellungen ebenfalls zwischen Karten und Symbolen wechseln und die Symbolgröße ändern; die Wahl wird nur in ihrem Browser gespeichert, Standard wiederherstellen kehrt zu den Paneleinstellungen zurück.
- **Nur nach Anmeldung sichtbar**: Markierte Links sehen nur angemeldete Besucher. Für alle anderen fehlen sie in der Seite (weder Name noch Adresse werden gesendet), im Kopfbereich gibt es eine Anmeldeschaltfläche, und die Seite weist mit „Melden Sie sich an, um weitere Links zu sehen“ nur dann darauf hin, wenn sie sonst leer wäre, weil jeder Link eine Anmeldung verlangt; nach der Anmeldung tragen die Karten ein Schloss, das sich mit dem Schalter „Schloss-Markierung“ im Tab „Layout“ ausblenden lässt. Über einen Freigabelink eingelassene Besucher gelten nicht als angemeldet. Die Website braucht Web-Authentifizierung mit „Authentifizierungsbereich“ (`authOptional`), damit die Startseite des Panels öffentlich ist; im Kopfbereich erscheint dann eine Anmeldeschaltfläche, die zum Panel zurückführt. Verlangt die ganze Website Authentifizierung, ist jeder Besucher bereits angemeldet; auf Websites ohne Authentifizierung werden solche Links nie angezeigt.
- **Im lokalen Netz ankündigen**: Angehakte Links werden mit dem Linknamen als Dienstname im lokalen Netz angekündigt (mDNS / Bonjour), über denselben Responder wie die [LAN-Erkennung der Dateidienste](/de/docs/modules/tools#discovery). Verwendet wird die LAN-Adresse, sonst die Adresse; sie muss fest sein und darf keine Variablen enthalten. Das Schema bestimmt den Diensttyp (`http` ist `_http._tcp`, `https` ist `_https._tcp`, ebenso für `ftp`, `sftp`, `ssh`, `smb`, `afp`, `nfs`, `vnc` und `rdp`), der Pfad landet im TXT-Eintrag `path`. Ist der Host eine IP-Adresse, beantwortet Gately sie stellvertretend (Hostname wie `gately-192-168-1-20.local`); einen Domainnamen löst der Client selbst auf. Links, die nur nach der Anmeldung sichtbar sind (auch über eine entsprechend eingestellte Gruppe), werden nicht angekündigt; wird das Panel oder der Web-Dienst deaktiviert, werden die Ankündigungen zurückgezogen. Gängige Browser zeigen solche Ankündigungen nicht an; sichtbar sind sie vor allem in Bonjour-Browser-Apps und Linux-Dateimanagern (bei Datei-Links wie `smb`, `ftp` und `sftp`).
- **Gruppe erst nach Anmeldung sichtbar**: Jeder Gruppenkopf in der Linkliste hat ein Schloss-Symbol. Ist es aktiv, gelten alle Links der Gruppe als „Nur nach Anmeldung sichtbar“, auch später hinzugefügte, ohne sie einzeln anzuhaken; die Links ohne Gruppe lassen sich ebenso einstellen. Im Linkeditor solcher Links ist die Option angehakt und nicht änderbar; ein weiterer Klick auf das Schloss macht die Gruppe wieder für alle sichtbar. Gespeichert in `authGroups` des Panels (leere Zeichenkette = ohne Gruppe); Gruppen ohne Links werden beim Speichern entfernt.
- **Gruppe umbenennen**: Mit dem Stift-Symbol im Gruppenkopf der Linkliste wird die Gruppe umbenannt; ihre Links werden mit umbenannt und behalten Reihenfolge und Position. Stimmt der neue Name mit einer vorhandenen Gruppe überein, werden beide Gruppen nach Bestätigung zusammengeführt. Die Einstellung „Erst nach Anmeldung sichtbar“ der Gruppe bleibt erhalten; wird eine solche Gruppe mit einer für alle sichtbaren Gruppe zusammengeführt, erhalten ihre Links einzeln „Nur nach Anmeldung sichtbar“, sodass sie durch das Umbenennen nicht für nicht angemeldete Besucher sichtbar werden.
- **Sprache und Besuchereinstellungen**: Die Seite folgt standardmäßig der Browsersprache des Besuchers. Ist „Sprachauswahl“ im Tab „Seite“ eingeschaltet, zeigt der Kopfbereich ein Sprachmenü, und die Wahl steht im Cookie `gately_panel_lang` (nach dem Ausschalten der Sprachauswahl gilt das Cookie nicht mehr). Unter „Seiteneinstellungen“ können Besucher ein eigenes Hintergrundbild verwenden (nur im eigenen Browser gespeichert), Unschärfe und Überlagerung anpassen oder „Häufige Links anzeigen“ abwählen. Angemeldete Besucher sehen im Kopfbereich ein Benutzermenü mit Seiteneinstellungen und Abmelden, das vorher eine Bestätigung verlangt. In den Seiteneinstellungen lassen sich außerdem Titel und Symbol im Kopfbereich ausblenden (das Suchfeld rückt dann nach links), die Suchschaltfläche neben dem Suchfeld ausblenden (Eingabetaste genügt) und der Netzwerkumschalter einklappen (angezeigt wird nur das aktuelle Netzwerk, die anderen erscheinen beim Überfahren oder Klicken); auch diese Auswahl bleibt nur im lokalen Browser gespeichert. Administratoren können diese drei Punkte unter Kopfbereich im Reiter Seiteneinstellungen des Panels als Standardaussehen festlegen; Besucher können sie auf der Seite weiterhin ändern.
- **Design**: dieselben Farbschemata wie die Designauswahl der Verwaltungsoberfläche (Gately-Originale und klassische Paletten), standardmäßig Smaragd; im Editor wird das Standarddesign des Panels gewählt. Besucher wechseln das Design über die Palettenschaltfläche oben rechts: heller, dunkler oder systemabhängiger Modus, ein Farbschema (Vorschau beim Überfahren, beim Klick breitet es sich von der Klickstelle aus) sowie eigene Akzentfarbe und Eckenradius; auf Smartphones öffnet sich die Auswahl von unten. Die Wahl wird im Browser des Besuchers gespeichert, bis dahin gilt die Panel-Einstellung, und sie wird mit der Verwaltungsoberfläche geteilt, wenn beide unter derselben Domain laufen. Der Schalter „Design-Schaltfläche“ ist standardmäßig an; ausgeschaltet zeigt die Seite keine Palettenschaltfläche und nutzt immer das Design und den hellen oder dunklen Modus des Panels, früher gespeicherte Auswahlen der Besucher gelten nicht mehr. Die Vorschau im Editor nutzt die Panel-Einstellung und hat keine Designschaltfläche.
- **Sicherheit**: Die Seite wird auf dem Server erzeugt, Namen und Beschreibungen werden maskiert. Nur die eingebauten Styles und das Skript mit zufälliger Nonce laufen (`Content-Security-Policy`), andere Websites können die Seite nicht einbetten, und Symbolbilder werden mit `no-referrer` geladen. Die Seite hängt von der Besucheradresse ab, daher tragen Antworten `Cache-Control: no-store`. Hochgeladene Hintergrundbilder sind über einen Inhaltsfingerabdruck versioniert und werden mit `Cache-Control: private, max-age=86400`, `X-Content-Type-Options: nosniff` und `Content-Security-Policy: sandbox` ausgeliefert, Skripte in einem SVG laufen also nie.

Eine Instanz kann bis zu 50 Panels mit je bis zu 500 Links haben; ein Panel, das noch von einer Site verwendet wird, kann nicht gelöscht werden. Schreibgeschützte Konten und Tokens können Panels ansehen. API: `GET|POST /api/webservice/panels`, `PUT|DELETE /api/webservice/panels/{key}`, `PUT /api/webservice/panels/{key}/enable`, `POST /api/webservice/panels/preview` und `POST /api/webservice/panels/favicon`.

## Transport und Protokolle

- HTTPS: nutzt ein Zertifikat aus dem Modul [SSL-Zertifikate](/de/docs/modules/ssl), das die Domain abdeckt;
- HTTP auf demselben Port: Ein Listener mit HTTPS kann zusätzlich unverschlüsseltes HTTP annehmen; das Protokoll wird am ersten Byte jeder Verbindung erkannt. *Auf HTTPS umleiten* leitet `http://Host:Port` auf `https://Host:Port` weiter (301 für GET/HEAD, 308 für andere Methoden) – praktisch, wenn nur ein Port verfügbar ist und Besucher das Schema falsch eingeben; *Ausliefern* antwortet per unverschlüsseltem HTTP. ACME-HTTP-01-Prüfungen werden weiterhin beantwortet, eine Änderung startet den Listener neu;
- HTTP-Port: Ein Listener kann zusätzlich einen unverschlüsselten HTTP-Port erhalten (z. B. 80 neben einem HTTPS-Listener auf 443), der alle Sites und Einstellungen mit dem Hauptport teilt – ein zweiter Listener mit denselben Sites ist nicht nötig. Bei aktivem HTTPS wählen Sie *Auf HTTPS umleiten* (Standard) oder *Ausliefern*: Die Umleitung behält Domain, Pfad und Query des Besuchers bei und setzt den Port aus *Zugriffsadresse* ein (leer: Listen-Port, bei 443 entfällt er), mit 301 für GET/HEAD und 308 für andere Methoden; *Ausliefern* antwortet per HTTP, praktisch beim Wechsel zwischen `http://` und `https://`. Domains ohne passende Site werden nicht weitergeleitet: Ohne Standard-Site erhalten sie die 404 für unbekannte Domains, eine Standard-Site „Verbindung trennen“ trennt die Verbindung – wie über HTTPS (gilt auch für die Weiterleitung von HTTP auf demselben Port). ACME-HTTP-01-Prüfungen werden weiter beantwortet, PROXY-Protokoll und automatische Firewall-Freigabe gelten auch für diesen Port. Ist der HTTP-Port belegt, läuft der Hauptport weiter und der Listener-Status nennt den Grund;
- HTTP/3 (QUIC): wird in einem Listener mit aktiviertem HTTPS eingeschaltet; HTTP/3 wird dann zusätzlich per UDP auf derselben Portnummer bereitgestellt und Browsern über den Antwort-Header `Alt-Svc` angekündigt. Der UDP-Port muss in Firewall und Portweiterleitung freigegeben sein;
- WebSocket: wird vom Reverse Proxy automatisch unterstützt;
- PROXY-Protokoll: Ein Listener kann PROXY-Header akzeptieren, die vorgelagerte Komponenten (wie haproxy und frp) senden. Er vertraut nur den IPs oder Subnetzen unter „Globale Einstellungen → Vertrauenswürdige PROXY-Quellen“; bleibt die Liste leer, wird keiner Quelle vertraut. Der Reverse Proxy kann PROXY-Header an das Backend senden. `X-Forwarded-Proto: https` auf Verbindungen aus einer vertrauenswürdigen Quelle wird ebenfalls übernommen: Sitzungs-Cookies erhalten Secure, Ports mit Weiterleitung von Klartext-HTTP leiten nicht mehr weiter, und mit „X-Forwarded-* hinzufügen“ wird https an das Backend weitergegeben.
- LAN-Bereiche: Unter „Globale Einstellungen → LAN-Bereiche“ tragen Sie IPs oder Subnetze ein, die zusätzlich als LAN gelten, etwa `100.64.0.0/10` von Overlay-Netzen wie Tailscale und NetBird. Loopback-, private und Link-Local-Adressen zählen immer als LAN. Die Bereiche gelten sowohl für die LAN-/Internet-Erkennung der Navigationspanels als auch für „LAN-Adressen brauchen keine Freigabe“ beim [Klopf-Zugang](#knock) von Sites; derselbe Besucher erhält so überall dasselbe Ergebnis. IPv4-Präfixe müssen mindestens /8, IPv6-Präfixe mindestens /16 lang sein. Bei Carrier-Grade-NAT können auch andere Kunden desselben Providers 100.64.0.0/10 nutzen, tragen Sie daher nur die tatsächlich vom Overlay genutzten Bereiche ein.

### Verschlüsselte SNI (ECH) {#ech}

ECH (Encrypted Client Hello, RFC 9849) verschlüsselt den echten Servernamen (SNI) im TLS-Handshake. Geräte auf dem Weg sehen nur einen öffentlichen Namen, Scanner und Sonden können aus der SNI also nicht ablesen, welche Sites der Server hostet. Aktivieren Sie „ECH“ an einem HTTPS-Listener und tragen Sie den „Öffentlichen Namen“ ein:

1. Der öffentliche Name wird im äußeren Handshake angezeigt, z. B. `public.example.com`. Im Zertifikatsmodul muss ein Zertifikat vorhanden sein, das ihn abdeckt: Ist die ECH-Konfiguration eines Besuchers veraltet oder nicht entschlüsselbar, schließt der Server den Handshake mit dem Zertifikat dieses Namens ab und sendet die aktuelle Konfiguration zurück, damit der Besucher es erneut versucht;
2. Nach dem Speichern erzeugt Gately ein X25519-Schlüsselpaar für den Listener und zeigt die ECHConfigList (Base64). Veröffentlichen Sie sie im Parameter `ech` des HTTPS-Eintrags der Site-Domain, z. B. `example.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" ech="..."`; die Schaltfläche „HTTPS-Eintrag kopieren“ liefert eine Vorlage;
3. Findet ein Browser den HTTPS-Eintrag per DNS, verschlüsselt er den echten Namen im ClientHello. Clients ohne ECH-Unterstützung und Besucher ohne Eintrag verbinden sich wie bisher mit unverschlüsselter SNI, TLS-1.2-Clients bleiben unberührt;
4. „Schlüssel rotieren“ erzeugt einen neuen aktuellen Schlüssel, der sofort gilt; der vorherige entschlüsselt bis zur nächsten Rotation weiter, sodass Besucher mit zwischengespeicherter alter Konfiguration während der DNS-Aktualisierung weiter funktionieren. Auch eine Änderung des öffentlichen Namens erzeugt einen neuen Schlüssel und behält den vorherigen; beim Ausschalten von ECH werden alle Schlüssel verworfen; wird HTTPS ausgeschaltet, wird auch ECH ausgeschaltet und seine Schlüssel werden verworfen;
5. Der private Schlüssel bleibt auf dem Server, wird nie von der API zurückgegeben und beim Kopieren eines Listeners nicht übernommen (die Kopie erzeugt eigene Schlüssel). Änderungen der ECH-Einstellungen starten den Listener nicht neu und trennen keine bestehenden Verbindungen.

ECH schützt nur den TLS-Handshake über TCP; der HTTP/3-(QUIC-)Handshake enthält weiterhin eine unverschlüsselte SNI. Außerdem muss der DNS-Resolver der Besucher HTTPS-Einträge liefern (DoH/DoT-Resolver empfohlen, sonst verrät schon die Abfrage den Namen).

### Echte Besucher-IP (hinter CDN / WAF) {#real-ip}

Liegt eine Site hinter einem HTTP-Proxy wie Cloudflare, Alibaba Cloud CDN oder Tencent Cloud CDN, kommen die Verbindungen von den Origin-Pull-Adressen des Proxys. Tragen Sie unter **Globale Einstellungen → Echte Besucher-IP** die vertrauenswürdigen Proxys ein (Origin-Pull-IPs oder -Bereiche, mehrere Anbieter möglich) und wählen Sie die Real-IP-Header. Gately liest dann die Besucheradresse aus den Request-Headern und verwendet sie für Zugriffsprotokolle, IP-Allow-/Blocklisten, Nur-LAN-Zugriff, Länderfilter, Sperren nach Anmeldefehlern, Statistiken, Pfad-Probing sowie das an Backends gesendete `X-Real-IP` / `X-Forwarded-For`.

- Header werden nur gelesen, wenn die ursprüngliche Gegenstelle ein vertrauenswürdiger Proxy ist. Das ist die Adresse nach der PROXY-Protokoll-Verarbeitung: bei Verbindungen von einer vertrauenswürdigen PROXY-Quelle die Adresse im PROXY-Header, sonst die TCP-Gegenstelle. Header von direkt verbundenen Clients werden immer ignoriert;
- Header werden in der gewählten Reihenfolge geprüft, der erste mit gültiger Adresse gilt; ohne Auswahl wird `X-Forwarded-For` verwendet. Mehrwertige Header wie `X-Forwarded-For` werden von rechts nach links gelesen, vertrauenswürdige Proxys übersprungen und die erste nicht vertrauenswürdige Adresse verwendet – vom Client links eingefügte Fälschungen werden nie übernommen;
- Wählen Sie nur Header, die Ihr Proxy überschreibt. Cloudflare überschreibt etwa `CF-Connecting-IP`, andere Proxys reichen einen gleichnamigen Client-Header oft unverändert durch; dort ist `X-Forwarded-For` sicherer;
- Mit Cloudflare empfiehlt sich `CF-Connecting-IP` als Header für die echte IP: Cloudflare schreibt die Besucheradresse direkt hinein. `X-Forwarded-For` wird von rechts nach links gelesen und überspringt vertrauenswürdige Proxys; enthalten die vertrauenswürdigen Proxys die kompletten Cloudflare-Bereiche, kann eine Anfrage über Cloudflares eigenen Ausgang (etwa Workers) links eine gefälschte Adresse mitbringen;
- `0.0.0.0/0` und `::/0` werden beim Speichern abgelehnt;
- Übergibt das Protokoll-Routing Verbindungen per Loopback an die Webdienste, aktivieren Sie dort das Senden des PROXY-Headers und am Listener dessen Empfang, statt `127.0.0.1` als vertrauenswürdigen Proxy einzutragen; sonst könnten Besucher, die sich direkt mit dem Protokoll-Routing verbinden, die Header fälschen. Durchleitungsrouten des Protokoll-Routings bleiben reine TCP-Weiterleitung und sind nicht betroffen;
- Anfragen eines vertrauenswürdigen Proxys mit `X-Forwarded-Proto: https` gelten als HTTPS;
- Bei Anfragen eines vertrauenswürdigen Proxys wird dessen `X-Forwarded-Host` (der rechteste Eintrag, nur gültiges `host[:port]`) als vom Besucher verwendete Domain an das Backend weitergegeben; bei verketteten Reverse-Proxys mit „Backend-Host verwenden“ sieht die Anwendung so weiterhin die äußerste Domain. Nicht vertrauenswürdige Quellen und ungültige Werte behalten den Host dieser Ebene; Routing und `{host}`-Variablen bleiben unverändert;
- Wird der `X-Forwarded-Host` eines vertrauenswürdigen Proxys übernommen, erhält das Backend als `X-Forwarded-Port` den Port, den der Besucher ursprünglich verwendet hat: den Port aus `X-Forwarded-Host`, sonst den `X-Forwarded-Port` des vertrauenswürdigen Proxys (der rechteste Eintrag), sonst 443 oder 80 je nach Protokoll. So zeigen beide Header auf dieselbe Adresse;
- Quellport des Besuchers: Stammt die Besucheradresse aus einem Header, kommt der Quellport nur aus dem unter „Header für echten Port“ eingestellten Header (z. B. `X-Real-Port`, vom Proxy mit `proxy_set_header X-Real-Port $remote_port` geschrieben; bei mehreren Einträgen der rechte). Ist er nicht eingestellt oder fehlt, ist der Port unbekannt: Sites mit „X-Forwarded-* hinzufügen“ senden dann kein `X-Real-Port` / `X-Forwarded-For-Port` an das Backend, und Live-Verbindungen zeigen nur die Adresse. Nur einen Header wählen, den Ihr Proxy überschreibt, sonst können Besucher den Port fälschen;
- Ohne vertrauenswürdige Proxys bleibt alles wie bisher. Sperren auf Verbindungsebene (Firewall-Regeln der Einbruchsabwehr) richten sich gegen die TCP-Quelle und wirken nicht auf Besucher hinter einem CDN; die eigenen Sperren der Webdienste gelten für die echte Adresse.

## Authentifizierung

Konfigurieren Sie sie auf der Seite „Sicherheit“ des Site-Editors:

- Web-Authentifizierung: Der Browser zeigt eine Anmeldeseite;
- Basic-Authentifizierung: HTTP Basic;
- Benutzer: je Zeile ein `username:password`, das Passwort kann ein bcrypt-Hash sein. Klartext-Passwörter werden beim Speichern in bcrypt-Hashes umgewandelt; API und Oberfläche zeigen nur `********`, das ursprüngliche Passwort lässt sich nicht mehr anzeigen. Beim Bearbeiten `username:********` stehen lassen oder nur `username:` schreiben, um das Passwort dieses Benutzers beizubehalten. Von früheren Versionen gespeicherte Klartext-Passwörter funktionieren weiter und werden beim nächsten Speichern ihres Listeners umgewandelt; danach müssen Besucher, die mit diesen Benutzern angemeldet sind, sich einmal neu anmelden. Die Basic-Authentifizierung braucht bei Aktivierung mindestens einen Benutzer; die Web-Authentifizierung braucht bei Aktivierung mindestens einen Benutzer oder eine Identität der Anmeldung über Drittanbieter;
- Anmeldung über Drittanbieter: GitHub, Google, QQ und OIDC werden unterstützt, mit Ihren eigenen OAuth-Apps. Erlaubte Identitäten stehen je Zeile in der Form `provider:account`, zum Beispiel `github:octocat` und `google:me@gmail.com`. Ein `#` am Zeilenende fügt einen Kommentar hinzu, und `github:*` bedeutet jedes Konto dieses Anbieters. Ist als OIDC-„Identitätsfeld“ „preferred_username“ gewählt, darf der Identitätsanbieter Benutzern nicht erlauben, ihren Benutzernamen selbst zu ändern, sonst kann sich jemand in den Benutzernamen einer anderen Person aus der Zulassungsliste umbenennen. Ein Benutzername in Form einer E-Mail-Adresse wird nur übernommen, wenn er der eigenen bestätigten E-Mail entspricht, ein rein numerischer nur, wenn er dem eigenen `sub` entspricht; andernfalls wird die Anmeldung abgelehnt, sodass sich niemand als E-Mail- oder numerischer `sub`-Eintrag einer anderen Person ausgeben kann. Google liefert keinen Benutzernamen, daher steht diese Option dort nicht zur Verfügung.

Die Anbieter für die Anmeldung über Drittanbieter werden in den „Globalen Einstellungen“ konfiguriert: Tragen Sie Ihre eigene Client-ID / Secret ein; nach dem Speichern steht der Anbieter in Sites zur Verfügung (es gibt keinen eigenen Schalter zum Aktivieren, löschen Sie den Anbieter, wenn Sie ihn nicht brauchen), und legen Sie außerdem eine Callback-Adresse fest (sie muss von einem Listener von Gately bedient werden, zum Beispiel `https://auth.example.com`). Die bei GitHub / Google / QQ zu registrierende Callback-URL lautet:

```text
https://auth.example.com/__gately_auth/oauth/callback
```

Nach der Anmeldung kehrt der Browser mit einem Einmal-Ticket zur Site-Adresse zurück, an der die Anmeldung begonnen wurde. Die Drittanbieter-Anmeldung kann daher nur von Adressen aus starten, die auf diese Instanz zeigen: Die Domain muss zu einer in der Site eingetragenen Domain passen (exakt oder Platzhalter). Die Standard-Site und Sites mit der Domain `*` empfangen jede Domain und akzeptieren nur Domains, die in Sites eines beliebigen Listeners eingetragen sind, die Domain der Callback-Adresse, Domains mit einem Zertifikat im Zertifikatsmodul oder die lokale IP, auf der die Verbindung ankam. Enthält die Adresse einen Port, muss es der Listener-Port, der HTTP-Port oder der unter „Zugriffsadresse“ eingetragene Port sein; erreichen Besucher den Listener über Portweiterleitung des Routers, Protokollweiche oder Portweiterleitung auf einem anderen Port, tragen Sie den externen Port in der Zugriffsadresse des Listeners ein. Andernfalls wird die Anmeldung abgelehnt und der Grund im Laufzeitprotokoll des Listeners vermerkt.

Die Anmeldung über Drittanbieter für die Verwaltungsoberfläche selbst wird separat unter „Einstellungen → Konto & Sicherheit“ konfiguriert.

### Forward-Auth (Authelia und Ähnliches)

Übergeben Sie die Authentifizierung an einen externen Dienst, wie nginx `auth_request` oder Traefik `forwardAuth`. Aktivieren Sie „Forward-Auth“ auf der Seite „Sicherheit“. Die Option lässt sich auf derselben Site nicht mit Basic- oder Web-Authentifizierung kombinieren.

| Feld | Beschreibung |
| --- | --- |
| `url` | Der Prüf-Endpunkt, etwa `http://127.0.0.1:9091/api/authz/auth-request` von Authelia |
| `loginUrl` | Wohin Besucher geschickt werden, wenn der Endpunkt mit 401 antwortet, etwa `https://auth.example.com/?rd={url}&rm={method}`. `{url}` ist die ursprüngliche Adresse (URL-kodiert) und `{method}` die Anfragemethode. Ist das Feld leer, wird die Antwort des Endpunkts unverändert zurückgegeben |
| `loginFromLocation` | Ist `loginUrl` leer und antwortet der Endpunkt mit 401 und genau einer absoluten http(s)-`Location`, wird der Besucher per 302 dorthin geleitet; `Set-Cookie` und `Cache-Control` werden mitgegeben. Gedacht für Dienste, die im 401 eine dynamische Login-Adresse liefern, etwa Casdoors natives `/api/forward-auth`. Jede andere `Location` wird ignoriert und der 401 unverändert zurückgegeben. Standardmäßig aus |
| `copyHeaders` | Identitäts-Header, die aus der Antwort des Endpunkts in die Backend-Anfrage kopiert werden; Standard sind `Remote-User`, `Remote-Groups`, `Remote-Email` und `Remote-Name` |

So funktioniert es:

- Jede Anfrage geht zuerst als GET ohne Body an `url`, mit den Headern des Besuchers (Cookies, `Authorization` usw.) plus `X-Original-Method`, `X-Original-URL`, `X-Original-URI`, `X-Forwarded-Method`, `X-Forwarded-Proto`, `X-Forwarded-Host`, `X-Forwarded-Uri`, `X-Forwarded-For` und `X-Real-Ip`. Das Timeout beträgt 10 Sekunden;
- Eine 2xx-Antwort lässt die Anfrage mit den hinzugefügten Identitäts-Headern durch; ein 401 leitet auf `loginUrl` um (Status 302); andere Antworten wie 403 oder eine Weiterleitung gehen an den Besucher zurück; ein nicht erreichbarer Dienst ergibt 502;
- Von Besuchern gesendete Identitäts-Header werden immer entfernt, sie lassen sich also nicht fälschen;
- Es funktioniert mit Pfadregeln und dem „Authentifizierungsbereich“, sodass nur manche Pfade (zum Beispiel `/admin`) eine Anmeldung brauchen, sowie mit temporären Freigabelinks.

### Gemeinsame Benutzer: TOTP und Single Sign-on {#shared-users}

Legen Sie Konten einmal an und nutzen Sie sie auf mehreren Sites, optional mit TOTP-Zwei-Faktor-Prüfung. Das deckt ab, wofür viele Authelia betreiben.

Im Tab „Auth-Benutzer“ oben auf der Seite „Web → Web-Dienste“ in der Seitenleiste (`#/web/users`; der Dialog mit den globalen Einstellungen des Webdienstes zeigt nur eine Übersicht und einen Link):

- Fügen Sie Benutzer mit Benutzername und Passwort hinzu. Passwörter werden als bcrypt-Hashes gespeichert und nie von der API zurückgegeben. Für TOTP klicken Sie auf „TOTP aktivieren“, scannen den QR-Code mit einer Authenticator-App (Google Authenticator, 1Password usw.) und speichern. Ein neu erzeugter Schlüssel macht den alten ungültig;
- Optional E-Mail, Anzeigename und Gruppen angeben; [OIDC-Single-Sign-on](/de/docs/modules/oidc) gibt sie als Claims `email`, `name` und `groups` an Anwendungen weiter, und die erlaubten Benutzer eines OIDC-Clients können mit `group:Name` gruppenweise freigeben;
- SSO-Domain, etwa `example.com`: Nach der Anmeldung auf einer beliebigen Site unter dieser Domain oder ihren Subdomains brauchen die anderen Sites dort keine weitere Anmeldung. Dafür dient ein Cookie auf der übergeordneten Domain (`gately_sso`, 7 Tage gültig), das nie an Backends weitergereicht wird. Leer lassen, um sich auf jeder Site einzeln anzumelden. Es können mehrere SSO-Domains angegeben werden (etwa `example.com` und `example.org`); die Sites jeder Domain teilen die Anmeldung innerhalb dieser Domain, die Domains sind voneinander unabhängig und dürfen sich nicht enthalten (etwa `example.com` und `a.example.com`).

Aktivieren Sie bei einer Site neben der Web- oder Basic-Authentifizierung „Gemeinsame Benutzer verwenden“. Die eigenen Benutzer der Site funktionieren weiterhin. Sites lassen sich auch gesammelt in der Site-Liste der Seite Auth-Benutzer auswählen, nach Listener gruppiert und filterbar: Wird eine Site ohne Authentifizierung ausgewählt, wird auch Web-Auth eingeschaltet; wird eine Site abgewählt, die nur über gemeinsame Benutzer authentifiziert, erscheint „Auth nach Speichern aus“, und Speichern listet solche Sites zur Bestätigung auf; nach der Bestätigung wird ihre Authentifizierung ausgeschaltet und sie sind ohne Anmeldung erreichbar; Sites mit Forward-Auth können keine gemeinsamen Benutzer verwenden. Änderungen an Benutzern, OIDC und Sites auf der Seite werden gemeinsam übernommen, wenn Sie unten auf Speichern klicken; schlägt eine Prüfung fehl, wird nichts gespeichert, und beim Verlassen der Seite mit ungespeicherten Änderungen erscheint zuerst eine Rückfrage.

Verhalten:

- Die Anmeldeseite zeigt ein Feld für den Prüfcode, sobald ein gemeinsamer Benutzer TOTP hat. Jeder Code gilt nur einmal;
- Ändert sich Passwort oder TOTP-Schlüssel eines Benutzers, werden dessen Sitzungen beendet;
- Die Basic-Authentifizierung akzeptiert nur gemeinsame Benutzer ohne TOTP, weil eine Passwortabfrage des Browsers keine Möglichkeit bietet, einen Code einzugeben;
- Fehlgeschlagene Versuche zählen für dieselbe Ratenbegrenzung und automatische Sperre wie andere Anmeldungen.

Damit Gitea, OpenList, Grafana und andere Anwendungen wissen, welcher Benutzer angemeldet ist, stellen Sie ihnen die gemeinsamen Benutzer über [OIDC-Single-Sign-on](/de/docs/modules/oidc) bereit.

### Passwort selbst ändern {#self-service-password}

Aktivieren Sie auf der Seite Auth-Benutzer die Option Passwort selbst ändern, dann können gemeinsame Benutzer ihr Passwort ohne Administrator ändern:

- Rufen Sie auf einer Site mit „Gemeinsame Benutzer verwenden“ `https://site-domain/__gately_auth/password` auf; die Anmeldeseite zeigt ebenfalls einen Link Passwort ändern. Benutzer des [OIDC-Single-Sign-on](/de/docs/modules/oidc) verwenden `/__gately_oidc/password` auf der Aussteller-Domain;
- Benutzername, aktuelles Passwort und zweimal das neue Passwort eingeben (8–128 Zeichen, anders als das aktuelle); Benutzer mit TOTP geben zusätzlich einen Bestätigungscode ein;
- Danach enden die Sitzungen des Benutzers auf allen Sites sofort, die Anmeldung erfolgt mit dem neuen Passwort; ausgestellte OIDC-Refresh-Tokens werden widerrufen, und alte Access Tokens können keine Benutzerinfos mehr abrufen; Tokens, die Anwendungen selbst prüfen, bleiben bis zum Ablauf gültig, und die eigenen Anmeldesitzungen der Anwendungen bleiben bestehen;
- Nach einer erfolgreichen Änderung kann dasselbe Konto sein Passwort 1 Minute lang nicht erneut ändern, damit wiederholte Änderungen FTP und SMB nicht ständig neu laden und die Verbindungen anderer trennen; lehnt eine Dienstprüfung das Speichern ab, steht der genaue Grund nur im Webdienst-Protokoll, und die Seite bittet, den Administrator zu kontaktieren;
- Ein falsches aktuelles Passwort oder ein falscher Code zählt zur selben Ratenbegrenzung und automatischen Sperre wie fehlgeschlagene Anmeldungen, von anderen Websites abgeschickte Formulare werden abgelehnt; das Log des Webdienstes vermerkt Benutzer und Quell-IP;
- Auf derselben Seite lässt sich auch das Passwort [gemeinsamer Dateibenutzer](/de/docs/modules/tools#shared-users) ändern. Beide Kontoarten haben einen eigenen Schalter; sind beide aktiv, wählt man auf der Seite die Kontoart. Gleichnamige Konten beider Arten sind unabhängig voneinander.

### Passkey-Anmeldung {#passkey}

Wenn auf der Seite Authentifizierungsbenutzer „Passkey-Anmeldung“ aktiviert ist, können gemeinsame Benutzer sich per Fingerabdruck, Gesicht oder Geräte-PIN anmelden, ohne ein Passwort einzutippen:

- Öffnen Sie `https://site-domain/__gately_auth/passkey` auf einer Site mit aktiviertem „Gemeinsame Benutzer verwenden“ (der Link „Passkeys verwalten“ auf der Anmeldeseite führt dorthin); Benutzer von [OIDC-Single-Sign-on](/de/docs/modules/oidc) nutzen `/__gately_oidc/passkey` auf der Aussteller-Domain. Bestätigen Sie zuerst Benutzername und Passwort (mit TOTP zusätzlich den Bestätigungscode), danach können Sie eigene Passkeys hinzufügen, ansehen oder löschen, bis zu 10 pro Benutzer;
- Anschließend klicken Sie auf der Anmeldeseite auf „Mit Passkey anmelden“, lassen den Browser die verfügbaren Passkeys anzeigen und bestätigen per Fingerabdruck, Gesicht oder PIN. Passwort und Bestätigungscode sind nicht nötig (ein Passkey enthält die Benutzerverifizierung). Die Anmeldeseite der OIDC-Aussteller-Domain funktioniert genauso und setzt die ursprüngliche Autorisierung fort;
- Mit konfigurierter Single-Sign-on-Domain gehört der Passkey zu dieser Domain: einmal auf einer beliebigen Site darunter registriert, gilt er auf allen. Ohne sie gilt er nur auf der Site-Domain der Registrierung. Ändert sich die Single-Sign-on-Domain, müssen alte Passkeys neu registriert werden. Bei mehreren Single-Sign-on-Domains gilt jeder Passkey in der Domain der Site, auf der er registriert wurde;
- Passkeys gibt es nur auf den exakt eingetragenen Domains einer Site und auf der OIDC-Aussteller-Domain; Wildcard-Sites (etwa `*.example.com`) und die Standard-Site bieten weder Registrierung noch Anmeldung an;
- HTTPS (oder localhost) und der Zugriff über einen Domainnamen sind erforderlich, IP-Adressen funktionieren nicht; unterstützt der Browser keine Passkeys, blendet die Anmeldeseite den Einstieg aus;
- Gespeichert wird nur der öffentliche Schlüssel, der private Schlüssel bleibt auf dem Gerät. Registrieren, Ansehen und Löschen erfordern zuvor die Passwortprüfung, Authenticatoren mit Signaturzähler werden auf Klonen geprüft, fehlgeschlagene Anmeldungen teilen sich Ratenbegrenzung und automatische Sperre mit Passwort-Anmeldungen, Anfragen von anderen Websites werden abgelehnt;
- Bei Geräteverlust kann ein Administrator den Benutzer auf der Seite Authentifizierungsbenutzer bearbeiten und dessen Passkey löschen (sofort wirksam). Passkeys können nur die Benutzer selbst registrieren. Ändert ein Administrator auf der Seite Authentifizierungsbenutzer das Passwort oder den TOTP-Schlüssel eines Benutzers und speichert, werden alle Passkeys dieses Benutzers gelöscht und müssen neu registriert werden; ändert der Benutzer sein Passwort selbst, bleiben die Passkeys erhalten;
- Das Web-Dienst-Protokoll hält Registrierung, Löschung, Anmeldung und fehlgeschlagene Versuche mit Passkeys samt Quell-IP fest.

### Erscheinungsbild der Anmeldeseite {#login-page}

Die Anmelde-, Passwortänderungs- und Passkey-Verwaltungsseiten der Web-Authentifizierung (einschließlich der Anmeldeseite auf der [OIDC](/de/docs/modules/oidc)-Aussteller-Domain) lassen sich umgestalten. Öffnen Sie auf der Seite „Auth-Benutzer“ „Erscheinungsbild der Anmeldeseite → Anpassen“:

- **Stil**: Neben dem Standardstil gibt es 9 integrierte Stile: Sperrbildschirm, Geteilt, Minimal, Terminal, Briefpapier, Brutalistisch, Polarlicht, Pixel und Blaupause. Standard, Geteilt, Minimal und Briefpapier folgen dem hellen oder dunklen Modus des Besuchers, Brutalistisch ist nur hell, die übrigen nur dunkel. Eine Website kann unter „Sicherheit → Stil der Anmeldeseite“ einen eigenen Stil wählen; leer bedeutet, der globalen Einstellung zu folgen;
- **Branding**: Akzentfarbe, Hintergrundbild (Bild-URL oder Upload bis 1 MB, mit einstellbarer Abdunklung), Logo (ersetzt das Schloss-Symbol, bis 256 KB), Titel und Beschreibung (wie eingegeben angezeigt, nicht für Besucher übersetzt) sowie das Ausblenden des Gately-Zeichens in der Fußzeile. Das Branding gilt für alle Stile;
- **Eigenes CSS**: wird nach dem gewählten Stil angefügt, höchstens 32 KB. Die Seitenstruktur ist bei allen Stilen gleich; gängige Klassennamen sind `body.skin-<Stil>`, `.bg`, `.card`, `.icon`, `.fields`, `.btn.primary`, `.btn.ghost`, `.otp`, `.modal` und `.foot`. `<` im CSS wird maskiert, sodass keine Tags oder Skripte eingefügt werden können. Externe Bilder und Schriften aus dem CSS lädt der Browser des Besuchers direkt und gibt dabei dessen IP an diesen Server preis; besser sind data-URLs oder Adressen derselben Website;
- Die Vorschau rechts wechselt zwischen Anmeldung, Zwei-Schritt-Verifizierung und fehlgeschlagener Anmeldung, zwischen hell und dunkel sowie einer Telefongröße und führt keine Skripte aus. Nach dem Speichern gilt das Erscheinungsbild sofort für alle Websites mit Web-Authentifizierung; Anmeldelogik und Ratenbegrenzung sind bei allen Stilen gleich.

## Zugriffskontrolle

### IP-Allowlist und -Blocklist

„IP-Zugriffskontrolle“ auf der Seite „Sicherheit“ der Site kann aus, Allowlist oder Blocklist sein. Die Liste nimmt je Zeile eine IP oder ein Subnetz auf (etwa `192.168.1.0/24`); zusätzlich lassen sich abonnierte IP-Listen einbinden.

Die „Vorrangige Sperrliste“ (`ipDenyList` / `ipDenySets`) auf der Seite „Sicherheit“ der Site arbeitet unabhängig vom Zugriffsmodus: Eine passende Quelle wird immer abgelehnt, noch vor Zulassungs- und Sperrliste, und Pfadregeln können das nicht überschreiben; eine Adresse, die auch in der Zulassungsliste steht, wird ebenfalls abgelehnt. Für „erst sperren, dann zulassen“ trägt man eine abonnierte Liste bösartiger IPs in die vorrangige Sperrliste ein und lässt eigene Subnetze über die Zulassungsliste durch.

### Bei Ablehnung

**Bei Ablehnung** im Tab Sicherheit der Site legt fest, wie Anfragen behandelt werden, die durch eine Sperre, die IP-Zugriffskontrolle (einschließlich Pfadregeln) oder den Länderfilter abgelehnt werden: standardmäßig **403 zurückgeben**; **Verbindung schließen** sendet nichts und bricht die Anfrage ab, protokolliert als 444, wie bei einer Site vom Typ Verbindung schließen. Zusammen mit einer Allowlist kommen eigene IPs durch, alle anderen werden abgewiesen. Ratenbegrenzung (429) und WAF-Blockaden bleiben unverändert.

Die Standardseite lässt sich genauso einrichten: Typ **Reverse-Proxy** mit Backend wählen, unter IP-Zugriffskontrolle eine Zulassungs- oder Sperrliste festlegen (die unten beschriebenen abonnierten IP-Listen sind möglich) und **Bei Ablehnung** auf **Verbindung schließen** setzen. Anfragen, die in der Zulassungsliste stehen bzw. nicht in der Sperrliste, gehen an das Backend, alle anderen werden abgebrochen; eine aktualisierte abonnierte Liste wirkt sofort. Der Seitentyp „Verbindung schließen“ hat kein Backend und bricht jede Anfrage ab.

Das Schließen der Verbindung, ob als Site-Typ oder als Ablehnungsaktion, hält nur die HTTP-Antwort zurück und verbirgt nicht, dass der Dienst läuft:

- der TCP-Handshake ist abgeschlossen, der Client weiß also, dass der Port lauscht;
- HTTP/1.x schließt die Verbindung, HTTP/2 und HTTP/3 setzen nur die Anfrage zurück und halten die Verbindung zur Wiederverwendung offen;
- bei HTTPS scheitern Domains ohne Zertifikat schon im TLS-Handshake; Anfragen, die die Standard-Site erreichen, haben das Zertifikat und die darin enthaltenen Domains bereits erhalten.

Damit Scanner danach nur noch Zeitüberschreitungen sehen, sperren Sie ihre Adressen im [Einbruchschutz](/de/docs/modules/guard); mit Firewall-Synchronisierung wird ihr Verkehr im Kernel verworfen.

### Klopf-Zugang und Freigabe nach Anmeldung {#knock}

Im Tab „Sicherheit“ einer Site lassen sich Regeln aus dem [Port Knocking](/de/docs/modules/knock) verwenden, auf zwei Arten:

- **Klopf-Zugang**: Nur Quelladressen mit einer gültigen Freigabe der gewählten Port-Knocking-Regel erreichen diese Site; alle anderen Anfragen werden wie unter „Bei Ablehnung“ eingestellt behandelt (403 oder Verbindung schließen), genau wie Ablehnungen der IP-Zugriffskontrolle. Freigaben entstehen durch Knock-Pakete oder durch eine Anmeldung an einem Freigabe-Eingang. Optional „LAN-Adressen brauchen keine Freigabe“: Private und Link-Local-Adressen werden direkt durchgelassen (Loopback ausgenommen). Ist die Option aktiv, lassen sich zusätzlich „Zusätzliche LAN-Bereiche“ eintragen, etwa `100.64.0.0/10` für Besucher über Tailscale, NetBird oder ein ähnliches Overlay-Netz (Kernel-Interface-Modus); diese Adressen brauchen dann, wie die Adressen unter „Globale Einstellungen → LAN-Bereiche“, ebenfalls keine Freigabe. Bei Carrier-Grade-NAT können auch andere Kunden desselben Providers 100.64.0.0/10 nutzen, tragen Sie daher nur die tatsächlich vom Overlay genutzten Bereiche ein. Der Zugang entscheidet nur, wer sich mit der Site verbinden kann; die Anmeldung der Site und der Anwendung gilt weiterhin. Andere Personen hinter derselben öffentlichen IP können sich ebenfalls verbinden und müssen sich trotzdem anmelden. Setzen Sie „Bei Ablehnung“ am besten auf „Verbindung schließen“, damit nicht freigegebene Besucher und Scanner diese Site nicht sehen;
- **Nach Anmeldung freigeben** (`knockGrant`): Diese Site dient als Freigabe-Eingang. Hat ein Besucher die Basic- oder Web-Authentifizierung dieser Site bestanden, erhält seine Quell-IP eine Freigabe der gewählten Port-Knocking-Regel; Sites, Portweiterleitungen, Protokollrouting und andere Eingänge mit dieser Regel lassen die IP sofort durch. Die Freigabedauer beträgt standardmäßig 360 Minuten (5 Minuten bis 7 Tage); IPv4 wird als Einzeladresse freigegeben, IPv6 standardmäßig das zugehörige /64 (deckt wechselnde temporäre Adressen ab, einstellbar von /48 bis /128). Ruft ein angemeldeter Besucher diese Site weiter auf, verlängert sich die Freigabe automatisch. Die Standard-Site kann kein Freigabe-Eingang sein, und ein Freigabe-Eingang kann keinen Klopf-Zugang über dieselbe Regel verlangen (sonst könnten sich noch nicht freigegebene Besucher nicht anmelden).

Die Freigabeseite `https://eingangs-domain/__gately_knock` (Anmeldung erforderlich) zeigt die freigegebenen Adressen mit Ablaufzeit; dort lassen sich das aktuelle Netz oder alle Freigaben widerrufen. Auf dem Handy meldet sich der Browser oft über IPv6 an, während die App über IPv4 verbindet: Tragen Sie unter „Dual-Stack-Prüfung“ zwei Domains dieser Site ein, eine nur mit IPv4 (nur A-Eintrag) und eine nur mit IPv6 (nur AAAA-Eintrag); beide müssen zu dieser Site hinzugefügt und vom Zertifikat abgedeckt sein. Die Freigabeseite ruft dann jede einmal über einen signierten Einmal-Link auf und gibt auch die andere Adressfamilie frei.

Freigaben werden in diesen Fällen automatisch widerrufen:

- Abmeldung an der Eingangs-Site: widerruft das aktuelle Netz;
- der Benutzer wird gelöscht oder sein Passwort geändert, oder eine Identität der Drittanbieter-Anmeldung wird aus der Zulassungsliste entfernt;
- die Eingangs-Site wird deaktiviert oder ist kein Freigabe-Eingang mehr; per „Anmeldung an der Verwaltung überspringt Authentifizierung“ erhaltene Freigaben von Administratoren werden widerrufen, sobald die Eingangs-Site diese Option abschaltet;
- die Port-Knocking-Regel wird deaktiviert oder gelöscht. Ändern einer aktiven Regel (Name, Ports usw.) widerruft nur die per Knock-Paket erhaltenen Freigaben; per Web-Anmeldung erhaltene bleiben bestehen.

Hinweise:

- Loopback-, interne, Link-Local- und Carrier-Grade-NAT-Adressen (100.64.0.0/10, genutzt von Tailscale und NetBird) werden nie freigegeben: Über solche Tunnel erscheinen alle Besucher mit derselben Adresse, eine Freigabe würde also alle durchlassen. Die Freigabeseite nennt den Grund: LAN-Adressen (auch die unter „Globale Einstellungen → LAN-Bereiche“) brauchen keine Freigabe, und Sites mit Klopf-Zugang und aktivem „LAN-Adressen brauchen keine Freigabe“ sind direkt erreichbar; bei einer 100.64.0.0/10-Adresse außerhalb der LAN-Bereiche wird der Administrator aufgefordert, die Overlay-Bereiche zu den LAN-Bereichen hinzuzufügen;
- Steht ein CDN oder Reverse Proxy vor Gately, muss ein [vertrauenswürdiger Proxy](#real-ip) eingerichtet sein, damit die echte Besucher-IP ermittelt wird; sonst wird die Adresse des Proxys freigegeben;
- Läuft Gately in einem Docker-Bridge-Netz, erscheinen externe Besucher womöglich mit der Bridge-Adresse (172.x); dann lässt „LAN-Adressen brauchen keine Freigabe“ alle durch. Dasselbe gilt bei Weiterleitung über frp, Tunnel u. Ä. ohne Übergabe der echten IP;
- Jeder Benutzer hält pro Regel höchstens 16 Freigaben gleichzeitig; darüber hinaus wird die am frühesten ablaufende ersetzt;
- Freigaben liegen im Arbeitsspeicher; nach einem Neustart von Gately muss die Freigabeseite erneut geöffnet (oder eine beliebige authentifizierte Seite der Eingangs-Site aufgerufen) werden.

Ist bei der Port-Knocking-Regel die Firewall-Blockierung aktiv, werden per Web-Anmeldung erhaltene Freigaben auch in die Freigabemenge der System-Firewall geschrieben, sodass sich nach der Anmeldung etwa ein geschützter SSH-Port direkt erreichen lässt, siehe [Port Knocking](/de/docs/modules/knock#web-grant).

### Abonnierte IP-Listen

Legen Sie Listen unter „Globale Einstellungen → Abonnierte IP-Listen“ an: Geben Sie die URL und das Aktualisierungsintervall an (standardmäßig 24 Stunden). Ist die Download-Adresse (etwa GitHub) direkt nicht erreichbar, wählen Sie unter „Download-Proxy“ den globalen Update-Proxy oder tragen eine Proxy-Adresse ein. Gately lädt die Liste regelmäßig herunter und speichert sie im Konfigurationsverzeichnis, sodass sie nach einem Neustart auch ohne Internetverbindung verfügbar ist. Der Inhalt enthält je Zeile eine IP, ein CIDR oder einen Bereich `Start-Ende`; alles nach `#`, `;` oder `//` gilt als Kommentar. IP-Bereiche chinesischer Provinzen und Städte liefert etwa [metowolf/iplist](https://github.com/metowolf/iplist), zum Beispiel `https://metowolf.github.io/iplist/data/cncity/440000.txt` (Provinz Guangdong).

- Allowlist und Blocklist von Sites und Pfadregeln können mehrere Listen verwenden; sie werden zusammen mit den manuell eingetragenen Bereichen geprüft, ein Treffer in einem beliebigen Eintrag genügt;
- Lässt sich der heruntergeladene Inhalt nicht lesen (etwa weil eine Fehlerseite zurückkam), bleibt die vorherige Liste erhalten, der Grund wird an der Liste angezeigt und nach einer Stunde erneut versucht;
- Bis eine Liste erfolgreich heruntergeladen ist, gilt sie als leer: Eine Allowlist verweigert dann den Zugriff, eine Blocklist sperrt nichts zusätzlich;
- Wird eine noch verwendete Liste deaktiviert, verweigern die Allowlists, die sie verwenden, alle Quellen, und die Blocklists, die sie verwenden, sperren keine Quelle mehr;
- Das Löschen einer verwendeten Liste wird abgelehnt.

### Pfadregeln

Überschreiben Sie unter „Pfadregeln“ auf der Seite „Sicherheit“ die Authentifizierungs- und IP-Einstellungen der Site nach Pfadpräfix:

| Feld | Werte |
| --- | --- |
| `prefix` | Ein Pfadpräfix, das mit `/` beginnt, etwa `/admin` |
| `auth` | Von der Site erben (leer), `off` (keine Authentifizierung), `on` (Authentifizierung erforderlich) |
| `ipMode` / `ipList` | Von der Site erben (leer), `whitelist` oder `blacklist`, mit einer Liste von IPs oder Subnetzen |

Zuordnungsregeln:

- Das längste Präfix gewinnt;
- Die Zuordnung folgt den Grenzen von Pfadsegmenten: `/admin` trifft `/admin` und `/admin/x`, aber nicht `/administrator`;
- Der Anfragepfad wird zuerst normalisiert (`.`, `..` und doppelte Schrägstriche werden entfernt) und dann abgeglichen, daher wird `/public/../admin` als `/admin` behandelt;
- Für dasselbe Präfix lässt sich nur eine Regel konfigurieren.

Die Option „Authentifizierungsbereich“ (`authOptional`): Ist sie angekreuzt, gilt die Authentifizierung nur für Pfade, die in den Regeln als „Erforderlich“ markiert sind, alle anderen Pfade sind öffentlich. Für diese Option muss zuerst die Basic- oder Web-Authentifizierung aktiviert sein.

Die Option „Anmeldung an der Verwaltung überspringt Authentifizierung“ (`adminPass`): Wenn aktiviert, müssen sich bei der Gately-Verwaltung angemeldete Administratoren auf dieser Website (Basic- oder Web-Authentifizierung) nicht mehr authentifizieren. Voraussetzung ist eine Single-Sign-On-Domain in den [geteilten Benutzern](#shared-users) und das Öffnen der Verwaltung per HTTPS über eine Website dieser Domain (direkter Aufruf per IP und Port oder über HTTP erzeugt keinen Nachweis): Besucht der Administrator die Verwaltung, schreibt die Website einen `gately_admin`-Nachweis in die Single-Sign-On-Domain. Er gilt nur für die Website-Authentifizierung, wird nicht an Backend-Anwendungen weitergeleitet und kann keine Verwaltungs-APIs aufrufen. Der Nachweis ist an diese Verwaltungssitzung gebunden und verliert sofort seine Gültigkeit bei Abmeldung, Abmeldung auf allen Geräten, Passwortänderung oder Sitzungsablauf; Nur-Lese-Konten erhalten keinen. Die Besucheridentität wird als `gately:Benutzername` erfasst, die eigenen Konten der Website funktionieren weiterhin.

Bei mehreren Single-Sign-on-Domains wird das Credential nur in die Domain der Site geschrieben, über die der Administrator die Verwaltung geöffnet hat; damit auch Sites einer anderen Domain keine Authentifizierung verlangen, die Verwaltung einmal über eine Site dieser Domain öffnen. Sites außerhalb aller Single-Sign-on-Domains (etwa Verwaltung auf `vanjay.cn`, Site auf `thevast.uk`, nur `vanjay.cn` eingetragen) sind von der Option nicht betroffen und behalten ihre eigene Authentifizierung.

Die Option „Angemeldeten Benutzern vertrauen“ (`trustAuthUsers`): Ist sie angekreuzt, umgehen Besucher, die von der Gately-Authentifizierung dieser Site authentifiziert wurden, die WAF, und ihre Anfragen werden von der Web-Pfadsondierung des Einbruchschutzes nicht gezählt. Gedacht für WAF-, 404- oder Köderpfad-Regeln, die eigene Benutzer fälschlich blockieren. Es zählen nur von Gately ausgestellte Zugangsdaten: Sitzungen der Web-Authentifizierung und Drittanbieter-Anmeldung, Single Sign-on gemeinsamer Benutzer, bei aktivierter Option „Anmeldung an der Verwaltung überspringt Authentifizierung“ an der Verwaltung angemeldete Administratoren (Brückenzugangsdaten) und Basic-Authentifizierung (Basic-Zugangsdaten gelten erst nach der ersten erfolgreichen Prüfung als vertrauenswürdig und verlieren das Vertrauen sofort, wenn das Passwort geändert oder der Benutzer gelöscht wird); Weiterleitungs-Authentifizierung und Freigabelinks zählen nicht. Bei der Drittanbieter-Anmeldung gelten nur Identitäten als vertrauenswürdig, die die Erlaubnisliste einzeln aufführt (abgeglichen mit dem Konto oder einem seiner Aliasse, etwa der numerischen GitHub-ID oder dem OIDC-sub); Identitäten, die über einen Platzhalter wie `github:*` erlaubt sind, melden sich normal an und nutzen die Site, ihre Anfragen laufen aber weiterhin durch die WAF und die Pfadsondierung, denn ein Platzhalter lässt jeden zu, der bei diesem Anbieter ein Konto anlegen kann. Gesperrte Adressen, IP- und Länder-Zugriffskontrolle sowie Ratenbegrenzung gelten weiterhin, fehlgeschlagene Anmeldungen werden weiterhin gezählt. Für diese Option muss zuerst die Basic- oder Web-Authentifizierung aktiviert sein; Anfragen angemeldeter Benutzer sind danach nicht mehr durch die WAF geschützt – nur aktivieren, wenn die Benutzer vertrauenswürdig sind.

Bei zweistufigem Gately (ein äußeres Gately, etwa auf einem VPS, betreibt nur die WAF und den Reverse Proxy, ein inneres Gately übernimmt die Anmeldung) kann die äußere Instanz die von der inneren ausgestellten Sitzungen nicht prüfen; verwenden Sie stattdessen die Auth-Markierung: Tragen Sie in den globalen Einstellungen des Webdienstes beider denselben „Auth-Markierungsschlüssel“ ein (mindestens 16 Zeichen; „Erzeugen“ klicken und auf die andere Seite kopieren), aktivieren Sie auf der inneren Site „Angemeldeten Benutzern vertrauen“ und kreuzen Sie auf der äußeren Reverse-Proxy-Site „Gately-Anmelde-Cookies weiterleiten“ und „Auth-Markierung des Backends vertrauen“ an (`trustBackendAuth`, verfügbar, wenn die Site selbst keine Authentifizierung nutzt). Für vertrauenswürdige angemeldete Benutzer gibt die innere Instanz im Antwort-Header `X-Gately-Auth` eine signierte Markierung zurück, die an einen Hash der von der Anfrage verwendeten Zugangsdaten (Sitzungs-Cookie oder Authorization-Header) gebunden ist, 5 Minuten gilt und mit jeder Antwort erneuert wird. Sobald die äußere Instanz die Signatur geprüft und bestätigt hat, dass die Markierung an die Zugangsdaten der aktuellen Anfrage gebunden ist, umgehen spätere Anfragen mit diesen Zugangsdaten die äußere WAF und zählen nicht zur Pfadsondierung. Die erste Anfrage mit bestimmten Zugangsdaten durchläuft weiterhin die äußere WAF (die WAF prüft die Anfrage, bevor sie an das Backend geht). Ein Gately mit konfiguriertem Schlüssel entfernt gleichnamige Header von Backend-Anwendungen, und die Markierung wird nie an den Besucher zurückgegeben; eine abgefangene oder aus einem Cache wiedergegebene Markierung kann keine anderen Zugangsdaten durchlassen. Wird der Schlüssel geändert oder geleert, endet die bisherige Freigabe der äußeren Instanz sofort; nach dem Ende einer inneren Sitzung kann die äußere Instanz die WAF für diese Zugangsdaten noch bis zu 5 Minuten überspringen, die Anfrage selbst wird aber von der inneren Authentifizierung abgewiesen.

### Temporäre Freigabelinks

Ist die Basic- oder Web-Authentifizierung aktiviert, können Sie für eine Site Freigabelinks erstellen, damit Besucher ohne Konto zugreifen können:

| Feld | Beschreibung |
| --- | --- |
| Name | Eine Bezeichnung, etwa „Für Alice“ |
| Ablauf | Leer lassen für keinen Ablauf |
| Nutzungen `maxUses` | Maximale Anzahl, wie oft der Link eingelöst werden kann; 0 bedeutet unbegrenzt. Der Zähler wird nach einem Neustart zurückgesetzt |
| Pfadbeschränkung `pathPrefix` | Ist das Feld nicht leer, kann der Link nur auf Pfade unter diesem Präfix zugreifen; es muss mit `/` beginnen |

Ein Besucher ruft `https://domain/beliebiger-pfad?_gs=token` auf, um eine Sitzung einzulösen. Nach erfolgreicher Einlösung setzt der Server ein Cookie für den anmeldefreien Zugang und leitet auf die Adresse ohne den Parameter `_gs` weiter. Die Sitzung gilt höchstens 24 Stunden und nie über den Ablauf des Links hinaus. Ein ungültiges Token wird wie ein normaler Besuch behandelt und verrät den Grund des Fehlschlags nicht. Bereits ausgestellte Sitzungen werden sofort ungültig, sobald der Link gelöscht wird. Das Token wird nach dem Speichern erzeugt (mindestens 16 Zeichen), und der vollständige Link lässt sich in der Oberfläche kopieren.

### Ratenbegrenzung bei Authentifizierungsfehlern und automatische Sperre

- Nach 10 fehlgeschlagenen Authentifizierungen von derselben Quell-IP innerhalb von 15 Minuten werden weitere Versuche eine Zeit lang abgelehnt;
- Tragen Sie unter „Globale Einstellungen → Automatische Sperre → Sperre bei Authentifizierungsfehlern“ eine Anzahl Minuten ein (0 bis 43200); die Quell-IP wird gesperrt, wenn sie 10 Fehlschläge erreicht. 0 bedeutet keine Sperre, nur Ratenbegrenzung;
- Löst eine automatische Sperre aus, wird ein Ereignis `AuthBanned` veröffentlicht, das sich über die [Benachrichtigungszentrale](/de/docs/modules/notify) versenden lässt;
- IPv6-Adressen werden pro /64-Subnetz gezählt und gesperrt.

### Sperrliste

Die Sperrliste in den „Globalen Einstellungen“ zeigt die aktuell gesperrten IPs, den Grund (wiederholte Authentifizierungsfehler oder manuelle Sperre) und den Ablaufzeitpunkt, und jeder Eintrag lässt sich mit „Entsperren“ aufheben. Sie können auch manuell sperren: Geben Sie eine IP und eine Anzahl Stunden ein (1 bis 720, also höchstens 30 Tage); die API verwendet standardmäßig 24 Stunden. Loopback-Adressen und Adressen innerhalb der vertrauenswürdigen Proxys lassen sich nicht manuell sperren; den Grund nennt **Trennen und sperren** weiter unten. Mit **Dauerhaft** gilt die Sperre ohne Ablauf (in der API seconds -1).

Die Sperrliste wird mit dem [Einbruchschutz](/de/docs/modules/guard) geteilt: Ist dieses Modul eingeschaltet, zeigt dieser Abschnitt nur die Anzahl der Sperren und verweist zur Verwaltung auf dessen Seite. Sperren gelten auch für Portweiterleitung, STUN und andere Dienste und werden bei aktiver Firewall-Synchronisierung in der System-Firewall verworfen; mit „LAN-Adressen ignorieren“ werden LAN-Adressen nie automatisch gesperrt.

### GeoIP-Länderfilter

Der „Länderfilter“ einer Site hat drei Modi: aus, nur erlauben und verweigern. Geben Sie zweistellige ISO-Ländercodes kommagetrennt ein, etwa `CN, HK, US`. Bei Aktivierung ist mindestens ein Land erforderlich.

- Die Filterung hängt von einer GeoIP-Datenbank ab, die Sie zuerst unter „Globale Einstellungen → GeoIP-Datenbank“ importieren müssen: Laden Sie eine `.mmdb`-Datei hoch (auch als `.mmdb.gz` oder als `.tar.gz`-Archiv von MaxMind) oder geben Sie eine Download-URL ein („Download-Proxy“ verwendet standardmäßig den globalen Update-Proxy und verbindet direkt, solange keiner gesetzt ist). MaxMind GeoLite2, DB-IP und andere Länder- oder Städte-Datenbanken werden unterstützt; die Upload-Grenze beträgt 257 MB, entpackt darf die Datenbank bis zu 256 MB groß sein;
- Ist keine Datenbank geladen, hat die Filterung keine Wirkung (alle Besucher passieren) und die Oberfläche zeigt einen Hinweis;
- Adressen privater Netze sind immer erlaubt, einschließlich des Carrier-Grade-NAT-Bereichs 100.64.0.0/10, den Tailscale, NetBird, Cloudflare WARP und ähnliche Overlay-Netze nutzen;
- Im Modus „Verweigern“ werden Adressen erlaubt, deren Land sich in der Datenbank nicht finden lässt.

### IP-Standort {#ip-geo}

Mit importierter GeoIP-Datenbank zeigt die Verwaltungsoberfläche überall, wo IP-Adressen aufgelistet werden, deren Standort: Besucherprüfung, häufigste Quell-IPs in der Site-Statistik, aktive Verbindungen, Sperrlisten (auch im Einbruchschutz), Modulprotokolle, aktive IPs in der Netzwerktopologie (bei aktivierter Maskierung ausgeblendet), Betriebsprüfung und per Port-Knocking freigegebene Adressen.

- Eine Länderdatenbank zeigt nur das Land, eine Städtedatenbank (z. B. DB-IP City Lite oder MaxMind GeoLite2-City) zusätzlich Region und Stadt. Namen folgen der Oberflächensprache; fehlt diese in der Datenbank, wird Englisch verwendet. Die DB-IP-Städtedatenbank enthält nur englische Namen; in der chinesischen Oberfläche werden Provinzen und Städte (sowie häufige Bezirke und Straßen) in Festlandchina, Hongkong, Macau und Taiwan über eine eingebaute Tabelle auf Chinesisch angezeigt, Namen außerhalb der Tabelle bleiben englisch;
- Private und lokale Adressen werden ohne Datenbank als „LAN“ markiert, in Protokollen nicht;
- Abfragen nutzen ausschließlich die auf diesem Gerät importierte Datenbank, Besucheradressen gehen an keinen Dritten;
- Abschalten unter „Globale Einstellungen → IP-Standort anzeigen“; die Einstellung gilt nur für den aktuellen Browser;
- Region und Stadt stammen aus öffentlichen Adressdatenbanken. IPv6- und Mobilfunkadressen werden oft dem Registrierungsort des Providers zugeordnet, betrachten Sie sie daher als Anhaltspunkt.

## Backends pro Pfad

Leiten Sie bei einer Reverse-Proxy-Site Anfragen unter einem Pfadpräfix an andere Backends weiter, wie nginx `location /api/ { proxy_pass ...; }`. Fügen Sie sie unter „Backends pro Pfad“ auf der Seite „Allgemein“ des Site-Editors hinzu.

| Feld | Beschreibung |
| --- | --- |
| `prefix` | Ein Pfadpräfix wie `/api/`. Die Zuordnung folgt den Grenzen von Pfadsegmenten: `/api` und `/api/` treffen beide `/api` und `/api/x`, aber nicht `/apix` |
| `targets` | Die Backends für diesen Pfad, in derselben Schreibweise wie die Backends der Site. Ist das Feld leer, werden die Backends der Site verwendet und nur die folgenden Header hinzugefügt |
| `requestHeaders` | Für diesen Pfad hinzugefügte Request-Header, je Zeile ein `Key: Value`. Sie werden nach den Headern der Site angewendet, und ein Header mit gleichem Namen überschreibt den der Site |
| `stripPrefix` | Wenn aktiv, wird das Pfadpräfix vor dem Weiterleiten entfernt: `/api/zyqd/abc` erreicht das Backend als `/abc`, wie bei nginx `proxy_pass http://backend/;`. Ein Pfad in der Backend-Adresse wird vor den verbleibenden Pfad gesetzt; die Query bleibt erhalten. Standardmäßig aus |
| `upstreamH2c` | Legt fest, ob dieser Pfad http://-Backends über HTTP/2 im Klartext (h2c) anspricht: nicht gesetzt übernimmt die Einstellung der Site, `true` schaltet ein, `false` aus. Liefert eine Domain Webseiten und gRPC (z. B. NetBird), bleibt die Site-Einstellung aus und nur die gRPC-Pfade erhalten `true`. Ein Pfad, der das Site-Backend nutzt und nur h2c ändert, bekommt eigene Verbindungen zu demselben Backend |

- Das längste Präfix gewinnt. Standardmäßig wird der Pfad unverändert weitergeleitet; mit `stripPrefix` wird das Präfix zuvor entfernt (der Pfad wird für `//`, `.` und `..` normalisiert, bevor das Präfix entfernt wird, Punktsegmente können das Präfix also nicht umgehen);
- Beim nginx-Import wird ein `proxy_pass` mit URI wie `location /api/ { proxy_pass http://backend/; }` zu einer Regel mit aktivem `stripPrefix`; ist der URI gleich dem Präfix oder fehlt er, bleibt der Pfad unverändert;
- Die übrigen Einstellungen der Site, etwa die Host-Option, Zertifikatsprüfung, Forwarded-Header, das PROXY-Protokoll, die Lastverteilungsstrategie und Health-Checks, gelten für jedes Pfad-Backend;
- Kompression, Ratenbegrenzung, Cache und Umschreibungen gelten für die ganze Site.

## Nach Benutzer verteilen {#user-routes}

Leiten Sie bei einer Reverse-Proxy-Site die Anfragen jedes angemeldeten Benutzers an eigene Backends weiter, wie nginx `map $remote_user $backend`. Die Site braucht dafür zuerst Basic-Authentifizierung, Web-Authentifizierung oder Forward-Auth. Fügen Sie dann unter „Nach Benutzer verteilen“ auf der Seite „Sicherheit“ des Site-Editors Regeln hinzu: Jede Regel nennt eine Gruppe von Benutzern und deren Backends, in derselben Schreibweise wie die Backends der Site.

Auch Sites vom Typ Weiterleitung, statische Dateien, Navigationspanel und fester Text können nach Benutzer weiterleiten: Benutzer, die einer Regel entsprechen, gehen per Reverse Proxy an deren Backends; nicht aufgeführte Benutzer und nicht angemeldete Besucher auf öffentlichen Pfaden erhalten die normale Antwort des Site-Typs. So gelangen etwa Administratoren zum Admin-Backend, während andere angemeldete Benutzer auf eine Hilfeseite weitergeleitet werden oder einen festen Text „kein Zugriff“ sehen. Die Backend-Optionen im Tab „Allgemein“ sowie Lastverteilung, Backend-Timeouts und Health Checks im Tab „Datenverkehr“ gelten dann für die benutzerspezifischen Backends; der Antwort-Cache bleibt Reverse-Proxy-Sites vorbehalten. Sites, die die Verbindung trennen, durchlaufen keine Authentifizierung und können nicht nach Benutzer weiterleiten.

Benutzer werden über diese Kennungen zugeordnet:

- den Benutzernamen eines Site-Benutzers oder [gemeinsamen Benutzers](#shared-users);
- bei Anmeldung über Drittanbieter `Anbieter-key:ID`, zum Beispiel `github:octocat`; auch die anderen Kennungen dieser Identität passen;
- bei Forward-Auth den `Remote-User`, der aus der Antwort des Authentifizierungsdienstes übernommen wird.

Verteilung:

- Nicht aufgeführte Benutzer sowie nicht angemeldete Besucher auf öffentlichen Pfaden (Pfaden ohne Authentifizierung) nutzen die Backends der Site. Ein bereits per Web-Authentifizierung angemeldeter Besucher wird auch auf öffentlichen Pfaden nach seiner Identität verteilt, sodass die Seiten derselben Anwendung beim selben Backend landen;
- Backends pro Pfad mit eigenen Backends (siehe vorigen Abschnitt) haben Vorrang; Pfadregeln, die nur Header hinzufügen, nutzen die Backends des Benutzers;
- Bei eingeschaltetem In-Memory-Antwortcache enthält der Cache-Schlüssel die gewählte Benutzerroute und, wenn [Identität weitergeben](#identity-headers) eingerichtet ist, auch die an das Backend übergebene Identität, sodass Antworten verschiedener Backends oder Benutzer getrennt bleiben.

Beim Speichern wird geprüft, dass die Site eine Authentifizierung aktiviert hat, jede Regel mindestens einen Benutzer und gültige Backends enthält und kein Benutzer in zwei Regeln vorkommt. In der Site-Liste zeigt eine Site mit Benutzerrouten ein Tag mit der Anzahl der Regeln.

### Identität weitergeben {#identity-headers}

„Identität weitergeben“ übergibt die Identität des angemeldeten Benutzers in Request-Headern an das Backend, für Apps, die Benutzer per Header erkennen; Firefly III etwa erkennt Konten an `Remote-Email`. Jede Zeile wählt ein Feld und einen Header-Namen:

| Feld | Üblicher Header | Quelle |
|---|---|---|
| Benutzername | `Remote-User` | Der Name des Site-Benutzers oder gemeinsamen Benutzers; `Anbieterschlüssel:ID` bei Drittanbieter-Anmeldung; `Remote-User` bei Forward-Auth |
| E-Mail | `Remote-Email` | Die E-Mail des gemeinsamen Benutzers oder das von der Forward-Auth zurückkopierte `Remote-Email` |
| Anzeigename | `Remote-Name` | Der Anzeigename des gemeinsamen Benutzers oder das von der Forward-Auth zurückkopierte `Remote-Name` |
| Gruppen | `Remote-Groups` | Die Gruppen des gemeinsamen Benutzers (durch Kommas getrennt) oder das von der Forward-Auth zurückkopierte `Remote-Groups` |

- „Übliche Remote-*-Header hinzufügen“ ergänzt auf einmal die Zeilen aus der Tabelle für die Felder, die die aktuelle Anmeldeart liefert;
- E-Mail, Anzeigename und Gruppen lassen sich nur bei Sites mit [gemeinsamen Benutzern](#shared-users) oder Forward-Auth wählen; Site-Benutzer und Drittanbieter-Anmeldung haben nur einen Benutzernamen. Ändern sich die Angaben eines gemeinsamen Benutzers, übergeben angemeldete Sitzungen sofort die neuen Werte; ein Site-Benutzer mit demselben Namen wie ein gemeinsamer Benutzer übergibt bei Anmeldung mit dem Site-Benutzer-Passwort nur den Benutzernamen;
- Forward-Auth vertraut nur den Headern, die sie zurückkopiert: Stehen `Remote-Email` und Co. nicht in der Kopierliste, werden dieselben Header vom Besucher nie als Identität übernommen; liefert der Authentifizierungsdienst kein `Remote-User`, wird auch nichts anderes übergeben;
- Dieselben Header vom Besucher werden immer entfernt, auch in Schreibweisen mit Unterstrich statt Bindestrich (etwa `Remote_Email`), und lassen sich daher nicht fälschen; nicht angemeldete Besucher und Zugriffe über einen Freigabelink erhalten keinerlei Identität, und ein Header wird nicht gesendet, wenn sein Wert leer ist;
- Beim Speichern wird geprüft, dass Header-Namen gültig und eindeutig sind (ohne Groß-/Kleinschreibung, `-` und `_` gelten als gleich), keine Header sind, die Weiterleitung oder Authentifizierung beeinflussen, etwa `Host`, `Cookie`, `Authorization` oder `X-Forwarded-For`, und nicht mit den Request-Headern der Site oder einer Pfadregel übereinstimmen, die das Anmeldeergebnis überschreiben würden; höchstens 16 Zeilen;
- „Benutzernamen weitergeben“ aus früheren Versionen erscheint beim Bearbeiten der Site als Benutzernamen-Zeile und wird beim Speichern in diese Liste übernommen.

## Erweiterungen für den Reverse Proxy

Diese Optionen finden Sie auf der Seite „Traffic“ des Site-Editors.

### Backends, Gewichtung und Backup

Die Backend-Liste nimmt je Zeile eine Adresse auf, optional gefolgt von Parametern:

```text
http://10.0.0.2:8080 weight=3
http://10.0.0.3:8080 backup
```

- `weight=N`: Gewichtung, eine ganze Zahl von 1 bis 100, Standard 1;
- `backup`: ein Standby-Backend, das nur verwendet wird, wenn alle Nicht-Backup-Backends nicht verfügbar sind. Sind alle Backends nicht verfügbar, werden alle Nicht-Backup-Backends erneut versucht.
- Ist ein Backend nicht erreichbar (Verbindung abgelehnt, nicht erreichbar oder Verbindungs-Timeout), wird dieselbe Anfrage sofort beim nächsten Backend wiederholt, zuerst bei anderen primären Backends, dann bei Backups, mit höchstens 3 Backends. Die Anfrage ist zu diesem Zeitpunkt noch nicht gesendet, daher ist auch das erneute Senden von POST und ähnlichen Anfragen sicher. Fehler nach dem Verbindungsaufbau werden nicht wiederholt; das fehlgeschlagene Backend zählt weiterhin für die passive Prüfung.

### Strategie der Lastverteilung

| Option in der Oberfläche | `lbPolicy` | Beschreibung |
| --- | --- | --- |
| Round Robin (gewichtet) | Leer | Standard |
| Zufällig (gewichtet) | `random` | |
| IP-Hash (Sticky Sessions) | `ip_hash` | Dieselbe Client-IP geht immer an dasselbe Backend |
| Wenigste Verbindungen | `least_conn` | Wählt den kleinsten Wert aus Verbindungen / Gewichtung |

### Health-Checks

Der Schalter für aktive Prüfungen ist standardmäßig aus. Felder und Standardwerte nach dem Aktivieren:

| Feld | Standard | Bereich |
| --- | --- | --- |
| Modus `mode` | `http` | `http` (fragt den Prüfpfad an; ein Statuscode unter 400 gilt als gesund) oder `tcp` (testet nur die Verbindung) |
| Pfad `path` | `/` | Beginnt mit `/`, nur im http-Modus |
| Intervall `interval` | 10 Sekunden | 1 bis 3600 |
| Timeout `timeout` | 3 Sekunden | 1 bis 60 |
| Aufeinanderfolgende Fehlschläge `fails` | 3 Fehlschläge markieren es als nicht verfügbar | 1 bis 20 |
| Aufeinanderfolgende Erfolge `passes` | 2 Erfolge stellen es wieder her | 1 bis 20 |

Ist das Senden des PROXY-Protokolls an das Backend aktiviert, wechseln HTTP-Prüfungen automatisch auf TCP.

Passive Prüfungen sind immer aktiv: Bei mehreren Backends wird ein Backend nach 3 aufeinanderfolgenden Verbindungsfehlern für 30 Sekunden pausiert und danach erneut geprüft (ein einzelnes Backend ohne aktive Prüfung wird nie entfernt). Sobald aktive Prüfungen aktiviert sind, entscheiden allein die Prüfergebnisse über die Wiederherstellung. Ändert sich der Zustand eines Backends, werden die Ereignisse „Upstream ausgefallen“ und „Upstream wiederhergestellt“ veröffentlicht, die sich über die [Benachrichtigungszentrale](/de/docs/modules/notify) versenden lassen.

### Backend-Timeouts {#backend-timeouts}

Timeouts für die Verbindungen einer Reverse-Proxy-Site zu ihren Backends, in Sekunden; 0 verwendet den Standard. Pfad-Backends und Backends pro Benutzer nutzen dieselben Einstellungen.

| Feld | Standard | Bereich | Bedeutung |
| --- | --- | --- | --- |
| Verbindung `timeouts.connect` | 10 s | 1 bis 300 | Aufbau der TCP-Verbindung zum Backend |
| TLS-Handshake `timeouts.tlsHandshake` | 10 s | 1 bis 300 | Abschluss des TLS-Handshakes mit einem HTTPS-Backend |
| Antwort-Header `timeouts.responseHeader` | Keine Begrenzung | 1 bis 86400 | Warten auf die Antwort-Header des Backends, nachdem die Anfrage samt Body gesendet ist |

- Der Timeout für Antwort-Header gilt nur bis zum Eintreffen der Header; Antwort-Body, Downloads und langlebige Verbindungen wie WebSocket und SSE sind danach nicht betroffen. Bei großen Uploads beginnt die Zeit erst, wenn der Anfrage-Body vollständig gesendet ist;
- Eine Zeitüberschreitung liefert 504 (Gateway Timeout), andere Fehler wie eine abgelehnte Verbindung liefern 502. Zeitüberschreitungen zählen wie Verbindungsfehler für die passive Prüfung;
- Erhöhen Sie den Verbindungs-Timeout für Backends, die langsam starten oder über langsame Strecken erreichbar sind; setzen Sie einen Timeout für Antwort-Header, wenn ein hängendes Backend schnell einen Fehler liefern soll.

### Besucher-Timeouts {#client-timeouts}

Leerlauf-Timeouts gegenüber Besuchern, in Sekunden; 0 verwendet den Standard von 60 Sekunden (wie die Standardwerte von `client_body_timeout` und `send_timeout` in nginx). Alle Site-Typen außer Verbindung trennen können sie setzen.

| Feld | Standard | Bereich | Bedeutung |
| --- | --- | --- | --- |
| Anfrage-Body `clientTimeouts.readIdle` | 60 s | 1 bis 3600 | Längste Wartezeit für ein einzelnes Lesen des Anfrage-Bodys |
| Antwort `clientTimeouts.writeIdle` | 60 s | 1 bis 3600 | Längste Wartezeit für ein einzelnes Schreiben der Antwort |

- Gemessen wird nur ein einzelnes Lesen oder Schreiben, das hängt; laufende große Uploads und Downloads, die Wartezeit auf das Backend und langlebige Verbindungen wie WebSocket sind nicht betroffen;
- Besucher, die den Anfrage-Body extrem langsam senden oder die Antwort extrem langsam lesen (slowloris, slow read), werden getrennt und können Verbindungen nicht lange belegen;
- Ein Timeout beim Anfrage-Body liefert 408 und schließt die Verbindung, ohne für die passive Prüfung des Backends zu zählen; ein Timeout beim Schreiben schließt die Verbindung;
- Gilt für HTTP/1, HTTP/2 und HTTP/3.

### Kompression

Die Kompression lässt sich für Reverse-Proxy-, Statische-Dateien- und Fester-Text-Sites aktivieren (nicht für Weiterleitungs-Sites). Anhand von `Accept-Encoding` wird `br` bevorzugt, danach `gzip`.

- Nur textartige Inhalte werden komprimiert: `text/*`, JSON, JavaScript, XML, XHTML, RSS / Atom, WebAssembly und SVG; `text/event-stream` ist ausgenommen;
- Antworten, deren deklarierte `Content-Length` unter 256 Bytes liegt, bleiben unverändert;
- Antworten, die bereits ein `Content-Encoding` haben, bleiben unverändert; WebSocket-Upgrade-Anfragen werden direkt durchgereicht;
- Nach der Kompression werden starke ETags in schwache ETags umgewandelt.

### Ratenbegrenzung pro IP

Token-Bucket-Ratenbegrenzung pro Client-IP. Felder:

| Feld | Beschreibung |
| --- | --- |
| `rate` | Erlaubte Anfragen pro Sekunde |
| `burst` | Burst-Kapazität. Ist `rate` gesetzt und `burst` gleich 0, gilt als Standard `rate` abgerundet plus 1 |
| `maxConns` | Maximale gleichzeitige Anfragen pro IP; 0 bedeutet unbegrenzt |

Ist die Ratenbegrenzung aktiviert, muss mindestens eines von `rate` und `maxConns` gesetzt sein.

### Antwort-Cache im Arbeitsspeicher

Gilt nur für Reverse-Proxy-Sites. Der Cache liegt im Arbeitsspeicher und verdrängt nach LRU.

| Feld | Standard | Bereich |
| --- | --- | --- |
| `ttl` Standarddauer | 0 | 0 bis 30 Tage (in Sekunden). Deklariert der Upstream keine Cache-Direktive, werden 200er-Antworten so lange gecacht; 0 bedeutet, dass nur Antworten gecacht werden, die der Upstream ausdrücklich erlaubt |
| `maxMb` Cache-Kapazität | 64 | 1 bis 4096 MB |

Cache-Regeln:

- Nur GET-Anfragen werden gecacht, und die Anfrage darf weder den Header `Range` noch `Cache-Control: no-cache` enthalten;
- Anfragen mit Zugangsdaten werden nicht gecacht: ein Header aus `Authorization`, `Proxy-Authorization`, `Cookie`, `X-Api-Key`, `X-Auth-Token`, `X-Access-Token`, `X-CSRF-Token`, `X-Emby-Token`, `X-Emby-Authorization`, `X-MediaBrowser-Token`, `X-Plex-Token`, `X-Jellyfin-Token` oder ein Query-Parameter `api_key`, `X-Plex-Token`, `token`, `access_token` (Parameternamen ohne Beachtung der Groß-/Kleinschreibung);
- Ein `Cookie`-Header, der nur Gatelys eigene Anmelde-Cookies enthält, zählt nicht als Zugangsdaten und wird normal gecacht: immer beim von dieser Instanz ausgestellten Cookie `gately_admin` der Verwaltungsanmeldung (bei aktiviertem Weiterreichen der Gately-Anmelde-Cookies wird ein gleichnamiges Cookie, das diese Instanz nicht prüfen kann, an das Backend weitergereicht und zählt als Zugangsdaten), und bei Single-Sign-On `gately_sso`, von dieser Instanz ausgestellte Website-Sitzung `gately_site_*` (ein gleichnamiges, nicht von dieser Instanz ausgestelltes Cookie erreicht das Backend unverändert und zählt weiter als Zugangsdaten) und `gately_oauth_nonce` der Drittanbieter-Anmeldung, wenn die Website „Gately-Anmelde-Cookies weiterleiten“ nicht aktiviert (der Cache liegt hinter der Authentifizierung, nicht angemeldete Besucher erreichen ihn nie); jedes andere Cookie oder ein nicht lesbarer Header verhindert das Caching weiterhin;
- Anfragen, deren ursprünglicher Pfad `;`, `\`, `%2F`, `%5C` enthält (ohne Beachtung der Groß-/Kleinschreibung), werden nicht gecacht, weil das Backend solche Pfade nach der Normalisierung anders verstehen kann;
- Nur Antworten mit Status 200 werden gecacht; eine Antwort wird übersprungen, wenn sie `Set-Cookie`, `Vary: *` oder ein `Cache-Control` von `no-store` / `private` / `no-cache` enthält;
- `Vary` in der Antwort darf nur `Accept-Encoding` enthalten, bei aktiviertem CORS der Site zusätzlich `Origin`; jeder andere Header in `Vary` schließt die Antwort vom Cache aus, ebenso ein `Access-Control-Allow-Origin` des Backends außer `*`;
- Bei aktiviertem CORS der Site speichern Cache-Einträge nicht die CORS-Header, die Gately für die Herkunft des Besuchers geschrieben hat; bei einem Treffer werden sie aus dem `Origin` der aktuellen Anfrage neu erzeugt;
- `s-maxage` wird zuerst berücksichtigt, danach `max-age`;
- Ein einzelner Eintrag ist auf 4 MB und zugleich auf höchstens ein Viertel der Gesamtkapazität begrenzt;
- Ein Treffer liefert die Header `X-Cache: HIT` und `Age`, ein Fehlschlag liefert `X-Cache: MISS`;
- Der Cache-Schlüssel enthält Host, die vollständige Anfrage-URI und `Accept-Encoding`; mit [Verteilung nach Benutzer](#user-routes) zusätzlich die gewählte Benutzerroute und, wenn [Identität weitergeben](#identity-headers) eingerichtet ist, auch die an das Backend übergebene Identität.

Cache pro Pfad (`rules`, „Cache pro Pfad“ im Tab „Datenverkehr“ des Site-Editors, bis zu 200 Regeln):

| Feld | Beschreibung |
| --- | --- |
| `path` | Zu prüfender Pfad. Er beginnt mit `/`, enthält keine Leerzeichen, `?` oder `#`, keine Segmente `.` oder `..` und keine aufeinanderfolgenden `/` und ist innerhalb der Site eindeutig. Er darf kein `%` enthalten (den dekodierten Pfad eintragen, etwa `/中文/*`), und Groß-/Kleinschreibung wird unterschieden. Ohne `*` gilt er als Präfix an Segmentgrenzen: `/api` trifft `/api` und `/api/x`, `/apix` bleibt außen vor; mit `*` wird der ganze Pfad als Platzhaltermuster geprüft, und `*` steht für beliebige Zeichen einschließlich `/`, etwa `/api/products/*` oder `/static/*.js` |
| `noCache` | Eingeschaltet bedeutet „Nicht cachen“: Der Pfad liest und schreibt den Cache nicht |
| `ttl` | Cache-Dauer, 0 bis 30 Tage (in Sekunden); 0 übernimmt die Standarddauer der Site |
| `override` | Eingeschaltet bedeutet „Cache erzwingen“: `no-store`, `no-cache` und `max-age` im `Cache-Control` des Backends werden ignoriert und 200er-Antworten werden für die Cache-Dauer gecacht; meldet das Backend `private`, wird nicht gecacht; Regel oder Site brauchen eine Dauer größer als 0 |

- Die Oberfläche bietet drei Modi: „Cachen“ folgt dem `Cache-Control` des Backends und nutzt die Dauer, wenn das Backend nichts angibt; „Cache erzwingen“ entspricht `override`; „Nicht cachen“ entspricht `noCache`;
- Die spezifischere Regel gewinnt: Regeln mit mehr Zeichen ohne `*` werden zuerst geprüft, bei Gleichstand gilt die konfigurierte Reihenfolge; Pfade ohne passende Regel nutzen die Standardwerte der Site. Um nur bestimmte Pfade zu cachen, setzen Sie `/` auf „Nicht cachen“;
- Regeln prüfen den normalisierten Anfragepfad, `//api` und `/x/../api` werden also als `/api` behandelt;
- In jedem Modus werden die oben genannten Anfragen mit Zugangsdaten, Anfragen mit `;` und ähnlichen Zeichen im Pfad sowie Antworten mit `Set-Cookie`, `Vary: *` oder `Cache-Control: private` nie gecacht;
- Erzwungen gecachte Antworten teilen sich alle Besucher; nutzen Sie es nur für Inhalte, die für jeden Besucher gleich sind, etwa statische Dateien. Nutzen Sie es nicht, wenn das Backend die Anmeldung anhand der Quell-IP überspringt (etwa ohne Login im LAN), sonst würden Inhalte, die LAN-Besucher sehen, aus dem Cache an Besucher aus dem Internet ausgeliefert.

Cache ansehen und leeren: Beim Bearbeiten einer gespeicherten Site zeigt der Tab „Datenverkehr“ Anzahl der Einträge und Belegung des laufenden Caches („Aktueller Cache“), mit „Aktualisieren“ und „Alles leeren“; jede Regel kann den Cache für ihren Pfad leeren. Die zugehörige API:

- `GET /api/webservice/cache?listener=&site=` liefert `enabled`, `entries`, `bytes` und `maxBytes`; `site` ist der Site-Schlüssel, `default` für die Standard-Site; existiert die Site nicht oder läuft ihr Listener nicht, kommt 404;
- `POST /api/webservice/cache/purge` mit dem Body `{"listener", "site", "path"}`: Ein leerer `path` leert den gesamten Cache der Site, sonst nur die Einträge, deren Pfad passt, mit derselben Schreibweise und Prüfung wie der `path` einer Regel; die Antwort enthält die Zahl entfernter Einträge `removed` und den Zustand danach, 400, wenn für die Site kein Cache aktiviert ist.

### Pfad umschreiben und weiterleiten

Regeln werden der Reihe nach abgeglichen, und beim ersten Treffer endet der Abgleich.

| Feld | Beschreibung |
| --- | --- |
| `pattern` | Ein regulärer Ausdruck, der gegen den Anfragepfad abgeglichen wird, etwa `^/old/(.*)$` |
| `to` | Das Ersetzungsergebnis; mit `$1` verweisen Sie auf Gruppen |
| `redirect` | Aus für ein internes Umschreiben (der umgeschriebene Pfad wird an das Backend gesendet, und das Ziel muss mit `/` beginnen); an für eine Weiterleitung |
| `code` | Statuscode der Weiterleitung 301 / 302 / 307 / 308, Standard 302 |

Weiterleitungen behalten die ursprünglichen Query-Parameter bei. Ein Weiterleitungsziel darf `{host}` enthalten, die vom Besucher verwendete Domain. Weiterleitungsregeln laufen vor der Authentifizierung, wie nginx `location = / { return 302 ...; }`, sodass ein Pfad wie `/` Besucher weiterschicken kann, ohne dass sie sich anmelden müssen.

## Fehlerseiten {#error-pages}

Der Tab „Fehlerseiten“ im Site-Editor legt die 404- und 5xx-Seiten fest, die Besucher sehen. Standardmäßig gilt der eingebaute Gately-Stil; er lässt sich durch einen von 10 eingebauten Stilen ersetzen (Minimal, Terminal, Neon, Sternenhimmel, Zeitung, Brutalistisch, Polarlicht, Pixel, Blaupause, Statuskette) oder durch eine eigene Seite. Alle Stile passen sich Handybildschirmen an, der Text folgt der Sprache des Besucher-Browsers, und mit dem Augen-Button unten rechts auf der Karte lassen sich verschiedene Statuscodes in Desktop- und Handygröße in der Vorschau ansehen.

- Geltungsbereich: die 404- und 5xx-Seiten, die Gately für eine Site erzeugt, etwa 502, wenn das Backend nicht erreichbar ist, 404, wenn eine statische Datei fehlt, 503, wenn das Ziel einer Weiterleitung vorübergehend nicht verfügbar ist, und der Fehler, wenn der Authentifizierungsdienst der Weiterleitung nicht verfügbar ist. Hat eine statische Site eine „404-Seite“, hat sie bei fehlenden Dateien weiterhin Vorrang. Das 403 der Zugriffskontrolle und das 429 der Ratenbegrenzung bleiben unberührt.
- Standard-Site: Ihre Einstellung gilt auch für das 404, das erscheint, wenn keine Site zur angefragten Domain passt, selbst wenn die Standard-Site deaktiviert ist.
- Clients außerhalb von Browsern (`curl`, API-Aufrufe usw.) erhalten wie bisher einen Fehler als reinen Text.

### Backend-Fehler abfangen {#intercept-errors}

Eine Reverse-Proxy-Site kann „Backend-Fehler abfangen“ aktivieren, um die angegebenen Statuscodes des Backends durch die oben gewählte Seite zu ersetzen, wie `proxy_intercept_errors on` mit `error_page` in nginx. Statuscodes werden durch Kommas getrennt; Bereiche und Kurzschreibweisen sind möglich, etwa `404, 500-599` oder `5xx`, und nur 400 bis 599 sind erlaubt.

- Ersetzt werden nur Anfragen, mit denen der Browser eine Seite öffnet (`Accept` enthält `text/html`). API-, Bild- und Skriptanfragen behalten die Antwort des Backends, sodass das JSON-404 einer Single-Page-App nie durch eine Webseite ersetzt wird.
- Statuscode und Header wie `Set-Cookie` und `Retry-After` bleiben erhalten; Header, die den ursprünglichen Body beschreiben (Content-Encoding, `ETag` usw.), werden entfernt. `HEAD`-Anfragen liefern nur Header.
- Über „Optionen im Stapel“ lässt sich der Stil der Fehlerseite mehrerer Sites auf einmal ändern; die Abfang-Einstellung jeder Site bleibt unverändert.

### Eigene Seiten {#custom-error-pages}

Eigene Seiten liegen in einer Seitenbibliothek, die unter „Globale Einstellungen → Benutzerdefinierte Fehlerseiten“ oder über „Benutzerdefinierte Seiten verwalten“ im Tab „Fehlerseiten“ einer Site gepflegt wird; mehrere Sites können dieselbe Seite nutzen. Eine Seite stammt aus einer von zwei Quellen:

- Hochladen oder Einfügen: eine `.html` / `.htm`-Datei (UTF-8, bis 256 KB) auswählen oder den Code direkt einfügen. Der Inhalt wird in der Konfiguration gespeichert und bleibt bearbeitbar.
- Serverdatei: den absoluten Pfad einer `.html` / `.htm`-Datei eintragen (bei Docker ein Pfad im Container). Bei jeder Verwendung wird geprüft, ob sich die Datei geändert hat. Auch ein symbolischer Link muss auf eine HTML-Datei zeigen, und Dateien, deren Inhalt nicht nach HTML aussieht, werden abgelehnt. Wird die Datei gelöscht oder ihr Inhalt ungültig, sehen Besucher den Standardstil, und die Seite ist in der Bibliothek als nicht verfügbar markiert.

Eine Seite kann Platzhalter verwenden, die bei der Ausgabe durch die Angaben des aktuellen Fehlers ersetzt und HTML-escaped werden:

| Platzhalter | Inhalt |
| --- | --- |
| `{code}` | Statuscode, etwa 502 |
| `{status}` | Englische Statusbezeichnung, etwa Bad Gateway |
| `{title}`, `{detail}` | Titel und Beschreibung des Fehlers, in der Sprache des Besuchers |
| `{host}`, `{path}` | Angefragte Domain und angefragter Pfad |
| `{time}` | Zeitpunkt des Fehlers (UTC) |

Vor dem Speichern werden Sicherheit und Verwendbarkeit automatisch geprüft, und es wird eine Vorschau angezeigt:

- Eine Fehlerseite hat denselben Origin wie die Site. Damit sie nicht zum Stehlen von Cookies oder zum Fälschen von Aktionen missbraucht werden kann, entfernt das Speichern Skripte, Ereignisattribute wie `onclick`, `javascript:`-Links, iframes, Plugin-Objekte, Formulare, `<base>`, `<meta http-equiv>` (automatische Weiterleitungen usw.) und gefährliche Stilkonstrukte; das Prüfergebnis listet das Entfernte auf.
- Die Ausgabe trägt `Content-Security-Policy: sandbox; default-src 'none'; ...`: Die Seite läuft in einer isolierten Sandbox, sodass eingeschleuste Skripte nicht ausgeführt werden können, und es werden nur Inline-Stile sowie als `data:` eingebettete Bilder und Schriften geladen, sodass die Adresse des Besuchers nicht an Dritte gelangt. Externe Stylesheets, Bilder, Schriften und relative Adressen der Site werden nicht geladen, und die Prüfung weist darauf hin; Stile gehören in `<style>`, Bilder und Schriften werden als `data:` eingebettet.
- Das Speichern wird abgelehnt, wenn der Inhalt leer ist, nicht UTF-8 ist, die Größe überschreitet oder kein HTML ist. Ein fehlendes `viewport`, eine Kodierungsangabe außer UTF-8 oder fehlende Platzhalter führen zu einem Hinweis.

## Zugriffsstatistik und Monitoring

### Site-Statistik {#site-stats}

Klicken Sie bei einem laufenden Listener in der Site-Zeile auf „Statistik“, um das Statistikfenster zu öffnen, in dem Sie die letzte 1 Stunde, 6 Stunden oder 24 Stunden wählen können:

- Zugriffsstatistik im Minutentakt: ein Punkt pro Minute, die letzten 24 Stunden aufbewahrt, mit einer Kurve der Anfragezahl sowie 4xx- / 5xx-Fehlerkurven;
- Zeit bis zum ersten Byte: P50 / P95 je Minute und der höchste P95 im gewählten Zeitraum. Die Latenz reicht vom Eintreffen der Anfrage bis zum Senden der Antwort-Header, ohne Übertragung des Antwortinhalts; WebSocket und andere Protokollwechsel sowie abgebrochene Anfragen werden nicht gezählt, die Perzentile werden aus der mittleren Zeit feiner Stufen geschätzt. Schwellwert-Warnungen siehe [Leistung](/de/docs/modules/perf);
- Verteilung der Statuscodes (2xx / 3xx / 4xx / 5xx) und kumulierter Antwort-Traffic;
- Die Top 10 der Quell-IPs und die Top 10 der Länder (für die Länderstatistik ist eine importierte GeoIP-Datenbank nötig);
- Reverse-Proxy-Sites zeigen Health-Status, Gewichtung, Backup-Kennzeichen, aktuelle Verbindungsanzahl und Anzahl weitergeleiteter Anfragen jedes Backends, auch der Backends pro Pfad und pro Benutzer (mit ihrem Pfad bzw. ihren Benutzern gekennzeichnet);
- Wurden Anfragen blockiert, die Summen nach Grund: gesperrt, IP-Liste, Länderfilter, Ratenbegrenzung und WAF (fehlgeschlagene Anmeldungen zählen nicht).

Die Statistiken liegen im Arbeitsspeicher und beginnen nach einem Neustart oder nach einer Änderung der eigenen Einstellungen des Listeners von vorn. Das Bearbeiten einer Site behält ihre Zähler. Die Ranglisten verfolgen höchstens 5000 verschiedene Quellen.

### Live-Verbindungen {#connections}

Bei einem laufenden Listener zeigt jede Site-Zeile (auch die Standard-Site) nach ihrer Statistik „N aktiv“: die Anzahl der Anfragen, die die Site gerade bearbeitet, aktualisiert beim Neuladen der Seite. Ein Klick auf **Verbindungen** öffnet das Verbindungsfenster; es aktualisiert sich alle 2 Sekunden und lässt sich nach IP durchsuchen:

- **Live**: Quelladresse und Port, Protokoll (h1 / h2 / h3, WebSocket als WS markiert), Anfrage (Methode, Host und Pfad, ohne Query-String), Startzeit, bisherige Dauer und Datenvolumen (↑ Upload sind die an den Besucher gesendeten Daten; bei Anfrage-Body oder WebSocket zusätzlich ↓ Download, also die vom Besucher gesendeten Daten). Sortiert nach Laufzeit, höchstens 500 Zeilen. Mit konfigurierten [vertrauenswürdigen Proxys](#real-ip) ist die Quelle die echte Besucheradresse, der durchlaufene Proxy wird angegeben.
- **Verlauf**: kürzlich beendete Verbindungen mit Start- und Endzeit, Dauer, Datenvolumen und Ergebnis (abgeschlossen / getrennt). Nur Verbindungen, die mindestens 1 Sekunde dauerten oder manuell getrennt wurden, bleiben erhalten, die letzten 200 je Site, beim Neustart geleert; kurze Anfragen stehen im Zugriffsprotokoll.

Die Liste zählt laufende Anfragen: Eine HTTP/1.1-Keep-Alive-Verbindung gehört zwischen zwei Anfragen zu keiner Site, und eine HTTP/2- oder HTTP/3-Verbindung kann mehrere Anfragen gleichzeitig tragen; daher ist die Anfrage die Einheit, die sich genau einer Site zuordnen lässt. Ein umgestelltes WebSocket bleibt aufgeführt, bis die Verbindung geschlossen wird.

**Trennen** in einer Zeile beendet diese Anfrage sofort nach der Bestätigung: Unter HTTP/1.x wird die ganze Verbindung geschlossen; unter HTTP/2 und HTTP/3 wird nur diese Anfrage zurückgesetzt, andere Anfragen derselben Verbindung laufen weiter; ein umgestelltes WebSocket wird samt Backend-Verbindung geschlossen. Das greift auch sofort, wenn der Besucher nicht mehr liest und das Senden blockiert. Eine getrennte Anfrage wird im Zugriffsprotokoll als 444 erfasst (bzw. behält ihren Statuscode, wenn die Antwort schon begonnen hatte) und zählt weder als Backend-Fehler noch für die Pfaderkennung. Der Besucher kann sich sofort neu verbinden; um ihn fernzuhalten, nutzen Sie **Trennen und sperren**: Die Quelladresse (bei IPv6 ihr /64-Bereich) kommt auf die [Sperrliste](#sperrliste), und ihre laufenden Anfragen auf allen Listenern und Sites werden getrennt. Loopback-Adressen (Anfragen über frp oder eine lokale Weiterleitung ohne PROXY-Protokoll erscheinen alle mit dieser Adresse) und Adressen innerhalb der vertrauenswürdigen Proxys (bei IPv6 nach /64 geprüft) lassen sich nicht sperren, weil eine Sperre viele unbeteiligte Besucher aussperren würde; für Trennen ohne Sperren gilt diese Einschränkung nicht. Die Sperre dauert 1 bis 720 Stunden, oder Sie wählen **Dauerhaft**.

Schreibgeschützte Konten und Token können die Liste ansehen; Trennen und Sperren erfordern Schreibrechte und werden im Audit-Protokoll erfasst.

### Netzwerktopologie {#topology}

Der Tab **Topologie** oben auf der Seite **Web → Web-Dienste** in der Seitenleiste (`#/web/topology`) öffnet die Topologieansicht; auch die Schaltfläche **Topologie** im Seitenkopf der Webdienste öffnet sie. Sie zeigt Internet → Gately → Listener → Sites / Listener-Aktionen → Backends / Ziele, aktualisiert sich alle 2 Sekunden, pausiert, solange die Seite im Hintergrund ist, und die Zeichenfläche folgt dem hellen oder dunklen Modus des aktuellen Designs:

- **Knoten**: Listener zeigen ihre Adresse und ihren Laufzustand, rot, wenn der Start fehlgeschlagen ist; Sites zeigen ihre Zuordnungsart (exakt, Platzhalter, beliebige Domain, Standard-Site), QPS und laufende Anfragen; Reverse-Proxy-Sites fächern sich in alle ihre Backends auf, auch Backends pro Pfad und pro Benutzer (mit ihrem Pfad bzw. ihren Benutzern gekennzeichnet), nicht verfügbare Backends sind rot; Sites vom Typ Weiterleitung, statische Dateien, fester Text und Verbindung schließen führen jeweils zu einem Zielknoten. Eine Standard-Site, die Verbindungen schließt, unverschlüsselte HTTP-Anfragen, die auf einem HTTPS-Port umgeleitet werden (301 / 308), und die 404, wenn keine Site passt und keine Standard-Site aktiviert ist, sind erwartetes Verhalten und erscheinen grau. Deaktivierte Listener und Sites werden ebenfalls aufgeführt und als nicht laufend angezeigt.
- **Verbindungslinien**: Die Breite wächst mit den QPS, Linien mit Traffic zeigen eine Flussanimation. Bei mehr als 120 Linien wird nur der hervorgehobene Weg animiert, und nichts wird animiert, wenn das System reduzierte Bewegung verlangt.
- **Hervorhebung**: Fahren Sie über einen Knoten oder klicken Sie ihn an, wird sein ganzer Weg hervorgehoben, nach oben bis zum Internet und nach unten bis zu den Backends; die Linien darauf zeigen QPS und Traffic, alles andere wird abgeblendet. Ein Klick auf eine leere Stelle setzt zurück.
- **Detailbereich**: Für den gewählten Knoten QPS sowie Upload- und Download-Traffic (standardmäßig Mittel der letzten 10 Sekunden; **Mittelungszeitraum** oben im Bereich stellt auf die letzten 1, 5, 10, 30 oder 60 Sekunden um und wird pro Gerät gemerkt, die Wiedergabe nutzt immer 10 Sekunden), laufende Anfragen, Anfragen gesamt, Backend-Fehler, blockierte Anfragen nach Grund, die Verteilung der Statuscodes, sekündliche Kurven für Anfragen sowie Upload- und Download-Traffic der letzten 60 Sekunden sowie die aktiven IPs, die ihn durchlaufen haben. Das ⓘ neben jeder Kennzahl erklärt, wie sie gemessen wird. Bei einer Site öffnet der Bereich außerdem ihr Statistik-, Verbindungs-, Zugriffsprotokoll- und Bearbeitungsfenster; bei einem Backend öffnet er das Zugriffsprotokoll und den Editor der zugehörigen Site, und Listener lassen sich direkt bearbeiten. Upload und Download werden aus Sicht von Gately gezählt: Upload sind die Daten, die Gately sendet (Antworten an Besucher), Download sind die Daten, die Gately empfängt (Anfrageinhalte und Daten nach einem WebSocket- oder anderen Upgrade); bei einem Backend-Knoten sind Upload und Download die an das Backend gesendeten Anfrageinhalte und die zurückgegebenen Antwortinhalte.
- **Zugriffsprotokoll ansehen**: Wählen Sie einen Site- oder Backend-Knoten und klicken Sie auf „Zugriffsprotokoll“, um ein Zugriffsprotokoll nur dieser Site zu öffnen (der Site-Name wird vollständig verglichen, Sites mit ähnlichem Namen werden nicht eingemischt). Ist oben bereits eine IP gefiltert, heißt die Schaltfläche „Zugriffsprotokoll dieser IP“ und filtert zusätzlich nach dieser Adresse. Das Protokollsymbol rechts neben jeder aktiven IP im Detailbereich zeigt das Zugriffsprotokoll dieser Adresse für die gewählte Site; ist kein Site-Knoten gewählt, für alle Sites. Die Filter im Protokollfenster lassen sich weiter ändern, die Site-Bedingung erscheint als entfernbares Tag „Site: …“. Zudem zeigt das Fenster nur Besucher des Listeners, zu dem die Site gehört; eine gleichnamige Site auf einem anderen Listener (etwa bei getrennten IPv4- und IPv6-Listenern, die beide HTTPS heißen) wird nicht eingemischt. Diese Bedingung erscheint als entfernbares Tag „Listener: …“. Vollständige Einträge gibt es nur für Sites mit aktiviertem Zugriffsprotokoll, sonst weist das Fenster oben darauf hin; Sites ohne Namen werden nach der ersten Domain gefiltert. Die Schaltfläche „Protokolle“ in jeder Site-Zeile der Webdienst-Seite öffnet dasselbe Fenster.
- **Aktive IPs**: Besucheradressen mit Anfragen in den letzten 60 Sekunden sowie Adressen, die noch laufende Anfragen haben. Die Zeichenfläche zeigt nur Anzahlen; die vollständigen Adressen stehen im Detailbereich. Geben Sie oben eine Adresse ein oder wählen Sie eine aus (oder klicken Sie eine im Bereich an), um nur ihren Weg bis zum genauen Backend hervorzuheben; **Filter löschen** setzt zurück. Jede Site, jedes Backend und jede Listener-Aktion merkt sich bis zu 1024 neue Adressen, die API liefert höchstens 500; bei zu vielen Quellen weist der Bereich darauf hin, dass die Liste unvollständig ist. Mit konfigurierten [vertrauenswürdigen Proxys](#real-ip) sind das die echten Besucheradressen.
- **Maskieren**: Bei eingeschaltetem Schalter werden die gewählten Kategorien mit `*` angezeigt, um Screenshots zu teilen; das betrifft nur diese Seite, die Suche nutzt weiterhin den vollständigen Text. Kategorien sind Besucher-IPs (Liste aktiver IPs und Filter; der letzte Teil einer IPv4, die letzten 64 Bit einer IPv6), Backend-Adressen (IPs und Hostnamen von Backends und Weiterleitungszielen), Listener-Adressen (Listener-IPs, Listener-Fehlermeldungen und Sites mit einer IP als Domain) und Domains (Site-Domains und Domains in Site-Namen; erstes Label und Endung bleiben sichtbar, etwa `nas.***.com`). Die ersten drei sind standardmäßig ausgewählt, die Auswahl wird gespeichert.
- **Maskierungsart**: Oben im Maskieren-Menü stehen **Sternchen** oder **Aliasse** zur Wahl. Sternchen verbergen einen Teil des Werts und behalten Netz und Enden; Aliasse ersetzen den ganzen Wert durch eine auf dieser Seite gleichbleibende Nummer: Besucher-IPs werden zu `Visitor-01`, IPs in Backends und Weiterleitungszielen zu `Backend-01`, Listen-Adressen zu `Listen-01`, und Domains behalten nur die Endung, wobei registrierbarer Teil und Host-Teil getrennt nummeriert werden, etwa `nas.home.example.com` zu `host-01.domain-01.com`; Subdomains derselben Domain teilen sich deren `domain`-Nummer. Gleiche Werte erhalten immer denselben Alias, verschiedene Werte verschiedene, sodass gleiche Knoten weiterhin erkennbar sind. Die Nummern werden in der Reihenfolge des Auftretens vergeben, nur in der geöffneten Seite gehalten und nach dem Neuladen neu vergeben.
- **Filter**: Über **Filter** oben rechts lässt sich die Ansicht auf einzelne Listener beschränken; **Nur Probleme** zeigt nicht gestartete Listener (mit allen ihren Websites), aktivierte, aber nicht laufende Websites und Websites mit einem fehlerhaften Backend, deaktivierte Listener und Websites gelten als erwartet; **Mit Blockierungen** zeigt je Grund (gesperrt, IP-Liste, Länderfilter, Ratenbegrenzung, WAF) nur Websites, die seit dem Start von Gately Anfragen aus diesem Grund blockiert haben. Die Bedingungen gelten gemeinsam und lassen sich mit der Suche im Seitenkopf kombinieren; beim Filtern nach Problemen oder Blockierungen werden Aktionen auf Listener-Ebene und Listener ohne verbleibende Websites ausgeblendet. Filter gelten nur, solange die Seite geöffnet ist.
- **Nur aktive**: Bei vielen Diensten zeigt **Nur aktive** oben rechts nur Sites und Listener-Aktionen mit Anfragen in den letzten 60 Sekunden, laufenden Anfragen oder durchlaufenden aktiven IPs; Proxy-Sites behalten nur ihre aktiven Backends (eine Site, deren Backends keine Anfragen erhielten, etwa weil die Zugriffskontrolle sie blockiert hat, erscheint als Endknoten), und Listener ohne Aktivität werden ausgeblendet. In diesem Modus gelten das Einklappen von Listenern und die Sammelknoten „N weitere“ nicht, und die Zeichenfläche passt sich so an, dass diese Knoten vollständig sichtbar sind (bei Baum, Vertikal und Sankey mindestens 50 %); sie aktualisiert sich, wenn Dienste aktiv oder inaktiv werden. Die Zahl auf der Schaltfläche ist die Anzahl der gerade aktiven Sites, folgt Filter und Suche und wird auch bei ausgeschaltetem Modus angezeigt. Der Modus lässt sich mit Filter, Suche, IP-Hervorhebung und allen Layouts kombinieren und wird pro Gerät gespeichert; hatte in den letzten 60 Sekunden nichts Anfragen, zeigt die Zeichenfläche einen Hinweis, und **Alle anzeigen** beendet den Modus.
- **Wiedergabe**: Ein Klick auf **Wiedergabe** oben rechts öffnet eine Zeitleiste, mit der sich die Topologie zu einem früheren Zeitpunkt ansehen lässt. Die Aufzeichnung ist standardmäßig aus; ein Administrator schaltet sie mit **Aufzeichnung starten** auf der Zeitleiste oder in den **Aufzeichnungseinstellungen** ein. Danach wird alle 5 Sekunden die ganze Topologie (Raten, Zähler, Backend-Zustand, aktive IPs) als Frame aufgezeichnet, komprimiert und nur im Arbeitsspeicher bis zum **Speicherlimit** (standardmäßig 8 MiB, 1–256) gehalten; darüber werden die ältesten Frames verworfen. Aufeinanderfolgende gleiche Frames (etwa ohne Verkehr) werden einmal gespeichert, bei wenig Verkehr reicht der Rückblick daher weit, bei viel Verkehr kürzer. Die Zeitleiste zeigt den Verkehr als Flächendiagramm, markiert Zeiträume mit einem nicht gestarteten Listener oder einem ungesunden Backend unten rot und hinterlegt Zeiträume ohne Aufzeichnung (Modul deaktiviert oder kein Listener aktiv) dunkel. Klicken oder ziehen auf der Zeitleiste springt zu einem Zeitpunkt, beim Überfahren erscheinen QPS und aktive IPs dieses Moments; mit den Schaltflächen oder ← → geht es Frame für Frame, die Leertaste spielt ab oder pausiert, die Geschwindigkeit reicht von 1× bis 60×, und **Leerlauf überspringen** lässt beim Abspielen Zeiträume ohne Verkehr und Besucher aus; die Zeitleiste zeigt die gesamte Aufzeichnung oder die letzten 15 Minuten bis 24 Stunden, gespeichert pro Gerät. Während der Wiedergabe funktionieren alle sieben Layouts, der Filter, Nur aktive, die Maskierung und die IP-Hervorhebung wie gewohnt, und die Kurve im Detailbereich umfasst die 60 Sekunden vor dem gewählten Zeitpunkt (ein Punkt pro 5 Sekunden); **Verbindungen** zeigt den aktuellen Zustand und ist daher bei der Wiedergabe ausgeblendet. **Zurück zu live** beendet sie. Die aufgezeichneten Daten enthalten Besucher-IPs und werden beim Neustart von Gately oder beim Ausschalten gelöscht; ein Frame aufzuzeichnen dauert etwa 0,4 ms (gemessen mit 40 Sites und 200 aktiven IPs) und belegt komprimiert etwa 1–2 KB.
- **Layout**: Das Layoutmenü oben rechts bietet sieben Layouts; die Auswahl wird gespeichert, beim Wechsel wird überblendet und die Zeichenfläche neu eingepasst. **Baum** ordnet fünf Spalten von links nach rechts an und ist am ausführlichsten; **Vertikal** entfaltet sich wie ein Organigramm von oben nach unten, öffnet zentriert auf Gately und wird durch seitliches Ziehen erkundet; **Radial** setzt Gately in die Mitte, Listener, Sites und Backends liegen auf drei konzentrischen Ringen, Namen verlaufen entlang des Radius; **Sankey** zeichnet jeden Knoten als Balken und jede Verbindung als Band, teilt den Balken des Elternknotens nach dem QPS-Anteil der Kinder, Balkenhöhe und Bandbreite folgen dem Verkehr, während die Knoten an ihrem Platz bleiben; **Sunburst** setzt Gately in die Mitte, Listener, Sites und Backends bilden drei Ringe aus Segmenten; **Treemap** und **Blasen** verschachteln Gately, Listener, Sites und Backends als Blöcke oder Kreise, jedes Backend (oder Ziel) hat dieselbe Fläche. Sunburst, Treemap und Blasen haben keine Verbindungen, dunkler heißt mehr Verkehr; gut für einen Überblick über viele Sites. Sankey, Sunburst, Treemap und Blasen haben keine Einklapp-Schaltflächen auf der Zeichenfläche; Listener klappen Sie im Detailbereich ein oder aus.
- **Überzählige Knoten einklappen**: Standardmäßig zeigt jeder Listener seine ersten 8 Sites und jede Site ihre ersten 6 Backends; der Rest wird zu einem Knoten „N weitere Sites / Backends“ mit summierten QPS und laufenden Anfragen zusammengefasst. Ein Klick klappt alle aus, der am Ende ergänzte Knoten **Einklappen** fasst sie wieder zusammen. Aktive IPs auf eingeklappten Knoten zählen zu diesem Knoten, die IP-Hervorhebung endet dort. Sites und Backends mit Anfragen in den letzten 60 Sekunden oder laufenden Anfragen werden nie eingeklappt: Sie bleiben auch über dem Limit in ihrer ursprünglichen Reihenfolge sichtbar, sodass der Sammelknoten nur untätige enthält und als Untertitel „Keine Anfragen in den letzten 60 Sekunden“ zeigt.
- **Verschieben, Zoomen und Größe der Zeichenfläche**: Zeichenfläche ziehen zum Verschieben, Mausrad zum Auf- und Abbewegen (am Rand scrollt die Seite); Strg/⌘ beim Scrollen gedrückt halten oder auf Trackpad bzw. Touchscreen mit zwei Fingern zoomen, zwischen 15 % und 250 % um den Zeiger oder die Mitte der Geste. Die Steuerelemente unten rechts vergrößern, verkleinern, setzen auf 100 % zurück und passen an die Zeichenfläche an (alles zeigen, Zielscheiben-Symbol); die Schaltfläche ganz rechts lässt die Zeichenfläche das ganze Browserfenster füllen, Esc oder dieselbe Schaltfläche stellt sie wieder her. Ziehen Sie die Leiste unter der Zeichenfläche, um ihre Höhe zu ändern (auch per Touch); die Höhe wird pro Gerät gespeichert, ein Doppelklick auf die Leiste oder **Automatische Höhe** kehrt zur automatischen Größe zurück.
- Das Suchfeld im Seitenkopf filtert die Sites in der Topologie (Name, Domain, Gruppe, Backend-Adresse); Listener lassen sich einzeln oder alle auf einmal einklappen. Die Klapp-Schaltfläche einer Listener-Karte zeigt, wohin die untergeordneten Knoten beim Klick gehen: in der Baumansicht nach links, solange sie ausgeklappt sind (einklappen), und nach rechts, wenn sie eingeklappt sind (ausklappen), in der vertikalen Ansicht nach oben und unten, in der radialen Ansicht Minus und Plus. **Bearbeiten** und „Listener bearbeiten“ im Detailbereich öffnen auf dieser Seite denselben Editor wie die Seite Webdienste; nach dem Speichern aktualisiert sich die Topologie sofort, ohne die Seite zu verlassen. Auch die Dialoge für Statistik, Verbindungen und Zugriffsprotokoll öffnen sich auf dieser Seite.

Alle Zahlen stammen aus den Zählern dieser Instanz im Arbeitsspeicher: Sie beginnen nach einem Neustart von vorn, das Bearbeiten einer Site behält ihre Zähler, eine Änderung der Listener-Einstellungen wie des Ports setzt die Zähler dieses Listeners zurück, und andere Gately-Instanzen werden nicht zusammengefasst. Die Ansicht liest `GET /api/webservice/topology`, worauf schreibgeschützte Konten und Token zugreifen können. Die Wiedergabe liest `GET /api/webservice/topology/replay` (Übersicht und Zeitleiste) und `GET /api/webservice/topology/replay/frame` (den Zustand zu einem Zeitpunkt), was auch schreibgeschützte Konten dürfen; die Aufzeichnungseinstellungen ändert `PUT /api/webservice/topology/replay/settings`, das Schreibrechte braucht.

### Besucherprüfung {#visitor-audit}

Der Tab „Besucherprüfung“ oben auf der Seite „Web → Web-Dienste“ in der Seitenleiste (`#/web/visitors`) fasst die Zugriffe auf alle Sites nach Besucheradresse zusammen: wer wann welche Sites und Pfade mit welcher Identität aufgerufen hat und wie oft er blockiert wurde. Erfasst werden alle Sites einschließlich der Standard-Site und Anfragen ohne passende Site, unabhängig davon, ob das Zugriffsprotokoll der Site aktiviert ist; mit [vertrauenswürdigen Proxys](#real-ip) wird die echte Besucheradresse erfasst.

- **Übersicht und Verlauf**: Den Zeitraum wählen Sie im Seitenkopf (heute, 7 Tage, 30 Tage, gesamter Aufbewahrungszeitraum). Die Karten zeigen Besucher (davon neu), Anfragen, Blockierungen und ihren Anteil, an einer Site angemeldete Besucher, derzeit gesperrte Besucher und scannerartige Adressen; ein Klick auf eine Karte filtert danach, ein weiterer hebt den Filter auf. Im Tagesdiagramm ist die Balkenhöhe die Anzahl der Anfragen, der rote Teil die Blockierungen; Klicken oder Zeigen auf einen Tag zeigt dessen Besucher, Anfragen und Blockierungen.
- **Liste**: Jeder Besucher zeigt seinen [Standort](#ip-geo) (private und lokale Adressen zeigen „LAN“), Anfragen und Blockierungen im Zeitraum, die meistbesuchten Sites, Identitäten, ersten und letzten Besuch sowie die letzte Anfrage (Status, Methode, Pfad, Domain und User-Agent). Suche nach Adresse, Identität, Site, Domain, Pfad oder User-Agent; Filter „Mit Blockierungen“, „Angemeldet“, „Administratoren“, „Gesperrt“, „Scannerartig“ und nach Site; Sortierung nach letztem Besuch, meisten Anfragen, meisten Blockierungen oder erstem Besuch. Gleichnamige Sites auf zwei Listenern tragen den Listener-Namen.
- **Identität**: Nach erfolgreicher Site-Anmeldung (Web-Anmeldung, Basic Auth, gemeinsame Benutzer, Drittanbieter-Anmeldung, Forward Auth) wird der Benutzername erfasst; Anfragen mit einer Sitzung der Verwaltungsoberfläche dieser Instanz werden als „admin“ erfasst. Fehlgeschlagene Passwortversuche und blockierte Anfragen erfassen keine Identität.
- **Scannerartig**: Adressen, die nur blockiert wurden oder nur nicht zugeordnete Sites aufgerufen und sich nie angemeldet haben.
- **Details**: Ein Klick auf eine Zeile öffnet den Besucher: erster und letzter Besuch, Anfragen gesamt, Blockierungen, an diesen Besucher gesendete Bytes, getrennte Verbindungen (444), Tagesdiagramm über den Aufbewahrungszeitraum, Statusverteilung und Blockierungsgründe (Sperre, IP-Liste, Länderfilter, Ratenbegrenzung, WAF), besuchte Sites, häufigste Pfade (bis zu 10), Identitäten und User-Agents. Von hier aus können Sie sperren oder entsperren (IPv6 nach /64), das Zugriffsprotokoll dieser Adresse öffnen oder den Eintrag löschen.

**Was gespeichert wird und wo**: Gespeichert werden nur zusammengefasste Zähler pro Besucher, keine einzelnen Anfragen; vom Pfad wird nur der Pfadteil erfasst, Query-Strings, Anfrageinhalte, Cookies und Zugangsdaten bleiben stets außen vor. Pro Besucher werden bis zu 12 Sites, 10 Pfade, 6 Identitäten und 4 User-Agents gehalten; darüber hinaus wird der Eintrag mit den wenigsten Anfragen ersetzt. Für einzelne Anfragen aktivieren Sie das Zugriffsprotokoll der Site. Die Daten liegen in `visitors/visitors.jsonl.gz` im Konfigurationsverzeichnis (Rechte 0600), werden etwa 10 Minuten nach Änderungen und sofort beim Beenden geschrieben und sind nicht Teil der Konfigurationssicherung.

**Einstellungen**: „Einstellungen“ im Seitenkopf deaktiviert die Erfassung (vorhandene Daten bleiben), legt die Aufbewahrung in Tagen (1-180, Standard 30) und die Höchstzahl der Besucher (100-100000, Standard 10000) fest und kann alle Daten löschen. Besucher, deren letzter Besuch älter als die Aufbewahrung ist, werden automatisch gelöscht; beim Verkürzen werden überzählige Daten nach einer Rückfrage sofort gelöscht. Bei Überschreiten der Höchstzahl werden zuerst scannerartige Adressen entfernt, danach die am längsten nicht gesehenen. Nur-Lese-Konten und Nur-Lese-Tokens können ansehen; Sperren, Löschen und Ändern der Einstellungen erfordern Schreibrechte. API: `GET /api/webservice/visitors`, `GET /api/webservice/visitors/detail`, `POST /api/webservice/visitors/delete` und `GET|PUT /api/webservice/visitors/settings`.

### Prometheus-Metriken

Der globale Metriken-Endpunkt `GET /api/metrics` fasst die Metriken aller Module zusammen, siehe [Monitoring](/de/docs/reference/monitoring). Der folgende Modul-Endpunkt enthält nur die Metriken der Web-Dienste.

Der Metriken-Endpunkt ist `GET /api/webservice/metrics` im Prometheus-Textformat und erfordert Anmeldedaten oder ein [API-Token](/en/docs/reference/api-reference).

```bash
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/webservice/metrics
```

| Metrik | Typ | Beschreibung |
| --- | --- | --- |
| `gately_site_requests_total` | counter | Kumulierte Anfragen einer Site |
| `gately_site_errors_total` | counter | Backend-Fehler einer Site |
| `gately_site_active_requests` | gauge | Laufende Anfragen |
| `gately_site_response_bytes_total` | counter | Kumulierte Antwort-Bytes |
| `gately_site_responses_total` | counter | Antworten, gezählt nach Statusklasse (Label `class`: `2xx` bis `5xx`) |
| `gately_site_blocked_total` | counter | Blockierte Anfragen nach Grund (Label `reason`: `ban` gesperrt, `ip` IP-Liste, `country` Länderfilter, `rateLimit` Ratenbegrenzung, `waf`) |
| `gately_upstream_up` | gauge | Ob ein Backend gesund ist: 1 gesund, 0 nicht verfügbar (mit Label `upstream`) |
| `gately_upstream_requests_total` | counter | An ein Backend weitergeleitete Anfragen (mit Label `upstream`) |
| `gately_upstream_response_bytes_total` | counter | Vom Backend gelieferte Bytes des Antwort-Bodys, ohne Daten nach einem WebSocket-Upgrade (mit Label `upstream`) |
| `gately_listener_requests_total` | counter | Anfragen, die der Listener ohne Site selbst beantwortet, Label `action`: `https_redirect` (unverschlüsseltes HTTP auf einem HTTPS-Port umgeleitet) oder `not_found` (404, wenn keine Site passt); trägt nur das Label `listener` |

Außer `gately_listener_requests_total` tragen die Metriken die Labels `listener` (Listener-Name#Listener-Schlüssel) und `site` (Site-Name oder, falls unbenannt, die erste Domain). Backends pro Pfad und pro Benutzer tragen bei `gately_upstream_*` zusätzlich ein Label `route`: das Pfadpräfix oder `@` gefolgt von der Benutzerliste. Das Label `upstream` ist die Backend-Adresse ohne Benutzername, Passwort und Query-String.

## nginx-Konfiguration importieren {#import-nginx}

Mit „nginx importieren“ oben auf der Seite lassen sich bestehende nginx-Sites in Listener und Sites von Gately umwandeln. Empfohlen ist, auf dem nginx-Host `nginx -T` auszuführen und die vollständige Ausgabe einzufügen: Sie enthält alle per include eingebundenen Dateien, und Gately löst die includes genauso auf wie nginx.

- Zuerst die Vorschau: Gruppiert nach Port zeigt sie für jede Site Typ, Backend oder Verzeichnis, Quelldatei mit Zeilennummer und Punkte, die Aufmerksamkeit brauchen (Direktiven mit Variablen, Regex-locations, Domains ohne Zertifikat usw.); bei Sites, die sich nicht umwandeln lassen, wird der Grund genannt;
- Sites auf einem bereits vorhandenen Port werden dem bestehenden Listener hinzugefügt, sonst entsteht ein neuer Listener; vorhandene Domains werden übersprungen, sodass sich der Import wiederholen lässt;
- Standardmäßig wird deaktiviert importiert, damit Sie parallel zu nginx eine Site nach der anderen prüfen und dann aktivieren können. Mit „Nach dem Import sofort aktivieren“ gilt alles sofort (belegt nginx denselben Port noch, startet ein neuer Listener nicht);
- Umgewandelt werden: `proxy_pass` (einschließlich Gewichtung, Backup und Lastverteilungsstrategie aus upstream), statische Verzeichnisse per `root` / `alias` (`autoindex`, `try_files $uri.html`, `error_page 404`), Weiterleitungen und feste Inhalte per `return`, seitenweite `rewrite`-Weiterleitungen, `add_header`, `proxy_set_header`, `gzip`, `allow` / `deny`, Backends, Zugriffskontrolle und Weiterleitungen pro location sowie `listen ... proxy_protocol` und `quic`;
- `proxy_connect_timeout` und `proxy_read_timeout` werden zu den [Timeouts für Verbindung und Antwort-Header](#backend-timeouts) der Site; ein Wert in location / hat Vorrang vor der server-Ebene, Werte über der Obergrenze werden mit der Obergrenze importiert. Abweichende Werte in anderen locations werden nicht importiert, die Vorschau weist darauf hin;
- `client_body_timeout` und `send_timeout` werden zu den [Besucher-Timeouts](#client-timeouts) der Site, für alle Site-Typen;
- `auth_request` wird zu Forward-Auth: Die Authentifizierungsadresse stammt aus dem `proxy_pass` der location für die Auth-Subanfrage (`set`-Variablen werden unterstützt), die Anmeldeweiterleitung aus `error_page 401 =302`; gängige Authelia-Konfigurationen lassen sich direkt übernehmen. Ist es nur in einzelnen locations aktiv, wird daraus eine Authentifizierung nur für die betreffenden Pfade;
- `auth_basic` wird zu Basic-Authentifizierung mit gemeinsamen Benutzern. Die Benutzerdatei von nginx wird nicht gelesen; bis Sie Benutzer anlegen, kommt niemand durch;
- Mit `set` definierte Variablen in `proxy_pass` und Weiterleitungszielen werden eingesetzt, wobei ein `set` in der location Vorrang vor einem im server hat; ein abschließendes `$request_uri` bedeutet, dass der Anfragepfad unverändert weitergegeben wird. Variablen, die in `if` gesetzt werden oder deren Wert von der Anfrage abhängt, lassen sich weiterhin nicht umwandeln; die Vorschau weist darauf hin;
- TCP/UDP-Weiterleitungen aus `stream` richten Sie in der [Portweiterleitung](/de/docs/modules/portforward) ein. Zertifikate werden nicht importiert: Fehlt einer HTTPS-Site ein Zertifikat, nennt die Vorschau die von nginx verwendeten Zertifikatsdateien, die Sie auf der Seite [Zertifikate](/de/docs/modules/ssl) per Dateipfad hinzufügen können.

### Nginx Proxy Manager importieren {#import-npm}

Von Nginx Proxy Manager (NPM) erzeugte Konfigurationen lassen sich direkt importieren. Führen Sie auf dem NPM-Host den folgenden Befehl aus (mit dem Namen des NPM-Containers) und fügen Sie die vollständige Ausgabe unter „nginx importieren“ ein:

```bash
docker exec <npm-container> nginx -T
```

Sie können auch nur die Site-Dateien aus dem NPM-Datenverzeichnis einfügen, etwa `nginx/proxy_host/*.conf` und `nginx/redirection_host/*.conf`; fehlende NPM-eigene Snippets werden automatisch ergänzt.

- Proxy Hosts werden zu Reverse-Proxy-Sites, das Backend stammt aus `set $forward_scheme`, `set $server` und `set $port`; Redirection Hosts werden zu Weiterleitungs-Sites, 404 Hosts zu Sites mit festem Inhalt, die 404 liefern, und benutzerdefinierte locations zu pfadbezogenen Backends.
- Force SSL wird zu einer Site auf dem HTTP-Port, die auf HTTPS weiterleitet, HSTS zu einem Antwort-Header und Cache Assets zu einem 30-Minuten-Cache für statische Dateien (andere Pfade werden nicht zwischengespeichert); Websockets Support und HTTP/2 brauchen keine Einstellung.
- IP-Regeln aus Access Lists werden zu einer IP-Positiv- oder Sperrliste, Benutzernamen und Passwörter zu Basic-Authentifizierung mit gemeinsamen Benutzern; legen Sie die Benutzer in Gately neu an. „Satisfy Any“ lässt in nginx IPs aus der Liste ohne Passwort zu; Gately kann IPs nicht von der Authentifizierung ausnehmen, daher wird nur die Authentifizierung importiert und die Vorschau nennt diese IPs.
- Block Common Exploits wird nicht importiert, die Vorschau weist einmal darauf hin; für ähnlichen Schutz wählen Sie auf der Registerkarte Sicherheit der Site eine [WAF-Instanz](/de/docs/modules/waf). Die Standardseite, der 443-Fallback und die Verwaltungsoberfläche (Port 81) von NPM werden übersprungen. Streams richten Sie in der [Portweiterleitung](/de/docs/modules/portforward) ein.
- Zertifikate werden nicht importiert. Die Dateien liegen im NPM-Container unter `/etc/letsencrypt/live/npm-N/` (Let's Encrypt) oder `/data/custom_ssl/npm-N/` (eigene Zertifikate), auf dem Host also in den Verzeichnissen `letsencrypt` und `data`, die NPM einbindet. Fügen Sie sie auf der Seite [Zertifikate](/de/docs/modules/ssl) mit der Quelle „Aus Datei einlesen“ hinzu (läuft Gately in Docker, binden Sie diese Verzeichnisse zuerst ein) oder stellen Sie neue aus.

## haproxy und nginx ersetzen

Protokoll-Routing und Web-Dienste zusammen können ein Paar aus haproxy und nginx ersetzen. Ein gängiges Layout: eine Regel mit [Protokoll-Routing](/de/docs/modules/protoroute) auf Port 443, die VPN und andere TLS-Dienste direkt an ihre Backends und alles andere an einen Listener der Web-Dienste schickt, der das PROXY-Protokoll akzeptiert; dazu ein Listener der Web-Dienste auf Port 80 mit einer Weiterleitungs-Site (`https://{host}`).

nginx-Einstellungen umsetzen:

| nginx | Gately |
| --- | --- |
| `server` mit `server_name` | eine Site mit diesen Domains |
| `location` mit abweichendem `proxy_pass` | Backends pro Pfad |
| `auth_request` (Authelia) | Forward-Auth oder gemeinsame Benutzer mit TOTP |
| `proxy_ssl_name $host` | aufgerufene Domain als SNI verwenden |
| `return 301 https://$host$request_uri` | eine Weiterleitungs-Site mit `https://{host}` und „Pfad und Query beibehalten“ |
| `return 302 /admin` in `location = /` | ein Umschreiben mit aktivierter „Weiterleitung“, Muster `^/$` |
| `try_files $uri $uri.html $uri/index.html` und `error_page 404` | statische Dateien mit „URLs ohne Endung“ und „404-Seite“ |
| `try_files $uri $uri/ /index.html` | Statische Dateien: Single-Page-App-Fallback |
| `error_page 502 503 504 /50x.html` und `proxy_intercept_errors on` | die Einstellung [Fehlerseiten](#error-pages) der Site und das Abfangen von Backend-Fehlern |
| `add_header` | Antwort-Header |
| `return 444` | eine Site vom Typ Verbindung schließen |
| `error_page 497 https://$host:$server_port$request_uri` in einem HTTPS-server | „HTTP auf demselben Port“ eines neuen Listeners auf „Auf HTTPS umleiten“; beim Zusammenführen mit einem vorhandenen Listener nur ein Hinweis, dessen Einstellungen bleiben unverändert |

## Firewall-Port freigeben {#auto-firewall}

Läuft Gately auf einem Router wie OpenWrt oder auf einem Linux-Host mit aktiver Firewall, blockiert die System-Firewall eingehende Verbindungen von außen standardmäßig, und der Port eines Listeners muss freigegeben sein, damit er erreichbar ist. Mit „Firewall-Port freigeben“ gibt Gately in der Firewall dieses Hosts nur den Port des jeweiligen Listeners frei:

- Freigegeben werden nur Ports, auf denen tatsächlich gelauscht wird. Belegt ein anderes Programm den Port und der Listener startet nicht, wird nichts freigegeben, und dieses Programm (etwa die Admin-Seite des Routers) bleibt von außen geschlossen.
- Das Netzwerk des Listeners bestimmt die Adressfamilie: „Nur IPv6“ gibt IPv6 frei, „Nur IPv4“ IPv4, Dual-Stack beides. Mit gesetzter Listen-Adresse werden nur Verbindungen zu dieser Adresse freigegeben. Listener auf 127.0.0.1 oder ::1 brauchen keine Freigabe.
- Mit aktivem HTTP/3 wird auch der UDP-Port mit derselben Nummer freigegeben.
- Die Regel wird entfernt, wenn der Listener deaktiviert, gelöscht wird, nicht startet oder der Schalter ausgeschaltet wird, sowie beim Beenden von Gately.
- nftables (OpenWrt fw4 u. a.): Die Regel wird am Anfang der input-Filterketten eingefügt. iptables / ip6tables (OpenWrt fw3, ufw u. a.): am Anfang der INPUT-Kette. Die Regeln tragen den Kommentar `gately-open:` und werden innerhalb von 30 Sekunden nach einem Neuladen der Firewall wiederhergestellt.
- firewalld (Fedora, RHEL-Familie sowie Debian / Ubuntu mit aktiviertem firewalld): Die nftables-Tabelle von firewalld nimmt keine Schreibzugriffe anderer Programme an, daher nutzt Gately `firewall-cmd` für Laufzeitfreigaben und schreibt keine permanente Konfiguration: Ports werden als Rich Rules zur Standardzone und zu den aktiven Zonen hinzugefügt, virtuelle Schnittstellen kommen in die Zone trusted. Die geschriebenen Regeln werden in `fwopen-firewalld.json` im Konfigurationsverzeichnis festgehalten und nach `firewall-cmd --reload` binnen 30 Sekunden wiederhergestellt. Läuft Gately in einem Container und findet `firewall-cmd` nicht, wird nichts freigegeben und die Karte nennt den Grund; geben Sie den Port dann auf dem Host mit `firewall-cmd` frei.
- fnOS-App (fpk): Die Ports werden in die fnOS-Systemfirewall geschrieben, pro Port eine eingehende und eine ausgehende Regel, mit einer Bemerkung, die mit `gately-open:` beginnt, hinter den vorhandenen Regeln und sichtbar auf der Firewall-Seite der Systemeinstellungen; danach wird der security_service von fnOS neu gestartet, damit die Regeln greifen (etwa 3 Sekunden), und beim Deaktivieren oder Löschen werden sie entfernt. Geschrieben wird nur, wenn die fnOS-Firewall aktiv ist und eingehenden Verkehr ohne passende Regel abweist. Gately in Docker sieht die fnOS-Systemfirewall nicht; geben Sie den Port dann manuell in den fnOS-Systemeinstellungen frei;
- Kernel ohne nf_tables (etwa Synology DSM) verwenden stattdessen iptables (legacy): Die Regeln stehen in einer eigenen filter-Kette von Gately (beginnend mit `GTLY_OPEN_`), auf die die erste Regel von INPUT springt; setzt die System-Firewall eigene Regeln davor, wird der Sprung innerhalb von 30 Sekunden wieder an die erste Stelle verschoben. Das Docker-Image enthält iptables (legacy).
- Nur Linux. Unter Docker sind Host-Netzwerk und `cap_add: NET_ADMIN` nötig. Die Listener-Karte zeigt das Ergebnis; schlägt die Freigabe fehl, wird der Tag „Firewall“ orange.

Regeln in der [Portweiterleitung](/de/docs/modules/portforward#auto-firewall) und im [Protokoll-Routing](/de/docs/modules/protoroute#auto-firewall) haben denselben Schalter, und [STUN](/de/docs/modules/stun#auto-firewall)-Regeln geben ihren Kanal-Port frei.

### Ports von Hand freigeben {#manual-firewall}

Gib von Hand für jeden Port, der erreichbar sein soll, eine eigene Regel frei und lass eingehenden Verkehr in der wan-Zone abgewiesen. Wird der gesamte Eingang der wan-Zone auf Akzeptieren gestellt, sind auch die Admin-Seite des Routers (80 / 443), SSH und andere Dienste aus dem Internet erreichbar. Unter OpenWrt unter Netzwerk → Firewall → Traffic-Regeln hinzufügen oder in `/etc/config/firewall` eintragen:

```
config rule
	option name 'Allow-Gately-HTTPS'
	option src 'wan'
	option family 'ipv6'
	option proto 'tcp'
	option dest_port '50663'
	option target 'ACCEPT'
```

- Läuft Gately im Docker-Bridge-Netzwerk, sieht der Container die Firewall des Routers nicht; gib den weitergeleiteten Port auf dem Host oder Router frei.
- Läuft Gately auf einem anderen Gerät im LAN (etwa einem Container mit eigener IPv6-Adresse über macvlan), leitet der Router den Verkehr weiter: Lege auf dem Router eine Weiterleitungsregel mit lan als Zielzone, der Geräteadresse und den genutzten Ports an. Das vom Provider vergebene IPv6-Präfix ändert sich; vergleiche die Adresse über ihr Suffix, etwa `option dest_ip '::1234/::ffff:ffff:ffff:ffff'`.

## Hinweis zur Bereitstellung

Web-Dienste müssen auf Ports des Hosts wie 80 / 443 lauschen. Bei Docker-Bereitstellungen empfehlen wir `--network host`.

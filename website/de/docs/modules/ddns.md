# Dynamisches DNS (DDNS)

Die öffentliche IP eines Heim-Breitbandanschlusses ändert sich mit der Zeit. DDNS aktualisiert Ihre DNS-Einträge nach einer IP-Änderung automatisch, sodass Ihre Domain stets auf Ihre aktuelle Adresse zeigt.

## Unterstützte Anbieter

Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod, Huawei Cloud, GoDaddy, Porkbun, dynv6, DuckDNS, Amazon Route 53, OVHcloud, Gandi, NS1, Bunny DNS, Namecheap, DynDNS2, Tencent Cloud EdgeOne, Alibaba Cloud ESA, Baidu AI Cloud, Volcano Engine, DNS.LA, Rainyun, Now.cn, Eranet, Tnet.hk, HiPM DNSMgr, Vercel, NameSilo, Dynadot, Spaceship, Name.com, Gcore, ClouDNS, deSEC sowie ein eigener Callback (für Anbieter, die nicht eingebaut sind, oder für selbst gehostete Endpunkte).

| Anbieter | Zugangsdaten | Für DNS-Validierung von Zertifikaten nutzbar |
| --- | --- | --- |
| DuckDNS | Token | Ja |
| Amazon Route 53 | Access Key ID / Secret Access Key, optional Hosted-Zone-ID | Ja |
| OVHcloud | Application Key / Secret und Consumer Key, Endpunkt ovh-eu / ovh-ca / ovh-us | Ja |
| Gandi | Personal Access Token | Ja |
| NS1 | API Key | Ja |
| Bunny DNS | Account API Key | Ja |
| Tencent Cloud EdgeOne | SecretId / SecretKey | Ja |
| Alibaba Cloud ESA | AccessKey ID / AccessKey Secret | Ja |
| Baidu AI Cloud | AccessKey ID / SecretAccessKey | Ja |
| Volcano Engine | Access Key ID / Secret Access Key | Ja |
| DNS.LA | APIID / APISecret | Ja |
| Rainyun | API Key | Ja |
| Now.cn | AccessInstanceID / AccessKeySecret | Ja |
| Eranet | AccessInstanceID / AccessKeySecret | Ja |
| Tnet.hk | AccessInstanceID / AccessKeySecret | Ja |
| HiPM DNSMgr | Base URL / API Token | Ja |
| Vercel | Access Token | Ja |
| NameSilo | API Key | Ja |
| Dynadot | Dynamic-DNS-Passwort | Nein |
| Spaceship | API Key / API Secret | Ja |
| Name.com | Username / API Token | Ja |
| Gcore | Permanent API Token | Ja |
| ClouDNS | Auth ID / Auth Password | Ja |
| deSEC | API Token | Ja |
| Namecheap | Dynamic-DNS-Passwort der Domain (nur A-Einträge) | Nein |
| DynDNS2 | Benutzername, Passwort und Update-URL; für No-IP, Dynu und andere Dienste, die das dyndns2-Protokoll unterstützen | Nein |

## Gespeicherte Zugangsdaten {#saved-credentials}

Zugangsdaten eines DNS-Anbieters lassen sich einmal speichern und in DDNS-Aufgaben, Zertifikaten und der Schnellseite wiederverwenden. Angelegt werden sie unter „Mehr → DNS-Zugangsdaten“ auf der Seite Dynamisches DNS oder über „DNS-Zugangsdaten“ auf der Seite SSL-Zertifikate, mit Name, Anbieter und API-Zugangsdaten.

- Beim Bearbeiten einer DDNS-Aufgabe oder eines Zertifikats unter „Zugangsdaten“ „Gespeicherte Zugangsdaten“ wählen und einen Eintrag auswählen; der Anbieter folgt dem gewählten Eintrag. „Direkt eingeben“ behält die Felder im Formular wie bisher.
- Sobald Zugangsdaten vorhanden sind, wählen neue Aufgaben, Zertifikate und die Schnellseite den ersten passenden Eintrag vor. Zertifikate und die Schnellseite zeigen nur Anbieter mit DNS-Validierung.
- Bei direkter Eingabe speichert „Als Zugangsdaten speichern“ das Eingegebene (auch ein bereits gespeichertes Geheimnis) als Eintrag und stellt das Formular darauf um.
- Nach einer Änderung synchronisieren DDNS-Aufgaben, die die Zugangsdaten verwenden, sofort neu; Zertifikate verwenden sie bei der nächsten Ausstellung oder Verlängerung. Der aufgabenweite Cloudflare-„Proxy-Status“ wird ebenfalls in den Zugangsdaten gespeichert.
- Die Liste zeigt, wie viele Aufgaben oder Zertifikate jeden Eintrag verwenden. Verwendete Zugangsdaten können weder gelöscht noch auf einen anderen Anbieter umgestellt werden.
- Die Zugangsdaten liegen in `dnscreds.json` im Konfigurationsverzeichnis und sind in Konfigurationssicherungen enthalten. API-Tokens brauchen die Berechtigung `dnscreds` zum Lesen oder Ändern; das Anzeigen eines Geheimnisses erfordert Schreibrechte.

## TTL, Cloudflare-Proxy-Status und benutzerdefinierter Callback {#ttl}

- **TTL**: Bei TTL 0 erhalten neue Einträge den Standardwert des Anbieters (je nach Anbieter unterschiedlich, bei Cloudflare z. B. 1, also „Automatisch“), Aktualisierungen behalten je nach API des Anbieters die bisherige TTL oder verwenden den Standardwert; bei TTL 0 wird ein Eintrag mit unverändertem Wert nicht nur deshalb neu geschrieben, weil die TTL beim Anbieter abweicht.
- **Cloudflare-Proxy-Status**: Mit Cloudflare als Anbieter bietet „Proxy-Status“ im Tab Allgemein „Nicht ändern“, „Proxied (orangefarbene Wolke)“ und „Nur DNS (graue Wolke)“. Proxied oder Nur DNS setzt vorhandene Einträge bei jeder Synchronisierung auf diesen Status; „Nicht ändern“ lässt den Proxy-Status vorhandener Einträge unverändert, neue Einträge werden ohne Proxy angelegt. Im Tab Einträge lässt sich jeder A-, AAAA- oder CNAME-Eintrag zusätzlich auf Proxy oder Nur DNS stellen, was die Aufgabeneinstellung überschreibt; Standard ist „Wie Aufgabe“. Mit Proxy erreichen Besucher Cloudflare, und nur die üblichen HTTP/HTTPS-Ports funktionieren; für ein privates NAS passt meist Nur DNS. Nach dem Ändern und Speichern synchronisiert die nächste Prüfung erneut. Einträge mit Proxy verwenden immer TTL 1 (Automatisch).
- **Benutzerdefinierter Callback**: Callback-Adresse, Header und Anfragekörper können die Variablen `{ip}`, `{domain}` (vollständige Domain), `{subDomain}` (Hosteintrag), `{zone}` (Hauptdomain), `{recordType}`, `{ttl}` (600 bei TTL 0) und `{timestamp}` (aktuelle Unix-Zeit in Sekunden) verwenden; Werte in der Adresse werden URL-kodiert.

## So wird die IP ermittelt

- **URL**: Es wird eine Adresse zur Abfrage der öffentlichen IP angefragt (ersetzen Sie sie durch einen beliebigen Dienst oder hosten Sie selbst einen);
- **Netzwerkschnittstelle**: Die Adresse einer bestimmten Netzwerkschnittstelle wird direkt gelesen, geeignet für Geräte mit öffentlicher IP;
- **Befehl**: Ein Befehl wird ausgeführt und seine Ausgabe verwendet, geeignet für ungewöhnliche Netzwerkaufbauten;
- **DHCPv6-Lease** (nur IPv6): Läuft Gately auf einem OpenWrt-Router, wird die aktuelle IPv6-Adresse eines LAN-Geräts anhand seiner DUID aus den DHCPv6-Leases von odhcpd gelesen, etwa für AAAA-Einträge von LAN-Geräten. Beim Bearbeiten der Aufgabe wählen Sie das Gerät aus der Lease-Liste (mit Hostname, DUID und aktueller Adresse) oder geben die DUID direkt ein, wenn das Gerät offline ist. Gelesen wird zuerst mit `ubus call dhcp ipv6leases`, ersatzweise aus der Lease-Datei von odhcpd (`dhcp.odhcpd.leasefile`, standardmäßig `/tmp/odhcpd.leases`). Bei leerem Filter-Regex werden nur öffentliche Adressen verwendet; eine ULA (`fd00::/8`) oder Link-Local-Adresse wählen Sie ausdrücklich mit einem Regex wie `^fd`. Hat das Gerät mehrere Adressen, gewinnt die mit der längsten Restgültigkeit.

IPv4 und IPv6 werden beide unterstützt.

## Variablen im Eintragswert {#record-vars}

Eintragswerte können diese Variablen verwenden; sie werden bei jeder Synchronisierung durch die aktuellen Werte ersetzt:

- `{ipv4Addr}`, `{ipv6Addr}`: die IPv4- und IPv6-Adresse, die diese Aufgabe ermittelt (Standard, wenn der Wert eines A- oder AAAA-Eintrags leer bleibt);
- `{STUN_Name der Regel_PORT}`, `{STUN_Name der Regel_IP}`, `{STUN_Name der Regel_ADDR}`: aktueller öffentlicher Port, IP und IP:Port einer STUN-Regel; der Regelname darf Unterstriche enthalten. Zum Beispiel ein TXT-Eintrag `port={STUN_ssh_PORT}` oder ein A-Eintrag `{STUN_ssh_IP}`.

Ändert sich die öffentliche Adresse einer STUN-Regel, synchronisieren Aufgaben, die sie verwenden, sofort, statt auf die nächste Prüfung zu warten. Solange die Regel deaktiviert ist oder noch keine Verbindung hergestellt hat, wird der Eintrag in dieser Runde übersprungen und der Eintragsstatus nennt den Grund. STUN-Variablen lassen sich auch im Webhook der Aufgabe verwenden. Stehen sie nur im Webhook, wird der Webhook nach einer Adressänderung trotzdem einmal aufgerufen. Statt des Regelnamens kann auch der Regelschlüssel (key) verwendet werden.

## Einträge gesammelt hinzufügen {#batch}

Im Reiter Einträge des Aufgaben-Editors auf **Mehrere hinzufügen** klicken und eine Domain pro Zeile eingeben:

- Eine vollständige Domain oder nur den Host (etwa `emby`), der unter der **Standardzone** angelegt wird;
- Vollständige Domains werden zuerst anhand der Standardzone und der Zonen vorhandener Einträge aufgeteilt, sonst anhand des öffentlichen Suffixes (etwa `example.com.cn`); die Aufteilung zeigt die Vorschau;
- Nach der Domain können Typ und Wert folgen. Ohne Typ wird je angehaktem Typ (A, AAAA) ein Eintrag mit dem Wert `{ipv4Addr}` bzw. `{ipv6Addr}` angelegt; eine reine IP-Adresse wird je nach Adresse als A oder AAAA angelegt;
- TTL, Leitung und Notiz gelten für alle dabei hinzugefügten Einträge. Leere Zeilen und Zeilen mit `#` am Anfang werden ignoriert, mitkopierte `https://`, Ports und Pfade entfernt.

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

Zeilen, die vorhandene Einträge doppeln, werden übersprungen. Ungültige Zeilen werden mit Zeilennummer aufgeführt und müssen vor dem Hinzufügen korrigiert werden. Die Einträge erscheinen in der Tabelle des Editors und gelten nach dem Speichern der Aufgabe.

## Benachrichtigungen

Bei einer IP-Änderung oder einer fehlgeschlagenen Synchronisierung kann ein Webhook aufgerufen werden. Ist die Callback-Adresse direkt nicht erreichbar, wählen Sie im Webhook unter „Proxy“ den globalen Update-Proxy oder tragen eine Proxy-Adresse mit `http://`, `https://` oder `socks5://` ein; STUN-Traversal und HTTP-Anfragen geplanter Aufgaben bieten dieselbe Option.

**Test senden** unter dem Reiter Webhook ruft ihn einmal mit den aktuellen Eingaben auf (ohne vorher zu speichern oder zu aktivieren): IPv4 / IPv6 werden aus den IP-Quellen der Aufgabe geholt, Domain-Variablen wie `{successDomains}` verwenden die aktivierten Einträge der Aufgabe als Beispiel. Das Ergebnisfenster zeigt den Wert jeder Variable (noch nicht ermittelbare Werte sind als „Beispiel“ markiert), die tatsächlich gesendete Anfrage (URL, Header und Body nach der Ersetzung) und die Antwort und weist auf falsch geschriebene Variablennamen sowie auf referenzierte STUN-Regeln ohne öffentliche Adresse hin.

Die Benachrichtigung bei Synchronisierungsfehlern (`ddns.failed`) wird erst nach 3 aufeinanderfolgenden fehlgeschlagenen Durchläufen oder 2 fehlgeschlagenen Durchläufen über mehr als 5 Minuten gesendet, und nur einmal pro Fehlerserie; eine erfolgreiche Synchronisierung setzt den Zähler zurück. Das Protokoll hält weiterhin jeden Fehler fest. DNS-Anbieter-API-Aufrufe, die mit HTTP 5xx, Zeitüberschreitung oder Verbindungsfehler scheitern, werden bis zu 2-mal mit kurzer Wartezeit direkt wiederholt; 4xx wird nicht wiederholt.

## Notizen {#remark}

Einträge können eine Notiz haben, die beim Synchronisieren beim DNS-Anbieter gespeichert wird und in dessen Eintragsliste sichtbar ist. Ist die Eintragsnotiz leer, wird die Aufgabennotiz verwendet; sind beide leer, bleibt eine vorhandene Notiz beim Anbieter unverändert. Auch eine reine Änderung der Notiz löst eine Synchronisierung aus. Alles über 100 Zeichen wird nicht übertragen (Grenze des kostenlosen Cloudflare-Tarifs). Bei Alibaba Cloud sind Notizen auf 50 Zeichen aus Chinesisch, lateinischen Buchstaben, Ziffern und `_ - , . ，。` begrenzt; Leerzeichen und andere Symbole werden zu Unterstrichen.

Anbieter, die Notizen erhalten: Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod (China und international), Huawei Cloud. Bei anderen Anbietern wird die Notiz nur in Gately gespeichert.

## Einträge und Aufgaben löschen {#delete}

Beim Löschen eines Eintrags (Löschsymbol rechts neben dem Eintrag in der Liste oder einen gespeicherten Eintrag im Editor entfernen und speichern) oder einer Aufgabe erscheint ein Bestätigungsdialog, in dem Sie „Auch beim DNS-Anbieter löschen“ ankreuzen können:

- Ist es angekreuzt, werden zuerst die Einträge beim Anbieter gelöscht, und die Gately-Konfiguration wird nur gelöscht, wenn das für alle gelingt; schlägt einer fehl, wird der Grund angezeigt und die Gately-Konfiguration bleibt unverändert, sodass Sie es erneut versuchen oder das Kästchen abwählen können;
- Gelöscht wird nur der von Gately synchronisierte Eintrag: der mit gleichem Namen und Typ (und gleicher Leitung), dessen Wert der letzten Synchronisierung durch Gately entspricht;
- Nicht gelöscht wird, mit Angabe des Grundes, wenn Gately den Eintrag noch nie synchronisiert hat (Wert unbekannt), wenn der Wert beim Anbieter vom zuletzt synchronisierten abweicht (etwa nach einer Änderung in der Konsole) oder wenn bei Anbietern, die Datensatzgruppen verwalten (Huawei Cloud, Route 53, Gandi, NS1, GoDaddy), die Gruppe noch weitere Werte enthält; synchronisieren Sie dann zuerst einmal oder bereinigen Sie es in der Konsole des Anbieters;
- Existiert der Eintrag beim Anbieter nicht mehr, gilt das als Erfolg;
- Entfernen Sie beim Bearbeiten einer Aufgabe einen Eintrag und setzen das Häkchen, wird die zu speichernde Konfiguration zuerst geprüft; schlägt die Prüfung fehl, bleiben die Einträge beim Anbieter erhalten;
- DuckDNS kann A und AAAA nur gemeinsam löschen. Wird nur einer der beiden gelöscht, schreibt Gately die andere Adresse direkt danach zurück; die Domain hat dabei kurz keine Einträge. Vorher wird die aktuelle Adresse beim autoritativen DNS von DuckDNS geprüft; fängt das lokale Netzwerk ausgehendes DNS ab und ist die Prüfung nicht möglich, wird nichts gelöscht;
- Namecheap, DynDNS2 und der benutzerdefinierte Callback haben keine Lösch-API, daher wird die Option nicht angezeigt und der Eintrag beim Anbieter muss von Hand gelöscht werden.

Die Voreinstellung des Kästchens legen Sie in den Globalen Einstellungen fest.

## Globale Einstellungen {#settings}

Die Globalen Einstellungen im Menü „Mehr“ der Seitenkopfzeile enthalten:

- **Modul aktivieren**: Solange es deaktiviert ist, wird die IP nicht geprüft und kein DNS-Eintrag aktualisiert;
- **Auch beim Anbieter löschen**: Voreinstellung des Kästchens „Auch beim DNS-Anbieter löschen“ beim Löschen eines Eintrags oder einer Aufgabe. Standardmäßig aus, beim Löschen jederzeit änderbar.

## Empfehlungen

- Legen Sie beim DNS-Anbieter einen Schlüssel für ein Unterkonto an, der auf das Bearbeiten von DNS-Einträgen beschränkt ist. Vermeiden Sie den Schlüssel des Hauptkontos;
- Klicken Sie nach dem Anlegen einer Aufgabe auf „Sync erzwingen“, um zu prüfen, ob der Eintrag aktualisiert wurde;
- Einen nicht mehr benötigten Eintrag entfernen Sie direkt über das Löschsymbol rechts neben dem Eintrag in der Liste, ohne den Editor zu öffnen; eine Aufgabe behält mindestens einen Eintrag, und wie der DNS-Eintrag beim Anbieter mitgelöscht wird, steht unter [Einträge und Aufgaben löschen](#delete);
- Ist die Aufgabenliste leer, können Sie mit einem häufigen Fall beginnen: „Cloudflare, IPv4 zu Hause“, „Alibaba Cloud, IPv4 + IPv6“ oder „DNSPod, nur IPv6“ öffnen jeweils ein vorausgefülltes Aufgabenformular;
- Host-Einträge werden in Kleinbuchstaben gespeichert und an die Anbieter gesendet (auch bei älteren Konfigurationen); A-/AAAA-Werte werden als Adressen verglichen, sodass eine IPv6-Adresse in ausgeschriebener Form oder in Großbuchstaben nicht als Änderung gilt;
- Die Adresse zur Abfrage der öffentlichen IP hängt von keinem vom Projekt betriebenen Dienst ab und lässt sich jederzeit in einer Aufgabe ändern.

## Gruppen und Sortierung

Aufgaben können eine „Gruppe“ erhalten (höchstens 64 Zeichen). Die Liste zeigt Gruppen als einklappbare Abschnitte: Gruppen erscheinen in der Reihenfolge ihres ersten Auftretens, Aufgaben ohne Gruppe stehen am Ende, und der eingeklappte Zustand wird im Browser gespeichert. Das Suchfeld oben auf der Seite filtert Aufgaben und Einträge: Passen Name, Gruppe, Bemerkung oder Anbieter einer Aufgabe, werden alle ihre Einträge angezeigt, sonst nur die Einträge, deren Domain, Typ, Gruppe, Bemerkung oder aktueller Wert passt; während der Suche werden eingeklappte Aufgabenkarten und Eintragsgruppen automatisch aufgeklappt.

Mit „Sortieren“ wechseln Sie in den Sortiermodus. Mit den Pfeilen verschieben Sie Aufgaben nach oben oder unten oder ganze Gruppen. Markieren Sie mehrere und ziehen Sie einen davon, um alle zusammen zu verschieben; auf einem Eintrag oder dem Kopf einer anderen Gruppe abgelegt, wechseln sie in diese Gruppe. Die Werkzeugleiste verschiebt die markierten Einträge in einem Schritt in eine Gruppe oder entfernt sie aus ihrer Gruppe, wenn der Name leer bleibt. Reihenfolge und Gruppen wirken sich nur auf die Liste aus; Änderungen starten die Aufgaben nicht neu.

Fahren Sie über einen Gruppenkopf und klicken Sie auf den Stift, um die Gruppe umzubenennen: Alle Einträge erhalten den neuen Namen und behalten Position und Reihenfolge. Ein bereits verwendeter Name führt die beiden Gruppen nach einer Bestätigung zusammen.

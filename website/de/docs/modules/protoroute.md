# Protokoll-Routing

Mehrere Dienste teilen sich einen öffentlichen Port (zum Beispiel eine Website, ein VPN, SSH und Remotedesktop, alle auf 443). Gately erkennt das Protokoll an den ersten Daten, die der Client sendet, prüft dann bei TLS die Domain (SNI) und ALPN im Handshake bzw. bei HTTP den Host und reicht die gesamte Verbindung an das passende Backend durch. Dabei wird nichts entschlüsselt oder terminiert, die TLS-Zertifikate bleiben also auf den Backends. Das leistet dasselbe wie die `req_ssl_sni`-Regeln von haproxy zusammen mit sslh.

Routing nach Domain (SNI-Routing) ist ein Fall davon: Fügen Sie eine TLS-Route hinzu und tragen Sie ihre Domains ein.

Jede Regel hat:

- Lauschen: das Protokoll (nur TCP; tcp ist Dual-Stack, tcp4 / tcp6 jeweils eine Adressfamilie), die Listen-Adresse und die Listen-Ports (`443`, `443,8443` oder ein Bereich);
- Routen: Jede Route hat ein Protokoll, einen Namen, Zieladressen (mehrere Adressen werden der Reihe nach probiert, mit Failover), einen optionalen Zielport (leer bedeutet den Listen-Port) und eine PROXY-Protokoll-Einstellung (aus, v1 oder v2). Die PROXY-Einstellung gehört zur Route, weil manche Backends sie verlangen und andere sie ablehnen;
- Ein Standardziel: die eigenen Zieladressen, Zielports und die PROXY-Protokoll-Einstellung der Regel; es wird genutzt, wenn keine Route passt oder das Protokoll nicht erkannt wird;
- Ein Erkennungs-Timeout: wie viele Sekunden auf erkennbare Daten vom Client gewartet wird; 0 bedeutet den Standard von 5 Sekunden.

Jeder Port begrenzt außerdem die gleichzeitigen Verbindungen einer einzelnen Quelle (eine IPv4-Adresse oder ein IPv6-/64), standardmäßig auf die Hälfte der max. Verbindungen; in einer Regel über „Max. Verbindungen pro Quelle“ oder als Standard in den globalen Einstellungen änderbar. Loopback- und private Adressen werden nicht begrenzt; Verbindungen ohne Daten behandelt das Erkennungs-Timeout. Lässt ein öffentliches Relay oder ein vorgeschalteter Proxy alle Besucher als dieselbe Quelle erscheinen, tragen Sie dessen Adresse (IP oder CIDR) in den globalen Einstellungen unter „Quellen ohne Limit pro Quelle“ ein.

## Erkannte Protokolle

| Routenprotokoll | Erkannt an | Weitere Zuordnung |
| --- | --- | --- |
| TLS | Dem TLS-Handshake-Record (ClientHello) | Domain (SNI), ALPN |
| HTTP | Der Methode und der `HTTP/`-Version in der Request-Zeile, einschließlich CONNECT, WebDAV-Methoden und HTTP/2 mit Prior Knowledge (h2c) | Domain (Host-Header) |
| SSH | Dem Versionsstring des Clients `SSH-` | — |
| RDP (Remotedesktop) | Dem TPKT-Header und der X.224-Verbindungsanfrage | — |
| SOCKS4 / SOCKS5 | SOCKS4- und SOCKS4a-Anfragen sowie der SOCKS5-Methodenaushandlung | — |
| OpenVPN (TCP) | Dem Hard-Reset-Paket des Clients, einschließlich tls-auth, tls-crypt und tls-crypt-v2 | — |
| XMPP | Einer XML-Deklaration oder `<stream:stream` | — |
| MQTT | Dem CONNECT-Paket (3.1, 3.1.1, 5.0) | — |
| PostgreSQL | Der Startup-Nachricht, SSLRequest und GSSENCRequest | — |
| Minecraft (Java Edition) | Dem Handshake-Paket; dem Serverlisten-Ping von 1.6 und älter | Serveradresse |
| RTSP | Der Version `RTSP/1.0` oder `RTSP/2.0` in der Request-Zeile (IP-Kameras, NVRs) | — |
| SIP | Der Version `SIP/2.0` in der Request-Zeile (TCP) | — |
| Redis | Befehlen, die als RESP-Arrays gesendet werden | — |
| AMQP | Dem Protokoll-Header `AMQP` (0-9-1 und 1.0, RabbitMQ und andere) | — |
| SMB | SMB1-, SMB2- und SMB3-Negotiate-Anfragen in einer NetBIOS-Session-Nachricht | — |
| Git | Der ersten pkt-line des `git://`-Protokolls (git daemon) | — |
| IRC | Dem Befehl CAP, PASS, NICK oder USER, den ein Client zuerst sendet | — |
| ADB | Der CNXN-Nachricht der Android Debug Bridge (adb connect) | — |
| BitTorrent | Einem unverschlüsselten Peer-Handshake | — |
| Warte-Timeout | Der Client sendet innerhalb des Erkennungs-Timeouts nichts | — |

## Zuordnung

TLS-, HTTP- und Minecraft-Routen werden per Domain zugeordnet (Minecraft nutzt die Serveradresse aus dem Handshake, die der Client eingegeben hat; Daten, die Forge, BungeeCord oder TCPShield anhängen, werden ignoriert): zuerst exakte Domains (`vpn.example.com`), dann die längste Wildcard (`*.example.com`, beliebige Tiefe), dann `*` (jede Verbindung, die eine Domain mitbringt) und zuletzt Routen ohne Domain (alle Verbindungen dieses Protokolls, auch solche ohne SNI oder Host). Groß- und Kleinschreibung spielt bei Domains keine Rolle. Beim Speichern werden Domains kleingeschrieben und internationalisierte Domains in Punycode umgewandelt; Werte mit Port, Pfad oder `@` werden abgelehnt.

TLS-Routen können außerdem ALPN-Werte enthalten: Die Route passt dann nur, wenn der Client einen davon anbietet. Bei gleicher Domain haben Routen mit ALPN Vorrang; passt das ALPN nicht, geht die Suche bei allgemeineren Domains weiter. So lässt sich etwa `acme-tls/1` an das Programm schicken, das die TLS-ALPN-01-Zertifikatsprüfung beantwortet, oder `postgresql` an direkte TLS-Verbindungen von PostgreSQL 17. Innerhalb eines Protokolls kann eine Domain (mit einem bestimmten ALPN) nur zu einer Route gehören; alle anderen Protokolle erlauben je eine Route.

„Warte-Timeout“ ist für Protokolle gedacht, bei denen der Server zuerst sendet, etwa VNC, MySQL, FTP, SMTP, POP3 und IMAP: Ihre Clients verbinden sich und warten auf den Server, Gately empfängt also nichts und kann sie nicht unterscheiden. Pro Port lässt sich deshalb nur eines davon an die Route „Warte-Timeout“ schicken, und diese Verbindungen werden nach Ablauf des Erkennungs-Timeouts weitergeleitet. Der Erkennungs-Timeout erlaubt eine Nachkommastelle: TLS-, SSH-, HTTP- und ähnliche Clients senden ihr erstes Paket wenige Millisekunden nach dem Handshake, mit einer Route „Warte-Timeout“ genügen also 0,3–1 Sekunden, und so kurz warten dann auch VNC und ähnliche Verbindungen.

Diese Verbindungen gehen an das Standardziel: Keine Route passt; die Daten gehören zu keinem der obigen Protokolle (zum Beispiel Protokolle ohne Signatur wie Shadowsocks, VMess oder verschlüsseltes BitTorrent sowie Protokolle, deren erstes Paket nur aus einem Längenfeld besteht und sich leicht mit anderen verwechseln lässt, etwa MongoDB oder DNS over TCP); das ClientHello lässt sich nicht parsen; oder der Client sendet nichts und es gibt keine Route „Warte-Timeout“. Ohne Standardziel werden diese Verbindungen geschlossen und als „getrennt“ gezählt. Ein Client, der die Verbindung vor Abschluss der Erkennung abbricht, wird verworfen.

## Verteilung nach Request-Header {#headers}

Neben Domains kann eine HTTP-Route **Header-Bedingungen** haben, etwa um curl und Browser per `User-Agent` an verschiedene Backends zu schicken. Schreiben Sie bei den Header-Bedingungen der Route je Zeile ein `Name: Wert`; eine Route greift nur, wenn **alle** ihre Zeilen passen. In der API ist das das Feld `headers` der Route: `[{"name": "User-Agent", "value": "*curl*"}]`.

- Werte unterscheiden nicht zwischen Groß- und Kleinschreibung. `*` steht für beliebige Zeichen, ohne `*` muss der Wert vollständig übereinstimmen, ein einzelnes `*` heißt nur, dass der Header vorhanden sein muss. Kommt ein Header mehrfach vor, genügt eine passende Zeile.
- Bei derselben Domain werden Routen mit Header-Bedingungen vor Routen ohne Bedingungen geprüft, in der Reihenfolge der Routenliste; die erste Route, deren Bedingungen alle passen, gewinnt. Passt keine, gilt die Route ohne Bedingung dieser Domain, danach allgemeinere Domains.
- Eine Route hat höchstens 4 Bedingungen; ein Wert hat höchstens 128 Zeichen und höchstens 4 `*`. Für Host dient das Domainfeld. Zwei aktive Routen mit gleicher Domain und gleichen Bedingungen werden abgelehnt, weil die zweite nie greifen könnte.
- Nur unverschlüsseltes HTTP verrät Header; bei verschlüsseltem HTTPS sieht diese Ebene nur Domain (SNI) und ALPN. HTTP/2 im Klartext (h2c) hat keine HTTP/1-Header und kann nur Routen ohne Header-Bedingungen nutzen.
- Header setzt der Client selbst – geeignet zur Unterscheidung von Client-Typen, nicht als Authentifizierung.
- Eine Regel mit Header-Bedingungen liest den ganzen Request-Header (bis 32 KB) innerhalb des Erkennungs-Timeouts, bevor sie verteilt; Regeln ohne Header-Bedingungen verteilen weiterhin, sobald Host gelesen ist.
- Die Verteilung wird pro Verbindung entschieden: Nur die erste Anfrage einer Verbindung wird geprüft, weitere Anfragen auf derselben Keep-alive-Verbindung gehen an dasselbe Ziel. Von einem Header werden höchstens die ersten 4 Vorkommen verwendet, jeder Wert wird auf 256 Zeichen gekürzt, und ein Header-Block über 32 KB wird anhand des gelesenen Teils beurteilt. Clients können Header beliebig setzen und die Bedingungen umgehen; die Verteilung nach Header eignet sich daher nicht zum Sperren von Crawlern oder als Sicherheitsmaßnahme – dafür die Zugriffskontrolle oder die WAF des Webdienstes verwenden.

## Routen vorübergehend deaktivieren

Jede Route hat links einen Schalter, und die Routenzeilen auf der Regelkarte lassen sich direkt umschalten. Eine deaktivierte Route behält alle Einstellungen, passt aber nicht mehr; Verbindungen, die sie getroffen hätten, gehen nach den obigen Regeln an allgemeinere Routen oder das Standardziel. Deaktivierte Routen werden bei der Konfliktprüfung für Domains, ALPN und Protokolle ignoriert, sodass Sie für dieselbe Domain oder dasselbe Protokoll eine aktive und mehrere deaktivierte Ausweichrouten behalten und das Backend nur per Schalter wechseln können. Deaktivierte Routen werden weiterhin validiert. Das Umschalten ist ein Hot-Update: Listener werden nicht unterbrochen, Trefferzahlen bleiben erhalten und zählen nach dem erneuten Aktivieren weiter. In der API ist dies das Feld `disabled` der Route, standardmäßig aktiviert.

## Ziele über einen Proxy verbinden {#upstream-proxy}

Ist ein Ziel nur über einen Proxy erreichbar, tragen Sie die Proxy-Adresse im Feld „Ziele über einen Proxy verbinden“ der Regel ein: Zulässig sind Adressen mit `http://`, `https://` und `socks5://` (`socks5h://`), optional mit `Benutzer:Passwort@`; leer lassen verbindet direkt; mit `update` wird der Update-Proxy aus den Einstellungen verwendet. Die Einstellung gilt für alle Routen der Regel und für das Standardziel. HTTP- und HTTPS-Proxys nutzen einen CONNECT-Tunnel, Domainnamen löst der Proxy auf. Das Passwort in der Proxy-Adresse wird in der Oberfläche und in der API maskiert; wird die Maske unverändert gespeichert, bleibt das gespeicherte Passwort erhalten.

Ist der Proxy nicht erreichbar oder lehnt er die Verbindung ab, wird die Verbindung des Besuchers geschlossen und der Grund im Protokoll vermerkt.

## Hinweise

- Nur TCP. UDP-Verkehr wie HTTP/3 (QUIC) oder WireGuard wird nicht geroutet; verwenden Sie dafür eine eigene Regel;
- Die verschlüsselten Varianten von SIP, Redis, AMQP, IRC und ähnlichen Protokollen laufen über TLS; leiten Sie sie mit TLS-Routen nach Domain oder ALPN weiter;
- Das ClientHello darf auf mehrere TLS-Records verteilt und bis zu 64 KB groß sein; Request-Zeilen von HTTP, RTSP und SIP dürfen bis zu 8 KB lang sein, und bei HTTP werden bis zu 32 KB Request-Header gelesen, um den Host zu finden;
- Jede Verbindung wird einmal erkannt, spätere Anfragen auf derselben HTTP-Keep-alive-Verbindung gehen also an das zuerst gewählte Backend;
- Die Regelkarte zeigt, wie viele Verbindungen jede Route und das Standardziel erhalten haben; Debug-Einträge im Laufzeit-Log halten für jede Verbindung das erkannte Protokoll, SNI, ALPN oder den Host fest;
- Bei einer Hot-Aktualisierung der Regel (Notiz, Routen, Standardziel, Quell-IP-Liste usw.) behalten Routen mit gleichem Protokoll, gleichen Domains und gleichem ALPN ihre Trefferzahl, auch wenn sie verschoben, umbenannt oder auf ein neues Ziel gesetzt werden; neue Routen und Routen mit geändertem Protokoll, geänderten Domains oder geändertem ALPN beginnen bei 0; nach Deaktivieren und erneutem Aktivieren oder einem Neustart der Regel beginnen alle Zähler bei 0;
- Änderungen an Routen, Standardziel und Erkennungs-Timeout gelten sofort, ohne den Listener anzuhalten, und offene Verbindungen bleiben bestehen.
- Jede Regel kann eine Quell-IP-Zulassungs- oder Sperrliste nutzen (auch mit abonnierten IP-Listen der Webdienste), geprüft vor der Protokollerkennung: Eine durchgefallene Verbindung wird geschlossen, ohne Daten zu lesen, und zählt nicht als Routentreffer; Sperren des Einbruchschutzes haben Vorrang. Das Bearbeiten der Liste unterbricht das Lauschen nicht, die Regelkarte zeigt die Zahl der Abweisungen. Die Bedienung entspricht der [Portweiterleitung](/de/docs/modules/portforward#quell-ip-zugriffskontrolle). Jede Regel kann zusätzlich eine **Vorrangige Sperrliste** (`ipDenyList` / `ipDenySets`) haben, die unabhängig vom Zulassungs- oder Sperrlisten-Modus arbeitet: Eine passende Quelle wird immer abgelehnt, noch vor beiden Listen, und eine Adresse, die auch in der Zulassungsliste steht, wird ebenfalls abgelehnt. Sie nimmt manuelle IPs oder Subnetze und abonnierte Listen auf, für „erst sperren, dann zulassen“, etwa wenn ein Feed bösartiger IPs abonniert ist und nur eigene Subnetze durchgelassen werden.
- Die ganze Regel oder einzelne Routen können „Knock erforderlich“ verlangen: Nur Quellen, die erfolgreich mit fwknop geklopft haben, dürfen sie nutzen. Mit einer Route „Port-Knocking“ (Protokoll `spa`) kann der Client Knock-Pakete mit `fwknop -P tcp` an denselben Port senden, sodass nur dieser eine Port nach außen offen ist. Details unter [Port-Knocking](/de/docs/modules/knock#gately-entries).

## Beispiel: haproxy ersetzen

Ein haproxy-Setup wie dieses:

```text
frontend https
    bind 192.0.2.10:443
    mode tcp
    tcp-request inspect-delay 5s
    tcp-request content accept if { req_ssl_hello_type 1 }
    use_backend ocserv if { req_ssl_sni -i tz.example.com }
    default_backend web
backend ocserv
    server ocserv 127.0.0.1:443 send-proxy-v2
backend web
    server web 127.0.0.1:8443 send-proxy-v2
```

wird zu einer Gately-Regel:

| Einstellung | Wert |
| --- | --- |
| Protokoll | TCP |
| Listen-Adresse / Port | `192.0.2.10` / `443` |
| Route `ocserv` | Protokoll TLS, Domain `tz.example.com`, Ziel `127.0.0.1`, Port `443`, PROXY v2 |
| Standardziel | `127.0.0.1`, Zielport `8443`, PROXY v2 |

Setzen Sie die Listen-Adresse auf die öffentliche Adresse des Servers, damit es nicht zu Konflikten mit Backends kommt, die auf `127.0.0.1:443` lauschen. Um Websites mit Gately selbst auszuliefern, fügen Sie auf `127.0.0.1:8443` einen Listener der [Web-Dienste](/de/docs/modules/web) hinzu, mit aktiviertem „PROXY-Protokoll akzeptieren“ und `127.0.0.0/8` in den vertrauenswürdigen PROXY-Quellen. Beenden Sie haproxy, bevor Sie die Regel aktivieren, denn nur ein Programm kann den Port belegen.

Ein zusätzlicher Port ist nicht nötig: Wählen Sie bei einer Route oder beim Standardziel „Lokaler Web-Listener“ als Ziel, dann wird die Verbindung innerhalb des Prozesses direkt an diesen Web-Listener übergeben. Sie läuft nicht über einen Loopback-Socket, der Webdienst braucht keinen eigenen Port `8443`, es wird kein PROXY-Protokoll konfiguriert, und die Site sieht die echte IP des Besuchers. Zieladressen, Ports und PROXY-Protokoll entfallen bei dieser Auswahl; läuft der Listener nicht, wird die Verbindung getrennt. Das gilt für HTTPS und HTTP über TCP; HTTP/3 über UDP braucht weiterhin eine eigene Regel.

## Beispiel: sslh ersetzen

Diese sslh-Argumente:

```text
sslh --listen 0.0.0.0:443 --timeout 2 \
     --ssh 127.0.0.1:22 --openvpn 127.0.0.1:1194 --tls 127.0.0.1:8443
```

ergeben eine Gately-Regel:

| Einstellung | Wert |
| --- | --- |
| Protokoll | TCP |
| Listen-Adresse / Port | leer / `443` |
| Erkennungs-Timeout | `2` |
| Route `ssh` | Protokoll SSH, Ziel `127.0.0.1`, Port `22` |
| Route `vpn` | Protokoll OpenVPN, Ziel `127.0.0.1`, Port `1194` |
| Route `web` | Protokoll TLS, ohne Domains, Ziel `127.0.0.1`, Port `8443` |
| Route `vnc` (optional) | Protokoll Warte-Timeout, Ziel `127.0.0.1`, Port `5900` |

sslh schickt Verbindungen nach dem Timeout standardmäßig an SSH. Gately erkennt SSH sofort an seinem Versionsstring `SSH-`, sodass der Timeout einem Dienst zur Verfügung steht, bei dem der Server zuerst sendet, etwa VNC. Sie können weitere Routen für RDP, SOCKS und HTTP hinzufügen oder TLS nach Domain auf mehrere Backends verteilen.

## Upgrade von der Portweiterleitung

Das Protokoll-Routing war früher der Modus „SNI-Routing“ von Portweiterleitungsregeln. Beim ersten Start nach dem Upgrade wandern SNI-Routing-Regeln der Portweiterleitung automatisch in das Modul Protokoll-Routing: Jede Regel behält ihren Key, Namen, Aktivierungsstatus, ihre Gruppe und alle Routen, und die bisherigen Routen werden zu TLS-Routen. War das Modul Portweiterleitung deaktiviert, wird auch das Protokoll-Routing deaktiviert; API-Tokens mit Zugriff auf die Portweiterleitung erhalten dieselbe Zugriffsstufe für das Protokoll-Routing.

Verwalten Sie diese Regeln nach der Migration über `/api/protoroute/rules`: Das Routenfeld heißt jetzt `routes` statt `sniRoutes`, und das Feld `mode` entfällt; an `/api/portforward/rules` gesendete Routing-Regeln werden abgelehnt. Die Metriken heißen jetzt `gately_protoroute_*`; siehe [Monitoring](/de/docs/reference/monitoring).

## Firewall-Port freigeben {#auto-firewall}

Mit „Firewall-Port freigeben“ gibt Gately in der Firewall dieses Hosts nur die Ports frei, auf denen die Regel erfolgreich lauscht: Aufeinanderfolgende Ports werden zu einer Regel zusammengefasst, IPv4 / IPv6 richten sich nach den Protokollen der Regel, und mit gesetzter Listen-Adresse werden nur Verbindungen zu dieser Adresse freigegeben. Beim Deaktivieren oder Löschen der Regel wird die Freigabe entfernt. Einsatzfälle, unterstützte Firewalls und die Freigabe von Hand stehen unter [Web-Dienste · Firewall-Port freigeben](/de/docs/modules/web#auto-firewall).

## Hinweis zur Bereitstellung

Das Protokoll-Routing lauscht direkt auf Ports des Hosts; bei Docker empfehlen wir `--network host`.

## Gruppen und Sortierung

Regeln können eine „Gruppe“ erhalten. Gruppieren, Sortieren und Suchen funktionieren wie in der [Portweiterleitung](/de/docs/modules/portforward#gruppen-und-sortierung); das Suchfeld filtert nach Name, Gruppe, Listen-Port, Ziel, Domain oder Routenprotokoll.

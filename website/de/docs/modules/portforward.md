# Portweiterleitung

Leiten Sie einen Port, auf dem Gately lauscht, an ein anderes Gerät oder einen anderen Dienst weiter.

## Funktionen

- TCP und UDP;
- IPv4 und IPv6, auch mit Weiterleitung zwischen v4 und v6;
- Portbereiche und mehrere Ports;
- Mehrere Ziele mit Failover;
- Verbindungslimits;
- Traffic-Statistiken und Laufzeit-Logs;
- Senden des PROXY-Protokolls (v1 / v2) an das Ziel, damit nachgelagerte Dienste die echte Client-Adresse erhalten;
- Quell-IP-Zugriffskontrolle (Zulassungs- / Sperrliste), die auch abonnierte IP-Listen der Webdienste nutzen kann;
- Um einen Port wie 443 nach Domain oder Protokoll zwischen mehreren Diensten zu teilen, verwenden Sie das [Protokoll-Routing](/de/docs/modules/protoroute).

## PROXY-Protokoll

Die Portweiterleitung leitet TCP nur weiter, daher sieht der nachgelagerte Dienst standardmäßig nur die Adresse von Gately selbst. Setzen Sie in der Regel „PROXY-Protokoll“ auf v1 oder v2, sendet Gately nach dem Verbindungsaufbau zum Ziel zuerst einen PROXY-Header. Der nachgelagerte Dienst erhält so die echte Client-Adresse für Logs, Ratenbegrenzung und Zugriffskontrolle.

Das Ziel muss die passende Empfangsoption aktiviert haben, sonst wird die Verbindung abgelehnt, zum Beispiel:

- haproxy: `bind 192.168.1.8:4434 accept-proxy`;
- nginx: `listen 4435 ssl proxy_protocol;`;
- Gately-Web-Dienst: im Listener „PROXY-Protokoll akzeptieren“ aktivieren und die Quelle zu den vertrauenswürdigen PROXY-Quellen hinzufügen.

Die Option wirkt nur auf TCP; UDP-Weiterleitungen sind nicht betroffen.

## Ziele über einen Proxy verbinden {#upstream-proxy}

Ist ein Ziel nur über einen Proxy erreichbar, tragen Sie die Proxy-Adresse im Feld „Ziele über einen Proxy verbinden“ der Regel ein: Zulässig sind Adressen mit `http://`, `https://` und `socks5://` (`socks5h://`), optional mit `Benutzer:Passwort@`; leer lassen verbindet direkt; mit `update` wird der Update-Proxy aus den Einstellungen verwendet. HTTP- und HTTPS-Proxys nutzen einen CONNECT-Tunnel, Domainnamen löst der Proxy auf. Das Passwort in der Proxy-Adresse wird in der Oberfläche und in der API maskiert; wird die Maske unverändert gespeichert, bleibt das gespeicherte Passwort erhalten.

Die Option gilt nur für TCP; die UDP-Weiterleitung verbindet weiterhin direkt mit dem Ziel. Ist der Proxy nicht erreichbar oder lehnt er die Verbindung ab, wird die Verbindung des Besuchers geschlossen und der Grund im Protokoll vermerkt.

## Quell-IP-Zugriffskontrolle

Jede Regel kann eine Zulassungs- oder Sperrliste nutzen, die anhand der Quell-IP entscheidet, ob weitergeleitet wird. Die Liste besteht aus von Hand eingetragenen IPs / Subnetzen und den abonnierten IP-Listen der Webdienste; ein Treffer in einem davon gilt als auf der Liste. Abonnierte Listen lädt das Webdienste-Modul regelmäßig herunter, eine Aktualisierung wirkt sofort, und bis zum ersten erfolgreichen Download gilt eine Liste als leer. Jede Regel kann zusätzlich eine **Vorrangige Sperrliste** (`ipDenyList` / `ipDenySets`) haben, die unabhängig vom Zulassungs- oder Sperrlisten-Modus arbeitet: Eine passende Quelle wird immer abgelehnt, noch vor beiden Listen, und eine Adresse, die auch in der Zulassungsliste steht, wird ebenfalls abgelehnt. Sie nimmt manuelle IPs oder Subnetze und abonnierte Listen auf, für „erst sperren, dann zulassen“, etwa wenn ein Feed bösartiger IPs abonniert ist und nur eigene Subnetze durchgelassen werden.

- Die Prüfung erfolgt, bevor das Ziel verbunden wird: Eine TCP-Verbindung, die durchfällt, wird geschlossen; UDP wird pro Paket geprüft, durchgefallene Pakete werden verworfen, und die von Clients in bestehenden Sitzungen gesendeten Pakete folgen einer geänderten Liste sofort;
- Sperren des Einbruchschutzes haben Vorrang: Eine gesperrte Adresse wird auch innerhalb eines zugelassenen Subnetzes abgewiesen;
- Das Bearbeiten der Liste unterbricht das Lauschen nicht, bestehende TCP-Verbindungen bleiben unberührt;
- Die Regelkarte zeigt, wie oft Quellen seit dem Start von Gately abgewiesen wurden (Verbindungen bei TCP, Pakete bei UDP), und die Debug-Stufe des Laufprotokolls vermerkt jede Abweisung;
- Steht ein Reverse Proxy oder eine andere Weiterleitung vor der Regel, sieht Gately deren Adresse als Quelle;
- Zusätzlich lässt sich eine Port-Knocking-Regel als „Knock erforderlich“ wählen: Die Quelladresse muss zuerst erfolgreich mit fwknop klopfen und darf erst innerhalb der Freigabedauer neue Verbindungen aufbauen; zusammen mit einer Liste müssen beide erfüllt sein. Firewall-Rechte sind dafür nicht nötig, siehe [Port-Knocking](/de/docs/modules/knock#gately-entries).

Beim Import aus Lucky wird auch der Sicherheitsmodus der Regel übernommen: Der Zulassungslistenmodus übernimmt die IPs / Subnetze der „Whitelist“ des Lucky-IP-Filters, der Sperrlistenmodus die „Blacklist“ und die „globale Blacklist“. Laden Sie im selben Import `lucky_ipfilter.lkcf` (oder eine vollständige Sicherung) hoch; Einträge aus der IP-Datenbank, automatisch erfasste Einträge und Adressbereiche lassen sich nicht importieren, das Importergebnis weist darauf hin. Ist der Sicherheitsmodus aus, wird keine Liste gesetzt; verweist er auf eine eigene IP-Filterregel, entscheidet deren Aktion: Zulassen wird als Zulassungsliste, Ablehnen als Sperrliste importiert (ebenfalls mit der globalen Blacklist zusammengeführt).

## Typische Szenarien

- Dienstports eines NAS über einen einzigen Einstiegspunkt bereitstellen;
- Datenverkehr zwischen IPv6 und IPv4 überbrücken;
- Für einen Dienst ein primäres und ein Standby-Backend einrichten.

Ist die Regelliste leer, können Sie mit einem häufigen Fall beginnen: „SSH zu einem NAS“, „Windows-Remotedesktop“ oder „Web-Verwaltungsseite eines Geräts“ öffnen jeweils ein vorausgefülltes Regelformular.

## Firewall-Port freigeben {#auto-firewall}

Mit „Firewall-Port freigeben“ gibt Gately in der Firewall dieses Hosts nur die Ports frei, auf denen die Regel erfolgreich lauscht: Aufeinanderfolgende Ports werden zu einer Regel zusammengefasst, TCP / UDP und IPv4 / IPv6 richten sich nach den Protokollen der Regel, und mit gesetzter Listen-Adresse werden nur Verbindungen zu dieser Adresse freigegeben. Beim Deaktivieren oder Löschen der Regel wird die Freigabe entfernt. Einsatzfälle, unterstützte Firewalls und die Freigabe von Hand stehen unter [Web-Dienste · Firewall-Port freigeben](/de/docs/modules/web#auto-firewall).

## Hinweis zur Bereitstellung

Die Portweiterleitung lauscht direkt auf Ports des Hosts. Bei Docker-Bereitstellungen empfehlen wir `--network host`.

## Gruppen und Sortierung

Regeln können eine „Gruppe“ erhalten (höchstens 64 Zeichen). Die Liste zeigt Gruppen als einklappbare Abschnitte: Gruppen erscheinen in der Reihenfolge ihres ersten Auftretens, Regeln ohne Gruppe stehen am Ende, und der eingeklappte Zustand wird im Browser gespeichert. Das Suchfeld oben auf der Seite filtert nach Name, Gruppe, Listen-Port oder Ziel.

Mit „Sortieren“ wechseln Sie in den Sortiermodus. Mit den Pfeilen verschieben Sie Regeln nach oben oder unten oder ganze Gruppen. Markieren Sie mehrere und ziehen Sie einen davon, um alle zusammen zu verschieben; auf einem Eintrag oder dem Kopf einer anderen Gruppe abgelegt, wechseln sie in diese Gruppe. Die Werkzeugleiste verschiebt die markierten Einträge in einem Schritt in eine Gruppe oder entfernt sie aus ihrer Gruppe, wenn der Name leer bleibt. Reihenfolge und Gruppen wirken sich nur auf die Liste aus; Änderungen starten die Weiterleitung nicht neu, offene Verbindungen bleiben bestehen.

Fahren Sie über einen Gruppenkopf und klicken Sie auf den Stift, um die Gruppe umzubenennen: Alle Einträge erhalten den neuen Namen und behalten Position und Reihenfolge. Ein bereits verwendeter Name führt die beiden Gruppen nach einer Bestätigung zusammen.

## Verbindungslimits und leere Verbindungen

Neben „Max. Verbindungen“ begrenzt jeder TCP-Port die gleichzeitigen Verbindungen einer einzelnen Quelle (eine IPv4-Adresse oder ein IPv6-/64): standardmäßig auf die Hälfte der max. Verbindungen (128 beim Standard von 256); in einer Regel über „Max. Verbindungen pro Quelle“ oder als Standard in den globalen Einstellungen änderbar. Loopback- und private Adressen werden nicht begrenzt. Verbindungen über dem Limit werden sofort geschlossen, das Laufprotokoll vermerkt das höchstens alle 10 Sekunden. Lässt ein öffentliches Relay oder ein vorgeschalteter Proxy alle Besucher als dieselbe Quelle erscheinen, tragen Sie dessen Adresse (IP oder CIDR) in den globalen Einstellungen unter „Quellen ohne Limit pro Quelle“ ein.

Eine TCP-Verbindung, auf der innerhalb des „Zeitlimits für erste Daten“ (globale Einstellung, standardmäßig 60 Sekunden) keine Seite Daten sendet, wird geschlossen und gibt ihren Platz frei; Protokolle, bei denen der Server zuerst sendet (SSH, FTP, MySQL), und solche, bei denen der Client zuerst sendet (HTTP, TLS), tauschen sofort Daten aus und sind nicht betroffen. Für Protokolle, bei denen beide Seiten nach dem Verbindungsaufbau lange schweigen, den Wert erhöhen (bis 3600 Sekunden).

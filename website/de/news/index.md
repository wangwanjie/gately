---
title: Änderungsprotokoll
description: Release-Ankündigungen und Versionshinweise zu jeder Gately-Version.
---

# Änderungsprotokoll

Unten stehen die Ankündigungen zu wichtigen Releases. Alle Änderungen und Downloads jeder Version finden Sie unter [GitHub Releases](https://github.com/wangwanjie/gately/releases).

## [v0.8.4](/de/news/v0.8.4)

2. Januar 2027 · Geteilte Benutzer können sich ausschließlich per Passkey anmelden; Definitionen von Tailscale Services werden automatisch angelegt, aktualisiert und gelöscht; Zugriffsprotokolle können zusätzliche Anfrage-Header erfassen; die Netzwerktopologie fasst gleiche Domains auf mehreren Ports zusammen; Zertifikate erhalten einen frei wählbaren Anzeigenamen; getrennte SMB-Clients blockieren keine Dateien mehr; behoben: API-Tokens konnten über die Verfügbarkeitsüberwachung das interne Netz ausspähen.

## [v0.8.3](/de/news/v0.8.3)

31. Dezember 2026 · Behebt zwei schwerwiegende Sicherheitslücken (Identitätsvortäuschung bei der GitHub-Anmeldung und Umgehung der Site-Authentifizierung über Pfadvarianten), ein baldiges Upgrade wird empfohlen; Ratenbegrenzung pro Pfad, ASN-Filter und ein Anfrage-Vorfilter für Sites; Pfadregeln können ein Navigationspanel, eine Weiterleitung oder statische Dateien ausliefern; Tailscale Services geben jeder Anwendung einen eigenen Namen; Laufzeitprotokolle lassen sich an syslog weiterleiten; Wildcard-Zertifikate mit DuckDNS; Docker-Sammelupdates laden Images parallel und zeigen jeden Container einzeln; die WAF-Engine ist auf coraza 3.9.0 aktualisiert.

## [v0.8.2](/de/news/v0.8.2)

26. Dezember 2026 · Wartungspläne zeigen während geplanter Ausfälle eine Wartungsseite; Pfadregeln können einen Pfad abweisen; Instanz-Favoriten fassen den Status mehrerer Rechner über schreibgeschützte Tokens zusammen; die Docker-Update-Prüfung lädt keine Images mehr herunter; die Zwei-Faktor-Anmeldung kann einem Gerät vertrauen; dazu ein Kanal für eigene Feishu-Apps und Domainnamen in der Whitelist des Einbruchschutzes.

## [v0.8.1](/de/news/v0.8.1)

24. Dezember 2026 · Der Webdienst erhält einen Länderfilter auf Listener-Ebene, der Verbindungen vor dem TLS-Handshake schließt; Websites mit statischen Dateien unterstützen Backends pro Pfad; DNS-Zugangsdaten werden einmal gespeichert und in DDNS, Zertifikaten und Schnell-Website wiederverwendet; die Topologie fasst gleiche Backends zusammen; der Callback der Drittanbieter-Anmeldung wird nicht mehr doppelt angefordert.

## [v0.8.0](/de/news/v0.8.0)

23. Dezember 2026 · Laufzeitprotokolle grundlegend überarbeitet: Kontext, modulübergreifende Ansicht und Export, geschwärztes Teilen, temporäres Debugging und Objektprotokolle; Docker und Web-Terminal neu gestaltet, mit zuverlässigerer Eingabe am Handy; die Verwaltungsoberfläche insgesamt verfeinert, mit weniger Speicherbedarf und kleinerer Programmdatei.

## [v0.7.9](/de/news/v0.7.9)

20. Dezember 2026 · Neues Modul Verfügbarkeitsüberwachung und Störungs-Zeitleiste; die Site-Prüfung untersucht Domain, Zertifikat, Backends und Authentifizierung mit einem Klick; Route testen für Anfragen; vor dem Löschen, Deaktivieren oder Wiederherstellen von Konfiguration werden Verweise und Auswirkungen aufgelistet; Bearbeitungsdialoge schützen vor verlorenen Änderungen, und schreibgeschützte Konten können die gesamte Konfiguration ansehen; Listen auf dem Handy, Stapelaktionen und globale Suche sind einfacher zu bedienen.

## [v0.7.8](/de/news/v0.7.8)

19. Dezember 2026 · Eingebautes WireGuard-Modul für Overlay-Netze; DDNS kann den Cloudflare-Proxy-Status pro Eintrag festlegen; neuer Benachrichtigungskanal WPush; automatisches Öffnen der fnOS-Systemfirewall; GeoIP zeigt chinesische Namen für Provinzen und Städte; Administratoren, die über die übersprungene Authentifizierung der Verwaltung kommen, gelten als angemeldete Benutzer; Auth-Benutzer werden ein Tab der Seite Web-Dienste, und Docker-Aufgaben lassen sich wieder abbrechen.

## [v0.7.7](/de/news/v0.7.7)

14. Dezember 2026 · Tailscale-Instanzen können Serve- / Funnel-Regeln verwalten; DDNS kann die IPv6-Adresse eines LAN-Geräts aus den DHCPv6-Leases unter OpenWrt übernehmen; der Webdienst erhält globale LAN-Bereiche; Wake-on-LAN unterstützt ICMP-Erreichbarkeitsprüfungen; die Seiten Docker und Speicher sind bequemer zu bedienen; behebt Sicherheitsprobleme wie die unbegrenzte Zahl der STUN-UDP-Sitzungen sowie den nft-Absturz unter Docker 29, doppelte Rückrufe der Drittanbieter-Anmeldung und mehr.

## [v0.7.6](/de/news/v0.7.6)

9. Dezember 2026 · Neuer Health-Check-Endpunkt und eine Anleitung für Aktiv-Standby-Hochverfügbarkeit; EasyTier und Tailscale öffnen die Firewall automatisch, mit firewalld-Unterstützung; WebDAV, FTP und Links des Navigationspanels sind im LAN auffindbar; frp zeigt Proxy- und Verbindungsstatus; Webhooks und Skripte lassen sich vor dem Speichern testen; die Sicherheitsbewertung kann Härtungshinweise ausblenden; behoben: falsche Meldungen der DDNS-Selbstprüfung bei Wildcard-Domains, X-Forwarded-Port bei mehrstufigen Reverse-Proxys und mehr.

## [v0.7.5](/de/news/v0.7.5)

7. Dezember 2026 · Neue Installationswege über Homebrew und apt (Debian / Ubuntu); die Verwaltungsoberfläche lässt sich als App (PWA) installieren; frp, File Browser, ntfy und cloudflared akzeptieren zusätzliche Konfiguration; Docker-Compose-Projekte können ein eigenes Verzeichnis verwenden; das Navigationspanel erhält Anzeigeoptionen für Besucher und nach der Anmeldung sichtbare Suchmaschinen; E-Mail-Benachrichtigungen unterstützen einen Absendernamen; behebt unter anderem WAF-Drop mit Antwort 200 und die nach einem fnOS-Neustart als gestoppt angezeigte App.

## [v0.7.4](/de/news/v0.7.4)

4. Dezember 2026 · Neue rclone-Mounts, die ein WebDAV-Laufwerk als lokale Festplatte einbinden; der Webdienst unterstützt verschlüsselte SNI (ECH) und Single-Page-App-Fallback; das Protokoll-Routing kann nach Request-Header verteilen und Verbindungen direkt an einen lokalen Web-Listener übergeben; Portweiterleitung und Protokoll-Routing können Ziele über einen Proxy verbinden; Zertifikate lassen sich zeitgesteuert von einer Upstream-URL abrufen; Bark-Push-Verschlüsselung; die OIDC-Anmeldung kann das Identitätsfeld festlegen; behebt das Hängen des Fortschrittsdialogs beim Online-Upgrade.

## [v0.7.2](/de/news/v0.7.2)

3. Dezember 2026 · Hosting für den ntfy-Push-Dienst; globaler Servername, Backup-Dateinamen mit Serverkennung, sodass mehrere Server ein Backup-Verzeichnis teilen können; Zertifikatsbereitstellung auf Speicher-Mounts; Netzwerk-Proxy für Docker; Theme-Einstellungen zwischen Computer und Smartphone synchronisiert; das Navigationspanel lässt sich zum Startbildschirm hinzufügen; OpenWrt-Pakete können online aktualisiert werden; behebt 403 in der Verwaltungsoberfläche nach dem Import eines Lucky-Backups.

## [v0.7.0](/de/news/v0.7.0)

1. Dezember 2026 · Die Seitenleiste der Verwaltungsoberfläche ist nach Zweck neu gruppiert und enthält eine neue Diagnoseseite; Verkehrsstatistik der Netzwerkkarten in der Übersicht; ausgehender Proxy für Web-Sites, eigene robots.txt und Favicon pro Site, Variablen in festem Text und Anfrage-Headern; Backup per E-Mail; Fortschrittsbanner für Docker-Upgrades und überarbeitete Festplattenbelegung; globaler und eigener STUN-Webhook gelten gleichzeitig; eigener Schalter für Fehlerbenachrichtigungen bei geplanten Aufgaben; die globale Suche springt direkt zu Einstellungen.

## [v0.6.9](/de/news/v0.6.9)

29. November 2026 · Benutzer der Dateidienste erhalten eine Notiz, einen Aktivierungsschalter und die Verzeichniswahl aus den Speicher-Einbindungen; geplante Aufgaben wiederholen bei Fehlern und melden anhaltende Fehler; Pfadregeln können h2c einzeln festlegen; frpc-Schalter für Verschlüsselung und Komprimierung; Sites können Admin-Cookies weiterleiten und vertrauenswürdige Proxys als HTTPS behandeln; behebt den nicht aktualisierten dynv6-AAAA-Eintrag, den WAF-Speicherfehler unter Windows, die Anmeldung über FN Connect auf fnOS und mehr.

## [v0.6.8.8](/de/news/v0.6.8.8)

25. November 2026 · Site-Domains erlauben einen Platzhalter in jedem Segment (audiobook.*); Gruppen im Navigationspanel können nur nach Anmeldung sichtbar gemacht und umbenannt werden, Link-Symbole erhalten Symbol-Websites und Ränder entfernen; die Übersicht kann die öffentliche IP abfragen; Upload und Download folgen überall der Sicht von Gately; behebt verlorene Query-Parameter mit Semikolon im Reverse-Proxy und Weiterleitungen des Backends auf http unter HTTPS.

## [v0.6.8.6](/de/news/v0.6.8.6)

23. November 2026 · Die Netzwerktopologie zeigt Upload-Raten mit wählbarem Mittelungszeitraum; SMTP-Benachrichtigungen können die Zertifikatsprüfung überspringen; die Windows-Übersicht zeigt vollständige Ressourcen; behebt die Übersichtszählung von Docker-Containern mit fehlgeschlagener Health-Prüfung und die Richtung des Einklapp-Pfeils in der Topologie.

## [v0.6.8.5](/de/news/v0.6.8.5)

23. November 2026 · Standort von Besucher-IPs, GeoIP-Datenbanken als .mmdb.gz und .tar.gz, mehrere Single-Sign-On-Domains, 9 integrierte Stile für die Anmeldeseiten der Web-Authentifizierung; behebt das abgelehnte Speichern über HTTP am fnOS-Gateway und die vom Docker-Aufgabenfeld verdeckten Schaltflächen.

## [v0.6.8.4](/de/news/v0.6.8.4)

19. November 2026 · Sicherheitskorrektur: Schlüssel von Benachrichtigungskanälen konnten in Zustellfehlern erscheinen; Änderungen an Portweiterleitung, Protokoll-Routing, Web-Diensten und globalen Einstellungen werden erst nach Bestätigung durch eine neue Verbindung wirksam, andernfalls automatisch zurückgesetzt; fehlgeschlagene Benachrichtigungen werden wiederholt und nach Erholung des Kanals nachgesendet; Zertifikate können das fnOS-Systemzertifikat nutzen; die Systemeinstellungen zeigen die Speicherbelegung; behebt, dass Köderports des Einbruchschutzes den Verwaltungsport belegten und Gately beim Neustart beendeten.

## [v0.6.8.2](/de/news/v0.6.8.2)

18. November 2026 · Port Knocking unterstützt einen eigenen Schlüssel pro Person; Portweiterleitung und Protokoll-Routing können Quellen vom Limit pro Quelle ausnehmen; beim Proxy zu einem anderen Gately entfernt Gately die eigenen Anmelde- und Sicherheitseinstieg-Cookies des Backends nicht mehr, das behebt auch das 421 aus v0.6.8.1 hinter einem Reverse-Proxy; Navigationspanels lassen sich per Drag-and-drop sortieren und gruppieren; Reverse-Proxys teilen sich den Backend-Verbindungspool, bei tausend Sites halbiert sich der Speicherbedarf.

## [v0.6.8.1](/de/news/v0.6.8.1)

17. November 2026 · Behebt den siteCerts-Formatfehler beim Hinzufügen oder Bearbeiten einer Site in v0.6.8; bei Wildcard-Zertifikaten mit mehreren Domains, die das Protokoll-Routing an verschiedene Gately-Instanzen weiterleitet, wird das durch Verbindungswiederverwendung des Browsers ausgelöste „Website nicht gefunden“ durch ein 421 ersetzt, damit der Browser neu verbindet; das Navigationspanel erhält die Linkgrößen 1×1 / 1×2 / 2×2, direktes Öffnen von Links mit mehreren Adressen, das Abrufen von Link-Symbolen und Seitenschalter.

## [v0.6.8](/de/news/v0.6.8)

17. November 2026 · Sicherheitskorrekturen (Schreib-Token mit Lesezugriff auf das Konfigurationsverzeichnis, Rücksprungadresse der Drittanbieter-Anmeldung bei Sites, SMB-Absturz vor der Authentifizierung u. a.) und signierte Releases; globale Suche, Einrichtungsassistent und schneller Site-Assistent bei auf 27 Einträge verkleinerter Seitenleiste; Import von Nginx Proxy Manager und Sun-Panel; Layout des Navigationspanels und Adressauswahl; Einbruchschutz, Verbindungslimit bei der Portweiterleitung, KCP/QUIC für frps, parallele DNS-Abfragen und Log-Level.

## [v0.6.6.6](/de/news/v0.6.6.6)

15. November 2026 · Das Navigationspanel erhält Suchmaschinen, nur nach der Anmeldung sichtbare Links, ein Hintergrundbild und mehr; Dynamisches DNS bringt 16 weitere DNS-Anbieter und verbessert TTL und den Cloudflare-Proxy-Status; vertrauenswürdige Quellen verhindern, dass die Scan-Erkennung frpc sperrt; die Anmeldung an der Verwaltung ohne Site-Authentifizierung startet der Administrator selbst; Korrekturen am Antwort-Cache.

## [v0.6.6.4](/de/news/v0.6.6.4)

14. November 2026 · Gehärtete Verwaltungsanmeldung mit Sicherheitsbewertung; vorrangige Sperrliste in der IP-Zugriffskontrolle; Klopf-Zugang und Freigabe nach Anmeldung, Anmeldung an der Verwaltung ohne Site-Authentifizierung, Passkeys für gemeinsame Benutzer und unverschlüsselte HTTP/2-Backends für Websites; Sperrgründe nennen den getroffenen Port.

## [v0.6.6.2](/de/news/v0.6.6.2)

14. November 2026 · Verwaltetes EasyTier-Netzwerk; der Einbruchschutz erhält Regeln für TLS-Handshake-Fehler und die Portscan-Erkennung kennt die offenen Ports aller Module; Benachrichtigung bei Anmeldung von neuer Adresse.

## [v0.6.6](/de/news/v0.6.6)

12. November 2026 · Sicherheitshärtung: gefälschte Herkunfts-Header und unbegrenzte Anmeldeversuche bei Dateidiensten behoben; serverseitiges Widerrufen von Sitzungen mit Abmelden von allen Geräten; Beschränkung ausgehender Anfragen; Pfad-Backends können das Pfadpräfix entfernen; Quellport des Besuchers an das Backend weitergegeben; Wiederherstellung kann das aktuelle Administratorkonto beibehalten; Auth-Markierung für zweistufiges Gately.

## [v0.6.5.5](/de/news/v0.6.5.5)

11. November 2026 · Port-Knocking; Wake-on-LAN-Fern-Herunterfahren über einen Agenten und per HTTP-Anfrage; angemeldeten Benutzern vertrauen im Web-Dienst; Verteilen nach Benutzer für weitere Site-Typen; Anfragen von Administratoren umgehen die WAF der Site; apk unter OpenWrt ersetzt das Programm nicht mehr durch eines für eine andere Architektur.

## [v0.6.5.4](/de/news/v0.6.5.4)

11. November 2026 · Wake-on-LAN mit Fern-Herunterfahren und Bemfa-Sprachsteuerung; zusätzlicher HTTP-Port an Listenern des Web-Dienstes; Designs für Navigationspanels.

## [v0.6.5.3](/de/news/v0.6.5.3)

10. November 2026 · Sicherheitskorrektur (Antwort-Cache); Navigationspanels; Besucherprüfung; Wiedergabe der Netzwerktopologie; Cache-Regeln pro Pfad; das Web-Terminal prüft Host-Fingerabdrücke nach Schlüsseltyp; Protokollpanel mit anpassbarer Höhe.

## [v0.6.5.2](/de/news/v0.6.5.2)

8. November 2026 · Einbruchschutz und automatische Firewall-Freigabe auf Synology DSM und anderen Kerneln ohne nf_tables; Platzhalter im ersten Label von Sites; Forward-Auth folgt 401-Umleitungen; behebt ein Beenden bei HTTP/2-Anfragen.

## [v0.6.5.1](/de/news/v0.6.5.1)

7. November 2026 · Autostart mit gately service; seitenweise lange Listen; DDNS-Einträge im Stapel hinzufügen; crash.log; signierte und notarisierte macOS-Binärdateien.

## [v0.6.5](/de/news/v0.6.5)

6. November 2026 · Backend- und Besucher-Timeouts mit automatischer Wiederholung für Reverse-Proxy-Sites; Identität an Backends weitergeben; automatische Firewall-Freigabe für Listener und Weiterleitungsregeln; tägliche Archive und Export der Zugriffsprotokolle; IPv6-Strikt-Modus im Einbruchschutz; Ressourcen verwalteter Prozesse.

## [v0.6.4.1](/de/news/v0.6.4.1)

4. November 2026 · Mehrere Tailscale- und NetBird-Instanzen; Benachrichtigungen mit Servernamen; Routen der Protokollverteilung vorübergehend deaktivierbar; behebt DNSPod-Synchronisierung und Zertifikatsprüfung sowie die öffentliche IP-Abfrage nach dem Ende von ipw.cn.

## [v0.6.4](/de/news/v0.6.4)

3. November 2026 · Benutzerdefinierte Builds: Auf build.gately.cn nur die benötigten Module und Oberflächensprachen auswählen und online kleinere Pakete und Docker-Images erzeugen; die Admin-Konsole kann die Merkmale verbergen, die sie bei unbefugtem Zugriff verraten; Web-Sites können aus 10 Fehlerseiten-Stilen oder einer eigenen Seite wählen und Fehlerseiten des Backends ersetzen.

## [v0.6.3.5](/de/news/v0.6.3.5)

3. November 2026 · Neue Vernetzung mit NetBird; automatische Prüfung auf neue Versionen und Sicherheitshinweise mit Benachrichtigung; jeder Listeneintrag lässt sich kopieren; Web-Sites können zu einem anderen Listener verschoben werden; Seitenköpfe und Listen-Werkzeugleisten bleiben beim Scrollen sichtbar; Benachrichtigungen, Webhooks und IP-Listen können einen Proxy nutzen; Docker-Hintergrundaufgaben lassen sich abbrechen; enthält Sicherheitskorrekturen, ein Upgrade wird empfohlen.

## [v0.6.3](/de/news/v0.6.3)

2. November 2026 · Neue Leistungsüberwachung (Verläufe, Zeit bis zum ersten Byte und Schwellenwert-Alarme); WAF kann eine selbst betriebene SafeLine-Erkennungs-Engine nutzen; Listen und Web-Dienste-Sites unterstützen Stapeloperationen; STUN-Regeln können Firewall-Ports auf diesem Rechner automatisch freigeben; behebt fehlgeschlagene DNS-01-Ausstellungen durch Wildcard-CNAMEs; Web-Dienste-Protokolle können gesperrte Quellen und die Anfragen der Konsole selbst ausblenden.

## [v0.6.2.3](/de/news/v0.6.2.3)

2. November 2026 · Die Netzwerktopologie erhält eine eigene Seite mit sieben Layouts, Zoom und Vollfenstermodus sowie wählbaren Kategorien für die Maskierung; Startseite und READMEs zeigen Screenshots in der jeweiligen Sprache, dazu ein 2-minütiges Rundgangsvideo.

## [v0.6.2.2](/de/news/v0.6.2.2)

1. November 2026 · Web-Dienste erhalten eine Topologieansicht, können die echte Besucher-IP von vertrauenswürdigen Proxys übernehmen und zeigen Live-Verbindungen pro Site mit Schließen und Sperren; Portweiterleitung, Protokoll-Routing, STUN und frps erhalten Zulassungs- und Sperrlisten für Quell-IPs; Dynamisches DNS schreibt Bemerkungen zum Anbieter und kann Einträge dort löschen; Gately kann seinen eigenen Container über die Docker-Seite aktualisieren; das Web-Terminal unterstützt auf dem Handy Auswahl per langem Drücken.

## [v0.6.2](/de/news/v0.6.2)

31. Oktober 2026 · Das neue Modul Protokoll-Routing lässt HTTPS, SSH, RDP, OpenVPN und weitere einen Port teilen; alle langen Listen lassen sich gruppieren und sortieren; Dynamisches DNS kann öffentliche STUN-Adressen verwenden; STUN funktioniert hinter mehrfachem NAT; mehrere Sicherheitsverbesserungen.

## [v0.6.1.1](/de/news/v0.6.1.1)

30. Oktober 2026 · Der Einbruchschutz sperrt Web-Pfadsondierung; eine neue Seite Auth-Benutzer verwaltet gemeinsame Benutzer und OIDC; gemeinsame Benutzer können ihr Passwort selbst ändern; Sites können bei Ablehnung die Verbindung schließen; Routen von Cloudflare-Token-Tunneln lassen sich in Gately bearbeiten; Protokolle erhalten einen Ausschließen-Filter.

## [v0.6.1](/de/news/v0.6.1)

30. Oktober 2026 · Sicherheitskorrektur: Konten und API-Tokens mit Nur-Lese-Rechten können Umgebungsvariablen und Startbefehle von Containern nicht mehr im Klartext lesen; Zertifikate lassen sich nur über IPv4 oder nur über IPv6 ausstellen; die Docker-Seite aktualisiert oder erstellt Gatelys eigenen Container nicht mehr neu; Benachrichtigungen und Protokolle folgen der Sprache der Verwaltungsoberfläche.

## [v0.6.0.4](/de/news/v0.6.0.4)

29. Oktober 2026 · Neu ist eine LuCI-App für OpenWrt, mit der sich in LuCI der Status ansehen, der Dienst starten und stoppen und der Verwaltungsport festlegen lässt; Weiterleitungs-Sites unterstützen Variablen wie `{path}`, `{1}` und `{STUN_Regelname_PORT}`; gemeinsame Benutzer und OIDC-Clients in den globalen Einstellungen erscheinen als Zusammenfassung und werden in einem Dialog bearbeitet.

## [v0.6.0.3](/de/news/v0.6.0.3)

28. Oktober 2026 · Behebt, dass ein Gately im LAN, das Klartext-HTTP über eine vertrauenswürdige PROXY-Quelle erhält, die HTTPS-Nutzung der Besucher nicht erkannte – mit fehlschlagender OIDC-Anmeldung bei https-Aussteller, Cookies ohne Secure und Weiterleitungsschleifen.

## [v0.6.0.2](/de/news/v0.6.0.2)

28. Oktober 2026 · Behebt, dass das Web-Terminal beim Öffnen über den fnOS-Desktop bei „Verbinden“ hängen blieb, dass File Browser mit einem relativen Konfigurationsverzeichnis nicht startete und dass API-Antworten in anderen Sprachen als vereinfachtem Chinesisch von Nutzern eingegebenen chinesischen Text teilweise übersetzten.

## [v0.6.0.1](/de/news/v0.6.0.1)

27. Oktober 2026 · Dynamisches DNS und Portweiterleitung erhalten Gruppen, Sortierung und Suche; auf den Seiten Webdienst, Dynamisches DNS und Portweiterleitung lassen sich Gruppen für mehrere Einträge setzen, mehrere markierte Einträge zusammen ziehen und Gruppen umbenennen.

## [v0.6.0](/de/news/v0.6.0)

27. Oktober 2026 · Mehrere frpc- und frps-Instanzen; der Webdienst leitet angemeldete Benutzer an eigene Backends weiter, gruppiert, sortiert und durchsucht Sites und kann Gately-Anmelde-Cookies weiterreichen; Zertifikate erkennen die DNS-Zone delegierter Subdomains; gespeicherte Passwörter und Schlüssel lassen sich bei Bedarf anzeigen.

## [v0.5.9.1](/de/news/v0.5.9.1)

26. Oktober 2026 · HTTPS-Listener des Webdienstes können HTTP auf demselben Port annehmen (umleiten oder ausliefern); File-Browser-Instanzen erhalten Zugriffs-URLs; das Speichern bearbeiteter File-Browser-Instanzen und Cloudflare-Tunnel schlägt nicht mehr fehl.

## [v0.5.9](/de/news/v0.5.9)

26. Oktober 2026 · File Browser wird mitverwaltet; IP-Adress- und kurzlebige Zertifikate; frp, cloudflared, Tailscale und File Browser lassen sich online installieren, aktualisieren, zurücksetzen und deinstallieren; die gemeinsamen Benutzer der Dateidienste ziehen auf eine eigene Seite.

## [v0.5.8.1](/de/news/v0.5.8.1)

26. Oktober 2026 · WebDAV, FTP und SMB teilen eine Liste gemeinsamer Benutzer; der Web-Dienst erhält den Site-Typ Verbindung schließen und protokolliert Referer und User-Agent; frps lauscht auf wählbaren Adressen; Kopier-Buttons funktionieren über HTTP.

## [v0.5.8](/de/news/v0.5.8)

25. Oktober 2026 · Ein eingebauter OIDC-Identitätsanbieter meldet gemeinsame Benutzer bei Gitea, Grafana und anderen Anwendungen an; neuer SMB-Dienst; alle Protokolle lassen sich filtern; WAF-Regelgruppen lassen sich umsortieren; Header von Sites lassen sich aus gängigen Einträgen wählen.

## [v0.5.7](/de/news/v0.5.7)

24. Oktober 2026 · Speicher-Einbindungen verbinden sich mit SMB-Freigaben; Designs werden zu 15 Paletten mit hell und dunkel, eigenem Akzent und Ecken; die Verwaltungsoberfläche wird komprimiert übertragen und die Binärdatei ist etwa 11 % kleiner.

## [v0.5.6.4](/de/news/v0.5.6.4)

23. Oktober 2026 · Die automatische Zertifikatsbereitstellung kopiert in mehrere lokale Verzeichnisse mit jeweils eigenem Befehl und unterstützt eigene Dateinamen für Zertifikat und Schlüssel.

## [v0.5.6.3](/de/news/v0.5.6.3)

23. Oktober 2026 · Behebt, dass die Übersicht unter OpenWrt die Schnittstelle br-lan ausblendete und sich die Zeitzone nicht einstellen ließ, sodass die Zeit in UTC lief.

## [v0.5.6.2](/de/news/v0.5.6.2)

23. Oktober 2026 · Neu gestaltete Anmelde- und Fehlerseiten des Webdienstes, Zwei-Faktor-Bestätigung im Pop-up. Behebt, dass das Docker-Modul unter Docker 29 keine Verbindung bekam, die Übersicht vor der Anmeldeseite aufblitzte und aus Lucky importierte Cloudflare-Zugangsdaten sowie umbenannte DDNS-Einträge nicht synchronisiert wurden.

## [v0.5.6.1](/de/news/v0.5.6.1)

22. Oktober 2026 · Behebt, dass vom Docker-Image geschriebene Firewall-Regeln ein älteres nft auf dem Host abstürzen ließen.

## [v0.5.6](/de/news/v0.5.6)

22. Oktober 2026 · Neu: Einbruchschutz mit Protokollregeln wie bei fail2ban, Köderports und Portscan-Erkennung; Sperren werden in nftables übertragen.

## [v0.5.5.2](/de/news/v0.5.5.2)

22. Oktober 2026 · Behebt, dass andere lokale Benutzer auf fnOS und ähnlichen Dateisystemen sensible Dateien im Konfigurationsverzeichnis lesen konnten.

## [v0.5.5.1](/de/news/v0.5.5.1)

21. Oktober 2026 · Laufzeitprotokolle werden auf die Festplatte geschrieben und überstehen Neustarts und Upgrades.

## [v0.5.5](/de/news/v0.5.5)

21. Oktober 2026 · nginx-Konfigurationen importieren, Zertifikate automatisch auf andere Hosts und Container verteilen, WAF mit Unterstützung für große Uploads und WebDAV, abonnierte IP-Listen; der Selbsttest prüft jetzt auch Zertifikatsabdeckung und frp-Konflikte.

## [v0.5.4](/de/news/v0.5.4)

21. Oktober 2026 · Online-Upgrade für Linux-Binärinstallationen, PVE-LXC-Container müssen dafür nicht mehr neu angelegt werden; neue OpenWrt-Pakete (.ipk / .apk).

## [v0.5.3](/de/news/v0.5.3)

21. Oktober 2026 · Native fnOS-App, die sich in das einheitliche fnOS-Gateway einfügt und fnOS-Administratoren mit ihrer fnOS-Sitzung anmeldet; Funktionsmodule lassen sich ein- und ausschalten.

## [v0.5.2](/de/news/v0.5.2)

20. Oktober 2026 · SNI-Routing lässt mehrere Dienste Port 443 teilen, die Web-Dienste können nginx ersetzen, gemeinsame Benutzer erhalten TOTP und Single Sign-on, dazu ein Leistungsvergleich mit haproxy + nginx.

## [v0.5.0](/de/news/v0.5.0)

19. Oktober 2026 · Audit-Protokoll, Konfigurationsverlauf und Zurücksetzen, Passkey, Nur-Lese-Konten, ACME HTTP-01, HTTP/3, PROXY-Protokoll, globale Prometheus-Metriken, Netzwerk-Selbsttest und signierte Releases.

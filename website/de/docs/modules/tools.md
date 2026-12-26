# Datei- und Betriebstools

## WebDAV

Konfiguration im Tab „WebDAV“ der Seite „Dateidienste → Dateifreigabe“ in der Seitenleiste.

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `enable` | Aus | Dienst aktivieren; bei aktiviertem Dienst ist mindestens ein Benutzer erforderlich |
| `listenIp` | Leer | Listen-Adresse; leer lassen, um auf allen Adressen zu lauschen |
| `port` | 18800 | Listen-Port |
| `tls` | Aus | HTTPS aktivieren; das Zertifikat liefert das Modul [SSL-Zertifikate](/de/docs/modules/ssl) per SNI |
| `mdns` | Aus | Kündigt den Dienst im lokalen Netz an (`_webdav._tcp`, mit HTTPS `_webdavs._tcp`); siehe [LAN-Erkennung](#discovery) |
| `mdnsName` | Leer | Name in der Ankündigung; leer für „Hostname (Gately)“. Höchstens 63 Byte, keine Punkte |
| `users` | Keine | Mehrere Benutzer. Jeder hat `name`, `password`, `root` (ein absoluter Verzeichnispfad) und `readOnly` oder bindet über `mounts` mehrere Verzeichnisse ein |
| `sharedUsers` | Aus | Erlaubt [gemeinsamen Benutzern](#shared-users) die Anmeldung bei diesem Dienst |

Jeder Benutzer kann auf ein Verzeichnis abgebildet werden oder mehrere Verzeichnisse einbinden:

- **Einzelnes Verzeichnis**: `root` und `readOnly` setzen. Nach der Anmeldung ist das Wurzelverzeichnis dieses Verzeichnis.
- **Mehrere Verzeichnisse**: Klicken Sie in der Oberfläche auf „Mehrere Verzeichnisse einbinden“ oder tragen Sie mehrere Einträge in `mounts` ein. Jeder Eintrag hat `name` (Anzeigename, darf kein `/` enthalten und muss pro Benutzer eindeutig sein), `path` (einen absoluten Pfad) und `readOnly`. Nach der Anmeldung listet das Wurzelverzeichnis die Verzeichnisse nach Namen auf. Das Wurzelverzeichnis selbst ist nicht beschreibbar, und Dateien lassen sich nicht zwischen verschiedenen Verzeichnissen verschieben.
- Verzeichnisse (`root` und der `path` in `mounts`) dürfen weder das Konfigurationsverzeichnis von Gately sein noch darin liegen: Dort liegen die Anmeldeschlüssel, und ein Benutzer des Dateidienstes, der es lesen kann, kann Administrator werden. Solche vor dem Upgrade gespeicherten Verzeichnisse liefern keine Inhalte mehr aus, die übrigen Verzeichnisse und Benutzer funktionieren weiter, und das Laufzeitprotokoll fordert zur Änderung auf. Ein Verzeichnis, das das Konfigurationsverzeichnis enthält (zum Beispiel die Freigabe des ganzen Volumes `/vol1`, in dem das Datenverzeichnis von Gately liegt), funktioniert wie gewohnt, das Konfigurationsverzeichnis wird automatisch ausgeblendet: Es erscheint nicht in Listen, ist weder per Pfad noch über `..`, symbolische Links oder abweichende Groß-/Kleinschreibung erreichbar, Dateien lassen sich nicht durch Umbenennen, Verschieben oder Kopieren hinein- oder herausbringen, und die übergeordneten Verzeichnisse lassen sich weder umbenennen noch löschen. Dasselbe gilt für [gemeinsame Benutzer](#shared-users), lokale Verzeichnisse von Speicher-Mounts und Verzeichnisse statischer Websites der Webdienste. File Browser liest Verzeichnisse als externes Programm direkt und kann das Konfigurationsverzeichnis nicht ausblenden, daher werden seine freigegebenen Verzeichnisse abgelehnt, sobald sie sich mit ihm überschneiden, auch wenn sie es enthalten.
- **Notiz**: `remark` hält fest, wofür das Konto gedacht ist (z. B. „Wohnzimmer-TV“ oder „Handy-Backup“), höchstens 200 Zeichen, nur in der Verwaltungsoberfläche sichtbar; [gemeinsame Benutzer](#shared-users) haben sie ebenfalls.
- **Aktivieren und deaktivieren**: Jeder Benutzer (auch [gemeinsame Benutzer](#shared-users)) hat einen Schalter; das Feld `disabled` mit `true` bedeutet deaktiviert, ältere Konfigurationen ohne das Feld gelten als aktiviert. Ein deaktivierter Benutzer behält alle Einstellungen, kann sich aber auch mit richtigem Passwort nicht anmelden; ein deaktivierter lokaler Benutzer belegt weiterhin seinen Namen, sodass sich ein gleichnamiger gemeinsamer Benutzer bei diesem Dienst ebenfalls nicht anmelden kann. Bestehende Verbindungen werden beim Neustart des Dienstes nach der Änderung getrennt (bei gemeinsamen Benutzern lehnt WebDAV ab der nächsten Anfrage ab). Deaktivierte Benutzer zählen weiterhin als hinzugefügt, der Dienst bleibt also aktiviert, wenn alle Benutzer deaktiviert sind.
- **Verzeichnis aus Speicher-Einbindungen wählen**: Die Festplatten-Schaltfläche rechts im Verzeichnisfeld listet die lokalen Verzeichnisse der aktivierten Speicher-Einbindungen; ein Klick trägt den Pfad ein (bei mehreren Verzeichnissen wird ein leerer Name mit dem Namen der Einbindung gefüllt). Freigegebene Verzeichnisse von File Browser lassen sich ebenso wählen. Entfernte WebDAV- und SMB-Einbindungen sind keine lokalen Verzeichnisse und erscheinen nicht.

**Anmeldebegrenzung**: WebDAV, FTP und SMB begrenzen falsche Passwörter pro Quelladresse. Nach 10 Fehlversuchen innerhalb von 15 Minuten wird jede Anmeldung von dieser Quelle bis zum Ende des Zeitfensters abgelehnt (WebDAV antwortet mit `429`, FTP und SMB mit einem Anmeldefehler, SMB schreibt zusätzlich "zu viele fehlgeschlagene Anmeldungen, abgelehnt" ins Protokoll), auch mit dem richtigen Passwort. Eine erfolgreiche Anmeldung setzt den Zähler nicht zurück; IPv6-Quellen werden pro /64 gezählt. Läuft WebDAV hinter einem lokalen Reverse-Proxy wie dem Gately-Webdienst, gilt die vom Proxy übergebene Besucheradresse. Der Fehlerzähler wird vom Modul gehalten; ein Neustart des Dienstes nach geänderten Einstellungen oder gemeinsamen Benutzern setzt ihn nicht zurück. Jede fehlgeschlagene Anmeldung (auch abgelehnte) veröffentlicht außerdem ein Ereignis `fileauth.failed`; im [Einbruchschutz](/de/docs/modules/guard) kann die Vorlage „Fehlgeschlagene Anmeldungen bei Dateidiensten“ Quellen nach Anzahl sperren, das Ereignis ist in der [Benachrichtigungszentrale](/de/docs/modules/notify) aufgeführt.

**Verbindungs-Timeouts**: Eine ungenutzte Keep-Alive-Verbindung wird nach 2 Minuten geschlossen, der Client verbindet sich bei der nächsten Anfrage neu; ein Upload wird abgebrochen, wenn 2 Minuten lang keine Daten des Anfragekörpers eintreffen. Gleichmäßige langsame Uploads und lange Übertragungen sind nicht betroffen.

**Symbolische Links**: Auf das Freigabeverzeichnis wird über os.Root zugegriffen. Ein symbolischer Link im Verzeichnis, der nach außen zeigt, wird nicht verfolgt: Lesen, Schreiben, Auflisten, Umbenennen, Kopieren und Verschieben verlassen das Freigabeverzeichnis nie, der Zugriff wird abgelehnt; Links, die innerhalb der Freigabe zeigen, funktionieren wie bisher.

## FTP

Konfiguration im Tab „FTP“ der Seite „Dateidienste → Dateifreigabe“. FTP und FTPS werden unterstützt.

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `enable` | Aus | Dienst aktivieren; bei aktiviertem Dienst ist mindestens ein Benutzer erforderlich |
| `listenIp` | Leer | Listen-Adresse; leer lassen, um auf allen Adressen zu lauschen |
| `port` | 2121 | Listen-Port |
| `passiveStart` / `passiveEnd` | 0 | Bereich der Datenports im passiven Modus. Sind beide 0, vergibt das System die Ports zufällig; sind sie gesetzt, muss 1 ≤ start ≤ end ≤ 65535 gelten, und der Bereich muss in Firewall und Portzuordnungen freigegeben sein |
| `publicHost` | Leer | Im passiven Modus nach außen gemeldete IP. Hinter NAT tragen Sie die öffentliche oder weitergeleitete IP ein. Es werden nur IP-Adressen unterstützt; leer lassen, um automatisch die Verbindungsadresse zu verwenden |
| `tlsMode` | 0 | 0 erlaubt Klartext und FTPS, 1 verlangt explizites FTPS (`AUTH TLS`), 2 ist implizites FTPS (ab dem Verbindungsaufbau verschlüsselt). Bei einem Wert ungleich 0 liefert das Modul [SSL-Zertifikate](/de/docs/modules/ssl) das Zertifikat per SNI |
| `mdns` | Aus | Kündigt den Dienst im lokalen Netz an (`_ftp._tcp`); siehe [LAN-Erkennung](#discovery). Implizites FTPS hat keinen Erkennungstyp und wird nicht angekündigt |
| `mdnsName` | Leer | Name in der Ankündigung; leer für „Hostname (Gately)“. Höchstens 63 Byte, keine Punkte |
| `idleTimeout` | 900 | Sekunden Leerlauf, bevor eine Verbindung geschlossen wird |
| `connectionTimeout` | 30 | Timeout in Sekunden für den Aufbau einer Datenverbindung |
| `disableActiveMode` | Aus | Nur passiven Modus verwenden, was für NAT-Umgebungen besser geeignet ist |
| `users` | Keine | Mehrere Benutzer mit denselben Feldern wie bei WebDAV: `name`, `password`, `root`, `readOnly` oder `mounts`; Benutzernamen müssen eindeutig sein |
| `sharedUsers` | Aus | Erlaubt [gemeinsamen Benutzern](#shared-users) die Anmeldung bei diesem Dienst |

**Symbolische Links und Besitzer**: Auch auf das Benutzerverzeichnis wird über os.Root zugegriffen, ein symbolischer Link nach außerhalb wird daher nicht verfolgt (Links innerhalb des Verzeichnisses funktionieren wie bisher); `SITE CHOWN` wird immer abgelehnt.

## SMB

Konfiguration im Tab „SMB“ der Seite „Dateidienste → Dateifreigabe“; damit werden lokale Verzeichnisse für den Windows-Explorer, den macOS-Finder, Linux sowie SMB-Clients auf Smartphones und Fernsehern freigegeben. Die Protokollimplementierung ist in Gately eingebaut (basierend auf [gosamba](https://github.com/ahmetozer/gosamba)) und unterstützt SMB 2.0.2 bis 3.1.1, NTLMv2-Authentifizierung und Signierung sowie optional erzwungene SMB-3-Verschlüsselung; SMB 1 wird nicht unterstützt. Nur unter Linux und macOS verfügbar.

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `enable` | Aus | Dienst aktivieren; bei aktiviertem Dienst ist mindestens ein Benutzer erforderlich |
| `listenIp` | Leer | Listen-Adresse; leer lassen, um auf allen Adressen zu lauschen |
| `port` | 445 | Listen-Port. Windows verbindet sich nur mit 445; belegt das mitgelieferte Samba eines NAS wie fnOS oder Synology bereits 445, wählen Sie einen anderen Port, den macOS, Linux und die meisten Player in der Adresse angeben können |
| `requireEncryption` | Aus | Verlangt SMB-3-Verschlüsselung für jede Verbindung; ältere Geräte und manche Fernseher, die nur SMB 2 beherrschen, können sich dann nicht verbinden |
| `mdns` | Aus | Kündigt den Dienst im lokalen Netz an (`_smb._tcp`), sodass er im macOS-Finder unter Netzwerk erscheint; siehe [LAN-Erkennung](#discovery) |
| `mdnsName` | Leer | Name in der Ankündigung; leer für „Hostname (Gately)“. Höchstens 63 Byte, keine Punkte |
| `users` | Keine | Mehrere Benutzer mit denselben Feldern wie WebDAV: `name`, `password`, `root`, `readOnly` oder `mounts`; Benutzernamen sind unabhängig von Groß-/Kleinschreibung eindeutig |
| `sharedUsers` | Aus | Erlaubt [gemeinsamen Benutzern](#shared-users) die Anmeldung bei diesem Dienst |

Freigaben gehören zu Benutzern; ein angemeldeter Benutzer sieht und verbindet nur seine eigenen Freigaben:

- **Ein Verzeichnis**: Die Freigabe heißt wie der Benutzer, zum Beispiel `\\192.168.1.2\alice` für den Benutzer `alice`.
- **Mehrere Verzeichnisse**: Jedes Verzeichnis ist eine Freigabe mit `name` als Freigabename (pro Benutzer eindeutig, ohne Beachtung der Groß-/Kleinschreibung) und kann einzeln schreibgeschützt sein. Verschiedene Benutzer können gleichnamige Freigaben haben, die jeweils auf ihr eigenes Verzeichnis zeigen.

Benutzer- und Freigabenamen dürfen `" / \ [ ] : ; | = , + * ? < >` nicht enthalten und nicht mit `.` beginnen oder enden. Die NTLM-Authentifizierung benötigt das Klartextpasswort; Benutzer, deren Passwort als bcrypt-Hash gespeichert ist, müssen es neu festlegen. Dateien werden mit der Identität des Gately-Prozesses gelesen und geschrieben.

**Grenzen vor der Anmeldung**: Verbindungen, die noch nicht angemeldet sind, werden begrenzt, damit leere Verbindungen und böswillige Anfragen keine Ressourcen belegen. Die Verbindung wird getrennt, wenn innerhalb von 30 Sekunden keine nächste Anfrage eintrifft (auch bei einer Verbindung, die nie eine Aushandlung sendet) oder wenn 60 Sekunden nach dem Verbindungsaufbau noch keine Anmeldung erfolgt ist. Eine einzelne Anfrage vor der Anmeldung darf höchstens 128 KiB groß sein, sonst wird die Verbindung getrennt. Gleichzeitig dürfen höchstens 256 nicht angemeldete Verbindungen insgesamt und 32 pro Quelle bestehen (IPv6 pro /64 gezählt); weitere neue Verbindungen werden sofort geschlossen, Ablehnungen stehen höchstens alle 30 Sekunden im Laufzeitlog. Nach der Anmeldung entfallen die Grenzen, große Übertragungen sind also nicht betroffen.

„Verbindungsadressen“ unten auf der Seite listet die Adresse jeder Freigabe aus den gespeicherten Einstellungen:

- Windows: `\\Host\Freigabe` in die Adressleiste des Explorers eingeben oder `net use Z: \\Host\Freigabe /user:Benutzer` ausführen
- macOS: im Finder Gehe zu → Mit Server verbinden wählen und `smb://Host:Port/Freigabe` eingeben (bei 445 kann der Port entfallen)
- Linux: `mount -t cifs //Host/Freigabe /mnt -o username=Benutzer,port=Port`

Wenn Clients keine Verbindung bekommen oder die Anmeldung scheitert, die Umgebungsvariable `GATELY_SMB_DEBUG=1` setzen und Gately neu starten; Protokoll-Debug-Logs landen im Laufzeitlog. Danach die Variable wieder entfernen.

## LAN-Erkennung {#discovery}

WebDAV, FTP und SMB können jeweils „LAN-Erkennung“ einschalten. Der Dienst wird dann per mDNS (Bonjour / DNS-SD) im lokalen Netz angekündigt, sodass unterstützte Clients ihn ohne Eingabe einer Adresse sehen und öffnen können:

- **SMB**: Netzwerk in der Seitenleiste des macOS-Finders, Linux-Dateimanager (etwa „Andere Orte“ in Nautilus) und die meisten SMB-Clients auf Android und Fernsehern. „Netzwerk“ im Windows-Explorer nutzt ein anderes Erkennungsprotokoll und sieht keine mDNS-Ankündigungen.
- **WebDAV / FTP**: Linux-Dateimanager („Andere Orte“ in Nautilus und andere GVfs-basierte Dateimanager) und Apps mit Bonjour-Unterstützung (etwa manche Android-Dateimanager und Player). Der macOS-Finder und Windows zeigen diese beiden Diensttypen nicht an.

Der Anzeigename ist standardmäßig „Hostname (Gately)“, damit er sich von gleichartigen Diensten des NAS unterscheidet, und lässt sich unter „Anzeigename“ beliebig ändern; gleichnamige Dienste desselben Typs erhalten ein Suffix wie „ (2)“. Bei leerer Listen-Adresse enthält die Ankündigung die IPv4-Adressen dieses Rechners auf der Schnittstelle, über die die Anfrage kam (nie Adressen von Docker-Bridges oder anderen Schnittstellen); bei einer bestimmten Adresse diese Adresse, bei einer Loopback-Adresse wird nichts angekündigt. Links eines [Navigationspanels](/de/docs/modules/web#nav-panel) lassen sich mit „Im lokalen Netz ankündigen“ ebenfalls ankündigen.

Alle Ankündigungen teilen sich einen Responder, der Port 5353 gemeinsam mit avahi oder mDNSResponder des Systems nutzt und nur Anfragen aus den eigenen Subnetzen beantwortet. Docker-Installationen brauchen Host-Networking; Ankündigungen aus einem Bridge-Netz erreichen das LAN nicht.

## Gemeinsame Benutzer {#shared-users}

WebDAV, FTP und SMB teilen sich eine Liste „gemeinsamer Benutzer“ mit denselben Feldern wie die lokalen Benutzer jedes Dienstes (Name, Passwort, `root` und `readOnly` oder `mounts`), gespeichert in `fileusers.json` im Konfigurationsverzeichnis. Sie werden im Tab „Gemeinsame Benutzer“ der Seite „Dateidienste → Dateifreigabe“ in der Seitenleiste verwaltet, und Speichern gilt für alle drei Dienste; die lokalen Benutzer jedes Dienstes bleiben unverändert. Oben auf der Seite steht, ob jeder Dienst gemeinsame Benutzer erlaubt, und welche gemeinsamen Benutzer denselben Namen wie ein lokaler Benutzer haben oder für SMB nicht nutzbar sind.

- Jeder Dienst entscheidet selbst, ob er gemeinsame Benutzer akzeptiert: „Gemeinsame Benutzer erlauben“ in der Karte „Gemeinsame Benutzer“ im Tab des jeweiligen Dienstes einschalten (Feld `sharedUsers`) und speichern, dann können sich gemeinsame Benutzer bei diesem Dienst anmelden; die Karte listet auch die gespeicherten gemeinsamen Benutzer mit Notiz, Aktivierungsstatus, Zugriffspfaden und Berechtigung (schreibgeschützt oder Lesen/Schreiben), und „Gemeinsame Benutzer verwalten“ öffnet den Tab „Gemeinsame Benutzer“;
- Hat ein lokaler Benutzer denselben Namen, wird nur der lokale Benutzer geprüft (bei SMB ohne Groß-/Kleinschreibung);
- Namen gemeinsamer Benutzer müssen unabhängig von Groß-/Kleinschreibung eindeutig sein und dürfen keinen Doppelpunkt enthalten;
- Änderungen an gemeinsamen Benutzern gelten sofort: WebDAV prüft ab der nächsten Anfrage mit den neuen Einstellungen; ändern sich nur Passwörter, laufen FTP und SMB weiter und trennen nur die Verbindungen der Benutzer mit geändertem Passwort (diese Clients verbinden sich mit dem neuen Passwort neu, andere Benutzer bleiben unberührt); Hinzufügen oder Entfernen von Benutzern sowie geänderte Verzeichnisse oder Schreibschutz-Einstellungen starten FTP und SMB neu, und verbundene Clients müssen sich neu verbinden;
- Mit eingeschaltetem Schalter und mindestens einem gemeinsamen Benutzer lässt sich der Dienst ohne lokale Benutzer aktivieren;
- Ein Dienst, der nur mit gemeinsamen Benutzern aktiviert ist, muss nach einer Änderung noch einen gemeinsamen Benutzer haben, der sich anmelden kann (bei SMB einen für SMB nutzbaren), sonst wird die Änderung abgelehnt;
- Wird `fileusers.json` von Hand beschädigt (etwa ein leeres Passwort oder ein Verzeichnis ohne absoluten Pfad), kann sich kein gemeinsamer Benutzer anmelden und die Seite zeigt einen Hinweis; korrigieren und speichern stellt sie wieder her;
- SMB akzeptiert nur Klartext-Passwörter, und Benutzer- und Freigabenamen müssen die Zeichenregeln von SMB einhalten; gemeinsame Benutzer, die das nicht tun, werden im Tab „Gemeinsame Benutzer“, im Tab „SMB“ und im Laufzeitprotokoll gemeldet und übersprungen, WebDAV und FTP können sie weiterhin nutzen.

Die API ist `GET` / `PUT /api/fileusers`, für API-Token mit der Berechtigung `fileusers:read` / `fileusers:write`; `services` in der Antwort zeigt, wie jeder Dienst sie nutzt. Die bisherigen `GET` / `PUT /api/<Dienst>/shared-users` der einzelnen Dienste sind veraltet, funktionieren aber weiter und lesen und schreiben dieselbe Liste: Lesen nutzt die Leseberechtigung des Dienstes, eine Änderung braucht `webdav:write`, `ftp:write` und `smb:write` zusammen.

**Passwort selbst ändern**: Aktivieren Sie im Tab „Gemeinsame Benutzer“ der Seite „Dateifreigabe“ die Option Passwort selbst ändern und speichern Sie; gemeinsame Benutzer können ihr Passwort dann unter `https://site-domain/__gately_auth/password` auf jeder Webdienst-Site mit Web-Authentifizierung ändern, indem sie Benutzername, aktuelles und neues Passwort (8–128 Zeichen) eingeben. WebDAV, FTP und SMB verwenden sofort das neue Passwort (FTP und SMB starten nicht neu, sie trennen nur die angemeldeten Verbindungen dieses Benutzers, und der Client verbindet sich mit dem neuen Passwort neu). Klartext-Passwörter bleiben im Klartext, bcrypt-Hashes bleiben gehasht; ein falsches aktuelles Passwort zählt zur selben Ratenbegrenzung und automatischen Sperre wie die Web-Anmeldung. Der Schalter wird als `selfService` in `fileusers.json` gespeichert, im API mit demselben Feldnamen. Für gemeinsame Benutzer der Web-Anmeldung siehe [Passwort selbst ändern im Webdienst](/de/docs/modules/web#self-service-password).

## File Browser {#filebrowser}

Wird unter „File Browser“ in der Gruppe „Dateidienste“ konfiguriert. Gately betreibt [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser), einen Web-Dateimanager mit Vorschau für Bilder, Videos und Dokumente, Up- und Download, Freigabelinks sowie eigener Benutzer- und Rechteverwaltung. Das ursprüngliche filebrowser/filebrowser wurde 2026 archiviert und erhält keine Sicherheitskorrekturen mehr, daher betreibt Gately den weiterhin gepflegten Quantum-Fork.

Das Programm ist nicht in Gately enthalten. Die Karte „Online installieren“ unten auf der Seite lädt FileBrowser Quantum von GitHub nach `bin/filebrowser` im Konfigurationsverzeichnis und unterstützt Update, Installation einer bestimmten Version, einen eigenen Download-Proxy, Zurücksetzen und Deinstallieren; nach einem Update oder Zurücksetzen starten aktivierte Instanzen automatisch neu. Details unter [Online installieren, aktualisieren und zurücksetzen](/de/docs/modules/tunnels#install). „Standardeinstellungen wiederherstellen“ im Seitenkopf löscht alle Instanzen samt ihren Daten, siehe [Standardeinstellungen wiederherstellen](/de/docs/modules/tunnels#reset). Sie können das Programm auch selbst ablegen und seinen Pfad eintragen. Gesucht wird in dieser Reihenfolge: eingetragener Pfad, `bin/` im Konfigurationsverzeichnis, dann `PATH`; die Seite warnt, wenn das gefundene Programm nicht Quantum ist (etwa das ursprüngliche in `PATH`).

Jede Instanz ist ein eigener File-Browser-Prozess:

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `listenIp` | leer | Lauschadresse; leer lauscht auf allen IPv4-Adressen. `127.0.0.1` eintragen, wenn der Zugriff nur über einen Reverse Proxy des Webdienstes erfolgt |
| `port` | 8080 | Lauschport |
| `baseUrl` | `/` | Basispfad; bei pfadbasiertem Reverse Proxy im Webdienst (z. B. `/files`) denselben Pfad eintragen |
| `accessUrls` | Leer | Zugriffs-URLs, mehrere möglich, etwa `https://files.example.com/` per Reverse Proxy des Webdienstes; werden auf der Instanzkarte angezeigt. Ohne Eintrag wird die URL aus Listen-Adresse und Port abgeleitet. Schema, Host und Port der ersten URL werden in `http.externalUrl` von File Browser geschrieben, das Freigabelinks verwenden |
| `sources` | keine | Freigegebene Verzeichnisse mit `path` (absolut), `name` (Anzeigename, standardmäßig der Verzeichnisname) und `readOnly`; neue Benutzer haben standardmäßig Zugriff auf alle; sie dürfen sich nicht mit dem Konfigurationsverzeichnis von Gately überschneiden (es sein, darin liegen oder es enthalten), da File Browser die Verzeichnisse direkt liest und es nicht ausblenden kann |
| `authMethod` | `password` | Anmeldung: `password` per Passwort, `proxy` vertraut dem Benutzernamen-Header des Reverse Proxys, `noauth` ohne Anmeldung |
| `proxyHeader` | `Remote-User` | Header mit dem Benutzernamen für `proxy`; fehlende Benutzer werden automatisch angelegt |
| `adminUser` | `admin` | Admin-Benutzername |
| `adminPassword` | keins | Admin-Passwort, mindestens 8 Zeichen, bei `password` Pflicht |
| `trustProxyHeaders` | aus | Vertraut `X-Forwarded-*` und `X-Real-IP`; hinter einem Reverse Proxy einschalten |
| `disableWebDav` | aus | Schaltet die in File Browser eingebaute WebDAV-Schnittstelle ab |
| `locale` | leer | Oberflächensprache für neue Benutzer, etwa `de`; leer bedeutet Englisch |
| `tokenHours` | 2 | Sitzungsdauer in Stunden |

- Das Admin-Passwort wird bei jedem Start mit File Browser abgeglichen, der Wert in Gately hat also Vorrang; weitere Benutzer, Freigabelinks und persönliche Einstellungen werden in File Browser verwaltet und in der Datenbank der Instanz gespeichert.
- Konfigurationsdatei, Datenbank und Cache liegen in `filebrowser/<Instanzschlüssel>/` im Konfigurationsverzeichnis, die Konfigurationsdatei mit 0600; das Admin-Passwort erreicht den Prozess über eine Umgebungsvariable und wird nie in eine Datei geschrieben. Beim Löschen einer Instanz wird dieses Verzeichnis entfernt, die Dateien in den freigegebenen Verzeichnissen bleiben erhalten.
- Eine Instanz, deren freigegebenes Verzeichnis nicht existiert, startet nicht, und ihre Karte nennt den Grund.
- Für Zugriff von außen empfiehlt sich im [Webdienst](/de/docs/modules/web) eine Reverse-Proxy-Site auf `http://127.0.0.1:Port`, geschützt mit HTTPS und Zugriffskontrolle, mit eingeschaltetem „Proxy-Headern vertrauen“. Die Methode `proxy` braucht die Forward-Authentifizierung des Webdienstes, die den Benutzernamen in den Header schreibt, und der File-Browser-Port muss von außen unerreichbar bleiben, sonst lässt sich der Header zur Anmeldung fälschen.
- Dateien werden mit der Identität des Gately-Prozesses gelesen und geschrieben.
- **Zusätzliche Konfiguration**: Unter **Zusätzliche Konfiguration** im Bearbeitungsfenster lassen sich Parameter ergänzen, die das Formular nicht hat, im YAML-Format der FileBrowser-Quantum-`config.yaml`. Beim Speichern wird sie Ebene für Ebene in die erzeugte Konfiguration eingemischt, bei gleichnamigen Parametern gilt der Wert der zusätzlichen Konfiguration, zum Beispiel um den Site-Namen zu ändern, die Registrierung zu öffnen oder die OIDC-Anmeldung einzuschalten:

  ```yaml
  frontend:
    name: Dateien zu Hause
  auth:
    methods:
      password:
        signup: true
  ```

  Die Parameter hinter den Feldern oben, die Datenbank, das Cache-Verzeichnis, die Protokolle und das freigegebene Verzeichnis `server.sources` (Gately prüft, dass es sich nicht mit dem Konfigurationsverzeichnis überschneidet) lassen sich hier nicht schreiben; beim Speichern werden die kollidierenden Parameternamen aufgelistet. Die verfügbaren Parameter stehen in der [FileBrowser-Quantum-Konfigurationsdokumentation](https://filebrowserquantum.com/en/docs/configuration/). Die zusätzliche Konfiguration kann Geheimnisse enthalten (etwa das OIDC-`clientSecret`); schreibgeschützte Konten und schreibgeschützte Tokens sehen ihren Inhalt nicht.

## Speicher-Einbindungen

Fügen Sie Einbindungen unter „Speicher-Einbindungen“ in der Gruppe „Dateidienste“ hinzu und verwalten Sie Dateien online auf der Seite.

| Feld | Beschreibung |
| --- | --- |
| `name`, `remark`, `enable` | Name, Bemerkung und Aktivierungsschalter |
| `type` | `local` (lokales Verzeichnis), `webdav` (entferntes WebDAV) oder `smb` (SMB-Freigabe) |
| `path` | Lokales Verzeichnis, muss ein vorhandener absoluter Pfad sein (für `local`); es darf weder das Konfigurationsverzeichnis von Gately sein noch darin liegen; ein Verzeichnis, das es enthält (etwa ein ganzes Datenvolume), kann verwendet werden, das Konfigurationsverzeichnis wird dann automatisch ausgeblendet |
| `url`, `username`, `password` | Entfernte Adresse und Konto; das Passwort wird in der Oberfläche maskiert (für `webdav` und `smb`). Eine WebDAV-Adresse beginnt mit `http://` oder `https://`; eine SMB-Adresse hat die Form `smb://host[:port]/freigabe[/unterverzeichnis]`, unterstützt wird SMB2/3, ohne Benutzername wird als Gast verbunden |
| `skipVerify` | Prüfung des HTTPS-Zertifikats überspringen (für `webdav`) |
| `domain` | Domäne oder Arbeitsgruppe für die SMB-Anmeldung, meist leer (für `smb`) |
| `readOnly` | Schreibgeschützt einbinden; der Dateimanager lehnt jeden Schreibvorgang ab |

Der Online-Dateimanager unterstützt das Durchsuchen von Verzeichnissen, das Herunterladen von Dateien, Streaming-Uploads (die ganze Datei wird nicht in den Arbeitsspeicher geladen), das Anlegen von Verzeichnissen, Umbenennen und Löschen. Eine Einbindung kann als Zielort einer Sicherungsaufgabe dienen: Sicherungsdateien werden in das angegebene Verzeichnis der Einbindung geschrieben, und alte Dateien werden gemäß der Aufbewahrungsrichtlinie bereinigt.

Vor dem Löschen oder Deaktivieren einer Speicher-Einbindung listet der Bestätigungsdialog die betroffenen Objekte auf: Backup-Ziele und Zertifikatsbereitstellungen, die in diese Speicher-Einbindung schreiben; bei lokalen Verzeichnissen zusätzlich WebDAV-, FTP- und SMB-Benutzer und -Freigaben, File-Browser-Freigabeverzeichnisse, Wurzelverzeichnisse statischer Sites und lokale Verzeichnisbereitstellungen von Zertifikaten, deren Verzeichnis sich mit dem der Einbindung überschneidet (als Abgleich nach Verzeichnis gekennzeichnet), jeweils mit Erläuterung der Auswirkungen. Nur-Lese-Konten können dies über die Schnittstelle `GET /api/system/refs/storage/<Einbindungs-Key>` abrufen.

## rclone-Mounts {#rclone}

Wird unter „rclone-Mounts“ in der Gruppe „Dateidienste“ konfiguriert. Gately betreibt [rclone](https://rclone.org) und bindet entfernte WebDAV-Cloudspeicher als lokales Laufwerk (unter Windows als Laufwerksbuchstabe) oder Verzeichnis ein. Danach können lokale Programme, WebDAV, FTP, SMB und File Browser von Gately sowie [Speicher-Einbindungen](#speicher-einbindungen) den Cloudspeicher wie ein lokales Verzeichnis nutzen, etwa OpenList, Nextcloud oder einen anderen WebDAV-Dienst unter `/mnt/cloud` einbinden und per SMB im lokalen Netz freigeben.

Das Programm ist nicht in Gately enthalten. Die Karte „Online installieren“ unten auf der Seite lädt das offizielle rclone-Release von GitHub nach `bin/rclone` im Konfigurationsverzeichnis, prüft die SHA-256-Summe und unterstützt Update, Installation einer bestimmten Version, einen eigenen Download-Proxy, Zurücksetzen und Deinstallieren; nach einem Update oder Zurücksetzen werden aktivierte Mountpunkte automatisch neu eingebunden. Details unter [Online installieren, aktualisieren und zurücksetzen](/de/docs/modules/tunnels#install). „Standardeinstellungen wiederherstellen“ im Seitenkopf hängt alle Mountpunkte aus und löscht sie samt Cache, siehe [Standardeinstellungen wiederherstellen](/de/docs/modules/tunnels#reset). Sie können das Programm auch selbst ablegen und seinen Pfad eintragen. Gesucht wird in dieser Reihenfolge: eingetragener Pfad, `bin/` im Konfigurationsverzeichnis, dann `PATH`. Offizielle Releases gibt es für Linux (amd64, arm64, armv5 bis v7, mips, mipsle), Windows (amd64), macOS (Intel, Apple Silicon) und FreeBSD (amd64); für riscv64 gibt es kein offizielles Paket, installieren Sie rclone selbst und tragen Sie den Pfad ein.

**Systemabhängigkeiten**: Oben auf der Seite prüft Gately, was dem System fehlt, und zeigt Installationshinweise.

| System | Mount-Art | Erforderlich |
| --- | --- | --- |
| Linux (einschließlich NAS wie fnOS und Synology) | FUSE | Das Gerät `/dev/fuse` und `fusermount3` (oder `fusermount`). Debian, Ubuntu: `apt install fuse3`; meist bereits vorhanden |
| OpenWrt | FUSE | `kmod-fuse` und `fuse3-utils`: `opkg install kmod-fuse fuse3-utils` (ab OpenWrt 25.12 `apk add kmod-fuse fuse3-utils`) |
| Docker | FUSE | Das offizielle Gately-Image enthält `fusermount3`; der Container benötigt `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor:unconfined`, und das Mountpunkt-Verzeichnis wird mit `:rshared` in den Container eingebunden, damit Host und andere Container den eingebundenen Inhalt sehen (siehe Beispiel unten); dieses Verzeichnis ist im Container selbst ein Einhängepunkt, daher in den erweiterten Parametern „Nicht leeres Verzeichnis zulassen“ aktivieren |
| macOS | NFS (Standard) oder FUSE | Standardmäßig nutzt rclone seine NFS-Methode (`nfsmount`), es muss kein Treiber installiert werden; ist macFUSE oder FUSE-T installiert, wird automatisch FUSE verwendet. Die „Mount-Art“ lässt sich auch manuell festlegen |
| Windows | WinFsp | [WinFsp](https://winfsp.dev) installieren; als Mountpunkt sind ein Laufwerksbuchstabe (etwa `X:`, `*` für automatische Zuweisung) oder ein nicht vorhandenes Verzeichnis möglich; ein Laufwerksbuchstabe ist nur in der Anmeldesitzung sichtbar, in der Gately gestartet wurde, und erscheint daher bei Betrieb als Windows-Dienst nicht im Explorer – verwenden Sie dann ein noch nicht vorhandenes Verzeichnis als Einhängepunkt |
| FreeBSD | FUSE | Das Kernelmodul `fuse` laden (`kldload fuse`) und `fusermount` installieren |

Docker-Compose-Beispiel (bindet den Cloudspeicher unter `/mnt/cloud` des Hosts ein):

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    network_mode: host
    stop_grace_period: 40s
    devices:
      - /dev/fuse:/dev/fuse
    cap_add:
      - SYS_ADMIN
    security_opt:
      - apparmor:unconfined
    volumes:
      - ./gately-data:/etc/gately
      - /mnt/cloud:/mnt/cloud:rshared
```

Jeder Mountpunkt ist ein eigener rclone-Prozess:

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `name`, `remark`, `group`, `enable` | keine | Name, Bemerkung, Gruppe und Aktivierungsschalter; aktiviert wird eingebunden, beim Deaktivieren oder Löschen ausgehängt; nur Name, Notiz oder Gruppe zu ändern bindet nicht neu ein |
| `url` | keine | WebDAV-Adresse, beginnt mit `http://` oder `https://`, darf keine Zugangsdaten, Abfrageparameter oder Anker enthalten |
| `username`, `password` | leer | Konto und Passwort, leer bedeutet anonymer Zugriff; das Passwort wird in der Oberfläche maskiert, mit „Anzeigen“ erscheint der Klartext |
| `vendor` | leer | Art des WebDAV-Dienstes: `nextcloud`, `owncloud`, `sharepoint`, `sharepoint-ntlm`, `fastmail`, `rclone`; leer bedeutet allgemeines WebDAV |
| `skipVerify` | aus | Prüfung des HTTPS-Zertifikats überspringen, für selbstsignierte Zertifikate |
| `rootPath` | leer | Nur ein Unterverzeichnis der Gegenstelle einbinden, leer bindet das Wurzelverzeichnis ein |
| `mountPoint` | keine | Mountpunkt. Unter Linux und macOS ein absoluter Pfad, der bei Bedarf automatisch angelegt wird; ein vorhandenes Verzeichnis muss leer sein (Ausnahme mit „Nicht leeres Verzeichnis erlauben“); unter Windows ein Laufwerksbuchstabe oder ein nicht vorhandenes Verzeichnis; es darf nicht das Wurzelverzeichnis sein und sich nicht mit dem Konfigurationsverzeichnis von Gately überschneiden; aktivierte Mountpunkte dürfen weder gleich sein noch ineinander liegen; er darf nicht in Systemverzeichnissen wie `/etc`, `/usr`, `/boot`, `/proc` oder `/var/spool` oder in einem `.ssh`-Verzeichnis liegen und sich nicht mit dem Cache-Stammverzeichnis überschneiden; der von `df` und `mount` angezeigte Dateisystemname folgt dem Namen des Einhängepunkts, wobei Zeichen, die FUSE-Optionen nicht zulassen, ersetzt werden |
| `mountMode` | `auto` | `auto` wählt je nach System, `fuse` nutzt FUSE / WinFsp, `nfs` nutzt NFS (unter Windows nicht unterstützt) |
| `readOnly` | aus | Schreibgeschützt einbinden |
| `preset` | `standard` | Parametervorgabe, siehe nächste Tabelle |
| `options` | leer | Erweiterte Parameter, leere Einträge übernehmen die Vorgabe: `vfsCacheMode` (`off`, `minimal`, `writes`, `full`), `vfsCacheMaxSize`, `vfsCacheMaxAge`, `dirCacheTime`, `readAhead`, `bufferSize`, `readChunkSize`, `attrTimeout`, `uid`, `gid`, `umask`, `allowOther`, `allowNonEmpty`, `noModTime`, `volName` (Windows, macOS), `networkMode` (Windows) |
| `extraArgs` | leer | Wird unverändert an die rclone-Befehlszeile angehängt, Anführungszeichen und Backslash-Escapes werden unterstützt; Optionen, die Gately selbst verwaltet oder die ein Sicherheitsrisiko darstellen, etwa `--rc`, `--config`, `--daemon`, `--password-command` und `--cache-dir`, werden abgelehnt; ebenso abgelehnt werden Optionen, die Netzwerkdienste öffnen, beliebige Dateien lesen oder schreiben oder Zugangsdaten ins Log schreiben, etwa `--addr`, `--metrics-addr`, `--cpuprofile`, `--temp-dir`, `--ca-cert` und `--dump` |

| Vorgabe | Einsatz | Parameter |
| --- | --- | --- |
| `standard` | Alltägliche Dokumente und die meisten WebDAV-Dienste | `vfsCacheMode=writes`, `dirCacheTime=5m` |
| `media` | Video und Musik abspielen | `vfsCacheMode=full`, `vfsCacheMaxSize=10G`, `vfsCacheMaxAge=12h`, `dirCacheTime=30m`, `readAhead=128M`, `bufferSize=32M` |
| `lowmem` | Geräte mit wenig Arbeitsspeicher und Flash, etwa Router | `vfsCacheMode=minimal`, `dirCacheTime=5m`, `bufferSize=4M`, `readChunkSize=8M` |
| `custom` | Alles selbst eintragen | Keine Vorgabewerte, nicht ausgefüllte Einträge nutzen die rclone-Standardwerte |

- Konto, Passwort und Zertifikatsschalter erreichen rclone über Umgebungsvariablen und sind in der Befehlszeile nicht sichtbar; das Passwort wird im verborgenen Format von rclone übergeben, die von rclone verwendete Konfigurationsdatei ist leer, eine auf dem Rechner vorhandene `rclone.conf` wird nicht gelesen.
- Beendet sich rclone unerwartet, startet Gately es automatisch neu und räumt vorher verwaiste Mounts auf (unter Linux `Transport endpoint is not connected`); beim Beenden von Gately sowie beim Deaktivieren und Löschen eines Mountpunkts wird ausgehängt. Gately hängt nur Mounts von rclone selbst aus, andere Dateisysteme bleiben unberührt. Der Kartenstatus zeigt „Eingebunden“, „Verwaist“ oder den Fehlergrund.
- Der Cache liegt standardmäßig unter `rclone/<Mountpunkt-Schlüssel>/cache` im Konfigurationsverzeichnis. Die Vorgabe `media` und der Cache-Modus `full` belegen viel Platz; auf Geräten mit kleinem Flash wie Routern tragen Sie im Feld „Cache-Wurzelverzeichnis“ der Seite einen absoluten Pfad auf einem externen Datenträger ein; die rclone-Kategorie unter „Speicherbelegung“ in den Einstellungen zählt diesen Platz. Beim Löschen eines Mountpunkts wird sein Cache mitgelöscht. Das Cache-Stammverzeichnis darf nicht in einem Systemverzeichnis, im Konfigurationsverzeichnis von Gately oder in einem Mountpunkt liegen.
- In den Cache-Modi `writes` und `full` werden in den Cloudspeicher geschriebene Dateien zuerst in den lokalen Cache geschrieben und standardmäßig nach etwa 5 Sekunden hochgeladen. Beim Deaktivieren, Neustarten oder Beenden hängt rclone zuerst aus und lädt dann die ausstehenden Inhalte aus dem Cache hoch; Gately wartet höchstens 30 Sekunden und beendet den Prozess danach zwangsweise, deaktivieren Sie einen Mountpunkt daher nicht mitten in einem großen Upload. Wenn Schreibvorgänge sofort persistiert sein müssen, nutzen Sie den Cache-Modus `off`. Unter Windows wird rclone beim Deaktivieren oder Beenden sofort beendet, ohne auf Uploads zu warten; Docker beendet den Prozess standardmäßig 10 Sekunden nach dem Stoppen eines Containers hart. Setzen Sie bei Schreib-Cache in Compose `stop_grace_period: 40s` (`docker stop -t 40`), sonst wird der restliche Cache-Inhalt erst beim nächsten Einbinden hochgeladen.
- WebDAV-Speicher mit aktivierter Option „Ins System einbinden“ in Lucky erhalten beim Import von `lucky_storagemanagement.lkcf` zugleich einen passenden rclone-Mountpunkt (standardmäßig deaktiviert, nach Prüfung der Abhängigkeiten aktivieren; wählen Sie beim Import „Aktivierungsstatus beibehalten“, wird der Status aus Lucky übernommen), siehe [Migration von Lucky](/de/docs/guide/migration).
- Vor dem Löschen oder Deaktivieren eines Mounts listet der Bestätigungsdialog die Objekte auf, deren Verzeichnis sich mit dem Mount überschneidet, und erläutert die Auswirkungen: WebDAV-, FTP- und SMB-Benutzer und -Freigaben, File-Browser-Freigabeverzeichnisse, Wurzelverzeichnisse statischer Sites, lokale Verzeichnisbereitstellungen von Zertifikaten und Speicher-Einbindungen vom Typ lokales Verzeichnis; die Schnittstelle ist `GET /api/system/refs/rclone/<Mount-Key>`.
- API-Token mit Schreibrecht können den Cloudspeicher in ein beliebiges Verzeichnis des Servers einbinden und rclone-Befehlszeilenparameter ausführen, das entspricht Schreibrechten für Dateien und Befehle; vergeben Sie sie nur an vollständig vertrauenswürdige Skripte.

## Wake-on-LAN

Verwalten Sie Geräte unter „Wake-on-LAN“ und senden Sie ihnen Magic Packets (6 Bytes `0xFF`, gefolgt von der 16-fach wiederholten MAC).

| Feld | Standard | Beschreibung |
| --- | --- | --- |
| `name` | Keiner | Gerätename, Pflicht |
| `macs` | Keine | MAC-Adressen, eine pro Zeile, mindestens eine; für ein Gerät können Sie mehrere eintragen |
| `broadcastIps` | Leer | IPv4-Broadcast-Adressen. Ist das Feld leer, werden Pakete an `255.255.255.255` und die Broadcast-Adresse jeder aktivierten Netzwerkschnittstelle gesendet |
| `port` | 9 | UDP-Zielport |
| `repeat` | 3 | Wie oft jede MAC gesendet wird, bis zu 20 |
| `checkAddr` | Leer | Adresse für die Online-Prüfung in der Form `host:port`, zum Beispiel `192.168.1.10:3389`; leer lassen, um die Prüfung zu überspringen |
| `shutdownMode` | Leer | Methode für das Fern-Herunterfahren: `agent` (Agent auf dem Gerät), `ssh` (SSH-Befehl) oder `http` (HTTP-Anfrage); leer lassen, um es zu deaktivieren |
| `shutdownConn` | Leer | SSH-Verbindung aus dem [Web-Terminal](/de/docs/modules/terminal), die die Methode `ssh` verwendet |
| `shutdownCommand` | Keiner | Befehl zum Herunterfahren der Methode `ssh`, einzeilig, z. B. `shutdown -h now` oder `shutdown /s /t 0` |
| `agentToken` | Automatisch erzeugt | Agent-Token der Methode `agent`, in der API maskiert |
| `shutdownHttp` | Leer | Anfrage der Methode `http`: `method`, `url`, `headers`, `body`, `insecure` |
| `bemfaTopic` | Leer | Bemfa-Topic; leer lassen für keine Sprachsteuerung; pro Gerät eindeutig |
| `remark` | Leer | Bemerkung |

Klicken Sie in der Geräteliste auf „Aufwecken“, um das Magic Packet zu senden; die Seite zeigt anhand von `checkAddr`, ob das Gerät online ist.

### Fern-Herunterfahren

Wählen Sie beim Gerät unter *Fernabschaltung* eine Methode, dann erhält die Gerätekarte eine Schaltfläche zum Herunterfahren; die API lautet `POST /api/wol/devices/{key}/shutdown`. Der Anfragekörper kann entfallen, oder mit `{"action": "reboot"}` bzw. `{"action": "sleep"}` wird neu gestartet bzw. in den Ruhezustand versetzt (nur bei der Agent-Methode). Pro Gerät läuft jeweils nur eine Aktion, höchstens 30 Sekunden; nach erfolgreichem Herunterfahren oder Ruhezustand wird der Bemfa-Schalterzustand auf „aus“ gesetzt.

| Methode | Geeignet für | Unterstützte Aktionen |
| --- | --- | --- |
| Agent | Windows, Linux, macOS und OpenWrt; das Gerät muss keinen Port öffnen und SSH nicht aktivieren | Herunterfahren, Neustart, Ruhezustand |
| SSH-Befehl | Hosts mit aktiviertem SSH-Dienst, die im Web-Terminal gespeichert sind | Herunterfahren |
| HTTP-Anfrage | Dienste mit HTTP-Schnittstelle, etwa Home Assistant, smarte Steckdosen oder ein bereits auf dem Gerät vorhandenes Abschaltwerkzeug | Herunterfahren |

#### Agent {#agent}

Auf dem gesteuerten Gerät läuft ein Agent-Skript. Es verbindet sich selbstständig mit Gately, holt Anweisungen per Long Polling und führt nach dem Empfang lokal das Herunterfahren, den Neustart oder den Ruhezustand aus. Der Agent akzeptiert nur diese drei festen Aktionen, Gately kann ihn also keinen anderen Befehl ausführen lassen; das Gerät muss keinen Port öffnen, und Gately speichert keine Anmeldedaten des Geräts.

1. Stellen Sie die Methode des Geräts auf *Agent* und speichern Sie; Gately erzeugt ein Token für das Gerät und öffnet die Installationsanleitung (später lässt sie sich über *Agent* auf der Gerätekarte erneut öffnen);
2. Prüfen Sie, dass *Gately-Adresse* eine vom Gerät erreichbare Adresse der Verwaltungsoberfläche ist (standardmäßig die aktuelle Adresse des Browsers; beim Zugriff über das einheitliche fnOS-Gateway auf die direkte Adresse ändern), und aktivieren Sie *Zertifikat nicht prüfen*, wenn Gately ein selbstsigniertes Zertifikat verwendet;
3. Wählen Sie das Betriebssystem des Geräts, kopieren Sie den Installationsbefehl und führen Sie ihn auf dem Gerät aus:

| System | Wo ausführen | Installiert als | Protokoll |
| --- | --- | --- | --- |
| Windows | PowerShell als Administrator | Beim Start ausgeführte geplante Aufgabe „Gately Agent“ des SYSTEM-Kontos | `C:\ProgramData\GatelyAgent\agent.log` |
| Linux | Terminal (benötigt sudo sowie curl oder wget) | systemd- oder OpenRC-Dienst `gately-agent` | `journalctl -u gately-agent` oder `/var/log/gately-agent.log` |
| macOS | Terminal (benötigt das Administratorpasswort) | launchd-Daemon `cn.gately.agent` | `/var/log/gately-agent.log` |
| OpenWrt | SSH (root), mit curl oder dem systemeigenen wget | procd-Dienst `gately-agent`, Konfiguration bleibt bei Systemupgrades erhalten | `logread -e gately-agent` |

Der Installationsbefehl lädt das Skript von Gately herunter (es lässt sich auch direkt in der Installationsanleitung herunterladen) und prüft zuerst seine SHA-256-Prüfsumme (`sha256sum` unter Linux und OpenWrt, `shasum -a 256` unter macOS, `Get-FileHash` unter Windows); weicht sie von der Prüfsumme ab, die Gately vorgibt, meldet er `gately-agent: checksum mismatch` und bricht ab, sonst installiert er genau dieses geprüfte Skript. Das Token wird im Anfragekörper und über eine Umgebungsvariable übergeben, nie in der URL oder in den Befehlszeilenargumenten eines Prozesses: curl und wget lesen es aus einer mit `mktemp` angelegten temporären Datei, sudo reicht die Umgebungsvariablen mit `--preserve-env` weiter. Auch beim Herunterladen über unverschlüsseltes HTTP oder mit *Zertifikat nicht prüfen* wird ein manipuliertes Skript daher nie ausgeführt; das Token wird dabei allerdings im Klartext übertragen, eine HTTPS-Adresse ist deshalb empfehlenswert. Sobald der Agent verbunden ist, zeigt die Gerätekarte „online“ sowie den vom Agent gemeldeten Hostnamen, das System und die Quelladresse; Geräte mit der Agent-Methode brauchen keine Adresse für die Online-Prüfung.

- Das Token entspricht dem Ein-/Ausschalter des Geräts. Die Konfigurationsdatei ist nur für root lesbar (unter Windows für SYSTEM und Administratoren). Ein Token gilt nur für ein Gerät: Verbindet sich ein anderer Rechner mit demselben Token, wird er abgewiesen und ein Hinweis im Protokoll erscheint;
- Eine Anweisung gilt nur 10 Sekunden nach der Ausgabe: Der Agent bestätigt zuerst und führt sie erst nach der Antwort von Gately aus. Ist der Agent offline, kommt sofort ein Fehler, und die Anweisung wird nicht bis zum nächsten Online-Gehen vorgehalten;
- Nach dem *Neu erzeugen* des Tokens oder dem Wechsel auf eine andere Methode wird der alte Agent sofort getrennt und muss mit dem neuen Befehl neu installiert werden;
- Der Agent fragt alle 25 Sekunden ab und versucht es nach einem Verbindungsabbruch in Abständen von 5 Sekunden bis zu 60 Sekunden erneut;
- Installationsort: `/usr/local/bin/gately-agent` unter Linux, `/Library/Gately/gately-agent` unter macOS (`/usr/local/bin` überlässt Homebrew oft einem normalen Benutzer) und `/usr/bin/gately-agent` unter OpenWrt; das Installationsverzeichnis muss root gehören und darf für andere Benutzer nicht beschreibbar sein, sonst wird die Installation abgelehnt. Unter Windows ist es `C:\ProgramData\GatelyAgent`, dessen Berechtigungen vollständig ersetzt werden, sodass nur SYSTEM und Administratoren Zugriff haben; existiert das Verzeichnis bereits, ist aber eine Verknüpfung (Junction oder symbolischer Link) oder gehört nicht SYSTEM bzw. den Administratoren, wird die Installation mit dem Hinweis abgelehnt, das Verzeichnis zu prüfen und zu löschen;
- Deinstallation: Kopieren Sie den Deinstallationsbefehl aus der Installationsanleitung. Unter Windows lautet er `powershell -ExecutionPolicy Bypass -File "$env:ProgramData\GatelyAgent\gately-agent.ps1" uninstall`, unter Linux `sudo sh /usr/local/bin/gately-agent uninstall`, unter macOS `sudo sh /Library/Gately/gately-agent uninstall` und unter OpenWrt `sh /usr/bin/gately-agent uninstall`;
- Ruhezustand: Windows hält in den Arbeitsspeicher an (ein Rechner mit deaktiviertem Ruhezustand scheitert, und das Protokoll weist darauf hin), Linux verwendet `systemctl suspend`, macOS `pmset sleepnow`; um ein schlafendes Gerät per Wake-on-LAN aufzuwecken, muss Wake-on-LAN in der Netzwerkkarte oder im System erlaubt sein.

Die Agent-Schnittstellen liegen unter `/api/wol/public/agent/`. Sie verlangen keine Anmeldung und akzeptieren nur das Token des Geräts; ist ein sicherer Einstieg gesetzt, erreichen auch Anfragen mit gültigem Token die Schnittstellen, und „Nur LAN-Zugriff“ sowie die Sperrliste gelten weiterhin. Die Verwaltungsschnittstelle `GET /api/wol/agent-scripts` liefert die SHA-256-Prüfsumme jedes Agent-Skripts, nach Dateiname indiziert.

#### SSH-Befehl

Wählen Sie eine SSH-Verbindung aus dem Web-Terminal und geben Sie einen Befehl zum Herunterfahren ein:

- Die Verbindung muss einmal im Web-Terminal geöffnet worden sein, damit ihr Host-Schlüssel gespeichert ist; Gately vertraut unbeaufsichtigt keinen unbekannten Hosts;
- Jedes Herunterfahren öffnet eine neue SSH-Verbindung und schließt sie danach, sodass nie eine veraltete Verbindung von vor dem Neustart des Geräts genutzt wird;
- Beim Herunterfahren bricht die SSH-Verbindung oft ab, bevor ein Exit-Code zurückkommt; das gilt als begonnenes Herunterfahren;
- Das Formular bietet gängige Befehle für Linux (`shutdown -h now`), Windows (`shutdown /s /t 0`) und macOS (`sudo -n shutdown -h now`). Windows benötigt den aktivierten OpenSSH-Server; unter Linux können Nicht-Root-Benutzer `sudo -n shutdown -h now` mit passwortlosem sudo für diesen Befehl verwenden.

#### HTTP-Anfrage

Geben Sie die Anfrage-URL (`http://` oder `https://`), die Methode, die Header und den Körper an; ein Antwortstatus 2xx gilt als Erfolg, und der Antwortinhalt erscheint im Ergebnis. Steht die Methode auf *Automatisch*, verwendet eine Anfrage mit Körper `POST`, sonst `GET`; beginnt der Körper mit `{` oder `[` und ist kein `Content-Type` angegeben, wird er als JSON gesendet. Legen Sie Zugangsdaten (etwa `Authorization: Bearer …`) in den Headern ab; Konten mit reinem Lesezugriff sehen die Werte maskiert, und die Adresse in den Protokollen enthält keine Abfrageparameter. Verwendet das Ziel ein selbstsigniertes Zertifikat, können Sie *Zertifikat nicht prüfen* aktivieren.

API-Tokens benötigen zusätzlich zu `wol:write` die Berechtigung `webterminal:write`, um Geräte anzulegen, zu bearbeiten, zu kopieren oder ein Herunterfahren auszulösen (die SSH-Methode kann Befehle über eine SSH-Verbindung festlegen oder ausführen); das Auflisten der verfügbaren SSH-Verbindungen benötigt `wol:read` und `webterminal:read`; das Anzeigen des Agent-Tokens (`GET /api/wol/devices/{key}/secrets`) und das Neuerzeugen (`POST /api/wol/devices/{key}/agent-token`) benötigen `wol:write`.

### Bemfa-Sprachsteuerung {#bemfa}

Mit angebundenem [Bemfa](https://cloud.bemfa.com) schalten Sprachassistenten wie Xiao AI, Xiaodu oder Google Assistant Geräte ein und aus:

1. Legen Sie in der Bemfa-Konsole unter MQTT-Gerätecloud ein Topic an, dessen Name auf `001` (Steckdose) oder `006` (Schalter) endet, z. B. `pc001`;
2. Tragen Sie dasselbe Topic beim Gerät ein, unter *Wake-on-LAN → Bemfa* den privaten Benutzerschlüssel aus der Konsole, und aktivieren Sie es;
3. Verknüpfen Sie Ihr Bemfa-Konto in Mi Home (Xiao AI), Xiaodu oder Google Home und synchronisieren Sie die Geräte.

Danach weckt „Einschalten“ das Gerät und „Ausschalten“ fährt es herunter (Fern-Herunterfahren muss eingerichtet sein); nach erfolgreicher Aktion wird der Zustand an Bemfa zurückgeschrieben. Gately verbindet sich per MQTT 3.1.1 über TLS mit `bemfa.com:9503` und prüft das Zertifikat; der private Schlüssel dient als Client-ID, wird nur über diese verschlüsselte Verbindung verwendet und in der API maskiert. Nach einer Trennung versucht Gately es ab 5 Sekunden bis höchstens alle 5 Minuten erneut; der vorige Zustand, den der Server beim Abonnieren erneut sendet (Retained-Nachrichten und alles, was innerhalb von 3 Sekunden nach dem Abonnieren eintrifft), wird nicht ausgeführt, und derselbe Befehl innerhalb von 10 Sekunden wird nur einmal ausgeführt; auch erfolgreiches Wecken oder Herunterfahren über die Oberfläche oder API schreibt den Zustand zurück. Pro privatem Schlüssel kann nur ein Client online sein: Verbindet sich ein anderes Programm oder ein anderes Gately mit demselben Schlüssel, werfen sich beide gegenseitig hinaus.

## Geplante Aufgaben

Führen Sie Befehle aus oder senden Sie HTTP-Anfragen nach einem Cron-Zeitplan.

- `spec` unterstützt Standardausdrücke mit 5 Feldern, ein optionales Sekundenfeld (6 Felder, etwa `*/30 * * * * *`) sowie Deskriptoren wie `@every 10m` und `@daily`;
- Bei `type` gleich `command` läuft `command` über `sh -c` (unter Windows eine temporäre `.bat`), und die Umgebung erhält `taskName` sowie eine gleichnamige Variable in Großbuchstaben mit dem Präfix `GATELY_`;
- Bei `type` gleich `http` wird eine Anfrage gemäß der `http`-Konfiguration gesendet, mit den Feldern `url`, `method` (GET, POST, PUT, PATCH, DELETE), `headers` (jeweils als `Key: Value`), `body`, `successContent` (der Antwort-Body muss einen seiner Einträge enthalten, damit es als Erfolg zählt; ist das Feld leer, wird nur ein 2xx-Status geprüft), `timeout`, `insecureSkipVerify` und `proxy` (leer bedeutet kein Proxy, `update` verwendet den globalen Update-Proxy, alternativ eine Proxy-Adresse mit `http://`, `https://` oder `socks5://`);
- Aufgaben lassen sich aktivieren oder deaktivieren, die Seite zeigt die nächste Laufzeit, und eine Aufgabe kann von Hand sofort ausgeführt werden;
- Ist der vorherige Lauf derselben Aufgabe noch nicht beendet, wird der neue Auslöser übersprungen;
- Jede Aufgabe behält ihre letzten 20 Laufprotokolle mit Startzeit, Dauer, Erfolg oder Fehler, ob manuell ausgelöst, sowie der Ausgabe (eine Zusammenfassung von bis zu 4000 Zeichen);
- Eine Aufgabe kann bei Fehlern wiederholt werden: `retries` (0 bis 5) und `retryInterval` (Sekunden, 1 bis 3600; 10, wenn Wiederholungen ohne Intervall aktiviert werden). Die Aufgabe bleibt während der Wiederholungen im Zustand „läuft“, dazwischen fällige Auslösungen werden ebenfalls übersprungen; jeder Lauf belegt einen einzigen Protokolleintrag mit der Anzahl der Versuche;
- Schlägt ein geplanter Lauf nach allen Wiederholungen weiter fehl, wird das Ereignis `cron.failed` veröffentlicht. Legen Sie im Benachrichtigungscenter eine Regel an, die es (oder `cron.*`) abonniert, um es über den gewählten Kanal zu erhalten; Fehler manueller Läufe benachrichtigen nicht. Der Schalter „Fehlerbenachrichtigung“ im Aufgabeneditor ist standardmäßig an; ausgeschaltet verstummt nur diese Aufgabe (Aufgabenfeld `muteFail`), andere Aufgaben bleiben unberührt.
- „Protokollausgabe“ im Aufgabeneditor (Aufgabenfeld `logOutput`) legt fest, ob die Läufe der Aufgabe Laufzeitprotokolle schreiben: `all` (alle, Standard); `failure` (nur Fehler: jeder fehlgeschlagene Versuch, das endgültige Scheitern und das Ergebnis, wenn eine Wiederholung gelingt; auf Anhieb erfolgreiche Läufe schreiben nichts); `none` (keine). Betroffen sind nur die Laufzeitprotokolle: Verlauf, Fehlerbenachrichtigungen und Status des letzten Laufs bleiben unverändert, und eine Aufgabe, die sich nicht einplanen lässt, wird immer protokolliert. Die globale Protokollstufe gilt weiterhin. Läufe ohne Laufzeitprotokolle haben im Verlauf keine Schaltfläche „Protokolle dieses Laufs“, eine Zeile oben im Verlauf erklärt den Grund (Feld `logged` ist `false`). Für minütlich laufende Aufgaben eignet sich „Nur Fehler“;
- **Test ausführen** / **Test senden** im Bearbeitungsdialog führt die Aufgabe einmal mit den aktuellen Eingaben aus (ohne vorher zu speichern): Befehle zeigen Exit-Code und Ausgabe, HTTP-Anfragen Variablenwerte, tatsächliche Anfrage und Antwort; Tests erscheinen nicht im Verlauf, werden nicht wiederholt und lösen keine Fehlerbenachrichtigung aus. Der Endpunkt ist `POST /api/cron/test` (nur mit Anmeldesitzung; API-Tokens erhalten 403);
- Das Erstellungsformular validiert und parst den Ausdruck.

## Übersicht und Laufzeitprotokolle

- Ganz oben auf der Seite „Übersicht“ fasst „Handlungsbedarf“ die Warnungen und Fehler aller Module zusammen (Fehler zuerst, ein Klick führt zum jeweiligen Modul, standardmäßig 5 Einträge, aufklappbar); gibt es keine Probleme, erscheint nur eine Zeile „Alles in Ordnung“. Einträge, die Sie nicht bearbeiten möchten, lassen sich mit „Ignorieren“ ausblenden; sie erscheinen wieder, wenn sie sich ändern oder nach einer Behebung erneut auftreten. „Wieder anzeigen“ hebt alle Ausblendungen auf; gespeichert wird dies im aktuellen Browser. Daneben zeigt die Karte „Letzte Ereignisse“ die jüngsten 5 Warnungen und Fehler der letzten 24 Stunden aus der [Störungszeitachse](/de/docs/guide/timeline) und wird mit dem Status jede Minute aktualisiert.
- Die Seite „Übersicht“ zeigt Host-Informationen: CPU-Modell, Auslastung und Last, Arbeitsspeicher, Datenträger, Adressen der Netzwerkschnittstellen und Live-Raten, öffentliche IPv4 und IPv6 (zum Kopieren anklicken; übernommen aus den Adressen der DDNS-Aufgaben, ohne DDNS-Aufgabe per „Öffentliche IP abfragen“ einmalig auf Anforderung abgefragt; vom Netzwerk-Selbsttest ermittelte Adressen erscheinen ebenfalls hier), den Dienststatus jedes Moduls sowie für den Gately-Prozess Version, Commit, Build-Zeit, Startzeit, PID, CPU, resident Memory, Go-Heap und Anzahl der Goroutinen;
- Wenn Gately externe Programme verwaltet (frp, Tailscale, NetBird, Cloudflare-Tunnel, File Browser), zeigt die Seite „Übersicht“ zusätzlich die Karte „Verwaltete Prozesse“ mit Modul und Instanz, Programmname, PID, Laufzeit, Anzahl der Neustarts, CPU und resident Memory jedes Prozesses und den Summen in der Kartenüberschrift; ein Klick auf eine Zeile öffnet das Modul. Gezählt wird nur der Prozess selbst, nicht die von ihm gestarteten Kindprozesse, und Pfade und Startargumente werden nicht angezeigt;
- Der Tab „Laufzeitprotokolle“ der Seite „Protokolle“ sammelt die Laufzeitprotokolle des Systems und aller Module, darunter die Betriebsaufzeichnungen von Docker, FTP und geplanten Aufgaben, und lässt sich modulübergreifend zusammengeführt ansehen, siehe [Laufzeitprotokolle](/de/docs/guide/configuration#log-filter).

## Designs

Die Oberfläche bietet 15 Farbpaletten in zwei Gruppen, Gately-Originale (Smaragd, Ozean, Frisch, Sakura, Sonnenuntergang, Mitternacht, Punk) und Klassiker (GitHub, Nord, Dracula, Catppuccin, Tokyo Night, Gruvbox, Rosé Pine, Solarized); jede Palette hat eine helle und eine dunkle Variante. Als Modus stehen Hell, Dunkel und „System folgen“ zur Wahl, das die helle oder dunkle Variante der aktuellen Palette verwendet. Jede Palette kann eine von 10 vordefinierten Akzentfarben oder eine Farbe aus der Farbauswahl des Systems erhalten; Logo und Verlauf der Anmeldeseite folgen ihr, und eine erneute Wahl der Palette entfernt die eigene Akzentfarbe. Ecken können eckig, wie in der Palette oder abgerundet sein. Die Design-Einstellungen (Palette, Hell/Dunkel, Akzentfarbe, Ecken) werden auf dem Server gespeichert und sind unter derselben Verwaltungsadresse am Computer und am Handy gleich. Ist auf dem Server noch nichts gespeichert, dient die Auswahl des aktuellen Geräts als Anfangswert; schreibgeschützte Konten verwenden das gespeicherte Design.

# SSL-Zertifikate

Stellen Sie Zertifikate automatisch aus und erneuern Sie sie, damit die [Web-Dienste](/de/docs/modules/web) sie nutzen oder Sie sie in andere Software exportieren können.

Decken mehrere Zertifikate dieselbe Domain ab, wird das zuletzt ablaufende verwendet; Reihenfolge und Gruppen der Zertifikatsliste wirken sich nur auf die Anzeige aus.

## Funktionen

- **ACME DNS-01** mit automatischer Ausstellung und Erneuerung, das die DNS-Anbieter aus [Dynamischem DNS](/de/docs/modules/ddns) wiederverwendet, ohne dass die Ports 80 / 443 geöffnet sein müssen;
- **ACME HTTP-01**: braucht keinen DNS-Anbieter, setzt aber voraus, dass Port 80 jeder Domain aus dem Internet erreichbar ist; Wildcards werden nicht unterstützt;
- Wildcard-Zertifikate und EAB (zum Beispiel ZeroSSL);
- **Kurzlebige Zertifikate und IP-Adress-Zertifikate**: Mit dem kurzlebigen Profil von Let's Encrypt (etwa 6 Tage gültig) lassen sich Zertifikate für öffentliche IP-Adressen ausstellen;
- Ein vorhandenes Zertifikat hochladen oder aus Dateien lesen;
- **fnOS-Systemzertifikate**: ein in fnOS beantragtes oder importiertes Zertifikat verwenden und dessen Erneuerungen folgen;
- In ein Verzeichnis abbilden: Nach einer Änderung des Zertifikats werden die Dateien in das angegebene Verzeichnis geschrieben und ein Skript ausgeführt, sodass andere Dienste neu laden können;
- Automatische Bereitstellung: Nach einer Änderung wird das Zertifikat in mehrere lokale Verzeichnisse kopiert, per SSH auf andere Hosts übertragen und dort ein Befehl ausgeführt, oder die Docker-Container, die es nutzen, werden neu gestartet.

## fnOS-Systemzertifikate {#fnos}

Läuft Gately auf fnOS, wählen Sie als Zertifikatsquelle „fnOS-Systemzertifikat“ und dann ein Zertifikat aus fnOS unter Einstellungen → Sicherheit → Zertifikate. fnOS registriert seine Zertifikate in `/usr/trim/etc/network_cert_all.conf` und legt jede Erneuerung in einem neuen Verzeichnis ab. Gately sucht deshalb alle 30 Minuten per Domain die aktuellen Dateien, lädt das Zertifikat bei Änderungen und führt Zuordnung und automatische Bereitstellung wie gewohnt aus. Ist eine vollständige Kette (fullchain) registriert, wird sie verwendet.

- **fnOS-App (fpk)**: läuft als root und liest die Dateien direkt, unbeeinflusst von den ACLs, die fnOS standardmäßig aktiviert; keine weitere Einrichtung nötig;
- **Docker**: beide Pfade schreibgeschützt unter denselben Pfaden in den Container einbinden, zum Beispiel `/usr/trim/etc/network_cert_all.conf:/usr/trim/etc/network_cert_all.conf:ro` und `/usr/trim/var/trim_connect/ssls:/usr/trim/var/trim_connect/ssls:ro` unter `volumes` in compose. Die Dateien gehören root mit Modus 0660, der Container muss daher als root laufen (Standard beim offiziellen Image).

Die Option wird ausgeblendet, wenn Gately nicht auf fnOS läuft oder die Dateien nicht eingebunden sind. Wird das Zertifikat in fnOS gelöscht, behält Gately das zuletzt geladene Zertifikat und zeigt den Fehler im Status an.

## Von URL abrufen {#url}

Gedacht für nachgelagerte Geräte, die Zertifikate von einem Upstream-Server beziehen, der sie zentral ausstellt: Wählen Sie als Quelle **Von URL abrufen** und tragen Sie die Download-URLs von Zertifikat und privatem Schlüssel ein. Gately lädt sie alle 30 Minuten herunter und ersetzt das lokale Zertifikat nur, wenn der Schlüssel passt und das Zertifikat nicht abgelaufen ist; Zertifikatszuordnung und automatische Bereitstellung laufen danach wie gewohnt. Solange der Upstream offline ist, bleibt das vorhandene Zertifikat im Einsatz und der Status zeigt den Fehler. Der Upstream kann ein anderes Gately sein (URLs wie `https://upstream/api/ssl/certs/<Schlüssel>/download?type=pem` und `?type=key`, mit dem Header `Authorization: Bearer <API-Token>`; da der Download den privaten Schlüssel enthält, braucht das Token Schreibzugriff auf das Zertifikatsmodul), WebDAV oder ein OpenList-Download-Link (Signaturparameter stehen in der URL). Ein Header pro Zeile; nach dem Speichern werden sie ausgeblendet. Für den Download lässt sich ein eigener ausgehender Proxy festlegen.

Anfrage-Header und Passwörter in der URL gehen nur an den eingetragenen Host: Bei einer Weiterleitung auf einen anderen Host werden die Header entfernt, Weiterleitungen von https auf http werden nicht befolgt. Mit Headern oder Passwort ist `http://` nur für LAN-Adressen erlaubt (Loopback- und private IPs sowie LAN-Namen wie `.lan` oder `.local`); öffentliche Hosts brauchen `https://`. Nach einer Änderung von Schema oder Host einer Download-URL müssen die Header erneut eingegeben werden.

## DNS-01-Validierung

Wählen Sie im Zertifikat unter „Validierungsmethode“ DNS-01 und einen DNS-Anbieter. Bei der Ausstellung legt Gately den TXT-Eintrag `_acme-challenge` über die API des Anbieters an und löscht ihn nach der Validierung wieder.

Die Zugangsdaten des DNS-Anbieters können aus [gespeicherten Zugangsdaten](./ddns#saved-credentials) stammen: Mehrere Zertifikate und DDNS-Aufgaben teilen sich einen Eintrag, Änderungen gelten ab der nächsten Ausstellung.

„Hauptdomain“ ist die DNS-Zone, in der der Eintrag liegt. Bleibt das Feld leer, ermittelt Gately die autoritative Zone des Validierungseintrags per SOA-Abfrage. Dadurch werden auch Subdomains, die an einen anderen DNS-Anbieter delegiert sind (zum Beispiel `web.example.com` getrennt von `example.com` gehostet), und mehrstufige Endungen wie `example.com.cn` korrekt erkannt. Schlägt die Abfrage fehl, wird die Zone aus dem Domainnamen abgeleitet und der Grund protokolliert. Sie können die Hauptdomain auch selbst eintragen, zum Beispiel `web.example.com`.

DuckDNS speichert pro Domain nur einen TXT-Eintrag, ein neuer Wert ersetzt den alten. Enthält ein Zertifikat mehrere Namen (zum Beispiel `example.duckdns.org` und `*.example.duckdns.org`), validiert Gately sie nacheinander und wartet dazwischen 60 Sekunden, bis der zwischengespeicherte Wert abläuft; die Ausstellung dauert entsprechend länger. Lassen Sie „Hauptdomain“ leer.

Hat `_acme-challenge` einen CNAME, folgt Gately ihm standardmäßig und legt den TXT-Eintrag unter dem Zielnamen an, damit die Validierung an eine andere Domain delegiert werden kann. Ein CNAME aus einem Wildcard-Eintrag (zum Beispiel `*.example.com` auf `example.com`) wird automatisch erkannt: Er ist nur eine Nebenwirkung des Wildcards, daher folgt Gately ihm nicht, legt den TXT-Eintrag unter `_acme-challenge.example.com` an und vermerkt das im Protokoll. Soll der Eintrag immer unter `_acme-challenge` selbst liegen, aktivieren Sie unter „CNAME“ die Option „CNAME von _acme-challenge nicht folgen“.

## Netzwerk für die Ausstellung

Die Option „Netzwerk“ des Zertifikats legt das ausgehende Netzwerk bei der Ausstellung fest: „Automatisch“ überlässt die Wahl dem System, mit „Nur IPv4“ oder „Nur IPv6“ nutzen der Zugriff auf die CA, die Aufrufe der DNS-Anbieter-API und die Prüfung, ob der TXT-Eintrag propagiert ist, ausschließlich diese Adressfamilie. Hat der Host eine IPv6-Adresse, funktioniert IPv6 aber tatsächlich nicht, kann die Propagationsprüfung im automatischen Modus bei der Abfrage der autoritativen DNS-Server in eine Zeitüberschreitung laufen; wählen Sie dann „Nur IPv4“.

## HTTP-01-Validierung

Wählen Sie im Zertifikat unter „Validierungsmethode“ HTTP-01. Bei der Ausstellung ruft die CA `http://<Domain>/.well-known/acme-challenge/<token>` auf:

- Lauscht ein [Web-Dienst](/de/docs/modules/web) bereits auf Port 80, beantwortet er die Anfrage direkt, ohne bestehende Sites zu beeinträchtigen;
- Ist Port 80 frei, lauscht Gately während der Ausstellung vorübergehend selbst darauf und schließt den Port danach sofort;
- Leitet der Router den öffentlichen Port 80 auf einen anderen Port dieses Hosts weiter, tragen Sie diesen Port unter „Temporärer Port“ ein.

Viele private Breitbandanschlüsse sperren eingehende Verbindungen auf Port 80; verwenden Sie in diesem Fall DNS-01.

## Kurzlebige Zertifikate und IP-Adress-Zertifikate

„Zertifikatsprofil“ entspricht dem ACME-Profil (profile):

- **Standard**: legt die CA fest, bei Let's Encrypt 90 Tage;
- **Kurzlebig (IP-Zertifikat)**: das Profil `shortlived` von Let's Encrypt, etwa 6 Tage gültig. Gately erneuert es vor Ablauf automatisch gemäß „Vorlaufstunden für kurzlebige Zertifikate“ in den „Erneuerungseinstellungen“ (standardmäßig 24 Stunden) und versucht es nach einem Fehlschlag stündlich erneut;
- Sie können auch einen anderen Profilnamen eingeben, den die CA unterstützt.

Tragen Sie unter den Domains eine öffentliche IP-Adresse ein (IPv4 oder IPv6, etwa `203.0.113.10` oder `2001:db8::1`), um ein IP-Adress-Zertifikat zu beantragen; IP-Adressen und Domains können im selben Zertifikat stehen. Voraussetzungen:

- Let's Encrypt verwenden, das kurzlebige Profil und unter „Validierungsmethode“ HTTP-01 wählen. Die CA ruft `http://<IP>/.well-known/acme-challenge/<token>` auf, daher muss Port 80 dieser IP aus dem Internet erreichbar sein. Nach Eingabe einer IP zeigt der Editor einen Hinweis an; ein Klick auf „Automatisch einrichten“ genügt;
- Private Adressen, Loopback-Adressen und `100.64.0.0/10` können die Validierung einer öffentlichen CA nicht bestehen; für eine eigene CA (etwa einen selbst betriebenen ACME-Server im LAN) gelten diese Einschränkungen nicht;
- ZeroSSL und Google Trust Services stellen über ACME keine IP-Adress-Zertifikate aus.

Beim HTTPS-Zugriff über eine IP-Adresse sendet der Browser keinen Domainnamen (SNI); Gately wählt dann das IP-Zertifikat, das zur lokalen Adresse der Verbindung passt. Hinter NAT oder Portweiterleitung, wenn die lokale Adresse von der öffentlichen IP im Zertifikat abweicht, wird das IP-Zertifikat verwendet, das zuletzt abläuft.

Wird das Profil eines bereits ausgestellten Zertifikats zwischen Standard und kurzlebig umgestellt, wird es sofort mit dem neuen Profil neu ausgestellt. Bei kurzlebigen Zertifikaten wird eine Ablauferinnerung nur gesendet, wenn die Restlaufzeit unter die Hälfte der Vorlaufstunden fällt, was auf mehrere fehlgeschlagene Erneuerungen hinweist.

## Zertifikatszuordnung

Ist ein Zertifikat aktiviert, schreibt Gately `.crt`, `.key`, `.pem` und `_issuerCertificate.crt` in das Zuordnungsverzeichnis und führt das Änderungsskript aus.

Ein Zertifikat hat zwei Namen, beide optional. Der **Anzeigename** erlaubt beliebige Zeichen (höchstens 64) und erscheint in Zertifikatsliste, Protokollen und Benachrichtigungen. Der **Dateiname** erlaubt nur Buchstaben, Ziffern und `. _ - * @` und wird beim Schreiben in ein Verzeichnis und beim Bereitstellen verwendet. Ohne Anzeigenamen wird der Dateiname angezeigt. Die Zertifikatszuordnung erfordert einen Dateinamen.

**Test ausführen** unter dem Ablageverzeichnis führt das Skript einmal mit denselben Umgebungsvariablen wie nach einer Aktualisierung der Zertifikatsdateien aus (`$certName`, `$certDir`, `$certFile`, `$keyFile` und ihre großgeschriebenen `GATELY_`-Formen) und zeigt Exit-Code und Ausgabe, ohne vorher zu speichern; solange die Zertifikatsdateien noch nicht im Verzeichnis liegen, sind `$certFile` und `$keyFile` als Beispiel markiert. Das Skript läuft wirklich, deshalb wird vorher nachgefragt.

## Automatische Bereitstellung

Unter „Automatische Bereitstellung“ eines Zertifikats lassen sich mehrere Bereitstellungsziele hinzufügen, die nach Ausstellung, Verlängerung oder Aktualisierung des Zertifikats automatisch ausgeführt werden:

- **In lokales Verzeichnis kopieren**: Schreibt das Zertifikat in ein Verzeichnis auf diesem Rechner und führt danach lokal den Befehl unter „Nach dem Kopieren ausführen“ aus. Mehrere Verzeichnisse mit jeweils eigenem Befehl sind möglich. Werden die Zertifikatsdateien in einem Verzeichnis gelöscht oder geändert, kopiert die nächste Prüfung sie erneut. Läuft Gately in Docker, liegen Verzeichnis und Befehl im Container;
- **Auf SSH-Host hochladen**: Wählen Sie eine vorhandene SSH-Verbindung aus dem [Web-Terminal](/de/docs/modules/terminal); deren Adresse, Authentifizierung und Proxy werden übernommen. Die Zertifikatsdateien (`<Dateiname>.crt`, `.key`, `.pem`, `_issuerCertificate.crt`, wie bei der Zertifikatszuordnung, daher darf der Dateiname nicht leer sein) werden in das entfernte Verzeichnis geschrieben, danach führt der entfernte Host den Befehl aus „Nach dem Hochladen ausführen“ aus, etwa `systemctl reload nginx`. Im Befehl stehen `$certName`, `$certDir`, `$certFile` und `$keyFile` zur Verfügung. Jede Datei wird zuerst als temporäre Datei mit den passenden Rechten geschrieben und dann per Umbenennen ersetzt; der private Schlüssel erhält die Rechte 0600;
- **Lokale Container neu starten**: Nach einer Zertifikatsänderung werden die ausgewählten Docker-Container nacheinander neu gestartet. Das eignet sich für Dienste, deren Container das Zuordnungsverzeichnis einbinden und für ein neues Zertifikat neu starten müssen.
- **In einen Speicher-Einhängepunkt schreiben**: schreibt das Zertifikat in einen Einhängepunkt unter Speicher (lokales Verzeichnis, WebDAV usw.). Das Verzeichnis ist relativ zum Einhängepunkt und wird bei Bedarf angelegt. Geeignet, um Zertifikate zwischen mehreren Gately-Instanzen abzugleichen: Von der Instanz, die das Zertifikat bezieht, auf WebDAV bereitstellen und auf den anderen aus demselben Speicher lesen. Der private Schlüssel wird im Klartext geschrieben – Speicher und zugreifende Konten müssen vertrauenswürdig sein; WebDAV über HTTPS verwenden.

„In lokales Verzeichnis kopieren“ und „Auf SSH-Host hochladen“ akzeptieren Dateinamen für Zertifikat (vollständige Kette) und privaten Schlüssel, etwa `fullchain.pem` und `privkey.pem`. Sind beide angegeben, werden nur diese zwei Dateien geschrieben und der Dateiname des Zertifikats darf leer sein; leer bleiben die Dateinamen der Zertifikatszuordnung. `$certFile` und `$keyFile` im Befehl zeigen auf die tatsächlich geschriebenen Dateien.

Die automatische Bereitstellung vertraut keinem unbekannten Host: Mit der gewählten SSH-Verbindung muss zuerst einmal im Web-Terminal verbunden werden, damit der Host-Schlüssel gespeichert ist; erst dann wird übertragen. Fehlgeschlagene Bereitstellungen werden stündlich wiederholt und lösen das Ereignis „Zertifikat: Bereitstellung fehlgeschlagen“ aus, das Sie in der [Benachrichtigungszentrale](/de/docs/modules/notify) abonnieren können. „Jetzt bereitstellen“ auf der Zertifikatskarte ignoriert das Wiederholungsintervall, stellt sofort auf alle aktivierten Ziele bereit und zeigt das Ergebnis je Ziel an.

Beim Bearbeiten eines Zertifikats werden Bereitstellungen, deren Zieleinstellungen unverändert sind, nicht erneut ausgeführt; nach einer Änderung von entferntem Verzeichnis, Befehl oder Containern wird einmal neu bereitgestellt.

## Auswirkungen vor dem Löschen oder Deaktivieren eines Zertifikats {#impact}

Vor dem Löschen oder Deaktivieren eines Zertifikats (das Webdienst-Modul muss aktiviert sein) listet der Bestätigungsdialog die Site-Domains auf, die derzeit über dieses Zertifikat HTTPS erhalten, sowie das Zertifikat, das der Handshake danach stattdessen verwendet. Domains ohne Ersatzzertifikat werden markiert; sie können dann keine HTTPS-Verbindungen mehr aufbauen. Das Ersatzzertifikat wird nach denselben Regeln wie beim Handshake bestimmt: Eine exakte Domain hat Vorrang, danach das Platzhalterzertifikat der übergeordneten Ebene, und decken mehrere Zertifikate dieselbe Domain ab, wird das mit dem spätesten Ablauf gewählt. Beim Deaktivieren erscheint der Dialog nur, wenn Referenzen existieren. Die Referenzen werden bei der Bestätigung noch einmal geprüft; hat sich die Konfiguration in der Zwischenzeit geändert, wird die Liste aktualisiert und eine erneute Bestätigung verlangt. Der Endpunkt ist `GET /api/webservice/cert-impact?cert=<Zertifikat-Key>`.

## Sicherheitshinweis

Private Schlüssel werden in `ssl.json` im Konfigurationsverzeichnis gespeichert. Bewahren Sie diese Datei sicher auf und stellen Sie sicher, dass das Repository privat ist, wenn Sie sie unter Versionsverwaltung stellen.

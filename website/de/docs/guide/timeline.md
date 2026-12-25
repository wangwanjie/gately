# Störungszeitachse und gespeicherte Instanzen

## Störungszeitachse {#timeline}

Wenn etwas ausfällt, lautet die erste Frage, was zuvor mit diesem Objekt geschehen ist. Die Störungszeitachse führt die folgenden Quellen je Objekt zu einer chronologischen Aufzeichnung zusammen. Sie liegt in der Seitenleiste unter „Überwachung & Diagnose → Protokolle“ auf dem Tab „Störungszeitachse“ (Route `/logs/timeline`):

| Quelle | Inhalt |
| --- | --- |
| Konfigurationsänderungen | Das Objekt, die Aktion (erstellt, geändert, gelöscht, aktiviert, deaktiviert) und die Namen der geänderten Felder |
| Alarmereignisse | Von Modulen veröffentlichte Ereignisse, etwa Leistungsalarme, Zertifikats- und DDNS-Fehler, Sperren des Einbruchsschutzes |
| Audit | Anmeldungen, Änderungen und sensible Zugriffe, siehe [Audit und Konfigurationsverlauf](/de/docs/guide/audit) |
| Laufzeitprotokolle | Bei gewähltem Modul dessen Laufzeitprotokoll; ohne gewähltes Modul modulübergreifend über alle berechtigten Module zusammengeführt |
| Verfügbarkeitsüberwachung | Ausfälle und Wiederherstellungen von Monitoren, siehe [Verfügbarkeitsüberwachung](/de/docs/modules/uptime) |

### Objektkennungen

Objekte werden über einen Pfad „Listenname/stabiler Key“ identifiziert. Eine Website unter einem Listener des Webdienstes lautet zum Beispiel `listeners/<Listener-Key>/sites/<Website-Key>`. Gleichnamige Websites in zwei Listenern bleiben unterscheidbar: Die Oberfläche zeigt den übergeordneten Namen und die ID. Gelöschte Objekte lassen sich weiterhin auswählen, um ihren Verlauf anzusehen.

### Was aufgezeichnet wird

- Eine Konfigurationsänderung speichert nur das Objekt, die Aktion und die Namen der geänderten Felder, niemals Feldwerte; Passwörter und Tokens gelangen daher nicht in die Zeitachse;
- Felder in Ereignissen, die wie Zugangsdaten aussehen, werden entfernt;
- Hochfrequente Ereignisse wie WAF-Blockaden werden pro Art und Minute höchstens 30-mal aufgezeichnet; der Überschuss wird nur gezählt.

Zeiten erscheinen in der Zeitzone der Instanz, die die Seite anzeigt.

### Zusammenführung der Laufzeitprotokolle

Laufzeitprotokolle werden standardmäßig nur ab der Stufe Warnung einbezogen und lassen sich im Filter ausdrücklich auf „Info und höher" oder „Debug und höher" umstellen. Bei gewähltem Modul werden höchstens 200 Einträge je Modul abgerufen, ohne gewähltes Modul höchstens 50 je berechtigtem Modul; oberhalb der Zeitachse steht, wie viele Module tatsächlich abgefragt wurden, die niedrigste Stufe, das Limit je Modul und ob es erreicht wurde, damit ein leeres Ergebnis nicht fälschlich als Fehlanzeige gilt. Die Listener und Sites des Web-Dienstes werden exakt über den Listener zugeordnet; andere Objekte über die stabile ID im Protokoll, ältere Protokolle ohne ID werden über den Quellnamen zugeordnet, worauf die Oberfläche hinweist. Jedes Laufzeitprotokoll, jede Änderung und jedes Ereignis lässt sich über „Rohdaten-Einträge" öffnen und zeigt die Rohprotokolle dieses Moduls aus den 2 Minuten davor und danach (absolute Zeit, in derselben Zeitzone wie diese Seite); bei Konfigurationsänderungen führt „Entsprechende Konfigurationsversion" zum Konfigurationsverlauf und springt zur nächstgelegenen Version. Audit- und Laufzeitprotokolle werden bei der Abfrage zusammengeführt und nicht doppelt gespeichert.

### Berechtigungen

| Identität | Sichtbarer Inhalt |
| --- | --- |
| Administrator | Alles, einschließlich Audit-Einträgen sowie Bediener und Quell-IP von Änderungen |
| Schreibgeschütztes Konto | Änderungen und Ereignisse, ohne Audit-Einträge und Bediener |
| API-Token | Benötigt `logs:read` und sieht nur Module, die es lesen darf |

Fehlgeschlagene Admin-Anmeldungen, Sperren und andere Authentifizierungsereignisse enthalten die Quell-IP und den versuchten Benutzernamen und sind daher nur für Admins sichtbar; fehlgeschlagene Anmeldungen bei Dateidiensten (WebDAV, FTP, SMB) gehören zu den gemeinsamen Benutzern und folgen deren Leseberechtigung.

### Aufbewahrung

Änderungs- und Ereignisaufzeichnungen liegen in `timeline/` im Konfigurationsverzeichnis, nach Tagen aufgeteilt, höchstens 30 Tage und insgesamt 32 MiB.

### Endpunkte

| Endpunkt | Beschreibung |
| --- | --- |
| `GET /api/logs/timeline` | Zeitachse eines Objekts abfragen |
| `GET /api/logs/timeline/objects` | Auswählbare Objekte auflisten |

## Gespeicherte Instanzen {#instances}

Wer mehrere Gately-Instanzen betreibt, findet unter „Überwachung & Diagnose → Gespeicherte Instanzen“ (Route `/instances`) deren Verwaltungsadressen mit Alias, Gruppe und Notiz. Suchen und Eingabetaste drücken öffnet eine Instanz in einem neuen Tab.

- Standardmäßig werden nur Adresse und Alias gespeichert. Beim Verknüpfen des Status kommt ein schreibgeschütztes Token hinzu, das kein Endpunkt zurückgibt;
- Die Adresse muss http oder https sein und darf weder Benutzername und Passwort noch Query-Parameter enthalten, damit keine Tokens in der Konfiguration landen;
- Die Daten liegen in der lokalen Konfiguration `instances.json`, höchstens 100 Einträge;
- Schreibgeschützte Konten und Lese-Token sehen nur Schema und Host jeder Adresse; der Pfad (möglicherweise der sichere Einstieg der anderen Instanz) wird maskiert;
- Endpunkt: `GET/PUT /api/instances`, `GET /api/instances/status`, `PUT/DELETE /api/instances/{key}/binding`.

### Statusübersicht {#instance-status}

Mit einem verknüpften schreibgeschützten Token zeigt die Karte CPU, Arbeitsspeicher, Datenträger, Netzwerkraten, Version, Module mit Fehlern sowie den Zustand von EasyTier und Tailscale mit Knotenzahl.

1. Erstellen Sie auf der Seite „API-Tokens“ der anderen Instanz ein Token mit Leserecht für „Systemstatus“. Für Mesh-Netzwerke fügen Sie Leserechte für EasyTier und Tailscale hinzu.
2. Klicken Sie auf diesem Gerät in der Karte auf „Status verknüpfen“ und geben Sie das Token ein. Tokens mit Schreibrecht werden abgelehnt.

- Die Verbindung ist einseitig: Dieses Gerät liest alle 10 Sekunden, solange die Seite geöffnet ist; die andere Instanz speichert weder seine Adresse noch seine Zugangsdaten;
- Empfohlen wird eine Adresse in einem Mesh-Netzwerk wie Tailscale oder EasyTier. Öffentliche Adressen müssen bestätigt werden und HTTPS mit gültigem Zertifikat verwenden; die Prüfung lässt sich nur für private Adressen überspringen;
- System-Proxys werden nicht verwendet und Weiterleitungen nicht verfolgt, das Token geht also nur an die verknüpfte Adresse. Eine Änderung von Schema, Host oder Port hebt die Verknüpfung auf;
- Das Token liegt im Klartext in `instances.json` und ist in Konfigurationssicherungen enthalten. Löschen Sie es auf der anderen Instanz, wenn es nicht mehr gebraucht wird;
- Die einseitige Verknüpfung ändert nichts an der Netzwerkerreichbarkeit. Beschränken Sie den Zugriff öffentlicher Server auf interne Geräte weiterhin mit Tailscale-ACLs oder einer Firewall;
- Ältere Versionen können die Berechtigungen eines Tokens nicht auflisten; nach dem Verknüpfen werden Sie gebeten, sie selbst zu prüfen;
- Die Seite liest nur den Status und bietet keine Fernbedienung. Für Ausfallmeldungen fügen Sie die Adresse der anderen Instanz zur Verfügbarkeitsüberwachung hinzu.

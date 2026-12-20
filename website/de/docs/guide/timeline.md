# Störungszeitachse und gespeicherte Instanzen

## Störungszeitachse {#timeline}

Wenn etwas ausfällt, lautet die erste Frage, was zuvor mit diesem Objekt geschehen ist. Die Störungszeitachse führt die folgenden Quellen je Objekt zu einer chronologischen Aufzeichnung zusammen. Sie liegt in der Seitenleiste unter „Überwachung & Diagnose → Protokolle“ auf dem Tab „Störungszeitachse“ (Route `/logs/timeline`):

| Quelle | Inhalt |
| --- | --- |
| Konfigurationsänderungen | Das Objekt, die Aktion (erstellt, geändert, gelöscht, aktiviert, deaktiviert) und die Namen der geänderten Felder |
| Alarmereignisse | Von Modulen veröffentlichte Ereignisse, etwa Leistungsalarme, Zertifikats- und DDNS-Fehler, Sperren des Einbruchsschutzes |
| Audit | Anmeldungen, Änderungen und sensible Zugriffe, siehe [Audit und Konfigurationsverlauf](/de/docs/guide/audit) |
| Laufzeitprotokolle | Das Laufzeitprotokoll des gewählten Moduls |
| Verfügbarkeitsüberwachung | Ausfälle und Wiederherstellungen von Monitoren, siehe [Verfügbarkeitsüberwachung](/de/docs/modules/uptime) |

### Objektkennungen

Objekte werden über einen Pfad „Listenname/stabiler Key“ identifiziert. Eine Website unter einem Listener des Webdienstes lautet zum Beispiel `listeners/<Listener-Key>/sites/<Website-Key>`. Gleichnamige Websites in zwei Listenern bleiben unterscheidbar: Die Oberfläche zeigt den übergeordneten Namen und die ID. Gelöschte Objekte lassen sich weiterhin auswählen, um ihren Verlauf anzusehen.

### Was aufgezeichnet wird

- Eine Konfigurationsänderung speichert nur das Objekt, die Aktion und die Namen der geänderten Felder, niemals Feldwerte; Passwörter und Tokens gelangen daher nicht in die Zeitachse;
- Felder in Ereignissen, die wie Zugangsdaten aussehen, werden entfernt;
- Hochfrequente Ereignisse wie WAF-Blockaden werden pro Art und Minute höchstens 30-mal aufgezeichnet; der Überschuss wird nur gezählt.

Zeiten erscheinen in der Zeitzone der Instanz, die die Seite anzeigt.

### Zusammenführung der Laufzeitprotokolle

Laufzeitprotokolle werden nur bei gewähltem Modul zusammengeführt. Listener und Websites des Webdienstes werden exakt über den Listener zugeordnet; andere Objekte über den Quellnamen, sodass sich Protokolle gleichnamiger Objekte vermischen können, worauf die Oberfläche hinweist. Audit- und Laufzeitprotokolle werden bei der Abfrage zusammengeführt und nicht doppelt gespeichert.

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

- Gespeichert werden nur Adresse und Alias, niemals Konto, Passwort oder Token der Gegenseite;
- Die Adresse muss http oder https sein und darf weder Benutzername und Passwort noch Query-Parameter enthalten, damit keine Tokens in der Konfiguration landen;
- Die Daten liegen in der lokalen Konfiguration `instances.json`, höchstens 100 Einträge;
- Schreibgeschützte Konten und Lese-Token sehen nur Schema und Host jeder Adresse; der Pfad (möglicherweise der sichere Einstieg der anderen Instanz) wird maskiert;
- Endpunkt: `GET/PUT /api/instances`.

Gespeicherte Instanzen bieten Ablage und Navigation; Daten werden nicht instanzübergreifend zusammengefasst.

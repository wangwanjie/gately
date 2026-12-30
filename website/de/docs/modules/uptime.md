# Verfügbarkeitsüberwachung

Die Verfügbarkeitsüberwachung prüft regelmäßig HTTP/HTTPS-Adressen, TCP-Ports und die ICMP-Erreichbarkeit von Hosts, zeichnet jedes Ergebnis und die 24-Stunden-Verfügbarkeit auf und meldet über das [Benachrichtigungszentrum](/de/docs/modules/notify), wenn ein Ziel ausfällt oder wieder erreichbar ist. Die Seite der Verwaltungsoberfläche liegt in der Seitenleiste unter „Überwachung & Diagnose“ → „Verfügbarkeitsüberwachung“. Benutzerdefinierte Builds können das Modul weglassen (Tag `no_uptime`, siehe [Benutzerdefinierte Builds](/de/docs/modules/#custom-build)).

Das Modul ist standardmäßig ausgeschaltet. Die Abtastung beginnt, sobald der Schalter „Aktiviert“ oben auf der Seite eingeschaltet wird.

## Monitortypen

| Typ | Geprüft wird |
| --- | --- |
| HTTP / HTTPS | Sendet eine GET- oder HEAD-Anfrage; ein Statuscode im erwarteten Bereich (z. B. `200-399`) gilt als Erfolg. Optional: ein Schlüsselwort, das im Antworttext vorkommen muss (nur bei GET), und das Überspringen der Zertifikatsprüfung |
| TCP | Eine erfolgreiche Verbindung zu `Host:Port` gilt als Erfolg |
| ICMP | Pingt den Host an. Das Senden von ICMP erfordert eine Systemberechtigung; ohne sie schlägt die Prüfung fehl und der Grund wird angezeigt |

## Prüfparameter

| Feld | Beschreibung |
| --- | --- |
| Intervall | 10 Sekunden bis 1 Tag, Standard 60 Sekunden |
| Timeout | 1 bis 60 Sekunden, Standard 10 Sekunden, muss kleiner als das Intervall sein |
| Aufeinanderfolgende Fehlschläge | Standard 2. Das Ziel gilt erst nach so vielen Fehlschlägen in Folge als ausgefallen; ein einziger Erfolg stellt es wieder her |

Prüfungen desselben Monitors überlappen sich nie. „Jetzt prüfen“ führt einen Monitor sofort aus. Beim Bearbeiten führt „Testen“ den aktuellen Formularinhalt einmal aus (die Endpunkte für „Jetzt prüfen“ und den Test akzeptieren nur angemeldete Sitzungen; API-Tokens können sie nicht aufrufen). Aus demselben Grund können API-Tokens keine Monitore anlegen oder kopieren und weder Typ, Ziel, Anfragemethode, erwartete Statuscodes, Schlüsselwort noch Zertifikatsprüfung ändern. Andere Einstellungen wie Name, Intervall und Benachrichtigungen sowie Aktivieren, Deaktivieren und Löschen bleiben möglich.

## Globale Einstellungen

| Einstellung | Standard | Maximum |
| --- | --- | --- |
| Gleichzeitige Prüfungen | 4 | 32 |
| Aufbewahrung der Messwerte (Tage) | 7 | 90 |
| Speicherlimit | 64 MB | 1024 MB |

Erlaubt sind bis zu 200 Monitore und 100 Wartungsfenster. Die Messwerte liegen in `uptime/` im Konfigurationsverzeichnis. Nach einem Neustart wird der letzte Zustand wiederhergestellt, und weiterhin ausgefallene Ziele lösen keinen zweiten Alarm aus.

## Alarme

Zustandswechsel veröffentlichen die Ereignisse `uptime.down` und `uptime.up`, die das Benachrichtigungszentrum gemäß seinen Regeln versendet: Aktivieren Sie beide Ereignisse in einer Benachrichtigungsregel. Benachrichtigungen lassen sich pro Monitor abschalten; Zustandswechsel werden dann nur aufgezeichnet.

Ist das Benachrichtigungszentrum nicht einkompiliert oder deaktiviert, zeigt die Seite einen Hinweis, und Zustandswechsel erscheinen nur in der [Störungszeitachse](/de/docs/guide/timeline).

## Wartungsfenster

Wartungsfenster decken geplante Ausfälle ab und können sich auf einzelne Monitore beschränken. Es gibt drei Zeitpläne:

- Einmalig: Start- und Endzeit;
- Täglich: eine Startzeit `HH:MM` (in der Zeitzone der Instanz) und eine Dauer in Minuten;
- Wöchentlich: die tägliche Einstellung plus Wochentage.

Während eines Fensters laufen Abtastung und Aufzeichnung weiter. Die Messwerte werden als „in Wartung“ markiert, zählen nicht zur 24-Stunden-Verfügbarkeit, und es wird kein Alarm gesendet. Endet das Fenster und weicht der Zustand des Monitors vom zuletzt gemeldeten ab (z. B. weiterhin ausgefallen), wird eine Benachrichtigung nachgeholt.

## Verbindung zur Störungszeitachse

Die Details eines Monitors verlinken auf seine Einträge in der [Störungszeitachse](/de/docs/guide/timeline); Ausfälle und Wiederherstellungen werden in die Zeitachse des zugehörigen Objekts übernommen.

## API

Die Endpunkte zum Lesen und Ändern von Monitoren und Wartungsfenstern stehen in der [API-Referenz](/de/docs/reference/api-reference).

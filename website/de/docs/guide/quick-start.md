# Schnellstart

Bereitstellen, anmelden und die erste Regel anlegen in fünf Minuten.

## 1. Starten

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Um Docker aus Gately zu verwalten, ergänzen Sie den Befehl um `-v /var/run/docker.sock:/var/run/docker.sock`. `--cap-add NET_ADMIN` erlaubt dem Einbruchschutz, Sperren in die Firewall des Hosts zu schreiben. Portweiterleitung, STUN und Web-Dienste lauschen auf Ports des Hosts, daher empfehlen wir `--network host`.

Ist GHCR für Sie langsam, verwenden Sie stattdessen `vanjayak/gately:latest` von Docker Hub; es ist dasselbe Image.

::: tip fnOS-Nutzer
Installieren Sie stattdessen die native App: Sie öffnet sich über das Desktop-Symbol durch das einheitliche fnOS-Gateway und kann fnOS-Administratoren mit ihrer fnOS-Sitzung anmelden. Siehe [Native fnOS-App](/de/docs/guide/install#fnos).
:::

## 2. Anmelden

Öffnen Sie `http://<geräte-ip>:16680` im Browser. Der Benutzername lautet `admin`, das Standardpasswort `gately.cn`. Das Standardpasswort ist öffentlich bekannt: Nach der Anmeldung erscheint ein Dialog zur Passwortänderung, und Sie können erst weiterarbeiten, wenn Sie ein neues, schwer zu erratendes Passwort mit mindestens 10 Zeichen gesetzt haben.

Bei einer Neuinstallation fragt Gately nach der Passwortänderung zuerst „Wofür möchten Sie Gately nutzen?“: Sie können mehrere der Optionen „Interne Dienste über eine Domain veröffentlichen“, „Portweiterleitung / Hole Punching“, „Dynamisches DNS“, „Standortübergreifendes Netzwerk“, „Dateifreigabe“, „VPS-Eingang“ oder „Alle Funktionen“ wählen. Nur die Module der gewählten Szenarien bleiben aktiv, die übrigen werden ausgeschaltet (ihre Einstellungen bleiben erhalten) und Gately startet einmal neu; Sie können sie jederzeit unter „Einstellungen → Module“ oder mit „Weitere Funktionen hinzufügen“ am Ende der Seitenleiste einschalten. „Überspringen“ lässt alles eingeschaltet. Aktualisierte Instanzen sehen diesen Schritt nicht. Die Checkliste „Erste Schritte“ oben in der Übersicht listet die nächsten Schritte für die gewählten Szenarien auf und hakt sie anhand der tatsächlichen Konfiguration ab; sie lässt sich einklappen oder schließen.

Die Seitenleiste der Verwaltungsoberfläche listet alle Seiten nach Gruppen. Mit Strg+K (unter macOS ⌘K) oder über das Suchfeld oben in der Seitenleiste öffnen Sie die globale Suche: Sie springt per Name zu Seiten und deren Tabs und findet auch Site-Domains, Portweiterleitungsregeln, DDNS-Einträge und Zertifikatsdomains. Auf dem Smartphone tippen Sie auf das Suchsymbol in der oberen Leiste. Bei leerem Eingabefeld listet die Palette zuerst Favoriten und zuletzt besuchte Seiten: Mit Ctrl/⌘+D oder dem Stern in der Ergebniszeile merken Sie das aktuelle Ergebnis vor (bis zu 30), zuletzt besucht werden 8 Einträge gespeichert. Beides liegt pro angemeldetem Benutzer im Browser, und die zuletzt besuchten Einträge lassen sich jederzeit löschen. Gleichnamige Objekte unterscheiden sich durch einen Zusatztext mit dem zugehörigen Listener oder der Aufgabe. Der Schalter „Sensible Infos ausblenden“ in der Palette maskiert IP-Adressen und Hostnamen in den Ergebnissen, praktisch beim Teilen des Bildschirms. Text- und Schaltflächenkontrast der 15 Farbschemata erfüllen im hellen wie im dunklen Modus WCAG 2.1 AA; bei einer eigenen Akzentfarbe wählt der Schaltflächentext automatisch Weiß oder Dunkel, je nachdem, was lesbar ist.

## 3. Grundlegende Härtung

Gehen Sie direkt nach der Anmeldung zu „Einstellungen“ und:

1. aktivieren Sie die Zwei-Faktor-Authentifizierung (TOTP) oder registrieren Sie einen Passkey;
2. richten Sie nach Bedarf einen sicheren Einstiegspfad, den Zugriff nur aus dem LAN oder HTTPS für die Verwaltungsoberfläche ein;
3. prüfen Sie die Sicherheitsbewertung oben unter „Einstellungen → Konto & Sicherheit“ und beheben Sie die markierten Punkte.

Weitere Empfehlungen finden Sie im [Härtungsleitfaden](/de/docs/guide/hardening).

## 4. Erste Regel anlegen

„Schnell-Website“ auf der Seite Web-Dienst veröffentlicht eine Website in drei Schritten: Domain eingeben, Backend-Adresse eingeben (mit „Testen“ oder vorausgefüllt aus den Vorlagen für Home Assistant, Jellyfin, Emby, Vaultwarden, Nextcloud, Immich, Proxmox VE, Synology DSM, fnOS), dann HTTP oder HTTPS wählen. Ein Listener wird automatisch wiederverwendet oder angelegt; siehe [Web-Dienst · Schnell-Website](/de/docs/modules/web#quick-site).

Wählen Sie das Modul, das zu Ihrem Bedarf passt:

| Bedarf | Modul |
| --- | --- |
| Ihre öffentliche Heim-IP ändert sich ständig und Sie möchten einen festen Domainnamen | [Dynamisches DNS](/de/docs/modules/ddns) |
| Ihr Provider vergibt keinen festen öffentlichen Port und Sie möchten Dienste zu Hause von außen erreichen | [STUN-Traversal](/de/docs/modules/stun) |
| Einen Port an ein anderes Gerät im LAN weiterleiten | [Portweiterleitung](/de/docs/modules/portforward) |
| Mehrere LAN-Dienste über eine Domain mit HTTPS erreichen | [SSL-Zertifikate](/de/docs/modules/ssl) + [Web-Dienste](/de/docs/modules/web) |
| Standorte miteinander vernetzen | [Tailscale / frp](/de/docs/modules/tunnels) |

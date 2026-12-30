# Unterstützte Dienste

[← Zurück zur Übersicht](../../README.de.md) · [English](../services.md)

- [Alle Integrationen](#alle-integrationen)
- [Info-Kacheln: Wetter, Kalender, RSS, System](#info-kacheln-wetter-kalender-rss-system)
- [Kamera verbinden](#kamera-verbinden)
- [Proxmox verbinden](#proxmox-verbinden)
- [Docker-Kachel](#docker-kachel)
- [Eigene API](#eigene-api)

Kachel hinzufügen, Dienst wählen und Adresse sowie API-Key (oder Benutzer und Passwort) eintragen. Schlüssel werden verschlüsselt gespeichert und gelangen nie in den Browser – Cover und Vorschaubilder, die einen Key brauchen, lädt Heimdeck selbst.


## Alle Integrationen

| Dienst | Live-Daten | Suche | Aktionen |
|---|---|---|---|
| **Medien** | | | |
| Jellyfin | Streams, Bibliotheksgröße | ✓ | |
| Jellyseerr / Overseerr | offene Anfragen, Zähler | ✓ | genehmigen, ablehnen, anfragen |
| Sonarr / Radarr | Warteschlange, Demnächst, Warnungen | | |
| Lidarr | Warteschlange, neue und fehlende Alben, Warnungen | ✓ Künstler | fehlende Alben suchen |
| Bazarr | fehlende Untertitel (Folgen/Filme), gedrosselte Anbieter | ✓ Serien und Filme | fehlende Untertitel suchen |
| Prowlarr | aktive und gestörte Indexer | | |
| Immich | Fotos, Videos, Speicher pro Benutzer, freier Speicher und Hintergrundaufgaben (Admin-Schlüssel); neueste Fotos der Zeitleiste; Alben als Dashboard-Hintergrund | ✓ Personen, Dateinamen, optional KI-Suche nach Bildinhalt | |
| PhotoPrism (App-Passwort) | Fotos, Videos, Alben, Personen, zuletzt hinzugefügt; Alben als Dashboard-Hintergrund | ✓ Fotos (Ort, Person, Motiv, Datum) | |
| Audiobookshelf | Hörbücher, Podcasts, Stunden, Weiterhören | ✓ Titel, Autoren, Serien | |
| Kavita | Serien, Bände, Dateien, Weiterlesen | ✓ mit Covern | |
| Komga | Serien, Bücher, angefangene Bücher | ✓ mit Covern | |
| Stash | Szenen, Bilder, Größe | | |
| RomM (API-Token oder Benutzer/Passwort) | Plattformen, Spiele, Spielstände | ✓ | |
| Plex | Streams, Filme/Serien/Musik | ✓ mit Covern | |
| Emby | Streams, Bibliotheksgröße | ✓ | |
| Navidrome | läuft gerade, Titelanzahl, Scan | ✓ Künstler, Alben, Titel mit Covern | |
| Readarr / Bookshelf | Warteschlange, neue und fehlende Bücher | ✓ Autoren | fehlende Bücher suchen |
| Tdarr | Dateien, Transcodes, Warteschlange, gesparter Speicher, laufende Worker | | |
| **Downloads** | | | |
| SABnzbd | Tempo, Warteschlange, Restzeit | | pausieren, fortsetzen |
| NZBGet | Tempo, Warteschlange, Restgröße, Restzeit | | pausieren, fortsetzen |
| qBittorrent (Benutzer + Passwort oder ab 5.2 ein API-Key), Transmission, Deluge | ↓/↑-Tempo, lädt/seedet, aktive Torrents mit Fortschritt | ✓ Torrents | alle pausieren/fortsetzen |
| MeTube | aktive, fertige, fehlgeschlagene Downloads | | |
| Tubesy (API-Schlüssel aus Tubesy → Konto) | Tempo, aktive, wartende, fehlgeschlagene Downloads, freier Speicher, Größe der Bibliothek, zuletzt fertige Downloads | ✓ Bibliothek; eingefügte URLs herunterladen | Download abbrechen, URL herunterladen |
| **Dokumente** | | | |
| Paperless-ngx (API-Token; auch Paperless-AI ab 4.5 mit eingebautem Archiv, siehe unten) | Dokumente, Posteingang mit Vorschaubildern, Korrespondenten, Tags, Dokumenttypen, fehlgeschlagene Importe | ✓ Volltext | |
| Paperless-AI (API-Key) | Dokumente, verarbeitet, heute, Warteschlange, fehlgeschlagen, übersprungen, Tokens, KI-Modell, KI-Index, Archiv (Paperless-ngx oder eingebaut); zuletzt hinzugefügt oder die Probleme; Dokumente in Analyse | ✓ Volltext mit Suchsyntax (`tag:`, `from:`, `created:` …), wahlweise nach Bedeutung (RAG) | jetzt scannen, pausieren/fortsetzen, Fehlgeschlagene wiederholen (Schlüssel mit „Administration“) |
| Norish (API-Schlüssel) | heute geplante Gerichte, offene Einkäufe, Anzahl Rezepte | ✓ Rezepte | |
| Nextcloud (App-Passwort) | Dateien, Benutzer, aktive Nutzer, freier Speicher (ohne Admin: eigener Speicher) | ✓ Dateien, Kalender, Kontakte, Talk, Notizen, Deck … | |
| **Netzwerk** | | | |
| AdGuard Home | DNS-Anfragen, Blockierquote, Antwortzeit, meistblockierte Domains | ✓ Abfrage-Log | Schutz pausieren/ausschalten, Domain sperren oder freigeben |
| Pi-hole (v6 mit App-Passwort, v5 mit API-Token) | DNS-Anfragen, Blockierquote, Clients | ✓ Abfrage-Log (v6) | Blockieren pausieren, Domain sperren oder freigeben |
| OPNsense (API-Key + Secret) | WAN-Datenrate, RAM, Last, Laufzeit, Gateways, Updates | | |
| UniFi (Network-API-Schlüssel) | Clients, WLAN, Geräte online, Firmware-Updates | ✓ Clients und Geräte | Gerät neu starten |
| FRITZ!Box (TR-064, Benutzer + Passwort) | wählbar: Internet (Verbindung, Datenrate, Leitung, externe IP), Geräte online, Anrufliste mit verpassten Anrufen, Smart Home (DECT-Steckdosen und Thermostate), WLAN-Netze | | DECT-Steckdosen schalten |
| Wake-on-LAN (MAC-Adresse) | mit FRITZ!Box-Kachel: ob der Rechner an ist, Name, IP | | Rechner einschalten – über die FRITZ!Box (auch aus Docker) oder ein Magic Packet |
| UniFi Protect (API-Schlüssel) | Kameras online, aktuelle Standbilder | ✓ Kameras | |
| Hivornet-Honeypot (Benutzer + Passwort, Rolle „viewer“ reicht) | Verbindungen, Logins, Befehle, Downloads, Angreifer, Länder, aktive Tarpits im gewählten Zeitraum; häufigste Länder; die letzten Angriffe; Diagramme: Angriffe über die Zeit (gestapelt nach Art, mit der Änderung zum Zeitraum davor) und häufigste Länder | ✓ Angriffe nach IP, Benutzername, Passwort | |
| Kamera (RTSP und/oder ONVIF) | Standbild mit Timer, Livebild, Ereignisse (Bewegung, Person, Klingel …) mit Bild des Moments; auf Wunsch verschwommen, bis du es aufdeckst | | |
| Webseite einbetten (Adresse) | die Seite selbst in der Kachel – Höhe, Zoom, Neuladen und „nur ansehen“ einstellbar; sagt es, wenn eine Seite das Einbetten verbietet | | |
| Speedtest Tracker | Download, Upload, Ping, Verlauf; Diagramm von Download und Upload | | Test starten |
| Anubis (Metrik-Port, z. B. `http://anubis:9090`) | Challenges, gelöst, fehlgeschlagen, häufigste Regeln | | |
| Hopsling-URL-Shortener (API-Key mit `links:read`, `links:write`, `stats:read`, `themes:read`) | Klicks, aktive Links, Bot-Zugriffe und Klicks der letzten 7/30/90 Tage (Bots, die Hopsling gezählt hat – was Anubis davor abweist, kommt bei Hopsling nicht an), Diagramm der Klicks und Bots je Tag, meistgeklickte Links | | Kurzlinks aus der Suche ([Suche](benutzung.md#suche)) |
| **System** | | | |
| Docker (eingebundener Socket) | laufende/gestoppte Container, optional Updates | ✓ Container | optional starten, stoppen, neu starten |
| Proxmox VE (API-Token) | CPU, RAM, Speicher, Laufzeit, Gäste aktiv, Liste der Gäste bzw. Nodes sortiert nach Name, VMID, Status, Auslastung oder Node; Diagramm der CPU der letzten Stunde je Knoten | ✓ VMs und Container | starten, herunterfahren, neu starten |
| openmediavault (Administrator) | CPU, RAM, Laufzeit, Updates, Dateisysteme, Festplatten-Zustand (S.M.A.R.T.) | | |
| **Smart Home & Energie** | | | |
| Home Assistant (Langlebiges Zugriffstoken) | gewählte Sensoren/Schalter mit eigenen Namen oder Übersicht (Lichter an, Updates, nicht verfügbare Geräte) | ✓ alle Entitäten | umschalten, Szenen und Skripte ausführen, Rollläden, Schlösser |
| ioBroker (REST-API- oder Simple-API-Adapter) | gewählte Datenpunkte mit eigenen Namen oder Adapter-Status | ✓ Datenpunkte | Schalter umschalten |
| evcc | PV, Haus, Netz, Batterie, Ladepunkte (aktualisiert alle 5 s) | | Lademodus wechseln (Aus, PV, Min+PV, Schnell, Smart) |
| Stromzähler (Smart Meter) – Lesekopf mit lokaler API: IOmeter (Bridge, `/v1/reading`), Stromleser one (`/v1/data`) | Zählerstand, Verbrauch heute, gestern und im Monat, Kosten (mit Strompreis), Tarif 1 und 2, Einspeisung, aktuelle Leistung; Diagramme Verbrauch je Tag und Leistung der letzten 24 Std. Heimdeck speichert den Zählerstand alle 5 Min. und rechnet daraus die Tage. Leistung und Nachkommastellen erst mit Zähler-PIN (vom Netzbetreiber) | | |
| WLED | An/Aus, Helligkeit, Effekt, Presets | ✓ Presets | An/Aus, Helligkeit, Preset anwenden |
| Shelly (lokal, Gen1 bis Gen4) | Leistung, Energie, Temperatur, Luftfeuchte, Akku, WLAN, Firmware-Updates | | Relais und Lichter schalten, Rollläden öffnen/stoppen/schließen |
| **Sonstige** | | | |
| Eigene API | beliebige Werte, Liste und Knöpfe aus einer JSON-Antwort | ✓ wenn eingerichtet | eigene Knöpfe |
| Szene | die Schritte einer Szene aus *Einstellungen → Automationen*, wann sie zuletzt lief | | ein Knopf, der die Szene startet |
| Datenquelle (eigene Werte) | Zahlen, die Skripte und Dienste an die eigene Adresse der Kachel schicken – JSON (`{"temperatur": 21.4}`), InfluxDB-Zeilen (wie Telegraf sie schickt) oder `?name=wert`; die neuesten Werte und ein Diagramm (Linie, Fläche oder Balken, 1 Stunde bis 30 Tage), Einheiten je Wert; bis zu 20 Werte, 90 Tage gespeichert | | |
| Webhook | Meldungen, die andere Dienste an die eigene Adresse der Kachel schicken (JSON, Formular, Text, Uptime Kuma) | | Knöpfe, die Webhooks aufrufen (Shelly, Home Assistant, Node-RED, IFTTT …) |
| Wetter | aktuelles Wetter und 3–7 Tage Vorhersage für jeden Ort (Open-Meteo, ohne Key), Hinweise zu Sturm und UV | | |
| Kalender | anstehende Termine aus iCal-Links (Nextcloud, Google, Outlook, Proton …), auch wiederkehrende, dazu neue Folgen und Filme aus deinen Sonarr- und Radarr-Kacheln | | |
| RSS-Feed | neueste Einträge von RSS-/Atom-Feeds (Nachrichten, Blogs, Release Notes, YouTube-Kanäle) | | |
| System (Admins) | CPU, Arbeitsspeicher, Last, Temperatur, Netzwerk und Lese-/Schreibtempo, Laufzeit, Speicherplatz des Heimdeck-Rechners (Linux) | | |
| JDownloader, Zoraxy, Portainer, … | Online-Status | | |

Jede Kachel kann außerdem „Nur Link“ sein und zeigt trotzdem an, ob der Dienst erreichbar ist.

Dein Dienst fehlt? Nimm die Kachel [Eigene API](#eigene-api) oder [eröffne ein Issue](https://github.com/MrLuigi938/heimdeck/issues).

## Info-Kacheln: Wetter, Kalender, RSS, System

![Wetter-, Kalender- und RSS-Kachel](../images/info-tiles.webp)
<sub>Demodaten</sub>

Diese Kacheln brauchen keinen eigenen Dienst:

- **Wetter**: einen Ort (`Berlin`, `Freiburg im Breisgau`) oder Koordinaten (`52.52, 13.40`) eintragen. Die Daten kommen von [Open-Meteo](https://open-meteo.com), höchstens alle 10 Minuten abgefragt.
- **Kalender**: eine iCal-Adresse pro Zeile, optional mit Namen (`Familie = https://…`; `webcal://` geht auch). Private Kalender-Links werden verschlüsselt gespeichert. Mit *Neue Folgen und Filme aus Sonarr und Radarr zeigen* kommen die Neuerscheinungen deiner eigenen Sonarr- und Radarr-Kacheln dazu. Ein Kalender, der nur mit „beschäftigt“ geteilt ist, zeigt seine Termine als *Beschäftigt* mit einem Hinweis, ihn mit allen Details zu teilen. Kalender werden höchstens alle 15 Minuten gelesen.
- **RSS-Feed**: ein Feed pro Zeile; mehrere Feeds werden nach Datum gemischt. Steht die Anzahl der Einträge auf *automatisch*, zeigt eine Kachel im freien Raster so viele, wie hineinpassen – höher ziehen zeigt mehr. Auch die Listen von Kalender und Wetter passen sich ihrer Kachel an.
- **System** (nur Admins): die Auslastung des Rechners, auf dem Heimdeck läuft. Im Docker-Container sind CPU, Arbeitsspeicher, Datenträger-Tempo und Temperatur die des Hosts, das Netzwerk das des Containers (für das des Hosts `network_mode: host`); weitere Laufwerke in den Container einbinden und auf der Kachel eintragen. Im Proxmox-LXC zeigt sie den Container – für den ganzen Server die Proxmox-Kachel nehmen.

## ioBroker verbinden

ioBroker hat keine eigene Daten-Schnittstelle – sie kommt von einem Adapter:

1. In ioBroker Admin → **Adapter** den Adapter **REST API** installieren (eine Instanz, Standard-Einstellungen).
2. In Heimdeck als Adresse `http://<ioBroker-IP>:8093` eintragen. Die Admin-Oberfläche auf Port 8081 liefert keine Daten. Läuft der Adapter im Web-Adapter, lautet die Adresse `http://<ioBroker-IP>:8082/rest-api`; der ältere Simple-API-Adapter (Port 8087) geht auch.
3. Neben „Datenpunkte auf der Kachel“ auf **Auswählen** klicken, Datenpunkte suchen und anhaken – IDs abtippen ist nicht nötig. Ohne Auswahl zeigt die Kachel den Status deiner Adapter.

Entitäten von Home Assistant wählst du genauso aus. Unter der Auswahl bekommt jeder Eintrag ein Feld für **deinen eigenen Namen** – praktisch, wenn Entitäten z. B. `sensor.0x00158d0001a2b3c4_temperature` heißen. Leer lassen, um den Namen aus dem Dienst zu behalten.

## Kamera verbinden

![Die Kamera-Kachel mit ihren letzten Ereignissen](../images/camera.webp)
<sub>Demo-Daten mit gezeichnetem Bild</sub>

Die Kachel **Kamera (RTSP/ONVIF)** funktioniert mit fast jeder IP-Kamera im eigenen Netz – ohne Cloud und ohne Zusatzsoftware. Das Video läuft über Heimdeck; der Browser bekommt Adresse und Passwort der Kamera nie zu sehen.

1. In der App oder Weboberfläche der Kamera **RTSP** einschalten (oft unter *Netzwerk*, *Erweitert* oder *NVR/RTSP*) und die Adresse notieren, z. B. `rtsp://192.168.1.50:554/live`. Viele Kameras haben einen kleineren **Substream** – der lädt schneller.
2. Die Kachel *Kamera (RTSP/ONVIF)* hinzufügen, RTSP-Adresse und das Kamera-Konto eintragen (nicht das Cloud-Konto der App) und *Testen* klicken.
3. Kann die Kamera **ONVIF**, auch deren Adresse eintragen (z. B. `http://192.168.1.50:8000`): Heimdeck findet Stream und Standbild dann selbst und bekommt die Ereignisse der Kamera (Bewegung, Person, Fahrzeug, Klingel …).

Auf der Kachel:

- **Standbild**: beim Laden des Dashboards, alle 10 oder 30 Sekunden, jede Minute, alle 5 oder 15 Minuten – oder nur auf Klick. Ohne Standbild-Adresse nimmt Heimdeck das Bild aus dem Stream (das neueste Schlüsselbild).
- **▶ Livebild**: der Stream läuft direkt in der Kachel, der Vollbild-Knopf zeigt ihn im Vollbild. Er stoppt, sobald der Tab im Hintergrund ist, spätestens nach 30 Minuten. Alle Zuschauer teilen sich eine Verbindung zur Kamera.
- **Ereignisse**: *automatisch* nimmt die ONVIF-Ereignisse der Kamera. Für Kameras, die nur RTSP können, erkennt Heimdeck mit *aus dem Stream erkennen* Bewegung selbst (daran, wie stark sich das Bild ändert, mit einstellbarer Empfindlichkeit) – der Stream läuft dann dauernd. Zu jedem Ereignis bleibt ein Bild des Moments; die neuesten stehen unter dem Bild, das letzte als Hinweis im Bild. Ereignisse liegen im Arbeitsspeicher (die letzten 20 pro Kamera) und sind nach einem Neustart weg.
- **Benachrichtigungen**: *Bei Ereignissen benachrichtigen* ankreuzen – über deine Kanäle unter *Einstellungen → Benachrichtigungen*, höchstens alle 5 Minuten pro Kamera.

Das Video wird so weitergegeben, wie es kommt (kein Umrechnen, kaum CPU): **H.264** läuft in jedem Browser, **H.265** in Chrome, Edge und Safari, aber nicht in Firefox – dort den H.264-Substream wählen. Ton wird nicht abgespielt. **Akku-Kameras**: Livebild, kurze Aktualisierungszeiten und die Bewegungserkennung im Stream halten die Kamera wach und leeren den Akku – dort besser *nur auf Klick* und ONVIF-Ereignisse nehmen.

## Proxmox verbinden

1. In Proxmox: Rechenzentrum → Berechtigungen → **API-Token** → Token anlegen (z. B. `root@pam`, Name `heimdeck`) und **„Privilegtrennung“ abwählen** – sonst hat der Token keine eigenen Rechte und die Kachel bleibt leer. Mit Privilegtrennung dem Token selbst die Rolle **PVEAuditor** auf `/` geben (Rechenzentrum → Berechtigungen → Hinzufügen → API-Token-Berechtigung), zusätzlich **PVEVMUser** zum Starten und Stoppen von Gästen.
2. In Heimdeck: Startseite → **Proxmox verbinden** (oder Proxmox-Kachel anlegen) und das Token im Format `benutzer@pam!name=geheimnis` eintragen.

Danach findet *Dienste automatisch finden* (die Lupe oben rechts) die Dienste in deinen VMs und Containern: am Namen bzw. an den Tags (z. B. `jellyfin`, `adguard`, `paperless-ngx` – so heißen auch die Container der Proxmox-Community-Skripte), mit der IP-Adresse des Gasts und dem üblichen Port. VMs brauchen dafür den QEMU-Gast-Agenten.

## Paperless-AI

Die Kachel kann mit jeder Version von Paperless-AI: ab 4.0 zeigt sie die Zahlen des Dashboards, die Warteschlange und die Dokumente, bei 3.x nur den Verarbeitungsstand von heute.

- **API-Key**: in Paperless-AI unter Einstellungen → API-Schlüssel einen eigenen Schlüssel anlegen. Für Zahlen, Liste und Suche reicht „Dokumente lesen“; für die Suche nach Bedeutung braucht er „Fragen & Chat“, für die Knöpfe „Administration“. Der globale `API_KEY` geht auch (mit Admin-Rechten).
- **Suche nach Bedeutung**: in der Kachel einschalten, dann fragt die Suche zusätzlich den KI-Index von Paperless-AI – er findet Dokumente, die zur Frage passen, auch ohne das genaue Wort. Volltext-Treffer stehen vorn, KI-Treffer sind mit „KI“ markiert.
- **Paperless-AI 4.5 wie Paperless-ngx**: Mit dem eingebauten Archiv bietet Paperless-AI auch die API von Paperless-ngx unter `/ngx/api/`. Eine **Paperless-ngx-Kachel** mit der Adresse von Paperless-AI (oder `https://…/ngx`, wie die Handy-Apps sie nutzen) und einem API-Schlüssel von Paperless-AI funktioniert dann genau wie mit Paperless-ngx – Zahlen, Vorschaubilder, Suche; Treffer öffnen das Dokument in Paperless-AI. Mit Paperless-ngx als Archiv verbindest du die Paperless-ngx-Kachel mit Paperless-ngx selbst.

## Docker-Kachel

Zeigt laufende und gestoppte Container. In den Einstellungen unter „Docker“ lassen sich zwei Dinge einschalten (beide standardmäßig aus):

- **Nach Container-Updates suchen**: alle 6 Stunden wird das Image jedes Containers mit der Registry verglichen (nur lesen, es wird nichts aktualisiert).
- **Container starten, stoppen und neu starten**: Knöpfe auf der Kachel und in der Suche. Achtung: Jeder, der im Dashboard angemeldet ist, kann dann deine Container steuern. Mit einem Socket-Proxy braucht es dafür `POST=1` und `CONTAINERS=1`.

## Eigene API

Für alles ohne eigene Integration: Kachel „Eigene API“ wählen, Adresse eintragen und beschreiben, was angezeigt werden soll. Beispiel für eine Antwort wie `{"cpu": 0.42, "disk": {"used": 550000000000}, "devices": [{"name": "NAS", "online": true}]}`:

```
Werte:
  CPU = cpu | anteil
  Belegt = disk.used | bytes
  Online = devices[online=true].# | zahl warn<1
Liste:          devices
Listeneintrag:  title = name
                badge = online | janein
Knöpfe:         Neu starten = POST /api/restart
```

- **Pfade**: `a.b.c`, `liste[0]`, `liste[-1]` (letztes), `liste.#` (Anzahl), `liste[feld=wert]` (filtern, auch `!=`, `>`, `<`).
- **Formate**: `text`, `zahl[:Nachkommastellen]`, `bytes`, `prozent`, `anteil` (0–1 → %), `dauer` (Sekunden), `datum`, `seit`, `janein`. Dahinter eine Einheit (`zahl:1 °C`) und Farben (`ok=up`, `warn>80`, `bad<10`). Englische Namen (`number`, `percent`, `ratio`, `duration`, `date`, `since`, `bool`) gehen ebenso.
- **Listeneintrag**: `title`, `subtitle`, `badge`, `progress`, `url`; mehrere Pfade mit `+` verbinden (`subtitle = artist + album`).
- **Suche**: optional ein Pfad mit `{q}` als Platzhalter (z. B. `/api/search?q={q}`), dann ist die API Teil der gemeinsamen Suche.
- **Header** wie `Authorization: Bearer …` werden verschlüsselt gespeichert.

Ohne eingetragene Werte zeigt die Kachel die Antwort an – praktisch, um die Pfade zu finden.


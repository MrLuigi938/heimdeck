# Benutzung

[← Zurück zur Übersicht](../../README.de.md) · [English](../usage.md)

- [Erster Start](#erster-start)
- [Umstieg von Heimdall](#umstieg-von-heimdall)
- [Dashboards und Gruppen](#dashboards-und-gruppen)
- [Mehrere Benutzer](#mehrere-benutzer)
- [Zu einer Gruppe springen](#zu-einer-gruppe-springen)
- [Auf dem Handy die App öffnen](#auf-dem-handy-die-app-öffnen)
- [Zuhause oder unterwegs](#zuhause-oder-unterwegs)
- [Suche](#suche)
- [KI-Chat](#ki-chat)
- [Benachrichtigungen](#benachrichtigungen)
- [Automationen](#automationen)
- [Docker-Labels](#docker-labels)
- [Icons](#icons)
- [Hintergrundbilder](#hintergrundbilder)
- [Sicherung](#sicherung)
- [Passwort vergessen?](#passwort-vergessen)
- [Tipps](#tipps)

## Erster Start

![Hintergrund wählen in der Begrüßung](../images/welcome-background.webp)
<sub>Oberfläche auf Englisch</sub>

Nach dem Anlegen des ersten Zugangs (und bei jedem neuen Konto) zeigt eine kurze Begrüßung, was Heimdeck kann, lässt dich einen der Hintergründe von Heimdeck wählen und erklärt, wie deine Dienste aufs Dashboard kommen. Zum Schluss beleuchtet eine kurze **Tour** nacheinander Suche, Bearbeiten-Modus, Gruppen und Einstellungen – sie lässt sich überspringen und jederzeit unter *Einstellungen → Info → Kurze Tour durch Heimdeck* wiederholen.

## Umstieg von Heimdall

1. In Heimdall: Einstellungen → **Exportieren** – das lädt `HeimdallExport.json` herunter.
2. In Heimdeck: auf der Startseite **Von Heimdall übernehmen** (oder Einstellungen → Konto und Sicherung → Importieren) und die Datei wählen.

Tags werden zu Gruppen, Kacheln ohne Tag landen in der Gruppe „Heimdall“. Dienste, die Heimdeck kennt (Sonarr, Radarr, Jellyfin, Nextcloud, AdGuard, Proxmox …), werden als Live-Kachel übernommen – mit API-Key, Benutzer und Passwort aus Heimdall sowie der „Override URL“ als interne Adresse.

## Dashboards und Gruppen

- **Mehrere Dashboards**, z. B. „Privat“ und „Arbeit“: oben neben dem Titel umschalten. Jedes Dashboard kann ein eigenes Hintergrundbild und Theme haben. Jeder Browser merkt sich das zuletzt benutzte, per `?board=<id>` lässt sich eines direkt verlinken.
- **Gruppen** ordnen deine Kacheln. Die Kachelgröße (automatisch, einheitlich oder kompakt als Icon-Quadrat) lässt sich für alle oder pro Gruppe einstellen (Gruppe bearbeiten → Darstellung). Mit der Darstellung **Freies Raster** (pro Gruppe) platzierst du die Kacheln selbst: Im Bearbeitungsmodus (Stift) liegt ein Raster mit 12 Spalten unter der Gruppe, Kacheln lassen sich an jede Stelle ziehen und über die Ecke unten rechts breiter, schmaler, höher oder niedriger ziehen (Doppelklick auf die Ecke passt die Höhe an den Inhalt an, die Pfeiltasten ändern die Größe ebenfalls). Ist eine Kachel nur eine Spalte breit, wird sie als Icon angezeigt – so lassen sich große Live-Kacheln und kleine Icons in einer Gruppe mischen. Lücken bleiben, wo du sie lässt; landet eine Kachel auf einer anderen, rutscht diese nach unten. Auf dem Handy folgen die Kacheln der Anordnung in Lesereihenfolge und werden so hoch, wie ihr Inhalt es braucht: Live-Kacheln ab 4 Spalten nehmen die ganze Breite, schmalere die halbe, reine Links werden zu Icons, die gemeinsam Reihen füllen – nichts wird abgeschnitten, keine Kachel bleibt halb leer. Die Anordnung auf größeren Bildschirmen bleibt davon unberührt. Verschieben und Größe ändern geht nur auf einem größeren Bildschirm.
- **Seite frei anordnen**: Im Bearbeitungsmodus (Stift) öffnet **Seite anordnen** die ganze Seite als Raster mit 12 Spalten. Titel, Dashboard-Wechsel, Begrüßung, Suche, die Knöpfe, die Einstellungen und jede Gruppe sind dann eigene Teile, die du an jede Stelle ziehst und über die Ecke unten rechts größer oder kleiner machst (mit der Tastatur: Pfeiltasten verschieben, mit Umschalt ändern sie die Größe). Die Größe bestimmt das Aussehen: Die Suche ist eine Spalte breit ein Symbol, das das Suchfenster öffnet, normal ein Feld und ab fünf Reihen Höhe eine hohe Leiste mit dem Feld oben und den Treffern darunter – ist nichts eingetippt, stehen dort die letzten Suchen und die Gruppen zum Springen; die Leiste bleibt beim Scrollen stehen. Das Suchfeld nimmt die ganze Breite seines Blocks und wird mit mehr Reihen höher; auch Dashboard-Wechsel und Knöpfe wachsen und schrumpfen mit ihrem Block (höher als breit stehen die Knöpfe untereinander). Der Einstellungs-Knopf sitzt bei den anderen Knöpfen; sein ⇥ beim Anordnen macht ihn zu einem eigenen Block (ab zwei Spalten Breite mit Namen), ⇤ legt ihn zurück. Auch Gruppen lassen sich frei verschieben und in Breite und Höhe ändern, z. B. zwei oder drei Gruppen nebeneinander. Eine Gruppe wächst mit ihren Kacheln, damit nichts abgeschnitten wird. Eine selbst gezogene Höhe ist das Mindeste: Auf der Seite scrollt nichts für sich, das Mausrad bewegt immer die Seite (beim Anordnen zeigt ↕ eine Gruppe, deren Kacheln mehr Platz brauchen; ein Doppelklick auf die Ecke passt die Höhe an die Kacheln an). Beim Anordnen bleibt ein Block genau dort, wo du ihn ablegst – auch mitten auf der Seite; was unter seinem alten Platz stand oder zur Seite geschoben wurde, rückt wieder nach oben, Lücken, die du gelassen hast, bleiben. Ziehst du einen Block an den oberen oder unteren Fensterrand, scrollt die Seite mit. Eine Gruppe mit freiem Raster, die auf der Seite schmal ist, ordnet ihre Kacheln wie auf dem Handy an, statt sie zusammenzudrücken. Das Anordnen beginnt mit **Nur dieses**, die anderen Dashboards bleiben also, wie sie sind; unter den drei Punkten stellst du auf **Alle Dashboards** um. Mit **Nur dieses** bekommt ein Dashboard ein eigenes, **Für alle übernehmen** macht es zum Layout für alle. **Zurücksetzen** ordnet wieder automatisch an, **Abbrechen** (oder Esc) verwirft die Änderungen. Große Bildschirme und Tablets (bis 1100 Pixel Breite) haben je ein eigenes Layout – solange das Tablet keines hat, nimmt es das große. Auf dem Handy bleibt die Seite automatisch, die Gruppen folgen aber der Reihenfolge des Layouts.

  ![Freies Layout: die Suche als hohe Leiste links, die Gruppen daneben](../images/free-layout-sidebar.webp)
  ![Seite anordnen: jedes Teil lässt sich ziehen und in der Größe ändern](../images/free-layout-arrange.webp)
- **Info-Blöcke** auf der frei angeordneten Seite: Beim Anordnen legt **+ Block** einen Block auf die Seite – eine **Uhr** (digital mit dünnen, kräftigen, Mono- oder Leuchtziffern, analog oder als Wortuhr; mit Sekunden, Datum, Begrüßung und zweiter Zeitzone), das **Wetter** mit den nächsten Stunden als Kurve mit Regenbalken, den nächsten Tagen und einem Satz wie „Regen ab etwa 15:30“ (für einen eigenen Ort – Name oder Koordinaten, °C oder °F, direkt von Open-Meteo ohne Konto – oder aus einer Wetter-Kachel; mit *Stimmung* folgt der Himmel dahinter dem Wetter und der Tageszeit), den **Status** („Alles in Ordnung“ oder welche Dienste gestört sind – ein Klick springt zur Gruppe), die nächsten **Termine** aus einer Kalender-Kachel, einen **Text** (Überschrift, Notiz, Notizzettel oder Zitat, einfaches Markdown) einen **Countdown** (Tage bis zu einem Datum, auch jedes Jahr, mit Balken ab einem Startdatum) oder die **Sprungleiste** mit den Gruppen der Seite (siehe [Zu einer Gruppe springen](#zu-einer-gruppe-springen)). Wie bei der Suche bestimmt die Größe, was ein Block zeigt: eine Reihe hoch nur den Hauptwert, breiter und höher auch die Kurve und die Tage. Der Inhalt wächst und schrumpft mit dem Block und ragt nie über ihn hinaus. Die Regler an einem Block stellen Inhalt und Aussehen ein (Karte, Glas oder ohne, Schriftgröße, Ausrichtung, eigene Akzentfarbe), das Kreuz entfernt ihn. Titel, Dashboard-Wechsel, Begrüßung, Suche und die Knöpfe lassen sich mit dem durchgestrichenen Auge ausblenden und unter **Ausgeblendet** zurückholen; die Einstellungen bleiben immer. Ein neuer Block kommt in eine Lücke, in die er passt, sonst ganz nach unten, und verschiebt keinen anderen; die Seite scrollt zu ihm. Blöcke bleiben, wo du sie hinlegst, auch mit Lücken; wird ein Block verschoben, ausgeblendet oder kleiner, rückt nach, was auf ihm lag. Zieht man einen Block auf seinen Nachbarn, tauschen die beiden die Plätze. Ein ausgeblendeter Teil kommt an seinen alten Platz zurück. Text ohne Karte auf einem Hintergrundbild richtet sich nach der Helligkeit des Bildes und bleibt so in jedem Theme lesbar. Auf dem Handy stehen die Blöcke untereinander über den Gruppen; *Auf dem Handy zeigen* in den Block-Einstellungen lässt einen dort weg (z. B. eine große Überschrift).

  ![Info-Blöcke: Uhr, Wetter, Status, Countdown und eine Notiz neben den Gruppen](../images/info-blocks.webp)
- **Neue Blöcke:** Systemwerte (CPU, Arbeitsspeicher, Speicherplatz als Ringe), Foto-Rahmen (eigene Bilder oder ein Album aus Immich oder PhotoPrism) und Heatmap (ein aufgezeichneter Wert nach Wochentag und Uhrzeit).

  ![Eine frei angeordnete Seite mit bewegtem Licht: Wetter, Systemwerte, Foto-Rahmen, Heatmap und ein Diagramm über den Gruppen](../images/release-1.9.0-page.webp)
  <sub>Demo-Daten, Oberfläche auf Englisch</sub>
- **Vorlagen und Teilen:** Beim Anordnen übernimmt **Vorlagen** eine fertige Seite. Dort lässt sich das Layout auch als Datei sichern und laden – ohne Kacheln, Texte, Orte und Bilder. **↶ ↷** (Strg+Z, Strg+Y) nimmt Schritte zurück.
- **Wand-Tablet:** Einstellungen → Dieses Gerät macht aus diesem einen Browser einen Wand-Bildschirm: Bildschirm anlassen (nur über https oder localhost), Nachtmodus mit gedimmter Uhr, Abdunkeln und Bildschirmschoner mit Uhr, Wetter und Bildern.

- **Diagramme**: Kacheln wie Hivornet, Proxmox und Speedtest Tracker zeigen Diagramme, die Heimdeck selbst zeichnet – ganz ohne Grafana. Darüberfahren oder Antippen zeigt die Werte; unter *Live-Daten auswählen* im Kachel-Editor lassen sie sich ausblenden. Auf einer frei angeordneten Seite zeigt **+ Block → Diagramm** eines davon in beliebiger Größe. Eigene Zahlen (Temperaturen, Strom, Zähler …) nimmt eine Kachel **Datenquelle** an: Skripte, Home Assistant, Node-RED oder Telegraf schicken sie an ihre Adresse, und sie zeigt die neuesten Werte und ein Diagramm. Und jede Zahl jeder Kachel kann einen Verlauf bekommen: im Kachel-Editor unter *Live-Daten auswählen* lässt das Diagramm-Symbol neben einem Wert Heimdeck ihn alle fünf Minuten aufzeichnen (90 Tage gespeichert) und die letzten 24 Stunden als Diagramm zeigen – auch bei Diensten, die selbst keinen Verlauf haben.

  ![Diagramme auf einer freien Seite: Angriffe von Hivornet, häufigste Länder und Werte einer Datenquelle](../images/charts-page.webp)

- **Ausgeblendete Gruppen** erscheinen erst nach Klick auf das Auge (für die aktuelle Sitzung). **Geschützte Gruppen** brauchen ein eigenes Passwort; ist es vergessen, entsperrt sie auch dein Anmelde-Passwort – danach lassen sie sich löschen oder neu schützen.
- **Online-Status**: Standardmäßig wird nur die lokale Adresse einer Kachel geprüft. *Auch die öffentliche Adresse prüfen* im Kachel-Editor schaltet das pro Kachel ein, unter *Einstellungen → Netzwerk und Docker* für alle.
- **Nur-Link-Kacheln**: Jede Kachel kann ein einfacher Link sein und zeigt trotzdem an, ob der Dienst erreichbar ist. Die Statusprüfung lässt sich pro Kachel abschalten.
- **Live-Daten auswählen**: Im Kachel-Editor unter „Live-Daten auf der Kachel anzeigen“ **Live-Daten auswählen** aufklappen. Heimdeck fragt den Dienst einmal ab und listet jeden Wert, den er liefert, dazu Liste, Hinweise und Knöpfe – einfach abhaken, was du nicht brauchst. Werte, die eine spätere Version ergänzt, erscheinen von selbst; bei der FRITZ!Box wählst du dort außerdem, welche Bereiche überhaupt geladen werden.

## Mehrere Benutzer

![Benutzerverwaltung mit Einladungen, externen Konten und SSO](../images/users.webp)
<sub>Demodaten</sub>

Jede Person bekommt ein eigenes Konto mit eigenen Dashboards, Einstellungen und Benachrichtigungen. Die Dashboards der anderen sieht niemand – auch der Admin nicht –, außer sie werden geteilt.

- **Leute hinzufügen** (*Einstellungen → Benutzerverwaltung*, nur Admins): **Einladungslink erstellen** gibt einen Link, der einmal und 7 Tage lang gilt; die Person wählt Namen und Passwort selbst. Oder das Konto mit **Benutzer selbst anlegen** selbst einrichten.
- **Rollen**: *Admin* verwaltet die Benutzer und die Einstellungen für alle (Netzwerk, Docker, Proxmox-Suche, Updates, Debug-Modus); *Benutzer* hat eigene Dashboards und Einstellungen. Docker- und System-Kacheln können nur Admins anlegen.
- **Hauptadmin**: das Konto aus der Einrichtung (bzw. das von vor 1.4). Rolle, Passwort und Sperre kann nur er selbst ändern – andere Admins können ihn weder herabstufen, sperren, löschen noch sein Passwort zurücksetzen.
- **Externe Konten** (*Extern*, auch gleich mit der Einladung): für Leute außerhalb deines Zuhauses. Ihre Kacheln erreichen nur Adressen im Internet – keine Adressen im Heimnetz, kein `localhost`, auch nicht über die eigene API; Online-Prüfung, Icons und Benachrichtigungen halten sich genauso daran. Was du mit ihnen teilst, funktioniert trotzdem.
- **Gesperrte Konten** können sich nicht mehr anmelden; ihre Dashboards bleiben erhalten.

### Dashboards teilen

*Einstellungen → Dashboards → Teilen mit …*: Die andere Person sieht eine Anfrage auf ihrem Dashboard und muss sie **annehmen**. Danach steht das Dashboard in ihrem Dashboard-Menü unter *Mit dir geteilt*.

- Das Dashboard bringt deine **freie Anordnung samt Info-Blöcken** mit (Wetter, Notizen, Uhr …). Blöcke, die eine Kachel eines anderen Dashboards zeigen, bleiben draußen.
- Vor dem Teilen – und später über **Bereiche …** neben der Person – legst du fest, **was diese Person sieht**: Schalte Gruppen oder Blöcke aus, die sie nicht bekommen soll. Ausgeschaltetes wird gar nicht erst übertragen, auch nicht an ihre Suche oder KI. Neue Gruppen und Blöcke sind zuerst sichtbar.
- Geteilte Dashboards sind **nur zum Ansehen**: nichts lässt sich verschieben, bearbeiten oder löschen, und die Einstellungen der Kacheln (Schlüssel, Adressen fürs Backend) werden nie mitgeschickt.
- **Knöpfe** (Licht schalten, Downloads pausieren …) sind aus und lassen sich pro Freigabe erlauben.
- Ausfall-Meldungen gehen nur an den Besitzer einer Kachel.
- Beide Seiten können eine Freigabe jederzeit beenden.

### Einzelne Gruppen teilen

![Zwei Gruppen eines Dashboards teilen](../images/share-groups.webp)
<sub>Demo-Daten, Oberfläche auf Englisch</sub>

*Einstellungen → Dashboards → Gruppen teilen …* teilt nur einige Gruppen eines Dashboards – der Rest bleibt privat. Gruppen ankreuzen, Person wählen und ob sie Knöpfe benutzen darf, dann *Teilen*. Nach dem Annehmen erscheinen die Gruppen in ihrem Dashboard-Menü unter *Geteilte Gruppen*, mit denselben Regeln wie ein geteiltes Dashboard (nur ansehen, keine Einstellungen). Später hinzugefügte Gruppen werden nicht von selbst geteilt; beenden geht pro Gruppe von beiden Seiten.

### Anmeldung mit SSO (OpenID Connect)

![Anmeldeseite mit SSO-Knopf](../images/login-sso.webp)

Admins richten das unter *Einstellungen → Benutzerverwaltung → Anmeldung mit SSO* ein. Es funktioniert mit Authentik, Authelia, Keycloak, Pocket ID, Zitadel und anderen OpenID-Connect-Anbietern.

1. Beim Anbieter eine Anwendung bzw. einen OAuth2/OpenID-Provider für Heimdeck anlegen: Client-Typ *confidential*, als **Redirect URI** die Adresse, die Heimdeck anzeigt (z. B. `https://heimdeck.example.com/api/oidc/callback`), Scopes `openid profile email` (dazu `groups`, wo der Anbieter das kennt).
2. In Heimdeck **Issuer-Adresse**, **Client-ID** und **Client-Secret** sowie einen Namen für den Knopf eintragen, *Anmeldung mit SSO einschalten* anhaken und speichern – Heimdeck prüft sofort, ob der Anbieter erreichbar ist.
3. Optionen: **neue Konten** beim ersten Anmelden anlegen, **nur eine Gruppe** hereinlassen und eine **Admin-Gruppe**, deren Mitglieder Admins sind (der Hauptadmin bleibt immer Admin).
4. Bestehende Konten werden nie über den Namen zugeordnet: Jede Person verknüpft ihr Konto einmal unter *Konto und Sicherung → Mit … verknüpfen*.
5. Mit **Anmeldung nur noch über SSO** kann sich nur noch der Hauptadmin mit Passwort anmelden – als Notzugang, falls der Anbieter einmal nicht erreichbar ist.

**Authentik**: Applications → *Create with provider* → OAuth2/OpenID Provider. Unbedingt einen **Signing Key** wählen (z. B. *authentik Self-signed Certificate*) – ohne signiert Authentik mit dem Client-Secret, und das nimmt Heimdeck nicht an. Der Issuer steht im Provider als *OpenID Configuration Issuer*, z. B. `https://auth.example.com/application/o/heimdeck/`. Die Gruppen kommen mit dem Scope `profile` mit. *Subject mode* auf *hashed user ID* lassen.

Klappt die Anmeldung nicht, sagt die Anmeldeseite kurz warum, und das Protokoll von Heimdeck hat die Details (z. B. falsche Redirect URI, kein Signing Key, abweichende Uhrzeit).

## Zu einer Gruppe springen

Auf langen Dashboards: den Namen einer Gruppe in die Suche tippen und Enter drücken, oder das Suchfenster öffnen – *Springen zu* listet alle Gruppen. Auf dem Handy öffnet ein runder Knopf unten rechts die Liste der Gruppen (unter *Einstellungen → Allgemein* abschaltbar). Eine **Sprungleiste** unter der Suche (*Einstellungen → Allgemein*, standardmäßig aus) bleibt beim Scrollen oben stehen und zeigt, in welcher Gruppe du gerade bist. Auf einer frei angeordneten Seite kommt die Leiste als Block dazu: beim Anordnen **+ Block → Sprungleiste** und an ihren Platz ziehen, z. B. unter die Suche. Ist das Häkchen *Sprungleiste* in den Einstellungen gesetzt, bleibt der Block beim Scrollen oben stehen, so breit wie sein Platz auf der Seite; ohne Häkchen scrollt er mit. Beim Anordnen bleibt er immer an seinem Platz, auf dem Handy gibt es stattdessen den runden Knopf.

## Auf dem Handy die App öffnen

Im Kachel-Editor unter *Weitere Optionen → Auf dem Handy die App öffnen* kann eine Kachel die App des Dienstes statt der Webseite öffnen:

- **Android**: den Paketnamen der App eintragen – er steht in der Play-Store-Adresse hinter `id=` (die ganze Adresse einfügen geht auch). Beim Tippen erscheinen Vorschläge für bekannte Apps; *Testen* auf dem Handy zeigt sofort, ob es klappt. Android lässt Webseiten nur Apps öffnen, die das erlauben – viele tun das nicht, dann öffnet die Kachel einfach weiter die Webseite.
- **iPhone / iPad**: ein eigener Link der App (z. B. `homeassistant://`) oder ein Kurzbefehl: in der Kurzbefehle-App einen mit der Aktion *App öffnen* anlegen, genau wie die Kachel nennen und im Editor *Kurzbefehl* nehmen.

## Themes

*Einstellungen → Aussehen → Theme* ändert das Aussehen mit einem Klick, ohne die Anordnung anzufassen:

- **Klassisch**: Heimdeck Dunkel und Hell (oder automatisch wie das System), Nord, Mokka, Retro-Warm, Vampir und Sand – Farbpaletten für jeden Geschmack.
- **Verspielt**: Terminal (grün auf schwarz), Neon City (abgeschrägte Ecken, Neongelb und Cyan), Luna 2001 (jede Kachel ein Fenster mit blauer Titelleiste), Aero-Glas (Milchglas-Rahmen), Hexer (düstere Fantasy mit Messingrahmen), Gildenhalle (Goldrahmen, Fortschritt als Erfahrungsbalken), Studio (heller Schreibtisch: jede Kachel ein Fenster mit drei bunten Lämpchen) und Flüssigglas (sehr runde, durchscheinende Glaskacheln über buntem Hintergrund).
- **Stil-Optionen** passen zu jedem Theme: Ecken (eckig oder sehr rund), Kacheln (Glas oder massiv – massiv schont schwache Tablets), Schrift (System oder Monospace) und Abstände (kompakt). Die **Seitenbreite** ist normal 1400 px; *Breit* (1920 px) oder *Volle Breite* nutzen große und breite Bildschirme aus – unter *Dashboards* kann jedes Dashboard seine eigene Breite bekommen, z. B. volle Breite fürs Wand-Tablet.
- Jedes Theme bringt seine **Akzentfarbe** mit; du kannst eine eigene wählen, sie **vom Licht** im Hintergrund nehmen oder mit *Wie das Theme* zurück.
- **Pro Dashboard**: Unter *Einstellungen → Dashboards* bekommt ein Dashboard ein eigenes Theme, z. B. Nord für „Arbeit“.
- Ein eigenes Hintergrundbild (allgemein oder pro Dashboard) ersetzt den Hintergrund des Themes – siehe [Hintergrundbilder](#hintergrundbilder).
- **Festtage**: Silvester (28. Dez. – 2. Jan., Feuerwerk über Sternenhimmel), Ostern (Gründonnerstag – Ostermontag, hoppelnder Hase), Sommeranfang (20. – 23. Juni, Seifenblasen), Halloween (Oktober, Fledermäuse, Kürbisse und Spinnennetze), Advent (1. Advent – 23. Dez., Adventskranz) und Weihnachten (24. – 27. Dez., Schnee und Lichterkette). Wählbar wie jedes andere Theme – auch außerhalb ihrer Zeit. Mit *Festtage automatisch zur passenden Zeit* schaltet sich jedes zu seinen Tagen selbst ein und danach wieder aus (der Schalter *automatisch* unter einer Karte lässt einzelne aus); in der Zeit wirkt es als *Deko auf meinem Theme* oder als *ganzes Theme*. Die Effekte laufen hinter den Kacheln und lassen sich abschalten; bei „Bewegung reduzieren“ im System bleiben nur die stillen Teile.

## Info und Updates

*Einstellungen → Info* zeigt die installierte Version und, falls es eine gibt, die neue – mit Links zu den Neuerungen auf der Webseite und auf GitHub und zur Update-Anleitung. Ist eine neue Version länger als drei Tage draußen, erscheint zusätzlich ein roter Punkt am Zahnrad. Dazu Links zur Webseite, zur Anleitung und zum Melden von Fehlern (mit vorausgefüllten Versionsangaben), die Systemangaben für Fehlermeldungen und der Debug-Modus.

## Zuhause oder unterwegs

Jede Kachel kann zusätzlich eine öffentliche Adresse haben. Öffnest du das Dashboard über eine lokale Adresse, werden die lokalen Links verwendet, sonst die öffentlichen. Umschalten geht oben rechts per Klick.

Als „zuhause“ gilt, wenn das Dashboard über eine private IP (`192.168.…`, `10.…`, `172.16–31.…`, `100.64–127.…` z. B. Tailscale), `localhost`, `*.local`, `*.lan` oder einen Namen ohne Punkt geöffnet wird. Weitere Hostnamen kannst du in den Einstellungen eintragen.

**Interne Adresse:** Erreicht Heimdeck einen Dienst anders als dein Browser (z. B. `http://radarr:7878` im selben Docker-Netzwerk), trag das an der Kachel unter „Weitere Optionen“ ein.

## Suche

![Suche mit Treffern aus Jellyfin und Jellyseerr](../images/search.webp)
<sub>Demo-Daten, Oberfläche auf Englisch</sub>

Taste `/` drücken (oder ins Suchfeld klicken). Eine Suche umfasst alle deine Dashboards (ohne ausgeblendete Gruppen): deine Kacheln und jeden verbundenen Dienst mit Suchfunktion – Medienbibliotheken, Anfragen, Dokumente, Fotos und Personen, Spiele, Hörbücher, Comics, Dateien, Smart-Home-Geräte, Netzwerk-Clients, DNS-Abfragen und mehr, mit Covern und Vorschaubildern. Eine eingefügte Video-URL lässt sich direkt an Tubesy schicken.

Treffer erscheinen einzeln, sobald ein Dienst antwortet; oben steht, auf welche noch gewartet wird. Soll der Cursor beim Laden der Seite gleich in der Suche stehen, schalte *Einstellungen → Suche → Cursor beim Laden in die Suche setzen* ein.

*Einstellungen → Suche → Darstellung der Ergebnisse* bietet drei Ansichten:

- **Suchfenster** (Standard): klappt direkt unter dem Suchfeld auf, wenn du hineinklickst, oder in der Mitte, wenn du weiter unten auf der Seite das Tastenkürzel drückst (ohne *Suchfenster beim Tastenkürzel dort öffnen, wo du gerade bist* springt es stattdessen nach oben). Filter oben zeigen nur, was es gibt (Kacheln, Medien, Dokumente, Smart Home …, mit Trefferzahl); ↑ ↓ oder die Maus wählen einen Treffer aus, Enter öffnet ihn – ohne Auswahl sucht Enter im Web, eine schnelle Websuche öffnet also nie aus Versehen ein Dokument. Tab wechselt den Filter, Esc schließt, Wegscrollen auch. Rechts zeigt eine Vorschau den gewählten Treffer mit seinen Knöpfen (z. B. Anfragen, Umschalten) und einem Link in den Dienst. Ist das Feld leer, stehen deine letzten Suchen bereit; das Kreuz entfernt eine, *Letzte Suchen merken* schaltet den Verlauf ab. Auf dem Handy füllt das Fenster den Bildschirm, ein Tipp öffnet die Vorschau von unten.
- **Spalten**: unter dem Suchfeld, eine Spalte pro Dienst, der etwas gefunden hat.
- **Liste**: die kompakte Liste unter dem Suchfeld.

**Kurzlinks mit Hopsling**: Mit einer [Hopsling](https://github.com/MrLuigi938/hopsling)-Kachel schlägt die Suche bei einer eingefügten Adresse (`https://…` oder `www.…`) vor, daraus einen Kurzlink zu machen – Enter oder ein Klick öffnet den Dialog. Dort lassen sich alle Einstellungen von Hopsling setzen: eigener Kurzlink (leer = zufällig), Titel, Weiterleitung (direkt, mit Countdown-Seite oder mit „Weiter“-Knopf), Aussehen der Seite (Hopslings Themes), Countdown-Sekunden, Passwort, Ablaufdatum und Klicklimit. Was Hopsling ablehnt (z. B. ein vergebener Kurzlink), steht direkt am Feld. Danach zeigt der Dialog den Link zum Kopieren und seinen QR-Code. Es zählen nur deine eigenen Hopsling-Kacheln; hast du mehrere, wählst du im Dialog, mit welcher.

Mit `!name` am Anfang wird nur in den Diensten gesucht, deren Kachelname so beginnt, z. B. `!jelly severance` oder `!paper rechnung`.

Enter ohne passende Kachel startet die Websuche. Die Suchmaschine wählst du in den Einstellungen – neben DuckDuckGo, Brave, Startpage, Google, Bing, Ecosia, Qwant und Kagi auch eine eigene Adresse (z. B. SearXNG), mit `{q}` für den Suchbegriff.

Welche Dienste durchsucht werden können, steht unter [Unterstützte Dienste](dienste.md).

## KI-Chat

![Der KI-Chat mit früheren Chats links](../images/ai-chat.webp)
<sub>Demo-Daten, Oberfläche auf Englisch, Antwort eines lokalen Modells</sub>

Heimdeck kann mit einer KI deiner Wahl sprechen – jeder Server mit OpenAI-kompatibler Schnittstelle: selbst gehostet (**Ollama**, LM Studio, LocalAI …) oder ein Anbieter (OpenAI, OpenRouter, Mistral …).

**Einrichten** (Admins, *Einstellungen → KI*): Adresse eintragen (bei Ollama z. B. `http://192.168.1.10:11434/v1`), falls nötig einen API-Schlüssel, *Modelle laden* klicken und eines wählen. Optional: ein Name für den Chat, *Nur Admins dürfen fragen* (sinnvoll bei Anbietern, die pro Anfrage kosten), *Dashboard-Daten an die KI geben* (siehe *Dashboard* unten) und eine Websuche (siehe unten). Schlüssel werden verschlüsselt gespeichert und nie an den Browser geschickt.

**Benutzen:**

- Öffnen mit dem Funkeln im Suchfeld, mit `K` oder aus dem Suchfenster: *Frag <Name>* (oder Shift+Enter) fragt zu dem, was du gerade gesucht hast – die sichtbaren Treffer aus deinen Diensten gehen als Kontext mit, und die Antwort nennt den Dienst, aus dem etwas stammt.
- **Dateien** per Büroklammer, Ziehen oder Einfügen – Text, Markdown, CSV, JSON, PDF, Word (`.docx`) und Bilder. Die KI fasst zusammen, übersetzt oder schreibt um; Antworten und Codeblöcke lassen sich kopieren oder als Datei speichern. Gescannte PDFs ohne Text gehen als Bilder ihrer ersten Seiten mit – das verstehen nur Modelle, die sehen können.
- **Dashboard** (wenn der Admin es erlaubt): Die KI bekommt mit, was deine Kacheln und die Info-Blöcke einer freien Seite (Wetter, Notizen, Countdowns) gerade zeigen – Werte, Listen, Warnungen, nicht erreichbare Dienste, Kamera-Ereignisse – und beantwortet Fragen wie „Ist irgendwas ausgefallen?“ oder „Wie viel Platz hat das NAS noch?“. Nur Kacheln, die du siehst; keine versteckten Gruppen, keine Werte, die du auf einer Kachel ausgeblendet hast, nie Einstellungen, Schlüssel oder Adressen. Unter der Antwort steht, wie viele Kacheln mitgingen.
  Mit *Die KI fragt selbst nach (Werkzeuge)* (Admins, unter dem Dashboard-Schalter) bekommt die KI statt der ganzen Übersicht Werkzeuge: Sie listet deine Kacheln auf, liest die, die sie braucht, sucht in deinen Diensten – und kann **Aktionen vorschlagen** (Downloads pausieren, Licht schalten, Film anfragen …). Ausführen tut sie nie selbst: Der Vorschlag erscheint als Knopf im Chat, und erst dein Klick (mit der üblichen Rückfrage der Kachel) führt ihn aus – mit denselben Rechten wie der Knopf auf dem Dashboard. Das braucht ein Modell, das Werkzeuge kann (die meisten bei OpenRouter, Llama 3.1 oder Qwen bei Ollama); andere bekommen automatisch die Übersicht.
- **Web**: Heimdeck sucht im Web nach deiner Frage und gibt der KI die besten Treffer mit; das Modell selbst geht nie ins Internet. Klappt die Suche nicht, steht der Grund unter der Antwort.
- **Frühere Chats** bleiben in deinem Browser gespeichert, pro Konto (bis zu 30, ohne die Bilder).
- **Am Computer** (*Einstellungen → Suche → KI-Chat am Computer*): ein großes Fenster mit der Chat-Liste links (Standard) oder eine Seitenleiste rechts – das Dashboard rückt zur Seite und bleibt bedienbar. Auf dem Handy füllt der Chat immer den Bildschirm.
- **In Telegram**: Mit *Die KI antwortet in diesem Telegram-Chat* (*Einstellungen → Benachrichtigungen*, unter den Telegram-Feldern) beantwortet der Bot, der deine Meldungen schickt, auch Fragen – im selben Chat, mit derselben KI, denselben Kacheln und Rechten wie im Chatfenster. Du kannst ihm auch Fotos und Dateien schicken (einen Brief zum Zusammenfassen, eine Text- oder Word-Datei – Bilder brauchen ein Modell mit Bildverständnis). `/lage` gibt einen Lagebericht, `/kamera` schickt ein aktuelles Kamerabild, `/web Frage` sucht im Web, `/merken Text` und `/vergessen` verwalten, was er sich merkt, `/neu` beginnt ein neues Gespräch, `/workflow` und `/automationen` legen Workflows an und verwalten sie (siehe *Automationen*). Aktionen kommen als Knopf; verlangt die Kachel eine Bestätigung, fragt der Bot vorher nach. In einer Gruppe fragt man mit `/ki Frage` oder antwortet auf eine Nachricht des Bots (ein bloßes `@deinbot` erreicht ihn nur, wenn bei BotFather sein Gruppen-Datenschutz ausgeschaltet ist), und Knöpfe dürfen nur Admins der Gruppe drücken. Kanäle gehen nicht (dort kann man einem Bot nicht schreiben). Heimdeck holt die Nachrichten selbst bei Telegram ab, von außen muss also nichts erreichbar sein – Fragen und Antworten laufen aber über die Server von Telegram.
- **Lagebericht** (braucht *Dashboard*): *Lagebericht* im leeren Chat oder `/lage` in Telegram – was Aufmerksamkeit braucht, was heute ansteht, was gerade läuft. Mit einer Uhrzeit bei *Morgenbericht in Telegram* (*Einstellungen → Benachrichtigungen*) kommt er jeden Morgen; es gilt die Uhrzeit des Servers (Docker: `TZ` setzen).
- **Gedächtnis**: Unter *Einstellungen → Suche → Das merkt sich die KI* siehst und löschst du, was sich die KI für dich merkt (z. B. „Mein NAS heißt tank“), und trägst Neues ein. Es geht bei jeder Frage mit. Mit Werkzeugen merkt sich die KI selbst etwas, wenn du sie darum bittest („Merk dir …“), in Telegram geht es mit `/merken Text`.

![Die KI liest Kacheln und schlägt eine Aktion als Knopf vor](../images/ai-tools.webp)
<sub>Demo-Daten</sub>

**Websuche** (*Einstellungen → KI → Websuche über*) – *Testen* macht sofort eine echte Suche:

| Auswahl | Was du brauchst |
|---|---|
| **SearXNG** | eine eigene Instanz (z. B. als Docker-Container), in ihrer `settings.yml` unter `search → formats` „json“ erlaubt. Öffentliche Instanzen lehnen automatische Suchen ab (429 oder Bot-Prüfung) und funktionieren deshalb nicht. |
| **Brave Search API** | einen API-Schlüssel von api-dashboard.search.brave.com (mit kleinem kostenlosem Kontingent) |
| **Tavily** | einen API-Schlüssel (`tvly-…`) von app.tavily.com (mit kostenlosem Monatskontingent) |
| **OpenRouter** | nur wenn die KI-Adresse OpenRouter ist: sucht beim Antworten selbst und berechnet pro Frage etwas zusätzlich |

Die KI sieht nur, was die fragende Person ohnehin sieht, und drückt nie Knöpfe (Licht, Downloads …). Bei einem Cloud-Anbieter verlassen Frage, Treffer und – mit eingeschaltetem *Dashboard* – die Daten deines Dashboards dein Zuhause – für maximale Privatsphäre ein lokales Modell nehmen.

## Benachrichtigungen

Einstellungen → Benachrichtigungen:

- **Discord**: In Discord unter Servereinstellungen → Integrationen → Webhooks einen Webhook anlegen und die URL eintragen.
- **ntfy**: Ein Thema in der ntfy-App abonnieren und dessen Adresse eintragen (z. B. `https://ntfy.sh/mein-heimdeck` oder dein eigener ntfy-Server), optional mit Token.
- **Telegram**: Meldungen kommen über einen eigenen Bot:
  1. In Telegram [@BotFather](https://t.me/BotFather) öffnen (das offizielle Werkzeug von Telegram für Bots) und ihm `/newbot` schicken.
  2. Namen und Benutzernamen für den Bot vergeben (der Benutzername endet auf `bot`). BotFather antwortet mit einem Token wie `123456789:AAH…` – in Heimdeck bei **Telegram-Bot-Token** eintragen.
  3. Den neuen Bot öffnen (BotFather schickt den Link `t.me/…` mit) und auf **Starten** tippen oder ihm irgendeine Nachricht schreiben. Für eine Gruppe: den Bot in die Gruppe aufnehmen und dort etwas schreiben.
  4. In Heimdeck auf **Chat-ID suchen** klicken – Heimdeck fragt Telegram, wer dem Bot geschrieben hat, und trägt die ID ein (bei mehreren Chats zur Auswahl).
  5. **Speichern** und mit **Test senden** ausprobieren.
- **Browser**: Pro Browser einschaltbar. Funktioniert, solange ein Heimdeck-Tab offen ist, und nur über HTTPS oder `localhost`.

Gemeldet wird, wenn ein Dienst die eingestellte Zeit (Standard 2 Minuten) nicht antwortet, und wenn er wieder erreichbar ist. Nur Kacheln mit Statusprüfung. Fallen mehrere Dienste gleichzeitig aus, kommt eine gemeinsame Meldung. Mit *Die KI ergänzt Ausfallmeldungen um eine mögliche Ursache* (wenn die KI das Dashboard sehen darf) steht in der Meldung auch, was die KI auf deinem Dashboard findet – eine gestoppte VM, weitere Ausfälle auf demselben Host, die Internetverbindung.

## Automationen

![Ein Workflow auf der Leinwand: Die grüne Linie ist der Weg, den er jetzt nehmen würde](../images/workflow-canvas.webp)

*Einstellungen → Automationen*: Workflows der Form „Wenn …, nur wenn …, dann …“. Heimdeck prüft sie jede halbe Minute und führt sie mit den Rechten deines Kontos aus. Die KI kann einen aus einem Satz entwerfen – gespeichert und ausgeführt wird nur, was du selbst speicherst.

**Wenn** – bis zu 5 Auslöser, verbunden mit **oder** (einer reicht) oder **und** (einer tritt ein, während die anderen auch zutreffen; ein Tipp auf das Wort dazwischen wechselt):
- eine Uhrzeit (mit Wochentagen) · **immer wieder** alle 5 Minuten bis 12 Stunden · ein **Datum**, auch jedes Jahr · **Sonnenauf- oder -untergang**, auch einige Minuten davor oder danach (der Ort kommt aus einer Wetter-Kachel oder einem Wetter-Block)
- ein Dienst antwortet einige Minuten nicht · ein Dienst ist wieder erreichbar – beides auch für die **öffentliche Adresse**
- ein Wert **steigt oder fällt schnell** (*Temperatur steigt um 5 in 1 Stunde*) oder **erreicht bald eine Grenze** (*Platte steigt auf 95 % in den nächsten 14 Tagen*). Heimdeck zeichnet den Wert dafür selbst auf; die erste Aussage gibt es, wenn der Zeitraum einmal voll ist, bei der Vorhersage nach einem Tag.
- **ein anderes Programm ruft** – siehe [Externe Programme](externe-programme.md)
- ein Wert einer Kachel oder ein Merker **ist**, **ist nicht** oder **enthält** einen Text (*Fenster ist offen*), **ändert sich**, oder über- oder unterschreitet eine Grenze, wahlweise **seit einigen Minuten** – *NAS · Belegt über 90 % seit 10 Min.* (Größen wie GB und TB werden umgerechnet)
- **in der Liste einer Kachel steht etwas Neues oder ist etwas weg** – eine neue Anfrage in Jellyseerr, ein Download verlässt die Warteschlange (fertig); wahlweise nur Einträge mit einem Text
- eine Kamera meldet ein Ereignis · an eine Webhook-Kachel kommt eine Meldung · der **KI-Wächter** bemerkt etwas (siehe unten) · *ich starte sie* – eine Szene

**Nur wenn** (optional): ein Wert einer Kachel oder ein Merker, ob ein Dienst antwortet, die Uhrzeit, ob es hell oder dunkel ist – verbunden mit **und** (alle müssen gelten) oder **oder** (eine reicht); dazu ein Zeitfenster (auch über Mitternacht) und Wochentage.

**Dann**, der Reihe nach (bis zu 20 Schritte):
- **Nachricht schicken** – an alle Kanäle oder nur an einzelne (Telegram, Discord, ntfy, Browser), wahlweise mit dem Lagebericht der KI, ihrem **Wochenrückblick** oder dem aktuellen Bild einer Kamera
- **Knopf einer Kachel drücken** – den der Kachel (Downloads pausieren) oder den eines Eintrags (ein Schalter wie *Gartenlicht*)
- **Adresse aufrufen** – GET, POST, PUT, PATCH oder DELETE an eine URL, z. B. Home Assistant oder ein eigenes Skript, mit eigenen Kopfzeilen (für Zugangsschlüssel). Die Antwort, oder ein Wert daraus, ist das **Ergebnis**; Konten, die nur öffentliche Adressen erreichen, erreichen auch hier nur das Internet
- **Szene starten** · **warten** (1 Minute bis 24 Stunden) · **Wenn … dann … sonst**
- **Warten, bis etwas so ist** – mit einer Höchstdauer, z. B. bis die Downloads fertig sind
- **In Telegram fragen** – mit 1 bis 4 eigenen Antworten als Knöpfen; die Antwort ist das Ergebnis
- **Die KI einen Text schreiben lassen** – aus deiner Anweisung und den Bausteinen darin, auf Wunsch mit Blick aufs ganze Dashboard; der Text ist das Ergebnis
- **Einen Merker setzen** oder hoch- und herunterzählen

**Ergebnis und Fehler**: Was eine Frage, die KI oder eine Adresse gebracht hat, steht in den Schritten danach im Baustein `{Ergebnis}`, und *Wenn … dann* kann es prüfen (*das Ergebnis ist „Ja“*). Knöpfe, Adressen und KI-Texte versuchen es auf Wunsch bis zu fünfmal neu; danach geht es weiter oder der Workflow endet. Einen Ersatzweg baust du mit *Wenn der letzte Schritt fehlgeschlagen ist, dann …*.

**Merker** sind eigene Werte wie *Urlaub = an* oder *Waschgänge = 3*. Workflows setzen und prüfen sie, `{Merker · Urlaub}` zeigt sie in Texten, und andere Programme können sie ändern. Unter der Liste der Workflows siehst und änderst du sie von Hand. Ändert sich ein Merker, schauen die Workflows sofort nach.

**Bausteine** setzen aktuelle Werte in eine Nachricht (und in den Inhalt eines Adress-Aufrufs): `{Jellyfin · Liste}` (was die Liste der Kachel zeigt, z. B. was gerade läuft), `{NAS · CPU-Temperatur}` (ein Wert nach seiner Bezeichnung), `{NAS · Status}` (erreichbar oder nicht), `{Eintrag}` (der neue oder fertige Eintrag bzw. die Webhook-Meldung), `{Ergebnis}`, `{Grund}`, `{Uhrzeit}`, `{Datum}`. *＋ Baustein einfügen* unter der Nachricht bietet sie mit ihren aktuellen Werten an; beim Speichern wird geprüft, ob es sie gibt.

**Bearbeiten**
- **Einfach** zeigt den Workflow als Satz aus farbigen Chips – antippen zum Bearbeiten. **Erweitert** ist eine Leinwand: Hintergrund ziehen zum Verschieben, Mausrad zum Zoomen, Bausteine frei platzieren; einen Baustein aus der Leiste (oder einen des Workflows) auf ein ＋ ziehen, um ihn dort einzufügen; Rückgängig und Wiederholen, eine Mini-Karte, *Aufräumen* ordnet alles neu. *als Liste* zeigt die klassischen Blöcke. *Vollbild* gibt dem Editor die ganze Seite, mit Einstellungen und Live-Vorschau neben der Leinwand.
- **Jetzt würde passieren** unter dem Editor (neben der Leinwand) aktualisiert sich beim Bearbeiten; auf der Leinwand ist der Weg, den der Lauf nehmen würde, grün. **Probelauf** macht dasselbe und fragt zusätzlich den KI-Wächter.
- **Mit KI**: ein Satz („Wenn der NAS über 90 % voll ist und niemand streamt, pausiere SABnzbd und sag mir, was läuft“) füllt den Editor; prüfen und speichern.

![Die Workflow-Liste mit den Vorlagen](../images/workflow-templates.webp)

**Vorlagen, Kopien und Teilen**: *Aus Vorlage* startet mit einem fertigen Workflow (Download fertig, Neue Anfrage, Dienst ausgefallen, Speicher fast voll, Wer streamt gerade?, Morgenbericht, Wochenrückblick, Licht bei Sonnenuntergang, Fenster steht offen, Speicher wird knapp, Von außen nicht erreichbar, Erst fragen, Urlaub, Meldung von einem anderen Programm, Filmabend), die passenden Kacheln sind wenn möglich schon gewählt. *Kopieren* macht aus einem einen neuen. *Teilen* lädt einen als Datei herunter; *Importieren* übernimmt so eine Datei – auch auf einem anderen Heimdeck: Die Kacheln werden über ihren Namen gefunden, was fehlt, fragt der Editor ab. Workflows sind auch Teil von *Einstellungen → Konto und Sicherung → Exportieren*.

**KI-Wächter** (wenn ein Admin der KI die Daten des Dashboards erlaubt hat): Alle 15 Minuten bis einmal am Tag schaut die KI mit einer Anweisung in deinen Worten aufs Dashboard („Melde dich, wenn etwas ungewöhnlich ist“) und startet den Workflow, wenn sie zutrifft – ihre Begründung steht in der Nachricht. So ein Workflow schickt nur Nachrichten: Was auf dem Dashboard steht (Download-Namen, Feed-Titel), kommt von außen und darf die KI nicht zum Drücken von Knöpfen bringen. Bei Cloud-Anbietern kostet jeder Blick.

**Außerdem**
- Ein Workflow startet einmal, wenn sein Auslöser zutrifft; wieder erst, wenn der Auslöser zwischendurch nicht mehr galt und die Wartezeit (*Frühestens wieder nach*, standardmäßig 1 Stunde) vergangen ist.
- **Szenen** sind Workflows mit dem Auslöser *ich starte sie*, z. B. „Filmabend“. Starten mit *Starten* in der Liste, `/szene` in Telegram, einer **Szenen**-Kachel auf dem Dashboard oder aus einem anderen Workflow. Der Start zählt als Bestätigung ihrer Knöpfe.
- **Knöpfe, die nachfragen** (Neustart, Löschen …), fragen auch hier: Der Workflow schickt dir *✅ Ausführen / Abbrechen* in Telegram und wartet bis zu einer Stunde. Mit *Ohne Nachfrage ausführen* entfällt das.
- **Warten übersteht einen Neustart**: Ein Workflow, der wartet (Warten, Frage in Telegram), merkt sich, wo er steht, und läuft weiter, wenn Heimdeck wieder startet; Nachrichten vor einer Wartezeit gehen sofort raus. Ein inzwischen geänderter oder gelöschter Workflow wird nicht fortgesetzt.
- **In Telegram**: `/workflow Satz` lässt die KI einen Workflow entwerfen und zeigt ihn mit Probelauf – gespeichert wird erst auf Tipp; `/automationen` listet deine zum Ein- und Ausschalten oder Ändern mit einem Satz. In einer Gruppe nur für deren Admins.
- **Rechte**: Ein Workflow sieht nur Kacheln, die du siehst (keine gesperrten oder versteckten Gruppen, keine auf einer Kachel versteckten Werte), und drückt nur Knöpfe, die du benutzen darfst – geprüft bei jedem Lauf. Admins können Automationen auf Admins beschränken (*Automationen nur für Admins*); die Workflows anderer Konten bleiben dann gespeichert, laufen aber nicht.
- Das **Protokoll** unter der Liste zeigt, was wann und warum lief; Läufe mit einem Problem sind mit *Fehler* markiert. *Schritte* klappt jeden Schritt mit seiner Uhrzeit auf; oben wählst du das Protokoll eines einzelnen Workflows.

Es gilt die Uhrzeit des Servers (Docker: `TZ` setzen).

## Docker-Labels

Labels an deinen Containern überschreiben die automatische Erkennung:

```yaml
labels:
  - heimdeck.name=Filme
  - heimdeck.url=https://radarr.example.com
  - heimdeck.icon=radarr
  - heimdeck.group=Medien
  - heimdeck.hide=true      # Container nicht vorschlagen
```

## Icons

Dashboards können eines von Heimdecks eigenen **Liniensymbolen** bekommen: Klick auf das Symbol und auswählen.

Namen aus [dashboardicons.com](https://dashboardicons.com) (z. B. `jellyfin`), eine Bild-URL oder ein Emoji – oder im Kachel-Editor ein eigenes Bild **hochladen** (PNG, JPEG, WebP, GIF oder SVG; große werden im Browser verkleinert). Bilder in jedem Seitenverhältnis werden ins Icon-Feld eingepasst.

## Hintergrundbilder

![Hochgeladene Hintergrundbilder, die sich abwechseln](../images/backgrounds.webp)
<sub>Demo-Daten, Oberfläche auf Englisch</sub>

*Einstellungen → Aussehen → Hintergrund* (oder pro Dashboard unter *Einstellungen → Dashboards → Eigener Hintergrund*):

- **Von Heimdeck**: *Bifröst* (Nordlicht als Bogen über der Seite), *Himinbjörg* (Sternenhimmel über den Bergen) und *Deck* (ein ruhiges Raster aus leuchtenden Kacheln) – jeweils für dunkle und helle Themes gezeichnet; gezeigt wird der, der zum Theme passt. Ein neues Konto startet mit Bifröst.
- **Bilder hochladen**: große Fotos werden schon im Browser verkleinert (auf höchstens 2560 Pixel, als WebP), aus einem 10-MB-Foto werden so einige Hundert KB. Hochgeladene Bilder liegen in Heimdecks Datenbank und sind in der Sicherung des Datenordners enthalten.
- **Adresse**: ein beliebiges Bild aus dem Netz (`https://…`).
- **Album**: mit einer Immich- oder PhotoPrism-Kachel eines ihrer Alben wählen – seine Fotos werden zu Hintergründen.
- **Mehrere Bilder oder ein Album wechseln sich ab**: *Bild wechseln* bei jedem Öffnen, alle 1, 5 oder 15 Minuten, stündlich oder täglich.
- Das Kreuz nimmt ein Bild aus der Liste. Jedes Konto kann bis zu 300 Bilder (200 MB) hochladen.

### Bewegtes Licht

*Einstellungen → Aussehen → Hintergrund* legt den Hintergrund in Schichten: unten die Farbe des Themes oder Bilder (ein Bild lässt sich abdunkeln oder weichzeichnen), darüber **bewegtes Licht** – Polarlicht, Lichtkugeln, Wellen, Lichtstrahlen, Farbstrom oder Geometrie in acht Farbwelten, auf Wunsch mit einem feinen Muster. Über einem Bild leuchtet es, ohne es zu verdecken.

*Einstellungen → Aussehen → Bewegung* stellt die Geschwindigkeit, die Lichtwelle beim Öffnen und die **Bilder pro Sekunde** ein: Automatisch sind es 24, im Akkubetrieb und auf Handys und Tablets 12. Das sieht gleich aus und spart viel Grafikleistung. Mit *Bewegung reduzieren* im System steht alles still.

## Heimdeck als neuer Tab in Chrome

Chrome setzt den Cursor in einem neuen Tab immer in die Adressleiste. Das kleine **Heimdeck-Plugin** öffnet stattdessen in jedem neuen Tab dein Dashboard. Herunterladen kannst du es unter *Einstellungen → Dieses Gerät*, dort stehen auch die Schritte. Willst du sofort in die Suche tippen, schalte zusätzlich *Einstellungen → Suche → Cursor beim Laden in die Suche setzen* ein. Das Plugin merkt sich nur die Adresse deines Heimdeck. Es läuft in Chrome und Edge.

## Sicherung

- **Einstellungen → Konto und Sicherung → Exportieren** speichert deine Dashboards mit Aussehen und Anordnung (auch die freie Seite mit ihren Blöcken), Gruppen, Kacheln, Einstellungen, Workflows und das Gedächtnis der KI als Datei – **ohne** API-Keys und Passwörter. Wieder einspielen an derselben Stelle. Nicht dabei: hochgeladene Bilder und die Adressen von Webhook-Kacheln (auch das sind Schlüssel; eine wiederhergestellte Kachel bekommt eine neue).
- Für eine vollständige Sicherung samt Schlüsseln den Datenordner sichern (`./data` bei Docker, `/var/lib/heimdeck` beim Installationsskript). Er enthält die Datenbank und den Verschlüsselungsschlüssel – gut aufbewahren.

## Passwort vergessen?

Setzt das Passwort des Hauptadmins zurück (des Kontos aus der Einrichtung):

```sh
# Docker
docker exec heimdeck /heimdeck reset-password <neues-passwort>

# Installationsskript / Proxmox-LXC
sudo -u heimdeck HEIMDECK_DATA=/var/lib/heimdeck heimdeck reset-password <neues-passwort>
```

Das neue Passwort braucht mindestens 8 Zeichen.

## Fehlersuche

Heimdeck protokolliert immer den Start (Version, Adresse, Datenordner, Anzahl der Kacheln), Fehler, Warnungen, Anfragen über 5 Sekunden, fehlgeschlagene Anmeldungen und Entsperr-Versuche, Dienste, die ausfallen und wieder erreichbar sind, verschickte Benachrichtigungen (und warum eine scheiterte), ausgeführte Aktionen auf Kacheln und neue Versionen. Hängt es – antworten die Datenbank oder der interne Zustand 5 Sekunden lang nicht –, schreibt es ins Protokoll, wo jeder Programmteil gerade wartet.

Für mehr Details **Einstellungen → Info → Debug-Modus** einschalten: Das Protokoll zeigt dann zusätzlich jede Anfrage mit ihrer Dauer, jedes Abholen der Live-Daten (samt Fehler), jede Statusprüfung, die Suche in jedem Dienst (Treffer, Dauer), Bilder und Favicons, die nicht geladen wurden, und welche Einstellungen gespeichert wurden (nur die Namen, nie die Werte). Im Browser erscheinen alle Anfragen zusätzlich in der Konsole (F12). Danach wieder ausschalten. Lässt sich Heimdeck gar nicht mehr öffnen, stattdessen `HEIMDECK_DEBUG=true` setzen (Docker: `environment:`, Installationsskript: `/etc/default/heimdeck`) und neu starten.

```sh
# Docker
docker logs heimdeck --since 30m

# Installationsskript / Proxmox-LXC
sudo journalctl -u heimdeck --since "30 min ago"
```

Bei einer Fehlermeldung bitte dieses Protokoll anhängen – es enthält keine Passwörter oder API-Keys.

## Tastenkürzel

| Taste | Aktion |
|---|---|
| `/` | Suche öffnen |
| `K` | KI-Chat öffnen (wenn eine KI eingerichtet ist) |
| `E` | Bearbeitungsmodus an/aus |
| `,` | Einstellungen öffnen |
| `H` | Ausgeblendete Gruppen zeigen/verbergen |
| `N` | Zuhause/unterwegs umschalten |
| `[` / `]` | Vorheriges / nächstes Dashboard |
| `1`–`9` | Dashboard mit dieser Nummer öffnen |
| `?` | Alle Kürzel anzeigen |

Ändern unter **Einstellungen → Tastenkürzel**: auf eine Taste klicken und die neue drücken (Entf löscht ein Kürzel, Esc bricht ab), oder ganz abschalten. Kürzel wirken nicht, während du in ein Feld tippst oder ein Dialog offen ist.

## Tipps

- **Sprache**: Deutsch oder Englisch bei der Einrichtung oder später in den Einstellungen wählen. Auch Live-Daten und Fehlermeldungen werden übersetzt.
- **Hinter HTTPS**: `HEIMDECK_SECURE_COOKIE=true` setzen – siehe [Installation](installation.md#hinter-einem-reverse-proxy-https).
- **Verfügbarkeits-Übersicht**: Unten auf dem Dashboard lässt sich die Verfügbarkeit aller Dienste über 24 Stunden oder 3 Tage aufklappen, mit Ausfällen und Antwortzeiten (in den Einstellungen abschaltbar).

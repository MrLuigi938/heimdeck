# Externe Programme anbinden

Heimdeck lässt sich in beide Richtungen verbinden:

- **Von außen nach Heimdeck:** Ein Programm startet Workflows, setzt Merker, liest Werte oder schickt dir Nachrichten.
- **Von Heimdeck nach außen:** Ein Workflow ruft mit *Eine Adresse aufrufen* jedes Programm, das einen Webhook oder eine HTTP-Schnittstelle hat.

![Einstellungen, Externe Programme: Zugangsschlüssel und fertige Beispiele](../images/release-1.9.0-programs.webp)
<sub>Demo-Daten, Oberfläche auf Englisch</sub>

| Programm | nach Heimdeck | von Heimdeck |
|---|---|---|
| Home Assistant | `rest_command`, REST-Sensor | Webhook oder REST-API |
| Node-RED, n8n, Make, Zapier | HTTP-Request-Baustein | Webhook-Baustein |
| Prometheus, Grafana | liest `/api/v1/metrics` | – |
| Grafana-Alarme, Uptime Kuma, Proxmox | Webhook mit eigener Kopfzeile | – |
| Handy (Kurzbefehle, Tasker) | HTTP-Aufruf | – |
| Skripte, Cronjobs, Backups | `curl`, PowerShell | eigener kleiner Webserver |
| ESP32, Tasmota und andere Geräte | HTTP-Aufruf mit Kopfzeile | HTTP-Schnittstelle des Geräts |

MQTT spricht Heimdeck nicht selbst. Der Umweg geht über Home Assistant, ioBroker oder Node-RED.

## Zugangsschlüssel

1. *Einstellungen → Externe Programme*: Namen eintragen, z. B. „Home Assistant“, und die Rechte wählen.
2. *Schlüssel erstellen*. Der Schlüssel (`hdk_…`) wird **nur einmal** gezeigt; Heimdeck speichert ihn nicht lesbar.
3. Im anderen Programm als Kopfzeile eintragen: `Authorization: Bearer hdk_…` (oder `X-API-Key: hdk_…`).

| Recht | erlaubt |
|---|---|
| Lesen | Kacheln, Werte, Merker, Liste der Workflows |
| Workflows und Merker | Workflows starten, Merker setzen |
| Nachrichten schicken | Nachrichten über deine Kanäle |

Nimm je Programm einen eigenen Schlüssel mit so wenig Rechten wie nötig. Löschen sperrt ihn sofort. Ein Schlüssel handelt für dein Konto und sieht keine gesperrten oder ausgeblendeten Gruppen. **Knöpfe drückt er nie direkt**, das geht nur über einen Workflow, den du dafür gebaut hast. Fragt ein Knopf darin nach, kommt die Frage auch hier in Telegram. Von unterwegs nur über HTTPS benutzen, sonst ist der Schlüssel mitlesbar.

## Einen Workflow starten

Gib dem Workflow den Auslöser *ein anderes Programm ruft* (Szenen gehen auch). Seine ID steht in den Beispielen unter *Externe Programme* und in `GET /api/v1/workflows`; der Name geht ebenso.

```bash
curl -X POST "https://heimdeck.example/api/v1/workflows/ID/run" \
  -H "Authorization: Bearer hdk_…" \
  -d '{"text": "Backup fertig"}'
```

Der Text (JSON mit `text`, `message` oder `msg`, oder einfach reiner Text) steht im Baustein `{Eintrag}`. Zeitfenster und Bedingungen gelten wie immer. Die Antwort sagt, ob er gestartet ist:

```json
{"started": false, "workflow": "Meldung", "reason": "Seine Bedingungen gelten gerade nicht"}
```

## Alle Adressen

Alle beginnen mit `https://heimdeck.example/api/v1`.

| Aufruf | Recht | Wirkung |
|---|---|---|
| `GET /tiles` | Lesen | alle Kacheln: Name, Gruppe, erreichbar, Werte |
| `GET /tiles/{Name oder ID}` | Lesen | eine Kachel, dazu ihre Liste |
| `GET /metrics` | Lesen | Zahlen für Prometheus |
| `GET /flags`, `GET /flags/{Name}` | Lesen | Merker |
| `PUT /flags/{Name}` | Workflows und Merker | setzt einen Merker: `{"value": "an"}` oder reiner Text; mit `?op=add` zählt er |
| `GET /workflows` | Lesen | Workflows mit ID, letztem Lauf und ob sie startbar sind |
| `POST /workflows/{ID oder Name}/run` | Workflows und Merker | startet einen Workflow |
| `POST /notify` | Nachrichten schicken | `{"title": "…", "text": "…", "channels": ["telegram"]}`; ohne `channels` an alle |

Werte haben den Text der Kachel (`value`) und, wenn es eine Zahl ist, `number`: Größen in Byte, Leistung in W, Energie in Wh. Fehler kommen als `{"error": "…"}`: 401 heißt Schlüssel falsch, 403 Recht fehlt, 404 gibt es nicht.

## Home Assistant

**Heimdeck aus Home Assistant steuern** (`configuration.yaml`; den Schlüssel am besten in `secrets.yaml`):

```yaml
rest_command:
  heimdeck_workflow:
    url: "https://heimdeck.example/api/v1/workflows/ID/run"
    method: POST
    headers:
      Authorization: "Bearer hdk_…"
    content_type: "application/json"
    payload: '{"text": "{{ text }}"}'
```

In einer Automation dann `action: rest_command.heimdeck_workflow` mit `data: {text: "Waschmaschine fertig"}`.

**Werte aus Heimdeck als Sensor:**

```yaml
rest:
  - resource: "https://heimdeck.example/api/v1/tiles/NAS"
    headers:
      Authorization: "Bearer hdk_…"
    scan_interval: 60
    binary_sensor:
      - name: "NAS erreichbar"
        value_template: "{{ value_json.online }}"
```

**Home Assistant aus einem Workflow steuern**, auf zwei Wegen:

- **Webhook** (einfach): in Home Assistant eine Automation mit dem Auslöser *Webhook* anlegen und im Workflow `POST http://homeassistant.local:8123/api/webhook/DEINE_ID` aufrufen.
- **REST-API** (jeder Dienst): `POST http://homeassistant.local:8123/api/services/light/turn_on`, Inhalt `{"entity_id": "light.garten"}`, Kopfzeile `Authorization: Bearer …` mit einem langlebigen Zugangstoken aus deinem Home-Assistant-Profil.

Einen Zustand lesen: `GET http://homeassistant.local:8123/api/states/sensor.aussen`, *Wert aus der Antwort* `state`. Danach prüft *Wenn … dann* das Ergebnis.

## n8n, Node-RED, Make, Zapier

- **Nach Heimdeck:** Baustein *HTTP Request*, Methode `POST`, Adresse des Workflows, Kopfzeile `Authorization` mit `Bearer hdk_…`, JSON `{"text": "…"}`. Dienste im Internet (Make, Zapier, n8n Cloud) brauchen eine von außen erreichbare Adresse deines Heimdeck.
- **Von Heimdeck:** im anderen Programm einen *Webhook* (Node-RED: *http in*) anlegen und seine Adresse im Workflow aufrufen. Antwortet es mit JSON, kannst du einen Wert daraus weiterverwenden.

## Uptime Kuma, Grafana und Proxmox

- **Uptime Kuma:** Benachrichtigung *Webhook*, Adresse `…/api/v1/workflows/ID/run`, unter zusätzliche Kopfzeilen `{"Authorization": "Bearer hdk_…"}`. Heimdeck liest das Feld `msg`.
- **Grafana-Alarme:** Kontaktpunkt *Webhook*, Adresse `…/api/v1/notify`, Autorisierung *Bearer* mit dem Schlüssel. Heimdeck liest `title` und `message`.
- **Proxmox:** Benachrichtigungsziel *Webhook* mit der Kopfzeile und dem Inhalt `{"title": "…", "text": "…"}`.

Kann ein Programm keine Kopfzeile schicken, nimm eine **Webhook-Kachel**: Bei ihr steckt der Schlüssel in der Adresse, und der Auslöser *eine Meldung an eine Webhook-Kachel kommt* startet den Workflow.

## Prometheus und Grafana

```yaml
scrape_configs:
  - job_name: heimdeck
    scrape_interval: 60s
    scheme: https
    metrics_path: /api/v1/metrics
    authorization:
      credentials: "hdk_…"
    static_configs:
      - targets: ["heimdeck.example"]
```

Es gibt `heimdeck_up`, `heimdeck_public_up` und `heimdeck_value{tile="NAS",value="CPU"}`.

## Handy

- **iPhone, Kurzbefehle:** *Inhalte von URL abrufen*, Methode `PUT`, Adresse `…/api/v1/flags/Zuhause`, Kopfzeile `Authorization`, JSON `value` = `ja`. Mit einer Automation „Wenn ich ankomme“ weiß Heimdeck, ob du zuhause bist.
- **Android, Tasker:** Aktion *HTTP Request* mit denselben Angaben.

## Skripte

```bash
# Backup mit Rückmeldung
if restic backup /daten; then t="Backup fertig"; else t="Backup FEHLGESCHLAGEN"; fi
curl -s "https://heimdeck.example/api/v1/notify" -H "Authorization: Bearer hdk_…" --json "{\"title\": \"NAS\", \"text\": \"$t\"}"
```

```powershell
$h = @{ Authorization = "Bearer hdk_…" }
Invoke-RestMethod "https://heimdeck.example/api/v1/notify" -Method Post -Headers $h -ContentType "application/json; charset=utf-8" -Body '{"title": "PC", "text": "Fertig"}'
```

## Zum Ausprobieren: Zuhause und Urlaub

1. Das Handy setzt beim Ankommen und Gehen den Merker *Zuhause* auf `ja` oder `nein`.
2. Ein Workflow mit dem Auslöser *Merker · Zuhause ist nein* und der Bedingung *es ist dunkel* ruft Home Assistant auf und schaltet das Licht aus.
3. Meldungen in anderen Workflows bekommen die Bedingung *Merker · Urlaub ist nicht an*.

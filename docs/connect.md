# Connecting other programs

Heimdeck connects in both directions:

- **From outside to Heimdeck:** a program starts workflows, sets flags, reads values or sends you messages.
- **From Heimdeck to the outside:** with *Call an address* a workflow reaches any program that has a webhook or an HTTP API.

![Settings, Other programs: access keys and ready examples](images/release-1.9.0-programs.webp)
<sub>Demo data</sub>

| Program | to Heimdeck | from Heimdeck |
|---|---|---|
| Home Assistant | `rest_command`, REST sensor | webhook or REST API |
| Node-RED, n8n, Make, Zapier | HTTP request node | webhook node |
| Prometheus, Grafana | reads `/api/v1/metrics` | – |
| Grafana alerts, Uptime Kuma, Proxmox | webhook with a header of its own | – |
| Phone (Shortcuts, Tasker) | HTTP call | – |
| Scripts, cron jobs, backups | `curl`, PowerShell | a small web server of yours |
| ESP32, Tasmota and other devices | HTTP call with a header | the device's HTTP API |

Heimdeck does not speak MQTT itself. Go through Home Assistant, ioBroker or Node-RED.

## Access keys

1. *Settings → Other programs*: enter a name, e.g. “Home Assistant”, and choose the rights.
2. *Create key*. The key (`hdk_…`) is shown **only once**; Heimdeck does not store it in readable form.
3. Enter it in the other program as a header: `Authorization: Bearer hdk_…` (or `X-API-Key: hdk_…`).

| Right | allows |
|---|---|
| Read | tiles, values, flags, the list of workflows |
| Workflows and flags | start workflows, set flags |
| Send messages | messages over your channels |

Give each program its own key with as few rights as it needs. Deleting a key locks it out at once. A key acts for your account and sees no locked or hidden groups. **It never presses buttons directly** – only through a workflow you built for it. If a button in it asks first, the question comes to Telegram here, too. From outside your home use HTTPS only, or the key can be read along the way.

## Starting a workflow

Give the workflow the trigger *another program calls* (scenes work as well). Its ID is in the examples under *Other programs* and in `GET /api/v1/workflows`; its name works, too.

```bash
curl -X POST "https://heimdeck.example/api/v1/workflows/ID/run" \
  -H "Authorization: Bearer hdk_…" \
  -d '{"text": "Backup done"}'
```

The text (JSON with `text`, `message` or `msg`, or just plain text) is in the building block `{entry}`. Time window and conditions count as always. The answer says whether it started:

```json
{"started": false, "workflow": "Message", "reason": "Its conditions do not hold right now"}
```

## All addresses

All of them start with `https://heimdeck.example/api/v1`.

| Call | Right | Effect |
|---|---|---|
| `GET /tiles` | Read | all tiles: name, group, reachable, values |
| `GET /tiles/{name or ID}` | Read | one tile, with its list |
| `GET /metrics` | Read | numbers for Prometheus |
| `GET /flags`, `GET /flags/{name}` | Read | flags |
| `PUT /flags/{name}` | Workflows and flags | sets a flag: `{"value": "on"}` or plain text; with `?op=add` it counts |
| `GET /workflows` | Read | workflows with ID, last run and whether they can be started |
| `POST /workflows/{ID or name}/run` | Workflows and flags | starts a workflow |
| `POST /notify` | Send messages | `{"title": "…", "text": "…", "channels": ["telegram"]}`; without `channels` to all |

Values carry the tile's text (`value`) and, if it is a number, `number`: sizes in bytes, power in W, energy in Wh. Errors come as `{"error": "…"}`: 401 means a wrong key, 403 a missing right, 404 not found.

## Home Assistant

**Control Heimdeck from Home Assistant** (`configuration.yaml`; the key is best kept in `secrets.yaml`):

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

Then, in an automation, `action: rest_command.heimdeck_workflow` with `data: {text: "Washing done"}`.

**Values from Heimdeck as a sensor:**

```yaml
rest:
  - resource: "https://heimdeck.example/api/v1/tiles/NAS"
    headers:
      Authorization: "Bearer hdk_…"
    scan_interval: 60
    binary_sensor:
      - name: "NAS reachable"
        value_template: "{{ value_json.online }}"
```

**Control Home Assistant from a workflow**, in two ways:

- **Webhook** (simple): create an automation with the trigger *Webhook* in Home Assistant and call `POST http://homeassistant.local:8123/api/webhook/YOUR_ID` in the workflow.
- **REST API** (any service): `POST http://homeassistant.local:8123/api/services/light/turn_on`, body `{"entity_id": "light.garden"}`, header `Authorization: Bearer …` with a long-lived access token from your Home Assistant profile.

Reading a state: `GET http://homeassistant.local:8123/api/states/sensor.outside`, *Value from the answer* `state`. *If … then* checks the result afterwards.

## n8n, Node-RED, Make, Zapier

- **To Heimdeck:** an *HTTP Request* node, method `POST`, the workflow's address, header `Authorization` with `Bearer hdk_…`, JSON `{"text": "…"}`. Services on the internet (Make, Zapier, n8n Cloud) need an address of your Heimdeck that is reachable from outside.
- **From Heimdeck:** create a *webhook* (Node-RED: *http in*) in the other program and call its address in the workflow. If it answers with JSON, you can use a value from it.

## Uptime Kuma, Grafana and Proxmox

- **Uptime Kuma:** notification *Webhook*, address `…/api/v1/workflows/ID/run`, under additional headers `{"Authorization": "Bearer hdk_…"}`. Heimdeck reads the field `msg`.
- **Grafana alerts:** contact point *Webhook*, address `…/api/v1/notify`, authorization *Bearer* with the key. Heimdeck reads `title` and `message`.
- **Proxmox:** notification target *Webhook* with the header and the body `{"title": "…", "text": "…"}`.

If a program cannot send a header, use a **webhook tile**: there the key is part of the address, and the trigger *a message arrives at a webhook tile* starts the workflow.

## Prometheus and Grafana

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

There are `heimdeck_up`, `heimdeck_public_up` and `heimdeck_value{tile="NAS",value="CPU"}`.

## Phone

- **iPhone, Shortcuts:** *Get Contents of URL*, method `PUT`, address `…/api/v1/flags/Home`, header `Authorization`, JSON `value` = `yes`. With an automation “When I arrive” Heimdeck knows whether you are home.
- **Android, Tasker:** action *HTTP Request* with the same values.

## Scripts

```bash
# A backup that reports back
if restic backup /data; then t="Backup done"; else t="Backup FAILED"; fi
curl -s "https://heimdeck.example/api/v1/notify" -H "Authorization: Bearer hdk_…" --json "{\"title\": \"NAS\", \"text\": \"$t\"}"
```

```powershell
$h = @{ Authorization = "Bearer hdk_…" }
Invoke-RestMethod "https://heimdeck.example/api/v1/notify" -Method Post -Headers $h -ContentType "application/json; charset=utf-8" -Body '{"title": "PC", "text": "Done"}'
```

## To try out: home and holiday

1. The phone sets the flag *Home* to `yes` or `no` when you arrive and leave.
2. A workflow with the trigger *Flags · Home is no* and the condition *it is dark* calls Home Assistant and turns off the lights.
3. Messages in other workflows get the condition *Flags · Holiday is not on*.

# Custom API tile

The custom API tile turns any web service that answers with JSON into a tile on your dashboard – without a dedicated integration. You tell Heimdeck *where* to ask and *which parts of the answer* to show; Heimdeck does the asking, formatting and coloring.

This page explains how it works, walks through building a tile from scratch and lists every option.

- [How it works](#how-it-works)
- [Before you start](#before-you-start)
- [Building a tile, step by step](#building-a-tile-step-by-step)
- [Paths: finding a value in the answer](#paths-finding-a-value-in-the-answer)
- [Values: format, unit and color](#values-format-unit-and-color)
- [List](#list)
- [Buttons](#buttons)
- [Search](#search)
- [Complete examples](#complete-examples)
- [Good to know](#good-to-know)
- [When something doesn't work](#when-something-doesnt-work)

## How it works

```
 Heimdeck server ──── request ────▶ your service (e.g. /api/status)
        ▲                                   │
        │◀──────── JSON answer ─────────────┘
        │
  picks out the values you named, formats and colors them
        │
        ▼
   the tile on your dashboard
```

1. While a dashboard with the tile is open, the **Heimdeck server** (not your browser) sends a request to the service about every 15 seconds.
2. The service answers with JSON – a text like `{"cpu": 0.42, "disk": {"used": 550000000000}}`.
3. For every line you wrote under **Values**, Heimdeck follows a **path** into that answer (`disk.used`), formats the number (`512.2 GB`) and, if you asked for it, colors it green, yellow or red.
4. Optionally it shows a **list** (e.g. one row per device), **buttons** that send a request to the service, and makes the service part of the global **search**.

Nothing is installed on the service's side. All it needs is an address that returns JSON.

## Before you start

You need:

- **The address of the JSON endpoint.** Most services document it as their "API", e.g. `http://192.168.1.10:8080/api/status`. Open it in your browser: if you see text with `{` and `"`, that's JSON and you're right.
- **How to sign in, if the service needs it.** Usually an API key or token (sent as a header like `X-Api-Key: …` or `Authorization: Bearer …`), sometimes a user name and password.
- **The server must be able to reach it.** The request comes from the machine Heimdeck runs on (in Docker: from the container), not from your browser. `localhost` there means the Heimdeck container itself.

## Building a tile, step by step

As a running example, take a service whose answer at `http://192.168.1.20:9000/api/status` looks like this:

```json
{
  "version": "2.4.1",
  "uptime": 93784,
  "cpu": 0.42,
  "disk": { "used": 550000000000, "total": 2000000000000 },
  "devices": [
    { "name": "NAS", "online": true,  "ip": "192.168.1.30", "load": 0.31 },
    { "name": "Pi",  "online": false, "ip": "192.168.1.31", "load": 0 }
  ]
}
```

### 1. Create the tile and set the address

Add a tile, choose **Custom API** as the service and enter the service's address as the tile's URL: `http://192.168.1.20:9000`.

Under **Request**, enter the path of the endpoint: `/api/status`. The two are joined to `http://192.168.1.20:9000/api/status`.

- Leave **Request** empty to ask the tile's address itself.
- Enter a full URL (`https://…`) under **Request** if the data lives at a different address than the one the tile links to.

**Method** is `GET` for almost every status endpoint. Choose `POST` only if the service's documentation says so; then you can send a **Body** (JSON) along.

### 2. Sign in, if needed

- **Headers**: one per line, written as `Name: value`, e.g. `X-Api-Key: 3f9a…` or `Authorization: Bearer eyJ…`.
- **Username / Password**: for services that use HTTP basic authentication.

Headers and the password are stored encrypted.

### 3. Save once and look at the answer

Save the tile **without values, list or buttons**. Instead of numbers, the tile then shows the beginning of the answer it got:

```
Response: {"cpu":0.42,"devices":[{"ip":"192.168.1.30","load":0.31,"name":"NAS","online":true}, …
```

This tells you three things at once: the address works, the sign-in works, and what the answer looks like. If you see an error instead, see [When something doesn't work](#when-something-doesnt-work).

### 4. Add values

Under **Values**, write one line per value in the form

```
Label = path | format
```

For the example:

```
CPU    = cpu | ratio
Disk   = disk.used | bytes
Uptime = uptime | duration
```

The tile now shows **CPU 42 %**, **Disk 512.2 GB** and **Uptime 26:03 h**. The label is free text; the path says where the value is in the answer; the format says how to show it. Details in [Values](#values-format-unit-and-color).

Start with two or three values – a tile is easier to read than a table. Lines starting with `#` are ignored, so you can comment things out.

### 5. Add color (optional)

Append conditions to a line to color the value:

```
CPU = cpu | ratio ok<0.7 warn>=0.7 bad>=0.9
```

Note that the comparison uses the **raw value from the answer** (here 0–1), not the formatted one (42 %).

### 6. Add a list (optional)

To show one row per device, set **List** to the path of the array and describe a row under **List entry**:

```
List:        devices
List entry:  title    = name
             subtitle = ip
             badge    = online | bool
```

### 7. Add buttons (optional)

```
Buttons:  Restart = POST /api/restart
```

Heimdeck asks for confirmation before it sends the request.

Done. The full configuration of this example is in [Complete examples](#complete-examples).

## Paths: finding a value in the answer

A path describes the way from the top of the answer to one value. Take this answer:

```json
{
  "data": {
    "temp": 21.4,
    "items": [
      { "name": "a", "state": "up",   "size": 10 },
      { "name": "b", "state": "down", "size": 30 },
      { "name": "c", "state": "down", "size": 5 }
    ]
  },
  "tags": ["x", "y"]
}
```

| Path | Result | What it does |
|---|---|---|
| `data.temp` | `21.4` | a dot steps into an object |
| `data.items[0].name` | `a` | `[n]` picks element n of a list, counted from 0 |
| `data.items.1.name` | `b` | the same, written with a dot |
| `data.items[-1].name` | `c` | negative numbers count from the end: `-1` is the last |
| `data.items.#` | `3` | `#` counts the elements (of a list, an object, or the characters of a text) |
| `data.items[state=down]` | the elements b and c | a filter keeps only matching elements |
| `data.items[state=down].#` | `2` | filter and count: "how many are down?" |
| `data.items[size>8].#` | `2` | filters also compare numbers |
| `data.items[state!=down][0].name` | `a` | filter, then pick |
| `data.items.name` | `a, b, c` | a field name on a list collects it from every element |
| `tags` | `x, y` | a list of texts or numbers is shown separated by commas |
| `.` | the whole answer | useful if the service answers with plain text, e.g. a version number |

**Filters** support `=`, `!=`, `>`, `<`, `>=`, `<=`. Numbers are compared as numbers, everything else as text (upper and lower case don't matter). Quotes around the value are optional: `[state="down"]`. An element that lacks the field counts as `!=` anything.

**Several paths in one value**: join them with `+`, and put fixed text in quotes. They are shown separated by `·`:

```
Version = version + " (stable)"
```

## Values: format, unit and color

Everything after the `|` is optional and is read in this order: **format**, then **unit**, then **colors**.

```
Temperature = data.temp | number:1 °C warn>25 bad>30
              └─ path ─┘  └format┘ └unit┘ └─ colors ─┘
```

### Formats

| Format | Input | Shown as | Example |
|---|---|---|---|
| *(none)* | anything | as it comes; whole numbers with thousands separators | `1,269` |
| `text` | anything | unchanged | `up` |
| `number` | number | the number; `number:2` with 2 decimals | `21.46` |
| `bytes` | number of bytes | B, KB, MB, GB, TB (steps of 1024) | `512.2 GB` |
| `percent` | number that **already is** 0–100 | number with % | `98.66 %` with `percent:2` |
| `ratio` | number between 0 and 1 | multiplied by 100, with % | `0.42` → `42 %` |
| `duration` | seconds | short duration: `45 s`, `12 min`, `26:03 h`, `3 d 4 h` | `93784` → `26:03 h` |
| `date` | date | weekday and date | ISO text (`2026-12-08T06:29:51Z`), `2026-12-08 06:29:51`, `2026-12-08` or a Unix timestamp in seconds or milliseconds |
| `since` | date | time passed since then | `5 min ago` |
| `bool` | true/false, or a number (0 = no) | Yes / No | `Yes` |

`:decimals` works with `number`, `percent` and `ratio`. If a value can't be read in the chosen format (e.g. `bytes` on a text), it is shown as it comes.

**`percent` or `ratio`?** Look at the raw answer: `0.42` needs `ratio`, `42` needs `percent`.

### Unit

Any words after the format are appended: `number:1 °C`, `number req/s`.

### Colors

A color condition is `ok`, `warn` or `bad`, directly followed by a comparison and a value, without spaces:

| Condition | Means |
|---|---|
| `ok=up` | green if the value is `up` |
| `bad=down` | red if the value is `down` |
| `warn>80` | yellow if greater than 80 |
| `bad<10` | red if less than 10 |
| `ok>=99` | green if 99 or more |
| `bad!=0` | red if anything but 0 |

Rules:

- The comparison uses the **raw value** from the answer, before formatting. For a `ratio`, compare with 0–1 (`warn>0.8`); for `bytes`, with bytes.
- Numbers are compared as numbers; texts only with `=` and `!=` (upper and lower case don't matter).
- **All conditions are checked from left to right; the last one that matches wins.** So list them from good to bad. With `ok>=99 warn<99 bad<95`: 99.5 is green, 97 yellow, 90 red (it matches `warn<99` *and* `bad<95` – the later one wins).
- If no condition matches, the value has no color.
- With several paths joined by `+`, only the first one is compared.

## List

A list shows up to **8 rows**, one per element of an array in the answer.

- **List** is the path to the array, e.g. `devices` or `data.items[state=down]` (filters work here too).
- If the path points to an **object whose entries are objects** (e.g. `{"nas": {...}, "pi": {...}}`), each entry becomes a row; its key is available as the field `key`.
- **List entry** describes one row, one field per line. The paths are **relative to the element**, not to the whole answer:

| Field | Shows | Example |
|---|---|---|
| `title` | main text of the row | `title = name` |
| `subtitle` | smaller text below | `subtitle = ip + " · " + model` |
| `badge` | short label on the right | `badge = size \| bytes` |
| `progress` | a bar; the value as 0–100, or 0–1 with `\| ratio` | `progress = load \| ratio` |
| `url` | makes the row a link; a full URL or a path below the tile's address | `url = link` |
| `image` | a small picture (full URL) | `image = cover` |

`title`, `subtitle` and `badge` accept formats like values (`badge = size | bytes`). Colors are not shown in lists. Without `title`, Heimdeck tries the fields `name` and `title`; if neither exists, the row shows the raw element.

## Buttons

One button per line:

```
Label = METHOD path [JSON body]
```

```
Restart   = POST /api/restart
Pause     = PUT /api/state {"paused": true}
Clear log = DELETE /api/log
```

- Methods: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`. Without a method, `POST` is used.
- The path works like **Request**: relative to the tile's address, or a full URL.
- Everything after the path is sent as a JSON body.
- The same headers and sign-in as for the tile are used.
- Heimdeck always asks for confirmation before it sends the request.

Keep in mind: everyone who can use the dashboard can press the buttons.

## Search

The tile can take part in the global search:

- **Search**: the path to ask, with `{q}` where the search term goes, e.g. `/api/search?q={q}`.
- **Search: list**: the path to the array of hits in that answer, e.g. `results`.

Both are needed. The hits are shown with the same **List entry** fields as the list, so give them a `title` (and a `url` if a hit should open something).

## Complete examples

### A device API

For the answer from the [step-by-step guide](#building-a-tile-step-by-step):

```
URL:         http://192.168.1.20:9000
Request:     /api/status
Headers:     X-Api-Key: 3f9a…
Values:
  CPU     = cpu | ratio ok<0.7 warn>=0.7 bad>=0.9
  Disk    = disk.used | bytes
  Offline = devices[online=false].# | number ok=0 bad>0
List:        devices
List entry:  title    = name
             subtitle = ip
             badge    = online | bool
             progress = load | ratio
Buttons:     Restart = POST /api/restart
```

### A monitoring summary

Many monitoring and uptime services publish a summary like this:

```json
{
  "totals": { "sample_count": 1269, "success_percent": 98.66 },
  "sites": [
    { "name": "example.org", "state": "available",   "checked_at": "2026-12-08T06:29:51Z" },
    { "name": "example.net", "state": "unavailable", "checked_at": "2026-12-08T06:29:40Z" }
  ]
}
```

```
Values:
  Availability (24 h) = totals.success_percent | percent:2 ok>=99 warn<99 bad<95
  Checks (24 h)       = totals.sample_count | number bad<1
  Down                = sites[state!=available].# | number ok=0 bad>0
List:        sites
List entry:  title    = name
             subtitle = checked_at | since
             badge    = state
```

- `success_percent` already is 0–100, so it is `percent`, not `ratio`.
- *Checks* is there on purpose: if no check ran in the window, the percentage alone could look like 0 % or 100 %. With `bad<1` an empty window is red.
- *Down* counts every site whose state is anything but `available` – including states you didn't think of.

### A plain-text answer

Some endpoints answer with plain text instead of JSON, e.g. `/version` → `2.4.1`. Use `.` as the path:

```
Request:  /version
Values:   Version = .
```

## Good to know

- **Missing values show "–".** If a path doesn't exist in the answer or its value is `null`, the tile shows "–" with no color. A missing value never looks fine.
- **The status dot is Heimdeck's own check.** The dot on the tile says whether Heimdeck can reach the tile's address right now. The values come from the service and may describe something else – an availability over the last 24 hours, for example. Both can be true at the same time.
- **How often it asks.** While a dashboard with the tile is open, about every 15 seconds; several open dashboards share one answer. Don't point the tile at an endpoint that is slow to compute or strictly rate-limited.
- **Answers up to 5 MB** are read. Ask for a small summary endpoint rather than a full export.
- **Only status 200–299 counts as an answer.** Anything else is shown as an error with the status code.
- **External accounts** only reach addresses on the internet, not the home network, the same as all their tiles (see [usage](usage.md)).

## When something doesn't work

| What you see | Likely cause |
|---|---|
| An error with **401** or **403** | Sign-in missing or wrong: check the header name and the key. |
| An error with **404** | Wrong path under **Request**, or the tile's URL already contains part of it. |
| A connection error / timeout | The Heimdeck server can't reach the address. In Docker, `localhost` is the container itself – use the host's IP. |
| **Response: …** instead of values | Nothing configured yet, or every line was ignored. That's the starting point for writing paths. |
| **Line without "="** | A line under **Values** is missing the `=` between label and path. |
| A value shows **–** | The path doesn't match the answer. Compare it letter by letter with the **Response** preview (paths are case-sensitive), or remove the line to see the raw answer again. |
| **"…" is not a list** | The path under **List** points to a single value, not an array. |
| A percentage shows **4200 %** or **0 %** | `ratio` and `percent` mixed up – see [Formats](#formats). |
| A color never appears | The condition compares the formatted value instead of the raw one, or a space sneaked in (`warn > 80` instead of `warn>80`). |

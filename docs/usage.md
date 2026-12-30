# Usage

[← Back to the README](../README.md) · [Deutsch](de/benutzung.md)

- [First start](#first-start)
- [Moving from Heimdall](#moving-from-heimdall)
- [Dashboards and groups](#dashboards-and-groups)
- [Several users](#several-users)
- [Jumping to a group](#jumping-to-a-group)
- [Opening the app on phones](#opening-the-app-on-phones)
- [Home or away](#home-or-away)
- [Search](#search)
- [AI chat](#ai-chat)
- [Notifications](#notifications)
- [Automations](#automations)
- [Docker labels](#docker-labels)
- [Icons](#icons)
- [Background pictures](#background-pictures)
- [Backup](#backup)
- [Forgot your password?](#forgot-your-password)
- [Tips](#tips)

## First start

![Choosing a background in the welcome](images/welcome-background.webp)

After creating the first login (and for every new account) a short welcome shows what Heimdeck does, lets you pick one of Heimdeck's backgrounds and explains the ways to get services onto the dashboard. At the end a short **tour** lights up search, edit mode, the groups and the settings one after the other – it can be skipped and taken again any time under *Settings → Info → Short tour of Heimdeck*.

## Moving from Heimdall

1. In Heimdall: Settings → **Export** – this downloads `HeimdallExport.json`.
2. In Heimdeck: click **Import from Heimdall** on the start page (or Settings → Account and backup → Import) and choose the file.

Tags become groups; tiles without a tag go to the group “Heimdall”. Services Heimdeck knows (Sonarr, Radarr, Jellyfin, Nextcloud, AdGuard, Proxmox …) are imported as live tiles – including API key, user and password from Heimdall, with the “Override URL” as the internal address.

## Dashboards and groups

- **Multiple dashboards**, e.g. “Home” and “Work”: switch next to the title at the top. Each dashboard can have its own background image and theme. Every browser remembers the last one used; `?board=<id>` links to a specific one.
- **Groups** sort your tiles. The tile size (automatic, uniform or compact as an icon square) can be set for all groups or per group (edit group → Display). With the display **Free grid** (per group) you place the tiles yourself: in edit mode (the pencil) a 12-column grid appears under the group, tiles can be dragged anywhere and made wider, narrower, taller or shorter with the bottom-right corner (double-clicking the corner fits the height to the content, the arrow keys resize as well). A tile only one column wide is shown as an icon, so large live tiles and small icons can share a group. Gaps stay where you leave them; a tile dropped onto another pushes that one down. On phones the tiles follow the arrangement in reading order and take the height their content needs: live tiles of 4 or more columns use the whole width, narrower ones half of it, and plain links become icons that fill rows together – nothing is cut off and no tile stays half empty. The arrangement on larger screens is not changed by this. Moving and resizing only works on a larger screen.
- **Arranging the page freely**: in edit mode (the pencil), **Arrange page** turns the whole page into a 12-column grid. Title, dashboard switch, greeting, search, the buttons, the settings and every group become parts you drag anywhere and resize by the bottom-right corner (with the keyboard: the arrow keys move, with Shift they resize). The size sets the look: one column wide the search is an icon that opens the search window, normally a field, and from five rows high a tall sidebar with the field on top and the hits below – with nothing typed it lists your recent searches and the groups to jump to; the sidebar stays in view while you scroll. The search field takes the block's whole width and gets taller with more rows; the dashboard switch and the buttons grow and shrink with their block too (taller than wide, the buttons stand in a column). The settings button sits with the other buttons; its ⇥ while arranging makes it a block of its own (from two columns wide it shows its name), ⇤ puts it back. Groups can be moved and resized in width and height too, e.g. two or three groups side by side. A group grows with its tiles, so nothing is cut off. A height you set yourself is the least it takes: nothing on the page scrolls by itself, so the mouse wheel always scrolls the page (while arranging, ↕ shows a group whose tiles need more room; double-clicking the corner fits the height to the tiles). While arranging, a block stays exactly where you put it – also in the middle of the page; what stood below its old place, or was pushed aside, moves up again, while gaps you left stay. Dragging a block to the top or bottom edge of the window scrolls the page along. A group with a free grid that is narrow on the page lays its tiles out like on a phone instead of squeezing them. Arranging starts with **Only this one**, so the other dashboards stay as they are; under the three dots you switch to **All dashboards**. **Only this one** gives a dashboard its own, **Use for all** makes it the layout for all. **Reset** goes back to automatic, **Cancel** (or Esc) drops the changes. Large screens and tablets (up to 1100 pixels wide) each have their own layout – until the tablet has one, it uses the large one. Phones stay automatic, but the groups follow the order of the layout.

  ![Free layout: the search as a tall sidebar on the left, the groups next to it](images/free-layout-sidebar.webp)
  ![Arranging the page: every part can be dragged and resized](images/free-layout-arrange.webp)
- **Info blocks** on the freely arranged page: while arranging, **+ Block** puts a block on the page – a **clock** (digital with thin, bold, mono or glowing digits, analog or as a word clock; with seconds, the date, the greeting and a second time zone), the **weather** with the next hours as a curve with rain bars, the coming days and one sentence like “Rain from about 15:30” (for a place of its own – a name or coordinates, °C or °F, straight from Open-Meteo without an account – or from a weather tile; with *Mood* the sky behind it follows the weather and the time of day), the **status** (“All good” or which services are down – a click jumps to the group), the next **dates** from a calendar tile, a **text** (heading, note, sticky note or quote, simple Markdown) a **countdown** (days until a date, also every year, with a bar from a start date) or the **jump bar** with the groups of the page (see [Jumping to a group](#jumping-to-a-group)). Like the search, the size decides what a block shows: one row high only the main value, wider and taller the curve and the days. The content grows and shrinks with the block and never reaches past it. The sliders on a block set its options and look (card, glass or none, font size, alignment, own accent colour), the cross removes it. Title, dashboard switch, greeting, search and the buttons can be hidden with the crossed-out eye and brought back under **Hidden**; the settings always stay. A new block goes into a gap it fits in, otherwise below everything, and moves no other block; the page scrolls to it. Blocks stay where you put them, gaps included; when a block moves away, is hidden or gets smaller, what rested on it follows up. Dragging a block onto its neighbour swaps the two. A hidden part comes back to its old place. Text on a background picture without a card follows how bright the picture is, so it stays readable in every theme. On phones the blocks come one below the other above the groups; *Show on phones* in a block's settings leaves one out there (e.g. a large heading).

  ![Info blocks: clock, weather, status, countdown and a note next to the groups](images/info-blocks.webp)
- **New blocks:** system values (CPU, memory, storage as rings), photo frame (your own pictures or an album from Immich or PhotoPrism) and heatmap (a recorded value by weekday and hour).

  ![A freely arranged page with moving light: weather, system values, photo frame, heatmap and a chart above the groups](images/release-1.9.0-page.webp)
  <sub>Demo data</sub>
- **Templates and sharing:** while arranging, **Templates** applies a ready-made page. There you can also save the layout as a file and load one – without tiles, texts, places or pictures. **↶ ↷** (Ctrl+Z, Ctrl+Y) takes steps back.
- **Wall tablet:** Settings → This device turns this one browser into a wall screen: keep the screen on (https or localhost only), night mode with a dimmed clock, darkening, and a screen saver with clock, weather and pictures.

- **Charts**: tiles such as Hivornet, Proxmox and Speedtest Tracker show charts that Heimdeck draws itself – no Grafana needed. Hover or tap for the values; *Choose live data* in the tile editor can hide them. On a freely arranged page **+ Block → Chart** shows one of them as large as you like. Numbers of your own (temperatures, power, counters …) go to a **Data source** tile: scripts, Home Assistant, Node-RED or Telegraf send them to its address, and it shows the newest values and a chart. And any number of any tile can get a history: in the tile editor under *Choose live data*, the chart symbol next to a value makes Heimdeck record it every five minutes (kept 90 days) and show the last 24 hours as a chart – also for services that keep no history themselves.

  ![Charts on a free page: attacks from Hivornet, top countries and values of a data source](images/charts-page.webp)

- **Hidden groups** are only shown after clicking the eye (for the current session). **Protected groups** need their own password; if you forget it, your login password unlocks them too, so they can still be deleted or get a new password.
- **Online status**: by default only the local address of a tile is checked. Turn on *Check the public address too* in the tile editor, or for all tiles under *Settings → Network and Docker*.
- **Link-only tiles**: every tile can be a plain link and still shows whether the service is reachable. The status check can be turned off per tile.
- **Choosing live data**: in the tile editor, open **Choose live data** below “Show live data on the tile”. Heimdeck asks the service once and lists every value it delivers plus the list, notes and buttons – untick what you don't need. Values a later version adds show up on their own; for the FRITZ!Box you also choose which sections are loaded at all.

## Several users

![User management with invitations, external accounts and SSO](images/users.webp)
<sub>Demo data</sub>

Everyone gets their own account with their own dashboards, settings and notifications. Nobody sees the dashboards of the others – not even the admin – unless they are shared.

- **Adding people** (*Settings → Users*, admins only): **Create invitation link** gives a link that works once and for 7 days; the person chooses their own name and password. Or add the account yourself with **Add a user yourself**.
- **Roles**: *Admin* manages the users and the settings for everyone (network, Docker, Proxmox discovery, updates, debug mode); *User* has their own dashboards and settings. Only admins can add Docker and System tiles.
- **Main admin**: the account from the setup (or the one from before 1.4). Only it can change its own role, password and lock – other admins cannot demote, disable, delete it or reset its password.
- **External accounts** (*External*, also with the invitation): for people outside your home. Their tiles only reach addresses on the internet – no addresses in the home network, no `localhost`, not even through a custom API tile; status checks, icons and notifications follow the same rule. Dashboards you share with them still work.
- **Disabled accounts** can no longer log in; their dashboards stay.

### Sharing dashboards

*Settings → Dashboards → Share with …*: the other person sees a request on their dashboard and has to **accept** it. The dashboard then shows up in their dashboard menu under *Shared with you*.

- The dashboard comes with your **free arrangement and its info blocks** (weather, notes, clock …). Blocks that show a tile of another dashboard stay out.
- Before sharing – and later with **Areas …** next to the person – you choose **what that person sees**: switch off groups or blocks they should not have. What is off is not sent at all, not even to their search or AI. New groups and blocks are visible at first.
- Shared dashboards are **view only**: nothing can be moved, edited or deleted, and the settings of the tiles (keys, addresses for the backend) are never sent.
- **Buttons** (switching lights, pausing downloads …) are off and can be allowed per share.
- Outage alerts only go to the owner of a tile.
- Either side can end a share at any time.

### Sharing single groups

![Sharing two groups of a dashboard](images/share-groups.webp)
<sub>Demo data</sub>

*Settings → Dashboards → Share groups …* shares only some groups of a dashboard – the rest stays private. Tick the groups, choose the person and whether they may use buttons, then *Share*. After they accept, the groups show up in their dashboard menu under *Shared groups*, with the same rules as a shared dashboard (view only, no settings sent). Groups added later are not shared on their own; ending works per group from either side.

### Login with SSO (OpenID Connect)

![Login page with the SSO button](images/login-sso.webp)

Admins set it up under *Settings → Users → Login with SSO*. It works with Authentik, Authelia, Keycloak, Pocket ID, Zitadel and other OpenID Connect providers.

1. At the provider, create an application / OAuth2-OpenID provider for Heimdeck: client type *confidential*, the **redirect URI** Heimdeck shows (e.g. `https://heimdeck.example.com/api/oidc/callback`), scopes `openid profile email` (plus `groups` where the provider has it).
2. In Heimdeck enter the **issuer address**, **client ID** and **client secret**, a name for the button, tick *Turn on login with SSO* and save – Heimdeck checks right away that it reaches the provider.
3. Options: create **new accounts** on the first login, let **only one group** in, and an **admin group** whose members are admins (the main admin always stays admin).
4. Existing accounts are never matched by name: everyone links their account once under *Account and backup → Link with …*.
5. With **Log in only through SSO**, only the main admin can still use a password – as a way back in if the provider is down.

**Authentik**: Applications → *Create with provider* → OAuth2/OpenID Provider. Choose a **signing key** (e.g. *authentik Self-signed Certificate*) – without one Authentik signs with the client secret, which Heimdeck does not accept. The issuer is shown in the provider as *OpenID Configuration Issuer*, e.g. `https://auth.example.com/application/o/heimdeck/`. Groups come with the `profile` scope. Keep *Subject mode* on *hashed user ID*.

If the login fails, the login page says why in short and Heimdeck's log has the details (e.g. a wrong redirect URI, no signing key, clocks out of sync).

## Jumping to a group

On long dashboards: type the name of a group into the search and press Enter, or open the search window – *Jump to* lists all groups. On phones a round button at the bottom right opens the list of groups (*Settings → General* turns it off). An optional **jump bar** below the search (*Settings → General*, off by default) stays at the top while scrolling and marks the group you are in. On a freely arranged page the bar is a block: while arranging, **+ Block → Jump bar**, then drag it into place, e.g. below the search. With *Jump bar* ticked in the settings the block stays at the top while scrolling, as wide as its place on the page; without the tick it scrolls along. While arranging it always stays in its place; on phones the round button takes its part.

## Opening the app on phones

In the tile editor under *More options → Open the app on phones*, a tile can open the service's app instead of the website:

- **Android**: enter the app's package name – it is in the Play Store address after `id=` (pasting the whole address works too). Suggestions for known apps appear while typing; *Test* on the phone shows right away whether it works. Android only lets websites open apps that allow it – many apps don't, then the tile simply keeps opening the website.
- **iPhone / iPad**: an app's own link (e.g. `homeassistant://`), or a Shortcut: create one with the action *Open App* in the Shortcuts app, give it exactly the tile's name and use *Shortcut* in the editor.

## Themes

*Settings → Appearance → Theme* changes the look with one click, without touching the layout:

- **Classic**: Heimdeck Dark and Light (or automatically like the system), Nord, Mocha, Retro Warm, Vampire and Sand – colour palettes for every taste.
- **Playful**: Terminal (green on black), Neon City (cut corners, neon yellow and cyan), Luna 2001 (every tile a window with a blue title bar), Aero Glass (frosted glass frames), Grim Hunter (dark fantasy with brass frames), Guild Hall (gold frames, progress as experience bars), Studio (a light desktop: every tile a window with three coloured lights) and Fluid Glass (very round, see-through glass tiles over a colourful backdrop).
- **Style options** work with every theme: corners (square or very round), tiles (glass or solid – solid is easier on weak tablets), font (system or monospace) and spacing (compact). The **page width** is 1400 px normally; *Wide* (1920 px) or *Full width* make use of large and wide screens – under *Dashboards* each dashboard can get its own width, e.g. full width for a wall tablet.
- Every theme brings its **accent colour**; pick your own one, take it **from the light** in the background, or go back with *Like the theme*.
- **Per dashboard**: under *Settings → Dashboards* a dashboard can get its own theme, e.g. Nord for “Work”.
- A background image of your own (general or per dashboard) replaces the theme's backdrop – see [Background pictures](#background-pictures).
- **Festive days**: New Year's Eve (Dec 28 – Jan 2, fireworks over a starry sky), Easter (Maundy Thursday – Easter Monday, a hopping bunny), start of summer (June 20 – 23, soap bubbles), Halloween (October, bats, pumpkins and cobwebs), Advent (1st Sunday of Advent – Dec 23, an Advent wreath) and Christmas (Dec 24 – 27, snow and a string of lights). Pick one like any other theme – outside its days too. With *Festive days automatically at the right time* each switches itself on for its days and off again afterwards (the *automatically* switch under each card leaves one out); during the days it is used as *decoration on my theme* or as the *whole theme*. The effects run behind the tiles and can be turned off; with "reduce motion" in your system only the still parts are shown.

## Info and updates

*Settings → Info* shows the installed version and, when there is one, the new version with links to its notes on the website and on GitHub and to the update guide. A new version that is out for more than three days also puts a red dot on the gear. The area has links to the website, the guide and to report a bug (with the version details filled in), the system details for bug reports, and the debug mode.

## Home or away

Each tile can have a second, public address. If you open the dashboard via a local address, Heimdeck uses the local links, otherwise the public ones. You can switch manually with one click at the top right.

“At home” means the dashboard was opened via a private IP (`192.168.…`, `10.…`, `172.16–31.…`, `100.64–127.…` e.g. Tailscale), `localhost`, `*.local`, `*.lan` or a host name without a dot. You can add more host names in the settings.

**Internal address:** if Heimdeck reaches a service differently than your browser (e.g. `http://radarr:7878` in the same Docker network), enter it under “More options” on the tile.

## Search

![Search with results from Jellyfin and Jellyseerr](images/search.webp)
<sub>Demo data</sub>

Press `/` anywhere (or click the search box). One search covers all your dashboards (without hidden groups): your tiles and every connected service that supports search – media libraries, requests, documents, photos and people, games, audiobooks, comics, files, smart-home devices, network clients, DNS queries and more, with covers and thumbnails. Paste a video URL to send it straight to Tubesy.

Hits appear one service at a time, as soon as each answers; the top line says which ones are still awaited. To have the cursor in the search when the page loads, turn on *Settings → Search → Put the cursor in the search on loading*.

*Settings → Search → How results are shown* offers three views:

- **Search window** (default): opens right below the search field when you click it, or in the middle when you press the shortcut further down the page (turn off *Open the search window where you are when using the shortcut* to jump up instead). Filters at the top show only what is there (Tiles, Media, Documents, Smart Home …, with the number of hits); ↑ ↓ or the mouse select a hit and Enter opens it – without a selection Enter searches the web, so a quick web search never opens a document by accident. Tab switches the filter, Esc closes, scrolling the page away closes it too. On the right a preview shows the selected hit with its buttons (e.g. Request, Toggle) and a link into the service. While the field is empty, your recent searches are offered; the cross removes one, *Remember recent searches* turns the history off. On phones the window fills the screen and a tap opens the preview from below.
- **Columns**: below the search field, one column per service that found something.
- **List**: the compact list below the search field.

**Short links with Hopsling**: with a [Hopsling](https://github.com/MrLuigi938/hopsling) tile, the search offers to make a short link of a pasted address (`https://…` or `www.…`) – Enter or a click opens the dialog. It has all of Hopsling's settings: own short link (empty = random), title, redirect (direct, with a countdown page or with a “Continue” button), look of the page (Hopsling's themes), countdown seconds, password, expiry date and click limit. What Hopsling refuses (e.g. a short link already taken) is shown at the field. Afterwards the dialog shows the link to copy and its QR code. Only your own Hopsling tiles count; with several, the dialog lets you pick one.

Starting with `!name` searches only the services whose tile name begins with it, e.g. `!jelly severance` or `!paper invoice`.

Pressing Enter without a matching tile searches the web. Choose the search engine in the settings – besides DuckDuckGo, Brave, Startpage, Google, Bing, Ecosia, Qwant and Kagi you can enter your own address (e.g. SearXNG), with `{q}` for the search term.

Which services can be searched is listed in [Supported services](services.md).

## AI chat

![The AI chat with earlier chats on the left](images/ai-chat.webp)
<sub>Demo data, answer from a local model</sub>

Heimdeck can talk to an AI of your choice – any server with an OpenAI-compatible interface: self-hosted (**Ollama**, LM Studio, LocalAI …) or a provider (OpenAI, OpenRouter, Mistral …).

**Setting it up** (admins, *Settings → AI*): enter the address (for Ollama e.g. `http://192.168.1.10:11434/v1`), an API key if the provider needs one, click *Load models* and choose one. Optional: a name shown in the chat, *Only admins may ask* (useful with providers that charge per request), *Give the AI the dashboard's data* (see *Dashboard* below) and a web search (see below). Keys are stored encrypted and never sent to the browser.

**Using it:**

- Open the chat with the sparkle in the search field, with `K`, or from the search window: *Ask <name>* (or Shift+Enter) asks about what you just searched – the visible hits from your own services go along as context, and the answer names the service it took something from.
- **Files**: add them with the paper clip, by dragging or pasting – text, Markdown, CSV, JSON, PDF, Word (`.docx`) and pictures. Ask the AI to summarize, translate or rewrite them; answers and code blocks can be copied or saved as a file. Scanned PDFs without text go along as pictures of their first pages, which only models that can see understand.
- **Dashboard** (when the admin allows it): the AI gets what your tiles and the info blocks of a free page (weather, notes, countdowns) show right now – values, lists, warnings, unreachable services, camera events – and can answer questions like “Is anything down?” or “How much space is left on the NAS?”. Only tiles you can see; no hidden groups, no values you hid on a tile, never settings, keys or addresses. Below the answer it says how many tiles went along.
  With *The AI asks for what it needs (tools)* (admins, below the dashboard switch) the AI gets tools instead of the whole overview: it lists your tiles, reads the ones it needs, searches your services – and can **propose an action** (pause downloads, switch a light, request a film …). It never runs one itself: the proposal appears as a button in the chat, and only your click (with the tile's usual confirmation) runs it, with the same rights as the button on the dashboard. This needs a model that can use tools (most on OpenRouter, Llama 3.1 or Qwen on Ollama); others automatically get the overview.
- **Web**: Heimdeck searches the web for your question and gives the AI the top results; the model itself never goes online. If the search fails, the chat says why below the answer.
- **Earlier chats** are kept in your browser, per account (up to 30, without the pictures).
- **On the computer** (*Settings → Search → AI chat on the computer*): a large window with the list of chats on the left (default), or a sidebar on the right – the dashboard moves aside and stays usable. On phones the chat always fills the screen.
- **In Telegram**: with *The AI answers in this Telegram chat* (*Settings → Notifications*, below the Telegram fields) the bot that sends your notifications also answers questions – in the same chat, with the same AI, tiles and rights as the chat window. You can also send it photos and files (a letter to summarize, a text or Word file – pictures need a model that can see). `/status` gives a situation report, `/camera` sends a current camera picture, `/web question` searches the web, `/remember text` and `/forget` manage what it remembers, `/new` starts a new conversation, `/workflow` and `/automations` make and manage workflows (see *Automations*). Actions come as a button; when the tile asks for a confirmation, the bot asks first. In a group, ask with `/ask question` or reply to one of the bot's messages (a plain `@yourbot` only reaches it when its group privacy is turned off at BotFather), and only admins of the group can tap buttons. Channels do not work (nobody can write to a bot there). Heimdeck fetches the messages from Telegram itself, so nothing has to be reachable from the internet – but questions and answers go through Telegram's servers.
- **Situation report** (needs *Dashboard*): *Situation report* in the empty chat, or `/status` in Telegram – what needs attention, what is on today, what is going on. With a time under *Morning report in Telegram* (*Settings → Notifications*) it comes every morning; the server's time counts (Docker: set `TZ`).
- **Memory**: under *Settings → Search → What the AI remembers* you see and delete the facts the AI keeps for you (e.g. “My NAS is called tank”) and add new ones. They go along with every question. With tools the AI saves one when you ask it to (“Remember …”), in Telegram `/remember text` does the same.

![The AI reads tiles and proposes an action as a button](images/ai-tools.webp)
<sub>Demo data</sub>

**Web search** (*Settings → AI → Web search through*) – *Test* runs a real search right away:

| Choice | What you need |
|---|---|
| **SearXNG** | your own instance (e.g. a Docker container) with `json` allowed under `search → formats` in its `settings.yml`. Public instances refuse automated searches (429 or a bot check), so they do not work. |
| **Brave Search API** | an API key from api-dashboard.search.brave.com (with a small free quota) |
| **Tavily** | an API key (`tvly-…`) from app.tavily.com (with a free monthly quota) |
| **OpenRouter** | only when the AI address is OpenRouter: it searches by itself along with the answer and charges a little extra per question |

The AI only sees what the person asking can see anyway, and it never presses buttons (lights, downloads …). With a cloud provider your question, the hits and – with *Dashboard* on – your dashboard's data leave your home – for the most privacy, use a local model.

## Notifications

Settings → Notifications:

- **Discord**: create a webhook in Discord (Server settings → Integrations → Webhooks) and paste its URL.
- **ntfy**: subscribe to a topic in the ntfy app and enter its address (e.g. `https://ntfy.sh/my-heimdeck` or your own ntfy server), optionally with a token.
- **Telegram**: messages come through a bot of your own:
  1. Open [@BotFather](https://t.me/BotFather) in Telegram (Telegram's official tool for bots) and send it `/newbot`.
  2. Choose a name and a username for the bot (the username ends in `bot`). BotFather answers with a token like `123456789:AAH…` – enter it in Heimdeck as **Telegram bot token**.
  3. Open the new bot (BotFather sends the link `t.me/…`) and tap **Start** or write it any message. For a group: add the bot to the group and write something there.
  4. Click **Find chat ID** in Heimdeck – it asks Telegram who wrote to the bot and fills in the ID (several chats are offered to choose from).
  5. **Save** and try it with **Send test**.
- **Browser**: can be enabled per browser. Works as long as a Heimdeck tab is open, and only via HTTPS or `localhost`.

You get a message when a service hasn't answered for the configured time (default 2 minutes) and when it is back. Only tiles with a status check are monitored. Several services failing at once come as one message. With *The AI adds a likely cause to outage notifications* (when the AI may see the dashboard) the message also says what the AI finds on your dashboard – a stopped VM, other services on the same host down, the internet connection.

## Automations

![A workflow on the canvas: the green line is the way it would run right now](images/workflow-canvas.webp)

*Settings → Automations*: workflows of the form “when …, only if …, then …”. Heimdeck checks them every half minute and runs them with the rights of your account. The AI can draft one from a sentence – only what you save yourself is saved and run.

**When** – up to 5 triggers, joined by **or** (any one is enough) or **and** (one happens while the others hold too; tap the word between them to switch):
- a time (with days of the week) · **again and again**, every 5 minutes to 12 hours · a **date**, also every year · **sunrise or sunset**, also some minutes before or after (the place comes from a weather tile or block)
- a service stops answering for some minutes · a service is reachable again – both also for the **public address**
- a value **rises or falls quickly** (*temperature rises by 5 within 1 hour*) or **will soon reach a limit** (*disk rises to 95 % within the next 14 days*). Heimdeck records the value for this itself; the first answer comes once the period has passed, for the forecast after one day.
- **another program calls** – see [Connecting other programs](connect.md)
- a value of a tile or a flag **is**, **is not** or **contains** a text (*window is open*), **changes**, or goes above or below a limit, optionally **for some minutes** – *NAS · Used above 90 % for 10 min* (sizes like GB and TB are converted)
- **a tile's list gets a new entry or loses one** – a new request in Jellyseerr, a download that leaves the queue (finished); optionally only entries containing a text
- a camera reports an event · a message reaches a webhook tile · the **AI watcher** notices something (see below) · *I start it* – a scene

**Only if** (optional): a value of a tile or a flag, whether a service answers, the time, whether it is light or dark – joined by **and** (all must hold) or **or** (one is enough); also a time window (also over midnight) and days of the week.

**Then**, one after another (up to 20 steps):
- **send a message** – to all your channels or only some (Telegram, Discord, ntfy, browser), optionally with the AI's situation report, its **review of the week** or a camera's current picture
- **press a button** of a tile – the tile's own (pause downloads) or one of an entry (a switch like *Garden lights*)
- **call an address** – GET, POST, PUT, PATCH or DELETE to a URL, e.g. Home Assistant or a script of your own, with headers of your own (for access keys). The answer, or a value from it, is the **result**; accounts limited to public addresses only reach the internet
- **start a scene** · **wait** (1 minute to 24 hours) · **if … then … else**
- **wait until something is so** – with a longest time, e.g. until the downloads are done
- **ask in Telegram** – with 1 to 4 answers of your own as buttons; the answer is the result
- **have the AI write a text** – from your instruction and the building blocks in it, with a look at the whole dashboard if you like; the text is the result
- **set a flag**, or count it up and down

**Result and failures**: what a question, the AI or an address brought is in the building block `{result}` in the steps after it, and *if … then* can check it (*the result is “Yes”*). Buttons, addresses and AI texts try again up to five times if you like; after that the workflow carries on or ends. Another way out is built with *if the last step failed, then …*.

**Flags** are values of your own like *Holiday = on* or *Washes = 3*. Workflows set and check them, `{Flags · Holiday}` shows them in texts, and other programs can change them. Below the list of workflows you see and change them by hand. When a flag changes, the workflows are looked at right away.

**Building blocks** put current values into a message (and into the content of an address call): `{Jellyfin · List}` (what the tile's list shows, e.g. what is playing), `{NAS · CPU temperature}` (a value by its label), `{NAS · Status}` (reachable or not), `{entry}` (the new or finished entry, or the webhook message), `{result}`, `{reason}`, `{time}`, `{date}`. *＋ Insert a building block* below the message offers them with their current values; saving checks that they exist.

**Editing**
- **Simple** shows the workflow as a sentence of coloured chips – tap one to edit it. **Advanced** is a canvas: drag the background to move, the wheel to zoom, blocks to place them; drop a block from the side bar (or a block of the workflow) onto a ＋ to put it there; undo and redo, a mini map, and *Tidy up* arranges everything again. *as a list* shows the classic blocks. *Full screen* gives the editor the whole page, with the settings and the live preview beside the canvas.
- **Right now this would happen** below the editor (beside the canvas) updates while you edit; on the canvas the way the run would take is green. **Dry run** does the same and also asks the AI watcher.
- **With AI**: one sentence (“When the NAS is over 90 % full and nobody streams, pause SABnzbd and tell me what is playing”) fills the editor; check it and save it.

![The workflow list with its templates](images/workflow-templates.webp)

**Templates, copies and sharing**: *From a template* starts from a ready workflow (download finished, new request, service down, storage nearly full, who is streaming, morning report, review of the week, lights at sunset, window left open, storage running out, not reachable from outside, ask first, holiday, message from another program, movie night) with your tiles already picked where possible. *Copy* makes a new workflow from one. *Share* downloads one as a file; *Import* takes such a file in – also on another Heimdeck: its tiles are found by name, anything missing is asked for in the editor. Workflows are also part of *Settings → Account and backup → Export*.

**AI watcher** (when an admin allowed the AI the dashboard's data): every 15 minutes to once a day the AI looks at your dashboard with an instruction in your own words (“Tell me when something is unusual”) and starts the workflow when it applies, with its reason in the message. Such a workflow only sends messages – what is on the dashboard (download names, feed titles) comes from outside and must not make the AI press buttons. With a cloud provider every look costs.

**More**
- A workflow fires once when its trigger becomes true; again only after the trigger stopped holding in between and the waiting time (*Not again before*, default 1 hour) has passed.
- **Scenes** are workflows with the trigger *I start it*, e.g. “Movie night”. Start one with *Start* in the list, `/scene` in Telegram, a **Scene** tile on the dashboard, or from another workflow. Starting one counts as the confirmation of its buttons.
- **Buttons that ask** on the dashboard (restart, delete …) ask here too: the workflow sends you *✅ Run / Cancel* in Telegram and waits up to an hour. Tick *Run without asking* to skip that.
- **Waiting survives a restart**: a workflow that waits (a wait, a question in Telegram) keeps where it stands and goes on after Heimdeck starts again; messages before a wait go out right away. A workflow changed or deleted meanwhile is not continued.
- **In Telegram**: `/workflow sentence` has the AI draft a workflow and shows it with a dry run – it is saved only on a tap; `/automations` lists yours to switch them on and off or change one with a sentence. In a group only its admins.
- **Rights**: a workflow only sees tiles you see (no locked or hidden groups, no values hidden on a tile) and only presses buttons you may use; this is checked on every run. Admins can limit automations to admins (*Automations for admins only*); other accounts' workflows then stay stored but do not run.
- The **log** below the list shows what ran, when and why; runs with a problem are marked *Error*. *Steps* unfolds each step with its time; at the top you pick the log of a single workflow.

Times are the server's time (Docker: set `TZ`).

## Docker labels

Labels on your containers override what Heimdeck detects automatically:

```yaml
labels:
  - heimdeck.name=Movies
  - heimdeck.url=https://radarr.example.com
  - heimdeck.icon=radarr
  - heimdeck.group=Media
  - heimdeck.hide=true      # don't suggest this container
```

## Icons

Dashboards can use one of Heimdeck's own **line symbols**: click the symbol and choose one.

Tiles use a name from [dashboardicons.com](https://dashboardicons.com) (e.g. `jellyfin`), an image URL or an emoji – or **upload** a picture of your own in the tile editor (PNG, JPEG, WebP, GIF or SVG; large ones are scaled down in the browser). Images of any aspect ratio are fitted into the icon area.

## Background pictures

![Uploaded background pictures that take turns](images/backgrounds.webp)
<sub>Demo data</sub>

*Settings → Appearance → Background* (or per dashboard under *Settings → Dashboards → Own background*):

- **Heimdeck's own**: *Bifröst* (northern lights arching over the page), *Himinbjörg* (a starry sky over the mountains) and *Deck* (a calm grid of glowing tiles) – each drawn for dark and for light themes; the one that fits the theme in effect is shown. A new account starts with Bifröst.
- **Upload pictures**: large photos are scaled down in the browser before they are stored (to at most 2560 pixels, as WebP), so even a 10 MB photo ends up at a few hundred KB. Uploads are kept in Heimdeck's database and are included in the data-folder backup.
- **Address**: any picture on the web (`https://…`).
- **Album**: with an Immich or PhotoPrism tile, pick one of its albums – its photos are used as backgrounds.
- **Several pictures or an album take turns**: *Change picture* every time the dashboard opens, every 1, 5 or 15 minutes, every hour or every day.
- The cross removes a picture from the list. Each account can keep up to 300 uploads (200 MB).

### Moving light

*Settings → Appearance → Background* lays the background in layers: the theme's colour or pictures below (a picture can be darkened or made soft), **moving light** on top – aurora, orbs, waves, rays, a colour stream or geometry in eight palettes, with a fine pattern if you like. On a picture the light shines over it without covering it.

*Settings → Appearance → Motion* sets how fast it moves, the wave of light when the page opens, and the **frames per second**: automatic is 24, on battery and on phones and tablets 12. That looks the same and saves a lot of graphics power. With *reduce motion* in the system everything stands still.

## Heimdeck as the new tab in Chrome

Chrome always puts the cursor of a new tab in the address bar. The small **Heimdeck extension** opens your dashboard in every new tab instead. Download it under *Settings → This device*; the steps are written there. To type into the search right away, also turn on *Settings → Search → Put the cursor in the search on loading*. The extension stores only the address of your Heimdeck. It works in Chrome and Edge.

## Backup

- **Settings → Account and backup → Export** saves your dashboards with their look and arrangement (also the free page with its blocks), groups, tiles, settings, workflows and what the AI remembers as a file – **without** API keys and passwords. Import it again in the same place. Not in it: uploaded pictures, and the addresses of webhook tiles (they are keys too; a restored tile gets a new one).
- For a full backup including keys, back up the data folder (`./data` with Docker, `/var/lib/heimdeck` with the install script). It contains the database and the encryption key – keep it safe.

## Forgot your password?

Resets the password of the main admin (the account from the setup):

```sh
# Docker
docker exec heimdeck /heimdeck reset-password <new-password>

# Install script / Proxmox LXC
sudo -u heimdeck HEIMDECK_DATA=/var/lib/heimdeck heimdeck reset-password <new-password>
```

The new password needs at least 8 characters.

## Troubleshooting

Heimdeck always logs the start (version, address, data folder, number of tiles), errors, warnings, requests that take longer than 5 seconds, failed logins and unlock attempts, services that go down and come back, notifications sent (and why one failed), actions run on tiles, and new versions. If it hangs – the database or its internal state does not respond for 5 seconds – it writes where every part of the program is waiting.

For more detail turn on **Settings → Info → Debug mode**: the log then also shows every request with its duration, every live data fetch (with the error, if any), every status check, the search in each service (hits, duration), images and favicons that did not load, and which settings were saved (names only, never values). In the browser all requests also appear in the console (F12). Turn it off again afterwards. If Heimdeck cannot be opened at all, set `HEIMDECK_DEBUG=true` instead (Docker: `environment:`, install script: `/etc/default/heimdeck`) and restart it.

```sh
# Docker
docker logs heimdeck --since 30m

# Install script / Proxmox LXC
sudo journalctl -u heimdeck --since "30 min ago"
```

When reporting a problem, please attach this log – it contains no passwords or API keys.

## Keyboard shortcuts

| Key | Action |
|---|---|
| `/` | Open the search |
| `K` | Open the AI chat (when an AI is set up) |
| `E` | Edit mode on/off |
| `,` | Open the settings |
| `H` | Show/hide hidden groups |
| `N` | Switch home/away |
| `[` / `]` | Previous / next dashboard |
| `1`–`9` | Open the dashboard with that number |
| `?` | Show all shortcuts |

Change them under **Settings → Keyboard shortcuts**: click a key and press the new one (Delete removes a shortcut, Esc cancels), or turn them off. Shortcuts do nothing while you type in a field or a dialog is open.

## Tips

- **Language**: choose English or German during setup or later in the settings. Live data and error messages are translated too.
- **Behind HTTPS**: set `HEIMDECK_SECURE_COOKIE=true` – see [Installation](installation.md#behind-a-reverse-proxy-https).
- **Uptime overview**: at the bottom of the dashboard you can open the availability of all services for the last 24 hours or 3 days, with outages and response times (can be hidden in the settings).

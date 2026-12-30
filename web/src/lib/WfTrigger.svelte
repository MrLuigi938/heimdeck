<script>
  import SymText from './SymText.svelte';
  // One trigger of a workflow.
  import { t } from './i18n.svelte.js';
  import { EVENTS, WATCH_EVERY, EVERY, SPANS, cooldownName, everyName, spanName } from './workflow.js';
  import WfCompare from './WfCompare.svelte';
  import WfDays from './WfDays.svelte';

  let { tr = $bindable(), tiles = [], ai = null } = $props();
  const tileById = (id) => tiles.find((x) => x.id === Number(id));
  let monitored = $derived(tiles.filter((x) => x.monitored));
  let withStats = $derived(tiles.filter((x) => x.stats.length));
  let cameras = $derived(tiles.filter((x) => x.kind === 'camera'));
  let hooks = $derived(tiles.filter((x) => x.kind === 'webhook'));
  let lists = $derived(tiles.filter((x) => x.list));
  let places = $derived(tiles.filter((x) => x.kind === 'weather'));
  let recordable = $derived(withStats.filter((x) => x.id > 0)); // blocks and flags are not recorded
  // Before and after the sun: a number and a direction, one signed number inside.
  let side = $derived(Number(tr.shift) < 0 ? 'before' : 'after');
  const setShift = (n, s) => (tr.shift = (s === 'before' ? -1 : 1) * Math.min(720, Math.abs(Number(n) || 0)));
  // Another kind may need other tiles, and has other sensible numbers.
  function kindChanged() {
    const fits = { down: monitored, up: monitored, value: withStats, trend: recordable, forecast: recordable, item: lists, camera: cameras, webhook: hooks, sun: places }[tr.kind];
    if (fits && !fits.some((x) => x.id === Number(tr.tile))) {
      tr.tile = fits.length === 1 ? fits[0].id : 0;
      tr.stat = '';
    }
    tr.ext = false;
    tr.for = tr.kind === 'value' ? 0 : 2;
    tr.event = tr.kind === 'sun' ? 'set' : '';
    tr.within = tr.kind === 'forecast' ? 14 : 60;
    if (tr.kind === 'every') tr.every = 60;
    if (tr.kind === 'trend' || tr.kind === 'forecast') tr.op = tr.op === '<' ? '<' : '>';
    if (tr.kind === 'date' && !tr.date) tr.date = new Date(Date.now() - new Date().getTimezoneOffset() * 60000).toISOString().slice(0, 10);
  }
</script>

<div class="wf-fields">
  <select bind:value={tr.kind} onchange={kindChanged} aria-label={t('Auslöser')}>
    <optgroup label={t('Zeit')}>
      <option value="time">{t('es eine bestimmte Uhrzeit ist')}</option>
      <option value="every">{t('immer wieder, in festem Abstand')}</option>
      <option value="date">{t('ein bestimmtes Datum ist')}</option>
      <option value="sun">{t('die Sonne auf- oder untergeht')}</option>
    </optgroup>
    <optgroup label={t('Dienste und Werte')}>
      <option value="down">{t('ein Dienst nicht mehr antwortet')}</option>
      <option value="up">{t('ein Dienst wieder erreichbar ist')}</option>
      <option value="value">{t('ein Wert oder Merker etwas Bestimmtes zeigt')}</option>
      <option value="trend">{t('ein Wert schnell steigt oder fällt')}</option>
      <option value="forecast">{t('ein Wert bald eine Grenze erreicht')}</option>
      <option value="item">{t('in der Liste einer Kachel etwas Neues steht – oder etwas weg ist')}</option>
    </optgroup>
    <optgroup label={t('Meldungen')}>
      <option value="camera">{t('eine Kamera ein Ereignis meldet')}</option>
      <option value="webhook">{t('eine Meldung an eine Webhook-Kachel kommt')}</option>
      <option value="call">{t('ein anderes Programm ruft')}</option>
      {#if ai?.dashboard || tr.kind === 'ai'}<option value="ai">{t('der KI-Wächter etwas bemerkt')}</option>{/if}
      <option value="manual">{t('ich sie starte – eine Szene')}</option>
    </optgroup>
  </select>
  {#if tr.kind === 'time'}
    <div class="wf-row">
      <input type="time" bind:value={tr.time} aria-label={t('Uhrzeit')} />
      <WfDays bind:days={tr.days} />
    </div>
    <span class="help">{t('Ohne gewählten Tag: jeden Tag. Es gilt die Uhrzeit des Servers.')}</span>
  {:else if tr.kind === 'every'}
    <select bind:value={tr.every} aria-label={t('Abstand')} class="wf-op">
      {#each EVERY.includes(Number(tr.every)) ? EVERY : [...EVERY, Number(tr.every)] as m (m)}<option value={m}>{everyName(m)}</option>{/each}
    </select>
    <span class="help">{t('Gezählt ab Mitternacht: „Alle 15 Minuten“ heißt um :00, :15, :30 und :45. Mit einem Zeitfenster läuft es nur zu bestimmten Zeiten.')}</span>
  {:else if tr.kind === 'date'}
    <div class="wf-row">
      <input type="date" bind:value={tr.date} aria-label={t('Datum')} />
      <input type="time" bind:value={tr.time} aria-label={t('Uhrzeit')} />
      <label class="check"><input type="checkbox" bind:checked={tr.yearly} /> {t('jedes Jahr')}</label>
    </div>
  {:else if tr.kind === 'sun'}
    <div class="wf-row">
      <input type="number" min="0" max="720" value={Math.abs(Number(tr.shift) || 0)} oninput={(e) => setShift(e.currentTarget.value, side)} class="wf-num" aria-label={t('Minuten')} />
      <select value={side} onchange={(e) => setShift(tr.shift, e.currentTarget.value)} class="wf-op" aria-label={t('vor oder nach')}>
        <option value="before">{t('Min. vor')}</option>
        <option value="after">{t('Min. nach')}</option>
      </select>
      <select bind:value={tr.event} aria-label={t('Sonne')}>
        <option value="rise">{t('Sonnenaufgang')}</option>
        <option value="set">{t('Sonnenuntergang')}</option>
      </select>
      <select bind:value={tr.tile} aria-label={t('Ort (Wetter-Kachel)')}>
        <option value={0}>{t('Ort wählen …')}</option>
        {#each places as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
    </div>
    <WfDays bind:days={tr.days} />
    {#if !places.length}<span class="help">{t('Dafür braucht es eine Wetter-Kachel oder einen Wetter-Block – daher kommt der Ort.')}</span>{/if}
  {:else if tr.kind === 'call'}
    <span class="help">{t('Home Assistant, Node-RED, n8n oder ein Skript startet diesen Workflow. Zugang und fertige Beispiele: Einstellungen → Externe Programme. Der mitgeschickte Text steht im Baustein „Eintrag“.')}</span>
  {:else if tr.kind === 'trend' || tr.kind === 'forecast'}
    <div class="wf-row">
      <select bind:value={tr.tile} onchange={() => (tr.stat = '')} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each recordable as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      <select bind:value={tr.stat} disabled={!tr.tile} aria-label={t('Wert')}>
        <option value="">{t('Wert wählen …')}</option>
        {#each tileById(tr.tile)?.stats || [] as st (st.label)}<option value={st.label}>{st.label} ({st.value})</option>{/each}
      </select>
    </div>
    <div class="wf-row">
      {#if tr.kind === 'trend'}
        <select bind:value={tr.op} class="wf-op" aria-label={t('Richtung')}>
          <option value=">">{t('steigt um')}</option>
          <option value="<">{t('fällt um')}</option>
        </select>
        <input bind:value={tr.value} placeholder="10 %" class="wf-num" aria-label={t('Um wie viel')} />
        <span>{t('in')}</span>
        <select bind:value={tr.within} class="wf-op" aria-label={t('Zeitraum')}>
          {#each SPANS.includes(Number(tr.within)) ? SPANS : [...SPANS, Number(tr.within)] as m (m)}<option value={m}>{spanName(m)}</option>{/each}
        </select>
      {:else}
        <select bind:value={tr.op} class="wf-op" aria-label={t('Richtung')}>
          <option value=">">{t('steigt auf')}</option>
          <option value="<">{t('fällt auf')}</option>
        </select>
        <input bind:value={tr.value} placeholder="95 %" class="wf-num" aria-label={t('Grenze')} />
        <label class="wf-inline">{t('in den nächsten')} <input type="number" min="1" max="90" bind:value={tr.within} class="wf-num" /> {t('Tagen')}</label>
      {/if}
    </div>
    <span class="help">{tr.kind === 'trend' ? t('Heimdeck zeichnet den Wert ab dem Speichern alle fünf Minuten auf. Der Workflow schaut, sobald der Zeitraum einmal voll ist.') : t('Heimdeck zeichnet den Wert auf und rechnet mit dem Tempo der letzten bis zu 14 Tage. Die erste Aussage gibt es nach einem Tag.')}</span>
  {:else if tr.kind === 'manual'}
    <span class="help"><SymText text={t('Eine Szene startest du hier mit 🎬 Starten, in Telegram mit /szene, mit einer Szenen-Kachel auf dem Dashboard oder aus einer anderen Regel. Dein Start zählt als Bestätigung ihrer Knöpfe.')} /></span>
  {:else if tr.kind === 'down' || tr.kind === 'up'}
    <div class="wf-row">
      <select bind:value={tr.tile} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each monitored as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      {#if tr.kind === 'down'}<label class="wf-inline">{t('seit')} <input type="number" min="1" max="1440" bind:value={tr.for} class="wf-num" /> {t('Min.')}</label>{/if}
    </div>
    {#if tileById(tr.tile)?.public}<label class="check"><input type="checkbox" bind:checked={tr.ext} /> {t('über die öffentliche Adresse')}</label>{/if}
  {:else if tr.kind === 'value'}
    <div class="wf-row">
      <select bind:value={tr.tile} onchange={() => (tr.stat = '')} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each withStats as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      <select bind:value={tr.stat} disabled={!tr.tile} aria-label={t('Wert')}>
        <option value="">{t('Wert wählen …')}</option>
        {#each tileById(tr.tile)?.stats || [] as st (st.label)}<option value={st.label}>{st.label} ({st.value})</option>{/each}
      </select>
      <WfCompare bind:op={tr.op} bind:value={tr.value} change />
      {#if tr.op !== 'change'}<label class="wf-inline">{t('seit')} <input type="number" min="0" max="1440" bind:value={tr.for} class="wf-num" aria-label={t('Minuten')} /> {t('Min.')}</label>{/if}
    </div>
    <span class="help">{tr.op === 'change' ? t('Startet bei jeder Änderung. Der neue Wert steht im Baustein „Eintrag“, alter und neuer im „Grund“.') : tr.op === '>' || tr.op === '<' ? t('Die Grenze als Zahl, gern mit Einheit: 90 %, 100 GB, 2000 W. Größen wie GB und TB werden umgerechnet.') : t('Vergleicht den Text, wie ihn die Kachel zeigt – groß und klein ist egal.')}</span>
  {:else if tr.kind === 'camera'}
    <div class="wf-row">
      <select bind:value={tr.tile} aria-label={t('Kamera')}>
        <option value={0}>{t('Kamera wählen …')}</option>
        {#each cameras as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      <select bind:value={tr.event} aria-label={t('Ereignis')}>
        <option value="">{t('jedes Ereignis')}</option>
        {#each EVENTS as ev (ev)}<option value={ev}>{t(ev)}</option>{/each}
      </select>
    </div>
  {:else if tr.kind === 'ai'}
    <textarea bind:value={tr.prompt} rows="2" maxlength="500" aria-label={t('Anweisung an den KI-Wächter')} placeholder={t('z. B. Melde dich, wenn etwas ungewöhnlich ist – ein Dienst hängt, eine Platte fast voll ist oder Downloads seit Stunden stehen')}></textarea>
    <label class="wf-inline">{t('Nachsehen alle')}
      <select bind:value={tr.every} aria-label={t('Wie oft')} class="wf-op">
        {#each WATCH_EVERY as m (m)}<option value={m}>{cooldownName(m)}</option>{/each}
      </select>
    </label>
    <span class="help">{t('Die KI sieht dein Dashboard wie im Chat und meldet sich nur, wenn deine Anweisung zutrifft. Ein Workflow mit KI-Wächter schickt nur Nachrichten – Knöpfe und Szenen gehen hier nicht. Jede Frage an ein Cloud-Modell kostet.')}</span>
  {:else if tr.kind === 'item'}
    <div class="wf-row">
      <select bind:value={tr.tile} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each lists as x (x.id)}<option value={x.id}>{x.name} – {x.list}</option>{/each}
      </select>
      <select bind:value={tr.gone} class="wf-op" aria-label={t('Was')}>
        <option value={false}>{t('neuer Eintrag')}</option>
        <option value={true}>{t('Eintrag ist weg (z. B. Download fertig)')}</option>
      </select>
    </div>
    <input bind:value={tr.match} maxlength="100" placeholder={t('nur Einträge mit … (leer: alle)')} />
    <span class="help">{t('Der Eintrag steht in der Nachricht über den Baustein {Eintrag}.')}</span>
  {:else if tr.kind === 'webhook'}
    <div class="wf-row">
      <select bind:value={tr.tile} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each hooks as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      <input bind:value={tr.match} maxlength="100" placeholder={t('nur wenn die Meldung enthält … (leer: jede)')} />
    </div>
  {/if}
</div>

<script>
  import Sym from './Sym.svelte';
  // One step of a workflow. An "if" shows its condition here; its two lists of
  // steps are drawn by the list or flow view.
  import { t, i18n } from './i18n.svelte.js';
  import { blankStep } from './workflow.js';
  import WfCond from './WfCond.svelte';
  import { FLAGS } from './workflow.js';

  let { step = $bindable(), tiles = [], scenes = [], ai = null, nested = false } = $props();
  const tileById = (id) => tiles.find((x) => x.id === Number(id));
  let withButtons = $derived(tiles.filter((x) => x.actions.length));
  let cameras = $derived(tiles.filter((x) => x.kind === 'camera'));
  const sameParams = (a, b) => JSON.stringify(a || {}) === JSON.stringify(b || {});
  let buttonIndex = $derived((tileById(step.tile)?.actions || []).findIndex((x) => x.id === step.action && sameParams(x.params, step.params)));
  function pickButton(i) {
    const b = tileById(step.tile)?.actions[i];
    step.action = b?.id || '';
    step.params = b?.params || null;
    step.confirm = b?.confirm || '';
  }
  // Building blocks for the message: filled in with the current values when it goes out.
  let textEl = $state();
  let blocks = $derived(
    tiles
      .map((x) => ({
        name: x.name,
        items: [
          ...x.stats.map((st) => ({ code: `{${x.name} · ${st.label}}`, label: `${st.label} (${t('jetzt')}: ${st.value || '–'})` })),
          ...(x.list ? [{ code: `{${x.name} · ${t('Liste')}}`, label: `${t('Liste')}: ${x.list}` }] : []),
          ...(x.monitored ? [{ code: `{${x.name} · Status}`, label: t('Status (erreichbar oder nicht)') }] : []),
        ],
      }))
      .filter((g) => g.items.length),
  );
  function insertBlock(code) {
    if (!code) return;
    const text = step.text || '';
    const at = textEl && document.activeElement !== null && textEl.selectionStart != null ? textEl.selectionStart : text.length;
    const end = textEl?.selectionEnd ?? at;
    step.text = text.slice(0, at) + code + text.slice(end);
    queueMicrotask(() => {
      textEl?.focus();
      textEl?.setSelectionRange(at + code.length, at + code.length);
    });
  }
  // Channels: none chosen means all; unticking one keeps the others.
  function toggleChannel(k, on) {
    const all = ['telegram', 'discord', 'ntfy', 'browser'];
    let list = step.channels?.length ? [...step.channels] : [...all];
    list = on ? [...new Set([...list, k])] : list.filter((x) => x !== k);
    step.channels = list.length === all.length ? [] : list;
  }
  let flagNames = $derived((tileById(FLAGS)?.stats || []).map((x) => x.label));
  const flagList = $props.id();
  // Changing the kind keeps nothing of the old step.
  function changeKind(kind) {
    const fresh = blankStep(kind);
    for (const k of Object.keys(step)) delete step[k];
    Object.assign(step, fresh);
  }
</script>

{#snippet blockPicker()}
    <select value="" onchange={(e) => { insertBlock(e.currentTarget.value); e.currentTarget.value = ''; }} aria-label={t('Baustein einfügen')} class="wf-blocks">
      <option value="">＋ {t('Baustein einfügen – wird beim Senden mit dem aktuellen Wert gefüllt')}</option>
      <optgroup label={t('Allgemein')}>
        <option value={i18n.lang === 'en' ? '{reason}' : '{Grund}'}>{t('Grund – warum der Workflow startet')}</option>
        <option value={i18n.lang === 'en' ? '{time}' : '{Uhrzeit}'}>{t('Uhrzeit')}</option>
        <option value={i18n.lang === 'en' ? '{date}' : '{Datum}'}>{t('Datum')}</option>
        <option value={i18n.lang === 'en' ? '{entry}' : '{Eintrag}'}>{t('Eintrag – der neue oder fertige Eintrag, die Webhook-Meldung')}</option>
        <option value={i18n.lang === 'en' ? '{result}' : '{Ergebnis}'}>{t('Ergebnis – Antwort, KI-Text oder was eine Adresse geliefert hat')}</option>
      </optgroup>
      {#each blocks as g (g.name)}
        <optgroup label={g.name}>
          {#each g.items as b (b.code)}<option value={b.code}>{b.label}</option>{/each}
        </optgroup>
      {/each}
    </select>
{/snippet}

<!-- What happens when the step does not work out. -->
{#snippet failing(retry)}
  <div class="wf-row">
    <span class="help">{t('Wenn das nicht klappt:')}</span>
    {#if retry}
      <select bind:value={step.retry} class="wf-op" aria-label={t('Noch einmal versuchen')}>
        <option value={0}>{t('kein neuer Versuch')}</option>
        {#each [1, 2, 3, 5] as n (n)}<option value={n}>{n === 1 ? t('noch 1 Versuch') : t('noch {n} Versuche', { n })}</option>{/each}
      </select>
    {/if}
    <select bind:value={step.onFail} class="wf-op" aria-label={t('Danach')}>
      <option value="">{t('trotzdem weiter')}</option>
      <option value="stop">{t('Workflow beenden')}</option>
    </select>
  </div>
{/snippet}

<div class="wf-fields">
  <select value={step.kind} onchange={(e) => changeKind(e.currentTarget.value)} aria-label={t('Schritt')}>
    <option value="notify">{t('Nachricht schicken')}</option>
    <option value="button">{t('Knopf einer Kachel drücken')}</option>
    <option value="http">{t('Eine Adresse aufrufen')}</option>
    <option value="scene">{t('Eine Szene starten')}</option>
    <option value="wait">{t('Warten')}</option>
    <option value="until">{t('Warten, bis etwas so ist')}</option>
    <option value="ask">{t('In Telegram fragen')}</option>
    {#if ai?.dashboard || step.kind === 'ai'}<option value="ai">{t('Die KI einen Text schreiben lassen')}</option>{/if}
    <option value="flag">{t('Einen Merker setzen')}</option>
    {#if !nested}<option value="if">{t('Wenn … dann … sonst')}</option>{/if}
  </select>
  {#if step.kind === 'notify'}
    <textarea bind:this={textEl} bind:value={step.text} rows="2" maxlength="1000" placeholder={t('Der Text der Nachricht – sie geht an deine Benachrichtigungs-Kanäle.')}></textarea>
    {@render blockPicker()}
    {#if ai?.dashboard}
      <label class="check"><input type="checkbox" bind:checked={step.report} /> <Sym n="liste" /> {t('Lagebericht der KI anhängen')}</label>
      <label class="check"><input type="checkbox" bind:checked={step.review} /> <Sym n="kalender" /> {t('Wochenrückblick der KI anhängen')}</label>
    {/if}
    <div class="wf-row wf-channels" role="group" aria-label={t('Kanäle')}>
      <span class="help">{t('Senden an:')}</span>
      {#each [['telegram', 'Telegram'], ['discord', 'Discord'], ['ntfy', 'ntfy'], ['browser', 'Browser']] as [k, label] (k)}
        <label class="check"><input type="checkbox" checked={!step.channels?.length || step.channels.includes(k)} onchange={(e) => toggleChannel(k, e.currentTarget.checked)} /> {label}</label>
      {/each}
    </div>
    {#if cameras.length}
      <select bind:value={step.camera} aria-label={t('Kamerabild')}>
        <option value={0}>{t('ohne Kamerabild')}</option>
        {#each cameras as x (x.id)}<option value={x.id}>{t('Bild von {name} mitschicken (Telegram)', { name: x.name })}</option>{/each}
      </select>
    {/if}
  {:else if step.kind === 'button'}
    <div class="wf-row">
      <select bind:value={step.tile} onchange={() => pickButton(-1)} aria-label={t('Kachel')}>
        <option value={0}>{t('Kachel wählen …')}</option>
        {#each withButtons as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
      <select value={buttonIndex} onchange={(e) => pickButton(Number(e.currentTarget.value))} disabled={!step.tile} aria-label={t('Knopf')}>
        <option value={-1}>{t('Knopf wählen …')}</option>
        {#each tileById(step.tile)?.actions || [] as b, j (j)}<option value={j}>{b.label}</option>{/each}
      </select>
    </div>
    {@render failing(true)}
  {:else if step.kind === 'http'}
    <div class="wf-row">
      <select bind:value={step.method} class="wf-op" aria-label={t('Methode')}>
        <option>POST</option><option>GET</option><option>PUT</option><option>PATCH</option><option>DELETE</option>
      </select>
      <input bind:value={step.url} maxlength="500" placeholder="https://homeassistant.local:8123/api/webhook/…" aria-label={t('Adresse')} />
    </div>
    {#if step.method !== 'GET'}
      <textarea bind:this={textEl} bind:value={step.text} rows="2" maxlength="2000" placeholder={t('Inhalt (optional), z. B. {"text": "{Grund}"} – Bausteine gehen auch hier')}></textarea>
      {@render blockPicker()}
    {/if}
    <details class="wf-more" open={!!(step.headers || step.pick)}>
      <summary>{t('Kopfzeilen und Antwort')}</summary>
      <textarea bind:value={step.headers} rows="2" maxlength="8000" spellcheck="false" placeholder="Authorization: Bearer …" aria-label={t('Kopfzeilen, eine je Zeile')}></textarea>
      <input bind:value={step.pick} maxlength="200" placeholder={t('Wert aus der JSON-Antwort, z. B. data.0.name (leer: ganze Antwort)')} aria-label={t('Wert aus der Antwort')} />
      <span class="help">{t('Was hier herauskommt, ist das Ergebnis: Es steht im Baustein „Ergebnis“ und lässt sich mit „Wenn … dann“ prüfen.')}</span>
    </details>
    {@render failing(true)}
    <span class="help">{t('Ruft die Adresse auf, z. B. einen Webhook von Home Assistant, ntfy oder ein eigenes Skript. Fehler (Status ab 400) stehen im Protokoll.')}</span>
  {:else if step.kind === 'scene'}
    <select bind:value={step.scene} aria-label={t('Szene')}>
      <option value="">{t('Szene wählen …')}</option>
      {#each scenes as sc (sc.id)}<option value={sc.id}>{sc.name}</option>{/each}
    </select>
    {#if !scenes.length}<span class="help">{t('Noch keine Szenen – lege zuerst eine Regel mit dem Auslöser „ich sie starte – eine Szene“ an.')}</span>{/if}
  {:else if step.kind === 'wait'}
    <label class="wf-inline"><input type="number" min="1" max="1440" bind:value={step.minutes} class="wf-num" /> {t('Minuten warten')}</label>
  {:else if step.kind === 'until'}
    <WfCond bind:cond={step.if} {tiles} />
    <label class="wf-inline">{t('höchstens')} <input type="number" min="1" max="1440" bind:value={step.minutes} class="wf-num" /> {t('Min.')}</label>
    {@render failing(false)}
    <span class="help">{t('Heimdeck schaut alle 15 Sekunden nach. Ob es rechtzeitig eintrat, prüfst du danach mit „der letzte Schritt ist fehlgeschlagen“.')}</span>
  {:else if step.kind === 'ask'}
    <textarea bind:this={textEl} bind:value={step.text} rows="2" maxlength="1000" placeholder={t('Die Frage, z. B. Der NAS antwortet nicht. Neu starten?')}></textarea>
    {@render blockPicker()}
    <div class="wf-row">
      {#each step.options as _, i (i)}
        <input bind:value={step.options[i]} maxlength="40" class="wf-answer" placeholder={t('Antwort {n}', { n: i + 1 })} aria-label={t('Antwort {n}', { n: i + 1 })} />
      {/each}
      {#if step.options.length < 4}<button type="button" class="small" onclick={() => step.options.push('')}>＋ {t('Antwort')}</button>{/if}
      {#if step.options.length > 1}<button type="button" class="small ghost" onclick={() => step.options.pop()} title={t('Letzte Antwort entfernen')} aria-label={t('Letzte Antwort entfernen')}><Sym n="minus" /></button>{/if}
    </div>
    <label class="wf-inline">{t('wartet höchstens')} <input type="number" min="1" max="1440" bind:value={step.minutes} class="wf-num" /> {t('Min.')}</label>
    {@render failing(false)}
    <span class="help">{t('Die Antworten sind Knöpfe in Telegram. Danach mit „Wenn … dann“ das Ergebnis prüfen, z. B. Ergebnis ist „Ja“.')}</span>
  {:else if step.kind === 'ai'}
    <textarea bind:this={textEl} bind:value={step.text} rows="3" maxlength="2000" placeholder={t('z. B. Fasse in zwei Sätzen zusammen, was heute im Kalender steht: {Kalender · Liste}')}></textarea>
    {@render blockPicker()}
    <label class="check"><input type="checkbox" bind:checked={step.report} /> {t('Die KI sieht dabei das ganze Dashboard')}</label>
    {@render failing(true)}
    <span class="help">{t('Der Text ist das Ergebnis: Schick ihn danach mit dem Baustein „Ergebnis“ als Nachricht oder an eine Adresse.')}</span>
  {:else if step.kind === 'flag'}
    <div class="wf-row">
      <input bind:value={step.flag} maxlength="40" list={flagList} placeholder={t('Name, z. B. Urlaub')} aria-label={t('Merker')} />
      <datalist id={flagList}>{#each flagNames as f (f)}<option value={f}></option>{/each}</datalist>
      <select bind:value={step.op} class="wf-op" aria-label={t('Was')}>
        <option value="=">{t('setzen auf')}</option>
        <option value="+">{t('erhöhen um')}</option>
        <option value="-">{t('verringern um')}</option>
      </select>
      <input bind:value={step.value} maxlength="200" placeholder={step.op === '=' ? t('z. B. an') : '1'} aria-label={t('Wert')} />
    </div>
    <span class="help">{t('Ein Merker ist ein eigener Wert, den andere Workflows prüfen und jeder Text zeigen kann. Ein neuer Name legt ihn an.')}</span>
  {:else if step.kind === 'if'}
    <WfCond bind:cond={step.if} {tiles} inRun />
    <span class="help">{t('Danach folgen die Schritte für „dann“ und für „sonst“.')}</span>
  {/if}
</div>

<style>
  .wf-answer { max-width: 180px; }
  .wf-more { display: grid; gap: 6px; }
  .wf-more > summary { cursor: pointer; font-size: 12.5px; color: var(--muted); }
  .wf-more[open] > summary { margin-bottom: 6px; }
  .wf-more textarea, .wf-more input { width: 100%; }
</style>

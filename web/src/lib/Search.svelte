<script>
  import Sym from './Sym.svelte';
  import { lines, post, faviconUrl } from './api.js';
  import { toast } from './toast.svelte.js';
  import Icon from './Icon.svelte';
  import Widget from './Widget.svelte';
  import SearchWindow from './SearchWindow.svelte';
  import ShortLinkDialog from './ShortLinkDialog.svelte';
  import { shortener, loadShortTargets, linkIn } from './shortlink.svelte.js';
  import { tileHref, rewrite, isAppLink } from './network.svelte.js';
  import { t } from './i18n.svelte.js';

  // Searches the own tiles instantly and all connected services (Jellyfin,
  // Jellyseerr, Paperless …) in the background. Three ways to show the results
  // (setting "searchView"): a large window with filters and a preview (default),
  // one column per service below the field, or the compact list below the field.
  // shortcut is only shown in the placeholder; the dashboard handles the key and calls focus().
  // jumpTop: the shortcut scrolls up to the field instead of showing the window in the middle.
  // history: remember recent searches in this browser (setting "searchHistory").
  // elsewhere: the tiles of the other dashboards (with boardName); their hits come after those of the open one.
  // sections: the groups of the open dashboard ({id, name, count}); a hit jumps there with onJump.
  // shape (free page layout): 'field' as usual, 'icon' a button that opens the
  // search window, 'panel' a tall panel with the field on top and the hits
  // below it (the groups to jump to while nothing is typed).
  let { ai = null, onAskAI = null, tiles, elsewhere = [], sections = [], onJump = null, defs = {}, view: chosenView = 'window', jumpTop = false, history = true, cursor = false, newTab, searchEngine, searchUrl, hasSearchServices, local, boardId, shortcut = '/', shape = 'field' } = $props();
  let view = $derived(shape === 'panel' ? 'list' : shape === 'icon' ? 'window' : chosenView);

  // The search window opens right under the field when the field is in view
  // (anchored, you type in the field itself), otherwise in the middle of the
  // screen – or, with jumpTop, the page scrolls up first. Phones always get
  // the full-screen window.
  const phone = () => matchMedia('(max-width: 640px)').matches;
  function fieldInView() {
    if (!input) return false;
    const r = input.getBoundingClientRect();
    return r.bottom > 0 && r.top < innerHeight;
  }
  function openAnchored() {
    anchored = true;
    windowOpen = true;
    input.focus({ preventScroll: true });
  }
  export function focus() {
    if (view !== 'window') return input.focus();
    if (shape === 'icon' || phone()) {
      anchored = false;
      windowOpen = true;
    } else if (fieldInView()) {
      openAnchored();
    } else if (jumpTop) {
      // Without animation: the window is placed under the field once it is back in view.
      scrollTo({ top: 0, behavior: 'instant' });
      requestAnimationFrame(openAnchored);
    } else {
      anchored = false;
      windowOpen = true;
    }
  }

  let q = $state('');
  let open = $state(false);
  let windowOpen = $state(false);
  let anchored = $state(false);
  let win;
  let results = $state([]);
  let loading = $state(false);
  let searchError = $state(''); // the services could not be asked at all
  let input;
  let timer;
  let seq = 0;

  const engines = {
    duckduckgo: 'https://duckduckgo.com/?q=',
    brave: 'https://search.brave.com/search?q=',
    google: 'https://www.google.com/search?q=',
    startpage: 'https://www.startpage.com/do/search?q=',
    bing: 'https://www.bing.com/search?q=',
    ecosia: 'https://www.ecosia.org/search?q=',
    qwant: 'https://www.qwant.com/?q=',
    kagi: 'https://kagi.com/search?q=',
  };

  // "!jelly severance" searches only in the services whose tile name starts with "jelly".
  let parsed = $derived.by(() => {
    const m = q.match(/^!(\S+)\s*(.*)$/);
    return m ? { prefix: m[1].toLowerCase(), term: m[2].trim() } : { prefix: '', term: q.trim() };
  });
  const inPrefix = (tile) => !parsed.prefix || (tile?.name || '').toLowerCase().startsWith(parsed.prefix);

  let tileHits = $derived(
    parsed.term.length === 0 || parsed.prefix
      ? []
      : [...tiles, ...elsewhere].filter((tile) => (tile.name + ' ' + (tile.description || '')).toLowerCase().includes(parsed.term.toLowerCase())).slice(0, 6),
  );

  // Groups by name: "media" finds the group Media, Enter or a click scrolls to it.
  let groupHits = $derived(
    parsed.term.length === 0 || parsed.prefix || !onJump
      ? []
      : sections.filter((s) => s.name.toLowerCase().includes(parsed.term.toLowerCase())).slice(0, 4),
  );
  function jump(id) {
    remember();
    reset();
    onJump?.(id);
  }

  // A pasted web address: offer to make a short link of it (Hopsling tile).
  let pasted = $derived(linkIn(q));
  let shortOffer = $derived(pasted && shortener.targets.length ? (shortener.targets.length === 1 ? shortener.targets[0].name : 'Hopsling') : '');
  let shortUrl = $state('');
  $effect(() => {
    if (pasted && !shortener.loaded) loadShortTargets();
  });
  // A shortener tile added or removed on this dashboard: ask again.
  let shortKey = $derived(tiles.filter((x) => x.integration === 'hopsling').map((x) => x.id).join(','));
  $effect(() => {
    shortKey;
    if (shortener.loaded) loadShortTargets(true);
  });
  function shorten() {
    const u = pasted;
    remember();
    reset();
    shortUrl = u;
  }

  let tileById = $derived(Object.fromEntries([...elsewhere, ...tiles].map((t) => [t.id, t])));
  let groups = $derived(results.filter((g) => inPrefix(tileById[g.tileId])));
  let noHits = $derived(groups.filter((g) => !g.error && !g.items?.length).map((g) => g.name));

  function onInput() {
    open = true;
    clearTimeout(timer);
    seq++; // an answer still under way is for the old text
    stop?.abort();
    searchError = '';
    const term = parsed.term;
    if (term.length < 2 || !hasSearchServices) {
      results = [];
      loading = false;
      return;
    }
    loading = true;
    waiting = [];
    held = false;
    // Searched a moment ago (a letter deleted again): the hits stand there at once and are renewed.
    const known = kept.get(term.toLowerCase());
    if (known && Date.now() - known.at < 120000) results = known.list;
    timer = setTimeout(() => ask(term), 180);
  }

  // The hits come service by service; each is shown as soon as it is there.
  const kept = new Map(); // term → { at, list }
  let stop = null; // ends the search under way, also in the services
  let waiting = $state([]); // tiles that have not answered yet
  let held = false; // the user is choosing: later hits go to the end, nothing moves under the pointer
  async function ask(term) {
    const my = ++seq;
    stop?.abort();
    stop = new AbortController();
    let fresh = !kept.has(term.toLowerCase()); // hits of the text before stay until the first new ones
    const got = new Set();
    const add = (g) => {
      got.add(g.tileId);
      waiting = waiting.filter((id) => id !== g.tileId);
      const list = fresh ? [] : [...results];
      fresh = false;
      const at = list.findIndex((x) => x.tileId === g.tileId);
      if (at >= 0) list[at] = g;
      else {
        const before = held ? -1 : list.findIndex((x) => x.rank > g.rank);
        before < 0 ? list.push(g) : list.splice(before, 0, g);
      }
      results = list;
    };
    try {
      await lines('/search?stream=1&q=' + encodeURIComponent(term) + (boardId ? '&board=' + boardId : ''), stop.signal, (x) => {
        if (my !== seq) return;
        if (x.asked) waiting = x.asked;
        else add(x);
      });
      if (my !== seq) return;
      results = results.filter((g) => got.has(g.tileId));
      kept.set(term.toLowerCase(), { at: Date.now(), list: results });
      if (kept.size > 30) kept.delete(kept.keys().next().value);
    } catch (e) {
      if (my !== seq) return;
      if (!got.size) results = [];
      searchError = e.message;
    }
    waiting = [];
    loading = false;
  }
  // "Noch offen: Paperless, Sonarr" – which services the search still waits for.
  let waitText = $derived.by(() => {
    const names = [...new Set(waiting.map((id) => tileById[id]?.name).filter(Boolean))];
    if (!names.length || !results.length) return t('Suche in deinen Diensten …');
    return t('Warte noch auf {names}', { names: names.slice(0, 2).join(', ') + (names.length > 2 ? ` +${names.length - 2}` : '') });
  });

  // Recent searches (this browser only), shown in the window while the field is empty.
  const RECENT = 'heimdeck-recent-searches';
  let recent = $state(readRecent());
  function readRecent() {
    try {
      return JSON.parse(localStorage.getItem(RECENT) || '[]');
    } catch {
      return [];
    }
  }
  function storeRecent(list) {
    recent = list;
    try {
      if (list.length) localStorage.setItem(RECENT, JSON.stringify(list));
      else localStorage.removeItem(RECENT);
    } catch {
      /* private mode */
    }
  }
  function remember() {
    const term = q.trim();
    if (!history || term.length < 2) return;
    storeRecent([term, ...recent.filter((r) => r !== term)].slice(0, 6));
  }
  const forget = (term) => storeRecent(recent.filter((r) => r !== term));
  // History turned off in the settings: what was remembered is deleted too.
  $effect(() => {
    if (!history && recent.length) storeRecent([]);
  });

  function webSearch() {
    remember();
    const term = encodeURIComponent(parsed.term || q.trim());
    // A custom engine (e.g. your own SearXNG) marks the search term with {q} or %s.
    const custom = searchEngine === 'custom' && /^https?:\/\//i.test(searchUrl || '') ? searchUrl : '';
    const href = custom
      ? (/\{q\}|%s/.test(custom) ? custom.replace(/\{q\}|%s/g, term) : custom + term)
      : (engines[searchEngine] || engines.duckduckgo) + term;
    window.open(href, newTab ? '_blank' : '_self');
    reset();
  }

  function openUrl(url) {
    remember();
    window.open(url, newTab && !isAppLink(url) ? '_blank' : '_self');
    reset();
  }

  // Empties the search, so the next one can start right away – after an
  // action, a web search or opening a service.
  function reset({ focus = false } = {}) {
    clearTimeout(timer);
    seq++;
    stop?.abort();
    q = '';
    results = [];
    loading = false;
    open = false;
    if (!focus) windowOpen = false;
    if (focus && shape !== 'icon') input?.focus();
    else input?.blur();
  }

  function onKey(e) {
    if (e.key === 'Escape') {
      reset();
    } else if (e.key === 'Enter' && q.trim()) {
      if (tileHits.length) openUrl(tileHref(tileHits[0], local));
      else if (groupHits.length) jump(groupHits[0].id);
      else if (shortOffer) shorten();
      else webSearch();
    }
  }

  // Coming back with the browser's Back button restores the page as it was,
  // including the typed text: start empty instead.
  function onPageShow(e) {
    if (e.persisted) reset();
  }

  function makeAction(tileId) {
    return async (a) => {
      try {
        await post(`/tiles/${tileId}/action`, { action: a.id, params: a.params || {} });
        toast(t('{action}: erledigt', { action: a.label }));
        remember();
        reset({ focus: true });
      } catch (e) {
        toast(e.message, 'bad');
      }
    };
  }

  // Clicking the field in the window view: anchored under it; on phones the full-screen window.
  // If chosen in the settings, the cursor waits in the field when the page loads (start page, a new tab
  // through the Chrome extension, see extras/chrome-newtab), quietly: the window
  // opens with the first letter or a click. Not on phones and tablets – the
  // keyboard would pop up – and not when something else already has the focus.
  let quiet = false;
  $effect(() => {
    if (!cursor || !input || shape === 'icon' || phone() || matchMedia('(pointer: coarse)').matches) return;
    if (document.activeElement && document.activeElement !== document.body) return;
    quiet = true;
    input.focus({ preventScroll: true });
    quiet = false;
  });
  function openOnType() {
    if (view === 'window' && !windowOpen && !phone()) openAnchored();
  }
  function onFieldFocus() {
    if (quiet) return;
    if (view !== 'window') {
      open = q.length > 0;
    } else if (!windowOpen) {
      if (phone()) {
        input.blur();
        anchored = false;
        windowOpen = true;
      } else openAnchored();
    }
  }
  function onFieldKey(e) {
    if (windowOpen && anchored) win?.handleKey(e);
    else onKey(e);
  }
</script>

<svelte:window onpageshow={onPageShow} />

{#if shape === 'icon'}
<button class="search-icon" data-tour="search" onclick={focus} title={t('Suche') + (shortcut ? ` ( ${shortcut} )` : '')} aria-label={t('Suche')}>
  <Sym n="suche" size={20} />
</button>
{:else}
<div class="search" data-tour="search" class:wide={view === 'columns'} class:tall={shape === 'panel'} onfocusout={(e) => !e.currentTarget.contains(e.relatedTarget) && setTimeout(() => (open = false), 150)}>
  <span class="glass"><Sym n="suche" size={18} /></span>
  <input
    bind:this={input}
    bind:value={q}
    oninput={() => { openOnType(); onInput(); }}
    onclick={openOnType}
    onfocus={onFieldFocus}
    onkeydown={onFieldKey}
    placeholder={(hasSearchServices ? t('Suchen in Diensten, Filmen, Serien, Dokumenten …') : t('Dienste suchen oder im Web suchen …')) + (shortcut ? `  ( ${shortcut} )` : '')}
    aria-label={t('Suche')}
    autocomplete="off"
    class:with-ai={ai && onAskAI}
  />
  {#if ai && onAskAI}
    <button class="ask-ai" class:shift={q && (view !== 'window' || anchored)} onclick={() => onAskAI(q.trim(), [])} title={t('KI-Chat öffnen')} aria-label={t('KI-Chat öffnen')}><Sym n="funke" /></button>
  {/if}
  {#if q && (view !== 'window' || anchored)}
    <button class="clear" onclick={() => reset({ focus: true })} aria-label={t('Suche leeren')} title={t('Suche leeren')}>
      <Sym n="kreuz" size={14} />
    </button>
  {/if}

  {#if shape === 'panel' && !q.trim()}
    <div class="panel inline card" tabindex="-1">
      {#if history && recent.length}
        <div class="section">{t('Zuletzt gesucht')}</div>
        {#each recent as r (r)}
          <button class="hit" onclick={() => { q = r; onInput(); input.focus(); }}><span class="jump" aria-hidden="true">↺</span> <span>{r}</span></button>
        {/each}
      {/if}
      {#if onJump && sections.length}
        <div class="section">{t('Springen zu')}</div>
        {#each sections as s (s.id)}
          <button class="hit" onclick={() => onJump(s.id)}><span class="jump" aria-hidden="true">↓</span> <span>{s.name}</span><span class="count">{s.count}</span></button>
        {/each}
      {/if}
    </div>
  {/if}
  {#if (open || shape === 'panel') && q.trim() && view === 'list'}
    <div class="panel card" class:inline={shape === 'panel'} tabindex="-1">
      {#if shortOffer}
        <button class="hit short" onclick={shorten}><span class="jump" aria-hidden="true"><Sym n="kopplung" /></span> <span class="grow">{t('Kurzlink erstellen mit {name}', { name: shortOffer })}<small>{pasted}</small></span><kbd>Enter</kbd></button>
      {/if}
      {#if tileHits.length}
        <div class="section">{t('Kacheln')}</div>
        {#each tileHits as hit}
          <a class="hit" href={tileHref(hit, local)} target={newTab && !isAppLink(tileHref(hit, local)) ? '_blank' : undefined} rel="noopener noreferrer" onclick={() => { remember(); setTimeout(reset); }}>
            <Icon icon={hit.icon} name={hit.name} favicon={faviconUrl(hit)} size={24} /> <span class="grow">{hit.name}{#if hit.boardName}<small>{hit.boardName}</small>{/if}</span>
          </a>
        {/each}
      {/if}
      {#if groupHits.length}
        <div class="section">{t('Gruppen')}</div>
        {#each groupHits as s (s.id)}
          <button class="hit" onclick={() => jump(s.id)}><span class="jump" aria-hidden="true">↓</span> <span>{s.name}</span><span class="count">{t('{n} Kacheln', { n: s.count })}</span></button>
        {/each}
      {/if}

      {#each groups as g}
        {@const tile = tileById[g.tileId]}
        {#if g.items?.length || g.error}
          <div class="section"><Icon icon={g.icon} name={g.name} favicon={faviconUrl(tile)} size={16} /> {g.name}{#if g.board}<span class="count">{g.board}</span>{/if}</div>
          {#if g.error}
            <div class="err">{g.error}</div>
          {:else}
            <div class="remote">
              {#each g.items as it}
                <div class="remote-item">
                  {#if it.image}<img src={rewrite(it.image, tile, local)} alt="" loading="lazy" onerror={(e) => (e.currentTarget.style.visibility = 'hidden')} />{/if}
                  <div class="grow"><Widget widget={{ items: [it] }} onAction={makeAction(g.tileId)} {newTab} compact={false} link={(u) => rewrite(u, tile, local)} /></div>
                </div>
              {/each}
            </div>
          {/if}
        {/if}
      {/each}

      {#if loading}
        <div class="section muted">{t('Suche in deinen Diensten …')}</div>
      {:else if searchError}
        <div class="none err" role="alert"><Sym n="warnung" /> {t('Die Suche in deinen Diensten ist fehlgeschlagen')}: {searchError}</div>
      {:else if noHits.length}
        <div class="none">{t('Keine Treffer in')}: {noHits.join(', ')}</div>
      {/if}

      <button class="hit web" onclick={webSearch}><Sym n="globus" /> {t('Im Web suchen: „{q}“', { q: q.trim() })}</button>
    </div>
  {/if}

  {#if open && q.trim() && view === 'columns'}
    <!-- One column per service with hits; services without hits are named below. -->
    <div class="panel columns card" tabindex="-1">
      {#if shortOffer}
        <button class="hit short" onclick={shorten}><span class="jump" aria-hidden="true"><Sym n="kopplung" /></span> <span class="grow">{t('Kurzlink erstellen mit {name}', { name: shortOffer })}<small>{pasted}</small></span><kbd>Enter</kbd></button>
      {/if}
      <div class="cols">
        {#if tileHits.length}
          <div class="col">
            <div class="col-head">{t('Kacheln')} <span class="count">{tileHits.length}</span></div>
            {#each tileHits as hit}
              <a class="hit" href={tileHref(hit, local)} target={newTab && !isAppLink(tileHref(hit, local)) ? '_blank' : undefined} rel="noopener noreferrer" onclick={() => { remember(); setTimeout(reset); }}>
                <Icon icon={hit.icon} name={hit.name} favicon={faviconUrl(hit)} size={24} /> <span class="grow">{hit.name}{#if hit.boardName}<small>{hit.boardName}</small>{/if}</span>
              </a>
            {/each}
          </div>
        {/if}
        {#if groupHits.length}
          <div class="col">
            <div class="col-head">{t('Gruppen')} <span class="count">{groupHits.length}</span></div>
            {#each groupHits as s (s.id)}
              <button class="hit" onclick={() => jump(s.id)}><span class="jump" aria-hidden="true">↓</span> <span>{s.name}</span><span class="count">{t('{n} Kacheln', { n: s.count })}</span></button>
            {/each}
          </div>
        {/if}
        {#each groups.filter((g) => g.items?.length || g.error) as g (g.tileId)}
          {@const tile = tileById[g.tileId]}
          <div class="col">
            <div class="col-head"><Icon icon={g.icon} name={g.name} favicon={faviconUrl(tile)} size={18} /> {g.name}{#if g.board} · {g.board}{/if} <span class="count">{g.items?.length || 0}</span></div>
            {#if g.error}
              <div class="err">{g.error}</div>
            {:else}
              {#each g.items as it}
                <div class="remote-item">
                  {#if it.image}<img src={rewrite(it.image, tile, local)} alt="" loading="lazy" onerror={(e) => (e.currentTarget.style.visibility = 'hidden')} />{/if}
                  <div class="grow"><Widget widget={{ items: [it] }} onAction={makeAction(g.tileId)} {newTab} compact={false} link={(u) => rewrite(u, tile, local)} /></div>
                </div>
              {/each}
            {/if}
          </div>
        {/each}
        {#if loading}
          <div class="col pending"><div class="col-head muted">{t('Suche in deinen Diensten …')}</div></div>
        {/if}
      </div>
      {#if searchError}
        <div class="none err" role="alert"><Sym n="warnung" /> {t('Die Suche in deinen Diensten ist fehlgeschlagen')}: {searchError}</div>
      {/if}
      {#if !loading && noHits.length}
        <div class="none">{t('Keine Treffer in')}: {noHits.join(', ')}</div>
      {/if}
      <button class="hit web" onclick={webSearch}><Sym n="globus" /> {t('Im Web suchen: „{q}“', { q: q.trim() })}</button>
    </div>
  {/if}
</div>
{/if}

{#if windowOpen}
  <SearchWindow bind:this={win} {waitText} onHold={() => (held = true)} bind:q {ai} onAskAI={(question, hits) => { reset(); onAskAI?.(question, hits); }} {anchored} {input} {parsed} {tileHits} {groupHits} sections={onJump ? sections : []} {groups} {loading} {searchError} {noHits} {tileById} {defs} {tiles} {local} {newTab} {recent} {hasSearchServices}
    {onInput} {makeAction} {webSearch} {openUrl} onJump={jump} onForget={forget} onClose={() => reset()}
    {shortOffer} link={pasted} onShorten={shorten} />
{/if}

{#if shortUrl}
  <ShortLinkDialog url={shortUrl} onClose={() => (shortUrl = '')} />
{/if}

<style>
  .hit.short { width: 100%; text-align: left; border: 0; background: color-mix(in srgb, var(--accent) 12%, transparent); margin-bottom: 4px; }
  .hit.short .grow { flex: 1; min-width: 0; display: grid; }
  .hit.short small { color: var(--muted); font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hit.short kbd { font-size: 12px; opacity: .7; }
  .ask-ai { position: absolute; right: 8px; top: 50%; transform: translateY(-50%); width: 30px; height: 30px; padding: 0; justify-content: center; border: 0; background: transparent; font-size: 16px; opacity: .8; }
  .ask-ai:hover { opacity: 1; background: color-mix(in srgb, var(--accent) 16%, transparent); }
  .ask-ai.shift { right: 40px; }
  input.with-ai { padding-right: 76px; }
  .search { position: relative; width: 100%; max-width: 620px; }
  /* Tall panel: field on top, hits below, scrolling inside the panel. */
  /* Like a sidebar: stays in view while the page scrolls past its block. */
  .search.tall { max-width: none; height: 100%; max-height: calc(100dvh - 32px); position: sticky; top: 16px; display: flex; flex-direction: column; gap: 8px; }
  .search.tall > input { flex: none; }
  .search.tall .glass { top: 22px; }
  .search.tall .ask-ai, .search.tall .clear { top: 22px; }
  .panel.inline { position: static; flex: 1; min-height: 0; max-height: none; align-content: start; background: var(--surface); backdrop-filter: blur(14px); }
  .search-icon { width: 100%; height: 100%; min-height: 40px; padding: 0; display: grid; place-items: center; border-radius: 14px; background: var(--surface); backdrop-filter: blur(14px); border-color: var(--border); color: var(--muted); }
  .search-icon:hover { color: var(--text); }
  .glass { position: absolute; z-index: 1; display: grid; left: 14px; top: 50%; transform: translateY(-50%); color: var(--muted); pointer-events: none; }
  input { padding: 12px 44px 12px 40px; border-radius: 14px; background: var(--surface); backdrop-filter: blur(14px); border-color: var(--border); }
  /* Empties the field; only there while something is typed. */
  .clear {
    position: absolute; right: 8px; top: 50%; transform: translateY(-50%); width: 28px; height: 28px; padding: 0;
    display: grid; place-items: center; border-radius: 50%; border: 0; background: var(--surface-2); color: var(--muted);
  }
  .clear:hover { color: var(--text); background: var(--border-strong); }
  .panel {
    position: absolute; top: calc(100% + 6px); left: 0; right: 0; z-index: 40; background: var(--surface-solid);
    padding: 8px; max-height: min(70vh, 640px); overflow-y: auto; display: grid; gap: 2px;
  }
  /* Columns: wider than the field, centred under it. */
  .panel.columns { left: 50%; right: auto; width: min(1180px, calc(100vw - 32px)); transform: translateX(-50%); padding: 12px; gap: 8px; }
  .cols { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 10px; align-items: start; }
  .col { background: var(--surface-2); border: 1px solid var(--border); border-radius: var(--r-md); padding: 8px; display: grid; gap: 4px; min-width: 0; }
  .col-head { display: flex; gap: 6px; align-items: center; font-weight: 600; font-size: 13.5px; padding: 2px 4px 6px; border-bottom: 1px solid var(--border); margin-bottom: 2px; }
  .count { margin-left: auto; font-weight: 400; font-size: 12px; color: var(--muted); }
  .col.pending { border-style: dashed; }
  .section { display: flex; gap: 6px; align-items: center; font-size: 12px; color: var(--muted); padding: 10px 8px 4px; }
  .hit { display: flex; gap: 10px; align-items: center; padding: 8px; border-radius: var(--r-sm); border: 0; background: none; text-align: left; width: 100%; }
  .hit:hover, .hit:focus { background: var(--surface-2); }
  .col .hit:hover, .col .hit:focus { background: var(--surface); }
  .web { color: var(--muted); margin-top: 4px; border-top: 1px solid var(--border); border-radius: 0 0 10px 10px; }
  .remote { padding: 0 8px; }
  .remote-item { display: flex; gap: 10px; align-items: center; }
  .remote-item img { width: 32px; height: 48px; object-fit: cover; border-radius: 4px; flex: none; }
  .grow { flex: 1; min-width: 0; }
  .none { font-size: 12.5px; color: var(--muted); padding: 8px 8px 2px; }
  .err { font-size: 12.5px; color: var(--bad-text); padding: 0 8px 6px; }
  .jump { width: 24px; text-align: center; color: var(--accent-text); font-weight: 700; }
  .hit .count { margin-left: auto; }
</style>

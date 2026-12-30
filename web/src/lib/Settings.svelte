<script>
  import { tick } from 'svelte';
  import { put } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import Modal from './Modal.svelte';
  import Sym from './Sym.svelte';
  import SettingsGeneral from './SettingsGeneral.svelte';
  import SettingsLook from './SettingsLook.svelte';
  import SettingsBoards from './SettingsBoards.svelte';
  import SettingsSearch from './SettingsSearch.svelte';
  import SettingsNotify from './SettingsNotify.svelte';
  import SettingsKeys from './SettingsKeys.svelte';
  import SettingsDevice from './SettingsDevice.svelte';
  import SettingsAccount from './SettingsAccount.svelte';
  import SettingsAi from './SettingsAi.svelte';
  import SettingsServer from './SettingsServer.svelte';
  import SettingsInfo from './SettingsInfo.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetSwitch from './SetSwitch.svelte';
  import Users from './Users.svelte';
  import Rules from './Rules.svelte';
  import SettingsConnect from './SettingsConnect.svelte';

  // The settings window: the areas on the left, the open one on the right.
  // Each area is a component of its own (Settings….svelte), built from the
  // same parts (SetGroup, SetRow, SetSwitch, SetChoice; styles in app.css).
  // section: the area to open first, e.g. "notify".
  let { settings, boards = [], boardId, notify = {}, docker = false, username, role = 'admin', sso = null, ai = null, photoTiles = [], groups = [], debug = false, debugForced = false, section = '', update = null, version = '', system = {}, onClose, onSaved, onSwitchBoard, onTour = null } = $props();
  // svelte-ignore state_referenced_locally
  const admin = role === 'admin';

  // svelte-ignore state_referenced_locally
  let s = $state({
    title: 'Heimdeck', theme: 'auto', accent: '#5b8cff', background: '', searchEngine: 'duckduckgo', searchUrl: '',
    openInNewTab: 'true', showGreeting: 'true', showUptime: 'true', localHosts: '', uniformTiles: 'false',
    ntfyUrl: '', notifyAfter: '2', notifyRecovery: 'true', notifyExternal: 'true', dockerUpdates: 'false', dockerControl: 'false',
    ...$state.snapshot(settings),
  });
  // svelte-ignore state_referenced_locally
  s.tileLayout ||= settings.uniformTiles === 'true' ? 'uniform' : 'auto';

  // Every change is saved right away – there are no Save buttons to forget.
  // A short "Saved" next to the area's name confirms it.
  let savedFlash = $state(false);
  let flashTimer;
  function flash() {
    savedFlash = true;
    clearTimeout(flashTimer);
    flashTimer = setTimeout(() => (savedFlash = false), 1800);
  }
  async function saveSetting(change) {
    const before = Object.fromEntries(Object.keys(change).map((k) => [k, s[k]]));
    Object.assign(s, change);
    try {
      await put('/settings', change);
      flash();
      onSaved({ keepOpen: true });
      return true;
    } catch (err) {
      Object.assign(s, before); // shows what is saved
      toast(err.message, 'bad');
      return false;
    }
  }
  // What every area gets: the settings and how to save them.
  const ctx = {
    s,
    saveSetting,
    flash,
    onSaved: (o) => onSaved(o),
    // A switch that could not be saved goes back to where it was.
    setFlag: (key) => async (e) => {
      const box = e.target;
      if (!(await saveSetting({ [key]: String(box.checked) }))) box.checked = !box.checked;
    },
    // For text fields: saved when the field is left or Enter is pressed.
    saveField: (key) => () => saveSetting({ [key]: (s[key] || '').trim() }),
  };

  // The areas, sorted by whom they concern. Phones first show the list, then
  // one area with a back arrow.
  const AREAS = [
    { title: '', items: [
      { id: 'general', label: 'Allgemein', icon: 'regler' },
      { id: 'look', label: 'Aussehen', icon: 'farbe' },
      { id: 'boards', label: 'Dashboards', icon: 'kacheln' },
      { id: 'search', label: 'Suche', icon: 'suche' },
      { id: 'ai', label: 'KI', icon: 'funke' },
    ] },
    { title: 'Meldungen und Abläufe', items: [
      { id: 'notify', label: 'Benachrichtigungen', icon: 'glocke' },
      { id: 'auto', label: 'Automationen', icon: 'blitz' },
      { id: 'connect', label: 'Externe Programme', icon: 'stecker' },
    ] },
    { title: 'Konto und Gerät', items: [
      { id: 'account', label: 'Konto und Sicherung', icon: 'mensch' },
      { id: 'keys', label: 'Tastenkürzel', icon: 'tastatur' },
      { id: 'wall', label: 'Dieses Gerät', icon: 'tablet' },
    ] },
    { title: 'Server', items: [
      { id: 'users', label: 'Benutzerverwaltung', icon: 'menschen' },
      { id: 'network', label: 'Netzwerk und Docker', icon: 'speicher' },
      { id: 'info', label: 'Info', icon: 'info' },
    ] },
  ];
  // svelte-ignore state_referenced_locally
  const allowed = { users: admin, network: admin, ai: admin || !!ai, auto: admin || settings.automationsAdmins !== 'true' };
  const areas = AREAS.map((a) => ({ ...a, items: a.items.filter((x) => allowed[x.id] !== false) }));
  const all = areas.flatMap((a) => a.items);

  const phone = () => matchMedia('(max-width: 640px)').matches;
  // svelte-ignore state_referenced_locally
  let current = $state(all.some((x) => x.id === section) ? section : phone() ? '' : 'general');
  // Opened on a narrow window (the list only) and then widened: show an area.
  $effect(() => {
    const m = matchMedia('(max-width: 640px)');
    const wide = () => !m.matches && !current && (current = 'general');
    m.addEventListener('change', wide);
    return () => m.removeEventListener('change', wide);
  });
  let area = $derived(all.find((x) => x.id === current));
  let lookPage = $state('theme');
  let pane;
  function open(id) {
    current = id;
    pane?.scrollTo(0, 0);
  }

  // Searching the settings: every area is rendered (closed ones hidden), so the
  // search looks at the real, translated names. A hit opens its area and shows it.
  let query = $state('');
  let sectionEls = {};
  let hits = $derived.by(() => {
    const q = query.trim().toLowerCase();
    if (!q) return [];
    return all.map((x) => {
      const rows = [...(sectionEls[x.id]?.querySelectorAll('[data-set]') || [])]
        .filter((el) => el.dataset.set && el.textContent.concat(' ', el.dataset.set).toLowerCase().includes(q))
        // Those with the word in their name first, then those that only mention it.
        .sort((a, b) => b.dataset.set.toLowerCase().includes(q) - a.dataset.set.toLowerCase().includes(q));
      return { ...x, rows: rows.slice(0, 6), area: t(x.label).toLowerCase().includes(q) };
    }).filter((x) => x.area || x.rows.length);
  });
  async function show(id, el) {
    current = id;
    const page = el.closest('[data-page]')?.dataset.page;
    if (page) lookPage = page;
    await tick();
    el.scrollIntoView({ block: 'center' });
    el.classList.remove('set-found');
    void el.offsetWidth;
    el.classList.add('set-found');
  }

  // A workflow being edited is asked about before the window takes it along.
  let rulesView = $state();
  async function close() {
    if (!rulesView || (await rulesView.mayClose())) onClose();
  }
</script>

<Modal title={t('Einstellungen')} onClose={close} size="settings">
  <div class="settings" class:list={!current}>
    <nav class="side" aria-label={t('Bereiche')}>
      <div class="find"><Sym n="suche" size={16} /><input type="search" bind:value={query} placeholder={t('Suchen')} aria-label={t('Einstellung suchen …')} /></div>
      {#if query.trim()}
        {#each hits as x (x.id)}
          <button class="nav" class:on={current === x.id} onclick={() => open(x.id)}><Sym n={x.icon} size={18} /><span class="label">{t(x.label)}</span></button>
          {#each x.rows as el (el)}<button class="hit" onclick={() => show(x.id, el)}>{el.dataset.set}</button>{/each}
        {:else}
          <p class="none">{t('Nichts gefunden.')}</p>
        {/each}
      {:else}
        {#each areas as a (a.title)}
          {#if a.title}<div class="title">{t(a.title)}</div>{/if}
          {#each a.items as x (x.id)}
            <button class="nav" class:on={current === x.id} onclick={() => open(x.id)} aria-current={current === x.id ? 'page' : undefined}>
              <Sym n={x.icon} size={18} /><span class="label">{t(x.label)}</span>{#if x.id === 'info' && update}<span class="dot" title={t('Update verfügbar')}></span>{/if}<span class="chev"><Sym n="rechts" size={16} /></span>
            </button>
          {/each}
        {/each}
      {/if}
    </nav>

    <div class="pane set-ui" bind:this={pane}>
      {#if area}
        <div class="head">
          <button class="back ghost icon" onclick={() => (current = '')} aria-label={t('Zurück')} title={t('Zurück')}><Sym n="links" /></button>
          <h3>{t(area.label)}</h3>
          <span class="saved" class:show={savedFlash} aria-live="polite">{#if savedFlash}<Sym n="haken" size={16} /> {t('Gespeichert')}{/if}</span>
        </div>
      {/if}

      <section hidden={current !== 'general'} bind:this={sectionEls.general}><SettingsGeneral {ctx} /></section>
      <section hidden={current !== 'look'} bind:this={sectionEls.look}><SettingsLook {ctx} {boards} {boardId} {photoTiles} bind:page={lookPage} /></section>
      <section hidden={current !== 'boards'} bind:this={sectionEls.boards}><SettingsBoards {ctx} {boards} {boardId} {groups} {photoTiles} {onSwitchBoard} {onClose} /></section>
      <section hidden={current !== 'search'} bind:this={sectionEls.search}><SettingsSearch {ctx} /></section>
      {#if allowed.ai}<section hidden={current !== 'ai'} bind:this={sectionEls.ai}><SettingsAi {ctx} {ai} {admin} /></section>{/if}
      <section hidden={current !== 'notify'} bind:this={sectionEls.notify}><SettingsNotify {ctx} {notify} {ai} /></section>
      {#if allowed.auto}
        <section hidden={current !== 'auto'} bind:this={sectionEls.auto}>
          <Rules active={current === 'auto'} {ai} bind:this={rulesView} />
          {#if admin}
            <SetGroup title={t('Rechte')}>
              <SetSwitch label={t('Automationen nur für Admins')} help={t('Dann können nur Admins Workflows und Szenen anlegen und nutzen – auch über Telegram und Szenen-Kacheln. Workflows anderer Konten bleiben gespeichert, laufen aber nicht, bis du das wieder ausschaltest.')} checked={s.automationsAdmins === 'true'} onChange={ctx.setFlag('automationsAdmins')} />
            </SetGroup>
          {/if}
        </section>
      {/if}
      <section hidden={current !== 'connect'} bind:this={sectionEls.connect}><SettingsConnect active={current === 'connect'} canRun={allowed.auto} /></section>
      <section hidden={current !== 'account'} bind:this={sectionEls.account}><SettingsAccount {ctx} {username} {admin} {sso} {boards} {boardId} /></section>
      <section hidden={current !== 'keys'} bind:this={sectionEls.keys}><SettingsKeys {ctx} {settings} /></section>
      <section hidden={current !== 'wall'} bind:this={sectionEls.wall}><SettingsDevice /></section>
      {#if admin}
        <section hidden={current !== 'users'} bind:this={sectionEls.users}><Users /></section>
        <section hidden={current !== 'network'} bind:this={sectionEls.network}><SettingsServer {ctx} {docker} {debug} {debugForced} /></section>
      {/if}
      <section hidden={current !== 'info'} bind:this={sectionEls.info}><SettingsInfo {ctx} {version} {system} {update} {debug} {onTour} /></section>
    </div>
  </div>
</Modal>

<style>
  /* The areas on the left, the open one on the right; both scroll on their own. */
  .settings { display: grid; grid-template-columns: 240px minmax(0, 1fr); height: 100%; min-height: 0; }
  .side { border-right: 1px solid var(--border); padding: 12px; display: flex; flex-direction: column; gap: 2px; overflow-y: auto; min-height: 0; }
  .find { position: relative; margin-bottom: 8px; color: var(--muted); }
  .find > :global(.sym) { position: absolute; left: 11px; top: 50%; transform: translateY(-50%); pointer-events: none; }
  .find input { padding-left: 34px; }
  .title { padding: 16px 10px 6px; font-size: 12px; font-weight: 500; color: var(--muted); }
  .nav { display: flex; align-items: center; justify-content: flex-start; gap: 10px; width: 100%; height: var(--h); flex: none; border: 0; background: none; padding: 0 10px; text-align: left; font-size: 14px; }
  .nav > :global(.sym) { color: var(--muted); }
  .nav:hover, .hit:hover { background: var(--surface-2); }
  .nav.on { background: color-mix(in srgb, var(--accent) 16%, transparent); font-weight: 500; }
  .nav.on > :global(.sym) { color: var(--accent-text); }
  .label { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .hit { display: block; width: 100%; flex: none; min-height: 0; height: auto; border: 0; background: none; padding: 6px 10px 6px 38px; text-align: left; font-size: 13px; color: var(--muted); }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--bad); flex: none; }
  .chev { display: none; color: var(--muted); }
  .none { padding: 4px 10px; font-size: 13px; color: var(--muted); }
  .pane { overflow-y: auto; overscroll-behavior: contain; padding: 0 24px 32px; min-height: 0; }
  .head { position: sticky; top: 0; z-index: 25; display: flex; align-items: center; gap: 8px; padding: 14px 0; background: var(--surface-solid); }
  .head h3 { margin: 0; font-size: 20px; font-weight: 600; flex: 1; min-width: 0; }
  .saved { font-size: 13px; color: var(--ok-text); opacity: 0; transition: opacity .2s; display: inline-flex; align-items: center; gap: 6px; }
  .saved.show { opacity: 1; }
  .back { display: none; }
  section { display: grid; gap: 24px; align-content: start; max-width: 880px; }
  section[hidden] { display: none; }
  /* Phones: the list of areas first; an area opens full-width with a back arrow. */
  @media (max-width: 640px) {
    .settings { grid-template-columns: minmax(0, 1fr); }
    .settings.list .pane, .settings:not(.list) .side { display: none; }
    .side { border-right: 0; padding: 4px 16px 16px; }
    .nav { min-height: 48px; }
    .nav.on { background: none; font-weight: 400; }
    .chev { display: inline-flex; }
    .pane { padding: 0 16px 24px; }
    .back { display: inline-grid; margin-left: -8px; }
    .head { padding: 6px 0 10px; }
  }
</style>

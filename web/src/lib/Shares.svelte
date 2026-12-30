<script>
  import { keepIn } from './keepIn.js';
  import SetGroup from './SetGroup.svelte';
  import BoardIcon from './BoardIcon.svelte';
  import Sym from './Sym.svelte';
  // Sharing dashboards: offer your own to other accounts (they have to accept;
  // they can look but not change anything, buttons only if you allow it), and
  // the dashboards others shared with you.
  import { get, put, del, post } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import LoadError from './LoadError.svelte';
  import { confirmDialog } from './dialog.svelte.js';
  import { BLOCK_TYPES } from './infoBlocks.js';

  let { boards = [], groups = [], pageLayout = '', onSaved, onSwitchBoard, onClose } = $props();

  let people = $state([]);
  let incoming = $state([]);
  let outgoing = $state([]);
  let loaded = $state(false);
  let picking = $state(0); // board whose "share with" choice is open
  let groupsIn = $state([]);
  let groupsOut = $state([]);
  // Sharing single groups of one dashboard: which groups, with whom, buttons or not.
  let groupPick = $state({ board: 0, groups: [], user: 0, actions: false });

  let failed = $state('');
  async function load() {
    failed = '';
    try {
      const [p, s] = await Promise.all([get('/people'), get('/shares')]);
      people = p;
      incoming = s.incoming;
      outgoing = s.outgoing;
      groupsIn = s.groupsIncoming || [];
      groupsOut = s.groupsOutgoing || [];
      loaded = true;
    } catch (e) {
      failed = e.message;
      if (loaded) toast(e.message, 'bad'); // what is shown stays
    }
  }
  load();

  const sharesOf = (b) => outgoing.filter((s) => s.boardId === b.id);
  const notYet = (b) => people.filter((p) => !sharesOf(b).some((s) => s.userId === p.id));

  // What one person sees of a dashboard: its groups, and the info blocks of its
  // free arrangement. Opened before the first share goes out (fresh) and later
  // from the person's row, where every change is saved at once.
  let areas = $state(null); // { board, user, name, hidden: [], actions, fresh }
  let layouts = $derived.by(() => { try { return JSON.parse(pageLayout || '{}') || {}; } catch { return {}; } });
  const layoutOf = (b) => { const l = layouts.boards?.[b.id] || layouts.all; return l?.mode === 'free' ? l : null; };
  const blockHint = (x) => String(x.opt?.text || x.opt?.place || x.opt?.label || '').replace(/\s+/g, ' ').slice(0, 60);
  const areasOf = (b) => [
    ...groupsOf(b).map((g) => ({ id: 'g' + g.id, icon: 'kacheln', name: g.name, hint: '' })),
    ...Object.entries(layoutOf(b)?.blocks || {}).filter(([, x]) => BLOCK_TYPES[x.type])
      .map(([id, x]) => ({ id, icon: BLOCK_TYPES[x.type].icon, name: t(BLOCK_TYPES[x.type].name), hint: blockHint(x) })),
  ];
  // Only what still exists counts.
  const hiddenOf = (b, s) => (s.hidden || []).filter((id) => areasOf(b).some((a) => a.id === id));
  function openAreas(b, s) {
    areas = areas?.board === b.id && areas.user === s.userId ? null : { board: b.id, user: s.userId, name: s.username, hidden: [...(s.hidden || [])], actions: s.actions, fresh: false };
  }
  async function setArea(id, box) {
    const before = areas.hidden;
    const hidden = box.checked ? before.filter((x) => x !== id) : [...before, id];
    areas.hidden = hidden;
    if (areas.fresh) return;
    const { board, user, actions } = areas;
    try {
      await put(`/boards/${board}/shares/${user}`, { actions, hidden });
      await load();
    } catch (e) {
      if (areas?.user === user && areas.board === board) areas.hidden = before;
      box.checked = !box.checked;
      toast(e.message, 'bad');
    }
  }
  function startShare(b, p) {
    picking = 0;
    areas = { board: b.id, user: p.id, name: p.username, hidden: [], actions: false, fresh: true };
  }

  async function share(b, p) {
    try {
      await put(`/boards/${b.id}/shares/${p.id}`, { actions: areas.actions, hidden: areas.hidden });
      areas = null;
      toast(t('„{board}“ an {name} freigegeben – sobald angenommen, erscheint es dort.', { board: t(b.name), name: p.username }));
      load();
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  // box: the switch goes back when it was not saved.
  async function setActions(s, box) {
    const on = box.checked;
    try {
      await put(`/boards/${s.boardId}/shares/${s.userId}`, { actions: on });
      if (areas?.board === s.boardId && areas.user === s.userId) areas.actions = on;
      load();
    } catch (e) {
      box.checked = !on;
      toast(e.message, 'bad');
    }
  }
  async function unshare(s) {
    const ok = await confirmDialog(t('Freigabe von „{board}“ für {name} beenden?', { board: t(s.boardName), name: s.username }), { confirmLabel: t('Beenden') });
    if (!ok) return;
    try {
      await del(`/boards/${s.boardId}/shares/${s.userId}`);
      if (areas?.board === s.boardId && areas.user === s.userId) areas = null;
      load();
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  const groupsOf = (b) => groups.filter((g) => g.boardId === b.id);
  const groupSharesOf = (b) => groupsOut.filter((s) => s.boardId === b.id);
  function openGroupPick(b) {
    groupPick = groupPick.board === b.id ? { board: 0, groups: [], user: 0, actions: false } : { board: b.id, groups: [], user: people[0]?.id || 0, actions: false };
  }
  function toggleGroup(id, on) {
    groupPick.groups = on ? [...groupPick.groups, id] : groupPick.groups.filter((g) => g !== id);
  }
  async function shareGroups() {
    const p = people.find((x) => x.id === Number(groupPick.user));
    if (!p || !groupPick.groups.length) return;
    try {
      await put('/groups/shares', { groups: groupPick.groups, user: p.id, actions: groupPick.actions });
      toast(t('{n} Gruppen an {name} freigegeben – sobald angenommen, erscheinen sie dort.', { n: groupPick.groups.length, name: p.username }));
      groupPick = { board: 0, groups: [], user: 0, actions: false };
      load();
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function setGroupActions(s, box) {
    const on = box.checked;
    try {
      await put('/groups/shares', { groups: [s.groupId], user: s.userId, actions: on });
      load();
    } catch (e) {
      box.checked = !on;
      toast(e.message, 'bad');
    }
  }
  async function unshareGroup(s, mine = true) {
    const ok = await confirmDialog(mine ? t('Freigabe der Gruppe „{group}“ für {name} beenden?', { group: s.groupName, name: s.username }) : t('Gruppe „{group}“ von {name} nicht mehr anzeigen?', { group: s.groupName, name: s.owner }), { confirmLabel: t('Beenden') });
    if (!ok) return;
    try {
      await del(`/groups/${s.groupId}/shares/${s.userId}`);
      await load();
      if (!mine) onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function acceptGroup(s) {
    try {
      await post(`/groups/${s.groupId}/accept`);
      await load();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function accept(s) {
    try {
      await post(`/boards/${s.boardId}/accept`);
      toast(t('„{board}“ ist jetzt in deiner Dashboard-Liste.', { board: t(s.boardName) }));
      await load();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function leave(s) {
    if (s.accepted) {
      const ok = await confirmDialog(t('„{board}“ von {name} nicht mehr anzeigen?', { board: t(s.boardName), name: s.owner }), { confirmLabel: t('Entfernen') });
      if (!ok) return;
    }
    try {
      await del(`/boards/${s.boardId}/shares/${s.userId}`);
      await load();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
</script>

<svelte:window onclick={(e) => picking && !e.target.closest('.pick') && (picking = 0)} />

{#snippet areaPick(b)}
  <div class="areas">
    <div class="a-head">
      <b>{t('Was {name} sieht', { name: areas.name })}</b>
      <span class="help">{t('Ausgeschaltetes wird gar nicht erst übertragen – auch nicht in der Suche oder an die KI der Person. Neue Gruppen und Blöcke sind zuerst sichtbar.')}</span>
    </div>
    <div class="a-list">
      {#each areasOf(b) as a (a.id)}
        <label class="area">
          <Sym n={a.icon} size={18} />
          <span class="a-name">{a.name}{#if a.hint}<span class="help">{a.hint}</span>{/if}</span>
          <input class="switch" type="checkbox" role="switch" checked={!areas.hidden.includes(a.id)} onchange={(e) => setArea(a.id, e.currentTarget)} />
        </label>
      {:else}
        <span class="help">{t('Auf diesem Dashboard gibt es noch keine Gruppen oder Blöcke.')}</span>
      {/each}
    </div>
    {#if areas.fresh}
      <div class="a-foot">
        <label class="check small-check"><input type="checkbox" bind:checked={areas.actions} /> {t('darf Knöpfe benutzen')}</label>
        <span class="spacer"></span>
        <button onclick={() => (areas = null)}>{t('Abbrechen')}</button>
        <button class="primary" onclick={() => share(b, { id: areas.user, username: areas.name })}>{t('Teilen')}</button>
      </div>
    {/if}
  </div>
{/snippet}

{#if failed && !loaded}<LoadError message={failed} onRetry={load} />{/if}
{#if loaded}
  {#if incoming.length || groupsIn.length}
  <SetGroup title={t('Mit dir geteilt')}>
    {#each incoming as s (s.boardId)}
      <div class="share in" class:pending={!s.accepted}>
        <span class="b-icon" aria-hidden="true"><BoardIcon icon={s.boardIcon} /></span>
        <div class="what">
          <b>{t(s.boardName)}</b>
          <span class="help">{t('von {name}', { name: s.owner })} · {s.accepted ? (s.actions ? t('ansehen und Knöpfe benutzen') : t('nur ansehen')) : t('wartet auf deine Zustimmung')}</span>
        </div>
        <div class="acts">
          {#if s.accepted}
            <button onclick={() => { onSwitchBoard(s.boardId); onClose(); }}>{t('Öffnen')}</button>
            <button onclick={() => leave(s)}>{t('Entfernen')}</button>
          {:else}
            <button class="primary" onclick={() => accept(s)}>{t('Annehmen')}</button>
            <button onclick={() => leave(s)}>{t('Ablehnen')}</button>
          {/if}
        </div>
      </div>
    {/each}
    {#each groupsIn as s (s.groupId)}
      <div class="share in" class:pending={!s.accepted}>
        <span class="b-icon" aria-hidden="true"><Sym n="menschen" /></span>
        <div class="what">
          <b>{s.groupName}</b>
          <span class="help">{t('Gruppe von {name}', { name: s.owner })} · {s.accepted ? (s.actions ? t('ansehen und Knöpfe benutzen') : t('nur ansehen')) : t('wartet auf deine Zustimmung')}</span>
        </div>
        <div class="acts">
          {#if s.accepted}
            <button onclick={() => { onSwitchBoard(-s.ownerId); onClose(); }}>{t('Öffnen')}</button>
            <button onclick={() => unshareGroup(s, false)}>{t('Entfernen')}</button>
          {:else}
            <button class="primary" onclick={() => acceptGroup(s)}>{t('Annehmen')}</button>
            <button onclick={() => unshareGroup(s, false)}>{t('Ablehnen')}</button>
          {/if}
        </div>
      </div>
    {/each}
  </SetGroup>
  {/if}

  <SetGroup title={t('Teilen')} note={people.length ? t('Geteilte Dashboards erscheinen bei der anderen Person erst, wenn sie zustimmt. Sie sieht deine Anordnung und die Bereiche, die du freigibst, und kann nichts verändern – Knöpfe wie Schalten oder Pausieren nur, wenn du sie erlaubst. Ausfall-Meldungen bekommst nur du.') : ''}>
  {#if !people.length}
    <p class="nobody">{t('Noch niemand zum Teilen da. Ein Admin kann unter „Benutzer“ weitere Personen einladen.')}</p>
  {:else}
    {#each boards as b (b.id)}
      <div class="board" data-set={t(b.name)}>
        <div class="b-head">
          <span class="b-icon" aria-hidden="true"><BoardIcon icon={b.icon} /></span>
          <b>{t(b.name)}</b>
          <span class="spacer"></span>
          {#if groupsOf(b).length}
            <button class:on={groupPick.board === b.id} onclick={() => openGroupPick(b)} aria-expanded={groupPick.board === b.id}><Sym n="kacheln" /> {t('Gruppen teilen …')}</button>
          {/if}
          {#if notYet(b).length}
            <div class="pick">
              <button onclick={() => (picking = picking === b.id ? 0 : b.id)} aria-expanded={picking === b.id}><Sym n="menschen" /> {t('Teilen mit …')}</button>
              {#if picking === b.id}
                <div class="menu card" role="menu" use:keepIn>
                  {#each notYet(b) as p (p.id)}
                    <button role="menuitem" onclick={() => startShare(b, p)}>{p.username}</button>
                  {/each}
                </div>
              {/if}
            </div>
          {/if}
        </div>
        {#if groupPick.board === b.id}
          <div class="group-pick">
            <span class="help">{t('Nur diese Gruppen teilen – der Rest des Dashboards bleibt privat:')}</span>
            <div class="group-list">
              {#each groupsOf(b) as g (g.id)}
                <label class="check"><input type="checkbox" checked={groupPick.groups.includes(g.id)} onchange={(e) => toggleGroup(g.id, e.currentTarget.checked)} /> {g.name}</label>
              {/each}
            </div>
            <div class="row">
              <select bind:value={groupPick.user} aria-label={t('Mit wem?')}>
                {#each people as p (p.id)}<option value={p.id}>{p.username}</option>{/each}
              </select>
              <label class="check small-check"><input type="checkbox" bind:checked={groupPick.actions} /> {t('darf Knöpfe benutzen')}</label>
              <span class="spacer"></span>
              <button class="primary" disabled={!groupPick.groups.length} onclick={shareGroups}>{groupPick.groups.length ? t('{n} Gruppen teilen', { n: groupPick.groups.length }) : t('Gruppen wählen')}</button>
            </div>
          </div>
        {/if}
        {#if areas?.fresh && areas.board === b.id}{@render areaPick(b)}{/if}
        {#each groupSharesOf(b) as s (s.groupId + ':' + s.userId)}
          <div class="share">
            <span class="avatar" aria-hidden="true">{s.username.slice(0, 1).toUpperCase()}</span>
            <div class="what">
              <b>{s.username} · <Sym n="kacheln" /> {s.groupName}</b>
              <span class="help"><Sym n={s.accepted ? 'haken' : 'sanduhr'} /> {s.accepted ? t('angenommen') : t('wartet auf Zustimmung')}</span>
            </div>
            <label class="check small-check"><input type="checkbox" checked={s.actions} onchange={(e) => setGroupActions(s, e.currentTarget)} /> {t('darf Knöpfe benutzen')}</label>
            <button class="ghost icon" onclick={() => unshareGroup(s)} title={t('Freigabe beenden')} aria-label={t('Freigabe beenden')}><Sym n="kreuz" /></button>
          </div>
        {/each}
        {#each sharesOf(b) as s (s.userId)}
          <div class="share">
            <span class="avatar" aria-hidden="true">{s.username.slice(0, 1).toUpperCase()}</span>
            <div class="what">
              <b>{s.username}</b>
              <span class="help"><Sym n={s.accepted ? 'haken' : 'sanduhr'} /> {s.accepted ? t('angenommen') : t('wartet auf Zustimmung')}{#if hiddenOf(b, s).length} · {t('{n} ausgeblendet', { n: hiddenOf(b, s).length })}{/if}</span>
            </div>
            <button class="a-open" class:on={areas?.board === b.id && areas.user === s.userId} aria-expanded={areas?.board === b.id && areas.user === s.userId} onclick={() => openAreas(b, s)}><Sym n="auge" /> {t('Bereiche …')}</button>
            <label class="check small-check"><input type="checkbox" checked={s.actions} onchange={(e) => setActions(s, e.currentTarget)} /> {t('darf Knöpfe benutzen')}</label>
            <button class="ghost icon" onclick={() => unshare(s)} title={t('Freigabe beenden')} aria-label={t('Freigabe beenden')}><Sym n="kreuz" /></button>
          </div>
          {#if areas && !areas.fresh && areas.board === b.id && areas.user === s.userId}{@render areaPick(b)}{/if}
        {/each}
      </div>
    {/each}
  {/if}
  </SetGroup>
{/if}

<style>
  .board { display: grid; gap: 10px; padding: 10px 16px; }
  .nobody { margin: 0; padding: 14px 16px; font-size: 13px; color: var(--muted); }
  .b-head { display: flex; align-items: center; gap: 8px; }
  .b-head { flex-wrap: wrap; }
  .group-pick { display: grid; gap: 8px; padding: 10px; border-radius: var(--r-sm); background: var(--surface-2); }
  .group-list { display: flex; flex-wrap: wrap; gap: 6px 16px; }
  .group-pick .row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  .group-pick select { width: auto; }
  .areas { display: grid; gap: 12px; padding: 12px; border-radius: var(--r-sm); background: var(--surface-2); }
  .a-head { display: grid; gap: 2px; }
  .a-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 4px 20px; }
  .area { display: flex; align-items: center; gap: 10px; min-height: var(--h); cursor: pointer; }
  .a-name { flex: 1; min-width: 0; display: grid; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .a-name .help { overflow: hidden; text-overflow: ellipsis; }
  .a-foot { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
  .share:has(.a-open) { grid-template-columns: 30px minmax(0, 1fr) auto auto auto; }
  .on { border-color: var(--accent); color: var(--accent-text); }
  .b-icon { width: 22px; text-align: center; }
  .share { display: grid; grid-template-columns: 30px minmax(0, 1fr) auto auto; gap: 12px; align-items: center; }
  .share.in { grid-template-columns: 30px minmax(0, 1fr) auto; padding: 10px 16px; }
  .share.in.pending { background: color-mix(in srgb, var(--accent) 10%, transparent); }
  .avatar { width: 30px; height: 30px; border-radius: 50%; display: grid; place-items: center; font-weight: 700; font-size: 13px; background: color-mix(in srgb, var(--accent) 22%, transparent); color: var(--accent-text); }
  .what { display: grid; min-width: 0; }
  .what b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .what .help { font-size: 12.5px; }
  .acts { display: flex; gap: 8px; }
  .small-check { font-size: 13px; white-space: nowrap; }
  .pick { position: relative; }
  .menu { position: absolute; right: 0; top: calc(100% + 4px); z-index: 5; min-width: 160px; padding: 6px; display: grid; gap: 2px; background: var(--surface-solid); }
  .menu button { border: 0; background: none; text-align: left; padding: 7px 10px; border-radius: var(--r-xs); }
  .menu button:hover { background: var(--surface-2); }
  @media (max-width: 640px) {
    .share { grid-template-columns: 30px minmax(0, 1fr) auto; }
    .share:has(.a-open) { grid-template-columns: 30px minmax(0, 1fr) auto; }
    .a-open { grid-column: 2 / -1; justify-self: start; }
    .share .small-check { grid-column: 2 / -1; }
    .share.in .acts { grid-column: 1 / -1; justify-content: flex-end; }
  }
</style>

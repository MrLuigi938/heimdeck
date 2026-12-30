<script>
  import BoardIcon from './BoardIcon.svelte';
  import SymText from './SymText.svelte';
  import Sym from './Sym.svelte';
  import Lazy, { fetchAhead } from './Lazy.svelte';
  import { get, post, put, del, setDebug } from './api.js';
  import { toast } from './toast.svelte.js';
  import Tile from './Tile.svelte';
  import FreeGrid, { byPosition } from './FreeGrid.svelte';
  import Search from './Search.svelte';
  import { importFile } from './importFile.js';
  import { browserNotify, checkAlerts } from './browserNotify.svelte.js';
  import Uptime from './Uptime.svelte';
  import Credit from './Credit.svelte';
  import { network, isLocal, setOverride, detectLocal } from './network.svelte.js';
  import { t, locale } from './i18n.svelte.js';
  import { promptDialog } from './dialog.svelte.js';
  import Modal from './Modal.svelte';
  import { focusTrap } from './focusTrap.js';
  import { ACTIONS, keymap, blocked, isBoardKey, keyLabel } from './shortcuts.js';
  import { applyTheme, activeSeason } from './themes.js';
  import { backgroundImages, pickBackground, backgroundTone } from './backgrounds.js';
  import { liveOf } from './live.js';
  import Ambient from './Ambient.svelte';
  import { setMotion } from './slowMotion.js';
  import PageGrid, { readingOrder } from './PageGrid.svelte';
  import { freeSpot } from './FreeGrid.svelte';
  import InfoBlock from './InfoBlock.svelte';
  import JumpBarBlock from './JumpBarBlock.svelte';
  import { wall } from './wall.svelte.js';
  import { undoStack } from './undo.svelte.js';
  import { applyTemplate, shareLayout, tighten } from './pageTemplates.js';
  import { BLOCK_TYPES, HIDEABLE, CHART_SOURCES, SYSTEM_SOURCES, blockOf, newBlockId, textRows } from './infoBlocks.js';
  import { confirmDialog } from './dialog.svelte.js';
  import { offerForget } from './forget.js';
  import { poll } from './poll.js';
  import { onDestroy, tick, untrack } from 'svelte';

  let data = $state(null);
  let status = $state({});
  let editMode = $state(false);
  let editing = $state(null); // tile object (or {groupId} for a new one)
  let showDiscover = $state(false);
  let showSettings = $state(false);
  let settingsSection = $state(''); // the area the settings open on, e.g. "notify"
  function openSettings(section = '') {
    settingsSection = section;
    showSettings = true;
  }
  let now = $state(new Date());
  let dragging = $state(null);
  let dropTarget = $state(null);
  let editingGroup = $state(null);
  let unlockPw = $state({});
  let showHidden = $state(readHidden());
  let boardMenu = $state(false);

  // The display view for a wall tablet: only with ?display in the address.
  let display = $state(new URLSearchParams(location.search).has('display'));
  let pageEl = $state();
  function leaveDisplay() {
    display = false;
    const url = new URL(location.href);
    url.searchParams.delete('display');
    history.replaceState(null, '', url);
  }
  // In the display view a tap stays here: links would leave the screen for good.
  function keepOnDisplay(e) {
    if (display && e.target.closest?.('a')) {
      e.preventDefault();
      e.stopPropagation();
    }
  }

  // The open dashboard: ?board=<id> in the address wins (for bookmarks),
  // otherwise the one last used in this browser.
  let boardId = $state(readBoard());
  function readBoard() {
    const fromUrl = Number(new URLSearchParams(location.search).get('board'));
    if (fromUrl) return fromUrl;
    try {
      return Number(localStorage.getItem('heimdeck-board')) || 0;
    } catch {
      return 0;
    }
  }
  function switchBoard(id) {
    boardId = id;
    boardMenu = false;
    try {
      localStorage.setItem('heimdeck-board', String(id));
    } catch {
      /* private mode */
    }
    const url = new URL(location.href);
    url.searchParams.delete('board');
    history.replaceState(null, '', url);
  }

  function readHidden() {
    try {
      return sessionStorage.getItem('heimdeck-show-hidden') === '1';
    } catch {
      return false;
    }
  }
  function toggleHidden() {
    showHidden = !showHidden;
    try {
      sessionStorage.setItem('heimdeck-show-hidden', showHidden ? '1' : '0');
    } catch {
      /* private mode */
    }
  }

  let settings = $derived(data?.settings || {});
  let defs = $derived(Object.fromEntries((data?.integrations || []).map((d) => [d.id, d])));
  let boards = $derived(data?.boards || []);
  let board = $derived(boards.find((b) => b.id === boardId) || boards[0]);
  // Page width: the dashboard's own, else the general one (normal = 1400 px).
  let pageWidth = $derived.by(() => {
    let per = {};
    try { per = JSON.parse(settings.pageWidthBoards || '{}') || {}; } catch {}
    return per[board?.id] || settings.pageWidth || 'normal';
  });
  // A dashboard someone else shared: only to look at, buttons only if allowed.
  let readOnly = $derived(!!board?.shared);
  let admin = $derived(data?.role === 'admin');
  $effect(() => {
    if (readOnly) editMode = false;
  });
  let ownBoards = $derived(boards.filter((b) => !b.shared));
  let sharedBoards = $derived(boards.filter((b) => b.shared));
  let boardGroups = $derived((data?.groups || []).filter((g) => g.boardId === board?.id));
  let allTiles = $derived(boardGroups.flatMap((g) => g.tiles));
  // Dashboards to take turns on the display, and the first weather tile for its clock.
  let displayBoards = $derived(ownBoards.filter((b) => (data?.groups || []).some((g) => g.boardId === b.id && g.tiles.length)));
  let displayWeather = $derived((data?.groups || []).flatMap((g) => g.tiles).find((x) => x.integration === 'weather') || null);
  let newTab = $derived(settings.openInNewTab !== 'false');
  let hasSearchServices = $derived(allTiles.some((t) => defs[t.integration]?.hasSearch));
  // Groups a tile can be moved to; with several dashboards labelled "Dashboard › Group", current one first.
  // Only groups on the user's own dashboards.
  let groupOptions = $derived.by(() => {
    const own = new Set(ownBoards.map((b) => b.id));
    const open = (data?.groups || []).filter((g) => !g.locked && own.has(g.boardId));
    const name = (g) => t(boards.find((b) => b.id === g.boardId)?.name || '');
    const sorted = [...open.filter((g) => g.boardId === board?.id), ...open.filter((g) => g.boardId !== board?.id)];
    return ownBoards.length > 1 ? sorted.map((g) => ({ ...g, name: `${name(g)} › ${g.name}` })) : sorted;
  });

  // Dashboards offered by others, waiting for an answer.
  async function answerShare(s, yes) {
    try {
      if (yes) await post(`/boards/${s.boardId}/accept`);
      else await del(`/boards/${s.boardId}/shares/${s.userId}`);
      await load();
      if (yes) {
        toast(t('„{board}“ ist jetzt in deiner Dashboard-Liste.', { board: t(s.boardName) }));
        switchBoard(s.boardId);
      }
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  // Single groups someone wants to share, one request per person.
  let groupAsks = $derived.by(() => {
    const by = new Map();
    for (const g of data?.groupRequests || []) {
      if (!by.has(g.ownerId)) by.set(g.ownerId, { ownerId: g.ownerId, owner: g.owner, actions: false, groups: [] });
      const a = by.get(g.ownerId);
      a.groups.push(g);
      a.actions ||= g.actions;
    }
    return [...by.values()];
  });
  async function answerGroups(ask, yes) {
    try {
      for (const g of ask.groups) {
        if (yes) await post(`/groups/${g.groupId}/accept`);
        else await del(`/groups/${g.groupId}/shares/${g.userId}`);
      }
      await load();
      if (yes) {
        toast(t('Die Gruppen von {name} sind jetzt in deiner Dashboard-Liste.', { name: ask.owner }));
        switchBoard(-ask.ownerId);
      }
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  // The groups to jump to from the search: the ones shown, hidden ones only while they are shown.
  let jumpTargets = $derived(
    orderedGroups.filter((g) => g.visibility !== 'hidden' || showHidden).map((g) => ({ id: g.id, name: g.name, count: g.tiles.length })),
  );
  // Jumping to a group works from the search ("Jump to"). On top, optionally:
  // a bar under the search on larger screens (setting jumpBar, off by default,
  // from three groups on) and on phones a round button that opens the groups
  // as a sheet (setting jumpButton, on by default).
  let showJumpBar = $derived(settings.jumpBar === 'true' && !narrow && jumpTargets.length >= 3 && !freePage);
  let jumpBarHeight = $state(0);
  let showJumpButton = $derived(settings.jumpButton !== 'false' && jumpTargets.length >= 2);
  let activeGroup = $state(0);
  let scrolledDown = $state(false);
  let jumpSheet = $state(false);
  let jumpBarEl = $state();
  // The jump bar as a block of the free page (block type "jumpbar"); the
  // setting jumpBar makes it stay at the top while scrolling.
  let blockBarEl = $state();
  let blockBarHeight = $state(0);
  let jumpSticky = $derived(settings.jumpBar === 'true');
  // The group being read: the last one whose title is above a line just below the bar.
  let barStuck = $state(false);
  let jumpLock = 0;
  function trackGroup() {
    scrolledDown = scrollY > 300;
    // Stuck to the top: the bar gets a background so the tiles below do not shine through.
    barStuck = !!jumpBarEl && scrollY > 0 && jumpBarEl.getBoundingClientRect().top <= 1;
    const bar = jumpBarEl || blockBarEl;
    // Right after a jump the chosen group stays marked, even if the page cannot scroll that far.
    if (Date.now() < jumpLock) return;
    // Groups jumped to land 16px below the bar (scroll-margin-top), safely above this edge.
    const edge = Math.max(bar?.getBoundingClientRect().bottom || 0, 0) + 48;
    let current = 0;
    for (const g of jumpTargets) {
      const el = document.getElementById(`group-${g.id}`);
      if (el && el.getBoundingClientRect().top <= edge) current = g.id;
    }
    // At the very bottom the last groups can never reach the top: then the last one counts.
    if (innerHeight + scrollY >= document.documentElement.scrollHeight - 4 && jumpTargets.length) current = jumpTargets[jumpTargets.length - 1].id;
    activeGroup = current;
  }
  let trackFrame = 0;
  const onPageScroll = () => {
    cancelAnimationFrame(trackFrame);
    trackFrame = requestAnimationFrame(trackGroup);
  };
  $effect(() => {
    jumpTargets;
    trackGroup();
  });
  // The marked group stays in view in the bar, which scrolls sideways.
  $effect(() => {
    activeGroup;
    const row = jumpBarEl?.firstElementChild;
    const chip = row?.querySelector('.on');
    if (chip) row.scrollTo({ left: chip.offsetLeft - (row.clientWidth - chip.offsetWidth) / 2, behavior: 'smooth' });
  });
  let flashGroup = $state(0);
  function jumpToGroup(id) {
    jumpSheet = false;
    activeGroup = id;
    jumpLock = Date.now() + 1200;
    const el = document.getElementById(`group-${id}`);
    if (!el) return;
    el.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth', block: 'start' });
    flashGroup = id;
    setTimeout(() => flashGroup === id && (flashGroup = 0), 1600);
  }
  let hasHidden = $derived(boardGroups.some((g) => g.visibility === 'hidden'));
  let hiddenCount = $derived(boardGroups.filter((g) => g.visibility === 'hidden').length);
  // A group can override the global tile size (setting tileLayout; older
  // installs only have the uniformTiles switch).
  // A free grid sizes each tile itself; on phones its tiles show like "auto".
  const layoutOf = (g) => (g.arrange === 'free' ? 'auto' : g.layout || settings.tileLayout || (settings.uniformTiles === 'true' ? 'uniform' : 'auto'));
  const isUniform = (g) => layoutOf(g) === 'uniform';
  const compactOf = (g) => (layoutOf(g).startsWith('icons') ? layoutOf(g) : '');
  const isFree = (g) => g.arrange === 'free';
  // On phones a freely arranged group is shown scaled down to 4 columns.
  let narrow = $state(matchMedia('(max-width: 640px)').matches);
  $effect(() => {
    const media = matchMedia('(max-width: 640px)');
    const update = () => (narrow = media.matches);
    media.addEventListener('change', update);
    return () => media.removeEventListener('change', update);
  });
  let hasExternal = $derived(allTiles.some((t) => t.externalUrl));
  $effect(() => {
    network.localHosts = settings.localHosts || '';
  });
  $effect(() => setDebug(!!data?.debug));
  let local = $derived(isLocal());
  let autoLocal = $derived(detectLocal(network.localHosts));

  // Header switch: follow auto-detection, or force "home"/"away" for this session.
  function toggleNetwork() {
    const next = local ? 'remote' : 'local';
    setOverride((next === 'local') === autoLocal ? '' : next);
  }

  async function unlock(e, g) {
    e.preventDefault();
    try {
      await post(`/groups/${g.id}/unlock`, { password: unlockPw[g.id] || '' });
      unlockPw[g.id] = '';
      await load();
      loadStatus();
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
  async function lock(g) {
    try {
      await post(`/groups/${g.id}/lock`);
    } catch (e) {
      toast(e.message, 'bad'); // it is still open
    }
    load();
  }

  let loadError = $state('');
  let retryTimer;
  onDestroy(() => clearTimeout(retryTimer));
  async function load() {
    try {
      data = await get('/dashboard');
      loadError = '';
    } catch (e) {
      if (data) toast(e.message, 'bad');
      else {
        // Nothing to show yet: say so and keep trying (a wall tablet has nobody to reload it).
        loadError = e.message;
        clearTimeout(retryTimer);
        retryTimer = setTimeout(load, 5000);
      }
    }
  }

  async function loadStatus() {
    try {
      const next = await get('/status');
      await firstLoad; // the alerts name the tiles
      status = next;
      checkAlerts(status, (data?.groups || []).flatMap((g) => g.tiles || []));
    } catch {
      /* ignore, retried */
    }
  }

  const firstLoad = load().then(fetchAhead);
  loadStatus();
  $effect(() => {
    // With browser notifications on, keep polling in background tabs too.
    const stop = poll(loadStatus, 30);
    const s = setInterval(() => document.visibilityState !== 'visible' && browserNotify.on && loadStatus(), 30000);
    const c = setInterval(() => (now = new Date()), 15000);
    return () => { stop(); clearInterval(s); clearInterval(c); };
  });

  // Theme, accent colour and background follow the settings; a dashboard can have its own theme.
  $effect(() => {
    const media = matchMedia('(prefers-color-scheme: light)');
    const apply = () => {
      applyTheme(settings, board?.theme, board?.background || settings.background);
      themeMode = document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
    };
    apply();
    media.addEventListener('change', apply);
    document.title = settings.title || 'Heimdeck';
    return () => media.removeEventListener('change', apply);
  });

  // Background: the dashboard's own or the global one – one picture, several
  // or a photo album taking turns (setting backgroundEvery, in seconds).
  const bgSeed = Math.floor(Math.random() * 1e6);
  // The own Immich and PhotoPrism tiles, whose albums can be a background.
  let photoTiles = $derived(
    (data?.groups || []).filter((g) => !(data.boards || []).find((b) => b.id === g.boardId)?.shared)
      .flatMap((g) => g.tiles).filter((tl) => tl.integration === 'immich' || tl.integration === 'photoprism'),
  );
  // Start animation "Lichtwelle": when the page loads and when another
  // dashboard is opened, the visible parts come in as a wave from the top left
  // (ambient.css) – tiles one by one, and on a free page also its blocks
  // (clock, weather, search …). Each gets its place in the wave from where it
  // sits; the classes go again afterwards, so hover and arranging work as before.
  let wavedFor = null;
  $effect(() => {
    const key = board?.id ?? 0;
    if (wavedFor === key || !pageEl || !data || settings.startAnim === 'off' || arranging || editMode) return;
    wavedFor = key;
    // After the dashboard is drawn (a switch renders it in the next frame).
    requestAnimationFrame(() => startWave(pageEl));
  });
  function startWave(page) {
    if (!page) return;
    // The smallest parts: a group block on a free page waves its tiles, not itself.
    const all = [...page.querySelectorAll('.brand, .group-head, .card, .on-bg, .pcell > *')];
    const els = all.filter((el) => !all.some((o) => o !== el && el.contains(o)));
    const h = innerHeight;
    let last = 0;
    for (const el of els) {
      const r = el.getBoundingClientRect();
      if (r.top > h || r.bottom < 0 || !r.width) continue;
      const wave = Math.min(14, Math.round(r.top / 110 + r.left / 240));
      last = Math.max(last, wave);
      el.style.setProperty('--wave', wave);
      el.classList.add('wave-in');
    }
    page.classList.add('start-wave');
    clearTimeout(waveTimer);
    waveTimer = setTimeout(() => {
      page.classList.remove('start-wave');
      for (const el of page.querySelectorAll('.wave-in')) {
        el.classList.remove('wave-in');
        el.style.removeProperty('--wave');
      }
    }, last * 70 + 1200);
  }
  let waveTimer;

  // The background in layers: a picture (or the theme's colour), the light
  // over it (Ambient.svelte) with its pattern; the picture can be darker or
  // soft (setting backgroundFx).
  let live = $derived(liveOf(board?.background || settings.background || ''));
  let onPicture = $state(false);
  // How many frames a second the decoration moves at (slowMotion.js).
  $effect(() => setMotion(settings.motionFps));
  $effect(() => {
    const fx = settings.backgroundFx || '';
    if (fx) document.body.dataset.bgFx = fx;
    else delete document.body.dataset.bgFx;
  });
  function showBackground(url) {
    onPicture = !!url;
    if (url) {
      document.body.style.setProperty('--bg-image', `url("${url.replace(/"/g, '%22').replace(/[\\\r\n]/g, '')}")`);
      document.body.classList.add('has-bg');
      // Dark or light picture: text without a card on it follows the picture
      // (a darkened one is dark).
      backgroundTone(url).then((tone) => {
        if (settings.backgroundFx) tone = 'dark';
        if (document.body.style.getPropertyValue('--bg-image').includes(url.replace(/"/g, '%22'))) {
          if (tone) document.body.dataset.bgTone = tone;
          else delete document.body.dataset.bgTone;
        }
      });
    } else if (live) {
      // No picture: the light lies on the theme's colour; text follows the theme.
      document.body.style.removeProperty('--bg-image');
      document.body.classList.add('has-bg');
      document.body.dataset.bgTone = themeMode;
    } else {
      delete document.body.dataset.bgTone;
      document.body.style.removeProperty('--bg-image');
      document.body.classList.remove('has-bg');
    }
  }
  // Dark or light right now: Heimdeck's own backgrounds come in both.
  let themeMode = $state('dark');

  // The welcome for a new account (once) and the short tour (also from Settings → Info).
  let welcomeDone = $state(false);
  let showWelcome = $derived(!!data && settings.onboarding === '1' && !welcomeDone);
  let touring = $state(false);
  function chooseBackground(value) {
    data.settings.background = value;
    put('/settings', { background: value }).catch((e) => toast(e.message, 'bad'));
  }
  function finishWelcome(tour) {
    welcomeDone = true;
    data.settings.onboarding = '';
    put('/settings', { onboarding: '' }).catch(() => {});
    if (tour) setTimeout(() => (touring = true), 150);
  }
  let firstTileGroup = $derived(allTiles.length === 0 && !readOnly ? boardGroups.find((g) => !g.locked) : null);
  $effect(() => {
    themeMode; // a built-in background follows the switch between dark and light
    const value = board?.background || settings.background || '';
    const every = Number(settings.backgroundEvery) || 0;
    let stopped = false;
    let timer;
    backgroundImages(value).then((images) => {
      if (stopped) return;
      let current = pickBackground(images, every, bgSeed);
      showBackground(current);
      if (images.length < 2 || !every) return;
      // Look for the next picture regularly; load it first, then swap, so the page never flashes empty.
      timer = setInterval(() => {
        const next = pickBackground(images, every, bgSeed);
        if (next === current) return;
        const img = new Image();
        img.onload = () => {
          if (!stopped) showBackground((current = next));
        };
        img.src = next;
      }, Math.min(every, 60) * 1000);
    });
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  });

  // The festive season in effect; its moving effects can be turned off (setting seasonalFx).
  let season = $derived(settings.seasonalFx === 'false' ? '' : activeSeason(settings, board?.theme)?.id || '');

  // A newer release that is out for more than three days: a red dot on the
  // settings button, and once per browser session a hint for five seconds.
  const STALE_DAYS = 3;
  // ?updatehint in the address shows dot and hint right away, to try them out
  // (only when a newer version is actually there).
  const forceHint = new URLSearchParams(location.search).has('updatehint');
  let updateStale = $derived(!!data?.update?.published && (forceHint || Date.now() - Date.parse(data.update.published) > STALE_DAYS * 86400e3));
  let updateBubble = $state(false);
  $effect(() => {
    if (!updateStale) return;
    const key = 'heimdeck-update-hint';
    try {
      if (!forceHint && sessionStorage.getItem(key) === data.update.version) return;
      sessionStorage.setItem(key, data.update.version);
    } catch {
      /* private mode: show it anyway */
    }
    updateBubble = true;
    const timer = setTimeout(() => (updateBubble = false), 5000);
    return () => clearTimeout(timer);
  });

  let greeting = $derived.by(() => {
    const h = now.getHours();
    const who = data?.username ? `, ${data.username}` : '';
    if (h < 5) return t('Gute Nacht') + who;
    if (h < 11) return t('Guten Morgen') + who;
    if (h < 18) return t('Hallo') + who;
    return t('Guten Abend') + who;
  });
  let dateText = $derived(now.toLocaleDateString(locale(), { weekday: 'long', day: 'numeric', month: 'long' }));
  let timeText = $derived(now.toLocaleTimeString(locale(), { hour: '2-digit', minute: '2-digit' }));

  // ---- AI chat ----
  // Opened from the search (with the question and the hits shown) or empty.
  let chat = $state(null);
  function openChat(question = '', hits = []) {
    if (data?.ai) chat = { start: question ? { question, hits } : null };
  }

  // ---- keyboard shortcuts ----
  let searchBox;
  let showKeys = $state(false);
  let keys = $derived(keymap(settings));
  let shortcutsOn = $derived(settings.shortcutsOff !== 'true');
  function onShortcut(e) {
    if (!data || !shortcutsOn || blocked(e)) return;
    if (display) return;
    if (arranging) {
      if (e.key === 'Escape') cancelArrange();
      return;
    }
    if (isBoardKey(e.key)) {
      const b = boards[Number(e.key) - 1];
      if (b) {
        e.preventDefault();
        switchBoard(b.id);
      }
      return;
    }
    const action = Object.keys(keys).find((a) => keys[a] && keys[a] === e.key);
    if (!action) return;
    e.preventDefault();
    const step = (dir) => {
      const i = boards.findIndex((b) => b.id === board?.id);
      if (boards.length > 1) switchBoard(boards[(i + dir + boards.length) % boards.length].id);
    };
    ({
      search: () => searchBox?.focus(),
      edit: () => !readOnly && (editMode = !editMode),
      settings: () => openSettings(),
      hidden: () => hasHidden && toggleHidden(),
      network: () => hasExternal && toggleNetwork(),
      prevBoard: () => step(-1),
      nextBoard: () => step(1),
      ai: () => data.ai && openChat(),
      help: () => (showKeys = true),
    })[action]?.();
  }

  // Log out with two clicks: the first one asks, so a slip of the finger does not log out.
  let logoutArmed = $state(false);
  let logoutTimer;
  async function logoutClick() {
    if (!logoutArmed) {
      logoutArmed = true;
      clearTimeout(logoutTimer);
      logoutTimer = setTimeout(() => (logoutArmed = false), 4000);
      return;
    }
    clearTimeout(logoutTimer);
    await offerForget();
    try {
      await post('/logout');
    } finally {
      location.reload();
    }
  }

  // ---- groups ----
  async function addGroup() {
    const name = await promptDialog(t('Name der neuen Gruppe'), { title: t('Neue Gruppe'), confirmLabel: t('Anlegen') });
    if (!name) return;
    try {
      await post('/groups', { name, boardId: board?.id });
    } catch (e) {
      toast(e.message, 'bad');
    }
    load();
  }
  function moveGroup(i, dir) {
    const a = boardGroups[i];
    const b = boardGroups[i + dir];
    if (!a || !b) return;
    const gs = data.groups;
    const ia = gs.indexOf(a);
    const ib = gs.indexOf(b);
    [gs[ia], gs[ib]] = [gs[ib], gs[ia]];
    saveLayout();
  }

  // ---- drag & drop ----
  async function saveLayout() {
    try {
      await put('/layout', data.groups.map((g) => ({
        groupId: g.id,
        tiles: g.tiles.map((t) => t.id),
        grid: isFree(g) ? Object.fromEntries(g.tiles.filter((t) => t.grid).map((t) => [t.id, t.grid])) : undefined,
      })));
    } catch (e) {
      toast(e.message, 'bad');
      load();
    }
  }

  function moveTile(tileId, groupId, beforeId) {
    let tile;
    for (const g of data.groups) {
      const i = g.tiles.findIndex((t) => t.id === tileId);
      if (i >= 0) [tile] = g.tiles.splice(i, 1);
    }
    if (!tile) return;
    const target = data.groups.find((g) => g.id === groupId);
    if (tile.groupId !== groupId) tile.grid = null; // the server drops it as well
    tile.groupId = groupId;
    const idx = beforeId == null ? -1 : target.tiles.findIndex((t) => t.id === beforeId);
    if (idx < 0) target.tiles.push(tile);
    else target.tiles.splice(idx, 0, tile);
    saveLayout();
  }

  // Keyboard: the arrow keys move the focused tile within its group.
  async function keyMove(e, tile, group) {
    if (e.target !== e.currentTarget || e.altKey || e.ctrlKey || e.metaKey) return;
    const d = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[e.key];
    if (!d) return;
    e.preventDefault();
    const el = e.currentTarget;
    const list = group.tiles;
    const i = list.findIndex((x) => x.id === tile.id);
    const to = i + d;
    if (i < 0 || to < 0 || to >= list.length) return;
    list.splice(to, 0, ...list.splice(i, 1));
    saveLayoutSoon();
    await tick();
    el.focus(); // moving it in the page takes the focus away
    el.scrollIntoView({ block: 'nearest' });
  }
  let layoutTimer;
  function saveLayoutSoon() {
    clearTimeout(layoutTimer);
    layoutTimer = setTimeout(saveLayout, 500);
  }

  function dragPropsFor(tile, group) {
    if (!editMode) return {};
    return {
      tabindex: 0,
      role: 'group',
      'aria-label': t('{name}, Platz {n} von {m} – mit den Pfeiltasten verschieben', { name: tile.name, n: group.tiles.findIndex((x) => x.id === tile.id) + 1, m: group.tiles.length }),
      onkeydown: (e) => keyMove(e, tile, group),
      draggable: 'true',
      ondragstart: (e) => {
        dragging = tile.id;
        grab = { x: 0, y: 0 }; // dropped into a free grid, the tile lands with its top left at the pointer
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/plain', String(tile.id));
      },
      ondragend: () => { dragging = null; dropTarget = null; },
      ondragover: (e) => { e.preventDefault(); e.stopPropagation(); dropTarget = tile.id; },
      ondrop: (e) => {
        e.preventDefault();
        e.stopPropagation();
        if (dragging != null && dragging !== tile.id) moveTile(dragging, group.id, tile.id);
        dragging = null;
        dropTarget = null;
      },
    };
  }

  // In a free grid the tile only starts the drag; the grid finds the cell.
  let grab = { x: 0, y: 0 };
  function freeDragProps(tile) {
    if (!editMode) return {};
    return {
      draggable: 'true',
      ondragstart: (e) => {
        dragging = tile.id;
        const r = e.currentTarget.getBoundingClientRect();
        grab = { x: e.clientX - r.left, y: e.clientY - r.top };
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/plain', String(tile.id));
      },
      ondragend: () => { dragging = null; dropTarget = null; },
    };
  }
  // A free grid reports the new positions; a tile dropped in from another group moves along.
  function commitGrid(group, grid, incomingId) {
    if (incomingId != null && !group.tiles.some((t) => t.id === incomingId)) {
      for (const g of data.groups) {
        const i = g.tiles.findIndex((t) => t.id === incomingId);
        if (i >= 0) {
          const [tile] = g.tiles.splice(i, 1);
          tile.groupId = group.id;
          group.tiles.push(tile);
        }
      }
    }
    for (const t of group.tiles) if (grid[t.id]) t.grid = grid[t.id];
    group.tiles = byPosition(group.tiles);
    saveLayout();
  }
  const findTile = (id) => data.groups.flatMap((g) => g.tiles).find((t) => t.id === id);

  function groupDrop(e, group) {
    e.preventDefault();
    if (dragging != null) moveTile(dragging, group.id, null);
    dragging = null;
    dropTarget = null;
  }

  // Adds a Proxmox tile (address prefilled when Heimdeck knows it) and opens
  // the discovery right after it has been saved.
  let discoverAfterSave = false;
  async function connectProxmox() {
    const open = boardGroups.filter((g) => !g.locked);
    let gid = (open.find((g) => ['system', 'server'].includes(g.name.toLowerCase())) || open[0])?.id;
    if (!gid) {
      try {
        gid = (await post('/groups', { name: 'System', boardId: board?.id })).id;
      } catch (e) {
        toast(e.message, 'bad');
        return;
      }
      await load();
    }
    discoverAfterSave = true;
    editing = { groupId: gid, integration: 'proxmox', name: 'Proxmox', icon: 'proxmox', url: data.proxmoxHint || '', insecure: true };
  }

  // ---- free page layout ----
  // Setting pageLayout: { all: L, boards: { <id>: L } } with L = { mode: 'auto' | 'free',
  // desktop: {block: {x, y, w, h}}, tablet: {…} }. A dashboard's own layout wins over
  // the one for all. Blocks: title, boards, greet, search, tools, settings and g<group id>.
  // Phones stay automatic and only take the order of the groups from it.
  // Asked like the styles do (matchMedia): innerWidth can still be the old width right after a turn or resize.
  const deviceOf = () => (matchMedia('(max-width: 640px)').matches ? 'phone' : matchMedia('(max-width: 1100px)').matches ? 'tablet' : 'desktop');
  let device = $state(deviceOf());
  $effect(() => {
    const update = () => (device = deviceOf());
    addEventListener('resize', update);
    return () => removeEventListener('resize', update);
  });
  function parseLayouts(text) {
    try {
      const v = JSON.parse(text || '{}');
      return v && typeof v === 'object' ? v : {};
    } catch {
      return {};
    }
  }
  let layouts = $derived(parseLayouts(settings.pageLayout));
  let ownLayout = $derived(board ? layouts.boards?.[board.id] || null : null);
  // While arranging: { scope: 'all' | 'board', layout: L, hadOwn }.
  let draft = $state(null);
  let arranging = $state(false);
  let pageGrid = $state();
  // A shared dashboard comes with its owner's arrangement (without what they keep to themselves).
  let activeLayout = $derived(draft ? draft.layout : (board?.shared && board.layout) || ownLayout || layouts.all || null);
  let freeOn = $derived(activeLayout?.mode === 'free');
  let freePage = $derived(freeOn && device !== 'phone' && !display && (allTiles.length > 0 || Object.keys(activeLayout?.blocks || {}).length > 0));
  let pagePositions = $derived(activeLayout ? (device === 'tablet' && activeLayout.tablet) || activeLayout.desktop || {} : {});
  // Groups in the order of the free layout (phones and the jump list follow it).
  let orderedGroups = $derived(freeOn ? [...boardGroups].sort((a, b) => readingOrder(pagePositions)('g' + a.id, 'g' + b.id)) : boardGroups);
  const groupShown = (g) => g.locked || g.visibility !== 'hidden' || showHidden || editMode;
  // Parts of the page hidden in the free layout, and its info blocks (clock, weather …).
  let hiddenParts = $derived(new Set(activeLayout?.hidden || []));
  let hasJumpBlock = $derived(freePage && infoBlocks.some((x) => x.block.type === 'jumpbar'));
  let infoBlocks = $derived(
    Object.entries(activeLayout?.blocks || {}).map(([id, raw]) => ({ id, block: blockOf(raw) })).filter((x) => x.block),
  );
  const PART_LABELS = { title: 'Titel', boards: 'Dashboard wechseln', greet: 'Begrüßung', search: 'Suche', tools: 'Knöpfe' };
  // The settings button sits with the other buttons, unless it was made a block of its own (L.settingsApart).
  let settingsApart = $derived(!!activeLayout?.settingsApart);
  let pageBlocks = $derived([
    { id: 'title', label: t('Titel'), size: { w: 3, h: 1 } },
    ...(boards.length > 1 ? [{ id: 'boards', label: t('Dashboard wechseln'), size: { w: 2, h: 1 }, fixed: true }] : []),
    ...(settings.showGreeting !== 'false' ? [{ id: 'greet', label: t('Begrüßung'), size: { w: 4, h: 2 } }] : []),
    { id: 'search', label: t('Suche'), size: { w: 4, h: 2 }, fixed: true },
    { id: 'tools', label: t('Knöpfe'), size: { w: 3, h: 1 }, fixed: true },
    ...(settingsApart ? [{ id: 'settings', label: t('Einstellungen'), size: { w: 1, h: 1 }, fixed: true }] : []),
    ...infoBlocks.map(({ id, block }) => {
      const def = BLOCK_TYPES[block.type];
      // A text cannot get so small that it is no longer readable: its smallest height follows its length.
      const minH = block.type === 'text' ? (w, colPx) => textRows(block.opt, block.style, w, colPx) : null;
      // A longer text is never squeezed into a single column.
      const min = block.type === 'text' && (block.opt.text || '').length > 30 ? { ...def.min, w: 2 } : def.min;
      return { id, kind: 'info', label: t(def.name), sym: def.icon, size: def.size, min, minH, fixed: true, info: block };
    }),
    ...boardGroups.filter(groupShown).map((g) => ({ id: 'g' + g.id, kind: 'group', label: g.name, size: { w: 12, h: 4 }, min: { w: 2, h: 2 }, group: g })),
  ].filter((b) => !hiddenParts.has(b.id) || (b.id === 'tools' && !settingsApart)));
  // How many buttons the buttons block holds.
  let toolCount = $derived(
    (hasExternal ? 1 : 0) + (hasHidden ? 1 : 0) + ((data?.docker || data?.proxmox) && !readOnly ? 1 : 0) + (readOnly ? 0 : 1) + 1 + (settingsApart ? 0 : 1),
  );
  // The buttons of a block on the free page: always the same size (32 px in one
  // row, 40 px from two rows on), in as few rows as fit. Only a block too small
  // for that gets a smaller size – one of three, never something in between.
  function fitTools(node, now) {
    const GAP = 4;
    let { count, h } = now;
    const cell = node.parentElement;
    const run = () => {
      const cs = getComputedStyle(node);
      const W = cell.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      const H = h * 41 - 8 - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom);
      if (W <= 0 || !count) return;
      let size = 24, cols = Math.max(1, Math.floor((W + GAP) / (24 + GAP)));
      for (const b of h > 1 ? [40, 32, 28] : [32, 28]) {
        const c = Math.floor((W + GAP) / (b + GAP));
        if (c < 1 || Math.ceil(count / c) * (b + GAP) - GAP > H + 1) continue;
        size = b;
        cols = c;
        break;
      }
      // Two rows of three rather than five and one.
      const rows = Math.ceil(count / Math.min(cols, count));
      node.style.setProperty('--b', size + 'px');
      node.style.setProperty('--cols', Math.ceil(count / rows));
    };
    const ro = new ResizeObserver(run);
    ro.observe(cell);
    return { update(v) { ({ count, h } = v); run(); }, destroy: () => ro.disconnect() };
  }
  // Settings as a block of their own, or back with the buttons.
  function setSettingsApart(apart) {
    const layout = draft.layout;
    if (apart) {
      layout.settingsApart = true;
      // A new place next to the buttons if there is room there, otherwise the first free one.
      for (const d of ['desktop', 'tablet']) if (layout[d]) delete layout[d].settings;
    } else {
      delete layout.settingsApart;
      layout.hidden = (layout.hidden || []).filter((x) => x !== 'tools');
      if (!layout.hidden.length) delete layout.hidden;
      if (pageGrid) layout[device] = { ...layout[device], ...pageGrid.without('settings') };
      for (const d of ['desktop', 'tablet']) if (layout[d]) delete layout[d].settings;
    }
  }

  // ---- info blocks ----
  // Tiles an info block can take its data from (open groups only).
  let blockSources = $derived.by(() => {
    const out = { weather: [], calendar: [], chart: [], system: [], heatmap: [] };
    for (const g of data?.groups || []) {
      if (g.locked) continue;
      const bname = boards.find((b) => b.id === g.boardId)?.name || '';
      for (const x of g.tiles) {
        const entry = { id: x.id, name: x.name, where: `${t(bname)} › ${g.name}` };
        if (x.integration === 'weather' || x.integration === 'calendar') out[x.integration].push(entry);
        if (SYSTEM_SOURCES.includes(x.integration)) out.system.push(entry);
        if (x.integration === 'datasource' || x.integration === 'smartmeter' || x.hide?.some((h) => h.startsWith('~rec:'))) out.heatmap.push(entry);
        // Tiles with charts of their own, and any tile that records a value's history.
        if (CHART_SOURCES.includes(x.integration) || x.hide?.some((h) => h.startsWith('~rec:'))) out.chart.push(entry);
      }
    }
    return out;
  });
  let tileById = $derived(Object.fromEntries((data?.groups || []).flatMap((g) => g.tiles.map((x) => [x.id, x]))));
  let blockEdit = $state(null); // { id } of the block being changed, or { id: '' } for a new one
  function saveBlock(block) {
    const layout = draft.layout;
    layout.blocks ||= {};
    let id = blockEdit.id;
    if (!id) {
      id = newBlockId(layout.blocks);
      // Into a gap it fits in, otherwise below everything – it moves no other
      // block; the page scrolls to it.
      const size = BLOCK_TYPES[block.type].size;
      if (pageGrid) {
        layout[device] = { ...layout[device], ...pageGrid.insert(id, size.w, size.h) };
        tick().then(() => pageGrid?.reveal(id));
      }
      else {
        const taken = pageBlocks.map((b) => layout[device]?.[b.id] && { id: b.id, ...layout[device][b.id] }).filter(Boolean);
        layout[device] = { ...layout[device], [id]: freeSpot(taken, size.w, size.h) };
      }
    }
    layout.blocks[id] = block;
    blockEdit = null;
  }
  async function removeBlock(id) {
    if (!(await confirmDialog(t('Der Block wird von dieser Seite entfernt.'), { title: t('Block entfernen?'), confirmLabel: t('Entfernen'), danger: true }))) return;
    const layout = draft.layout;
    // What was below moves up into the gap.
    if (pageGrid) layout[device] = { ...layout[device], ...pageGrid.without(id) };
    delete layout.blocks?.[id];
    for (const d of ['desktop', 'tablet']) if (layout[d]) delete layout[d][id];
  }
  function hidePart(id) {
    if (pageGrid) draft.layout[device] = { ...draft.layout[device], ...pageGrid.without(id) };
    draft.layout.hidden = [...new Set([...(draft.layout.hidden || []), id])];
  }
  function showPart(id) {
    // Back to its old place on this device (hiding keeps it); what moved up into
    // it goes back below it. Without an old place: the first free spot.
    const old = draft.layout[device]?.[id];
    if (pageGrid && old) draft.layout[device] = { ...draft.layout[device], ...pageGrid.putBack(id, old) };
    else if (draft.layout[device]) delete draft.layout[device][id];
    draft.layout.hidden = (draft.layout.hidden || []).filter((x) => x !== id);
    tick().then(() => pageGrid?.reveal(id));
    if (!draft.layout.hidden.length) {
      delete draft.layout.hidden;
      hiddenMenu = false;
    }
  }
  let hiddenMenu = $state(false);
  // A new weather or calendar tile from the block dialog: into the first open group of this dashboard.
  function newSourceTile(integration) {
    const def = defs[integration];
    const g = boardGroups.find((x) => !x.locked);
    if (!g) {
      toast(t('Lege zuerst eine Gruppe an.'), 'bad');
      return;
    }
    editing = { groupId: g.id, integration, name: t(def?.name || integration), icon: def?.icon || '', showWidget: true };
  }
  // Phones show the info blocks above the groups, one below the other, at most six rows high.
  const phoneCell = (id) => {
    const p = activeLayout?.desktop?.[id] || activeLayout?.tablet?.[id] || { w: 6, h: 3 };
    return { w: Math.max(4, Math.min(6, p.w)), h: Math.max(1, Math.min(6, p.h)) };
  };
  // The free layout starts out looking like the automatic one.
  function startPositions() {
    const p = { title: { x: 0, y: 0, w: 3, h: 1 }, greet: { x: 0, y: 1, w: 5, h: 2 }, search: { x: 5, y: 0, w: 4, h: 2 }, tools: { x: 9, y: 0, w: 2, h: 2 }, settings: { x: 11, y: 0, w: 1, h: 2 } };
    if (boards.length > 1) p.boards = { x: 3, y: 0, w: 2, h: 1 };
    let y = 3;
    for (const g of boardGroups) {
      p['g' + g.id] = { x: 0, y, w: 12, h: 4 };
      y += 4;
    }
    return p;
  }
  const clone = (v) => JSON.parse(JSON.stringify(v ?? null));
  async function startArrange() {
    editMode = false;
    const layout = clone(ownLayout?.mode === 'free' ? ownLayout : !ownLayout && layouts.all?.mode === 'free' ? layouts.all : null) || {};
    layout.mode = 'free';
    if (!layout[device]) layout[device] = layout.desktop ? clone(layout.desktop) : startPositions();
    draft = { scope: ownLayout ? 'board' : 'all', layout, hadOwn: !!ownLayout };
    await tick();
    // Measure the page as it is shown, so the fixed rows while arranging cut nothing off.
    if (pageGrid) draft.layout[device] = pageGrid.fitted();
    arrangedBefore = JSON.stringify(draft);
    steps.reset();
    arranging = true;
  }
  function changePositions(positions) {
    draft.layout[device] = { ...draft.layout[device], ...positions };
  }
  // "All dashboards" shows and edits the layout for all; "only this one" goes on with the current one.
  async function setScope(scope) {
    if (!draft || draft.scope === scope) return;
    if (scope === 'all') {
      const all = clone(layouts.all?.mode === 'free' ? layouts.all : null) || { mode: 'free' };
      if (!all[device]) all[device] = all.desktop ? clone(all.desktop) : clone(draft.layout[device]);
      arranging = false;
      draft = { ...draft, scope, layout: all };
      await tick();
      if (pageGrid) draft.layout[device] = pageGrid.fitted();
      arranging = true;
    } else {
      draft = { ...draft, scope };
    }
  }
  // This dashboard's layout becomes the one for all.
  function useForAll() {
    draft = { ...draft, scope: 'all' };
    toast(t('Beim Speichern gilt dieses Layout für alle Dashboards ohne eigenes Layout.'));
  }
  async function storeLayouts(next) {
    try {
      await put('/settings', { pageLayout: JSON.stringify(next) });
      data.settings = { ...data.settings, pageLayout: JSON.stringify(next) };
      return true;
    } catch (e) {
      toast(e.message, 'bad');
      return false;
    }
  }
  async function saveArrange() {
    const next = clone(layouts) || {};
    next.boards ||= {};
    if (draft.scope === 'all') {
      next.all = draft.layout;
      delete next.boards[board.id];
    } else {
      next.boards[board.id] = draft.layout;
    }
    // Nothing changed: nothing to save, the page stays exactly as it was.
    if (JSON.stringify(draft) === arrangedBefore && draft.layout.mode === (ownLayout || layouts.all)?.mode || (await storeLayouts(next))) {
      arranging = false;
      draft = null;
    }
  }
  let arrangedBefore = '';

  // ---- undo and redo while arranging: every change to the draft is a step ----
  const steps = undoStack();
  $effect(() => {
    if (!arranging || !draft) return;
    const s = JSON.stringify(draft);
    untrack(() => steps.note(s));
  });
  function stepTo(s) {
    if (s) draft = JSON.parse(s);
    if (!draft?.layout.hidden?.length) hiddenMenu = false;
  }
  function arrangeKeys(e) {
    if (!arranging || blockEdit || layoutDialog || blocked(e, true)) return;
    if (!(e.ctrlKey || e.metaKey) || e.altKey) return;
    const k = e.key.toLowerCase();
    if (k !== 'z' && k !== 'y') return;
    e.preventDefault();
    stepTo(k === 'y' || e.shiftKey ? steps.redo() : steps.undo());
  }

  // ---- this device as a screen on the wall ----
  // Its weather: the block on the page, otherwise the first weather tile. Its
  // pictures: the photo frame's, otherwise the background's (a light has none).
  let wallWeather = $derived(infoBlocks.find((x) => x.block.type === 'weather')?.block || (displayWeather ? { type: 'weather', tile: displayWeather.id } : null));
  let wallPictures = $derived(infoBlocks.find((x) => x.block.type === 'photo' && x.block.opt.pictures)?.block.opt.pictures || board?.background || settings.background || '');

  // ---- templates and shared layouts ----
  let layoutDialog = $state(false);
  const groupOrder = () => [...boardGroups].sort((a, b) => readingOrder(pagePositions)('g' + a.id, 'g' + b.id)).map((g) => g.id);
  async function useTemplate(tpl, shared) {
    layoutDialog = false;
    const layout = applyTemplate(tpl, { groupIds: groupOrder(), current: clone(draft.layout), sources: blockSources, keepEmpty: shared });
    if (!layout[device]) layout[device] = clone(layout.desktop);
    arranging = false; // one step, not two: measured first, then shown for arranging
    draft = { ...draft, layout };
    await tick();
    if (pageGrid) draft.layout[device] = tighten(layout[device], pageGrid.fitted());
    arranging = true;
    scrollTo({ top: 0 });
  }
  function exportLayout() {
    const out = shareLayout(clone(draft.layout), groupOrder(), t(board?.name || ''));
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob([JSON.stringify(out, null, 2)], { type: 'application/json' }));
    a.download = 'heimdeck-layout.json';
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }
  async function cancelArrange() {
    if (JSON.stringify(draft) !== arrangedBefore &&
      !(await confirmDialog(t('Die neue Anordnung ist noch nicht gespeichert.'), { title: t('Änderungen verwerfen?'), confirmLabel: t('Verwerfen'), danger: true }))) return;
    arranging = false;
    draft = null;
  }
  async function resetArrange() {
    const msg = draft.scope === 'all'
      ? t('Alle Dashboards ohne eigenes Layout werden wieder automatisch angeordnet.')
      : t('Dieses Dashboard wird wieder automatisch angeordnet.');
    if (!(await confirmDialog(msg, { title: t('Layout zurücksetzen?'), confirmLabel: t('Zurücksetzen'), danger: true }))) return;
    const next = clone(layouts) || {};
    next.boards ||= {};
    if (draft.scope === 'all') {
      next.all = { mode: 'auto' };
      delete next.boards[board.id];
    } else {
      next.boards[board.id] = { mode: 'auto' };
    }
    if (await storeLayouts(next)) {
      arranging = false;
      draft = null;
    }
  }
  // How a block looks follows its size.
  const searchShape = (it) => (it.w <= 1 ? 'icon' : it.h >= 5 ? 'panel' : 'field');

  // How often a tile was saved here: its live data is fetched again (a new key does not show in the tile).
  let saves = $state({});
  function saved(opts) {
    if (editing?.id) saves[editing.id] = (saves[editing.id] || 0) + 1;
    if (!opts?.keepOpen) {
      editing = null;
      editingGroup = null;
      showDiscover = false;
      showSettings = false;
    }
    const discover = discoverAfterSave && !opts?.keepOpen;
    discoverAfterSave = false;
    load().then(() => {
      loadStatus();
      if (discover && data.proxmox) showDiscover = true;
    });
    // The server re-checks a saved tile right away; pick the result up shortly after.
    setTimeout(loadStatus, 4000);
  }
</script>

<svelte:window onclick={(e) => boardMenu && !e.target.closest('.boards') && (boardMenu = false)} onkeydown={(e) => { arrangeKeys(e); onShortcut(e); }} onscroll={onPageScroll} onresize={onPageScroll} />

{#if data}
  <div class="page width-{pageWidth}" class:display bind:this={pageEl} onclickcapture={keepOnDisplay} class:jb-sticky={hasJumpBlock && jumpSticky} style:--jump-h={showJumpBar ? `${jumpBarHeight}px` : hasJumpBlock && jumpSticky ? `${blockBarHeight}px` : null}>
    {#snippet boardSwitch()}
            <div class="boards">
              <button class="board-btn" onclick={() => (boardMenu = !boardMenu)} aria-expanded={boardMenu} title={t('Dashboard wechseln')}>
                <BoardIcon icon={board?.icon} /><span class="board-name">{t(board?.name || '')}</span><span class="caret"><Sym n="unten" /></span>
              </button>
              {#if boardMenu}
                <div class="board-menu card" role="menu">
                  {#each ownBoards as b (b.id)}
                    <button role="menuitem" class:on={b.id === board?.id} onclick={() => switchBoard(b.id)}><BoardIcon icon={b.icon} /> {t(b.name)}</button>
                  {/each}
                  {#if sharedBoards.length}
                    <div class="menu-label">{t('Mit dir geteilt')}</div>
                    {#each sharedBoards as b (b.id)}
                      <button role="menuitem" class:on={b.id === board?.id} onclick={() => switchBoard(b.id)}><BoardIcon icon={b.icon} /> {t(b.name)} <span class="menu-owner">· {b.owner}</span></button>
                    {/each}
                  {/if}
                </div>
              {/if}
            </div>
    {/snippet}
    {#snippet greetBlock()}
          <div class="muted greet">
            <div>{greeting}</div>
            <div class="when">{dateText} · {timeText}</div>
          </div>
    {/snippet}
    {#snippet searchBlock(shape)}
      <Search bind:this={searchBox} ai={data.ai} onAskAI={openChat} tiles={allTiles} sections={jumpTargets} onJump={jumpToGroup} {defs} view={settings.searchView || 'window'} jumpTop={settings.searchJump === 'true'} history={settings.searchHistory !== 'false'} {newTab} searchEngine={settings.searchEngine} searchUrl={settings.searchUrl} {hasSearchServices} {local} boardId={board?.id}
        shortcut={shortcutsOn ? keys.search : ''} {shape} />
    {/snippet}
    {#snippet toolButtons()}
        {#if hasExternal}
          <button class="ghost net" onclick={toggleNetwork}
            title={`${local ? t('Zuhause: lokale Adressen werden geöffnet') : t('Unterwegs: öffentliche Adressen werden geöffnet')} (${network.override ? t('manuell gewählt') : t('automatisch erkannt')}) – ${t('klicken zum Umschalten')}`}>
            <!-- A line symbol like the other buttons (not an emoji); a dot in the corner when chosen by hand. -->
            {#if local}
              <Sym n="haus" size={18} />
            {:else}
              <Sym n="globus" size={18} />
            {/if}
            <span class="net-label">{local ? t('Zuhause') : t('Unterwegs')}</span>{#if network.override}<span class="manual" aria-hidden="true"></span>{/if}
          </button>
        {/if}
        {#if hasHidden}
          <button class="ghost icon" class:on={showHidden} title={showHidden ? t('Ausgeblendete Gruppen verbergen') : t('Ausgeblendete Gruppen anzeigen')} aria-label={t('Ausgeblendete Gruppen anzeigen')} onclick={toggleHidden}>
            <Sym n="auge" size={18} />
          </button>
        {/if}
        {#if (data.docker || data.proxmox) && !readOnly}
          <button class="ghost icon" title={t('Dienste automatisch finden')} aria-label={t('Dienste automatisch finden')} onclick={() => (showDiscover = true)}><Sym n={data.docker ? 'container' : 'suche'} /></button>
        {/if}
        {#if !readOnly}
          <button class="ghost icon" data-tour="edit" class:on={editMode} title={t('Anordnen & bearbeiten')} aria-label={t('Anordnen & bearbeiten')} onclick={() => (editMode = !editMode)}>
            <Sym n="stift" size={18} />
          </button>
        {/if}
        <button class="ghost icon logout" class:armed={logoutArmed} onclick={logoutClick}
          title={logoutArmed ? t('Zum Abmelden nochmal klicken') : t('Abmelden')} aria-label={logoutArmed ? t('Zum Abmelden nochmal klicken') : t('Abmelden')}>
          {#if logoutArmed}
            <span class="logout-ask">{t('Abmelden?')}</span><span class="logout-check" aria-hidden="true"><Sym n="haken" /></span>
          {:else}
            <Sym n="abmelden" size={18} />
          {/if}
        </button>
    {/snippet}
    {#snippet settingsButton(wide)}
        <button class="ghost settings-btn" data-tour="settings" class:icon={!wide} class:wide title={updateStale ? t('Update verfügbar') : t('Einstellungen')} aria-label={updateStale ? t('Einstellungen – Update verfügbar') : t('Einstellungen')} onclick={() => openSettings(updateStale ? 'info' : '')}>
          {#if updateStale}<span class="update-dot" aria-hidden="true"></span>{/if}
          <Sym n="regler" size={18} />
          {#if wide}<span class="btn-label">{t('Einstellungen')}</span>{/if}
        </button>
    {/snippet}
    {#if !freePage}
    <header class="top">
      <div class="brand on-bg">
        <div class="title-row">
          <h1>{settings.title || 'Heimdeck'}</h1>
          {#if boards.length > 1}{@render boardSwitch()}{/if}
        </div>
        {#if settings.showGreeting !== 'false'}{@render greetBlock()}{/if}
      </div>
      {@render searchBlock('field')}
      <div class="tools on-bg">
        {@render toolButtons()}
        {@render settingsButton(false)}
      </div>
      {#if updateBubble}
        <button class="update-bubble" onclick={() => { updateBubble = false; openSettings('info'); }}><Sym n="hochladen" /> {t('Update verfügbar')}</button>
      {/if}
    </header>
    {/if}

    {#if showJumpBar}
      <nav class="jumpbar" class:stuck={barStuck} bind:this={jumpBarEl} bind:clientHeight={jumpBarHeight} aria-label={t('Zu einer Gruppe springen')}>
        <div class="jump-chips">
          {#each jumpTargets as g (g.id)}
            <button class="jump-chip" class:on={activeGroup === g.id} data-group={g.id} aria-current={activeGroup === g.id ? 'location' : undefined} onclick={() => jumpToGroup(g.id)}>{g.name}</button>
          {/each}
        </div>
      </nav>
    {/if}

    {#each data.shareRequests || [] as s (s.boardId)}
      <div class="share-ask card">
        <span class="share-icon" aria-hidden="true"><BoardIcon icon={s.boardIcon} /></span>
        <span><b>{t('{name} möchte das Dashboard „{board}“ mit dir teilen.', { name: s.owner, board: t(s.boardName) })}</b>
          <span class="muted">{s.actions ? t('Du könntest es ansehen und seine Knöpfe benutzen.') : t('Du könntest es ansehen, aber nichts verändern.')}</span></span>
        <span class="spacer"></span>
        <button class="small" onclick={() => answerShare(s, false)}>{t('Ablehnen')}</button>
        <button class="small primary" onclick={() => answerShare(s, true)}>{t('Annehmen')}</button>
      </div>
    {/each}

    {#each groupAsks as ask (ask.ownerId)}
      <div class="share-ask card">
        <span class="share-icon" aria-hidden="true"><Sym n="menschen" /></span>
        <span><b>{ask.groups.length === 1
            ? t('{name} möchte die Gruppe „{group}“ mit dir teilen.', { name: ask.owner, group: ask.groups[0].groupName })
            : t('{name} möchte {n} Gruppen mit dir teilen: {groups}.', { name: ask.owner, n: ask.groups.length, groups: ask.groups.map((g) => g.groupName).join(', ') })}</b>
          <span class="muted">{ask.actions ? t('Du könntest sie ansehen und ihre Knöpfe benutzen.') : t('Du könntest sie ansehen, aber nichts verändern.')}</span></span>
        <span class="spacer"></span>
        <button class="small" onclick={() => answerGroups(ask, false)}>{t('Ablehnen')}</button>
        <button class="small primary" onclick={() => answerGroups(ask, true)}>{t('Annehmen')}</button>
      </div>
    {/each}

    {#if readOnly}
      <div class="shared-note on-bg" title={t('Geteilte Dashboards kann nur ihr Besitzer ändern.')}>
        <Sym n="auge" /> {t('Geteilt von {name}', { name: board.owner })} · {board.canAct ? t('ansehen und Knöpfe benutzen') : t('nur ansehen')}
      </div>
    {/if}

    {#if editMode}
      <div class="editbar card">
        <span class="bar-title" title={t('Kacheln ziehen zum Verschieben, anklicken zum Bearbeiten.')}><Sym n="stift" size={18} /> <span>{t('Bearbeiten')}</span></span>
        <span class="bar-hint">{t('Kacheln ziehen zum Verschieben, anklicken zum Bearbeiten.')}</span>
        <span class="spacer"></span>
        {#if device !== 'phone' && allTiles.length}
          <button class="small" onclick={startArrange} title={t('Titel, Suche, Knöpfe und Gruppen frei auf der Seite anordnen')}><Sym n="kacheln" size={16} /> {t('Seite anordnen')}</button>
        {/if}
        <button class="small" onclick={addGroup}><Sym n="plus" size={16} /> {t('Gruppe')}</button>
        <button class="small primary" onclick={() => (editMode = false)}>{t('Fertig')}</button>
      </div>
    {/if}

    {#if arranging && draft}
      <div class="editbar arrangebar card">
        <span class="bar-title"><Sym n="kacheln" size={18} /> <span>{t('Seite anordnen')}</span></span>
        <button class="small icon" onclick={() => stepTo(steps.undo())} disabled={!steps.canUndo} title="{t('Rückgängig')} (Strg+Z)" aria-label={t('Rückgängig')}><Sym n="zurueck" size={18} /></button>
        <button class="small icon" onclick={() => stepTo(steps.redo())} disabled={!steps.canRedo} title="{t('Wiederholen')} (Strg+Y)" aria-label={t('Wiederholen')}><Sym n="wieder" size={18} /></button>
        <button class="small" onclick={() => (blockEdit = { id: '' })} title={t('Uhr, Wetter, Status, Termine, Text oder Countdown auf die Seite legen')}><Sym n="plus" size={16} /> <span>{t('Block')}</span></button>
        <button class="small" onclick={() => (layoutDialog = true)} title={t('Fertige Seiten übernehmen, Layouts sichern und laden')}><Sym n="vorlage" size={16} /> <span class="wide-only">{t('Vorlagen')}</span></button>
        <div class="hidden-parts">
          <button class="small" onclick={() => (hiddenMenu = !hiddenMenu)} aria-expanded={hiddenMenu} title={t('Gilt für, Ausgeblendetes, Zurücksetzen')}><Sym n="mehr" size={16} /> <span class="wide-only">{draft.scope === 'all' ? t('Alle Dashboards') : t('Nur dieses')}</span></button>
          {#if hiddenMenu}
            <div class="board-menu card" role="menu">
              <div class="menu-label first">{t('Gilt für')}</div>
              <button role="menuitemradio" aria-checked={draft.scope === 'all'} class:on={draft.scope === 'all'} onclick={() => setScope('all')}>{t('Alle Dashboards')}</button>
              <button role="menuitemradio" aria-checked={draft.scope === 'board'} class:on={draft.scope === 'board'} onclick={() => setScope('board')}>{t('Nur dieses')}</button>
              {#if draft.scope === 'board' && ownBoards.length > 1}<button role="menuitem" onclick={useForAll}>{t('Dieses Layout für alle übernehmen')}</button>{/if}
              <p class="menu-note">{device === 'tablet' ? t('Gilt für Tablets und kleinere Fenster.') : t('Gilt für große Bildschirme; Handys ordnen automatisch, in dieser Reihenfolge.')}</p>
              {#if draft.scope === 'all' && draft.hadOwn}<p class="menu-note warn">{t('Beim Speichern verliert dieses Dashboard sein eigenes Layout.')}</p>{/if}
              {#if draft.layout.hidden?.length}
                <div class="menu-label">{t('Ausgeblendet – wieder zeigen')}</div>
                {#each draft.layout.hidden as id (id)}<button role="menuitem" onclick={() => showPart(id)}><Sym n="auge" size={16} /> {t(PART_LABELS[id] || id)}</button>{/each}
              {/if}
              <div class="menu-label"></div>
              <button role="menuitem" class="danger" onclick={() => { hiddenMenu = false; resetArrange(); }}>{t('Automatisch anordnen')}</button>
            </div>
          {/if}
        </div>
        <span class="spacer"></span>
        <button class="small" onclick={cancelArrange}>{t('Abbrechen')}</button>
        <button class="small primary" onclick={saveArrange}>{t('Fertig')}</button>
      </div>
    {/if}

    {#if allTiles.length === 0 && readOnly}
      <div class="empty card"><p class="muted">{t('Auf diesem geteilten Dashboard gibt es noch nichts zu sehen.')}</p></div>
    {:else if allTiles.length === 0}
      <div class="empty card" data-tour="start">
        <h2>{t("Los geht's")}</h2>
        <p class="muted">{admin ? t('Dein Dashboard ist noch leer. Füge deine Dienste hinzu – am schnellsten automatisch über Docker.') : t('Dein Dashboard ist noch leer. Füge deine Dienste als Kacheln hinzu.')}</p>
        <div class="row center">
          {#if data.docker || data.proxmox}<button class="primary" onclick={() => (showDiscover = true)}><Sym n={data.docker ? 'container' : 'suche'} /> {t('Dienste automatisch finden')}</button>{/if}
          {#if admin && !data.proxmox}<button class:primary={!!data.proxmoxHint && !data.docker} onclick={connectProxmox}><Sym n="bildschirm" /> {t('Proxmox verbinden')}</button>{/if}
          <button class:primary={!data.docker} onclick={() => (editing = { groupId: boardGroups.find((g) => !g.locked)?.id })} disabled={!boardGroups.some((g) => !g.locked)}>+ {t('Kachel hinzufügen')}</button>
          <label class="button"><Sym n="hochladen" /> {t('Von Heimdall übernehmen')}<input type="file" accept="application/json,.json" onchange={async (e) => { if (await importFile(e.target.files[0], board?.id)) saved(); e.target.value = ''; }} hidden /></label>
        </div>
        <p class="help">{t('Heimdall: Einstellungen → Exportieren lädt eine HeimdallExport.json herunter. Bekannte Dienste werden samt API-Key als Live-Kachel übernommen, Tags werden zu Gruppen.')}</p>
        {#if data.proxmoxHint && !data.proxmox}
          <p class="help">{t('Heimdeck läuft auf Proxmox – verbinde es mit einem API-Token, dann werden deine VMs und Container als Dienste vorgeschlagen.')}</p>
        {:else if !data.docker && admin}
          <p class="help">{t('Tipp: Wenn du den Docker-Socket einbindest, erkennt Heimdeck deine Container automatisch (siehe docker-compose.yml). Mit Proxmox verbunden werden auch deine VMs und LXC-Container vorgeschlagen.')}</p>
        {/if}
        {#if !boardGroups.length}<button onclick={addGroup}>+ {t('Gruppe anlegen')}</button>{/if}
      </div>
    {/if}

    {#snippet pageBlock(b, it)}
      {#if b.id === 'title'}
        <div class="brand on-bg pb"><h1>{settings.title || 'Heimdeck'}</h1></div>
      {:else if b.id === 'boards'}
        <div class="pb title-row fit-board">{@render boardSwitch()}</div>
      {:else if b.id === 'greet'}
        <div class="brand on-bg pb">{@render greetBlock()}</div>
      {:else if b.id === 'search'}
        {@render searchBlock(searchShape(it))}
      {:else if b.id === 'tools'}
        <div class="tools on-bg pb fit-tools" use:fitTools={{ count: toolCount, h: it.h }}>
          {@render toolButtons()}
          {#if !settingsApart}
            {@render settingsButton(false)}
            {#if updateBubble}
              <button class="update-bubble" onclick={() => { updateBubble = false; openSettings('info'); }}><Sym n="hochladen" /> {t('Update verfügbar')}</button>
            {/if}
          {/if}
        </div>
      {:else if b.id === 'settings'}
        <div class="tools on-bg pb fit-tools settings-block" use:fitTools={{ count: 1, h: it.h }}>
          {@render settingsButton(it.w >= 2)}
          {#if updateBubble}
            <button class="update-bubble" onclick={() => { updateBubble = false; openSettings('info'); }}><Sym n="hochladen" /> {t('Update verfügbar')}</button>
          {/if}
        </div>
      {:else if b.kind === 'info' && b.info.type === 'jumpbar'}
        <JumpBarBlock targets={jumpTargets} active={activeGroup} onJump={jumpToGroup} sticky={jumpSticky} {arranging} bind:nav={blockBarEl} bind:height={blockBarHeight} />
      {:else if b.kind === 'info'}
        <InfoBlock block={b.info} {it} source={tileById[b.info.tile] || null} {status} boardTiles={allTiles} groups={boardGroups} {greeting} onJump={jumpToGroup}
          onSetup={arranging ? () => (blockEdit = { id: b.id }) : null} />
      {:else if b.group}
        {@render groupBlock(b.group, 0)}
      {/if}
    {/snippet}
    {#snippet groupBlock(group, gi)}
      {#if group.locked}
        <form class="locked card" id="group-{group.id}" class:flash={flashGroup === group.id} onsubmit={(e) => unlock(e, group)}>
          <span class="lock-name"><Sym n="schloss" /> {group.name}</span>
          <span class="spacer"></span>
          <input type="password" placeholder={t('Passwort')} bind:value={unlockPw[group.id]} autocomplete="off" aria-label={t('Passwort für {name}', { name: group.name })}
            title={readOnly ? '' : t('Gruppenpasswort vergessen? Dein Anmelde-Passwort entsperrt die Gruppe auch – danach lässt sie sich löschen oder neu schützen.')} />
          <button class="small">{t('Entsperren')}</button>
          {#if editMode}<span class="help lock-hint">{t('Gruppenpasswort vergessen? Dein Anmelde-Passwort entsperrt die Gruppe auch – danach lässt sie sich löschen oder neu schützen.')}</span>{/if}
        </form>
      {:else}
        <section class="group" data-tour="group" id="group-{group.id}" class:hidden-group={group.visibility === 'hidden'} class:flash={flashGroup === group.id} aria-label={group.name} ondragover={(e) => editMode && e.preventDefault()} ondrop={(e) => editMode && groupDrop(e, group)}>
          <div class="group-head">
            <h2 class="on-bg">{group.name}</h2>
            {#if group.visibility === 'hidden'}<span class="vis on-bg" title={t('Ausgeblendete Gruppe')}><Sym n="auge" /> {t('ausgeblendet')}</span>{/if}
            {#if group.visibility === 'protected'}
              <button class="ghost small vis on-bg" title={t('Gruppe wieder sperren')} onclick={() => lock(group)}><Sym n="offen" /> {t('sperren')}</button>
            {/if}
            {#if editMode}
              <div class="group-tools on-bg">
                {#if !freeOn}
                  <button class="ghost small" onclick={() => moveGroup(gi, -1)} disabled={gi === 0} title={t('Nach oben')}>↑</button>
                  <button class="ghost small" onclick={() => moveGroup(gi, 1)} disabled={gi === boardGroups.length - 1} title={t('Nach unten')}>↓</button>
                {/if}
                <button class="ghost small" onclick={() => (editingGroup = group)}>{t('Bearbeiten')}</button>
              </div>
            {/if}
          </div>
          {#if isFree(group) && group.tiles.length}
            {#if editMode && narrow}
              <p class="empty-group on-bg">{t('Freies Raster: auf einem größeren Bildschirm anordnen.')}</p>
            {/if}
            <FreeGrid tiles={group.tiles} {defs} {status} {editMode} {newTab} {local} cols={narrow ? 4 : 12}
              {dragging} {findTile} grab={() => grab} tileDragProps={freeDragProps} onEdit={readOnly ? null : (tile) => (editing = tile)}
              onCommit={(grid, incomingId) => commitGrid(group, grid, incomingId)} />
            {#if editMode}
              <div class="free-add">
                <button class="add" onclick={() => (editing = { groupId: group.id })}>+ {t('Kachel')}</button>
              </div>
            {/if}
          {:else}
            <div class="grid" class:uniform={isUniform(group)} class:compact={!!compactOf(group)}>
              {#if !group.tiles.length && !editMode}
                <p class="empty-group on-bg"><SymText text={readOnly ? t('Noch keine Kacheln.') : t('Noch keine Kacheln – über ✎ oben rechts hinzufügen.')} /></p>
              {/if}
              {#each group.tiles as tile (tile.id)}
                <div class="slot" class:drop={dropTarget === tile.id && dragging !== tile.id} class:dragging={dragging === tile.id}>
                  <Tile {tile} def={defs[tile.integration]} status={status[tile.id]} {editMode} {newTab} {local} uniform={isUniform(group)} compact={compactOf(group)} saves={saves[tile.id] || 0}
                    onEdit={readOnly ? null : () => (editing = tile)} dragProps={dragPropsFor(tile, group)} />
                </div>
              {/each}
              {#if editMode}
                <button class="add" onclick={() => (editing = { groupId: group.id })}>+ {t('Kachel')}</button>
              {/if}
            </div>
          {/if}
        </section>
      {/if}
    {/snippet}

    {#snippet blockTools(b)}
      {#if b.kind === 'info'}
        <div class="btool" role="button" tabindex="0" title={t('Block einstellen')} aria-label={t('{name} einstellen', { name: b.label })}
          onclick={() => (blockEdit = { id: b.id })} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (blockEdit = { id: b.id }))}><Sym n="regler" /></div>
        <div class="btool" role="button" tabindex="0" title={t('Block entfernen')} aria-label={t('{name} entfernen', { name: b.label })}
          onclick={() => removeBlock(b.id)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), removeBlock(b.id))}><Sym n="kreuz" /></div>
      {:else if b.id === 'settings'}
        <div class="btool" role="button" tabindex="0" title={t('Zu den Knöpfen legen')} aria-label={t('Einstellungen zu den Knöpfen legen')}
          onclick={() => setSettingsApart(false)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), setSettingsApart(false))}><Sym n="aussenrein" /></div>
      {:else if b.id === 'tools' && !settingsApart}
        <div class="btool" role="button" tabindex="0" title={t('Einstellungen als eigenen Block')} aria-label={t('Einstellungen als eigenen Block anordnen')}
          onclick={() => setSettingsApart(true)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), setSettingsApart(true))}><Sym n="ausgliedern" /></div>
      {:else if HIDEABLE.includes(b.id)}
        <div class="btool" role="button" tabindex="0" title={t('Ausblenden')} aria-label={t('{name} ausblenden', { name: b.label })}
          onclick={() => hidePart(b.id)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), hidePart(b.id))}>
          <Sym n="augezu" size={14} />
        </div>
      {/if}
    {/snippet}

    {#if freePage}
      <PageGrid bind:this={pageGrid} blocks={pageBlocks} positions={pagePositions} {arranging} onChange={changePositions} block={pageBlock} tools={blockTools} />
    {:else}
      {#if freeOn && device === 'phone' && !display && infoBlocks.some((x) => x.block.style.phone !== false && x.block.type !== 'jumpbar') && allTiles.length}
        <div class="phone-blocks">
          {#each infoBlocks.filter((x) => x.block.style.phone !== false && x.block.type !== 'jumpbar').sort((a, b) => readingOrder(activeLayout?.desktop)(a.id, b.id)) as x (x.id)}
            {@const cell = phoneCell(x.id)}
            <div class="phone-block" style:height="{cell.h * 41 - 12}px">
              <InfoBlock block={x.block} it={cell} source={tileById[x.block.tile] || null} {status} boardTiles={allTiles} groups={boardGroups} {greeting} onJump={jumpToGroup} />
            </div>
          {/each}
        </div>
      {/if}
      {#each orderedGroups as group, gi (group.id)}
        {#if groupShown(group)}{@render groupBlock(group, gi)}{/if}
      {/each}
    {/if}

    {#if hiddenCount && !showHidden && !editMode}
      <button class="hidden-hint on-bg" onclick={toggleHidden}>
        <Sym n="auge" /> {hiddenCount === 1 ? t('1 ausgeblendete Gruppe – anzeigen') : t('{n} ausgeblendete Gruppen – anzeigen', { n: hiddenCount })}
      </button>
    {/if}

    {#if allTiles.length && settings.showUptime !== 'false'}
      <Uptime tiles={allTiles} {status} onNotify={() => openSettings('notify')} />
    {/if}
    <Credit app version={data.version} update={data.update} />
  </div>

  {#if display && pageEl}
    <Lazy part="DisplayMode" page={pageEl} boards={displayBoards} {board} tiles={allTiles} weatherTile={displayWeather} {status}
      onSwitch={switchBoard} onExit={leaveDisplay} onReconnect={() => { load(); loadStatus(); }} />
  {/if}
  {#if showJumpButton && !display}
    <!-- Phones only (CSS): appears once you scrolled down, opens the groups from below. -->
    <button class="jump-fab" class:show={scrolledDown && !jumpSheet} onclick={() => (jumpSheet = true)} aria-label={t('Zu einer Gruppe springen')} title={t('Zu einer Gruppe springen')}>
      <Sym n="liste" size={22} />
    </button>
    {#if jumpSheet}
      <div class="backdrop jump-backdrop" role="presentation" onclick={(e) => e.target === e.currentTarget && (jumpSheet = false)}>
        <div class="jump-sheet" role="dialog" aria-modal="true" aria-label={t('Springen zu')} tabindex="-1" use:focusTrap
          onkeydown={(e) => { if (e.key === 'Escape') { e.preventDefault(); jumpSheet = false; } }}>
          <div class="sheet-head"><b>{t('Springen zu')}</b><button class="ghost small" onclick={() => (jumpSheet = false)}>{t('Schließen')}</button></div>
          <button class="sheet-item" onclick={() => { jumpSheet = false; scrollTo({ top: 0, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' }); }}>↑ {t('Ganz nach oben')}</button>
          {#each jumpTargets as g (g.id)}
            <button class="sheet-item" class:on={activeGroup === g.id} onclick={() => jumpToGroup(g.id)}>
              <span>{g.name}</span><span class="muted">{t('{n} Kacheln', { n: g.count })}</span>
            </button>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
  {#if wall.on && !display}
    <Lazy part="WallMode" page={pageEl} weather={wallWeather} source={tileById[wallWeather?.tile] || null} pictures={wallPictures} busy={arranging || editMode || !!editing || !!editingGroup} />
  {/if}
  {#if layoutDialog && draft}
    <Lazy part="LayoutDialog" onUse={useTemplate} onExport={exportLayout} onClose={() => (layoutDialog = false)} />
  {/if}
  {#if blockEdit && draft}
    <Lazy part="BlockEditor" block={blockEdit.id ? draft.layout.blocks?.[blockEdit.id] : null} sources={blockSources} {photoTiles} onSave={saveBlock} onClose={() => (blockEdit = null)}
      onNewTile={readOnly ? null : newSourceTile} />
  {/if}
  {#if editing}
    <Lazy part="TileEditor" tile={editing} groups={groupOptions} integrations={data.integrations} onClose={() => { editing = null; discoverAfterSave = false; }} onSaved={saved} />
  {/if}
  {#if live}<Ambient {live} mode={themeMode} overlay={onPicture} />{/if}
  {#if season}
    {#key season}<Lazy part="SeasonFx" {season} />{/key}
  {/if}
  {#if showDiscover}
    <Lazy part="Discover" groups={boardGroups.filter((g) => !g.locked)} boardId={board?.id} onClose={() => (showDiscover = false)} onSaved={saved} />
  {/if}
  {#if editingGroup}
    <Lazy part="GroupEditor" group={editingGroup} {boards} onClose={() => (editingGroup = null)} onSaved={saved} />
  {/if}
  {#if chat && data?.ai}
  <Lazy part="AiChat" ai={data.ai} start={chat.start} layout={settings.aiChatLayout === 'side' ? 'side' : 'window'} userId={data.userId} onClose={() => (chat = null)} />
{/if}
{#if showSettings}
    <Lazy part="Settings" {settings} {boards} boardId={board?.id} section={settingsSection} update={data.update} version={data.version} system={data.system} notify={data.notify} docker={data.docker} username={data.username} role={data.role} sso={data.sso} ai={data.ai} {photoTiles} groups={data.groups} debug={data.debug} debugForced={data.debugForced} onSwitchBoard={switchBoard} onClose={() => (showSettings = false)} onSaved={saved}
      onTour={() => { showSettings = false; editMode = false; setTimeout(() => (touring = true), 150); }} />
  {/if}
  {#if showWelcome}
    <Lazy part="Welcome" username={data.username} background={settings.background || ''} mode={themeMode} discover={data.docker ? 'docker' : data.proxmox ? 'proxmox' : ''}
      onBackground={chooseBackground} onDone={finishWelcome} />
  {/if}
  {#if touring}
    <Lazy part="Tour" onDone={() => (touring = false)} onAdd={firstTileGroup ? () => (editing = { groupId: firstTileGroup.id }) : null} />
  {/if}
  {#if showKeys}
    <Modal title={t('Tastenkürzel')} onClose={() => (showKeys = false)}>
      <div class="keylist">
        {#each ACTIONS as a (a.id)}
          {#if keys[a.id]}<div><kbd>{keyLabel(keys[a.id])}</kbd><span>{t(a.label)}</span></div>{/if}
        {/each}
        {#if boards.length > 1}<div><kbd>1</kbd>–<kbd>{Math.min(9, boards.length)}</kbd><span>{t('Dashboard direkt öffnen')}</span></div>{/if}
      </div>
      <p class="help">{t('Ändern unter Einstellungen → Tastenkürzel. Kürzel wirken nicht, während du in ein Feld tippst.')}</p>
    </Modal>
  {/if}
{:else if loadError}
  <div class="no-data" role="alert">
    <p class="bad">{t('Das Dashboard ließ sich nicht laden')}</p>
    <p class="muted">{loadError}</p>
    <button class="primary" onclick={load}>{t('Erneut versuchen')}</button>
  </div>
{/if}

<style>
  .no-data { min-height: 100dvh; display: grid; gap: 12px; place-content: center; justify-items: center; text-align: center; padding: 16px; }
  .no-data p { margin: 0; }
  /* Its own layer above the seasonal effects, which run behind the tiles. */
  .page { max-width: 1400px; margin: 0 auto; padding: 28px 24px 80px; display: grid; gap: 28px; position: relative; z-index: 1; }
  .page.width-wide { max-width: 1920px; }
  .page.width-full { max-width: none; padding-left: clamp(16px, 2vw, 40px); padding-right: clamp(16px, 2vw, 40px); }
  /* The display view shows only the tiles; DisplayMode sets the top padding and the zoom. */
  .page.display { max-width: none; padding: 0 18px 12px; gap: 12px; align-content: start; transition: opacity .35s; }
  .page.display > :global(:not(.group):not(.empty)), .page.display > :global(.hidden-group), .page.display > :global(.group:not(:has(.tile))) { display: none; }
  .page.display :global(.empty .row), .page.display :global(.empty .help) { display: none; }
  .page.display :global(.group) { gap: 6px; }
  .page.display :global(a) { cursor: default; }
  :global(.page.fading) { opacity: 0; }
  /* Little to show: in the middle of the screen. */
  :global(.page.display.centered) { align-content: center; }
  :global(.page.display.centered .group-head) { justify-content: center; }
  :global(.page.display.centered .grid) { justify-content: center; grid-template-columns: repeat(auto-fit, minmax(210px, 320px)); }
  :global(.page.display.centered .grid.uniform) { grid-template-columns: repeat(auto-fit, minmax(300px, 420px)); }
  :global(.page.display.centered .grid.compact) { grid-template-columns: repeat(auto-fit, minmax(104px, 160px)); }
  /* z-index lifts the header (and its dropdowns) above the cards below, which form their own layers. */
  /* Title and icons keep their width, the search gives way (also next to the AI sidebar). */
  .top { display: grid; grid-template-columns: minmax(max-content, 1fr) minmax(240px, 620px) minmax(max-content, 1fr); gap: 16px; align-items: center; position: relative; z-index: 30; }
  /* The brand block (with the dashboard menu) sits above the icons and search next to it. */
  .brand { min-width: 0; max-width: 100%; position: relative; z-index: 2; }
  h1 { margin: 0; font-size: 24px; letter-spacing: -.01em; }
  .greet { font-size: 13.5px; margin-top: 2px; line-height: 1.35; }
  .when { white-space: nowrap; }
  .title-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .boards { position: relative; }
  .board-btn { height: 32px; padding: 0 10px; font-size: 14px; border-radius: var(--r-xs); display: inline-flex; gap: 6px; align-items: center; }
  .caret { font-size: 10px; color: var(--muted); }
  .board-menu { position: absolute; top: calc(100% + 6px); left: 0; z-index: 45; min-width: 200px; max-width: min(360px, 90vw); padding: 6px; display: grid; gap: 2px; background: var(--surface-solid); }
  .board-menu button { display: flex; align-items: center; justify-content: flex-start; gap: 10px; min-height: var(--h); border: 0; background: none; text-align: left; padding: 0 10px; border-radius: var(--r-xs); white-space: nowrap; }
  .board-menu button:hover, .board-menu button.on { background: var(--surface-2); }
  .menu-label { font-size: 12px; color: var(--muted); padding: 8px 10px 2px; border-top: 1px solid var(--border); margin-top: 4px; }
  .menu-owner { color: var(--muted); font-size: 12px; }
  /* A dashboard offered by someone else, and the note on a shared one. */
  .share-ask { display: flex; align-items: center; gap: 10px; padding: 10px 14px; font-size: 14px; flex-wrap: wrap; border-color: color-mix(in srgb, var(--accent) 55%, transparent); }
  .share-ask .muted { display: block; font-size: 12.5px; }
  .share-icon { --sym: 20px; }
  .shared-note { justify-self: start; font-size: 13px; color: var(--muted); padding: 5px 12px; border: 1px dashed var(--border-strong); border-radius: 999px; margin-top: -10px; }
  .empty-group { grid-column: 1 / -1; margin: 0; font-size: 13px; color: var(--muted); padding: 10px 14px; border: 1px dashed var(--border-strong); border-radius: var(--radius); }
  .tools { display: flex; justify-content: flex-end; gap: 4px; }
  .tools .on { background: var(--accent); color: var(--on-accent, #fff); }
  /* A newer release, out for a few days: red dot on the gear and a short hint below the icons. */
  .settings-btn { position: relative; }
  .update-dot { position: absolute; top: 4px; right: 4px; width: 9px; height: 9px; border-radius: 50%; background: var(--bad); box-shadow: 0 0 0 2px var(--surface-solid); }
  .update-bubble {
    position: absolute; right: 0; top: calc(100% + 6px); z-index: 46; padding: 7px 14px; border-radius: 999px; font-size: 13px; font-weight: 600;
    background: var(--bad); border-color: var(--bad); color: #fff; box-shadow: var(--shadow); animation: bubble .25s ease-out;
  }
  @keyframes bubble { from { opacity: 0; transform: translateY(-6px); } }
  .logout.armed { width: auto; padding: 0 10px; background: var(--bad); color: var(--on-bad, #fff); }
  .logout-ask { font-size: 12.5px; font-weight: 600; white-space: nowrap; }
  .logout-check { display: none; font-weight: 700; }
  .hidden-hint { justify-self: center; background: transparent; border: 1px dashed var(--border-strong); color: var(--muted); font-size: 13px; padding: 6px 14px; border-radius: 999px; }

  /* Buttons on a block while arranging: settings, remove, hide (divs, as themes style every button). */
  .btool {
    display: inline-grid; place-items: center; width: 26px; height: 26px; border-radius: 999px; cursor: pointer; font-size: 13px; line-height: 1;
    background: var(--surface-solid); color: var(--text); border: 1px solid var(--border-strong); box-shadow: var(--shadow);
  }
  .btool:hover, .btool:focus-visible { border-color: var(--accent); color: var(--accent); outline: none; }
  .hidden-parts { position: relative; }
  .hidden-parts .board-menu { left: auto; right: 0; }
  /* Phones: the info blocks of the free layout above the groups, one below the other. */
  .phone-blocks { display: grid; gap: 12px; }
  .phone-block { min-width: 0; contain: size; }

  /* Free page: the blocks fill their cell. */
  /* Small parts keep their natural size inside their block: title and greeting
     on the left, buttons in the middle. */
  .pb { min-width: 0; }
  .brand.pb { align-self: flex-start; max-width: 100%; }
  .pb.title-row { align-self: flex-start; max-width: 100%; }
  /* A narrow block shortens the dashboard name with "…" instead of sticking out. */
  .pb.title-row .boards, .pb .board-btn { min-width: 0; max-width: 100%; }
  .pb .board-name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tools.pb { align-self: center; align-items: center; flex-wrap: wrap; justify-content: center; max-width: 100%; }
  .tools.pb.column { flex-direction: column; flex-wrap: nowrap; }
  .settings-block { position: relative; }
  .btn-label { font-size: 14px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  /* Title and greeting keep to their rows. */
  .brand.pb { flex: none !important; max-height: 100%; overflow: hidden; align-self: stretch; display: flex; flex-direction: column; justify-content: center; margin: auto 0; }
  :global(body.has-bg) .brand.on-bg.pb { padding-block: 0; align-self: flex-start; }
  .brand.pb h1 { line-height: 33px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  :global(.pcell:not(.one)) .brand.pb h1 { font-size: 28px; line-height: 40px; }
  :global(.pcell.one) .greet > :first-child { display: none; }
  .brand.pb .greet { margin: 0; }
  /* Buttons on the free page: fitTools sets their size (--b) and how many stand
     in a row (--cols). The surface behind them is as wide as they are; at the
     edge of the page they end with it. */
  .tools.pb.fit-tools {
    --b: 32px; width: fit-content; height: auto; flex: none; margin: auto; box-sizing: border-box; align-self: center; display: grid; grid-template-columns: repeat(var(--cols, 6), auto);
    justify-content: center; align-content: center; place-items: center; gap: 4px;
  }
  :global(.pcell.at-left) .tools.pb.fit-tools { align-self: flex-start; margin-left: 0; }
  :global(.pcell.at-right:not(.at-left)) .tools.pb.fit-tools { align-self: flex-end; margin-right: 0; }
  :global(body.has-bg .pcell.one) .tools.pb.fit-tools { padding: 0; border: 0; }
  .fit-tools > button { width: var(--b); height: var(--b); min-width: 0; min-height: 0; padding: 0; display: inline-grid; place-items: center; flex: none; --sym: 20px; }
  :global(.pcell.one) .fit-tools > button { --sym: 18px; }
  .fit-tools .net-label { display: none; }
  .fit-tools > .logout.armed { width: auto; padding: 0 10px; font-size: 13px; }
  .fit-tools > .settings-btn.wide { width: auto; max-width: 100%; display: inline-flex; gap: 8px; padding: 0 12px; }
  /* Too narrow for the name: only the symbol. */
  @container (max-width: 150px) {
    .fit-tools > .settings-btn.wide { width: var(--b); padding: 0; justify-content: center; }
    .settings-btn.wide .btn-label { display: none; }
  }
  .fit-board { width: 100%; max-width: 280px; height: var(--ctl); flex: none !important; margin: auto; align-self: center; display: flex; }
  :global(.pcell.at-left) .fit-board { margin-left: 0; align-self: flex-start; }
  :global(.pcell.at-right:not(.at-left)) .fit-board { margin-right: 0; align-self: flex-end; }
  .fit-board .boards { width: 100%; height: 100%; }
  .fit-board .board-btn { width: 100%; height: 100%; min-height: 0; font-size: var(--ctl-font); padding: 0 12px; gap: 8px; justify-content: flex-start; border-radius: var(--r-sm); }
  .fit-board .caret { margin-left: auto; }
  .arrangebar { border-color: var(--accent); }
  /* Both bars are one line of the same height, so the page does not jump between them. */
  .editbar { position: sticky; top: 8px; z-index: 40; display: flex; gap: 8px; align-items: center; height: 52px; padding: 0 10px 0 16px; font-size: 14px; background: var(--surface-solid); }
  .editbar button.small { flex: none; height: var(--h-s); padding-block: 0; }
  .editbar button.small.icon { width: var(--h-s); padding: 0; }
  .bar-title { display: inline-flex; align-items: center; gap: 8px; font-weight: 600; margin-right: 8px; white-space: nowrap; }
  .bar-hint { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; color: var(--muted); }
  .menu-label.first { border: 0; margin: 0; }
  .menu-note { margin: 0; padding: 4px 10px 6px; max-width: 260px; font-size: 12px; color: var(--muted); }
  @media (max-width: 900px) { .wide-only, .bar-title > span { display: none; } }
  @media (max-width: 640px) { .bar-hint { display: none; } }
  .group { display: grid; gap: 12px; }
  /* Jumped to from the search: a little room above, and the title lights up briefly. */
  .group, .locked { scroll-margin-top: 16px; }
  /* With the jump bar the groups land just below it, however many rows it has. */
  .page:has(.jumpbar) :is(.group, .locked) { scroll-margin-top: calc(var(--jump-h, 50px) + 16px); }
  .page.jb-sticky :is(.group, .locked) { scroll-margin-top: calc(var(--jump-h, 50px) + 16px); }
  /* Jump bar: sticks to the top while scrolling, the group you are in is marked.
     Always one row; many groups scroll sideways, the marked one stays in view. */
  .jumpbar { position: sticky; top: 0; z-index: 25; margin: -14px -8px -10px; padding: 8px; min-width: 0; }
  .jumpbar::before { content: ''; position: absolute; inset: 0; border-radius: var(--radius); background: color-mix(in srgb, var(--surface-solid) 82%, transparent); backdrop-filter: blur(12px); opacity: 0; transition: opacity .2s; pointer-events: none; }
  .jumpbar.stuck::before { opacity: 1; }
  .jump-chips { position: relative; display: flex; gap: 4px; justify-content: safe center; overflow-x: auto; scrollbar-width: none; }
  .jump-chip { flex: none; height: 32px; min-height: 0; padding: 0 12px; font-size: 13px; border-radius: var(--r-xs); background: var(--surface); backdrop-filter: blur(10px); border: 1px solid var(--border); color: var(--muted); white-space: nowrap; }
  .jump-chip:hover { color: var(--text); border-color: var(--border-strong); }
  .jump-chip.on { background: color-mix(in srgb, var(--accent) 20%, var(--surface-solid)); border-color: var(--accent); color: var(--text); font-weight: 500; }
  /* Phone button and sheet; hidden on larger screens. */
  .jump-fab { display: none; }
  .jump-backdrop { position: fixed; inset: 0; z-index: 70; background: rgba(0, 0, 0, .5); display: flex; align-items: flex-end; }
  .jump-sheet { outline: none; width: 100%; max-height: 70vh; overflow-y: auto; background: var(--surface-solid); border-radius: 18px 18px 0 0; border-top: 1px solid var(--border-strong); padding: 12px 12px calc(14px + env(safe-area-inset-bottom)); display: grid; gap: 2px; animation: sheet .2s ease-out; }
  @keyframes sheet { from { transform: translateY(40%); opacity: 0; } }
  .sheet-head { display: flex; align-items: center; justify-content: space-between; padding: 2px 6px 8px; }
  .sheet-item { display: flex; justify-content: space-between; align-items: center; gap: 10px; border: 0; background: none; text-align: left; padding: 12px 10px; border-radius: var(--r-sm); font-size: 15px; }
  .sheet-item.on { background: color-mix(in srgb, var(--accent) 16%, transparent); color: var(--accent-text); }
  .sheet-item .muted { font-size: 12.5px; }
  .group.flash .group-head h2 { color: var(--accent-text); transition: color .2s; }
  .group.flash .group-head::before { content: ''; width: 4px; height: 18px; border-radius: 2px; background: var(--accent); animation: flash 1.6s ease-out; }
  .locked.flash { border-color: var(--accent); }
  @keyframes flash { 0%, 60% { opacity: 1; } 100% { opacity: 0; } }
  .group-head { display: flex; align-items: center; gap: 8px; min-height: 30px; }
  .group-head h2 { margin: 0; font-size: 15px; font-weight: 600; }
  .group-tools { display: flex; gap: 2px; flex-wrap: wrap; }
  .vis { font-size: 12px; color: var(--muted); }
  .locked { display: flex; align-items: center; gap: 10px; padding: 10px 14px; flex-wrap: wrap; }
  .lock-name { font-size: 13px; color: var(--muted); font-weight: 600; }
  .locked input { width: 180px; padding: 6px 10px; }
  .lock-hint { flex-basis: 100%; }
  .net { position: relative; display: inline-flex; align-items: center; gap: 6px; padding: 6px 10px; font-size: 13px; color: var(--muted); }
  /* Chosen by hand: a small dot in the corner, never a line of its own. */
  .manual { position: absolute; top: 4px; right: 4px; width: 7px; height: 7px; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 2px var(--surface-solid); }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 12px; grid-auto-flow: dense; align-items: start; }
  /* Uniform: every tile one column of the same width; tiles in a row share the tallest one's height. */
  .grid.uniform { grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); align-items: stretch; }
  /* Compact: small square tiles with the icon. */
  .grid.compact { grid-template-columns: repeat(auto-fill, minmax(104px, 1fr)); align-items: stretch; }
  .grid.compact .add { min-height: 0; aspect-ratio: 1; }
  /* A group on the free page: its tiles share its whole width, no empty columns
     on the right (auto-fit instead of auto-fill). The small icons keep their size. */
  @media (min-width: 641px) {
    :global(.pcell.pb-group) .grid:not(.compact) { grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); }
    :global(.pcell.pb-group) .grid.uniform { grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); }
  }
  .keylist { display: grid; gap: 8px; }
  .keylist div { display: flex; align-items: center; gap: 8px; }
  .keylist span { margin-left: 4px; }
  kbd { display: inline-grid; place-items: center; min-width: 26px; height: 26px; padding: 0 6px; border: 1px solid var(--border-strong); border-bottom-width: 2px; border-radius: 6px; font: 600 13px ui-monospace, monospace; background: var(--surface-2); }
  .free-add { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); }
  .slot { display: contents; }
  .slot.drop > :global(.tile) { border-color: var(--accent); transform: translateZ(0) scale(1.02); }
  .slot.dragging > :global(.tile) { opacity: .4; }
  .add { border: 1px dashed var(--border-strong); background: transparent; min-height: 68px; border-radius: var(--radius); color: var(--muted); }
  .empty { padding: 36px 24px; text-align: center; display: grid; gap: 12px; justify-items: center; }
  .empty h2 { margin: 0; }
  .empty p { margin: 0; max-width: 520px; }
  .center { justify-content: center; flex-wrap: wrap; }

  @media (max-width: 900px) {
    /* minmax(0, …): the title block may shrink and never pushes over the icons. */
    .top { grid-template-columns: minmax(0, 1fr) auto; }
    .top :global(.search) { grid-column: 1 / -1; grid-row: 2; max-width: none; }
  }
  @media (max-width: 640px) {
    .net-label { display: none; }
    /* Title and dashboard button stay side by side in every theme: wide theme
       fonts (monospace, serif, capitals) shrink the title and shorten the
       dashboard name with "…" instead of wrapping or overlapping the icons. */
    .title-row { flex-wrap: nowrap; min-width: 0; gap: 8px; }
    h1 { font-size: clamp(18px, 6.2vw, 24px); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; flex: 0 1 auto; }
    .boards { min-width: 0; flex: 0 1 auto; }
    .board-btn { max-width: 100%; min-width: 0; padding: 0 8px; font-size: 13px; }
    .board-name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .greet { font-size: 12.5px; }
    .when { white-space: normal; }
    /* Icons in a compact block of two rows that matches the height of the title
       block: 2 + 2 for four icons, 3 + 2 or 3 + 3 when there are more. */
    .tools { display: grid; grid-template-columns: repeat(2, 38px); justify-content: center; align-content: center; align-self: stretch; gap: 2px; }
    .tools:has(> :nth-child(5)) { grid-template-columns: repeat(3, 38px); }
    .tools:has(> :nth-child(3)):not(:has(> :nth-child(4))) { grid-template-columns: repeat(3, 38px); } /* three icons in one row, not 2 + 1 */
    .tools :global(button) { width: 38px; height: 38px; padding: 0; justify-content: center; }
    /* No room for the question in the icon block: a check mark asks instead. */
    .logout.armed { width: 38px; padding: 0; }
    .logout-ask { display: none; }
    .logout-check { display: inline; }
    .locked { display: grid; grid-template-columns: minmax(0, 1fr); }
    .locked .spacer { display: none; }
    .locked input { width: 100%; }
    .page { padding: 16px 16px 60px; gap: 22px; }
    /* Phones have no jump bar; the round button takes over. */
    .jump-fab {
      display: grid; place-items: center; position: fixed; right: 16px; bottom: calc(18px + env(safe-area-inset-bottom)); z-index: 50;
      width: 48px; height: 48px; padding: 0; border-radius: 50%; background: var(--accent); border-color: var(--accent); color: var(--on-accent, #fff);
      box-shadow: var(--shadow); opacity: 0; transform: translateY(12px) scale(.9); pointer-events: none; transition: opacity .2s, transform .2s;
    }
    .jump-fab.show { opacity: 1; transform: none; pointer-events: auto; }
    .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
    .grid.uniform { grid-template-columns: minmax(0, 1fr); }
    .grid.compact { grid-template-columns: repeat(auto-fill, minmax(84px, 1fr)); }
  }
</style>

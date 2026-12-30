<script>
  import SymbolPicker from './SymbolPicker.svelte';
  import SymText from './SymText.svelte';
  import Sym from './Sym.svelte';
  import { put, post, get, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import Modal from './Modal.svelte';
  import { detectLocal } from './network.svelte.js';
  import { t, i18n, setLang } from './i18n.svelte.js';
  import { confirmDialog, promptDialog } from './dialog.svelte.js';
  import { offerForget } from './forget.js';
  import BackgroundPicker from './BackgroundPicker.svelte';
  import { parseBackgrounds, ROTATE_CHOICES, splitBackground, joinBackground, backgroundImages } from './backgrounds.js';
  import LiveBackground from './LiveBackground.svelte';
  import Ambient from './Ambient.svelte';
  import { LIVE_DEFAULT, LIVE_STYLES, LIVE_PALETTES, LIVE_PATTERNS, liveAccent } from './live.js';

  // "Every 5 minutes" and so on, for the background rotation.
  const rotateLabel = (sec) =>
    !sec ? t('bei jedem Öffnen') : sec < 3600 ? t('alle {n} Min.', { n: sec / 60 }) : sec === 3600 ? t('stündlich') : t('täglich');
  import { importFile } from './importFile.js';
  import { browserNotify, setBrowserNotify, notifySupported } from './browserNotify.svelte.js';
  import { ACTIONS, keymap, usableKey, keyLabel, isModifier } from './shortcuts.js';
  import { THEMES, SEASONS } from './themes.js';
  import Users from './Users.svelte';
  import AiSettings from './AiSettings.svelte';
  import Shares from './Shares.svelte';
  import WallSettings from './WallSettings.svelte';
  import Rules from './Rules.svelte';

  // section: the area to open first, e.g. "notify".
  let { settings, boards = [], boardId, notify = {}, docker = false, username, role = 'admin', sso = null, ai = null, photoTiles = [], groups = [], debug = false, debugForced = false, section = '', update = null, version = '', system = {}, onClose, onSaved, onSwitchBoard, onTour = null } = $props();
  // svelte-ignore state_referenced_locally
  const admin = role === 'admin';

  // Editable copy of the user's own dashboards (shared ones are listed under "Shared with you").
  // svelte-ignore state_referenced_locally
  let boardRows = $state(boards.filter((b) => !b.shared).map((b) => ({ ...b, name: t(b.name) })));
  let newBoard = $state({ name: '', icon: 'sym:koffer' });

  async function saveBoard(b) {
    try {
      if (!b.name.trim()) return;
      await put(`/boards/${b.id}`, { name: b.name, icon: b.icon, background: b.background, theme: b.theme || '' });
      flash();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function addBoard(e) {
    e.preventDefault();
    try {
      const b = await post('/boards', $state.snapshot(newBoard));
      boardRows.push(b);
      newBoard = { name: '', icon: 'sym:koffer' };
      toast(t('Dashboard „{name}“ angelegt', { name: b.name }));
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
  async function removeBoard(b) {
    const ok = await confirmDialog(t('Dashboard „{name}“ mit allen Gruppen und Kacheln löschen?', { name: b.name }), { danger: true });
    if (!ok) return;
    try {
      await del(`/boards/${b.id}`);
      boardRows.splice(boardRows.indexOf(b), 1);
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  // svelte-ignore state_referenced_locally
  let s = $state({
    title: 'Heimdeck', theme: 'auto', accent: '#5b8cff', background: '', searchEngine: 'duckduckgo', searchUrl: '',
    openInNewTab: 'true', showGreeting: 'true', showUptime: 'true', localHosts: '', uniformTiles: 'false',
    ntfyUrl: '', notifyAfter: '2', notifyRecovery: 'true', notifyExternal: 'true', dockerUpdates: 'false', dockerControl: 'false',
    ...$state.snapshot(settings),
  });
  // svelte-ignore state_referenced_locally
  s.tileLayout ||= settings.uniformTiles === 'true' ? 'uniform' : 'auto';
  let pw = $state({ current: '', new: '' });
  const accents = ['#5b8cff', '#3ecf8e', '#a78bfa', '#f5b942', '#fb7d4b', '#f2555a', '#22c3d6', '#ec4899'];

  const setFlag = (key) => (e) => saveSetting({ [key]: String(e.target.checked) });

  // Areas of the dialog. Phones first show the list, then one area with a back arrow.
  // Areas marked admin hold settings for the whole Heimdeck.
  const SECTIONS = [
    { id: 'general', label: 'Allgemein', icon: 'regler' },
    { id: 'look', label: 'Aussehen', icon: 'farbe' },
    { id: 'boards', label: 'Dashboards', icon: 'kacheln' },
    { id: 'search', label: 'Suche', icon: 'suche' },
    { id: 'wall', label: 'Wand-Tablet', icon: 'tablet' },
    { id: 'network', label: 'Netzwerk und Docker', icon: 'netz', admin: true },
    { id: 'notify', label: 'Benachrichtigungen', icon: 'glocke' },
    { id: 'auto', label: 'Automationen', icon: 'blitz' },
    { id: 'keys', label: 'Tastenkürzel', icon: 'tastatur' },
    { id: 'users', label: 'Benutzerverwaltung', icon: 'menschen', admin: true },
    { id: 'ai', label: 'KI', icon: 'funke', admin: true },
    { id: 'account', label: 'Konto und Sicherung', icon: 'schloss' },
    { id: 'info', label: 'Info', icon: 'info' },
  ].filter((x) => admin || (!x.admin && !(x.id === 'auto' && settings.automationsAdmins === 'true')));
  const phone = () => matchMedia('(max-width: 640px)').matches;
  // svelte-ignore state_referenced_locally
  let current = $state(section || (phone() ? '' : 'general'));
  let pane;

  // Searching the settings: every area is rendered (inactive ones hidden), so
  // the search can look at their real, translated text.
  let query = $state('');
  let sectionEls = {};
  let matches = $derived.by(() => {
    const q = query.trim().toLowerCase();
    if (!q) return SECTIONS.map((x) => x.id);
    return SECTIONS.filter((x) => (t(x.label) + ' ' + (sectionEls[x.id]?.textContent || '')).toLowerCase().includes(q)).map((x) => x.id);
  });
  $effect(() => {
    // While searching on a larger screen, show the first area that matches.
    if (query.trim() && matches.length && !matches.includes(current) && !phone()) current = matches[0];
  });
  function open(id) {
    current = id;
    pane?.scrollTo(0, 0);
  }

  // The language switches right away and is saved on its own.
  async function changeLanguage(e) {
    const lang = e.target.value;
    setLang(lang);
    try {
      await put('/settings', { language: lang });
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }

  // Keyboard shortcuts: a click on a key waits for the next key press. Saved right away.
  let keys = $state(keymap(settings));
  let shortcutsOn = $state(settings.shortcutsOff !== 'true');
  let recording = $state('');
  async function saveKeys(extra = {}) {
    try {
      await put('/settings', { shortcuts: JSON.stringify($state.snapshot(keys)), shortcutsOff: String(!shortcutsOn), ...extra });
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
  function recordKey(e) {
    if (!recording) return;
    e.preventDefault();
    e.stopPropagation();
    if (isModifier(e.key)) return;
    const id = recording;
    recording = '';
    if (e.key === 'Escape') return;
    if (e.key === 'Backspace' || e.key === 'Delete') {
      keys[id] = '';
    } else if (!usableKey(e.key)) {
      toast(t('Diese Taste geht nicht – bitte eine Buchstaben-, Zeichen- oder Satzzeichen-Taste wählen (Ziffern 1–9 wechseln das Dashboard).'), 'bad');
      return;
    } else {
      const other = ACTIONS.find((a) => a.id !== id && keys[a.id] === e.key);
      if (other) {
        keys[other.id] = ''; // a key does one thing; the other action loses it
        toast(t('„{key}“ war für „{action}“ belegt – dort ist es jetzt leer.', { key: keyLabel(e.key), action: t(other.label) }));
      }
      keys[id] = e.key;
    }
    saveKeys();
  }
  // One shortcut back to its default; another action using that key gives it up.
  function resetKey(a) {
    const other = ACTIONS.find((o) => o.id !== a.id && keys[o.id] === a.key);
    if (other) keys[other.id] = '';
    keys[a.id] = a.key;
    saveKeys();
  }
  function resetKeys() {
    keys = keymap({});
    saveKeys();
  }

  // The debug mode switches right away and is saved on its own, like the language.
  async function toggleDebug(e) {
    try {
      await put('/settings', { debug: String(e.target.checked) });
      toast(e.target.checked ? t('Debug-Modus eingeschaltet') : t('Debug-Modus ausgeschaltet'));
      onSaved({ keepOpen: true });
    } catch (err) {
      e.target.checked = !e.target.checked;
      toast(err.message, 'bad');
    }
  }

  // Every change is saved right away – there are no Save buttons to forget.
  // A short "Saved" at the bottom of the sidebar confirms it.
  let savedFlash = $state(false);
  let flashTimer;
  function flash() {
    savedFlash = true;
    clearTimeout(flashTimer);
    flashTimer = setTimeout(() => (savedFlash = false), 1800);
  }
  // Page width per dashboard, kept as one setting {"boardId": width}.
  let boardWidths = $derived.by(() => { try { return JSON.parse(s.pageWidthBoards || '{}') || {}; } catch { return {}; } });
  function saveBoardWidth(id, width) {
    const next = { ...boardWidths };
    if (width) next[id] = width; else delete next[id];
    const v = Object.keys(next).length ? JSON.stringify(next) : '';
    s.pageWidthBoards = v;
    saveSetting({ pageWidthBoards: v });
  }
  async function saveSetting(change) {
    const before = Object.fromEntries(Object.keys(change).map((k) => [k, s[k]]));
    Object.assign(s, change);
    try {
      await put('/settings', change);
      flash();
      onSaved({ keepOpen: true });
    } catch (err) {
      Object.assign(s, before); // the switch shows what is saved
      toast(err.message, 'bad');
    }
  }
  // The address to enter in the Chrome extension.
  async function copyOrigin() {
    try {
      await navigator.clipboard.writeText(location.origin);
      toast(t('Adresse kopiert'), 'ok');
    } catch {
      toast(location.origin);
    }
  }

  // ---- Aussehen: a start page and four pages ----
  const LOOK_PAGES = [
    { id: 'theme', name: 'Theme' },
    { id: 'bg', name: 'Hintergrund' },
    { id: 'tiles', name: 'Kacheln und Seite' },
    { id: 'motion', name: 'Bewegung' },
  ];
  let lookPage = $state('');
  let themeMode = $derived((s.theme, document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'));
  // The background in layers: pictures (or the theme's colour) and the light
  // over them. Switching one off keeps what it had, so switching on brings it back.
  let bg = $derived(splitBackground(s.background));
  let keptPictures = '', keptLight = null;
  function setBackground(v) {
    s.background = v;
    saveSetting({ background: v });
  }
  function setPictures(v) {
    if (bg.pictures && !v) keptPictures = bg.pictures;
    setBackground(joinBackground(bg.live, v));
  }
  function setLight(l) {
    if (bg.live && !l) keptLight = bg.live;
    setBackground(joinBackground(l, bg.pictures));
  }
  let lightSpeed = $state(50);
  $effect.pre(() => {
    lightSpeed = bg.live?.speed ?? 50;
  });
  const speedLabel = (v) => (v === 0 ? t('steht still') : v < 30 ? t('langsam') : v < 70 ? t('mittel') : t('schnell'));
  // The first picture, for the preview.
  let previewPicture = $state('');
  $effect(() => {
    const pictures = bg.pictures;
    backgroundImages(pictures).then((list) => (previewPicture = list[0] || ''));
  });
  const nameOf = (list, id) => t(list.find((x) => x.id === id)?.name || '');
  // One line per card: what is set now.
  function lookSummary(id) {
    if (id === 'theme') {
      const accent = s.accent === 'live' ? t('Akzent vom Licht') : s.accent ? t('eigene Akzentfarbe') : '';
      return [nameOf(THEMES, s.theme || 'auto'), s.seasonal === 'true' ? t('Festtage automatisch') : '', accent].filter(Boolean).join(' · ');
    }
    if (id === 'bg') {
      const pics = parseBackgrounds(bg.pictures);
      const ground = !pics.length ? t('Farbe vom Theme')
        : pics.length > 1 ? t('{n} Bilder im Wechsel', { n: pics.length })
        : pics[0].kind === 'builtin' ? pics[0].name : pics[0].kind === 'album' ? t('Album „{name}“', { name: pics[0].name }) : t('eigenes Bild');
      const fx = pics.length && s.backgroundFx ? (s.backgroundFx === 'dim' ? t('abgedunkelt') : t('weich und dunkel')) : '';
      const light = bg.live ? `${t('Licht')}: ${nameOf(LIVE_STYLES, bg.live.style)}, ${nameOf(LIVE_PALETTES, bg.live.palette)}` + (bg.live.pattern !== 'none' ? ` · ${nameOf(LIVE_PATTERNS, bg.live.pattern)}` : '') : t('kein Licht');
      return [ground, fx, light].filter(Boolean).join(' · ');
    }
    if (id === 'tiles') {
      const style = { '': t('Glas'), tinted: t('Getönt'), solid: t('Massiv') }[s.tileStyle || ''];
      const size = { auto: t('Größe automatisch'), uniform: t('alle gleich groß'), icons: t('kompakt'), 'icons-hover': t('kompakt') }[s.tileLayout] || '';
      const corners = { square: t('eckig'), round: t('sehr rund') }[s.corners] || '';
      return [style, size, corners, s.density === 'compact' ? t('kompakte Abstände') : ''].filter(Boolean).join(' · ');
    }
    return [s.startAnim === 'off' ? t('Keine Start-Animation') : t('Lichtwelle beim Öffnen'),
      bg.live ? `${t('Licht')} ${speedLabel(bg.live.speed)}` : '', s.seasonalFx === 'false' ? t('Festtags-Effekte aus') : '',
      s.motionFps === 'smooth' ? t('flüssig (24)') : s.motionFps === 'eco' ? t('sparsam (12)') : ''].filter(Boolean).join(' · ');
  }
  function lookThumb(id) {
    if (id === 'theme') {
      const [b, surface, accent] = (THEMES.find((x) => x.id === (s.theme || 'auto')) || THEMES[0]).preview;
      return `background: linear-gradient(135deg, ${b} 55%, ${surface} 55% 80%, ${accent} 80%)`;
    }
    if (id === 'bg') {
      if (previewPicture) return `background: center / cover url("${previewPicture.replace(/"/g, '%22')}")`;
      if (bg.live) {
        const p = LIVE_PALETTES.find((x) => x.id === bg.live.palette) || LIVE_PALETTES[0];
        return `background: radial-gradient(circle at 30% 30%, ${p.c[0]}, transparent 60%), radial-gradient(circle at 75% 70%, ${p.c[1]}, transparent 60%), var(--bg)`;
      }
      return 'background: var(--bg)';
    }
    if (id === 'tiles') return 'background: linear-gradient(var(--surface), var(--surface)) 8px 8px / 16px 16px no-repeat, linear-gradient(var(--surface), var(--surface)) 28px 8px / 16px 16px no-repeat, linear-gradient(var(--surface), var(--surface)) 8px 28px / 36px 16px no-repeat, var(--bg)';
    return 'background: linear-gradient(110deg, var(--surface-2) 30%, var(--accent) 50%, var(--surface-2) 70%)';
  }
  // A hint when the dashboard open now has its own theme or background.
  let ownLook = $derived.by(() => {
    const b = boards.find((x) => x.id === boardId);
    return b && (b.theme || b.background) ? t('Das gerade offene Dashboard hat ein eigenes Theme oder einen eigenen Hintergrund (unter „Dashboards“) – dort hat das Vorrang.') : '';
  });  // A theme brings its own accent colour; picking one drops a colour chosen before.
  const pickTheme = (id) => saveSetting({ theme: id, accent: s.accent === 'live' ? 'live' : '' });
  // Seasons switched off one by one (setting "seasonalOff", comma separated).
  let seasonOff = $derived((s.seasonalOff || '').split(',').filter(Boolean));
  function toggleSeason(id, on) {
    const off = on ? seasonOff.filter((x) => x !== id) : [...seasonOff, id];
    saveSetting({ seasonalOff: off.join(',') });
  }

  // ---- Info: version, update, links and what a bug report needs ----
  // svelte-ignore state_referenced_locally
  const parsedVersion = /^\d+\.\d+\.\d+/.test(version || '');
  // svelte-ignore state_referenced_locally
  const channel = !parsedVersion ? (String(version).startsWith('edge') ? t('Entwicklungsstand (edge)') : '') : version.includes('-') ? t('Testversion (Beta)') : t('Stabile Version');
  const de = () => i18n.lang === 'de';
  const fmtDate = (d, time = false) =>
    new Date(d).toLocaleString(i18n.lang === 'de' ? 'de-DE' : 'en-GB', time ? { dateStyle: 'medium', timeStyle: 'short' } : { dateStyle: 'medium' });
  const repo = 'https://github.com/MrLuigi938/heimdeck';
  const updateGuide = $derived(`${repo}/blob/main/docs/${de() ? 'de/installation.md#aktualisieren' : 'installation.md#updating'}`);
  const docsLink = $derived(`${repo}/blob/main/docs/${de() ? 'de/benutzung.md' : 'usage.md'}`);
  // svelte-ignore state_referenced_locally
  const installName = { docker: 'Docker', systemd: t('Installationsskript / Proxmox (systemd)'), binary: t('Einzelne Datei') }[system.install] || '–';
  const infoText = () =>
    [
      `Heimdeck ${version || '?'}`,
      `${t('Installation')}: ${installName}`,
      `${t('Plattform')}: ${system.os || '?'} · ${system.go || '?'}`,
      `${t('Browser')}: ${navigator.userAgent}`,
      `Debug: ${debug ? 'an' : 'aus'}`,
    ].join('\n');
  // "Report a bug" opens a new GitHub issue with the version details filled in.
  const issueLink = $derived(`${repo}/issues/new?body=${encodeURIComponent('\n\n---\n' + infoText())}`);
  async function copyInfo() {
    try {
      await navigator.clipboard.writeText(infoText());
      toast(t('Kopiert'));
    } catch {
      toast(t('Kopieren nicht möglich – bitte von Hand markieren.'), 'bad');
    }
  }

  // A custom search engine is only saved together with its address: picking
  // "Custom …" first shows the field, leaving the filled field saves both.
  function pickEngine() {
    if (s.searchEngine !== 'custom' || (s.searchUrl || '').trim()) saveSetting({ searchEngine: s.searchEngine, searchUrl: s.searchUrl || '' });
  }
  function saveCustomEngine() {
    if ((s.searchUrl || '').trim()) saveSetting({ searchEngine: 'custom', searchUrl: s.searchUrl.trim() });
  }
  // For text fields: saved when the field is left or Enter is pressed.
  const saveField = (key) => () => saveSetting({ [key]: (s[key] || '').trim() });

  // Notification channels. The Discord webhook and the ntfy token are secrets:
  // the server only says whether they are set.
  // svelte-ignore state_referenced_locally
  let nf = $state({ discordWebhook: '', ntfyToken: '', telegramToken: '', discordSet: !!notify.discord, ntfyTokenSet: !!notify.ntfyToken, telegramSet: !!notify.telegram });
  let testing = $state(false);

  // Secrets (webhook, tokens) are saved when their field is left; only filled ones are sent.
  async function saveSecrets() {
    const body = {};
    if (nf.discordWebhook) body.discordWebhook = nf.discordWebhook;
    if (nf.ntfyToken) body.ntfyToken = nf.ntfyToken;
    if (nf.telegramToken) body.telegramToken = nf.telegramToken;
    if (!Object.keys(body).length) return;
    try {
      const res = await put('/notify', body);
      nf = { discordWebhook: '', ntfyToken: '', telegramToken: '', discordSet: res.discord, ntfyTokenSet: res.ntfyToken, telegramSet: res.telegram };
      flash();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function removeSecret(key) {
    try {
      const res = await put('/notify', { [key]: '' });
      nf.discordSet = res.discord;
      nf.ntfyTokenSet = res.ntfyToken;
      nf.telegramSet = res.telegram;
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  // Asks Telegram which chats wrote to the bot and fills in the chat ID.
  let findingChats = $state(false);
  let chatChoices = $state([]);
  // Morning report times; a time set otherwise stays selectable.
  const reportTimes = (cur) => {
    const list = [];
    for (let h = 5; h <= 10; h++) list.push(`${String(h).padStart(2, '0')}:00`, `${String(h).padStart(2, '0')}:30`);
    if (cur && !list.includes(cur)) list.push(cur);
    return list.sort();
  };

  // What the AI remembers for this account.
  let memory = $state([]);
  let memText = $state('');
  $effect(() => {
    if (ai) get('/ai/memory').then((m) => (memory = m)).catch(() => {});
  });
  async function addMemory() {
    const text = memText.trim();
    if (!text) return;
    try {
      const item = await post('/ai/memory', { text });
      if (!memory.some((m) => m.id === item.id)) memory = [...memory, item];
      memText = '';
      flash();
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function forgetMemory(id) {
    try {
      await del(`/ai/memory/${id}`);
      memory = memory.filter((m) => m.id !== id);
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function findChats() {
    findingChats = true;
    try {
      const res = await post('/notify/telegram/chats', { token: nf.telegramToken || '' });
      chatChoices = res.chats;
      if (!res.chats.length) {
        toast(t('Noch keine Nachricht an deinen Bot gefunden. Schreib ihm in Telegram etwas (z. B. „Hallo“) und klick dann nochmal auf „Chat-ID suchen“.'), 'bad');
      } else {
        await saveSetting({ telegramChat: res.chats[0].id });
        toast(res.chats.length === 1
          ? t('Chat-ID von „{name}“ eingetragen.', { name: res.chats[0].name || res.chats[0].id })
          : t('{n} Chats gefunden – bitte unten auswählen.', { n: res.chats.length }));
      }
    } catch (e) {
      toast(e.message, 'bad');
    }
    findingChats = false;
  }

  async function testNotify() {
    testing = true;
    try {
      await saveSecrets();
      const res = await post('/notify/test');
      toast(t('Testnachricht gesendet ({n} Kanal/Kanäle)', { n: res.sent }));
    } catch (e) {
      toast(e.message, 'bad');
    }
    testing = false;
  }

  async function toggleBrowser(e) {
    const ok = await setBrowserNotify(e.target.checked);
    if (!ok) {
      e.target.checked = browserNotify.on;
      toast(t('Der Browser hat Benachrichtigungen nicht erlaubt'), 'bad');
    }
  }

  // Linking takes the account's password, then goes to the provider.
  async function linkSso() {
    const password = await promptDialog(t('Zum Verknüpfen bitte dein Heimdeck-Passwort eingeben.'), { title: t('Mit {name} verknüpfen', { name: sso.label }), secret: true, confirmLabel: t('Weiter') });
    if (!password) return;
    try {
      const res = await post('/oidc/link', { password });
      location.href = res.url;
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function unlinkSso() {
    if (!(await confirmDialog(t('Verknüpfung mit {name} lösen? Danach meldest du dich wieder mit deinem Passwort an.', { name: sso.label })))) return;
    try {
      await del('/account/sso');
      sso = { ...sso, linked: false };
      toast(t('Verknüpfung gelöst'));
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function changePassword() {
    try {
      await put('/password', $state.snapshot(pw));
      pw = { current: '', new: '' };
      toast(t('Passwort geändert'));
    } catch (e) {
      toast(e.message, 'bad');
    }
  }

  async function exportBackup() {
    let data;
    try {
      data = await get('/export');
    } catch (err) {
      toast(err.message, 'bad');
      return;
    }
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = 'heimdeck-backup.json';
    a.click();
    URL.revokeObjectURL(a.href);
  }

  async function importBackup(e) {
    // Into the open dashboard – or the first own one when a shared one is open.
    const target = boardRows.some((b) => b.id === boardId) ? boardId : boardRows[0]?.id;
    if (await importFile(e.target.files[0], target)) onSaved();
    e.target.value = '';
  }

  // A workflow being edited is asked about before the window takes it along.
  let rulesView = $state();
  async function close() {
    if (!rulesView || (await rulesView.mayClose())) onClose();
  }

  async function logout() {
    await offerForget();
    try {
      await post('/logout');
      location.reload();
    } catch (err) {
      toast(err.message, 'bad'); // still signed in
    }
  }
</script>

<!-- Capture phase: a key being recorded never reaches the dialog's own Esc handling. -->
<svelte:window onkeydowncapture={recordKey} />

<Modal title={t('Einstellungen')} onClose={close} size="settings">
  <div class="settings" class:list={!current}>
    <nav class="side" aria-label={t('Bereiche')}>
      <input class="find" type="search" bind:value={query} placeholder={t('Einstellung suchen …')} aria-label={t('Einstellung suchen …')} />
      {#each SECTIONS.filter((x) => matches.includes(x.id)) as x (x.id)}
        <button class="nav" class:on={current === x.id} onclick={() => open(x.id)} aria-current={current === x.id ? 'page' : undefined}>
          <span class="nav-icon" aria-hidden="true"><Sym n={x.icon} /></span><span class="nav-label">{t(x.label)}</span>{#if x.id === 'info' && update}<span class="nav-dot" title={t('Update verfügbar')}></span>{/if}<span class="chev" aria-hidden="true">›</span>
        </button>
      {/each}
      {#if !matches.length}<p class="help nothing">{t('Nichts gefunden.')}</p>{/if}
      <p class="saved" class:show={savedFlash} aria-live="polite">{#if savedFlash}<Sym n="haken" /> {/if}{savedFlash ? t('Gespeichert') : t('Änderungen werden sofort gespeichert')}</p>
    </nav>

    <div class="pane" bind:this={pane}>
      {#if current}
        <button class="back" onclick={() => (current = '')}>‹ {t('Einstellungen')}</button>
      {/if}

      <section hidden={current !== 'general'} bind:this={sectionEls.general}>
        <h3>{t('Allgemein')}</h3>
        <div class="grid2">
          <label class="field">
            <span>{t('Sprache')}</span>
            <select value={i18n.lang} onchange={changeLanguage}>
              <option value="de">Deutsch</option>
              <option value="en">English</option>
            </select>
          </label>
          <label class="field"><span>{t('Titel')}</span><input bind:value={s.title} onchange={saveField('title')} /></label>
        </div>
        <label class="check"><input type="checkbox" checked={s.showGreeting !== 'false'} onchange={setFlag('showGreeting')} /> {t('Begrüßung, Datum und Uhrzeit anzeigen')}</label>
        <label class="check"><input type="checkbox" checked={s.openInNewTab !== 'false'} onchange={setFlag('openInNewTab')} /> {t('Links in neuem Tab öffnen')}</label>
        <label class="check"><input type="checkbox" checked={s.showUptime !== 'false'} onchange={setFlag('showUptime')} /> {t('Verfügbarkeits-Übersicht unten anzeigen')}</label>
        <label class="check"><input type="checkbox" checked={s.jumpBar === 'true'} onchange={setFlag('jumpBar')} /> {t('Sprungleiste mit den Gruppen unter der Suche')}</label>
        <p class="help indent">{t('Zu jeder Gruppe springen geht immer über die Suche („Springen zu“). Die Leiste zeigt die Gruppen zusätzlich dauerhaft an – ab drei Gruppen, nicht auf dem Handy. Sie bleibt beim Scrollen oben stehen und zeigt, in welcher Gruppe du gerade bist.')}</p>
        <p class="help indent">{t('Auf einer frei angeordneten Seite kommt die Leiste als Block dazu (Seite anordnen → ＋ Block → Sprungleiste). Mit diesem Häkchen bleibt der Block beim Scrollen oben stehen.')}</p>
        <label class="check"><input type="checkbox" checked={s.jumpButton !== 'false'} onchange={setFlag('jumpButton')} /> {t('Auf dem Handy: Knopf zum Springen unten rechts')}</label>
        <p class="help indent">{t('Erscheint beim Herunterscrollen und öffnet die Liste der Gruppen. Springen geht auch immer über die Suche.')}</p>

        <!-- The Chrome extension (extras/chrome-newtab): Heimdeck as the new tab,
             with the cursor in its search instead of the address bar. -->
        <div class="ext-card">
          <img src="/icon.svg" width="44" height="44" alt="" />
          <div class="ext-text">
            <strong>{t('Heimdeck als neuer Tab in Chrome')}</strong>
            <span class="help">{t('Chrome setzt den Cursor in einem neuen Tab immer in die Adressleiste – auch wenn Heimdeck dort als Seite eingestellt ist. Das Heimdeck-Plugin öffnet dein Dashboard so, dass du sofort in der Suche tippen kannst. Für Chrome und Edge.')}</span>
            <ol class="ext-steps">
              <li>{t('Plugin herunterladen und den ZIP-Ordner entpacken.')}</li>
              <li>{@html t('In Chrome {page} öffnen und oben rechts den <b>Entwicklermodus</b> einschalten.', { page: '<code>chrome://extensions</code>' })}</li>
              <li>{@html t('<b>Entpackte Erweiterung laden</b> und den entpackten Ordner wählen.')}</li>
              <li>{t('Auf der Seite, die sich öffnet, diese Adresse eintragen:')} <button class="small" onclick={copyOrigin}>{location.origin} ⧉</button></li>
            </ol>
            <div class="row"><a class="button primary small" href="/api/extension/chrome.zip" download><Sym n="laden" /> {t('Plugin herunterladen')}</a></div>
          </div>
        </div>
      </section>

      <section hidden={current !== 'look'} bind:this={sectionEls.look}>
        <!-- Aussehen: a start page with the look as it is now and four cards,
             each leading to its own page (Theme, Hintergrund, Kacheln und Seite,
             Bewegung). All pages stay in the page (hidden), so the search finds them. -->
        <div class="look-head">
          {#if lookPage}
            <button class="ghost look-back" onclick={() => (lookPage = '')}>‹ {t('Aussehen')}</button>
            <h3>{t(LOOK_PAGES.find((p) => p.id === lookPage)?.name || '')}</h3>
          {:else}
            <h3>{t('Aussehen')}</h3>
          {/if}
        </div>

        <div hidden={!!lookPage} class="look-home">
          <div class="look-preview">{@render preview()}</div>
          {#if ownLook}<p class="help">{ownLook}</p>{/if}
          <div class="look-cards">
            {#each LOOK_PAGES as p (p.id)}
              <button class="look-card" onclick={() => (lookPage = p.id)}>
                <span class="look-thumb" style={lookThumb(p.id)}></span>
                <span class="look-text"><strong>{t(p.name)}</strong><span class="muted">{lookSummary(p.id)}</span></span>
                <span class="look-go" aria-hidden="true">›</span>
              </button>
            {/each}
          </div>
        </div>

        <div hidden={lookPage !== 'theme'} class="look-page">
          <div class="field">
            <span>{t('Theme')}</span>
            {#each [['classic', 'Klassisch'], ['fun', 'Verspielt'], ['festive', 'Festtage']] as [group, label]}
              <div class="theme-group">{t(label)}</div>
              {#if group === 'festive'}
                <!-- Festive themes can be picked like any other – and switch themselves on for their days. -->
                <div class="festive-opts">
                  <label class="check"><input type="checkbox" checked={s.seasonal === 'true'} onchange={setFlag('seasonal')} /> {t('Festtage automatisch zur passenden Zeit')}</label>
                  {#if s.seasonal === 'true'}
                    <div class="opt-row">
                      <span class="muted">{t('Zur Zeit verwenden als')}</span>
                      <div class="seg2" role="radiogroup" aria-label={t('Zur Zeit verwenden als')}>
                        <button class:on={(s.seasonalMode || 'deco') === 'deco'} role="radio" aria-checked={(s.seasonalMode || 'deco') === 'deco'} onclick={() => saveSetting({ seasonalMode: 'deco' })}>{t('Deko auf meinem Theme')}</button>
                        <button class:on={s.seasonalMode === 'theme'} role="radio" aria-checked={s.seasonalMode === 'theme'} onclick={() => saveSetting({ seasonalMode: 'theme' })}>{t('ganzes Theme')}</button>
                      </div>
                    </div>
                  {/if}
                  <div class="opt-row">
                    <span class="muted">{t('Effekte')}</span>
                    <div class="seg2" role="radiogroup" aria-label={t('Effekte')}>
                      <button class:on={s.seasonalFx !== 'false'} role="radio" aria-checked={s.seasonalFx !== 'false'} onclick={() => saveSetting({ seasonalFx: 'true' })}>{t('an (hinter den Kacheln)')}</button>
                      <button class:on={s.seasonalFx === 'false'} role="radio" aria-checked={s.seasonalFx === 'false'} onclick={() => saveSetting({ seasonalFx: 'false' })}>{t('aus')}</button>
                    </div>
                  </div>
                </div>
              {/if}
              <div class="themes">
                {#each THEMES.filter((th) => th.group === group) as th (th.id)}
                  {@const [bg, surface, accent, text] = th.preview}
                  {@const se = SEASONS.find((x) => x.id === th.id)}
                  <div class="theme-cell">
                    <button class="theme" class:active={(s.theme || 'auto') === th.id} onclick={() => pickTheme(th.id)} aria-pressed={(s.theme || 'auto') === th.id}>
                      <span class="swatch-preview" style="background:{th.id === 'auto' ? `linear-gradient(135deg, ${bg} 50%, ${surface} 50%)` : bg}">
                        <span class="mini" style="background:{surface};color:{text}"><span class="mini-line" style="background:{text}"></span><span class="mini-dot" style="background:{accent}"></span></span>
                      </span>
                      <span class="theme-name">{t(th.name)}</span>
                      {#if se}<span class="theme-when">{t(se.when)}</span>{/if}
                    </button>
                    {#if se}
                      <label class="auto" class:off={s.seasonal !== 'true'} title={s.seasonal !== 'true' ? t('Erst „Festtage automatisch“ einschalten') : ''}>
                        <input type="checkbox" disabled={s.seasonal !== 'true'} checked={!seasonOff.includes(se.id)} onchange={(e) => toggleSeason(se.id, e.target.checked)} />
                        {t('automatisch')}
                      </label>
                    {/if}
                  </div>
                {/each}
              </div>
            {/each}
            <p class="help">{t('Klick auf eine Karte: dieses Theme jetzt verwenden – Festtage auch außerhalb ihrer Zeit. „automatisch“: zur passenden Zeit von selbst ein- und danach wieder ausschalten. Bewegte Effekte entfallen, wenn im System „Bewegung reduzieren“ eingeschaltet ist.')}</p>
          </div>
          <div class="field">
            <span>{t('Akzentfarbe')}</span>
            <div class="row wrap">
              <button class="swatch theme-accent" class:active={!s.accent} onclick={() => saveSetting({ accent: '' })} title={t('Farbe des Themes')} aria-label={t('Farbe des Themes')}>✦</button>
              {#if bg.live}
                <button class="swatch from-light" class:active={s.accent === 'live'} style="background:{liveAccent(bg.live)}" onclick={() => saveSetting({ accent: 'live' })} title={t('Farbe vom Licht')} aria-label={t('Farbe vom Licht')}><Sym n="sonne" /></button>
              {/if}
              {#each accents as c}
                <button class="swatch" class:active={s.accent === c} style="background:{c}" onclick={() => saveSetting({ accent: c })} aria-label={c}></button>
              {/each}
              <input type="color" value={/^#/.test(s.accent || '') ? s.accent : '#5b8cff'} onchange={(e) => saveSetting({ accent: e.target.value })} aria-label={t('Eigene Farbe')} />
            </div>
            <span class="help"><SymText text={t('✦ die Farbe des Themes, ☀ die erste Farbe des Lichts im Hintergrund.')} /></span>
          </div>
        </div>

        <div hidden={lookPage !== 'bg'} class="look-page">
          <div class="look-preview small">{@render preview()}</div>
          <div class="field">
            <span>{t('Grund')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Grund')}>
              <button class:on={!bg.pictures} role="radio" aria-checked={!bg.pictures} onclick={() => setPictures('')}>{t('Farbe vom Theme')}</button>
              <button class:on={!!bg.pictures} role="radio" aria-checked={!!bg.pictures} onclick={() => setPictures(keptPictures || 'builtin:bifroest')}>{t('Bilder')}</button>
            </div>
            {#if bg.pictures}
              <BackgroundPicker value={bg.pictures} {photoTiles} onChange={(v) => setPictures(v)} />
              {#if parseBackgrounds(bg.pictures).length > 1 || parseBackgrounds(bg.pictures).some((e) => e.kind === 'album')}
                <label class="inline">
                  {t('Bild wechseln')}
                  <select value={s.backgroundEvery || '0'} onchange={(e) => { s.backgroundEvery = e.currentTarget.value; saveSetting({ backgroundEvery: s.backgroundEvery }); }}>
                    {#each ROTATE_CHOICES as sec}<option value={String(sec)}>{rotateLabel(sec)}</option>{/each}
                  </select>
                </label>
              {/if}
              <div class="opt-row">
                <span class="muted">{t('Bild zeigen')}</span>
                <div class="seg2" role="radiogroup" aria-label={t('Bild zeigen')}>
                  {#each [['', 'wie es ist'], ['dim', 'abgedunkelt'], ['soft', 'weich und dunkel']] as [id, label]}
                    <button class:on={(s.backgroundFx || '') === id} role="radio" aria-checked={(s.backgroundFx || '') === id} onclick={() => saveSetting({ backgroundFx: id })}>{t(label)}</button>
                  {/each}
                </div>
              </div>
            {/if}
          </div>
          <div class="field">
            <span>{t('Licht darüber')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Licht darüber')}>
              <button class:on={!bg.live} role="radio" aria-checked={!bg.live} onclick={() => setLight(null)}>{t('aus')}</button>
              <button class:on={!!bg.live} role="radio" aria-checked={!!bg.live} onclick={() => setLight(keptLight || LIVE_DEFAULT)}>{t('an')}</button>
            </div>
            {#if bg.live}
              <LiveBackground live={bg.live} mode={themeMode} showSpeed={false} onChange={setLight} />
              <span class="help">{bg.pictures ? t('Das Licht leuchtet über dem Bild, ohne es zu verdecken.') : t('Bewegtes Licht auf der Farbe des Themes.')} {t('Wie schnell es sich bewegt: unter „Bewegung“.')}</span>
            {:else}
              <span class="help">{t('Bewegtes Licht in Farben deiner Wahl – über einem Bild oder auf der Farbe des Themes, mit einem feinen Muster, wenn du magst.')}</span>
            {/if}
          </div>
        </div>

        <div hidden={lookPage !== 'tiles'} class="look-page">
          <div class="field">
            <span>{t('Kacheln')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Kacheln')}>
              {#each [['', 'Glas (durchscheinend)'], ['tinted', 'Getönt (Akzentfarbe)'], ['solid', 'Massiv']] as [id, label]}
                <button class:on={(s.tileStyle || '') === id} role="radio" aria-checked={(s.tileStyle || '') === id} onclick={() => saveSetting({ tileStyle: id })}>{t(label)}</button>
              {/each}
            </div>
          </div>
          <label class="field">
            <span>{t('Kachelgröße')}</span>
            <select bind:value={s.tileLayout} onchange={() => saveSetting({ tileLayout: s.tileLayout })}>
              <option value="auto">{t('Automatisch – Kacheln mit Live-Daten breiter')}</option>
              <option value="uniform">{t('Einheitlich – alle Kacheln gleich groß')}</option>
              <option value="icons">{t('Kompakt – Icon mit Namen darunter')}</option>
              <option value="icons-hover">{t('Kompakt – nur Icon, Name beim Darüberfahren')}</option>
            </select>
            <span class="help">{t('Gilt für alle Gruppen – außer denen, bei denen du unter „Gruppe bearbeiten“ eine eigene Kachelgröße gewählt hast.')} {t('Kompakte Kacheln zeigen keine Live-Daten, nur Icon und Status.')}</span>
          </label>
          <div class="grid4">
            <label class="field">
              <span>{t('Ecken')}</span>
              <select value={s.corners || ''} onchange={(e) => saveSetting({ corners: e.target.value })}>
                <option value="">{t('Wie das Theme')}</option>
                <option value="square">{t('Eckig')}</option>
                <option value="round">{t('Sehr rund')}</option>
              </select>
            </label>
            <label class="field">
              <span>{t('Abstände')}</span>
              <select value={s.density || ''} onchange={(e) => saveSetting({ density: e.target.value })}>
                <option value="">{t('Normal')}</option>
                <option value="compact">{t('Kompakt')}</option>
              </select>
            </label>
            <label class="field">
              <span>{t('Schrift')}</span>
              <select value={s.font || ''} onchange={(e) => saveSetting({ font: e.target.value })}>
                <option value="">{t('Wie das Theme')}</option>
                <option value="system">{t('System')}</option>
                <option value="mono">{t('Monospace')}</option>
              </select>
            </label>
            <label class="field">
              <span>{t('Seitenbreite')}</span>
              <select value={s.pageWidth || ''} onchange={(e) => saveSetting({ pageWidth: e.target.value })}>
                <option value="">{t('Normal (1400 px)')}</option>
                <option value="wide">{t('Breit (1920 px)')}</option>
                <option value="full">{t('Volle Breite')}</option>
              </select>
            </label>
          </div>
          <p class="help">{t('Die Seitenbreite gilt für alle Dashboards – unter „Dashboards“ kann jedes seine eigene bekommen.')} {t('Gruppen und Blöcke frei auf der Seite verteilen: „Anordnen & bearbeiten“ oben rechts im Dashboard.')}</p>
        </div>

        <div hidden={lookPage !== 'motion'} class="look-page">
          <div class="field">
            <span>{t('Beim Öffnen')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Beim Öffnen')}>
              <button class:on={s.startAnim !== 'off'} role="radio" aria-checked={s.startAnim !== 'off'} onclick={() => saveSetting({ startAnim: '' })}>{t('Lichtwelle')}</button>
              <button class:on={s.startAnim === 'off'} role="radio" aria-checked={s.startAnim === 'off'} onclick={() => saveSetting({ startAnim: 'off' })}>{t('Keine Animation')}</button>
            </div>
            <span class="help">{t('Die Kacheln kommen als Welle von oben links herein – beim Laden und beim Wechsel des Dashboards.')}</span>
          </div>
          <div class="field">
            <span>{t('Licht im Hintergrund')}</span>
            {#if bg.live}
              <label class="look-slider">
                <input type="range" min="0" max="100" step="5" bind:value={lightSpeed} onchange={() => setLight({ ...bg.live, speed: lightSpeed })} />
                <span class="muted">{speedLabel(lightSpeed)}</span>
              </label>
            {:else}
              <span class="help">{t('Kein Licht eingeschaltet – unter „Hintergrund“ lässt es sich einschalten.')}</span>
            {/if}
          </div>
          <div class="field">
            <span>{t('Bilder pro Sekunde')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Bilder pro Sekunde')}>
              {#each [['', 'automatisch'], ['smooth', 'flüssig (24)'], ['eco', 'sparsam (12)']] as [id, label]}
                <button class:on={(s.motionFps || '') === id} role="radio" aria-checked={(s.motionFps || '') === id} onclick={() => saveSetting({ motionFps: id })}>{t(label)}</button>
              {/each}
            </div>
            <span class="help">{t('Licht, Schnee und Wettersymbole bewegen sich langsam – wenige Bilder pro Sekunde sehen genauso aus und sparen viel Leistung, denn bei jedem Bild muss der Browser das Glas aller Kacheln neu berechnen. Automatisch: 24, im Akkubetrieb und auf Handys und Tablets 12.')}</span>
          </div>
          <div class="field">
            <span>{t('Festtags-Effekte')}</span>
            <div class="seg2" role="radiogroup" aria-label={t('Festtags-Effekte')}>
              <button class:on={s.seasonalFx !== 'false'} role="radio" aria-checked={s.seasonalFx !== 'false'} onclick={() => saveSetting({ seasonalFx: 'true' })}>{t('an (hinter den Kacheln)')}</button>
              <button class:on={s.seasonalFx === 'false'} role="radio" aria-checked={s.seasonalFx === 'false'} onclick={() => saveSetting({ seasonalFx: 'false' })}>{t('aus')}</button>
            </div>
          </div>
          <p class="help">{t('Mit „Bewegung reduzieren“ im System steht alles still – egal, was hier eingestellt ist.')}</p>
        </div>
      </section>

{#snippet preview()}
  <!-- The look as it is now: picture, light, and a few tiles in the real tile style. -->
  <div class="lp-stage" class:fx-dim={bg.pictures && s.backgroundFx === 'dim'} class:fx-soft={bg.pictures && s.backgroundFx === 'soft'}>
    {#if previewPicture}<img class="lp-picture" src={previewPicture} alt="" />{/if}
    {#if bg.live}<Ambient live={bg.live} mode={themeMode} box overlay={!!previewPicture} />{/if}
    <div class="lp-tiles">
      {#each [0, 1, 2, 3, 4, 5] as i (i)}
        <div class="card lp-tile"><span class="lp-dot" style:background={i === 1 ? 'var(--accent)' : null}></span><span class="lp-line"></span></div>
      {/each}
    </div>
  </div>
{/snippet}

      <section hidden={current !== 'boards'} bind:this={sectionEls.boards}>
        <h3>{t('Dashboards')}</h3>
        <p class="help">{t('Lege z. B. ein eigenes Dashboard für die Arbeit an. Gewechselt wird oben neben dem Titel; jeder Browser merkt sich das zuletzt benutzte.')} {t('Ohne eigenes Hintergrundbild wird das allgemeine aus „Aussehen“ verwendet.')}</p>
        {#each boardRows as b (b.id)}
          <div class="board-row">
            <SymbolPicker value={b.icon} label={t('Symbol von {name}', { name: b.name })} onChange={(v) => { b.icon = v; saveBoard(b); }} />
            <input bind:value={b.name} onchange={() => saveBoard(b)} aria-label={t('Name')} />
            <details class="board-bg">
              <summary><Sym n="bild" /> {parseBackgrounds(b.background).length ? t('Eigener Hintergrund ({n})', { n: parseBackgrounds(b.background).length }) : t('Eigener Hintergrund (optional)')}</summary>
              <BackgroundPicker compact value={b.background} {photoTiles} onChange={(v) => { b.background = v; saveBoard(b); }} />
            </details>
            <select class="board-theme" bind:value={b.theme} onchange={() => saveBoard(b)} aria-label={t('Theme')}>
              <option value="">{t('Allgemeines Theme')}</option>
              {#each THEMES.filter((th) => th.id !== 'auto') as th}<option value={th.id}>{t(th.name)}</option>{/each}
            </select>
            <select class="board-width" value={boardWidths[b.id] || ''} onchange={(e) => saveBoardWidth(b.id, e.target.value)} aria-label={t('Seitenbreite')}>
              <option value="">{t('Allgemeine Seitenbreite')}</option>
              <option value="normal">{t('Normal (1400 px)')}</option>
              <option value="wide">{t('Breit (1920 px)')}</option>
              <option value="full">{t('Volle Breite')}</option>
            </select>
            <div class="board-actions">
              <button class="small" onclick={() => { onSwitchBoard(b.id); onClose(); }}>{t('Öffnen')}</button>
              {#if boardRows.length > 1}<button class="small danger" onclick={() => removeBoard(b)}>{t('Löschen')}</button>{/if}
            </div>
          </div>
        {/each}
        <form class="board-row" onsubmit={addBoard}>
          <SymbolPicker value={newBoard.icon} onChange={(v) => (newBoard.icon = v)} />
          <input bind:value={newBoard.name} placeholder={t('z. B. Arbeit')} required />
          <div class="board-actions"><button class="small primary">+ {t('Dashboard anlegen')}</button></div>
        </form>
        <Shares boards={boardRows} {groups} {onSaved} {onSwitchBoard} {onClose} />
      </section>

      {#if admin}
        <section hidden={current !== 'users'} bind:this={sectionEls.users}>
          <Users />
        </section>
        <section hidden={current !== 'ai'} bind:this={sectionEls.ai}>
          <h3>{t('KI in der Suche')}</h3>
          <AiSettings onSaved={flash} />
        </section>
      {/if}

      <section hidden={current !== 'search'} bind:this={sectionEls.search}>
        <h3>{t('Suche')}</h3>
        {#if ai}
          <label class="field">
            <span><Sym n="funke" /> {t('KI-Chat am Computer')}</span>
            <select value={s.aiChatLayout || 'window'} onchange={(e) => { s.aiChatLayout = e.currentTarget.value; saveSetting({ aiChatLayout: s.aiChatLayout }); }}>
              <option value="window">{t('Großes Fenster mit Chat-Liste')}</option>
              <option value="side">{t('Seitenleiste rechts – das Dashboard bleibt daneben bedienbar')}</option>
            </select>
            <span class="help">{t('Auf dem Handy öffnet sich der Chat immer als ganzer Bildschirm.')}</span>
          </label>
          <div class="field">
            <span><Sym n="merken" /> {t('Das merkt sich die KI')}</span>
            {#if memory.length}
              <ul class="memory">
                {#each memory as m (m.id)}
                  <li><span>{m.text}</span><button class="ghost small" onclick={() => forgetMemory(m.id)} aria-label={t('Entfernen')} title={t('Entfernen')}><Sym n="kreuz" /></button></li>
                {/each}
              </ul>
            {/if}
            <div class="secret-row">
              <input bind:value={memText} placeholder={t('z. B. Mein NAS heißt tank')} maxlength="300" onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), addMemory())} />
              <button class="small" onclick={addMemory} disabled={!memText.trim()}>{t('Hinzufügen')}</button>
            </div>
            <span class="help">{t('Diese Punkte bekommt die KI bei jeder Frage mit – im Chat, in Telegram und in Berichten. Sie merkt sich selbst etwas, wenn du sie darum bittest („Merk dir …“, braucht die Werkzeuge), in Telegram mit /merken.')}</span>
          </div>
        {/if}
        <label class="field">
          <span>{t('Darstellung der Ergebnisse')}</span>
          <select value={s.searchView || 'window'} onchange={(e) => saveSetting({ searchView: e.target.value })}>
            <option value="window">{t('Suchfenster – mit Filtern, Vorschau und Tastatursteuerung')}</option>
            <option value="columns">{t('Spalten – eine pro Dienst, unter dem Suchfeld')}</option>
            <option value="list">{t('Liste – kompakt unter dem Suchfeld')}</option>
          </select>
        </label>
        {#if (s.searchView || 'window') === 'window'}
          <!-- Stored as "searchJump" (jump up = true); the switch shows the default, opening in place, as on. -->
          <label class="check"><input type="checkbox" checked={s.searchJump !== 'true'} onchange={(e) => saveSetting({ searchJump: String(!e.target.checked) })} /> {t('Suchfenster beim Tastenkürzel dort öffnen, wo du gerade bist')}</label>
          <p class="help indent">{t('Aus: Das Kürzel springt nach oben zum Suchfeld. Ein Klick ins Suchfeld oben öffnet die Ergebnisse immer direkt darunter.')}</p>
        {/if}
        <label class="check"><input type="checkbox" checked={s.searchHistory !== 'false'} onchange={setFlag('searchHistory')} /> {t('Letzte Suchen merken')}</label>
        <p class="help indent"><SymText text={t('Nur in diesem Browser. Ausschalten löscht auch, was schon gemerkt ist; einzelne Einträge entfernt das ✕ daneben.')} /></p>
        <label class="field">
          <span>{t('Websuche')}</span>
          <select bind:value={s.searchEngine} onchange={pickEngine}>
            <option value="duckduckgo">DuckDuckGo</option>
            <option value="brave">Brave Search</option>
            <option value="startpage">Startpage</option>
            <option value="google">Google</option>
            <option value="bing">Bing</option>
            <option value="ecosia">Ecosia</option>
            <option value="qwant">Qwant</option>
            <option value="kagi">Kagi</option>
            <option value="custom">{t('Benutzerdefiniert …')}</option>
          </select>
        </label>
        {#if s.searchEngine === 'custom'}
          <label class="field">
            <span>{t('Adresse der Suchmaschine')}</span>
            <!-- svelte-ignore a11y_autofocus -->
            <input bind:value={s.searchUrl} onchange={saveCustomEngine} placeholder="https://searx.example.com/search?q={'{q}'}" inputmode="url" autofocus={!s.searchUrl} />
            <span class="help">{t('{q} wird durch den Suchbegriff ersetzt, z. B. für deine eigene SearXNG-Instanz.')}</span>
          </label>
        {/if}
        <p class="help">{t('Die Suche oben findet deine Kacheln sofort und fragt im Hintergrund alle Dienste, die suchen können (z. B. Jellyfin, Paperless). Enter öffnet den ersten Treffer oder sucht im Web.')}</p>
      </section>

      <section hidden={current !== 'wall'} bind:this={sectionEls.wall}>
        <WallSettings />
      </section>

      {#if admin}
      <section hidden={current !== 'network'} bind:this={sectionEls.network}>
        <h3>{t('Zuhause oder unterwegs')}</h3>
        <p class="help">
          {t('Hat eine Kachel eine öffentliche Adresse, öffnet Heimdeck sie automatisch, wenn du von unterwegs zugreifst. Als „zuhause“ gilt, wenn du das Dashboard über eine lokale Adresse öffnest (z. B. 192.168.…, localhost, *.local).')}
          {t('Gerade erkannt')}: <b><Sym n={detectLocal(s.localHosts) ? 'haus' : 'globus'} /> {detectLocal(s.localHosts) ? t('Zuhause') : t('Unterwegs')}</b> ({location.hostname})
        </p>
        <label class="field">
          <span>{t('Weitere Adressen, die als „zuhause“ gelten (optional)')}</span>
          <input bind:value={s.localHosts} onchange={saveField('localHosts')} placeholder={t('z. B. dashboard.home, 10.8.0.1')} />
          <span class="help">{t('Mit Komma trennen. Nützlich, wenn du das Dashboard zuhause über einen eigenen Hostnamen öffnest.')}</span>
        </label>
        <label class="check"><input type="checkbox" checked={s.monitorExternal === 'true'} onchange={setFlag('monitorExternal')} /> {t('Bei allen Kacheln auch die öffentliche Adresse prüfen')}</label>
        <p class="help indent">{t('Sonst wird nur die lokale Adresse geprüft – die öffentliche nur bei Kacheln, bei denen du es im Kachel-Editor einschaltest.')}</p>
        <h3>Docker</h3>
        {#if !docker}<p class="help">{t('Kein Docker-Socket eingebunden – siehe Anleitung in der docker-compose.yml')}</p>{/if}
        <label class="check"><input type="checkbox" checked={s.dockerUpdates === 'true'} onchange={setFlag('dockerUpdates')} disabled={!docker} /> {t('Nach Container-Updates suchen')}</label>
        <p class="help indent">{t('Vergleicht alle 6 Stunden die Images deiner Container mit der Registry (Docker Hub, ghcr.io …). Es wird nichts heruntergeladen oder aktualisiert.')}</p>
        <label class="check"><input type="checkbox" checked={s.dockerControl === 'true'} onchange={setFlag('dockerControl')} disabled={!docker} /> {t('Container starten, stoppen und neu starten erlauben')}</label>
        <p class="help indent">{t('Knöpfe auf der Docker-Kachel und in der Suche. Jeder, der das Dashboard mit der Docker-Kachel sehen und dessen Knöpfe benutzen darf, kann dann deine Container steuern.')}</p>
      </section>
      {/if}

      <section hidden={current !== 'notify'} bind:this={sectionEls.notify}>
        <h3>{t('Benachrichtigungen')}</h3>
        <p class="help">{t('Heimdeck meldet sich, wenn ein Dienst ausfällt (nur Kacheln mit Online-Prüfung) und wenn er wieder erreichbar ist.')}</p>
        <label class="field">
          <span>Discord-Webhook</span>
          <div class="secret-row">
            <input type="password" bind:value={nf.discordWebhook} onchange={saveSecrets} autocomplete="off" placeholder={nf.discordSet ? '•••••••• ' + t('gespeichert – leer lassen zum Beibehalten') : 'https://discord.com/api/webhooks/…'} />
            {#if nf.discordSet}<button class="small" onclick={() => removeSecret('discordWebhook')}>{t('Entfernen')}</button>{/if}
          </div>
          <span class="help">{t('In Discord: Servereinstellungen → Integrationen → Webhooks → Neuer Webhook → Webhook-URL kopieren.')}</span>
        </label>
        <div class="grid2">
          <label class="field">
            <span>{t('ntfy-Thema (Adresse)')}</span>
            <input bind:value={s.ntfyUrl} onchange={saveField('ntfyUrl')} placeholder="https://ntfy.sh/mein-heimdeck" />
          </label>
          <label class="field">
            <span>{t('ntfy-Token (optional)')}</span>
            <div class="secret-row">
              <input type="password" bind:value={nf.ntfyToken} onchange={saveSecrets} autocomplete="off" placeholder={nf.ntfyTokenSet ? '•••••••• ' + t('gespeichert') : 'tk_… ' + t('oder Benutzer:Passwort')} />
              {#if nf.ntfyTokenSet}<button class="small" onclick={() => removeSecret('ntfyToken')}>{t('Entfernen')}</button>{/if}
            </div>
          </label>
        </div>
        <span class="help">{t('ntfy: App installieren, ein Thema abonnieren und dessen Adresse hier eintragen. Eigener ntfy-Server geht genauso.')}</span>
        <details class="howto">
          <summary>{t('So richtest du Telegram ein')}</summary>
          <ol>
            <li>{t('Öffne in Telegram den Kontakt @BotFather (das offizielle Werkzeug von Telegram für Bots) und schick ihm /newbot.')}</li>
            <li>{t('Gib einen Namen und einen Benutzernamen für deinen Bot ein (der Benutzername muss auf „bot“ enden). BotFather antwortet mit einem Token wie 123456789:AAH… – den hier bei „Bot-Token“ eintragen.')}</li>
            <li>{t('Öffne deinen neuen Bot (BotFather schickt den Link mit, t.me/…) und tippe auf „Starten“ oder schreib ihm irgendeine Nachricht. Für eine Gruppe: den Bot in die Gruppe aufnehmen und dort etwas schreiben.')}</li>
            <li>{t('Klick unten auf „Chat-ID suchen“ – Heimdeck fragt Telegram, wer deinem Bot geschrieben hat, und trägt die ID ein.')}</li>
            <li>{t('Mit „Test senden“ ausprobieren.')}</li>
          </ol>
        </details>
        <div class="grid2">
          <label class="field">
            <span>{t('Telegram-Bot-Token')}</span>
            <div class="secret-row">
              <input type="password" bind:value={nf.telegramToken} onchange={saveSecrets} autocomplete="off" placeholder={nf.telegramSet ? '•••••••• ' + t('gespeichert') : '123456789:AAH…'} />
              {#if nf.telegramSet}<button class="small" onclick={() => removeSecret('telegramToken')}>{t('Entfernen')}</button>{/if}
            </div>
          </label>
          <label class="field">
            <span>{t('Telegram-Chat-ID')}</span>
            <div class="secret-row">
              <input bind:value={s.telegramChat} onchange={saveField('telegramChat')} placeholder="123456789 / -100…" inputmode="numeric" />
              <button class="small" onclick={findChats} disabled={findingChats || (!nf.telegramToken && !nf.telegramSet)}>{t('Chat-ID suchen')}</button>
            </div>
          </label>
        </div>
        {#if chatChoices.length > 1}
          <div class="chat-choices">
            <span class="help">{t('Mehrere Chats gefunden – welcher soll die Meldungen bekommen?')}</span>
            {#each chatChoices as c (c.id)}
              <button class="small" class:primary={s.telegramChat === c.id} onclick={() => saveSetting({ telegramChat: c.id })}>
                <Sym n={c.type === 'private' ? 'mensch' : 'menschen'} /> {c.name || c.id}
              </button>
            {/each}
          </div>
        {/if}
        {#if ai}
          <label class="check">
            <input type="checkbox" checked={s.telegramAI === 'true'} onchange={setFlag('telegramAI')} disabled={!nf.telegramSet || !s.telegramChat} />
            {t('Die KI antwortet in diesem Telegram-Chat')}
          </label>
          <span class="help">{t('Schreib deinem Bot eine Frage, schick ein Foto oder eine Datei – er antwortet mit {label} und deinen Kacheln, so wie der KI-Chat hier. /lage gibt einen Lagebericht, /kamera ein aktuelles Kamerabild, /hilfe zeigt alles. Aktionen schlägt er nur als Knopf vor. In einer Gruppe fragt man mit /ki Frage oder antwortet auf seine Nachricht, und Knöpfe dürfen nur Gruppen-Admins drücken. Kanäle gehen nicht. Fragen und Antworten laufen über die Server von Telegram.', { label: ai.label })}</span>
          {#if ai.dashboard}
            <label class="field">
              <span><Sym n="sonne" /> {t('Morgenbericht in Telegram')}</span>
              <select value={s.telegramReport || ''} onchange={(e) => { s.telegramReport = e.currentTarget.value; saveSetting({ telegramReport: s.telegramReport }); }} disabled={!nf.telegramSet || !s.telegramChat}>
                <option value="">{t('aus')}</option>
                {#each reportTimes(s.telegramReport) as tm (tm)}<option value={tm}>{tm}</option>{/each}
              </select>
              <span class="help">{t('Jeden Tag zu dieser Uhrzeit ein kurzer Lagebericht in den Telegram-Chat – auch ohne den Schalter oben. Es gilt die Uhrzeit des Servers (bei Docker: TZ setzen).')}</span>
            </label>
          {/if}
        {/if}
        <label class="field">
          <span>{t('Melden, wenn ein Dienst so lange nicht antwortet')}</span>
          <select bind:value={s.notifyAfter} onchange={() => saveSetting({ notifyAfter: s.notifyAfter })}>
            <option value="1">1 {t('Minute')}</option>
            <option value="2">2 {t('Minuten')}</option>
            <option value="5">5 {t('Minuten')}</option>
            <option value="10">10 {t('Minuten')}</option>
            <option value="30">30 {t('Minuten')}</option>
          </select>
        </label>
        <label class="check"><input type="checkbox" checked={s.notifyRecovery !== 'false'} onchange={setFlag('notifyRecovery')} /> {t('Melden, wenn der Dienst wieder erreichbar ist')}</label>
        <label class="check"><input type="checkbox" checked={s.notifyExternal !== 'false'} onchange={setFlag('notifyExternal')} /> {t('Auch Ausfälle der öffentlichen Adressen melden')}</label>
        {#if ai?.dashboard}
          <label class="check"><input type="checkbox" checked={s.notifyAI === 'true'} onchange={setFlag('notifyAI')} /> <Sym n="funke" /> {t('Die KI ergänzt Ausfallmeldungen um eine mögliche Ursache')}</label>
          <span class="help">{t('Sie schaut auf deinem Dashboard nach, z. B. ob eine VM gestoppt ist oder andere Dienste auf demselben Host auch ausfallen. Die Meldung kommt dann ein paar Sekunden später.')}</span>
        {/if}
        <label class="check">
          <input type="checkbox" checked={browserNotify.on} onchange={toggleBrowser} disabled={!notifySupported()} />
          {t('Browser-Benachrichtigungen in diesem Browser')}
        </label>
        <p class="help indent">
          {notifySupported()
            ? t('Funktioniert, solange ein Heimdeck-Tab offen ist – auch im Hintergrund.')
            : t('Nur über HTTPS (z. B. hinter deinem Reverse Proxy) oder localhost möglich – Browser erlauben Benachrichtigungen sonst nicht.')}
        </p>
        <div class="row"><span class="spacer"></span><button onclick={testNotify} disabled={testing}>{t('Test senden')}</button></div>
      </section>

      <section hidden={current !== 'keys'} bind:this={sectionEls.keys}>
        <h3>{t('Tastenkürzel')}</h3>
        <label class="check"><input type="checkbox" bind:checked={shortcutsOn} onchange={() => saveKeys()} /> {t('Tastenkürzel verwenden')}</label>
        {#if shortcutsOn}
          <p class="help">{t('Auf eine Taste klicken und die neue drücken. Entf löscht ein Kürzel, Esc bricht ab. Die Ziffern 1–9 öffnen immer das Dashboard mit dieser Nummer.')}</p>
          <div class="keys">
            {#each ACTIONS as a (a.id)}
              <span>{t(a.label)}</span>
              <button class="small key" class:primary={recording === a.id} onclick={() => (recording = recording === a.id ? '' : a.id)}>
                {recording === a.id ? t('Taste drücken …') : keyLabel(keys[a.id])}
              </button>
              {#if keys[a.id] !== a.key}
                <button class="small ghost" onclick={() => resetKey(a)} title={t('Zurücksetzen auf {key}', { key: keyLabel(a.key) })} aria-label={t('Zurücksetzen auf {key}', { key: keyLabel(a.key) })}>↺</button>
              {:else}
                <span></span>
              {/if}
            {/each}
          </div>
          <div class="row"><span class="spacer"></span><button class="small" onclick={resetKeys}>{t('Standard wiederherstellen')}</button></div>
        {/if}
      </section>

      <section hidden={current !== 'auto'} bind:this={sectionEls.auto}>
        <h3>{t('Automationen')}</h3>
        {#if admin}
          <label class="check"><input type="checkbox" checked={s.automationsAdmins === 'true'} onchange={setFlag('automationsAdmins')} /> {t('Automationen nur für Admins')}</label>
          <span class="help">{t('Dann können nur Admins Workflows und Szenen anlegen und nutzen – auch über Telegram und Szenen-Kacheln. Workflows anderer Konten bleiben gespeichert, laufen aber nicht, bis du das wieder ausschaltest.')}</span>
        {/if}
        <Rules active={current === 'auto'} {ai} bind:this={rulesView} />
      </section>

      <section hidden={current !== 'account'} bind:this={sectionEls.account}>
        <h3>{t('Zugang')} ({username}{admin ? ' · ' + t('Admin') : ''})</h3>
        <div class="grid2">
          <input type="password" aria-label={t('Aktuelles Passwort')} placeholder={t('Aktuelles Passwort')} bind:value={pw.current} autocomplete="current-password" />
          <input type="password" aria-label={t('Neues Passwort')} placeholder={t('Neues Passwort')} bind:value={pw.new} autocomplete="new-password" />
        </div>
        <div class="row">
          <button onclick={logout}>{t('Abmelden')}</button>
          <span class="spacer"></span>
          <button disabled={!pw.current || pw.new.length < 8} onclick={changePassword}>{t('Passwort ändern')}</button>
        </div>
        {#if sso}
          <h3><Sym n="schluessel" /> {t('Anmeldung mit {name}', { name: sso.label })}</h3>
          {#if sso.linked}
            <p class="help"><Sym n="haken" /> {t('Dein Konto ist mit {name} verknüpft – du kannst dich dort anmelden.', { name: sso.label })}</p>
            {#if !sso.passwordOff}
              <div class="row"><span class="spacer"></span><button class="small" onclick={unlinkSso}>{t('Verknüpfung lösen')}</button></div>
            {/if}
          {:else}
            <p class="help">{t('Verknüpfe dein Konto mit {name}, dann meldest du dich dort an statt mit Passwort.', { name: sso.label })}</p>
            <div class="row"><span class="spacer"></span><button class="small primary" onclick={linkSso}>{t('Mit {name} verknüpfen', { name: sso.label })}</button></div>
          {/if}
        {/if}
        <h3>{t('Sicherung')}</h3>
        <p class="help">{t('Exportiert Gruppen, Kacheln und Einstellungen – API-Keys werden aus Sicherheitsgründen nicht mitgesichert.')} {t('Nur deine eigenen Dashboards, keine geteilten.')}</p>
        <p class="help">{t('Importieren nimmt auch einen Heimdall-Export (Heimdall → Einstellungen → Exportieren). Die Kacheln landen im geöffneten Dashboard, bekannte Dienste werden samt API-Key als Live-Kachel übernommen.')}</p>
        <div class="row">
          <button onclick={exportBackup}>{t('Exportieren')}</button>
          <label class="button">{t('Importieren')}<input type="file" accept="application/json" onchange={importBackup} hidden /></label>
        </div>
      </section>

      <section hidden={current !== 'info'} bind:this={sectionEls.info}>
        <h3>{t('Info')}</h3>
        <div class="version-card" class:new={update}>
          <div class="v-row">
            <span class="v-label">{t('Installiert')}</span>
            <b class="v-num">{version && version !== 'dev' ? version : t('Entwicklerversion')}</b>
            <span class="v-chan">{channel}</span>
          </div>
          {#if update}
            <div class="v-row">
              <span class="v-label">{t('Neu')}</span>
              <b class="v-num accent">{update.version}</b>
              {#if update.published}<span class="v-chan">{t('seit {date}', { date: fmtDate(update.published) })}</span>{/if}
            </div>
            <div class="row wrap">
              <a class="button primary" href={update.site || update.url} target="_blank" rel="noopener noreferrer"><Sym n="funke" /> {t('Was ist neu? (Webseite)')}</a>
              <a class="button" href={update.url} target="_blank" rel="noopener noreferrer">{t('Auf GitHub ansehen')}</a>
              <a class="button" href={updateGuide} target="_blank" rel="noopener noreferrer">{t('So aktualisierst du')}</a>
            </div>
          {:else if s.updateCheck !== 'false' && parsedVersion}
            <p class="help ok-line"><Sym n="haken" /> {t('Du hast die neueste Version.')}{#if system.updateChecked} {t('Zuletzt geprüft: {date}', { date: fmtDate(system.updateChecked, true) })}{/if}</p>
          {/if}
        </div>
        {#if admin}
          <label class="check"><input type="checkbox" checked={s.updateCheck !== 'false'} onchange={setFlag('updateCheck')} /> {t('Auf neue Heimdeck-Versionen hinweisen')}</label>
          <p class="help indent">{t('Der Server fragt zweimal am Tag bei GitHub nach der neuesten Version und zeigt sie unten in der Fußzeile an. Es wird nichts automatisch installiert.')}</p>
        {/if}

        <h3>{t('Links')}</h3>
        <div class="row wrap">
          <a class="button small" href="https://blum.ing/heimdeck/" target="_blank" rel="noopener noreferrer"><Sym n="globus" /> {t('Webseite')}</a>
          <a class="button small" href="https://github.com/MrLuigi938/heimdeck" target="_blank" rel="noopener noreferrer">GitHub</a>
          <a class="button small" href={docsLink} target="_blank" rel="noopener noreferrer"><Sym n="buch" /> {t('Anleitung')}</a>
          <a class="button small" href={issueLink} target="_blank" rel="noopener noreferrer"><Sym n="kaefer" /> {t('Fehler melden')}</a>
          {#if onTour}<button class="small" onclick={onTour}><Sym n="kompass" /> {t('Kurze Tour durch Heimdeck')}</button>{/if}
        </div>

        <h3>{t('System')}</h3>
        <dl class="sysinfo">
          <dt>{t('Version')}</dt><dd>{version || '–'}</dd>
          <dt>{t('Installation')}</dt><dd>{installName}</dd>
          <dt>{t('Plattform')}</dt><dd>{system.os || '–'} · {system.go || ''}</dd>
          <dt>{t('Läuft seit')}</dt><dd>{system.started ? fmtDate(system.started, true) : '–'}</dd>
          <dt>{t('Kacheln')}</dt><dd>{system.tiles ?? '–'}</dd>
          <dt>{t('Browser')}</dt><dd class="ua">{navigator.userAgent}</dd>
        </dl>
        <div class="row"><button class="small" onclick={copyInfo}><Sym n="liste" /> {t('Infos kopieren (für Fehlermeldungen)')}</button></div>

        {#if admin}
          <h3>{t('Fehlersuche')}</h3>
          <label class="check"><input type="checkbox" checked={debug} onchange={toggleDebug} disabled={debugForced} /> {t('Debug-Modus')}</label>
          <p class="help indent">{t('Schreibt ins Protokoll, was Heimdeck gerade tut: jede Anfrage mit ihrer Dauer, das Abholen der Live-Daten und die Statusprüfungen. Im Browser erscheinen die Anfragen zusätzlich in der Konsole (F12). Nur zur Fehlersuche einschalten.')}</p>
          {#if debugForced}<p class="help indent">{t('Eingeschaltet über HEIMDECK_DEBUG=true – lässt sich hier nicht ausschalten.')}</p>{/if}
          <p class="help indent">{t('Protokoll ansehen')}: <code>docker logs heimdeck</code> · {t('Installationsskript und Proxmox')}: <code>journalctl -u heimdeck</code></p>
        {/if}
      </section>
    </div>
  </div>
</Modal>

<style>
  .secret-row { display: flex; gap: 8px; }
  .secret-row input { flex: 1; min-width: 0; }
  /* Sidebar with the areas on the left, the open area on the right; both scroll on their own. */
  .settings { display: grid; grid-template-columns: 220px minmax(0, 1fr); height: 100%; min-height: 0; }
  .side { border-right: 1px solid var(--border); padding: 4px 10px 14px 16px; display: flex; flex-direction: column; gap: 2px; overflow-y: auto; min-height: 0; }
  .find { margin: 2px 0 8px; padding: 7px 10px; font-size: 13px; }
  .nav { display: flex; align-items: center; gap: 10px; width: 100%; border: 0; background: none; padding: 8px 10px; text-align: left; border-radius: var(--r-sm); font-size: 14px; }
  .nav:hover { background: var(--surface-2); }
  .nav.on { background: color-mix(in srgb, var(--accent) 16%, transparent); color: var(--accent-text); font-weight: 500; }
  .nav-icon { width: 20px; text-align: center; flex: none; }
  .nav-label { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  /* Festive themes: options above the cards, an "automatically" switch under each card. */
  .festive-opts { display: grid; gap: 8px; padding: 10px 12px; border: 1px solid var(--border); border-radius: var(--r-md); background: var(--surface-2); }
  .opt-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; padding-left: 26px; font-size: 13px; }
  .seg2 { display: inline-flex; flex-wrap: wrap; border: 1px solid var(--border-strong); border-radius: var(--r-sm); overflow: hidden; }
  .seg2 button { border: 0; border-radius: 0; background: transparent; padding: 5px 11px; font-size: 13px; }
  .seg2 button.on { background: color-mix(in srgb, var(--accent) 18%, transparent); color: var(--accent-text); font-weight: 500; }
  .theme-cell { display: grid; gap: 4px; align-content: start; }
  .theme-when { font-size: 11px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .auto { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--muted); padding-left: 4px; cursor: pointer; }
  .auto.off { opacity: .55; cursor: default; }  .small { font-size: 12px; }
  .nav-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--bad); flex: none; }
  /* Info: version card, links and system details. */
  .version-card { display: grid; gap: 10px; padding: 14px; border: 1px solid var(--border); border-radius: var(--r-md); background: var(--surface-2); }
  .version-card.new { border-color: color-mix(in srgb, var(--accent) 55%, transparent); }
  .v-row { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; }
  .v-label { width: 82px; font-size: 13px; color: var(--muted); }
  .v-num { font-size: 18px; font-variant-numeric: tabular-nums; }
  .v-num.accent { color: var(--accent-text); }
  .v-chan { font-size: 12.5px; color: var(--muted); }
  .ok-line { color: var(--ok-text); margin: 0; }
  a.button { display: inline-flex; align-items: center; gap: 6px; text-decoration: none; }
  a.button.primary { background: var(--accent); border-color: var(--accent); color: var(--on-accent, #fff); }
  a.button.small { padding: 4px 10px; font-size: 13px; border-radius: var(--r-xs); }
  .sysinfo { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 6px 14px; margin: 0; font-size: 13.5px; }
  .sysinfo dt { color: var(--muted); }
  .sysinfo dd { margin: 0; overflow-wrap: anywhere; }
  .sysinfo .ua { font-size: 12px; color: var(--muted); }
  .chev { display: none; color: var(--muted); font-size: 18px; }
  .nothing { padding: 4px 10px; }
  .saved { margin: auto 0 0; padding: 12px 4px 0; font-size: 12px; color: var(--muted); transition: color .2s; }
  .saved.show { color: var(--ok-text); }
  .pane { overflow-y: auto; overscroll-behavior: contain; padding: 4px 22px 22px; min-height: 0; }
  section { display: grid; gap: 12px; align-content: start; }
  section[hidden] { display: none; }
  h3 { margin: 4px 0 0; font-size: 16px; }
  section > h3:not(:first-child) { margin-top: 12px; padding-top: 14px; border-top: 1px solid var(--border); font-size: 14px; }
  .back { display: none; }
  /* Phones: the list of areas first; an area opens full-width with a back arrow. */
  @media (max-width: 640px) {
    .settings { grid-template-columns: minmax(0, 1fr); }
    .settings.list .pane, .settings:not(.list) .side { display: none; }
    .side { border-right: 0; padding: 0 16px 14px; }
    .nav { padding: 13px 6px; border-radius: 0; border-bottom: 1px solid var(--border); }
    .nav.on { background: none; color: inherit; font-weight: 400; }
    .chev { display: inline; }
    .pane { padding: 0 16px 18px; }
    .back { display: inline-flex; justify-self: start; border: 0; background: none; padding: 2px 0 10px; color: var(--accent-text); font-size: 14px; }
  }
  .field { display: grid; gap: 6px; font-size: 13px; color: var(--muted); }
  .wrap { flex-wrap: wrap; }
  .swatch { width: 30px; height: 30px; padding: 0; border-radius: 50%; border: 2px solid transparent; }
  .swatch.active { border-color: var(--text); }
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
  .indent { margin: -6px 0 0 26px; }
  .keys { display: grid; grid-template-columns: 1fr auto 32px; gap: 6px 8px; align-items: center; font-size: 14px; }
  .key { min-width: 64px; justify-content: center; font-family: ui-monospace, monospace; font-weight: 600; }
  /* Same look as the setup guides in the tile editor. */
  .howto { background: var(--surface-2); border-radius: var(--r-md); padding: 10px 14px; font-size: 13.5px; }
  .howto summary { cursor: pointer; font-weight: 600; }
  .howto ol { margin: 8px 0 2px; padding-left: 20px; display: grid; gap: 6px; color: var(--muted); }
  .chat-choices { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
  .chat-choices .help { flex-basis: 100%; }
  .board-row { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: 6px; align-items: center; }
  .board-actions { display: flex; gap: 6px; justify-content: flex-end; }
  /* Background URL gets its own line under icon and name. */
  .board-bg { grid-column: 1 / -1; grid-row: 2; font-size: 13px; }
  .board-bg > summary { cursor: pointer; color: var(--muted); margin-bottom: 6px; }
  .inline { display: flex; gap: 8px; align-items: center; font-size: 13.5px; white-space: nowrap; }
  .inline select { width: auto; }
  .board-theme { grid-column: 1 / 3; grid-row: 3; font-size: 13px; }
  .board-width { grid-column: 3; grid-row: 3; font-size: 13px; }
  .board-row:not(form) { margin-bottom: 8px; }
  /* Theme cards: a tiny tile in the theme's colours. */
  .theme-group { font-size: 11.5px; text-transform: uppercase; letter-spacing: .06em; color: var(--muted); margin-top: 6px; }
  .themes { display: grid; grid-template-columns: repeat(auto-fill, minmax(104px, 1fr)); gap: 8px; }
  .theme { display: grid; gap: 6px; padding: 6px; text-align: left; border-radius: var(--r-md); background: var(--surface-2); }
  .theme.active { border-color: var(--accent); box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 35%, transparent); }
  .swatch-preview { display: grid; place-items: center; height: 48px; border-radius: var(--r-xs); padding: 8px; }
  .mini { width: 100%; height: 100%; border-radius: 4px; display: flex; align-items: center; gap: 6px; padding: 0 6px; }
  .mini-line { flex: 1; height: 4px; border-radius: 2px; opacity: .8; }
  .mini-dot { width: 10px; height: 10px; border-radius: 50%; flex: none; }
  .theme-name { font-size: 12.5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .theme-accent { background: var(--surface-2); display: inline-grid; place-items: center; font-size: 13px; }
  .grid4 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  /* On phones the buttons get their own line below icon and name. */
  @media (max-width: 560px) {
    .board-row { grid-template-columns: 52px minmax(0, 1fr); margin-bottom: 6px; }
    .board-actions { grid-column: 1 / -1; }
    .board-actions button { flex: 1; }
  }
  @media (max-width: 520px) { .grid2 { grid-template-columns: 1fr; } }
  .memory { list-style: none; margin: 2px 0; padding: 0; display: grid; gap: 4px; }
  .memory li { display: flex; align-items: center; gap: 8px; padding: 4px 4px 4px 10px; border-radius: var(--r-sm); background: var(--surface-2); font-size: 13px; }
  .memory li span { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  /* Aussehen: start page with the look and four cards, one page each */
  .look-head { display: flex; align-items: center; gap: 12px; }
  .look-head h3 { margin: 0; }
  .look-back { padding: 6px 10px; }
  .look-home, .look-page { display: flex; flex-direction: column; gap: 16px; margin-top: 14px; }
  .look-home[hidden], .look-page[hidden] { display: none; }
  .look-preview { position: relative; height: 190px; border-radius: var(--r-md); overflow: hidden; border: 1px solid var(--border); }
  .look-preview.small { height: 130px; }
  .lp-stage { position: absolute; inset: 0; background: var(--bg); }
  .lp-picture { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  .fx-dim .lp-picture { filter: brightness(.55); }
  .fx-soft .lp-picture { filter: brightness(.6) blur(4px); transform: scale(1.06); }
  .lp-tiles { position: absolute; inset: 14px; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; align-content: start; }
  .lp-tile { height: 46px; padding: 9px; display: flex; flex-direction: column; gap: 7px; box-sizing: border-box; }
  .lp-dot { width: 14px; height: 14px; border-radius: 4px; background: var(--muted); }
  .lp-line { height: 5px; width: 60%; border-radius: 3px; background: var(--border-strong); }
  .look-cards { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .look-card { display: flex; align-items: center; gap: 12px; padding: 12px; min-height: 78px; text-align: left; border: 1px solid var(--border); border-radius: var(--r-md); background: var(--surface-2); color: inherit; cursor: pointer; }
  .look-card:hover { border-color: var(--accent); }
  .look-thumb { width: 52px; height: 52px; flex: none; border-radius: var(--r-sm); border: 1px solid var(--border-strong); }
  .look-text { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }
  .look-text .muted { font-size: 13px; line-height: 1.35; }
  .look-go { color: var(--accent-text); font-size: 20px; }
  .look-slider { display: flex; align-items: center; gap: 12px; }
  .look-slider input { flex: 1; accent-color: var(--accent); }
  .swatch.from-light { color: #fff; font-size: 13px; text-shadow: 0 1px 2px rgba(0, 0, 0, .6); }
  @media (max-width: 640px) { .look-cards { grid-template-columns: 1fr; } }
  /* Heimdeck as the new tab in Chrome (Allgemein) */
  .ext-card { display: flex; gap: 14px; align-items: flex-start; margin-top: 18px; padding: 16px; border: 1px solid var(--border); border-radius: var(--r-md); background: var(--surface-2); }
  .ext-card img { flex: none; border-radius: 10px; }
  .ext-text { display: flex; flex-direction: column; gap: 8px; min-width: 0; }
  .ext-steps { margin: 0; padding-left: 20px; display: flex; flex-direction: column; gap: 4px; font-size: 14px; }
  .ext-steps code { font-size: 13px; }
</style>

<script>
  import { t } from './i18n.svelte.js';
  import { parseBackgrounds, ROTATE_CHOICES, splitBackground, joinBackground, backgroundImages } from './backgrounds.js';
  import { LIVE_DEFAULT, liveAccent } from './live.js';
  import { THEMES, SEASONS } from './themes.js';
  import Sym from './Sym.svelte';
  import Ambient from './Ambient.svelte';
  import BackgroundPicker from './BackgroundPicker.svelte';
  import LiveBackground from './LiveBackground.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';
  import SetChoice from './SetChoice.svelte';

  // The look: a picture of how it is now, and four pages below it. All pages
  // stay in the page (hidden), so the settings search finds them.
  let { ctx, boards, boardId, photoTiles, page = $bindable('theme') } = $props();
  // svelte-ignore state_referenced_locally
  const { s, saveSetting, setFlag } = ctx;

  const PAGES = [['theme', 'Theme'], ['bg', 'Hintergrund'], ['tiles', 'Kacheln und Seite'], ['motion', 'Bewegung']];
  const ACCENTS = ['#5b8cff', '#3ecf8e', '#a78bfa', '#f5b942', '#fb7d4b', '#f2555a', '#22c3d6', '#ec4899'];
  let themeMode = $derived((s.theme, document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'));

  // The background in layers: pictures (or the theme's colour) and the light
  // over them. Switching one off keeps what it had, so switching on brings it back.
  let bg = $derived(splitBackground(s.background));
  let keptPictures = '', keptLight = null;
  const setBackground = (v) => saveSetting({ background: v });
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
  const rotateLabel = (sec) =>
    !sec ? t('bei jedem Öffnen') : sec < 3600 ? t('alle {n} Min.', { n: sec / 60 }) : sec === 3600 ? t('stündlich') : t('täglich');
  let rotates = $derived.by(() => {
    const list = parseBackgrounds(bg.pictures);
    return list.length > 1 || list.some((e) => e.kind === 'album');
  });
  // The first picture, for the preview.
  let previewPicture = $state('');
  $effect(() => {
    const pictures = bg.pictures;
    backgroundImages(pictures).then((list) => (previewPicture = list[0] || ''));
  });
  // A hint when the dashboard open now has its own theme or background.
  let ownLook = $derived.by(() => {
    const b = boards.find((x) => x.id === boardId);
    return !!b && !!(b.theme || b.background);
  });
  // A theme brings its own accent colour; picking one drops a colour chosen before.
  const pickTheme = (id) => saveSetting({ theme: id, accent: s.accent === 'live' ? 'live' : '' });
  // Seasons switched off one by one (setting "seasonalOff", comma separated).
  let seasonOff = $derived((s.seasonalOff || '').split(',').filter(Boolean));
  function toggleSeason(id, on) {
    const off = on ? seasonOff.filter((x) => x !== id) : [...seasonOff, id];
    saveSetting({ seasonalOff: off.join(',') });
  }
</script>

<!-- The look as it is now: picture, light, and a few tiles in the real tile style. -->
<div class="preview" class:fx-dim={bg.pictures && s.backgroundFx === 'dim'} class:fx-soft={bg.pictures && s.backgroundFx === 'soft'} aria-hidden="true">
  {#if previewPicture}<img src={previewPicture} alt="" />{/if}
  {#if bg.live}<Ambient live={bg.live} mode={themeMode} box overlay={!!previewPicture} />{/if}
  <div class="tiles">
    {#each [0, 1, 2, 3, 4, 5, 6, 7] as i (i)}
      <div class="card tile"><span class="dot" style:background={i === 1 ? 'var(--accent)' : null}></span><span class="bar"></span></div>
    {/each}
  </div>
</div>
{#if ownLook}<p class="set-note"><Sym n="info" size={16} /> {t('Das gerade offene Dashboard hat ein eigenes Theme oder einen eigenen Hintergrund (unter „Dashboards“) – dort hat das Vorrang.')}</p>{/if}

<div class="tabs" role="tablist" aria-label={t('Aussehen')}>
  {#each PAGES as [id, name] (id)}
    <button role="tab" aria-selected={page === id} class:on={page === id} onclick={() => (page = id)}>{t(name)}</button>
  {/each}
</div>

<div hidden={page !== 'theme'} class="page" data-page="theme">
  <SetGroup title={t('Akzentfarbe')}>
    <div class="accents" data-set={t('Akzentfarbe')}>
      <button class="text" class:on={!s.accent} onclick={() => saveSetting({ accent: '' })}>{t('Wie das Theme')}</button>
      {#if bg.live}
        <button class="text" class:on={s.accent === 'live'} onclick={() => saveSetting({ accent: 'live' })}><span class="chip" style="background:{liveAccent(bg.live)}"></span>{t('Vom Licht')}</button>
      {/if}
      {#each ACCENTS as c}
        <button class="swatch" class:on={s.accent === c} style="--c:{c}" onclick={() => saveSetting({ accent: c })} aria-label={c} aria-pressed={s.accent === c}></button>
      {/each}
      <input type="color" value={/^#/.test(s.accent || '') ? s.accent : '#5b8cff'} onchange={(e) => saveSetting({ accent: e.target.value })} aria-label={t('Eigene Farbe')} title={t('Eigene Farbe')} />
    </div>
  </SetGroup>
  {#each [['classic', 'Klassisch'], ['fun', 'Verspielt'], ['festive', 'Festtage']] as [group, label]}
    <SetGroup title={t(label)} note={group === 'festive' ? t('Ein Klick verwendet das Theme sofort, auch außerhalb seiner Zeit.') : ''}>
      <div class="themes" data-set={`${t('Theme')} ${t(label)}`}>
        {#each THEMES.filter((th) => th.group === group) as th (th.id)}
          {@const [b, surface, accent, text] = th.preview}
          {@const se = SEASONS.find((x) => x.id === th.id)}
          <div class="cell">
            <button class="theme" class:on={(s.theme || 'auto') === th.id} onclick={() => pickTheme(th.id)} aria-pressed={(s.theme || 'auto') === th.id}>
              <span class="shot" style="background:{th.id === 'auto' ? `linear-gradient(135deg, ${b} 50%, ${surface} 50%)` : b}">
                <span class="mini" style="background:{surface}"><span style="background:{text}"></span><i style="background:{accent}"></i></span>
              </span>
              <span class="name">{t(th.name)}</span>
              {#if se}<span class="when">{t(se.when)}</span>{/if}
            </button>
            {#if se && s.seasonal === 'true'}
              <label class="check auto"><input type="checkbox" checked={!seasonOff.includes(se.id)} onchange={(e) => toggleSeason(se.id, e.target.checked)} /> {t('automatisch')}</label>
            {/if}
          </div>
        {/each}
      </div>
      {#if group === 'festive'}
        <SetSwitch label={t('Festtage automatisch')} help={t('Schaltet sich zur passenden Zeit ein und danach wieder aus.')} checked={s.seasonal === 'true'} onChange={setFlag('seasonal')} />
        {#if s.seasonal === 'true'}
          <SetRow label={t('Zur Zeit verwenden als')}><SetChoice label={t('Zur Zeit verwenden als')} value={s.seasonalMode || 'deco'} options={[['deco', 'Deko auf meinem Theme'], ['theme', 'ganzes Theme']]} onChange={(v) => saveSetting({ seasonalMode: v })} /></SetRow>
        {/if}
        <SetSwitch label={t('Festtags-Effekte')} help={t('Schnee, Blätter und Ähnliches hinter den Kacheln.')} checked={s.seasonalFx !== 'false'} onChange={setFlag('seasonalFx')} />
      {/if}
    </SetGroup>
  {/each}
</div>

<div hidden={page !== 'bg'} class="page" data-page="bg">
  <SetGroup title={t('Grund')}>
    <SetRow label={t('Hintergrund')}>
      <SetChoice label={t('Hintergrund')} value={bg.pictures ? 'pictures' : 'color'} options={[['color', 'Farbe vom Theme'], ['pictures', 'Bilder']]} onChange={(v) => setPictures(v === 'pictures' ? keptPictures || 'builtin:bifroest' : '')} />
    </SetRow>
    {#if bg.pictures}
      <SetRow stack label={t('Bilder')}><BackgroundPicker value={bg.pictures} {photoTiles} onChange={(v) => setPictures(v)} /></SetRow>
      {#if rotates}
        <SetRow field label={t('Bild wechseln')}>
          <select value={s.backgroundEvery || '0'} onchange={(e) => saveSetting({ backgroundEvery: e.currentTarget.value })}>
            {#each ROTATE_CHOICES as sec}<option value={String(sec)}>{rotateLabel(sec)}</option>{/each}
          </select>
        </SetRow>
      {/if}
      <SetRow label={t('Bild zeigen')}><SetChoice label={t('Bild zeigen')} value={s.backgroundFx || ''} options={[['', 'wie es ist'], ['dim', 'abgedunkelt'], ['soft', 'weich und dunkel']]} onChange={(v) => saveSetting({ backgroundFx: v })} /></SetRow>
    {/if}
  </SetGroup>
  <SetGroup title={t('Licht')}>
    <SetSwitch label={t('Bewegtes Licht')} help={bg.pictures ? t('Das Licht leuchtet über dem Bild, ohne es zu verdecken.') : t('Bewegtes Licht auf der Farbe des Themes.')} checked={!!bg.live} onChange={(e) => setLight(e.target.checked ? keptLight || LIVE_DEFAULT : null)} />
    {#if bg.live}
      <div class="pad"><LiveBackground live={bg.live} mode={themeMode} showSpeed={false} onChange={setLight} /></div>
      <SetRow label={t('Geschwindigkeit')}>
        <input type="range" min="0" max="100" step="5" bind:value={lightSpeed} onchange={() => setLight({ ...bg.live, speed: lightSpeed })} aria-label={t('Geschwindigkeit')} />
        <span class="val">{speedLabel(lightSpeed)}</span>
      </SetRow>
    {/if}
  </SetGroup>
</div>

<div hidden={page !== 'tiles'} class="page" data-page="tiles">
  <SetGroup title={t('Kacheln')}>
    <SetRow label={t('Fläche')}><SetChoice label={t('Fläche')} value={s.tileStyle || ''} options={[['', 'Glas'], ['tinted', 'Getönt'], ['solid', 'Massiv']]} onChange={(v) => saveSetting({ tileStyle: v })} /></SetRow>
    <SetRow field label={t('Kachelgröße')} help={t('Gilt für alle Gruppen ohne eigene Kachelgröße. Kompakte Kacheln zeigen keine Live-Daten.')}>
      <select value={s.tileLayout} onchange={(e) => saveSetting({ tileLayout: e.target.value })}>
        <option value="auto">{t('Automatisch, mit Live-Daten breiter')}</option>
        <option value="uniform">{t('Alle gleich groß')}</option>
        <option value="icons">{t('Kompakt, Name unter dem Symbol')}</option>
        <option value="icons-hover">{t('Kompakt, Name beim Darüberfahren')}</option>
      </select>
    </SetRow>
    <SetRow label={t('Ecken')}><SetChoice label={t('Ecken')} value={s.corners || ''} options={[['', 'Wie das Theme'], ['square', 'Eckig'], ['round', 'Sehr rund']]} onChange={(v) => saveSetting({ corners: v })} /></SetRow>
    <SetRow label={t('Abstände')}><SetChoice label={t('Abstände')} value={s.density || ''} options={[['', 'Normal'], ['compact', 'Kompakt']]} onChange={(v) => saveSetting({ density: v })} /></SetRow>
  </SetGroup>
  <SetGroup title={t('Seite')}>
    <SetRow label={t('Schrift')}><SetChoice label={t('Schrift')} value={s.font || ''} options={[['', 'Wie das Theme'], ['system', 'System'], ['mono', 'Monospace']]} onChange={(v) => saveSetting({ font: v })} /></SetRow>
    <SetRow field label={t('Seitenbreite')} help={t('Unter „Dashboards“ kann jedes seine eigene bekommen.')}>
      <select value={s.pageWidth || ''} onchange={(e) => saveSetting({ pageWidth: e.target.value })}>
        <option value="">{t('Normal (1400 px)')}</option>
        <option value="wide">{t('Breit (1920 px)')}</option>
        <option value="full">{t('Volle Breite')}</option>
      </select>
    </SetRow>
  </SetGroup>
</div>

<div hidden={page !== 'motion'} class="page" data-page="motion">
  <SetGroup note={t('Mit „Bewegung reduzieren“ im System steht alles still – egal, was hier eingestellt ist.')}>
    <SetSwitch label={t('Lichtwelle beim Öffnen')} help={t('Die Kacheln kommen als Welle von oben links herein – beim Laden und beim Wechsel des Dashboards.')} checked={s.startAnim !== 'off'} onChange={(e) => saveSetting({ startAnim: e.target.checked ? '' : 'off' })} />
    <SetRow label={t('Bilder pro Sekunde')} help={t('Weniger spart viel Leistung und sieht bei Licht und Schnee fast gleich aus. Automatisch: 24, im Akkubetrieb und auf Handys und Tablets 12.')}>
      <SetChoice label={t('Bilder pro Sekunde')} value={s.motionFps || ''} options={[['', 'automatisch'], ['smooth', 'flüssig (24)'], ['eco', 'sparsam (12)']]} onChange={(v) => saveSetting({ motionFps: v })} />
    </SetRow>
  </SetGroup>
</div>

<style>
  .page { display: grid; gap: 24px; }
  .page[hidden] { display: none; }
  .preview { position: relative; height: 150px; border-radius: var(--r-md); overflow: hidden; border: 1px solid var(--border); background: var(--bg); }
  .preview img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  .fx-dim img { filter: brightness(.55); }
  .fx-soft img { filter: brightness(.6) blur(4px); transform: scale(1.06); }
  .tiles { position: absolute; inset: 16px; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
  .tile { padding: 10px; display: flex; flex-direction: column; gap: 8px; min-height: 0; }
  .dot { width: 14px; height: 14px; border-radius: 4px; background: var(--muted); }
  .bar { height: 5px; width: 60%; border-radius: 3px; background: var(--border-strong); }
  .tabs { display: flex; gap: 4px; border-bottom: 1px solid var(--border); overflow-x: auto; }
  .tabs button { border: 0; border-radius: 0; background: none; color: var(--muted); padding-inline: 12px; white-space: nowrap; border-bottom: 2px solid transparent; }
  .tabs button:hover { color: var(--text); }
  .tabs button.on { color: var(--text); border-bottom-color: var(--accent); font-weight: 500; }
  .accents { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 14px 16px; }
  .accents .text { display: inline-flex; align-items: center; gap: 8px; }
  .accents .text.on { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 16%, transparent); }
  .chip { width: 14px; height: 14px; border-radius: 50%; }
  .swatch { width: var(--h); min-width: 0; padding: 0; border: 0; background: none; display: grid; place-items: center; }
  .swatch::before { content: ''; width: 24px; height: 24px; border-radius: 50%; background: var(--c); }
  .swatch.on::before { box-shadow: 0 0 0 2px var(--surface-solid), 0 0 0 4px var(--c); }
  .accents input[type='color'] { width: 48px; height: var(--h); padding: 4px; }
  .themes { display: grid; grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 12px; padding: 14px 16px; }
  .cell { display: grid; gap: 4px; align-content: start; }
  .theme { display: grid; gap: 2px; padding: 6px 6px 8px !important; text-align: left; height: auto; border-radius: var(--r-md); }
  .theme.on { border-color: var(--accent); box-shadow: 0 0 0 1px var(--accent); }
  .shot { display: block; height: 48px; border-radius: var(--r-xs); padding: 8px; margin-bottom: 4px; }
  .mini { width: 100%; height: 100%; border-radius: 4px; display: flex; align-items: center; gap: 6px; padding: 0 6px; }
  .mini span { flex: 1; height: 4px; border-radius: 2px; opacity: .8; }
  .mini i { width: 10px; height: 10px; border-radius: 50%; }
  .name, .when { padding-inline: 2px; white-space: normal; overflow-wrap: break-word; hyphens: auto; line-height: 1.3; font-size: 13px; }
  .when { font-size: 12px; color: var(--muted); }
  .auto { font-size: 12px; color: var(--muted); padding-left: 2px; }
  .pad { padding: 14px 16px; }
  .val { min-width: 74px; font-size: 13px; color: var(--muted); }
</style>

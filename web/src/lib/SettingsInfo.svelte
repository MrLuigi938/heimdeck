<script>
  import { toast } from './toast.svelte.js';
  import { t, i18n } from './i18n.svelte.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';

  // Version, update, links and what a bug report needs.
  let { ctx, version, system, update, debug, onTour } = $props();
  // svelte-ignore state_referenced_locally
  const { s } = ctx;
  // svelte-ignore state_referenced_locally
  const parsed = /^\d+\.\d+\.\d+/.test(version || '');
  // svelte-ignore state_referenced_locally
  const channel = !parsed ? (String(version).startsWith('edge') ? t('Entwicklungsstand (edge)') : '') : version.includes('-') ? t('Testversion (Beta)') : t('Stabile Version');
  const de = () => i18n.lang === 'de';
  const fmt = (d, time = false) => new Date(d).toLocaleString(de() ? 'de-DE' : 'en-GB', time ? { dateStyle: 'medium', timeStyle: 'short' } : { dateStyle: 'medium' });
  const repo = 'https://github.com/MrLuigi938/heimdeck';
  let guide = $derived(`${repo}/blob/main/docs/${de() ? 'de/installation.md#aktualisieren' : 'installation.md#updating'}`);
  let docs = $derived(`${repo}/blob/main/docs/${de() ? 'de/benutzung.md' : 'usage.md'}`);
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
  let issue = $derived(`${repo}/issues/new?body=${encodeURIComponent('\n\n---\n' + infoText())}`);
  async function copyInfo() {
    try {
      await navigator.clipboard.writeText(infoText());
      toast(t('Kopiert'));
    } catch {
      toast(t('Kopieren nicht möglich – bitte von Hand markieren.'), 'bad');
    }
  }
</script>

<SetGroup>
  <div class="version" data-set={t('Version')}>
    <img src="/icon.svg" width="48" height="48" alt="" />
    <div>
      <strong>Heimdeck {version && version !== 'dev' ? version : t('Entwicklerversion')}</strong>
      <span class="muted">{channel}</span>
      {#if update}
        <span class="new">{t('Version {v} ist da', { v: update.version })}{#if update.published}, {t('seit {date}', { date: fmt(update.published) })}{/if}</span>
      {:else if s.updateCheck !== 'false' && parsed}
        <span class="ok"><Sym n="haken" size={16} /> {t('Du hast die neueste Version.')}{#if system.updateChecked} {t('Zuletzt geprüft: {date}', { date: fmt(system.updateChecked, true) })}{/if}</span>
      {/if}
    </div>
  </div>
  {#if update}
    <div class="links">
      <a class="button primary" href={update.site || update.url} target="_blank" rel="noopener noreferrer">{t('Was ist neu?')}</a>
      <a class="button" href={guide} target="_blank" rel="noopener noreferrer">{t('So aktualisierst du')}</a>
      <a class="button" href={update.url} target="_blank" rel="noopener noreferrer">{t('Auf GitHub ansehen')}</a>
    </div>
  {/if}
</SetGroup>

<SetGroup title={t('Hilfe')}>
  <div class="links" data-set={t('Hilfe')}>
    <a class="button" href={docs} target="_blank" rel="noopener noreferrer"><Sym n="buch" size={16} /> {t('Anleitung')}</a>
    {#if onTour}<button onclick={onTour}><Sym n="kompass" size={16} /> {t('Kurze Tour')}</button>{/if}
    <a class="button" href={issue} target="_blank" rel="noopener noreferrer"><Sym n="kaefer" size={16} /> {t('Fehler melden')}</a>
    <a class="button" href="https://blum.ing/heimdeck/" target="_blank" rel="noopener noreferrer"><Sym n="globus" size={16} /> {t('Webseite')}</a>
    <a class="button" href={repo} target="_blank" rel="noopener noreferrer"><Sym n="code" size={16} /> GitHub</a>
  </div>
</SetGroup>

{#snippet copy()}<button class="small" onclick={copyInfo}><Sym n="kopieren" size={16} /> {t('Kopieren')}</button>{/snippet}
<SetGroup title={t('System')} action={copy}>
  <SetRow label={t('Installation')}>{installName}</SetRow>
  <SetRow label={t('Plattform')}>{system.os || '–'} · {system.go || ''}</SetRow>
  <SetRow label={t('Läuft seit')}>{system.started ? fmt(system.started, true) : '–'}</SetRow>
  <SetRow label={t('Kacheln')}>{system.tiles ?? '–'}</SetRow>
  <SetRow stack label={t('Browser')}><span class="muted ua">{navigator.userAgent}</span></SetRow>
</SetGroup>

<style>
  .version { display: flex; align-items: center; gap: 16px; padding: 16px; }
  .version > div { display: grid; gap: 2px; min-width: 0; }
  .version strong { font-size: 17px; }
  .version .new { color: var(--accent-text); font-weight: 500; }
  .links { display: flex; flex-wrap: wrap; gap: 8px; padding: 14px 16px; }
  .ua { font-size: 13px; overflow-wrap: anywhere; }
</style>

<script>
  import { put, post, get, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { confirmDialog, promptDialog } from './dialog.svelte.js';
  import { offerForget } from './forget.js';
  import { importFile } from './importFile.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';

  let { ctx, username, admin, sso = null, boards, boardId } = $props();
  // svelte-ignore state_referenced_locally
  const { onSaved } = ctx;
  let pw = $state({ current: '', new: '' });

  async function changePassword(e) {
    e.preventDefault();
    try {
      await put('/password', $state.snapshot(pw));
      pw = { current: '', new: '' };
      toast(t('Passwort geändert'));
    } catch (e) {
      toast(e.message, 'bad');
    }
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
    const own = boards.filter((b) => !b.shared);
    const target = own.some((b) => b.id === boardId) ? boardId : own[0]?.id;
    if (await importFile(e.target.files[0], target)) onSaved();
    e.target.value = '';
  }
</script>

<SetGroup>
  <SetRow label={username} help={admin ? t('Admin') : t('Benutzer')}><button onclick={logout}><Sym n="abmelden" size={16} /> {t('Abmelden')}</button></SetRow>
  {#if sso}
    <SetRow label={t('Anmeldung mit {name}', { name: sso.label })} help={sso.linked ? t('Dein Konto ist mit {name} verknüpft – du kannst dich dort anmelden.', { name: sso.label }) : t('Verknüpfe dein Konto mit {name}, dann meldest du dich dort an statt mit Passwort.', { name: sso.label })}>
      {#if !sso.linked}<button class="primary" onclick={linkSso}>{t('Verknüpfen')}</button>
      {:else if !sso.passwordOff}<button onclick={unlinkSso}>{t('Verknüpfung lösen')}</button>{/if}
    </SetRow>
  {/if}
</SetGroup>

<SetGroup title={t('Passwort ändern')}>
  <form onsubmit={changePassword} data-set={t('Passwort ändern')}>
    <!-- For password managers: whose password this is. -->
    <input type="text" value={username} autocomplete="username" hidden readonly />
    <label class="field"><span>{t('Aktuelles Passwort')}</span><input type="password" bind:value={pw.current} autocomplete="current-password" /></label>
    <label class="field"><span>{t('Neues Passwort (mindestens 8 Zeichen)')}</span><input type="password" bind:value={pw.new} autocomplete="new-password" /></label>
    <button disabled={!pw.current || pw.new.length < 8}>{t('Ändern')}</button>
  </form>
</SetGroup>

<SetGroup title={t('Sicherung')}>
  <SetRow label={t('Exportieren')} help={t('Deine Dashboards, Gruppen, Kacheln und Einstellungen als Datei. API-Keys sind aus Sicherheitsgründen nicht dabei.')}><button onclick={exportBackup}><Sym n="laden" size={16} /> {t('Exportieren')}</button></SetRow>
  <SetRow label={t('Importieren')} help={t('Eine Heimdeck-Sicherung oder ein Heimdall-Export (Heimdall → Einstellungen → Exportieren). Die Kacheln landen im geöffneten Dashboard.')}>
    <label class="button"><Sym n="hochladen" size={16} /> {t('Importieren')}<input type="file" accept="application/json" onchange={importBackup} hidden /></label>
  </SetRow>
</SetGroup>

<style>
  form { display: grid; grid-template-columns: 1fr 1fr auto; gap: 12px; align-items: end; padding: 14px 16px; }
  @media (max-width: 640px) { form { grid-template-columns: 1fr; } }
</style>

<script>
  import { put, post } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { browserNotify, setBrowserNotify, notifySupported } from './browserNotify.svelte.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';

  let { ctx, notify, ai } = $props();
  // svelte-ignore state_referenced_locally
  const { s, saveSetting, setFlag, saveField, flash, onSaved } = ctx;

  // The Discord webhook and the tokens are secrets: the server only says
  // whether they are set.
  // svelte-ignore state_referenced_locally
  let nf = $state({ discordWebhook: '', ntfyToken: '', telegramToken: '', discordSet: !!notify.discord, ntfyTokenSet: !!notify.ntfyToken, telegramSet: !!notify.telegram });
  let testing = $state(false);
  let telegramReady = $derived(nf.telegramSet && !!s.telegramChat);

  // Secrets are saved when their field is left; only filled ones are sent.
  async function saveSecrets() {
    const body = {};
    for (const k of ['discordWebhook', 'ntfyToken', 'telegramToken']) if (nf[k]) body[k] = nf[k];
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
  // Morning report times; a time set otherwise stays selectable.
  const reportTimes = (cur) => {
    const list = [];
    for (let h = 5; h <= 10; h++) list.push(`${String(h).padStart(2, '0')}:00`, `${String(h).padStart(2, '0')}:30`);
    if (cur && !list.includes(cur)) list.push(cur);
    return list.sort();
  };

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
</script>

{#snippet state(on)}<span class="state" class:on>{on ? t('eingerichtet') : t('nicht eingerichtet')}</span>{/snippet}
{#snippet discordState()}{@render state(nf.discordSet)}{/snippet}
{#snippet ntfyState()}{@render state(!!s.ntfyUrl)}{/snippet}
{#snippet telegramState()}{@render state(telegramReady)}{/snippet}

<SetGroup title={t('Was gemeldet wird')} note={t('Heimdeck meldet sich, wenn ein Dienst ausfällt (nur Kacheln mit Online-Prüfung) und wenn er wieder erreichbar ist.')}>
  <SetRow field label={t('Melden, wenn ein Dienst nicht antwortet seit')}>
    <select bind:value={s.notifyAfter} onchange={() => saveSetting({ notifyAfter: s.notifyAfter })}>
      <option value="1">1 {t('Minute')}</option>
      {#each ['2', '5', '10', '30'] as n}<option value={n}>{n} {t('Minuten')}</option>{/each}
    </select>
  </SetRow>
  <SetSwitch label={t('Melden, wenn der Dienst wieder erreichbar ist')} checked={s.notifyRecovery !== 'false'} onChange={setFlag('notifyRecovery')} />
  <SetSwitch label={t('Auch Ausfälle der öffentlichen Adressen melden')} checked={s.notifyExternal !== 'false'} onChange={setFlag('notifyExternal')} />
  {#if ai?.dashboard}
    <SetSwitch label={t('Mögliche Ursache von der KI')} help={t('Sie schaut auf deinem Dashboard nach, z. B. ob eine VM gestoppt ist oder andere Dienste auf demselben Host auch ausfallen. Die Meldung kommt dann ein paar Sekunden später.')} checked={s.notifyAI === 'true'} onChange={setFlag('notifyAI')} />
  {/if}
</SetGroup>

<SetGroup title={t('Dieser Browser')}>
  <SetSwitch label={t('Browser-Benachrichtigungen')} help={notifySupported() ? t('Meldet Ausfälle, Kameras und Workflows, solange ein Heimdeck-Tab offen ist – auch im Hintergrund.') : t('Nur über HTTPS (z. B. hinter deinem Reverse Proxy) oder localhost möglich – Browser erlauben Benachrichtigungen sonst nicht.')}
    checked={browserNotify.on} onChange={toggleBrowser} disabled={!notifySupported()} />
</SetGroup>

<SetGroup title="Telegram" action={telegramState}>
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
  <SetRow stack label={t('Bot-Token')}>
    <div class="with-button">
      <input type="password" bind:value={nf.telegramToken} onchange={saveSecrets} autocomplete="off" aria-label={t('Bot-Token')} placeholder={nf.telegramSet ? '•••••••• ' + t('gespeichert') : '123456789:AAH…'} />
      {#if nf.telegramSet}<button onclick={() => removeSecret('telegramToken')}>{t('Entfernen')}</button>{/if}
    </div>
  </SetRow>
  <SetRow stack label={t('Chat-ID')}>
    <div class="with-button">
      <input bind:value={s.telegramChat} onchange={saveField('telegramChat')} aria-label={t('Chat-ID')} placeholder="123456789 / -100…" inputmode="numeric" />
      <button onclick={findChats} disabled={findingChats || (!nf.telegramToken && !nf.telegramSet)}>{t('Chat-ID suchen')}</button>
    </div>
    {#if chatChoices.length > 1}
      <div class="chats">
        <span class="set-help">{t('Mehrere Chats gefunden – welcher soll die Meldungen bekommen?')}</span>
        {#each chatChoices as c (c.id)}
          <button class:primary={s.telegramChat === c.id} onclick={() => saveSetting({ telegramChat: c.id })}><Sym n={c.type === 'private' ? 'mensch' : 'menschen'} size={16} /> {c.name || c.id}</button>
        {/each}
      </div>
    {/if}
  </SetRow>
  {#if ai}
    <SetSwitch label={t('Die KI antwortet in diesem Telegram-Chat')} help={t('Schreib deinem Bot eine Frage, schick ein Foto oder eine Datei – er antwortet mit {label} und deinen Kacheln. /hilfe zeigt alle Befehle. In einer Gruppe fragt man mit /ki, und Knöpfe dürfen nur Gruppen-Admins drücken. Fragen und Antworten laufen über die Server von Telegram.', { label: ai.label })}
      checked={s.telegramAI === 'true'} onChange={setFlag('telegramAI')} disabled={!telegramReady} />
    {#if ai.dashboard}
      <SetRow field label={t('Morgenbericht')} help={t('Jeden Tag ein kurzer Lagebericht in den Chat. Es gilt die Uhrzeit des Servers (bei Docker: TZ setzen).')}>
        <select value={s.telegramReport || ''} onchange={(e) => saveSetting({ telegramReport: e.currentTarget.value })} disabled={!telegramReady}>
          <option value="">{t('aus')}</option>
          {#each reportTimes(s.telegramReport) as tm (tm)}<option value={tm}>{tm}</option>{/each}
        </select>
      </SetRow>
    {/if}
  {/if}
</SetGroup>

<SetGroup title="Discord" action={discordState}>
  <SetRow stack label="Webhook" help={t('In Discord: Servereinstellungen → Integrationen → Webhooks → Neuer Webhook → Webhook-URL kopieren.')}>
    <div class="with-button">
      <input type="password" bind:value={nf.discordWebhook} onchange={saveSecrets} autocomplete="off" aria-label="Discord-Webhook" placeholder={nf.discordSet ? '•••••••• ' + t('gespeichert – leer lassen zum Beibehalten') : 'https://discord.com/api/webhooks/…'} />
      {#if nf.discordSet}<button onclick={() => removeSecret('discordWebhook')}>{t('Entfernen')}</button>{/if}
    </div>
  </SetRow>
</SetGroup>

<SetGroup title="ntfy" action={ntfyState}>
  <SetRow field stack label={t('Adresse des Themas')} help={t('App installieren, ein Thema abonnieren und dessen Adresse hier eintragen. Ein eigener ntfy-Server geht genauso.')}>
    <input bind:value={s.ntfyUrl} onchange={saveField('ntfyUrl')} placeholder="https://ntfy.sh/mein-heimdeck" inputmode="url" />
  </SetRow>
  <SetRow stack label={t('Token (optional)')}>
    <div class="with-button">
      <input type="password" bind:value={nf.ntfyToken} onchange={saveSecrets} autocomplete="off" aria-label={t('ntfy-Token (optional)')} placeholder={nf.ntfyTokenSet ? '•••••••• ' + t('gespeichert') : 'tk_… ' + t('oder Benutzer:Passwort')} />
      {#if nf.ntfyTokenSet}<button onclick={() => removeSecret('ntfyToken')}>{t('Entfernen')}</button>{/if}
    </div>
  </SetRow>
</SetGroup>

<SetGroup>
  <SetRow label={t('Test senden')} help={t('Schickt eine Nachricht an jeden eingerichteten Dienst.')}><button onclick={testNotify} disabled={testing}><Sym n="glocke" size={16} /> {t('Test senden')}</button></SetRow>
</SetGroup>

<style>
  .state { font-size: 12px; color: var(--muted); }
  .state.on { color: var(--ok-text); }
  .howto { padding: 12px 16px; font-size: 14px; }
  .howto summary { cursor: pointer; color: var(--accent-text); }
  .howto ol { margin: 10px 0 0; padding-left: 20px; display: grid; gap: 6px; color: var(--muted); }
  .chats { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-top: 8px; }
  .chats .set-help { flex-basis: 100%; }
</style>

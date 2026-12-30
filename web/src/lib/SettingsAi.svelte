<script>
  import { get, post, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import AiSettings from './AiSettings.svelte';

  // The AI: how its chat looks and what it remembers for this account, and –
  // for admins – which AI Heimdeck talks to.
  let { ctx, ai, admin } = $props();
  // svelte-ignore state_referenced_locally
  const { s, saveSetting, flash } = ctx;

  let memory = $state([]);
  let text = $state('');
  $effect(() => {
    if (ai) get('/ai/memory').then((m) => (memory = m)).catch(() => {});
  });
  async function add() {
    const v = text.trim();
    if (!v) return;
    try {
      const item = await post('/ai/memory', { text: v });
      if (!memory.some((m) => m.id === item.id)) memory = [...memory, item];
      text = '';
      flash();
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function forget(id) {
    try {
      await del(`/ai/memory/${id}`);
      memory = memory.filter((m) => m.id !== id);
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
</script>

{#if ai}
  <SetGroup title={t('Chat')}>
    <SetRow field label={t('Fenster am Computer')} help={t('Auf dem Handy öffnet sich der Chat immer als ganzer Bildschirm.')}>
      <select value={s.aiChatLayout || 'window'} onchange={(e) => saveSetting({ aiChatLayout: e.currentTarget.value })}>
        <option value="window">{t('Großes Fenster mit Chat-Liste')}</option>
        <option value="side">{t('Leiste rechts neben dem Dashboard')}</option>
      </select>
    </SetRow>
    <SetRow stack label={t('Das merkt sich die KI')} help={t('Bekommt sie bei jeder Frage mit, auch in Telegram und in Berichten. Im Chat reicht „Merk dir …“, in Telegram /merken.')}>
      {#if memory.length}
        <ul>
          {#each memory as m (m.id)}
            <li><span>{m.text}</span><button class="ghost icon" onclick={() => forget(m.id)} aria-label={t('Entfernen')} title={t('Entfernen')}><Sym n="kreuz" size={16} /></button></li>
          {/each}
        </ul>
      {/if}
      <div class="with-button">
        <input bind:value={text} placeholder={t('z. B. Mein NAS heißt tank')} aria-label={t('Das merkt sich die KI')} maxlength="300" onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), add())} />
        <button onclick={add} disabled={!text.trim()}>{t('Hinzufügen')}</button>
      </div>
    </SetRow>
  </SetGroup>
{/if}
{#if admin}<AiSettings onSaved={flash} />{/if}

<style>
  ul { list-style: none; margin: 0 0 8px; padding: 0; display: grid; gap: 4px; }
  li { display: flex; align-items: center; gap: 8px; padding-left: 12px; border-radius: var(--r-sm); background: var(--surface-2); font-size: 14px; }
  li span { flex: 1; min-width: 0; overflow-wrap: anywhere; }
</style>

import { confirmDialog } from './dialog.svelte.js';
import { t } from './i18n.svelte.js';

// What this browser keeps about a person: AI chats and recent searches. Signing
// out asks whether they should go as well – on a shared computer the next one
// could read them, on one's own they are wanted again.
const keysHere = () => {
  try {
    return Object.keys(localStorage).filter((k) => k.startsWith('heimdeck-ai-chats-') || k === 'heimdeck-recent-searches')
      .filter((k) => (localStorage.getItem(k) || '[]') !== '[]');
  } catch {
    return [];
  }
};

export async function offerForget() {
  const keys = keysHere();
  if (!keys.length) return;
  const gone = await confirmDialog(t('In diesem Browser sind noch KI-Chats oder letzte Suchen gespeichert. Auf einem fremden oder gemeinsamen Gerät solltest du sie löschen.'), {
    title: t('Gespeicherte Chats und Suchen löschen?'), confirmLabel: t('Löschen'), cancelLabel: t('Behalten'), danger: true,
  });
  if (gone) for (const k of keys) localStorage.removeItem(k);
}

// Keyboard shortcuts of the dashboard. The keys are a setting ("shortcuts",
// JSON {action: key}); actions without an entry keep their default.
// "shortcutsOff" = "true" turns them all off.

export const ACTIONS = [
  { id: 'search', label: 'Suche öffnen', key: '/' },
  { id: 'edit', label: 'Bearbeitungsmodus an/aus', key: 'e' },
  { id: 'settings', label: 'Einstellungen öffnen', key: ',' },
  { id: 'hidden', label: 'Ausgeblendete Gruppen zeigen/verbergen', key: 'h' },
  { id: 'network', label: 'Zuhause/unterwegs umschalten', key: 'n' },
  { id: 'prevBoard', label: 'Vorheriges Dashboard', key: '[' },
  { id: 'nextBoard', label: 'Nächstes Dashboard', key: ']' },
  { id: 'ai', label: 'KI-Chat öffnen', key: 'k' },
  { id: 'help', label: 'Tastenkürzel anzeigen', key: '?' },
];

// Keys that cannot be used: they belong to the browser or to text fields.
const RESERVED = new Set(['Escape', 'Tab', 'Enter', ' ', 'Shift', 'Control', 'Alt', 'Meta', 'CapsLock', 'Backspace', 'Delete']);

export function keymap(settings) {
  let own = {};
  try {
    own = JSON.parse(settings?.shortcuts || '{}') || {};
  } catch {
    own = {};
  }
  return Object.fromEntries(ACTIONS.map((a) => [a.id, typeof own[a.id] === 'string' ? own[a.id] : a.key]));
}

// Digits 1–9 always open the dashboard with that number.
export const isBoardKey = (key) => /^[1-9]$/.test(key);

// Held down on the way to a character (Shift+7 = /), no key of their own.
export const isModifier = (key) => ['Shift', 'Control', 'Alt', 'AltGraph', 'Meta', 'CapsLock', 'Dead'].includes(key);

export function usableKey(key) {
  return key.length === 1 && !RESERVED.has(key) && !isBoardKey(key);
}

// Shortcuts never fire while typing or while a dialog is open.
// withCtrl: for the ones that are pressed with Ctrl (undo while arranging).
export function blocked(e, withCtrl = false) {
  // AltGr (Windows reports it as Ctrl+Alt) belongs to the character: [ and ] on a German keyboard.
  const altGr = e.getModifierState?.('AltGraph');
  if (((e.ctrlKey || e.metaKey || e.altKey) && !altGr && !withCtrl) || e.defaultPrevented) return true;
  const el = document.activeElement;
  if (el?.closest?.('.chat')) return true;
  if (el?.matches?.('input, textarea, select, [contenteditable=""], [contenteditable="true"]')) return true;
  return !!document.querySelector('.backdrop, .tour, .welcome, .chat-backdrop:not(.side), .chat-backdrop.narrow');
}

export const keyLabel = (key) => (key ? key.toUpperCase() : '–');

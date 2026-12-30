import { tick } from 'svelte';

const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), summary, [tabindex]:not([tabindex="-1"])';

// The open dialogs, the topmost last – only that one keeps the focus.
const open = [];

// use:focusTrap on a dialog: the focus moves into it (unless a field inside took
// it already), Tab stays inside, and on closing it returns to where it was.
// use:focusTrap={false} leaves it free (the chat as a sidebar).
export function focusTrap(node, on = true) {
  const before = document.activeElement;
  const enable = (yes) => {
    const i = open.indexOf(node);
    if (yes && i < 0) open.push(node);
    else if (!yes && i >= 0) open.splice(i, 1);
  };
  enable(on);
  if (!node.hasAttribute('tabindex')) node.tabIndex = -1;
  tick().then(() => {
    if (open.at(-1) === node && !node.contains(document.activeElement)) node.focus({ preventScroll: true });
  });

  function onKey(e) {
    if (e.key !== 'Tab' || e.defaultPrevented || open.at(-1) !== node) return;
    const active = document.activeElement;
    // A list or menu shown outside the dialog keeps its own order.
    if (active && active !== document.body && !node.contains(active)) return;
    const all = [...node.querySelectorAll(FOCUSABLE)].filter((el) => el.getClientRects().length);
    if (!all.length) { e.preventDefault(); return; }
    const first = all[0];
    const last = all.at(-1);
    if (e.shiftKey && (active === first || active === node || active === document.body)) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && (active === last || active === document.body)) {
      e.preventDefault();
      first.focus();
    }
  }
  document.addEventListener('keydown', onKey);

  return {
    update: enable,
    destroy() {
      document.removeEventListener('keydown', onKey);
      enable(false);
      if (before?.isConnected && before !== document.body) before.focus({ preventScroll: true });
    },
  };
}

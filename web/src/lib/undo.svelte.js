// Undo and redo for a state kept as text: every note() is one step.
export function undoStack(max = 100) {
  let list = $state.raw([]);
  let at = $state(-1);
  return {
    get canUndo() { return at > 0; },
    get canRedo() { return at < list.length - 1; },
    reset() { list = []; at = -1; },
    note(s) {
      if (s === list[at]) return;
      list = [...list.slice(0, at + 1), s].slice(-max);
      at = list.length - 1;
    },
    undo() { return at > 0 ? list[--at] : null; },
    redo() { return at < list.length - 1 ? list[++at] : null; },
  };
}

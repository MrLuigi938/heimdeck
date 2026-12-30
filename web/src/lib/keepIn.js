// Keeps a menu or bubble that hangs on a button inside the window: it moves
// sideways when it would stick out, up when there is too little room below,
// and scrolls when it is taller than the window.
export function keepIn(node) {
  const GAP = 8;
  let own = 0; // height without the limit set here
  const run = () => {
    node.style.translate = '';
    node.style.maxHeight = '';
    const r = node.getBoundingClientRect();
    const W = document.documentElement.clientWidth;
    const H = window.innerHeight;
    let dx = Math.min(0, W - GAP - r.right);
    dx = Math.max(dx, GAP - r.left);
    own = r.height;
    const below = H - GAP - r.top;
    let dy = 0;
    if (own > below) {
      const least = Math.min(own, 200);
      if (below < least) dy = Math.max(below - least, GAP - r.top);
      node.style.maxHeight = `${Math.max(120, below - dy)}px`;
      node.style.overflowY = 'auto';
    }
    if (dx || dy) node.style.translate = `${Math.round(dx)}px ${Math.round(dy)}px`;
  };
  run();
  window.addEventListener('resize', run);
  return { update: run, destroy: () => window.removeEventListener('resize', run) };
}

// Decoration moves at a few frames a second, not at the screen's 60–240.
//
// Whenever anything on the page moves – the light behind the tiles, falling
// snow, a drifting cloud in a weather symbol – the browser blurs what lies
// behind every glass tile anew, for every frame of the screen. That blur is
// nearly all the cost: measured on a dashboard with 35 tiles, the page took
// 14.7 % of a fast graphics card at 240 Hz and 6 % at 60 Hz, but 2.9 % at 24
// frames a second and 2.1 % at 12 (1.4 % when nothing moves at all).
//
// The movements are slow, so a few frames a second look the same. slowMotion
// (a Svelte action) takes the CSS animations under an element off the
// browser's clock: they are paused and moved on by hand, along the same
// timeline, all of them in the same frame – so the CSS stays as it is, and new
// ones (a firework burst, a flock of bats) are taken over as they come.
//
// Frames a second: 'smooth' 24, 'eco' 12; 'auto' (the default) 24, but 12 on
// battery and on phones and tablets.

const RATE = { smooth: 24, eco: 12 };
let mode = 'auto';
let onBattery = false;
const touch = typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches;

// Battery state where the browser tells it (Chrome, Edge).
navigator.getBattery?.().then((b) => {
  const update = () => (onBattery = !b.charging);
  update();
  b.addEventListener('chargingchange', update);
}).catch(() => {});

/** Frames a second for decoration right now. */
export const motionFps = () => RATE[mode] || (onBattery || touch ? RATE.eco : RATE.smooth);

/** The setting motionFps: 'auto' (or ''), 'smooth' or 'eco'. */
export function setMotion(m) {
  mode = m || 'auto';
}

const roots = new Set();
const base = new WeakMap(); // animation → timeline time at which it was at 0
let raf = 0;
let last = -1e9;

function frame(now) {
  raf = roots.size ? requestAnimationFrame(frame) : 0;
  if (now - last < 1000 / motionFps() - 2) return;
  last = now;
  const t = document.timeline.currentTime ?? now;
  for (const el of roots) {
    for (const a of el.getAnimations({ subtree: true })) {
      let b = base.get(a);
      if (b === undefined) {
        // Paused by the page itself: leave it.
        if (a.playState !== 'running') continue;
        b = t - (a.currentTime ?? 0);
        base.set(a, b);
        a.pause();
      }
      a.currentTime = t - b;
    }
  }
}

export function slowMotion(el) {
  roots.add(el);
  if (!raf) raf = requestAnimationFrame(frame);
  return {
    destroy() {
      roots.delete(el);
    },
  };
}

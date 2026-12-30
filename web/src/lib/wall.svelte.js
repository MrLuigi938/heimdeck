// This device as a screen on the wall: kept in this browser, because it is
// about the device and not about the person signed in on it.
const KEY = 'heimdeck-wall';
export const WALL_DEFAULTS = {
  on: false,
  awake: true, // keep the screen on
  night: true, nightFrom: '22:00', nightTo: '06:30', // night: only a dim clock
  dimDay: 0, dimNight: 60, // how much darker, in percent
  saver: 10, // minutes without a touch until the screen saver, 0 = never
  photos: true, // the screen saver shows the background pictures
  shift: true, // moves the page a little so nothing burns in
};
function read() {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) || '{}');
    return { ...WALL_DEFAULTS, ...(v && typeof v === 'object' ? v : {}) };
  } catch {
    return { ...WALL_DEFAULTS };
  }
}
export const wall = $state(read());
export function setWall(name, value) {
  wall[name] = value;
  try {
    localStorage.setItem(KEY, JSON.stringify($state.snapshot(wall)));
  } catch {
    /* private window: until the page is closed */
  }
}
// What the screen is doing right now, for the settings page.
export const wallState = $state({ preview: '', awake: false });

const minutes = (s) => {
  const m = /^(\d{1,2}):(\d{2})$/.exec(s || '');
  return m ? Number(m[1]) * 60 + Number(m[2]) : null;
};
// Is it night? The window may go past midnight; the same time twice is never.
export function isNight(now, from, to) {
  const a = minutes(from);
  const b = minutes(to);
  if (a == null || b == null || a === b) return false;
  const n = now.getHours() * 60 + now.getMinutes();
  return a < b ? n >= a && n < b : n >= a || n < b;
}

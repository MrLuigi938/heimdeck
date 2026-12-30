// Runs a load again every few seconds while the page is visible, and at once
// when one comes back to a tab whose data is older than that.
export function poll(load, seconds) {
  let last = Date.now();
  const run = () => {
    last = Date.now();
    load();
  };
  const timer = setInterval(() => document.visibilityState === 'visible' && run(), seconds * 1000);
  const back = () => document.visibilityState === 'visible' && Date.now() - last > Math.min(seconds, 30) * 1000 && run();
  document.addEventListener('visibilitychange', back);
  return () => {
    clearInterval(timer);
    document.removeEventListener('visibilitychange', back);
  };
}

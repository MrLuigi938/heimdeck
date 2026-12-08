const msg = (key) => chrome.i18n.getMessage(key) || key;
for (const el of document.querySelectorAll('[data-i18n]')) el.textContent = msg(el.dataset.i18n);
document.documentElement.lang = chrome.i18n.getUILanguage().startsWith('de') ? 'de' : 'en';
document.getElementById('version').textContent = chrome.runtime.getManifest().version;

const input = document.getElementById('url');
const out = document.getElementById('msg');
const openBtn = document.getElementById('open');
const first = new URLSearchParams(location.search).has('first');
document.getElementById('first').hidden = !first;

const say = (text, tone = '') => {
  out.textContent = text;
  out.className = `msg ${tone}`;
};

// "http://host:3000/" → "http://host:3000"; null when it is no web address.
function clean(value) {
  const v = value.trim().replace(/\/+$/, '');
  if (!/^https?:\/\/[^\s/]+/i.test(v)) return null;
  try {
    return new URL(v).href.replace(/\/+$/, '');
  } catch {
    return null;
  }
}

chrome.storage.sync.get({ url: '' }, ({ url }) => {
  input.value = url;
  openBtn.hidden = !url;
  if (!url || first) input.focus();
});

// Heimdeck serves its logo at /icon.svg – a picture loads without any
// permission, so this shows whether a Heimdeck answers there.
function reachable(url) {
  return new Promise((resolve) => {
    const img = new Image();
    const timer = setTimeout(() => resolve(false), 6000);
    img.onload = () => { clearTimeout(timer); resolve(true); };
    img.onerror = () => { clearTimeout(timer); resolve(false); };
    img.src = `${url}/icon.svg?check=${Date.now()}`;
  });
}

async function check(url) {
  say(msg('checking'));
  const ok = await reachable(url);
  say(ok ? msg('reachable') : msg('unreachable'), ok ? 'ok' : 'bad');
  return ok;
}

document.getElementById('form').addEventListener('submit', (e) => {
  e.preventDefault();
  const url = clean(input.value);
  if (!url) return say(msg('badScheme'), 'bad');
  input.value = url;
  chrome.storage.sync.set({ url }, async () => {
    openBtn.hidden = false;
    const ok = await reachable(url);
    say(ok ? msg('saved') : `${msg('saved')} ${msg('unreachable')}`, ok ? 'ok' : 'bad');
  });
});

document.getElementById('check').addEventListener('click', () => {
  const url = clean(input.value);
  if (!url) return say(msg('badScheme'), 'bad');
  check(url);
});

openBtn.addEventListener('click', () => {
  const url = clean(input.value);
  if (url) chrome.tabs.update({ url });
});

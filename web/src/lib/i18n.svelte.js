// Translations for the web interface. German is the source language: the
// code calls t('German text') and gets the English version when English is
// selected. {name} placeholders are filled from the second argument.
// Each language is a file of its own, fetched when it is needed.
const LANGS = { en: () => import('./en.js').then((m) => m.en) };
const texts = { de: {} };

const KEY = 'heimdeck-lang';

function initial() {
  try {
    const saved = localStorage.getItem(KEY);
    if (saved === 'de' || saved === 'en') return saved;
  } catch {
    /* private mode */
  }
  return (navigator.language || 'de').toLowerCase().startsWith('de') ? 'de' : 'en';
}

export const i18n = $state({ lang: 'de' });

// The language of the browser, before anything is shown.
export const startLang = () => useLang(initial());

export async function setLang(lang) {
  if (lang !== 'de' && !LANGS[lang]) return;
  if (!(await useLang(lang))) return;
  try {
    localStorage.setItem(KEY, lang);
  } catch {
    /* private mode */
  }
}

async function useLang(lang) {
  if (!texts[lang]) {
    try {
      texts[lang] = await LANGS[lang]();
    } catch {
      return false; // no connection: it stays with the language it has
    }
  }
  i18n.lang = lang;
  document.documentElement.lang = lang;
  return true;
}

export function t(text, vars) {
  let out = texts[i18n.lang]?.[text] ?? text;
  if (vars) out = out.replace(/\{(\w+)\}/g, (m, k) => (k in vars ? vars[k] : m));
  return out;
}

// Locale for dates and numbers.
export const locale = () => (i18n.lang === 'en' ? 'en-GB' : 'de-DE');

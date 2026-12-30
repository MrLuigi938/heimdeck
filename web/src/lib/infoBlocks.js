// Info blocks on a freely arranged page: clock, weather, status … They sit in
// the page grid next to the title and the groups, keep the size they are
// given (their content scales with it and never reaches past it) and show
// more or less depending on that size.
// Stored with the layout: L.blocks = { <id>: { type, tile, opt, style } }.

export const BLOCK_TYPES = {
  clock: { icon: 'uhr', name: 'Uhr', text: 'Große Uhr – digital, analog oder als Wortuhr, mit Datum und zweiter Zeitzone', size: { w: 4, h: 4 }, min: { w: 1, h: 1 },
    opt: { face: 'digital', font: 'thin', seconds: false, date: true, greet: false, tz: '', tzName: '' } },
  weather: { icon: 'sonne', name: 'Wetter', text: 'Live-Wetter mit Stundenverlauf, Vorschau und Stimmung – für einen Ort (Open-Meteo, ohne Konto) oder aus einer Wetter-Kachel', size: { w: 5, h: 6 }, min: { w: 2, h: 1 }, source: 'weather',
    opt: { mood: true, hours: 24, days: true, place: '', units: '°C' } },
  status: { icon: 'puls', name: 'Status', text: 'Alles in Ordnung – oder welche Dienste gerade gestört sind', size: { w: 3, h: 2 }, min: { w: 1, h: 1 }, opt: {} },
  agenda: { icon: 'kalender', name: 'Termine', text: 'Die nächsten Termine aus einer Kalender-Kachel', size: { w: 4, h: 5 }, min: { w: 2, h: 2 }, source: 'calendar', opt: {} },
  text: { icon: 'blatt', name: 'Text & Notiz', text: 'Überschrift, Notiz oder Spruch – mit einfachem Markdown', size: { w: 3, h: 3 }, min: { w: 1, h: 1 },
    opt: { text: '', look: 'plain' } },
  countdown: { icon: 'sanduhr', name: 'Countdown', text: 'Tage bis zu einem Datum – Urlaub, Geburtstag, Feiertag', size: { w: 3, h: 3 }, min: { w: 1, h: 1 },
    opt: { label: '', date: '', yearly: false, start: '' } },
  chart: { icon: 'verlauf', name: 'Diagramm', text: 'Ein Diagramm einer Kachel – z. B. Angriffe von Hivornet, CPU von Proxmox, Tempo vom Speedtest oder eigene Werte einer Datenquelle', size: { w: 6, h: 5 }, min: { w: 2, h: 2 }, source: 'chart',
    opt: { chart: '' } },
  system: { icon: 'chip', name: 'Systemwerte', text: 'CPU, Arbeitsspeicher, Speicherplatz und Temperatur auf einen Blick – aus einer System-, Proxmox-, openmediavault- oder OPNsense-Kachel', size: { w: 4, h: 5 }, min: { w: 2, h: 2 }, source: 'system',
    opt: { rest: true } },
  photo: { icon: 'bild', name: 'Foto-Rahmen', text: 'Eigene Bilder oder ein Album aus Immich oder PhotoPrism im Wechsel', size: { w: 5, h: 8 }, min: { w: 2, h: 3 },
    opt: { pictures: '', every: 60, zoom: true } },
  heatmap: { icon: 'raster', name: 'Heatmap', text: 'Wann ist viel los? Ein aufgezeichneter Wert nach Wochentag und Uhrzeit', size: { w: 6, h: 6 }, min: { w: 3, h: 4 }, source: 'heatmap',
    opt: { series: '', days: 28 } },
  jumpbar: { icon: 'kompass', name: 'Sprungleiste', text: 'Die Gruppen der Seite zum Hinspringen – bleibt beim Scrollen oben, wenn die Sprungleiste in den Einstellungen an ist', size: { w: 12, h: 1 }, min: { w: 2, h: 1 },
    opt: {} },
};

// Kachel-Arten, die Diagramme liefern (Quelle für den Diagramm-Block).
export const CHART_SOURCES = ['hivornet', 'proxmox', 'speedtest', 'datasource', 'hopsling', 'smartmeter'];

// Kachel-Arten mit Auslastungswerten (Quelle für den Systemwerte-Block).
export const SYSTEM_SOURCES = ['system', 'proxmox', 'openmediavault', 'opnsense', 'nextcloud', 'iobroker', 'customapi'];

// The values of a tile as gauges (percentages) and the rest as plain numbers.
// Drives and guests with a percentage of their own come from the tile's list.
export function systemValues(widget) {
  const gauges = [];
  const rest = [];
  for (const s of widget?.stats || []) {
    const m = /^\s*(\d{1,3}(?:[.,]\d+)?)\s*%\s*$/.exec(String(s.value ?? ''));
    const v = m ? Number(m[1].replace(',', '.')) : NaN;
    if (v >= 0 && v <= 100) gauges.push({ label: s.label, value: v, tone: s.tone || '' });
    else if (s.value !== '' && s.value != null) rest.push({ label: s.label, value: s.value, tone: s.tone || '' });
  }
  const bars = (widget?.items || []).filter((i) => typeof i.progress === 'number').map((i) => ({ label: i.title, value: Math.max(0, Math.min(100, i.progress)) }));
  return { gauges, rest, bars };
}

// align '': as the kind of block does it (clock and countdown centred, text and lists left).
// phone: also shown on phones (above the groups).
export const BLOCK_STYLE = { bg: 'card', scale: 1, align: '', accent: '', phone: true };

// A weather block with a place of its own (no weather tile): when it names a
// place, or has no tile – blocks from before take their tile.
export const ownWeather = (b) => b?.type === 'weather' && (!!b.opt?.place || !b.tile);

export function newBlockId(taken) {
  let id;
  do id = 'i' + Math.random().toString(36).slice(2, 9);
  while (taken?.[id]);
  return id;
}

export function blockOf(b) {
  const def = BLOCK_TYPES[b?.type];
  return def ? { ...b, opt: { ...def.opt, ...(b.opt || {}) }, style: { ...BLOCK_STYLE, ...(b.style || {}) } } : null;
}

// The parts of the page that can be hidden (not the settings: the way back).
export const HIDEABLE = ['title', 'boards', 'greet', 'search', 'tools'];

// How a block of this size shows: by its grid cells, like the search.
// mini: one line; small: the main value and one more line; band: wide and
// flat, everything side by side; medium and large show more.
export function shapeOf(it) {
  if (!it) return 'medium';
  if (it.h <= 1 || it.w <= 1 || (it.w <= 2 && it.h <= 2)) return 'mini';
  if (it.w >= 8 && it.h <= 3) return 'band';
  if (it.h <= 2 || it.w <= 3) return 'small';
  if (it.h <= 5 || it.w <= 4) return 'medium';
  return 'large';
}

// The rows a text block needs at a width (in grid columns) so its text stays
// readable: at least 12 px (headings 16 px) times the chosen size. The block
// cannot be made smaller than that; its text shrinks down to this size at most.
export const TEXT_MIN_FONT = 12;
export const HEADING_MIN_FONT = 16;
export function textRows(opt, style, w, colPx) {
  const text = (opt?.text || '').trim();
  if (!text) return 1;
  const scale = Number(style?.scale) || 1;
  const note = opt.look === 'note';
  const pad = 2 * 10 + (note ? 12 : 0);
  const width = Math.max(20, w * colPx + (w - 1) * 12 - pad);
  let height;
  if (opt.look === 'heading') {
    const font = HEADING_MIN_FONT * scale;
    const lines = Math.ceil((text.length * font * 0.55) / width);
    height = lines * font * 1.1;
  } else {
    const font = TEXT_MIN_FONT * scale * (opt.look === 'quote' ? 1.12 : 1);
    const perLine = Math.max(4, Math.floor(width / (font * 0.5)));
    let lines = opt.look === 'quote' ? 1 : 0;
    for (const raw of text.split('\n')) {
      const line = raw.replace(/\*\*|\*|`|\[|\]\([^)]*\)/g, '');
      const list = /^\s*([-*•]|\d+[.)])\s+/.test(line);
      lines += Math.max(1, Math.ceil(line.length / (list ? perLine - 3 : perLine)));
      if (!list && line.trim()) lines += 0.15; // space after a paragraph
    }
    height = lines * font * 1.4;
  }
  return Math.min(40, Math.ceil((height + pad + 12) / 41));
}

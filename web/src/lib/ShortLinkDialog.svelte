<script>
  import Modal from './Modal.svelte';
  import { get, post } from './api.js';
  import { t } from './i18n.svelte.js';
  import { toast } from './toast.svelte.js';
  import { shortener, lastChoice, keepChoice } from './shortlink.svelte.js';

  // Makes a short link of an address with Hopsling's settings: own slug,
  // title, redirect (direct, countdown page, button page), theme of the page,
  // countdown, password, expiry date and click limit. Afterwards it shows the
  // link to copy and its QR code.
  let { url: startUrl = '', onClose } = $props();

  const last = lastChoice();
  const targets = $derived(shortener.targets);
  let target = $state(shortener.targets.find((x) => x.id === last.target)?.id ?? shortener.targets[0]?.id);
  let url = $state(startUrl);
  let slug = $state('');
  let title = $state('');
  let mode = $state(['direct', 'countdown', 'button'].includes(last.mode) ? last.mode : 'direct');
  let theme = $state(last.theme ?? '');
  let countdown = $state('');
  let password = $state('');
  let expires = $state('');
  let maxClicks = $state('');
  let more = $state(false);

  let opts = $state(null); // {base, themes, write}
  let optsErr = $state('');
  let busy = $state(false);
  let errors = $state({}); // field → message
  let made = $state(null); // {shortUrl, slug, target, qr}

  $effect(() => {
    const id = target;
    if (!id) return;
    opts = null;
    optsErr = '';
    get(`/tiles/${id}/shorten`)
      .then((o) => {
        if (target !== id) return;
        opts = o;
        // A theme that this Hopsling does not have (another tile chosen) is dropped.
        if (theme && !o.themes.some((x) => x.id === String(theme))) theme = '';
      })
      .catch((e) => target === id && (optsErr = e.message));
  });

  const base = $derived((opts?.base || '').replace(/^https?:\/\//, '') + '/');
  const today = new Date(Date.now() - new Date().getTimezoneOffset() * 60000).toISOString().slice(0, 10);

  async function make(e) {
    e?.preventDefault();
    errors = {};
    const body = { url: url.trim(), slug: slug.trim(), title: title.trim(), mode };
    if (mode !== 'direct' && theme !== '') body.themeId = Number(theme);
    if (mode === 'countdown' && countdown !== '' && countdown != null) body.countdown = Number(countdown);
    if (password) body.password = password;
    if (expires) body.expiresAt = expires;
    if (maxClicks !== '' && maxClicks != null) body.maxClicks = Number(maxClicks);
    busy = true;
    try {
      made = await post(`/tiles/${target}/shorten`, body);
      keepChoice({ target, mode, theme });
    } catch (err) {
      const field = err.data?.field;
      if (field) {
        const key = { theme_id: 'theme', max_clicks: 'maxClicks', expires_at: 'expires' }[field] || field;
        errors = { [key]: err.message };
        if (['password', 'expires', 'maxClicks'].includes(key)) more = true;
      } else toast(err.message, 'bad');
    } finally {
      busy = false;
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(made.shortUrl);
      toast(t('Kurzlink kopiert'));
    } catch {
      // No clipboard (http without localhost): select the text to copy it by hand.
      document.getElementById('short-result')?.select();
      toast(t('Kopieren nicht möglich – der Link ist markiert, Strg+C kopiert ihn'), 'warn');
    }
  }

  function another() {
    made = null;
    url = '';
    slug = '';
    title = '';
    password = '';
    expires = '';
    maxClicks = '';
    queueMicrotask(() => document.getElementById('short-url')?.focus());
  }
</script>

<Modal title={t('Kurzlink erstellen')} {onClose}>
  {#if made}
    <div class="done">
      {#if made.qr}<img class="qr" src={made.qr} alt={t('QR-Code')} width="132" height="132" />{/if}
      <div class="grow">
        <p class="muted small">{t('Fertig – dein Kurzlink:')}</p>
        <input id="short-result" class="result" readonly value={made.shortUrl} onfocus={(e) => e.currentTarget.select()} />
        <p class="muted small target" title={made.target}>→ {made.target}</p>
        <div class="row wrap">
          <button class="primary" onclick={copy}>{t('Kopieren')}</button>
          <a class="button" href={made.shortUrl} target="_blank" rel="noopener noreferrer">{t('Öffnen')}</a>
          <span class="spacer"></span>
          <button class="ghost" onclick={another}>{t('Noch einen')}</button>
        </div>
      </div>
    </div>
  {:else}
    <form class="form" onsubmit={make} oninput={(e) => {
      // A field changed: its old complaint goes away.
      const k = e.target.dataset.field;
      if (k && errors[k]) errors = { ...errors, [k]: '' };
    }}>
      {#if targets.length > 1}
        <label class="field"><span>{t('Mit')}</span>
          <select bind:value={target}>
            {#each targets as x (x.id)}<option value={x.id}>{x.name}</option>{/each}
          </select>
        </label>
      {/if}
      <label class="field"><span>{t('Ziel-Adresse')}</span>
        <input id="short-url" data-field="url" bind:value={url} type="url" required placeholder="https://…" class:bad-field={errors.url} />
        {#if errors.url}<small class="bad">{errors.url}</small>{/if}
      </label>
      <label class="field"><span>{t('Kurzlink')} <em class="muted">({t('leer = zufällig')})</em></span>
        <div class="slug" class:bad-field={errors.slug}>
          <span class="base" title={opts?.base}>{base}</span>
          <input data-field="slug" bind:value={slug} placeholder={t('z. B. urlaub')} maxlength="64" pattern="[A-Za-z0-9][A-Za-z0-9_\-]*" autocomplete="off" />
        </div>
        {#if errors.slug}<small class="bad">{errors.slug}</small>{/if}
      </label>
      <label class="field"><span>{t('Titel')} <em class="muted">({t('optional')})</em></span>
        <input data-field="title" bind:value={title} maxlength="200" />
        {#if errors.title}<small class="bad">{errors.title}</small>{/if}
      </label>

      <div class="field">
        <span class="lbl">{t('Weiterleitung')}</span>
        <div class="seg" role="radiogroup" aria-label={t('Weiterleitung')}>
          {#each [['direct', t('Direkt')], ['countdown', t('Mit Countdown')], ['button', t('Mit „Weiter“-Knopf')]] as [m, label] (m)}
            <button type="button" role="radio" aria-checked={mode === m} class:on={mode === m} onclick={() => (mode = m)}>{label}</button>
          {/each}
        </div>
        <small class="muted">
          {mode === 'direct' ? t('Sofort weiter zum Ziel.') : mode === 'countdown' ? t('Erst Hopslings Zwischenseite, nach dem Countdown weiter.') : t('Zwischenseite, weiter erst mit einem Klick.')}
        </small>
      </div>
      {#if mode !== 'direct'}
        <div class="row two">
          <label class="field"><span>{t('Aussehen der Seite')}</span>
            <select data-field="theme" bind:value={theme} class:bad-field={errors.theme} onchange={() => errors.theme && (errors = { ...errors, theme: '' })}>
              <option value="">{t('Standard von Hopsling')}</option>
              {#each opts?.themes || [] as th (th.id)}<option value={th.id}>{th.name}</option>{/each}
            </select>
            {#if errors.theme}<small class="bad">{errors.theme}</small>{/if}
          </label>
          {#if mode === 'countdown'}
            <label class="field"><span>{t('Countdown (Sekunden)')}</span>
              <input data-field="countdown" type="number" min="0" max="30" bind:value={countdown} placeholder={t('wie im Theme')} />
              {#if errors.countdown}<small class="bad">{errors.countdown}</small>{/if}
            </label>
          {/if}
        </div>
      {/if}

      <details bind:open={more}>
        <summary>{t('Schutz und Ablauf')}{#if password || expires || maxClicks !== ''} <span class="dot">●</span>{/if}</summary>
        <div class="more">
          <label class="field"><span>{t('Passwort')} <em class="muted">({t('optional')})</em></span>
            <input data-field="password" type="password" bind:value={password} minlength="4" maxlength="72" autocomplete="new-password" />
            {#if errors.password}<small class="bad">{errors.password}</small>{/if}
          </label>
          <div class="row two">
            <label class="field"><span>{t('Gültig bis')}</span>
              <input data-field="expires" type="date" min={today} bind:value={expires} />
              {#if errors.expires}<small class="bad">{errors.expires}</small>{/if}
            </label>
            <label class="field"><span>{t('Höchstens … Klicks')}</span>
              <input data-field="maxClicks" type="number" min="1" bind:value={maxClicks} placeholder={t('unbegrenzt')} />
              {#if errors.maxClicks}<small class="bad">{errors.maxClicks}</small>{/if}
            </label>
          </div>
        </div>
      </details>

      {#if optsErr}<p class="bad small">{optsErr}</p>{:else if opts && !opts.write}<p class="bad small">{t('Dem API-Key fehlt der Scope links:write – damit darf Heimdeck keine Links anlegen.')}</p>{/if}
      <div class="row actions">
        <span class="spacer"></span>
        <button type="button" onclick={onClose}>{t('Abbrechen')}</button>
        <button class="primary" type="submit" disabled={busy || !target || !url.trim() || (opts && !opts.write)}>{busy ? t('Lege an …') : t('Kurzlink erstellen')}</button>
      </div>
    </form>
  {/if}
</Modal>

<style>
  .form { display: grid; gap: 14px; }
  .field { display: grid; gap: 6px; font-size: 13px; color: var(--muted); min-width: 0; }
  .field > span, .lbl { font-weight: 500; }
  em { font-style: normal; font-weight: 400; }
  .slug { display: flex; align-items: stretch; border: 1px solid var(--border-strong); border-radius: var(--r-sm); background: var(--surface-solid); overflow: hidden; }
  .slug:focus-within { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 25%, transparent); }
  .slug .base { padding: 9px 0 9px 12px; color: var(--muted); white-space: nowrap; max-width: 70%; overflow: hidden; text-overflow: ellipsis; }
  .slug input { min-width: 8ch; border: 0; box-shadow: none; padding-left: 0; min-width: 0; background: transparent; }
  .bad-field, .slug.bad-field { border-color: var(--bad); }
  .seg { display: flex; flex-wrap: wrap; gap: 4px; padding: 3px; border: 1px solid var(--border); border-radius: var(--r-sm); background: var(--surface-2); width: fit-content; max-width: 100%; }
  .seg button { border: 0; background: transparent; padding: 6px 12px; font-size: 13px; }
  .seg button.on { background: var(--accent); color: var(--on-accent, #fff); }
  .two { align-items: start; }
  .two > * { flex: 1; }
  details summary { cursor: pointer; font-size: 13px; font-weight: 500; color: var(--muted); }
  details .dot { color: var(--accent); font-size: 10px; }
  .more { display: grid; gap: 12px; margin-top: 12px; }
  .actions { margin-top: 4px; }
  .small { font-size: 12px; }
  .done { display: flex; gap: 18px; align-items: center; }
  .qr { background: #fff; padding: 6px; border-radius: var(--r-sm); flex: none; }
  .grow { flex: 1; min-width: 0; display: grid; gap: 8px; }
  .done p { margin: 0; }
  .result { font-size: 15px; font-weight: 600; }
  .target { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .wrap { flex-wrap: wrap; }
  @media (max-width: 520px) {
    .done { flex-direction: column; align-items: stretch; }
    .qr { align-self: center; }
    .two { flex-direction: column; align-items: stretch; }
  }
</style>

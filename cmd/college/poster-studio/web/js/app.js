(function () {
  'use strict';

  const LS_DEVICE_TOKEN = 'ps_device_token_v1';
  const LS_DEVICE_FP = 'ps_device_fp_v2';
  const LS_DEVICE_HW = 'ps_device_hw_v2';
  const LS_THEME = 'ps_theme_v1';
  const LS_SWR_CACHE = 'ps_swr_cache_v1';
  const IDB_NAME = 'ps_device_anchor_v1';
  const IDB_STORE = 'anchors';

  const PALETTE_TOKENS = {
    'academic-blue': { main: '#2451B3', sub: '#6E96E8', card: '#F3F6FC', label: '学术深蓝' },
    'emerald-slate': { main: '#1F6E5C', sub: '#6EB2A2', card: '#F1F8F6', label: '松石青绿' },
    'burgundy-warm': { main: '#8C2F39', sub: '#C9828A', card: '#FBF3F4', label: '学院酒红' },
    'minimal-mono':  { main: '#272C35', sub: '#8A94A3', card: '#F5F6F7', label: '极简碳灰' },
  };

  const PAPER_SPECS = {
    'a0:landscape':    { label: 'A0 横版', dim: 'A0 · 1189 × 841 mm', wMm: 1189, hMm: 841 },
    'a0:portrait':     { label: 'A0 竖版', dim: 'A0 · 841 × 1189 mm', wMm: 841,  hMm: 1189 },
    '36x48:landscape': { label: '48×36" 横版', dim: '48×36" · 1219 × 914 mm', wMm: 1219, hMm: 914 },
    '36x48:portrait':  { label: '36×48" 竖版', dim: '36×48" · 914 × 1219 mm', wMm: 914,  hMm: 1219 },
  };

  const PIPELINE_STAGES = [
    '拉取论文原图',
    '提炼图表公式',
    '编排 LaTeX',
    'Tectonic 编译',
    '视觉自检定稿',
  ];

  const state = {
    me: null,
    lastCredits: null,
    deviceToken: localStorage.getItem(LS_DEVICE_TOKEN) || '',
    fpHash: '',
    hwHash: '',
    worker: { online: false },
    showcase: [],
    projects: [],
    activeJobs: [],
    jobLogs: {},
    jobStartMs: {},
    serverOffsetMs: 0,
    elapsedTimerId: 0,
    logOpenMap: {},
    demoJob: null,
    demoTimers: [],
    selectedItem: null, // { type: 'showcase'|'project', id: string, verNum?: number }
    galleryFilter: 'all',
    mode: 'create',     // 'create' | 'revision'
    sourceMode: 'link', // 'link' | 'upload'
    selectedFile: null,
    options: {
      engine: 'tikzposter',
      paperSize: 'a0',
      orientation: 'landscape',
      columns: 3,
      palette: 'academic-blue',
      language: 'zh',
      density: 'balanced',
    },
    bpRenderedCols: 0,
    lightboxZoomPct: 100,
    sse: null,
  };

  // Pan & Zoom Stage State (native-width rendering: zero CSS scale() GPU texture blur)
  const stage = {
    x: 0,
    y: 0,
    k: 0.2,
    fitK: 0.2,
    natW: 5600,
    natH: 3960,
    padPx: 6,
    showGrid: false,
    showRuler: true,
    pdfMode: false,
    inlinePdfUrl: './showcase/attention-poster.pdf',
    preset: 'fit',
    animId: 0,
    dragging: false,
    lastPt: { x: 0, y: 0 },
    vel: { x: 0, y: 0 },
  };

  const $ = (id) => document.getElementById(id);

  function esc(s) {
    return String(s == null ? '' : s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function showToast(msg, ms = 3400) {
    const el = $('toast');
    if (!el) return;
    el.textContent = msg;
    el.hidden = false;
    clearTimeout(showToast._t);
    showToast._t = setTimeout(() => { el.hidden = true; }, ms);
  }

  function sanitizeLogText(s) {
    return String(s == null ? '' : s)
      .replace(/\b[A-Za-z0-9][A-Za-z0-9_-]*\.(?:local|lan)\b/g, '算力节点')
      .replace(/(?:\/private)?\/(?:Users|home)\/[A-Za-z0-9._-]+(?:\/[^\s:'")]+)*/g, '<workspace>')
      .replace(/(?:\/private)?\/var\/folders\/[^\s:'")]+/g, '<temp>');
  }

  // ── Persistent Multi-Storage Device Token + Cross-Browser Hardware Anchors ──
  function openAnchorIDB() {
    return new Promise((resolve) => {
      if (!window.indexedDB) { resolve(null); return; }
      try {
        const req = window.indexedDB.open(IDB_NAME, 1);
        req.onupgradeneeded = () => {
          const db = req.result;
          if (!db.objectStoreNames.contains(IDB_STORE)) db.createObjectStore(IDB_STORE);
        };
        req.onsuccess = () => resolve(req.result);
        req.onerror = () => resolve(null);
      } catch (_) {
        resolve(null);
      }
    });
  }

  async function readPersistedDeviceToken() {
    let tok = '';
    try { tok = localStorage.getItem(LS_DEVICE_TOKEN) || ''; } catch (_) {}
    if (tok) return tok;
    const db = await openAnchorIDB();
    if (!db) return '';
    return new Promise((resolve) => {
      try {
        const tx = db.transaction(IDB_STORE, 'readonly');
        const req = tx.objectStore(IDB_STORE).get('device_token');
        req.onsuccess = () => {
          const v = typeof req.result === 'string' ? req.result : '';
          if (v) { try { localStorage.setItem(LS_DEVICE_TOKEN, v); } catch (_) {} }
          resolve(v);
        };
        req.onerror = () => resolve('');
      } catch (_) {
        resolve('');
      }
    });
  }

  async function persistDeviceToken(tok) {
    if (!tok) return;
    state.deviceToken = tok;
    try { localStorage.setItem(LS_DEVICE_TOKEN, tok); } catch (_) {}
    const db = await openAnchorIDB();
    if (!db) return;
    try {
      const tx = db.transaction(IDB_STORE, 'readwrite');
      tx.objectStore(IDB_STORE).put(tok, 'device_token');
    } catch (_) {}
  }

  function detectOSFamily() {
    const p = `${navigator.platform || ''} ${navigator.userAgent || ''}`.toLowerCase();
    if (p.includes('iphone') || p.includes('ipad') || p.includes('ipod')) return 'ios';
    if (p.includes('mac')) return 'mac';
    if (p.includes('android')) return 'android';
    if (p.includes('win')) return 'win';
    if (p.includes('linux')) return 'linux';
    return 'other';
  }

  function probeInstalledFontsBitmask() {
    const probeFonts = [
      'PingFang SC', 'Hiragino Sans GB', 'Songti SC', 'Kaiti SC', 'Heiti SC', 'STSong',
      'SF Pro Text', 'Helvetica Neue', 'Menlo', 'Monaco', 'Apple Symbols', 'Geeza Pro',
      'Microsoft YaHei', 'SimSun', 'SimHei', 'Consolas', 'Segoe UI', 'Calibri', 'Cambria',
      'JetBrains Mono', 'Fira Code', 'Source Code Pro', 'Cascadia Code', 'Inter', 'Roboto',
      'Latin Modern Roman', 'STIXGeneral', 'Times New Roman', 'Georgia', 'Courier New', 'Verdana', 'Trebuchet MS',
    ];
    try {
      const c = document.createElement('canvas');
      const ctx = c.getContext('2d');
      if (!ctx) return '';
      const sample = 'mmmmmmmmmmlliWWW12345';
      ctx.font = '72px monospace';
      const wMono = ctx.measureText(sample).width;
      ctx.font = '72px serif';
      const wSerif = ctx.measureText(sample).width;
      ctx.font = '72px sans-serif';
      const wSans = ctx.measureText(sample).width;
      return probeFonts.map((f) => {
        ctx.font = `72px "${f}", monospace`;
        const m1 = Math.abs(ctx.measureText(sample).width - wMono) > 0.15;
        ctx.font = `72px "${f}", serif`;
        const m2 = Math.abs(ctx.measureText(sample).width - wSerif) > 0.15;
        ctx.font = `72px "${f}", sans-serif`;
        const m3 = Math.abs(ctx.measureText(sample).width - wSans) > 0.15;
        return (m1 && m2) || (m1 && m3) ? '1' : '0';
      }).join('');
    } catch (_) {
      return '';
    }
  }

  async function sha256Hex(str) {
    if (!window.crypto || !window.crypto.subtle) return '';
    const raw = new TextEncoder().encode(str);
    const buf = await window.crypto.subtle.digest('SHA-256', raw);
    return Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('');
  }

  async function computeDeviceAnchors() {
    let cachedFP = '';
    let cachedHW = '';
    try {
      cachedFP = localStorage.getItem(LS_DEVICE_FP) || '';
      cachedHW = localStorage.getItem(LS_DEVICE_HW) || '';
    } catch (_) {}
    if (/^[0-9a-f]{64}$/.test(cachedFP) && /^[0-9a-f]{64}$/.test(cachedHW)) {
      return { fpHash: cachedFP, hwHash: cachedHW };
    }

    const sw = Math.max(screen.width || 0, screen.height || 0);
    const sh = Math.min(screen.width || 0, screen.height || 0);
    const aw = Math.max(screen.availWidth || 0, screen.availHeight || 0);
    const ah = Math.min(screen.availWidth || 0, screen.availHeight || 0);
    const dpr = Math.round((window.devicePixelRatio || 1) * 100);
    const gamut = (window.matchMedia && window.matchMedia('(color-gamut: p3)').matches) ? 'p3' : 'srgb';
    const hdr = (window.matchMedia && window.matchMedia('(dynamic-range: high)').matches) ? 'hdr' : 'sdr';
    const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || '';

    const coarseParts = [
      detectOSFamily(),
      String(navigator.hardwareConcurrency || ''),
      `${sw}x${sh}x${screen.colorDepth || 24}@${dpr}`,
      gamut,
      hdr,
      String(navigator.maxTouchPoints || 0),
      tz,
    ];
    const strictParts = [
      ...coarseParts,
      `${aw}x${ah}`,
      probeInstalledFontsBitmask(),
    ];

    const [hwHash, fpHash] = await Promise.all([
      sha256Hex(coarseParts.join('|')),
      sha256Hex(strictParts.join('|')),
    ]);
    try {
      if (fpHash) localStorage.setItem(LS_DEVICE_FP, fpHash);
      if (hwHash) localStorage.setItem(LS_DEVICE_HW, hwHash);
    } catch (_) {}
    return { fpHash, hwHash };
  }

  async function apiFetch(path, opts = {}) {
    const headers = Object.assign({}, opts.headers || {});
    if (state.deviceToken) headers['X-Device-Token'] = state.deviceToken;
    if (state.fpHash) headers['X-Device-FP'] = state.fpHash;
    if (state.hwHash) headers['X-Device-HW'] = state.hwHash;
    if (opts.json !== undefined) {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.json);
    }
    const resp = await fetch(path, Object.assign({}, opts, { headers, credentials: 'same-origin' }));
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      const err = new Error(sanitizeLogText(data.error || `请求失败 (${resp.status})`));
      err.status = resp.status;
      err.data = data;
      throw err;
    }
    return data;
  }

  // ── 3-Segment Sliding-Pill Theme Switcher ───────────────────
  function moveThemePill() {
    const activeBtn = document.querySelector('.theme-opt[aria-checked="true"]');
    const pill = $('themePill');
    if (!activeBtn || !pill) return;
    pill.style.width = `${activeBtn.offsetWidth}px`;
    pill.style.transform = `translateX(${activeBtn.offsetLeft - 3}px)`;
  }

  function applyThemePref(pref) {
    const sysDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    const resolved = pref === 'system' ? (sysDark ? 'dark' : 'light') : pref;
    document.documentElement.setAttribute('data-theme-pref', pref);
    document.documentElement.setAttribute('data-theme', resolved);
    document.documentElement.style.colorScheme = resolved;
    try { localStorage.setItem(LS_THEME, pref); } catch (_) {}

    document.querySelectorAll('[data-theme-opt]').forEach((btn) => {
      const active = btn.getAttribute('data-theme-opt') === pref;
      btn.setAttribute('aria-checked', String(active));
    });
    moveThemePill();
  }

  function initTheme() {
    let saved = 'system';
    try { saved = localStorage.getItem(LS_THEME) || 'system'; } catch (_) {}
    if (saved !== 'light' && saved !== 'dark' && saved !== 'system') {
      saved = 'system';
    }
    applyThemePref(saved);

    const opts = Array.from(document.querySelectorAll('[data-theme-opt]'));
    opts.forEach((btn, idx) => {
      btn.addEventListener('click', () => {
        applyThemePref(btn.getAttribute('data-theme-opt') || 'system');
      });
      btn.addEventListener('keydown', (e) => {
        if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft') return;
        e.preventDefault();
        const nextIdx = e.key === 'ArrowRight'
          ? (idx + 1) % opts.length
          : (idx - 1 + opts.length) % opts.length;
        opts[nextIdx].focus();
        applyThemePref(opts[nextIdx].getAttribute('data-theme-opt') || 'system');
      });
    });

    const sw = $('themeSwitcher');
    if (sw && typeof ResizeObserver === 'function') {
      new ResizeObserver(() => moveThemePill()).observe(sw);
    }

    const mq = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
    if (mq && typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', () => {
        let curPref = 'system';
        try { curPref = localStorage.getItem(LS_THEME) || 'system'; } catch (_) {}
        if (curPref === 'system') applyThemePref('system');
      });
    }
  }

  // ── URL Query Parameter Hydration (from AI Demo Sandbox) ────
  function hydrateOptionsFromURL() {
    const qs = new URLSearchParams(window.location.search);
    let applied = false;

    const eng = qs.get('engine');
    if (eng === 'tikzposter' || eng === 'beamerposter') {
      state.options.engine = eng;
      applied = true;
    }
    const size = qs.get('paperSize');
    if (size === 'a0' || size === '36x48') {
      state.options.paperSize = size;
      applied = true;
    }
    const orient = qs.get('orientation');
    if (orient === 'landscape' || orient === 'portrait') {
      state.options.orientation = orient;
      applied = true;
    }
    const cols = Number(qs.get('columns'));
    if (cols === 2 || cols === 3 || cols === 4) {
      state.options.columns = cols;
      applied = true;
    }
    const pal = qs.get('palette');
    if (pal && PALETTE_TOKENS[pal]) {
      state.options.palette = pal;
      applied = true;
    }
    const lang = qs.get('language');
    if (lang === 'zh' || lang === 'en') {
      state.options.language = lang;
      applied = true;
    }
    const dens = qs.get('density');
    if (dens === 'visual' || dens === 'balanced' || dens === 'detailed') {
      state.options.density = dens;
      applied = true;
    }
    const venue = qs.get('venue');
    if (venue) {
      $('inputVenue').value = venue.slice(0, 42);
      applied = true;
    }

    if (applied) {
      syncOptionCardsFromState();
    }
    return applied;
  }

  function syncOptionCardsFromState() {
    const o = state.options;
    document.querySelectorAll('[data-opt-group]').forEach((group) => {
      const name = group.getAttribute('data-opt-group');
      group.querySelectorAll('.opt-card').forEach((card) => {
        let match = false;
        if (name === 'sizeOrient') {
          match = card.getAttribute('data-size') === o.paperSize &&
                  card.getAttribute('data-orient') === o.orientation;
        } else if (name === 'columns') {
          match = Number(card.getAttribute('data-val')) === o.columns;
        } else {
          match = card.getAttribute('data-val') === String(o[name]);
        }
        card.classList.toggle('selected', match);
      });
    });
  }

  // ── Interactive Highlight A: Live Poster Blueprint Sandbox ──
  function getCurrentPaperSpec() {
    const key = `${state.options.paperSize}:${state.options.orientation}`;
    return PAPER_SPECS[key] || PAPER_SPECS['a0:landscape'];
  }

  function renderBlueprint(pulse = false) {
    const bp = $('blueprint');
    if (!bp) return;
    const o = state.options;
    const pal = PALETTE_TOKENS[o.palette] || PALETTE_TOKENS['academic-blue'];
    const spec = getCurrentPaperSpec();

    bp.setAttribute('data-orient', o.orientation);
    bp.setAttribute('data-engine', o.engine);
    bp.setAttribute('data-density', o.density);
    bp.style.setProperty('--bp-main', pal.main);
    bp.style.setProperty('--bp-sub', pal.sub);
    bp.style.setProperty('--bp-card', pal.card);

    $('bpLangTag').textContent = o.language === 'en' ? 'EN' : 'ZH';
    const customVenue = ($('inputVenue')?.value || '').trim();
    $('bpBadge').textContent = customVenue || 'NeurIPS';

    if (state.bpRenderedCols !== o.columns) {
      state.bpRenderedCols = o.columns;
      const colsHtml = [];
      for (let i = 0; i < o.columns; i++) {
        const figFirst = i % 2 === 1;
        const b1 = figFirst
          ? `<div class="bp-block is-fig"><span class="bp-block-bar"></span><div class="bp-block-fig"></div></div>`
          : `<div class="bp-block is-txt"><span class="bp-block-bar"></span><div class="bp-block-lines"><i></i><i></i><i></i></div></div>`;
        const b2 = figFirst
          ? `<div class="bp-block is-txt"><span class="bp-block-bar"></span><div class="bp-block-lines"><i></i><i></i><i></i></div></div>`
          : `<div class="bp-block is-fig"><span class="bp-block-bar"></span><div class="bp-block-fig"></div></div>`;
        colsHtml.push(`<div class="bp-col">${b1}${b2}</div>`);
      }
      $('bpCols').innerHTML = colsHtml.join('');
    }

    $('bpDimChip').textContent = spec.dim;
    const langName = o.language === 'en' ? 'English' : '中文';
    $('bpMetaText').textContent = `${o.engine} · ${spec.label} · ${o.columns} 栏 · ${pal.label} · ${langName}`;

    // Also update stage dimension chip if viewing a poster or previewing config
    const stageChip = $('stageSizeChip');
    if (stageChip && stageChip.textContent !== spec.dim) {
      stageChip.textContent = spec.dim;
      stageChip.classList.remove('chip-flip');
      void stageChip.offsetWidth;
      stageChip.classList.add('chip-flip');
      syncStageRulers();
    }

    if (pulse) {
      bp.classList.remove('bp-pulse');
      void bp.offsetWidth;
      bp.classList.add('bp-pulse');
      clearTimeout(renderBlueprint._pt);
      renderBlueprint._pt = setTimeout(() => bp.classList.remove('bp-pulse'), 220);
    }
  }

  // ── Render Topbar, Credits & Worker Status ──────────────────
  function renderMe() {
    const me = state.me;
    if (!me) return;
    const hasHubBar = !!document.getElementById('college-account-bar');
    const unitPrice = (window.CollegeAccountBar && window.CollegeAccountBar.getUnitPrice()) || me.pricing?.generateCost || 10;
    const frozenSuffix = me.frozenCredits > 0 ? ` (冻结 ${me.frozenCredits})` : '';
    $('creditsCount').textContent = `${me.credits}${frozenSuffix}`;
    $('availHint').textContent = me.loggedIn ? `可用 ${me.credits} 积分` : '登录后查看可用积分';

    if (state.lastCredits !== null && state.lastCredits !== me.credits) {
      const pill = $('btnCredits');
      pill.classList.remove('flash-bump');
      void pill.offsetWidth;
      pill.classList.add('flash-bump');
    }
    state.lastCredits = me.credits;

    if (hasHubBar) {
      $('btnCredits').hidden = true;
      $('btnAuth').hidden = true;
      $('btnLogout').hidden = true;
    } else if (me.loggedIn && me.user) {
      $('btnAuth').textContent = me.user.maskedEmail || me.user.email;
      $('btnAuth').className = 'ghost-btn';
      $('btnLogout').hidden = false;
    } else {
      $('btnAuth').textContent = `登录 / 注册领 ${me.pricing?.trialGiftCredits || 30} 积分`;
      $('btnAuth').className = 'primary-sm-btn';
      $('btnLogout').hidden = true;
    }

    const hint = $('deviceBoundHint');
    if (hint) {
      hint.hidden = true;
    }
    const costLabel = document.querySelector('#btnSubmitCreate small');
    if (costLabel) costLabel.textContent = `消耗 ${unitPrice} 积分`;
  }

  function renderWorker() {
    const w = state.worker || {};
    const badge = $('workerBadge');
    const txt = $('workerText');
    if (w.online) {
      badge.classList.add('online');
      txt.textContent = w.runningSlots > 0
        ? `算力节点在线 · 编译中 (${w.runningSlots}/${w.maxConcurrent || 3})`
        : '算力节点在线 · 空闲就绪';
    } else {
      badge.classList.remove('online');
      txt.textContent = '算力节点待机（提交后自动排队）';
    }
  }

  // ── Interactive Highlight B: Pan & Zoom Canvas Stage ────────
  function getActiveRulerSpec() {
    const sel = state.selectedItem;
    if (sel?.type === 'project') {
      const proj = state.projects.find((p) => p.id === sel.id);
      const ver = proj?.versions?.find((v) => v.versionNum === sel.verNum);
      if (ver?.options) {
        const k = `${ver.options.paperSize || 'a0'}:${ver.options.orientation || 'landscape'}`;
        if (PAPER_SPECS[k]) return PAPER_SPECS[k];
      }
    }
    return getCurrentPaperSpec();
  }

  function measurePosterNatural() {
    const img = $('viewerImg');
    if (img && img.naturalWidth > 64 && img.naturalHeight > 64) {
      stage.natW = img.naturalWidth;
      stage.natH = img.naturalHeight;
    }
  }

  function computeFitTransform() {
    const vp = $('stageViewport');
    if (!vp) return { x: 0, y: 0, k: 0.2 };
    measurePosterNatural();
    const rulerOff = stage.showRuler ? 22 : 0;
    const margin = 26;
    const borderTotal = stage.padPx * 2;
    const availW = Math.max(120, vp.clientWidth - rulerOff - margin * 2 - borderTotal);
    const availH = Math.max(120, vp.clientHeight - rulerOff - margin * 2 - borderTotal);
    const k = Math.min(availW / stage.natW, availH / stage.natH);
    const sheetW = stage.natW * k + borderTotal;
    const sheetH = stage.natH * k + borderTotal;
    const x = rulerOff + (vp.clientWidth - rulerOff - sheetW) / 2;
    const y = rulerOff + (vp.clientHeight - rulerOff - sheetH) / 2;
    return { x, y, k };
  }

  function applyStageTransform() {
    const canvas = $('stageCanvas');
    const img = $('viewerImg');
    if (!canvas || !img) return;

    // Render <img> at exact target CSS pixel width with 2D integer-snapped translation
    // so Chrome/Safari samples directly from the 5.6K original bitmap (zero GPU layer downsampling blur).
    const imgW = Math.max(80, Math.round(stage.natW * stage.k));
    img.style.width = `${imgW}px`;
    const sx = Math.round(stage.x);
    const sy = Math.round(stage.y);
    canvas.style.transform = `translate(${sx}px, ${sy}px)`;

    const relPct = Math.round((stage.k / (stage.fitK || 0.2)) * 100);
    const slider = $('zoomSlider');
    const readout = $('zoomReadout');
    if (slider) slider.value = String(clamp(relPct, 40, 380));
    if (readout) readout.textContent = `${relPct}%`;

    document.querySelectorAll('[data-zoom-preset]').forEach((btn) => {
      const p = btn.getAttribute('data-zoom-preset');
      let on = false;
      if (p === 'fit') on = stage.preset === 'fit' && Math.abs(relPct - 100) <= 3;
      else on = stage.preset !== 'fit' && Math.abs(relPct - Math.round(Number(p) * 100)) <= 5;
      btn.classList.toggle('active', on);
    });

    if (stage.showGrid) {
      const grid = $('stageGrid');
      if (grid) {
        const step = clamp(28 * (stage.k / (stage.fitK || 0.2)), 14, 84);
        grid.style.backgroundSize = `${step.toFixed(1)}px ${step.toFixed(1)}px`;
        grid.style.backgroundPosition = `${sx}px ${sy}px`;
      }
    }
    syncStageRulers();
  }

  function syncStageRulers() {
    if (!stage.showRuler) return;
    const rx = $('rulerX');
    const ry = $('rulerY');
    if (!rx || !ry) return;

    const spec = getActiveRulerSpec();
    const pxPerMmX = (stage.natW * stage.k) / spec.wMm;
    const pxPerMmY = (stage.natH * stage.k) / spec.hMm;
    const stepMm = pxPerMmX * 100 < 36 ? 250 : 200;

    const xLabels = [];
    for (let mm = 0; mm <= spec.wMm; mm += stepMm) {
      const leftPx = (stage.x + stage.padPx - 22) + mm * pxPerMmX;
      if (leftPx >= -24 && leftPx <= rx.clientWidth + 24) {
        xLabels.push(`<span class="ruler-tick-label" style="left:${leftPx.toFixed(1)}px">${mm}</span>`);
      }
    }
    rx.innerHTML = xLabels.join('');

    const yLabels = [];
    for (let mm = 0; mm <= spec.hMm; mm += stepMm) {
      const topPx = (stage.y + stage.padPx - 22) + mm * pxPerMmY;
      if (topPx >= -24 && topPx <= ry.clientHeight + 24) {
        yLabels.push(`<span class="ruler-tick-label" style="top:${topPx.toFixed(1)}px">${mm}</span>`);
      }
    }
    ry.innerHTML = yLabels.join('');
  }

  function animateStageTo(target, dur = 240) {
    cancelAnimationFrame(stage.animId);
    const from = { x: stage.x, y: stage.y, k: stage.k };
    const t0 = performance.now();
    const tick = (now) => {
      const p = Math.min(1, (now - t0) / dur);
      const e = 1 - Math.pow(1 - p, 3);
      stage.x = from.x + (target.x - from.x) * e;
      stage.y = from.y + (target.y - from.y) * e;
      stage.k = from.k + (target.k - from.k) * e;
      applyStageTransform();
      if (p < 1) stage.animId = requestAnimationFrame(tick);
    };
    stage.animId = requestAnimationFrame(tick);
  }

  function fitPosterToViewport(animate = false) {
    const fit = computeFitTransform();
    stage.fitK = fit.k;
    stage.preset = 'fit';
    if (animate) {
      animateStageTo(fit, 240);
    } else {
      stage.x = fit.x;
      stage.y = fit.y;
      stage.k = fit.k;
      applyStageTransform();
    }
  }

  function zoomAroundPoint(targetK, anchorX, anchorY, animate = false) {
    const minK = stage.fitK * 0.4;
    const maxK = Math.max(stage.fitK * 3.8, 1.0);
    const k2 = clamp(targetK, minK, maxK);
    const u = (anchorX - stage.x - stage.padPx) / stage.k;
    const v = (anchorY - stage.y - stage.padPx) / stage.k;
    const x2 = anchorX - stage.padPx - u * k2;
    const y2 = anchorY - stage.padPx - v * k2;
    stage.preset = 'manual';
    if (animate) {
      animateStageTo({ x: x2, y: y2, k: k2 }, 220);
    } else {
      stage.x = x2;
      stage.y = y2;
      stage.k = k2;
      applyStageTransform();
    }
  }

  function syncPdfFrameIfActive() {
    const frame = $('viewerPdfFrame');
    if (!frame) return;
    if (stage.pdfMode && stage.inlinePdfUrl) {
      const target = `${stage.inlinePdfUrl}#view=Fit`;
      if (frame.getAttribute('src') !== target) {
        frame.setAttribute('src', target);
      }
      frame.hidden = false;
    } else {
      frame.hidden = true;
    }
  }

  function initStageInteractions() {
    const vp = $('stageViewport');
    const img = $('viewerImg');
    if (!vp || !img) return;

    img.addEventListener('load', () => {
      fitPosterToViewport(false);
    });
    if (img.complete) {
      setTimeout(() => fitPosterToViewport(false), 30);
    }

    if (typeof ResizeObserver === 'function') {
      new ResizeObserver(() => {
        if (stage.preset === 'fit') fitPosterToViewport(false);
        else syncStageRulers();
      }).observe(vp);
    }

    // Wheel Zoom anchored at pointer
    vp.addEventListener('wheel', (e) => {
      e.preventDefault();
      cancelAnimationFrame(stage.animId);
      const rect = vp.getBoundingClientRect();
      const px = e.clientX - rect.left;
      const py = e.clientY - rect.top;
      const factor = Math.pow(1.12, -e.deltaY / 90);
      zoomAroundPoint(stage.k * factor, px, py, false);
    }, { passive: false });

    // Double-click Fit <-> 165%
    vp.addEventListener('dblclick', (e) => {
      const rect = vp.getBoundingClientRect();
      const px = e.clientX - rect.left;
      const py = e.clientY - rect.top;
      const rel = stage.k / (stage.fitK || 1);
      if (rel > 1.12) {
        fitPosterToViewport(true);
      } else {
        zoomAroundPoint(stage.fitK * 1.65, px, py, true);
      }
    });

    // Pointer Drag-to-Pan with Momentum
    vp.addEventListener('pointerdown', (e) => {
      if (e.button !== 0) return;
      cancelAnimationFrame(stage.animId);
      stage.dragging = true;
      stage.lastPt = { x: e.clientX, y: e.clientY };
      stage.vel = { x: 0, y: 0 };
      vp.classList.add('is-dragging');
      try { vp.setPointerCapture(e.pointerId); } catch (_) {}
    });

    vp.addEventListener('pointermove', (e) => {
      if (!stage.dragging) return;
      const dx = e.clientX - stage.lastPt.x;
      const dy = e.clientY - stage.lastPt.y;
      stage.lastPt = { x: e.clientX, y: e.clientY };
      stage.vel = { x: dx, y: dy };
      stage.x += dx;
      stage.y += dy;
      stage.preset = 'manual';
      applyStageTransform();
    });

    const endDrag = (e) => {
      if (!stage.dragging) return;
      stage.dragging = false;
      vp.classList.remove('is-dragging');
      try { vp.releasePointerCapture(e.pointerId); } catch (_) {}

      // Gentle inertia decay
      let vx = stage.vel.x;
      let vy = stage.vel.y;
      if (Math.hypot(vx, vy) > 2.2) {
        const glide = () => {
          vx *= 0.84;
          vy *= 0.84;
          stage.x += vx;
          stage.y += vy;
          applyStageTransform();
          if (Math.hypot(vx, vy) > 0.6) {
            stage.animId = requestAnimationFrame(glide);
          }
        };
        stage.animId = requestAnimationFrame(glide);
      }
    };
    vp.addEventListener('pointerup', endDrag);
    vp.addEventListener('pointercancel', endDrag);

    // Keyboard Pan & Zoom when viewport focused
    vp.addEventListener('keydown', (e) => {
      const step = e.shiftKey ? 90 : 36;
      const cx = vp.clientWidth / 2;
      const cy = vp.clientHeight / 2;
      if (e.key === 'ArrowLeft') { e.preventDefault(); stage.x += step; stage.preset = 'manual'; applyStageTransform(); }
      else if (e.key === 'ArrowRight') { e.preventDefault(); stage.x -= step; stage.preset = 'manual'; applyStageTransform(); }
      else if (e.key === 'ArrowUp') { e.preventDefault(); stage.y += step; stage.preset = 'manual'; applyStageTransform(); }
      else if (e.key === 'ArrowDown') { e.preventDefault(); stage.y -= step; stage.preset = 'manual'; applyStageTransform(); }
      else if (e.key === '+' || e.key === '=') { e.preventDefault(); zoomAroundPoint(stage.k * 1.18, cx, cy, true); }
      else if (e.key === '-' || e.key === '_') { e.preventDefault(); zoomAroundPoint(stage.k / 1.18, cx, cy, true); }
      else if (e.key === '0') { e.preventDefault(); fitPosterToViewport(true); }
    });

    // Preset Zoom Buttons & Slider
    document.querySelectorAll('[data-zoom-preset]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const val = btn.getAttribute('data-zoom-preset');
        if (val === 'fit') {
          fitPosterToViewport(true);
        } else {
          const mult = Number(val) || 1;
          zoomAroundPoint(stage.fitK * mult, vp.clientWidth / 2, vp.clientHeight / 2, true);
        }
      });
    });

    $('zoomSlider').addEventListener('input', (e) => {
      const pct = Number(e.target.value) || 100;
      zoomAroundPoint(stage.fitK * (pct / 100), vp.clientWidth / 2, vp.clientHeight / 2, false);
    });

    $('btnToggleGrid').addEventListener('click', () => {
      stage.showGrid = !stage.showGrid;
      $('stageGrid').hidden = !stage.showGrid;
      $('btnToggleGrid').classList.toggle('active', stage.showGrid);
      $('btnToggleGrid').setAttribute('aria-pressed', String(stage.showGrid));
      applyStageTransform();
    });

    $('btnToggleRuler').addEventListener('click', () => {
      stage.showRuler = !stage.showRuler;
      vp.classList.toggle('has-rulers', stage.showRuler);
      $('btnToggleRuler').classList.toggle('active', stage.showRuler);
      $('btnToggleRuler').setAttribute('aria-pressed', String(stage.showRuler));
      if (stage.preset === 'fit') fitPosterToViewport(true);
      else syncStageRulers();
    });

    $('btnDemoPipeline').addEventListener('click', startDemoPipeline);

    const pdfBtn = $('btnTogglePdfView');
    if (pdfBtn) {
      pdfBtn.addEventListener('click', () => {
        stage.pdfMode = !stage.pdfMode;
        pdfBtn.classList.toggle('active', stage.pdfMode);
        pdfBtn.setAttribute('aria-pressed', String(stage.pdfMode));
        syncPdfFrameIfActive();
        showToast(stage.pdfMode
          ? '已切换至矢量 PDF 原稿直览模式（支持浏览器原生无限矢量放大）'
          : '已返回 5.6K 超清交互画布漫游模式');
      });
    }
  }

  // ── Interactive Highlight C: 5-Stage Live Pipeline & Demo ───
  function inferStageIndex(job) {
    const s = String(job.stage || '');
    if (s.includes('5/5') || s.includes('校对') || s.includes('预览') || (job.pct || 0) >= 86) return 4;
    if (s.includes('4/5') || s.includes('Tectonic') || s.includes('编译') || (job.pct || 0) >= 68) return 3;
    if (s.includes('3/5') || s.includes('LaTeX') || s.includes('编排') || s.includes('编写') || (job.pct || 0) >= 44) return 2;
    if (s.includes('2/5') || s.includes('提取') || s.includes('解析') || (job.pct || 0) >= 24) return 1;
    return 0;
  }

  function clearDemoTimers() {
    state.demoTimers.forEach((t) => clearTimeout(t));
    state.demoTimers = [];
  }

  function formatElapsedClock(totalSec) {
    const s = Math.max(0, Math.floor(totalSec));
    const hrs = Math.floor(s / 3600);
    const mins = Math.floor((s % 3600) / 60);
    const secs = s % 60;
    const mm = String(mins).padStart(2, '0');
    const ss = String(secs).padStart(2, '0');
    return hrs > 0 ? `${hrs}:${mm}:${ss}` : `${mm}:${ss}`;
  }

  function formatElapsedHuman(totalSec) {
    const s = Math.max(1, Math.floor(totalSec));
    const mins = Math.floor(s / 60);
    const secs = s % 60;
    return mins > 0 ? `${mins} 分 ${secs} 秒` : `${secs} 秒`;
  }

  function getJobElapsedSec(job) {
    if (job.isDemo) {
      return Math.max(0, (Date.now() - (job.clientStartMs || Date.now())) / 1000);
    }
    const nowServerMs = Date.now() + (state.serverOffsetMs || 0);
    const unixSec = job.startedAtUnix || job.createdAtUnix || 0;
    if (unixSec > 0) {
      return Math.max(0, (nowServerMs - unixSec * 1000) / 1000);
    }
    const fallbackMs = state.jobStartMs[job.jobId] || Date.now();
    return Math.max(0, (Date.now() - fallbackMs) / 1000);
  }

  function syncJobElapsedDOM() {
    const jobs = [...state.activeJobs];
    if (state.demoJob) jobs.unshift(state.demoJob);
    for (const j of jobs) {
      const sec = getJobElapsedSec(j);
      const clock = formatElapsedClock(sec);
      const prefix = j.status === 'queued' ? '已等待' : '已生成';
      document.querySelectorAll(`[data-job-elapsed="${j.jobId}"]`).forEach((el) => {
        el.textContent = `${prefix} ${clock}`;
      });
      document.querySelectorAll(`[data-job-elapsed-foot="${j.jobId}"]`).forEach((el) => {
        el.textContent = `实时耗时 ${clock}`;
      });
    }
  }

  function ensureElapsedTicker() {
    const hasAny = state.activeJobs.length > 0 || !!state.demoJob;
    if (hasAny && !state.elapsedTimerId) {
      state.elapsedTimerId = setInterval(syncJobElapsedDOM, 500);
    } else if (!hasAny && state.elapsedTimerId) {
      clearInterval(state.elapsedTimerId);
      state.elapsedTimerId = 0;
    }
  }

  function startDemoPipeline() {
    clearDemoTimers();
    const spec = getCurrentPaperSpec();
    state.demoJob = {
      jobId: 'demo_preview',
      isDemo: true,
      clientStartMs: Date.now(),
      projectTitle: 'Attention Is All You Need（流水线动效预览）',
      versionNum: 1,
      pct: 12,
      stage: '1/5 拉取 arXiv TeX 源码包与矢量原图...',
      logs: [
        '[fetch] GET https://arxiv.org/e-print/1706.03762 -> 200 OK (source tar.gz)',
        '[fetch] 解压发现 ModalNet-21.png, ModalNet-19.png, ms.tex',
      ],
    };
    state.logOpenMap.demo_preview = true;
    renderActiveJobs();

    // Switch mobile view to stage if on mobile
    if (window.innerWidth <= 900) {
      setMobilePane('stage');
    }

    const steps = [
      {
        at: 1350,
        pct: 32,
        stage: '2/5 解析核心 Scaled Dot-Product 公式与 BLEU 实验表...',
        log: '[extract] 提取核心注意力公式 Eq.(1) 与 WMT14 EN-DE 对比表 (28.4 BLEU)',
      },
      {
        at: 2800,
        pct: 56,
        stage: `3/5 生成 ${state.options.engine} (${spec.label} · ${state.options.columns}栏) LaTeX 源码...`,
        log: `[compose] 写入 poster.tex · 主题色=${state.options.palette} · 栏数=${state.options.columns}`,
      },
      {
        at: 4300,
        pct: 78,
        stage: '4/5 本机 Tectonic (XeTeX) 引擎编译单页矢量 PDF...',
        log: '[tectonic] Running XeTeX -> poster.pdf (1 page, 0 overfull vbox)',
      },
      {
        at: 5750,
        pct: 95,
        stage: '5/5 渲染 300DPI PNG 视觉自检各栏底部齐平...',
        log: '[review] 视觉版面自检通过：三栏齐平无截断，导出 source.zip 完成！',
      },
      {
        at: 7100,
        done: true,
      },
    ];

    steps.forEach((st) => {
      const tid = setTimeout(() => {
        if (!state.demoJob) return;
        if (st.done) {
          state.demoJob = null;
          renderActiveJobs();
          showToast('5 阶段编译流水线动效演示完成（未消耗积分）');
          return;
        }
        state.demoJob.pct = st.pct;
        state.demoJob.stage = st.stage;
        state.demoJob.logs.push(st.log);
        renderActiveJobs();
      }, st.at);
      state.demoTimers.push(tid);
    });
  }

  function connectSSE() {
    if (state.sse) {
      try { state.sse.close(); } catch (_) {}
    }
    const qs = new URLSearchParams();
    if (state.deviceToken) qs.set('dt', state.deviceToken);
    if (state.fpHash) qs.set('fp', state.fpHash);
    if (state.hwHash) qs.set('hw', state.hwHash);
    const es = new EventSource(`./api/jobs/events?${qs.toString()}`);
    state.sse = es;

    es.addEventListener('snapshot', (e) => {
      const d = JSON.parse(e.data || '{}');
      if (d.serverNowUnix) {
        state.serverOffsetMs = d.serverNowUnix * 1000 - Date.now();
      }
      state.activeJobs = (d.jobs || []).map((j) => {
        state.jobLogs[j.jobId] = (j.logs || []).map(sanitizeLogText);
        if (!state.jobStartMs[j.jobId]) state.jobStartMs[j.jobId] = Date.now();
        return j;
      });
      if (d.worker) state.worker = d.worker;
      renderWorker();
      renderActiveJobs();
    });

    es.addEventListener('worker_status', (e) => {
      state.worker = JSON.parse(e.data || '{}');
      renderWorker();
    });

    es.addEventListener('job_upsert', (e) => {
      const job = JSON.parse(e.data || '{}');
      if (job.jobId && !state.jobStartMs[job.jobId]) {
        state.jobStartMs[job.jobId] = Date.now();
      }
      const idx = state.activeJobs.findIndex((x) => x.jobId === job.jobId);
      if (idx >= 0) state.activeJobs[idx] = Object.assign({}, state.activeJobs[idx], job);
      else state.activeJobs.unshift(job);
      renderActiveJobs();
    });

    es.addEventListener('job_log', (e) => {
      const d = JSON.parse(e.data || '{}');
      if (!d.jobId || !d.line) return;
      const cleanLine = sanitizeLogText(d.line);
      const arr = state.jobLogs[d.jobId] || (state.jobLogs[d.jobId] = []);
      arr.push(cleanLine);
      if (arr.length > 90) arr.shift();
      const box = document.querySelector(`[data-log-box="${d.jobId}"]`);
      if (box) {
        box.textContent = arr.slice(-14).join('\n');
        box.scrollTop = box.scrollHeight;
      }
    });

    es.addEventListener('job_finished', async (e) => {
      const d = JSON.parse(e.data || '{}');
      const prevJob = state.activeJobs.find((x) => x.jobId === d.jobId);
      const fallbackDur = prevJob ? formatElapsedHuman(getJobElapsedSec(prevJob)) : '';
      state.activeJobs = state.activeJobs.filter((x) => x.jobId !== d.jobId);
      delete state.jobLogs[d.jobId];
      delete state.jobStartMs[d.jobId];
      renderActiveJobs();
      await Promise.all([refreshMe(), refreshProjects()]);
      if (d.status === 'succeeded' && d.projectId) {
        const verNum = d.version?.versionNum || 1;
        const verDurSec = d.version?.durationSec || 0;
        const durText = verDurSec > 0 ? formatElapsedHuman(verDurSec) : fallbackDur;
        selectItem({ type: 'project', id: d.projectId, verNum });
        const durSuffix = durText ? `（耗时 ${durText}）` : '';
        showToast(`海报 v${verNum} 编译完成${durSuffix}，已载入高清审阅台！`);
      } else if (d.status === 'failed') {
        showToast(`生成失败（100 积分已自动退回）：${sanitizeLogText(d.errorMsg || '')}`, 5000);
      } else if (d.status === 'canceled') {
        showToast('任务已取消，100 积分已全额退回');
      }
    });
  }

  function setTextIfChanged(el, nextText) {
    if (el && el.textContent !== nextText) {
      el.textContent = nextText;
    }
  }

  function createPipelineCardElement(j) {
    const card = document.createElement('div');
    card.className = `pipeline-card${j.isDemo ? ' is-demo' : ''}`;
    card.setAttribute('data-job-card', j.jobId);

    const nodesHtml = PIPELINE_STAGES.map((label, idx) => `
      <li class="pipe-node" data-stage-idx="${idx}">
        <span class="pipe-dot">${idx + 1}</span>
        <span class="pipe-label">${esc(label)}</span>
      </li>
    `).join('');

    const actionHtml = j.isDemo
      ? `<button type="button" class="ghost-btn" data-role="close-demo">关闭演示</button>`
      : `<button type="button" class="ghost-btn" data-role="cancel-job">取消并退分</button>`;

    card.innerHTML = `
      <div class="pipe-head">
        <div>
          <div class="pipe-title-wrap">
            <span class="pipe-title" data-role="title"></span>
            <span class="pipe-badge ${j.isDemo ? 'demo-badge' : ''}" data-role="badge"></span>
            <span class="pipe-timer-pill" title="当前海报任务实时已用时间">
              <span class="pipe-timer-dot" aria-hidden="true"></span>
              <span data-job-elapsed="${esc(j.jobId)}"></span>
            </span>
          </div>
          <div class="pipe-sub" data-role="stage"></div>
        </div>
        ${actionHtml}
      </div>

      <ol class="pipe-track">${nodesHtml}</ol>
      <div class="pipe-rail"><div class="pipe-fill" data-role="fill" style="width:8%"></div></div>

      <div class="pipe-foot">
        <button type="button" class="pipe-log-toggle" data-role="log-toggle" aria-expanded="true">
          <span>终端编译日志</span>
          <span data-role="log-arrow">▴</span>
        </button>
        <span class="pipe-progress-meta">
          <span data-job-elapsed-foot="${esc(j.jobId)}"></span>
          <span>·</span>
          <strong data-role="pct"></strong>
        </span>
      </div>
      <pre class="job-logs" data-log-box="${esc(j.jobId)}"></pre>
    `;

    const closeDemoBtn = card.querySelector('[data-role="close-demo"]');
    if (closeDemoBtn) {
      closeDemoBtn.addEventListener('click', () => {
        clearDemoTimers();
        state.demoJob = null;
        renderActiveJobs();
      });
    }

    const cancelBtn = card.querySelector('[data-role="cancel-job"]');
    if (cancelBtn) {
      cancelBtn.addEventListener('click', async () => {
        cancelBtn.disabled = true;
        try {
          const res = await apiFetch(`./api/jobs/${encodeURIComponent(j.jobId)}/cancel`, { method: 'POST' });
          if (res.me) { state.me = res.me; renderMe(); }
        } catch (err) {
          showToast(err.message);
          cancelBtn.disabled = false;
        }
      });
    }

    const logToggle = card.querySelector('[data-role="log-toggle"]');
    if (logToggle) {
      logToggle.addEventListener('click', () => {
        const nextOpen = state.logOpenMap[j.jobId] === false;
        state.logOpenMap[j.jobId] = nextOpen;
        const logBox = card.querySelector(`[data-log-box="${j.jobId}"]`);
        const arrow = card.querySelector('[data-role="log-arrow"]');
        logToggle.setAttribute('aria-expanded', String(nextOpen));
        setTextIfChanged(arrow, nextOpen ? '▴' : '▾');
        if (logBox) logBox.hidden = !nextOpen;
      });
    }

    return card;
  }

  function patchPipelineCardElement(card, j) {
    const activeIdx = inferStageIndex(j);
    const pct = clamp(j.pct || 10, 6, 99);
    const elapsedClock = formatElapsedClock(getJobElapsedSec(j));
    const elapsedPrefix = j.status === 'queued' ? '已等待' : '已生成';
    const logsArr = j.isDemo ? (j.logs || []) : (state.jobLogs[j.jobId] || []);
    const logsText = sanitizeLogText(logsArr.slice(-14).join('\n')) || '等待排版算力节点响应...';
    const isOpen = state.logOpenMap[j.jobId] !== false;

    setTextIfChanged(card.querySelector('[data-role="title"]'), `${j.projectTitle} · v${j.versionNum}`);
    setTextIfChanged(card.querySelector('[data-role="badge"]'), j.isDemo ? '动效预览 · 不扣积分' : `实时编译 · ${pct}%`);
    setTextIfChanged(card.querySelector('[data-role="stage"]'), sanitizeLogText(j.stage || '正在排队调度排版算力节点...'));
    setTextIfChanged(card.querySelector('[data-role="pct"]'), `${pct}%`);
    setTextIfChanged(card.querySelector(`[data-job-elapsed="${j.jobId}"]`), `${elapsedPrefix} ${elapsedClock}`);
    setTextIfChanged(card.querySelector(`[data-job-elapsed-foot="${j.jobId}"]`), `实时耗时 ${elapsedClock}`);

    const fillEl = card.querySelector('[data-role="fill"]');
    const wantWidth = `${pct}%`;
    if (fillEl && fillEl.style.width !== wantWidth) {
      fillEl.style.width = wantWidth;
    }

    card.querySelectorAll('.pipe-node[data-stage-idx]').forEach((node) => {
      const idx = Number(node.getAttribute('data-stage-idx'));
      const wantState = idx < activeIdx ? 'done' : (idx === activeIdx ? 'active' : 'pending');
      if (node.getAttribute('data-node-state') !== wantState) {
        node.setAttribute('data-node-state', wantState);
        node.classList.toggle('done', wantState === 'done');
        node.classList.toggle('active', wantState === 'active');
        if (wantState === 'active') node.setAttribute('aria-current', 'step');
        else node.removeAttribute('aria-current');
        setTextIfChanged(node.querySelector('.pipe-dot'), wantState === 'done' ? '✓' : String(idx + 1));
      }
    });

    const logToggle = card.querySelector('[data-role="log-toggle"]');
    const arrow = card.querySelector('[data-role="log-arrow"]');
    if (logToggle) logToggle.setAttribute('aria-expanded', String(isOpen));
    setTextIfChanged(arrow, isOpen ? '▴' : '▾');

    const logBox = card.querySelector(`[data-log-box="${j.jobId}"]`);
    if (logBox) {
      if (logBox.hidden !== !isOpen) logBox.hidden = !isOpen;
      if (logBox.textContent !== logsText) {
        logBox.textContent = logsText;
        logBox.scrollTop = logBox.scrollHeight;
      }
    }
  }

  function renderActiveJobs() {
    const wrap = $('activeJobsWrap');
    const jobs = [...state.activeJobs];
    if (state.demoJob) jobs.unshift(state.demoJob);

    if (!jobs.length) {
      wrap.hidden = true;
      wrap.innerHTML = '';
      ensureElapsedTicker();
      return;
    }
    wrap.hidden = false;

    const activeIds = new Set(jobs.map((j) => String(j.jobId)));
    Array.from(wrap.querySelectorAll('[data-job-card]')).forEach((el) => {
      if (!activeIds.has(el.getAttribute('data-job-card'))) {
        el.remove();
      }
    });

    jobs.forEach((j, idx) => {
      let card = Array.from(wrap.querySelectorAll('[data-job-card]'))
        .find((el) => el.getAttribute('data-job-card') === String(j.jobId));
      if (!card) {
        card = createPipelineCardElement(j);
        const refNode = wrap.children[idx] || null;
        wrap.insertBefore(card, refNode);
      }
      patchPipelineCardElement(card, j);
    });

    ensureElapsedTicker();
  }

  // ── Viewer, Revision Base Card & Gallery ────────────────────
  function getVersionDurationSec(v) {
    if (!v) return 0;
    if (v.durationSec && v.durationSec > 0) return v.durationSec;
    const start = v.startedAtUnix || v.createdAtUnix || 0;
    if (v.finishedAtUnix > 0 && start > 0) return Math.max(1, v.finishedAtUnix - start);
    return 0;
  }

  function formatVersionDurationTag(v) {
    const d = getVersionDurationSec(v);
    return d > 0 ? formatElapsedHuman(d) : '';
  }
  function withAuthQuery(url) {
    if (!url || !url.startsWith('./media/output/')) return url;
    const sep = url.includes('?') ? '&' : '?';
    return state.deviceToken ? `${url}${sep}dt=${encodeURIComponent(state.deviceToken)}` : url;
  }

  function selectItem(sel) {
    state.selectedItem = sel;
    renderViewer();
    renderGallery();
    if (state.mode === 'revision') {
      const targetId = sel.type === 'showcase' ? `showcase:${sel.id}` : sel.id;
      populateRevisionSelects(targetId, sel.verNum || 1);
    }
  }

  function renderViewer() {
    const sel = state.selectedItem;
    if (!sel) return;

    if (sel.type === 'showcase') {
      const item = state.showcase.find((s) => s.id === sel.id) || state.showcase[0];
      if (!item) return;
      $('viewerTitle').textContent = `${item.title}（内置示范样片）`;
      $('viewerSub').textContent = `${item.venue} · ${item.specLabel}`;
      if ($('viewerImg').getAttribute('src') !== item.previewUrl) {
        $('viewerImg').src = item.previewUrl;
      }
      stage.inlinePdfUrl = item.pdfUrl;
      syncPdfFrameIfActive();
      $('linkDownloadPdf').href = item.pdfUrl;
      $('linkDownloadZip').href = item.sourceZipUrl;
      $('linkDownloadZip').hidden = !item.sourceZipUrl;
      $('viewerVerPills').hidden = true;
      $('btnReviseThis').hidden = false;
      $('btnReviseThis').onclick = () => switchToRevise(`showcase:${item.id}`, 1);
      $('stageSizeChip').textContent = 'A0 · 1189 × 841 mm';
      syncStageRulers();
      return;
    }

    const proj = state.projects.find((p) => p.id === sel.id);
    if (!proj) return;
    const succeededVers = (proj.versions || []).filter((v) => v.status === 'succeeded');
    if (!succeededVers.length) return;

    const ver = succeededVers.find((v) => v.versionNum === sel.verNum) || succeededVers[succeededVers.length - 1];
    state.selectedItem.verNum = ver.versionNum;

    const o = ver.options || {};
    const orientTxt = o.orientation === 'portrait' ? '竖版' : '横版';
    const langTxt = o.language === 'en' ? 'English' : '中文';
    const palTxt = PALETTE_TOKENS[o.palette]?.label || o.palette || '学术深蓝';
    const specKey = `${o.paperSize || 'a0'}:${o.orientation || 'landscape'}`;
    const spec = PAPER_SPECS[specKey] || PAPER_SPECS['a0:landscape'];

    const verDur = formatVersionDurationTag(ver);
    const durSuffix = verDur ? ` · ⏱ 耗时 ${verDur}` : '';
    $('viewerTitle').textContent = `${proj.title} · v${ver.versionNum}`;
    $('viewerSub').textContent = `${o.engine || 'tikzposter'} · ${(o.paperSize || 'a0').toUpperCase()} ${orientTxt} · ${o.columns || 3} 栏 · ${palTxt} · ${langTxt}${durSuffix}`;
    const nextSrc = withAuthQuery(ver.previewUrl);
    if ($('viewerImg').getAttribute('src') !== nextSrc) {
      $('viewerImg').src = nextSrc;
    }
    stage.inlinePdfUrl = withAuthQuery(ver.pdfUrl);
    syncPdfFrameIfActive();
    $('linkDownloadPdf').href = withAuthQuery(ver.pdfUrl) + (ver.pdfUrl.includes('?') ? '&dl=1' : '?dl=1');
    if (ver.sourceZipUrl) {
      $('linkDownloadZip').href = withAuthQuery(ver.sourceZipUrl) + '&dl=1';
      $('linkDownloadZip').hidden = false;
    } else {
      $('linkDownloadZip').hidden = true;
    }

    $('stageSizeChip').textContent = spec.dim;
    syncStageRulers();

    const pills = $('viewerVerPills');
    if (succeededVers.length > 1) {
      pills.hidden = false;
      pills.innerHTML = succeededVers.map((v) => {
        const dTxt = formatVersionDurationTag(v);
        const tip = dTxt ? `版本 v${v.versionNum} 生成耗时：${dTxt}` : `版本 v${v.versionNum}`;
        return `<button type="button" class="ver-pill ${v.versionNum === ver.versionNum ? 'active' : ''}" data-ver="${v.versionNum}" title="${esc(tip)}">v${v.versionNum}</button>`;
      }).join('');
      pills.querySelectorAll('[data-ver]').forEach((b) => {
        const vn = Number(b.getAttribute('data-ver'));
        b.addEventListener('mouseenter', () => {
          const targetVer = succeededVers.find((x) => x.versionNum === vn);
          if (targetVer?.previewUrl) {
            const pre = new Image();
            pre.src = withAuthQuery(targetVer.previewUrl);
          }
        }, { once: true });
        b.addEventListener('click', () => {
          selectItem({ type: 'project', id: proj.id, verNum: vn });
        });
      });
    } else {
      pills.hidden = true;
    }

    $('btnReviseThis').hidden = false;
    $('btnReviseThis').onclick = () => switchToRevise(proj.id, ver.versionNum);
  }

  function renderGallery() {
    const cards = [];
    const filter = state.galleryFilter;

    if (filter === 'all' || filter === 'project') {
      for (const p of state.projects) {
        const okVers = (p.versions || []).filter((v) => v.status === 'succeeded');
        if (!okVers.length) continue;
        const latest = okVers[okVers.length - 1];
        const isAct = state.selectedItem?.type === 'project' && state.selectedItem?.id === p.id;
        const o = latest.options || {};
        const orientTxt = o.orientation === 'portrait' ? '竖版' : '横版';
        const verChipsHtml = okVers.map((v) => {
          const dTxt = formatVersionDurationTag(v);
          const isCur = isAct && (state.selectedItem?.verNum || latest.versionNum) === v.versionNum;
          return `<span class="thumb-ver-chip ${isCur ? 'current' : ''}">v${v.versionNum}${dTxt ? ` · ${esc(dTxt)}` : ''}</span>`;
        }).join('');
        cards.push(`
          <div class="poster-thumb ${isAct ? 'active' : ''}" data-kind="project" data-id="${esc(p.id)}" data-ver="${latest.versionNum}">
            <div class="thumb-img-box">
              <img src="${esc(withAuthQuery(latest.previewUrl))}" alt="${esc(p.title)}" loading="lazy">
              <span class="thumb-badge mine">我的海报 · v${latest.versionNum}</span>
            </div>
            <div class="thumb-info">
              <h4>${esc(p.title)}</h4>
              <p>${esc(`${o.engine || 'tikzposter'} · ${(o.paperSize || 'A0').toUpperCase()} ${orientTxt} · ${o.columns || 3}栏`)}</p>
              <div class="thumb-ver-row">${verChipsHtml}</div>
              <div class="thumb-foot">
                <span style="font-size:11px;color:var(--ink-3)">共 ${okVers.length} 个版本</span>
                <button type="button" class="thumb-mini-btn edit-mini" data-quick-revise="${esc(p.id)}" data-ver="${latest.versionNum}">✎ 微调</button>
              </div>
            </div>
          </div>
        `);
      }
    }

    if (filter === 'all' || filter === 'showcase') {
      for (const s of state.showcase) {
        const isAct = state.selectedItem?.type === 'showcase' && state.selectedItem?.id === s.id;
        cards.push(`
          <div class="poster-thumb ${isAct ? 'active' : ''}" data-kind="showcase" data-id="${esc(s.id)}">
            <div class="thumb-img-box">
              <img src="${esc(s.previewUrl)}" alt="${esc(s.title)}" loading="lazy">
              <span class="thumb-badge">内置示范样片</span>
            </div>
            <div class="thumb-info">
              <h4>${esc(s.title)}</h4>
              <p>${esc(s.specLabel)}</p>
              <div class="thumb-foot">
                <span style="font-size:11px;color:var(--ink-3)">${esc(s.venue)}</span>
                <button type="button" class="thumb-mini-btn edit-mini" data-quick-revise="showcase:${esc(s.id)}" data-ver="1">✎ 基于样片微调</button>
              </div>
            </div>
          </div>
        `);
      }
    }

    const grid = $('posterGrid');
    grid.innerHTML = cards.length
      ? cards.join('')
      : `<div class="notice-box info" style="grid-column:1/-1;margin:0">当前筛选下暂无海报作品，可在左侧工作台提交生成。</div>`;

    grid.querySelectorAll('.poster-thumb').forEach((el) => {
      el.addEventListener('click', (e) => {
        if (e.target.closest('[data-quick-revise]')) return;
        const kind = el.getAttribute('data-kind');
        const id = el.getAttribute('data-id');
        const ver = Number(el.getAttribute('data-ver') || 1);
        selectItem({ type: kind, id, verNum: ver });
        if (window.innerWidth <= 900) setMobilePane('stage');
      });
    });

    grid.querySelectorAll('[data-quick-revise]').forEach((btn) => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const targetId = btn.getAttribute('data-quick-revise');
        const ver = Number(btn.getAttribute('data-ver') || 1);
        if (targetId.startsWith('showcase:')) {
          selectItem({ type: 'showcase', id: targetId.slice('showcase:'.length) });
        } else {
          selectItem({ type: 'project', id: targetId, verNum: ver });
        }
        switchToRevise(targetId, ver);
      });
    });
  }

  // ── Interactive Highlight D: Create vs Revision Mode ────────
  function getAllRevisionTargets() {
    const okProjects = state.projects
      .filter((p) => (p.versions || []).some((v) => v.status === 'succeeded'))
      .map((p) => {
        const okVers = p.versions.filter((v) => v.status === 'succeeded');
        return {
          id: p.id,
          title: p.title,
          isShowcase: false,
          versions: okVers,
        };
      });

    const showcaseItems = (state.showcase || []).map((s) => ({
      id: `showcase:${s.id}`,
      rawId: s.id,
      title: `[内置样片] ${s.title}`,
      displayTitle: s.title,
      specLabel: s.specLabel,
      previewUrl: s.previewUrl,
      isShowcase: true,
      versions: [{ versionNum: 1, status: 'succeeded' }],
    }));

    return [...okProjects, ...showcaseItems];
  }

  function updateBaseCardDisplay(target, verNum) {
    if (!target) return;
    if (target.isShowcase) {
      $('baseThumb').src = target.previewUrl;
      $('baseVerBadge').textContent = '样片 v1';
      $('baseTitle').textContent = target.displayTitle;
      $('baseMeta').textContent = target.specLabel || 'tikzposter · A0 横版 · 3 栏';
      $('revSubmitLabel').textContent = '✎ 基于样片微调生成新海报';
      return;
    }

    const ver = target.versions.find((v) => v.versionNum === verNum) || target.versions[target.versions.length - 1];
    const nextVerNum = (target.versions[target.versions.length - 1]?.versionNum || 1) + 1;
    const o = ver?.options || {};
    const dTxt = formatVersionDurationTag(ver);
    $('baseThumb').src = withAuthQuery(ver?.previewUrl || '');
    $('baseVerBadge').textContent = `v${ver?.versionNum || 1}`;
    $('baseTitle').textContent = target.title;
    $('baseMeta').textContent = `${o.engine || 'tikzposter'} · ${(o.paperSize || 'A0').toUpperCase()} · ${o.columns || 3} 栏${dTxt ? ` · 耗时 ${dTxt}` : ''}`;
    $('revSubmitLabel').textContent = `✎ 提交校订并编译 v${nextVerNum}`;
  }

  function populateRevisionSelects(targetProjId, targetVerNum) {
    const allTargets = getAllRevisionTargets();
    const emptyHint = $('reviseEmptyHint');
    const ctrls = $('reviseControls');
    const baseCard = $('baseCard');
    const btn = $('btnSubmitRevise');

    if (!allTargets.length) {
      emptyHint.hidden = false;
      ctrls.hidden = true;
      baseCard.hidden = true;
      btn.disabled = true;
      return;
    }
    emptyHint.hidden = true;
    ctrls.hidden = false;
    baseCard.hidden = false;
    btn.disabled = false;

    const pSel = $('selectRevProject');
    pSel.innerHTML = allTargets.map((p) => `<option value="${esc(p.id)}">${esc(p.title)}</option>`).join('');
    if (targetProjId && allTargets.some((p) => p.id === targetProjId)) {
      pSel.value = targetProjId;
    }

    const updateVers = (preferVer) => {
      const p = allTargets.find((x) => x.id === pSel.value) || allTargets[0];
      const vSel = $('selectRevBaseVer');
      vSel.innerHTML = p.versions.map((v) => {
        if (p.isShowcase) return `<option value="${v.versionNum}">内置样片基准 (v1)</option>`;
        const dTxt = formatVersionDurationTag(v);
        return `<option value="${v.versionNum}">版本 v${v.versionNum}${dTxt ? `（耗时 ${esc(dTxt)}）` : ''}</option>`;
      }).join('');
      if (preferVer && p.versions.some((v) => v.versionNum === preferVer)) {
        vSel.value = String(preferVer);
      } else if (p.versions.length) {
        vSel.value = String(p.versions[p.versions.length - 1].versionNum);
      }
      updateBaseCardDisplay(p, Number(vSel.value || 1));
    };

    pSel.onchange = () => {
      updateVers();
      const chosen = allTargets.find((x) => x.id === pSel.value);
      if (chosen) {
        if (chosen.isShowcase) selectItem({ type: 'showcase', id: chosen.rawId });
        else selectItem({ type: 'project', id: chosen.id, verNum: Number($('selectRevBaseVer').value || 1) });
      }
    };
    $('selectRevBaseVer').onchange = () => {
      const p = allTargets.find((x) => x.id === pSel.value) || allTargets[0];
      const vn = Number($('selectRevBaseVer').value || 1);
      updateBaseCardDisplay(p, vn);
      if (!p.isShowcase) selectItem({ type: 'project', id: p.id, verNum: vn });
    };

    updateVers(targetVerNum);
  }

  function setMode(mode) {
    state.mode = mode;
    const panel = $('configPanel');
    const isRev = mode === 'revision';
    panel.setAttribute('data-mode', mode);

    $('tabModeCreate').classList.toggle('active', !isRev);
    $('tabModeCreate').setAttribute('aria-selected', String(!isRev));
    $('tabModeRevise').classList.toggle('active', isRev);
    $('tabModeRevise').setAttribute('aria-selected', String(isRev));

    $('createForm').hidden = isRev;
    $('reviseForm').hidden = !isRev;

    $('bpModeTag').textContent = isRev ? '校订微调' : '新建模式';
    $('viewerRevStamp').hidden = !isRev;
    $('viewerCard').classList.toggle('is-revising', isRev);
  }

  function switchToRevise(projId, verNum) {
    setMode('revision');
    populateRevisionSelects(projId, verNum);
    if (window.innerWidth <= 900) {
      setMobilePane('config');
    }
    const input = $('inputRevPrompt');
    input.scrollIntoView({ behavior: 'smooth', block: 'center' });
    input.focus();
    input.classList.remove('flash-focus');
    void input.offsetWidth;
    input.classList.add('flash-focus');
    showToast('已切换至校订微调模式，输入修改意见即可直接编译新版本');
  }

  function setMobilePane(pane) {
    $('workbench').setAttribute('data-mob-active', pane);
    document.querySelectorAll('.mob-tab').forEach((b) => {
      b.classList.toggle('active', b.getAttribute('data-mob-pane') === pane);
    });
    if (pane === 'stage') {
      setTimeout(() => fitPosterToViewport(false), 40);
    }
  }

  // ── Forms & Option Interactions ─────────────────────────────
  function bindOptionControls() {
    // Mobile tabs
    document.querySelectorAll('.mob-tab').forEach((btn) => {
      btn.addEventListener('click', () => {
        setMobilePane(btn.getAttribute('data-mob-pane') || 'config');
      });
    });

    // Gallery filter tabs
    document.querySelectorAll('[data-gal-filter]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.galleryFilter = btn.getAttribute('data-gal-filter') || 'all';
        document.querySelectorAll('[data-gal-filter]').forEach((b) => b.classList.toggle('active', b === btn));
        renderGallery();
      });
    });

    // Create vs Revision mode
    $('tabModeCreate').addEventListener('click', () => setMode('create'));
    $('btnExitRevise').addEventListener('click', () => setMode('create'));
    $('tabModeRevise').addEventListener('click', () => {
      const targetId = state.selectedItem?.type === 'project'
        ? state.selectedItem.id
        : (state.selectedItem?.type === 'showcase' ? `showcase:${state.selectedItem.id}` : '');
      switchToRevise(targetId, state.selectedItem?.verNum || 1);
    });

    // Source tabs
    $('srcTabLink').addEventListener('click', () => {
      state.sourceMode = 'link';
      $('srcTabLink').classList.add('active');
      $('srcTabLink').setAttribute('aria-selected', 'true');
      $('srcTabUpload').classList.remove('active');
      $('srcTabUpload').setAttribute('aria-selected', 'false');
      $('paneSourceLink').hidden = false;
      $('paneSourceUpload').hidden = true;
    });
    $('srcTabUpload').addEventListener('click', () => {
      state.sourceMode = 'upload';
      $('srcTabUpload').classList.add('active');
      $('srcTabUpload').setAttribute('aria-selected', 'true');
      $('srcTabLink').classList.remove('active');
      $('srcTabLink').setAttribute('aria-selected', 'false');
      $('paneSourceUpload').hidden = false;
      $('paneSourceLink').hidden = true;
    });

    document.querySelectorAll('.quick-tag[data-arxiv]').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('inputPaperUrl').value = btn.getAttribute('data-arxiv');
        $('inputTitle').value = btn.getAttribute('data-title') || '';
        showToast(`已填入 ${btn.getAttribute('data-title')} 论文链接`);
      });
    });

    document.querySelectorAll('.venue-preset').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('inputVenue').value = btn.getAttribute('data-venue') || '';
        renderBlueprint(true);
      });
    });

    $('inputVenue').addEventListener('input', () => renderBlueprint(false));
    $('inputNotes').addEventListener('input', () => {
      $('notesCounter').textContent = `${$('inputNotes').value.length} / 400`;
    });

    document.querySelectorAll('.rev-preset').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('inputRevPrompt').value = btn.getAttribute('data-text') || '';
        $('inputRevPrompt').focus();
      });
    });

    // Upload drag & drop
    const drop = $('uploadDrop');
    const fileIn = $('inputFile');
    const setFile = (f) => {
      if (!f) return;
      state.selectedFile = f;
      const mb = (f.size / (1024 * 1024)).toFixed(2);
      $('uploadLabel').textContent = `已就绪：${f.name} (${mb} MB)`;
    };
    drop.addEventListener('click', () => fileIn.click());
    drop.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); fileIn.click(); }
    });
    fileIn.addEventListener('change', () => setFile(fileIn.files[0]));
    drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('dragover'); });
    drop.addEventListener('dragleave', () => drop.classList.remove('dragover'));
    drop.addEventListener('drop', (e) => {
      e.preventDefault();
      drop.classList.remove('dragover');
      if (e.dataTransfer.files && e.dataTransfer.files[0]) setFile(e.dataTransfer.files[0]);
    });

    // Option card groups -> Live Blueprint update
    document.querySelectorAll('[data-opt-group]').forEach((group) => {
      const name = group.getAttribute('data-opt-group');
      group.querySelectorAll('.opt-card').forEach((card) => {
        card.addEventListener('click', () => {
          group.querySelectorAll('.opt-card').forEach((c) => c.classList.remove('selected'));
          card.classList.add('selected');
          if (name === 'sizeOrient') {
            state.options.paperSize = card.getAttribute('data-size');
            state.options.orientation = card.getAttribute('data-orient');
          } else if (name === 'columns') {
            state.options.columns = Number(card.getAttribute('data-val'));
          } else {
            state.options[name] = card.getAttribute('data-val');
          }
          renderBlueprint(true);
        });
      });
    });

    // Submit Create
    $('createForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const unitPrice = (window.CollegeAccountBar && window.CollegeAccountBar.getUnitPrice()) || state.me?.pricing?.generateCost || 10;
      if (!state.me || !state.me.loggedIn) {
        if (window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
          window.CollegeAccountBar.openLogin('请先登录统一科研账号后生成学术海报（新用户注册立赠 300 积分），表单参数已为您自动保留');
        } else {
          openAuthModal();
        }
        return;
      }
      if (!state.me.isAdmin && state.me.credits < unitPrice) {
        if (window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
          showToast(`可用积分不足 ${unitPrice} 分，正在前往科研中心充值...`);
          setTimeout(() => { window.location.href = window.CollegeAccountBar.buildHubLink('/billing'); }, 800);
          return;
        }
        showToast(`可用积分不足 ${unitPrice} 分，无法提交新任务`);
        return;
      }

      const opts = Object.assign({}, state.options, {
        venueBadge: $('inputVenue').value.trim(),
        extraNotes: $('inputNotes').value.trim(),
      });
      const title = $('inputTitle').value.trim();

      const btn = $('btnSubmitCreate');
      btn.disabled = true;
      try {
        let res;
        if (state.sourceMode === 'upload') {
          if (!state.selectedFile) {
            throw new Error('请先选择要上传的论文 PDF 或 LaTeX 压缩包');
          }
          const fd = new FormData();
          fd.append('file', state.selectedFile);
          fd.append('title', title);
          fd.append('options', JSON.stringify(opts));
          res = await apiFetch('./api/projects', { method: 'POST', body: fd });
        } else {
          const paperUrl = $('inputPaperUrl').value.trim();
          if (!paperUrl) {
            $('inputPaperUrl').focus();
            throw new Error('请输入论文 arXiv 链接/编号或公开 PDF 直链');
          }
          res = await apiFetch('./api/projects', {
            method: 'POST',
            json: { title, paperUrl, options: opts },
          });
        }
        if (res.me) { state.me = res.me; renderMe(); }
        if (res.credits && window.CollegeAccountBar) window.CollegeAccountBar.updateBalance(res.credits);
        await refreshProjects();
        if (window.innerWidth <= 900) setMobilePane('stage');
        showToast('海报任务已入队（预冻结 100 积分），排版算力节点开始编译...');
      } catch (err) {
        if (err.data?.code === 'AUTH_REQUIRED') {
          if (window.CollegeAccountBar) {
            window.CollegeAccountBar.saveDraft();
            window.CollegeAccountBar.openLogin('请先登录统一科研账号后生成学术海报（新用户注册立赠 300 积分），表单参数已为您自动保留');
          } else {
            openAuthModal();
          }
        } else if (err.data?.code === 'INSUFFICIENT_CREDITS') {
          if (window.CollegeAccountBar) {
            window.CollegeAccountBar.saveDraft();
            showToast(err.message + ' · 正在前往科研中心充值', 3500);
            setTimeout(() => { window.location.href = window.CollegeAccountBar.buildHubLink('/billing'); }, 800);
            return;
          }
        }
        showToast(err.message, 4500);
      } finally {
        btn.disabled = false;
      }
    });

    // Submit Revision
    $('reviseForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      if (state.me && !state.me.loggedIn) {
        if (window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
          window.CollegeAccountBar.openLogin('请先登录统一科研账号后提交海报微调');
        } else {
          openAuthModal();
        }
        return;
      }
      const unitPrice = (window.CollegeAccountBar && window.CollegeAccountBar.getUnitPrice()) || state.me?.pricing?.generateCost || 10;
      if (state.me && !state.me.isAdmin && state.me.credits < unitPrice) {
        if (window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
          showToast(`可用积分不足 ${unitPrice} 分，正在前往科研中心充值...`);
          setTimeout(() => { window.location.href = window.CollegeAccountBar.buildHubLink('/billing'); }, 800);
          return;
        }
        showToast(`可用积分不足 ${unitPrice} 分，无法提交微调任务`);
        return;
      }
      const projId = $('selectRevProject').value;
      const baseVersionNum = Number($('selectRevBaseVer').value || 1);
      const userPrompt = $('inputRevPrompt').value.trim();
      if (!projId || !userPrompt) {
        showToast('请填写具体的校订修改意见');
        $('inputRevPrompt').focus();
        return;
      }
      const btn = $('btnSubmitRevise');
      btn.disabled = true;
      try {
        let res;
        if (projId.startsWith('showcase:')) {
          const scId = projId.slice('showcase:'.length);
          res = await apiFetch(`./api/showcase/${encodeURIComponent(scId)}/revisions`, {
            method: 'POST',
            json: { userPrompt },
          });
        } else {
          res = await apiFetch(`./api/projects/${encodeURIComponent(projId)}/revisions`, {
            method: 'POST',
            json: { baseVersionNum, userPrompt },
          });
        }
        if (res.me) { state.me = res.me; renderMe(); }
        if (res.credits && window.CollegeAccountBar) window.CollegeAccountBar.updateBalance(res.credits);
        $('inputRevPrompt').value = '';
        await refreshProjects();
        if (window.innerWidth <= 900) setMobilePane('stage');
        showToast('微调任务已提交（预冻结 100 积分），正在编译新版本...');
      } catch (err) {
        if (err.data?.code === 'AUTH_REQUIRED' && window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
          window.CollegeAccountBar.openLogin('请先登录统一科研账号后提交微调');
        } else if (err.data?.code === 'INSUFFICIENT_CREDITS' && window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
        }
        showToast(err.message, 4500);
      } finally {
        btn.disabled = false;
      }
    });
  }

  // ── Modals: Auth, Credits Ledger, Admin & Lightbox ──────────
  function openAuthModal(hintMsg) {
    if (window.CollegeAccountBar && document.getElementById('college-account-bar')) {
      window.CollegeAccountBar.saveDraft();
      window.CollegeAccountBar.openLogin(hintMsg || '');
      return;
    }
    $('authCode').value = '';
    $('authNotice').hidden = true;
    const emailInput = $('authEmail');
    emailInput.readOnly = false;
    emailInput.classList.remove('is-locked');
    $('authModal').hidden = false;
    emailInput.focus();
  }
  function bindModals() {
    document.querySelectorAll('[data-close]').forEach((btn) => {
      btn.addEventListener('click', () => {
        $(btn.getAttribute('data-close')).hidden = true;
      });
    });

    // Backdrop click & ESC key to close open modal/lightbox
    ['authModal', 'creditsModal', 'adminModal'].forEach((mid) => {
      $(mid).addEventListener('click', (e) => {
        if (e.target === $(mid)) $(mid).hidden = true;
      });
    });

    document.addEventListener('keydown', (e) => {
      if (e.key !== 'Escape') return;
      if (!$('lightbox').hidden) { $('lightbox').hidden = true; return; }
      ['authModal', 'creditsModal', 'adminModal'].forEach((mid) => {
        if (!$(mid).hidden) $(mid).hidden = true;
      });
    });

    $('btnAuth').addEventListener('click', () => {
      if (state.me?.loggedIn) {
        openCreditsModal();
        return;
      }
      openAuthModal();
    });

    $('btnLogout').addEventListener('click', async () => {
      const res = await apiFetch('./api/auth/logout', { method: 'POST' });
      $('authCode').value = '';
      state.me = res.me;
      renderMe();
      await refreshProjects();
      showToast('已退出登录');
    });

    let cooldownTimer = null;
    $('btnSendCode').addEventListener('click', async () => {
      const useBoundEmail = !!(state.me?.deviceBoundEmail && $('authEmail').readOnly);
      const email = useBoundEmail ? '' : $('authEmail').value.trim();
      const notice = $('authNotice');
      notice.hidden = true;
      $('authCode').value = '';
      const btn = $('btnSendCode');
      btn.disabled = true;
      try {
        const res = await apiFetch('./api/auth/send-code', {
          method: 'POST',
          json: useBoundEmail ? { useBoundEmail: true } : { email },
        });
        if (res.devCode) {
          notice.className = 'notice-box ok';
          notice.textContent = `[本地开发模式] 验证码已生成：${res.devCode}`;
          notice.hidden = false;
          $('authCode').value = res.devCode;
        } else {
          notice.className = 'notice-box ok';
          notice.textContent = '验证码已发送至您的邮箱，10 分钟内有效。';
          notice.hidden = false;
          $('authCode').value = '';
          $('authCode').focus();
        }
        let left = res.cooldownSec || 60;
        clearInterval(cooldownTimer);
        cooldownTimer = setInterval(() => {
          left--;
          if (left <= 0) {
            clearInterval(cooldownTimer);
            btn.disabled = false;
            btn.textContent = '获取验证码';
          } else {
            btn.textContent = `${left}s 后重发`;
          }
        }, 1000);
      } catch (err) {
        notice.className = 'notice-box err';
        notice.textContent = err.message;
        notice.hidden = false;
        btn.disabled = false;
      }
    });

    $('btnVerifyCode').addEventListener('click', async () => {
      const useBoundEmail = !!(state.me?.deviceBoundEmail && $('authEmail').readOnly);
      const email = useBoundEmail ? '' : $('authEmail').value.trim();
      const code = $('authCode').value.trim();
      const notice = $('authNotice');
      notice.hidden = true;
      const btn = $('btnVerifyCode');
      btn.disabled = true;
      try {
        const res = await apiFetch('./api/auth/verify-code', {
          method: 'POST',
          json: useBoundEmail ? { useBoundEmail: true, code } : { email, code },
        });
        if (res.deviceToken) {
          await persistDeviceToken(res.deviceToken);
        }
        $('authCode').value = '';
        state.me = res.me;
        renderMe();
        $('authModal').hidden = true;
        await refreshProjects();
        connectSSE();
        if (res.bonusGranted > 0) {
          showToast(`注册绑定成功！已为您赠送 +${res.bonusGranted} 积分`);
        } else {
          showToast('邮箱验证登录成功');
        }
      } catch (err) {
        notice.className = 'notice-box err';
        notice.textContent = err.message;
        notice.hidden = false;
      } finally {
        btn.disabled = false;
      }
    });

    $('btnCredits').addEventListener('click', openCreditsModal);

    // Admin Modal
    $('btnAdmin').addEventListener('click', async () => {
      $('adminModal').hidden = false;
      if (state.me?.isAdmin) {
        $('adminLoginPane').hidden = true;
        $('adminDashPane').hidden = false;
        await loadAdminOverview();
      } else {
        $('adminLoginPane').hidden = false;
        $('adminDashPane').hidden = true;
        $('adminPwd').focus();
      }
    });

    $('adminLoginPane').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await apiFetch('./api/admin/login', {
          method: 'POST',
          json: { password: $('adminPwd').value },
        });
        $('adminPwd').value = '';
        await refreshMe();
        $('adminLoginPane').hidden = true;
        $('adminDashPane').hidden = false;
        await loadAdminOverview();
        showToast('管理员登录成功');
      } catch (err) {
        showToast(err.message);
      }
    });

    $('btnAdminLogout').addEventListener('click', async () => {
      await apiFetch('./api/admin/logout', { method: 'POST' });
      await refreshMe();
      $('adminModal').hidden = true;
      showToast('已退出管理员模式');
    });

    $('btnAdminAdjust').addEventListener('click', async () => {
      const target = $('adminTarget').value.trim();
      const delta = Number($('adminDelta').value || 0);
      if (!target || !delta) return;
      const body = target.startsWith('dev_')
        ? { deviceId: target, delta, note: '管理后台调整' }
        : { emailOrUserId: target, delta, note: '管理后台调整' };
      try {
        await apiFetch('./api/admin/credits/adjust', { method: 'POST', json: body });
        await Promise.all([loadAdminOverview(), refreshMe()]);
        showToast('积分调整成功');
      } catch (err) {
        showToast(err.message);
      }
    });

    // Fullscreen Lightbox Zoom (5.6K Ultra-HD source)
    const applyLightboxZoom = (pct) => {
      state.lightboxZoomPct = clamp(pct, 50, 360);
      $('lightboxImg').style.width = `${state.lightboxZoomPct}%`;
      $('btnZoomReset').textContent = `${state.lightboxZoomPct}%`;
    };
    const openLightbox = () => {
      $('lightboxImg').src = $('viewerImg').src;
      $('lightboxTitle').textContent = $('viewerTitle').textContent;
      applyLightboxZoom(100);
      $('lightbox').hidden = false;
    };
    $('btnOpenLightbox').addEventListener('click', openLightbox);
    $('btnZoomIn').addEventListener('click', () => applyLightboxZoom(state.lightboxZoomPct + 25));
    $('btnZoomOut').addEventListener('click', () => applyLightboxZoom(state.lightboxZoomPct - 25));
    $('btnZoomReset').addEventListener('click', () => applyLightboxZoom(100));
    $('btnCloseLightbox').addEventListener('click', () => { $('lightbox').hidden = true; });
  }

  function openCreditsModal() {
    const me = state.me;
    if (!me) return;
    const who = me.loggedIn && me.user ? `已绑定邮箱：${me.user.email}` : `未登录设备（设备号：${me.deviceId}）`;
    $('creditsSummaryBox').textContent = `${who} · 当前可用 ${me.credits} 积分 · 冻结中 ${me.frozenCredits} 积分 · 累计消耗 ${me.totalSpentCredits} 积分`;

    const list = me.recentLedger || [];
    $('ledgerList').innerHTML = list.length
      ? list.map((e) => {
          const cls = e.delta >= 0 ? 'pos' : 'neg';
          const sign = e.delta > 0 ? `+${e.delta}` : `${e.delta}`;
          const dt = new Date((e.createdAtUnix || 0) * 1000).toLocaleString();
          return `
            <div class="ledger-item">
              <div>
                <div><strong>${esc(e.note || e.kind)}</strong></div>
                <small style="color:var(--ink-3)">${esc(dt)} · 余额 ${e.balanceAfter}</small>
              </div>
              <span class="ledger-delta ${cls}">${sign}</span>
            </div>
          `;
        }).join('')
      : '<div style="color:var(--ink-3);font-size:12.5px">暂无积分流水记录</div>';
    $('creditsModal').hidden = false;
  }

  async function loadAdminOverview() {
    try {
      const ov = await apiFetch('./api/admin/overview');
      const lines = [];
      lines.push(`=== 注册用户 (${(ov.users || []).length}) ===`);
      for (const u of ov.users || []) {
        lines.push(`${u.email} | 可用:${u.credits} 冻结:${u.frozenCredits} 累计:${u.totalSpentCredits} | 绑定设备:${u.boundDeviceId || '-'}`);
      }
      lines.push(`\n=== 设备记录 (${(ov.devices || []).length}) ===`);
      for (const d of ov.devices || []) {
        lines.push(`${d.id} | IP:${d.lastIp} | 匿名分:${d.anonCredits} | 绑定:${d.boundUserEmail || '(未绑定)'}`);
      }
      $('adminOverviewBox').textContent = lines.join('\n');
    } catch (err) {
      $('adminOverviewBox').textContent = err.message;
    }
  }

  // ── Bootstrap & Local SWR First-Paint Cache ─────────────────
  function saveSWRCache() {
    try {
      const payload = {
        savedAt: Date.now(),
        me: state.me,
        showcase: state.showcase,
        projects: state.projects,
      };
      localStorage.setItem(LS_SWR_CACHE, JSON.stringify(payload));
    } catch (_) {}
  }

  function hydrateFromSWRCache() {
    try {
      const raw = localStorage.getItem(LS_SWR_CACHE);
      if (!raw) return false;
      const d = JSON.parse(raw);
      if (!d || typeof d !== 'object') return false;
      if (d.me) {
        state.me = d.me;
        renderMe();
      }
      if (Array.isArray(d.showcase) && d.showcase.length) {
        state.showcase = d.showcase;
      }
      if (Array.isArray(d.projects)) {
        state.projects = d.projects;
      }
      renderGallery();
      const firstDone = state.projects.find((p) => (p.versions || []).some((v) => v.status === 'succeeded'));
      if (firstDone) {
        const okVers = firstDone.versions.filter((v) => v.status === 'succeeded');
        selectItem({ type: 'project', id: firstDone.id, verNum: okVers[okVers.length - 1].versionNum });
      } else if (state.showcase.length) {
        selectItem({ type: 'showcase', id: state.showcase[0].id });
      }
      return true;
    } catch (_) {
      return false;
    }
  }

  async function refreshMe() {
    const res = await apiFetch('./api/me');
    if (res.deviceToken) {
      await persistDeviceToken(res.deviceToken);
    }
    state.me = res.me;
    if (res.worker) state.worker = res.worker;
    renderMe();
    renderWorker();
    saveSWRCache();
  }

  async function refreshShowcase() {
    const sc = await apiFetch('./api/showcase');
    state.showcase = sc.showcase || [];
    saveSWRCache();
  }

  async function refreshProjects() {
    const res = await apiFetch('./api/projects');
    state.projects = res.projects || [];
    if (state.mode === 'revision') {
      populateRevisionSelects();
    }
    renderGallery();
    if (state.selectedItem?.type === 'project') {
      renderViewer();
    }
    saveSWRCache();
  }

  async function init() {
    initTheme();
    const fromSandbox = hydrateOptionsFromURL();
    renderBlueprint(false);
    bindOptionControls();
    bindModals();
    initStageInteractions();

    // Instant 0ms first-paint from local SWR cache while fresh data fetches in parallel
    const hadCache = hydrateFromSWRCache();

    const persistedTok = await readPersistedDeviceToken();
    if (persistedTok) state.deviceToken = persistedTok;
    const anchors = await computeDeviceAnchors();
    state.fpHash = anchors.fpHash;
    state.hwHash = anchors.hwHash;

    if (state.deviceToken) {
      await Promise.all([refreshMe(), refreshShowcase(), refreshProjects()]);
    } else {
      await refreshMe();
      await Promise.all([refreshShowcase(), refreshProjects()]);
    }

    // Select default item if nothing selected yet or cached selection no longer exists
    const selValid = state.selectedItem && (
      (state.selectedItem.type === 'project' && state.projects.some((p) => p.id === state.selectedItem.id)) ||
      (state.selectedItem.type === 'showcase' && state.showcase.some((s) => s.id === state.selectedItem.id))
    );
    if (!hadCache || !selValid) {
      const firstDone = state.projects.find((p) => (p.versions || []).some((v) => v.status === 'succeeded'));
      if (firstDone) {
        const okVers = firstDone.versions.filter((v) => v.status === 'succeeded');
        selectItem({ type: 'project', id: firstDone.id, verNum: okVers[okVers.length - 1].versionNum });
      } else if (state.showcase.length) {
        selectItem({ type: 'showcase', id: state.showcase[0].id });
      }
    } else {
      renderViewer();
      renderGallery();
    }

    connectSSE();
    if (window.CollegeAccountBar && document.getElementById('college-account-bar')) {
      window.CollegeAccountBar.init({
        appId: 'poster-studio',
        mountSelector: '#college-account-bar',
        meEndpoint: './api/me',
        sendCodeEndpoint: './api/auth/send-code',
        verifyCodeEndpoint: './api/auth/verify-code',
        logoutEndpoint: './api/auth/logout',
        primaryAction: 'generate',
        defaultUnitPrice: 10,
        unitLabel: '版',
        getDraft: () => ({
          paperUrl: $('inputPaperUrl') ? $('inputPaperUrl').value : '',
          title: $('inputTitle') ? $('inputTitle').value : '',
          venue: $('inputVenue') ? $('inputVenue').value : '',
          notes: $('inputNotes') ? $('inputNotes').value : '',
          revPrompt: $('inputRevPrompt') ? $('inputRevPrompt').value : '',
        }),
        applyDraft: (d) => {
          if (!d) return;
          if (typeof d.paperUrl === 'string' && $('inputPaperUrl')) $('inputPaperUrl').value = d.paperUrl;
          if (typeof d.title === 'string' && $('inputTitle')) $('inputTitle').value = d.title;
          if (typeof d.venue === 'string' && $('inputVenue')) $('inputVenue').value = d.venue;
          if (typeof d.notes === 'string' && $('inputNotes')) $('inputNotes').value = d.notes;
          if (typeof d.revPrompt === 'string' && $('inputRevPrompt')) $('inputRevPrompt').value = d.revPrompt;
          renderBlueprint(false);
        },
        onUserSwitch: () => {
          try { localStorage.removeItem(LS_SWR_CACHE); } catch (_) {}
          if (state.sse) { try { state.sse.close(); } catch (_) {} state.sse = null; }
          if ($('inputPaperUrl')) $('inputPaperUrl').value = '';
          if ($('inputTitle')) $('inputTitle').value = '';
          if ($('inputVenue')) $('inputVenue').value = '';
          if ($('inputNotes')) $('inputNotes').value = '';
          if ($('inputRevPrompt')) $('inputRevPrompt').value = '';
          state.projects = [];
          if (state.selectedItem?.type === 'project' && state.showcase.length) {
            state.selectedItem = { type: 'showcase', id: state.showcase[0].id };
          }
          renderBlueprint(false);
          renderGallery();
          renderViewer();
        },
        onActorChange: () => {
          refreshMe().then(() => refreshProjects()).then(() => connectSSE());
        },
      });
    }
    if (fromSandbox) {
      showToast('已同步版式沙盘参数，可直接输入论文链接编译海报');
    }
  }

  init().catch((err) => {
    console.error(err);
    showToast('初始化失败：' + err.message, 5000);
  });
})();

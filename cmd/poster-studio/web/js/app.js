(function () {
  'use strict';

  const LS_DEVICE_TOKEN = 'ps_device_token_v1';
  const LS_DEVICE_FP = 'ps_device_fp_v1';
  const LS_THEME = 'ps_theme_v1';

  const state = {
    me: null,
    deviceToken: localStorage.getItem(LS_DEVICE_TOKEN) || '',
    fpHash: '',
    worker: { online: false },
    showcase: [],
    projects: [],
    activeJobs: [],
    jobLogs: {},
    selectedItem: null, // { type: 'showcase'|'project', id: string, verNum?: number }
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
    zoomPct: 100,
    sse: null,
  };

  const $ = (id) => document.getElementById(id);

  function showToast(msg, ms = 3400) {
    const el = $('toast');
    el.textContent = msg;
    el.hidden = false;
    clearTimeout(showToast._t);
    showToast._t = setTimeout(() => { el.hidden = true; }, ms);
  }

  // ── Device Fingerprint (1-Machine-1-Account Backup Signal) ──
  async function computeDeviceFP() {
    const cached = localStorage.getItem(LS_DEVICE_FP);
    if (cached && /^[0-9a-f]{64}$/.test(cached)) {
      return cached;
    }
    const parts = [
      navigator.platform || '',
      String(navigator.hardwareConcurrency || ''),
      String(navigator.deviceMemory || ''),
      `${screen.width}x${screen.height}x${screen.colorDepth}`,
      Intl.DateTimeFormat().resolvedOptions().timeZone || '',
      navigator.language || '',
    ];
    try {
      const c = document.createElement('canvas');
      c.width = 180;
      c.height = 36;
      const ctx = c.getContext('2d');
      if (ctx) {
        ctx.textBaseline = 'top';
        ctx.font = '14px Arial';
        ctx.fillStyle = '#0f3460';
        ctx.fillText('PosterStudio-FP-2026', 4, 4);
        parts.push(c.toDataURL());
      }
    } catch (_) {}

    const raw = new TextEncoder().encode(parts.join('|'));
    if (window.crypto && window.crypto.subtle) {
      const buf = await window.crypto.subtle.digest('SHA-256', raw);
      const hex = Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('');
      localStorage.setItem(LS_DEVICE_FP, hex);
      return hex;
    }
    return '';
  }

  async function apiFetch(path, opts = {}) {
    const headers = Object.assign({}, opts.headers || {});
    if (state.deviceToken) headers['X-Device-Token'] = state.deviceToken;
    if (state.fpHash) headers['X-Device-FP'] = state.fpHash;
    if (opts.json !== undefined) {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.json);
    }
    const resp = await fetch(path, Object.assign({}, opts, { headers, credentials: 'same-origin' }));
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      const err = new Error(data.error || `请求失败 (${resp.status})`);
      err.status = resp.status;
      err.data = data;
      throw err;
    }
    return data;
  }

  // ── 3-Segment Theme Switcher (System / Light / Dark) ────────
  function initTheme() {
    let saved = localStorage.getItem(LS_THEME) || 'system';
    if (saved !== 'light' && saved !== 'dark' && saved !== 'system') {
      saved = 'system';
    }
    applyThemePref(saved);

    document.querySelectorAll('[data-theme-opt]').forEach((btn) => {
      btn.addEventListener('click', () => {
        applyThemePref(btn.getAttribute('data-theme-opt') || 'system');
      });
    });

    const mq = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
    if (mq && typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', () => {
        const curPref = localStorage.getItem(LS_THEME) || 'system';
        if (curPref === 'system') applyThemePref('system');
      });
    }
  }

  function applyThemePref(pref) {
    const sysDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    const resolved = pref === 'system' ? (sysDark ? 'dark' : 'light') : pref;
    document.documentElement.setAttribute('data-theme-pref', pref);
    document.documentElement.setAttribute('data-theme', resolved);
    localStorage.setItem(LS_THEME, pref);
    document.querySelectorAll('[data-theme-opt]').forEach((btn) => {
      const active = btn.getAttribute('data-theme-opt') === pref;
      btn.setAttribute('aria-checked', String(active));
    });
  }

  // ── Render Topbar, Credits & Worker Status ──────────────────
  function renderMe() {
    const me = state.me;
    if (!me) return;
    const frozenSuffix = me.frozenCredits > 0 ? ` (冻结 ${me.frozenCredits})` : '';
    $('creditsCount').textContent = `${me.credits}${frozenSuffix}`;
    $('availHint').textContent = `可用 ${me.credits} 积分`;

    if (me.loggedIn && me.user) {
      $('btnAuth').textContent = me.user.maskedEmail || me.user.email;
      $('btnAuth').className = 'ghost-btn';
      $('btnLogout').hidden = false;
    } else {
      $('btnAuth').textContent = me.deviceBoundEmail
        ? `登录 ${me.deviceBoundEmail}`
        : `邮箱注册领 +${me.pricing?.registerGiftCredits || 20} 积分`;
      $('btnAuth').className = 'primary-sm-btn';
      $('btnLogout').hidden = true;
    }

    const hint = $('deviceBoundHint');
    if (me.deviceBoundEmail) {
      hint.textContent = `当前设备已绑定邮箱 ${me.deviceBoundEmail}（每台设备仅限绑定一个账号）。`;
      hint.hidden = false;
    } else {
      hint.hidden = true;
    }
  }

  function renderWorker() {
    const w = state.worker || {};
    const badge = $('workerBadge');
    const txt = $('workerText');
    if (w.online) {
      badge.classList.add('online');
      txt.textContent = w.runningSlots > 0
        ? `算力节点在线 · 生成中 (${w.runningSlots}/${w.maxConcurrent || 3})`
        : '算力节点在线 · 空闲就绪';
    } else {
      badge.classList.remove('online');
      txt.textContent = '本地节点待机（提交后自动排队）';
    }
  }

  // ── Active Jobs & SSE Real-Time Progress ────────────────────
  function connectSSE() {
    if (state.sse) {
      try { state.sse.close(); } catch (_) {}
    }
    const qs = new URLSearchParams();
    if (state.deviceToken) qs.set('dt', state.deviceToken);
    if (state.fpHash) qs.set('fp', state.fpHash);
    const es = new EventSource(`./api/jobs/events?${qs.toString()}`);
    state.sse = es;

    es.addEventListener('snapshot', (e) => {
      const d = JSON.parse(e.data || '{}');
      state.activeJobs = (d.jobs || []).map((j) => {
        state.jobLogs[j.jobId] = j.logs || [];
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
      const idx = state.activeJobs.findIndex((x) => x.jobId === job.jobId);
      if (idx >= 0) state.activeJobs[idx] = Object.assign({}, state.activeJobs[idx], job);
      else state.activeJobs.unshift(job);
      renderActiveJobs();
    });

    es.addEventListener('job_log', (e) => {
      const d = JSON.parse(e.data || '{}');
      if (!d.jobId || !d.line) return;
      const arr = state.jobLogs[d.jobId] || (state.jobLogs[d.jobId] = []);
      arr.push(d.line);
      if (arr.length > 80) arr.shift();
      const box = document.querySelector(`[data-log-box="${d.jobId}"]`);
      if (box) {
        box.textContent = arr.slice(-8).join('\n');
        box.scrollTop = box.scrollHeight;
      }
    });

    es.addEventListener('job_finished', async (e) => {
      const d = JSON.parse(e.data || '{}');
      state.activeJobs = state.activeJobs.filter((x) => x.jobId !== d.jobId);
      delete state.jobLogs[d.jobId];
      renderActiveJobs();
      await Promise.all([refreshMe(), refreshProjects()]);
      if (d.status === 'succeeded' && d.projectId) {
        const verNum = d.version?.versionNum || 1;
        selectItem({ type: 'project', id: d.projectId, verNum });
        showToast(`海报 v${verNum} 生成完成！`);
      } else if (d.status === 'failed') {
        showToast(`生成失败（10 积分已自动退回）：${d.errorMsg || ''}`, 5000);
      } else if (d.status === 'canceled') {
        showToast('任务已取消，10 积分已全额退回');
      }
    });
  }

  function renderActiveJobs() {
    const wrap = $('activeJobsWrap');
    if (!state.activeJobs.length) {
      wrap.hidden = true;
      wrap.innerHTML = '';
      return;
    }
    wrap.hidden = false;
    wrap.innerHTML = state.activeJobs.map((j) => {
      const logs = (state.jobLogs[j.jobId] || []).slice(-8).join('\n');
      const pct = Math.max(5, Math.min(99, j.pct || 8));
      return `
        <div class="job-card">
          <div class="job-top">
            <div>
              <div class="job-title">${esc(j.projectTitle)} · v${j.versionNum}</div>
              <div class="job-stage">${esc(j.stage || '正在排队...')} (${pct}%)</div>
            </div>
            <button type="button" class="ghost-btn" data-cancel-job="${esc(j.jobId)}">取消并退分</button>
          </div>
          <div class="progress-track"><div class="progress-fill" style="width:${pct}%"></div></div>
          <pre class="job-logs" data-log-box="${esc(j.jobId)}">${esc(logs || '等待本机渲染节点响应...')}</pre>
        </div>
      `;
    }).join('');

    wrap.querySelectorAll('[data-cancel-job]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const jid = btn.getAttribute('data-cancel-job');
        btn.disabled = true;
        try {
          const res = await apiFetch(`./api/jobs/${encodeURIComponent(jid)}/cancel`, { method: 'POST' });
          if (res.me) { state.me = res.me; renderMe(); }
        } catch (err) {
          showToast(err.message);
          btn.disabled = false;
        }
      });
    });
  }

  // ── Viewer & Gallery ────────────────────────────────────────
  function withAuthQuery(url) {
    if (!url || !url.startsWith('./media/output/')) return url;
    const sep = url.includes('?') ? '&' : '?';
    return state.deviceToken ? `${url}${sep}dt=${encodeURIComponent(state.deviceToken)}` : url;
  }

  function selectItem(sel) {
    state.selectedItem = sel;
    renderViewer();
    renderGallery();
  }

  function renderViewer() {
    const sel = state.selectedItem;
    if (!sel) return;

    if (sel.type === 'showcase') {
      const item = state.showcase.find((s) => s.id === sel.id) || state.showcase[0];
      if (!item) return;
      $('viewerTitle').textContent = `${item.title}（内置示范样片）`;
      $('viewerSub').textContent = `${item.venue} · ${item.specLabel}`;
      $('viewerImg').src = item.previewUrl;
      $('linkDownloadPdf').href = item.pdfUrl;
      $('linkDownloadZip').href = item.sourceZipUrl;
      $('linkDownloadZip').hidden = !item.sourceZipUrl;
      $('viewerVerPills').hidden = true;
      $('btnReviseThis').hidden = false;
      $('btnReviseThis').onclick = () => switchToRevise(`showcase:${item.id}`, 1);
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
    $('viewerTitle').textContent = `${proj.title} · v${ver.versionNum}`;
    $('viewerSub').textContent = `${o.engine || 'tikzposter'} · ${(o.paperSize || 'a0').toUpperCase()} ${orientTxt} · ${o.columns || 3} 栏 · ${langTxt}`;
    $('viewerImg').src = withAuthQuery(ver.previewUrl);
    $('linkDownloadPdf').href = withAuthQuery(ver.pdfUrl) + (ver.pdfUrl.includes('?') ? '&dl=1' : '?dl=1');
    if (ver.sourceZipUrl) {
      $('linkDownloadZip').href = withAuthQuery(ver.sourceZipUrl) + '&dl=1';
      $('linkDownloadZip').hidden = false;
    } else {
      $('linkDownloadZip').hidden = true;
    }

    const pills = $('viewerVerPills');
    if (succeededVers.length > 1) {
      pills.hidden = false;
      pills.innerHTML = succeededVers.map((v) =>
        `<button type="button" class="ver-pill ${v.versionNum === ver.versionNum ? 'active' : ''}" data-ver="${v.versionNum}">v${v.versionNum}</button>`
      ).join('');
      pills.querySelectorAll('[data-ver]').forEach((b) => {
        b.addEventListener('click', () => {
          selectItem({ type: 'project', id: proj.id, verNum: Number(b.getAttribute('data-ver')) });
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
    for (const p of state.projects) {
      const okVers = (p.versions || []).filter((v) => v.status === 'succeeded');
      if (!okVers.length) continue;
      const latest = okVers[okVers.length - 1];
      const isAct = state.selectedItem?.type === 'project' && state.selectedItem?.id === p.id;
      cards.push(`
        <div class="poster-thumb ${isAct ? 'active' : ''}" data-kind="project" data-id="${esc(p.id)}" data-ver="${latest.versionNum}">
          <div class="thumb-img-box">
            <img src="${esc(withAuthQuery(latest.previewUrl))}" alt="${esc(p.title)}" loading="lazy">
            <span class="thumb-badge">我的海报 · v${latest.versionNum}</span>
          </div>
          <div class="thumb-info">
            <h4>${esc(p.title)}</h4>
            <p>${esc((latest.options?.engine || 'tikzposter') + ' · ' + (latest.options?.paperSize || 'A0').toUpperCase())}</p>
          </div>
        </div>
      `);
    }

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
          </div>
        </div>
      `);
    }

    const grid = $('posterGrid');
    grid.innerHTML = cards.join('');
    grid.querySelectorAll('.poster-thumb').forEach((el) => {
      el.addEventListener('click', () => {
        const kind = el.getAttribute('data-kind');
        const id = el.getAttribute('data-id');
        const ver = Number(el.getAttribute('data-ver') || 1);
        selectItem({ type: kind, id, verNum: ver });
      });
    });
  }

  function populateRevisionSelects(targetProjId, targetVerNum) {
    const okProjects = state.projects.filter((p) => (p.versions || []).some((v) => v.status === 'succeeded'));
    const showcaseItems = (state.showcase || []).map((s) => ({
      id: `showcase:${s.id}`,
      title: `[内置样片] ${s.title}`,
      isShowcase: true,
      versions: [{ versionNum: 1, status: 'succeeded' }],
    }));
    const allTargets = [...okProjects, ...showcaseItems];

    const emptyHint = $('reviseEmptyHint');
    const ctrls = $('reviseControls');
    const btn = $('btnSubmitRevise');
    if (!allTargets.length) {
      emptyHint.hidden = false;
      ctrls.hidden = true;
      btn.disabled = true;
      return;
    }
    emptyHint.hidden = true;
    ctrls.hidden = false;
    btn.disabled = false;

    const pSel = $('selectRevProject');
    pSel.innerHTML = allTargets.map((p) => `<option value="${esc(p.id)}">${esc(p.title)}</option>`).join('');
    if (targetProjId && allTargets.some((p) => p.id === targetProjId)) {
      pSel.value = targetProjId;
    }

    const updateVers = (preferVer) => {
      const p = allTargets.find((x) => x.id === pSel.value) || allTargets[0];
      const okVers = (p.versions || []).filter((v) => v.status === 'succeeded');
      const vSel = $('selectRevBaseVer');
      vSel.innerHTML = okVers.map((v) =>
        `<option value="${v.versionNum}">${p.isShowcase ? '内置样片基准版 (v1)' : `版本 v${v.versionNum}`}</option>`
      ).join('');
      if (preferVer && okVers.some((v) => v.versionNum === preferVer)) {
        vSel.value = String(preferVer);
      } else if (okVers.length) {
        vSel.value = String(okVers[okVers.length - 1].versionNum);
      }
    };
    pSel.onchange = () => updateVers();
    updateVers(targetVerNum);
  }

  function switchToRevise(projId, verNum) {
    $('tabModeCreate').classList.remove('active');
    $('tabModeRevise').classList.add('active');
    $('createForm').hidden = true;
    $('reviseForm').hidden = false;
    populateRevisionSelects(projId, verNum);
    const input = $('inputRevPrompt');
    input.scrollIntoView({ behavior: 'smooth', block: 'center' });
    input.focus();
    input.classList.remove('flash-focus');
    void input.offsetWidth;
    input.classList.add('flash-focus');
    showToast('已切换至微调模式，请在左侧输入修改意见后提交');
  }

  // ── Forms & Option Interactions ─────────────────────────────
  function bindOptionControls() {
    $('tabModeCreate').addEventListener('click', () => {
      $('tabModeCreate').classList.add('active');
      $('tabModeRevise').classList.remove('active');
      $('createForm').hidden = false;
      $('reviseForm').hidden = true;
    });
    $('tabModeRevise').addEventListener('click', () => {
      const targetId = state.selectedItem?.type === 'project'
        ? state.selectedItem.id
        : (state.selectedItem?.type === 'showcase' ? `showcase:${state.selectedItem.id}` : '');
      switchToRevise(targetId, state.selectedItem?.verNum || 1);
    });

    $('srcTabLink').addEventListener('click', () => {
      state.sourceMode = 'link';
      $('srcTabLink').classList.add('active');
      $('srcTabUpload').classList.remove('active');
      $('paneSourceLink').hidden = false;
      $('paneSourceUpload').hidden = true;
    });
    $('srcTabUpload').addEventListener('click', () => {
      state.sourceMode = 'upload';
      $('srcTabUpload').classList.add('active');
      $('srcTabLink').classList.remove('active');
      $('paneSourceUpload').hidden = false;
      $('paneSourceLink').hidden = true;
    });

    document.querySelectorAll('.quick-tag[data-arxiv]').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('inputPaperUrl').value = btn.getAttribute('data-arxiv');
        $('inputTitle').value = btn.getAttribute('data-title') || '';
      });
    });

    document.querySelectorAll('.rev-preset').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('inputRevPrompt').value = btn.getAttribute('data-text') || '';
      });
    });

    // Upload drag & drop
    const drop = $('uploadDrop');
    const fileIn = $('inputFile');
    const setFile = (f) => {
      if (!f) return;
      state.selectedFile = f;
      const mb = (f.size / (1024 * 1024)).toFixed(2);
      $('uploadLabel').textContent = `已选择：${f.name} (${mb} MB)`;
    };
    drop.addEventListener('click', () => fileIn.click());
    fileIn.addEventListener('change', () => setFile(fileIn.files[0]));
    drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('dragover'); });
    drop.addEventListener('dragleave', () => drop.classList.remove('dragover'));
    drop.addEventListener('drop', (e) => {
      e.preventDefault();
      drop.classList.remove('dragover');
      if (e.dataTransfer.files && e.dataTransfer.files[0]) setFile(e.dataTransfer.files[0]);
    });

    // Option card groups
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
        });
      });
    });

    // Submit Create
    $('createForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      if (state.me && !state.me.isAdmin && state.me.credits < 10) {
        if (!state.me.loggedIn) {
          showToast('当前体验积分不足 10 分，邮箱验证注册可再领 +20 积分！');
          $('authModal').hidden = false;
          return;
        }
        showToast('可用积分不足 10 分，无法提交新任务');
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
            throw new Error('请输入论文 arXiv 链接/编号或 PDF 链接');
          }
          res = await apiFetch('./api/projects', {
            method: 'POST',
            json: { title, paperUrl, options: opts },
          });
        }
        if (res.me) { state.me = res.me; renderMe(); }
        await refreshProjects();
        showToast('海报任务已入队（预冻结 10 积分），正在调配本机渲染节点...');
      } catch (err) {
        if (err.data?.code === 'INSUFFICIENT_CREDITS' && state.me && !state.me.loggedIn) {
          $('authModal').hidden = false;
        }
        showToast(err.message, 4500);
      } finally {
        btn.disabled = false;
      }
    });

    // Submit Revision
    $('reviseForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      if (state.me && !state.me.isAdmin && state.me.credits < 10) {
        if (!state.me.loggedIn) {
          showToast('当前体验积分不足 10 分，邮箱验证注册可再领 +20 积分！');
          $('authModal').hidden = false;
          return;
        }
        showToast('可用积分不足 10 分，无法提交微调任务');
        return;
      }
      const projId = $('selectRevProject').value;
      const baseVersionNum = Number($('selectRevBaseVer').value || 1);
      const userPrompt = $('inputRevPrompt').value.trim();
      if (!projId || !userPrompt) {
        showToast('请填写具体的修改意见');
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
        $('inputRevPrompt').value = '';
        await refreshProjects();
        showToast('微调任务已提交（预冻结 10 积分），正在编译新版本...');
      } catch (err) {
        if (err.data?.code === 'INSUFFICIENT_CREDITS' && state.me && !state.me.loggedIn) {
          $('authModal').hidden = false;
        }
        showToast(err.message, 4500);
      } finally {
        btn.disabled = false;
      }
    });
  }

  // ── Modals: Auth, Credits Ledger, Admin & Lightbox ──────────
  function bindModals() {
    document.querySelectorAll('[data-close]').forEach((btn) => {
      btn.addEventListener('click', () => {
        $(btn.getAttribute('data-close')).hidden = true;
      });
    });

    $('btnAuth').addEventListener('click', () => {
      if (state.me?.loggedIn) {
        openCreditsModal();
        return;
      }
      $('authNotice').hidden = true;
      $('authModal').hidden = false;
      $('authEmail').focus();
    });

    $('btnLogout').addEventListener('click', async () => {
      const res = await apiFetch('./api/auth/logout', { method: 'POST' });
      state.me = res.me;
      renderMe();
      await refreshProjects();
      showToast('已退出登录');
    });

    let cooldownTimer = null;
    $('btnSendCode').addEventListener('click', async () => {
      const email = $('authEmail').value.trim();
      const notice = $('authNotice');
      notice.hidden = true;
      const btn = $('btnSendCode');
      btn.disabled = true;
      try {
        const res = await apiFetch('./api/auth/send-code', {
          method: 'POST',
          json: { email },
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
      const email = $('authEmail').value.trim();
      const code = $('authCode').value.trim();
      const notice = $('authNotice');
      notice.hidden = true;
      const btn = $('btnVerifyCode');
      btn.disabled = true;
      try {
        const res = await apiFetch('./api/auth/verify-code', {
          method: 'POST',
          json: { email, code },
        });
        if (res.deviceToken) {
          state.deviceToken = res.deviceToken;
          localStorage.setItem(LS_DEVICE_TOKEN, res.deviceToken);
        }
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

    // Lightbox Zoom
    const applyZoom = (pct) => {
      state.zoomPct = Math.max(40, Math.min(260, pct));
      $('lightboxImg').style.width = `${state.zoomPct}%`;
      $('btnZoomReset').textContent = `${state.zoomPct}%`;
    };
    $('viewerImg').addEventListener('click', () => {
      $('lightboxImg').src = $('viewerImg').src;
      $('lightboxTitle').textContent = $('viewerTitle').textContent;
      applyZoom(100);
      $('lightbox').hidden = false;
    });
    $('btnZoomIn').addEventListener('click', () => applyZoom(state.zoomPct + 25));
    $('btnZoomOut').addEventListener('click', () => applyZoom(state.zoomPct - 25));
    $('btnZoomReset').addEventListener('click', () => applyZoom(100));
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
                <small style="color:var(--fg-2)">${esc(dt)} · 余额 ${e.balanceAfter}</small>
              </div>
              <span class="ledger-delta ${cls}">${sign}</span>
            </div>
          `;
        }).join('')
      : '<div style="color:var(--fg-2);font-size:12.5px">暂无积分流水记录</div>';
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

  function esc(s) {
    return String(s == null ? '' : s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  // ── Bootstrap ───────────────────────────────────────────────
  async function refreshMe() {
    const res = await apiFetch('./api/me');
    if (res.deviceToken) {
      state.deviceToken = res.deviceToken;
      localStorage.setItem(LS_DEVICE_TOKEN, res.deviceToken);
    }
    state.me = res.me;
    if (res.worker) state.worker = res.worker;
    renderMe();
    renderWorker();
  }

  async function refreshProjects() {
    const res = await apiFetch('./api/projects');
    state.projects = res.projects || [];
    populateRevisionSelects();
    renderGallery();
    if (state.selectedItem?.type === 'project') {
      renderViewer();
    }
  }

  async function init() {
    initTheme();
    bindOptionControls();
    bindModals();

    state.fpHash = await computeDeviceFP();
    await refreshMe();

    const sc = await apiFetch('./api/showcase');
    state.showcase = sc.showcase || [];
    await refreshProjects();

    // Default to user's newest completed poster if any, otherwise showcase
    const firstDone = state.projects.find((p) => (p.versions || []).some((v) => v.status === 'succeeded'));
    if (firstDone) {
      const okVers = firstDone.versions.filter((v) => v.status === 'succeeded');
      selectItem({ type: 'project', id: firstDone.id, verNum: okVers[okVers.length - 1].versionNum });
    } else if (state.showcase.length) {
      selectItem({ type: 'showcase', id: state.showcase[0].id });
    }

    connectSSE();
  }

  init().catch((err) => {
    console.error(err);
    showToast('初始化失败：' + err.message, 5000);
  });
})();

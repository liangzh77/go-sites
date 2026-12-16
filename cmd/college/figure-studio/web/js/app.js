(function () {
  "use strict";

  const SKILLS = window.FIGURE_SKILLS || [];
  const state = {
    me: null,
    workerOnline: false,
    workerCount: 0,
    projects: [],
    workMode: "create",   // "create" | "revise"
    selectedSkillId: SKILLS[0]?.id || "medical-illustration",
    aspectRatio: "4:3",
    labelLang: "en",
    wallMode: "showcase", // showcase | history | both
    reviseProjectId: "",
    reviseVersionNum: 0,
    deviceFP: "",
    deviceToken: localStorage.getItem("figure_device_token") || "",
    sse: null,
    cooldownTimer: null,
    imageModelInfo: null,
    imageModel: "",
  };

  const $ = (id) => document.getElementById(id);

  // ── 1. Stable Device Fingerprint (for 1-machine-1-account lock) ───────────
  async function computeDeviceFP() {
    try {
      const parts = [
        navigator.platform || "",
        navigator.hardwareConcurrency || "",
        navigator.language || "",
        Intl.DateTimeFormat().resolvedOptions().timeZone || "",
        `${screen.width}x${screen.height}x${screen.colorDepth}@${window.devicePixelRatio || 1}`,
      ];
      try {
        const c = document.createElement("canvas");
        const gl = c.getContext("webgl") || c.getContext("experimental-webgl");
        if (gl) {
          const dbg = gl.getExtension("WEBGL_debug_renderer_info");
          if (dbg) {
            parts.push(gl.getParameter(dbg.UNMASKED_VENDOR_WEBGL) || "");
            parts.push(gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) || "");
          }
        }
      } catch (_) {}
      const raw = parts.join("|");
      if (crypto && crypto.subtle) {
        const buf = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(raw));
        return Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, "0")).join("");
      }
      return raw.replace(/[^a-zA-Z0-9]/g, "").slice(0, 32);
    } catch (_) {
      return "";
    }
  }

  async function apiFetch(url, opts = {}) {
    const headers = Object.assign({}, opts.headers || {});
    if (state.deviceFP) headers["X-Device-FP"] = state.deviceFP;
    if (state.deviceToken) headers["X-Device-Token"] = state.deviceToken;
    const res = await fetch(url, Object.assign({ credentials: "same-origin" }, opts, { headers }));
    const data = await res.json().catch(() => ({}));
    if (data.deviceToken) {
      state.deviceToken = data.deviceToken;
      try { localStorage.setItem("figure_device_token", data.deviceToken); } catch (_) {}
    }
    return { ok: res.ok, status: res.status, data };
  }

  function toast(msg) {
    const el = document.createElement("div");
    el.className = "toast";
    el.textContent = msg;
    $("toast-region").appendChild(el);
    setTimeout(() => el.remove(), 3400);
  }

  function esc(s) {
    return String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }

  function skillById(id) {
    return SKILLS.find((s) => s.id === id) || SKILLS[0];
  }

  // ── 1.5 滑动胶囊指示器（Sliding Pill Indicator）─────────────────────────
  // 用选中按钮的 offsetLeft / offsetWidth 驱动绝对定位滑块，
  // 配合 CSS cubic-bezier(0.34, 1.35, 0.64, 1) 获得弹性滑行手感。
  const gliderUpdaters = [];
  function setupGlider(host, activeSel) {
    if (!host) return;
    const glider = document.createElement("span");
    glider.className = "seg-glider no-anim";
    glider.setAttribute("aria-hidden", "true");
    host.prepend(glider);
    gliderUpdaters.push(() => {
      const active = host.querySelector(activeSel);
      if (!active) { glider.style.opacity = "0"; return; }
      glider.style.opacity = "1";
      glider.style.left = `${active.offsetLeft}px`;
      glider.style.width = `${active.offsetWidth}px`;
    });
    // 首次定位不播放滑动动画，随后恢复过渡
    requestAnimationFrame(() => {
      refreshGliders();
      requestAnimationFrame(() => glider.classList.remove("no-anim"));
    });
  }
  function refreshGliders() {
    gliderUpdaters.forEach((u) => u());
  }

  // 柔和淡入上移（220ms）：移除再强制重排后重挂类名，保证重复触发
  function replaySwap(el) {
    if (!el) return;
    el.classList.remove("swap-anim");
    void el.offsetWidth;
    el.classList.add("swap-anim");
  }

  // 画廊卡片：鼠标跟随径向柔光（驱动 CSS 变量 --mx / --my）
  function attachCardGlow(card) {
    card.addEventListener("pointermove", (e) => {
      const r = card.getBoundingClientRect();
      card.style.setProperty("--mx", `${(e.clientX - r.left).toFixed(1)}px`);
      card.style.setProperty("--my", `${(e.clientY - r.top).toFixed(1)}px`);
    });
  }

  // 灯箱交互式放大镜：点击 1x ↔ 1.85x，放大态 transform-origin 跟随指针
  function attachLightboxZoom() {
    const box = $("lightbox-content").querySelector(".lightbox-img-box");
    const img = box ? box.querySelector("img") : null;
    if (!box || !img) return;
    box.classList.add("zoomable");
    const badge = document.createElement("span");
    badge.className = "zoom-badge";
    badge.textContent = "点击放大检视细节";
    box.appendChild(badge);
    const setOrigin = (e) => {
      const r = box.getBoundingClientRect();
      const x = Math.min(100, Math.max(0, ((e.clientX - r.left) / r.width) * 100));
      const y = Math.min(100, Math.max(0, ((e.clientY - r.top) / r.height) * 100));
      img.style.transformOrigin = `${x.toFixed(2)}% ${y.toFixed(2)}%`;
    };
    box.addEventListener("click", (e) => {
      if (e.target.closest("a, button")) return;
      setOrigin(e);
      const zoomed = box.classList.toggle("is-zoomed");
      badge.textContent = zoomed ? "点击还原" : "点击放大检视细节";
      badge.classList.toggle("is-on", zoomed);
    });
    box.addEventListener("pointermove", (e) => {
      if (!box.classList.contains("is-zoomed")) return;
      img.classList.add("no-anim"); // 平移跟手，不被缩放过渡拖慢
      setOrigin(e);
    });
    box.addEventListener("pointerleave", () => img.classList.remove("no-anim"));
  }

  // ── 2. Render Skill Select, Work Mode Switch & Dynamic Options ────────────
  function renderSkillSelect() {
    const sel = $("skill-select");
    const seedream = state.imageModelInfo?.backend === "seedream";
    sel.innerHTML = SKILLS.map((s) =>
      seedream && s.id === "biorender-mechanism" ? '<option value="biorender-mechanism">BioRender 风机制图（PNG）</option>' :
      `<option value="${esc(s.id)}">${esc(s.origName || s.id)} — ${esc(s.name)}（${esc(s.badge)}）</option>`
    ).join("");
    sel.value = state.selectedSkillId;

    const sk = skillById(state.selectedSkillId);
    $("skill-info-box").innerHTML = `
      <div><b>${esc(sk.origName || sk.id)}</b> · ${esc(sk.bestFor)}</div>
      <div style="color:var(--fg-2);margin-top:3px;">${seedream ? (sk.id === "biorender-mechanism" ? "Seedream 输出 PNG 图片，不含可编辑 SVG。" : "生成后请手动复核结构、引线位置和术语。") : esc(sk.accuracyMechanism)}</div>
    `;
  }

  function renderWorkMode() {
    const isRevise = state.workMode === "revise";
    $("mode-create-btn").setAttribute("aria-selected", String(!isRevise));
    $("mode-revise-btn").setAttribute("aria-selected", String(isRevise));
    $("create-mode-fields").hidden = isRevise;
    $("revise-mode-fields").hidden = !isRevise;

    if (isRevise) {
      $("prompt-step-label").textContent = "STEP 02 · 具体修改意见";
      $("prompt-step-hint").textContent = "只描述要改动的部分";
      $("user-prompt").placeholder = "写清需要微调的细节，例如：把内弹性膜画得更清晰、去掉右上角多余标签、将图中文字改为纯中文...";
      $("inspiration-chips").hidden = true;
      renderReviseSelectors();
    } else {
      $("prompt-step-label").textContent = "STEP 03 · 科研结构 / 机制描述";
      $("prompt-step-hint").textContent = "点击下方灵感可一键试填";
      $("user-prompt").placeholder = "例：小鼠肌性动脉三维横切剖面图，清晰呈现内膜单层内皮细胞、波浪状内弹性膜、环形平滑肌中膜、外膜胶原纤维，管腔内含红细胞与白细胞...";
      $("inspiration-chips").hidden = false;
      $("submit-label").textContent = "开始生成论文插画";
    }
    refreshGliders();
  }

  function renderReviseSelectors() {
    const eligible = (state.projects || []).filter((p) =>
      (p.versions || []).some((v) => v.status === "succeeded")
    );
    if (!eligible.length) {
      $("revise-selector-wrap").hidden = true;
      $("revise-empty-box").hidden = false;
      $("submit-label").textContent = "请先新建一版作品";
      const host = $("revise-mode-fields");
      if (host) host.dataset.reviseSig = "empty";
      return;
    }
    $("revise-selector-wrap").hidden = false;
    $("revise-empty-box").hidden = true;

    if (!eligible.some((p) => p.id === state.reviseProjectId)) {
      state.reviseProjectId = eligible[0].id;
    }
    const proj = eligible.find((p) => p.id === state.reviseProjectId) || eligible[0];
    const okVers = (proj.versions || []).filter((v) => v.status === "succeeded");
    if (!okVers.some((v) => v.versionNum === state.reviseVersionNum)) {
      state.reviseVersionNum = okVers[0].versionNum;
    }
    const sig = JSON.stringify([
      eligible.map((p) => [p.id, p.title, p.skillId, (p.versions || []).filter((v) => v.status === "succeeded").map((v) => [v.versionNum, v.userPrompt, v.thumbUrl])]),
      state.reviseProjectId,
      state.reviseVersionNum,
      proj.latestVersion,
    ]);
    const host = $("revise-mode-fields");
    if (host && host.dataset.reviseSig === sig) {
      $("submit-label").textContent = `基于 v${state.reviseVersionNum} 生成修订版 v${proj.latestVersion + 1}`;
      return;
    }
    if (host) host.dataset.reviseSig = sig;
    const projSel = $("revise-project-select");
    projSel.innerHTML = eligible.map((p) =>
      `<option value="${esc(p.id)}">${esc(p.title)}（${esc(skillById(p.skillId).origName || p.skillId)}）</option>`
    ).join("");
    projSel.value = state.reviseProjectId;

    const verSel = $("revise-version-select");
    verSel.innerHTML = okVers.map((v) =>
      `<option value="${v.versionNum}">v${v.versionNum} · ${esc((v.userPrompt || "").slice(0, 28))}</option>`
    ).join("");
    verSel.value = String(state.reviseVersionNum);

    const ver = okVers.find((v) => v.versionNum === state.reviseVersionNum) || okVers[0];
    const card = $("revise-preview-card");
    card.hidden = false;
    card.innerHTML = `
      ${ver.thumbUrl ? `<img src="${esc(ver.thumbUrl)}" alt="" />` : ""}
      <div style="min-width:0;">
        <div style="font-weight:700;font-size:12.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${esc(proj.title)} · v${ver.versionNum}</div>
        <div style="font-size:11.5px;color:var(--fg-2);margin-top:2px;">Skill：${esc(skillById(proj.skillId).origName || proj.skillId)}</div>
      </div>
    `;
    $("submit-label").textContent = `基于 v${ver.versionNum} 生成修订版 v${proj.latestVersion + 1}`;
  }

  function renderSkillOptions() {
    const box = $("skill-options-container");
    const id = state.selectedSkillId;
    if (id === "medical-illustration") {
      box.innerHTML = `
        <div class="opt-grid">
          <div>
            <label class="field-label">解剖切面视角</label>
            <select id="opt-viewPlane" class="select">
              <option value="三维斜切剖面">三维斜切剖面</option>
              <option value="横切面 (Transverse)">横切面 (Transverse)</option>
              <option value="纵切面 (Longitudinal)">纵切面 (Longitudinal)</option>
              <option value="局部超微结构放大">局部超微结构放大</option>
            </select>
          </div>
          <div>
            <label class="field-label">组织状态</label>
            <select id="opt-state" class="select">
              <option value="正常解剖结构">正常解剖结构</option>
              <option value="病理改变示意">病理改变示意</option>
              <option value="正常 vs 病变对照">正常 vs 病变对照</option>
            </select>
          </div>
        </div>`;
    } else if (id === "stem-illustration") {
      box.innerHTML = `
        <div class="opt-grid">
          <div>
            <label class="field-label">STEM 场景模板</label>
            <select id="opt-templateId" class="select">
              <option value="09-cross-section">09 · 截面/剖视图</option>
              <option value="03-cell-structure">03 · 细胞/解剖结构</option>
              <option value="01-signaling-pathway">01 · 信号通路/分子机制</option>
              <option value="13-multi-panel-figure">13 · 多子图对比 (A/B)</option>
              <option value="19-graphical-abstract">19 · 论文图文摘要</option>
              <option value="14-plasmid-map">14 · 质粒/分子结构</option>
            </select>
          </div>
          <div>
            <label class="field-label">视觉画风</label>
            <select id="opt-styleVariant" class="select">
              <option value="3d-render">3D 立体剖切渲染</option>
              <option value="textbook">医学教材自然风</option>
              <option value="academic">Nature 期刊线稿风</option>
              <option value="infographic">极简色块信息图</option>
            </select>
          </div>
        </div>`;
    } else if (id === "happy-figure-skill") {
      box.innerHTML = `
        <div style="display:flex;flex-direction:column;gap:8px;">
          <div>
            <label class="field-label">生物医学布局原型</label>
            <select id="opt-layoutType" class="select">
              <option value="Anatomical/Spatial Zoom">跨尺度缩放（器官→组织→细胞→分子）</option>
              <option value="Signaling Pathway">上下/左右级联信号通路</option>
              <option value="Comparative/Parallel Groups">对照组 vs 治疗组平行对比</option>
              <option value="Cyclic/Regulatory Loop">反馈调节 / 代谢循环</option>
            </select>
          </div>
          <div>
            <label class="field-label">可选：上传论文文档 (.pdf / .docx / .tex / .md)</label>
            <input id="opt-docFile" class="input" type="file" accept=".pdf,.docx,.tex,.md,.txt" />
          </div>
        </div>`;
    } else if (id === "biorender-mechanism") {
      box.innerHTML = `
        <div>
          <label class="field-label">机制图面板版式</label>
          <select id="opt-layoutType" class="select">
            <option value="3-panel mechanism flow">三面板分阶段机制流 (Panel A / B / C)</option>
            <option value="2-panel comparison">双面板机制对照 (Panel A / B)</option>
            <option value="single-panel graphical abstract">单面板 Graphical Abstract</option>
          </select>
        </div>`;
    } else {
      box.innerHTML = `
        <div style="display:flex;flex-direction:column;gap:8px;">
          <div>
            <label class="field-label">封面可编辑主标题（自动写入 .pptx 独立文字层）</label>
            <input id="opt-coverTitle" class="input" type="text" placeholder="例：TARGETED NANOCARRIERS IN VASCULATURE" />
          </div>
          <div>
            <label class="field-label">可编辑标注标签（逗号分隔，自动置入 .pptx 顶层）</label>
            <input id="opt-coverLabels" class="input" type="text" placeholder="例：Nanocarrier, Endothelium, Erythrocyte, Transmembrane Receptor" />
          </div>
        </div>`;
    }
  }

  function renderInspirations() {
    const sk = skillById(state.selectedSkillId);
    const wrap = $("inspiration-chips");
    wrap.innerHTML = (sk.inspirations || []).map((ins, idx) =>
      `<button type="button" class="chip-btn" data-idx="${idx}">💡 ${esc(ins.label)}</button>`
    ).join("");
    wrap.querySelectorAll(".chip-btn").forEach((btn) => {
      btn.onclick = () => {
        const ins = sk.inspirations[Number(btn.dataset.idx)];
        if (ins) $("user-prompt").value = ins.prompt;
        // 描述框青色光晕脉冲 + 被点中 chip 的确认回弹反馈
        const ta = $("user-prompt");
        ta.classList.remove("prompt-pulse");
        void ta.offsetWidth;
        ta.classList.add("prompt-pulse");
        ta.addEventListener("animationend", () => ta.classList.remove("prompt-pulse"), { once: true });
        btn.classList.remove("chip-confirm");
        void btn.offsetWidth;
        btn.classList.add("chip-confirm");
      };
    });
  }

  function setAspect(val) {
    state.aspectRatio = val;
    $("aspect-group").querySelectorAll(".seg-pill").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.aspect === val);
    });
    $("custom-aspect-row").hidden = val !== "custom";
  }

  function resolvedAspectRatio() {
    if (state.aspectRatio !== "custom") return state.aspectRatio;
    const w = Math.max(1, parseInt($("custom-aspect-w").value, 10) || 3);
    const h = Math.max(1, parseInt($("custom-aspect-h").value, 10) || 2);
    return `${w}:${h}`;
  }

  function setLang(val) {
    state.labelLang = val;
    $("lang-group").querySelectorAll(".seg-pill").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.lang === val);
    });
  }

  // ── 3. Render Topbar, Billing Bar, Showcase & History ─────────────────────
  function renderProfile() {
    const me = state.me;
    const hasHubBar = !!document.getElementById("college-account-bar");
    const cost = currentGenerationCost();
    const gift = (me && me.pricing && me.pricing.trialGiftCredits) || 300;
    const profileSig = JSON.stringify([
      state.workerOnline,
      state.workerCount,
      me ? {
        credits: me.credits,
        frozenCredits: me.frozenCredits,
        loggedIn: me.loggedIn,
        user: me.user,
        pricing: me.pricing,
        recentLedger: me.recentLedger,
      } : null,
      cost,
      gift,
      hasHubBar,
    ]);
    const profileHost = $("studio-shell");
    if (profileHost && profileHost.dataset.profileSig === profileSig) return;
    if (profileHost) profileHost.dataset.profileSig = profileSig;

    const pill = $("worker-pill");
    pill.classList.toggle("is-online", state.workerOnline);
    $("worker-pill-text").textContent = state.workerOnline ? `算力节点在线 (${state.workerCount})` : "算力节点离线（可排队）";

    if (!me) return;
    $("points-num").textContent = String(me.credits || 0);
    $("lp-balance").textContent = String(me.credits || 0);

    const frozenWrap = $("points-frozen-wrap");
    if (me.frozenCredits > 0) {
      frozenWrap.hidden = false;
      $("points-frozen-num").textContent = String(me.frozenCredits);
    } else {
      frozenWrap.hidden = true;
    }

    const costPill = document.querySelector(".bs-cost");
    if (costPill) costPill.textContent = `✦${cost}`;

    if (hasHubBar) {
      if ($("points-capsule")) $("points-capsule").hidden = true;
      $("open-auth-btn").hidden = true;
      $("user-mail-badge").hidden = true;
      $("btn-logout").hidden = true;
    } else if (me.loggedIn && me.user) {
      $("open-auth-btn").hidden = true;
      $("user-mail-badge").hidden = false;
      $("user-mail-badge").textContent = me.user.maskedEmail || me.user.email;
      $("btn-logout").hidden = false;
    } else {
      $("open-auth-btn").hidden = false;
      $("open-auth-btn").innerHTML = `登录 / 注册 <b>+${gift}</b>`;
      $("user-mail-badge").hidden = true;
      $("btn-logout").hidden = true;
    }

    // Billing bar
    const bar = $("billing-bar");
    if (!me.loggedIn) {
      bar.dataset.state = "insufficient";
      $("billing-text").innerHTML = `<b>需先登录统一科研账号</b> · 新用户注册立赠 <span class="n-credit">${gift}</span> 积分`;
      $("billing-sub").textContent = `${cost} 积分/张`;
    } else if (me.credits < cost) {
      bar.dataset.state = "insufficient";
      $("billing-text").innerHTML = `<b>积分不足（余 <span class="n-credit">${me.credits}</span>）</b> · <a href="#" id="billing-recharge-link" style="color:inherit;text-decoration:underline;">前往科研中心充值 / 订阅 →</a>`;
      $("billing-sub").textContent = `需 ✦${cost}`;
      const rLink = $("billing-recharge-link");
      if (rLink) {
        rLink.onclick = (ev) => {
          ev.preventDefault();
          if (window.CollegeAccountBar) {
            window.CollegeAccountBar.saveDraft();
            window.location.href = window.CollegeAccountBar.buildHubLink("/billing");
          } else {
            window.location.href = "/college/billing";
          }
        };
      }
    } else {
      bar.dataset.state = "ok";
      $("billing-text").innerHTML = `<b>一口价 <span class="n-credit">${cost}</span> 积分</b> · 失败或取消全额退回`;
      $("billing-sub").textContent = `当前余 ✦${me.credits}`;
    }

    // Ledger popover list
    const list = $("lp-list");
    const kindNames = {
      register_gift: "注册赠送",
      job_hold: "任务冻结",
      job_settle: "成品结算",
      job_refund: "失败退回",
      admin_adjust: "管理员调整",
    };
    const items = me.recentLedger || [];
    if (!items.length) {
      list.innerHTML = `<li style="padding:14px 0;text-align:center;color:var(--fg-2);font-size:12px;">暂无积分流水，新用户注册即可获赠 ${gift} 积分</li>`;
    } else {
      list.innerHTML = items.map((e) => {
        const sign = e.delta > 0 ? `+${e.delta}` : String(e.delta);
        const cls = e.delta > 0 ? "plus" : (e.delta < 0 ? "minus" : "");
        return `<li class="lp-item">
          <span class="mini-tag">${esc(kindNames[e.kind] || e.kind)}</span>
          <span style="color:var(--fg-1);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" title="${esc(e.note)}">${esc(e.note)}</span>
          <span class="lp-delta ${cls}">${sign}</span>
        </li>`;
      }).join("");
    }
  }

  function renderShowcaseWall() {
    const grid = $("showcase-grid");
    grid.innerHTML = SKILLS.map((s, i) => `
      <article class="fig-card" data-showcase="${s.id}">
        <div class="fig-thumb-wrap">
          <img src="${esc(s.showcaseThumb || s.showcaseImage)}" alt="${esc(s.showcaseTitle)}" loading="${i < 3 ? "eager" : "lazy"}" decoding="async" ${i < 3 ? 'fetchpriority="high"' : ""} />
          <span class="fig-tag-float">${esc(s.name)}</span>
          <span class="fig-score-float">${esc(s.showcaseScore)}</span>
        </div>
        <div class="fig-body">
          <h4 class="fig-title">${esc(s.showcaseTitle)}</h4>
          <p class="fig-desc">${esc(s.accuracyMechanism)}</p>
          <div class="fig-foot">
            <div class="badge-row"><span class="mini-tag">${esc(s.badge)}</span></div>
            <span class="fig-cta">查看准确性报告 →</span>
          </div>
        </div>
      </article>
    `).join("");

    grid.querySelectorAll(".fig-card").forEach((card, i) => {
      card.style.animationDelay = `${Math.min(i * 60, 420)}ms`; // 交错渐入
      attachCardGlow(card);
      card.onclick = () => openShowcaseLightbox(card.dataset.showcase);
    });
  }

  function generationError(message) {
    if (message?.includes("AccountOverdueError")) {
      return state.imageModelInfo?.selectable
        ? "火山方舟账号欠费，三个模型均暂停出图。工作台积分与方舟余额相互独立。"
        : "绘图服务的供应商账号欠费，请联系管理员。";
    }
    return message || "生成失败";
  }

  function currentGenerationCost() {
    return (window.CollegeAccountBar && window.CollegeAccountBar.getUnitPrice && window.CollegeAccountBar.getUnitPrice())
      || (state.me && state.me.pricing && state.me.pricing.creditsPerFigure)
      || 100;
  }

  function publicQASummary(qa) {
    const summary = (qa && qa.summary) || "";
    const label = qa && qa.model ? String(qa.model) : "";
    if (!summary || !label) return summary;
    const escaped = label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    return summary.replace(new RegExp("^已由\\s*" + escaped + "\\s*"), "已");
  }

  const histCards = new Map();

  function statusBadgeHTML(latest) {
    return latest.status === "succeeded"
      ? `<span class="mini-tag ok">v${latest.versionNum} 已完成</span>`
      : latest.status === "failed"
        ? `<span class="mini-tag fail">失败已退分</span>`
        : latest.status === "canceled"
          ? `<span class="mini-tag">已取消</span>`
          : `<span class="mini-tag">生成中 ${latest.pct || 5}%</span>`;
  }

  function updateActiveJobs(activeJobs) {
    const activeWrap = $("active-jobs-box");
    if (!activeJobs.length) {
      if (!activeWrap.hidden) activeWrap.hidden = true;
      if (activeWrap.innerHTML !== "") activeWrap.innerHTML = "";
      if (activeWrap.dataset.jobIds) delete activeWrap.dataset.jobIds;
      return;
    }
    activeWrap.hidden = false;
    const ids = activeJobs.map(({ ver }) => ver.jobId).join("\u0001");
    if (activeWrap.dataset.jobIds !== ids) {
      activeWrap.dataset.jobIds = ids;
      activeWrap.innerHTML = activeJobs.map(({ project, ver }) => `
        <div class="job-card" data-active-job="${esc(ver.jobId)}">
          <div class="job-card-head">
            <div>
              <strong>${esc(project.title)} (v${ver.versionNum})</strong>
              <span class="mini-tag" style="margin-left:6px;">${esc(skillById(ver.skillId).name)}</span>
            </div>
            <div style="display:flex;align-items:center;gap:8px;">
              <span class="job-stage"></span>
              <button type="button" class="btn btn-sm btn-danger" data-cancel-job="${esc(ver.jobId)}">取消并退分</button>
            </div>
          </div>
          <div class="progress-track"><div class="progress-fill"></div></div>
          <div class="job-logs"></div>
        </div>
      `).join("");
      activeWrap.querySelectorAll("[data-cancel-job]").forEach((btn) => {
        btn.onclick = async () => {
          const r = await apiFetch(`./api/jobs/${encodeURIComponent(btn.dataset.cancelJob)}/cancel`, { method: "POST" });
          if (r.ok) {
            toast("已取消任务，预留积分已退回");
            refreshAll();
          } else {
            toast(r.data.error || "取消失败");
          }
        };
      });
    }
    const cardByJob = new Map();
    activeWrap.querySelectorAll("[data-active-job]").forEach((el) => cardByJob.set(el.dataset.activeJob, el));
    for (const { ver } of activeJobs) {
      const card = cardByJob.get(ver.jobId);
      if (!card) continue;
      const stageEl = card.querySelector(".job-stage");
      const stageText = `${ver.stage || "排队中"} · ${ver.pct || 5}%`;
      if (stageEl.textContent !== stageText) stageEl.textContent = stageText;
      const width = `${Math.max(5, ver.pct || 5)}%`;
      const fill = card.querySelector(".progress-fill");
      if (fill.style.width !== width) fill.style.width = width;
      const logsEl = card.querySelector(".job-logs");
      const logsHtml = (ver.logs || []).slice(-4).map((l) => `<div>${esc(l)}</div>`).join("");
      if (logsEl._html !== logsHtml) {
        logsEl._html = logsHtml;
        logsEl.innerHTML = logsHtml;
      }
    }
  }

  function buildProjectCard(p, index) {
    const card = document.createElement("article");
    card.className = "fig-card";
    card.dataset.proj = p.id;
    card.style.animationDelay = `${Math.min(index * 60, 420)}ms`; // 仅新建卡片交错渐入
    card.innerHTML = `
      <div class="fig-thumb-wrap"></div>
      <div class="fig-body">
        <h4 class="fig-title"></h4>
        <p class="fig-desc"></p>
        <div class="fig-foot">
          <div class="badge-row"></div>
          <span class="fig-cta">查看详情 →</span>
        </div>
      </div>`;
    attachCardGlow(card);
    card.onclick = () => openProjectLightbox(card.dataset.proj);
    return card;
  }

  function updateProjectCard(card, p) {
    const latest = (p.versions && p.versions[0]) || {};
    const skillName = skillById(p.skillId).name;
    const emptyText = latest.status === "failed" ? generationError(latest.errorMsg) : latest.stage || "准备中";
    const thumbWrap = card.querySelector(".fig-thumb-wrap");
    const thumbSig = `${latest.thumbUrl || ""}\u0001${latest.thumbUrl ? "" : emptyText}\u0001${skillName}\u0001${p.title}`;
    if (thumbWrap._sig !== thumbSig) {
      thumbWrap._sig = thumbSig;
      const imgHtml = latest.thumbUrl
        ? `<img src="${esc(latest.thumbUrl)}" alt="${esc(p.title)}" loading="lazy" />`
        : `<div style="color:#475569;font-size:13px;line-height:1.7;padding:36px 18px 16px;text-align:center;overflow-wrap:anywhere;">${esc(emptyText)}</div>`;
      thumbWrap.innerHTML = `${imgHtml}<span class="fig-tag-float">${esc(skillName)}</span>`;
    }
    const titleEl = card.querySelector(".fig-title");
    if (titleEl.textContent !== p.title) titleEl.textContent = p.title;
    const descEl = card.querySelector(".fig-desc");
    const desc = latest.userPrompt || "";
    if (descEl.textContent !== desc) descEl.textContent = desc;
    const badgeRow = card.querySelector(".badge-row");
    const badgeHtml = `${statusBadgeHTML(latest)}${latest.svgUrl ? `<span class="mini-tag">SVG</span>` : ""}${latest.pptxUrl ? `<span class="mini-tag">PPTX</span>` : ""}`;
    if (badgeRow._sig !== badgeHtml) {
      badgeRow._sig = badgeHtml;
      badgeRow.innerHTML = badgeHtml;
    }
  }

  function renderHistoryAndActiveJobs() {
    const histGrid = $("history-grid");
    const activeJobs = [];
    const doneProjects = [];

    for (const p of state.projects) {
      const vers = p.versions || [];
      for (const v of vers) {
        if (v.status === "queued" || v.status === "running") {
          activeJobs.push({ project: p, ver: v });
        }
      }
      doneProjects.push(p);
    }

    const badge = $("hist-count-badge");
    const countText = String(doneProjects.length);
    if (badge.textContent !== countText) {
      badge.textContent = countText;
      refreshGliders(); // 历史计数角标宽度可能变化
    }

    updateActiveJobs(activeJobs);

    if (!doneProjects.length) {
      for (const el of histCards.values()) el.remove();
      histCards.clear();
      if (!histGrid.querySelector("[data-history-empty]")) {
        histGrid.innerHTML = `<div data-history-empty style="grid-column:1/-1;padding:36px;text-align:center;color:var(--fg-2);background:var(--bg-1);border:1px dashed var(--border);border-radius:14px;">
          还没有生成记录。请先在左侧选择 Skill 并提交科研绘图需求。
        </div>`;
      }
      return;
    }
    const emptyEl = histGrid.querySelector("[data-history-empty]");
    if (emptyEl) emptyEl.remove();

    const seen = new Set();
    const desired = [];
    doneProjects.forEach((p, index) => {
      seen.add(p.id);
      let card = histCards.get(p.id);
      if (!card || !card.isConnected) {
        card = buildProjectCard(p, index);
        histCards.set(p.id, card);
      }
      updateProjectCard(card, p);
      desired.push(card);
    });
    for (const [id, el] of histCards) {
      if (!seen.has(id)) {
        el.remove();
        histCards.delete(id);
      }
    }
    const current = Array.from(histGrid.children).filter((el) => el.classList.contains("fig-card"));
    const sameOrder = current.length === desired.length && current.every((el, i) => el === desired[i]);
    if (!sameOrder) {
      const frag = document.createDocumentFragment();
      desired.forEach((el) => frag.appendChild(el));
      histGrid.appendChild(frag);
    }
  }

  function applyWallMode() {
    document.querySelectorAll(".wall-tab").forEach((t) => {
      t.setAttribute("aria-selected", String(t.dataset.wall === state.wallMode));
    });
    $("showcase-wall-section").hidden = state.wallMode === "history";
    $("history-wall-section").hidden = state.wallMode === "showcase";
    refreshGliders();
  }

  // ── 4. Lightboxes ─────────────────────────────────────────────────────────
  function openShowcaseLightbox(skillId) {
    const s = skillById(skillId);
    const qa = s.showcaseQA || {};
    $("lightbox-content").innerHTML = `
      <div class="lightbox-grid">
        <div class="lightbox-img-box"><img src="${esc(s.showcaseImage)}" alt="${esc(s.showcaseTitle)}" /></div>
        <div>
          <span class="mini-tag ok">${esc(s.name)} · 实测评分 ${esc(qa.score || s.showcaseScore)}</span>
          <h2 style="margin:8px 0 6px;font-size:18px;">${esc(s.showcaseTitle)}</h2>
          <p style="margin:0 0 10px;font-size:13px;color:var(--fg-1);">${esc(qa.summary || s.accuracyMechanism)}</p>
          <div class="qa-box">
            <strong>准确性保障机制与核查记录</strong>
            <ul>${(qa.checks || []).map((c) => `<li>${esc(c)}</li>`).join("")}</ul>
            ${(qa.caveats || []).length ? `<div style="margin-top:8px;color:var(--accent);"><b>提示：</b>${esc(qa.caveats.join("；"))}</div>` : ""}
          </div>
          <div style="display:flex;flex-wrap:wrap;gap:8px;margin-top:14px;">
            <button type="button" id="lb-use-skill" class="btn btn-primary">用此 Skill 同款开画 →</button>
            ${s.showcaseSVG ? `<a class="btn" href="${esc(s.showcaseSVG)}" download>下载原生矢量 .svg</a>` : ""}
          </div>
        </div>
      </div>`;
    $("lightbox-overlay").hidden = false;
    attachLightboxZoom();
    $("lb-use-skill").onclick = () => {
      $("lightbox-overlay").hidden = true;
      state.workMode = "create";
      state.selectedSkillId = s.id;
      setAspect(s.defaultAspect || "16:9");
      renderSkillSelect();
      renderSkillOptions();
      renderInspirations();
      renderWorkMode();
      replaySwap($("skill-info-box"));
      replaySwap($("skill-options-container"));
      replaySwap($("create-mode-fields"));
      if (s.inspirations && s.inspirations[0]) {
        $("user-prompt").value = s.inspirations[0].prompt;
      }
      toast(`已切换到「${s.origName || s.name}」并填入示范描述`);
    };
  }

  function openProjectLightbox(projectId) {
    const p = state.projects.find((x) => x.id === projectId);
    if (!p || !p.versions || !p.versions.length) return;
    let activeVer = p.versions[0];

    const render = () => {
      let qa = null;
      if (activeVer.qaReport) {
        qa = typeof activeVer.qaReport === "string" ? JSON.parse(activeVer.qaReport) : activeVer.qaReport;
      }
      $("lightbox-content").innerHTML = `
        <div class="lightbox-grid">
          <div class="lightbox-img-box">
            ${activeVer.mainImageUrl ? `<img src="${esc(activeVer.mainImageUrl)}" alt="${esc(p.title)}" />` : `<div style="padding:40px;text-align:center;color:var(--fg-2);">${esc(activeVer.status === "failed" ? generationError(activeVer.errorMsg) : activeVer.stage)}</div>`}
          </div>
          <div>
            <div style="display:flex;gap:6px;flex-wrap:wrap;margin-bottom:8px;">
              ${p.versions.map((v) => `<button type="button" class="btn btn-sm ${v.versionNum === activeVer.versionNum ? "btn-primary" : ""}" data-ver="${v.versionNum}">v${v.versionNum} (${esc(v.status)})</button>`).join("")}
            </div>
            <h2 style="margin:4px 0 6px;font-size:18px;">${esc(p.title)}</h2>
            <p style="margin:0 0 10px;font-size:12.5px;color:var(--fg-2);">${esc(activeVer.userPrompt)}</p>
            ${qa ? `<div class="qa-box">
              <strong>${qa.model ? "生成记录与复核建议" : "准确性自检报告"} ${qa.score ? `(${esc(qa.score)})` : ""}</strong>
              <p style="margin:4px 0;">${esc(publicQASummary(qa))}</p>
              <ul>${(qa.checks || []).map((c) => `<li>${esc(c)}</li>`).join("")}</ul>
              ${(qa.caveats || []).length ? `<div style="margin-top:6px;color:var(--accent);"><b>复核建议：</b>${esc(qa.caveats.join("；"))}</div>` : ""}
            </div>` : ""}
            ${activeVer.compiledPrompt ? `<details style="margin:8px 0;"><summary style="cursor:pointer;font-size:12.5px;font-weight:600;">查看编译后的科研绘图 Prompt</summary><pre class="prompt-pre">${esc(activeVer.compiledPrompt)}</pre></details>` : ""}
            <div style="display:flex;flex-wrap:wrap;gap:8px;margin-top:14px;">
              ${activeVer.mainImageUrl ? `<a class="btn btn-primary" href="${esc(activeVer.mainImageUrl)}?download=1" download>下载高清原图</a>` : ""}
              ${activeVer.svgUrl ? `<a class="btn" href="${esc(activeVer.svgUrl)}?download=1" download>下载可编辑 .svg</a>` : ""}
              ${activeVer.pptxUrl ? `<a class="btn" href="${esc(activeVer.pptxUrl)}?download=1" download>下载分层 .pptx</a>` : ""}
              ${activeVer.status === "succeeded" ? `<button type="button" id="lb-revise-btn" class="btn">基于 v${activeVer.versionNum} 继续微调 (✦${currentGenerationCost()})</button>` : ""}
            </div>
          </div>
        </div>`;

      $("lightbox-content").querySelectorAll("[data-ver]").forEach((b) => {
        b.onclick = () => {
          activeVer = p.versions.find((v) => v.versionNum === Number(b.dataset.ver)) || activeVer;
          render();
        };
      });
      const revBtn = $("lb-revise-btn");
      if (revBtn) {
        revBtn.onclick = () => {
          $("lightbox-overlay").hidden = true;
          enterReviseMode(p, activeVer);
        };
      }
      attachLightboxZoom();
    };

    render();
    $("lightbox-overlay").hidden = false;
  }

  function enterReviseMode(proj, ver) {
    state.workMode = "revise";
    state.reviseProjectId = proj.id;
    state.reviseVersionNum = ver.versionNum;
    $("user-prompt").value = "";
    renderWorkMode();
    $("user-prompt").focus();
  }

  // ── 4.5 Image Model Picker (local debug only) ─────────────────────────────
  function renderImageModelDesc() {
    const info = state.imageModelInfo || {};
    const m = (info.models || []).find((x) => x.key === state.imageModel);
    const el = $("image-model-desc");
    if (!el) return;
    el.textContent = m ? `将调用方舟 ${m.id}。每次生成都会消耗真实 API 额度，作品中会标注模型。` : "";
  }

  async function loadImageModels() {
    try {
      const r = await apiFetch("./api/image-models");
      if (!r.ok) return;
      const d = r.data || {};
      state.imageModelInfo = d;
      renderSkillSelect();
      state.imageModel = d.default || "";
      const block = $("image-model-block");
      const sel = $("image-model-select");
      if (!block || !sel) return;
      if (d.selectable && Array.isArray(d.models) && d.models.length > 0) {
        sel.innerHTML = d.models
          .map((m) => `<option value="${esc(m.key)}">${esc(m.label)}${m.note ? " · " + esc(m.note) : ""}</option>`)
          .join("");
        sel.value = d.default || d.models[0].key;
        state.imageModel = sel.value;
        sel.onchange = () => {
          state.imageModel = sel.value;
          renderImageModelDesc();
        };
        block.hidden = false;
        renderImageModelDesc();
      } else {
        block.hidden = true;
      }
    } catch (_) {}
  }

  // ── 5. Submit Job ─────────────────────────────────────────────────────────
  async function handleSubmit() {
    if (!state.me || !state.me.loggedIn) {
      if (window.CollegeAccountBar) {
        window.CollegeAccountBar.saveDraft();
        window.CollegeAccountBar.openLogin("请先登录统一科研账号（新用户注册立赠 300 积分），登录后自动保留您填写的绘图描述");
      } else {
        openAuthModal();
      }
      return;
    }
    const cost = currentGenerationCost();
    if (state.me.credits < cost) {
      if (window.CollegeAccountBar) {
        window.CollegeAccountBar.saveDraft();
        toast(`可用积分不足（需 ${cost} 积分），正在前往科研中心充值...`);
        setTimeout(() => { window.location.href = window.CollegeAccountBar.buildHubLink("/billing"); }, 700);
      } else {
        toast(`当前积分不足（需 ${cost} 积分）`);
      }
      return;
    }
    const promptText = $("user-prompt").value.trim();
    const docInput = $("opt-docFile");
    const hasDoc = state.workMode === "create" && docInput && docInput.files && docInput.files.length > 0;

    if (state.workMode === "revise") {
      if (!state.reviseProjectId) {
        toast("暂无可微调的历史作品，请先切换到「新建生图」生成第一版");
        return;
      }
      if (!promptText) {
        toast("请填写具体的修改意见");
        return;
      }
    } else if (!promptText && !hasDoc) {
      toast("请填写科研插画结构描述或点击下方灵感标签试填");
      return;
    }

    const params = {
      aspectRatio: resolvedAspectRatio(),
      labelLang: state.labelLang,
      viewPlane: $("opt-viewPlane")?.value || "",
      state: $("opt-state")?.value || "",
      templateId: $("opt-templateId")?.value || "",
      styleVariant: $("opt-styleVariant")?.value || "",
      layoutType: $("opt-layoutType")?.value || "",
      coverTitle: $("opt-coverTitle")?.value?.trim() || "",
      labels: ($("opt-coverLabels")?.value || "").split(/[,，]/).map((s) => s.trim()).filter(Boolean),
      imageModel: state.imageModel || "",
    };

    $("submit-btn").disabled = true;
    try {
      let resp;
      if (state.workMode === "revise") {
        resp = await apiFetch(`./api/projects/${encodeURIComponent(state.reviseProjectId)}/revise`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            baseVersionNum: state.reviseVersionNum,
            userPrompt: promptText,
            params,
            imageModel: state.imageModel || "",
          }),
        });
      } else if (hasDoc) {
        const fd = new FormData();
        fd.append("skillId", state.selectedSkillId);
        fd.append("userPrompt", promptText);
        fd.append("params", JSON.stringify(params));
        if (state.imageModel) fd.append("imageModel", state.imageModel);
        fd.append("document", docInput.files[0]);
        resp = await apiFetch("./api/projects", { method: "POST", body: fd });
      } else {
        resp = await apiFetch("./api/projects", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            skillId: state.selectedSkillId,
            userPrompt: promptText,
            params,
            imageModel: state.imageModel || "",
          }),
        });
      }

      if (!resp.ok) {
        if (resp.data.code === "AUTH_REQUIRED") {
          if (window.CollegeAccountBar) {
            window.CollegeAccountBar.saveDraft();
            window.CollegeAccountBar.openLogin("请先登录统一科研账号后提交绘图任务");
          } else {
            openAuthModal();
          }
        } else if (resp.data.code === "INSUFFICIENT_CREDITS" && window.CollegeAccountBar) {
          window.CollegeAccountBar.saveDraft();
        }
        toast(resp.data.error || "提交失败");
        return;
      }
      if (resp.data.credits && window.CollegeAccountBar) {
        window.CollegeAccountBar.updateBalance(resp.data.credits);
      }
      toast(`任务已提交（已预冻结 ${cost} 积分），开始绘图...`);
      state.wallMode = "history";
      applyWallMode();
      await refreshAll();
      if (window.CollegeAccountBar) window.CollegeAccountBar.refresh();
    } finally {
      $("submit-btn").disabled = false;
    }
  }

  // ── 6. Auth Modal (Delegates to Unified CollegeAccountBar) ────────────────
  function openAuthModal(hintMsg) {
    if (window.CollegeAccountBar && document.getElementById("college-account-bar")) {
      window.CollegeAccountBar.saveDraft();
      window.CollegeAccountBar.openLogin(hintMsg || "");
      return;
    }
    $("auth-error").hidden = true;
    $("auth-dev-code").hidden = true;
    $("auth-overlay").hidden = false;
    $("auth-email").focus();
  }

  async function sendEmailCode() {
    const email = $("auth-email").value.trim();
    if (!email) { toast("请输入邮箱地址"); return; }
    $("auth-error").hidden = true;
    $("btn-send-code").disabled = true;
    const r = await apiFetch("./api/auth/send-code", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email }),
    });
    if (!r.ok) {
      $("btn-send-code").disabled = false;
      $("auth-error").textContent = r.data.error || "发送验证码失败";
      $("auth-error").hidden = false;
      return;
    }
    toast("验证码已发送至邮箱，请查收（10 分钟内有效）");
    if (r.data.devCode) {
      $("auth-dev-code").textContent = `本地开发态免 SMTP 验证码：${r.data.devCode}`;
      $("auth-dev-code").hidden = false;
      $("auth-code").value = r.data.devCode;
    }
    let sec = r.data.cooldownSec || 60;
    clearInterval(state.cooldownTimer);
    state.cooldownTimer = setInterval(() => {
      sec--;
      if (sec <= 0) {
        clearInterval(state.cooldownTimer);
        $("btn-send-code").disabled = false;
        $("btn-send-code").textContent = "重新发送";
      } else {
        $("btn-send-code").textContent = `${sec}s`;
      }
    }, 1000);
  }

  async function verifyEmailCode() {
    const email = $("auth-email").value.trim();
    const code = $("auth-code").value.trim();
    $("auth-error").hidden = true;
    const r = await apiFetch("./api/auth/verify-code", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, code }),
    });
    if (!r.ok) {
      $("auth-error").textContent = r.data.error || "验证失败";
      $("auth-error").hidden = false;
      return;
    }
    $("auth-overlay").hidden = true;
    if (r.data.bonusGranted > 0) {
      toast(`注册成功！已获赠 ✦${r.data.bonusGranted} 积分（可生成 5 张论文插画）`);
    } else {
      toast("登录成功");
    }
    await refreshAll();
    connectSSE();
  }

  // ── 7. Admin Portal ───────────────────────────────────────────────────────
  async function loadAdminPortal() {
    const r = await apiFetch("./api/admin/overview");
    if (!r.ok) {
      $("admin-gate-overlay").hidden = false;
      return;
    }
    $("studio-topbar").hidden = true;
    $("studio-shell").hidden = true;
    $("open-admin-btn").hidden = true;
    $("admin-portal").hidden = false;

    const ov = r.data.overview;
    $("admin-stats").innerHTML = `
      <div class="stat-card"><small>注册科研用户</small><strong>${ov.totalUsers}</strong></div>
      <div class="stat-card"><small>识别设备总数</small><strong>${ov.totalDevices}</strong></div>
      <div class="stat-card"><small>累计生图 / 成功</small><strong>${ov.totalJobs} / ${ov.succeededJobs}</strong></div>
      <div class="stat-card"><small>本机算力节点</small><strong style="color:${r.data.workerOnline ? "var(--ok)" : "var(--danger)"}">${r.data.workerOnline ? "在线" : "离线"}</strong></div>
    `;
    $("admin-users-tbody").innerHTML = (ov.users || []).map((u) => `
      <tr>
        <td>${esc(u.email)}</td>
        <td style="font-family:var(--font-mono)">✦${u.credits} / ❄${u.frozenCredits}</td>
        <td style="font-family:var(--font-mono)">✦${u.totalSpentCredits} / ${u.totalGeneratedCount} 张</td>
        <td style="font-family:var(--font-mono)">${esc(u.boundDeviceId || "未绑定")}</td>
        <td>${esc(u.registerIp || "-")}</td>
        <td>
          <button type="button" class="btn btn-sm" data-adj="${u.id}" data-delta="50">+50 积分</button>
          <button type="button" class="btn btn-sm" data-adj="${u.id}" data-delta="-10">-10</button>
        </td>
      </tr>
    `).join("") || `<tr><td colspan="6" style="text-align:center;color:var(--fg-2)">暂无注册用户</td></tr>`;

    $("admin-devices-tbody").innerHTML = (ov.devices || []).map((d) => `
      <tr>
        <td style="font-family:var(--font-mono)">${esc(d.id)}</td>
        <td style="font-family:var(--font-mono)">${esc(d.fpHashPrefix || "-")}</td>
        <td>${esc(d.firstIp)} / ${esc(d.lastIp)}</td>
        <td>${esc(d.boundUserEmail || "未绑定")}</td>
        <td>${d.boundUserId ? `<button type="button" class="btn btn-sm btn-danger" data-unbind="${d.id}">解除绑定</button>` : "-"}</td>
      </tr>
    `).join("") || `<tr><td colspan="5" style="text-align:center;color:var(--fg-2)">暂无设备</td></tr>`;

    $("admin-users-tbody").querySelectorAll("[data-adj]").forEach((btn) => {
      btn.onclick = async () => {
        const res = await apiFetch(`./api/admin/users/${encodeURIComponent(btn.dataset.adj)}/credits`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ delta: Number(btn.dataset.delta), note: "管理员后台手动调整" }),
        });
        if (res.ok) { toast("积分已更新"); loadAdminPortal(); }
      };
    });
    $("admin-devices-tbody").querySelectorAll("[data-unbind]").forEach((btn) => {
      btn.onclick = async () => {
        const res = await apiFetch(`./api/admin/devices/${encodeURIComponent(btn.dataset.unbind)}/unbind`, { method: "POST" });
        if (res.ok) { toast("已解除该设备绑定"); loadAdminPortal(); }
      };
    });
  }

  // ── 8. SSE & Data Refresh ─────────────────────────────────────────────────
  function connectSSE() {
    if (state.sse) { state.sse.close(); state.sse = null; }
    if (!state.me || !state.me.loggedIn) return;
    const es = new EventSource("./api/events");
    es.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.type === "job_complete") {
          toast("科研插画生成完成，请复核标注和结构");
          refreshAll();
          if (window.CollegeAccountBar) window.CollegeAccountBar.refresh();
        } else if (msg.type === "job_failed") {
          toast(generationError(msg.payload?.errorMsg));
          refreshAll();
          if (window.CollegeAccountBar) window.CollegeAccountBar.refresh();
        } else if (msg.type === "job_progress") {
          applyJobProgress(msg.payload || {});
        } else if (msg.type === "job_canceled") {
          refreshProjects();
          if (window.CollegeAccountBar) window.CollegeAccountBar.refresh();
        }
      } catch (_) {}
    };
    state.sse = es;
  }

  function applyJobProgress(p) {
    let found = false;
    for (const proj of state.projects) {
      for (const v of proj.versions || []) {
        if (v.jobId !== p.jobId) continue;
        found = true;
        if (p.status) v.status = p.status;
        if (p.stage) v.stage = p.stage;
        const prevPct = Number(v.pct) || 0;
        if (typeof p.pct === "number") v.pct = Math.max(prevPct, Math.min(99, p.pct));
        if (Array.isArray(p.lines) && p.lines.length) {
          const logs = Array.isArray(v.logs) ? v.logs.slice() : [];
          for (const line of p.lines) {
            const text = String(line || "").trim();
            if (text) logs.push(text);
          }
          v.logs = logs.slice(-80);
        }
        break;
      }
      if (found) break;
    }
    if (!found) {
      refreshProjects();
      return;
    }
    renderHistoryAndActiveJobs();
    saveSWRCache();
  }

  const SWR_CACHE_KEY = "figure_studio_swr_v1";

  function hydrateFromCache() {
    try {
      const raw = localStorage.getItem(SWR_CACHE_KEY);
      if (!raw) return;
      const c = JSON.parse(raw);
      if (!c || Date.now() - (c.ts || 0) > 24 * 3600 * 1000) return;
      if (c.me) {
        state.me = c.me;
        state.workerOnline = Boolean(c.workerOnline);
        state.workerCount = c.workerCount || 0;
        renderProfile();
      }
      if (Array.isArray(c.projects)) {
        state.projects = c.projects;
        renderHistoryAndActiveJobs();
      }
    } catch (_) {}
  }

  function saveSWRCache() {
    try {
      localStorage.setItem(SWR_CACHE_KEY, JSON.stringify({
        ts: Date.now(),
        me: state.me,
        workerOnline: state.workerOnline,
        workerCount: state.workerCount,
        projects: state.projects,
      }));
    } catch (_) {}
  }

  function applyProjects(nextProjects) {
    if (JSON.stringify(nextProjects) === JSON.stringify(state.projects)) return;
    state.projects = nextProjects;
    renderHistoryAndActiveJobs();
    if (state.workMode === "revise") renderReviseSelectors();
    saveSWRCache();
  }

  async function refreshProjects() {
    const r = await apiFetch("./api/projects");
    if (r.ok) applyProjects(r.data.projects || []);
  }

  async function refreshAll() {
    const r = await apiFetch("./api/me");
    if (r.ok) {
      state.me = r.data.me;
      state.workerOnline = Boolean(r.data.workerOnline);
      state.workerCount = r.data.workerCount || 0;
      renderProfile();
      saveSWRCache();
    }
    await refreshProjects();
  }

  // ── 9. Wire Events & Boot ─────────────────────────────────────────────────
  function wireUI() {
    // 三处滑动胶囊指示器：画廊切换 / 主题三段 / 创作模式
    setupGlider(document.querySelector(".wall-tabs"), '.wall-tab[aria-selected="true"]');
    setupGlider($("theme-switcher"), '.theme-seg-opt[aria-checked="true"]');
    setupGlider(document.querySelector(".mode-switch"), '.mode-btn[aria-selected="true"]');
    window.addEventListener("resize", refreshGliders);

    document.querySelectorAll(".wall-tab").forEach((t) => {
      t.onclick = () => { state.wallMode = t.dataset.wall; applyWallMode(); };
    });
    document.querySelectorAll(".mode-btn").forEach((b) => {
      b.onclick = () => {
        state.workMode = b.dataset.mode;
        renderWorkMode();
        replaySwap($("create-mode-fields"));
        replaySwap($("revise-mode-fields"));
      };
    });
    $("skill-select").onchange = (e) => {
      state.selectedSkillId = e.target.value;
      const sk = skillById(state.selectedSkillId);
      if (sk && sk.defaultAspect) setAspect(sk.defaultAspect);
      renderSkillSelect();
      renderSkillOptions();
      renderInspirations();
      replaySwap($("skill-info-box"));
      replaySwap($("skill-options-container"));
    };
    $("revise-project-select").onchange = (e) => {
      state.reviseProjectId = e.target.value;
      state.reviseVersionNum = 0;
      renderReviseSelectors();
    };
    $("revise-version-select").onchange = (e) => {
      state.reviseVersionNum = Number(e.target.value);
      renderReviseSelectors();
    };
    $("aspect-group").querySelectorAll(".seg-pill").forEach((b) => {
      b.onclick = () => setAspect(b.dataset.aspect);
    });
    $("lang-group").querySelectorAll(".seg-pill").forEach((b) => {
      b.onclick = () => setLang(b.dataset.lang);
    });
    $("submit-btn").onclick = handleSubmit;
    $("open-auth-btn").onclick = openAuthModal;
    $("btn-send-code").onclick = sendEmailCode;
    $("btn-verify-code").onclick = verifyEmailCode;

    $("points-balance-btn").onclick = () => {
      const pop = $("ledger-popover");
      const rect = $("points-capsule").getBoundingClientRect();
      pop.style.top = `${rect.bottom + 8}px`;
      pop.style.right = `${Math.max(12, window.innerWidth - rect.right)}px`;
      pop.hidden = !pop.hidden;
    };
    $("lp-close").onclick = () => { $("ledger-popover").hidden = true; };
    $("btn-logout").onclick = async () => {
      await apiFetch("./api/auth/logout", { method: "POST" });
      $("ledger-popover").hidden = true;
      if (state.sse) { state.sse.close(); state.sse = null; }
      toast("已退出登录");
      refreshAll();
    };

    function applyTheme(pref) {
      localStorage.setItem("figure_studio_theme", pref);
      const sysDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
      document.documentElement.dataset.themePref = pref;
      document.documentElement.dataset.resolvedTheme = pref === "system" ? (sysDark ? "dark" : "light") : pref;
      $("theme-switcher").querySelectorAll(".theme-seg-opt").forEach((b) => {
        b.setAttribute("aria-checked", String(b.dataset.theme === pref));
      });
      refreshGliders();
    }
    applyTheme(document.documentElement.dataset.themePref || "system");
    $("theme-switcher").querySelectorAll(".theme-seg-opt").forEach((b) => {
      b.onclick = () => applyTheme(b.dataset.theme);
    });
    window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
      if ((document.documentElement.dataset.themePref || "system") === "system") {
        applyTheme("system");
      }
    });

    $("open-admin-btn").onclick = loadAdminPortal;
    $("btn-admin-back").onclick = () => {
      $("admin-portal").hidden = true;
      $("studio-topbar").hidden = false;
      $("studio-shell").hidden = false;
      $("open-admin-btn").hidden = false;
      refreshAll();
    };
    $("btn-admin-refresh").onclick = loadAdminPortal;
    $("btn-admin-login").onclick = async () => {
      $("admin-gate-err").hidden = true;
      const r = await apiFetch("./api/admin/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ password: $("admin-password-input").value }),
      });
      if (!r.ok) {
        $("admin-gate-err").textContent = r.data.error || "密码错误";
        $("admin-gate-err").hidden = false;
        return;
      }
      $("admin-gate-overlay").hidden = true;
      loadAdminPortal();
    };

    document.querySelectorAll("[data-close]").forEach((b) => {
      b.onclick = () => { $(b.dataset.close).hidden = true; };
    });
    document.querySelectorAll(".modal-overlay").forEach((ov) => {
      ov.onclick = (e) => { if (e.target === ov) ov.hidden = true; };
    });
  }

  async function boot() {
    renderSkillSelect();
    renderSkillOptions();
    renderInspirations();
    renderWorkMode();
    renderShowcaseWall();
    wireUI();
    hydrateFromCache();
    state.deviceFP = await computeDeviceFP();
    await loadImageModels();
    if (window.CollegeAccountBar && document.getElementById("college-account-bar")) {
      window.CollegeAccountBar.init({
        appId: "figure-studio",
        mountSelector: "#college-account-bar",
        meEndpoint: "./api/me",
        sendCodeEndpoint: "./api/auth/send-code",
        verifyCodeEndpoint: "./api/auth/verify-code",
        logoutEndpoint: "./api/auth/logout",
        primaryAction: "generate",
        defaultUnitPrice: 100,
        unitLabel: "张",
        getDraft: () => ({
          workMode: state.workMode,
          imageModel: state.imageModel,
          skillId: state.selectedSkillId,
          aspectRatio: state.aspectRatio,
          labelLang: state.labelLang,
          userPrompt: $("user-prompt") ? $("user-prompt").value : "",
        }),
        applyDraft: (d) => {
          if (!d) return;
          if (d.skillId && SKILLS.some((s) => s.id === d.skillId)) {
            state.selectedSkillId = d.skillId;
            renderSkillSelect();
            renderSkillOptions();
            renderInspirations();
          }
          if (state.imageModelInfo?.selectable && state.imageModelInfo.models.some(m => m.key === d.imageModel)) {
            $("image-model-select").value = state.imageModel = d.imageModel;
            renderImageModelDesc();
          }
          if (d.aspectRatio) setAspect(d.aspectRatio);
          if (d.labelLang) setLang(d.labelLang);
          if (typeof d.userPrompt === "string" && $("user-prompt")) {
            $("user-prompt").value = d.userPrompt;
          }
        },
        onUserSwitch: () => {
          try { localStorage.removeItem(SWR_CACHE_KEY); } catch (_) {}
          if (state.sse) { state.sse.close(); state.sse = null; }
          state.projects = [];
          state.reviseProjectId = "";
          state.reviseVersionNum = 0;
          state.workMode = "create";
          if ($("user-prompt")) $("user-prompt").value = "";
          renderWorkMode();
          renderHistoryAndActiveJobs();
        },
        onActorChange: () => {
          refreshAll().then(() => connectSSE());
        },
      });
    } else {
      await refreshAll();
      connectSSE();
    }
    setInterval(() => {
      if (!document.hidden) refreshAll();
    }, 30000);
    document.addEventListener("visibilitychange", () => {
      if (!document.hidden) refreshAll();
    });
  }

  boot();
})();

(function (global) {
  'use strict';

  var state = {
    cfg: null,
    actor: null,
    fpHash: '',
    loading: false,
    loadFailed: false,
    cooldownTimer: null,
    cooldownLeft: 0,
    popoverOpen: false,
    modalEl: null
  };

  function computeFP() {
    if (state.fpHash) return state.fpHash;
    try {
      var saved = localStorage.getItem('college_fp_v1');
      if (saved && /^[0-9a-f]{16,64}$/.test(saved)) {
        state.fpHash = saved;
        return saved;
      }
    } catch (_) {}
    var raw = [
      navigator.userAgent || '',
      navigator.language || '',
      String(screen.width || 0) + 'x' + String(screen.height || 0),
      String(screen.colorDepth || 0),
      String(new Date().getTimezoneOffset()),
      navigator.platform || '',
      String(navigator.hardwareConcurrency || 0)
    ].join('|');
    // Fast deterministic 64-bit FNV-1a hex hash (works synchronously even on non-HTTPS localhost).
    var h1 = 0x811c9dc5;
    var h2 = 0x01000193;
    for (var i = 0; i < raw.length; i++) {
      var c = raw.charCodeAt(i);
      h1 ^= c;
      h1 = Math.imul(h1, 0x01000193);
      h2 ^= (c + i);
      h2 = Math.imul(h2, 0x85ebca6b);
    }
    var hex = ('00000000' + (h1 >>> 0).toString(16)).slice(-8) +
      ('00000000' + (h2 >>> 0).toString(16)).slice(-8) +
      ('00000000' + ((h1 ^ h2) >>> 0).toString(16)).slice(-8);
    state.fpHash = hex;
    try { localStorage.setItem('college_fp_v1', hex); } catch (_) {}
    return hex;
  }

  function esc(s) {
    return String(s == null ? '' : s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function currentUserKey(actor) {
    if (actor && actor.loggedIn && actor.user && actor.user.id) {
      return actor.user.id;
    }
    return 'anon';
  }

  function draftStorageKey(appId, userKey) {
    return 'college_draft:' + appId + ':' + userKey;
  }

  function lastUserStorageKey(appId) {
    return 'college_last_uid:' + appId;
  }

  function clearAllDraftsForApp(appId) {
    try {
      var prefix = 'college_draft:' + appId + ':';
      var toDel = [];
      for (var i = 0; i < sessionStorage.length; i++) {
        var k = sessionStorage.key(i);
        if (k && k.indexOf(prefix) === 0) toDel.push(k);
      }
      for (var j = 0; j < toDel.length; j++) {
        sessionStorage.removeItem(toDel[j]);
      }
    } catch (_) {}
  }

  function saveDraft() {
    var cfg = state.cfg;
    if (!cfg || typeof cfg.getDraft !== 'function') return;
    try {
      var data = cfg.getDraft();
      if (data == null) return;
      var uk = currentUserKey(state.actor);
      sessionStorage.setItem(draftStorageKey(cfg.appId, uk), JSON.stringify({
        ts: Date.now(),
        userKey: uk,
        data: data
      }));
    } catch (_) {}
  }

  function reconcileUserAndDraft(newActor) {
    var cfg = state.cfg;
    if (!cfg) return;
    var appId = cfg.appId;
    var nextKey = currentUserKey(newActor);
    var prevKey = '';
    try { prevKey = sessionStorage.getItem(lastUserStorageKey(appId)) || ''; } catch (_) {}

    if (prevKey && prevKey !== nextKey) {
      if (prevKey === 'anon' && nextKey !== 'anon') {
        // User started filling as guest, then went to /college/register or logged in:
        // promote guest draft once to the newly logged-in user and remove anon draft.
        try {
          var anonRaw = sessionStorage.getItem(draftStorageKey(appId, 'anon'));
          if (anonRaw) {
            sessionStorage.removeItem(draftStorageKey(appId, 'anon'));
            var parsed = JSON.parse(anonRaw);
            if (parsed && parsed.data && typeof cfg.applyDraft === 'function') {
              cfg.applyDraft(parsed.data);
            }
          }
        } catch (_) {}
      } else {
        // Switching from userA -> userB or userA -> anon (logout): strictly wipe all local drafts!
        clearAllDraftsForApp(appId);
        if (typeof cfg.onUserSwitch === 'function') {
          try { cfg.onUserSwitch(prevKey, nextKey); } catch (_) {}
        }
      }
    } else if (!prevKey || prevKey === nextKey) {
      // Restore draft saved right before navigating to /college/billing or /college/account.
      try {
        var raw = sessionStorage.getItem(draftStorageKey(appId, nextKey));
        if (raw) {
          sessionStorage.removeItem(draftStorageKey(appId, nextKey));
          var obj = JSON.parse(raw);
          if (obj && obj.data && typeof cfg.applyDraft === 'function') {
            cfg.applyDraft(obj.data);
          }
        }
      } catch (_) {}
    }

    try { sessionStorage.setItem(lastUserStorageKey(appId), nextKey); } catch (_) {}
  }

  function getUnitPrice() {
    var cfg = state.cfg || {};
    var act = state.actor;
    var actionKey = cfg.primaryAction || '';
    if (act && act.appPricing && actionKey && act.appPricing[actionKey]) {
      return Number(act.appPricing[actionKey].credits || 0);
    }
    return Number(cfg.defaultUnitPrice || 0);
  }

  // The 科研中心 button carries the hub mark so the way back is recognisable in one glance.
var HUB_LOGO_SVG =
  '<svg class="cab-logo" viewBox="0 0 64 64" width="16" height="16" aria-hidden="true" focusable="false">' +
    '<defs><linearGradient id="cabLogoBg" x1="0%" y1="0%" x2="100%" y2="100%">' +
      '<stop offset="0%" stop-color="#147a6d"/><stop offset="55%" stop-color="#0d5950"/><stop offset="100%" stop-color="#073630"/>' +
    '</linearGradient></defs>' +
    '<rect x="2" y="2" width="60" height="60" rx="15" fill="url(#cabLogoBg)"/>' +
    '<rect x="14" y="14" width="16" height="16" rx="5" fill="#fffdf8"/>' +
    '<rect x="34" y="14" width="16" height="16" rx="5" fill="#d99b28"/>' +
    '<rect x="14" y="34" width="16" height="16" rx="5" fill="#fffdf8"/>' +
    '<rect x="34" y="34" width="16" height="16" rx="5" fill="#fffdf8"/>' +
  '</svg>';

function hubBase() {
    if (state.actor && state.actor.hubBaseUrl) return state.actor.hubBaseUrl.replace(/\/+$/, '');
    if (state.cfg && state.cfg.hubBaseUrl) return state.cfg.hubBaseUrl.replace(/\/+$/, '');
    return '/college';
  }

  function currentReturnTo() {
    var path = window.location.pathname + window.location.search;
    if (!path || path.charAt(0) !== '/') return '/college/';
    return encodeURIComponent(path);
  }

  function buildHubLink(subpath) {
    var base = hubBase();
    var sep = subpath.indexOf('?') >= 0 ? '&' : '?';
    return base + subpath + sep + 'return_to=' + currentReturnTo();
  }

  function apiFetch(url, opts) {
    opts = opts || {};
    var headers = Object.assign({ 'X-Device-FP': computeFP() }, opts.headers || {});
    return fetch(url, Object.assign({ credentials: 'same-origin' }, opts, { headers: headers }));
  }

  function render() {
    var cfg = state.cfg;
    if (!cfg || !cfg.mountEl) return;
    var el = cfg.mountEl;
    el.classList.add('cab-bar');

    if (state.loadFailed) {
      el.innerHTML =
        '<a class="cab-link" href="' + esc(hubBase() + '/') + '">' + HUB_LOGO_SVG + '科研中心</a>' +
        '<button type="button" class="cab-btn cab-error-pill" data-cab-retry>余额暂时无法获取 · 重试</button>';
      var retryBtn = el.querySelector('[data-cab-retry]');
      if (retryBtn) retryBtn.addEventListener('click', function () { refresh(); });
      return;
    }

    var actor = state.actor;
    var unitPrice = getUnitPrice();
    var priceTag = unitPrice > 0 ? ('<span class="n-credit">' + unitPrice + '</span> 分/' + esc(cfg.unitLabel || '次')) : '';

    if (!actor || !actor.loggedIn || !actor.user) {
      var giftN = actor && actor.trialGiftCredits;
      var regLabel = !giftN || actor.deviceTrialClaimed || cfg.appId === 'nsfc-radar' ? '注册账号' : ('注册领 ' + giftN + ' 分');
      el.innerHTML =
        '<a class="cab-link" href="' + esc(hubBase() + '/') + '" data-cab-nav>' + HUB_LOGO_SVG + '科研中心</a>' +
        (priceTag ? '<span class="cab-pill" title="当前工具计费标准">' + priceTag + '</span>' : '') +
        '<button type="button" class="cab-btn cab-btn-primary" data-cab-login>登录</button>' +
        '<a class="cab-link" href="' + esc(buildHubLink('/register')) + '" data-cab-nav>' + esc(regLabel) + '</a>';
      bindCommonHandlers(el);
      return;
    }

    var bal = actor.balance || {};
    var avail = Number(bal.available || 0);
    var frozen = Number(bal.frozen || 0);
    var monthly = Number(bal.monthlyAvailable || 0);
    var perm = Number(bal.permanentAvailable || 0);
    var comp = Number(bal.compensateAvailable || 0);
    var limited = Number(bal.trialLimited || 0);
    var approx = unitPrice > 0 ? Math.floor((avail - limited) / unitPrice) : 0;

    el.innerHTML =
      '<a class="cab-link" href="' + esc(hubBase() + '/') + '" data-cab-nav>' + HUB_LOGO_SVG + '科研中心</a>' +
      '<div class="cab-credits-wrap">' +
        '<button type="button" class="cab-pill cab-credits-pill" data-cab-toggle-pop aria-expanded="' + (state.popoverOpen ? 'true' : 'false') + '">' +
          '<span>✦</span>' +
          '<span class="cab-credits-num">' + esc(avail) + '</span>' +
          '<span>积分</span>' +
          (limited ? '<span class="cab-approx">· 当前可用 ' + esc(avail - limited) + ' 分</span>' :
            (unitPrice > 0 ? '<span class="cab-approx">· 约可用 ' + esc(approx) + ' ' + esc(cfg.unitLabel || '次') + '</span>' : '')) +
        '</button>' +
        '<div class="cab-popover" data-cab-popover' + (state.popoverOpen ? '' : ' hidden') + '>' +
          '<div class="cab-pop-title">' + esc(actor.user.email) + '</div>' +
          '<div class="cab-pop-total">✦ ' + esc(avail - limited) + ' <span style="font-size:13px;font-weight:500;">可用积分</span></div>' +
          (limited ? '<div>全站体验额度受限，' + esc(limited) + ' 体验分暂不可用。付费积分照常使用。</div>' : '') +
          '<div class="cab-pop-rows">' +
            '<div class="cab-pop-row"><span>月度订阅积分</span><strong>' + esc(monthly) + ' 分</strong></div>' +
            (bal.nearestExpiryBj ? '<div class="cab-pop-row"><span>最近到期（北京时间）</span><strong>' + esc(bal.nearestExpiryBj) + '</strong></div>' : '') +
            '<div class="cab-pop-row"><span>永久积分</span><strong>' + esc(perm) + ' 分</strong></div>' +
            (comp > 0 ? '<div class="cab-pop-row"><span>短期补偿积分</span><strong>' + esc(comp) + ' 分</strong></div>' : '') +
            (frozen > 0 ? '<div class="cab-pop-row"><span>任务冻结中</span><strong>' + esc(frozen) + ' 分</strong></div>' : '') +
            (priceTag ? '<div class="cab-pop-row"><span>当前工具单价</span><strong>' + priceTag + '</strong></div>' : '') +
          '</div>' +
          '<div class="cab-pop-actions">' +
            '<a class="cab-btn cab-btn-primary" href="' + esc(buildHubLink('/billing')) + '" data-cab-nav>充值 / 订阅</a>' +
            '<a class="cab-btn" href="' + esc(buildHubLink('/account')) + '" data-cab-nav>我的账户</a>' +
            '<button type="button" class="cab-btn cab-btn-ghost" data-cab-logout>退出</button>' +
          '</div>' +
        '</div>' +
      '</div>' +
      '<span class="cab-mail" title="' + esc(actor.user.email) + '">' + esc(actor.user.maskedEmail || actor.user.email) + '</span>' +
      '<a class="cab-link" href="' + esc(buildHubLink('/billing')) + '" data-cab-nav>充值</a>' +
      '<button type="button" class="cab-btn cab-btn-ghost" data-cab-logout>退出</button>';

    bindCommonHandlers(el);
  }

  function bindCommonHandlers(el) {
    var navs = el.querySelectorAll('[data-cab-nav]');
    for (var i = 0; i < navs.length; i++) {
      navs[i].addEventListener('click', function () { saveDraft(); });
    }
    var loginBtn = el.querySelector('[data-cab-login]');
    if (loginBtn) {
      loginBtn.addEventListener('click', function () { openLogin(); });
    }
    var popBtn = el.querySelector('[data-cab-toggle-pop]');
    if (popBtn) {
      popBtn.addEventListener('click', function (ev) {
        ev.stopPropagation();
        state.popoverOpen = !state.popoverOpen;
        var pop = el.querySelector('[data-cab-popover]');
        if (pop) pop.hidden = !state.popoverOpen;
        popBtn.setAttribute('aria-expanded', state.popoverOpen ? 'true' : 'false');
      });
    }
    var logoutBtns = el.querySelectorAll('[data-cab-logout]');
    for (var j = 0; j < logoutBtns.length; j++) {
      logoutBtns[j].addEventListener('click', function () { doLogout(); });
    }
  }

  function ensureModal() {
    if (state.modalEl) return state.modalEl;
    var wrap = document.createElement('div');
    wrap.className = 'cab-modal-backdrop';
    wrap.hidden = true;
    wrap.innerHTML =
      '<div class="cab-modal" role="dialog" aria-modal="true" aria-labelledby="cabModalTitle">' +
        '<button type="button" class="cab-modal-close" data-cab-close aria-label="关闭">&times;</button>' +
        '<h3 id="cabModalTitle">邮箱验证码登录</h3>' +
        '<p class="cab-modal-desc">四款高校科研工具共用一个账号与一份积分余额。未注册的新邮箱验证后将前往科研中心确认建号，当前输入草稿会自动保留。</p>' +
        '<div class="cab-msg cab-msg-err" data-cab-err hidden></div>' +
        '<div class="cab-msg cab-msg-info" data-cab-info hidden></div>' +
        '<div class="cab-field">' +
          '<label for="cabEmailInput">科研邮箱</label>' +
          '<div class="cab-row">' +
            '<input id="cabEmailInput" class="cab-input" type="email" autocomplete="email" placeholder="name@university.edu.cn">' +
            '<button type="button" class="cab-btn" data-cab-send style="flex-shrink:0;">发送验证码</button>' +
          '</div>' +
        '</div>' +
        '<div class="cab-field">' +
          '<label for="cabCodeInput">6 位数字验证码</label>' +
          '<input id="cabCodeInput" class="cab-input cab-input-code" type="text" maxlength="6" inputmode="numeric" placeholder="000000">' +
        '</div>' +
        '<button type="button" class="cab-btn cab-btn-primary" data-cab-verify style="width:100%;justify-content:center;padding:10px 14px;font-size:14px;">验证并登录</button>' +
        '<div class="cab-modal-foot">' +
          '<span>单点登录 · 跨四工具同步</span>' +
          '<a href="#" data-cab-reglink>前往科研中心注册 &rarr;</a>' +
        '</div>' +
      '</div>';
    document.body.appendChild(wrap);

    wrap.addEventListener('click', function (ev) {
      if (ev.target === wrap) closeLogin();
    });
    wrap.querySelector('[data-cab-close]').addEventListener('click', closeLogin);
    wrap.querySelector('[data-cab-send]').addEventListener('click', handleSendCode);
    wrap.querySelector('[data-cab-verify]').addEventListener('click', handleVerifyCode);
    wrap.querySelector('[data-cab-reglink]').addEventListener('click', function (ev) {
      ev.preventDefault();
      saveDraft();
      window.location.href = buildHubLink('/register');
    });
    wrap.querySelector('#cabCodeInput').addEventListener('keydown', function (ev) {
      if (ev.key === 'Enter') {
        ev.preventDefault();
        handleVerifyCode();
      }
    });

    state.modalEl = wrap;
    return wrap;
  }

  function setModalMsg(errText, infoText) {
    var m = ensureModal();
    var e = m.querySelector('[data-cab-err]');
    var i = m.querySelector('[data-cab-info]');
    e.hidden = !errText;
    e.textContent = errText || '';
    i.hidden = !infoText;
    i.textContent = infoText || '';
  }

  function startCooldown(sec) {
    var m = ensureModal();
    var btn = m.querySelector('[data-cab-send]');
    if (state.cooldownTimer) clearInterval(state.cooldownTimer);
    state.cooldownLeft = sec;
    btn.disabled = true;
    btn.textContent = state.cooldownLeft + 's';
    state.cooldownTimer = setInterval(function () {
      state.cooldownLeft--;
      if (state.cooldownLeft <= 0) {
        clearInterval(state.cooldownTimer);
        state.cooldownTimer = null;
        btn.disabled = false;
        btn.textContent = '重新发送';
      } else {
        btn.textContent = state.cooldownLeft + 's';
      }
    }, 1000);
  }

  function handleSendCode() {
    var m = ensureModal();
    var email = (m.querySelector('#cabEmailInput').value || '').trim();
    if (!email || email.indexOf('@') < 1) {
      setModalMsg('请输入有效的邮箱地址', '');
      return;
    }
    setModalMsg('', '正在发送验证码…');
    var btn = m.querySelector('[data-cab-send]');
    btn.disabled = true;
    apiFetch(state.cfg.sendCodeEndpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: email })
    }).then(function (res) {
      return res.json().catch(function () { return {}; }).then(function (data) {
        if (!res.ok) {
          btn.disabled = false;
          setModalMsg(data.error || '发送验证码失败', '');
          return;
        }
        var info = '验证码已发送至 ' + email + '（10 分钟内有效）。';
        if (data.userStatus === 'new') {
          info += data.deviceTrialAvailable
            ? ' 验证后可注册并领取本设备剩余的 ' + data.trialGiftCredits + ' 体验积分。'
            : ' 验证后可前往科研中心完成注册，本次不再赠送体验分。';
        } else if (data.userStatus === 'deactivated') {
          info += ' 检测到该账号已停用，验证后将引导恢复原账号及有效积分。';
        }
        if (data.devCode) {
          info += ' [本地开发验证码: ' + data.devCode + ']';
        }
        setModalMsg('', info);
        startCooldown(data.cooldownSec || 60);
        m.querySelector('#cabCodeInput').focus();
      });
    }).catch(function () {
      btn.disabled = false;
      setModalMsg('网络异常，请稍后重试', '');
    });
  }

  function handleVerifyCode() {
    var m = ensureModal();
    var email = (m.querySelector('#cabEmailInput').value || '').trim();
    var code = (m.querySelector('#cabCodeInput').value || '').trim();
    if (!email || code.length !== 6) {
      setModalMsg('请输入邮箱和 6 位数字验证码', '');
      return;
    }
    var btn = m.querySelector('[data-cab-verify]');
    btn.disabled = true;
    setModalMsg('', '正在验证…');
    apiFetch(state.cfg.verifyCodeEndpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        email: email,
        code: code,
        returnTo: window.location.pathname + window.location.search
      })
    }).then(function (res) {
      return res.json().catch(function () { return {}; }).then(function (data) {
        btn.disabled = false;
        if (!res.ok) {
          setModalMsg(data.error || '验证码校验失败', '');
          return;
        }
        if (data.action === 'need_register' || data.action === 'need_recover') {
          saveDraft();
          window.location.href = data.redirectUrl || buildHubLink(data.action === 'need_recover' ? '/recover' : '/register');
          return;
        }
        closeLogin();
        refresh();
      });
    }).catch(function () {
      btn.disabled = false;
      setModalMsg('网络异常，请稍后重试', '');
    });
  }

  function openLogin(hintMsg) {
    var m = ensureModal();
    setModalMsg('', hintMsg || '');
    m.hidden = false;
    var inp = m.querySelector('#cabEmailInput');
    if (inp) inp.focus();
  }

  function closeLogin() {
    if (state.modalEl) state.modalEl.hidden = true;
  }

  function doLogout() {
    if (!state.cfg) return;
    state.popoverOpen = false;
    apiFetch(state.cfg.logoutEndpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}'
    }).then(function () {
      clearAllDraftsForApp(state.cfg.appId);
      return refresh();
    }).catch(function () {
      return refresh();
    });
  }

  function notifyActorChanged() {
    if (state.cfg && typeof state.cfg.onActorChange === 'function') {
      try { state.cfg.onActorChange(state.actor); } catch (_) {}
    }
    try {
      window.dispatchEvent(new CustomEvent('college:actor-change', { detail: state.actor }));
    } catch (_) {}
  }

  function refresh() {
    var cfg = state.cfg;
    if (!cfg) return Promise.resolve(null);
    state.loading = true;
    return apiFetch(cfg.meEndpoint, { method: 'GET' })
      .then(function (res) {
        if (!res.ok) throw new Error('status ' + res.status);
        return res.json();
      })
      .then(function (data) {
        state.loading = false;
        state.loadFailed = false;
        var actor = data.actor || data.me || data;
        state.actor = actor;
        reconcileUserAndDraft(actor);
        render();
        notifyActorChanged();
        return actor;
      })
      .catch(function () {
        state.loading = false;
        state.loadFailed = true;
        render();
        return null;
      });
  }

  function updateBalance(balance) {
    if (!state.actor || !balance) return;
    state.actor.balance = balance;
    render();
    notifyActorChanged();
  }

  function init(cfg) {
    state.cfg = Object.assign({
      appId: '',
      mountSelector: '#college-account-bar',
      meEndpoint: './api/me',
      sendCodeEndpoint: './api/auth/send-code',
      verifyCodeEndpoint: './api/auth/verify-code',
      logoutEndpoint: './api/auth/logout',
      hubBaseUrl: '/college',
      primaryAction: '',
      defaultUnitPrice: 0,
      unitLabel: '次'
    }, cfg || {});

    if (!state.cfg.mountEl && state.cfg.mountSelector) {
      state.cfg.mountEl = document.querySelector(state.cfg.mountSelector);
    }
    document.addEventListener('click', function (ev) {
      if (state.popoverOpen && state.cfg.mountEl && !state.cfg.mountEl.contains(ev.target)) {
        state.popoverOpen = false;
        var pop = state.cfg.mountEl.querySelector('[data-cab-popover]');
        if (pop) pop.hidden = true;
      }
    });
    render();
    return refresh();
  }

  global.CollegeAccountBar = {
    init: init,
    refresh: refresh,
    openLogin: openLogin,
    closeLogin: closeLogin,
    saveDraft: saveDraft,
    clearDrafts: function () { if (state.cfg) clearAllDraftsForApp(state.cfg.appId); },
    getActor: function () { return state.actor; },
    getFP: computeFP,
    getUnitPrice: getUnitPrice,
    updateBalance: updateBalance,
    buildHubLink: buildHubLink
  };
})(window);

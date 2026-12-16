(function () {
  'use strict';

  var BASE = window.__COLLEGE_HUB_BASE__ || '';
  var state = {
    actor: null,
    pricingRules: [],
    products: [],
    paymentChannels: ['redeem_code'],
    grants: [],
    orders: [],
    usage: [],
    activeReservations: 0,
    fpHash: ''
  };

  var TOOLS = [
    {
      id: 'citation-check',
      name: '论文引用核查',
      brandSub: 'Citation Check',
      action: 'verify',
      unit: '次',
      href: '/citation-check/',
      logo: '<img class="brand-mark" src="/citation-check/brand.svg" alt="" width="30" height="30">',
      desc: '粘贴参考文献或上传文档，自动比对 Crossref、OpenAlex、PubMed。失败自动退回。'
    },
    {
      id: 'nsfc-radar',
      name: '国自然选题雷达',
      brandSub: 'NSFC Intelligence',
      action: 'query',
      unit: '次检索',
      href: '/nsfc-radar/',
      logo: '<svg class="brand-mark" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true">' +
        '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="4.6"/>' +
        '<path d="M12 12 18.4 5.6"/><circle cx="18.4" cy="5.6" r="1.4" fill="currentColor" stroke="none"/></svg>',
      desc: '同一关键词 30 分钟内筛选、翻页和复查免费。8 位批准号可免费破译。'
    },
    {
      id: 'figure-studio',
      name: 'Figure Studio',
      brandSub: '学术论文科研插画工作台',
      action: 'generate',
      unit: '张',
      href: '/figure-studio/',
      logo: '<img class="brand-mark" src="/figure-studio/favicon.svg?v=5" alt="" width="36" height="36">',
      desc: '生物医学与顶刊级绘图，支持 SVG/PPTX 导出与版本微调，失败全额退回。'
    },
    {
      id: 'poster-studio',
      name: 'Poster Studio',
      brandSub: '学术研究海报在线工作台',
      action: 'generate',
      unit: '版',
      href: '/poster-studio/',
      logo: '<span class="brand-mark" aria-hidden="true">' +
        '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">' +
        '<rect x="3" y="3.5" width="18" height="17" rx="2.5"/>' +
        '<path d="M3 8.5h18"/><path d="M9 8.5v12"/><path d="M15 8.5v12"/></svg></span>',
      desc: '输入 arXiv 链接或上传 PDF/TeX 源码，输出印刷级 PDF 与可编辑源码。'
    }
  ];

  function computeFP() {
    if (state.fpHash) return state.fpHash;
    try {
      var saved = localStorage.getItem('college_fp_v1');
      if (saved && /^[0-9a-f]{16,64}$/.test(saved)) { state.fpHash = saved; return saved; }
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
    var h1 = 0x811c9dc5, h2 = 0x01000193;
    for (var i = 0; i < raw.length; i++) {
      var c = raw.charCodeAt(i);
      h1 ^= c; h1 = Math.imul(h1, 0x01000193);
      h2 ^= (c + i); h2 = Math.imul(h2, 0x85ebca6b);
    }
    var hex = ('00000000' + (h1 >>> 0).toString(16)).slice(-8) + ('00000000' + (h2 >>> 0).toString(16)).slice(-8) + ('00000000' + ((h1 ^ h2) >>> 0).toString(16)).slice(-8);
    state.fpHash = hex;
    try { localStorage.setItem('college_fp_v1', hex); } catch (_) {}
    return hex;
  }

  function esc(s) {
    return String(s == null ? '' : s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  }

  function routePath() {
    var p = window.location.pathname;
    if (BASE && p.indexOf(BASE) === 0) p = p.slice(BASE.length);
    if (!p || p === '/index.html') return '/';
    return p.replace(/\/+$/, '') || '/';
  }

  function qp(name) {
    return new URLSearchParams(window.location.search).get(name) || '';
  }

  function navigate(path) {
    var target = (BASE || '') + path;
    history.pushState(null, '', target);
    render();
  }

  function api(path, opts) {
    opts = opts || {};
    var headers = Object.assign({ 'X-Device-FP': computeFP() }, opts.headers || {});
    if (opts.body && typeof opts.body === 'object') {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.body);
    }
    return fetch((BASE || '') + path, Object.assign({ credentials: 'same-origin' }, opts, { headers: headers }))
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (d) {
          if (!r.ok) {
            var err = new Error(d.error || ('请求失败 (' + r.status + ')'));
            err.data = d;
            err.status = r.status;
            throw err;
          }
          return d;
        });
      });
  }

  function ruleCredits(appId, action) {
    for (var i = 0; i < state.pricingRules.length; i++) {
      var r = state.pricingRules[i];
      if (r.appId === appId && r.actionType === action) return r.credits;
    }
    return 0;
  }

  function fenToYuan(fen) {
    var y = Number(fen || 0) / 100;
    return Number.isInteger(y) ? String(y) : y.toFixed(2);
  }

  function loadMe() {
    return api('/api/me').then(function (d) {
      state.actor = d.actor;
      state.pricingRules = d.pricingRules || [];
      state.products = d.products || [];
      state.paymentChannels = d.paymentChannels || ['redeem_code'];
      state.grants = d.grants || [];
      state.usage = d.usage || [];
      renderTopbar();
      return d;
    });
  }

  function renderTopbar() {
    var nav = document.getElementById('mainNav');
    var cur = routePath();
    if (nav) {
      var links = nav.querySelectorAll('a[data-route]');
      for (var i = 0; i < links.length; i++) {
        var rt = links[i].getAttribute('data-route');
        links[i].href = (BASE || '') + (rt === '/' ? '/' : rt);
        links[i].classList.toggle('active', rt === cur);
      }
      var adminLink = document.getElementById('adminCorner');
      if (adminLink) adminLink.href = (BASE || '') + '/admin/';
    }
    var box = document.getElementById('topbarUser');
    if (!box) return;
    var act = state.actor;
    if (act && act.loggedIn && act.user) {
      box.innerHTML =
        '<span class="badge badge-ok credit-badge"><span class="n-credit">' + esc(act.balance.available) + '</span> 积分</span>' +
        '<span class="mono" style="font-size:12.5px;color:var(--muted);">' + esc(act.user.maskedEmail || act.user.email) + '</span>' +
        '<button type="button" class="btn btn-sm" id="btnTopLogout">退出</button>';
      document.getElementById('btnTopLogout').addEventListener('click', function () {
        api('/api/auth/logout', { method: 'POST', body: {} }).then(function () {
          return loadMe();
        }).then(function () { render(); });
      });
    } else {
      box.innerHTML =
        '<a class="btn btn-sm" href="' + esc((BASE || '') + '/login') + '" data-route="/login">登录</a>' +
        '<a class="btn btn-sm btn-primary" href="' + esc((BASE || '') + '/register') + '" data-route="/register">' + (act && act.trialGiftCredits ? '注册领 ' + esc(act.trialGiftCredits) + ' 分' : '注册账号') + '</a>';
    }
  }

  function renderHome(root) {
    var act = state.actor || {};
    var logged = !!(act.loggedIn && act.user);
    var bal = act.balance || {};
    var avail = Number(bal.available || 0) - (bal.trialLimited || 0);
    var giftN = act.trialGiftCredits || 0;

    var balBox = logged ? (
      '<div class="balance-card">' +
        '<div class="balance-label">统一可用总积分（四工具通用）</div>' +
        '<div class="balance-big"><span class="n-credit">' + esc(avail) + '</span></div>' +
        (bal.trialLimited ? '<p class="card-sub">全站体验额度受限，暂有 ' + esc(bal.trialLimited) + ' 体验分保留在账户中。付费积分照常使用。</p>' : '') +
        '<div class="balance-meta">' +
          '<div>月度积分：<span class="n-credit">' + esc(bal.monthlyAvailable || 0) + '</span>' + (bal.nearestExpiryBj ? (' · 最近到期 ' + esc(bal.nearestExpiryBj)) : '') + '</div>' +
          '<div>永久积分：<span class="n-credit">' + esc(bal.permanentAvailable || 0) + '</span>' + (bal.compensateAvailable ? (' · 补偿积分 <span class="n-credit">' + esc(bal.compensateAvailable) + '</span>') : '') + '</div>' +
          '<div>冻结中：<strong>' + esc(bal.frozen || 0) + '</strong> · 累计已消耗：<strong>' + esc(bal.totalSpent || 0) + '</strong></div>' +
        '</div>' +
        '<div class="row" style="margin-top:12px;">' +
          '<a class="btn btn-primary btn-sm" href="' + esc((BASE || '') + '/billing') + '" data-route="/billing">充值 / 订阅</a>' +
          '<a class="btn btn-sm" href="' + esc((BASE || '') + '/ledger') + '" data-route="/ledger">账单明细</a>' +
        '</div>' +
      '</div>'
    ) : (
      '<div class="balance-card">' +
        '<div class="balance-label">统一科研通行证</div>' +
        '<div class="balance-big" style="font-size:24px;">' + (!giftN ? '欢迎登录使用' : ('注册可领 <span class="n-credit">' + giftN + '</span> 永久积分')) + '</div>' +
        '<p class="card-sub" style="margin-bottom:12px;">' +
          (act.deviceTrialClaimed ? '本设备的体验分已用完或已领取。' : '一账号通用四个工具，支持多设备登录。') +
        '</p>' +
        '<div class="row">' +
          '<a class="btn btn-primary btn-sm" href="' + esc((BASE || '') + '/login') + '" data-route="/login">邮箱登录</a>' +
          '<a class="btn btn-sm" href="' + esc((BASE || '') + '/register') + '" data-route="/register">注册账号</a>' +
        '</div>' +
      '</div>'
    );

    var cards = TOOLS.map(function (t) {
      var price = ruleCredits(t.id, t.action);
      // The tag already shows the unit price; the footer only adds what a logged-in balance can buy.
      var approx = (logged && price > 0) ? ('可用 ' + Math.floor(avail / price) + ' ' + t.unit) : '';
      return (
        '<article class="card tool-card">' +
          '<div>' +
            '<div class="tool-head">' +
              '<div class="tool-brand tb-' + esc(t.id) + '">' +
                t.logo +
                '<span class="tb-txt">' +
                  '<span class="tb-title">' + esc(t.name) + '</span>' +
                  (t.brandSub ? '<span class="tb-sub">' + esc(t.brandSub) + '</span>' : '') +
                '</span>' +
              '</div>' +
              '<span class="tool-tag"><span class="n-credit">' + esc(price) + '</span> 积分/' + esc(t.unit) + '</span></div>' +
            '<p class="card-sub" style="margin-bottom:0;">' + esc(t.desc) + '</p>' +
          '</div>' +
          '<div class="tool-foot">' +
            (approx ? '<span class="tool-est">' + esc(approx) + '</span>' : '') +
            '<a class="btn btn-primary btn-sm" href="' + esc(t.href) + '">进入工作台 &rarr;</a>' +
          '</div>' +
        '</article>'
      );
    }).join('');

    root.innerHTML =
      '<section class="hero">' +
        '<div>' +
          '<h1>四个科研工具，一个账号</h1>' +
          '<p>一份积分通用。任务失败或取消自动退回。</p>' +
          '<div class="row">' +
            '<a class="btn btn-primary" href="' + esc((BASE || '') + '/billing') + '" data-route="/billing">充值</a>' +
            '<a class="btn" href="' + esc((BASE || '') + '/account') + '" data-route="/account">我的账户</a>' +
          '</div>' +
        '</div>' +
        balBox +
      '</section>' +
      '<section class="grid-2">' + cards + '</section>';
  }

  function renderLogin(root) {
    var ret = qp('return_to') || (BASE || '') + '/';
    root.innerHTML =
      '<div class="card auth-shell">' +
        '<h2>登录高校科研账号</h2>' +
        '<p class="card-sub">输入邮箱获取 6 位验证码。已注册账号直接登录；未注册邮箱将自动引导至注册确认页。</p>' +
        '<div id="authAlert" class="alert alert-info" hidden></div>' +
        '<div class="field"><label for="loginEmail">邮箱地址</label>' +
          '<div class="row-nowrap">' +
            '<input id="loginEmail" class="input" type="email" placeholder="researcher@university.edu.cn">' +
            '<button type="button" class="btn" id="btnSendLogin">发送验证码</button>' +
          '</div>' +
        '</div>' +
        '<div class="field"><label for="loginCode">6 位验证码</label>' +
          '<input id="loginCode" class="input mono" maxlength="6" inputmode="numeric" placeholder="000000" style="text-align:center;letter-spacing:0.25em;font-size:17px;">' +
        '</div>' +
        '<button type="button" class="btn btn-primary" id="btnDoLogin" style="width:100%;">验证并登录</button>' +
        '<p class="card-sub" style="margin-top:14px;margin-bottom:0;">还没有账号？<a href="' + esc((BASE || '') + '/register?return_to=' + encodeURIComponent(ret)) + '" data-route="/register">前往注册页面</a></p>' +
      '</div>';

    var alertEl = document.getElementById('authAlert');
    function show(cls, msg) { alertEl.className = 'alert ' + cls; alertEl.textContent = msg; alertEl.hidden = !msg; }

    document.getElementById('btnSendLogin').addEventListener('click', function () {
      var email = document.getElementById('loginEmail').value.trim();
      if (!email) return show('alert-danger', '请输入邮箱地址');
      show('alert-info', '正在发送验证码…');
      api('/api/auth/send-code', { method: 'POST', body: { email: email, purpose: 'login' } })
        .then(function (d) {
          var m = '验证码已发送至 ' + d.email + '。';
          if (d.devCode) m += ' [本地开发验证码: ' + d.devCode + ']';
          show('alert-ok', m);
        }).catch(function (e) { show('alert-danger', e.message); });
    });

    document.getElementById('btnDoLogin').addEventListener('click', function () {
      var email = document.getElementById('loginEmail').value.trim();
      var code = document.getElementById('loginCode').value.trim();
      api('/api/auth/login', { method: 'POST', body: { email: email, code: code, returnTo: ret } })
        .then(function (d) {
          if (d.action === 'need_register' || d.action === 'need_recover') {
            window.location.href = d.redirectUrl;
            return;
          }
          window.location.href = d.returnTo || ((BASE || '') + '/');
        }).catch(function (e) { show('alert-danger', e.message); });
    });
  }

  function renderRegister(root) {
    var ticket = qp('ticket');
    var ret = qp('return_to') || '/college/';
    var act = state.actor || {};
    var giftN = act.trialGiftCredits || 0;

    if (ticket) {
      root.innerHTML = '<div class="card auth-shell"><p class="card-sub">正在核验邮箱注册票据…</p></div>';
      api('/api/auth/ticket?ticket=' + encodeURIComponent(ticket))
        .then(function (d) {
          var t = d.ticket;
          var trialNotice = t.deviceTrialAvailable
            ? '<div class="alert alert-ok">注册可领本设备剩余的 <strong>' + esc(t.trialGiftCredits) + ' 永久体验积分</strong>（四工具通用，永不过期）。每台设备全平台限领 1 次。</div>'
            : '<div class="alert alert-warn">本次注册不再赠送体验分，仍可正常创建账号。</div>';
          root.innerHTML =
            '<div class="card auth-shell">' +
              '<h2>确认创建科研中心账号</h2>' +
              '<p class="card-sub">已验证邮箱：<strong class="mono">' + esc(t.email) + '</strong></p>' +
              trialNotice +
              '<div id="regAlert" class="alert alert-danger" hidden></div>' +
              '<button type="button" class="btn btn-primary" id="btnConfirmTicketReg" style="width:100%;">确认注册并返回原工作台</button>' +
            '</div>';
          document.getElementById('btnConfirmTicketReg').addEventListener('click', function () {
            api('/api/auth/register', { method: 'POST', body: { ticket: ticket, returnTo: t.returnTo } })
              .then(function (res) {
                if (res.action === 'need_recover' && res.redirectUrl) {
                  window.location.href = res.redirectUrl;
                  return;
                }
                window.location.href = res.returnTo || '/college/';
              }).catch(function (e) {
                var el = document.getElementById('regAlert');
                el.textContent = e.message;
                el.hidden = false;
              });
          });
        })
        .catch(function (e) {
          root.innerHTML = '<div class="card auth-shell"><h2>注册票据已失效</h2><div class="alert alert-danger">' + esc(e.message) + '</div><a class="btn btn-primary" href="' + esc((BASE || '') + '/register?return_to=' + encodeURIComponent(ret)) + '">重新填写邮箱注册</a></div>';
        });
      return;
    }

    var devNotice = !giftN
      ? '<div class="alert alert-warn">本次注册不再赠送体验分，仍可正常创建账号。</div>'
      : '<div class="alert alert-ok">注册可领本设备剩余的 <strong>' + esc(giftN) + ' 永久体验积分</strong>（四工具通用）。访客检索与注册共用同一份体验分，每台设备限领一次。</div>';

    root.innerHTML =
      '<div class="card auth-shell">' +
        '<h2>注册高校科研统一账号</h2>' +
        devNotice +
        '<div id="regAlert" class="alert alert-info" hidden></div>' +
        '<div class="field"><label for="regEmail">科研邮箱</label>' +
          '<div class="row-nowrap">' +
            '<input id="regEmail" class="input" type="email" placeholder="researcher@university.edu.cn">' +
            '<button type="button" class="btn" id="btnSendReg">发送验证码</button>' +
          '</div>' +
        '</div>' +
        '<div class="field"><label for="regCode">6 位数字验证码</label>' +
          '<input id="regCode" class="input mono" maxlength="6" inputmode="numeric" placeholder="000000" style="text-align:center;letter-spacing:0.25em;font-size:17px;">' +
        '</div>' +
        '<button type="button" class="btn btn-primary" id="btnDoReg" style="width:100%;">确认注册</button>' +
      '</div>';

    var alertEl = document.getElementById('regAlert');
    function show(cls, msg) { alertEl.className = 'alert ' + cls; alertEl.textContent = msg; alertEl.hidden = !msg; }

    document.getElementById('btnSendReg').addEventListener('click', function () {
      var email = document.getElementById('regEmail').value.trim();
      if (!email) return show('alert-danger', '请输入邮箱地址');
      show('alert-info', '正在发送验证码…');
      api('/api/auth/send-code', { method: 'POST', body: { email: email, purpose: 'register' } })
        .then(function (d) {
          var m = '验证码已发送至 ' + d.email + '。';
          if (d.userStatus === 'active') m += ' 该邮箱已注册，验证后将直接为你登录。';
          if (d.devCode) m += ' [本地开发验证码: ' + d.devCode + ']';
          show('alert-ok', m);
        }).catch(function (e) { show('alert-danger', e.message); });
    });

    document.getElementById('btnDoReg').addEventListener('click', function () {
      var email = document.getElementById('regEmail').value.trim();
      var code = document.getElementById('regCode').value.trim();
      api('/api/auth/register', { method: 'POST', body: { email: email, code: code, returnTo: ret } })
        .then(function (res) {
          if (res.action === 'need_recover' && res.redirectUrl) {
            window.location.href = res.redirectUrl;
            return;
          }
          show('alert-ok', res.message || '操作成功，正在跳转…');
          setTimeout(function () { window.location.href = res.returnTo || '/college/'; }, 450);
        }).catch(function (e) { show('alert-danger', e.message); });
    });
  }

  function renderRecover(root) {
    var ticket = qp('ticket');
    if (!ticket) {
      root.innerHTML = '<div class="card auth-shell"><h2>账号恢复</h2><div class="alert alert-warn">请先通过登录页验证已停用的邮箱以获取恢复票据。</div><a class="btn btn-primary" href="' + esc((BASE || '') + '/login') + '">前往登录</a></div>';
      return;
    }
    root.innerHTML = '<div class="card auth-shell"><p class="card-sub">正在读取停用账号保留权益…</p></div>';
    api('/api/auth/ticket?ticket=' + encodeURIComponent(ticket))
      .then(function (d) {
        var t = d.ticket;
        var b = t.balance || {};
        root.innerHTML =
          '<div class="card auth-shell">' +
            '<h2>恢复已停用的科研账号</h2>' +
            '<p class="card-sub">邮箱 <strong class="mono">' + esc(t.email) + '</strong> 于 ' + esc(t.deactivatedAtBj || '此前') + ' 停用。</p>' +
            '<div class="alert alert-info">' +
              '恢复后将沿用原账号 ID 与账本（不重发体验赠分，自动续费保持关闭状态）：<br>' +
              '• 保留永久积分：<strong>' + esc(b.permanentAvailable || 0) + '</strong> 分<br>' +
              '• 尚未到期的月度积分：<strong>' + esc(b.monthlyAvailable || 0) + '</strong> 分' + (b.nearestExpiryBj ? ('（至 ' + esc(b.nearestExpiryBj) + '）') : '') +
            '</div>' +
            '<div id="recAlert" class="alert alert-danger" hidden></div>' +
            '<button type="button" class="btn btn-primary" id="btnConfirmRecover" style="width:100%;">确认恢复原账号</button>' +
          '</div>';
        document.getElementById('btnConfirmRecover').addEventListener('click', function () {
          api('/api/auth/recover', { method: 'POST', body: { ticket: ticket } })
            .then(function (res) { window.location.href = res.returnTo || '/college/'; })
            .catch(function (e) {
              var el = document.getElementById('recAlert');
              el.textContent = e.message; el.hidden = false;
            });
        });
      })
      .catch(function (e) {
        root.innerHTML = '<div class="card auth-shell"><h2>恢复票据已失效</h2><div class="alert alert-danger">' + esc(e.message) + '</div><a class="btn btn-primary" href="' + esc((BASE || '') + '/login') + '">重新登录验证</a></div>';
      });
  }

  function checkPayment(box, id, attempt) {
    if (!box.isConnected || !/^ord_[a-z0-9]+$/.test(id)) return;
    box.hidden = false;
    box.className = 'alert alert-info';
    box.textContent = '正在核对支付结果…';
    api('/api/billing/orders/' + encodeURIComponent(id)).then(function (data) {
      if (!box.isConnected || data.order.id !== id) return;
      var order = data.order;
      if (order.status === 'paid') {
        box.className = 'alert alert-ok';
        box.textContent = '支付成功，' + order.creditsAmount + ' 积分已到账。';
        state.actor.balance = data.balance;
        renderTopbar();
        document.getElementById('billingAvailable').textContent = data.balance.available - (data.balance.trialLimited || 0);
        document.getElementById('billingMonthly').textContent = data.balance.monthlyAvailable;
        document.getElementById('billingPermanent').textContent = data.balance.permanentAvailable;
        return;
      }
      if (order.status === 'pending') {
        if (attempt < 5) {
          setTimeout(function () { checkPayment(box, id, attempt + 1); }, 3000);
          return;
        }
        box.textContent = '尚未确认付款。若已支付，请稍后刷新本页核对，勿重复支付。';
      } else {
        box.textContent = order.status === 'refunded' ? '该订单已退款。' : '该订单已关闭。';
      }
    }).catch(function (err) {
      box.className = 'alert alert-warn';
      box.textContent = '暂未核实付款结果，请稍后刷新。' + err.message;
    });
  }

  function renderBilling(root) {
    var act = state.actor || {};
    var logged = !!(act.loggedIn && act.user);
    var ret = qp('return_to') || '/college/account';

    var online = state.paymentChannels.indexOf('waffo') >= 0;
    var prodHTML = state.products.map(function (p) {
      var isSub = p.productType === 'monthly_sub';
      return (
        '<div class="card" style="display:flex;flex-direction:column;justify-content:space-between;">' +
          '<div>' +
            '<span class="badge ' + (isSub ? 'badge-ok' : 'badge-soft') + '">' + (isSub ? '月度订阅' : '永久积分包') + '</span>' +
            '<h3 style="margin-top:8px;">' + esc(p.name) + '</h3>' +
            '<div class="price-tag"><span class="n-money price-money">' + esc(fenToYuan(p.amountFen)) + '</span>' + (isSub ? '<small>/月</small>' : '') +
              '<span class="n-credit price-credits">' + esc(p.creditsAmount) + '<small> 积分</small></span></div>' +
            '<p class="card-sub">' + esc(p.description) + '</p>' +
          '</div>' +
          '<button type="button" class="btn btn-primary" data-buy-prod="' + esc(p.id) + '">' + (isSub ? '购买 / 续期月订阅' : '购买积分包') + '</button>' +
        '</div>'
      );
    }).join('');

    root.innerHTML =
      '<div class="card" style="margin-bottom:20px;">' +
        '<h2>充值中心</h2>' +
        '<div id="returnAlert" class="alert alert-info" role="status" hidden></div>' +
        '<div id="paymentAlert" class="alert alert-info" role="status" hidden></div>' +
        '<p class="card-sub">1 分钱 = 1 积分。扣费先扣最早到期的积分。</p>' +
        (logged ? '<div class="row"><span class="badge credit-badge">当前可用：<span id="billingAvailable" class="n-credit">' + esc(act.balance.available - (act.balance.trialLimited || 0)) + '</span> 积分</span><span style="font-size:13px;color:var(--muted);">月度 <span id="billingMonthly" class="n-credit">' + esc(act.balance.monthlyAvailable) + '</span> · 永久 <span id="billingPermanent" class="n-credit">' + esc(act.balance.permanentAvailable) + '</span></span></div>'
                : '<div class="alert alert-warn">请先 <a href="' + esc((BASE || '') + '/login?return_to=' + encodeURIComponent(window.location.pathname + window.location.search)) + '">登录账号</a> 后再下单或核销兑换码。</div>') +
      '</div>' +
      '<section class="grid-3" style="margin-bottom:20px;">' + prodHTML + '</section>' +
      '<section class="card" style="margin-bottom:20px;">' +
        '<h3>自定义充值</h3>' +
        '<p class="card-sub">' + (online ? '1 元 = 100 积分。通过 Waffo 支付，到账后四个工具通用。' : '输入金额，生成待确认订单，运营确认收款后到账。') + '</p>' +
        '<div id="customAlert" class="alert alert-info" hidden></div>' +
        '<div class="row">' +
          '<input id="customYuanInput" class="input mono" type="number" min="1" max="5000" step="0.01" style="max-width:200px;" placeholder="充值金额（元）">' +
          '<span style="font-size:13px;color:var(--muted);">元 = <strong id="customCreditsPreview">0</strong> 积分</span>' +
          '<button type="button" class="btn btn-primary" id="btnCustomRecharge">' + (online ? '去支付' : '生成充值订单') + '</button>' +
        '</div>' +
      '</section>' +
      '<section class="card">' +
        '<h3>兑换码核销</h3>' +
        '<p class="card-sub">输入运营发放的兑换码，核销后立即到账。</p>' +
        '<div id="redeemAlert" class="alert alert-info" hidden></div>' +
        '<div class="row">' +
          '<input id="redeemCodeInput" class="input mono" style="max-width:340px;text-transform:uppercase;" placeholder="COL-XXXX-XXXX-XXXX">' +
          '<button type="button" class="btn btn-primary" id="btnRedeem">立即兑换</button>' +
        '</div>' +
      '</section>';

    var notice = document.getElementById('paymentAlert');
    var buttons = root.querySelectorAll('[data-buy-prod], #btnCustomRecharge');
    function disableCheckout(disabled) {
      buttons.forEach(function (el) { el.disabled = disabled; });
    }
    function showPaymentError(err) {
      notice.className = 'alert alert-warn';
      notice.textContent = err.message;
      notice.hidden = false;
      disableCheckout(false);
    }
    function checkAvailability() {
      if (!notice.isConnected) return;
      disableCheckout(true);
      api('/api/billing/checkout').then(function (d) {
        if (!notice.isConnected) return;
        if (d.ready) {
          notice.hidden = true;
          disableCheckout(false);
          return;
        }
        notice.className = 'alert alert-warn';
        notice.textContent = d.message || '暂时无法连接收银台。';
        notice.hidden = false;
        setTimeout(checkAvailability, 60000);
      }).catch(showPaymentError);
    }
    if (online) checkAvailability();
    if (logged && qp('order_id')) checkPayment(document.getElementById('returnAlert'), qp('order_id'), 0);

    function checkout(pid, fen) {
      disableCheckout(true);
      notice.hidden = false;
      notice.className = 'alert alert-info';
      notice.textContent = '正在打开 Waffo 收银台…';
      api('/api/billing/orders', { method: 'POST', body: { productId: pid, amountFen: fen, channel: 'waffo', returnTo: ret } })
        .then(function (d) {
          if (!notice.isConnected) return;
          var url = new URL(d.payment.checkoutUrl);
          if (d.payment.channel !== 'waffo' || url.origin !== 'https://pancake.waffo.ai' || url.username || url.password) {
            throw new Error('收银台地址无效，请稍后重试。');
          }
          history.replaceState(null, '', (BASE || '') + '/billing?order_id=' + encodeURIComponent(d.order.id));
          window.location.assign(url.href);
        }).catch(showPaymentError);
    }

    var buyBtns = root.querySelectorAll('[data-buy-prod]');
    for (var i = 0; i < buyBtns.length; i++) {
      buyBtns[i].addEventListener('click', function () {
        if (!logged) {
          window.location.href = (BASE || '') + '/login?return_to=' + encodeURIComponent(window.location.pathname + window.location.search);
          return;
        }
        var pid = this.getAttribute('data-buy-prod');
        if (online) checkout(pid, 0);
        else openCheckoutModal(pid, ret);
      });
    }

    var yuanInput = document.getElementById('customYuanInput');
    var preview = document.getElementById('customCreditsPreview');
    if (yuanInput && preview) {
      yuanInput.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') document.getElementById('btnCustomRecharge').click();
      });
      yuanInput.addEventListener('input', function () {
        var yuan = Number(yuanInput.value);
        preview.textContent = (isFinite(yuan) && yuan > 0) ? String(Math.round(yuan * 100)) : '0';
      });
    }
    var btnCustom = document.getElementById('btnCustomRecharge');
    if (btnCustom) {
      btnCustom.addEventListener('click', function () {
        var al = document.getElementById('customAlert');
        if (!logged) {
          window.location.href = (BASE || '') + '/login?return_to=' + encodeURIComponent(window.location.pathname + window.location.search);
          return;
        }
        var yuan = Number(yuanInput.value);
        if (!isFinite(yuan) || !yuanInput.checkValidity() || yuan < 1 || yuan > 5000) {
          al.className = 'alert alert-danger'; al.textContent = '请输入 1 到 5000 元的金额，最多两位小数。'; al.hidden = false;
          return;
        }
        var fen = Math.round(yuan * 100);
        al.hidden = true;
        if (online) {
          checkout('custom', fen);
          notice.scrollIntoView({block:'nearest'});
          return;
        }
        al.className = 'alert alert-info'; al.textContent = '正在创建订单…'; al.hidden = false;
        api('/api/billing/orders', { method: 'POST', body: { productId: 'custom', amountFen: fen, returnTo: ret } })
          .then(function (d) {
            al.className = 'alert alert-ok';
            al.innerHTML = '充值订单已创建：<strong>' + esc(d.order.productName) + '</strong>（订单号 <span class="mono">' + esc(d.order.id) + '</span>）。' +
              '请把订单号发给运营管理员，确认收款后 ' + esc(d.order.creditsAmount) + ' 积分自动到账。';
            yuanInput.value = '';
            if (preview) preview.textContent = '0';
            loadMe();
          }).catch(function (e) {
            al.className = 'alert alert-danger'; al.textContent = e.message; al.hidden = false;
          });
      });
    }

    document.getElementById('btnRedeem').addEventListener('click', function () {
      if (!logged) {
        window.location.href = (BASE || '') + '/login?return_to=' + encodeURIComponent(window.location.pathname + window.location.search);
        return;
      }
      var code = document.getElementById('redeemCodeInput').value.trim();
      var al = document.getElementById('redeemAlert');
      al.className = 'alert alert-info'; al.textContent = '正在核销…'; al.hidden = false;
      api('/api/billing/redeem', { method: 'POST', body: { code: code, returnTo: ret } })
        .then(function (d) {
          al.className = 'alert alert-ok';
          al.textContent = '兑换成功！' + d.order.productName + '（+' + d.order.creditsAmount + ' 积分）已到账，当前可用 ' + d.balance.available + ' 积分。';
          document.getElementById('redeemCodeInput').value = '';
          loadMe().then(function () { render(); });
        }).catch(function (e) {
          al.className = 'alert alert-danger'; al.textContent = e.message; al.hidden = false;
        });
    });
  }

  function openCheckoutModal(productId, returnTo) {
    var modal = document.getElementById('payModal');
    var body = document.getElementById('payModalBody');
    var hasSandbox = (state.paymentChannels || []).indexOf('sandbox') >= 0;
    if (!hasSandbox) {
      var prod = null;
      for (var i = 0; i < state.products.length; i++) {
        if (state.products[i].id === productId) { prod = state.products[i]; break; }
      }
      body.innerHTML =
        (prod ? (
          '<p style="margin:6px 0;">所选商品：<strong>' + esc(prod.name) + '</strong></p>' +
          '<p style="margin:6px 0;">参考价格：<span class="n-money">' + esc(fenToYuan(prod.amountFen)) + '</span>（到账 <span class="n-credit">' + esc(prod.creditsAmount) + '</span> 积分）</p>'
        ) : '') +
        '<div class="alert alert-info" style="margin-top:12px;">当前线上环境已开放<strong>兑换码核销通道</strong>（在线微信/支付宝直连即将上线）。请联系运营管理员获取对应商品兑换码，并在下方立即核销到账。</div>' +
        '<div id="modalRedeemMsg" class="alert alert-info" hidden></div>' +
        '<div class="field" style="margin-top:12px;">' +
          '<label for="modalRedeemInput">输入兑换码</label>' +
          '<input id="modalRedeemInput" class="input mono" style="text-transform:uppercase;" placeholder="COL-XXXX-XXXX-XXXX">' +
        '</div>' +
        '<div class="row" style="margin-top:12px;">' +
          '<button type="button" class="btn btn-primary" id="btnModalRedeem">立即核销</button>' +
          '<button type="button" class="btn" id="btnClosePay">关闭</button>' +
        '</div>';
      modal.hidden = false;
      document.getElementById('btnClosePay').addEventListener('click', function () { modal.hidden = true; });
      document.getElementById('btnModalRedeem').addEventListener('click', function () {
        var code = document.getElementById('modalRedeemInput').value.trim();
        var msg = document.getElementById('modalRedeemMsg');
        msg.className = 'alert alert-info'; msg.textContent = '正在核销…'; msg.hidden = false;
        api('/api/billing/redeem', { method: 'POST', body: { code: code, returnTo: returnTo } })
          .then(function (d) {
            msg.className = 'alert alert-ok';
            msg.textContent = '兑换成功！' + d.order.productName + '（+' + d.order.creditsAmount + ' 积分）已到账，当前可用 ' + d.balance.available + ' 积分。';
            loadMe().then(function () { render(); });
          }).catch(function (e) {
            msg.className = 'alert alert-danger'; msg.textContent = e.message; msg.hidden = false;
          });
      });
      return;
    }

    body.innerHTML = '<p class="card-sub">正在创建订单…</p>';
    modal.hidden = false;

    api('/api/billing/orders', { method: 'POST', body: { productId: productId, channel: 'sandbox', returnTo: returnTo } })
      .then(function (d) {
        var o = d.order;
        var pay = d.payment;
        body.innerHTML =
          '<p style="margin:6px 0;">商品：<strong>' + esc(o.productName) + '</strong></p>' +
          '<p style="margin:6px 0;">订单号：<span class="mono">' + esc(o.id) + '</span></p>' +
          '<p style="margin:6px 0;">实付金额：<span class="n-money">' + esc(fenToYuan(o.amountFen)) + '</span>（到账 <span class="n-credit">' + esc(o.creditsAmount) + '</span> 积分）</p>' +
          '<div class="alert alert-info" style="margin-top:12px;">' + esc(pay.checkoutHint || '') + '</div>' +
          '<div id="payStatusMsg" class="alert alert-ok" hidden></div>' +
          '<div class="row" style="margin-top:14px;">' +
            '<button type="button" class="btn btn-primary" id="btnSimPay">模拟扫码支付回调</button>' +
            '<button type="button" class="btn" id="btnPollOrder">主动查单</button>' +
            '<button type="button" class="btn" id="btnClosePay">关闭</button>' +
          '</div>';
        document.getElementById('btnClosePay').addEventListener('click', function () { modal.hidden = true; });
        document.getElementById('btnSimPay').addEventListener('click', function () {
          fetch((BASE || '') + '/api/payments/webhook/sandbox', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', 'X-Sandbox-Signature': pay.webhookSign },
            body: pay.webhookPayload
          }).then(function (r) { return r.json(); }).then(function (res) {
            var sm = document.getElementById('payStatusMsg');
            if (!res.ok) { sm.className = 'alert alert-danger'; sm.textContent = res.error || '回调失败'; sm.hidden = false; return; }
            sm.className = 'alert alert-ok';
            sm.textContent = '支付回调验签成功，积分已入账！';
            sm.hidden = false;
            loadMe().then(function () {
              if (returnTo && returnTo !== window.location.pathname) {
                setTimeout(function () { window.location.href = returnTo; }, 700);
              } else {
                render();
              }
            });
          });
        });
        document.getElementById('btnPollOrder').addEventListener('click', function () {
          api('/api/billing/orders/' + encodeURIComponent(o.id)).then(function (r) {
            var sm = document.getElementById('payStatusMsg');
            sm.className = r.order.status === 'paid' ? 'alert alert-ok' : 'alert alert-warn';
            sm.textContent = '订单当前状态：' + r.order.status + '（可用余额 ' + r.balance.available + ' 积分）';
            sm.hidden = false;
            if (r.order.status === 'paid') loadMe();
          });
        });
      })
      .catch(function (e) {
        body.innerHTML = '<div class="alert alert-danger">' + esc(e.message) + '</div><button type="button" class="btn" id="btnClosePayErr">关闭</button>';
        document.getElementById('btnClosePayErr').addEventListener('click', function () { modal.hidden = true; });
      });
  }

  function renderAccount(root) {
    if (!state.actor || !state.actor.loggedIn) {
      root.innerHTML = '<div class="card auth-shell"><h2>请先登录</h2><p class="card-sub">登录后可查看统一余额批次、月度订阅状态及账号安全操作。</p><a class="btn btn-primary" href="' + esc((BASE || '') + '/login?return_to=/college/account') + '">前往登录</a></div>';
      return;
    }
    root.innerHTML = '<div class="card"><p class="card-sub">正在加载账户详情…</p></div>';
    api('/api/account/summary').then(function (d) {
      var act = d.actor;
      var bal = act.balance;
      var sub = act.subscription;
      var grantRows = (d.grants || []).map(function (g) {
        return '<tr>' +
          '<td>' + esc(g.sourceType) + '</td>' +
          '<td class="mono">' + esc(g.availableCredits) + ' / ' + esc(g.initialCredits) + '</td>' +
          '<td class="mono">' + esc(g.frozenCredits) + '</td>' +
          '<td>' + esc(g.expiresAtBj || '永久有效') + '</td>' +
          '<td><span class="badge ' + (g.status === 'active' ? 'badge-ok' : 'badge-soft') + '">' + esc(g.status) + '</span></td>' +
          '<td>' + esc(g.note) + '</td>' +
        '</tr>';
      }).join('') || '<tr><td colspan="6" style="color:var(--muted);">暂无积分批次记录</td></tr>';

      var subBlock = sub
        ? '<p style="margin:6px 0;">状态：<span class="badge ' + (sub.status === 'active' ? 'badge-ok' : 'badge-soft') + '">' + esc(sub.status) + '</span> · 本期有效至北京时间 <strong>' + esc(sub.currentPeriodEndBj) + '</strong>（锚定每月 ' + esc(sub.anchorDay) + ' 日）</p>' +
          '<p style="margin:6px 0;color:var(--muted);font-size:13px;">自动续费状态：' + (sub.autoRenew ? '已开启' : '未开启（当前为手动按月续期模式）') + '</p>' +
          '<div class="row" style="margin-top:10px;">' +
            '<a class="btn btn-primary btn-sm" href="' + esc((BASE || '') + '/billing') + '" data-route="/billing">手动续购下一周期</a>' +
            (sub.autoRenew ? '<button type="button" class="btn btn-sm" id="btnCancelRenew">取消自动续费</button>' : '') +
          '</div>'
        : '<p class="card-sub">尚未开通月度订阅。月订阅 ¥49/月发放 10000 通用积分。</p><a class="btn btn-primary btn-sm" href="' + esc((BASE || '') + '/billing') + '" data-route="/billing">前往开通月度订阅</a>';

      root.innerHTML =
        '<div class="grid-2" style="margin-bottom:20px;">' +
          '<div class="card">' +
            '<div class="balance-label">可用总积分 · ' + esc(act.user.email) + '</div>' +
            '<div class="balance-big"><span class="n-credit">' + esc(bal.available) + '</span></div>' +
            '<div class="balance-meta">' +
              '<div>月度积分：<span class="n-credit">' + esc(bal.monthlyAvailable) + '</span>' + (bal.nearestExpiryBj ? ('（最近到期 ' + esc(bal.nearestExpiryBj) + '）') : '') + '</div>' +
              '<div>永久积分：<span class="n-credit">' + esc(bal.permanentAvailable) + '</span> · 补偿积分：<span class="n-credit">' + esc(bal.compensateAvailable) + '</span></div>' +
              '<div>冻结中：<strong>' + esc(bal.frozen) + '</strong>（进行中任务 ' + esc(d.activeReservations) + ' 个）</div>' +
            '</div>' +
            '<div class="row" style="margin-top:14px;">' +
              '<a class="btn btn-primary btn-sm" href="' + esc((BASE || '') + '/billing') + '" data-route="/billing">充值 / 兑换码</a>' +
              '<button type="button" class="btn btn-sm" id="btnLogoutAll">退出全部设备</button>' +
            '</div>' +
          '</div>' +
          '<div class="card">' +
            '<h3>月度订阅</h3>' + subBlock +
            '<hr style="border:none;border-top:1px solid var(--border);margin:16px 0;">' +
            '<h3>账号安全与生命周期</h3>' +
            '<div class="row">' +
              '<a class="btn btn-sm" href="' + esc((BASE || '') + '/deactivate') + '" data-route="/deactivate">停用账号（可恢复）</a>' +
              '<a class="btn btn-sm" style="color:var(--danger);" href="' + esc((BASE || '') + '/delete') + '" data-route="/delete">永久删除账号</a>' +
            '</div>' +
          '</div>' +
        '</div>' +
        '<div class="card">' +
          '<h3>积分批次明细（按扣减优先级排序）</h3>' +
          '<div class="table-wrap"><table><thead><tr><th>来源</th><th>可用/初始</th><th>冻结</th><th>有效期（北京时间）</th><th>状态</th><th>说明</th></tr></thead><tbody>' + grantRows + '</tbody></table></div>' +
        '</div>';

      document.getElementById('btnLogoutAll').addEventListener('click', function () {
        api('/api/auth/logout-all', { method: 'POST', body: {} }).then(function () { return loadMe(); }).then(function () { navigate('/'); });
      });
      var cancelBtn = document.getElementById('btnCancelRenew');
      if (cancelBtn) {
        cancelBtn.addEventListener('click', function () {
          api('/api/account/subscription/auto-renew', { method: 'POST', body: { autoRenew: false } }).then(function () { render(); });
        });
      }
    });
  }

  function renderLedger(root) {
    if (!state.actor || !state.actor.loggedIn) {
      root.innerHTML = '<div class="card auth-shell"><h2>请先登录查看账单</h2><a class="btn btn-primary" href="' + esc((BASE || '') + '/login?return_to=/college/ledger') + '">前往登录</a></div>';
      return;
    }
    root.innerHTML =
      '<div class="card" style="margin-bottom:20px;">' +
        '<h2>账单与积分消费明细</h2>' +
        '<div class="row" style="margin-bottom:14px;">' +
          '<select id="fltApp" class="select" style="max-width:200px;"><option value="all">全部工具</option><option value="college-hub">科研中心</option><option value="citation-check">论文引用核查</option><option value="nsfc-radar">国自然雷达</option><option value="figure-studio">科研插画</option><option value="poster-studio">学术海报</option></select>' +
          '<select id="fltKind" class="select" style="max-width:180px;"><option value="all">全部类型</option><option value="grant">发放/充值</option><option value="consume">任务消耗</option><option value="refund_task">任务退回</option><option value="compensate">跨期补偿</option><option value="expire">到期失效</option><option value="order_refund">订单退款</option><option value="admin_adjust">人工调账</option></select>' +
          '<button type="button" class="btn btn-primary btn-sm" id="btnFltGo">筛选</button>' +
        '</div>' +
        '<div class="table-wrap"><table><thead><tr><th>时间（北京时间）</th><th>工具</th><th>类型</th><th>变动</th><th>变动后可用</th><th>说明</th></tr></thead><tbody id="ledgerTbody"><tr><td colspan="6">加载中…</td></tr></tbody></table></div>' +
      '</div>' +
      '<div class="card">' +
        '<h3>我的订单记录</h3>' +
        '<div class="table-wrap"><table><thead><tr><th>订单号</th><th>商品</th><th>实付</th><th>积分</th><th>通道</th><th>状态</th><th>时间</th></tr></thead><tbody id="ordersTbody"><tr><td colspan="7">加载中…</td></tr></tbody></table></div>' +
      '</div>';

    function fetchLedger() {
      var appId = document.getElementById('fltApp').value;
      var kind = document.getElementById('fltKind').value;
      api('/api/account/ledger?appId=' + encodeURIComponent(appId) + '&kind=' + encodeURIComponent(kind)).then(function (d) {
        var tb = document.getElementById('ledgerTbody');
        tb.innerHTML = (d.items || []).map(function (it) {
          var cls = it.delta >= 0 ? 'delta-pos' : 'delta-neg';
          var sign = it.delta >= 0 ? ('+' + it.delta) : String(it.delta);
          return '<tr><td class="mono">' + esc(it.createdAtBj) + '</td><td>' + esc(it.appId) + '</td><td>' + esc(it.kind) + '</td><td class="mono ' + cls + '">' + esc(sign) + '</td><td class="mono"><span class="n-credit">' + esc(it.availableAfter) + '</span></td><td>' + esc(it.note) + '</td></tr>';
        }).join('') || '<tr><td colspan="6" style="color:var(--muted);">暂无匹配的流水记录</td></tr>';
      });
    }

    document.getElementById('btnFltGo').addEventListener('click', fetchLedger);
    fetchLedger();
    api('/api/account/summary').then(function (d) {
      var ob = document.getElementById('ordersTbody');
      ob.innerHTML = (d.orders || []).map(function (o) {
        return '<tr><td class="mono">' + esc(o.id) + '</td><td>' + esc(o.productName) + '</td><td><span class="n-money">' + esc(fenToYuan(o.amountFen)) + '</span></td><td><span class="n-credit">' + esc(o.creditsAmount) + '</span></td><td>' + esc(o.payChannel) + '</td><td><span class="badge ' + (o.status === 'paid' ? 'badge-ok' : 'badge-soft') + '">' + esc(o.status) + '</span></td><td class="mono">' + esc(o.createdAtBj) + '</td></tr>';
      }).join('') || '<tr><td colspan="7" style="color:var(--muted);">暂无订单记录</td></tr>';
    });
  }

  function renderDeactivate(root) {
    if (!state.actor || !state.actor.loggedIn) {
      root.innerHTML = '<div class="card auth-shell"><h2>请先登录</h2><a class="btn btn-primary" href="' + esc((BASE || '') + '/login') + '">前往登录</a></div>';
      return;
    }
    var bal = state.actor.balance;
    root.innerHTML =
      '<div class="card auth-shell">' +
        '<h2>停用账号（可恢复）</h2>' +
        '<div class="alert alert-warn">' +
          '停用后将立即注销所有设备会话、关闭自动续费、禁止新建消费任务。<br>' +
          '• 您的 <strong>' + esc(bal.permanentAvailable) + '</strong> 永久积分将长期保留。<br>' +
          '• 已购月度周期与 <strong>' + esc(bal.monthlyAvailable) + '</strong> 月度积分按原自然日历继续计时，到期自动失效。<br>' +
          '• 随时可通过同一邮箱再次登录验证恢复原账号（不重发赠分）。' +
        '</div>' +
        '<div id="deactAlert" class="alert alert-info" hidden></div>' +
        '<div class="field"><label>向当前邮箱 ' + esc(state.actor.user.email) + ' 发送确认验证码</label>' +
          '<div class="row-nowrap">' +
            '<input id="deactCode" class="input mono" maxlength="6" placeholder="6 位验证码">' +
            '<button type="button" class="btn" id="btnSendDeact">发送验证码</button>' +
          '</div>' +
        '</div>' +
        '<button type="button" class="btn btn-danger" id="btnDoDeact" style="width:100%;">确认停用账号</button>' +
      '</div>';

    var al = document.getElementById('deactAlert');
    function show(cls, msg) { al.className = 'alert ' + cls; al.textContent = msg; al.hidden = !msg; }
    document.getElementById('btnSendDeact').addEventListener('click', function () {
      api('/api/auth/send-code', { method: 'POST', body: { purpose: 'deactivate' } })
        .then(function (d) { show('alert-ok', '验证码已发送。' + (d.devCode ? (' [本地开发验证码: ' + d.devCode + ']') : '')); })
        .catch(function (e) { show('alert-danger', e.message); });
    });
    document.getElementById('btnDoDeact').addEventListener('click', function () {
      api('/api/account/deactivate', { method: 'POST', body: { code: document.getElementById('deactCode').value.trim() } })
        .then(function (d) {
          show('alert-ok', d.message);
          loadMe().then(function () { setTimeout(function () { navigate('/'); }, 900); });
        }).catch(function (e) { show('alert-danger', e.message); });
    });
  }

  function renderDelete(root) {
    if (!state.actor || !state.actor.loggedIn) {
      root.innerHTML = '<div class="card auth-shell"><h2>请先登录</h2><a class="btn btn-primary" href="' + esc((BASE || '') + '/login') + '">前往登录</a></div>';
      return;
    }
    var bal = state.actor.balance;
    root.innerHTML =
      '<div class="card auth-shell">' +
        '<h2>永久删除账号</h2>' +
        '<div class="alert alert-danger">' +
          '<strong>此操作不可恢复！</strong>永久删除后将注销所有会话、清零未消耗的 <strong>' + esc(bal.available) + '</strong> 积分与剩余订阅权益，并解除您的邮箱与个人数据关联（脱敏交易财务流水按审计规范保留）。若您日后可能回来，请选择「停用账号（可恢复）」。' +
        '</div>' +
        '<div id="delAlert" class="alert alert-info" hidden></div>' +
        '<div class="field"><label>向当前邮箱 ' + esc(state.actor.user.email) + ' 发送删除确认验证码</label>' +
          '<div class="row-nowrap">' +
            '<input id="delCode" class="input mono" maxlength="6" placeholder="6 位验证码">' +
            '<button type="button" class="btn" id="btnSendDel">发送验证码</button>' +
          '</div>' +
        '</div>' +
        '<div class="field"><label>请输入「确认永久删除」</label><input id="delConfirmText" class="input" placeholder="确认永久删除"></div>' +
        '<button type="button" class="btn btn-danger" id="btnDoDel" style="width:100%;">永久删除账号</button>' +
      '</div>';

    var al = document.getElementById('delAlert');
    function show(cls, msg) { al.className = 'alert ' + cls; al.textContent = msg; al.hidden = !msg; }
    document.getElementById('btnSendDel').addEventListener('click', function () {
      api('/api/auth/send-code', { method: 'POST', body: { purpose: 'delete' } })
        .then(function (d) { show('alert-ok', '验证码已发送。' + (d.devCode ? (' [本地开发验证码: ' + d.devCode + ']') : '')); })
        .catch(function (e) { show('alert-danger', e.message); });
    });
    document.getElementById('btnDoDel').addEventListener('click', function () {
      api('/api/account/delete', { method: 'POST', body: { code: document.getElementById('delCode').value.trim(), confirmText: document.getElementById('delConfirmText').value.trim() } })
        .then(function (d) {
          show('alert-ok', d.message);
          loadMe().then(function () { setTimeout(function () { navigate('/'); }, 900); });
        }).catch(function (e) { show('alert-danger', e.message); });
    });
  }

  function render() {
    renderTopbar();
    var root = document.getElementById('appRoot');
    var p = routePath();
    if (p === '/login') renderLogin(root);
    else if (p === '/register') renderRegister(root);
    else if (p === '/recover') renderRecover(root);
    else if (p === '/billing') renderBilling(root);
    else if (p === '/account') renderAccount(root);
    else if (p === '/ledger') renderLedger(root);
    else if (p === '/deactivate') renderDeactivate(root);
    else if (p === '/delete') renderDelete(root);
    else renderHome(root);
  }

  document.addEventListener('click', function (ev) {
    var a = ev.target.closest('a[data-route]');
    if (!a) return;
    ev.preventDefault();
    var rt = a.getAttribute('data-route');
    navigate(rt);
  });
  window.addEventListener('popstate', render);
  window.addEventListener('pageshow', function (ev) {
    if (ev.persisted && routePath() === '/billing') loadMe().then(render);
  });

  loadMe().then(render).catch(function (e) {
    document.getElementById('appRoot').innerHTML = '<div class="card"><div class="alert alert-danger">加载失败：' + esc(e.message) + '</div></div>';
  });
})();

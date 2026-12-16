(function () {
  'use strict';

  var state = {
    q: '',
    dept: 'all',
    category: 'all',
    minAmount: 0,
    maxAmount: 0,
    year: 'all',
    view: 'l1',
    limit: 40
  };

  var DEPT_VAR = {
    A: 'var(--dept-A)', B: 'var(--dept-B)', C: 'var(--dept-C)',
    D: 'var(--dept-D)', E: 'var(--dept-E)', F: 'var(--dept-F)',
    G: 'var(--dept-G)', H: 'var(--dept-H)', T: 'var(--dept-T)'
  };
  var DIGIT_TO_DEPT = {
    '1': 'A', '2': 'B', '3': 'C', '4': 'D',
    '5': 'E', '6': 'F', '7': 'G', '8': 'H',
    '9': 'T', 'U': 'T', 'T': 'T', 'W': 'T'
  };

  var activeCtrl = null;
  var activeKey = '';
  var hasResults = false;
  var queryPrice = 10;
  var passUser = null;
  var accountReady = Promise.resolve();
  var passes = new Map();
  var expiryTimer;
  var pageState = {
    shown: { l1: 0, l2: 0, l3: 0, l4: 0 },
    total: { l1: 0, l2: 0, l3: 0, l4: 0 }
  };

  function $(id) { return document.getElementById(id); }

  function esc(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function fmtNum(n) {
    return Number(n || 0).toLocaleString('zh-CN');
  }

  function resultTitle(raw, rank) {
    if (!rank || !rank.terms || !rank.terms.length) return esc(raw);
    var terms = rank.terms.slice().sort(function (a, b) { return b.length - a.length; });
    var pattern = terms.map(function (term) {
      return term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }).join('|');
    return raw.split(new RegExp('(' + pattern + ')', 'ig')).map(function (part, i) {
      return i % 2 ? '<mark>' + esc(part) + '</mark>' : esc(part);
    }).join('');
  }

  function starRating(rank) {
    if (!rank) return '';
    var icons = '';
    for (var i = 0; i < 5; i++) {
      icons += '<svg viewBox="0 0 24 24" class="' + (i < rank.stars ? 'filled' : 'empty') +
        '"><path d="M12 2 15 8.5 22 9.3 16.8 14.2 18.2 21.4 12 17.8 5.8 21.4 7.2 14.2 2 9.3 9 8.5Z"/></svg>';
    }
    return '<div class="relevance"><span class="stars" role="img" aria-label="相关度 ' +
      rank.stars + ' 星，共 5 星">' + icons + '</span><small>' + esc(rank.label) + '</small></div>';
  }

  function cardStart(layer, item) {
    return '<article class="rcard rcard-' + layer + '">' + starRating(item.relevance) + '<div class="rcard-main">';
  }

  function renderSegmentedGrant(gid) {
    var id = String(gid || '').trim().toUpperCase();
    if (id.length < 7) return '<span class="mono">' + esc(id) + '</span>';
    var p1 = id.slice(0, 1);
    var p23 = id.slice(1, 3);
    var p4 = id.slice(3, 4);
    var rest = id.slice(4);
    var dc = DIGIT_TO_DEPT[p1] || 'T';
    var col = DEPT_VAR[dc] || 'var(--dept-F)';
    return '<button type="button" class="grant-badge" data-decode="' + esc(id) + '" style="--c:' + col + '" title="点击破译 8 位基金批准号 ' + esc(id) + '">' +
      '<i class="g-dept">' + esc(p1) + '</i>' +
      '<i class="g-year">' + esc(p23) + '</i>' +
      '<i class="g-cat">' + esc(p4) + '</i>' +
      '<i class="g-seq">' + esc(rest) + '</i>' +
      '</button>';
  }

  function showToast(msg) {
    var t = $('toast');
    t.textContent = msg;
    t.hidden = false;
    clearTimeout(showToast._timer);
    showToast._timer = setTimeout(function () { t.hidden = true; }, 3600);
  }

  /* ============ THEME SWITCHER ============ */
  function initTheme() {
    var sw = $('themeSwitch');
    var pref = localStorage.getItem('nsfc-theme') || 'system';

    function apply(mode) {
      pref = mode;
      try { localStorage.setItem('nsfc-theme', mode); } catch (_) {}
      var dark = mode === 'dark' || (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
      document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light');
      sw.querySelectorAll('button[data-theme-opt]').forEach(function (btn) {
        btn.setAttribute('aria-checked', btn.dataset.themeOpt === mode ? 'true' : 'false');
      });
    }

    apply(pref);
    sw.addEventListener('click', function (e) {
      var btn = e.target.closest('button[data-theme-opt]');
      if (btn) apply(btn.dataset.themeOpt);
    });
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () {
      if (pref === 'system') apply('system');
    });
  }

  /* ============ URL STATE SYNC ============ */
  function readURLParams() {
    var sp = new URLSearchParams(window.location.search);
    if (sp.has('q')) state.q = sp.get('q') || '';
    if (sp.has('dept')) state.dept = sp.get('dept') || 'all';
    if (sp.has('category')) state.category = sp.get('category') || 'all';
    if (sp.has('year')) state.year = sp.get('year') || 'all';
    state.minAmount = Number(sp.get('min_amount')) || 0;
    state.maxAmount = Number(sp.get('max_amount')) || 0;
    state.view = validView(sp.get('view'));
    $('qInput').value = state.q;
    $('clearBtn').hidden = !state.q;
    syncFilterButtons();
    syncViewTabs();
  }

  function writeURLParams() {
    var sp = new URLSearchParams();
    if (state.q) sp.set('q', state.q);
    if (state.dept !== 'all') sp.set('dept', state.dept);
    if (state.category !== 'all') sp.set('category', state.category);
    if (state.year !== 'all') sp.set('year', state.year);
    if (state.minAmount > 0) sp.set('min_amount', String(state.minAmount));
    if (state.maxAmount > 0) sp.set('max_amount', String(state.maxAmount));
    if (state.view !== 'l1') sp.set('view', state.view);
    var qs = sp.toString();
    var next = window.location.pathname + (qs ? '?' + qs : '');
    window.history.replaceState(null, '', next);
  }

  function syncFilterButtons() {
    document.querySelectorAll('.fgroup[data-filter]').forEach(function (grp) {
      var key = grp.dataset.filter;
      var cur = 'all';
      if (key === 'dept') cur = state.dept;
      else if (key === 'category') cur = state.category;
      else if (key === 'year') cur = state.year;
      else if (key === 'amountBand') {
        if (state.minAmount === 0 && state.maxAmount === 35) cur = '0-35';
        else if (state.minAmount === 36 && state.maxAmount === 80) cur = '36-80';
        else if (state.minAmount === 100) cur = '100-9999';
        else cur = 'all';
      }
      grp.querySelectorAll('.fchip').forEach(function (btn) {
        var on = btn.dataset.val === cur;
        btn.classList.toggle('on', on);
        btn.setAttribute('aria-checked', on ? 'true' : 'false');
      });
    });

    document.querySelectorAll('#hotWords button').forEach(function (b) {
      b.classList.toggle('active', b.dataset.q === state.q && state.q !== '');
    });

    var hasFilter = state.dept !== 'all' || state.category !== 'all' || state.year !== 'all' || state.minAmount > 0 || state.maxAmount > 0;
    $('resetAllBtn').hidden = !hasFilter;
  }

  function validView(view) {
    return ['l1', 'l2', 'l3', 'l4'].includes(view) ? view : 'l1';
  }

  function syncViewTabs() {
    document.querySelectorAll('#viewSwitch .vtab').forEach(function (btn) {
      var on = btn.dataset.view === state.view;
      btn.setAttribute('aria-selected', String(on));
      btn.tabIndex = on ? 0 : -1;
      $(btn.getAttribute('aria-controls')).hidden = !on;
    });
  }

  /* ============ OVERVIEW & SYNC STATUS ============ */
  function loadOverview() {
    fetch('./api/overview')
      .then(function (r) { return r.json(); })
      .then(function (ov) {
        $('kpiPub').textContent = fmtNum(ov.publicCount);
        $('kpiPg').textContent = fmtNum(ov.paperGrantCount);
        $('kpiGl').textContent = fmtNum(ov.guidelineCount);
        $('kpiBm').textContent = fmtNum(ov.benchmarkCount);
        if ($('kpiPgSub') && ov.paper2026Count) {
          $('kpiPgSub').textContent = '含 2026 新号 ' + fmtNum(ov.paper2026Count) + ' 条';
        }

        if (ov.syncStates && ov.syncStates.length) {
          var latest = 0;
          ov.syncStates.forEach(function (s) {
            if (s.lastSyncUnix > latest) latest = s.lastSyncUnix;
          });
          if (latest > 0) {
            var mins = Math.max(1, Math.round((Date.now() / 1000 - latest) / 60));
            var txt = mins < 60 ? ('已同步 · ' + mins + ' 分钟前') : ('已同步 · ' + Math.round(mins / 60) + ' 小时前');
            $('syncText').textContent = txt;
          }
        }
      })
      .catch(function () {});
  }

  function triggerSync() {
    var pill = $('syncPill');
    if (pill.classList.contains('is-syncing')) return;
    pill.classList.add('is-syncing');
    var prev = $('syncText').textContent;
    $('syncText').textContent = '正在巡检增量…';

    fetch('./api/sync', { method: 'POST' })
      .then(function (r) { return r.json(); })
      .then(function (rep) {
        pill.classList.remove('is-syncing');
        showToast(rep.message || '增量巡检完成');
        var added = (rep.guidelinesAdded || 0) + (rep.paperGrantsAdded || 0);
        $('syncText').textContent = added > 0 ? ('新增 +' + added + ' 条') : '刚刚已同步';
        if (added > 0) {
          loadOverview();
          if (hasResults && !activeCtrl) runRadarSearch();
        }
      })
      .catch(function () {
        pill.classList.remove('is-syncing');
        $('syncText').textContent = prev;
        showToast('巡检请求失败，请稍后重试');
      });
  }

  function handleBillingFailure(resStatus, data, actionDesc) {
    if (data && (data.code === 'DAILY_TRIAL_LIMIT' || data.code === 'ACCOUNT_CHANGED' || data.code === 'DEVICE_REQUIRED')) {
      $('searchReceipt').textContent = data.error;
      showToast(data.error);
      if (window.CollegeAccountBar) window.CollegeAccountBar.refresh();
      return true;
    }
    if (resStatus === 401 || (data && data.code === 'AUTH_REQUIRED')) {
      if (window.CollegeAccountBar) {
        window.CollegeAccountBar.saveDraft();
        window.CollegeAccountBar.openLogin((data && data.error) || '请先登录统一科研账号后进行' + (actionDesc || '检索'));
      }
      showToast((data && data.error) || '请先登录后再检索');
      return true;
    }
    if (resStatus === 402 || (data && data.code === 'INSUFFICIENT_CREDITS')) {
      var billURL = window.CollegeAccountBar ? window.CollegeAccountBar.buildHubLink('/billing') : '/college/billing';
      if (window.CollegeAccountBar) window.CollegeAccountBar.saveDraft();
      showToast((data && data.error) || '可用积分不足，请前往科研中心充值');
      var list1 = $('listL' + state.view.slice(1));
      if (list1) {
        list1.innerHTML = '<div class="empty-box">' + esc((data && data.error) || '可用积分不足') + ' · <a href="' + esc(billURL) + '">前往充值/订阅 →</a></div>';
      }
      return true;
    }
    return false;
  }

  /* ============ RADAR SEARCH & RENDERING ============ */
  // Filters affect the request, but only the keyword determines the 30-minute pass.
  function searchParams(q) {
    var sp = new URLSearchParams({
      q: q.trim(), dept: state.dept, category: state.category, year: state.year
    });
    if (state.minAmount > 0) sp.set('min_amount', String(state.minAmount));
    if (state.maxAmount > 0) sp.set('max_amount', String(state.maxAmount));
    return sp;
  }

  function searchKey(q) {
    return new URLSearchParams({ q: q.trim().toLowerCase() }).toString();
  }

  function updateSearchButton() {
    clearTimeout(expiryTimer);
    var btn = $('searchGoBtn');
    var key = searchKey($('qInput').value);
    var until = passes.get(key) || 0;
    var remaining = until * 1000 - Date.now();
    btn.disabled = !!activeCtrl;
    if (remaining > 0) {
      btn.textContent = '免费复查（' + new Date(until * 1000).toLocaleTimeString('zh-CN', {hour12: false}) + ' 前）';
      expiryTimer = setTimeout(updateSearchButton, remaining);
    } else {
      passes.delete(key);
      btn.innerHTML = '检索情报（<span class="n-credit">' + queryPrice + '</span> ' +
        (passUser === '' ? '体验分' : '积分') + '）';
    }
  }

  // Only check a restored page, never send unfinished text while typing.
  function restoreSearchPass(user) {
    var key = searchKey(state.q);
    fetch('./api/radar/pass?' + key, { credentials: 'same-origin' })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (data) {
        if (passUser === user && data && data.freeUntil > (passes.get(key) || 0)) {
          passes.set(key, data.freeUntil);
          updateSearchButton();
        }
      })
      .catch(function () {}); // The search still checks the pass on the server.
  }

  // Only a deliberate form submit can initiate a paid query.
  function runRadarSearch(action) {
    var key = searchKey(state.q);
    syncFilterButtons();
    if (action !== 'submit' && !hasResults && !passes.has(key)) return;
    var requestKey = searchParams(state.q).toString();
    if (activeKey === requestKey) return;
    writeURLParams();
    var sp = new URLSearchParams(requestKey);
    sp.set('limit', String(state.limit));
    if (action !== 'submit' || passes.has(key)) sp.set('free_only', '1');
    if (passUser === '') sp.set('guest_only', '1');

    if (activeCtrl) activeCtrl.abort();
    var ctrl = activeCtrl = new AbortController();
    activeKey = requestKey;
    if (moreObserver) moreObserver.disconnect();
    $('filterBar').inert = $('deptBars').inert = $('resetAllBtn').disabled = action === 'submit';
    updateSearchButton();
    $('searchReceipt').textContent = '';

    fetch('./api/radar?' + sp.toString(), {
      signal: ctrl.signal, credentials: 'same-origin',
      headers: window.CollegeAccountBar ? { 'X-Device-FP': window.CollegeAccountBar.getFP() } : {}
    })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (data) {
          if (ctrl.signal.aborted) return null;
          if (!r.ok) {
            if (data.code === 'PASS_EXPIRED') {
              passes.delete(key);
              $('searchReceipt').textContent = data.error;
            }
            if (!handleBillingFailure(r.status, data, '多维选题检索')) {
              showToast(data.error || '检索失败，请重试');
            }
            return null;
          }
          return data;
        });
      })
      .then(function (data) {
        if (!data || ctrl.signal.aborted) return;
        if (data.freeUntil) passes.set(key, data.freeUntil);
        if (data.credits && window.CollegeAccountBar) {
          window.CollegeAccountBar.updateBalance(data.credits);
        }
        hasResults = true;
        renderStrip(data);
        renderLayers(data);
        if (data.guest) {
          var note = data.guest.used ? '本次用去 ' + data.guest.used + ' 体验分' : '本次未扣分';
          $('searchReceipt').textContent = note + ' · 本设备剩余 ' + data.guest.remaining + ' 体验分';
          if (action === 'submit') showToast($('searchReceipt').textContent);
          if (window.CollegeAccountBar && data.guest.used) window.CollegeAccountBar.refresh();
        }
        if (data.credits) {
          var receipt = data.charged
            ? '本次已扣 ' + data.chargedCredits + ' 积分'
            : (action === 'submit' ? '同一关键词免费复查' : '免费筛选') + '，本次扣 0 积分';
          $('searchReceipt').textContent = receipt;
          if (action === 'submit') showToast(receipt + ' · 剩余 ' + data.credits.available + ' 积分');
        }
      })
      .catch(function (err) {
        if (err && err.name === 'AbortError') return;
        showToast('检索数据加载异常，请重试');
      })
      .finally(function () {
        if (activeCtrl !== ctrl) return;
        activeCtrl = null;
        activeKey = '';
        $('filterBar').inert = $('deptBars').inert = $('resetAllBtn').disabled = false;
        updateSearchButton();
      });
  }

  function renderStrip(data) {
    var a = data.analytics || {};
    var heading = state.q ? ('「' + state.q + '」四维选题情报研判') : '全库四维选题情报总览';
    if (state.dept !== 'all') heading += ' · ' + state.dept + ' 学部';
    $('stripFold').hidden = false;
    $('stripBody').hidden = $('stripFold').getAttribute('aria-expanded') === 'false';
    $('stripHeading').textContent = heading;
    $('stripTotalBadge').textContent = '命中 ' + fmtNum(a.totalHits) + ' 条';

    // 1. Department bars
    var dist = a.deptDistribution || [];
    var barsEl = $('deptBars');
    if (!dist.length) {
      barsEl.innerHTML = '<div class="empty-box">暂无学部命中分布，请尝试放宽关键词或筛选条件</div>';
    } else {
      var maxHits = dist[0].hits || 1;
      barsEl.innerHTML = dist.slice(0, 5).map(function (d, idx) {
        var w = Math.max(6, Math.round((d.hits / maxHits) * 100));
        var col = DEPT_VAR[d.code] || 'var(--indigo)';
        return '<button type="button" class="dept-bar' + (idx === 0 ? ' primary' : '') + '" data-pick-dept="' + esc(d.code) + '" style="--c:' + col + '" title="点击筛选 ' + esc(d.name) + '">' +
          '<span class="lbl"><i></i>' + esc(d.shortName) + '</span>' +
          '<span class="track"><span class="fill" style="width:' + w + '%"></span></span>' +
          '<span class="n">' + d.hits + ' (' + d.sharePct + '%)</span>' +
          '</button>';
      }).join('');
    }

    $('deptAdviceBox').innerHTML =
      '<div><strong>' + esc(a.primaryDeptAdvice || '') + '</strong></div>' +
      (a.crossDeptAdvice ? '<div>' + esc(a.crossDeptAdvice) + '</div>' : '');

    // 2. Funding buckets
    $('amtMedianNote').textContent = a.medianAmountWan
      ? ('中位 ' + a.medianAmountWan + '万 · 均值 ' + a.meanAmountWan + '万')
      : '无匹配经费样本';
    var bk = a.fundingBuckets || {};
    var b30 = bk.youth_30 || 0;
    var b50 = bk.general_50 || 0;
    var b200 = bk.key_200 || 0;
    var bMax = Math.max(1, b30, b50, b200);
    $('barTier30').style.width = Math.round((b30 / bMax) * 100) + '%';
    $('barTier50').style.width = Math.round((b50 / bMax) * 100) + '%';
    $('barTier200').style.width = Math.round((b200 / bMax) * 100) + '%';
    $('barTier30').parentElement.previousElementSibling.querySelector('span').textContent = '青年C包干 / 地区 · ' + b30 + ' 项';
    $('barTier50').parentElement.previousElementSibling.querySelector('span').textContent = '面上项目(40~55万) · ' + b50 + ' 项';
    $('barTier200').parentElement.previousElementSibling.querySelector('span').textContent = '重点/专项/人才(≥100万) · ' + b200 + ' 项';

    // Match the visible example to the literal gaps in its own template.
    var pats = a.titlePatterns || [];
    $('titleSample').textContent = '中文原题 ' + fmtNum(a.titleSampleCount) + ' 个';
    function patternHTML(p) {
      function fillPattern(parts) {
        var i = 0;
        return esc(p.pattern).replace(/…/g, function () {
          var cls = ['s-obj', 's-mtd', 's-end'][i];
          return '<em class="' + cls + '">' + esc(parts[i++]) + '</em>';
        });
      }
      var pattern = fillPattern(['A', 'B', 'C']);
      var example = fillPattern(p.parts);
      return '<div class="syntax-item">' +
        '<div class="syntax-top"><span>' + pattern + '</span><span class="syntax-cnt mono">' + fmtNum(p.count) + ' 题</span></div>' +
        '<div class="syntax-ex">' + example + '</div>' +
        '<div class="syntax-source">' + esc(p.source) + '</div>' +
        '<div class="syntax-prompt">' + esc(p.prompt) + '</div></div>';
    }
    $('syntaxList').innerHTML = pats.length
      ? pats.slice(0, 3).map(function (p) { return '<li>' + patternHTML(p) + '</li>'; }).join('') +
        (pats.length > 3 ? '<li><details><summary>其余 ' + (pats.length - 3) + ' 种结构</summary>' + pats.slice(3).map(patternHTML).join('') + '</details></li>' : '')
      : '<li class="syntax-item">' + (a.titleSampleCount ? '当前题名没有匹配到可对照的结构。' : '当前筛选没有可用于对照的中文项目题名。') + '</li>';

    var summary = $('matchSummary');
    var first = data.publicProjects && data.publicProjects[0];
    var lead = first && first.relevance && first.relevance.stars >= 4;
    var cards = [];
    if (lead) {
      cards.push('<div class="match-lead"><span>公开立项 · 优先看</span><strong>' +
        resultTitle(first.project_title, first.relevance) + '</strong></div>');
    }
    if (a.paperDOIs) {
      cards.push('<div class="match-counts"><span>论文基金号 · 按 DOI 去重</span><div>' +
        '<b>' + fmtNum(a.paperGrantHits) + '</b> 个批准号 <i>→</i> <b>' + fmtNum(a.paperDOIs) + '</b> 篇文献' +
        (a.multiGrantDOIs ? '<small>其中 ' + fmtNum(a.multiGrantDOIs) + ' 篇关联多个批准号</small>' : '') + '</div></div>');
    }
    summary.innerHTML = cards.join('');
    summary.hidden = !cards.length;
    var exp = a.expandedTermsSample || [];
    $('expandedHint').innerHTML = data.query
      ? '<span>按相关度从高到低排列 · 星级仅表示检索匹配程度</span>' +
        (exp.length > 1 ? '<details><summary>查看检索词示例</summary>' + exp.map(function (t) {
          return '<code>' + esc(t) + '</code>';
        }).join('') + '</details>' : '')
      : '';
  }

  function renderL1Card(p) {
    var col = DEPT_VAR[p.dept_code] || 'var(--indigo)';
    var amtClass = p.is_exact_amount ? 'amt-pill' : 'amt-pill est';
    var amtPrefix = p.is_exact_amount ? '' : '≈ ';
    return cardStart('l1', p) +
      '<div class="rcard-top">' +
        '<span class="dept-pill" style="--c:' + col + '">' + esc(p.dept_code) + ' 学部</span>' +
        '<span class="cat-pill">' + esc(p.category) + '</span>' +
        (p.subject_code ? '<span class="cat-pill mono">' + esc(p.subject_code) + '</span>' : '') +
        (p.is_masked ? '<span class="mask-pill" title="原高校喜报网页对核心分子/靶点做了 *** 保密脱敏">*** 原文脱敏</span>' : '') +
        '<span class="' + amtClass + '" title="' + (p.is_exact_amount ? '高校官方公布精确经费' : '按 2026 包干制或科学部标准校准') + '">' + amtPrefix + esc(p.amount_label) + '</span>' +
      '</div>' +
      '<h4 class="rcard-title">' + resultTitle(p.project_title, p.relevance) + '</h4>' +
      '<p class="rcard-meta">依托单位：<strong>' + esc(p.institution) + '</strong>' + (p.pi ? ' ｜ 负责人：' + esc(p.pi) : '') + '</p>' +
      '<div class="rcard-foot">' +
        (p.grant_id ? renderSegmentedGrant(p.grant_id) : '<span class="mono" style="color:var(--ink-3)">2026 集中期获批</span>') +
        (p.source_url ? '<a href="' + esc(p.source_url) + '" target="_blank" rel="noopener noreferrer">高校公开出处 ↗</a>' : '') +
      '</div>' +
    '</div></article>';
  }

  function renderL2Card(g) {
    return cardStart('l2', g) +
      '<div class="rcard-top">' +
        renderSegmentedGrant(g.grant_id) +
        '<span class="cat-pill">' + esc(g.year) + '立项 · ' + esc(g.category) + '</span>' +
        '<span class="amt-pill est">≈ ' + esc(g.amount_label) + '</span>' +
      '</div>' +
      '<h4 class="rcard-title">' + resultTitle(g.paper_title, g.relevance) + '</h4>' +
      '<p class="rcard-meta">' +
        (g.institutions ? '单位：<strong>' + esc(g.institutions) + '</strong> ｜ ' : '') +
        (g.authors ? '学者：' + esc(g.authors) + ' ｜ ' : '') +
        '<span class="mono">' + esc(g.pub_date) + ' 发表</span>' +
      '</p>' +
      '<div class="rcard-foot">' +
        '<span style="color:var(--teal);font-weight:600">' + esc(g.dept_name) + '</span>' +
        (g.paper_doi ? '<a href="' + esc(g.paper_doi) + '" target="_blank" rel="noopener noreferrer">文献 DOI 核验 ↗</a>' : '') +
      '</div>' +
    '</div></article>';
  }

  function renderL3Card(g) {
    var col = DEPT_VAR[g.dept_code] || 'var(--cinnabar)';
    return cardStart('l3', g) +
      '<div class="rcard-top">' +
        '<span class="dept-pill" style="--c:' + col + '">' + esc(g.dept_code) + ' 口</span>' +
        '<span class="cat-pill">' + esc(g.program_type) + '</span>' +
        '<span class="mono" style="font-size:11.5px;color:var(--ink-3)">' + esc(g.pub_date) + '</span>' +
        '<span class="price-stamp">' + esc(g.amount_label) + '</span>' +
      '</div>' +
      '<h4 class="rcard-title">' + resultTitle(g.title, g.relevance) + '</h4>' +
      (g.summary ? '<p class="rcard-meta">' + esc(g.summary.slice(0, 120)) + '…</p>' : '') +
      '<div class="rcard-foot">' +
        '<span class="mono" style="color:var(--cinnabar)">' + esc(g.year) + ' 官方风向标</span>' +
        '<a href="' + esc(g.url) + '" target="_blank" rel="noopener noreferrer">nsfc.gov.cn 指南原文 ↗</a>' +
      '</div>' +
    '</div></article>';
  }

  function renderL4Card(b) {
    return cardStart('l4', b) +
      '<div class="rcard-top">' +
        renderSegmentedGrant(b.grant_id) +
        '<span class="cat-pill">' + esc(b.year) + '–' + esc(b.end_year) + ' · ' + esc(b.category) + '</span>' +
        '<span class="amt-pill">' + esc(b.amount_wan) + '万 精确经费</span>' +
      '</div>' +
      '<h4 class="rcard-title">' + resultTitle(b.title, b.relevance) + '</h4>' +
      '<p class="rcard-meta">' +
        (b.institution ? '依托单位：<strong>' + esc(b.institution) + '</strong>' : '') +
        (b.pi ? ' ｜ 负责人：' + esc(b.pi) : '') +
        (b.outputs_count ? ' ｜ 已关联成果 <b class="mono">' + b.outputs_count + '</b> 篇' : '') +
      '</p>' +
    '</div></article>';
  }

  function buildLoadMoreHTML(layerKey) {
    var shown = pageState.shown[layerKey] || 0;
    var total = pageState.total[layerKey] || 0;
    if (shown >= total) return '';
    return '<div class="load-more-wrap">' +
      '<button type="button" class="load-more-btn" data-more="' + layerKey + '">' +
        '加载更多（已显示 <span class="mono">' + fmtNum(shown) + ' / ' + fmtNum(total) + '</span> 条）' +
      '</button>' +
    '</div>';
  }

  // Append to the page, retaining the button as a manual fallback.
  var moreObserver = window.IntersectionObserver && new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      var btn = entry.target;
      if (entry.isIntersecting && btn.isConnected && btn.dataset.more === state.view) {
        loadMoreLayer(btn.dataset.more, btn);
      }
    });
  }, { rootMargin: '500px 0px' });

  function loadMoreLayer(layerKey, btnEl) {
    if (btnEl.disabled || activeCtrl) return;
    if (moreObserver) moreObserver.unobserve(btnEl);
    var curOffset = pageState.shown[layerKey] || 0;
    var step = 60;
    if (btnEl) {
      btnEl.disabled = true;
      btnEl.textContent = '正在加载更多记录…';
    }
    var sp = searchParams(state.q);
    sp.set('layer', layerKey);
    sp.set('offset', String(curOffset));
    sp.set('limit', String(step));
    sp.set('free_only', '1');

    fetch('./api/radar?' + sp.toString(), { credentials: 'same-origin' })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (data) {
          if (!r.ok) {
            if (data.code === 'PASS_EXPIRED') {
              btnEl.textContent = '免费翻页已到期，请返回上方确认后重新检索';
              return null;
            }
            else handleBillingFailure(r.status, data, '翻页加载');
            throw new Error(data.error || 'load failed');
          }
          return data;
        });
      })
      .then(function (data) {
        if (!data || !btnEl.isConnected || activeCtrl) return;
        var listMap = { l1: 'listL1', l2: 'listL2', l3: 'listL3', l4: 'listL4' };
        var container = $(listMap[layerKey]);
        if (!container) return;
        var oldWrap = container.querySelector('.load-more-wrap');
        if (oldWrap) oldWrap.remove();

        var items = [];
        var html = '';
        if (layerKey === 'l1') {
          items = data.publicProjects || [];
          html = items.map(renderL1Card).join('');
        } else if (layerKey === 'l2') {
          items = data.paperGrants || [];
          html = items.map(renderL2Card).join('');
        } else if (layerKey === 'l3') {
          items = data.guidelines || [];
          html = items.map(renderL3Card).join('');
        } else if (layerKey === 'l4') {
          items = data.benchmarks || [];
          html = items.map(renderL4Card).join('');
        }
        pageState.shown[layerKey] += items.length;
        if (html) container.insertAdjacentHTML('beforeend', html);
        var moreHTML = buildLoadMoreHTML(layerKey);
        if (moreHTML && items.length) {
          container.insertAdjacentHTML('beforeend', moreHTML);
          if (moreObserver) moreObserver.observe(container.querySelector('[data-more]'));
        }
      })
      .catch(function () {
        if (btnEl) {
          btnEl.disabled = false;
          btnEl.textContent = '加载失败，点击重试';
        }
      });
  }

  function renderLayers(data) {
    var a = data.analytics || {};
    $('tabCnt1').textContent = fmtNum(a.publicHits);
    $('tabCnt2').textContent = fmtNum(a.paperGrantHits);
    $('tabCnt3').textContent = fmtNum(a.guidelineHits);
    $('tabCnt4').textContent = fmtNum(a.benchmarkHits);

    $('colCnt1').textContent = fmtNum(a.publicHits) + ' 项';
    $('colCnt2').textContent = fmtNum(a.paperGrantHits) + ' 条';
    $('colCnt3').textContent = fmtNum(a.guidelineHits) + ' 份';
    $('colCnt4').textContent = fmtNum(a.benchmarkHits) + ' 项';

    var pub = data.publicProjects || [];
    var pg = data.paperGrants || [];
    var gl = data.guidelines || [];
    var bm = data.benchmarks || [];

    pageState.shown = { l1: pub.length, l2: pg.length, l3: gl.length, l4: bm.length };
    pageState.total = {
      l1: a.publicHits || 0,
      l2: a.paperGrantHits || 0,
      l3: a.guidelineHits || 0,
      l4: a.benchmarkHits || 0
    };

    $('listL1').innerHTML = pub.length
      ? (pub.map(renderL1Card).join('') + buildLoadMoreHTML('l1'))
      : '<div class="empty-box">该条件下暂无高校公开中文真题（可切换到「论文基金号」或放宽筛选）</div>';

    $('listL2').innerHTML = pg.length
      ? (pg.map(renderL2Card).join('') + buildLoadMoreHTML('l2'))
      : '<div class="empty-box">该条件下暂无论文基金号命中记录</div>';

    $('listL3').innerHTML = gl.length
      ? (gl.map(renderL3Card).join('') + buildLoadMoreHTML('l3'))
      : '<div class="empty-box">该条件下暂无匹配的基金委专项/联合指南</div>';

    $('listL4').innerHTML = bm.length
      ? (bm.map(renderL4Card).join('') + buildLoadMoreHTML('l4'))
      : '<div class="empty-box">该条件下暂无历年结题底盘项目（若选了 2026 年份可切回“全部年份”对照历史基线）</div>';
    if (moreObserver) {
      document.querySelectorAll('[data-more]').forEach(function (btn) { moreObserver.observe(btn); });
    }
  }

  /* ============ 8-DIGIT GRANT DECODER DRAWER ============ */
  function openDecoder(grantId) {
    $('drawerBackdrop').hidden = false;
    $('decoderDrawer').hidden = false;
    if (grantId) {
      $('grantInput').value = grantId;
      runGrantDecode($('grantInput').value);
    }
    $('grantInput').focus();
  }

  function closeDecoder() {
    $('drawerBackdrop').hidden = true;
    $('decoderDrawer').hidden = true;
  }

  function runGrantDecode(rawId) {
    var id = String(rawId || '').trim();
    if (!id) return;
    fetch('./api/decode-grant?id=' + encodeURIComponent(id), { credentials: 'same-origin' })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (res) {
          if (!r.ok) {
            if (!handleBillingFailure(r.status, res, '8 位批准号破译')) {
              showToast(res.error || '破译失败，请重试');
            }
            return null;
          }
          return res;
        });
      })
      .then(function (res) {
        if (!res) return;
        if (res.credits && window.CollegeAccountBar) {
          window.CollegeAccountBar.updateBalance(res.credits);
        }
        var d = res.decoded || {};
        var box = $('decoderResult');
        if (!d.valid) {
          box.innerHTML = '<div class="empty-box" style="color:var(--cinnabar);border-color:var(--cinnabar)">' + esc(d.errorMessage || '批准号格式不正确') + '</div>';
          return;
        }
        var col = DEPT_VAR[d.deptCode] || 'var(--indigo)';
        var segs = d.segments || [];
        var heroHTML = '<div class="dec-hero-num">' +
          '<i style="background:' + col + ';color:#fff">' + esc(segs[0] ? segs[0].raw : '') + '</i>' +
          '<i style="background:var(--amber-soft);color:var(--amber)">' + esc(segs[1] ? segs[1].raw : '') + '</i>' +
          '<i style="background:var(--teal-soft);color:var(--teal)">' + esc(segs[2] ? segs[2].raw : '') + '</i>' +
          '<i style="background:var(--paper-2);color:var(--ink-2)">' + esc(segs[3] ? segs[3].raw : '') + '</i>' +
        '</div>';

        var listHTML = '<ul class="dec-seg-list">' + segs.map(function (sg) {
          return '<li>' +
            '<div class="dec-seg-top"><span>' + esc(sg.position) + '</span><code class="mono">' + esc(sg.raw) + '</code></div>' +
            '<div class="dec-seg-lbl">' + esc(sg.label) + '</div>' +
            '<div class="dec-seg-det">' + esc(sg.detail) + '</div>' +
          '</li>';
        }).join('') + '</ul>';

        var matches = [];
        (res.publicProjects || []).forEach(function (p) {
          matches.push('<div class="rcard rcard-l1"><div class="rcard-title">' + esc(p.project_title) + '</div><div class="rcard-meta">' + esc(p.institution) + ' · ' + esc(p.pi) + ' · ' + esc(p.amount_label) + '</div></div>');
        });
        (res.paperGrants || []).forEach(function (g) {
          matches.push('<div class="rcard rcard-l2"><div class="rcard-title">' + esc(g.paper_title) + '</div><div class="rcard-meta">' + esc(g.institutions) + ' · ' + esc(g.pub_date) + (g.paper_doi ? ' · <a href="' + esc(g.paper_doi) + '" target="_blank" rel="noopener">DOI ↗</a>' : '') + '</div></div>');
        });
        (res.benchmarks || []).forEach(function (b) {
          matches.push('<div class="rcard rcard-l4"><div class="rcard-title">' + esc(b.title) + '</div><div class="rcard-meta">' + esc(b.institution) + ' · ' + esc(b.pi) + ' · 精确批准经费 ' + esc(b.amount_wan) + '万</div></div>');
        });

        var matchHTML = '<div class="dec-matches"><h4>本雷达库内关联记录（' + matches.length + ' 条）</h4>' +
          (matches.length ? matches.join('') : '<div class="empty-box">该批准号已完成编码规则破译；目前尚未在公开论文或高校喜报样本中检出关联条目。</div>') +
          '</div>';

        box.innerHTML = heroHTML + listHTML + matchHTML;
      })
      .catch(function () {});
  }

  /* ============ EVENT BINDINGS ============ */
  function bindEvents() {
    $('searchForm').addEventListener('submit', function (e) {
      e.preventDefault();
      state.q = $('qInput').value.trim();
      $('clearBtn').hidden = !state.q;
      accountReady.then(function () { runRadarSearch('submit'); });
    });

    $('qInput').addEventListener('input', function () {
      var val = $('qInput').value.trim();
      $('clearBtn').hidden = !val;
      updateSearchButton();
    });

    $('clearBtn').addEventListener('click', function () {
      $('qInput').value = '';
      $('clearBtn').hidden = true;
      updateSearchButton();
      $('qInput').focus();
    });

    $('resetAllBtn').addEventListener('click', function () {
      state.dept = 'all';
      state.category = 'all';
      state.minAmount = 0;
      state.maxAmount = 0;
      state.year = 'all';
      runRadarSearch();
    });

    $('hotWords').addEventListener('click', function (e) {
      var btn = e.target.closest('button[data-q]');
      if (!btn) return;
      $('qInput').value = btn.dataset.q;
      $('clearBtn').hidden = false;
      updateSearchButton();
      $('qInput').focus();
    });

    $('filterBar').addEventListener('click', function (e) {
      var chip = e.target.closest('.fchip');
      if (!chip) return;
      var grp = chip.closest('.fgroup');
      if (!grp) return;
      var key = grp.dataset.filter;
      var val = chip.dataset.val;
      if (key === 'dept') state.dept = val;
      else if (key === 'category') state.category = val;
      else if (key === 'year') state.year = val;
      else if (key === 'amountBand') {
        if (val === '0-35') { state.minAmount = 0; state.maxAmount = 35; }
        else if (val === '36-80') { state.minAmount = 36; state.maxAmount = 80; }
        else if (val === '100-9999') { state.minAmount = 100; state.maxAmount = 0; }
        else { state.minAmount = 0; state.maxAmount = 0; }
      }
      runRadarSearch();
    });

    $('deptBars').addEventListener('click', function (e) {
      var bar = e.target.closest('[data-pick-dept]');
      if (!bar) return;
      var code = bar.dataset.pickDept;
      state.dept = (state.dept === code) ? 'all' : code;
      runRadarSearch();
    });

    $('viewSwitch').addEventListener('click', function (e) {
      var tab = e.target.closest('.vtab');
      if (!tab) return;
      var pinned = $('layersGrid').getBoundingClientRect().top < $('viewSwitch').getBoundingClientRect().bottom;
      state.view = tab.dataset.view;
      syncViewTabs();
      writeURLParams();
      if (pinned) {
        var delta = $('layersGrid').getBoundingClientRect().top - $('viewSwitch').getBoundingClientRect().bottom - 12;
        window.scrollBy({top: delta, behavior: 'instant'});
      }
    });
    $('viewSwitch').addEventListener('keydown', function (e) {
      var tabs = Array.from(this.querySelectorAll('[role=tab]'));
      var index = tabs.indexOf(e.target);
      if (e.key === 'ArrowRight') index = (index + 1) % tabs.length;
      else if (e.key === 'ArrowLeft') index = (index + tabs.length - 1) % tabs.length;
      else if (e.key === 'Home') index = 0;
      else if (e.key === 'End') index = tabs.length - 1;
      else return;
      e.preventDefault();
      tabs[index].focus({preventScroll: true});
      tabs[index].click();
    });

    $('stripFold').addEventListener('click', function () {
      var body = $('stripBody');
      var exp = $('stripFold').getAttribute('aria-expanded') === 'true';
      $('stripFold').setAttribute('aria-expanded', exp ? 'false' : 'true');
      $('stripFold').querySelector('span').textContent = exp ? '展开研判' : '收起研判';
      body.hidden = exp;
    });

    $('syncPill').addEventListener('click', triggerSync);

    // Decoder Drawer triggers
    $('decoderFab').addEventListener('click', function () { openDecoder(); });
    $('openDecoderTop').addEventListener('click', function () { openDecoder(); });
    $('decoderClose').addEventListener('click', closeDecoder);
    $('drawerBackdrop').addEventListener('click', closeDecoder);
    $('decodeRunBtn').addEventListener('click', function () { runGrantDecode($('grantInput').value); });
    $('grantInput').addEventListener('keydown', function (e) {
      if (e.key === 'Enter') {
        e.preventDefault();
        runGrantDecode($('grantInput').value);
      }
    });
    document.querySelector('.decoder-presets').addEventListener('click', function (e) {
      var b = e.target.closest('button[data-preset]');
      if (b) {
        $('grantInput').value = b.dataset.preset;
        runGrantDecode(b.dataset.preset);
      }
    });

    // Delegate click on any 8-digit grant badge or load-more button across L1/L2/L3/L4
    document.body.addEventListener('click', function (e) {
      var gb = e.target.closest('[data-decode]');
      if (gb) {
        openDecoder(gb.dataset.decode);
        return;
      }
      var mb = e.target.closest('[data-more]');
      if (mb) {
        loadMoreLayer(mb.dataset.more, mb);
      }
    });

    // Keyboard shortcuts: '/' focuses search, Esc closes drawer
    document.addEventListener('keydown', function (e) {
      if (e.key === '/' && document.activeElement.tagName !== 'INPUT' && document.activeElement.tagName !== 'TEXTAREA') {
        e.preventDefault();
        $('qInput').focus();
      } else if (e.key === 'Escape' && !$('decoderDrawer').hidden) {
        closeDecoder();
      }
    });

    var header = document.querySelector('.topbar');
    new ResizeObserver(function () {
      document.documentElement.style.setProperty('--topbar-height', header.offsetHeight + 'px');
    }).observe(header);
  }

  function renderIdlePrompt() {
    hasResults = false;
    if (moreObserver) moreObserver.disconnect();
    $('stripHeading').textContent = '全库四维选题情报总览';
    $('stripTotalBadge').textContent = '待检索';
    $('stripBody').hidden = true;
    $('stripFold').hidden = true;
    $('matchSummary').hidden = true;
    $('matchSummary').textContent = '';
    $('expandedHint').textContent = '';
    document.querySelectorAll('.vtab b, .lcount').forEach(function (el) { el.textContent = '0'; });
    $('searchReceipt').textContent = '';
    document.querySelectorAll('.card-list').forEach(function (list) {
      list.innerHTML = '<div class="empty-box">输入关键词并检索后，可在四个标签之间切换。筛选和切换标签不扣积分。</div>';
    });
  }

  initTheme();
  readURLParams();
  bindEvents();
  loadOverview();
  renderIdlePrompt();

  if (window.CollegeAccountBar && document.getElementById('college-account-bar')) {
    accountReady = window.CollegeAccountBar.init({
      appId: 'nsfc-radar',
      mountSelector: '#college-account-bar',
      meEndpoint: './api/me',
      sendCodeEndpoint: './api/auth/send-code',
      verifyCodeEndpoint: './api/auth/verify-code',
      logoutEndpoint: './api/auth/logout',
      primaryAction: 'query',
      defaultUnitPrice: 10,
      unitLabel: '次检索',
      getDraft: function () {
        return {
          q: $('qInput').value,
          dept: state.dept,
          category: state.category,
          minAmount: state.minAmount,
          maxAmount: state.maxAmount,
          year: state.year,
          view: state.view
        };
      },
      applyDraft: function (d) {
        if (!d) return;
        state.q = d.q || '';
        state.dept = d.dept || 'all';
        state.category = d.category || 'all';
        state.minAmount = d.minAmount || 0;
        state.maxAmount = d.maxAmount || 0;
        state.year = d.year || 'all';
        state.view = validView(d.view);
        $('qInput').value = state.q;
        $('clearBtn').hidden = !state.q;
        syncFilterButtons();
        syncViewTabs();
      },
      onUserSwitch: function () {
        if (activeCtrl) activeCtrl.abort();
        state.q = '';
        state.dept = 'all';
        state.category = 'all';
        state.minAmount = 0;
        state.maxAmount = 0;
        state.year = 'all';
        $('qInput').value = '';
        $('clearBtn').hidden = true;
        $('decoderResult').innerHTML = '';
        writeURLParams();
        syncFilterButtons();
        renderIdlePrompt();
      },
      onActorChange: function (actor) {
        var user = actor && actor.user ? actor.user.id : '';
        if (passUser !== user) {
          passUser = user;
          passes.clear();
          if (user || state.q) restoreSearchPass(user);
        }
        queryPrice = window.CollegeAccountBar.getUnitPrice();
        var hint = '';
        if (actor && !user) {
          hint = actor.trialGiftCredits >= queryPrice
            ? (actor.guestTrialNotice || '免登录可检索。') + '本设备剩余 ' + actor.trialGiftCredits + ' 体验分。'
            : '本设备体验分已领取或不足，登录可用账号积分。';
        } else if (actor && actor.balance && actor.balance.trialLimited) {
          hint = '受全站额度限制，' + actor.balance.trialLimited + ' 体验分暂不可用。付费积分可正常使用。';
        }
        $('trialPolicy').textContent = hint;
        updateSearchButton();
      }
    });
  }
})();

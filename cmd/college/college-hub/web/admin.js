(function () {
  'use strict';

  var BASE = window.__COLLEGE_HUB_BASE__ || '';

  function esc(s) {
    return String(s == null ? '' : s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  }

  function fenToYuan(fen) {
    var y = Number(fen || 0) / 100;
    return Number.isInteger(y) ? String(y) : y.toFixed(2);
  }

  function api(path, opts) {
    opts = opts || {};
    var headers = Object.assign({}, opts.headers || {});
    if (opts.body && typeof opts.body === 'object') {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.body);
    }
    return fetch((BASE || '') + path, Object.assign({ credentials: 'same-origin' }, opts, { headers: headers }))
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (d) {
          if (!r.ok) {
            var e = new Error(d.error || ('请求失败 ' + r.status));
            e.status = r.status;
            throw e;
          }
          return d;
        });
      });
  }

  function showLogin(msg) {
    document.getElementById('adminLoginCard').hidden = false;
    document.getElementById('adminDashboard').hidden = true;
    document.getElementById('btnAdminLogout').hidden = true;
    var err = document.getElementById('adminLoginErr');
    err.textContent = msg || '';
    err.hidden = !msg;
  }

  function renderDashboard(ov) {
    var trial = ov.dailyTrial;
    document.getElementById('adminLoginCard').hidden = true;
    document.getElementById('btnAdminLogout').hidden = false;
    var dash = document.getElementById('adminDashboard');
    dash.hidden = false;

    var pricingRows = (ov.pricingRules || []).map(function (r) {
      return '<tr>' +
        '<td class="mono">' + esc(r.appId) + '</td>' +
        '<td class="mono">' + esc(r.actionType) + '</td>' +
        '<td><input class="input mono" style="width:90px;padding:6px 8px;" type="number" min="0" value="' + esc(r.credits) + '" data-price-input="' + esc(r.appId + ':' + r.actionType) + '"></td>' +
        '<td><input class="input" style="padding:6px 8px;" value="' + esc(r.label) + '" data-label-input="' + esc(r.appId + ':' + r.actionType) + '"></td>' +
        '<td><button type="button" class="btn btn-sm btn-primary" data-save-price="' + esc(r.appId + ':' + r.actionType) + '">保存</button></td>' +
      '</tr>';
    }).join('');

    var prodOptions = (ov.products || []).map(function (p) {
      return '<option value="' + esc(p.id) + '">' + esc(p.name) + '（' + esc(p.creditsAmount) + ' 积分 / ¥' + esc(fenToYuan(p.amountFen)) + '）</option>';
    }).join('');

    var prodRows = (ov.products || []).map(function (p) {
      return '<tr>' +
        '<td class="mono">' + esc(p.id) + '</td>' +
        '<td>' + esc(p.productType) + '</td>' +
        '<td><input class="input" style="min-width:140px;padding:6px 8px;" value="' + esc(p.name) + '" data-pname="' + esc(p.id) + '"></td>' +
        '<td><input class="input mono" style="width:100px;padding:6px 8px;" type="number" value="' + esc(p.amountFen) + '" data-pfen="' + esc(p.id) + '"></td>' +
        '<td><input class="input mono" style="width:90px;padding:6px 8px;" type="number" value="' + esc(p.creditsAmount) + '" data-pcred="' + esc(p.id) + '"></td>' +
        '<td><button type="button" class="btn btn-sm btn-primary" data-save-prod="' + esc(p.id) + '" data-ptype="' + esc(p.productType) + '" data-pmonths="' + esc(p.durationMonths) + '" data-pdesc="' + esc(p.description) + '" data-psort="' + esc(p.sortOrder) + '">更新</button></td>' +
      '</tr>';
    }).join('');

    var orderRows = (ov.recentOrders || []).map(function (o) {
      var actBtn;
      if (o.status === 'paid' && o.payChannel === 'waffo') {
        actBtn = '<span class="badge badge-ok">已支付 · 退款请到 Waffo</span>';
      } else if (o.status === 'paid') {
        actBtn = '<button type="button" class="btn btn-sm" style="color:var(--danger);" data-refund-order="' + esc(o.id) + '">退款冲正</button>';
      } else if (o.status === 'pending' && o.payChannel === 'manual') {
        actBtn = '<button type="button" class="btn btn-sm btn-primary" data-confirm-order="' + esc(o.id) + '">确认到账</button>';
      } else {
        actBtn = '<span class="badge badge-soft">' + esc(o.status) + '</span>';
      }
      return '<tr>' +
        '<td class="mono">' + esc(o.id) + '</td>' +
        '<td>' + esc(o.userEmail || o.userId) + '</td>' +
        '<td>' + esc(o.productName) + '</td>' +
        '<td><span class="n-money">' + esc(fenToYuan(o.amountFen)) + '</span></td>' +
        '<td><span class="n-credit">' + esc(o.creditsAmount) + '</span></td>' +
        '<td>' + esc(o.payChannel) + '</td>' +
        '<td>' + actBtn + '</td>' +
      '</tr>';
    }).join('') || '<tr><td colspan="7" style="color:var(--muted);">暂无订单</td></tr>';

    var userRows = renderUserRows(ov.recentUsers || []);

    var codeRows = (ov.recentRedeemCodes || []).slice(0, 20).map(function (c) {
      return '<tr><td class="mono">' + esc(c.code) + '</td><td>' + esc(c.productName || c.productId) + '</td><td><span class="badge ' + (c.status === 'unused' ? 'badge-ok' : 'badge-soft') + '">' + esc(c.status) + '</span></td><td>' + esc(c.note) + '</td></tr>';
    }).join('') || '<tr><td colspan="4" style="color:var(--muted);">暂无兑换码</td></tr>';

    dash.innerHTML =
      '<div id="adminNotice" class="alert alert-ok" hidden></div>' +
      '<section class="grid-4" style="margin-bottom:20px;">' +
        '<div class="card"><div class="balance-label">用户总数（活跃 / 停用）</div><div class="kpi-num">' + esc(ov.totalUsers) + ' <small style="font-size:13px;color:var(--muted);">(' + esc(ov.activeUsers) + '/' + esc(ov.deactivatedUsers) + ')</small></div></div>' +
        '<div class="card"><div class="balance-label">平台可用 / 冻结积分</div><div class="kpi-num"><span class="n-credit">' + esc(ov.totalAvailableCredits) + '</span> <small style="font-size:13px;color:var(--muted);">/ <span class="n-credit">' + esc(ov.totalFrozenCredits) + '</span></small></div></div>' +
        '<div class="card"><div class="balance-label">累计已消耗积分</div><div class="kpi-num"><span class="n-credit">' + esc(ov.totalConsumedCredits) + '</span></div></div>' +
        '<div class="card"><div class="balance-label">已付订单金额 / 笔数</div><div class="kpi-num"><span class="n-money">' + esc(fenToYuan(ov.paidAmountFen)) + '</span> <small style="font-size:13px;color:var(--muted);">(' + esc(ov.paidOrdersCount) + ')</small></div></div>' +
      '</section>' +

      '<section class="card" style="margin-bottom:20px;" id="dailyTrialPanel">' +
        '<h3>全站免费积分用量 · ' + esc(trial.day) + '</h3>' +
        '<div class="row" style="gap:20px;margin-bottom:12px;">' +
          '<strong>已用 <span class="n-credit">' + esc(trial.used) + '</span> / ' + esc(trial.limit) + ' 分</strong>' +
          '<span>其中访客 ' + esc(trial.guestUsed) + ' 分</span><span>预扣中 ' + esc(trial.reserved) + ' 分</span>' +
          '<strong>剩余 ' + esc(trial.remaining) + ' 分</strong>' +
          '<button type="button" class="btn btn-sm" id="btnRefreshTrial">刷新用量</button>' +
        '</div>' +
        '<div class="row">' +
          '<label for="dailyTrialInput">每日使用上限</label>' +
          '<input id="dailyTrialInput" class="input mono" type="number" min="0" max="100000000" required style="width:120px;padding:6px 8px;" value="' + esc(trial.limit) + '">' +
          '<button type="button" class="btn btn-sm btn-primary" id="btnSaveDailyTrial">保存上限</button>' +
        '</div>' +
        '<p class="card-sub" style="margin:10px 0 0;">北京时间 0 点重置，四个工具和访客共用。设为 0 暂停使用体验分，不影响发放、余额和付费积分。</p>' +
      '</section>' +
      '<section class="card" style="margin-bottom:20px;">' +
        '<h3>用户检索与人工调账（强制记录操作人与原因）</h3>' +
        '<div class="row" style="margin-bottom:12px;">' +
          '<input id="searchUserQ" class="input" style="max-width:280px;" placeholder="按邮箱或 usr_ID 搜索">' +
          '<button type="button" class="btn btn-sm" id="btnSearchUsers">搜索用户</button>' +
        '</div>' +
        '<div class="row" style="margin-bottom:14px;padding:12px;background:var(--surface-soft);border-radius:10px;">' +
          '<input id="adjTarget" class="input" style="max-width:220px;" placeholder="用户邮箱或 userId">' +
          '<input id="adjDelta" class="input mono" type="number" style="max-width:120px;" placeholder="+/- 积分">' +
          '<input id="adjOperator" class="input" style="max-width:130px;" value="admin" placeholder="操作人">' +
          '<input id="adjReason" class="input" style="max-width:240px;" placeholder="调账原因（必填）">' +
          '<button type="button" class="btn btn-primary btn-sm" id="btnDoAdjust">提交调账</button>' +
        '</div>' +
        '<div class="table-wrap"><table><thead><tr><th>User ID</th><th>邮箱</th><th>状态</th><th>可用总分(月/永)</th><th>冻结</th><th>已消耗</th></tr></thead><tbody id="adminUsersBody">' + userRows + '</tbody></table></div>' +
      '</section>' +

      '<section class="grid-2" style="margin-bottom:20px;">' +
        '<div class="card">' +
          '<h3>新用户体验赠分与工具定价配置</h3>' +
          '<div class="row" style="margin-bottom:12px;">' +
            '<label style="font-size:13px;">新用户永久体验赠分：</label>' +
            '<input id="trialGiftInput" class="input mono" type="number" min="0" style="width:100px;padding:6px 8px;" value="' + esc(ov.trialGiftCredits) + '">' +
            '<button type="button" class="btn btn-sm btn-primary" id="btnSaveTrial">保存赠分</button>' +
          '</div>' +
          '<div class="table-wrap"><table><thead><tr><th>工具</th><th>动作</th><th>积分</th><th>说明</th><th></th></tr></thead><tbody>' + pricingRows + '</tbody></table></div>' +
        '</div>' +
        '<div class="card">' +
          '<h3>商品价格配置（金额单位：分）</h3>' +
          '<div class="table-wrap"><table><thead><tr><th>ID</th><th>类型</th><th>名称</th><th>金额(分)</th><th>积分</th><th></th></tr></thead><tbody>' + prodRows + '</tbody></table></div>' +
        '</div>' +
      '</section>' +

      '<section class="grid-2">' +
        '<div class="card">' +
          '<h3>批量生成兑换码</h3>' +
          '<div class="row" style="margin-bottom:12px;">' +
            '<select id="rcProd" class="select" style="max-width:240px;">' + prodOptions + '</select>' +
            '<input id="rcCount" class="input mono" type="number" min="1" max="200" value="5" style="width:80px;">' +
            '<input id="rcNote" class="input" style="max-width:180px;" placeholder="批次备注">' +
            '<button type="button" class="btn btn-primary btn-sm" id="btnGenCodes">生成</button>' +
          '</div>' +
          '<pre id="rcOutput" class="mono" style="background:var(--surface-soft);padding:10px;border-radius:8px;font-size:12px;overflow:auto;" hidden></pre>' +
          '<div class="table-wrap"><table><thead><tr><th>兑换码</th><th>商品</th><th>状态</th><th>备注</th></tr></thead><tbody>' + codeRows + '</tbody></table></div>' +
        '</div>' +
        '<div class="card">' +
          '<h3>近期订单与退款冲正</h3>' +
          '<div class="table-wrap"><table><thead><tr><th>订单号</th><th>用户</th><th>商品</th><th>金额</th><th>积分</th><th>通道</th><th>操作</th></tr></thead><tbody>' + orderRows + '</tbody></table></div>' +
        '</div>' +
      '</section>';

    function flash(msg, isErr) {
      var n = document.getElementById('adminNotice');
      n.className = 'alert ' + (isErr ? 'alert-danger' : 'alert-ok');
      n.textContent = msg;
      n.hidden = false;
    }

    document.getElementById('btnSearchUsers').addEventListener('click', function () {
      var q = document.getElementById('searchUserQ').value.trim();
      api('/api/admin/users?q=' + encodeURIComponent(q)).then(function (d) {
        document.getElementById('adminUsersBody').innerHTML = renderUserRows(d.users || []);
      }).catch(function (e) { flash(e.message, true); });
    });

    document.getElementById('btnDoAdjust').addEventListener('click', function () {
      api('/api/admin/users/adjust', {
        method: 'POST',
        body: {
          userIdOrEmail: document.getElementById('adjTarget').value.trim(),
          delta: Number(document.getElementById('adjDelta').value),
          operator: document.getElementById('adjOperator').value.trim() || 'admin',
          reason: document.getElementById('adjReason').value.trim()
        }
      }).then(function (d) {
        flash('调账成功！当前可用总积分：' + d.balance.available);
        loadOverview();
      }).catch(function (e) { flash(e.message, true); });
    });

    document.getElementById('btnRefreshTrial').addEventListener('click', loadOverview);
    document.getElementById('btnSaveDailyTrial').addEventListener('click', function () {
      var input = document.getElementById('dailyTrialInput');
      if (!input.reportValidity()) return;
      api('/api/admin/settings/daily-trial', {method: 'POST', body: {limit: input.valueAsNumber}})
        .then(function () { loadOverview(); })
        .catch(function (e) { flash(e.message, true); });
    });

    document.getElementById('btnSaveTrial').addEventListener('click', function () {
      api('/api/admin/settings/trial', { method: 'POST', body: { trialGiftCredits: Number(document.getElementById('trialGiftInput').value) } })
        .then(function () { flash('新用户体验赠分已更新'); })
        .catch(function (e) { flash(e.message, true); });
    });

    var pBtns = dash.querySelectorAll('[data-save-price]');
    for (var i = 0; i < pBtns.length; i++) {
      pBtns[i].addEventListener('click', function () {
        var key = this.getAttribute('data-save-price');
        var parts = key.split(':');
        var credits = Number(dash.querySelector('[data-price-input="' + key + '"]').value);
        var label = dash.querySelector('[data-label-input="' + key + '"]').value;
        api('/api/admin/pricing', { method: 'POST', body: { appId: parts[0], actionType: parts[1], credits: credits, label: label } })
          .then(function () { flash('定价规则 ' + key + ' 已更新为 ' + credits + ' 积分'); })
          .catch(function (e) { flash(e.message, true); });
      });
    }

    var prBtns = dash.querySelectorAll('[data-save-prod]');
    for (var j = 0; j < prBtns.length; j++) {
      prBtns[j].addEventListener('click', function () {
        var id = this.getAttribute('data-save-prod');
        api('/api/admin/products', {
          method: 'POST',
          body: {
            id: id,
            productType: this.getAttribute('data-ptype'),
            name: dash.querySelector('[data-pname="' + id + '"]').value.trim(),
            description: this.getAttribute('data-pdesc'),
            amountFen: Number(dash.querySelector('[data-pfen="' + id + '"]').value),
            creditsAmount: Number(dash.querySelector('[data-pcred="' + id + '"]').value),
            durationMonths: Number(this.getAttribute('data-pmonths')),
            enabled: true,
            sortOrder: Number(this.getAttribute('data-psort'))
          }
        }).then(function () { flash('商品 ' + id + ' 已更新'); loadOverview(); })
          .catch(function (e) { flash(e.message, true); });
      });
    }

    document.getElementById('btnGenCodes').addEventListener('click', function () {
      api('/api/admin/redeem-codes/generate', {
        method: 'POST',
        body: {
          productId: document.getElementById('rcProd').value,
          count: Number(document.getElementById('rcCount').value || 1),
          note: document.getElementById('rcNote').value.trim()
        }
      }).then(function (d) {
        var pre = document.getElementById('rcOutput');
        pre.textContent = '批次 ' + d.batchId + ':\n' + (d.codes || []).join('\n');
        pre.hidden = false;
        flash('成功生成 ' + (d.codes || []).length + ' 个兑换码');
      }).catch(function (e) { flash(e.message, true); });
    });

    var cfBtns = dash.querySelectorAll('[data-confirm-order]');
    for (var ci = 0; ci < cfBtns.length; ci++) {
      cfBtns[ci].addEventListener('click', function () {
        var oid = this.getAttribute('data-confirm-order');
        if (!window.confirm('确认已收到订单 ' + oid + ' 的款项，并立即发放积分？')) return;
        api('/api/admin/orders/' + encodeURIComponent(oid) + '/confirm', { method: 'POST', body: { operator: 'admin' } })
          .then(function (d) {
            flash('已确认到账：' + d.order.productName + '，发放 ' + d.order.creditsAmount + ' 积分');
            loadOverview();
          }).catch(function (e) { flash(e.message, true); });
      });
    }

    var rfBtns = dash.querySelectorAll('[data-refund-order]');
    for (var k = 0; k < rfBtns.length; k++) {
      rfBtns[k].addEventListener('click', function () {
        var oid = this.getAttribute('data-refund-order');
        if (!window.confirm('确认对订单 ' + oid + ' 执行退款并冲正未消费积分？')) return;
        api('/api/admin/orders/' + encodeURIComponent(oid) + '/refund', { method: 'POST', body: { reason: '运营后台手动退款冲正', operator: 'admin' } })
          .then(function (d) {
            flash('退款成功！冲正扣回未消费 ' + d.refund.revokedCredits + ' 积分');
            loadOverview();
          }).catch(function (e) { flash(e.message, true); });
      });
    }
  }

  function renderUserRows(users) {
    if (!users.length) return '<tr><td colspan="6" style="color:var(--muted);">暂无用户</td></tr>';
    return users.map(function (u) {
      return '<tr>' +
        '<td class="mono">' + esc(u.id) + '</td>' +
        '<td>' + esc(u.email) + '</td>' +
        '<td><span class="badge ' + (u.status === 'active' ? 'badge-ok' : 'badge-warn') + '">' + esc(u.status) + '</span></td>' +
        '<td class="mono"><strong>' + esc(u.availableCredits) + '</strong> (' + esc(u.monthlyCredits) + '/' + esc(u.permanentCredits) + ')</td>' +
        '<td class="mono">' + esc(u.frozenCredits) + '</td>' +
        '<td class="mono">' + esc(u.totalSpentCredits) + '</td>' +
      '</tr>';
    }).join('');
  }

  function loadOverview() {
    api('/api/admin/overview').then(function (d) {
      renderDashboard(d.overview);
    }).catch(function (e) {
      showLogin(e.status === 401 ? '' : e.message);
    });
  }

  document.getElementById('btnAdminLogin').addEventListener('click', function () {
    api('/api/admin/login', { method: 'POST', body: { password: document.getElementById('adminPass').value } })
      .then(function () { loadOverview(); })
      .catch(function (e) { showLogin(e.message); });
  });

  document.getElementById('btnAdminLogout').addEventListener('click', function () {
    api('/api/admin/logout', { method: 'POST', body: {} }).then(function () { showLogin(''); });
  });

  loadOverview();
})();

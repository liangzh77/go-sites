// End-to-end Headless Chrome verification for the unified 高校科研 SaaS 套件:
// - Spawns real compiled college-hub, nsfc-radar, figure-studio, poster-studio binaries
//   behind a local same-origin reverse proxy mirroring Caddyfile path routing.
// - Verifies:
//   1. college-hub lobby, /college/register (+290 credits), /college/billing (redeem code -> +1000 = 1290,
//      disabled-sandbox checkout modal), /college/account/ (trailing slash CSS load), /college/ledger
//   2. Cross-tool SSO across /nsfc-radar/, /figure-studio/, /poster-studio/ (shared balance after radar search,
//      no duplicate legacy logout button on poster-studio, dynamic billing bar on figure-studio)
//   3. Draft preservation across /poster-studio/ -> /college/billing -> /poster-studio/
//      AND full draft wipe on logout / account switch
//   4. Responsive 375 / 768 / 1440px zero horizontal overflow and zero JS console/runtime errors
const http = require('node:http');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn, execFileSync } = require('node:child_process');
const assert = require('node:assert/strict');

const chromeBin = process.env.CHROME_BIN || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const goBin = fs.existsSync('/Users/liang/.local/bin/go')
  ? '/Users/liang/.local/bin/go'
  : (fs.existsSync('/Users/liang/.codex/toolchains/go1.26.2/bin/go') ? '/Users/liang/.codex/toolchains/go1.26.2/bin/go' : 'go');
const repoRoot = path.resolve(__dirname, '../../..');

async function getFreePort() {
  const s = http.createServer();
  await new Promise(r => s.listen(0, '127.0.0.1', r));
  const port = s.address().port;
  await new Promise(r => s.close(r));
  return port;
}

async function waitHTTP(url, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(url);
      if (r.ok) return;
    } catch (_) {}
    await new Promise(r => setTimeout(r, 150));
  }
  throw Error('server did not become ready: ' + url);
}

function proxyRequest(req, res, targetPort, stripPrefix) {
  let targetPath = req.url;
  if (stripPrefix && targetPath.startsWith(stripPrefix)) {
    targetPath = targetPath.slice(stripPrefix.length) || '/';
  }
  const headers = { ...req.headers };
  // Never leak proxy headers to /internal/ (also block /college/internal/* just like Caddyfile).
  const upstream = http.request({
    hostname: '127.0.0.1',
    port: targetPort,
    path: targetPath,
    method: req.method,
    headers,
  }, upRes => {
    res.writeHead(upRes.statusCode, upRes.headers);
    upRes.pipe(res);
  });
  upstream.on('error', err => {
    if (!res.headersSent) res.writeHead(502);
    res.end('proxy error: ' + err.message);
  });
  req.pipe(upstream);
}

(async () => {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'college-suite-e2e.'));
  const profile = path.join(tmpDir, 'chrome-profile');
  fs.mkdirSync(profile, { recursive: true });

  const hubBin = path.join(tmpDir, 'college-hub');
  const nsfcBin = path.join(tmpDir, 'nsfc-radar');
  const figBin = path.join(tmpDir, 'figure-studio');
  const posBin = path.join(tmpDir, 'poster-studio');

  execFileSync(goBin, ['build', '-o', hubBin, './cmd/college/college-hub'], { cwd: repoRoot, stdio: 'inherit' });
  execFileSync(goBin, ['build', '-o', nsfcBin, './cmd/college/nsfc-radar'], { cwd: repoRoot, stdio: 'inherit' });
  execFileSync(goBin, ['build', '-o', figBin, './cmd/college/figure-studio'], { cwd: repoRoot, stdio: 'inherit' });
  execFileSync(goBin, ['build', '-o', posBin, './cmd/college/poster-studio'], { cwd: repoRoot, stdio: 'inherit' });

  const hubPort = await getFreePort();
  const nsfcPort = await getFreePort();
  const figPort = await getFreePort();
  const posPort = await getFreePort();
  const internalToken = 'suite-e2e-internal-token';
  const adminPassword = 'suite-e2e-admin-pass';
  const hubOrigin = `http://127.0.0.1:${hubPort}`;

  const procs = [];
  const spawnSvc = (bin, args, env) => {
    const p = spawn(bin, args, { env: { ...process.env, ...env }, stdio: ['ignore', 'pipe', 'pipe'] });
    procs.push(p);
    return p;
  };

  spawnSvc(hubBin, [], {
    COLLEGE_ADDR: `127.0.0.1:${hubPort}`,
    COLLEGE_DB_PATH: path.join(tmpDir, 'hub', 'college_hub.db'),
    COLLEGE_INTERNAL_TOKEN: internalToken,
    COLLEGE_ADMIN_PASSWORD: adminPassword,
    COLLEGE_PRODUCTION: 'false',
    COLLEGE_ENABLE_SANDBOX_PAY: 'false',
    COLLEGE_ENABLE_WAFFO: 'false',
  });
  spawnSvc(nsfcBin, [], {
    NSFC_RADAR_ADDR: `127.0.0.1:${nsfcPort}`,
    NSFC_RADAR_DB: path.join(tmpDir, 'nsfc', 'nsfc.db'),
    COLLEGE_HUB_URL: hubOrigin,
    COLLEGE_INTERNAL_TOKEN: internalToken,
  });
  spawnSvc(figBin, [], {
    FIGURE_MODE: 'server',
    FIGURE_ADDR: `127.0.0.1:${figPort}`,
    FIGURE_SHARED_DIR: path.join(tmpDir, 'figure'),
    FIGURE_PRODUCTION: 'false',
    COLLEGE_HUB_URL: hubOrigin,
    COLLEGE_INTERNAL_TOKEN: internalToken,
  });
  spawnSvc(posBin, [], {
    POSTER_MODE: 'server',
    POSTER_ADDR: `127.0.0.1:${posPort}`,
    POSTER_SHARED_DIR: path.join(tmpDir, 'poster'),
    POSTER_PRODUCTION: 'false',
    COLLEGE_HUB_URL: hubOrigin,
    COLLEGE_INTERNAL_TOKEN: internalToken,
  });

  // Same-origin reverse proxy mirroring Caddyfile mounts.
  const proxy = http.createServer((req, res) => {
    const u = req.url || '/';
    if (u === '/college') {
      res.writeHead(308, { Location: '/college/' });
      res.end();
      return;
    }
    if (u.startsWith('/college/internal/')) {
      res.writeHead(404);
      res.end('not found');
      return;
    }
    if (u.startsWith('/college/')) return proxyRequest(req, res, hubPort, '/college');
    if (u === '/nsfc-radar') { res.writeHead(308, { Location: '/nsfc-radar/' }); res.end(); return; }
    if (u.startsWith('/nsfc-radar/')) return proxyRequest(req, res, nsfcPort, '/nsfc-radar');
    if (u === '/figure-studio') { res.writeHead(308, { Location: '/figure-studio/' }); res.end(); return; }
    if (u.startsWith('/figure-studio/')) return proxyRequest(req, res, figPort, '/figure-studio');
    if (u === '/poster-studio') { res.writeHead(308, { Location: '/poster-studio/' }); res.end(); return; }
    if (u.startsWith('/poster-studio/')) return proxyRequest(req, res, posPort, '/poster-studio');
    res.writeHead(404);
    res.end('not found');
  });
  await new Promise(r => proxy.listen(0, '127.0.0.1', r));
  const siteOrigin = `http://127.0.0.1:${proxy.address().port}`;

  let chrome;
  let ws;
  try {
    await Promise.all([
      waitHTTP(`${hubOrigin}/health`),
      waitHTTP(`http://127.0.0.1:${nsfcPort}/healthz`),
      waitHTTP(`http://127.0.0.1:${figPort}/health`),
      waitHTTP(`http://127.0.0.1:${posPort}/healthz`),
    ]);

    // Verify /college/internal/* is blocked at proxy boundary (404)
    const intCheck = await fetch(`${siteOrigin}/college/internal/v1/actor/resolve`, { method: 'POST' });
    assert.equal(intCheck.status, 404, '/college/internal/* must return 404 via proxy');

    // Admin login & generate a pack_small (+100 permanent credits) redeem code via API
    const admLogin = await fetch(`${siteOrigin}/college/api/admin/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password: adminPassword }),
    });
    assert.equal(admLogin.status, 200, 'admin login failed');
    const admCookie = (admLogin.headers.getSetCookie ? admLogin.headers.getSetCookie() : [])
      .map(s => s.split(';')[0]).join('; ');
    const genResp = await fetch(`${siteOrigin}/college/api/admin/redeem-codes/generate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Cookie: admCookie },
      body: JSON.stringify({ productId: 'pack_small', count: 1, note: 'e2e-test' }),
    }).then(r => r.json());
    assert.equal(genResp.ok, true, 'generate redeem code failed: ' + JSON.stringify(genResp));
    const redeemCode = genResp.codes[0];
    assert(redeemCode && redeemCode.startsWith('COL-'), 'invalid redeem code: ' + redeemCode);

    chrome = spawn(chromeBin, [
      '--headless=new',
      '--remote-debugging-port=0',
      '--user-data-dir=' + profile,
      '--no-first-run',
      '--no-default-browser-check',
      'about:blank',
    ], { stdio: ['ignore', 'ignore', 'pipe'] });

    const endpoint = await new Promise((resolve, reject) => {
      let log = '';
      const timer = setTimeout(() => reject(Error('Chrome startup timeout')), 20000);
      chrome.stderr.on('data', d => {
        log += d;
        const m = log.match(/DevTools listening on (ws:\/\/[^\s]+)/);
        if (m) { clearTimeout(timer); resolve(m[1]); }
      });
    });

    ws = new WebSocket(endpoint);
    await new Promise(r => ws.addEventListener('open', r));
    let id = 0;
    const pending = new Map();
    const errors = [];
    ws.addEventListener('message', e => {
      const m = JSON.parse(e.data);
      if (m.id) {
        const p = pending.get(m.id);
        pending.delete(m.id);
        m.error ? p.reject(Error(JSON.stringify(m.error))) : p.resolve(m.result);
      }
      if (m.method === 'Runtime.exceptionThrown') errors.push('exception: ' + m.params.exceptionDetails.text);
      if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') {
        errors.push('console.error: ' + JSON.stringify(m.params.args));
      }
    });

    const send = (method, params = {}, sessionId) => new Promise((resolve, reject) => {
      const n = ++id;
      pending.set(n, { resolve, reject });
      ws.send(JSON.stringify({ id: n, method, params, sessionId }));
    });
    const { targetId } = await send('Target.createTarget', { url: 'about:blank' });
    const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true });
    const call = (m, p) => send(m, p, sessionId);
    await call('Page.enable');
    await call('Runtime.enable');

    const ev = async expr => {
      const r = await call('Runtime.evaluate', { expression: expr, returnByValue: true, awaitPromise: true, userGesture: true });
      if (r.exceptionDetails) throw Error(JSON.stringify(r.exceptionDetails));
      return r.result.value;
    };
    const wait = async (expr, max = 120) => {
      for (let i = 0; i < max; i++) {
        if (await ev(expr)) return;
        await new Promise(r => setTimeout(r, 100));
      }
      throw Error('timeout waiting for: ' + expr);
    };
    const checkViewports = async (label) => {
      for (const w of [375, 768, 1440]) {
        await call('Emulation.setDeviceMetricsOverride', { width: w, height: 900, deviceScaleFactor: 1, mobile: w < 500 });
        await new Promise(r => setTimeout(r, 120));
        const ok = await ev('document.documentElement.scrollWidth <= window.innerWidth');
        assert.equal(ok, true, `horizontal overflow on ${label} at ${w}px`);
        if (label === '/college/') {
          const clipped = await ev("Array.from(document.querySelectorAll('.tb-sub')).filter(el => el.scrollWidth > el.clientWidth).map(el => el.textContent)");
          assert.deepEqual(clipped, [], `clipped card subtitles at ${w}px`);
        }
      }
      await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 960, deviceScaleFactor: 1, mobile: false });
    };

    // Compare rendered text and offsets relative to the logo. An undefined font
    // variable can silently fall back to the hub's sans-serif body font.
    const readBrand = (root, icon, title, subtitle) => ev(`(() => {
      const parent = document.querySelector('${root}');
      const mark = parent.querySelector('${icon}');
      const rect = mark.getBoundingClientRect();
      const style = getComputedStyle(mark);
      const lines = ['${title}', '${subtitle}'].map(selector => {
        const line = parent.querySelector(selector);
        const box = line.getBoundingClientRect();
        const { fontFamily, fontSize, fontWeight, lineHeight, letterSpacing, color } = getComputedStyle(line);
        return { text: line.textContent, x: box.x - rect.x, y: box.y - rect.y,
          fontFamily, fontSize, fontWeight, lineHeight, letterSpacing, color };
      });
      return { width: rect.width, height: rect.height, radius: style.borderRadius,
        shadow: style.boxShadow, filter: style.filter, lines };
    })()`);

    // 1. Visit college-hub lobby -> check viewports
    await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 960, deviceScaleFactor: 1, mobile: false });
    await call('Page.navigate', { url: `${siteOrigin}/college/` });
    await wait("document.querySelectorAll('.tool-card').length === 4");
    await checkViewports('/college/');
    const cardBrand = id => readBrand('.tb-' + id, '.brand-mark', '.tb-title', '.tb-sub');
    const radar = await cardBrand('nsfc-radar');
    const figure = await cardBrand('figure-studio');
    const poster = await cardBrand('poster-studio');

    // A guest spends from the same device allowance with full results.
    const setTrialLimit = async limit => {
      const r = await fetch(`${siteOrigin}/college/api/admin/settings/daily-trial`, {
        method: 'POST', headers: { 'Content-Type': 'application/json', Cookie: admCookie },
        body: JSON.stringify({ limit })
      });
      assert.equal(r.status, 200);
    };
    await call('Page.navigate', { url: `${siteOrigin}/nsfc-radar/?q=脑机接口` });
    await wait("document.querySelector('#trialPolicy')?.textContent.includes('300')");
    await checkViewports('/nsfc-radar/');
    await ev("document.querySelector('#searchGoBtn').click()");
    await wait("document.querySelector('#searchReceipt')?.textContent.includes('剩余 290')");
    assert(await ev("document.querySelectorAll('.card-list .rcard').length > 0"));
    await setTrialLimit(10);
    await ev("document.querySelector('[data-filter=dept] [data-val=C]').click()");
    await wait("document.querySelector('#searchReceipt')?.textContent.includes('未扣分')");
    await ev("document.querySelector('#qInput').value='新关键词'; document.querySelector('#searchGoBtn').click()");
    await wait("document.querySelector('#searchReceipt')?.textContent.includes('全站免费额度不足')");
    await wait("document.querySelector('#trialPolicy')?.textContent.includes('全站免费额度不足') && document.querySelector('#trialPolicy').textContent.includes('290')");
    await setTrialLimit(1000);

    // 2. Register new user via /college/register -> gets 290 permanent trial credits
    await call('Page.navigate', { url: `${siteOrigin}/college/register` });
    await wait("!!document.querySelector('#regEmail')");
    await ev(`(() => {
      document.querySelector('#regEmail').value = 'suite-e2e@univ.edu';
      document.querySelector('#btnSendReg').click();
    })()`);
    await wait("/\\d{6}/.test(document.querySelector('#regAlert')?.textContent || '')");
    await ev(`(() => {
      const m = document.querySelector('#regAlert').textContent.match(/(\\d{6})/);
      document.querySelector('#regCode').value = m[1];
      document.querySelector('#btnDoReg').click();
    })()`);
    await wait("document.querySelector('#topbarUser')?.textContent.includes('290')");

    // Serve checkout fixtures in the isolated test browser. No request reaches Waffo.
    const checkoutTarget = 'https://pancake.waffo.ai/store/test/checkout/test-session';
    const returned = siteOrigin + '/college/billing?order_id=ord_test';
    let submitted;
    const checkout = async e => {
      const m = JSON.parse(e.data);
      if (m.method !== 'Fetch.requestPaused') return;
      const { requestId, request } = m.params;
      const path = new URL(request.url).pathname;
      let data;
      if (request.url === checkoutTarget) {
        await call('Fetch.fulfillRequest', { requestId, responseCode: 200,
          responseHeaders: [{ name:'Content-Type', value:'text/html' }],
          body:Buffer.from('<a id="backToHub" href="' + returned + '">Return</a>').toString('base64') });
        return;
      }
      if (path === '/college/api/me') data = { actor:{ loggedIn:true, user:{ id:'test' }, balance:{available:290} }, products:[], paymentChannels:['waffo','redeem_code'] };
      else if (path === '/college/api/billing/checkout') data = {ready:true};
      else if (path === '/college/api/billing/orders') {
        submitted = JSON.parse(request.postData);
        data = {order:{id:'ord_test'},payment:{channel:'waffo',checkoutUrl:checkoutTarget}};
      } else data = {order:{id:'ord_test',status:'paid',creditsAmount:200},balance:{available:490,monthlyAvailable:0,permanentAvailable:490}};
      await call('Fetch.fulfillRequest',{requestId,responseCode:200,responseHeaders:[{name:'Content-Type',value:'application/json'}],
        body:Buffer.from(JSON.stringify(data)).toString('base64')});
    };
    ws.addEventListener('message',checkout);
    await call('Fetch.enable',{patterns:[siteOrigin+'/college/api/me',siteOrigin+'/college/api/billing/*',checkoutTarget].map(urlPattern => ({urlPattern}))});
    await call('Page.navigate',{url:siteOrigin+'/college/billing'});
    await wait("document.querySelector('#btnCustomRecharge')?.textContent === '去支付' && !document.querySelector('#btnCustomRecharge').disabled");
    await ev("document.querySelector('#customYuanInput').value='2';document.querySelector('#btnCustomRecharge').click()");
    await wait("!!document.querySelector('#backToHub')");
    assert.equal(submitted.amountFen,200);
    assert.equal(submitted.channel,'waffo');
    await ev("document.querySelector('#backToHub').click()");
    await wait("document.querySelector('#returnAlert')?.textContent.includes('200 积分已到账')");
    assert.equal(await ev("document.querySelector('#billingAvailable').textContent"),'490');
    await call('Fetch.disable');
    ws.removeEventListener('message',checkout);
    console.log('PASS simulated Waffo ¥2 checkout, redirect, confirmed return and balance');
    await call('Page.navigate', { url: siteOrigin + '/college/' });
    await wait("document.querySelectorAll('.tool-card').length === 4");

    // 3. Visit /college/billing -> test disabled-sandbox modal AND redeem code (+1000 -> 1290 credits)
    await call('Page.navigate', { url: `${siteOrigin}/college/billing` });
    await wait("!!document.querySelector('#redeemCodeInput') && document.querySelectorAll('[data-buy-prod]').length === 3");
    await ev("document.querySelector('[data-buy-prod=\"pack_small\"]').click()");
    await wait("!document.querySelector('#payModal').hidden && document.querySelector('#payModalBody').textContent.includes('兑换码')");
    await ev("document.querySelector('#btnClosePay').click()");
    await ev(`(() => {
      document.querySelector('#redeemCodeInput').value = ${JSON.stringify(redeemCode)};
      document.querySelector('#btnRedeem').click();
    })()`);
    await wait("document.querySelector('#topbarUser')?.textContent.includes('1290')");

    // 3b. Custom top-up: ¥5 -> 500 credits, pending manual order, admin confirms -> 1790 total
    await ev(`(() => {
      const input = document.querySelector('#customYuanInput');
      input.value = '5';
      input.dispatchEvent(new Event('input'));
    })()`);
    await wait("document.querySelector('#customCreditsPreview')?.textContent.trim() === '500'");
    await ev("document.querySelector('#btnCustomRecharge').click()");
    await wait("document.querySelector('#customAlert')?.textContent.includes('充值订单已创建')");
    const customOrderId = await ev("(document.querySelector('#customAlert').textContent.match(/ord_[a-z0-9]+/) || [''])[0]");
    assert(customOrderId, 'custom order id missing from confirmation');
    const confirmResp = await fetch(`${siteOrigin}/college/api/admin/orders/${customOrderId}/confirm`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Cookie: admCookie },
      body: JSON.stringify({ operator: 'e2e-admin' }),
    }).then(r => r.json());
    assert.equal(confirmResp.ok, true, 'admin confirm failed: ' + JSON.stringify(confirmResp));
    assert.equal(confirmResp.order.creditsAmount, 500, 'custom order must credit 500 for ¥5');
    await call('Page.navigate', { url: `${siteOrigin}/college/billing` });
    await wait("document.querySelector('#topbarUser')?.textContent.includes('1790')");
    await checkViewports('/college/billing');

    // 4. Visit /college/account/ (trailing slash!) -> confirm CSS loaded from /college/hub.css & balance shows 1290
    await call('Page.navigate', { url: `${siteOrigin}/college/account/` });
    await wait("document.querySelector('#appRoot')?.textContent.includes('suite-e2e@univ.edu')");
    const cssHref = await ev("document.querySelector('#hubCssLink')?.getAttribute('href')");
    assert.equal(cssHref, '/college/hub.css', 'trailing-slash route must load /college/hub.css');
    await checkViewports('/college/account/');

    // 5. Visit /college/ledger -> confirm grant entries rendered
    await call('Page.navigate', { url: `${siteOrigin}/college/ledger` });
    await wait("document.querySelector('#ledgerTbody')?.textContent.includes('100')");

    // 6. Cross-tool SSO: /nsfc-radar/ shows 1790 credits (1290 + 500 custom top-up)
    await call('Page.navigate', { url: `${siteOrigin}/nsfc-radar/` });
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '1790'");
    assert.deepEqual(radar, await readBrand('#brandReset', '.brand-ic', '.brand-name', '.brand-sub'));
    await checkViewports('/nsfc-radar/');

    // The price label should reflect the same 30-minute pass as the ledger.
    await ev("document.querySelector('#qInput').value = '单细胞与空间多组学'; document.querySelector('#searchGoBtn').click()");
    await wait("document.querySelector('#searchReceipt')?.textContent.includes('已扣 10 积分')");
    const freeButton = "document.querySelector('#searchGoBtn')?.textContent.includes('免费复查')";
    assert.deepEqual(await ev("Array.from(document.querySelectorAll('#listL1 .stars'), el => el.querySelectorAll('.filled').length)"), [5, 3, 1, 1, 1]);
    assert.equal(await ev("document.querySelectorAll('#listL1 article:first-child mark').length"), 2);
    assert.equal(await ev("document.querySelector('#decodeRunBtn').textContent"), '破译');
    assert.deepEqual(await ev("Array.from(document.querySelectorAll('.match-counts b'), el => el.textContent)"), ['130', '107']);
    assert(await ev(freeButton));
    assert.equal(await ev("document.querySelector('.cab-credits-num').textContent.trim()"), '1780');
    await ev("document.querySelector('#searchGoBtn').click()");
    await wait("document.querySelector('#searchReceipt')?.textContent.includes('扣 0 积分')");
    assert.equal(await ev("document.querySelector('.cab-credits-num').textContent.trim()"), '1780');
    for (const selector of ['[data-filter=dept] [data-val=C]', '[data-filter=dept] [data-val=H]', '#resetAllBtn']) {
      await ev(`document.querySelector('${selector}').click()`);
      await wait("document.querySelector('#searchReceipt').textContent.includes('免费筛选')");
      assert(await ev(freeButton));
      assert.equal(await ev("document.querySelector('.cab-credits-num').textContent.trim()"), '1780');
    }
    await ev("document.querySelector('#openDecoderTop').click(); document.querySelector('#decodeRunBtn').click()");
    await wait("!!document.querySelector('#decoderResult .dec-hero-num')");
    assert.equal(await ev("document.querySelector('.cab-credits-num').textContent.trim()"), '1780');
    await ev("document.querySelector('#decoderClose').click()");
    assert.equal(await ev("document.querySelectorAll('#viewSwitch [role=tab]').length"), 4);
    for (const layer of ['l1','l3','l4','l2']) {
      await ev(`document.querySelector('[data-view=${layer}]').click()`);
      assert.deepEqual(await ev("Array.from(document.querySelectorAll('.layer-col:not([hidden])'), el => el.dataset.layer)"), [layer]);
    }
    await ev("document.querySelector('#listL2 .rcard').scrollIntoView({behavior:'instant', block:'start'})");
    const y = await ev("scrollY");
    await call('Input.dispatchMouseEvent', {type:'mouseWheel', x:600, y:500, deltaX:0, deltaY:400});
    await wait(`scrollY > ${y}`);
    assert.equal(await ev("document.querySelector('#listL2').scrollTop"), 0);
    await ev("document.querySelector('#listL2 [data-more]').scrollIntoView({behavior:'instant'})");
    await wait("document.querySelectorAll('#listL2 .rcard').length > 40");
    assert.equal(await ev("document.querySelector('.cab-credits-num').textContent.trim()"), '1780');
    await call('Page.reload');
    await wait("document.querySelector('#stripTotalBadge')?.textContent === '待检索' && " + freeButton);
    await ev("document.querySelector('#qInput').value = '大模型'; document.querySelector('#qInput').dispatchEvent(new Event('input'))");
    assert.equal(await ev("document.querySelector('#searchGoBtn .n-credit')?.textContent"), '10');

    // 7. Cross-tool SSO: /figure-studio/ shows 1780 credits, updated billing bar, no stale +50 copy
    await call('Page.navigate', { url: `${siteOrigin}/figure-studio/` });
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '1780'");
    const figBilling = await ev("document.querySelector('#billing-bar')?.textContent || ''");
    assert(figBilling.includes('1780') && !figBilling.includes('✦50'), 'unexpected figure billing-bar: ' + figBilling);
    assert.deepEqual(figure, await readBrand('#studio-topbar', '.brand-mark', '.brand-title', '.brand-sub'));
    await checkViewports('/figure-studio/');

    // 8. Cross-tool SSO + Draft Preservation + Logout Wipe on /poster-studio/
    await call('Page.navigate', { url: `${siteOrigin}/poster-studio/` });
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '1780'");
    // Confirm legacy #btnLogout is hidden (no duplicate logout button!)
    assert.equal(await ev("document.querySelector('#btnLogout').hidden"), true, 'legacy poster #btnLogout must stay hidden');
    assert.deepEqual(poster, await readBrand('.brand-link', '.brand-icon', '.brand-title', '.brand-sub'));
    await checkViewports('/poster-studio/');

    // Fill all 4 draft inputs on poster-studio
    await ev(`(() => {
      document.querySelector('#inputPaperUrl').value = 'https://arxiv.org/abs/1706.03762';
      document.querySelector('#inputTitle').value = 'Transformer E2E Draft';
      document.querySelector('#inputVenue').value = 'NeurIPS 2026';
      document.querySelector('#inputNotes').value = 'Highlight attention architecture diagram';
    })()`);
    // Click AccountBar "充值" link -> triggers saveDraft() & navigates to /college/billing?return_to=...
    await ev("document.querySelector('#college-account-bar a[href*=\"/billing\"]').click()");
    await wait("location.pathname === '/college/billing'");
    assert(await ev("location.search.includes('return_to=%2Fposter-studio%2F')"), 'billing link must carry return_to');

    // Return to /poster-studio/ -> verify all 4 fields are automatically restored!
    await call('Page.navigate', { url: `${siteOrigin}/poster-studio/` });
    await wait("document.querySelector('#inputPaperUrl')?.value === 'https://arxiv.org/abs/1706.03762'");
    const restored = await ev(`({
      url: document.querySelector('#inputPaperUrl').value,
      title: document.querySelector('#inputTitle').value,
      venue: document.querySelector('#inputVenue').value,
      notes: document.querySelector('#inputNotes').value,
    })`);
    assert.deepEqual(restored, {
      url: 'https://arxiv.org/abs/1706.03762',
      title: 'Transformer E2E Draft',
      venue: 'NeurIPS 2026',
      notes: 'Highlight attention architecture diagram',
    });

    // Click AccountBar logout -> verify draft inputs are immediately wiped & user is logged out!
    await ev("document.querySelector('#college-account-bar [data-cab-logout]').click()");
    await wait("!!document.querySelector('#college-account-bar [data-cab-login]')");
    const wiped = await ev(`({
      url: document.querySelector('#inputPaperUrl').value,
      title: document.querySelector('#inputTitle').value,
      venue: document.querySelector('#inputVenue').value,
      notes: document.querySelector('#inputNotes').value,
    })`);
    assert.deepEqual(wiped, { url: '', title: '', venue: '', notes: '' }, 'logout must wipe previous user draft');

    // Admin view includes guest usage and the registered search. Changing
    // the spending limit must not change the device grant.
    await call('Page.navigate', { url: `${siteOrigin}/college/admin/` });
    await wait("!!document.querySelector('#adminPass')");
    await ev(`document.querySelector('#adminPass').value=${JSON.stringify(adminPassword)}; document.querySelector('#btnAdminLogin').click()`);
    await wait("document.querySelector('#dailyTrialInput')?.value === '1000'");
    const report = await ev("document.querySelector('#dailyTrialPanel').textContent");
    assert(report.includes('已用 20 / 1000') && report.includes('访客 10') && report.includes('剩余 980'), report);
    await ev("document.querySelector('#dailyTrialInput').value='0'; document.querySelector('#btnSaveDailyTrial').click()");
    await wait("document.querySelector('#dailyTrialPanel').textContent.includes('已用 20 / 0')");
    assert.equal(await ev("document.querySelector('#trialGiftInput').value"), '300');

    assert.deepEqual(errors, [], 'browser console/runtime errors: ' + errors.join('; '));
    console.log('PASS college-hub full suite E2E: guest trial, site-wide cap and admin controls, register (+290), redeem (+1000 -> 1290), custom ¥5 -> 500 + admin confirm -> 1790, radar debit and free repeat (1780), disabled-sandbox modal, trailing-slash CSS, cross-tool SSO (/nsfc-radar, /figure-studio, /poster-studio), draft restore & logout wipe, 375/768/1440 zero overflow, 0 JS errors');
  } finally {
    if (ws) ws.close();
    if (chrome && chrome.exitCode === null) {
      const exited = new Promise(r => chrome.once('exit', r));
      chrome.kill('SIGTERM');
      await exited;
    }
    for (const p of procs) {
      if (p && p.exitCode === null) {
        const exited = new Promise(r => p.once('exit', r));
        p.kill('SIGTERM');
        await exited;
      }
    }
    proxy.close();
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
})().catch(e => {
  console.error(e);
  process.exitCode = 1;
});

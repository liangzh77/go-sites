// End-to-end headless Chrome test for AI Demo · 高校 · 论文引用假文献核查.
// Spawns the real compiled school-ai-demo binary backed by local mock AI and
// local mock Crossref / OpenAlex / DOI / PubMed HTTP servers.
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
const repoRoot = path.resolve(__dirname, '../..');

function createMinimalDocxBuffer(paragraphText) {
  // Build a tiny valid uncompressed (STORE) ZIP containing word/document.xml.
  const xml = `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>${paragraphText}</w:t></w:r></w:p></w:body></w:document>`;
  const nameBuf = Buffer.from('word/document.xml', 'utf8');
  const dataBuf = Buffer.from(xml, 'utf8');

  // CRC32 calculation
  let crc = 0xffffffff;
  for (const byte of dataBuf) {
    crc ^= byte;
    for (let i = 0; i < 8; i++) crc = (crc >>> 1) ^ (0xedb88320 & -(crc & 1));
  }
  crc = (crc ^ 0xffffffff) >>> 0;

  const localHeader = Buffer.alloc(30 + nameBuf.length);
  localHeader.writeUInt32LE(0x04034b50, 0);
  localHeader.writeUInt16LE(20, 4);
  localHeader.writeUInt16LE(0, 6);
  localHeader.writeUInt16LE(0, 8); // STORE
  localHeader.writeUInt16LE(0, 10);
  localHeader.writeUInt16LE(0, 12);
  localHeader.writeUInt32LE(crc, 14);
  localHeader.writeUInt32LE(dataBuf.length, 18);
  localHeader.writeUInt32LE(dataBuf.length, 22);
  localHeader.writeUInt16LE(nameBuf.length, 26);
  localHeader.writeUInt16LE(0, 28);
  nameBuf.copy(localHeader, 30);

  const centralOffset = localHeader.length + dataBuf.length;
  const centralHeader = Buffer.alloc(46 + nameBuf.length);
  centralHeader.writeUInt32LE(0x02014b50, 0);
  centralHeader.writeUInt16LE(20, 4);
  centralHeader.writeUInt16LE(20, 6);
  centralHeader.writeUInt16LE(0, 8);
  centralHeader.writeUInt16LE(0, 10);
  centralHeader.writeUInt16LE(0, 12);
  centralHeader.writeUInt16LE(0, 14);
  centralHeader.writeUInt32LE(crc, 16);
  centralHeader.writeUInt32LE(dataBuf.length, 20);
  centralHeader.writeUInt32LE(dataBuf.length, 24);
  centralHeader.writeUInt16LE(nameBuf.length, 28);
  centralHeader.writeUInt16LE(0, 30);
  centralHeader.writeUInt16LE(0, 32);
  centralHeader.writeUInt16LE(0, 34);
  centralHeader.writeUInt16LE(0, 36);
  centralHeader.writeUInt32LE(0, 38);
  centralHeader.writeUInt32LE(0, 42);
  nameBuf.copy(centralHeader, 46);

  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(0, 4);
  eocd.writeUInt16LE(0, 6);
  eocd.writeUInt16LE(1, 8);
  eocd.writeUInt16LE(1, 10);
  eocd.writeUInt32LE(centralHeader.length, 12);
  eocd.writeUInt32LE(centralOffset, 16);
  eocd.writeUInt16LE(0, 20);

  return Buffer.concat([localHeader, dataBuf, centralHeader, eocd]);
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

(async () => {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'citation-e2e.'));
  const binPath = path.join(tmpDir, 'school-ai-demo');
  const hubBinPath = path.join(tmpDir, 'college-hub');
  const dataDir = path.join(tmpDir, 'data');
  const hubDataDir = path.join(tmpDir, 'hub-data');
  const profile = path.join(tmpDir, 'chrome-profile');
  const docxPath = path.join(tmpDir, 'sample-paper.docx');
  fs.mkdirSync(dataDir, { recursive: true });
  fs.mkdirSync(hubDataDir, { recursive: true });
  fs.mkdirSync(profile, { recursive: true });
  fs.writeFileSync(docxPath, createMinimalDocxBuffer(
    '[1] Zawacki-Richter O, et al. Systematic review of research on artificial intelligence applications in higher education. Int J Educ Technol High Educ, 2019. DOI:10.1186/s41239-019-0171-0'
  ));

  // Build real Go binaries to /tmp so git workspace remains clean.
  execFileSync(goBin, ['build', '-o', binPath, './cmd/school-ai-demo'], { cwd: repoRoot, stdio: 'inherit' });
  execFileSync(goBin, ['build', '-o', hubBinPath, './cmd/college/college-hub'], { cwd: repoRoot, stdio: 'inherit' });

  let aiCallCount = 0;
  // Mock AI + Academic DB server.
  const mockServer = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://local');
    res.setHeader('Content-Type', 'application/json');

    if (req.method === 'POST' && url.pathname.endsWith('/chat/completions')) {
      aiCallCount++;
      let raw = '';
      req.on('data', d => { raw += d; });
      req.on('end', () => {
        const parsed = JSON.parse(raw || '{}');
        const userMsg = (parsed.messages && parsed.messages[1] && parsed.messages[1].content) || '';
        let items;
        if (userMsg.includes('nature14539')) {
          items = [
            {
              id: '1', marker: '[1]',
              rawCitation: 'Zawacki-Richter O, Marín V I, Bond M, et al. Systematic review of research on artificial intelligence applications in higher education – where are the educators?. Int J Educ Technol High Educ, 2019, 16: 39. DOI:10.1186/s41239-019-0171-0',
              title: 'Systematic review of research on artificial intelligence applications in higher education – where are the educators?',
              authors: ['Zawacki-Richter O'], year: 2019, venue: 'Int J Educ Technol High Educ',
              doi: '10.1186/s41239-019-0171-0', lang: 'en', docType: 'journal',
            },
            {
              id: '2', marker: '[2]',
              rawCitation: 'Li M, Wang Y. Generative AI and college writing: a multi-campus study. Nat Hum Behav, 2023. DOI:10.1038/nature14539',
              title: 'Generative AI and college writing: a multi-campus study',
              authors: ['Li M', 'Wang Y'], year: 2023, venue: 'Nat Hum Behav',
              doi: '10.1038/nature14539', lang: 'en', docType: 'journal',
            },
            {
              id: '3', marker: '[3]',
              rawCitation: 'Bender E M, McMillan-Major A. On the dangers of stochastic parrots: can language models be too big?. Journal of Artificial Intelligence Research, 2024, 79: 112-128.',
              title: 'On the dangers of stochastic parrots: can language models be too big?',
              authors: ['Bender E M', 'McMillan-Major A'], year: 2024, venue: 'Journal of Artificial Intelligence Research',
              doi: '', lang: 'en', docType: 'journal',
            },
          ];
        } else {
          items = [
            {
              id: '1', marker: '[1]',
              rawCitation: 'Zawacki-Richter O, et al. Systematic review of research on artificial intelligence applications in higher education. Int J Educ Technol High Educ, 2019. DOI:10.1186/s41239-019-0171-0',
              title: 'Systematic review of research on artificial intelligence applications in higher education',
              authors: ['Zawacki-Richter O'], year: 2019, venue: 'Int J Educ Technol High Educ',
              doi: '10.1186/s41239-019-0171-0', lang: 'en', docType: 'journal',
            },
          ];
        }
        res.end(JSON.stringify({
          choices: [{ message: { content: JSON.stringify({ totalDetected: items.length, items }) } }],
        }));
      });
      return;
    }

    if (url.pathname === '/crossref/works/10.1186%2Fs41239-019-0171-0' || url.pathname === '/crossref/works/10.1186/s41239-019-0171-0') {
      res.end(JSON.stringify({
        message: {
          title: ['Systematic review of research on artificial intelligence applications in higher education'],
          subtitle: ['where are the educators?'],
          'container-title': ['International Journal of Educational Technology in Higher Education'],
          DOI: '10.1186/s41239-019-0171-0',
          issued: { 'date-parts': [[2019]] },
          author: [{ given: 'Olaf', family: 'Zawacki-Richter' }],
        },
      }));
      return;
    }
    if (url.pathname === '/crossref/works/10.1038%2Fnature14539' || url.pathname === '/crossref/works/10.1038/nature14539') {
      res.end(JSON.stringify({
        message: {
          title: ['Deep learning'],
          'container-title': ['Nature'],
          DOI: '10.1038/nature14539',
          issued: { 'date-parts': [[2015]] },
          author: [{ given: 'Yann', family: 'LeCun' }, { given: 'Yoshua', family: 'Bengio' }, { given: 'Geoffrey', family: 'Hinton' }],
        },
      }));
      return;
    }
    if (url.pathname === '/crossref/works') {
      const bq = (url.searchParams.get('query.bibliographic') || '').toLowerCase();
      if (bq.includes('stochastic parrots')) {
        res.end(JSON.stringify({
          message: {
            items: [{
              title: ['On the Dangers of Stochastic Parrots: Can Language Models Be Too Big?'],
              'container-title': ['Proceedings of the 2021 ACM Conference on Fairness, Accountability, and Transparency'],
              DOI: '10.1145/3442188.3445922',
              issued: { 'date-parts': [[2021]] },
              author: [{ given: 'Emily M.', family: 'Bender' }, { given: 'Timnit', family: 'Gebru' }, { given: 'Angelina', family: 'McMillan-Major' }],
            }],
          },
        }));
      } else {
        res.end(JSON.stringify({ message: { items: [] } }));
      }
      return;
    }
    if (url.pathname.startsWith('/openalex/works/https://doi.org/10.1186/s41239-019-0171-0')) {
      res.end(JSON.stringify({
        id: 'https://openalex.org/W2981920001',
        doi: 'https://doi.org/10.1186/s41239-019-0171-0',
        display_name: 'Systematic review of research on artificial intelligence applications in higher education – where are the educators?',
        publication_year: 2019,
        primary_location: { source: { display_name: 'International Journal of Educational Technology in Higher Education' } },
        authorships: [{ author: { display_name: 'Olaf Zawacki-Richter' } }],
        abstract_inverted_index: { Systematic: [0], review: [1], of: [2], AI: [3], in: [4], higher: [5], education: [6] },
      }));
      return;
    }
    if (url.pathname === '/openalex/works') {
      res.end(JSON.stringify({ results: [] }));
      return;
    }
    if (url.pathname === '/pubmed/esearch.fcgi') {
      res.end(JSON.stringify({ esearchresult: { idlist: [] } }));
      return;
    }
    if (url.pathname === '/europepmc/search') {
      res.end(JSON.stringify({ resultList: { result: [] } }));
      return;
    }
    res.writeHead(404);
    res.end(JSON.stringify({ responseCode: 100 }));
  });

  await new Promise(r => mockServer.listen(0, '127.0.0.1', r));
  const mockOrigin = `http://127.0.0.1:${mockServer.address().port}`;

  // Pick free ports for college-hub and school-ai-demo.
  const getFreePort = async () => {
    const p = http.createServer();
    await new Promise(r => p.listen(0, '127.0.0.1', r));
    const port = p.address().port;
    await new Promise(r => p.close(r));
    return port;
  };
  const hubPort = await getFreePort();
  const appPort = await getFreePort();
  const hubOrigin = `http://127.0.0.1:${hubPort}`;
  const appOrigin = `http://127.0.0.1:${appPort}`;
  const internalToken = 'citation-e2e-internal-token';

  const hubProc = spawn(hubBinPath, [], {
    env: {
      ...process.env,
      COLLEGE_ADDR: `127.0.0.1:${hubPort}`,
      COLLEGE_DB_PATH: path.join(hubDataDir, 'college_hub.db'),
      COLLEGE_INTERNAL_TOKEN: internalToken,
      COLLEGE_ADMIN_PASSWORD: 'e2e-admin-password',
      COLLEGE_PRODUCTION: 'false',
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  const appProc = spawn(binPath, [], {
    env: {
      ...process.env,
      SCHOOL_AI_DEMO_ADDR: `127.0.0.1:${appPort}`,
      SCHOOL_AI_DEMO_BASE_PATH: '/ai-demo',
      SCHOOL_AI_DEMO_DATA_DIR: dataDir,
      SCHOOL_AI_DAILY_LIMIT: '2',
      COLLEGE_HUB_URL: hubOrigin,
      COLLEGE_INTERNAL_TOKEN: internalToken,
      DEEPSEEK_BASE_URL: `${mockOrigin}/v1`,
      DEEPSEEK_API_KEY: 'mock-test-key',
      DEEPSEEK_MODEL: 'mock-deepseek',
      OLLAMA_BASE_URL: `${mockOrigin}/v1`,
      OLLAMA_API_KEY: 'mock-test-key',
      OLLAMA_MODEL: 'mock-ollama',
      CITATION_CROSSREF_BASE: `${mockOrigin}/crossref`,
      CITATION_OPENALEX_BASE: `${mockOrigin}/openalex`,
      CITATION_DOI_BASE: `${mockOrigin}/doi`,
      CITATION_ARXIV_BASE: `${mockOrigin}/arxiv`,
      CITATION_PUBMED_BASE: `${mockOrigin}/pubmed`,
      CITATION_EUROPEPMC_BASE: `${mockOrigin}/europepmc`,
      OPENALEX_API_KEY: '',
      WFDATA_APP_KEY: '',
      BAIDU_QIANFAN_API_KEY: '',
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  let chrome;
  let ws;
  try {
    await waitHTTP(`${hubOrigin}/health`);
    await waitHTTP(`${appOrigin}/ai-demo/health`);

    // Pre-register a unified test user on college-hub so they start with 30 permanent trial credits.
    const regSend = await fetch(`${hubOrigin}/api/auth/send-code`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Device-FP': '1111222233334444' },
      body: JSON.stringify({ email: 'e2e-cit@univ.edu', purpose: 'register' }),
    }).then(r => r.json());
    assert(regSend.ok && regSend.devCode, 'send-code for registration failed: ' + JSON.stringify(regSend));
    const regResp = await fetch(`${hubOrigin}/api/auth/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Device-FP': '1111222233334444' },
      body: JSON.stringify({ email: 'e2e-cit@univ.edu', code: regSend.devCode, returnTo: '/citation-check/' }),
    });
    const regDone = await regResp.json();
    assert.equal(regDone.ok, true, 'register failed: ' + JSON.stringify(regDone));
    assert.equal(regDone.trialGranted, 300, 'new user must receive 300 trial credits');
    const regCookies = (typeof regResp.headers.getSetCookie === 'function' ? regResp.headers.getSetCookie() : [])
      .map(sc => {
        const pair = sc.split(';')[0];
        const idx = pair.indexOf('=');
        return idx > 0 ? { name: pair.slice(0, idx).trim(), value: pair.slice(idx + 1).trim() } : null;
      })
      .filter(c => c && c.value);
    assert(regCookies.some(c => c.name === 'college_sess'), 'register must issue college_sess cookie');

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
    await call('DOM.enable');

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
    const key = async (k, code) => {
      await call('Input.dispatchKeyEvent', { type: 'keyDown', key: k, code: k, windowsVirtualKeyCode: code });
      await call('Input.dispatchKeyEvent', { type: 'keyUp', key: k, code: k, windowsVirtualKeyCode: code });
    };

    // 1. Homepage #college pill & card check + responsive overflow check
    await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
    await call('Page.navigate', { url: `${appOrigin}/ai-demo/#college` });
    await wait("document.querySelectorAll('#demoFilters button').length >= 7");

    const pills = await ev("[...document.querySelectorAll('#demoFilters button')].map(b => b.textContent.trim())");
    const schoolIdx = pills.indexOf('学校');
    assert(schoolIdx >= 0 && pills[schoolIdx + 1] === '高校', '高校 pill must follow 学校: ' + pills.join(' | '));
    assert.equal(await ev("document.querySelector('#categoryTitle').textContent"), '高校 · 科研选题、论文核查与绘图');
    assert.equal(await ev("document.querySelector('[data-demo=\"citation-check\"]').hidden"), false);

    for (const w of [375, 768, 1440]) {
      await call('Emulation.setDeviceMetricsOverride', { width: w, height: 900, deviceScaleFactor: 1, mobile: w < 500 });
      await new Promise(r => setTimeout(r, 120));
      assert.equal(await ev('document.documentElement.scrollWidth <= window.innerWidth'), true, `home overflow at ${w}`);
    }

    // 2. Click into /ai-demo/cases/citation-check/
    await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
    await ev("document.querySelector('[data-demo=\"citation-check\"] button').click()");
    await wait("location.pathname.endsWith('/cases/citation-check/') && document.querySelectorAll('#cardList .card').length === 6");
    await wait("document.querySelector('#modelStatus').textContent.includes('核查引擎：')");

    // 3. Responsive & Header contract across 375 / 768 / 1440
    for (const w of [375, 768, 1440]) {
      await call('Emulation.setDeviceMetricsOverride', { width: w, height: 900, deviceScaleFactor: 1, mobile: w < 500 });
      await new Promise(r => setTimeout(r, 150));
      const layout = await ev(`(() => {
        const nav = document.querySelector('.case-nav');
        const brand = nav.querySelector('.brand').getBoundingClientRect();
        const back = nav.querySelector('.case-return').getBoundingClientRect();
        const nr = nav.getBoundingClientRect();
        const padR = parseFloat(getComputedStyle(nav).paddingRight);
        const dupReturns = [...document.querySelectorAll('a,button')].filter(el => /全部\\s*(demo|案例)/.test(el.textContent) && el.getBoundingClientRect().height > 0).length;
        return {
          noOverflow: document.documentElement.scrollWidth <= window.innerWidth,
          backH: back.height,
          sameRowDiff: Math.abs((back.top + back.bottom - brand.top - brand.bottom) / 2),
          rightDiff: Math.abs(back.right - (nr.right - padR)),
          dupReturns,
        };
      })()`);
      assert.equal(layout.noOverflow, true, `citation page overflow at ${w}`);
      assert(layout.backH >= 44, `case-return height ${layout.backH} < 44 at ${w}`);
      assert(layout.sameRowDiff < 3, `nav brand/return not aligned at ${w}: ${layout.sameRowDiff}`);
      assert(layout.rightDiff <= 3, `case-return not right-aligned at ${w}: ${layout.rightDiff}`);
      assert.equal(layout.dupReturns, 1, `duplicate return link count=${layout.dupReturns} at ${w}`);
    }

    await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });

    // 4. Sample section: 6 cards, filter chips, bidirectional highlight & roving keyboard nav
    await ev("document.querySelector('#sampleFilters [data-f=\"risk\"]').click()");
    assert.equal(await ev("[...document.querySelectorAll('#cardList .card')].filter(c => !c.hidden).length"), 2);
    await ev("document.querySelector('#sampleFilters [data-f=\"all\"]').click()");
    assert.equal(await ev("[...document.querySelectorAll('#cardList .card')].filter(c => !c.hidden).length"), 6);

    // The sample carries only a reference list (no paper body)
    assert.equal(await ev("document.querySelectorAll('.paper .body').length"), 0);
    assert.equal(await ev("document.querySelectorAll('.paper .refli').length"), 6);

    // Click reference row [2] -> row 2 highlighted + card-2 highlighted
    await ev("document.querySelector('.paper .refli[data-ref=\"2\"]').click()");
    assert.equal(await ev("document.querySelector('.paper [data-refli=\"2\"]').classList.contains('is-lit')"), true);
    assert.equal(await ev("document.querySelector('#card-2').classList.contains('is-highlight')"), true);

    // Click card [5] index -> reverse highlight reference row 5
    await ev("document.querySelector('#card-5 .idx').click()");
    assert.equal(await ev("document.querySelector('.paper [data-refli=\"5\"]').classList.contains('is-lit')"), true);
    assert.equal(await ev("document.querySelector('.paper [data-refli=\"2\"]').classList.contains('is-lit')"), false);

    // Keyboard roving tabindex on the reference rows
    await ev("document.querySelector('.paper .refli[data-ref=\"1\"]').focus()");
    await key('ArrowDown', 40);
    assert.equal(await ev("document.activeElement.dataset.ref"), '2');
    await key('ArrowUp', 38);
    assert.equal(await ev("document.activeElement.dataset.ref"), '1');

    // 5. Attach unified SSO cookies from college-hub registration (30 trial credits),
    //    refresh #college-account-bar, then run Sample A (300 -> 270 credits, quota 1/2).
    for (const c of regCookies) {
      await call('Network.setCookie', {
        name: c.name,
        value: c.value,
        url: appOrigin,
        path: '/',
        httpOnly: true,
      });
    }
    await ev("window.CollegeAccountBar && window.CollegeAccountBar.refresh()");
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '300'");

    // The consent checkbox was removed at the user's request; the page sends consent implicitly.
    assert.equal(await ev("document.querySelector('#consent')"), null);
    assert.equal(await ev("document.querySelector('#run').disabled"), true);
    await ev("document.querySelector('#fillA').click()");
    assert.equal(await ev("document.querySelector('#run').disabled"), false);
    await ev("document.querySelector('#run').click()");
    await wait("document.querySelectorAll('#liveCards .card').length === 3");
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '270'");

    const liveSummary = await ev(`({
      totalText: document.querySelector('#liveMeter .total').textContent,
      verdicts: [...document.querySelectorAll('#liveCards .card')].map(c => c.dataset.verdict),
      draft: document.querySelector('#reportText').value,
    })`);
    assert.equal(liveSummary.totalText.trim(), '共核查 3 条文献');
    assert.deepEqual(liveSummary.verdicts, ['verified', 'high_risk', 'metadata_mismatch']);
    assert(liveSummary.draft.includes('参考文献核查待确认清单'), 'missing feedback draft header');
    assert(liveSummary.draft.includes('Deep learning'), 'feedback draft should include hijacked DOI actual title');
    assert.equal(aiCallCount, 1, 'bibliographic-only check must make exactly 1 AI call');
    assert.equal(await ev("document.querySelectorAll('.said, [data-f=\"quote\"], [data-st=\"quote\"]').length"), 0);

    // The standalone tool and the demo must use the same API, SSO session (27 credits), and counter.
    await ev("document.querySelector('a[href=\"/citation-check/\"]').click()");
    await wait("location.pathname === '/citation-check/' && document.querySelector('#modelStatus')?.textContent.includes('核查引擎：')");
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '270'");
    for (const width of [375, 768, 1440]) {
      await call('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: width < 500 });
      assert.equal(await ev('document.documentElement.scrollWidth <= window.innerWidth'), true, `workbench overflow at ${width}`);
    }
    await call('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
    await ev("document.querySelector('#fillA').click()");
    assert.equal(await ev("document.querySelector('#run').disabled"), false);
    await ev("document.querySelector('#clear').click()");
    assert.equal(await ev("document.querySelector('#run').disabled"), true);
    // 6. Standalone workbench: .docx upload check (270 -> 240 credits, uses quota 2/2)
    await ev("document.querySelector('#tab-file').click()");
    const docNode = await call('DOM.getDocument', { depth: -1 });
    const fileInputNode = await call('DOM.querySelector', { nodeId: docNode.root.nodeId, selector: '#file' });
    await call('DOM.setFileInputFiles', { nodeId: fileInputNode.nodeId, files: [docxPath] });
    await wait("!document.querySelector('#filechip').hidden");
    await ev("document.querySelector('#run').click()");
    await wait("document.querySelectorAll('#liveCards .card').length === 1 && document.querySelector('#liveMeter .total').textContent.includes('1 条')");
    await wait("document.querySelector('#college-account-bar .cab-credits-num')?.textContent.trim() === '240'");
    assert.equal(await ev("document.querySelector('#liveCards .card').dataset.verdict"), 'verified');
    // Since daily limit is 2 and 2 checks ran, quota is now spent -> button disabled
    await wait("document.querySelector('#run').disabled && document.querySelector('#run').textContent.includes('用完')");

    // Also verify direct 429 QUOTA_EXCEEDED UI handling by reloading (status reports remaining=0)
    // and testing POST response directly via fetch.
    const quota429 = await ev(`(async () => {
      const r = await fetch('/ai-demo/api/citation-check', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: '[1] Test 2024', consent: true }),
      });
      return { status: r.status, body: await r.json() };
    })()`);
    assert.equal(quota429.status, 429);
    assert.equal(quota429.body.code, 'QUOTA_EXCEEDED');

    await ev("document.querySelector('.examples-link').click()");
    await wait("location.pathname.endsWith('/cases/citation-check/') && location.hash === '#sample' && document.querySelectorAll('#cardList .card').length === 6");
    // 7. Click top-right ← 全部案例 -> returns to #college with zero /api/state requests
    await ev("document.querySelector('.case-nav .case-return').click()");
    await wait("location.pathname.endsWith('/ai-demo/') && location.hash === '#college'");
    await wait("document.querySelector('#demoFilters [aria-pressed=\"true\"]').dataset.cat === 'college'");
    const stateRequests = await ev("performance.getEntriesByType('resource').filter(r => r.name.includes('/api/state')).length");
    assert.equal(stateRequests, 0, 'returning to #college must not trigger /api/state');

    assert.deepEqual(errors, [], 'browser console/runtime errors: ' + errors.join('; '));
    console.log('PASS citation-check E2E: catalog, case and standalone workbench at 375/768/1440, samples, keyboard navigation, text and DOCX checks, shared quota, return to #college, 0 JS errors');
  } finally {
    if (ws) ws.close();
    if (chrome && chrome.exitCode === null) {
      const exited = new Promise(r => chrome.once('exit', r));
      chrome.kill('SIGTERM');
      await exited;
    }
    if (appProc && appProc.exitCode === null) {
      const exited = new Promise(r => appProc.once('exit', r));
      appProc.kill('SIGTERM');
      await exited;
    }
    if (hubProc && hubProc.exitCode === null) {
      const exited = new Promise(r => hubProc.once('exit', r));
      hubProc.kill('SIGTERM');
      await exited;
    }
    mockServer.close();
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
})().catch(e => {
  console.error(e);
  process.exitCode = 1;
});

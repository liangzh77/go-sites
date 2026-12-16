(() => {
  'use strict';

  const ROOT = document.documentElement.dataset.demoBase || new URL('../../', location.href).pathname.replace(/\/$/, '');
  const STATUS_URL = ROOT + '/api/citation-check/status';
  const CHECK_URL = ROOT + '/api/citation-check';
  const VISIT_URL = ROOT + '/api/visit';

  if (typeof navigator.sendBeacon === 'function' && /^https?:/.test(location.protocol)) {
    try {
      navigator.sendBeacon(VISIT_URL, location.pathname);
    } catch (_) {}
  }

  const $ = (id) => document.getElementById(id);

  // --- Utilities & XSS / URL safety ----------------------------------------

  const escapeHTML = (s) => String(s ?? '').replace(/[&<>"']/g, (c) =>
    ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  function safeAcademicURL(raw) {
    const s = String(raw || '').trim();
    if (!s) return '';
    const allow = [
      'https://doi.org/',
      'https://arxiv.org/',
      'https://openalex.org/',
      'https://pubmed.ncbi.nlm.nih.gov/',
    ];
    return allow.some((prefix) => s.startsWith(prefix)) ? s : '';
  }

  function safeWebURL(raw) {
    const s = String(raw || '').trim();
    if (!s || s.length > 500) return '';
    return /^https?:\/\/[^\s"'<>]+$/i.test(s) ? s : '';
  }

  let toastTimer = 0;
  function showToast(msg) {
    const el = $('toast');
    if (!el) return;
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 2800);
  }

  async function copyText(text, okMsg) {
    try {
      await navigator.clipboard.writeText(text);
      showToast(okMsg || '已复制到剪贴板');
    } catch (_) {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      try {
        document.execCommand('copy');
        showToast(okMsg || '已复制到剪贴板');
      } catch (e) {
        showToast('自动复制失败，请手动选中复制');
      } finally {
        ta.remove();
      }
    }
  }

  // --- Four-state mapping --------------------------------------------------

  const VERDICT_META = {
    verified:          { st: 'ok',   sym: '✓', label: '已核实' },
    high_risk:         { st: 'risk', sym: '✕', label: '高度可疑' },
    metadata_mismatch: { st: 'warn', sym: '△', label: '信息有误' },
    manual_check:      { st: 'rev',  sym: '?', label: '待人工复核' },
  };

  function verdictInfo(verdict) {
    return VERDICT_META[verdict] || VERDICT_META.manual_check;
  }

  // --- Preset 6-item teaching sample (Crossref-verified real records) ------

  const SAMPLE_ITEMS = [
    {
      id: '1',
      marker: '[1]',
      rawCitation: 'Zawacki-Richter O, Marín V I, Bond M, et al. Systematic review of research on artificial intelligence applications in higher education – where are the educators?. Int J Educ Technol High Educ, 2019, 16: 39. DOI:10.1186/s41239-019-0171-0',
      parsed: {
        title: 'Systematic review of research on artificial intelligence applications in higher education – where are the educators?',
        authors: ['Zawacki-Richter O', 'Marín V I', 'Bond M'],
        year: 2019,
        venue: 'Int J Educ Technol High Educ',
        doi: '10.1186/s41239-019-0171-0',
        lang: 'en',
        docType: 'journal',
      },
      verdict: 'verified',
      verdictLabel: '已核实',
      reasonTag: '',
      evidenceSummary: 'DOI 10.1186/s41239-019-0171-0 有效，标题、作者、发表年份（2019）与期刊（International Journal of Educational Technology in Higher Education）均与 Crossref / OpenAlex 记录吻合。',
      sourcesChecked: ['Crossref', 'OpenAlex', 'DOI.org'],
      sourceHits: { Crossref: 'hit', OpenAlex: 'hit', 'DOI.org': 'hit' },
      matchedWork: {
        title: 'Systematic review of research on artificial intelligence applications in higher education – where are the educators?',
        authors: ['Olaf Zawacki-Richter', 'Victoria I. Marín', 'Melissa Bond', 'Franziska Gouverneur'],
        year: 2019,
        venue: 'International Journal of Educational Technology in Higher Education',
        doi: '10.1186/s41239-019-0171-0',
        url: 'https://doi.org/10.1186/s41239-019-0171-0',
      },
      diffs: [],
      teacherQuestion: '',
      searchQuery: '"Systematic review of research on artificial intelligence applications in higher education" Zawacki-Richter 2019',
    },
    {
      id: '2',
      marker: '[2]',
      rawCitation: 'Li M, Wang Y. Generative AI and college writing: a multi-campus study. Nat Hum Behav, 2023. DOI:10.1038/nature14539',
      parsed: {
        title: 'Generative AI and college writing: a multi-campus study',
        authors: ['Li M', 'Wang Y'],
        year: 2023,
        venue: 'Nat Hum Behav',
        doi: '10.1038/nature14539',
        lang: 'en',
        docType: 'journal',
      },
      verdict: 'high_risk',
      verdictLabel: '高度可疑',
      reasonTag: 'DOI 张冠李戴',
      evidenceSummary: '引文所附 DOI 10.1038/nature14539 实际指向 2015 年 Nature 综述《Deep learning》（LeCun, Bengio & Hinton），与所写标题完全不符，且按标题在 Crossref / OpenAlex 中未检索到匹配记录。',
      sourcesChecked: ['Crossref', 'OpenAlex', 'DOI.org'],
      sourceHits: { Crossref: 'hit', OpenAlex: 'hit', 'DOI.org': 'hit' },
      matchedWork: null,
      doiActualWork: {
        title: 'Deep learning',
        authors: ['Yann LeCun', 'Yoshua Bengio', 'Geoffrey Hinton'],
        year: 2015,
        venue: 'Nature',
        doi: '10.1038/nature14539',
        url: 'https://doi.org/10.1038/nature14539',
      },
      diffs: [],
      teacherQuestion: '请提供第 [2] 条文献的原文 PDF 首页或数据库检索页面。所标 DOI 实际对应 2015 年 Nature 综述《Deep learning》，与所引标题不符，请核对是否误填 DOI 或需更换引用来源。',
      searchQuery: '"Generative AI and college writing: a multi-campus study" Li 2023',
    },
    {
      id: '3',
      marker: '[3]',
      rawCitation: 'Chen X, Thompson R. Longitudinal effects of generative AI feedback on undergraduate academic writing self-efficacy. Assess Eval High Educ, 2024, 49(3): 412–428. DOI:10.1080/02602938.2024.9984127',
      parsed: {
        title: 'Longitudinal effects of generative AI feedback on undergraduate academic writing self-efficacy',
        authors: ['Chen X', 'Thompson R'],
        year: 2024,
        venue: 'Assess Eval High Educ',
        doi: '10.1080/02602938.2024.9984127',
        lang: 'en',
        docType: 'journal',
      },
      verdict: 'high_risk',
      verdictLabel: '高度可疑',
      reasonTag: 'DOI 不存在 · 全库未检出',
      evidenceSummary: '所附 DOI 10.1080/02602938.2024.9984127 在 DOI.org、Crossref 与 OpenAlex 均返回 404 不存在，按标题与作者检索开放学术库也未发现对应记录。',
      sourcesChecked: ['Crossref', 'OpenAlex', 'DOI.org'],
      sourceHits: { Crossref: 'miss', OpenAlex: 'miss', 'DOI.org': 'miss' },
      matchedWork: null,
      diffs: [],
      teacherQuestion: '第 [3] 条所附 DOI 返回不存在，且开放学术库按标题未检出该论文；请核对标题、期刊及卷期页码，并提供原文链接或 PDF 首页。',
      searchQuery: '"Longitudinal effects of generative AI feedback on undergraduate academic writing self-efficacy" Chen 2024',
    },
    {
      id: '4',
      marker: '[4]',
      rawCitation: 'Bender E M, McMillan-Major A. On the dangers of stochastic parrots: can language models be too big?. Journal of Artificial Intelligence Research, 2024, 79: 112–128.',
      parsed: {
        title: 'On the dangers of stochastic parrots: can language models be too big?',
        authors: ['Bender E M', 'McMillan-Major A'],
        year: 2024,
        venue: 'Journal of Artificial Intelligence Research',
        doi: '',
        lang: 'en',
        docType: 'journal',
      },
      verdict: 'metadata_mismatch',
      verdictLabel: '信息有误',
      reasonTag: '年份与载体不符',
      evidenceSummary: '权威开放学术库命中同名真实论文（DOI 10.1145/3442188.3445922），但所写发表年份与载体均与官方记录有明显出入。',
      sourcesChecked: ['Crossref', 'OpenAlex'],
      sourceHits: { Crossref: 'hit', OpenAlex: 'hit' },
      matchedWork: {
        title: 'On the Dangers of Stochastic Parrots: Can Language Models Be Too Big?',
        authors: ['Emily M. Bender', 'Timnit Gebru', 'Angelina McMillan-Major', 'Shmargaret Shmitchell'],
        year: 2021,
        venue: 'Proceedings of the 2021 ACM Conference on Fairness, Accountability, and Transparency (FAccT \'21)',
        doi: '10.1145/3442188.3445922',
        url: 'https://doi.org/10.1145/3442188.3445922',
      },
      diffs: [
        { field: '年份', claimed: '2024', actual: '2021' },
        { field: '发表载体', claimed: 'Journal of Artificial Intelligence Research', actual: 'Proceedings of the 2021 ACM Conference on Fairness, Accountability, and Transparency (FAccT \'21)' },
        { field: '合著者', claimed: 'Bender E M, McMillan-Major A', actual: 'Emily M. Bender, Timnit Gebru, Angelina McMillan-Major, Shmargaret Shmitchell' },
      ],
      teacherQuestion: '第 [4] 条文献真实存在，但实际发表于 2021 年 ACM FAccT 会议而非 2024 年 JAIR，且遗漏合著者；请按权威记录核对并更正参考文献条目。',
      searchQuery: '"On the Dangers of Stochastic Parrots" Bender 2021',
    },
    {
      id: '5',
      marker: '[5]',
      rawCitation: 'Vaswani A, Shazeer N, Parmar N, et al. Attention is all you need. NeurIPS, 2017.',
      parsed: {
        title: 'Attention is all you need',
        authors: ['Vaswani A', 'Shazeer N', 'Parmar N'],
        year: 2017,
        venue: 'NeurIPS',
        doi: '',
        lang: 'en',
        docType: 'conference',
      },
      verdict: 'verified',
      verdictLabel: '已核实',
      reasonTag: '',
      evidenceSummary: '权威开放学术库命中《Attention Is All You Need》（NeurIPS 2017, 30: 5998–6008），标题、作者、年份与载体均吻合。这类记录常被误报为“会议页码不存在”，实际是 NeurIPS 论文集页码形式（30: 5998–6008），未计为错误。',
      sourcesChecked: ['Crossref', 'OpenAlex'],
      sourceHits: { Crossref: 'hit', OpenAlex: 'hit' },
      matchedWork: {
        title: 'Attention Is All You Need',
        authors: ['Ashish Vaswani', 'Noam Shazeer', 'Niki Parmar', 'Jakob Uszkoreit'],
        year: 2017,
        venue: 'Advances in Neural Information Processing Systems (NeurIPS)',
        doi: '',
        url: 'https://openalex.org/W2963403868',
      },
      diffs: [],
      teacherQuestion: '',
      searchQuery: '"Attention Is All You Need" Vaswani 2017',
    },
    {
      id: '6',
      marker: '[6]',
      rawCitation: '王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径[J]. 现代教育技术, 2022, 32(5): 88–95.',
      parsed: {
        title: '生成式人工智能融入高校教学的实践路径',
        authors: ['王雪梅', '陈丽'],
        year: 2022,
        venue: '现代教育技术',
        doi: '',
        lang: 'zh',
        docType: 'journal',
      },
      verdict: 'manual_check',
      verdictLabel: '待人工复核',
      reasonTag: '知网/万方闭源库 · 一键跳转核对',
      evidenceSummary: '已检索国际开放库（Crossref / OpenAlex / EuropePMC）未命中，且本次未启用联网题录检索（百度搜索额度或配置不可用），因此还不能判断该标题是否存在。可用下方按钮到百度学术或万方自查一次。',
      sourcesChecked: ['Crossref', 'OpenAlex', 'EuropePMC'],
      sourceHits: { Crossref: 'miss', OpenAlex: 'miss', EuropePMC: 'miss' },
      matchedWork: null,
      diffs: [],
      teacherQuestion: '第 [6] 条为无国际 DOI 的中文期刊文献，本次联网题录检索不可用，请点击右侧按钮到百度学术或万方核对刊期与页码。',
      searchQuery: '王雪梅 生成式人工智能融入高校教学的实践路径 现代教育技术 2022',
    },
  ];

  // --- Shared Evidence Card Renderer (strictly escaped) --------------------

  const ARROW_SVG = '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>';

  function renderCardHTML(item, opts = {}) {
    const info = verdictInfo(item.verdict);
    const cardPrefix = opts.prefix || 'card-';
    const cardId = cardPrefix + encodeURIComponent(item.id);
    const isSample = !!opts.isSample;

    const sourcesHTML = (item.sourcesChecked || []).map((src) => {
      let cls = 'src';
      if (item.sourceHits && item.sourceHits[src]) {
        cls += ' ' + item.sourceHits[src];
      } else if (item.verdict === 'verified' || item.verdict === 'metadata_mismatch') {
        cls += ' hit';
      } else if (item.verdict === 'high_risk' && !item.doiActualWork) {
        cls += ' miss';
      }
      return `<span class="${cls}">${escapeHTML(src)}</span>`;
    }).join('');

    const idxTag = isSample
      ? `<button class="idx" type="button" data-jump-ref="${escapeHTML(item.id)}" title="定位到左侧参考文献">${escapeHTML(item.marker)}</button>`
      : `<span class="idx">${escapeHTML(item.marker)}</span>`;

    const subtagHTML = item.reasonTag
      ? `<span class="subtag st-${info.st}">${escapeHTML(item.reasonTag)}</span>`
      : '';

    let evidenceHTML = '';

    // 1. Hijacked / mismatched DOI or arXiv comparison box
    if (item.doiActualWork) {
      const actual = item.doiActualWork;
      const safeURL = safeAcademicURL(actual.url || (actual.doi ? 'https://doi.org/' + actual.doi : ''));
      const isArxivTarget = !actual.doi && safeURL.startsWith('https://arxiv.org/');
      const linkLabel = actual.doi || (isArxivTarget ? safeURL.replace('https://arxiv.org/abs/', 'arXiv:') : safeURL);
      const linkHTML = safeURL
        ? `<br><a href="${escapeHTML(safeURL)}" target="_blank" rel="noopener noreferrer">${escapeHTML(linkLabel)} ↗</a>`
        : '';
      const claimedTitle = item.parsed?.title || item.rawCitation;
      const claimedVenue = [item.parsed?.venue, item.parsed?.year || ''].filter(Boolean).join(', ');
      const actualMeta = [
        Array.isArray(actual.authors) && actual.authors.length ? actual.authors.slice(0, 3).join(', ') : '',
        actual.venue,
        actual.year || '',
      ].filter(Boolean).join(' · ');

      evidenceHTML += `
        <div class="vs">
          <div class="cell">
            <h5>论文声称的文献</h5>
            《${escapeHTML(claimedTitle)}》${claimedVenue ? ' · ' + escapeHTML(claimedVenue) : ''}
          </div>
          <div class="mid">${ARROW_SVG}</div>
          <div class="cell truth">
            <h5>${isArxivTarget ? '该 arXiv 编号实际指向' : '该 DOI 实际指向'}</h5>
            《${escapeHTML(actual.title)}》${actualMeta ? ' · ' + escapeHTML(actualMeta) : ''}${linkHTML}
          </div>
        </div>`;
    }

    // 2. Metadata diff table
    if (Array.isArray(item.diffs) && item.diffs.length > 0) {
      const rows = item.diffs.map((d) => `
        <tr>
          <td data-th="字段">${escapeHTML(d.field)}</td>
          <td data-th="输入内容" class="bad">${escapeHTML(d.claimed)}</td>
          <td data-th="权威库记录">${escapeHTML(d.actual)}</td>
        </tr>`).join('');
      evidenceHTML += `
        <table class="diff">
          <thead><tr><th>字段</th><th>输入内容</th><th>权威库记录</th></tr></thead>
          <tbody>${rows}</tbody>
        </table>`;
    }

    // 3.5 Baidu public title-record evidence (Chinese citations without DOI coverage)
    if (Array.isArray(item.webEvidence) && item.webEvidence.length > 0) {
      const rows = item.webEvidence.map((e) => {
        const u = safeWebURL(e.url);
        const label = escapeHTML(e.title || u || '');
        return `<li>${u ? `<a href="${escapeHTML(u)}" target="_blank" rel="noopener noreferrer">${label} ↗</a>` : label}</li>`;
      }).join('');
      const total = Number(item.webSearchCount) || item.webEvidence.length;
      const head = total > item.webEvidence.length
        ? `百度题录检索（共返回 ${total} 条，以下是与你这条题目相关的 ${item.webEvidence.length} 条）`
        : `百度题录检索（共 ${item.webEvidence.length} 条相关网页）`;
      evidenceHTML += `
        <div class="webhits">
          <h5>${escapeHTML(head)}</h5>
          <ul>${rows}</ul>
        </div>`;
    }

    // 4. Matched work or notebox summary
    const matched = item.matchedWork;
    const matchedURL = matched ? safeAcademicURL(matched.url || (matched.doi ? 'https://doi.org/' + matched.doi : '')) : '';
    if (!item.doiActualWork && (!item.diffs || item.diffs.length === 0)) {
      const matchedLine = matched
        ? `<div>权威库记录：《${escapeHTML(matched.title)}》${matched.venue ? ' · ' + escapeHTML(matched.venue) : ''}${matched.year ? ' (' + escapeHTML(matched.year) + ')' : ''}${matchedURL ? ` · <a href="${escapeHTML(matchedURL)}" target="_blank" rel="noopener noreferrer">核对原记录 ↗</a>` : ''}</div>`
        : '';
      evidenceHTML += `
        <div class="notebox st-${info.st}">
          <div>${escapeHTML(item.evidenceSummary)}</div>
          ${matchedLine}
        </div>`;
    } else if (matched && matchedURL && item.verdict === 'metadata_mismatch') {
      evidenceHTML += `<div class="notebox st-warn"><div>权威库命中记录：《${escapeHTML(matched.title)}》（${escapeHTML(matched.year || '')}） · <a href="${escapeHTML(matchedURL)}" target="_blank" rel="noopener noreferrer">查看权威库原文 ↗</a></div></div>`;
    }

    // Action buttons
    const feedbackOneLine = item.teacherQuestion
      ? `${item.marker}（${info.label}）${item.teacherQuestion}`
      : `${item.marker}（已核实）文献标题、作者、年份与发表载体与权威开放学术库记录一致。`;

    const actionBtns = [];
    const lookupTerm = String(item.parsed?.title || item.searchQuery || '').trim();
    if (item.parsed?.lang === 'zh' && item.searchQuery) {
      if (item.verdict === 'manual_check' && lookupTerm) {
        const zhQ = encodeURIComponent([item.parsed?.title, (item.parsed?.authors || [])[0] || ''].filter(Boolean).join(' ') || lookupTerm);
        actionBtns.push(`<a class="mini" href="https://xueshu.baidu.com/s?wd=${zhQ}" target="_blank" rel="noopener noreferrer">百度学术核对 ↗</a>`);
        actionBtns.push(`<a class="mini" href="https://s.wanfangdata.com.cn/paper?q=${zhQ}" target="_blank" rel="noopener noreferrer">万方检索 ↗</a>`);
      }
      actionBtns.push(`<button class="mini" type="button" data-copy-query="${escapeHTML(item.searchQuery)}">复制知网检索词</button>`);
    } else if (item.searchQuery && item.verdict !== 'verified') {
      actionBtns.push(`<button class="mini" type="button" data-copy-query="${escapeHTML(item.searchQuery)}">复制检索词</button>`);
    }
    actionBtns.push(`<button class="mini" type="button" data-copy-item="${escapeHTML(feedbackOneLine)}">复制此条反馈</button>`);

    const checkLink = safeAcademicURL(
      (item.doiActualWork && (item.doiActualWork.url || (item.doiActualWork.doi ? 'https://doi.org/' + item.doiActualWork.doi : ''))) ||
      (matched && (matched.url || (matched.doi ? 'https://doi.org/' + matched.doi : '')))
    );
    if (checkLink) {
      actionBtns.push(`<a class="mini" href="${escapeHTML(checkLink)}" target="_blank" rel="noopener noreferrer">核对原记录 ↗</a>`);
    } else if (item.parsed?.lang !== 'zh' && item.verdict !== 'verified' && lookupTerm) {
      actionBtns.push(`<a class="mini" href="https://scholar.google.com/scholar?q=${encodeURIComponent(item.searchQuery || lookupTerm)}" target="_blank" rel="noopener noreferrer">Google Scholar ↗</a>`);
    }

    const askHTML = item.teacherQuestion
      ? `<p class="ask"><b>建议核实：</b>${escapeHTML(item.teacherQuestion)}</p>`
      : item.verdict === 'verified'
        ? `<p class="ask"><b>核对说明：</b>该条目在开放学术库中信息吻合，暂无异常差异。</p>`
        : `<p class="ask"><b>核对说明：</b>该条自动核验未得出确定结论，请按上方提示人工核对。</p>`;

    return `
      <article class="card" data-st="${info.st}" data-verdict="${escapeHTML(item.verdict)}" id="${cardId}" tabindex="-1">
        <div class="card-top">
          ${idxTag}
          <span class="badge st-${info.st}"><span class="sym" aria-hidden="true">${info.sym}</span>${escapeHTML(item.verdictLabel || info.label)}</span>
          ${subtagHTML}
          <span class="srcs">${sourcesHTML}</span>
        </div>
        <p class="cit">${escapeHTML(item.rawCitation)}</p>
        ${evidenceHTML}
        <div class="card-foot">
          ${askHTML}
          <div class="card-actions">${actionBtns.join('')}</div>
        </div>
      </article>`;
  }

  // --- Sample Section Rendering & Bidirectional Linking --------------------

  const sampleList = $('cardList');
  const sampleFilters = $('sampleFilters');
  const filterStat = $('filterStat');
  const marks = [...document.querySelectorAll('.paper .refli[data-ref]')];
  let highlightTimer = 0;

  function renderSampleCards() {
    if (!sampleList) return;
    sampleList.innerHTML = SAMPLE_ITEMS.map((item) => renderCardHTML(item, { prefix: 'card-', isSample: true })).join('');
  }

  function setSampleFilter(f) {
    if (!sampleFilters || !sampleList) return;
    sampleFilters.querySelectorAll('.fchip').forEach((btn) => {
      btn.setAttribute('aria-pressed', String(btn.dataset.f === f));
    });
    let shown = 0;
    sampleList.querySelectorAll('.card').forEach((card) => {
      const match = f === 'all' || card.dataset.st === f;
      card.hidden = !match;
      if (match) shown++;
    });
    if (filterStat) {
      filterStat.textContent = `已筛选出 ${shown} 条样本参考文献`;
    }
  }

  function linkRef(n, { focus = false, scrollPaper = false, scrollCard = true } = {}) {
    document.querySelectorAll('#cardList .card.is-highlight').forEach((c) => c.classList.remove('is-highlight'));
    document.querySelectorAll('.paper .refli.is-active').forEach((m) => m.classList.remove('is-active'));
    document.querySelectorAll('.paper .is-lit').forEach((el) => el.classList.remove('is-lit'));

    const card = document.getElementById('card-' + n);
    const mark = document.querySelector(`.paper .refli[data-ref="${n}"]`);
    const sent = null;
    const refLi = document.querySelector(`.paper [data-refli="${n}"]`);

    if (!card) return;
    if (card.hidden) setSampleFilter('all');

    card.classList.add('is-highlight');
    mark?.classList.add('is-active');
    sent?.classList.add('is-lit');
    refLi?.classList.add('is-lit');

    // Sync roving tabindex onto active marker
    marks.forEach((m) => { m.tabIndex = m.dataset.ref === String(n) ? 0 : -1; });

    if (scrollCard) {
      card.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    }
    if (scrollPaper && (sent || mark)) {
      (sent || mark).scrollIntoView({ block: 'center', behavior: 'smooth' });
    }
    if (focus) {
      card.focus({ preventScroll: true });
    }
    clearTimeout(highlightTimer);
    highlightTimer = setTimeout(() => {
      card.classList.remove('is-highlight');
    }, 2400);
  }

  renderSampleCards();

  sampleFilters?.addEventListener('click', (e) => {
    const btn = e.target.closest('.fchip');
    if (!btn) return;
    setSampleFilter(btn.dataset.f);
  });

  marks.forEach((mark, idx) => {
    mark.addEventListener('click', () => linkRef(mark.dataset.ref, { focus: false, scrollCard: true }));
    mark.addEventListener('keydown', (e) => {
      let next;
      if (e.key === 'ArrowDown' || e.key === 'ArrowRight') next = (idx + 1) % marks.length;
      else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') next = (idx - 1 + marks.length) % marks.length;
      else if (e.key === 'Home') next = 0;
      else if (e.key === 'End') next = marks.length - 1;
      if (next !== undefined) {
        e.preventDefault();
        marks.forEach((m, i) => { m.tabIndex = i === next ? 0 : -1; });
        marks[next].focus();
        return;
      }
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        linkRef(mark.dataset.ref, { focus: true, scrollCard: true });
      }
    });
  });

  // Delegated click handlers for sample cards & live result cards
  document.addEventListener('click', (e) => {
    const jump = e.target.closest('[data-jump-ref]');
    if (jump) {
      linkRef(jump.dataset.jumpRef, { scrollPaper: true, scrollCard: false });
      return;
    }
    const copyItemBtn = e.target.closest('[data-copy-item]');
    if (copyItemBtn) {
      copyText(copyItemBtn.dataset.copyItem, '已复制此条核查反馈');
      return;
    }
    const copyQueryBtn = e.target.closest('[data-copy-query]');
    if (copyQueryBtn) {
      copyText(copyQueryBtn.dataset.copyQuery, '已复制检索词，可直接粘贴到数据库搜索');
    }
  });

  // --- Live Workbench ------------------------------------------------------

  const SAMPLE_A = `参考文献：
[1] Zawacki-Richter O, Marín V I, Bond M, et al. Systematic review of research on artificial intelligence applications in higher education – where are the educators?. Int J Educ Technol High Educ, 2019, 16: 39. DOI:10.1186/s41239-019-0171-0
[2] Li M, Wang Y. Generative AI and college writing: a multi-campus study. Nat Hum Behav, 2023. DOI:10.1038/nature14539
[3] Bender E M, McMillan-Major A. On the dangers of stochastic parrots: can language models be too big?. Journal of Artificial Intelligence Research, 2024, 79: 112-128.`;

  const SAMPLE_B = `参考文献：
[1] Vaswani A, Shazeer N, Parmar N, et al. Attention is all you need. Advances in Neural Information Processing Systems, 2017, 30: 5998-6008.
[2] Chen X, Thompson R. Longitudinal effects of generative AI feedback on undergraduate academic writing self-efficacy. Assess Eval High Educ, 2024, 49(3): 412-428. DOI:10.1080/02602938.2024.9984127
[3] 王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径[J]. 现代教育技术, 2022, 32(5): 88-95.`;

  const SAMPLE_C = `参考文献：
[1] Singhal K, Azizi S, Tu T, et al. Large language models encode clinical knowledge. Nature, 2023, 620: 172-180. DOI:10.1038/s41586-023-06291-2
[2] Vaswani A, Shazeer N, Parmar N, et al. Attention is all you need. NeurIPS, 2017, 30: 5998-6008.
[3] He K, Zhang X, Ren S, Sun J. Deep residual learning for image recognition. CVPR, 2016: 770-778. DOI:10.1109/CVPR.2016.90
[4] Zhao L, Harrison P. Multi-turn clinical reasoning in outpatient triage dialogues. Nature Medicine, 2024, 30(4): 1102-1115. DOI:10.1038/s41586-021-03819-2
[5] Reynolds M K, Zhou W. Retrieval-grounded diagnostic verification across emergency department records. Journal of Biomedical Informatics, 2024, 152: 104698. DOI:10.1016/j.jbi.2024.997831
[6] Ji Z, Lee N, Frieske R, et al. Survey of hallucination in natural language generation. IEEE Transactions on Knowledge and Data Engineering, 2025, 37(2): 510-529.
[7] 刘洋, 周敏. 面向临床辅助决策的医疗大模型知识核验机制研究[J]. 中国数字医学, 2024, 19(4): 31-37.
[8] 王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径[J]. 现代教育技术, 2022, 32(5): 88-95.
[9] Zawacki-Richter O, Marín V I, Bond M, et al. Systematic review of research on artificial intelligence applications in higher education. Int J Educ Technol High Educ, 2019, 16: 39. DOI:10.1186/s41239-019-0171-0
[10] Bommasani R, Hudson D A, Adeli E, et al. On the opportunities and risks of foundation models. arXiv, 2021. arXiv:2108.07258
[11] 李明, 赵倩. 大模型辅助学术写作的可信度评估框架[J]. 中国远程教育, 2025, 45(2): 55-63.
[12] Devlin J, Chang M W, Lee K, et al. BERT: pre-training of deep bidirectional transformers for language understanding. NAACL, 2019: 4171-4186. DOI:10.18653/v1/N19-1423
[13] 陈立. 高校论文引用规范与学术诚信建设研究[J]. 教育评论, 2018, 34(6): 102-108.`;

  const tabPaste = $('tab-paste');
  const tabFile = $('tab-file');
  const panelPaste = $('panel-paste');
  const panelFile = $('panel-file');
  const srcText = $('srcText');
  const charN = $('charN');
  const fileInput = $('file');
  const dropZone = $('drop');
  const fileChip = $('filechip');
  const fileNameEl = $('fname');
  const fileSizeEl = $('fsize');
  const fileRemoveBtn = $('fremove');
  const runBtn = $('run');
  const clearBtn = $('clear');
  const runStat = $('runStat');
  const liveResult = $('liveResult');
  const modelStatusEl = $('modelStatus');

  const wbState = {
    mode: 'paste', // 'paste' | 'file'
    file: null,
    busy: false,
    configured: true,
    quotaSpent: false,
    maxFileBytes: 4 * 1024 * 1024,
    maxChars: 12000,
    lastData: null,
  };

  function hasInput() {
    if (wbState.mode === 'file') return !!wbState.file;
    return !!(srcText && srcText.value.trim());
  }

  function updateRunButton() {
    if (!runBtn) return;
    if (wbState.quotaSpent) {
      runBtn.disabled = true;
      runBtn.textContent = '今日次数已用完 · 明天再来';
      return;
    }
    if (wbState.busy) {
      runBtn.disabled = true;
      runBtn.textContent = '正在核查…';
      return;
    }
    runBtn.textContent = wbState.configured ? '开始核查文献' : '开始核查文献（模型未配置）';
    runBtn.disabled = !hasInput();
  }

  function updateCharCount() {
    if (!srcText || !charN) return;
    charN.textContent = String([...srcText.value].length);
    updateRunButton();
  }

  function switchTab(mode) {
    wbState.mode = mode;
    const isPaste = mode === 'paste';
    tabPaste?.setAttribute('aria-selected', String(isPaste));
    tabFile?.setAttribute('aria-selected', String(!isPaste));
    if (tabPaste) tabPaste.tabIndex = isPaste ? 0 : -1;
    if (tabFile) tabFile.tabIndex = isPaste ? -1 : 0;
    if (panelPaste) panelPaste.hidden = !isPaste;
    if (panelFile) panelFile.hidden = isPaste;
    updateRunButton();
  }

  [tabPaste, tabFile].forEach((tab) => {
    tab?.addEventListener('click', () => switchTab(tab === tabPaste ? 'paste' : 'file'));
    tab?.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
        e.preventDefault();
        const next = tab === tabPaste ? tabFile : tabPaste;
        switchTab(next === tabPaste ? 'paste' : 'file');
        next?.focus();
      }
    });
  });

  $('fillA')?.addEventListener('click', () => {
    switchTab('paste');
    if (srcText) srcText.value = SAMPLE_A;
    updateCharCount();
    showToast('已填入测试样例 A，点击「开始核查文献」即可提交');
  });

  $('fillB')?.addEventListener('click', () => {
    switchTab('paste');
    if (srcText) srcText.value = SAMPLE_B;
    updateCharCount();
    showToast('已填入测试样例 B，点击「开始核查文献」即可提交');
  });

  $('fillC')?.addEventListener('click', () => {
    switchTab('paste');
    if (srcText) srcText.value = SAMPLE_C;
    updateCharCount();
    showToast('已填入 13 条中英文参考文献，点击「开始核查文献」即可逐条核查');
  });

  srcText?.addEventListener('input', updateCharCount);

  function setSelectedFile(f) {
    if (!f) {
      wbState.file = null;
      if (fileInput) fileInput.value = '';
      if (fileChip) fileChip.hidden = true;
      updateRunButton();
      return;
    }
    const lower = f.name.toLowerCase();
    if (!/\.(docx|txt|md|bib)$/.test(lower)) {
      showToast('仅支持 .docx / .txt / .md / .bib 格式文档');
      return;
    }
    if (f.size > wbState.maxFileBytes) {
      showToast('文件超过 4MB 上限，请精简后再试');
      return;
    }
    wbState.file = f;
    if (fileNameEl) fileNameEl.textContent = f.name;
    if (fileSizeEl) fileSizeEl.textContent = `${Math.max(1, Math.round(f.size / 1024))} KB`;
    if (fileChip) fileChip.hidden = false;
    updateRunButton();
  }

  fileInput?.addEventListener('change', () => {
    setSelectedFile(fileInput.files && fileInput.files[0]);
  });

  fileRemoveBtn?.addEventListener('click', () => setSelectedFile(null));

  ['dragenter', 'dragover'].forEach((ev) => {
    dropZone?.addEventListener(ev, (e) => {
      e.preventDefault();
      dropZone.classList.add('is-over');
    });
  });
  ['dragleave', 'drop'].forEach((ev) => {
    dropZone?.addEventListener(ev, (e) => {
      e.preventDefault();
      dropZone.classList.remove('is-over');
    });
  });
  dropZone?.addEventListener('drop', (e) => {
    const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
    if (f) setSelectedFile(f);
  });

  clearBtn?.addEventListener('click', () => {
    if (srcText) srcText.value = '';
    setSelectedFile(null);
    updateCharCount();
    if (runStat) runStat.textContent = '';
  });

  // --- Fetch engine status -------------------------------------------------

  function renderStatusBadge(data) {
    if (!modelStatusEl) return;
    wbState.configured = !!data.configured;
    if (data.maxChars) {
      wbState.maxChars = data.maxChars;
      if (srcText) srcText.maxLength = data.maxChars;
      const capEl = $('capChars');
      if (capEl) capEl.textContent = Number(data.maxChars).toLocaleString('en-US');
      const maxEl = $('charMax');
      if (maxEl) maxEl.textContent = String(data.maxChars);
    }
    if (data.maxItems) {
      const capItems = $('capItems');
      if (capItems) capItems.textContent = String(data.maxItems);
    }
    if (data.maxFileBytes) wbState.maxFileBytes = data.maxFileBytes;

    const q = data.quota;
    wbState.quotaSpent = !!q && !q.unlimited && q.remaining <= 0;

    modelStatusEl.classList.remove('is-warn');
    if (!wbState.configured) {
      modelStatusEl.classList.add('is-warn');
      modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>当前时段模型未配置，可先查看核查示例`;
    } else if (wbState.quotaSpent) {
      modelStatusEl.classList.add('is-warn');
      modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>今日在线核查次数已用完 · 明日 00:00 重置`;
    } else {
      const dbList = data && data.wanfangEnabled
        ? '万方数据 / Crossref / OpenAlex / DOI'
        : 'Crossref / OpenAlex / DOI';
      modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>核查引擎：${dbList}`;
    }
    updateRunButton();
  }

  async function loadStatus() {
    try {
      const res = await fetch(STATUS_URL);
      const data = await res.json();
      if (res.ok && data.ok) {
        renderStatusBadge(data);
      } else if (modelStatusEl) {
        modelStatusEl.classList.add('is-warn');
        modelStatusEl.textContent = '核查服务状态暂不可用';
      }
    } catch (_) {
      if (modelStatusEl) {
        modelStatusEl.classList.add('is-warn');
        modelStatusEl.textContent = '无法连接核查服务，请稍后刷新重试';
      }
    }
  }

  loadStatus();

  // --- Submit & Render Live Results ----------------------------------------

  const STAGES = [
    '正在拆解参考文献条目…',
    '正在并发查询万方数据 / Crossref / OpenAlex / DOI.org 权威记录…',
    '正在检索中文期刊公开题录与核对字段差异…',
    '正在整理差异证据与待确认反馈清单…',
  ];

  function renderLiveResults(data) {
    if (!liveResult) return;
    wbState.lastData = data;
    const items = Array.isArray(data.items) ? data.items : [];

    if (items.length === 0) {
      liveResult.innerHTML = `
        <div class="empty">
          未在提交内容中识别到参考文献条目。请确认文本包含编号参考文献列表（如 [1] …）或 BibTeX 条目，并再试一次。
        </div>`;
      return;
    }

    const sum = data.summary || {};
    const counts = {
      risk: sum.highRisk || 0,
      warn: sum.metadataMismatch || 0,
      rev: sum.manualCheck || 0,
      ok: sum.verified || 0,
    };

    const filterChips = [
      `<button class="fchip" type="button" data-f="all" aria-pressed="true">全部 <span class="n">${items.length}</span></button>`,
    ];
    if (counts.risk) filterChips.push(`<button class="fchip" type="button" data-f="risk" aria-pressed="false">高度可疑 <span class="n">${counts.risk}</span></button>`);
    if (counts.warn) filterChips.push(`<button class="fchip" type="button" data-f="warn" aria-pressed="false">信息有误 <span class="n">${counts.warn}</span></button>`);
    if (counts.rev) filterChips.push(`<button class="fchip" type="button" data-f="rev" aria-pressed="false">待人工复核 <span class="n">${counts.rev}</span></button>`);
    if (counts.ok) filterChips.push(`<button class="fchip" type="button" data-f="ok" aria-pressed="false">已核实 <span class="n">${counts.ok}</span></button>`);

    const truncBanner = data.truncatedFrom > items.length
      ? `<div class="live-alert is-info">本次共检测到 ${escapeHTML(data.totalDetected)} 条参考文献，已按单次上限自动核查前 ${items.length} 条；其余条目可分批提交核查。</div>`
      : '';

    const cardsHTML = items.map((item) => renderCardHTML(item, { prefix: 'live-card-', isSample: false })).join('');
    const draftText = data.feedbackDraft || '';

    liveResult.innerHTML = `
      ${truncBanner}
      <div class="meter" id="liveMeter" role="group" aria-label="实时核查汇总与筛选">
        <span class="total">共核查 ${items.length} 条文献</span>
        ${filterChips.join('')}
        <span class="grow"></span>
        <button class="btn btn-ink btn-s" type="button" id="copyReport">复制核查清单</button>
      </div>
      <div id="liveCards">${cardsHTML}</div>
      <div class="feedback">
        <details>
          <summary>预览 / 编辑《参考文献核查清单》</summary>
          <textarea id="reportText" aria-label="参考文献核查清单">${escapeHTML(draftText)}</textarea>
          <div class="feedback-acts">
            <button class="btn btn-ink btn-s" type="button" id="copyReport2">复制清单</button>
          </div>
        </details>
      </div>`;

    const meter = $('liveMeter');
    const liveCards = $('liveCards');
    meter?.addEventListener('click', (e) => {
      const chip = e.target.closest('.fchip');
      if (!chip || !liveCards) return;
      const f = chip.dataset.f;
      meter.querySelectorAll('.fchip').forEach((b) => b.setAttribute('aria-pressed', String(b === chip)));
      liveCards.querySelectorAll('.card').forEach((card) => {
        card.hidden = f !== 'all' && card.dataset.st !== f;
      });
    });

    const doCopyDraft = () => {
      const ta = $('reportText');
      copyText(ta ? ta.value : draftText, '已复制《参考文献核查清单》');
    };
    $('copyReport')?.addEventListener('click', doCopyDraft);
    $('copyReport2')?.addEventListener('click', doCopyDraft);
  }

  function renderLiveProgress(items, meta, done, elapsedSec) {
    if (!liveResult) return;
    const total = (meta && meta.checking) || 0;
    const got = items.filter(Boolean).length;
    const cards = items.filter(Boolean).map((item) => renderCardHTML(item, { prefix: 'live-card-', isSample: false })).join('');
    liveResult.innerHTML = `
      <div class="live-alert is-info" id="streamStatus" aria-live="polite">
        <span class="spin" aria-hidden="true"></span>
        <span>正在核查：${got} / ${total || '…'} 条（${elapsedSec}s）</span>
      </div>
      <div id="liveCards">${cards}</div>`;
  }

  function renderLiveError(message, kind = 'error') {
    if (!liveResult) return;
    const cls = kind === 'warn' ? 'live-alert is-warn' : 'live-alert';
    liveResult.innerHTML = `<div class="${cls}" role="alert">${escapeHTML(message)}</div>`;
  }

  runBtn?.addEventListener('click', async () => {
    if (wbState.busy || wbState.quotaSpent) return;
    if (!hasInput()) {
      showToast('请先粘贴参考文献列表或上传文档');
      return;
    }

    wbState.busy = true;
    updateRunButton();

    let stageIdx = 0;
    const paintStage = () => {
      if (!runStat) return;
      runStat.innerHTML = `<span class="spin" aria-hidden="true"></span><span>${escapeHTML(STAGES[stageIdx % STAGES.length])}</span>`;
    };
    paintStage();
    const stageTimer = setInterval(() => {
      stageIdx++;
      paintStage();
    }, 1800);

    try {
      let fetchOpts;
      if (wbState.mode === 'file' && wbState.file) {
        const fd = new FormData();
        fd.append('consent', 'yes');
        fd.append('file', wbState.file);
        fetchOpts = { method: 'POST', body: fd };
      } else {
        fetchOpts = {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ text: srcText.value, consent: true }),
        };
      }

      fetchOpts.headers = Object.assign({}, fetchOpts.headers, { Accept: 'text/event-stream' });
      const res = await fetch(CHECK_URL, fetchOpts);

      // Streaming path: the server pushes one frame per finished citation, so the
      // page shows live progress instead of waiting for the whole batch.
      if (res.ok && (res.headers.get('content-type') || '').includes('text/event-stream')) {
        clearInterval(stageTimer);
        const startedAt = Date.now();
        const items = [];
        let meta = null;
        let doneEvent = null;
        const paint = () => renderLiveProgress(items, meta, null, Math.round((Date.now() - startedAt) / 1000));
        const ticker = setInterval(paint, 1000);

        const reader = res.body.getReader();
        const decoder = new TextDecoder();
        let buf = '';
        try {
          for (;;) {
            const chunk = await reader.read();
            if (chunk.done) break;
            buf += decoder.decode(chunk.value, { stream: true });
            let cut = buf.indexOf('\n\n');
            while (cut >= 0) {
              const frame = buf.slice(0, cut);
              buf = buf.slice(cut + 2);
              const payload = frame
                .split('\n')
                .filter((line) => line.startsWith('data:'))
                .map((line) => line.slice(5).trim())
                .join('');
              if (payload) {
                let evt = null;
                try { evt = JSON.parse(payload); } catch (_) { evt = null; }
                if (evt) {
                  if (evt.type === 'status') {
                    if (runStat) runStat.innerHTML = `<span class="spin" aria-hidden="true"></span><span>${escapeHTML(evt.message || '正在核查…')}</span>`;
                  } else if (evt.type === 'meta') {
                    meta = evt;
                    renderLiveProgress(items, meta, null, Math.round((Date.now() - startedAt) / 1000));
                  } else if (evt.type === 'item') {
                    items[evt.index] = evt.item;
                    renderLiveProgress(items, meta, evt.done, Math.round((Date.now() - startedAt) / 1000));
                  } else if (evt.type === 'done') {
                    doneEvent = evt;
                  } else if (evt.type === 'error') {
                    throw new Error(evt.message || '核查失败');
                  }
                }
              }
              cut = buf.indexOf('\n\n');
            }
          }
        } finally {
          clearInterval(ticker);
        }
        const finalItems = items.filter(Boolean);
        if (!doneEvent) throw new Error('与核查服务的连接已中断，请重试。');
        const finalData = Object.assign({}, meta, doneEvent, { items: (doneEvent.items && doneEvent.items.length ? doneEvent.items : finalItems) });
        if (finalData.credits && window.CollegeAccountBar) {
          window.CollegeAccountBar.updateBalance(finalData.credits);
        }
        if (finalData.quota && !finalData.quota.unlimited && finalData.quota.remaining <= 0) {
          wbState.quotaSpent = true;
          if (modelStatusEl) {
            modelStatusEl.classList.add('is-warn');
            modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>今日在线核查次数已用完 · 明日 00:00 重置`;
          }
        }
        renderLiveResults(finalData);
        const total = finalItems.length;
        if (runStat) runStat.textContent = total > 0 ? `核查完成 · 共 ${total} 条文献` : '核查完成 · 未识别到参考文献条目';
        if (total > 0) liveResult?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        return;
      }

      let data = {};
      try { data = await res.json(); } catch (_) {}

      if (!res.ok) {
        if (data.code === 'AUTH_REQUIRED') {
          if (window.CollegeAccountBar) {
            window.CollegeAccountBar.saveDraft();
            window.CollegeAccountBar.openLogin('请先登录统一科研账号，登录后自动保留您填写的参考文献');
          }
          renderLiveError(data.error || '请先登录后再提交在线核查（新用户注册立赠 300 积分）。', 'warn');
          if (runStat) runStat.textContent = '需要登录';
          return;
        }
        if (data.code === 'INSUFFICIENT_CREDITS') {
          const billURL = window.CollegeAccountBar ? window.CollegeAccountBar.buildHubLink('/billing') : '/college/billing';
          if (window.CollegeAccountBar) window.CollegeAccountBar.saveDraft();
          if (liveResult) {
            liveResult.innerHTML = `<div class="live-alert is-warn" role="alert">${escapeHTML(data.error || '可用积分不足')} · <a href="${escapeHTML(billURL)}">前往科研中心充值/订阅 →</a></div>`;
          }
          showToast(data.error || '可用积分不足');
          if (runStat) runStat.textContent = '积分不足';
          return;
        }
        if (data.code === 'QUOTA_EXCEEDED') {
          wbState.quotaSpent = true;
          if (modelStatusEl) {
            modelStatusEl.classList.add('is-warn');
            modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>今日在线核查次数已用完 · 明日 00:00 重置`;
          }
          const msg = data.error || '今日在线核查次数已用完，明天 00:00 自动重置。';
          renderLiveError(msg, 'warn');
          showToast(msg);
          if (runStat) runStat.textContent = '今日额度已用完';
          return;
        }
        const errMsg = data.error || `核查失败（状态码 ${res.status}），请稍后重试。`;
        renderLiveError(errMsg, res.status === 429 ? 'warn' : 'error');
        showToast(errMsg);
        if (runStat) runStat.textContent = '';
        return;
      }

      if (data.credits && window.CollegeAccountBar) {
        window.CollegeAccountBar.updateBalance(data.credits);
      }
      if (data.quota && !data.quota.unlimited && data.quota.remaining <= 0) {
        wbState.quotaSpent = true;
        if (modelStatusEl) {
          modelStatusEl.classList.add('is-warn');
          modelStatusEl.innerHTML = `<span class="pulse" aria-hidden="true"></span>今日在线核查次数已用完 · 明日 00:00 重置`;
        }
      }
      renderLiveResults(data);
      const total = Array.isArray(data.items) ? data.items.length : 0;
      if (runStat) {
        runStat.textContent = total > 0 ? `核查完成 · 共 ${total} 条文献` : '核查完成 · 未识别到参考文献条目';
      }
      if (total > 0) {
        liveResult?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
      }
    } catch (_) {
      const msg = '网络异常，暂时无法连接核查服务，请稍后重试（输入内容已保留）。';
      renderLiveError(msg, 'error');
      showToast('网络异常，请稍后重试');
      if (runStat) runStat.textContent = '';
    } finally {
      clearInterval(stageTimer);
      wbState.busy = false;
      updateRunButton();
    }
  });

  updateCharCount();

  if (window.CollegeAccountBar && document.getElementById('college-account-bar')) {
    window.CollegeAccountBar.init({
      appId: 'citation-check',
      mountSelector: '#college-account-bar',
      meEndpoint: ROOT + '/api/citation-check/me',
      sendCodeEndpoint: ROOT + '/api/citation-check/auth/send-code',
      verifyCodeEndpoint: ROOT + '/api/citation-check/auth/verify-code',
      logoutEndpoint: ROOT + '/api/citation-check/auth/logout',
      primaryAction: 'verify',
      defaultUnitPrice: 3,
      unitLabel: '次',
      getDraft: () => ({ text: srcText ? srcText.value : '' }),
      applyDraft: (d) => {
        if (d && typeof d.text === 'string' && srcText) {
          srcText.value = d.text;
          updateCharCount();
        }
      },
      onUserSwitch: () => {
        if (srcText) srcText.value = '';
        setSelectedFile(null);
        if (liveResult) liveResult.innerHTML = '';
        if (runStat) runStat.textContent = '';
        updateCharCount();
      },
      onActorChange: () => {
        const price = window.CollegeAccountBar.getUnitPrice() || 3;
        if (runBtn && !wbState.busy) {
          runBtn.textContent = `开始核查文献（消耗 ${price} 积分）`;
        }
      },
    });
  }
})();

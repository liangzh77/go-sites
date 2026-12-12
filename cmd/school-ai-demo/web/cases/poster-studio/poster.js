/* Poster Studio 详情页交互：热点聚光解剖镜 + 实时弹簧版式模拟器 */
(function () {
  'use strict';

  var reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  /* ── 亮点 A：真实样张 5 热点聚光解剖镜 ───────────────────── */
  var SPOTS = [
    {
      n: 1,
      x: 74.5,
      y: 8.2,
      box: [1.8, 2.6, 96.4, 11.6],
      name: '通栏标题与 NeurIPS 会议徽章',
      body: '三栏共享深海蓝通栏头：大字号英中双语主副标题 + 作者单位层级；右上角会议徽章以细框锚定第一视觉入口，展厅 3 米外即可一眼识别论文主题。',
      tags: ['通栏视觉锚点', '4–6 英尺远距字号', '会议徽章可定制']
    },
    {
      n: 2,
      x: 17.2,
      y: 36.2,
      box: [1.8, 16.0, 30.8, 80.5],
      name: '左栏 · SOTA 高亮指标卡与核心公式',
      body: '顶部三枚浅蓝指标卡将 28.4 / 41.8 BLEU 与 O(1) 路径提炼为第一眼记忆点；下方并排嵌入论文原版缩放点积与多头注意力机制图，核心数学公式全矢量化排版，无限放大不发虚。',
      tags: ['SOTA 指标卡提炼', '原版机制图并排', 'LaTeX 原生矢量公式']
    },
    {
      n: 3,
      x: 49.5,
      y: 36.5,
      box: [33.2, 16.0, 32.2, 80.5],
      name: '中栏 · Transformer 架构原图与复杂度表',
      body: '直接从 arXiv 官方 e-print 源码包提取高清 Figure 1 总架构原图（零二次截图压缩）；下方还原 Table 1 各层计算复杂度对比表，琥珀橙高亮 O(1) 关键突破。',
      tags: ['arXiv e-print 原图直取', '零伪造实验图表', 'booktabs 三线表高亮']
    },
    {
      n: 4,
      x: 82.0,
      y: 35.0,
      box: [66.0, 16.0, 32.2, 57.5],
      name: '右栏 · WMT14 翻译对比表与注意力可视化',
      body: '紧凑呈现单模与集成基线 BLEU 及算力 FLOPs 对比；下方直接嵌入论文原版编码器第 5 层长距离依赖矢量 PDF 图，并自动裁除多余页边留白。',
      tags: ['算力性价比对比', '原生矢量 PDF 嵌入', '自动裁边防溢出']
    },
    {
      n: 5,
      x: 92.5,
      y: 84.5,
      box: [66.0, 74.5, 32.2, 22.0],
      name: '右下角 · arXiv 扫码回源与三栏齐平底线',
      body: 'qrcode 宏包原生生成矢量二维码，参会者手机扫码直达论文主页；每次编译后经 CoreGraphics 渲染与视觉自检，确保左、中、右三栏底边严丝合缝齐平，绝无底部截断。',
      tags: ['矢量 arXiv 二维码', 'CoreGraphics 预览自检', '三栏底边齐平闭环']
    }
  ];

  var frame = document.getElementById('posterFrame');
  var spot = document.getElementById('spotlight');
  var card = document.getElementById('anatomyCard');
  var acNo = document.getElementById('acNo');
  var acTitle = document.getElementById('acTitle');
  var acBody = document.getElementById('acBody');
  var acTags = document.getElementById('acTags');
  var tabs = document.querySelectorAll('#anatomyNav [role="tab"]');
  var activeIdx = -1;

  if (frame && spot) {
    SPOTS.forEach(function (s, idx) {
      var btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'ps-hotspot' + (s.x < 28 ? ' ps-hotspot--edge-l' : (s.x > 72 ? ' ps-hotspot--edge-r' : ''));
      btn.style.left = s.x + '%';
      btn.style.top = s.y + '%';
      btn.setAttribute('aria-label', '查看排版热点 ' + s.n + '：' + s.name);
      btn.innerHTML = s.n + '<span class="ps-tip">' + s.name + '</span>';
      btn.addEventListener('click', function (e) {
        e.stopPropagation();
        selectSpot(idx === activeIdx ? -1 : idx);
      });
      frame.appendChild(btn);
    });

    var spotBtns = frame.querySelectorAll('.ps-hotspot');

    frame.addEventListener('click', function () {
      if (activeIdx >= 0) selectSpot(-1);
    });

    function selectSpot(idx) {
      activeIdx = idx;
      spotBtns.forEach(function (b, k) {
        b.classList.toggle('is-active', k === idx);
      });
      tabs.forEach(function (t, k) {
        t.setAttribute('aria-selected', String(k === idx));
      });

      if (idx < 0) {
        spot.hidden = true;
        return;
      }

      var s = SPOTS[idx];
      spot.hidden = false;
      spot.style.left = s.box[0] + '%';
      spot.style.top = s.box[1] + '%';
      spot.style.width = s.box[2] + '%';
      spot.style.height = s.box[3] + '%';

      acNo.textContent = '0' + s.n;
      acTitle.textContent = s.name;
      acBody.textContent = s.body;
      acTags.innerHTML = s.tags.map(function (t) { return '<li>' + t + '</li>'; }).join('');

      if (!reduced && card) {
        card.classList.remove('is-switching');
        void card.offsetWidth;
        card.classList.add('is-switching');
      }
    }

    tabs.forEach(function (tab) {
      tab.addEventListener('click', function () {
        var idx = Number(tab.getAttribute('data-spot') || 0);
        selectSpot(idx === activeIdx ? -1 : idx);
      });
    });

    frame.addEventListener('keydown', function (e) {
      if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft' && e.key !== 'Escape') return;
      e.preventDefault();
      if (e.key === 'Escape') {
        selectSpot(-1);
        return;
      }
      var dir = e.key === 'ArrowRight' ? 1 : -1;
      var next = (Math.max(0, activeIdx) + dir + SPOTS.length) % SPOTS.length;
      selectSpot(next);
    });
  }

  /* ── 亮点 B：实时可玩版式模拟器（固定 DOM 池弹簧重排） ──── */
  var FORMATS = {
    'a0-landscape':    { label: 'A0 横版',       ratio: '1189 / 841', portrait: false, size: 'a0',    orient: 'landscape' },
    'a0-portrait':     { label: 'A0 竖版',       ratio: '841 / 1189', portrait: true,  size: 'a0',    orient: 'portrait'  },
    '36x48-landscape': { label: '48×36″ 北美横版', ratio: '4 / 3',      portrait: false, size: '36x48', orient: 'landscape' }
  };

  var PALETTES = {
    'academic-blue': '学术深蓝',
    'emerald-slate': '松石青绿',
    'burgundy-warm': '学院酒红',
    'minimal-mono':  '极简碳灰'
  };

  var TITLES = {
    zh: '注意力机制即一切：Transformer 架构与实验',
    en: 'Attention Is All You Need: Transformer Architecture'
  };

  var simState = {
    engine: 'tikzposter',
    format: 'a0-landscape',
    cols: 3,
    palette: 'academic-blue',
    lang: 'zh'
  };

  var board = document.getElementById('simBoard');
  var colsBox = document.getElementById('boardCols');
  var boardTitle = document.getElementById('boardTitle');
  var simSummary = document.getElementById('simSummary');
  var simCta = document.getElementById('simCta');

  if (board && colsBox) {
    var POOL_SIZE = 9;
    var cardEls = [];
    for (var i = 0; i < POOL_SIZE; i++) {
      var el = document.createElement('div');
      el.className = 'ps-sim-card';
      el.innerHTML = '<div class="ps-sim-card-bar"></div>' +
        (i % 2 === 1 ? '<div class="ps-sim-card-fig"></div>' : '') +
        '<div class="ps-sim-card-lines"></div>';
      colsBox.appendChild(el);
      cardEls.push(el);
    }

    var COL_PATTERNS = {
      2: [[40, 56], [56, 40]],
      3: [[33, 63], [60, 36], [42, 32, 20]],
      4: [[46, 50], [56, 40], [38, 58], [44, 28, 22]]
    };

    function layoutCards() {
      var n = simState.cols;
      var gap = 2.4;
      var colW = (100 - gap * (n - 1)) / n;
      var pattern = COL_PATTERNS[n] || COL_PATTERNS[3];
      var used = 0;

      for (var c = 0; c < n; c++) {
        var heights = pattern[c];
        var y = 0;
        var vGap = 3.2;
        for (var r = 0; r < heights.length && used < POOL_SIZE; r++, used++) {
          var h = heights[r];
          var cardEl = cardEls[used];
          cardEl.style.opacity = '1';
          cardEl.style.pointerEvents = 'auto';
          cardEl.style.left = (c * (colW + gap)) + '%';
          cardEl.style.top = y + '%';
          cardEl.style.width = colW + '%';
          cardEl.style.height = h + '%';
          y += h + vGap;
        }
      }
      for (; used < POOL_SIZE; used++) {
        cardEls[used].style.opacity = '0';
        cardEls[used].style.pointerEvents = 'none';
      }
    }

    function renderSim(changedKey) {
      var fmt = FORMATS[simState.format] || FORMATS['a0-landscape'];
      board.style.aspectRatio = fmt.ratio;
      board.className = 'ps-board palette-' + simState.palette + ' engine-' + simState.engine +
        (fmt.portrait ? ' is-portrait' : '');

      layoutCards();

      if (changedKey === 'lang' || !changedKey) {
        boardTitle.classList.add('is-fade');
        setTimeout(function () {
          boardTitle.textContent = TITLES[simState.lang];
          boardTitle.classList.remove('is-fade');
        }, reduced ? 0 : 160);
      }

      if (changedKey === 'format' && !reduced) {
        board.classList.remove('is-flip');
        void board.offsetWidth;
        board.classList.add('is-flip');
      }

      simSummary.textContent = simState.engine + ' · ' + fmt.label + ' · ' +
        simState.cols + ' 栏 · ' + PALETTES[simState.palette] + ' · ' +
        (simState.lang === 'zh' ? '简体中文' : 'English');

      if (changedKey && !reduced) {
        simSummary.classList.remove('is-flash');
        void simSummary.offsetWidth;
        simSummary.classList.add('is-flash');
      }

      var qs = 'engine=' + encodeURIComponent(simState.engine) +
               '&paperSize=' + encodeURIComponent(fmt.size) +
               '&orientation=' + encodeURIComponent(fmt.orient) +
               '&columns=' + encodeURIComponent(simState.cols) +
               '&palette=' + encodeURIComponent(simState.palette) +
               '&language=' + encodeURIComponent(simState.lang);
      simCta.href = 'https://liangz77.cn/poster-studio/?' + qs;
    }

    document.querySelectorAll('.ps-sim-group').forEach(function (group) {
      var key = group.getAttribute('data-key');
      group.querySelectorAll('button').forEach(function (btn) {
        btn.addEventListener('click', function () {
          var val = btn.getAttribute('data-val');
          simState[key] = key === 'cols' ? Number(val) : val;
          group.querySelectorAll('button').forEach(function (x) {
            x.setAttribute('aria-checked', String(x === btn));
          });
          renderSim(key);
        });
      });
    });

    renderSim('');
  }
})();

#!/usr/bin/env python3
"""Build synthetic case pages from reviewed fixtures. No model/API calls."""
import html
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
WEB = ROOT / 'web'

def load(name):
    return json.loads((ROOT / 'cases' / (name + '-demo.json')).read_text())

def esc(value):
    return html.escape(str(value), quote=True)

def table(head, rows):
    return '<div class="case-table" tabindex="0" role="region" aria-label="可横向滚动的数据表"><table><thead><tr>' + ''.join('<th scope="col">'+esc(x)+'</th>' for x in head) + '</tr></thead><tbody>' + ''.join('<tr>'+''.join('<td>'+esc(x)+'</td>' for x in row)+'</tr>' for row in rows) + '</tbody></table></div>'

def raw_html(id, title, body, opened=False, summary=''):
    meaning = '<div class="source-meaning"><h4>中文要点 / 核对提示</h4><p>'+esc(summary)+'</p></div>' if summary else ''
    return f'<article class="source-document" id="{esc(id)}" data-source-title="{esc(title)}" data-default="{str(opened).lower()}"><h3>{esc(id)} · {esc(title)}</h3>{body}{meaning}</article>'

def raw(id, title, body, opened=False, summary=''):
    return raw_html(id,title,'<pre>'+esc(body)+'</pre>',opened,summary)

def source_browser(sources):
    return '<div class="source-browser"><div class="source-list" role="group" aria-label="选择原始材料"></div><div class="source-view">'+sources+'</div></div>'

def field(label, value, evidence, source, pending=False, full=False):
    cls = 'field'+(' pending' if pending else '')+(' full' if full else '')
    return f'<div class="{cls}"><p class="field-label">{esc(label)}</p><p class="field-value">{esc(value)}</p><details class="evidence"><summary>查看依据 · {esc(source)}</summary><blockquote>{esc(evidence)}</blockquote><a href="#{esc(source)}" data-source="{esc(source)}">打开完整原文 ↗</a></details></div>'

def todo(who, title, text):
    return f'<div class="todo"><span>{esc(who)}</span><h3>{esc(title)}</h3><p>{esc(text)}</p></div>'

def note(text, kind='hold'):
    return f'<p class="case-note {kind}">{esc(text)}</p>'

def section(id, title, body):
    steps = ['materials','result','handoff']
    if id not in steps:
        return f'<section class="case-card" id="{id}"><h2>{title}</h2>{body}</section>'
    index = steps.index(id)
    controls = ('<button type="button" class="btn btn-o" data-step="'+steps[index-1]+'">← 上一步</button>') if index else '<span></span>'
    if index < 2:
        controls += '<button type="button" class="btn btn-b" data-step="'+steps[index+1]+'">'+['下一步：看整理结果 →','下一步：看如何接手 →'][index]+'</button>'
    return f'<section class="step-body" id="{id}" role="tabpanel" aria-labelledby="step-{id}" tabindex="0"><h2>{title}</h2>{body}<div class="step-controls">{controls}</div></section>'

def draft(text, id='draft'):
    return f'<div class="draft-box"><div class="draft-heading"><h3>待审草稿 · 英文</h3><span class="draft-badge">人工待审 · 未发送</span></div><pre id="{id}" class="draft">{esc(text)}</pre><button type="button" class="btn btn-o" data-copy="{id}">复制待审草稿</button><p class="draft-note">经授权人审批后，由业务员在自己的系统中操作；本页不发送、不写入。</p></div>'

def checks(data):
    return '<details class="source"><summary>不只看顺利流程：这些情况必须停下来</summary>'+table(['情况','预期处理'],[(x['input'],x['expected']) for x in data['negative_tests']])+'</details>'

CASES = [('customer-email','客户邮件与跟进'),('quotation','报价准备与审批'),('order-validation','订单核对与录入')]

def page(slug, title, intro, sections, data):
    nav = ''.join('<a href="../'+s+'/" '+('aria-current="page"' if s == slug else '')+'>'+f'{i+1:02d} '+esc(t)+'</a>' for i,(s,t) in enumerate(CASES))
    headlines = {'customer-email':'同事休假了，这个客户你接得住吗？','quotation':'“3.70 美元能不能做？”——先把账算清','order-validation':'客户 PO 来了，能直接排产吗？'}
    before_after = {
        'customer-email': ('翻邮件、追问休假同事，按旧表 500 个核价。','先看带来源的最新需求，知道缺什么、找谁，再审回复。'),
        'quotation': ('只看裸杯单价，漏掉附加费用，客户一压价就凭感觉答应。','统一口径、列清成本，看到降价后的毛利，再交负责人决定。'),
        'order-validation': ('金额没算错就录单，忽略箱数、贸易术语和账期变化。','先比约定与采购单；修订对齐后形成草稿，收款和图稿仍单独把关。'),
    }
    before, after = before_after[slug]
    compare = '<section class="case-card compare-section"><h2>同一件工作，两种做法</h2><div class="compare"><div><h3>原来的做法</h3><p>'+before+'</p></div><div><h3>这个流程想改变的</h3><p>'+after+'</p></div></div><p class="draft-note">这是模拟工作方式，不是已经测得的客户成效。</p></section>'
    content = f'''<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="theme-color" content="#fcfbf8"><title>{title} · AI Demo</title><meta name="description" content="{esc(intro)}"><link rel="icon" href="../favicon.svg?v=mark-1"><link rel="stylesheet" href="../app.css"><link rel="stylesheet" href="../cases.css"><link rel="stylesheet" href="../case-nav.css"></head>
<body class="case-page"><header class="nav case-nav"><a class="brand" href="../#trade"><img class="brandmark" src="../logo.svg" width="26" height="26" alt="">AI Demo</a><a class="case-return" href="../#trade">← 全部案例</a></header>
<main class="case-wrap"><nav class="case-siblings" aria-label="外贸案例">{nav}</nav><header class="case-intro"><span class="case-label">外贸 · {title}</span><h1>{headlines[slug]}</h1><p>{esc(intro)}</p></header>
{note('业务模拟，非真实客户成果。公司、客户和单据均为虚构；输入与展示结果由人工编写预置，未运行真实模型、未连接邮箱或 ERP。','neutral')}
<p class="context">宁波澄禾礼品贸易（虚构，12 人） · 德国客户 Harbor Sample Trading / Alex Demo · 2027 年 8 月</p>
<div class="case-workspace"><div class="case-steps" role="tablist" aria-label="演示步骤"><button type="button" role="tab" id="step-materials" aria-controls="materials" aria-selected="true">① 看原始材料</button><button type="button" role="tab" id="step-result" aria-controls="result" aria-selected="false" tabindex="-1">② 看整理结果</button><button type="button" role="tab" id="step-handoff" aria-controls="handoff" aria-selected="false" tabindex="-1">③ 看如何接手</button></div>
{sections}</div>{compare}{section('boundaries','落地时，哪些事不能自动做？',checks(data)+note('AI 理解材料、生成草稿；程序负责确定性计算和校验；人批准价格、账期、交期、外发与生产放行。当前页面只演示流程，不执行这些操作。','neutral'))}
<p class="case-end"><a href="#materials">回到原始材料 ↑</a></p></main><footer>AI Demo · 学校 / 外贸 · <a href="https://liangz77.cn/">liangz77.cn</a></footer><p id="copy-status" class="case-toast" role="status" aria-live="polite"></p><script src="../cases.js"></script></body></html>'''
    path = WEB / slug / 'index.html'
    path.parent.mkdir(exist_ok=True)
    path.write_text(content)


def email():
    d = load('customer-email')
    titles = ['首次询盘 · 8 月 2 日','工艺与包装 · 8 月 3 日','追问进度 · 8 月 5 日','改变需求 · 8 月 5 日','主管内部安排 · 8 月 6 日']
    summaries = ['客户要 500 个 750ml 不锈钢水瓶，带 Logo；9 月 30 日到汉堡是客户期望。','数量仍是 500；客户偏好激光，独立纸盒。工厂是否可做尚待核实。','客户追问进展，并询问到港目标是否可行；没有新增我方承诺。','数量改为 800：黑 600、白 200，B750。包装改为无印刷独立白盒；要求 FOB 宁波，客户货代安排海运，矢量图稿待发。','林悦休假，周宁获授权代班；陈晓核实成本与排期。16:00 是内部反馈期限，价格和交期仍按原权限审批。']
    sources = ''.join(raw(m['id'],title,m['from']+' → '+m['to']+'\\n'+m['timestamp']+'\\nSubject: '+m['subject']+'\\n\\n'+m['body'],m['id']=='M4',summary) for m,title,summary in zip(d['messages'],titles,summaries))
    stale = '<h3>与此同时，旧 Excel 跟进表里还是这样：</h3>'+table(['客户','产品','数量','状态','更新时间'],[['Harbor Sample Trading','750ml 水瓶','500','待客户确认 Logo 与包装','8 月 2 日']])+note('只看旧表，会按 500 个核价。最新 M4 已改为 800，包装也已明确；9 月 30 日仍只是客户到港目标。')
    facts = field('客户 / 联系人','Harbor Sample Trading · Alex Demo','虚构客户档案 + alex@harbor.example；真实业务须人工核对客户关系，不能仅凭同名合并。','M4')
    facts += field('最新数量','500 → 800','M1 / M2 是 500；M4: Our team has revised the quantity to 800.','M4')
    facts += field('规格与配色','750ml · B750 · 哑光黑 600 + 哑光白 200','容量见 M1；M4: 600 matte black and 200 matte white, model B750.','M4')
    facts += field('Logo 工艺与图稿','客户要求激光 · 图稿待收、工厂待核实','M2: we prefer laser engraving. M4: We will send the vector logo artwork after internal review.','M2',True)
    facts += field('包装','独立白盒 · 无零售印刷','M4: plain white individual boxes, with no retail printing. 替代 M2 的 individual cardboard boxes。','M4')
    facts += field('贸易条款','FOB 宁波 · 客户货代负责海运','Quote FOB Ningbo; our forwarder will arrange the sea freight.','M4')
    facts += field('到货日期','2027 年 9 月 30 日 = 客户期望，尚未承诺','Our requested arrival date is still September 30, 2027. 未补全：成本、生产排期、图稿到达时间，等待内部核实。','M4',True,True)
    result = '<p class="step-desc">先看最新状态，再按需展开依据。没有来源的字段不猜，拿不准的标为待确认。</p><div class="fields">'+facts+'</div>'
    tasks = '<div class="todos">'+todo('陈晓 · 采购','核实工厂成本与生产条件','按 800 个（黑 600 / 白 200、激光、白盒）重核成本和排期。依据：M4 + H1。')+todo('周宁 · 代班业务','检查回复，等待矢量图稿','图稿未到，只请客户发送，不承诺打样时间。依据：M4 + H1。')+todo('周宁 · 代班业务','16:00 前反馈内部进展','这是主管给的内部期限，不是对客户的交付承诺。依据：H1。')+todo('主管 · 审批','价格与到货口径由授权人确认','审批后由业务员在公司邮箱发送；本页不提供发送。依据：H1。')+'</div>'
    handoff = '<p class="step-desc">8 月 6 日上午，主管指定周宁代班、陈晓核实工厂。每个人接哪一件事，先说清楚。</p>'+tasks+draft(d['draft_reply']['text'])+'<p class="draft-note">中文说明：复述更新后的需求，请客户提供图稿；明确到港日期未确认，海运时效需同客户货代核对。</p>'
    sections = section('materials','业务员邮箱里的原始样子','<p class="step-desc">四封客户邮件 + 一条主管安排。默认打开最新 M4，左侧可切换原文，右侧看中文要点。</p>'+source_browser(sources)+stale)+section('result','整理后的客户记录：每条都能核对原文',result)+section('handoff','周宁接班当天，要做什么',handoff)
    page('customer-email','客户邮件与跟进','把散落在邮件里的需求变更、沟通历史和待办，整理成另一位同事可以直接接手的客户记录。报价、排期和到货承诺，仍由人确认。',sections,d)


def quotation():
    d = load('quotation'); q = d['customer_quote']; internal = d['internal']
    sources = ''.join(raw(s['id'],{'A1':'工厂 A 报价','B1':'工厂 B 报价','F1':'起运港侧费用','R1':'内部测算规则','T1':'客户目标价格'}[s['id']],s['body'],s['id']=='A1') for s in d['sources'])
    sources = '<p class="step-desc">同一笔 800 个水瓶订单，工厂、货代和内部规则各给了一部分信息。先看原始口径，再决定怎样算。</p>'+source_browser(sources)+note('承接 M4：B750 共 800 个，黑 600 / 白 200，单面激光、独立白盒，FOB 宁波。','neutral')
    comparison = table(['比较项','工厂 A · A1','工厂 B · B1'],[['裸杯','18.80 元 / 个，含税','18.30 元 / 个，未税'],['激光 / 白盒 / 开机','0.90 / 0.80 / 240 元','1.10 / 1.00 / 300 元'],['单色起订量','200 个；黑白均满足','500 个；白色仅需 200，不满足'],['排期','定金与图稿齐备后 25 自然日','待询'],['结论','模拟情节中由人审核选用','税费、MOQ、排期未统一，不能直接比价']])
    costs = table(['项目','数量','单价（元）','小计（元）','来源'],[[r['label'],r['quantity'],r['unit_cny'],r['subtotal_cny'],r['source_id']] for r in internal['cost_rows']])
    calc = '''<div class="internal"><p class="case-label">内部试算 · 不属于对客报价</p><details class="source"><summary>展开 7 项成本明细 · 合计 ¥18,080.00</summary>'''+costs+'''</details><p>按含税现金支出测算，暂不计退税。验货、银行与单证为预算；不是完整会计利润，也不是实时汇率或市场报价。</p><p class="formula">18,080 ÷ 800 ÷ 7.20 ÷ (1 − 20%) = 3.9236…<br>向上取美分 → USD 3.93 / 个 · 总额 USD 3,144.00 · 测算毛利率 20.13%</p><label for="target-price">试算客户目标单价（USD / 个，仅本地计算）</label><div class="case-actions"><input id="target-price" type="number" value="3.70" min="0.01" max="9999" step="0.01"><button class="btn btn-o" type="button" id="calculate-price">核算，不批准</button></div><p id="price-result" role="status">USD 3.70 → 总额 2,960.00；测算毛利率 15.17%，低于目标，须另行审批。</p></div>'''
    quote = f'''QUOTATION · {q['id']} / V1
Date: 2027-08-06 | Valid until: 2027-08-13
Customer: Harbor Sample Trading (fictional)
B750 matte black: 600 PCS × USD 3.93 = USD 2,358.00
B750 matte white: 200 PCS × USD 3.93 = USD 786.00
Total: 800 PCS · USD 3,144.00
FOB Ningbo · Incoterms 2020
Single-position laser engraving, max 30×20mm; plain white individual box.
30% deposit: USD 943.20; 70% balance: USD 2,200.80, after inspection and before shipment.
Production: 25 calendar days after BOTH deposit receipt and final artwork approval.
September 30 is the customer's requested arrival date only, not a confirmed commitment.
Excludes international sea freight, insurance, destination and import-related costs.
BUSINESS SIMULATION — FOR REVIEW ONLY, NOT SENT.'''
    handoff = '<p class="step-desc">把内部算账留在内部，对客只给审核过的规格、价格和条款。本页不执行审批；下一个案例以“模拟已批准 V1”为基准。</p><div class="todos">'+todo('陈晓 · 采购','复核费用与工厂排期','A1 / F1 有效至 8 月 13 日；数量、装箱或工艺变化须重核。')+todo('许总 · 审批','决定是否接受客户目标价','3.70 对应 15.17% 测算毛利，低于目标须另批；3.93 也不是自动批准。')+todo('周宁 · 业务','只发送对客报价','不夹带供应商底价、成本表和内部毛利阈值。')+todo('财务 / 业务','保留生产启动条件','30% 定金 + 最终图稿确认两项齐备后 25 自然日生产，不承诺到港日。')+'</div>'+draft(quote,'customer-quote')+note('复制按钮仅复制对客草稿，不包含内部成本、供应商底价和毛利阈值。数量、工艺面积、贸易术语或有效期变化，都须重核；客户接受 3.70 不等于内部批准。')
    fields = field('可解释的总成本','¥18,080.00 · ¥22.60 / 个','A1 裸杯 / 激光 / 白盒 / 开机；F1 起运港侧费用；R1 验货、银行及单证预算。见下方成本明细。','A1')
    fields += field('目标毛利下的建议报价','USD 3.93 / 个 · 合计 USD 3,144','按汇率 7.20、目标毛利 20%，单价向上取美分。测算毛利 20.13%；正式报价仍须批准。','R1')
    fields += field('客户希望的价格','USD 3.70 → 毛利 15.17% · 需另批','T1 客户目标；按相同成本和汇率测算，低于内部 20% 目标。客户同意不等于内部批准。','T1',True)
    fields += field('看起来更便宜的工厂 B','不能直接比较 · 白色数量不满足 MOQ','18.30 元是未税裸杯价；单色起订 500，白色仅需 200。税费与排期待询。','B1',True)
    result = '<p class="step-desc">关键结论放在前面，计算过程和来源按需展开。这里的数字都是模拟假设，不是市场行情。</p><div class="fields">'+fields+'</div><details class="source"><summary>逐项比较工厂 A / B 的口径</summary>'+comparison+'</details>'+calc
    sections = section('materials','报价信息原本散在这些地方',sources)+section('result','先统一口径，再回答“这个价能不能做”',result)+section('handoff','内部测算与对客报价，分开交接',handoff)
    page('quotation','报价准备与审批','把散落在邮件里的费用补齐，算出能解释的报价；客户压价时，先算清再审批。',sections,d)


def order():
    d = load('order-validation')
    sources = raw('P0','客户催开工邮件',d['customer_cover_email']['body'],summary='客户附件发来采购单，要求尽快生产。这不是内部放行授权。')+raw('Q1','模拟已批准报价 · Q-20270806-017 / V1','黑 600，白 200；共 800 个 × USD 3.93 = USD 3,144\nFOB Ningbo，30%定金，70%验货后出货前支付。\n定金及图稿齐备后 25 自然日生产；9 月 30 日是客户目标，不是到港承诺。')
    for p in d['documents']:
        body = table(['客户 SKU','箱数（CTN）','每箱 PCS','折算 PCS','USD / PCS','行金额 USD'],[[i['customer_sku'],i['quantity'],i['pcs_per_carton'],i['derived_pcs'],i['unit_price_usd'],i['amount_usd']] for i in p['items']])
        body += '<p>'+esc(f"合计 {p['total_cartons']} 箱 / {p['total_pcs']} PCS / USD {p['total_usd']}；{p['trade_term']}；{p['payment']}")+'</p>'
        sources += raw_html('PO'+str(p['revision']),'采购单 Rev'+str(p['revision'])+' · PO-HS-270809',body,p['revision']==0,'Rev0：20 箱黑 + 5 箱白，每箱 40 个，金额算术正确，但数量与条款要同报价核对。' if p['revision']==0 else 'Rev1：黑色改为 15 箱，共 800 个，恢复 FOB 和定金尾款；定金及图稿仍待确认。')
    sources += raw('C1','客户澄清邮件',d['customer_revision_email']['body'],summary='客户保留黑 600 / 白 200，承认 DDP 与 Net 60 来自旧模板，按报价恢复条款；9 月 30 日仍取决于船期。')+raw('MAP1','人工核对过的 SKU 映射（模拟）','HB-B750-BK → CH-B750-BK\nHB-B750-WH → CH-B750-WH\n本单每箱 40 个；不可推广为所有订单的固定箱规。')
    diffs = table(['核对项','报价 V1','采购单 Rev0','结论'],[['黑色数量','600 个','20 箱 × 40 = 800 个','多 200 个'],['总数量 / 金额','800 / USD 3,144','1,000 / USD 3,930','金额自洽，但与报价不符'],['贸易术语','FOB Ningbo','DDP Hamburg','责任和费用变化，不能直接接单'],['付款','30% 定金，70% 验货后出货前','收货后 60 天','账期风险需批准'],['到港日期','未承诺','要求 9 月 30 日','目标不等于双方承诺']])
    revise = table(['修订后的字段','Rev1 草稿值'],[['内部 SKU / 数量','CH-B750-BK：600；CH-B750-WH：200'],['单价 / 总额','USD 3.93 / USD 3,144.00'],['贸易术语','FOB Ningbo'],['定金 / 尾款','USD 943.20 / USD 2,200.80'],['定金状态','待赵敏（财务）确认到账'],['图稿状态','待最终批准'],['生产完成日','留空；未开始计算'],['订单状态','待吴静（跟单）人工复核，不放行生产']])
    draft_text = '''Hi Alex,
Before we process PO-HS-270809, please confirm:
1. The PO lists 20 cartons of black bottles (800 PCS), while the quotation lists 600 black and 200 white. Is the increase intended?
2. The PO says DDP Hamburg rather than FOB Ningbo. Should we re-quote, or keep FOB Ningbo?
3. Please confirm 30% deposit and 70% balance after inspection before shipment, instead of Net 60 after receipt.
4. September 30 is still an unconfirmed arrival target. Production starts only after deposit receipt AND final artwork approval.
Best regards,
Zhou Ning'''
    events = '''<div class="version-demo"><h3>再收到一次单据，会怎样？</h3><p>只在本页模拟状态，不上传文件、不写 ERP；刷新可重置。</p><div class="case-actions"><button class="btn btn-o" data-po="0">模拟收到 Rev0</button><button class="btn btn-b" data-po="1">模拟收到 Rev1</button><button class="btn btn-o" data-po="2">模拟收到 Rev2</button></div><p id="po-state" role="status">尚未生成本页模拟草稿。先核对 Rev0，或试收 Rev1。</p></div>'''
    fields = field('数量与金额','800 → 1,000 个 · 多 USD 786','Rev0 黑 20 箱 × 40 = 800，白 5 箱 × 40 = 200；报价黑 600 / 白 200。算术自洽不等于与约定一致。','PO0',True)
    fields += field('贸易术语','FOB 宁波 → DDP 汉堡','报价 Q1 是 FOB；Rev0 变成 DDP，责任和费用变化，不能按原价直接接。','PO0',True)
    fields += field('付款方式','定金 / 尾款 → 收货后 60 天','报价是 30% 定金、70% 验货后出货前付；采购单变成 Net 60，需澄清并审批。','PO0',True)
    fields += field('到港与生产','9 月 30 日仍未承诺 · 不可放行','生产须定金到账及图稿批准后才能开始计时，客户要求尽快生产不能替代内部审批。','Q1',True)
    result = '<p class="step-desc">先看四处关键差异。不能把 CTN 当 PCS，更不能只验算金额就把订单交给工厂。</p><div class="fields">'+fields+'</div><details class="source"><summary>展开逐项对照：报价 V1 vs 采购单 Rev0</summary>'+diffs+'</details>'+note('Rev0 暂停录入可执行订单。先由周宁审核下面的澄清草稿，与客户确认改动是否有意。')+draft(draft_text,'clarification')
    tasks = '<div class="todos">'+todo('周宁 · 业务','核对客户澄清与 Rev1','C1 明确旧模板误带条款；Rev1 黑 15 箱、白 5 箱，共 800 个，恢复 FOB / 定金尾款。')+todo('吴静 · 跟单','复核后暂存订单草稿','SKU 映射按 MAP1，由人工确认；不把单据一致误当成已放行生产。')+todo('赵敏 · 财务','确认定金 USD 943.20 到账','当前状态仍是待确认，不能把客户 PO 当作到账凭证。')+todo('业务 / 工厂','确认最终图稿再启动生产','图稿仍待最终批准；两项齐备后才计算 25 自然日，完成日先留空。')+'</div>'
    handoff = '<p class="step-desc">客户修订后，先分清“资料已对齐”和“生产条件已满足”。这两件事不能混在一起。</p>'+tasks+'<details class="source"><summary>查看 Rev1 待人工复核订单草稿</summary>'+revise+'</details>'+note('单据一致 ≠ 生产放行。定金到账与图稿确认两项未齐备，不开始生产倒计时。')+events
    sections = section('materials','客户采购单与原约定，放在一起看','<p class="step-desc">默认打开有冲突的 Rev0。左侧切换原报价、客户邮件与修订版；都是本案预置单据。</p>'+source_browser(sources))+section('result','金额算对了，但这四件事还没对上',result)+section('handoff','修订对齐以后，各自还要确认什么',handoff)
    page('order-validation','订单核对与录入','采购单的金额没算错，却比报价多了 200 个，还换了贸易与付款条款。先找差异，再建草稿。',sections,d)


def gbp(value):
    return '£' + format(int(value), ',')


def vat():
    d = load('vat-reconciliation')
    ex = d['teaching_example']
    source = d['source']
    main_asset = '<link rel="icon" href="../favicon.svg?v=mark-1"><link rel="stylesheet" href="../app.css"><link rel="stylesheet" href="../cases.css"><link rel="stylesheet" href="../case-nav.css">'

    example = table(['事项', '金额', '这里的税'], [
        ['销售收款', gbp(ex['sales']['gross_gbp']) + '（净额 ' + gbp(ex['sales']['net_gbp']) + '）', '销项税 ' + gbp(ex['sales']['output_vat_gbp'])],
        ['进货支出', gbp(ex['purchase']['gross_gbp']) + '（净额 ' + gbp(ex['purchase']['net_gbp']) + '）', '可抵扣的进项税 ' + gbp(ex['purchase']['input_vat_gbp'])],
        ['本期应缴', gbp(ex['payable_gbp']), gbp(ex['sales']['output_vat_gbp']) + ' − ' + gbp(ex['purchase']['input_vat_gbp']) + ' = ' + gbp(ex['payable_gbp'])],
    ])

    diff = '<div class="vat-diff"><h3>如果申报表写的是 ' + gbp(ex['return_as_filed_gbp']) + '，这 ' + gbp(abs(ex['difference_gbp'])) + ' 从哪来？</h3><p>差的不是税金本身，而是三份材料没对上。先找凭证，再决定改哪一边；不能直接把申报表改成 ' + gbp(ex['payable_gbp']) + ' 了事。</p><div class="todos">' + ''.join(todo('查', ['少记了一张进项发票', '税率或科目选错', '把含税金额当成净额'][i], text) for i, text in enumerate(ex['investigate'])) + '</div></div>'

    day_cards = ''.join(
        '<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">DAY ' + str(day['day']) + '</span><span class="vat-day-who">' + esc(day['who']) + '</span></div><h3>' + esc(day['title']) + '</h3><p>' + esc(day['body']) + '</p><p class="vat-output">产出：' + esc(day['output']) + '</p></article>'
        for day in d['days'])

    division = '<div class="case-table" tabindex="0" role="region" aria-label="可横向滚动的职责表"><table><caption class="sr-only">AI 与会计的分工</caption><thead><tr><th scope="col">AI 做</th><th scope="col">会计做</th></tr></thead><tbody>' + ''.join('<tr><td>' + esc(ai) + '</td><td>' + esc(person) + '</td></tr>' for ai, person in d['division']) + '</tbody></table></div>'



    basics = '''<section class="step-body" id="basics" role="tabpanel" aria-labelledby="step-basics" tabindex="0"><h2>先分清两件事：算税，和对账</h2>
<p class="step-desc"><strong>算税</strong>是算这次该交多少：把销售收的税减掉进货时付过的税。<strong>对账</strong>是另一件事：把发票、账簿和申报表三份材料摊开，看它们说的是不是同一件事。算对了但没对上，申报表照样是错的。</p>
<p class="step-desc">用一笔小生意说明（英国标准税率 <dfn class="vat-dfn">20%</dfn>）。金额都是整数，方便看：</p>
''' + example + '''
''' + diff + '''
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="days">下一步：看四天做了什么 →</button></div></section>'''

    days = '''<section class="step-body" id="days" role="tabpanel" aria-labelledby="step-days" tabindex="0" hidden><h2>英国一家 46 人的事务所，用四天做了一个试点</h2>
<p class="step-desc">这家所叫 Thomas &amp; Co.，在英国的 <span class="vat-dfn">VAT</span> 申报季里，每份底稿都要人对。试点只挑了这一件事做，四天排期如下：</p>
<div class="vat-days">''' + day_cards + '''</div>
<p class="case-note neutral">第一天盘出的 17 类底稿里，选 VAT 的理由是：做得频繁、每次耗时不短、错了要返工。换一家事务所，排序可能完全不同。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="basics">← 上一步</button><button type="button" class="btn btn-b" data-step="division">下一步：谁签字 →</button></div></section>'''

    div_step = '''<section class="step-body" id="division" role="tabpanel" aria-labelledby="step-division" tabindex="0" hidden><h2>AI 备稿，会计签字</h2>
<p class="step-desc">这条线划得很清楚：AI 把材料和差异摆到桌面上，判断和签字仍在人这边。</p>
''' + division + '''
<div class="step-controls"><button type="button" class="btn btn-o" data-step="days">← 上一步</button><span></span></div></section>'''

    content = f'''<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="theme-color" content="#fcfbf8"><title>AI 辅助增值税（VAT）对账 · AI Demo</title><meta name="description" content="用一笔小生意说明算税与对账的区别，再看英国一家 46 人事务所如何在四天里把 VAT 对账做成 AI 备稿、会计签字的流程。">{main_asset}</head>
<body class="case-page"><header class="nav case-nav"><a class="brand" href="../#accounting"><img class="brandmark" src="../logo.svg" width="26" height="26" alt="">AI Demo</a><a class="case-return" href="../#accounting">← 全部案例</a></header>
<main class="case-wrap"><nav class="case-siblings" aria-label="会计案例"><a href="../vat-reconciliation/" aria-current="page">01 AI 辅助增值税（VAT）对账</a></nav><header class="case-intro"><span class="case-label">会计 · AI 辅助增值税（VAT）对账</span><h1>VAT 申报前，先把三份材料对上</h1><p>算税只是第一步。发票、账簿和申报表对不上时，差的那几十镑要从凭证里找回来。这一页用一笔小生意讲清楚区别，再看英国一家 46 人事务所的四天试点。</p></header>
<div class="case-workspace"><div class="case-steps" role="tablist" aria-label="案例步骤"><button type="button" role="tab" id="step-basics" aria-controls="basics" aria-selected="true">① 算税与对账</button><button type="button" role="tab" id="step-days" aria-controls="days" aria-selected="false" tabindex="-1">② 四天试点</button><button type="button" role="tab" id="step-division" aria-controls="division" aria-selected="false" tabindex="-1">③ 谁签字</button></div>
{basics}
{days}
{div_step}</div>
<p class="case-end"><a href="#basics">回到第一步 ↑</a></p></main><footer>AI Demo · 学校 / 外贸 / 会计 · <a href="https://liangz77.cn/">liangz77.cn</a></footer><p id="copy-status" class="case-toast" role="status" aria-live="polite"></p><script src="../cases.js"></script></body></html>'''
    path = WEB / 'vat-reconciliation' / 'index.html'
    path.parent.mkdir(exist_ok=True)
    path.write_text(content)


FDE_CASES = [
    ('fde-manufacturing-training', '制造业新人培训与经验沉淀'),
    ('fde-dmv-automation', '车管所网办材料自动化审核'),
    ('fde-litigation-workflow', '诉讼办案工作流与长期案件记忆'),
    ('fde-influencer-pipeline', '跨境电商达人营销链路管理'),
    ('fde-logistics-loading', '跨境物流智能装车与指导图'),
]


def fde_page(slug, title, headline, intro, meta_desc, tabs, panels):
    tab_html = ''.join(
        f'<button type="button" role="tab" id="step-{tid}" aria-controls="{tid}" aria-selected="{"true" if i == 0 else "false"}"'
        + ('' if i == 0 else ' tabindex="-1"') + f'>{esc(label)}</button>'
        for i, (tid, label) in enumerate(tabs)
    )
    first_id = tabs[0][0]
    assets = '<link rel="icon" href="../favicon.svg?v=mark-1"><link rel="stylesheet" href="../app.css"><link rel="stylesheet" href="../cases.css"><link rel="stylesheet" href="../case-nav.css">'
    content = f'''<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="theme-color" content="#fcfbf8"><title>{esc(title)} · AI Demo</title><meta name="description" content="{esc(meta_desc)}">{assets}</head>
<body class="case-page"><header class="nav case-nav"><a class="brand" href="../#fde"><img class="brandmark" src="../logo.svg" width="26" height="26" alt="">AI Demo</a><a class="case-return" href="../#fde">← 全部案例</a></header>
<main class="case-wrap"><header class="case-intro"><span class="case-label">FDE · {esc(title)}</span><h1>{esc(headline)}</h1><p>{esc(intro)}</p></header>
<div class="case-workspace"><div class="case-steps" role="tablist" aria-label="案例步骤">{tab_html}</div>
{''.join(panels)}</div>
<p class="case-end"><a href="#{first_id}">回到第一步 ↑</a></p></main><footer>AI Demo · FDE / 学校 / 外贸 / 会计 · <a href="https://liangz77.cn/">liangz77.cn</a></footer><p id="copy-status" class="case-toast" role="status" aria-live="polite"></p><script src="../cases.js"></script></body></html>'''
    path = WEB / slug / 'index.html'
    path.parent.mkdir(exist_ok=True)
    path.write_text(content)


def fde():
    # Case 01: Manufacturing training & tacit knowledge transfer (anonymized)
    c1_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('点 1', '停下来的点', '操作或排查中途卡住、不得不翻查资料或等待确认的环节。'),
        ('点 2', '去问别人的点', '文档里找不到答案、必须开口请教老师傅的瞬间。'),
        ('点 3', '重复出现的点', '不同新人反复提问、反复出错的高频问题。'),
        ('点 4', '老师傅才做得对的点', '不能机械照搬标准参数、依赖隐性经验判断的关键处置。'),
    ])
    c1_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>先跟员工走完一天，再决定知识库装什么</h2>
<p class="step-desc">零部件制造企业约七八十人规模，多条生产线、产品型号繁多。材料配比、设备参数调整与异常处置高度依赖老师傅带教，培养一名新人往往需要两三个月甚至更长，而老师傅自身生产任务繁重。</p>
<p class="step-desc">单纯访谈很难问出真实细节——一线员工不一定愿意长时间受访，很多日常动作自己也难以口头说全。于是改用现场跟班，走完员工一天的工作，只记录四类点：</p>
<div class="vat-diff"><h3>跟班观察的「四个点」</h3><p>这四个点不仅适用于梳理和增强培训环节，也同样适用于排查和改善企业日常工作流。</p><div class="todos">{c1_points}</div></div>
<p class="case-note neutral">选题三判据：高频发生、容易反复出错、只有老师傅才知道。同时满足三条的内容优先结构化进入知识库，并把高频问题清单直接留作后续测试集与验收题。</p>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看四步实施 →</button></div></section>'''

    c1_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">STEP {i}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for i, who, t, body, out in [
            (1, '主管 + 一线现场', '进业务，把技术往后放', '先梳理生产线与新人培训流程，汇总新人常问问题、易错点与老师傅隐性经验，形成知识地图。', '知识地图与高频问题清单'),
            (2, '工程 + 老师傅', '文档解析与隐性经验结构化', '导入已有文档做解析与 RAG 检索，再把老师傅口述的隐性经验抽象、结构化进企业知识体系。', '可检索的企业知识库'),
            (3, '工程 + 培训平台', '嵌回原有培训流程', '不新增独立聊天工具，把能力接入企业现有平台，做成带打卡、学习进度可见与课程问答的培训流程。', '原有平台内的培训闭环'),
            (4, '双方共同推进', '小范围测试与陪跑打磨', '前期高频问题清单直接充当测试集；先跑小范围拿基线，再与业务方共同确定验收线，上线后持续优化前端易用性与问答效果。', '可回归测试集与稳定上线'),
        ]
    )
    c1_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>四步把隐性经验嵌进工作流</h2>
<p class="step-desc">拒绝「把文档扔进去能答问题就算交付」的标准，也拒绝脱离原有工作习惯另起炉灶。项目从立项、调研到陪跑约半年（实际投入约 4 个月，其中上线陪跑近 2 个月）。</p>
<div class="vat-days">{c1_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看分工与结果 →</button></div></section>'''

    c1_div = table(['AI 负责', '老师傅负责'], [
        ['高频重复问题的首次自动解答', '复杂参数异常、跨材料组合等需要经验的判断'],
        ['已有文档与结构化经验的快速检索', '补充和校准尚未沉淀到知识库的新经验'],
        ['新人课程打卡、学习进度记录与基础问答验收', '在平台查看新人学习进度，把关关键节点'],
    ])
    c1_res = table(['维度', '落地结果与沉淀资产'], [
        ['验收指标', '文档解析率约 95%，问题召回片段准确率 80% 以上（小范围测试及双方约定验收线）'],
        ['组织变化', '分散在个人脑中的经验被系统化；老师傅从重复答疑中解放；新人培训进度由口头观察变为平台可见'],
        ['长期资产', '知识地图、由高频问题构成的可回归测试集、双方确认的验收标准文本、跑在原有平台上的培训流程'],
    ])
    c1_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>重新分配人在培训流程里的角色</h2>
<p class="step-desc">不是用 AI 替代带教师傅，而是把高频重复问答交给系统，把老师傅的时间留给真正复杂的判断与进度把关。</p>
{c1_div}
<h3>验收结果与留下的资产</h3>
{c1_res}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-manufacturing-training',
        '制造业新人培训与经验沉淀',
        '把老师傅的隐性经验，变成新人培训流程',
        '面对「把老师傅的经验沉淀下来」的诉求，不急着搭聊天机器人，而是先跟着员工走完一天，把需求翻译成高频问题清单，再让这张清单同时充当知识地图、测试集和验收口径。',
        '零部件制造企业如何通过现场跟班观察四个点，将老师傅隐性经验沉淀为嵌在原有培训流程中的知识地图与高频问题自动解答系统。',
        [('diagnosis', '① 现场调研与四个点'), ('implementation', '② 四步实施'), ('outcome', '③ 分工与结果')],
        [c1_p1, c1_p2, c1_p3],
    )

    # Case 02: DMV online service document review automation (anonymized, no location, no courier)
    c2_verbs = ''.join(todo(badge, t, body) for badge, t, body in [
        ('看 / 读', '识别图片与票据', '打开群众上传的各类图片与票据，识别材料类型并提取关键字段（机器视觉 + OCR + 大模型）。'),
        ('判', '核对合规与完整性', '按业务规则判断材料是否齐全、信息是否一致；常规件放行，异常件转人工核验。'),
        ('填', '自动填写业务表单', '将核验通过的结构化字段自动填入既有业务系统表单，消除手工敲录（RPA）。'),
        ('搬', '跨系统流转数据', '在多个互不打通的老旧业务系统之间自动搬运数据，串联完整办件链路（RPA）。'),
    ])
    c2_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>老旧系统改不动，先把人工动作拆成五个动词</h2>
<p class="step-desc">车管所网办业务中，群众在线上提交身份证、营业执照、合同、发票等图片材料，拍摄质量参差不齐。原有业务系统老旧、文档缺失，在原系统上继续二次开发的可行性很低。</p>
<p class="step-desc">前台虽已数字化，后台仍靠工作人员一张张点开图片、肉眼判断、手工填表并录入不同系统。单件全流程审核约 15 分钟，日均办件约七八百件，慢、累、量上不去。拆解人工动作后，技术路径自然浮现：</p>
<div class="vat-diff"><h3>用自动化代替人工完成「看、读、判、填、搬」</h3><p>不推翻原有老旧系统，通过 OCR、大模型与 RPA 组合，接管重复的审图、填表与跨系统数据流转。</p><div class="todos">{c2_verbs}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看四步落地 →</button></div></section>'''

    c2_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">STEP {i}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for i, who, t, body, out in [
            (1, '长期驻场观察', '看清真实卡点，不先选模型', '从既有系统运维切入现场，持续观察网办业务每天重复发生的环节，定位限制办件产能的审图与录单瓶颈。', '拆解到动作层的问题清单'),
            (2, '真实异常样本', '持续打磨 9 类材料识别', '围绕合同、发票、营业执照、身份证复印件等约 9 类图像材料，不断回收现场异常样本、补正负样本并调参，将识别率从 70% 多提升至 98% 左右。', '9 类材料样本库与高准识别能力'),
            (3, 'OCR + 大模型 + RPA', '串联老旧系统，嵌回原流程', '不做孤立的识图 Demo，用 RPA 把识别、审核、填单与跨系统流转串成一条链，工作人员无需改变原有习惯。', '端到端自动化办件链路'),
            (4, '规则灰区对齐', '数据呈现给业务，由业务拍板', '自动审核暴露出过去人工尺度的松紧差异时，客观列出不同尺度下的异常量与办件量，交由业务负责人决定平衡点。', '效率、合规与办件量的平衡方案'),
        ]
    )
    c2_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>不推翻老旧系统，四步跑通自动化办件</h2>
<p class="step-desc">面对「以前也是这么干的」顾虑，先用小范围真实效果建立信任，再逐步把 9 类材料识别与跨系统流转接入正式流程。</p>
<div class="vat-days">{c2_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看分工与成效 →</button></div></section>'''

    c2_div = table(['自动化链路做', '工作人员做'], [
        ['机器视觉 + OCR 识别 9 类图片材料类型并读取关键字段', '仅在材料异常或规则边界模糊时人工介入核验'],
        ['大模型辅助提取格式多样的合同等复杂文本信息', '查看审核结果与运行报表，不再逐张肉眼审图'],
        ['RPA 自动填写表单并在多个既有业务系统间流转数据', '把握业务合规尺度与管理规则的最终决策'],
    ])
    c2_res = table(['指标', '上线前', '上线后'], [
        ['单件全流程审核耗时', '约 15 分钟', '3–5 分钟'],
        ['日均办件量', '约 700–800 件', '1100 件左右'],
        ['9 类材料识别率', '初期 70% 多', '约 98%（持续迭代）'],
    ])
    c2_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>正常件自动走完，异常件人工复核</h2>
<p class="step-desc">大部分常规业务由 OCR + 大模型 + RPA 自动流转，工作人员从重复看图录单转为看结果、看报表与处理异常。</p>
{c2_div}
<h3>量化成效</h3>
{c2_res}
<p class="case-note neutral">自动化并没有凭空创造业务需求，而是把原本卡在人工审核环节的办件产能释放了出来。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-dmv-automation',
        '车管所网办材料自动化审核',
        '从人工审材料到自动化办件',
        '网办前台已经数字化，后台却仍靠人工逐张审图、填表并在多个老旧系统间搬运数据。不推翻既有系统，用 OCR、大模型与 RPA 自动实现看、读、判、填、搬。',
        '车管所网办业务在不改造老旧系统的前提下，通过 OCR、大模型与 RPA 自动完成看、读、判、填、搬，将单件审核从 15 分钟压缩至 3–5 分钟。',
        [('diagnosis', '① 痛点与五个动词'), ('implementation', '② 四步落地'), ('outcome', '③ 分工与成效')],
        [c2_p1, c2_p2, c2_p3],
    )

    # Case 03: Litigation workflow & long-running case memory (anonymized)
    c3_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('痛点 1', '大规模非结构化材料', '单个复杂案件包含合同、聊天记录、财务凭证、证据文件等数十种材料，动辄上千页，仅材料整理就常耗 3–5 个工作日。'),
        ('痛点 2', '口语转化为要件事实', '当事人讲述的是日常用语，需要提炼为有法律意义的要件事实并匹配请求权基础，新人与资深律师效率差距可达 3–5 倍。'),
        ('痛点 3', '案件信息的持续维护', '诉讼周期长达数月甚至一年以上，新证据与新争议不断涌入，每次重新进入案件都要花大量时间恢复记忆。'),
        ('形态重构', '从聊天框改为案件工作台', '最初做成对话框，现场发现律师每次提问都要重述案情，反而增加负担；改为「先建案、再交互」，让长期项目持续跟踪、记忆、梳理与沉淀。'),
    ])
    c3_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>长期项目不是一次性问答，必须有承载上下文的容器</h2>
<p class="step-desc">商事合同纠纷、公司股权争议等复杂诉讼案件，瓶颈往往不在「查法条慢」，而在海量非结构化信息处理与长周期上下文割裂——律师既是决策者，又被大量案头整理困住。</p>
<div class="vat-diff"><h3>三大核心痛点与入口重构</h3><p>先上传案件材料建立专属空间与知识图谱，AI 带着完整上下文协作，而不是每次从零对话。</p><div class="todos">{c3_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看架构与落地 →</button></div></section>'''

    c3_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">STEP {i}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for i, who, t, body, out in [
            (1, '贴身跟班 + 访谈', '带时间轴观察，划清人机边界', '从早上九点打开电脑起跟班观察真实办案动作、旁听案件讨论会，并追问「哪些地方即使省了时间，你们也不放心」。', '真实交付物清单与信任边界'),
            (2, '流程与思维拆解', '拆出 7 个标准办案模块', '不改变律师原有工作方式，沿接案、读材料、梳事实、找依据、定策略、写文书拆出 7 个标准模块，将专家思维框架沉淀为系统节点。', '可执行办案模块与流程规则'),
            (3, '大模型 + 专业系统', '理解与检索各司其职', '大模型负责非结构化材料理解、摘要与要件事实提炼；专业系统负责案件知识图谱、法条结构化检索与判例精确匹配，确保可追溯。', '统一案件工作空间与知识库'),
            (4, '现场反馈驱动', '首次上传即见价值', '用户习惯找输入框时不靠培训说教，直接引导上传第一份案件材料，当场生成案件概要与人物关系图。', '持续演进的长期项目协作系统'),
        ]
    )
    c3_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>大模型负责理解，专业系统承载长期记忆与知识库</h2>
<p class="step-desc">律师无需学习提示词工程，在案件空间内直接用专业语言下达指令，所有分析结果、策略建议与文书草稿都沉淀为可追溯的案件记录。</p>
<div class="vat-days">{c3_steps}</div>
<p class="case-note neutral">可泛化价值：「历史事件持续跟踪 + 专属知识库维护」的模式不仅适用于诉讼案件，也适用于任何长周期项目场景，可定制为长期项目智能梳理 Agent。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看分工与成效 →</button></div></section>'''

    c3_div = table(['AI 与案件系统做', '律师做'], [
        ['通读大规模非结构化材料，整理案件概要、证据清单与人物关系图谱', '把握核心法律判断与最终诉讼策略选择'],
        ['把当事人日常用语提炼为要件事实，匹配法条与判例并附依据', '复核关键事实认定与对外法律文书定稿'],
        ['在统一案件空间持续跟踪历史事件、新证据与过程记录', '面对客户与法庭沟通，承担专业决策责任'],
    ])
    c3_res = table(['真实案件场景', '传统方式', 'AI 辅助后'], [
        ['14 名被告的复杂案件（请求权基础分析）', '单被告 2–3 小时，全部约 2–3 天', '1 个晚上完成'],
        ['100 万字材料、距开庭 3 天的临期案件', '纯人工整理需数天', '1 天内完成整体梳理与开庭策略，整理效率提升约 70%'],
        ['沉淀资产', '经验停留在个人脑中与散落文档', '7 个标准模块 + 可追溯的案件知识图谱与工作空间'],
    ])
    c3_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>让律师从案头执行者回到决策者</h2>
<p class="step-desc">把信息梳理、事实提炼和长期记忆交给系统，把策略判断和专业把关留给律师。</p>
{c3_div}
<h3>真实案件成效</h3>
{c3_res}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-litigation-workflow',
        '诉讼办案工作流与长期案件记忆',
        '把 AI 嵌进完整办案工作流，持续维护长期案件记忆',
        '面对上千页非结构化材料与跨越数月甚至一年以上的复杂诉讼，放弃一次性聊天框，改用「先建案、再交互」的案件工作台，实现历史事件跟踪、要件事实提炼与知识库持续沉淀。',
        '商事诉讼团队如何用案件工作台替代聊天框，分析大规模非结构化材料、提炼要件事实并持续维护长期案件记忆，将百万字材料整理效率提升约 70%。',
        [('diagnosis', '① 三大痛点与入口重构'), ('implementation', '② 架构与落地'), ('outcome', '③ 分工与成效')],
        [c3_p1, c3_p2, c3_p3],
    )

    # Case 04 (from Case 05): Cross-border influencer marketing pipeline (anonymized)
    c4_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('调研原则', '对上对下同时访谈', '从老板到部门负责人再到各小组负责人逐层访谈。老板决定战略目标，一线才知道「每天到底卡在哪里」，两边拼起来系统才可能落地。'),
        ('标准四问', '先反问，再谈技术', '面对「怎么用 AI 赋能」，先问：业务怎么跑（流程）？哪个环节最慢（瓶颈）？谁每天最累（负荷）？哪里最容易出错（质量风险）？'),
        ('链路五问', '沿业务链路逐段拆解', '从达人进入 → 建联 → 选品匹配 → 拿样 → 创作 → 履约 → 数据复盘，每步追问：谁在做？输入？输出？需要什么判断？哪些必须人做？'),
        ('分工红线', 'AI 和人重新分工', '高频重复 → AI；明确规则/可判定状态 → 系统自动化；依赖信任、关系与微妙商务判断 → 人。高粉丝达人沟通必须人工，避免「一句话说错」的重大损失。'),
    ])
    c4_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>面对「怎么用 AI 赋能」，先用四问与五问画清链路</h2>
<p class="step-desc">跨境电商海外短视频达人营销平台（TAP）面对上万个商品与海量达人，存在找人难、选品匹配难、履约周期长达一个月、数据分散在多张表格四大痛点。业务起量后，靠表格与人工记忆难以为继，但并不是所有环节都适合自动化。</p>
<div class="vat-diff"><h3>进场调研与问题拆解方法论</h3><p>不急着推荐模型，先通过逐层访谈与链路拆解，把「全自动幻想」拉回「人机重新分工」。</p><div class="todos">{c4_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看五段方案与避坑 →</button></div></section>'''

    c4_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">{esc(num)}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for num, who, t, body, out in [
            ('找 / 配', 'AI 初筛 + 运营确认', 'AI 找对人 & 做选品匹配', '提取商品卖点与达人内容属性，先筛出高匹配度达人名单与选品建议，运营在此基础上确认建联，告别大海捞针。', '精准建联名单与匹配规则'),
            ('写', '利他切口', 'AI 帮达人生成拍摄脚本', '结合达人特点、商品卖点与爆款参考提供可选拍摄脚本，解决达人「拿到样品不知道怎么拍」的卡点，生态伙伴受益后接受度更高。', '可复用拍摄脚本生成能力'),
            ('催 / 统', '状态机 + 统一视图', '履约自动提醒与数据贯通', '按收样、拍摄、截止节点自动提醒，超时再升级给人工；把建联、履约、样品成本与 GMV 串进统一业务漏斗。', '履约状态机与统一数据视图'),
            ('避坑', '合规与组织共识', '数据合规前置 & 反替代沟通', '跨境项目第一周就核查数据出境、留存、账号权限与服务器部署；同时向团队明确「系统是来帮忙的，不是来换人的」，并主动放弃重要达人的全自动建联。', '可落地的合规与人机边界'),
        ]
    )
    c4_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>把「找、配、写、催、统」交给系统，把「谈」留给人</h2>
<p class="step-desc">围绕拆解出的业务链路分模块落地，关注稳定性与 ROI，不为了技术先进而堆砌复杂方案。</p>
<div class="vat-days">{c4_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看成效与复用清单 →</button></div></section>'''

    c4_res = table(['维度', '改造前', '改造后'], [
        ['达人平均履约周期', '约 1 个月（大量时间花在人工翻表催进度）', '约 18 天（系统自动按状态提醒，超时转人工）'],
        ['运营日常重心', '找人、配品、盯表格、反复催样', '聚焦高价值达人沟通与商务关系维护'],
        ['管理视角', '数据分散在平台、表格与财务，难以追溯', '从「管理一堆表格」变成「管理一条业务链路」'],
    ])
    c4_playbook = table(['方法 / 话术', '具体用法'], [
        ['标准四问', '接到「我们想用 AI 赋能」时先问：业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？——问完再谈技术。'],
        ['画链路五问', '每一步追问：谁在做？输入？输出？需要什么判断？哪些必须人做？'],
        ['分工红线一句话', '高频、重复、有明确规则 → AI；依赖信任、关系、判断 → 人。并用「一句话说错的损失」来算这笔账。'],
        ['找「利他」切口', '不只做甲方内部提效，找一个能让生态伙伴受益的功能（如帮达人写脚本），接受度会明显更高。'],
        ['数据合规前置', '跨境项目第一周就查数据能不能出境、留在哪、账号怎么申请，别等系统做完。'],
        ['对上对下同时访谈', '老板给业务目标，一线给日常卡点，两边拼起来系统才可能落地。'],
        ['反替代话术', '向一线明确：「这套系统是来帮忙的，不是来换人的。」'],
    ])
    c4_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>成效与可复用的方法话术</h2>
<p class="step-desc">以前团队是在管理一堆表格，现在是在管理一条清晰的业务链路。</p>
{c4_res}
<h3>可复用的方法与话术清单</h3>
{c4_playbook}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-influencer-pipeline',
        '跨境电商达人营销链路管理',
        '把达人营销从「大海捞针」变成链路管理',
        '面对「我们团队怎么用 AI 赋能」的模糊诉求，通过逐层访谈与调研四问摸清真实卡点，用链路五问与三条红线重新划分人机分工，把「找、配、写、催、统」交给系统，把「谈」留给人。',
        '跨境电商达人营销平台如何通过调研四问、链路五问与人机分工红线，将达人平均履约周期从约 1 个月缩短至约 18 天，并沉淀七条可复用方法话术。',
        [('diagnosis', '① 调研四问与链路五问'), ('implementation', '② 五段方案与避坑'), ('outcome', '③ 成效与复用清单')],
        [c4_p1, c4_p2, c4_p3],
    )

    # Case 05 (from Case 06): Cross-border logistics loading & visual guide (anonymized)
    c5_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('归因 1', '空间数据不准', '车辆多只有外部尺寸，实际可用内部空间受壁厚、保温层影响，往往比理论数据少 5%–8%。'),
        ('归因 2', '复杂组合算不出', '缺乏标准三维规划，不同人装出不同结果，整体利用率常只有 60%–65%；多车型、多规格组合超出人工经验。'),
        ('归因 3', '算得出 ≠ 现场能执行', '传统工具只生成复杂三维视图，现场工人看不懂也无法钻进车厢反复挪货，最终还是退回人工经验。'),
        ('目标重设', '效率、安全与便利平衡', '把可执行性当第一约束：从哪开始放？顺序合理吗？要不要钻进车厢？符合安全要求吗？'),
    ])
    c5_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>先算清经济账，再把「现场可执行性」当第一约束</h2>
<p class="step-desc">跨境公路物流按「方」计费，本质是一场关于车厢容积的生意：一辆约 110 方的货车，老师傅人工装载通常需 5 小时、装到 95–98 方；98 方是保本线，每超保本线 1 立方米即可额外增收 100 美元运费。装载率不是技术指标，而是利润开关。</p>
<div class="vat-diff"><h3>三层归因与核心矛盾</h3><p>听到「装不满」「效率低」，先拆数据、规划与执行三层原因，再定优化目标。</p><div class="todos">{c5_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看架构与形态降维 →</button></div></section>'''

    c5_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">{esc(num)}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for num, who, t, body, out in [
            ('分工', '大模型 + 专业算法', '大模型调度，算法负责计算', '三维装箱涉及复杂空间计算，大模型难以直接胜任。大模型负责理解业务需求、调用工具与解释结果；Python 算法（3D 高度图追踪、贪心放置、多策略排序、遗传算法）负责精确求解。', '可复用的装箱算法工具集'),
            ('降维', '输出形态重构', '放弃三维界面，压成一张指导图', '装车现场工人不适合频繁操作手机或电脑。将复杂算法结果转化为可打印的一张装车指导图：货物编号、摆放方向、截面示意、装载顺序一目了然。', '现场可直接照做的装车指导图'),
            ('创新', '现场作业方法', '「截面法」站车门口作业', '按车厢截面从里向外规划装载顺序，工人只需站在车门位置按图依次摆放，无需踩踏货物钻进车厢内部搬运。', '可写进作业标准的截面法规则'),
            ('采集', '低成本硬件', '用约 8500 元解决真实尺寸采集', '专业三维扫描设备成本高、企业难以接受，改用 iPad Pro LiDAR + 激光测距获取车厢真实内净尺寸，兼顾精度与投入。', '低成本车厢内净尺寸采集方案'),
        ]
    )
    c5_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>大模型调度专业算法，再把结果降维到一张纸</h2>
<p class="step-desc">交付技术只是起点，判断方案好坏的标准不是界面多炫酷，而是「现场工人能不能照着做」。</p>
<div class="vat-days">{c5_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看验证结果与三方收益 →</button></div></section>'''

    c5_res = table(['指标', '传统人工方式', '原型验证表现'], [
        ['单车装载量（保本线 98 方）', '约 95–98 方（高度依赖老师傅经验）', '实测稳定约 99 方（内净约 108 方车辆 + 11 种规格模拟装载）'],
        ['单车装车耗时', '约 5 小时', '预计可压缩至约 2 小时，同工时可装车次接近翻倍'],
        ['尺寸采集硬件成本', '依赖外部尺寸估算或昂贵扫描设备', '约 8500 元（iPad Pro LiDAR + 激光测距）'],
    ])
    c5_win = table(['参与方', '增量收益'], [
        ['装车工人', '按车次计收入，装车时间压缩后同等工时可装更多车次，收入提升'],
        ['物流公司', '单车装车更快、车辆周转效率显著提高'],
        ['货主', '每车稳定越过 98 方保本线，每超 1 方多增收 100 美元运费'],
    ])
    c5_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>原型验证结果与三方增量共赢</h2>
<p class="step-desc">不讲「省了多少人」，而是把多出来的车次和方数让工人、物流公司与货主三方共享，显著降低一线抵触。</p>
{c5_res}
<h3>三方利益账</h3>
{c5_win}
<p class="case-note neutral">口径说明：当前处于原型验证阶段，99 方为真实车辆与真实规格模拟装载的实测值，装车耗时压至约 2 小时为预计值。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-logistics-loading',
        '跨境物流智能装车与指导图',
        '把老师傅装车经验，变成一张现场指导图',
        '算得出最优解，不代表现场能够执行。面对跨境公路物流「装不满、耗时久」的痛点，用大模型调度专业三维装箱算法，再把结果降维成一张站车门口就能照做的打印装车指导图。',
        '跨境公路物流如何用大模型调度三维装箱算法、发明截面法并输出打印装车指导图，在约 8500 元硬件成本下实现单车稳定装载约 99 方。',
        [('diagnosis', '① 经济账与现场约束'), ('implementation', '② 架构与形态降维'), ('outcome', '③ 验证与三方收益')],
        [c5_p1, c5_p2, c5_p3],
    )

    # Case 06 (from Case 07): Fund company R&D team Spec Coding transformation (anonymized)
    c6_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('痛点 1', '个人提效 ≠ 组织提效', '团队并非没用 AI，而是各用各的编程工具，个人习惯越熟、统一工具阻力越大；管理层要的是整个研发团队的组织能力。'),
        ('痛点 2', '介质改变导致分工边界失效', '工作介质从单一在线 PRD 转向十几份 Markdown / TXT 文档后，谁写哪份、同时修改如何避免冲突、前后端与测试边界全部要重划。'),
        ('痛点 3', '四层角色诉求完全不同', '老板关注组织转型与投入产出，研发关注工具是否真提效，产品关注研发流程怎么变，HR 关注每期培训的实际收获。'),
        ('切入判断', '先翻译目标，再谈方案', '不把旧方法定义为「错误」，先明确客户要的是个人提效、团队提效还是研发流程重构——三类目标的解法完全不同。'),
    ])
    c6_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>从「各自用 AI」到「团队共用一套研发协作方式」</h2>
<p class="step-desc">某基金公司投研类研发团队的需求零碎且极快，业务与产品每天都会提出多个需求。团队对 AI 的真实期待不是压缩长周期，而是提升日颗粒度吞吐量——把研发每天完成的功能点从 3 个提升到 10 个。</p>
<div class="vat-diff"><h3>组织症结与角色拆解</h3><p>预算已批、工具已定但「具体怎么落地」没有答案时，先拆清角色诉求与协作断层，而不是直接讲工具用法。</p><div class="todos">{c6_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看 Spec 共创与三个关键坑 →</button></div></section>'''

    c6_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">{esc(num)}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for num, who, t, body, out in [
            ('共创', '5.5 天 × 三期推进', '从 0 到 1 共创团队 Spec 规范', '按完整业务故事线推进（为什么转型 → 工具如何进入流程 → 角色怎么变 → 如何沉淀方法）。第一期摸清现场，第二期按反馈调优，后续将产品与业务角色一起纳入协作。', '团队共用的 Spec 文档与协作规则'),
            ('避坑 1', '现场灵活度', '调研失真，现场必须灵活降级或升级', '企业前期描述的能力水平常不等于现场真实水平：以为团队很深却发现基础未通，当场降级从基础讲起；若现场很熟练，则拿出压箱底的高阶内容现场升级。', '用真实操作与快速原型校准交付节奏'),
            ('避坑 2', '小步共创', '没有标准答案时，暴露不确定性快速迭代', '面对尚无行业统一标准的新做法，不假装手握 100 分答案；把不确定性坦诚暴露出来，先做一部分跟用户确认，按反馈快速迭代、灵活决策。', '分块抛出、逐块确认的共创交付法'),
            ('避坑 3', '投入节奏', '警惕一上来大投入，坚持「由轻到重」', '避开盲目采购一体机、做模型微调、推翻全部旧工作流的误区。能用轻量工具和小改动先带来业务价值就很好，验证后再考虑重投入。', '先验证价值、再逐步加码的渐进路径'),
        ]
    )
    c6_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>三层同步改造与现场踩过的三个关键坑</h2>
<p class="step-desc">同时推进「统一工具 + 统一方法 + 调整角色协作」，并在真实落地中验证了 FDE 最重要的三项现场能力。</p>
<div class="vat-days">{c6_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看沉淀资产与复用话术 →</button></div></section>'''

    c6_assets = table(['沉淀资产', '落地内容'], [
        ['团队 Spec 文档体系', '从 0 到 1 共创的多文档拆分规范与角色分工规则'],
        ['研发协作方式', '明确产品、前后端、测试与运维在 AI 研发中的文档归属与协作节奏'],
        ['5.5 天转型故事线', '从认知对齐到流程落地的完整线下推进路径，可按期次复盘迭代'],
        ['企业自我复用能力', '方法和模板留在团队内部运转，不再依赖外部专家现场演示'],
    ])
    c6_playbook = table(['方法 / 话术', '具体用法'], [
        ['先翻译目标', '把「要做 AI 转型」追问到底：是个人提效、团队提效，还是研发流程重构？三者方案完全不同。'],
        ['分角色当「翻译官」', '对老板讲组织效率与投入产出，对研发讲工具好用度，对产品讲流程变化，对 HR 讲阶段收获。'],
        ['不信问卷，信原型', '用真实操作与快速原型摸底；七八十分先跑起来，比讨论到 100 分再开始更有价值。'],
        ['小步抛出共创', '没有标准答案时，把不确定性摆在台面上，分块交付、逐块确认、不对就改。'],
        ['由轻到重反大投入', '能用轻量方案和少量改动带来业务价值就先跑通，除非有明确合规硬要求，不轻易上重资产。'],
    ])
    c6_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>沉淀资产与可复用方法</h2>
<p class="step-desc">验证标准不只是单次演示效果，而是组织行为真正改变——工具统一、协作统一、方法能内部复用。</p>
{c6_assets}
<h3>可复用的方法与话术</h3>
{c6_playbook}
<p class="case-note neutral">口径说明：本案基金公司未开放可对外披露的 ROI 数据；同套 Spec Coding 方法与模板在另一家制造业客户三个小组的短期内部统计中，写代码时间节省约 1/3、写文档时间节省一半多、测试时间基本持平（属短期真实反馈，不作长期完整 ROI 结论）。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-spec-coding',
        '基金公司研发团队 Spec Coding 协作转型',
        '把 Spec Coding 带进基金公司研发团队',
        '企业里「人人都会用 AI」不等于「团队能用 AI」。通过 5.5 天三期共创，把散落的个人 AI 编程工具改造为团队共用的 Spec 协作方式，并沉淀调研升降级、暴露不确定性、由轻到重三条实战经验。',
        '基金公司研发团队如何从个人零散使用 AI 升级为团队 Spec Coding 协作，以及调研失真升降级、无标准答案小步共创、由轻到重反大投入三条实战经验。',
        [('diagnosis', '① 组织痛点与四层诉求'), ('implementation', '② Spec 共创与三个坑'), ('outcome', '③ 沉淀资产与复用方法')],
        [c6_p1, c6_p2, c6_p3],
    )

    # Case 07 (from Case 22): Cross-border e-commerce inventory -> restock -> ads (anonymized)
    c7_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('痛点 1', '物流靠人工看图录单', '工厂发货不用扫码枪，靠拍照、人工看图填单号与进度，1 人每天耗 4–5 小时。'),
        ('痛点 2', '补货靠人工跨表搬运', '从聚合 SaaS 扒数、填 Excel、套自有公式再出 PDF 发供应商，原逻辑有效却被埋在重复搬运里。'),
        ('痛点 3', '低库存仍在烧广告费', 'Google、TikTok 广告持续投放，某 SKU 库存见底仍继续烧钱，用户下单却发不出货。'),
        ('判断准则', '能写脚本就别硬上 Agent', '先画清全链路再选技术：规则确定的同步用脚本/定时任务，只有识图、语义理解与跨系统判断才引入 Agent。'),
    ])
    c7_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>不把「打通两个系统」当接口活，先用录屏还原全链路</h2>
<p class="step-desc">十几人规模的服装跨境电商，每个颜色 × 每个尺码都是独立 SKU，全年约 2500–3000 个。客户最初只问一句：「能不能把多平台聚合 SaaS 和飞书打通？」</p>
<p class="step-desc">团队没有直接报价写接口，而是花一周连开三四轮会，<strong>让客户录屏演示每天实际怎么工作</strong>，把割裂的环节串成「订单与库存 → 物流 → 补货 → 供应商下单 → 广告投放」完整业务链：</p>
<div class="vat-diff"><h3>录屏浮现的三大痛点与技术判断</h3><p>客户知道痛点，只是习惯用「打通系统」来表达。看清真实动作后，才知道哪里该写脚本、哪里该上 Agent。</p><div class="todos">{c7_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看四步推进与中转架构 →</button></div></section>'''

    c7_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">STEP {i}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for i, who, t, body, out in [
            (1, '数据层中转', '用云端数据库中转绕过 API 限制', '对方 SaaS 接口开放度低、Key 有失效机制且无法多团队共用，于是加一层云端数据库（Supabase）做中转：SaaS → 中转库 → 飞书多维表。', '可多团队共享的实时库存底座'),
            (2, '物流识图', 'Agent 识图回填 + 人工核对', '数据打通后人工看图瓶颈立刻显形，由 Agent 识别发货照片并自动回填单号与进度，保留人工最后确认。', '物流单据自动识图回填流程'),
            (3, '补货计算', '固化客户自有补货公式', '沿用客户原本有效的补货逻辑（近三月销量 + 预测），由 Agent 自动筛出需补货 SKU、周期与数量，人工确认后直接生成 PDF 发供应商。', '可执行的补货 Agent 与自动出单'),
            (4, '库存联动广告', '由库存反推广告投放动作', '实时库存可见后，客户主动提出让库存影响广告：库存跌破阈值时自动提示调低预算甚至暂停投放，避免无货空烧。', '库存—广告联动规则与阈值机制'),
        ]
    )
    c7_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>打通数据 → 看见新问题 → 自然长出联动场景</h2>
<p class="step-desc">不新增独立客户端，全部落在客户熟悉的飞书多维表、原有 SaaS 与自动生成的 PDF 里；全程采用人机协同（Human in the loop），不追求 100% 无人化。</p>
<div class="vat-days">{c7_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看成效与复盘提醒 →</button></div></section>'''

    c7_res = table(['环节', '改造前', '改造后（AI 处理 + 人工确认）'], [
        ['物流照片与数据录入', '1 人每天 4–5 小时肉眼看图、手工填单', '压缩至 1 小时以内（Agent 识图回填 + 人工核对）'],
        ['补货计算与下单', '2–3 小时跨表扒数、套 Excel 公式、整理订单', 'Agent 按原公式自动算结果，人工确认后自动出 PDF 订单'],
        ['跨环节协同', '库存、补货、广告各自为战，低库存仍烧广告', '数据自动流动，库存阈值直接联动广告预算调整与暂停'],
    ])
    c7_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>从「人工搬数据」到「库存驱动业务决策」</h2>
<p class="step-desc">AI 做第一轮识别与计算，人做最后核对与拍板——把团队时间从重复搬运中释放出来。</p>
{c7_res}
<p class="case-note neutral">复盘提醒：项目一开始就应设计好「效果基线」（上线前记录各环节人工耗时与业务指标），并在交付中持续追踪，避免后期权限收回后无法完成财务侧 ROI 归因。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-ecommerce-inventory-ads',
        '跨境电商库存—补货—广告联动',
        '从「打通两个系统」到库存—补货—广告全链联动',
        '客户起初只问「能不能把聚合 SaaS 和飞书打通」。团队用一周录屏还原真实操作，通过云端数据库中转绕过 API 限制，再逐步串起物流识图、自动补货与库存联动广告。',
        '十几人规模服装跨境电商如何通过录屏调研、云端数据库中转与人机协同 Agent，将物流照片录入从 4–5 小时压至 1 小时内并实现库存联动广告。',
        [('diagnosis', '① 录屏还原全链路'), ('implementation', '② 四步推进与中转架构'), ('outcome', '③ 成效与复盘提醒')],
        [c7_p1, c7_p2, c7_p3],
    )

    # Case 08 (from Case 11): Foreign trade local asset organization & local agent delivery (anonymized)
    c8_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('底层 1', '数字资产未被组织', '样图、美工图、客户交付图与产品模板散落在各台电脑和文件夹里，彼此关系缺失，AI 找不到，人也未必知道在哪。'),
        ('底层 2', '先修基础设施再谈 AI', '内网经多年自行调整（4 台路由器、2 台光猫、1 台交换机、1 个软路由），串得极乱；进场第一天先当网络工程师把环境理顺。'),
        ('破冰', '10 分钟现场解决真难题', '老板手上一个带不规则刻度的三角尺样件卡了很久（原估研究一两天）。不写一行代码，直接把照片丢给 AI 查来源、判含义，10 分钟确认刻度是角度并当场做出矢量图。'),
        ('转折', '从怀疑到冒出十几个新需求', '当场解决一个真实痛点后，老板从「要不要试一下 AI」直接变成「公司还有哪些问题可以这样解决」，很快提出十几到二十个新需求。'),
    ])
    c8_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>不急着讲大架构，先修内网、再当场解一个小难题</h2>
<p class="step-desc">外贸礼品企业，团队十几人、年销售额数亿元。老板曾花约 5 万元购买标准化数字化服务，但遇到个性化碎需求无人继续陪跑。最初提的四个需求很朴素：一句话找历史客户模板、看外贸 B2B 平台关键词、网站持续发文、产品海报自动套模板。</p>
<div class="vat-diff"><h3>表面小需求背后的底层问题与破冰瞬间</h3><p>企业里同时存在几十上百个零碎小需求，很多甚至没清晰到能写成需求文档——先用一次当场见效建立信任。</p><div class="todos">{c8_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看「数据不出门」四层交付 →</button></div></section>'''

    c8_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">{esc(num)}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">产出：{esc(out)}</p></article>'
        for num, who, t, body, out in [
            ('环境层', '统一现场环境', '把环境当成第一现场问题', '避免「本地跑得好、客户电脑反复报错」的返工循环，先花时间把每台电脑的网络、权限与运行环境摸清并统一。', '稳定的内网与本地运行环境'),
            ('资产层', '建立文件关联', '理清归属与关系再文档化', '比「把文件塞进知识库」更关键：先梳理每份资料属于哪个客户、产品和项目，建立文件间关系并文档化沉淀。', '可检索的文件关系图谱与规范'),
            ('交付层', '数据留本地', '把开发能力送进客户电脑', '合同、客户资料与产品图不可带走。将 Harness 整理成任务包（框架、原则、规范、Demo）部署到客户本地 Codex：几小时搭框架，本地跑约 40 小时，日志由本地 AI 整理回传。', '数据不出门的本地 Agent 开发机制'),
            ('协同层', '错峰迭代', '远程通道 + 夜间长任务', '解决老板常不在场、员工白天要办公无法调试的难题：通过远程通道后台连接客户侧 AI，不影响正常办公，长任务放晚上跑。', '不打扰一线办公的持续迭代通道'),
        ]
    )
    c8_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>把数据留在企业，把开发能力送进去</h2>
<p class="step-desc">AI 要发挥作用必须接触核心资料，而核心资料恰恰是企业最不愿交出去的——把方法论打包送进客户本地环境，让客户自己的 Agent 按规范跑起来。</p>
<div class="vat-days">{c8_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看阶段成效与资产 →</button></div></section>'''

    c8_res = table(['维度', '落地进展与沉淀资产'], [
        ['破冰实效', '10 分钟定位三角尺产品来源并确认「不规则刻度 = 角度」（老板原估 1–2 天），当场产出矢量图'],
        ['需求释放', '从 1 个低试错成本的小切口，迅速延伸出十几到二十个真实业务新需求'],
        ['技术与工程资产', '可复用的 Harness 任务包（框架 + 原则 + 规范 + Demo）、文件关系图谱、找图/关键词/发文/海报工作流与 Skill、远程通道工具'],
        ['长期目标', '交付「企业自己解决下一批问题的能力」，不再每遇到一个小需求都要重新找外包'],
    ])
    c8_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>阶段成效与沉淀资产</h2>
<p class="step-desc">比单个效率数字更能说明问题的是：企业从「要不要试一下 AI」转变为「公司还有哪些问题可以这样解决」。</p>
{c8_res}
<p class="case-note neutral">口径说明：该项目仍处于第一阶段、交付尚未全部完成，暂不宣称整体效率提升百分比。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-trade-local-agent',
        '外贸企业本地资产整理与能力交付',
        '把外贸企业的散乱资料变成可用资产，数据不出门',
        '不搬走企业核心数据，而是把开发规范和任务包部署到客户本地 Agent。进场先修内网、10 分钟当场解决一个卡壳难题建立信任，再逐步把散落在各电脑里的文件变成可检索的企业资产。',
        '外贸礼品企业如何通过先修基础设施、10 分钟现场破冰与「数据留本地、能力送进去」的本地 Agent 交付模式，把散乱资料转化为可用资产。',
        [('diagnosis', '① 散乱资产与现场破冰'), ('implementation', '② 数据不出门四层交付'), ('outcome', '③ 阶段成效与资产')],
        [c8_p1, c8_p2, c8_p3],
    )

    # Case 09 (from Case 08): Industrial procurement waste reduction & semantic search (anonymized)
    c9_points = ''.join(todo(badge, t, body) for badge, t, body in [
        ('根因链', '从抱怨追到财务损失', '搜索困难 → 重复录入 → 数据污染 → 错误/重复采购 → 库存积压 → 最终报废 → 真实财务损失。错买退不回去，损失藏在报废库存里。'),
        ('业务筛', '四问过滤真实需求', '问题是否真的存在？根因在哪里？AI 能不能解决？解决后能产生多少业务价值？全部通过才进候选。'),
        ('落地筛', '多维打分排四类死坑', '构建前从七八个维度评估，提前排雷：数据不存在、老系统不允许写回、业务不愿系统被碰、一线不相信 AI 输出。'),
        ('定排序', '业务代表投票定优先级', '不靠工程师拍脑袋，把约 15 个功能点交由十几个部门负责人与代表逐项确认并投票排序。'),
    ])
    c9_p1 = f'''<section class="step-body" id="diagnosis" role="tabpanel" aria-labelledby="step-diagnosis" tabindex="0"><h2>不带现成产品进场，从「ERP 不好用」一路追到财务损失</h2>
<p class="step-desc">工业企业将小到手套、螺丝钉，大到卡车、机械臂的海量物料全部放进同一套运行多年的 ERP，围绕它协作的团队约 15 个。访谈几乎所有部门都在抱怨「ERP 不好用」——团队直接坐到业务人员旁边看真实操作，把模糊抱怨收敛为约 15 个功能点，并画出直指财务损失的因果链。</p>
<div class="vat-diff"><h3>问题拆解与两层筛选机制</h3><p>工业物料多名称、多描述、多单位，传统关键词搜索先顶不住；找不到就重录，越录越脏，最终演变为错误采购与库存报废。</p><div class="todos">{c9_points}</div></div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="implementation">下一步：看实施原则与三大避坑 →</button></div></section>'''

    c9_steps = ''.join(
        f'<article class="case-card vat-day"><div class="vat-day-head"><span class="vat-day-num">{esc(num)}</span><span class="vat-day-who">{esc(who)}</span></div><h3>{esc(t)}</h3><p>{esc(body)}</p><p class="vat-output">要点：{esc(out)}</p></article>'
        for num, who, t, body, out in [
            ('原则 1', '历史基线 + 两周快赢', '先做容易见效的场景', '从历史数据建基线，用小规模实验逐步扩围；争取几周甚至两周就让业务看到初步结果，避免拖几个月耗尽客户耐心与信心。', '用早期可见成效换取后续配合'),
            ('原则 2', '允许中途反复', '持续验证三者关系', '做到一半发现问题定义不对就回到问题发现，范围铺得太大就立刻缩回——持续验证问题、方案、业务价值，每一步建立在前一步验证上。', '宁可缩回重校，不盲目推进'),
            ('避坑 1–2', '肯啃脏活 + 会前单聊', '吃透旧流程与化解隐性冲突', '肯花时间理解看似和 AI 无关的 ERP 流程，避免「在错误问题上做得更漂亮」；面对十几个部门的隐性冲突，不只开大会，提前一对一沟通。', '大会定共识，会前解分歧'),
            ('避坑 3', '上线不是结束', '移交后持续盯效果衰减', '项目移交业务部门决定是否采纳后，继续追踪效果还在不在、与启动目标是否偏离及原因——绝不「东西做完、钱到账、人撤走」。', '让业务价值在上线后持续成立'),
        ]
    )
    c9_p2 = f'''<section class="step-body" id="implementation" role="tabpanel" aria-labelledby="step-implementation" tabindex="0" hidden><h2>方案一点都不性感：数据清洗 + 语义检索，胜在实施节奏</h2>
<p class="step-desc">不把采购决策权塞给大模型——先清洗标准化历史数据，再用语义检索把同一物料的不同叫法对上号；最终买不买、买多少仍由业务人员拍板。</p>
<div class="vat-days">{c9_steps}</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="diagnosis">← 上一步</button><button type="button" class="btn btn-b" data-step="outcome">下一步：看验收口径与资产 →</button></div></section>'''

    c9_val = table(['维度', '做法与判定标准'], [
        ['过程指标（仅参考）', '模型准确率、员工主观觉得搜索变快了多少——只作为过程参考，不当最终交付口径'],
        ['业务指标（真验收）', '对比历史基线分阶段验证四件事：重复数据是否减少、数据库清洁度是否提高、错误采购是否下降、采购浪费是否被避免'],
        ['价值确认方式', '价值不能由 FDE 自己宣布，须用严格计算方式得出，并由客户业务人员亲口确认「这笔钱确实省下来了」才算成立'],
        ['沉淀资产', '约 15 个功能点诊断与投票清单、从操作摩擦追到财务报表的因果链模板、历史数据基线与可跨客户复用的 ROI 验证方法论'],
    ])
    c9_p3 = f'''<section class="step-body" id="outcome" role="tabpanel" aria-labelledby="step-outcome" tabindex="0" hidden><h2>验收口径：由业务人员确认「这笔钱确实省下来了」</h2>
<p class="step-desc">AI 落地和 AI 演示最大的区别，在于把「大家都知道有问题、但没人知道值多少钱」变成可发现、可干预、可持续衡量的经营问题。</p>
{c9_val}
<p class="case-note neutral">口径说明：本案未对外披露具体节省金额与库存下降比例，所有价值确认均以客户内部历史基线对比与业务方签认为准。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="implementation">← 上一步</button><span></span></div></section>'''

    fde_page(
        'fde-industrial-procurement',
        '工业企业采购浪费治理与语义检索',
        '从「ERP 不好用」一路追到减少工业采购浪费',
        '不带现成产品进场，坐到业务旁边把「ERP 不好用」追成一条直指库存报废与财务损失的因果链；用数据清洗 + 语义检索治理重复录入，以历史基线、两周快赢与上线后持续追踪保障真实采纳。',
        '工业企业如何通过根因追问、多维场景打分、两周快赢与业务方签认 ROI 的方法，用数据清洗与语义检索减少重复录入和采购浪费。',
        [('diagnosis', '① 根因追问与场景筛选'), ('implementation', '② 实施原则与三大避坑'), ('outcome', '③ 验收口径与资产')],
        [c9_p1, c9_p2, c9_p3],
    )


if __name__ == '__main__':
    email(); quotation(); order(); vat(); fde()
    print('Built 3 synthetic trade case pages, 1 accounting case page, and 9 FDE case pages')

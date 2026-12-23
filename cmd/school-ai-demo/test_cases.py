import json
import subprocess
import unittest
from decimal import Decimal, ROUND_CEILING
from html.parser import HTMLParser
from pathlib import Path

ROOT = Path(__file__).resolve().parent
WEB = ROOT / 'web'
CITATION_WEB = ROOT.parent / 'college' / 'citation-check' / 'web'
COLLEGE_HUB_WEB = ROOT.parent / 'college' / 'college-hub' / 'web'

def fixture(name):
    return json.loads((ROOT / 'cases' / (name+'-demo.json')).read_text())

class Links(HTMLParser):
    def __init__(self):
        super().__init__(); self.links=[]
    def handle_starttag(self, tag, attrs):
        self.links += [v for k,v in attrs if k in ('href','src') and v]

class CasesTest(unittest.TestCase):
    def test_synthetic_and_permissions(self):
        for name in ['customer-email','quotation','order-validation']:
            d=fixture(name)
            self.assertTrue(d['is_synthetic'])
            self.assertFalse(any(d['permissions'].values()))

    def test_quote_math_and_handoff(self):
        q=fixture('quotation'); i=q['internal']; o=fixture('order-validation')
        cost=sum(Decimal(r['unit_cny'])*r['quantity'] for r in i['cost_rows'])
        self.assertEqual(cost,Decimal('18080'))
        unit=(cost/800/Decimal('7.20')/Decimal('.80')).quantize(Decimal('.01'),rounding=ROUND_CEILING)
        self.assertEqual(unit,Decimal('3.93'))
        self.assertEqual(unit*800,Decimal(q['customer_quote']['total_amount']))
        self.assertEqual(q['customer_quote'],o['approved_quote'])
        self.assertEqual(fixture('customer-email')['expected_snapshot']['facts'][0]['value'],q['request']['quantity'])
        for price,margin in [('3.93','20.13'),('3.70','15.17')]:
            revenue=Decimal(price)*800*Decimal('7.20')
            self.assertEqual(((revenue-cost)/revenue*100).quantize(Decimal('.01')),Decimal(margin))

    def test_order_units_and_hold(self):
        d=fixture('order-validation')
        for p in d['documents']:
            self.assertEqual(sum(x['quantity']*x['pcs_per_carton'] for x in p['items']),p['total_pcs'])
            self.assertEqual(sum(Decimal(x['amount_usd']) for x in p['items']),Decimal(p['total_usd']))
        self.assertTrue(d['expected_v0']['arithmetic_valid'])
        self.assertFalse(d['expected_v0']['create_executable_order'])
        self.assertFalse(d['expected_v1_draft']['production_released'])
        self.assertIsNone(d['expected_v1_draft']['production_complete_on'])

    def test_local_assets_and_no_old_links(self):
        for path in [*WEB.rglob('*.html'), CITATION_WEB / 'index.html']:
            p=Links();p.feed(path.read_text())
            for link in p.links:
                self.assertNotIn('/school-ai-demo/',link)
                if link.startswith(('https:','http:','#','data:')) or link == './admin/': continue
                resource = link.split('?')[0].split('#')[0]
                if resource.startswith('/citation-check/'):
                    target = CITATION_WEB / resource.removeprefix('/citation-check/')
                elif resource.startswith('/college/'):
                    target = COLLEGE_HUB_WEB / resource.removeprefix('/college/')
                elif resource.startswith('/ai-demo/'):
                    target = WEB / resource.removeprefix('/ai-demo/')
                else:
                    target = (path.parent / resource).resolve()
                self.assertTrue(target.exists(),str(target))
        for path in WEB.rglob('*.js'):
            self.assertNotIn('/school-ai-demo/api/',path.read_text())

    def test_vat_teaching_example_and_boundaries(self):
        d=fixture('vat-reconciliation')
        self.assertTrue(d['is_synthetic'])
        self.assertFalse(any(d['permissions'].values()))
        ex=d['teaching_example']
        self.assertEqual(ex['sales']['gross_gbp']-ex['sales']['output_vat_gbp'],ex['sales']['net_gbp'])
        self.assertEqual(ex['purchase']['gross_gbp']-ex['purchase']['input_vat_gbp'],ex['purchase']['net_gbp'])
        self.assertEqual(ex['sales']['output_vat_gbp']-ex['purchase']['input_vat_gbp'],ex['payable_gbp'])
        self.assertEqual(ex['return_as_filed_gbp']-ex['payable_gbp'],-ex['difference_gbp'])
        self.assertIn('不是真实客户数据',ex['note'])
        self.assertEqual(len(d['days']),4)
        self.assertEqual([x['day'] for x in d['days']],[1,2,3,4])
        self.assertEqual(d['firm']['headcount'],46)
        self.assertEqual(d['firm']['pilot_days'],4)
        self.assertIn('17',d['days'][0]['body'])
        self.assertIn('youtube.com/watch?v=IXDYEF22CG8',d['source']['url'])
        joined=' '.join(d['boundaries'])
        for phrase in ['不是把整家事务所自动化','50 倍','第三方审计']:
            self.assertIn(phrase,joined)

    def test_vat_page_content_and_links(self):
        page=(WEB/'cases'/'vat-reconciliation'/'index.html').read_text()
        for text in ['£200','£100','£120','£20','46 人','17 类','DAY 4','AI 备稿，会计签字','vat-diff']:
            self.assertIn(text,page)
        # Removed by client request: four notices and the note/tag that carried them.
        for text in ['公开案例 + 教学示例','天试点 · 来源','教学示例，不是真实客户数据','都是为了讲清概念编的','class="context"','vat-demo-tag','三条边界','不是把整家事务所自动化','50 倍','第三方审计','vat-sub','vat-boundary','IXDYEF22CG8']:
            self.assertNotIn(text,page)
        self.assertNotIn('<p class="case-note"></p>',page)
        self.assertIn('href="../../#accounting"',page)
        self.assertNotIn('/school-ai-demo/',page)

    def test_citation_check_page_structure_and_copy(self):
        page = (WEB / 'cases' / 'citation-check' / 'index.html').read_text()
        js = (CITATION_WEB / 'citation.js').read_text()
        self.assertIn('href="/citation-check/"', page)
        workbench = (CITATION_WEB / 'index.html').read_text()
        for text in ['id="srcText"', 'id="file"', 'id="run"', 'id="liveResult"',
                     'src="./brand.svg"', 'id="college-account-bar"', 'href="/ai-demo/cases/citation-check/#boundary"']:
            self.assertIn(text, workbench)
        for text in [
            'href="../../#college"',
            'src="../../logo.svg"',
            'href="../../case-nav.css"',
            'citation.css',
            'citation.js',
            'data-refli="1"',
            'data-refli="6"',
            'data-ref="1"',
            'data-ref="6"',
            'id="workbench"',
            'id="run"',
            '10.1038/nature14539',
            '10.1186/s41239-019-0171-0',
        ]:
            self.assertIn(text, page)
        self.assertNotIn('/school-ai-demo/', page)
        self.assertNotIn('/school-ai-demo/', js)
        for removed in ['claim_suspect', '引述存疑', '真文献假引述']:
            self.assertNotIn(removed, page)
            self.assertNotIn(removed, js)
        for banned in ['学术不端', '作弊', '造假', '实锤', '剽窃']:
            self.assertNotIn(banned, page, f'banned accusation word {banned} in citation-check html')
            self.assertNotIn(banned, js, f'banned accusation word {banned} in citation-check js')

    def test_motion_studio_production_card_and_detail_page(self):
        app_js = (WEB / 'app.js').read_text()
        page = (WEB / 'cases' / 'motion-studio' / 'index.html').read_text()
        self.assertIn("key: 'motion-studio'", app_js)
        self.assertIn("BASE + '/cases/motion-studio/'", app_js)
        self.assertIn('cases/motion-studio/poster.jpg', app_js)
        for text in [
            'href="../../#production"',
            'src="../../logo.svg"',
            'href="../../case-nav.css"',
            'href="https://liangz77.cn/motion-studio/" target="_blank"',
            'workbench.jpg',
            'poster-01.jpg',
            'poster-41.jpg',
            'poster-44.jpg',
            'poster-46.jpg',
            'class="sound-btn"',
            '24 款现成风格',
        ]:
            self.assertIn(text, page)
        for removed in ['试填灵感', '规格与入口']:
            self.assertNotIn(removed, page)
        self.assertNotIn('target="_blank"', page.split('</header>')[0])

    def test_poster_studio_production_card_and_detail_page(self):
        app_js = (WEB / 'app.js').read_text()
        page = (WEB / 'cases' / 'poster-studio' / 'index.html').read_text()
        self.assertTrue((WEB / 'cases' / 'poster-studio' / 'poster.jpg').is_file())
        self.assertIn("key: 'poster-studio'", app_js)
        self.assertIn("BASE + '/cases/poster-studio/'", app_js)
        self.assertIn('cases/poster-studio/poster.jpg', app_js)
        for text in [
            'href="../../#production"',
            'src="../../logo.svg"',
            'href="../../case-nav.css"',
            'href="https://liangz77.cn/poster-studio/" target="_blank"',
            'src="poster.jpg"',
            'tikzposter',
        ]:
            self.assertIn(text, page)
        self.assertNotIn('target="_blank"', page.split('</header>')[0])

    def test_nsfc_radar_college_card_and_detail_page(self):
        app_js = (WEB / 'app.js').read_text()
        page = (WEB / 'cases' / 'nsfc-radar' / 'index.html').read_text()
        self.assertIn("key: 'nsfc-radar'", app_js)
        self.assertIn("BASE + '/cases/nsfc-radar/'", app_js)
        for text in [
            'href="../../#college"',
            'src="../../logo.svg"',
            'href="../../case-nav.css"',
            'src="../../case-nav.js"',
            'href="https://liangz77.cn/nsfc-radar/" target="_blank"',
            '什么人需要',
            '解决什么问题',
            '核心功能',
        ]:
            self.assertIn(text, page)
        self.assertNotIn('target="_blank"', page.split('</header>')[0])

    def test_chujiao_websites_card_and_detail_page(self):
        app_js = (WEB / 'app.js').read_text()
        page = (WEB / 'cases' / 'chujiao' / 'index.html').read_text()
        self.assertTrue((WEB / 'cases' / 'chujiao' / 'poster.jpg').is_file())
        self.assertTrue((WEB / 'cases' / 'chujiao' / 'hero.jpg').is_file())
        self.assertIn("{ key: 'websites', label: '网站' }", app_js)
        self.assertLess(app_js.index("{ key: 'production'"), app_js.index("{ key: 'websites'"))
        self.assertLess(app_js.index("{ key: 'websites'"), app_js.index("{ key: 'tools'"))
        self.assertIn("key: 'chujiao'", app_js)
        self.assertIn("BASE + '/cases/chujiao/'", app_js)
        for text in [
            'href="../../#websites"',
            'src="../../logo.svg"',
            'href="../../case-nav.css"',
            'src="../../case-nav.js"',
            'href="https://liangz77.cn/chujiao/" target="_blank"',
            '网站特点',
            '包含内容',
        ]:
            self.assertIn(text, page)
        self.assertNotIn('托管在海外节点', page)
        self.assertNotIn('target="_blank"', page.split('</header>')[0])

    def test_category_title_links(self):
        html = (WEB / 'index.html').read_text()
        app_js = (WEB / 'app.js').read_text()
        self.assertIn('id="categoryLink"', html)
        self.assertIn("school: { href: 'https://liangz77.cn/teacher-studio/', label: '教师工作台 ↗' }", app_js)
        self.assertIn("college: { href: 'https://liangz77.cn/college/', label: '科研中心 ↗' }", app_js)

    def test_fde_pages_content_and_anonymization(self):
        p0a = (WEB / 'cases' / 'auto-video-editing' / 'index.html').read_text()
        p0b = (WEB / 'cases' / 'ai-team-transformation' / 'index.html').read_text()
        p1 = (WEB / 'cases' / 'manufacturing-training' / 'index.html').read_text()
        p2 = (WEB / 'cases' / 'dmv-automation' / 'index.html').read_text()
        p3 = (WEB / 'cases' / 'litigation-workflow' / 'index.html').read_text()
        p4 = (WEB / 'cases' / 'influencer-pipeline' / 'index.html').read_text()
        p5 = (WEB / 'cases' / 'logistics-loading' / 'index.html').read_text()
        p6 = (WEB / 'cases' / 'spec-coding' / 'index.html').read_text()
        p7 = (WEB / 'cases' / 'ecommerce-inventory-ads' / 'index.html').read_text()
        p8 = (WEB / 'cases' / 'trade-local-agent' / 'index.html').read_text()
        p9 = (WEB / 'cases' / 'industrial-procurement' / 'index.html').read_text()
        pm1 = (WEB / 'cases' / 'procurement-quote-compare' / 'index.html').read_text()
        pm2 = (WEB / 'cases' / 'order-po-reconciliation' / 'index.html').read_text()
        pm3 = (WEB / 'cases' / 'manufacturing-smart-quoting' / 'index.html').read_text()
        pm4 = (WEB / 'cases' / 'contract-collection-radar' / 'index.html').read_text()
        for text in ['停下来的点', '去问别人的点', '重复出现的点', '老师傅才做得对的点', '95%', '80%', 'href="../../#fde"']:
            self.assertIn(text, p1)
        for text in ['车管所', '网办', 'OCR', 'RPA', '看、读、判、填、搬', '15 分钟', '3–5 分钟', '1100 件', '98%', 'href="../../#fde"']:
            self.assertIn(text, p2)
        for text in ['非结构化材料', '要件事实', '持续维护', '先建案、再交互', '70%', '14 名被告', 'href="../../#fde"']:
            self.assertIn(text, p3)
        for text in ['标准四问', '链路五问', '分工红线', '利他', '数据合规前置', '反替代话术', '18 天', 'href="../../#fde"']:
            self.assertIn(text, p4)
        for text in ['截面法', '装车指导图', '98 方', '99 方', '8500 元', 'href="../../#fde"']:
            self.assertIn(text, p5)
        for text in ['Spec Coding', '调研失真', '暴露不确定性', '由轻到重', '1/3', 'href="../../#fde"']:
            self.assertIn(text, p6)
        for text in ['录屏', 'Supabase', '1 小时以内', '库存—广告联动', '效果基线', 'href="../../#fde"']:
            self.assertIn(text, p7)
        for text in ['数据不出门', 'Harness', '三角尺', '10 分钟', '夜间长任务', 'href="../../#fde"']:
            self.assertIn(text, p8)
        for text in ['ERP 不好用', '语义检索', '两周', '允许中途反复', '提前一对一沟通', '这笔钱确实省下来了', 'href="../../#fde"']:
            self.assertIn(text, p9)
        for text in ['高光点', '钩子点', '1 毛 3', '2 分钱', '按需租用', 'href="../../#fde"']:
            self.assertIn(text, p0a)
        for text in ['无限开火权', '用户故事', '自动化测试', 'AI 开发技巧', 'href="../../#fde"']:
            self.assertIn(text, p0b)
        for text in ['到厂成本', '确定性代码', '缺项预警', '不接老 ERP', 'href="../../#fde"']:
            self.assertIn(text, pm1)
        for text in ['采购单', '料号映射', '改单差异', '逐行标红', 'href="../../#fde"']:
            self.assertIn(text, pm2)
        for text in ['公式核价', '相似旧单', '内部底价', '纯图纸全自动', 'href="../../#fde"']:
            self.assertIn(text, pm3)
        for text in ['质保金', '验收款', '四态分离', '补充协议', 'href="../../#fde"']:
            self.assertIn(text, pm4)
        for p in (p0a, p0b, p1, p2, p3, p4, p5, p6, p7, p8, p9, pm1, pm2, pm3, pm4):
            for tab in ['客户简介', '客户诉求', '交付物', '产出成果', '工作流程', '经验教训']:
                self.assertIn(tab, p)
            for clutter in ['<span class="case-label">', '<small>', 'class="step-desc"', 'class="fde-metric-sub"', 'class="fde-stage-out"', 'class="fde-card-tag"', 'class="fde-deliv-no"', 'class="fde-quote-label"', 'class="case-note']:
                self.assertNotIn(clutter, p, f'unexpected small-text clutter {clutter}')
        expected_titles = {
            'auto-video-editing': '广告视频自动剪辑',
            'ai-team-transformation': 'AI 研发协作改造',
            'manufacturing-training': '制造业新人培训',
            'procurement-quote-compare': '制造业采购比价',
            'order-po-reconciliation': '制造业订单核对',
            'manufacturing-smart-quoting': '制造业快速报价',
            'contract-collection-radar': '制造业合同回款',
            'dmv-automation': '车管所材料审核',
            'litigation-workflow': '诉讼案件工作台',
            'influencer-pipeline': '跨境达人营销',
            'logistics-loading': '跨境物流装车',
            'spec-coding': '研发 Spec 协作转型',
            'ecommerce-inventory-ads': '跨境库存补货联动',
            'trade-local-agent': '外贸本地资料整理',
            'industrial-procurement': '工业采购浪费治理',
        }
        app_js = (WEB / 'app.js').read_text()
        for slug, title in expected_titles.items():
            html = (WEB / 'cases' / slug / 'index.html').read_text()
            self.assertIn(f'<h1>{title}</h1>', html)
            self.assertIn(f"'{title}'", app_js)
        self.assertNotIn('半年', p2, 'should not mention 半年 in case 02')
        forbidden = ['蔡洁如', 'NovasNexus', '德国', '斯图加特', '陈景钗', '元贞', '温州', '浙江', '快递', '程子洋', '法索', '北大法宝', '威科先行', '孙斌', 'KevinSun', '117AI', '刘春生', '图南', '黑河', '俄罗斯', '俄方', '中俄', '吕昭波', 'MumuLab', '阿里', '张新卓', 'Pathwyze', '拓径', '杭州', '东南亚', '张晨曦', 'Nature', '通向智流', '马诺', 'Datawhale', '某地', '***']
        mfg_forbidden = ['Outokumpu', 'Metalshub', '福斯', 'FUCHS', 'Esker', 'SAP', '宁波东力', 'Hillside', 'Paperless', '特变电工', '纷享销客', '尼得科', 'Nidec', 'HighRadius', 'TCL', '达能', 'Danone', '卫龙', '甄云', 'Tacto', 'SourceDay', 'Motul', '芬兰', '英国', '美国', '法国', '澳新', '北美']
        for word in forbidden:
            self.assertNotIn(word, p1, f'leaked {word} in case 01')
            self.assertNotIn(word, p2, f'leaked {word} in case 02')
            self.assertNotIn(word, p3, f'leaked {word} in case 03')
            self.assertNotIn(word, p4, f'leaked {word} in case 04')
            self.assertNotIn(word, p5, f'leaked {word} in case 05')
            self.assertNotIn(word, p6, f'leaked {word} in case 06')
            self.assertNotIn(word, p7, f'leaked {word} in case 07')
            self.assertNotIn(word, p8, f'leaked {word} in case 08')
            self.assertNotIn(word, p9, f'leaked {word} in case 09')
        for idx, pm in enumerate((pm1, pm2, pm3, pm4), 1):
            for word in forbidden + mfg_forbidden:
                self.assertNotIn(word, pm, f'leaked {word} in mfg case 0{idx}')

    def test_generated_pages_current(self):
        pages = [
            WEB / 'cases' / 'customer-email' / 'index.html',
            WEB / 'cases' / 'quotation' / 'index.html',
            WEB / 'cases' / 'order-validation' / 'index.html',
            WEB / 'cases' / 'vat-reconciliation' / 'index.html',
            WEB / 'cases' / 'auto-video-editing' / 'index.html',
            WEB / 'cases' / 'ai-team-transformation' / 'index.html',
            WEB / 'cases' / 'manufacturing-training' / 'index.html',
            WEB / 'cases' / 'procurement-quote-compare' / 'index.html',
            WEB / 'cases' / 'order-po-reconciliation' / 'index.html',
            WEB / 'cases' / 'manufacturing-smart-quoting' / 'index.html',
            WEB / 'cases' / 'contract-collection-radar' / 'index.html',
            WEB / 'cases' / 'dmv-automation' / 'index.html',
            WEB / 'cases' / 'litigation-workflow' / 'index.html',
            WEB / 'cases' / 'influencer-pipeline' / 'index.html',
            WEB / 'cases' / 'logistics-loading' / 'index.html',
            WEB / 'cases' / 'spec-coding' / 'index.html',
            WEB / 'cases' / 'ecommerce-inventory-ads' / 'index.html',
            WEB / 'cases' / 'trade-local-agent' / 'index.html',
            WEB / 'cases' / 'industrial-procurement' / 'index.html',
        ]
        before=[p.read_bytes() for p in pages]
        subprocess.run(['python3','-B',str(ROOT/'build_cases.py')],check=True,capture_output=True)
        self.assertEqual(before,[p.read_bytes() for p in pages])
        for p in pages:
            if p.parent.name in ('customer-email', 'quotation', 'order-validation'):
                self.assertIn('人工编写预置',p.read_text())

if __name__ == '__main__': unittest.main()

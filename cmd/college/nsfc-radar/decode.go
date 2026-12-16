package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// DepartmentMeta 描述国自然 9 大科学部的基础信息与 2026 资助标准。
type DepartmentMeta struct {
	Code             string   `json:"code"`
	DigitPrefix      string   `json:"digitPrefix"`
	Name             string   `json:"name"`
	ShortName        string   `json:"shortName"`
	GeneralAmountWan float64  `json:"generalAmountWan"`
	YouthAmountWan   float64  `json:"youthAmountWan"`
	RegionAmountWan  float64  `json:"regionAmountWan"`
	KeyAmountRange   string   `json:"keyAmountRange"`
	SampleCodes      []string `json:"sampleCodes"`
	PolicyNote2026   string   `json:"policyNote2026"`
}

var AllDepartments = []DepartmentMeta{
	{
		Code: "A", DigitPrefix: "1", Name: "数理科学部", ShortName: "数理 A",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"A01 数学", "A02 力学", "A03 天文学", "A04 物理学I", "A05 物理学II", "A06 数理交叉"},
		PolicyNote2026: "强化基础数学、关联量子物质、引力波与流体力学原创探索；青年C类全口径包干制30万。",
	},
	{
		Code: "B", DigitPrefix: "2", Name: "化学科学部", ShortName: "化学 B",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"B01 合成化学", "B02 催化与表界面", "B03 化学理论与机制", "B04 化学测量学", "B05 材料化学", "B06 环境化学", "B07 化学生物学", "B08 化学工程"},
		PolicyNote2026: "聚焦碳中和精准催化、AI辅助分子合成、电池电解液表界面机制与绿色化工过程。",
	},
	{
		Code: "C", DigitPrefix: "3", Name: "生命科学部", ShortName: "生命 C",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"C01 微生物学", "C02 植物学", "C04 细胞生物学", "C05 生物物理与生化", "C06 遗传学与生物信息", "C08 免疫学", "C09 神经科学", "C13 农学基础"},
		PolicyNote2026: "重点倾斜生命过程分子语言AI解析、合成生物学、基因编辑与粮食安全种质创新。",
	},
	{
		Code: "D", DigitPrefix: "4", Name: "地球科学部", ShortName: "地球 D",
		GeneralAmountWan: 52, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "240~300万",
		SampleCodes:    []string{"D01 地理科学", "D02 地质学", "D03 地球化学", "D04 地球物理学", "D05 大气科学", "D06 海洋科学", "D07 环境地球科学"},
		PolicyNote2026: "围绕极地冰架遥感、深海深地碳封存、极端气候机理及行星月球探测重点布局。",
	},
	{
		Code: "E", DigitPrefix: "5", Name: "工程与材料科学部", ShortName: "工材 E",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"E01 金属材料", "E02 无机非金属", "E03 有机高分子", "E05 机械设计与制造", "E06 工程热物理与能源", "E07 电气科学与工程", "E08 建筑与土木", "E09 水利与海洋工程"},
		PolicyNote2026: "储能电池宽温域电解质、空间微重力制造、高端装备智能运维与新型相变储热热度居前。",
	},
	{
		Code: "F", DigitPrefix: "6", Name: "信息科学部", ShortName: "信息 F",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"F01 电子学与信息系统", "F02 计算机科学", "F03 自动化", "F04 半导体科学与信息器件", "F05 光学和光电子学", "F06 人工智能", "F07 交叉信息科学"},
		PolicyNote2026: "大模型智能体协同与安全、多模态可信推理、具身智能导航、存算一体与密态数据库为立项高地。",
	},
	{
		Code: "G", DigitPrefix: "7", Name: "管理科学部", ShortName: "管理 G",
		GeneralAmountWan: 42, YouthAmountWan: 30, RegionAmountWan: 27, KeyAmountRange: "180~230万",
		SampleCodes:    []string{"G01 管理科学与工程", "G02 工商管理", "G03 经济科学", "G04 宏观管理与政策"},
		PolicyNote2026: "面上标准约40~43万（低于理工医50万）；生成式AI治理、供应链韧性、双碳转型与银发医疗资源配置最受青睐。",
	},
	{
		Code: "H", DigitPrefix: "8", Name: "医学科学部", ShortName: "医学 H",
		GeneralAmountWan: 50, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "230~300万",
		SampleCodes:    []string{"H01 呼吸系统", "H02 循环系统", "H03 消化系统", "H09 神经系统", "H11 免疫相关疾病", "H18 肿瘤学", "H27 影像医学", "H28 生物医学工程", "H34 中药学", "H35 药理学"},
		PolicyNote2026: "微生态AI因果解析、肿瘤免疫微环境重编程、代谢稳态与细胞死亡新机制、急危重症AI预警是核心赛道。",
	},
	{
		Code: "T", DigitPrefix: "T/9/U", Name: "交叉科学部及联合专项", ShortName: "交叉 T",
		GeneralAmountWan: 55, YouthAmountWan: 30, RegionAmountWan: 32, KeyAmountRange: "250~1000万",
		SampleCodes:    []string{"T01 物质科学交叉", "T02 智能科学与智造交叉", "T03 生命与健康交叉", "T04 融合科学", "T05 科学工具(2026新增)"},
		PolicyNote2026: "2026年新增青年科学基金(C类)受理及 T05 科学工具代码，密集发布脑机接口大模型、低空经济等高额专项。",
	},
}

var deptByCode = func() map[string]DepartmentMeta {
	m := make(map[string]DepartmentMeta, len(AllDepartments))
	for _, d := range AllDepartments {
		m[d.Code] = d
	}
	return m
}()

// GrantSegment 表示 8 位批准号某一段的编码释义。
type GrantSegment struct {
	Position string `json:"position"`
	Raw      string `json:"raw"`
	Label    string `json:"label"`
	Detail   string `json:"detail"`
}

// DecodedGrant 表示对 8 位国自然项目批准号的完整结构化破译结果。
type DecodedGrant struct {
	GrantID          string         `json:"grantId"`
	Valid            bool           `json:"valid"`
	ErrorMessage     string         `json:"errorMessage,omitempty"`
	DeptCode         string         `json:"deptCode"`
	DeptName         string         `json:"deptName"`
	ApprovalYear     int            `json:"approvalYear"`
	ExecutionPeriod  string         `json:"executionPeriod"`
	Category         string         `json:"category"`
	EstimatedWan     float64        `json:"estimatedWan"`
	FundingBenchmark string         `json:"fundingBenchmark"`
	FundingMode      string         `json:"fundingMode"`
	Segments         []GrantSegment `json:"segments"`
}

var grantIDRegex = regexp.MustCompile(`(?i)^([1-9UTWJL])(\d{2})([0-9A-Z])([0-9A-Z]{4,5})$`)

// DecodeGrantID 严格按国自然 8 位批准号编码规则破译每一段含义。
func DecodeGrantID(raw string) DecodedGrant {
	clean := strings.ToUpper(strings.TrimSpace(raw))
	clean = strings.TrimPrefix(clean, "NSFC")
	clean = strings.TrimPrefix(clean, "NO.")
	clean = strings.TrimSpace(clean)

	m := grantIDRegex.FindStringSubmatch(clean)
	if m == nil {
		return DecodedGrant{
			GrantID:      clean,
			Valid:        false,
			ErrorMessage: "请输入标准 8 位国自然项目批准号（例如：62601001、82660089、72673058、U26A2001）",
		}
	}

	p1, yrStr, p4, serial := m[1], m[2], m[3], m[4]
	yrTwo, _ := strconv.Atoi(yrStr)
	year := 2000 + yrTwo
	if yrTwo >= 86 {
		year = 1900 + yrTwo
	}

	deptMap := map[string][2]string{
		"1": {"A", "数理科学部"},
		"2": {"B", "化学科学部"},
		"3": {"C", "生命科学部"},
		"4": {"D", "地球科学部"},
		"5": {"E", "工程与材料科学部"},
		"6": {"F", "信息科学部"},
		"7": {"G", "管理科学部"},
		"8": {"H", "医学科学部"},
		"9": {"T", "重大研究计划（跨学部交叉）"},
		"U": {"T", "联合基金（区域/企业/行业联合）"},
		"T": {"T", "交叉科学部"},
		"W": {"T", "外国学者及国际合作基金"},
		"J": {"T", "国家基础科学人才培养基金"},
		"L": {"T", "委主任/应急管理专项"},
	}
	deptInfo, ok := deptMap[p1]
	if !ok {
		deptInfo = [2]string{"T", "专项/交叉科学部"}
	}
	deptCode, deptName := deptInfo[0], deptInfo[1]

	catName := "常规/专项资助项目"
	estWan := 50.0
	bench := "约 50 万元（直接费用均值）"
	mode := "预算制"
	durYears := 4

	switch {
	case p1 == "U":
		switch p4 {
		case "A":
			catName, estWan, bench, durYears = "联合基金 · 重点支持项目", 260, "直接费用约 250~260 万元/项", 4
		case "B":
			catName, estWan, bench, durYears = "联合基金 · 集成项目", 1000, "直接费用约 800~1000 万元/项", 4
		default:
			catName, estWan, bench, durYears = "联合基金 · 培育/专项项目", 70, "直接费用约 60~80 万元/项", 3
		}
	case p4 == "0":
		catName = "青年科学基金项目（C类，原青年基金）"
		estWan = 30
		bench = "固定 30 万元/项（全学部统一标准）"
		mode = "经费包干制（免编预算明细）"
		durYears = 3
	case p4 == "7":
		catName = "面上项目"
		durYears = 4
		if p1 == "7" {
			estWan = 42
			bench = "约 40~43 万元/项（管理科学部标准）"
		} else {
			estWan = 50
			bench = "约 50 万元/项（理工农医标准区间 48~55 万）"
		}
	case p4 == "6":
		catName = "地区科学基金项目"
		durYears = 4
		if p1 == "7" {
			estWan = 27
			bench = "约 27 万元/项（管理科学部地区标准）"
		} else {
			estWan = 32
			bench = "约 32 万元/项（理工农医地区标准）"
		}
	case p4 == "3":
		catName = "重点项目"
		estWan = 250
		bench = "约 230~300 万元/项"
		durYears = 5
	case p4 == "2":
		catName = "青年科学基金项目（A/B类，原杰青/优青）或科学部专项"
		estWan = 200
		bench = "青B 200 万元 / 青A 400 万元（包干制）"
		mode = "人才类经费包干制"
		durYears = 3
	case p4 == "1":
		catName = "重点国际（地区）合作研究项目"
		estWan = 220
		bench = "约 200~250 万元/项"
		durYears = 5
	case p4 == "8":
		catName = "原创探索计划 / 专项项目"
		estWan = 200
		bench = "约 100~300 万元/项（按指南核定）"
		durYears = 3
	case p4 == "9":
		catName = "重大项目"
		estWan = 1200
		bench = "约 1000~1500 万元/项"
		durYears = 5
	case p4 == "4" || p4 == "5":
		catName = "重大科研仪器 / 基础科学中心 / 学部主任专项"
		estWan = 150
		bench = "专项 50~100 万 / 重大仪器 500 万+"
		durYears = 4
	}

	execPeriod := strconv.Itoa(year+1) + ".01 — " + strconv.Itoa(year+durYears) + ".12"

	segments := []GrantSegment{
		{
			Position: "第 1 位",
			Raw:      p1,
			Label:    deptName + " (" + deptCode + ")",
			Detail:   "标识受理与资助该项目的科学部或联合基金通道",
		},
		{
			Position: "第 2–3 位",
			Raw:      yrStr,
			Label:    strconv.Itoa(year) + " 年度获批",
			Detail:   "项目于 " + strconv.Itoa(year) + " 年正式评审获批，常规执行期 " + execPeriod,
		},
		{
			Position: "第 4 位",
			Raw:      p4,
			Label:    catName,
			Detail:   bench + " · " + mode,
		},
		{
			Position: "第 5–8 位",
			Raw:      serial,
			Label:    "学科处代码 " + serial[:1] + " · 立项序号 " + serial[1:],
			Detail:   "第 5 位通常对应学部下设科学处/分支，后 3 位为当年该类别立项流水号",
		},
	}

	return DecodedGrant{
		GrantID:          clean,
		Valid:            true,
		DeptCode:         deptCode,
		DeptName:         deptName,
		ApprovalYear:     year,
		ExecutionPeriod:  execPeriod,
		Category:         catName,
		EstimatedWan:     estWan,
		FundingBenchmark: bench,
		FundingMode:      mode,
		Segments:         segments,
	}
}

// bilingualSynonyms 实现全学科中英文学术概念双向扩展，确保搜中文词同时精准穿透数万条英文 SCI 论文基金号记录。
var bilingualSynonyms = [][2][]string{
	{{"大模型", "大语言模型", "语言模型", "基础模型"}, {"llm", "llms", "large language model", "foundation model", "lmm", "lmms", "gpt", "transformer"}},
	{{"智能体", "多智能体"}, {"agent", "agents", "agentic", "multi-agent"}},
	{{"多模态", "跨模态"}, {"multimodal", "multi-modal", "cross-modal", "vision-language", "vlm", "audio-visual"}},
	{{"脑机接口", "类脑", "脑电", "神经解码"}, {"brain-computer", "bci", "eeg", "neural decoding", "brain-inspired", "spiking neural", "snn"}},
	{{"具身智能", "机器人", "无人机", "低空"}, {"embodied", "robot", "robotics", "uav", "drone", "low-altitude", "aerial vehicle", "autonomous driving"}},
	{{"自动驾驶", "智能车", "车联网"}, {"autonomous driving", "autonomous vehicle", "connected vehicle", "vehicular", "v2x"}},
	{{"隐私", "密码", "区块链", "智能合约", "漏洞", "网络安全"}, {"privacy", "federated", "encryption", "cryptograph", "blockchain", "smart contract", "vulnerability", "cybersecurity", "attack"}},
	{{"芯片", "存内计算", "半导体", "集成电路", "忆阻器"}, {"fpga", "in-memory", "semiconductor", "cmos", "memristor", "chip", "hardware", "gpu", "transistor", "photonic"}},
	{{"通信", "毫米波", "太赫兹", "通感一体"}, {"6g", "5g", "mimo", "millimeter-wave", "mmwave", "terahertz", "isac", "wireless", "ris", "reconfigurable intelligent"}},
	{{"图像", "计算机视觉", "三维重建", "点云", "遥感图像"}, {"image", "visual", "segmentation", "detection", "3d", "point cloud", "gaussian splatting", "nerf", "super-resolution"}},
	{{"知识图谱", "推荐系统", "信息检索", "图神经网络"}, {"knowledge graph", "recommender", "recommendation", "retrieval", "rag", "graph neural", "gnn"}},
	{{"钠离子", "锂电池", "固态电池", "电解液", "电解质", "储能", "电池"}, {"sodium-ion", "lithium", "battery", "batteries", "electrolyte", "cathode", "anode", "energy storage", "solid-state", "zinc-ion"}},
	{{"钙钛矿", "光伏", "太阳能", "氢能"}, {"perovskite", "photovoltaic", "solar cell", "hydrogen", "fuel cell", "water splitting"}},
	{{"催化", "光催化", "电催化", "单原子"}, {"catalysis", "catalyst", "photocatalytic", "electrocatalytic", "hydrogenation", "single-atom", "co2 reduction"}},
	{{"高分子", "水凝胶", "金属有机框架", "共价有机框架", "纳米材料"}, {"polymer", "hydrogel", "mof", "mofs", "cof", "nanoparticle", "nanocomposite", "supramolecular"}},
	{{"合金", "高熵合金", "增材制造", "3D打印", "腐蚀", "摩擦"}, {"alloy", "high-entropy", "additive manufacturing", "laser powder", "corrosion", "friction", "wear", "fatigue", "welding"}},
	{{"相变", "传热", "流体", "湍流", "燃烧"}, {"phase change", "heat transfer", "thermal", "fluid", "turbulence", "turbulent", "boiling", "combustion", "navier-stokes"}},
	{{"土木", "混凝土", "地震", "岩土", "隧道", "桥梁"}, {"concrete", "cement", "seismic", "earthquake", "geotechnical", "rock", "tunnel", "bridge", "structural"}},
	{{"电网", "电力系统", "新能源", "微电网"}, {"power grid", "power system", "microgrid", "wind power", "renewable energy", "converter", "inverter"}},
	{{"量子", "超导", "自旋", "拓扑", "引力波"}, {"quantum", "superconduct", "topological", "spin", "qubit", "altermagnet", "gravitational wave", "entanglement"}},
	{{"微分方程", "流形", "代数", "随机过程"}, {"differential equation", "pde", "spde", "manifold", "algebra", "stochastic", "ergodicity", "zeta"}},
	{{"肿瘤", "癌症", "肝癌", "肺癌", "乳腺癌", "结肠癌", "免疫治疗", "免疫微环境"}, {"tumor", "tumour", "cancer", "carcinoma", "hepatocellular", "colorectal", "glioma", "immunotherapy", "microenvironment", "oncology", "metastasis"}},
	{{"铁死亡", "铜死亡", "细胞焦亡", "自噬", "泛素化", "凋亡"}, {"ferroptosis", "cuproptosis", "pyroptosis", "autophagy", "ubiquitin", "apoptosis", "senescence"}},
	{{"微生态", "肠道菌群", "微生物", "真菌", "病毒"}, {"microbiome", "microbiota", "gut", "microbial", "bacteria", "fungal", "virus", "antiviral"}},
	{{"单细胞"}, {"single-cell", "single cell", "scrna-seq", "scrnaseq"}},
	{{"空间多组学"}, {"spatial multi-omics", "spatial multiomics", "spatial multi-omic", "spatial multiomic"}},
	{{"空间转录组"}, {"spatial transcriptom"}},
	{{"基因"}, {"gene", "genomic"}},
	{{"转录"}, {"transcription"}},
	{{"表观遗传"}, {"epigenetic"}},
	{{"蛋白质"}, {"protein"}},
	{{"阿尔茨海默", "帕金森", "脑卒中", "抑郁", "神经退行", "认知"}, {"alzheimer", "parkinson", "stroke", "ischemic", "depression", "neurodegenerat", "cognitive", "hippocamp", "microglia"}},
	{{"心血管", "心肌", "动脉粥样硬化", "高血压", "纤维化", "糖尿病", "脂肪肝"}, {"cardiovascular", "myocardial", "cardiac", "atherosclerosis", "fibrosis", "diabetes", "diabetic", "liver", "masld", "nafld", "obesity"}},
	{{"中药", "天然产物", "纳米递送", "外泌体", "类器官"}, {"traditional chinese medicine", "herbal", "natural product", "flavonoid", "drug delivery", "nanomedicine", "exosome", "vesicle", "organoid"}},
	{{"作物", "水稻", "小麦", "玉米", "大豆", "植物", "育种"}, {"crop", "rice", "wheat", "maize", "soybean", "arabidopsis", "plant", "breeding", "drought", "photosynthesis"}},
	{{"遥感", "海冰", "冰架", "反演", "月球", "行星"}, {"remote sensing", "lidar", "sar", "hyperspectral", "arctic", "antarctic", "glacier", "lunar", "mars", "satellite", "inversion"}},
	{{"海洋", "大气", "台风", "季风", "碳汇", "污染", "微塑料"}, {"ocean", "marine", "atmospheric", "typhoon", "monsoon", "carbon sink", "pollution", "wastewater", "microplastic", "pm2.5", "ozone"}},
	{{"供应链", "金融", "数字经济", "碳减排", "双碳", "气候政策", "治理"}, {"supply chain", "finance", "financial", "fintech", "digital economy", "carbon", "climate policy", "esg", "governance", "platform"}},
	{{"因果推断", "面板数据", "鲁棒优化", "计量经济", "博弈"}, {"causal", "panel data", "robust", "econometric", "game theory", "pricing", "scheduling", "operations"}},
}

// ExpandQueryTerms 将单个检索词扩展为中英文同义词集合（OR 组），多词之间保持 AND 逻辑。
func ExpandQueryTerms(q string) [][]string {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	tokens := strings.Fields(q)
	var groups [][]string
	for _, tok := range tokens {
		low := strings.ToLower(tok)
		set := map[string]bool{low: true}
		for _, pair := range bilingualSynonyms {
			matched := false
			for _, zh := range pair[0] {
				if zh == "转录" && strings.Contains(low, "空间转录组") {
					continue // A spatial assay should not match every transcription paper.
				}
				if strings.Contains(low, strings.ToLower(zh)) || strings.Contains(strings.ToLower(zh), low) && len([]rune(low)) >= 2 {
					matched = true
					break
				}
			}
			if !matched {
				for _, en := range pair[1] {
					if low == en || (len(low) >= 4 && strings.Contains(en, low)) {
						matched = true
						break
					}
				}
			}
			if matched {
				for _, zh := range pair[0] {
					set[strings.ToLower(zh)] = true
				}
				for _, en := range pair[1] {
					set[en] = true
				}
			}
		}
		var g []string
		for k := range set {
			g = append(g, k)
		}
		sort.Strings(g)
		groups = append(groups, g)
	}
	return groups
}

// InferDepartmentFromText 按严格优先级（显式科学部名称 > 学科特征词）推断科学部代码 A~H, T。
func InferDepartmentFromText(title, institution, rawCode string) string {
	rc := strings.ToUpper(strings.TrimSpace(rawCode))
	if len(rc) > 0 {
		switch rc[0] {
		case 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'T':
			return string(rc[0])
		}
	}
	explicit := [][2]string{
		{"数理科学部", "A"}, {"化学科学部", "B"}, {"生命科学部", "C"}, {"地球科学部", "D"},
		{"工程与材料科学部", "E"}, {"信息科学部", "F"}, {"管理科学部", "G"}, {"医学科学部", "H"}, {"交叉科学部", "T"},
	}
	combined := title + " " + institution
	for _, kv := range explicit {
		if strings.Contains(combined, kv[0]) {
			return kv[1]
		}
	}
	rules := [][2]string{
		{"脑机接口", "T"}, {"低空经济", "T"}, {"类脑", "T"}, {"科学工具", "T"},
		{"肿瘤", "H"}, {"临床", "H"}, {"医院", "H"}, {"医学院", "H"}, {"药学", "H"}, {"脑卒中", "H"}, {"阿尔茨海默", "H"}, {"结肠炎", "H"}, {"动脉", "H"}, {"心肌", "H"}, {"肝癌", "H"},
		{"经济", "G"}, {"管理", "G"}, {"金融", "G"}, {"财大", "G"}, {"财经", "G"}, {"供应链", "G"}, {"公共事务", "G"}, {"国发院", "G"}, {"养老", "G"}, {"个税", "G"},
		{"大模型", "F"}, {"智能体", "F"}, {"计算机", "F"}, {"信息", "F"}, {"多模态", "F"}, {"数据库", "F"}, {"智能合约", "F"}, {"视觉", "F"}, {"通信", "F"}, {"毫米波", "F"}, {"GPU", "F"},
		{"电池", "E"}, {"合金", "E"}, {"相变", "E"}, {"材料", "E"}, {"机械", "E"}, {"土木", "E"}, {"纤维", "E"}, {"热输运", "E"}, {"植入体", "E"}, {"微重力", "E"},
		{"遥感", "D"}, {"海冰", "D"}, {"冰架", "D"}, {"月球", "D"}, {"大气", "D"}, {"海洋", "D"}, {"地理", "D"}, {"测绘", "D"},
		{"基因", "C"}, {"染色质", "C"}, {"蛋白", "C"}, {"微生物", "C"}, {"植物", "C"}, {"农生", "C"}, {"生命", "C"}, {"真菌", "C"}, {"黄曲霉", "C"},
		{"催化", "B"}, {"合成", "B"}, {"化工", "B"}, {"环氧树脂", "B"}, {"糠醛", "B"}, {"分子工程", "B"}, {"量子磁体", "B"},
		{"方程", "A"}, {"流形", "A"}, {"量子", "A"}, {"引力波", "A"}, {"中微子", "A"}, {"数学", "A"}, {"物理", "A"}, {"力学", "A"}, {"统计学院", "A"},
	}
	for _, kv := range rules {
		if strings.Contains(combined, kv[0]) {
			return kv[1]
		}
	}
	return "T"
}

// A title pattern describes literal phrasing, never an inferred method or pathway.
type TitlePatternStat struct {
	Pattern string   `json:"pattern"`
	Count   int      `json:"count"`
	Example string   `json:"example"`
	Parts   []string `json:"parts"`
	Source  string   `json:"source"`
	Prompt  string   `json:"prompt"`
}

type titleSample struct {
	title, source string
}

type titleRule struct {
	pattern, prompt string
	re              *regexp.Regexp
}

// Each ellipsis must match actual text. Use the same template to match and
// display the title so the example can always be reconstructed exactly.
func newTitleRule(pattern, prompt string) titleRule {
	expr := strings.ReplaceAll(regexp.QuoteMeta(pattern), "…", "(.+?)")
	return titleRule{pattern, prompt, regexp.MustCompile("^" + expr + "$")}
}

var titleRules = []titleRule{
	newTitleRule("…调控…的…机制研究", "谁调控什么？题目把机制问题限定在哪个方面？"),
	newTitleRule("…调控…的机制研究", "题目明确了调控方和被调控的过程吗？"),
	newTitleRule("…介导…的机制研究", "谁介导了哪个过程？"),
	newTitleRule("基于…的…研究", "前半句给出什么依据？后半句提出什么研究问题？"),
	newTitleRule("面向…的…研究", "前半句限定什么场景？后半句要解决什么问题？"),
	newTitleRule("…对…的影响", "影响因素和受影响的对象分别是什么？"),
	newTitleRule("…对…的影响及其机制研究", "题目如何从影响关系进一步提出机制问题？"),
	newTitleRule("…的…机制研究", "题目在哪个对象或过程中追问机制？"),
	newTitleRule("…的…方法研究", "方法针对的具体问题是什么？"),
	newTitleRule("基于…的…新方法", "题目说清楚新方法的依据和用途了吗？"),
	newTitleRule("基于…的…解析", "利用什么依据，解析哪个问题？"),
	newTitleRule("…基因组学", "这是按研究对象命名的题目，未必说明具体方法。"),
}

func analyzeTitlePatterns(titles []titleSample) ([]TitlePatternStat, int) {
	seen := make(map[string]bool)
	stats := make([]TitlePatternStat, len(titleRules))
	for _, sample := range titles {
		t := strings.TrimSpace(sample.title)
		if seen[t] || strings.Contains(t, "[原网页") || strings.Contains(t, "***") || !strings.ContainsFunc(t, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			continue
		}
		seen[t] = true
		for i, rule := range titleRules {
			m := rule.re.FindStringSubmatch(t)
			if m == nil {
				continue
			}
			if stats[i].Count == 0 {
				stats[i] = TitlePatternStat{Pattern: rule.pattern, Prompt: rule.prompt, Example: t, Parts: m[1:], Source: sample.source}
			}
			stats[i].Count++
			break // Only the first matching structure counts for a given title.
		}
	}
	sort.SliceStable(stats, func(i, j int) bool { return stats[i].Count > stats[j].Count })
	n := 0
	for n < len(stats) && stats[n].Count > 0 {
		n++
	}
	return stats[:n], len(seen)
}

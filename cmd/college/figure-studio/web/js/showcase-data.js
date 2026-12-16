window.FIGURE_SKILLS = [
  {
    id: "medical-illustration",
    origName: "medical-illustration",
    name: "医学与解剖精细剖面",
    shortName: "Medical Illustration",
    badge: "解剖分层",
    bestFor: "小鼠血管剖面、器官组织层次、病理形态教学插画",
    accuracyMechanism: "先建立由内向外的解剖层次核对表，禁止编造组织结构；生图后逐条复核每根引线落点与拼写。",
    showcaseImage: "./showcase/01_medical_illustration_mouse_artery.jpg",
    showcaseThumb: "./showcase/thumbs/01_medical_illustration_mouse_artery.jpg",
    showcaseTitle: "小鼠肌性动脉三维横切剖面图",
    showcaseScore: "9.5/10",
    defaultAspect: "4:3",
    inspirations: [
      {
        label: "小鼠肌性动脉横切剖面",
        prompt: "小鼠肌性动脉三维斜切剖面图，清晰呈现三层管壁结构：内膜（单层扁平内皮细胞+基底膜+波浪状内弹性膜）、最厚的环形平滑肌中膜、含胶原纤维与成纤维细胞的外膜，管腔内含双凹圆盘状红细胞与少量有核白细胞，Sobotta 医学教材风纯白底。"
      },
      {
        label: "小鼠血脑屏障微血管纵切",
        prompt: "小鼠脑毛细血管与血脑屏障（BBB）三维剖面图：单层紧密连接内皮细胞、连续基底膜、周细胞包裹、星形胶质细胞终足覆盖，清晰标注 Tight junction、Endothelial cell、Basement membrane、Pericyte、Astrocyte end-foot。"
      }
    ],
    showcaseQA: {
      score: "9.5/10",
      summary: "管壁三层解剖顺序与细胞形态比例完全符合哺乳动物肌性动脉特征，5 条引线落点零错位。",
      checks: [
        "内膜：单层扁平内皮细胞 + 波浪状内弹性膜（Internal elastic lamina）清晰可辨",
        "中膜：最厚的环形梭形平滑肌层（Tunica media）与外膜胶原纤维边界明确",
        "管腔内容物：双凹圆盘状红细胞与分叶核白细胞比例自然，5 个英文术语零拼写错误"
      ],
      caveats: ["投稿正式期刊时可选择“纯无字底图”模式，便于在 Illustrator/PPT 中统一全文字号。"]
    }
  },
  {
    id: "stem-illustration",
    origName: "stem-illustration-skill",
    name: "STEM 3D 剖切与对照图",
    shortName: "STEM Illustration",
    badge: "3D 剖切",
    bestFor: "正常 vs 病变 3D 立体剖切、细胞器结构、信号通路（24 模板）",
    accuracyMechanism: "24 个标准化 JSON 模板 + 9 段式 Prompt + 10 条 STEM 铁律（Hex 语义配色、拦截伪造统计数据图）。",
    showcaseImage: "./showcase/02_stem_illustration_3d_atherosclerosis.jpg",
    showcaseThumb: "./showcase/thumbs/02_stem_illustration_3d_atherosclerosis.jpg",
    showcaseTitle: "正常动脉 vs 动脉粥样硬化 3D 剖切对比",
    showcaseScore: "9.0/10",
    defaultAspect: "16:9",
    inspirations: [
      {
        label: "正常 vs 动脉粥样硬化 3D 剖切",
        prompt: "左右双面板对比（Panel A Normal Artery vs Panel B Atherosclerotic Artery）3D 立体纵切图：B 图展示内膜下黄色脂质核心、蓝紫色巨噬泡沫细胞、灰白色纤维帽与显著狭窄的血管腔。"
      },
      {
        label: "线粒体铁死亡 3D 剖面",
        prompt: "正常线粒体与铁死亡（Ferroptosis）受损线粒体 3D 剖切对比：展示线粒体萎缩、双层膜密度增高、嵴结构减少或消失，并标注 Outer membrane、Inner cristae、Lipid peroxidation。"
      }
    ],
    showcaseQA: {
      score: "9.0/10",
      summary: "A/B 双面板正常与病变对照鲜明，脂质核、泡沫细胞、纤维帽与管腔狭窄层次准确。",
      checks: [
        "Panel A/B 编号规范，7 组英文引线精准落位且无交叉",
        "遵循 Hex 语义色板：脂质核 #F59E0B、泡沫细胞 #3B82F6、红细胞 #DC2626",
        "无捏造统计图表，符合学术诚信红线"
      ],
      caveats: ["图示斑块为向心性狭窄（临床晚期常见），若需早期偏心斑块可在提示词中特别注明。"]
    }
  },
  {
    id: "happy-figure-skill",
    origName: "happy-figure-skill",
    name: "跨尺度机制图与图文摘要",
    shortName: "Happy Figure",
    badge: "Prompt+白名单",
    bestFor: "粘贴论文摘要/方法段或上传文档，生成跨尺度机制图与 Graphical Abstract",
    accuracyMechanism: "两阶段编译（领域母版 Visual Schema → 严格可见文字白名单），同时输出可复用结构化 Prompt 与成图。",
    showcaseImage: "./showcase/03_happy_figure_spatial_zoom.jpg",
    showcaseThumb: "./showcase/thumbs/03_happy_figure_spatial_zoom.jpg",
    showcaseTitle: "小鼠肿瘤血管 EPR 效应与纳米颗粒外渗跨尺度机制图",
    showcaseScore: "8.5/10",
    defaultAspect: "16:9",
    inspirations: [
      {
        label: "纳米颗粒肿瘤血管外渗（跨尺度）",
        prompt: "左中右三级跨尺度放大机制图：左侧小鼠皮下瘤模型 → 中间肿瘤渗漏血管横切面（含红细胞与表面修饰配体的蓝绿色纳米颗粒）→ 右侧血管内皮间隙放大，纳米颗粒经间隙外渗并被紫红色肿瘤细胞内吞。"
      },
      {
        label: "肠道菌群-短链脂肪酸-脑轴机制",
        prompt: "跨尺度机制图展示小鼠肠道菌群代谢产生丁酸盐（Butyrate），经肠上皮屏障进入血液循环，跨越血脑屏障调节小胶质细胞极化并减轻神经炎症。"
      }
    ],
    showcaseQA: {
      score: "8.5/10",
      summary: "从宏观小鼠到组织血管再到细胞内吞的三级缩放逻辑清晰，6 项白名单标签 100% 精确命中。",
      checks: [
        "严格执行可见文字白名单：仅出现 Mouse Tumor Model 等 6 组指定标签，零杂字",
        "虚线缩放锥与虚线外渗箭头（bio-semantics）方向语义明确"
      ],
      caveats: ["微调时可重点核对跨面板纳米颗粒表面配体的一致性，纳米颗粒与红细胞同尺度属图文摘要常见概念放大。"]
    }
  },
  {
    id: "biorender-mechanism",
    origName: "biorender-mechanism-figures",
    name: "BioRender 风可编辑矢量图",
    shortName: "BioRender SVG",
    badge: "原生可编辑 SVG",
    bestFor: "肿瘤免疫微环境、细胞募集、信号通路，输出 100% 原生矢量 SVG 可随时改字",
    accuracyMechanism: "Icon-First 标准化生物 SVG 图标库 + assemble_svg.py 严格 XML 校验 + Headless Chrome 视觉防压线复核。",
    showcaseImage: "./showcase/05_biorender_mechanism.png",
    showcaseThumb: "./showcase/thumbs/05_biorender_mechanism.jpg",
    showcaseSVG: "./showcase/05_biorender_mechanism.svg",
    showcaseTitle: "肿瘤血管单核细胞募集与 M2-TAM 免疫抑制机制（原生 SVG）",
    showcaseScore: "10/10 矢量",
    defaultAspect: "16:9",
    inspirations: [
      {
        label: "单核细胞募集与 M2-TAM 免疫抑制",
        prompt: "三面板机制图：Panel A 肿瘤血管中单核细胞外渗；Panel B 缺氧肿瘤细胞分泌 CCL2/CSF1 诱导单核细胞极化为 M2-like TAM；Panel C M2-TAM 抑制 CD8+ T 细胞导致耗竭，Anti-PD-1 抗体阻断恢复杀伤活性。"
      },
      {
        label: "巨噬细胞吞噬与抗原呈递通路",
        prompt: "双面板生物医学机制图：左侧展示巨噬细胞识别并吞噬病原体，经溶酶体降解后通过 MHC-II 分子呈递抗原；右侧展示激活辅助性 T 细胞与 B 细胞产生抗体。"
      }
    ],
    showcaseQA: {
      score: "10/10（拓扑与文字）",
      summary: "每个细胞、血管、抗体与文字标签均为独立原生矢量 <g> 组，可直接拖入 Illustrator / Figma / PPT 修改。",
      checks: [
        "100% 零拼写错误、零扩散模型幻觉、无限放大不失真",
        "通过 assemble_svg.py XML 校验与 Headless Chrome 视觉防压线检查",
        "激活实线箭头、迁移虚线箭头与抑制 T 型红线严格符合顶刊语义"
      ],
      caveats: ["偏 BioRender 扁平矢量风，若需逼真 3D 剖切质感请选择医疗解剖或 STEM 3D 模式。"]
    }
  },
  {
    id: "sci-cover-layered",
    origName: "sci-ps-skill",
    name: "顶刊封面 3D 视觉与分层工程",
    shortName: "Sci Cover + PPTX",
    badge: "3D 底图+PPTX",
    bestFor: "Nature/Science 期刊封面级 3D 视觉底图，自动导出分层可编辑文字引线的 .pptx",
    accuracyMechanism: "吸收 sci-ps-skill 图文解耦思想：底图严格零杂字渲染 + 原生导出独立可编辑标题/标注层 .pptx。",
    showcaseImage: "./showcase/04_sci_ps_3d_cover_reference.jpg",
    showcaseThumb: "./showcase/thumbs/04_sci_ps_3d_cover_reference.jpg",
    showcaseTitle: "Nature/Science 风格 3D 血管纳米药物靶向结合封面",
    showcaseScore: "9.5/10 视觉",
    defaultAspect: "3:4",
    inspirations: [
      {
        label: "3D 血管纳米药物靶向封面",
        prompt: "Nature/Science 期刊封面级 3D 渲染：半透明立体血管管腔内部，发蓝绿色荧光的核壳纳米载体携带 Y 型抗体配体，掠过深红色双凹红细胞，精准结合在内皮细胞壁发光的跨膜受体上，顶部预留深色刊头负空间。"
      },
      {
        label: "水凝胶微球促进骨再生 3D 封面",
        prompt: "Science Advances 封面级 3D 渲染：多孔生物活性水凝胶支架网络中嵌入发光载药微球，周围成骨细胞与新生微血管沿支架攀附生长，柔和体积光与微距景深。"
      }
    ],
    showcaseQA: {
      score: "9.5/10（视觉质感）",
      summary: "3D 体积光、内皮细胞壁次表面散射与受体结合视觉冲击力强，底图 100% 无杂字并附带分层可编辑 .pptx。",
      checks: [
        "顶部预留 20% 干净暗色负空间，可直接套用期刊刊头",
        "底图与标题/标签完全解耦，下载 .pptx 后可在 PowerPoint/Keynote/WPS 中自由改字挪位置"
      ],
      caveats: ["封面艺术构图中纳米载体与红细胞呈同尺度可视化放大，属顶级期刊封面常见视觉表达。"]
    }
  }
];

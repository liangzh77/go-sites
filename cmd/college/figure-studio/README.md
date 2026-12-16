# Figure Studio · 学术论文生物医学插画工作台

位于 `go-sites/cmd/college/figure-studio`，基于 **Go 标准库 + 纯 Go SQLite (`modernc.org/sqlite`, WAL)**，采用与 `motion-studio` 同源的 **「云端轻量门户 + 本机 Mac `agy` 算力 Worker」** 单二进制三模式架构。

## 核心特性

- **5 大专业生物医学科研绘图 Skill**：
  1. `medical-illustration`：医学与解剖精细剖面（解剖层次核对表 + 视觉自检）
  2. `stem-illustration`：STEM 3D 剖切与正常/病变对照图（24 模板 + 10 条铁律）
  3. `happy-figure-skill`：跨尺度机制图与 Graphical Abstract（支持上传论文文档 + 严格可见文字白名单）
  4. `biorender-mechanism`：BioRender 风原生可编辑矢量 SVG（`assemble_svg.py` + Headless Chrome 高清光栅化）
  5. `sci-cover-layered`：Nature/Science 期刊封面级 3D 无字底图 + 纯 Go 原生分层可编辑 `.pptx` 工程包
- **邮箱验证码注册 + 积分系统（无付费充值模块）**：
  - 邮箱验证首次注册立赠 **50 积分**（可生 5 张图）；
  - 每新建或基于历史版本微调 1 张图固定消耗 **100 积分**（提交预冻结，失败/取消全额退回）；
  - **一机一号双向锁定**：四重设备锚点（HMAC Cookie + `localStorage` Token + 前端硬件指纹 + `fp_hash + IP` 服务端回退），防止清缓存刷积分；支持管理员后台手动赠分与解绑设备。

## 本地开发与运行

```bash
# 1. 本地一体化启动（同时起 Web + 本机 Worker，访问 http://127.0.0.1:8091）
FIGURE_ADMIN_PASSWORD=devpass go run ./cmd/college/figure-studio --mode=all --addr=127.0.0.1:8091

# 2. 云端门户模式（阿里云 127.0.0.1:9030，Caddy 代理 /figure-studio/*）
FIGURE_PRODUCTION=1 FIGURE_SHARED_DIR=/srv/apps/figure-studio/shared \
  ./figure-studio --mode=server --addr=127.0.0.1:9030

# 3. 本机 Mac 算力节点模式（纯出站 HTTPS 长轮询）
FIGURE_WORKER_TOKEN=<256位密钥> \
  ./figure-studio --mode=worker --server=https://liangz77.cn/figure-studio
```

## 常用环境变量

- `FIGURE_PRODUCTION=1`：开启 HTTPS Cookie `Secure`、同源 CSRF 校验与生产端口 `127.0.0.1:9030`
- `FIGURE_WORKER_TOKEN`：云端门户与本机 Worker 共享 Bearer 密钥
- `FIGURE_ADMIN_PASSWORD`：管理员后台登录密码
- `FIGURE_SMTP_HOST / PORT / USER / PASS / FROM`：发信 SMTP（会自动兼容回退读取 `MOTION_SMTP_*`）
- `FIGURE_AGY_BIN` / `FIGURE_AGY_MODEL`：本机 `agy` CLI 路径与模型名

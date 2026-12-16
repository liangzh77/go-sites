# 高校科研工具套件（College Hub + 四大工作台）

## 代码结构与服务端口

聚合站与四个独立工作台都在 `go-sites` 仓库的 `cmd/college/` 下，共享 `internal/collegehub` Go SDK、SSO Cookie 与公共顶部账户栏挂件。旧的三个命令目录保留相对符号链接（`cmd/figure-studio`、`cmd/poster-studio`、`cmd/nsfc-radar`），确保现有构建命令和本机 Mac Worker 协议 100% 兼容。

| 服务 / 工具 | 访问路径 | 本地默认端口 | 源码路径 | 默认计费与边界 |
| --- | --- | --- | --- | --- |
| 高校科研工具中心 (`college-hub`) | `/college/` | `127.0.0.1:9060` | [college-hub](college-hub/)、[core](../../internal/collegehub/) | 统一账户 SSO、批次积分账本、收银台、账单与运营后台（`/college/admin/`） |
| 论文引用核查 | `/citation-check/` | `127.0.0.1:9025` | [citation-check](citation-check/)、[citation.go](../school-ai-demo/citation.go) | 6 条预置样本免登录免费看；在线核查 **30 积分/次**，0 引文或异常自动退回；保留每日全局额度作服务熔断 |
| 国自然选题雷达 | `/nsfc-radar/` | `127.0.0.1:9052` | [nsfc-radar](nsfc-radar/) | 访客可使用本设备体验分检索，**10 积分/次**。同一关键词 30 分钟内筛选、翻页、刷新和复查免费。首页大盘和 8 位批准号破译免登录、免积分 |
| 科研插画工作台 | `/figure-studio/` | `127.0.0.1:9030` | [figure-studio](figure-studio/) | 新建与微调 **100 积分/张**（提交预留、Worker 完成结算、失败/取消/超时回收退回）；下载 PNG/SVG/PPTX 免费 |
| 学术海报工作台 | `/poster-studio/` | `127.0.0.1:9048` | [poster-studio](poster-studio/) | 需登录后使用；新建与微调 **100 积分/版**（同版本 PDF 与源码包合并计费）；登录后自动认领旧 `ps_did` 匿名游客作品 |

---

## 首版默认定价与商品（写入数据库种子，可在 `/college/admin/` 动态修改）

- **积分单位**：**1 分钱 = 1 积分**（`1 元 = 100 积分`）。所有扣减与充值都按这个单位计算。
- **设备体验额度**默认一次性 **300 永久积分**。访客雷达检索和注册共用这份额度，注册时只领剩余部分。已领取的设备需登录后才能使用账号余额。设备以签名 Cookie 和浏览器指纹识别，无法保证唯一对应物理机器。
- **全站免费积分每天最多使用 1000 分**，按北京时间自然日统计四个工具已结算的 `trial_gift` 部分和访客实际消费。发放数量不受此限制。未结算任务跨日继续占用额度，完成时计入结算日，失败或取消时释放。月度及充值积分照常使用。运营后台 `/college/admin/` 可调整每日上限，设为 0 暂停新的体验分消费，保留已有余额和领取资格。
- **在售商品（金额以整数「分」存储）**：
  - `sub_monthly`：月度订阅 **¥49/月**（`4900` 分），发放 **10000 月度积分**（按北京时间 `Asia/Shanghai` 锚定开通日计算 1 个自然月，月末无对应日取当月最后一天；首版采用手动按月购买/续期叠加周期，预留 `auto_renew` 与 `channel_agreement_no`）。
  - `pack_small`：小积分包 **¥10**（`1000` 分），**1000 永久积分**。
  - `pack_large`：大积分包 **¥50**（`5000` 分），**5000 永久积分**。
  - `custom`：自定义充值（`productId=custom` + `amountFen`），¥1–¥5000，按 `1 分 = 1 积分` 折算；启用 Waffo 时跳转科研中心收银台。停用线上网关的本地环境保留 `manual` 人工确认流程。
- **扣减顺序与跨期保护**：优先扣最早到期批次（`expires_at IS NOT NULL` 升序）→ 同期限优先级（赠分/补偿 > 月度 > 历史迁入 > 永久积分包）→ 永久积分永远最后扣。提交时在有效期内的任务跨期完成后正常结算；若任务失败/取消时原月度批次已到期，自动补发 **7 天有效的等额 `compensate` 补偿批次**。

---

## 本地运行与环境变量配置

### 1. 启动统一账户与聚合站 `college-hub`

```sh
COLLEGE_INTERNAL_TOKEN="dev-internal-token" \
COLLEGE_ADMIN_PASSWORD="dev-admin-password" \
COLLEGE_SHARED_DIR="$(mktemp -d)" \
go run ./cmd/college/college-hub --addr=127.0.0.1:9060
```

访问聚合站：<http://127.0.0.1:9060/>，运营后台：<http://127.0.0.1:9060/admin/>。

常用环境变量：

| 变量 | 说明 |
| --- | --- |
| `COLLEGE_ADDR` | 监听地址，默认 `127.0.0.1:9060` |
| `COLLEGE_DB_PATH` / `COLLEGE_SHARED_DIR` | SQLite 数据库与数据目录（生产默认 `/srv/apps/college-hub/shared/data/college_hub.db`） |
| `COLLEGE_INTERNAL_TOKEN` | 四个工具访问 `/internal/v1/*` 的 Bearer 共享密钥（仅允许回环且拒绝任何代理转发头） |
| `COLLEGE_ADMIN_PASSWORD` | `/college/admin/` 运营后台登录密码 |
| `COLLEGE_PRODUCTION` | 设为 `1` 开启生产模式（Cookie 启用 `Secure` 且严格限定在科研套件 6 条路径，强制校验内部密钥与同源） |
| `COLLEGE_COOKIE_DOMAIN` | 可选，预留未来迁移独立子域名时使用 |
| `COLLEGE_ENABLE_WAFFO` | 启用科研中心独立 Waffo 店铺，强制关闭沙箱。生产配置从 `shared/waffo.env` 加载，权限 0600 |
| `WAFFO_MERCHANT_ID` / `WAFFO_PRIVATE_KEY` / `WAFFO_STORE_ID` | 商户标识、签名私钥与科研中心店铺 ID，仅配置在科研中心服务端 |
| `WAFFO_PRODUCT_CUSTOM` / `WAFFO_PRODUCT_SMALL` / `WAFFO_PRODUCT_LARGE` / `WAFFO_PRODUCT_MONTHLY` | 自定义充值、小积分包、大积分包和手动续期月度积分对应的一次性商品 ID |
| `COLLEGE_SANDBOX_SECRET` | 沙箱支付通道回调验签密钥 |
| `COLLEGE_SMTP_HOST` / `PORT` / `USER` / `PASS` / `FROM` | 验证码发信 SMTP（本地未配置时在非生产环境会返回 `devCode` 便于联调） |

Waffo 正式环境订阅 `order.completed` 和 `refund.succeeded`，回调地址为 `https://liangz77.cn/college/api/payments/webhook/waffo`。仅认可本店正式环境签名，后台核对订单和人民币金额。买家返回充值页时再主动查询付款状态，同一笔交易仅入账一次。全额退款在 Waffo 办理，回调扣回未使用积分。部分退款需单独核账。

`GET /college/api/billing/checkout` 检查店铺正式收款状态，缓存 1 分钟。平台未开通时拒绝创建新订单，保留兑换码通道。四个工具共用科研中心的积分账本。

### 2. 启动四个独立工作台（接入本地 `college-hub`）

四个工具均读取 `COLLEGE_HUB_URL`（默认 `http://127.0.0.1:9060`）与 `COLLEGE_INTERNAL_TOKEN`：

```sh
# 1. 论文引用核查 (school-ai-demo)
COLLEGE_HUB_URL=http://127.0.0.1:9060 COLLEGE_INTERNAL_TOKEN=dev-internal-token \
SCHOOL_AI_DEMO_BASE_PATH=/ai-demo SCHOOL_AI_DEMO_DATA_DIR="$(mktemp -d)" \
go run ./cmd/school-ai-demo

# 2. 国自然选题雷达
COLLEGE_HUB_URL=http://127.0.0.1:9060 COLLEGE_INTERNAL_TOKEN=dev-internal-token \
go run ./cmd/college/nsfc-radar --addr=127.0.0.1:9052 --db="$(mktemp -d)/nsfc.db" --no-auto-sync

# 3. 科研插画工作台
COLLEGE_HUB_URL=http://127.0.0.1:9060 COLLEGE_INTERNAL_TOKEN=dev-internal-token \
FIGURE_SHARED_DIR="$(mktemp -d)" \
go run ./cmd/college/figure-studio --mode=server --addr=127.0.0.1:9030

# 4. 学术海报工作台
COLLEGE_HUB_URL=http://127.0.0.1:9060 COLLEGE_INTERNAL_TOKEN=dev-internal-token \
POSTER_SHARED_DIR="$(mktemp -d)" \
go run ./cmd/college/poster-studio --mode=server --addr=127.0.0.1:9048
```

---

## 本地模型联调

本地启动统一账户服务后，为工作台设置相同的 `COLLEGE_HUB_URL` 和 `COLLEGE_INTERNAL_TOKEN`，用 `--mode=all` 同时运行网页和任务队列。工作台与科研中心需要使用配套版本，提交任务前会请求科研中心的 `/internal/v1/safety/screen-prompt`。

- 插画工作台设置 `FIGURE_IMAGE_BACKEND=seedream`，通过服务端环境注入 `FIGURE_ARK_API_KEY` 或 `ARK_API_KEY`。在非生产环境下，可在页面选择 `seedream-5.0-flash`、`seedream-5.0-pro` 或 `seedream-5.5`。默认使用 `seedream-5.5`，可由 `FIGURE_IMAGE_MODEL` 覆盖。设置 `FIGURE_PRODUCTION=1` 后，服务端忽略提交的模型参数，页面隐藏选择框。Seedream 生成 PNG，封面可附带分层 PPTX，机制图没有原生可编辑 SVG。每次真实生成均会消耗方舟额度。
- 海报工作台设置 `POSTER_TEXT_BACKEND=deepseek`，使用模型归纳论文内容，工作台将结果转义后填入固定模板并用 `tectonic --untrusted` 编译。源码包内的原图按相对路径匹配。直接上传 PDF 只提取文本，扫描件需先做 OCR。Mac 预览需要 Tectonic、Git 和 Swift，首次编译要联网下载宏包。未启用该模式时保留旧版 agy 流程。
- 文本服务优先使用 `INFERENCE_SOCKET` 或主站推理套接字。本地按北京时间由 `internal/aiprovider` 在 `DEEPSEEK_*` 与 `OLLAMA_*` 两套配置间路由。插画在文本通道不可用时会显示模板回退提示。海报需要可用的文本模型。凭据仅保存在工作区外。
- 常规检查使用 `go test ./...`。只有显式设置 `ARK_LIVE_TEST=1` 和 `ARK_API_KEY` 时才运行付费生图测试。设置 `POSTER_LIVE_TEST=1` 后可用 `go test -run TestLocalPosterModel -count=1 ./cmd/college/poster-studio` 验证样例生成与修订，会消耗文本模型额度。

---

## 老用户与历史余额无损迁移命令

在正式切换上线前，先使用 `--dry-run` 试跑对账，再执行正式迁移（正式执行前会自动使用 SQLite `VACUUM INTO` 对 `figure.db` 和 `poster.db` 创建热备快照）：

```sh
# 1. 试迁移只读对账（不修改任何数据库）
go run ./cmd/college/college-hub migrate-legacy \
  --hub-db=/srv/apps/college-hub/shared/data/college_hub.db \
  --figure-db=/srv/apps/figure-studio/shared/data/figure.db \
  --poster-db=/srv/apps/poster-studio/shared/data/poster.db \
  --dry-run

# 2. 正式迁移（含 VACUUM INTO 备份、邮箱合并、旧积分按 1:10 换算为永久积分、项目归属重写与对账）
go run ./cmd/college/college-hub migrate-legacy \
  --hub-db=/srv/apps/college-hub/shared/data/college_hub.db \
  --figure-db=/srv/apps/figure-studio/shared/data/figure.db \
  --poster-db=/srv/apps/poster-studio/shared/data/poster.db
```

也可使用 `--mode=migrate-legacy` 参数形式调用。迁移完成后，原 `projects` / `project_versions` 的旧用户 ID 会保留在 `legacy_owner_user_id` 列备查；海报站旧游客匿名作品在用户首次登录后携带 `ps_did` Cookie 时会自动归入其统一 `user_id`。

---

## 部署文件与安全清单

- Systemd 单元：[college-hub.service](college-hub/deploy/college-hub.service)
- 发布脚本：[deploy_college_hub.sh](college-hub/deploy/deploy_college_hub.sh)
- 反向代理配置：[Caddyfile](../../Caddyfile) 中 `handle_path /college/*` 已显式拦截 `/internal` 与 `/internal/*` 返回 `404`，同时 `college-hub` 服务端在 `/internal/v1/*` 拒绝非回环连接及携带 `X-Forwarded-For` / `X-Real-IP` 等代理转发头的请求。
- 全量测试验证：直接运行 `go vet ./... && go test -race ./...`（四个工具的测试均内嵌启动独立的临时 SQLite `hubtest.TestHub`，无需提前启动外部服务）。

## 线上发布与回滚

从 [go-sites](https://github.com/liangzh77/go-sites) 的同一提交构建五个 Linux amd64 服务。入口为 [科研中心](https://liangz77.cn/college/)，也可从主站“我的 → 应用”进入。引文核查后端随 `school-ai-demo` 发布，静态文件随 `ai-demo` 发布。

1. 使用 `/srv/apps/<服务>/releases/<版本>` 保存二进制与 REVISION，数据保留在 `shared`。科研中心的生产配置由 systemd 读取 `/srv/apps/college-hub/shared/config.env`，关闭沙箱支付。四个工具通过各自的 systemd drop-in 读取 `/etc/college-hub/client.env` 中的生产标志、回环地址及内部令牌。配置文件只允许 root 读取。
2. 首次迁移前，先对 SQLite 备份副本试跑并检查归属、余额及外键。暂停两个工作台的写入，确认没有在途任务或冻结积分，再从最新一致性备份迁移。原生成价格 10 旧分对应 100 新分，按相同比例换算旧余额。后续普通升级不重复迁移。
3. 切换 `current` 并启动账户服务，再切换四个工具，检查回环健康接口。检查 Caddy 及导航的线上基线，发布静态文件，验证 Caddy 后重载，最后更新导航。检查外网入口、静态资源、未登录访问限制及内部接口拦截。
4. 回滚时先暂停涉及的写入。对照发布备份复原路由、导航、服务配置与旧软链，校验并重载 Caddy。普通升级不回退数据。首次迁移如需回退，先核对迁移后的新增记录，保留新库并完成差异对账后再切换旧库。

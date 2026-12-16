# Poster Studio · 学术研究海报在线工作台

云端轻量 Web 门户（Go + 纯 Go SQLite WAL + Caddy 反代）+ 本机 Mac 算力 Worker（`agy` + `latex-posters` Skill + `Tectonic` + CoreGraphics 视觉校对）协同生成与多版本微调印刷级学术海报。

## 功能概览

- **双论文来源**：支持粘贴 `arXiv` 链接 / 编号（优先自动拉取官方 `e-print` LaTeX 源码与高清矢量原图，无源码自动回退 PDF）或直链 PDF，亦支持上传本地 `.pdf`（≤50 MB）或 Overleaf `.zip`/`.tar.gz` 源码包（≤80 MB）。
- **四步定制与多版本微调**：可选 `tikzposter` / `beamerposter`、`A0` / `36×48"` 横竖版、2/3/4 栏、4 款学术配色、简体中文 / English、信息密度与会议徽章；生成 v1 后可直接提修改意见在原源码上快速迭代 v2 / v3。
- **一机一号与积分账本（无付费模块）**：
  - 新设备首次访问自动赠送 **20 体验积分**（`ps_did` HMAC 签名令牌 + 浏览器硬件指纹与 IP 兜底识别）；
  - 6 位邮箱验证码免密注册额外赠送 **20 积分**，继承本机剩余体验分与历史作品，并将本机与该邮箱**双向唯一绑定**（同一台设备无法注册第二个邮箱）；
  - 每生成或微调一张海报预冻结 **10 积分**，成功回传后正式结算，失败或中途取消**全额退回 10 积分**。

## 本地一键开发运行（`--mode=all`）

```bash
cd /Users/liang/Desktop/github_projects/go-sites
go run ./cmd/college/poster-studio --mode=all --addr=127.0.0.1:8094
```

浏览器打开 `http://127.0.0.1:8094` 即可体验完整流程（未配置 SMTP 时，非生产环境获取验证码会直接在弹窗中回显 `devCode`）。

## 生产部署（`https://liangz77.cn/poster-studio/`）

1. **编译 Linux 服务端二进制（零 CGO 依赖）**：
   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o poster-studio-linux ./cmd/college/poster-studio
   ```
2. **云端配置 `/srv/apps/poster-studio/shared/config.env`（`0600`）**：
   ```ini
   POSTER_PRODUCTION=1
   POSTER_SHARED_DIR=/srv/apps/poster-studio/shared
   POSTER_WORKER_TOKEN=<256-bit 随机令牌>
   POSTER_ADMIN_PASSWORD=<管理员后台密码>
   SMTP_HOST=smtp.qq.com
   SMTP_PORT=465
   SMTP_USER=<发件邮箱>
   SMTP_PASS=<SMTP授权码>
   SMTP_FROM=<发件邮箱>
   ```
3. **启动 systemd 与重载 Caddy**：
   安装 `deploy/poster-studio.service`，启动 `systemctl enable --now poster-studio`，重载 `Caddyfile`（反代 `/poster-studio/*` 至 `127.0.0.1:9048`）。
4. **启动本机 Mac 算力节点**：
   - 确保本机已安装 `~/.local/bin/agy` 与 `~/.local/bin/tectonic`；
   - 在 `~/.config/poster-studio/worker.env`（`0600`）写入与云端一致的 `POSTER_WORKER_TOKEN=...`；
   - 编译本机二进制：`go build -o ./cmd/college/poster-studio/poster-studio ./cmd/college/poster-studio`；
   - 加载守护进程：`cp cmd/college/poster-studio/deploy/com.liang.poster-worker.plist ~/Library/LaunchAgents/ && launchctl load -w ~/Library/LaunchAgents/com.liang.poster-worker.plist`。

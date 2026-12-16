#!/usr/bin/env bash
set -euo pipefail

# 用法: SERVER=root@liangz77.cn ./cmd/college/figure-studio/deploy/deploy_figure_studio.sh
SERVER="${SERVER:-root@liangz77.cn}"
RELEASE_ID="$(date +%Y%m%d-%H%M%S)"
REPO_ROOT="$(cd -P "$(dirname "$0")/../../../.." && pwd)"
TMP_BIN="/tmp/figure-studio-linux-amd64"

echo "[1/4] 交叉编译无 CGO Linux 二进制..."
(cd "$REPO_ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$TMP_BIN" ./cmd/college/figure-studio)

echo "[2/4] 上传至 $SERVER:/srv/apps/figure-studio/releases/$RELEASE_ID/ ..."
ssh "$SERVER" "mkdir -p /srv/apps/figure-studio/releases/$RELEASE_ID /srv/apps/figure-studio/shared/data /srv/apps/figure-studio/shared/output/generated /srv/apps/figure-studio/shared/uploads"
scp "$TMP_BIN" "$SERVER:/srv/apps/figure-studio/releases/$RELEASE_ID/figure-studio"
rm -f "$TMP_BIN"

echo "[3/4] 切换 current 软链并重启 figure-studio.service..."
ssh "$SERVER" "chmod +x /srv/apps/figure-studio/releases/$RELEASE_ID/figure-studio && \
  ln -sfn /srv/apps/figure-studio/releases/$RELEASE_ID /srv/apps/figure-studio/current && \
  systemctl restart figure-studio.service && \
  sleep 1 && curl -fsS http://127.0.0.1:9030/health"

echo ""
echo "[4/4] 发布完成！记得同步更新云端 Caddyfile 并执行 systemctl reload caddy。"

#!/usr/bin/env bash
set -euo pipefail

# 用法: SERVER=root@liangz77.cn ./cmd/college/college-hub/deploy/deploy_college_hub.sh
SERVER="${SERVER:-root@liangz77.cn}"
RELEASE_ID="$(date +%Y%m%d-%H%M%S)"
REPO_ROOT="$(cd -P "$(dirname "$0")/../../../.." && pwd)"
TMP_BIN="/tmp/college-hub-linux-amd64"

echo "[1/4] 交叉编译无 CGO Linux 二进制..."
(cd "$REPO_ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$TMP_BIN" ./cmd/college/college-hub)

echo "[2/4] 上传至 $SERVER:/srv/apps/college-hub/releases/$RELEASE_ID/ ..."
ssh "$SERVER" "mkdir -p /srv/apps/college-hub/releases/$RELEASE_ID /srv/apps/college-hub/shared/data /srv/apps/college-hub/shared/data/backups"
scp "$TMP_BIN" "$SERVER:/srv/apps/college-hub/releases/$RELEASE_ID/college-hub"
rm -f "$TMP_BIN"

echo "[3/4] 切换 current 软链并重启 college-hub.service..."
ssh "$SERVER" "chmod +x /srv/apps/college-hub/releases/$RELEASE_ID/college-hub && \
  ln -sfn /srv/apps/college-hub/releases/$RELEASE_ID /srv/apps/college-hub/current && \
  systemctl restart college-hub.service && \
  sleep 1 && curl -fsS http://127.0.0.1:9060/health"

echo ""
echo "[4/4] 发布完成！记得同步更新云端 Caddyfile（确保 /college/internal/* 返回 404）并执行 systemctl reload caddy。"

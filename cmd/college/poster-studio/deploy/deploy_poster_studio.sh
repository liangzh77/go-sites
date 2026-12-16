#!/usr/bin/env bash
set -euo pipefail

# 用法: ./cmd/college/poster-studio/deploy/deploy_poster_studio.sh
SERVER="${POSTER_SSH_HOST:-root@49.232.129.114}"
SSH_KEY="${POSTER_SSH_KEY:-$HOME/.ssh/keychain_deploy_ed25519}"
SSH_OPTS=(-i "$SSH_KEY" -o BatchMode=yes -o ConnectTimeout=15)
RELEASE_ID="$(date +%Y%m%d-%H%M%S)"
REPO_ROOT="$(cd -P "$(dirname "$0")/../../../.." && pwd)"
TMP_BIN="/tmp/poster-studio-linux-amd64"

echo "[1/4] 交叉编译无 CGO Linux 二进制..."
(cd "$REPO_ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$TMP_BIN" ./cmd/college/poster-studio)

echo "[2/4] 上传至 $SERVER:/srv/apps/poster-studio/releases/$RELEASE_ID/ ..."
ssh "${SSH_OPTS[@]}" "$SERVER" "mkdir -p /srv/apps/poster-studio/releases/$RELEASE_ID /srv/apps/poster-studio/shared/data /srv/apps/poster-studio/shared/inputs /srv/apps/poster-studio/shared/output/generated"
scp -q "${SSH_OPTS[@]}" "$TMP_BIN" "$SERVER:/srv/apps/poster-studio/releases/$RELEASE_ID/poster-studio"
rm -f "$TMP_BIN"

echo "[3/4] 切换 current 软链并重启 poster-studio.service..."
ssh "${SSH_OPTS[@]}" "$SERVER" "chmod 755 /srv/apps/poster-studio/releases/$RELEASE_ID/poster-studio && \
  chown -R poster-studio:poster-studio /srv/apps/poster-studio/shared && \
  ln -sfn /srv/apps/poster-studio/releases/$RELEASE_ID /srv/apps/poster-studio/current && \
  systemctl restart poster-studio.service && \
  sleep 1 && curl -fsS http://127.0.0.1:9048/healthz"

echo ""
echo "[4/4] 发布完成！"

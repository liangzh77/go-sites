#!/usr/bin/env bash
set -euo pipefail

# 用法: ./cmd/college/nsfc-radar/deploy/deploy_nsfc_radar.sh
SERVER="${NSFC_SSH_HOST:-root@49.232.129.114}"
SSH_KEY="${NSFC_SSH_KEY:-$HOME/.ssh/keychain_deploy_ed25519}"
SSH_OPTS=(-i "$SSH_KEY" -o BatchMode=yes -o ConnectTimeout=15)
RELEASE_ID="$(date +%Y%m%d-%H%M%S)"
REPO_ROOT="$(cd -P "$(dirname "$0")/../../../.." && pwd)"
TMP_BIN="/tmp/nsfc-radar-linux-amd64"
SERVICE_FILE="$REPO_ROOT/cmd/college/nsfc-radar/deploy/nsfc-radar.service"

echo "[1/4] 交叉编译无 CGO Linux 二进制..."
(cd "$REPO_ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$TMP_BIN" ./cmd/college/nsfc-radar)

echo "[2/4] 上传至 $SERVER:/srv/apps/nsfc-radar/releases/$RELEASE_ID/ ..."
ssh "${SSH_OPTS[@]}" "$SERVER" "id -u nsfc-radar >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin nsfc-radar; mkdir -p /srv/apps/nsfc-radar/releases/$RELEASE_ID /srv/apps/nsfc-radar/shared/data"
scp -q "${SSH_OPTS[@]}" "$TMP_BIN" "$SERVER:/srv/apps/nsfc-radar/releases/$RELEASE_ID/nsfc-radar"
scp -q "${SSH_OPTS[@]}" "$SERVICE_FILE" "$SERVER:/etc/systemd/system/nsfc-radar.service"
rm -f "$TMP_BIN"

echo "[3/4] 切换 current 软链并启动 nsfc-radar.service..."
ssh "${SSH_OPTS[@]}" "$SERVER" "chmod 755 /srv/apps/nsfc-radar/releases/$RELEASE_ID/nsfc-radar && \
  chown -R nsfc-radar:nsfc-radar /srv/apps/nsfc-radar/shared && \
  ln -sfn /srv/apps/nsfc-radar/releases/$RELEASE_ID /srv/apps/nsfc-radar/current && \
  systemctl daemon-reload && \
  systemctl enable nsfc-radar.service && \
  systemctl restart nsfc-radar.service && \
  for i in 1 2 3 4 5 6 7 8 9 10; do curl -fsS http://127.0.0.1:9052/healthz && break; sleep 1; done"

echo ""
echo "[4/4] nsfc-radar 云端发布完成！"

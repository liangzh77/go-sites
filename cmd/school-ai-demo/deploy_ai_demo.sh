#!/usr/bin/env bash
# Narrow, committed-source deployment. No Go service restart or database writes.
set -euo pipefail
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
commit=$(git rev-parse HEAD)
base=${1:-HEAD^} # commit whose Caddyfile/data.js must match production
host=${AI_DEMO_SSH_HOST:-root@49.232.129.114}
key=${AI_DEMO_SSH_KEY:-$HOME/.ssh/keychain_deploy_ed25519}
ssh_opts=(-i "$key" -o BatchMode=yes -o ConnectTimeout=15)
git diff --quiet HEAD -- Caddyfile data.js cmd/school-ai-demo cmd/college/citation-check/web docs/ai-demo-deployment.md
id="$(date +%Y%m%d-%H%M%S)-${commit:0:10}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive "$commit:cmd/school-ai-demo/web" | gzip >"$tmp/web.tar.gz"
git archive "$commit:cmd/college/citation-check/web" | gzip >"$tmp/citation.tar.gz"
git show "$commit:Caddyfile" >"$tmp/site.caddy"
git show "$commit:data.js" >"$tmp/data.js"
git show "$base:Caddyfile" >"$tmp/expected-site.caddy"
git show "$base:data.js" >"$tmp/expected-data.js"
remote="/tmp/ai-demo-$id"
ssh "${ssh_opts[@]}" "$host" "mkdir -m 700 '$remote'"
scp -q "${ssh_opts[@]}" "$tmp/"* "$host:$remote/"
ssh "${ssh_opts[@]}" "$host" bash -s -- "$id" "$commit" "$remote" <<'REMOTE'
set -euo pipefail
id=$1; commit=$2; stage=$3
site=/etc/caddy/sites-enabled/liangz77.cn.caddy
nav=$(readlink -f /srv/sites/liangz77.cn/current)/data.js
app=/srv/apps/ai-demo
cmp "$stage/expected-site.caddy" "$site"
cmp "$stage/expected-data.js" "$nav"
if [ -e "$app/current" ] && [ ! -L "$app/current" ]; then echo 'Refusing to replace non-symlink current'; exit 1; fi
old=$(readlink "$app/current" || true)
backup="$app/backups/$id"
release="$app/releases/$id"
mkdir -p "$backup" "$release"
cp -a "$site" "$backup/site.caddy"
cp -a "$nav" "$backup/data.js"
printf '%s\n' "$old" >"$backup/previous-target"
printf '%s\n' "$commit" >"$backup/commit"
tar -xzf "$stage/web.tar.gz" --no-same-owner -C "$release"
mkdir "$release/citation-check"
tar -xzf "$stage/citation.tar.gz" --no-same-owner -C "$release/citation-check"
for asset in citation.css citation.js; do
  ln "$release/citation-check/$asset" "$release/cases/citation-check/$asset"
done
printf '%s\n' "$commit" >"$release/REVISION"
chmod -R a+rX "$release"
caddy validate --config "$stage/site.caddy" --adapter caddyfile
rollback() {
  echo 'Deployment failed; restoring only this release changes' >&2
  cp -a "$backup/site.caddy" "$site"
  cp -a "$backup/data.js" "$nav"
  if [ -n "$old" ]; then ln -s "$old" "$app/current.rollback"; mv -Tf "$app/current.rollback" "$app/current"; else rm -f "$app/current"; fi
  caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile && systemctl reload caddy
  curl -fsS -o /dev/null https://liangz77.cn/school-ai-demo/
}
trap rollback ERR
ln -s "$release" "$app/current.next"
mv -Tf "$app/current.next" "$app/current"
if ! cmp -s "$stage/site.caddy" "$site"; then
  install -m 644 "$stage/site.caddy" "$site"
  caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
  systemctl reload caddy
fi
for path in '' cases/auto-video-editing/ cases/ai-team-transformation/ cases/manufacturing-training/ cases/procurement-quote-compare/ cases/order-po-reconciliation/ cases/manufacturing-smart-quoting/ cases/contract-collection-radar/ cases/dmv-automation/ cases/litigation-workflow/ cases/influencer-pipeline/ cases/logistics-loading/ cases/spec-coding/ cases/ecommerce-inventory-ads/ cases/trade-local-agent/ cases/industrial-procurement/ cases/customer-email/ cases/quotation/ cases/order-validation/ cases/vat-reconciliation/ cases/lesson-plan/ cases/essay-review/ cases/math-review/ cases/citation-check/ cases/nsfc-radar/ cases/figure-studio/ cases/poster-studio/ cases/motion-studio/ cases/pop-sticker-studio/ cases/ink-story-film/ cases/guizang-ppt-skill/ cases/chujiao/ app.css app.js case-nav.js cases.css cases.js favicon.svg logo.svg api/state api/templates/enrollment api/essay-review/status api/math-review/status api/citation-check/status; do
  echo "Checking /ai-demo/$path"
  curl --retry 2 -fsS -o /dev/null "https://liangz77.cn/ai-demo/$path"
done
for asset in '' citation.css citation.js studio.css account-bar.css account-bar.js; do
  curl --retry 2 -fsS -o /dev/null "https://liangz77.cn/citation-check/$asset"
done
[ "$(curl -fsS https://liangz77.cn/ai-demo/REVISION)" = "$commit" ]
[ "$(curl -s -o /dev/null -w '%{http_code}' https://liangz77.cn/ai-demo/missing-case/)" = 404 ]
[ "$(curl -s -o /dev/null -w '%{http_code}' https://liangz77.cn/school-ai-demo/)" = 308 ]
[ "$(curl -s -o /dev/null -w '%{http_code}' https://liangz77.cn/ai-demo/production/figure-studio/)" = 308 ]
[ "$(curl -s -o /dev/null -w '%{http_code}' https://liangz77.cn/ai-demo/college/citation-check/)" = 308 ]
[ "$(curl -s -o /dev/null -w '%{http_code}' https://liangz77.cn/ai-demo/school/lesson-plan.html)" = 308 ]
# Publish navigation only after the app and APIs work.
install -m 644 "$stage/data.js" "$nav"
systemctl is-active school-ai-demo school-essay-demo caddy
trap - ERR
printf 'DEPLOYED %s\nCOMMIT %s\nBACKUP %s\n' "$release" "$commit" "$backup"
REMOTE

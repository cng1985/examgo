#!/bin/sh
set -eu
cd "$(dirname "$0")"
[ "$(id -u)" = 0 ] || { echo "需要 root 权限" >&2;exit 1; }
sha256sum -c SHA256SUMS
dest=/opt/examgo
unit=/etc/systemd/system/examgo.service
if [ -f "$unit" ] && ! grep -qx 'WorkingDirectory=/opt/examgo' "$unit"; then echo "已有其他同名服务" >&2; exit 1; fi
if ! id examgo >/dev/null 2>&1; then useradd --system --home-dir /var/lib/examgo --shell /usr/sbin/nologin examgo;fi
install -d -m 0755 "$dest"
install -d -o root -g examgo -m 0750 "$dest/configs"
install -d -o examgo -g examgo -m 0700 /var/lib/examgo
[ -f /etc/examgo.env ] || { echo "请先创建 /etc/examgo.env 并配置首次启动凭据和迁移策略" >&2;exit 1; }
for file in configs/application*.yaml; do
 [ -f "$dest/$file" ] || install -g examgo -m 0640 "$file" "$dest/$file"
done
install -m 0755 examgo "$dest/examgo.new"
install -m 0755 examgo.sh "$dest/examgo.sh"
if [ -x "$dest/examgo" ];then cp -p "$dest/examgo" "$dest/examgo.previous";fi
mv "$dest/examgo.new" "$dest/examgo"
if [ -f "$unit" ];then cp -p "$unit" "$unit.previous";fi
cat >"$unit" <<'UNIT'
[Unit]
Description=ExamGo
After=network-online.target
[Service]
User=examgo
WorkingDirectory=/opt/examgo
ExecStart=/opt/examgo/examgo
Environment=APP_DATA_DIR=/var/lib/examgo APP_PROFILE=pro
EnvironmentFile=/etc/examgo.env
Restart=on-failure
NoNewPrivileges=true
UMask=0077
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable examgo
systemctl restart examgo
curl -fsS --max-time 3 --retry 15 --retry-connrefused --retry-delay 1 "${READY_URL:-http://127.0.0.1:8080/health/ready}"
systemctl is-active examgo

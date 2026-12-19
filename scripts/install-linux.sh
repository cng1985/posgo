#!/bin/sh
set -eu
cd "$(dirname "$0")"
[ "$(id -u)" -eq 0 ] && [ -d /run/systemd/system ] || { echo '需要 root 和 systemd' >&2; exit 1; }
sha256sum -c SHA256SUMS
case "$(uname -m)" in x86_64) arch=amd64;; aarch64) arch=arm64;; *) exit 1;; esac
[ "$(cat ARCH)" = "$arch" ] || exit 1
chmod +x posgo
./posgo --version
dir=/opt/posgo
unit=/etc/systemd/system/posgo.service
if [ -s run/posgo.pid ];then sh posgo.sh stop;fi
getent passwd posgo >/dev/null || useradd --system --home-dir /var/lib/posgo --shell /usr/sbin/nologin posgo
install -d -m 0755 "$dir" "$dir/configs"
install -d -o posgo -g posgo -m 0700 /var/lib/posgo
for c in configs/*.yaml; do [ -f "$dir/$c" ] || install -m 0640 -g posgo "$c" "$dir/$c";done
if [ ! -f /etc/posgo.env ];then
  install -m 0600 /dev/null /etc/posgo.env
  echo '请先在 /etc/posgo.env 配置 POS_ADMIN_PASSWORD 后重新执行，初始化成功后移除该项。' >&2
  exit 1
fi
if [ -f "$unit" ];then
  [ "$(systemctl show posgo.service -p WorkingDirectory --value)" = "$dir" ] || exit 1
  systemctl stop posgo.service
  cp -p "$unit" "$unit.previous"
fi
if [ -f "$dir/posgo" ];then cp -p "$dir/posgo" "$dir/posgo.previous";fi
install -m 0755 posgo "$dir/posgo.new"
mv "$dir/posgo.new" "$dir/posgo"
install -m 0755 posgo.sh "$dir/posgo.sh"
cat >"$unit" <<'UNIT'
[Unit]
Description=PosGo
After=network-online.target
[Service]
WorkingDirectory=/opt/posgo
ExecStart=/opt/posgo/posgo --profile pro --data-dir /var/lib/posgo
EnvironmentFile=/etc/posgo.env
User=posgo
Group=posgo
Restart=on-failure
RestartSec=5
TimeoutStopSec=45
UMask=0077
NoNewPrivileges=true
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable posgo.service
systemctl restart posgo.service
for n in $(seq 1 60); do
 if systemctl is-active --quiet posgo.service && curl --max-time 2 -fsS "${POS_READY_URL:-http://127.0.0.1:8080/health/ready}";then exit 0;fi
 sleep 1
done
echo "就绪失败，检查 journalctl -u posgo.service 和升级前备份" >&2
exit 1

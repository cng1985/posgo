#!/bin/sh
set -eu
usage(){ echo "用法: posgo.sh {start|stop|restart|status|logs}"; exit 2; }
[ "$#" = 1 ] || usage
case "$1" in start|stop|restart|status|logs) ;; *) usage;; esac
cd "$(dirname "$0")"
[ -f ./posgo ] || cd ..
base=$(pwd -P)
if [ -d /run/systemd/system ]; then
  state=$(systemctl show posgo.service -p LoadState --value) || { echo "systemd 查询失败" >&2; exit 1; }
  case "$state" in
    loaded)
      dir=$(systemctl show posgo.service -p WorkingDirectory --value)
      [ "$dir" = "$base" ] || { echo "服务属于其他目录 $dir" >&2; exit 1; }
      if [ "$1" = logs ]; then exec journalctl -u posgo.service -n 100 -f; fi
      exec systemctl --no-pager "$1" posgo.service;;
    not-found) ;;
    *) echo "服务状态异常 $state" >&2; exit 1;;
  esac
fi
umask 077
mkdir -p run logs
pidfile=run/posgo.pid
log=logs/posgo.log
if [ "$1" = logs ]; then touch "$log"; exec tail -n 100 -f "$log"; fi
exec 9>run/posgo.lock
flock -x 9
matches(){
  [ -r "$pidfile" ] || return 1
  read -r pid stamp < "$pidfile" || return 1
  case "$pid" in ''|*[!0-9]*|0|1) return 1;; esac
  [ -r "/proc/$pid/stat" ] && [ "$(readlink "/proc/$pid/exe")" = "$base/posgo" ] &&
  [ "$(awk '{print $22}' "/proc/$pid/stat")" = "$stamp" ]
}
start(){
  if matches; then echo "posgo running $pid"; return; fi
  [ -x "$base/posgo" ] || { echo "缺少 posgo" >&2; exit 1; }
  nohup "$base/posgo" </dev/null >>"$log" 2>&1 9>&- &
  pid=$!
  stamp=$(awk '{print $22}' "/proc/$pid/stat")
  printf '%s %s\n' "$pid" "$stamp" > "$pidfile"
  sleep 1
  matches || { tail -n 5 "$log" >&2; exit 1; }
  echo "posgo started $pid"
}
stop(){
  if ! matches; then
    if [ -s "$pidfile" ] && [ -n "${pid:-}" ] && [ -d "/proc/$pid" ] && [ "$(awk '{print $3}' "/proc/$pid/stat")" != Z ]; then echo "进程身份不匹配" >&2;exit 1;fi
    return 0
  fi
  kill -TERM "$pid"
  n=0
  while matches; do n=$((n+1)); [ "$n" -lt 400 ] || { echo "停止超时" >&2; exit 1; };sleep .1; done
  : >"$pidfile"
}
case "$1" in
 start) start;; stop) stop;; restart) stop; start;;
 status) if matches; then echo "posgo running $pid"; else echo "posgo stopped"; exit 3; fi;;
esac

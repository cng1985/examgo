#!/bin/sh
set -eu
usage(){ echo '用法: examgo.sh {start|stop|restart|status|logs}' >&2; exit 2; }
[ "$#" = 1 ] || usage
case "$1" in start|stop|restart|status|logs) ;; *) usage;; esac
cd "$(dirname "$0")"
if [ ! -f ./examgo ] && [ "$(basename "$PWD")" = scripts ]; then cd ..; fi
root=$(pwd -P)
if [ -d /run/systemd/system ]; then
 state=$(systemctl show -p LoadState --value examgo.service)
 if [ "$state" != not-found ]; then
  [ "$(systemctl show -p WorkingDirectory --value examgo.service)" = "$root" ] || { echo "examgo.service 工作目录不匹配" >&2; exit 1; }
  if [ "$1" = logs ]; then exec journalctl -u examgo.service -n 100 -f; fi
  exec systemctl "$1" examgo.service
 fi
fi
umask 077
mkdir -p run logs
pidfile=run/examgo.pid
log=logs/examgo.log
if [ "$1" = logs ]; then touch "$log";exec tail -n 100 -F "$log";fi
exec 9>run/control.lock
flock -x 9
running(){
 [ -f "$pidfile" ] && read -r pid stamp <"$pidfile" || return 1
 case "$pid" in ''|*[!0-9]*) return 1;; esac
 [ "$(readlink "/proc/$pid/exe" || :)" = "$root/examgo" ] &&
 [ "$(awk '{print $22}' "/proc/$pid/stat" 2>/dev/null)" = "$stamp" ]
}
start(){
 if running; then return 0;fi
 [ -x ./examgo ] || { echo '缺少 examgo 可执行文件' >&2;exit 1; }
 nohup ./examgo </dev/null >>"$log" 2>&1 9>&- &
 pid=$!
 stamp=$(awk '{print $22}' "/proc/$pid/stat")
 printf '%s %s\n' "$pid" "$stamp" >"$pidfile"
 sleep 1
 running || { echo "启动失败，请检查 $log" >&2;exit 1; }
}
stop(){
 if ! running; then return 0; fi
 kill -TERM "$pid"
 count=0
 while running; do count=$((count+1)); [ "$count" -le 30 ] || { echo "停止超时" >&2;exit 1; };sleep 1;done
 : >"$pidfile"
}
case "$1" in
 start) start;;
 stop) stop;;
 restart) stop;start;;
 status) if running;then echo "running ($pid)";else echo stopped;exit 3;fi;;
esac

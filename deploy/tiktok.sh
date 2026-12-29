#!/system/bin/sh
# Keeps the TikTok -> Beeper bridge (/root/tiktok in the Ubuntu chroot) running on the TV box.
# Installed as /data/local/chroot/tiktok.sh and started by bbrun.sh, independent of services.sh,
# so restarting the MCP gateway leaves the bridge running.
C=/data/local/chroot

while :; do
  # flock: one bridge at a time, two on one database and login would fight.
  # stdout duplicates data/logs/bridge.log; stderr holds panics and is kept for the last run.
  $C/ubu.sh run "cd /root/tiktok/data && exec flock -n ../lock ../matrix-tiktok -c config.yaml" >/dev/null 2>$C/tiktok.log
  R=$?
  echo "$(date '+%F %T') tiktok bridge exited rc=$R; retry in 10s" >>$C/supervisor.log
  sleep 10
done

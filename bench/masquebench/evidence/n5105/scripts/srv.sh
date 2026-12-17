#!/bin/sh
# Runs on the NAS as root. srv.sh start | delay <ms> | snap | restore
cd /var/services/homes/admin/mb
pid() { cat server.pid 2>/dev/null; }
case $1 in
start)
	shift
	sysctl -qw net.core.rmem_max=7500000 net.core.wmem_max=7500000
	sysctl -qw net.ipv4.tcp_wmem="4096 16384 16777216"
	p=$(pid); [ -n "$p" ] && kill $p && sleep 1
	ip link del mtun0 2>/dev/null
	nohup ./mb-srv -mode server -listen 0.0.0.0:4433 -dir . -server-cc bbr "$@" >server.log 2>&1 &
	echo $! >server.pid
	sleep 2
	ip link set mtun0 txqueuelen 10000
	cat server.pub ;;
delay)
	tc qdisc del dev eth0 root 2>/dev/null
	if [ "$2" != 0 ]; then
		tc qdisc add dev eth0 root handle 1: htb default 10
		tc class add dev eth0 parent 1: classid 1:10 htb rate 10gbit
		tc class add dev eth0 parent 1: classid 1:20 htb rate 10gbit
		tc qdisc add dev eth0 parent 1:20 handle 20: netem delay "$2"ms limit 100000
		tc filter add dev eth0 protocol ip parent 1: prio 1 u32 match ip dst 192.168.9.1/32 match ip sport 4433 0xffff flowid 1:20
	fi ;;
snap)
	r=$(awk '/^Tcp:/{getline; print $13}' /proc/net/snmp)
	t=$(awk '{print $14 + $15}' /proc/$(pid)/stat)
	q=$(tc -s qdisc show dev mtun0 | awk '/dropped/{gsub(",",""); for (i = 1; i <= NF; i++) if ($i == "dropped") s += $(i + 1)} END{print s + 0}')
	x=$(cat /sys/class/net/mtun0/statistics/tx_dropped)
	echo "$r $t $q $x" ;;
stats)
	grep stats server.log | tail -1 ;;
restore)
	p=$(pid); [ -n "$p" ] && kill $p
	tc qdisc del dev eth0 root 2>/dev/null
	sysctl -qw net.core.rmem_max=212992 net.core.wmem_max=212992
	sysctl -qw net.ipv4.tcp_wmem="4096 16384 4194304"
	tc qdisc show dev eth0 | head -1; sysctl net.core.rmem_max ;;
esac

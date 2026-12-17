#!/bin/zsh
# round.sh <tag> "<bins>" "<rtt_ms ...>" <reps> [secs]: client pinned to cores 2,3; profiles kept per run
tag=$1; bins=(${=2}); rtts=(${=3}); reps=$4; secs=${5:-20}
D=/Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105; mkdir -p $D/$tag
nas() { ssh -o BatchMode=yes admin@192.168.9.4 "sudo -n /var/services/homes/admin/mb/srv.sh $*"; }
for d in $rtts; do
	nas delay $d
	for i in $(seq $reps); do
		for spec in $bins; do
			b=${spec%%@*}; envs=""; [[ $spec == *@* ]] && envs="env ${${spec#*@}//,/ }"; n=${spec//[@=,]/_}
			nas start $SRV_ARGS | ssh root@192.168.9.1 'cat > /tmp/mb/server.pub'
			s0=(${=$(nas snap)})
			ssh root@192.168.9.1 "grep NET_RX /proc/softirqs > /tmp/mb/rx0; $envs taskset -c 2,3 start-stop-daemon -S -c nobody -x /tmp/mb/mb-$b -- -mode client -listen 192.168.9.4:4433 -dir /tmp/mb -t ${secs}s -cpuprofile /tmp/mbprof.pprof $CLIENT_ARGS 2>/dev/null | tail -1; grep NET_RX /proc/softirqs > /tmp/mb/rx1" > $D/$tag/$n-$d-$i.json
			rx=$(ssh root@192.168.9.1 'cat /tmp/mb/rx0 /tmp/mb/rx1' | awk 'NR == 1 {for (i = 2; i <= 5; i++) a[i] = $i} NR == 2 {m = 0; c = -1; for (i = 2; i <= 5; i++) {d = $i - a[i]; if (d > m) {m = d; c = i - 2}} print "rx_cpu=" c}')
			s1=(${=$(nas snap)})
			sl=$(nas stats | grep -o 'lost_declared=[0-9]*\|dg_drop_nofit=[0-9]*' | tr '\n' ' ')
			ssh root@192.168.9.1 'cat /tmp/mbprof.pprof' > $D/$tag/$n-$d-$i.pprof
			python3 - $D/$tag/$n-$d-$i.json <<PY | tee -a $D/$tag/lines.txt
import json,sys
r=json.load(open(sys.argv[1])); e=r.get('extra',{})
keys=['h3_stream_drops','quic_rcv_drops','conn_pkt_drops','mip_tcp_q_drop','mip_out_q_drop']
ex=' '.join(f"{k.replace('_drops','').replace('_drop','')}={e.get(k)}" for k in keys)
mb=r['bytes']/1e6; sysms=r.get('cpu_sys_seconds',0)*1000/mb
g=lambda k: e.get(k) or 0
pm=lambda k: f"{g(k)/mb:.0f}"
tx=g('tx_ack_only')+g('tx_dg_only')+g('tx_ack_dg')+g('tx_other')
rat=lambda a,b: f"{g(a)/g(b):.2f}" if g(b) else "-"
c=f"udp_out/MB={tx/mb:.0f} ack_only={pm('tx_ack_only')} dg_only={pm('tx_dg_only')} ack_dg={pm('tx_ack_dg')} other={pm('tx_other')} sq_backlog={rat('sq_backlog','sq_writes')} mip_out/MB={pm('mip_out')} segs/batch={rat('mip_batch_segs','mip_batches')} flush_more={pm('mip_ack_flush_more')} deferred={pm('mip_ack_deferred')} gro={rat('gro_segs','gro_msgs')}"
v=f" verified mism={r.get('mismatches',0)}" if r.get('verified') else ""
print(f"rtt=${d}ms $n run=$i{v} mbps={r['mbps']:.1f} ms/MB={r['cpu_ms_per_mb']:.2f} sys/MB={sysms:.2f} $rx cli={r['cpu_util']:.2f} srv={($s1[2]-$s0[2])/100/r['seconds']:.2f} retrans={$s1[1]-$s0[1]} tuntx={$s1[4]-$s0[4]} {ex} {c} srv:$sl")
PY
		done
	done
done
nas delay 0

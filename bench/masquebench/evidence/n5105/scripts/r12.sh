#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1,QUIC_GO_INLINE_SEND=1,MASQUE_FUSED=1,QUIC_GO_DGRAM_RCV_QUEUE=1024
for g in 2 1; do
  CLIENT_ARGS="-trace /tmp/mbtrace.out" ./round.sh r12 "r11@$E,GOMAXPROCS=$g" '30' 1 2>&1 | cut -c1-200 | tee -a r12.txt
  ssh root@192.168.9.1 'cat /tmp/mbtrace.out' > r12/trace-g$g.out
done
CLIENT_ARGS="" ./round.sh r12 "r11@$E,GOMAXPROCS=1 r11@$E" '30 0' 2 2>&1 | cut -c1-200 | tee -a r12.txt
echo DONE

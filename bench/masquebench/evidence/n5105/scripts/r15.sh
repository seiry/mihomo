#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1,QUIC_GO_INLINE_SEND=1,MASQUE_FUSED=1,QUIC_GO_DGRAM_RCV_QUEUE=1024${EXTRA:+,$EXTRA}
S='s/r15_QUIC_GO_ACK_PIGGYBACK_1_QUIC_GO_ACK_THRESHOLD_16_MIPSTACK_ACK_BATCH_4_MIPSTACK_OWNED_1_MIPSTACK_QUIET_READ_1_QUIC_GO_INLINE_SEND_1_MASQUE_FUSED_1_QUIC_GO_DGRAM_RCV_QUEUE_1024/all/'
CLIENT_ARGS="-verify -mtu 1344" SRV_ARGS="-mtu 1344" ./round.sh r15v "r15@$E" '30 100' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1344 /' | tee -a r15v.txt
for i in 1 2 3 4 5; do
  ./round.sh r15a$i "r15@$E" '30' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1280 /' | tee -a r15-30.txt
  CLIENT_ARGS="-mtu 1344" SRV_ARGS="-mtu 1344" ./round.sh r15b$i "r15@$E" '30' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1344 /' | tee -a r15-30.txt
done
for i in 1 2; do
  ./round.sh r15a0$i "r15@$E" '0' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1280 /' | tee -a r15-0.txt
  CLIENT_ARGS="-mtu 1344" SRV_ARGS="-mtu 1344" ./round.sh r15b0$i "r15@$E" '0' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1344 /' | tee -a r15-0.txt
done
./round.sh r15g "r15@$E r15@$E,GOGC=200" '30' 5 2>&1 | sed -l -E $S | tee -a r15-gogc.txt
./round.sh r15p "r15@${E/1024/2048},GOMAXPROCS=1" '100' 6 2>&1 | sed -l -E $S | tee -a r15-p1.txt
echo DONE

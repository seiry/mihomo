#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1,QUIC_GO_INLINE_SEND=1,MASQUE_FUSED=1,QUIC_GO_DGRAM_RCV_QUEUE=1024,GOGC=200
S='s/r15_QUIC_GO_ACK_PIGGYBACK_1_QUIC_GO_ACK_THRESHOLD_16_MIPSTACK_ACK_BATCH_4_MIPSTACK_OWNED_1_MIPSTACK_QUIET_READ_1_QUIC_GO_INLINE_SEND_1_MASQUE_FUSED_1_QUIC_GO_DGRAM_RCV_QUEUE_1024_GOGC_200/all/'
CLIENT_ARGS="-verify -mtu 1392" SRV_ARGS="-mtu 1392" ./round.sh r16v "r15@$E" '30 100' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1392 /' | tee -a r16v.txt
for i in 1 2 3 4 5; do
  CLIENT_ARGS="-mtu 1344" SRV_ARGS="-mtu 1344" ./round.sh r16a$i "r15@$E" '30' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1344 /' | tee -a r16-30.txt
  CLIENT_ARGS="-mtu 1392" SRV_ARGS="-mtu 1392" ./round.sh r16b$i "r15@$E" '30' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1392 /' | tee -a r16-30.txt
done
for i in 1 2; do
  CLIENT_ARGS="-mtu 1344" SRV_ARGS="-mtu 1344" ./round.sh r16a0$i "r15@$E" '0' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1344 /' | tee -a r16-0.txt
  CLIENT_ARGS="-mtu 1392" SRV_ARGS="-mtu 1392" ./round.sh r16b0$i "r15@$E" '0' 1 2>&1 | sed -l -E $S | sed -l 's/^/mtu1392 /' | tee -a r16-0.txt
done
echo DONE

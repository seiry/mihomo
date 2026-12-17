#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1,QUIC_GO_INLINE_SEND=1,MASQUE_FUSED=1,QUIC_GO_DGRAM_RCV_QUEUE=1024,GOGC=200
S='s/r17_QUIC_GO_ACK_PIGGYBACK_1_QUIC_GO_ACK_THRESHOLD_16_MIPSTACK_ACK_BATCH_4_MIPSTACK_OWNED_1_MIPSTACK_QUIET_READ_1_QUIC_GO_INLINE_SEND_1_MASQUE_FUSED_1_QUIC_GO_DGRAM_RCV_QUEUE_1024_GOGC_200/best/'
export SRV_ARGS="-mtu 1392"
CLIENT_ARGS="-verify -mtu 1392" ./round.sh r17v "r17@$E,MASQUE_UPLINK_PUSH=1" '30 100' 1 2>&1 | sed -l -E $S | tee -a r17v.txt
CLIENT_ARGS="-mtu 1392" ./round.sh r17 "r17@$E r17@$E,MASQUE_UPLINK_PUSH=1" '30' 5 2>&1 | sed -l -E $S | tee -a r17-30.txt
CLIENT_ARGS="-mtu 1392" ./round.sh r17 "r17@$E r17@$E,MASQUE_UPLINK_PUSH=1" '100' 2 2>&1 | sed -l -E $S | tee -a r17-100.txt
CLIENT_ARGS="-mtu 1392 -trace /tmp/mbtrace.out" ./round.sh r17t "r17@$E,MASQUE_UPLINK_PUSH=1" '30' 1 2>&1 | sed -l -E $S | tee -a r17t.txt
ssh root@192.168.9.1 'cat /tmp/mbtrace.out' > r17t/trace-push.out
echo DONE

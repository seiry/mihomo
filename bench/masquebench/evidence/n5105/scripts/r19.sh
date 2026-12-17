#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1,QUIC_GO_INLINE_SEND=1,MASQUE_FUSED=1,QUIC_GO_DGRAM_RCV_QUEUE=1024,MASQUE_UPLINK_PUSH=1
for spec in "30 4" "0 3" "100 3"; do
  d=${spec% *}; n=${spec#* }
  for i in $(seq $n); do
    SRV_ARGS="-mtu 1280" CLIENT_ARGS="-mtu 1280" ./round.sh r19o$d$i "orig" "$d" 1 2>&1 | sed -l 's/^/orig /' | tee -a r19.txt
    SRV_ARGS="-mtu 1280" CLIENT_ARGS="-mtu 1280" ./round.sh r19c$d$i "r18@$E" "$d" 1 2>&1 | sed -l -E 's/^/code /; s/r18_[A-Z0-9_]*//' | tee -a r19.txt
    SRV_ARGS="-mtu 1392" CLIENT_ARGS="-mtu 1392" ./round.sh r19b$d$i "r18@$E,GOGC=200" "$d" 1 2>&1 | sed -l -E 's/^/best /; s/r18_[A-Z0-9_]*//' | tee -a r19.txt
  done
done
echo DONE

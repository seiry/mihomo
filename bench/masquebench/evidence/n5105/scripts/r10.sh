#!/bin/zsh
cd /Users/seiry/.claude/jobs/1d3b6ab7/tmp/n5105
E=QUIC_GO_ACK_PIGGYBACK=1,QUIC_GO_ACK_THRESHOLD=16,MIPSTACK_ACK_BATCH=4,MIPSTACK_OWNED=1,MIPSTACK_QUIET_READ=1
CLIENT_ARGS=-verify ./round.sh r10v "r10@$E,QUIC_GO_INLINE_SEND=1" '30 100' 1 2>&1 | cut -c1-260 > r10v.txt
./round.sh r10 "r10@$E r10@$E,QUIC_GO_INLINE_SEND=1" '30' 5 2>&1 > r10-30.txt
./round.sh r10 "r10@$E r10@$E,QUIC_GO_INLINE_SEND=1" '0' 3 2>&1 > r10-0.txt
echo DONE

//go:build exp

package main

import (
	"fmt"

	"github.com/metacubex/quic-go"
)

func init() {
	extraStats = func() map[string]int64 {
		m := map[string]int64{"quic_rcv_drops": quic.DatagramRcvDrops.Load()}
		return m
	}
}

func init() {
	serverExtra = func() string {
		return fmt.Sprintf("dg_packed=%d dg_drop_nofit=%d dg_drop_peek=%d dg_rcvd=%d srv_h3drop=%d srv_quicdrop=%d srv_connpkt_drop=%d lost_declared=%d",
			quic.DatagramPacked.Load(), quic.DatagramDropNoFit.Load(), quic.DatagramDropPeek.Load(), quic.DatagramRcvd.Load(),
			quic.StreamDatagramDrops.Load(), quic.DatagramRcvDrops.Load(), quic.ConnPacketQueueDrops.Load(), quic.PacketsDeclaredLost.Load())
	}
}

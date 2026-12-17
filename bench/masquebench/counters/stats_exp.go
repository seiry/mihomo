//go:build exp

package main

import (
	"fmt"

	"github.com/metacubex/mipstack"
	"github.com/metacubex/quic-go"
)

func init() {
	extraStats = func() map[string]int64 {
		m := map[string]int64{"quic_rcv_drops": quic.DatagramRcvDrops.Load(), "h3_stream_drops": quic.StreamDatagramDrops.Load(), "conn_pkt_drops": quic.ConnPacketQueueDrops.Load(), "dg_rcvd": quic.DatagramRcvd.Load(), "dg_packed": quic.DatagramPacked.Load(), "dg_drop_nofit": quic.DatagramDropNoFit.Load(), "dg_drop_peek": quic.DatagramDropPeek.Load(), "dg_direct": quic.DatagramDirect.Load(), "gro_msgs": quic.GROMessages.Load(), "gro_segs": quic.GROSegments.Load(), "gro_max": quic.GROMaxSegments.Load(), "gro_trunc": quic.GROTruncated.Load(), "gro_oversize": quic.GROOversize.Load(), "tx_ack_only": quic.TxAckOnly.Load(), "tx_dg_only": quic.TxDatagramOnly.Load(), "tx_ack_dg": quic.TxAckDatagram.Load(), "tx_other": quic.TxOther.Load(), "sq_writes": quic.SendQueueWrites.Load(), "sq_backlog": quic.SendQueueBacklog.Load(), "inline_sends": quic.InlineSendWrites.Load(), "inline_fallback": quic.InlineSendFallbacks.Load(), "fused_dg": quic.FusedDatagrams.Load(), "mip_batches": mipstack.ActorBatches.Load(), "mip_batch_segs": mipstack.ActorBatchSegments.Load(), "mip_ack_flush": mipstack.ACKFlushInBatch.Load(), "mip_ack_flush_more": mipstack.ACKFlushWithMoreQueued.Load(), "mip_ack_deferred": mipstack.ACKDeferred.Load(), "mip_ack_deferred_flush": mipstack.ACKDeferredFlush.Load(), "mip_owned": mipstack.OwnedSegments.Load(), "mip_read_quiet": mipstack.ReadWakeSuppressed.Load(), "mip_quiet_exit": mipstack.QuietReadExits.Load(), "mip_notify": mipstack.OutputNotifies.Load()}
		if s := mipstack.LastStack.Load(); s != nil {
			st := s.Stats()
			m["mip_in"] = int64(st.InboundPackets)
			m["mip_in_drop"] = int64(st.InboundDroppedPackets)
			m["mip_tcp_q_drop"] = int64(st.TCPInboundQueueDrops)
			m["mip_tcp_invalid"] = int64(st.TCPInvalidSegments)
			m["mip_out"] = int64(st.OutboundPackets)
			m["mip_out_q_drop"] = int64(st.OutboundQueueDrops)
		}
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

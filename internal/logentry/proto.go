package logentry

import pb "github.com/irfan-iiitr/log-tailer/internal/proto"

// ToProto converts a received log entry into the gRPC wire format.
// seq is assigned by the agent shipper when forwarding to the collector.
func ToProto(e Entry, agentID, hostname string, seq int64) *pb.LogLine {
	return &pb.LogLine{
		AgentId:   agentID,
		Hostname:  hostname,
		Service:   e.Service,
		Level:     e.Level,
		Content:   e.Message,
		Timestamp: e.Timestamp,
		Seq:       seq,
	}
}

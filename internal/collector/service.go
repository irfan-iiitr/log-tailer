package collector

import (
	"fmt"
	"io"
	"time"

	pb "github.com/irfan-iiitr/log-tailer/internal/proto"
	"google.golang.org/grpc"
)

// Service implements the LogCollector gRPC API.
type Service struct {
	pb.UnimplementedLogCollectorServer
}

// New returns a collector service ready to register on a gRPC server.
func New() *Service {
	return &Service{}
}

// StreamLogs reads log lines from an agent and sends an ack after each one.
func (s *Service) StreamLogs(stream grpc.BidiStreamingServer[pb.LogLine, pb.Ack]) error {
	for {
		line, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		fmt.Println(formatLine(line))

		if err := stream.Send(&pb.Ack{LastSeq: line.Seq}); err != nil {
			return err
		}
	}
}

func formatLine(line *pb.LogLine) string {
	ts := time.UnixMilli(line.Timestamp).Format(time.RFC3339)
	host := line.Hostname
	if host == "" {
		host = line.AgentId
	}
	return fmt.Sprintf("%s [%s] %s/%s: %s", ts, line.Level, host, line.Service, line.Content)
}

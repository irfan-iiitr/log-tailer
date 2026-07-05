// Agent entrypoint: receives logs from mock apps over HTTP, filters them,
// and forwards matching lines to the collector over gRPC.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/irfan-iiitr/log-tailer/internal/logentry"
	"github.com/irfan-iiitr/log-tailer/internal/receiver"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address for incoming logs")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Buffered so brief bursts from multiple mock apps don't block HTTP handlers.
	entries := make(chan logentry.Entry, 256)

	go func() {
		for entry := range entries {
			fmt.Println(logentry.FormatPlain(entry))
		}
	}()

	srv := receiver.New(*addr, entries)
	if err := srv.Run(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
	close(entries)
}

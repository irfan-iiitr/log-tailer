// mockapp simulates one or more services that emit logs.
// Each service runs in its own goroutine and prints to stdout.
// Later milestones will POST these logs to the agent instead.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/irfan-iiitr/log-tailer/internal/emitter"
)

func main() {
	servicesFlag := flag.String("services", "api,worker,auth", "comma-separated service names to simulate")
	interval := flag.Duration("interval", 800*time.Millisecond, "time between log lines per service")
	jsonServices := flag.String("json", "worker", "comma-separated services that emit JSON instead of plain text")
	flag.Parse()

	services := splitTrim(*servicesFlag)
	if len(services) == 0 {
		log.Fatal("at least one service name is required")
	}

	jsonSet := make(map[string]bool)
	for _, s := range splitTrim(*jsonServices) {
		jsonSet[s] = true
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup
	for _, name := range services {
		wg.Add(1)
		go func(service string) {
			defer wg.Done()
			runEmitter(ctx, service, *interval, jsonSet[service])
		}(name)
	}

	log.Printf("mockapp started: services=%v interval=%s", services, interval)
	wg.Wait()
}

func runEmitter(ctx context.Context, service string, interval time.Duration, asJSON bool) {
	em := emitter.New(service)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Stagger startups so services don't all print at once.
	jitter := time.Duration(len(service)*100) * time.Millisecond
	select {
	case <-ctx.Done():
		return
	case <-time.After(jitter):
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			entry := em.Generate()
			if asJSON {
				line, err := emitter.FormatJSON(entry)
				if err != nil {
					log.Printf("[%s] encode error: %v", service, err)
					continue
				}
				fmt.Println(string(line))
			} else {
				fmt.Println(emitter.FormatPlain(entry))
			}
		}
	}
}

func splitTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

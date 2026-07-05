// mockapp simulates one or more services that emit logs.
// With --agent set, logs are POSTed to the agent; otherwise they print to stdout.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/irfan-iiitr/log-tailer/internal/emitter"
	"github.com/irfan-iiitr/log-tailer/internal/logentry"
)

func main() {
	servicesFlag := flag.String("services", "api,worker,auth", "comma-separated service names to simulate")
	interval := flag.Duration("interval", 800*time.Millisecond, "time between log lines per service")
	jsonServices := flag.String("json", "worker", "comma-separated services that emit JSON instead of plain text")
	agentURL := flag.String("agent", "", "agent ingest URL (e.g. http://localhost:8080/logs); stdout if empty")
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

	client := &http.Client{Timeout: 5 * time.Second}

	var wg sync.WaitGroup
	for _, name := range services {
		wg.Add(1)
		go func(service string) {
			defer wg.Done()
			runEmitter(ctx, client, service, *interval, jsonSet[service], *agentURL)
		}(name)
	}

	dest := "stdout"
	if *agentURL != "" {
		dest = *agentURL
	}
	log.Printf("mockapp started: services=%v interval=%s dest=%s", services, interval, dest)
	wg.Wait()
}

func runEmitter(ctx context.Context, client *http.Client, service string, interval time.Duration, asJSON bool, agentURL string) {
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
			if agentURL != "" {
				if err := postLog(ctx, client, agentURL, entry); err != nil {
					log.Printf("[%s] post error: %v", service, err)
				}
				continue
			}
			if asJSON {
				line, err := logentry.MarshalJSON(entry)
				if err != nil {
					log.Printf("[%s] encode error: %v", service, err)
					continue
				}
				fmt.Println(string(line))
			} else {
				fmt.Println(logentry.FormatPlain(entry))
			}
		}
	}
}

func postLog(ctx context.Context, client *http.Client, url string, entry logentry.Entry) error {
	body, err := logentry.MarshalJSON(entry)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("agent returned %s", resp.Status)
	}
	return nil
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

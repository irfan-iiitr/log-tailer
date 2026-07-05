package receiver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/irfan-iiitr/log-tailer/internal/logentry"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// Server accepts log POSTs from mock apps and forwards them on Out.
type Server struct {
	addr   string
	out    chan<- logentry.Entry
	server *http.Server
}

// New creates an HTTP server that listens on addr (e.g. ":8080").
// out receives every valid log entry; give it a buffered channel if producers burst.
func New(addr string, out chan<- logentry.Entry) *Server {
	s := &Server{addr: addr, out: out}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /logs", s.handleLogs)
	s.server = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// Run starts the HTTP server and blocks until ctx is cancelled, then shuts down gracefully.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		log.Printf("agent listening on http://localhost%s/logs", s.addr)
		errCh <- s.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.server.Shutdown(shutdownCtx)
		return ctx.Err()
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer body.Close()

	raw, err := io.ReadAll(body)
	if err != nil {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}

	var entry logentry.Entry
	if err := json.Unmarshal(raw, &entry); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if entry.Service == "" || entry.Message == "" {
		http.Error(w, "service and message are required", http.StatusBadRequest)
		return
	}
	if entry.Timestamp == 0 {
		entry.Timestamp = time.Now().UnixMilli()
	}

	select {
	case s.out <- entry:
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, "ok")
	default:
		// Channel full — agent is falling behind; tell the sender to slow down or buffer later.
		http.Error(w, "agent busy", http.StatusServiceUnavailable)
	}
}

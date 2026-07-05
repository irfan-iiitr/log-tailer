package emitter

import (
	"math/rand"
	"time"

	"github.com/irfan-iiitr/log-tailer/internal/logentry"
)

// Emitter generates realistic fake log lines for one named service.
type Emitter struct {
	service string
	rng     *rand.Rand
}

// New creates an emitter for the given service name (e.g. "api", "worker").
func New(service string) *Emitter {
	return &Emitter{
		service: service,
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Generate creates one random log entry with the current timestamp.
func (e *Emitter) Generate() logentry.Entry {
	level := e.pickLevel()
	return logentry.Entry{
		Service:   e.service,
		Level:     level,
		Message:   e.pickMessage(level),
		Timestamp: time.Now().UnixMilli(),
	}
}

func (e *Emitter) pickLevel() string {
	// Weighted toward INFO so the stream looks like a real app.
	switch e.rng.Intn(10) {
	case 0, 1:
		return "ERROR"
	case 2, 3:
		return "WARN"
	default:
		return "INFO"
	}
}

func (e *Emitter) pickMessage(level string) string {
	var pool []string
	switch level {
	case "ERROR":
		pool = []string{
			"connection refused to database",
			"request timeout after 30s",
			"failed to parse JSON body",
			"unhandled panic in handler",
		}
	case "WARN":
		pool = []string{
			"slow query took 2.3s",
			"retry attempt 2 of 3",
			"deprecated endpoint called",
			"cache miss for key user:42",
		}
	default:
		pool = []string{
			"request completed status=200",
			"user logged in",
			"cache hit for key session:abc",
			"health check ok",
		}
	}
	return pool[e.rng.Intn(len(pool))]
}

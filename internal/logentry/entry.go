package logentry

import (
	"encoding/json"
	"fmt"
	"time"
)

// Entry is the JSON payload mock apps POST to the agent and agents forward downstream.
type Entry struct {
	Service   string `json:"service"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// FormatPlain returns a traditional single-line log string for terminal output.
func FormatPlain(e Entry) string {
	ts := time.UnixMilli(e.Timestamp).Format(time.RFC3339)
	return fmt.Sprintf("%s [%s] %s: %s", ts, e.Level, e.Service, e.Message)
}

// MarshalJSON encodes the entry as a single JSON object.
func MarshalJSON(e Entry) ([]byte, error) {
	return json.Marshal(e)
}

package filter

import (
	"regexp"
	"strings"
)

// Filter decides whether a log entry should be forwarded.
// Empty pattern allows everything. Valid regex uses regex; otherwise substring match.
type Filter struct {
	allowAll  bool
	re        *regexp.Regexp
	substring string
}

// New builds a filter from pattern. Empty pattern matches all entries.
func New(pattern string) (*Filter, error) {
	if pattern == "" {
		return &Filter{allowAll: true}, nil
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		// Not valid regex — treat as plain substring (e.g. "ERROR").
		return &Filter{substring: pattern}, nil
	}
	return &Filter{re: re}, nil
}

// Allow reports whether an entry passes the filter.
// Checks level, message, and service — any match is enough.
func (f *Filter) Allow(level, message, service string) bool {
	if f.allowAll {
		return true
	}
	for _, text := range []string{level, message, service} {
		if f.matches(text) {
			return true
		}
	}
	return false
}

func (f *Filter) matches(text string) bool {
	if f.re != nil {
		return f.re.MatchString(text)
	}
	return strings.Contains(text, f.substring)
}

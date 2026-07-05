package filter

import "testing"

func TestNew_emptyPatternAllowsAll(t *testing.T) {
	f, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if !f.Allow("INFO", "hello", "api") {
		t.Fatal("expected empty filter to allow all")
	}
}

func TestAllow_substring(t *testing.T) {
	f, err := New("ERROR")
	if err != nil {
		t.Fatal(err)
	}

	if !f.Allow("ERROR", "ok", "api") {
		t.Fatal("expected match on level")
	}
	if f.Allow("INFO", "all good", "api") {
		t.Fatal("expected no match")
	}
}

func TestAllow_regex(t *testing.T) {
	f, err := New("ERROR|WARN")
	if err != nil {
		t.Fatal(err)
	}

	if !f.Allow("WARN", "slow query", "worker") {
		t.Fatal("expected WARN to match")
	}
	if f.Allow("INFO", "done", "api") {
		t.Fatal("expected INFO to be rejected")
	}
}

func TestAllow_invalidRegexFallsBackToSubstring(t *testing.T) {
	f, err := New("connection refused")
	if err != nil {
		t.Fatal(err)
	}

	if !f.Allow("ERROR", "connection refused to database", "api") {
		t.Fatal("expected substring match in message")
	}
}

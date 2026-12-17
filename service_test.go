package mathcaptcha

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestServiceNewChallengeAndVerify(t *testing.T) {
	const seed = 7
	expected := GenerateProblem(rand.New(rand.NewSource(seed)))
	svc := New(Options{
		TTL: 5 * time.Second,
		RNG: rand.New(rand.NewSource(seed)),
	})
	challenge, err := svc.NewChallenge()
	if err != nil {
		t.Fatalf("NewChallenge: %v", err)
	}
	if len(challenge.ID) != 32 {
		t.Fatalf("challenge ID length = %d, want 32 hex chars", len(challenge.ID))
	}
	if challenge.ExpiresIn != 5 {
		t.Fatalf("ExpiresIn = %d, want 5", challenge.ExpiresIn)
	}
	if challenge.SVG != expected.SVG {
		t.Fatal("deterministic RNG should produce the expected problem")
	}
	if strings.Contains(challenge.SVG, fmt.Sprintf(">%d</text>", expected.Answer)) && !strings.Contains(challenge.SVG, "?") {
		t.Fatal("challenge must still be a question")
	}
	answer := strconv.Itoa(expected.Answer)
	if !svc.Verify(challenge.ID, " "+answer+" ") {
		t.Fatal("correct answer should pass")
	}
	if svc.Verify(challenge.ID, answer) {
		t.Fatal("a challenge ID must only be used once")
	}
}

func TestServiceWrongAnswerConsumesChallenge(t *testing.T) {
	now := time.Unix(1000, 0)
	svc := New(Options{TTL: 5 * time.Second, Now: func() time.Time { return now }})
	svc.mu.Lock()
	id, err := svc.issueLocked("42")
	svc.mu.Unlock()
	if err != nil {
		t.Fatalf("issueLocked: %v", err)
	}
	if svc.Verify(id, "41") {
		t.Fatal("wrong answer must not pass")
	}
	if svc.Verify(id, "42") {
		t.Fatal("a wrong attempt must consume the challenge to block brute force")
	}
}

func TestServiceExpiry(t *testing.T) {
	now := time.Unix(1000, 0)
	svc := New(Options{TTL: 5 * time.Second, Now: func() time.Time { return now }})
	svc.mu.Lock()
	id, err := svc.issueLocked("42")
	svc.mu.Unlock()
	if err != nil {
		t.Fatalf("issueLocked: %v", err)
	}
	now = now.Add(6 * time.Second)
	if svc.Verify(id, "42") {
		t.Fatal("expired challenge must not pass")
	}
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.entries) != 0 {
		t.Fatalf("expired entries should be cleaned up, got %d", len(svc.entries))
	}
}

func TestServiceCapsEntries(t *testing.T) {
	svc := New(Options{TTL: time.Minute, MaxEntries: 5})
	for i := 0; i < 20; i++ {
		svc.mu.Lock()
		_, err := svc.issueLocked("42")
		svc.mu.Unlock()
		if err != nil {
			t.Fatalf("issueLocked: %v", err)
		}
	}
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.entries) > 5 {
		t.Fatalf("entries should be capped at 5, got %d", len(svc.entries))
	}
}

func TestServiceDefaultsAndTTLSeconds(t *testing.T) {
	svc := New(Options{TTL: 1500 * time.Millisecond})
	if svc.TTL() != 1500*time.Millisecond {
		t.Fatalf("TTL() = %v, want 1.5s", svc.TTL())
	}
	challenge, err := svc.NewChallenge()
	if err != nil {
		t.Fatalf("NewChallenge: %v", err)
	}
	if challenge.ExpiresIn != 2 {
		t.Fatalf("ExpiresIn should round up to 2 seconds, got %d", challenge.ExpiresIn)
	}
	if got := New(Options{}).TTL(); got != DefaultTTL {
		t.Fatalf("default TTL = %v, want %v", got, DefaultTTL)
	}
}

func TestParseAnswer(t *testing.T) {
	if n, ok := ParseAnswer(" 42 "); !ok || n != 42 {
		t.Fatalf("want 42, got %d ok=%v", n, ok)
	}
	if n, ok := ParseAnswer("-7"); !ok || n != -7 {
		t.Fatalf("want -7, got %d ok=%v", n, ok)
	}
	for _, raw := range []string{"", "abc", "3.5", "1e3", "99999999999999"} {
		if _, ok := ParseAnswer(raw); ok {
			t.Fatalf("invalid answer %q must be rejected", raw)
		}
	}
}

func TestSVGDataURI(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"></svg>`
	uri := SVGDataURI(svg)
	const prefix = "data:image/svg+xml;base64,"
	if !strings.HasPrefix(uri, prefix) {
		t.Fatalf("unexpected data URI prefix: %q", uri)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, prefix))
	if err != nil || string(raw) != svg {
		t.Fatalf("data URI does not round-trip SVG: %v", err)
	}
}

func TestUnknownAndEmptyIDs(t *testing.T) {
	svc := New(Options{})
	if svc.Verify("", "42") || svc.Verify("missing", "42") {
		t.Fatal("unknown or empty challenge ID must not verify")
	}
}

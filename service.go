package mathcaptcha

import (
	crand "crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	mathrand "math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultTTL is used when Options.TTL is not set.
	DefaultTTL = 2 * time.Minute
	// DefaultMaxEntries bounds memory use when Options.MaxEntries is not set.
	DefaultMaxEntries = 4096
)

// Challenge is the public part of a generated captcha. It never contains the
// expected answer.
type Challenge struct {
	ID        string `json:"captcha_id"`
	SVG       string `json:"svg"`
	ExpiresIn int    `json:"expires_in"` // seconds
}

// Options configures a Service. Zero values use sensible defaults.
type Options struct {
	TTL        time.Duration
	MaxEntries int
	// Now is injectable for tests; nil uses time.Now.
	Now func() time.Time
	// RNG is injectable for deterministic tests. It is only accessed while
	// the service mutex is held. Nil seeds each challenge from crypto/rand.
	RNG *mathrand.Rand
}

type challengeEntry struct {
	answer    string
	expiresAt time.Time
}

// Service generates math captcha challenges and verifies their answers.
// It is an in-memory, concurrency-safe store: each challenge is one-time use,
// expires after the configured TTL, and the total number of entries is capped.
//
// For a multi-instance deployment, keep sessions on the same instance or put
// the same answer-plus-expiry state in a shared store such as Redis.
type Service struct {
	mu         sync.Mutex
	entries    map[string]challengeEntry
	now        func() time.Time
	ttl        time.Duration
	maxEntries int
	rng        *mathrand.Rand
}

// New creates a standalone captcha service.
func New(opts Options) *Service {
	ttl := opts.TTL
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	maxEntries := opts.MaxEntries
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		entries:    make(map[string]challengeEntry),
		now:        now,
		ttl:        ttl,
		maxEntries: maxEntries,
		rng:        opts.RNG,
	}
}

// TTL returns the configured challenge lifetime.
func (s *Service) TTL() time.Duration {
	return s.ttl
}

// NewRNG returns a RNG seeded from crypto/rand, falling back to the clock when
// the operating system entropy source is unavailable.
func NewRNG() *mathrand.Rand {
	var raw [8]byte
	if _, err := crand.Read(raw[:]); err == nil {
		return mathrand.New(mathrand.NewSource(int64(binary.BigEndian.Uint64(raw[:]))))
	}
	return mathrand.New(mathrand.NewSource(time.Now().UnixNano()))
}

// NewChallenge issues a new math problem and stores its answer server-side.
// The returned Challenge has a random, one-time ID, an SVG problem statement
// and its lifetime in seconds.
func (s *Service) NewChallenge() (Challenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rng := s.rng
	if rng == nil {
		rng = NewRNG()
	}
	problem := GenerateProblem(rng)
	id, err := s.issueLocked(strconv.Itoa(problem.Answer))
	if err != nil {
		return Challenge{}, err
	}
	seconds := int((s.ttl + time.Second - 1) / time.Second)
	return Challenge{ID: id, SVG: problem.SVG, ExpiresIn: seconds}, nil
}

// Verify checks an answer and always consumes the challenge, whether the
// answer is right or wrong. This prevents repeated guessing against one ID.
// Parse failures and expired or unknown IDs return false.
func (s *Service) Verify(id, rawAnswer string) bool {
	id = strings.TrimSpace(id)
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	s.cleanupLocked(now)
	entry, ok := s.entries[id]
	if !ok {
		return false
	}
	delete(s.entries, id)
	candidate, ok := ParseAnswer(rawAnswer)
	if !ok {
		return false
	}
	expected := strconv.Itoa(candidate)
	return subtle.ConstantTimeCompare([]byte(entry.answer), []byte(expected)) == 1
}

// ParseAnswer parses the integer answer accepted by Verify. It trims spaces,
// accepts an optional sign, and rejects empty strings, decimals and exponents.
func ParseAnswer(raw string) (int, bool) {
	text := strings.TrimSpace(raw)
	if text == "" || len(text) > 12 {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return n, true
}

// SVGDataURI encodes an SVG document as a data URI suitable for an <img src>.
func SVGDataURI(svg string) string {
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

func (s *Service) cleanupLocked(now time.Time) {
	for id, entry := range s.entries {
		if now.After(entry.expiresAt) {
			delete(s.entries, id)
		}
	}
}

func (s *Service) issueLocked(answer string) (string, error) {
	raw := make([]byte, 16)
	if _, err := crand.Read(raw); err != nil {
		return "", fmt.Errorf("mathcaptcha: generate challenge id: %w", err)
	}
	id := hex.EncodeToString(raw)

	now := s.now()
	s.cleanupLocked(now)
	if len(s.entries) >= s.maxEntries {
		var oldestID string
		var oldest time.Time
		for key, entry := range s.entries {
			if oldestID == "" || entry.expiresAt.Before(oldest) {
				oldestID, oldest = key, entry.expiresAt
			}
		}
		delete(s.entries, oldestID)
	}
	s.entries[id] = challengeEntry{answer: answer, expiresAt: now.Add(s.ttl)}
	return id, nil
}

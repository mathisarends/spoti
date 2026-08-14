package spotify

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestNewPKCEPairChallengeMatchesVerifier(t *testing.T) {
	pair, err := newPKCEPair()
	if err != nil {
		t.Fatalf("newPKCEPair() error = %v", err)
	}
	if pair.Verifier == "" || pair.Challenge == "" {
		t.Fatalf("newPKCEPair() = %+v, want non-empty fields", pair)
	}

	sum := sha256.Sum256([]byte(pair.Verifier))
	want := base64.RawURLEncoding.EncodeToString(sum[:])
	if pair.Challenge != want {
		t.Errorf("Challenge = %q, want %q", pair.Challenge, want)
	}
}

func TestNewPKCEPairIsRandom(t *testing.T) {
	a, err := newPKCEPair()
	if err != nil {
		t.Fatalf("newPKCEPair() error = %v", err)
	}
	b, err := newPKCEPair()
	if err != nil {
		t.Fatalf("newPKCEPair() error = %v", err)
	}
	if a.Verifier == b.Verifier {
		t.Error("two calls to newPKCEPair() produced the same verifier")
	}
}

func TestRandomStateIsRandomAndNonEmpty(t *testing.T) {
	a, err := randomState()
	if err != nil {
		t.Fatalf("randomState() error = %v", err)
	}
	b, err := randomState()
	if err != nil {
		t.Fatalf("randomState() error = %v", err)
	}
	if a == "" {
		t.Error("randomState() returned empty string")
	}
	if a == b {
		t.Error("two calls to randomState() produced the same value")
	}
}

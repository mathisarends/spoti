package spotify

import "testing"

func TestScopesNonEmptyAndUnique(t *testing.T) {
	if len(Scopes) == 0 {
		t.Fatal("Scopes is empty")
	}
	seen := make(map[string]bool, len(Scopes))
	for _, s := range Scopes {
		if s == "" {
			t.Error("Scopes contains an empty entry")
		}
		if seen[s] {
			t.Errorf("Scopes contains duplicate entry %q", s)
		}
		seen[s] = true
	}
}

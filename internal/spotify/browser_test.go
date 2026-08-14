package spotify

import "testing"

func TestOpenBrowserIsStubbable(t *testing.T) {
	orig := openBrowser
	t.Cleanup(func() { openBrowser = orig })

	var gotURL string
	openBrowser = func(url string) error {
		gotURL = url
		return nil
	}

	if err := openBrowser("https://example.com"); err != nil {
		t.Fatalf("openBrowser() error = %v", err)
	}
	if gotURL != "https://example.com" {
		t.Errorf("gotURL = %q", gotURL)
	}
}

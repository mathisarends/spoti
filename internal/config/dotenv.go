package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadDotEnv loads app credentials and the profile directory before commands select their profile.
func LoadDotEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		switch key {
		case "SPOTI_CLIENT_ID", "SPOTI_CLIENT_SECRET", "SPOTI_REDIRECT_URI", "SPOTI_CONFIG_DIR":
		default:
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, value)
		}
	}
	_ = scanner.Err()
}

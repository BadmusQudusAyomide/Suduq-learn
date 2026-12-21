package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadDotEnv loads only unset variables, keeping shell/CI configuration authoritative.
func LoadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil { if os.IsNotExist(err) { return nil }; return err }
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		parts := strings.SplitN(line, "=", 2); if len(parts) != 2 { continue }
		key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" { _ = os.Setenv(key, strings.Trim(value, "\"'")) }
	}
	return scanner.Err()
}

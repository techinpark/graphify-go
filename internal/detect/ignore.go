package detect

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// LoadIgnorePatterns reads a .graphifyignore file and returns patterns.
func LoadIgnorePatterns(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var patterns []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}

	return patterns, scanner.Err()
}

// matchesIgnore checks if a relative path matches any ignore pattern.
func matchesIgnore(relPath, name string, patterns []string) bool {
	for _, p := range patterns {
		// Match against full relative path
		if matched, _ := filepath.Match(p, relPath); matched {
			return true
		}
		// Match against filename alone
		if matched, _ := filepath.Match(p, name); matched {
			return true
		}
		// Match against any path segment
		parts := strings.Split(relPath, string(filepath.Separator))
		for _, part := range parts {
			if matched, _ := filepath.Match(p, part); matched {
				return true
			}
		}
		// Handle directory patterns like "vendor/"
		trimmed := strings.TrimSuffix(p, "/")
		if trimmed != p {
			for _, part := range parts {
				if part == trimmed {
					return true
				}
			}
		}
	}
	return false
}

package store

import (
	"path/filepath"
	"strings"
)

func normalizeKey(key string) string {
	return strings.ReplaceAll(key, "/", "-")
}

func statePath(dir string) string {
	return filepath.Join(dir, "state.json")
}

func auditPath(dir string) string {
	return filepath.Join(dir, "audit.jsonl")
}

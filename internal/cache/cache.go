package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/techinpark/graphify-go/internal/graph"
)

// FileHash computes SHA256(file_contents + \x00 + resolved_path) for cache keying.
func FileHash(filePath string) (string, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	h := sha256.New()
	h.Write(data)
	h.Write([]byte{0x00})
	h.Write([]byte(absPath))

	return hex.EncodeToString(h.Sum(nil)), nil
}

// Dir returns the cache directory, creating it if needed.
func Dir(root string) (string, error) {
	dir := filepath.Join(root, "graphify-out", "cache")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// cacheEntry stores per-file extraction results.
type cacheEntry struct {
	Nodes      []graph.Node      `json:"nodes"`
	Edges      []graph.Edge      `json:"edges"`
	Hyperedges []graph.Hyperedge `json:"hyperedges,omitempty"`
}

// Load attempts to load a cached extraction for a file.
// Returns nil if cache miss.
func Load(filePath, root string) (*graph.Extraction, error) {
	hash, err := FileHash(filePath)
	if err != nil {
		return nil, err
	}

	dir, err := Dir(root)
	if err != nil {
		return nil, err
	}

	cachePath := filepath.Join(dir, hash+".json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // cache miss
		}
		return nil, err
	}

	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("parse cache %s: %w", cachePath, err)
	}

	return &graph.Extraction{
		Nodes:      entry.Nodes,
		Edges:      entry.Edges,
		Hyperedges: entry.Hyperedges,
	}, nil
}

// Save writes an extraction result to the cache atomically.
func Save(filePath, root string, ext *graph.Extraction) error {
	hash, err := FileHash(filePath)
	if err != nil {
		return err
	}

	dir, err := Dir(root)
	if err != nil {
		return err
	}

	entry := cacheEntry{
		Nodes:      ext.Nodes,
		Edges:      ext.Edges,
		Hyperedges: ext.Hyperedges,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal cache: %w", err)
	}

	tmpPath := filepath.Join(dir, hash+".tmp")
	finalPath := filepath.Join(dir, hash+".json")

	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}

	return os.Rename(tmpPath, finalPath)
}

// CheckSemanticCache checks which files are cached and which need extraction.
// Returns cached extraction data and list of uncached file paths.
func CheckSemanticCache(files []string, root string) (cached *graph.Extraction, uncached []string, err error) {
	cached = &graph.Extraction{}

	for _, f := range files {
		ext, err := Load(f, root)
		if err != nil {
			uncached = append(uncached, f)
			continue
		}
		if ext == nil {
			uncached = append(uncached, f)
			continue
		}
		cached.Nodes = append(cached.Nodes, ext.Nodes...)
		cached.Edges = append(cached.Edges, ext.Edges...)
		cached.Hyperedges = append(cached.Hyperedges, ext.Hyperedges...)
	}

	return cached, uncached, nil
}

// Clear removes all cache files.
func Clear(root string) error {
	dir := filepath.Join(root, "graphify-out", "cache")
	return os.RemoveAll(dir)
}

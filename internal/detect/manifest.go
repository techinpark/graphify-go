package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Manifest tracks file modification times for incremental detection.
type Manifest map[string]float64

// LoadManifest loads a manifest from disk.
func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Manifest{}, nil
		}
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	return m, nil
}

// SaveManifest saves a manifest to disk.
func SaveManifest(path string, m Manifest) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// DetectIncremental returns only new/changed files compared to a previous manifest.
func DetectIncremental(root string, manifestPath string) (newFiles []string, unchanged []string, deleted []string, err error) {
	result, err := Detect(root)
	if err != nil {
		return nil, nil, nil, err
	}

	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, nil, nil, err
	}

	absRoot, _ := filepath.Abs(root)
	currentFiles := make(map[string]bool)

	for _, files := range result.Files {
		for _, rel := range files {
			currentFiles[rel] = true
			absPath := filepath.Join(absRoot, rel)

			info, err := os.Stat(absPath)
			if err != nil {
				newFiles = append(newFiles, rel)
				continue
			}

			mtime := float64(info.ModTime().Unix())
			storedMtime, exists := manifest[rel]

			if !exists || mtime > storedMtime {
				newFiles = append(newFiles, rel)
			} else {
				unchanged = append(unchanged, rel)
			}
		}
	}

	for rel := range manifest {
		if !currentFiles[rel] {
			deleted = append(deleted, rel)
		}
	}

	return newFiles, unchanged, deleted, nil
}

// BuildManifest creates a manifest from the current file state.
func BuildManifest(root string, files map[FileType][]string) Manifest {
	absRoot, _ := filepath.Abs(root)
	m := make(Manifest)

	for _, fileList := range files {
		for _, rel := range fileList {
			absPath := filepath.Join(absRoot, rel)
			info, err := os.Stat(absPath)
			if err != nil {
				continue
			}
			m[rel] = float64(info.ModTime().Unix())
		}
	}

	return m
}

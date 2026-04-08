package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/techinpark/graphify-go/internal/graph"
)

// ExtractFile extracts nodes and edges from a single code file.
func ExtractFile(filePath string) (*graph.Extraction, error) {
	config := GetLanguageConfig(filePath)
	if config == nil {
		return nil, fmt.Errorf("unsupported language: %s", filepath.Ext(filePath))
	}

	source, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filePath, err)
	}

	walker := NewWalker(config, source, filePath)
	return walker.Extract()
}

// ExtractFiles extracts from multiple code files in parallel.
func ExtractFiles(filePaths []string) (map[string]*graph.Extraction, []error) {
	results := make(map[string]*graph.Extraction)
	var mu sync.Mutex
	var errs []error

	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}

	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for _, fp := range filePaths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			ext, err := ExtractFile(path)
			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errs = append(errs, err)
				return
			}
			results[path] = ext
		}(fp)
	}

	wg.Wait()
	return results, errs
}

// ExtractAll runs the full extraction pipeline:
// 1. Extract each file in parallel
// 2. Resolve cross-file imports
// 3. Merge into single extraction
func ExtractAll(root string, filePaths []string) (*graph.Extraction, error) {
	// Make paths absolute
	absRoot, _ := filepath.Abs(root)
	absPaths := make([]string, len(filePaths))
	for i, fp := range filePaths {
		if filepath.IsAbs(fp) {
			absPaths[i] = fp
		} else {
			absPaths[i] = filepath.Join(absRoot, fp)
		}
	}

	// Filter to supported languages
	var supported []string
	for _, fp := range absPaths {
		if GetLanguageConfig(fp) != nil {
			supported = append(supported, fp)
		}
	}

	if len(supported) == 0 {
		return &graph.Extraction{}, nil
	}

	// Extract in parallel
	results, errs := ExtractFiles(supported)
	if len(errs) > 0 {
		for _, err := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", err)
		}
	}

	// Resolve cross-file imports
	crossEdges := ResolveCrossFileImports(results)

	// Merge all extractions
	var extractions []*graph.Extraction
	for _, ext := range results {
		extractions = append(extractions, ext)
	}
	merged := graph.MergeExtractions(extractions)

	// Add cross-file edges
	merged.Edges = append(merged.Edges, crossEdges...)

	return merged, nil
}

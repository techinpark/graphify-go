package extract

import (
	"path/filepath"
	"strings"

	"github.com/techinpark/graphify-go/internal/graph"
)

// ResolveCrossFileImports creates edges between nodes across files
// by resolving import statements to actual class/function definitions.
func ResolveCrossFileImports(extractions map[string]*graph.Extraction) []graph.Edge {
	// Build global index: stem → {label → nodeID}
	stemIndex := make(map[string]map[string]string)

	for filePath, ext := range extractions {
		stem := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		if stemIndex[stem] == nil {
			stemIndex[stem] = make(map[string]string)
		}
		for _, node := range ext.Nodes {
			label := node.Label
			// Skip file-level nodes and method stubs
			if label == stem || strings.HasPrefix(label, ".") {
				continue
			}
			label = strings.TrimSuffix(label, "()")
			stemIndex[stem][label] = node.ID
		}
	}

	var newEdges []graph.Edge

	for filePath, ext := range extractions {
		for _, edge := range ext.Edges {
			if edge.Relation != "imports" && edge.Relation != "imports_from" {
				continue
			}

			// Find the target module stem from the edge target ID
			targetStem := edge.Target
			// Remove the generated prefix
			targetEntities, ok := stemIndex[targetStem]
			if !ok {
				// Try lowercase
				for s := range stemIndex {
					if strings.EqualFold(s, targetStem) {
						targetEntities = stemIndex[s]
						ok = true
						break
					}
				}
			}
			if !ok {
				continue
			}

			// Find entities in the importing file
			importerStem := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
			importerEntities := stemIndex[importerStem]
			if importerEntities == nil {
				continue
			}

			// Create cross-file edges between matching entities
			for _, importerNID := range importerEntities {
				for _, targetNID := range targetEntities {
					if importerNID != targetNID {
						newEdges = append(newEdges, graph.Edge{
							Source:          importerNID,
							Target:          targetNID,
							Relation:        "references",
							Confidence:      "INFERRED",
							ConfidenceScore: 0.7,
							SourceFile:      filePath,
							Weight:          0.7,
							Src:             importerNID,
							Tgt:             targetNID,
						})
					}
				}
			}
		}
	}

	return newEdges
}

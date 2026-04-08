package export

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/techinpark/graphify-go/internal/graph"
)

// WriteJSON writes graph data to graph.json in NetworkX node-link format.
func WriteJSON(outDir string, g *graph.Graph) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	data := g.ToGraphData()

	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(outDir, "graph.json"), raw, 0o644)
}

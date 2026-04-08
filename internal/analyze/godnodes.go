package analyze

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/techinpark/graphify-go/internal/graph"
)

// GodNode represents a highly-connected core abstraction.
type GodNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Edges int    `json:"edges"`
}

// GodNodes returns the top-N most connected entities, excluding file-level hubs and method stubs.
func GodNodes(g *graph.Graph, topN int) []GodNode {
	var candidates []GodNode

	for id, node := range g.Nodes() {
		if isFileNode(g, id) || isMethodStub(node.Label) {
			continue
		}
		degree := g.Degree(id)
		if degree > 0 {
			candidates = append(candidates, GodNode{
				ID:    id,
				Label: node.Label,
				Edges: degree,
			})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Edges > candidates[j].Edges
	})

	if len(candidates) > topN {
		candidates = candidates[:topN]
	}

	return candidates
}

// isFileNode returns true if this node represents a file rather than an entity.
func isFileNode(g *graph.Graph, nodeID string) bool {
	node, ok := g.Node(nodeID)
	if !ok {
		return false
	}

	// Label matches filename stem
	stem := strings.TrimSuffix(filepath.Base(node.SourceFile), filepath.Ext(node.SourceFile))
	if strings.EqualFold(node.Label, stem) {
		return true
	}

	return false
}

// isMethodStub returns true if label looks like a method stub (e.g., ".method()").
func isMethodStub(label string) bool {
	return strings.HasPrefix(label, ".") && strings.HasSuffix(label, "()")
}

// IsFileNodePublic is the exported version of isFileNode.
func IsFileNodePublic(g *graph.Graph, nodeID string) bool {
	return isFileNode(g, nodeID)
}

// isConceptNode returns true for injected semantic nodes with no real source file.
func isConceptNode(node graph.Node) bool {
	if node.SourceFile == "" {
		return true
	}
	ext := filepath.Ext(node.SourceFile)
	return ext == ""
}

package analyze

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/techinpark/graphify-go/internal/cluster"
	"github.com/techinpark/graphify-go/internal/graph"
)

// SurprisingConnection represents an unexpected relationship.
type SurprisingConnection struct {
	Source          string   `json:"source"`
	Target          string   `json:"target"`
	Relation        string   `json:"relation"`
	Confidence      string   `json:"confidence"`
	ConfidenceScore float64  `json:"confidence_score"`
	SourceFiles     []string `json:"source_files"`
	Score           int      `json:"score"`
	Note            string   `json:"note,omitempty"`
}

// SurprisingConnections finds the top-N unexpected cross-file/cross-community edges.
func SurprisingConnections(g *graph.Graph, comms cluster.Communities, topN int) []SurprisingConnection {
	nodeCommunity := buildCommunityMap(comms)

	var candidates []SurprisingConnection

	for _, edge := range g.Edges() {
		srcNode, srcOk := g.Node(edge.Source)
		tgtNode, tgtOk := g.Node(edge.Target)
		if !srcOk || !tgtOk {
			continue
		}

		// Skip file-level nodes
		if isFileNode(g, edge.Source) || isFileNode(g, edge.Target) {
			continue
		}

		// Must be cross-file
		if srcNode.SourceFile == tgtNode.SourceFile {
			continue
		}

		score := surpriseScore(g, edge, srcNode, tgtNode, nodeCommunity)

		candidates = append(candidates, SurprisingConnection{
			Source:          srcNode.Label,
			Target:          tgtNode.Label,
			Relation:        edge.Relation,
			Confidence:      edge.Confidence,
			ConfidenceScore: edge.ConfidenceScore,
			SourceFiles:     []string{srcNode.SourceFile, tgtNode.SourceFile},
			Score:           score,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) > topN {
		candidates = candidates[:topN]
	}

	return candidates
}

func surpriseScore(g *graph.Graph, edge graph.Edge, src, tgt graph.Node, nodeCommunity map[string]int) int {
	score := 0

	// 1. Confidence bonus: AMBIGUOUS (+3) > INFERRED (+2) > EXTRACTED (+1)
	switch edge.Confidence {
	case "AMBIGUOUS":
		score += 3
	case "INFERRED":
		score += 2
	default:
		score += 1
	}

	// 2. Cross file-type bonus
	if fileCategory(src.SourceFile) != fileCategory(tgt.SourceFile) {
		score += 2
	}

	// 3. Cross top-level directory bonus
	if topLevelDir(src.SourceFile) != topLevelDir(tgt.SourceFile) {
		score += 2
	}

	// 4. Cross-community bonus
	srcComm := nodeCommunity[edge.Source]
	tgtComm := nodeCommunity[edge.Target]
	if srcComm != tgtComm {
		score += 1
	}

	// 5. Semantic similarity multiplier
	if edge.Relation == "semantically_similar_to" {
		score = int(float64(score) * 1.5)
	}

	// 6. Peripheral→hub bonus
	srcDeg := g.Degree(edge.Source)
	tgtDeg := g.Degree(edge.Target)
	minDeg := srcDeg
	maxDeg := tgtDeg
	if srcDeg > tgtDeg {
		minDeg, maxDeg = tgtDeg, srcDeg
	}
	if minDeg <= 2 && maxDeg >= 5 {
		score += 1
	}

	return score
}

func buildCommunityMap(comms cluster.Communities) map[string]int {
	m := make(map[string]int)
	for cid, members := range comms {
		for _, nid := range members {
			m[nid] = cid
		}
	}
	return m
}

func fileCategory(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case ext == ".pdf":
		return "paper"
	case ext == ".md" || ext == ".txt" || ext == ".rst":
		return "doc"
	case ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".svg":
		return "image"
	default:
		return "code"
	}
}

func topLevelDir(path string) string {
	parts := strings.SplitN(path, string(filepath.Separator), 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

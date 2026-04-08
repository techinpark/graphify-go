package analyze

import (
	"fmt"
	"sort"
	"strings"

	"github.com/techinpark/graphify-go/internal/cluster"
	"github.com/techinpark/graphify-go/internal/graph"
)

// SuggestedQuestion is a question the graph is uniquely positioned to answer.
type SuggestedQuestion struct {
	Question string `json:"question"`
	Why      string `json:"why"`
	Type     string `json:"type"` // ambiguous, bridge, inferred, isolated, low_cohesion, no_signal
}

// SuggestQuestions generates questions based on graph structure.
func SuggestQuestions(g *graph.Graph, comms cluster.Communities, communityLabels map[int]string, topN int) []SuggestedQuestion {
	var questions []SuggestedQuestion
	nodeCommunity := buildCommunityMap(comms)

	// 1. Ambiguous edges
	for _, edge := range g.Edges() {
		if edge.Confidence == "AMBIGUOUS" {
			srcNode, _ := g.Node(edge.Source)
			tgtNode, _ := g.Node(edge.Target)
			questions = append(questions, SuggestedQuestion{
				Question: fmt.Sprintf("What is the exact relationship between `%s` and `%s`?", srcNode.Label, tgtNode.Label),
				Why:      fmt.Sprintf("This edge is marked AMBIGUOUS (%s) — it needs human verification.", edge.Relation),
				Type:     "ambiguous",
			})
			if len(questions) >= topN {
				return questions
			}
		}
	}

	// 2. Bridge nodes (connect multiple communities)
	type bridgeCandidate struct {
		nodeID     string
		label      string
		commCount  int
		communities []string
	}
	var bridges []bridgeCandidate

	for id, node := range g.Nodes() {
		if isFileNode(g, id) {
			continue
		}
		neighborComms := make(map[int]bool)
		for _, neighbor := range g.Neighbors(id) {
			if c, ok := nodeCommunity[neighbor]; ok {
				neighborComms[c] = true
			}
		}
		if len(neighborComms) >= 2 {
			var commNames []string
			for c := range neighborComms {
				name, ok := communityLabels[c]
				if !ok {
					name = fmt.Sprintf("Community %d", c)
				}
				commNames = append(commNames, name)
			}
			bridges = append(bridges, bridgeCandidate{id, node.Label, len(neighborComms), commNames})
		}
	}

	sort.Slice(bridges, func(i, j int) bool {
		return bridges[i].commCount > bridges[j].commCount
	})

	for _, b := range bridges {
		if len(questions) >= topN {
			break
		}
		questions = append(questions, SuggestedQuestion{
			Question: fmt.Sprintf("Why does `%s` connect %s?", b.label, strings.Join(b.communities, ", ")),
			Why:      fmt.Sprintf("This node bridges %d communities — it may be a key integration point.", b.commCount),
			Type:     "bridge",
		})
	}

	// 3. Isolated nodes
	var isolated []string
	for id, node := range g.Nodes() {
		if g.Degree(id) <= 1 && !isFileNode(g, id) && !isConceptNode(node) {
			isolated = append(isolated, node.Label)
		}
	}
	if len(isolated) > 0 {
		display := isolated
		if len(display) > 5 {
			display = display[:5]
		}
		questions = append(questions, SuggestedQuestion{
			Question: fmt.Sprintf("What connects %s to the rest of the system?", strings.Join(backtick(display), ", ")),
			Why:      fmt.Sprintf("%d node(s) have ≤1 connection — possible missing edges.", len(isolated)),
			Type:     "isolated",
		})
	}

	// 4. Low-cohesion communities
	for cid, members := range comms {
		if len(members) < 3 {
			label, ok := communityLabels[cid]
			if !ok {
				label = fmt.Sprintf("Community %d", cid)
			}
			questions = append(questions, SuggestedQuestion{
				Question: fmt.Sprintf("Should `%s` be merged with a neighboring community?", label),
				Why:      fmt.Sprintf("Only %d nodes — too small to be a meaningful cluster.", len(members)),
				Type:     "low_cohesion",
			})
		}
	}

	if len(questions) == 0 {
		questions = append(questions, SuggestedQuestion{
			Why:  "All edges are well-connected and confident. No obvious gaps detected.",
			Type: "no_signal",
		})
	}

	if len(questions) > topN {
		questions = questions[:topN]
	}

	return questions
}

func backtick(labels []string) []string {
	result := make([]string, len(labels))
	for i, l := range labels {
		result[i] = "`" + l + "`"
	}
	return result
}

package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/techinpark/graphify-go/internal/analyze"
	"github.com/techinpark/graphify-go/internal/cluster"
	"github.com/techinpark/graphify-go/internal/detect"
	"github.com/techinpark/graphify-go/internal/graph"
)

// WriteReport generates GRAPH_REPORT.md.
func WriteReport(outDir string, g *graph.Graph, comms cluster.Communities, scores cluster.CohesionScores, communityLabels map[int]string, godNodes []analyze.GodNode, surprises []analyze.SurprisingConnection, questions []analyze.SuggestedQuestion, detection *detect.Result, root string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	var b strings.Builder
	today := time.Now().Format("2006-01-02")

	fmt.Fprintf(&b, "# Graph Report - %s  (%s)\n\n", root, today)

	// Corpus Check
	b.WriteString("## Corpus Check\n")
	if detection.Warning != "" {
		fmt.Fprintf(&b, "- %s\n", detection.Warning)
	} else {
		fmt.Fprintf(&b, "- %d files · ~%d words\n", detection.TotalFiles, detection.TotalWords)
		b.WriteString("- Verdict: corpus is large enough that graph structure adds value.\n")
	}

	// Summary
	b.WriteString("\n## Summary\n")

	edges := g.Edges()
	extCount, infCount, ambCount := 0, 0, 0
	for _, e := range edges {
		switch e.Confidence {
		case "EXTRACTED":
			extCount++
		case "INFERRED":
			infCount++
		case "AMBIGUOUS":
			ambCount++
		}
	}
	total := len(edges)
	if total == 0 {
		total = 1
	}
	extPct := extCount * 100 / total
	infPct := infCount * 100 / total
	ambPct := ambCount * 100 / total

	fmt.Fprintf(&b, "- %d nodes · %d edges · %d communities detected\n", g.NodeCount(), g.EdgeCount(), len(comms))
	fmt.Fprintf(&b, "- Extraction: %d%% EXTRACTED · %d%% INFERRED · %d%% AMBIGUOUS\n", extPct, infPct, ambPct)

	// God Nodes
	b.WriteString("\n## God Nodes (most connected - your core abstractions)\n")
	for i, node := range godNodes {
		fmt.Fprintf(&b, "%d. `%s` - %d edges\n", i+1, node.Label, node.Edges)
	}

	// Surprising Connections
	b.WriteString("\n## Surprising Connections (you probably didn't know these)\n")
	if len(surprises) > 0 {
		for _, s := range surprises {
			confTag := s.Confidence
			if s.Confidence == "INFERRED" && s.ConfidenceScore > 0 {
				confTag = fmt.Sprintf("INFERRED %.2f", s.ConfidenceScore)
			}
			semTag := ""
			if s.Relation == "semantically_similar_to" {
				semTag = " [semantically similar]"
			}
			fmt.Fprintf(&b, "- `%s` --%s--> `%s`  [%s]%s\n", s.Source, s.Relation, s.Target, confTag, semTag)
			if len(s.SourceFiles) == 2 {
				fmt.Fprintf(&b, "  %s → %s\n", s.SourceFiles[0], s.SourceFiles[1])
			}
		}
	} else {
		b.WriteString("- None detected - all connections are within the same source files.\n")
	}

	// Communities
	b.WriteString("\n## Communities\n")
	for cid, members := range comms {
		label, ok := communityLabels[cid]
		if !ok {
			label = fmt.Sprintf("Community %d", cid)
		}
		score := scores[cid]

		// Get display labels (skip file nodes)
		var display []string
		for _, m := range members {
			node, ok := g.Node(m)
			if ok && !analyze.IsFileNodePublic(g, m) {
				display = append(display, node.Label)
			}
		}

		suffix := ""
		if len(display) > 8 {
			suffix = fmt.Sprintf(" (+%d more)", len(display)-8)
			display = display[:8]
		}

		fmt.Fprintf(&b, "\n### Community %d - \"%s\"\n", cid, label)
		fmt.Fprintf(&b, "Cohesion: %.2f\n", score)
		fmt.Fprintf(&b, "Nodes (%d): %s%s\n", len(display), strings.Join(display, ", "), suffix)
	}

	// Ambiguous Edges
	var ambiguous []graph.Edge
	for _, e := range edges {
		if e.Confidence == "AMBIGUOUS" {
			ambiguous = append(ambiguous, e)
		}
	}
	if len(ambiguous) > 0 {
		b.WriteString("\n## Ambiguous Edges - Review These\n")
		for _, e := range ambiguous {
			srcNode, _ := g.Node(e.Source)
			tgtNode, _ := g.Node(e.Target)
			fmt.Fprintf(&b, "- `%s` → `%s`  [AMBIGUOUS]\n", srcNode.Label, tgtNode.Label)
			fmt.Fprintf(&b, "  %s · relation: %s\n", e.SourceFile, e.Relation)
		}
	}

	// Knowledge Gaps
	var isolated []string
	for id, node := range g.Nodes() {
		if g.Degree(id) <= 1 && !analyze.IsFileNodePublic(g, id) {
			isolated = append(isolated, node.Label)
		}
	}
	thinComms := 0
	for _, members := range comms {
		if len(members) < 3 {
			thinComms++
		}
	}

	if len(isolated) > 0 || thinComms > 0 || ambPct > 20 {
		b.WriteString("\n## Knowledge Gaps\n")
		if len(isolated) > 0 {
			display := isolated
			if len(display) > 5 {
				display = display[:5]
			}
			fmt.Fprintf(&b, "- **%d isolated node(s):** %s\n", len(isolated), strings.Join(backtickSlice(display), ", "))
			b.WriteString("  These have ≤1 connection - possible missing edges or undocumented components.\n")
		}
		if ambPct > 20 {
			fmt.Fprintf(&b, "- **High ambiguity: %d%% of edges are AMBIGUOUS.** Review the Ambiguous Edges section above.\n", ambPct)
		}
	}

	// Suggested Questions
	b.WriteString("\n## Suggested Questions\n")
	noSignal := len(questions) == 1 && questions[0].Type == "no_signal"
	if noSignal {
		fmt.Fprintf(&b, "_%s_\n", questions[0].Why)
	} else {
		b.WriteString("_Questions this graph is uniquely positioned to answer:_\n\n")
		for _, q := range questions {
			if q.Question != "" {
				fmt.Fprintf(&b, "- **%s**\n", q.Question)
				fmt.Fprintf(&b, "  _%s_\n", q.Why)
			}
		}
	}

	return os.WriteFile(filepath.Join(outDir, "GRAPH_REPORT.md"), []byte(b.String()), 0o644)
}

func backtickSlice(ss []string) []string {
	result := make([]string, len(ss))
	for i, s := range ss {
		result[i] = "`" + s + "`"
	}
	return result
}

package extract

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/techinpark/graphify-go/internal/graph"
	sitter "github.com/smacker/go-tree-sitter"
)

// Walker traverses a tree-sitter AST and extracts nodes and edges.
type Walker struct {
	config *LanguageConfig
	source []byte
	stem   string
	file   string

	nodes   []RawNode
	edges   []RawEdge
	seenIDs map[string]bool

	// For call graph analysis (phase 2)
	functionBodies []funcBody
	labelToNID     map[string]string
}

type funcBody struct {
	callerNID string
	body      *sitter.Node
}

// NewWalker creates a walker for a file with a given language config.
func NewWalker(config *LanguageConfig, source []byte, filePath string) *Walker {
	stem := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	return &Walker{
		config:     config,
		source:     source,
		stem:       stem,
		file:       filePath,
		seenIDs:    make(map[string]bool),
		labelToNID: make(map[string]string),
	}
}

// Extract parses and walks the AST, returning an Extraction.
func (w *Walker) Extract() (*graph.Extraction, error) {
	parser := sitter.NewParser()
	parser.SetLanguage(w.config.Language)

	tree, err := parser.ParseCtx(context.Background(), nil, w.source)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", w.file, err)
	}
	defer tree.Close()

	root := tree.RootNode()

	// Add file-level node
	fileNID := graph.MakeID(w.stem)
	w.addNode(fileNID, w.stem, "code", 0)

	// Phase 1: Walk AST for structure
	w.walk(root, "")

	// Phase 2: Walk function bodies for call edges
	w.resolveCallGraph()

	return w.toExtraction(), nil
}

func (w *Walker) walk(node *sitter.Node, parentClassNID string) {
	if node == nil {
		return
	}

	nodeType := node.Type()

	// 1. Imports
	if containsStr(w.config.ImportTypes, nodeType) {
		if w.config.ImportHandler != nil {
			fileNID := graph.MakeID(w.stem)
			edges := w.config.ImportHandler(node, w.source, fileNID, w.stem)
			w.edges = append(w.edges, edges...)
		}
		return
	}

	// 2. Classes
	if containsStr(w.config.ClassTypes, nodeType) {
		w.handleClass(node, parentClassNID)
		return
	}

	// 3. Functions
	if containsStr(w.config.FunctionTypes, nodeType) {
		w.handleFunction(node, parentClassNID)
		return
	}

	// 4. Language-specific extra handling
	if w.config.ExtraWalkFn != nil {
		if w.config.ExtraWalkFn(w, node, parentClassNID) {
			return
		}
	}

	// 5. Recurse
	for i := 0; i < int(node.ChildCount()); i++ {
		w.walk(node.Child(i), "")
	}
}

func (w *Walker) handleClass(node *sitter.Node, parentClassNID string) {
	name := w.resolveName(node)
	if name == "" {
		return
	}

	classNID := graph.MakeID(w.stem, name)
	line := int(node.StartPoint().Row) + 1
	w.addNode(classNID, name, "code", line)

	fileNID := graph.MakeID(w.stem)
	w.addEdge(fileNID, classNID, "contains", "EXTRACTED", 1.0, line)

	// Check inheritance (superclass_list, extends_clause, etc.)
	w.extractInheritance(node, classNID)

	// Walk body with parent class context
	body := w.findBody(node)
	if body != nil {
		for i := 0; i < int(body.ChildCount()); i++ {
			w.walk(body.Child(i), classNID)
		}
	}
}

func (w *Walker) handleFunction(node *sitter.Node, parentClassNID string) {
	name := w.resolveName(node)
	if name == "" {
		return
	}

	line := int(node.StartPoint().Row) + 1
	var funcNID, label string

	if parentClassNID != "" {
		funcNID = graph.MakeID(parentClassNID, name)
		if w.config.FunctionLabelParens {
			label = fmt.Sprintf(".%s()", name)
		} else {
			label = fmt.Sprintf(".%s", name)
		}
		w.addNode(funcNID, label, "code", line)
		w.addEdge(parentClassNID, funcNID, "method", "EXTRACTED", 1.0, line)
	} else {
		funcNID = graph.MakeID(w.stem, name)
		if w.config.FunctionLabelParens {
			label = fmt.Sprintf("%s()", name)
		} else {
			label = name
		}
		w.addNode(funcNID, label, "code", line)
		fileNID := graph.MakeID(w.stem)
		w.addEdge(fileNID, funcNID, "contains", "EXTRACTED", 1.0, line)
	}

	// Collect body for call analysis
	body := w.findBody(node)
	if body != nil {
		w.functionBodies = append(w.functionBodies, funcBody{
			callerNID: funcNID,
			body:      body,
		})
	}
}

func (w *Walker) resolveName(node *sitter.Node) string {
	// Try named field
	nameNode := node.ChildByFieldName(w.config.nameField())
	if nameNode != nil {
		return nameNode.Content(w.source)
	}

	// Try fallback child types
	for _, childType := range w.config.NameFallbackChildTypes {
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child.Type() == childType {
				return child.Content(w.source)
			}
		}
	}

	return ""
}

func (w *Walker) findBody(node *sitter.Node) *sitter.Node {
	// Try named field
	body := node.ChildByFieldName(w.config.bodyField())
	if body != nil {
		return body
	}

	// Try fallback child types
	for _, childType := range w.config.BodyFallbackChildTypes {
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child.Type() == childType {
				return child
			}
		}
	}

	return nil
}

func (w *Walker) extractInheritance(node *sitter.Node, classNID string) {
	// Look for superclass/argument_list/extends patterns
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		switch childType {
		case "argument_list", "superclasses", "class_heritage", "extends_type_clause":
			for j := 0; j < int(child.ChildCount()); j++ {
				arg := child.Child(j)
				name := arg.Content(w.source)
				name = strings.TrimSpace(name)
				if name == "" || name == "(" || name == ")" || name == "," {
					continue
				}
				parentNID := graph.MakeID(w.stem, name)
				w.addEdge(classNID, parentNID, "inherits", "INFERRED", 0.8,
					int(node.StartPoint().Row)+1)
			}
		}
	}
}

func (w *Walker) resolveCallGraph() {
	// Build label→NID map for call resolution
	for _, n := range w.nodes {
		label := strings.TrimSuffix(n.Label, "()")
		label = strings.TrimPrefix(label, ".")
		label = strings.ToLower(label)
		w.labelToNID[label] = n.ID
	}

	for _, fb := range w.functionBodies {
		w.walkCalls(fb.body, fb.callerNID)
	}
}

func (w *Walker) walkCalls(node *sitter.Node, callerNID string) {
	if node == nil {
		return
	}

	nodeType := node.Type()

	// Don't descend into nested functions
	if containsStr(w.config.FunctionBoundaryTypes, nodeType) {
		return
	}

	if containsStr(w.config.CallTypes, nodeType) {
		calleeName := w.extractCalleeName(node)
		if calleeName != "" {
			key := strings.ToLower(calleeName)
			if targetNID, ok := w.labelToNID[key]; ok && targetNID != callerNID {
				w.addEdge(callerNID, targetNID, "calls", "INFERRED", 0.8,
					int(node.StartPoint().Row)+1)
			}
		}
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		w.walkCalls(node.Child(i), callerNID)
	}
}

func (w *Walker) extractCalleeName(callNode *sitter.Node) string {
	// Try function field (call_expression.function)
	fn := callNode.ChildByFieldName(w.config.callFunctionField())
	if fn == nil && callNode.ChildCount() > 0 {
		fn = callNode.Child(0)
	}
	if fn == nil {
		return ""
	}

	// Handle member/attribute access: obj.method → "method"
	if containsStr(w.config.CallAccessorNodeTypes, fn.Type()) {
		attr := fn.ChildByFieldName(w.config.callAccessorField())
		if attr != nil {
			return attr.Content(w.source)
		}
		// fallback: last child
		if fn.ChildCount() > 0 {
			last := fn.Child(int(fn.ChildCount()) - 1)
			return last.Content(w.source)
		}
	}

	// Simple identifier
	name := fn.Content(w.source)
	// Strip anything after ( or <
	if idx := strings.IndexAny(name, "(<"); idx >= 0 {
		name = name[:idx]
	}
	return name
}

func (w *Walker) addNode(id, label, fileType string, line int) {
	if w.seenIDs[id] {
		return
	}
	w.seenIDs[id] = true
	loc := ""
	if line > 0 {
		loc = fmt.Sprintf("L%d", line)
	}
	w.nodes = append(w.nodes, RawNode{
		ID: id, Label: label, FileType: fileType, File: w.file, Line: line,
	})
	w.labelToNID[strings.ToLower(label)] = id
	_ = loc // used later in toExtraction
}

func (w *Walker) addEdge(src, tgt, relation, confidence string, score float64, line int) {
	w.edges = append(w.edges, RawEdge{
		Source: src, Target: tgt, Relation: relation,
		Confidence: confidence, Score: score, File: w.file, Line: line,
	})
}

func (w *Walker) toExtraction() *graph.Extraction {
	ext := &graph.Extraction{}
	for _, n := range w.nodes {
		loc := ""
		if n.Line > 0 {
			loc = fmt.Sprintf("L%d", n.Line)
		}
		ext.Nodes = append(ext.Nodes, graph.Node{
			ID:             n.ID,
			Label:          n.Label,
			FileType:       n.FileType,
			SourceFile:     n.File,
			SourceLocation: loc,
		})
	}
	for _, e := range w.edges {
		ext.Edges = append(ext.Edges, graph.Edge{
			Source:          e.Source,
			Target:          e.Target,
			Relation:        e.Relation,
			Confidence:      e.Confidence,
			ConfidenceScore: e.Score,
			SourceFile:      e.File,
			Weight:          1.0,
			Src:             e.Source,
			Tgt:             e.Target,
		})
	}
	return ext
}

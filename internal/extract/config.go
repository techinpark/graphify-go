package extract

import sitter "github.com/smacker/go-tree-sitter"

// ImportHandler extracts import edges from an import AST node.
type ImportHandler func(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge

// ExtraWalkFn handles language-specific node types not covered by the generic walker.
// Returns true if the node was handled (skip default recursion).
type ExtraWalkFn func(w *Walker, node *sitter.Node, parentClassNID string) bool

// LanguageConfig defines how to extract nodes/edges from a specific language's AST.
type LanguageConfig struct {
	Language *sitter.Language

	ClassTypes    []string
	FunctionTypes []string
	ImportTypes   []string
	CallTypes     []string

	NameField              string // default: "name"
	NameFallbackChildTypes []string
	BodyField              string // default: "body"
	BodyFallbackChildTypes []string

	CallFunctionField     string // default: "function"
	CallAccessorNodeTypes []string
	CallAccessorField     string // default: "attribute"

	FunctionBoundaryTypes []string
	FunctionLabelParens   bool // default: true

	ImportHandler ImportHandler
	ExtraWalkFn   ExtraWalkFn
}

// RawNode is a node extracted from AST before final processing.
type RawNode struct {
	ID       string
	Label    string
	FileType string
	File     string
	Line     int
}

// RawEdge is an edge extracted from AST before final processing.
type RawEdge struct {
	Source     string
	Target     string
	Relation   string
	Confidence string
	Score      float64
	File       string
	Line       int
}

func (c *LanguageConfig) nameField() string {
	if c.NameField != "" {
		return c.NameField
	}
	return "name"
}

func (c *LanguageConfig) bodyField() string {
	if c.BodyField != "" {
		return c.BodyField
	}
	return "body"
}

func (c *LanguageConfig) callFunctionField() string {
	if c.CallFunctionField != "" {
		return c.CallFunctionField
	}
	return "function"
}

func (c *LanguageConfig) callAccessorField() string {
	if c.CallAccessorField != "" {
		return c.CallAccessorField
	}
	return "attribute"
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

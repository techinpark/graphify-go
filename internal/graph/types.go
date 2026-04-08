package graph

// Node represents an entity in the knowledge graph.
type Node struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	FileType       string `json:"file_type"`
	SourceFile     string `json:"source_file"`
	SourceLocation string `json:"source_location,omitempty"`
	SourceURL      string `json:"source_url,omitempty"`
	CapturedAt     string `json:"captured_at,omitempty"`
	Author         string `json:"author,omitempty"`
	Contributor    string `json:"contributor,omitempty"`
	Community      int    `json:"community,omitempty"`
}

// Edge represents a relationship between two nodes.
type Edge struct {
	Source          string  `json:"source"`
	Target          string  `json:"target"`
	Relation        string  `json:"relation"`
	Confidence      string  `json:"confidence"`
	ConfidenceScore float64 `json:"confidence_score"`
	SourceFile      string  `json:"source_file"`
	SourceLocation  string  `json:"source_location,omitempty"`
	Weight          float64 `json:"weight"`
	Src             string  `json:"_src"`
	Tgt             string  `json:"_tgt"`
}

// Hyperedge represents a group relationship among 3+ nodes.
type Hyperedge struct {
	ID              string   `json:"id"`
	Label           string   `json:"label"`
	Nodes           []string `json:"nodes"`
	Relation        string   `json:"relation"`
	Confidence      string   `json:"confidence"`
	ConfidenceScore float64  `json:"confidence_score"`
	SourceFile      string   `json:"source_file"`
}

// GraphData is the top-level structure for graph.json (NetworkX node-link compatible).
type GraphData struct {
	Nodes      []Node      `json:"nodes"`
	Links      []Edge      `json:"links"`
	Hyperedges []Hyperedge `json:"hyperedges,omitempty"`
	Directed   bool        `json:"directed"`
	Multigraph bool        `json:"multigraph"`
	Graph      struct{}    `json:"graph"`
}

// Extraction holds the raw extraction result from a single file or batch.
type Extraction struct {
	Nodes        []Node      `json:"nodes"`
	Edges        []Edge      `json:"edges"`
	Hyperedges   []Hyperedge `json:"hyperedges,omitempty"`
	InputTokens  int         `json:"input_tokens"`
	OutputTokens int         `json:"output_tokens"`
}

// Valid file types.
const (
	FileTypeCode      = "code"
	FileTypeDocument  = "document"
	FileTypePaper     = "paper"
	FileTypeImage     = "image"
	FileTypeRationale = "rationale"
)

// Valid confidence levels.
const (
	ConfidenceExtracted = "EXTRACTED"
	ConfidenceInferred  = "INFERRED"
	ConfidenceAmbiguous = "AMBIGUOUS"
)

// Valid relation types.
const (
	RelImports              = "imports"
	RelImportsFrom          = "imports_from"
	RelContains             = "contains"
	RelCalls                = "calls"
	RelImplements           = "implements"
	RelReferences           = "references"
	RelCites                = "cites"
	RelConceptuallyRelated  = "conceptually_related_to"
	RelSharesData           = "shares_data_with"
	RelSemanticallySimilar  = "semantically_similar_to"
	RelRationaleFor         = "rationale_for"
	RelMethod               = "method"
	RelInherits             = "inherits"
)

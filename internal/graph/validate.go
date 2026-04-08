package graph

import "fmt"

var validFileTypes = map[string]bool{
	FileTypeCode: true, FileTypeDocument: true, FileTypePaper: true,
	FileTypeImage: true, FileTypeRationale: true,
}

var validConfidences = map[string]bool{
	ConfidenceExtracted: true, ConfidenceInferred: true, ConfidenceAmbiguous: true,
}

// ValidateExtraction checks that an Extraction conforms to the expected schema.
// Returns a list of error strings; empty means valid.
func ValidateExtraction(ext *Extraction) []string {
	var errs []string

	if ext == nil {
		return []string{"extraction is nil"}
	}

	nodeIDs := make(map[string]bool, len(ext.Nodes))
	for i, n := range ext.Nodes {
		if n.ID == "" {
			errs = append(errs, fmt.Sprintf("node[%d]: missing id", i))
		}
		if n.Label == "" {
			errs = append(errs, fmt.Sprintf("node[%d] (%s): missing label", i, n.ID))
		}
		if !validFileTypes[n.FileType] {
			errs = append(errs, fmt.Sprintf("node[%d] (%s): invalid file_type %q", i, n.ID, n.FileType))
		}
		if n.SourceFile == "" {
			errs = append(errs, fmt.Sprintf("node[%d] (%s): missing source_file", i, n.ID))
		}
		nodeIDs[n.ID] = true
	}

	for i, e := range ext.Edges {
		if e.Source == "" {
			errs = append(errs, fmt.Sprintf("edge[%d]: missing source", i))
		}
		if e.Target == "" {
			errs = append(errs, fmt.Sprintf("edge[%d]: missing target", i))
		}
		if e.Relation == "" {
			errs = append(errs, fmt.Sprintf("edge[%d]: missing relation", i))
		}
		if !validConfidences[e.Confidence] {
			errs = append(errs, fmt.Sprintf("edge[%d]: invalid confidence %q", i, e.Confidence))
		}
		if len(nodeIDs) > 0 {
			if !nodeIDs[e.Source] {
				errs = append(errs, fmt.Sprintf("edge[%d]: source %q not in nodes", i, e.Source))
			}
			if !nodeIDs[e.Target] {
				errs = append(errs, fmt.Sprintf("edge[%d]: target %q not in nodes", i, e.Target))
			}
		}
	}

	return errs
}

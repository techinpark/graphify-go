package extract

import (
	"strings"

	"github.com/techinpark/graphify-go/internal/graph"
	sitter "github.com/smacker/go-tree-sitter"
)

// importPython handles Python import statements.
func importPython(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge
	nodeType := node.Type()

	switch nodeType {
	case "import_statement":
		// import module
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child.Type() == "dotted_name" || child.Type() == "aliased_import" {
				modName := extractModuleName(child, source)
				if modName != "" {
					edges = append(edges, RawEdge{
						Source: fileNID, Target: graph.MakeID(modName),
						Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
						File: "", Line: int(node.StartPoint().Row) + 1,
					})
				}
			}
		}

	case "import_from_statement":
		// from module import X
		modNode := node.ChildByFieldName("module_name")
		if modNode == nil {
			// fallback: find dotted_name child
			for i := 0; i < int(node.ChildCount()); i++ {
				c := node.Child(i)
				if c.Type() == "dotted_name" || c.Type() == "relative_import" {
					modNode = c
					break
				}
			}
		}
		if modNode != nil {
			modName := modNode.Content(source)
			modName = strings.TrimPrefix(modName, ".")
			if modName != "" {
				edges = append(edges, RawEdge{
					Source: fileNID, Target: graph.MakeID(modName),
					Relation: "imports_from", Confidence: "EXTRACTED", Score: 1.0,
					File: "", Line: int(node.StartPoint().Row) + 1,
				})
			}
		}
	}

	return edges
}

// importJS handles JavaScript/TypeScript import statements.
func importJS(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge

	// Find string child (the module path)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "string" || child.Type() == "string_fragment" {
			modPath := strings.Trim(child.Content(source), "'\"")
			modName := lastPathComponent(modPath)
			if modName != "" {
				edges = append(edges, RawEdge{
					Source: fileNID, Target: graph.MakeID(modName),
					Relation: "imports_from", Confidence: "EXTRACTED", Score: 1.0,
					File: "", Line: int(node.StartPoint().Row) + 1,
				})
			}
		}
	}

	return edges
}

// importGo handles Go import declarations.
func importGo(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge

	// import "pkg" or import ( "pkg1" "pkg2" )
	walkAll(node, func(n *sitter.Node) {
		if n.Type() == "import_spec" || n.Type() == "interpreted_string_literal" {
			path := strings.Trim(n.Content(source), "\"")
			modName := lastPathComponent(path)
			if modName != "" {
				edges = append(edges, RawEdge{
					Source: fileNID, Target: graph.MakeID(modName),
					Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
					File: "", Line: int(n.StartPoint().Row) + 1,
				})
			}
		}
	})

	return edges
}

// importJava handles Java import declarations.
func importJava(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge

	// import com.example.Class;
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "scoped_identifier" || child.Type() == "identifier" {
			fullPath := child.Content(source)
			modName := lastDotComponent(fullPath)
			if modName != "" {
				edges = append(edges, RawEdge{
					Source: fileNID, Target: graph.MakeID(modName),
					Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
					File: "", Line: int(node.StartPoint().Row) + 1,
				})
			}
		}
	}

	return edges
}

// importRust handles Rust use declarations.
func importRust(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge

	content := node.Content(source)
	// Extract the last path segment: use std::collections::HashMap → HashMap
	parts := strings.Split(content, "::")
	if len(parts) > 0 {
		last := strings.TrimRight(parts[len(parts)-1], ";} ")
		last = strings.TrimSpace(last)
		if last != "" && last != "*" && last != "{" {
			edges = append(edges, RawEdge{
				Source: fileNID, Target: graph.MakeID(last),
				Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
				File: "", Line: int(node.StartPoint().Row) + 1,
			})
		}
	}

	return edges
}

// importCpp handles C/C++ #include statements.
func importCpp(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	var edges []RawEdge

	// #include <header> or #include "header"
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		ct := child.Type()
		if ct == "string_literal" || ct == "system_lib_string" {
			header := strings.Trim(child.Content(source), "<>\"")
			modName := strings.TrimSuffix(lastPathComponent(header), ".h")
			modName = strings.TrimSuffix(modName, ".hpp")
			if modName != "" {
				edges = append(edges, RawEdge{
					Source: fileNID, Target: graph.MakeID(modName),
					Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
					File: "", Line: int(node.StartPoint().Row) + 1,
				})
			}
		}
	}

	return edges
}

// importCSharp handles C# using directives.
func importCSharp(node *sitter.Node, source []byte, fileNID, stem string) []RawEdge {
	content := node.Content(source)
	content = strings.TrimPrefix(content, "using ")
	content = strings.TrimSuffix(content, ";")
	content = strings.TrimSpace(content)
	modName := lastDotComponent(content)

	if modName == "" {
		return nil
	}

	return []RawEdge{{
		Source: fileNID, Target: graph.MakeID(modName),
		Relation: "imports", Confidence: "EXTRACTED", Score: 1.0,
		File: "", Line: int(node.StartPoint().Row) + 1,
	}}
}

// helpers

func extractModuleName(node *sitter.Node, source []byte) string {
	content := node.Content(source)
	if idx := strings.Index(content, " as "); idx >= 0 {
		content = content[:idx]
	}
	return strings.TrimSpace(content)
}

func lastPathComponent(path string) string {
	path = strings.TrimPrefix(path, "./")
	path = strings.TrimPrefix(path, "../")
	parts := strings.Split(path, "/")
	last := parts[len(parts)-1]
	// Remove extension
	if idx := strings.LastIndex(last, "."); idx > 0 {
		last = last[:idx]
	}
	// Remove @scope prefix
	if strings.HasPrefix(last, "@") && len(parts) > 1 {
		last = parts[len(parts)-1]
	}
	return last
}

func lastDotComponent(s string) string {
	parts := strings.Split(s, ".")
	return parts[len(parts)-1]
}

func walkAll(node *sitter.Node, fn func(*sitter.Node)) {
	fn(node)
	for i := 0; i < int(node.ChildCount()); i++ {
		walkAll(node.Child(i), fn)
	}
}

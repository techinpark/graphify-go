package extract

import (
	"path/filepath"
	"strings"

	"github.com/techinpark/graphify-go/internal/graph"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/c"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/csharp"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/java"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/kotlin"
	"github.com/smacker/go-tree-sitter/lua"
	"github.com/smacker/go-tree-sitter/php"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/ruby"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/scala"
	"github.com/smacker/go-tree-sitter/swift"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// langConfigs maps file extensions to LanguageConfig.
var langConfigs map[string]*LanguageConfig

func init() {
	langConfigs = map[string]*LanguageConfig{
		".py":    pythonConfig(),
		".js":    jsConfig(),
		".jsx":   jsConfig(),
		".ts":    tsConfig(),
		".tsx":   tsConfig(),
		".go":    goConfig(),
		".java":  javaConfig(),
		".rs":    rustConfig(),
		".c":     cConfig(),
		".h":     cConfig(),
		".cpp":   cppConfig(),
		".hpp":   cppConfig(),
		".cs":    csharpConfig(),
		".rb":    rubyConfig(),
		".swift": swiftConfig(),
		".kt":    kotlinConfig(),
		".scala": scalaConfig(),
		".php":   phpConfig(),
		".lua":   luaConfig(),
	}
}

// GetLanguageConfig returns the config for a file extension, or nil.
func GetLanguageConfig(filePath string) *LanguageConfig {
	ext := strings.ToLower(filepath.Ext(filePath))
	return langConfigs[ext]
}

// SupportedExtensions returns all supported file extensions.
func SupportedExtensions() []string {
	exts := make([]string, 0, len(langConfigs))
	for ext := range langConfigs {
		exts = append(exts, ext)
	}
	return exts
}

func pythonConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              python.GetLanguage(),
		ClassTypes:            []string{"class_definition"},
		FunctionTypes:         []string{"function_definition"},
		ImportTypes:           []string{"import_statement", "import_from_statement"},
		CallTypes:             []string{"call"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"attribute"},
		CallAccessorField:     "attribute",
		FunctionBoundaryTypes: []string{"function_definition", "class_definition"},
		FunctionLabelParens:   true,
		ImportHandler:         importPython,
	}
}

func jsConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              javascript.GetLanguage(),
		ClassTypes:            []string{"class_declaration"},
		FunctionTypes:         []string{"function_declaration", "method_definition"},
		ImportTypes:           []string{"import_statement"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"member_expression"},
		CallAccessorField:     "property",
		FunctionBoundaryTypes: []string{"function_declaration", "arrow_function", "class_declaration"},
		FunctionLabelParens:   true,
		ImportHandler:         importJS,
		ExtraWalkFn:           jsExtraWalk,
	}
}

func tsConfig() *LanguageConfig {
	cfg := jsConfig()
	cfg.Language = typescript.GetLanguage()
	cfg.ClassTypes = append(cfg.ClassTypes, "interface_declaration")
	cfg.FunctionTypes = append(cfg.FunctionTypes, "function_signature")
	return cfg
}

func goConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              golang.GetLanguage(),
		ClassTypes:            []string{"type_declaration"},
		FunctionTypes:         []string{"function_declaration", "method_declaration"},
		ImportTypes:           []string{"import_declaration"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"selector_expression"},
		CallAccessorField:     "field",
		FunctionBoundaryTypes: []string{"function_declaration", "method_declaration", "func_literal"},
		FunctionLabelParens:   true,
		ImportHandler:         importGo,
		ExtraWalkFn:           goExtraWalk,
	}
}

func javaConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              java.GetLanguage(),
		ClassTypes:            []string{"class_declaration", "interface_declaration", "enum_declaration"},
		FunctionTypes:         []string{"method_declaration", "constructor_declaration"},
		ImportTypes:           []string{"import_declaration"},
		CallTypes:             []string{"method_invocation"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "name",
		CallAccessorNodeTypes: []string{"method_invocation"},
		CallAccessorField:     "name",
		FunctionBoundaryTypes: []string{"method_declaration", "class_declaration"},
		FunctionLabelParens:   true,
		ImportHandler:         importJava,
	}
}

func rustConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              rust.GetLanguage(),
		ClassTypes:            []string{"struct_item", "enum_item", "trait_item"},
		FunctionTypes:         []string{"function_item"},
		ImportTypes:           []string{"use_declaration"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"field_expression", "scoped_identifier"},
		CallAccessorField:     "field",
		FunctionBoundaryTypes: []string{"function_item", "closure_expression"},
		FunctionLabelParens:   true,
		ImportHandler:         importRust,
		ExtraWalkFn:           rustExtraWalk,
	}
}

func cConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              c.GetLanguage(),
		ClassTypes:            []string{},
		FunctionTypes:         []string{"function_definition"},
		ImportTypes:           []string{"preproc_include"},
		CallTypes:             []string{"call_expression"},
		NameField:             "declarator",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"field_expression"},
		CallAccessorField:     "field",
		FunctionBoundaryTypes: []string{"function_definition"},
		FunctionLabelParens:   true,
		ImportHandler:         importCpp,
	}
}

func cppConfig() *LanguageConfig {
	cfg := cConfig()
	cfg.Language = cpp.GetLanguage()
	cfg.ClassTypes = []string{"class_specifier", "struct_specifier"}
	return cfg
}

func csharpConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              csharp.GetLanguage(),
		ClassTypes:            []string{"class_declaration", "interface_declaration", "struct_declaration"},
		FunctionTypes:         []string{"method_declaration", "constructor_declaration"},
		ImportTypes:           []string{"using_directive"},
		CallTypes:             []string{"invocation_expression"},
		NameField:             "name",
		BodyField:             "body",
		CallFunctionField:     "function",
		CallAccessorNodeTypes: []string{"member_access_expression"},
		CallAccessorField:     "name",
		FunctionBoundaryTypes: []string{"method_declaration", "class_declaration"},
		FunctionLabelParens:   true,
		ImportHandler:         importCSharp,
	}
}

func rubyConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              ruby.GetLanguage(),
		ClassTypes:            []string{"class", "module"},
		FunctionTypes:         []string{"method", "singleton_method"},
		ImportTypes:           []string{"call"}, // require/require_relative
		CallTypes:             []string{"call"},
		NameField:             "name",
		BodyField:             "body",
		FunctionLabelParens:   true,
		ImportHandler:         nil, // Ruby imports are method calls
	}
}

func swiftConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              swift.GetLanguage(),
		ClassTypes:            []string{"class_declaration", "struct_declaration", "protocol_declaration", "enum_declaration"},
		FunctionTypes:         []string{"function_declaration"},
		ImportTypes:           []string{"import_declaration"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",
		BodyField:             "body",
		FunctionLabelParens:   true,
	}
}

func kotlinConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              kotlin.GetLanguage(),
		ClassTypes:            []string{"class_declaration", "object_declaration", "interface_declaration"},
		FunctionTypes:         []string{"function_declaration"},
		ImportTypes:           []string{"import_header"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",  // Kotlin uses "type_identifier" for class name
		BodyField:             "body",  // Kotlin uses "class_body"
		FunctionLabelParens:   true,
		NameFallbackChildTypes: []string{"type_identifier", "simple_identifier"},
		BodyFallbackChildTypes: []string{"class_body", "function_body"},
	}
}

func scalaConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              scala.GetLanguage(),
		ClassTypes:            []string{"class_definition", "object_definition", "trait_definition"},
		FunctionTypes:         []string{"function_definition"},
		ImportTypes:           []string{"import_declaration"},
		CallTypes:             []string{"call_expression"},
		NameField:             "name",
		BodyField:             "body",
		FunctionLabelParens:   true,
	}
}

func phpConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:              php.GetLanguage(),
		ClassTypes:            []string{"class_declaration", "interface_declaration", "trait_declaration"},
		FunctionTypes:         []string{"function_definition", "method_declaration"},
		ImportTypes:           []string{"namespace_use_declaration"},
		CallTypes:             []string{"function_call_expression", "member_call_expression"},
		NameField:             "name",
		BodyField:             "body",
		FunctionLabelParens:   true,
	}
}

func luaConfig() *LanguageConfig {
	return &LanguageConfig{
		Language:      lua.GetLanguage(),
		ClassTypes:    []string{},
		FunctionTypes: []string{"function_declaration", "local_function_declaration_statement"},
		ImportTypes:   []string{},
		CallTypes:     []string{"function_call"},
		NameField:     "name",
		BodyField:     "body",
		FunctionLabelParens: true,
	}
}

// Language-specific extra walk functions

func jsExtraWalk(w *Walker, node *sitter.Node, parentClassNID string) bool {
	// Handle arrow functions assigned to variables: const fn = () => {}
	if node.Type() == "lexical_declaration" || node.Type() == "variable_declaration" {
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child.Type() == "variable_declarator" {
				nameNode := child.ChildByFieldName("name")
				valueNode := child.ChildByFieldName("value")
				if nameNode != nil && valueNode != nil && valueNode.Type() == "arrow_function" {
					name := nameNode.Content(w.source)
					funcNID := graph.MakeID(w.stem, name)
					line := int(node.StartPoint().Row) + 1
					w.addNode(funcNID, name+"()", "code", line)
					fileNID := graph.MakeID(w.stem)
					w.addEdge(fileNID, funcNID, "contains", "EXTRACTED", 1.0, line)
					body := valueNode.ChildByFieldName("body")
					if body != nil {
						w.functionBodies = append(w.functionBodies, funcBody{funcNID, body})
					}
				}
			}
		}
		return true
	}
	return false
}

func goExtraWalk(w *Walker, node *sitter.Node, parentClassNID string) bool {
	// Handle Go type declarations: type MyStruct struct {}
	if node.Type() == "type_declaration" {
		for i := 0; i < int(node.ChildCount()); i++ {
			spec := node.Child(i)
			if spec.Type() == "type_spec" {
				nameNode := spec.ChildByFieldName("name")
				if nameNode != nil {
					name := nameNode.Content(w.source)
					classNID := graph.MakeID(w.stem, name)
					line := int(node.StartPoint().Row) + 1
					w.addNode(classNID, name, "code", line)
					fileNID := graph.MakeID(w.stem)
					w.addEdge(fileNID, classNID, "contains", "EXTRACTED", 1.0, line)
				}
			}
		}
		return true
	}
	return false
}

func rustExtraWalk(w *Walker, node *sitter.Node, parentClassNID string) bool {
	// Handle Rust impl blocks: impl MyStruct { ... }
	if node.Type() == "impl_item" {
		nameNode := node.ChildByFieldName("type")
		if nameNode == nil {
			// Try first identifier-like child
			for i := 0; i < int(node.ChildCount()); i++ {
				c := node.Child(i)
				if c.Type() == "type_identifier" || c.Type() == "generic_type" {
					nameNode = c
					break
				}
			}
		}
		if nameNode != nil {
			implName := nameNode.Content(w.source)
			implNID := graph.MakeID(w.stem, implName)
			// Walk body with this as parent class
			body := node.ChildByFieldName("body")
			if body != nil {
				for i := 0; i < int(body.ChildCount()); i++ {
					w.walk(body.Child(i), implNID)
				}
			}
		}
		return true
	}
	return false
}

// ensure imports are used
var _ = graph.MakeID

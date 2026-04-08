package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const version = "0.1.0"

type platformConfig struct {
	SkillDir   string // relative to home
	RegisterMD string // "claude" or "agents" or ""
	Trigger    string // "/graphify" or "$graphify"
}

var platforms = map[string]platformConfig{
	"claude": {
		SkillDir:   ".claude/skills/graphify-go",
		RegisterMD: "claude",
		Trigger:    "/graphify",
	},
	"codex": {
		SkillDir:   ".codex/skills/graphify-go",
		RegisterMD: "agents",
		Trigger:    "$graphify",
	},
}

// Install installs graphify-go as a skill for the specified platform.
func Install(platform string) error {
	if platform == "" {
		platform = "claude"
	}

	cfg, ok := platforms[platform]
	if !ok {
		return fmt.Errorf("unknown platform %q (supported: claude, codex)", platform)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	// Find graphify binary path
	binPath, err := os.Executable()
	if err != nil {
		binPath = "graphify"
	}

	// Write SKILL.md
	skillDir := filepath.Join(home, cfg.SkillDir)
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return err
	}

	skillContent := generateSkillMD(binPath, cfg.Trigger)
	skillPath := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(skillPath, []byte(skillContent), 0o644); err != nil {
		return err
	}
	fmt.Printf("  skill installed  ->  %s\n", skillPath)

	// Write version marker
	versionPath := filepath.Join(skillDir, ".graphify_version")
	_ = os.WriteFile(versionPath, []byte(version), 0o644)

	// Register in CLAUDE.md or AGENTS.md
	switch cfg.RegisterMD {
	case "claude":
		if err := registerClaude(home); err != nil {
			return err
		}
	case "agents":
		if err := registerAgents(); err != nil {
			return err
		}
	}

	fmt.Println()
	fmt.Println("Done. Open your AI coding assistant and type:")
	fmt.Println()
	fmt.Printf("  %s .\n", cfg.Trigger)
	fmt.Println()

	return nil
}

// Uninstall removes the graphify-go skill.
func Uninstall(platform string) error {
	if platform == "" {
		platform = "claude"
	}

	cfg, ok := platforms[platform]
	if !ok {
		return fmt.Errorf("unknown platform %q", platform)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	skillDir := filepath.Join(home, cfg.SkillDir)
	if err := os.RemoveAll(skillDir); err != nil {
		return err
	}
	fmt.Printf("  skill removed  ->  %s\n", skillDir)

	return nil
}

func registerClaude(home string) error {
	claudeMD := filepath.Join(home, ".claude", "CLAUDE.md")

	registration := `
# graphify-go
- **graphify-go** (` + "`~/.claude/skills/graphify-go/SKILL.md`" + `) - codebase to knowledge graph. Trigger: ` + "`/graphify`" + `
When the user types ` + "`/graphify`" + `, invoke the Skill tool with ` + "`skill: \"graphify-go\"`" + ` before doing anything else.
`

	data, err := os.ReadFile(claudeMD)
	if err != nil {
		if os.IsNotExist(err) {
			dir := filepath.Dir(claudeMD)
			_ = os.MkdirAll(dir, 0o755)
			if err := os.WriteFile(claudeMD, []byte(strings.TrimLeft(registration, "\n")), 0o644); err != nil {
				return err
			}
			fmt.Printf("  CLAUDE.md        ->  created at %s\n", claudeMD)
			return nil
		}
		return err
	}

	content := string(data)
	if strings.Contains(content, "graphify-go") {
		fmt.Printf("  CLAUDE.md        ->  already registered (no change)\n")
		return nil
	}

	content = strings.TrimRight(content, "\n") + registration
	if err := os.WriteFile(claudeMD, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("  CLAUDE.md        ->  skill registered in %s\n", claudeMD)

	return nil
}

func registerAgents() error {
	agentsMD := "AGENTS.md"

	section := `
## graphify-go

This project has a graphify knowledge graph at graphify-out/.

Rules:
- Before answering architecture or codebase questions, read graphify-out/GRAPH_REPORT.md for god nodes and community structure
- If graphify-out/graph.json exists, use it for structural queries
`

	data, err := os.ReadFile(agentsMD)
	if err != nil {
		if os.IsNotExist(err) {
			return os.WriteFile(agentsMD, []byte(strings.TrimLeft(section, "\n")), 0o644)
		}
		return err
	}

	content := string(data)
	if strings.Contains(content, "graphify-go") {
		fmt.Printf("  AGENTS.md        ->  already registered (no change)\n")
		return nil
	}

	content = strings.TrimRight(content, "\n") + section
	return os.WriteFile(agentsMD, []byte(content), 0o644)
}

func generateSkillMD(binPath, trigger string) string {
	return fmt.Sprintf(`---
name: graphify-go
description: Turn any codebase into a knowledge graph with community detection, interactive visualization, and audit report. Go-powered, 20x faster than Python.
trigger: %s
---

# %s — Knowledge Graph Generator

Turn any folder of code into a navigable knowledge graph with community detection, an honest audit trail, and three outputs: interactive HTML, queryable JSON, and GRAPH_REPORT.md.

## Usage

`+"`"+`
%s .                          # full pipeline on current directory
%s <path>                     # analyze specific path
%s . --update                 # incremental — only changed files
%s . --no-viz                 # skip HTML, just JSON + report
%s . --mode deep              # thorough extraction
`+"`"+`

## What You Must Do When Invoked

If no path was given, use `+"`"+`.`+"`"+` (current directory). Do not ask the user for a path.

### Step 1 — Run graphify-go

Execute the graphify binary:

`+"`"+``+"`"+``+"`"+`bash
%s <PATH>
`+"`"+``+"`"+``+"`"+`

Replace `+"`"+`<PATH>`+"`"+` with the user's path argument, or `+"`"+`.`+"`"+` if none was given.

This single command handles the entire pipeline:
1. Detects and classifies files (code, docs, images)
2. Extracts AST structure via tree-sitter (18 languages)
3. Builds knowledge graph with cross-file import resolution
4. Runs Louvain community detection
5. Analyzes god nodes, surprising connections, suggested questions
6. Generates graph.html, graph.json, and GRAPH_REPORT.md

### Step 2 — Present Results

After the command completes, read `+"`"+`graphify-out/GRAPH_REPORT.md`+"`"+` and present a summary:

1. **Corpus stats**: file count, node count, edge count, community count
2. **Top God Nodes**: the most connected core abstractions
3. **Surprising Connections**: unexpected cross-file relationships
4. **Suggested Questions**: what this graph is uniquely positioned to answer

### Step 3 — Open Visualization (optional)

Tell the user they can open `+"`"+`graphify-out/graph.html`+"`"+` in a browser for interactive exploration:
- Dark-themed vis.js graph with search and click-to-inspect
- Nodes colored by community, sized by degree
- Dashed edges for INFERRED/AMBIGUOUS relationships

## Querying the Graph

If the user asks a question about the codebase after graphify has run:

1. Read `+"`"+`graphify-out/graph.json`+"`"+`
2. Find relevant nodes by label matching
3. Traverse edges (BFS) to find related concepts
4. Use community assignments to understand module boundaries

## For --update

Pass `+"`"+`--update`+"`"+` to only re-extract changed files. The cache at `+"`"+`graphify-out/cache/`+"`"+` stores SHA256 hashes — unchanged files are skipped.

## Confidence Tagging

Every edge has a confidence level:
- **EXTRACTED**: Found directly in source (import, call, contains)
- **INFERRED**: Reasonable inference (cross-file reference, shared data)
- **AMBIGUOUS**: Uncertain — needs human review

## Supported Languages

Python, JavaScript, TypeScript, Go, Java, Rust, C, C++, C#, Ruby, Swift, Kotlin, Scala, PHP, Lua, and more (18 languages via tree-sitter).
`, trigger, trigger,
		trigger, trigger, trigger, trigger, trigger,
		binPath)
}

package detect

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileType classifies detected files.
type FileType string

const (
	Code     FileType = "code"
	Document FileType = "document"
	Paper    FileType = "paper"
	Image    FileType = "image"
)

var codeExts = newSet(".py", ".ts", ".js", ".tsx", ".jsx", ".go", ".rs", ".java",
	".cpp", ".c", ".h", ".hpp", ".rb", ".swift", ".kt", ".cs", ".scala", ".php",
	".lua", ".zig", ".ps1", ".ex", ".exs", ".m", ".mm")

var docExts = newSet(".md", ".txt", ".rst")
var paperExts = newSet(".pdf")
var imageExts = newSet(".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg")

var skipDirs = newSet(
	"venv", ".venv", "env", ".env", "node_modules", "__pycache__", ".git",
	"dist", "build", "target", "out", "site-packages", ".pytest_cache",
	".mypy_cache", ".ruff_cache", ".tox", ".eggs", "graphify-out",
)

var sensitivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\.env$`),
	regexp.MustCompile(`(?i)\.envrc$`),
	regexp.MustCompile(`(?i)\.(pem|key|p12|pfx|cert)$`),
	regexp.MustCompile(`(?i)(credential|secret|passwd|password|token|private_key)`),
	regexp.MustCompile(`(?i)(id_rsa|id_dsa|id_ecdsa|id_ed25519)`),
	regexp.MustCompile(`(?i)\.(netrc|pgpass|htpasswd)$`),
	regexp.MustCompile(`(?i)(aws_credentials|gcloud_credentials|service.account)`),
}

// Result holds file detection results.
type Result struct {
	Files          map[FileType][]string `json:"files"`
	TotalFiles     int                   `json:"total_files"`
	TotalWords     int                   `json:"total_words"`
	NeedsGraph     bool                  `json:"needs_graph"`
	Warning        string                `json:"warning,omitempty"`
	SkippedSensitive []string            `json:"skipped_sensitive,omitempty"`
}

// Detect walks root and classifies all files.
func Detect(root string) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	ignorePatterns, _ := LoadIgnorePatterns(filepath.Join(root, ".graphifyignore"))

	result := &Result{
		Files: map[FileType][]string{
			Code: {}, Document: {}, Paper: {}, Image: {},
		},
	}

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors
		}

		if d.IsDir() {
			name := d.Name()
			if skipDirs[name] || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}

		rel, _ := filepath.Rel(root, path)

		// Check .graphifyignore
		if matchesIgnore(rel, d.Name(), ignorePatterns) {
			return nil
		}

		// Check sensitive files
		if isSensitive(d.Name()) {
			result.SkippedSensitive = append(result.SkippedSensitive, rel)
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		ft := classifyExt(ext)
		if ft == "" {
			return nil
		}

		result.Files[ft] = append(result.Files[ft], rel)
		result.TotalFiles++

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Estimate word count from code + doc files
	result.TotalWords = estimateWords(root, result.Files)

	result.NeedsGraph = result.TotalFiles > 0

	if result.TotalFiles > 200 {
		result.Warning = "Large corpus (>200 files). Extraction may take a while."
	}

	return result, nil
}

func classifyExt(ext string) FileType {
	switch {
	case codeExts[ext]:
		return Code
	case docExts[ext]:
		return Document
	case paperExts[ext]:
		return Paper
	case imageExts[ext]:
		return Image
	default:
		return ""
	}
}

func isSensitive(name string) bool {
	for _, p := range sensitivePatterns {
		if p.MatchString(name) {
			return true
		}
	}
	return false
}

func estimateWords(root string, files map[FileType][]string) int {
	total := 0
	// Sample up to 20 files for word count estimation
	sampled := 0
	for _, ft := range []FileType{Code, Document} {
		for _, rel := range files[ft] {
			if sampled >= 20 {
				break
			}
			data, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				continue
			}
			words := len(strings.Fields(string(data)))
			total += words
			sampled++
		}
	}

	// Extrapolate
	totalFiles := len(files[Code]) + len(files[Document])
	if sampled > 0 && totalFiles > sampled {
		avg := total / sampled
		total = avg * totalFiles
	}

	return total
}

type set map[string]bool

func newSet(items ...string) set {
	s := make(set, len(items))
	for _, item := range items {
		s[item] = true
	}
	return s
}

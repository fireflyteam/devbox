package sync

import (
	"os"
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// IgnoreRules wraps gitignore matchers.
type IgnoreRules struct {
	matchers []*ignore.GitIgnore
}

// loadIgnoreRules collects .gitignore files in the sync directory.
func (e *Engine) loadIgnoreRules() (*IgnoreRules, error) {
	r := &IgnoreRules{}

	err := filepath.Walk(e.syncDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(e.syncDir, path)
		if rel == "." || strings.HasPrefix(rel, ".devbox") {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if info.Name() != ".gitignore" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		r.matchers = append(r.matchers, ignore.CompileIgnoreLines(lines...))
		return nil
	})

	return r, err
}

// Matches reports whether a path matches any loaded ignore rule.
func (r *IgnoreRules) Matches(relPath string) bool {
	if r == nil {
		return false
	}
	for _, m := range r.matchers {
		if m.MatchesPath(relPath) {
			return true
		}
	}
	return false
}

package mkdocs

import (
	"path/filepath"
	"testing"
)

// TestDocsUpToDate fails when the manual no longer matches the code. Run
// `task docs` after changing a widget, its defaults or the tutorial.
func TestDocsUpToDate(t *testing.T) {
	stale, err := Check(filepath.Join("..", "..", "docs"))
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("docs are stale, run `task docs`:\n%v", stale)
	}
}

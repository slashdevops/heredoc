package heredoc

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoDependencies keeps the module on the standard library only, tests
// included: go.mod requires nothing, and there is no go.sum.
func TestNoDependencies(t *testing.T) {
	t.Parallel()

	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}

	for line := range strings.Lines(string(mod)) {
		if strings.HasPrefix(strings.TrimSpace(line), "require") {
			t.Errorf("go.mod has %q: the module uses the standard library only", strings.TrimSpace(line))
		}
	}

	if _, err := os.Stat("go.sum"); err == nil {
		t.Error("go.sum exists: the module uses the standard library only")
	}
}

// GitHub decodes HTML entities before it hands a diagram to Mermaid, so a
// label written with &quot; reaches Mermaid as a quote that ends the label.
// Mermaid's own entity codes (#quot;, #lt;, #gt;, #amp;) are left alone by
// GitHub and decoded by Mermaid.
func TestNoDiagramUsesAnHTMLEntity(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.md")
	if err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{"docs", "examples"} {
		more, err := filepath.Glob(filepath.Join(dir, "*.md"))
		if err != nil {
			t.Fatal(err)
		}

		files = append(files, more...)
	}

	block := regexp.MustCompile("(?s)```mermaid\r?\n(.*?)```")
	entity := regexp.MustCompile(`&(quot|lt|gt|amp|#[0-9]+);`)
	diagrams := 0

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}

		for _, m := range block.FindAllStringSubmatch(string(raw), -1) {
			diagrams++

			if e := entity.FindString(m[1]); e != "" {
				t.Errorf("%s: a diagram uses the HTML entity %s, which GitHub decodes before Mermaid parses it: write #%s", f, e, e[1:])
			}
		}
	}

	if diagrams < 10 {
		t.Fatalf("read %d diagrams, want at least 10: the docs moved and this test reads nothing", diagrams)
	}
}

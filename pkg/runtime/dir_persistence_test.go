package runtime

import (
	"strings"
	"testing"
)

func TestBuildDataGoModNewAndPreserveExisting(t *testing.T) {
	// 1. Fresh go.mod generation in memory
	formatted, changed, err := BuildDataGoMod("my-system-dir", "github.com/fullstack-lang/gong", nil)
	if err != nil {
		t.Fatalf("BuildDataGoMod failed: %v", err)
	}
	if !changed {
		t.Fatalf("expected changed=true for newly created go.mod")
	}
	content := string(formatted)
	if !strings.Contains(content, "module my-system-dir") {
		t.Errorf("expected module my-system-dir, got:\n%s", content)
	}
	if !strings.Contains(content, "github.com/fullstack-lang/gong") {
		t.Errorf("expected require github.com/fullstack-lang/gong, got:\n%s", content)
	}

	// 2. Idempotency when passing identical existing go.mod
	formatted2, changed2, err := BuildDataGoMod("ignored-name", "github.com/fullstack-lang/gong", formatted)
	if err != nil {
		t.Fatalf("BuildDataGoMod second pass failed: %v", err)
	}
	if changed2 {
		t.Errorf("expected changed=false when existing go.mod already matches")
	}
	if string(formatted2) != content {
		t.Errorf("expected identical content on idempotent pass")
	}

	// 3. Preserving custom module name and extra requires
	customExisting := []byte("module custom.example/shared_data\n\ngo 1.24\n\nrequire example.com/other v1.2.3\n")
	merged, changed3, err := BuildDataGoMod("some_dir", "github.com/fullstack-lang/gong", customExisting)
	if err != nil {
		t.Fatalf("BuildDataGoMod merge failed: %v", err)
	}
	if !changed3 {
		t.Fatalf("expected changed=true when adding missing gong require")
	}
	mergedStr := string(merged)
	if !strings.Contains(mergedStr, "module custom.example/shared_data") ||
		!strings.Contains(mergedStr, "example.com/other v1.2.3") ||
		!strings.Contains(mergedStr, "github.com/fullstack-lang/gong") {
		t.Errorf("unexpected merged go.mod:\n%s", mergedStr)
	}
}

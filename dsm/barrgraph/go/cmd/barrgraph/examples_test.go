package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fullstack-lang/gong/dsm/barrgraph/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/barrgraph/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestBarrgraphExamplesLoadAndGalleryMenu(t *testing.T) {
	expectedExamples := []struct {
		filename       string
		minDiagrams    int
		wantInfluences int
	}{
		{"aviva_stool.go", 1, 0},
		{"cubism_and_abstract_art.go", 1, 49},
		{"modern_design.go", 1, 15},
		{"netherland_golden_century.go", 1, 19},
		{"renaissance.go", 1, 13},
	}

	// Verify stage.go exists for default `go run . edit data/stage.go` workflow
	stageFilePath := filepath.Join("data", "stage.go")
	if _, err := os.Stat(stageFilePath); err != nil {
		t.Fatalf("missing default data/stage.go: %v", err)
	}

	for _, ex := range expectedExamples {
		path := filepath.Join("data", ex.filename)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1StackDelta("barrgraph-test", path, "", true, true, true, true)
		stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

		diagrams := stack.Stage.GetInstancesSorted[*models.Diagram]()
		if len(diagrams) < ex.minDiagrams {
			t.Fatalf("%s: expected at least %d Diagram(s), got %d", ex.filename, ex.minDiagrams, len(diagrams))
		}

		influences := stack.Stage.GetInstancesSorted[*models.Influence]()
		if len(influences) != ex.wantInfluences {
			t.Fatalf("%s: expected %d Influences, got %d", ex.filename, ex.wantInfluences, len(influences))
		}

		svgObj := stager.GetSvgObject()
		if svgObj == nil || len(svgObj.Layers) == 0 {
			t.Fatalf("%s: expected rendered Barrgraph SVG object with non-empty layers", ex.filename)
		}
	}

	// Verify Gallery menu lists all 5 snake_case examples and excludes stage.go
	models.DataFS = &dataFS
	menuStack := level1stack.NewLevel1StackDelta("barrgraph-menu", stageFilePath, "", true, true, true, true)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe)

	var galleryNode *tree.Node
	for _, n := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Gallery" {
			galleryNode = n
			break
		}
	}
	if galleryNode == nil || galleryNode.Menu == nil {
		t.Fatalf("expected 'Gallery' tree node with Menu")
	}

	var gotButtons []string
	for _, btn := range galleryNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatalf("stage.go must be hidden from Gallery menu")
		}
		gotButtons = append(gotButtons, btn.Name)
	}
	if len(gotButtons) != len(expectedExamples) {
		t.Fatalf("expected %d Gallery menu buttons, got %d: %v", len(expectedExamples), len(gotButtons), gotButtons)
	}
	for _, ex := range expectedExamples {
		if !slices.Contains(gotButtons, ex.filename) {
			t.Fatalf("expected %q in Gallery menu buttons, got %v", ex.filename, gotButtons)
		}
	}
}

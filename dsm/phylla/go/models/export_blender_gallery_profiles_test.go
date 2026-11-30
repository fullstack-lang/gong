package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type stubGalleryExporter struct {
	script string
}

func (s stubGalleryExporter) GenerateGalleryMuseumBlenderPy(_ *Stager) string {
	return s.script
}

func TestRootLibraryGalleryMuseumButtonAndProfiles(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_root_gallery_btn")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.SetGalleryExporter(stubGalleryExporter{script: "# stub gallery script\n"})
	stager.enforceSemantic()

	rootLib := stager.GetRootLibrary()
	if rootLib == nil {
		t.Fatalf("expected non-nil root library")
	}

	subLib := (&Library{Name: "SubCollection"}).Stage(stage)
	rootLib.SubLibraries = append(rootLib.SubLibraries, subLib)

	treeInst := &tree.Tree{Name: "Test Library Tree"}
	stager.treeLibrary(treeInst, rootLib, &treeInst.RootNodes, VIEW_PLANT_2D)
	if len(treeInst.RootNodes) == 0 {
		t.Fatalf("expected root library node in tree")
	}
	rootNode := treeInst.RootNodes[0]

	// 1. Verify inline button on root node
	var foundInline *tree.Button
	for _, b := range rootNode.Buttons {
		if b.Name == "export Gallery Museum Blender (.py)" {
			foundInline = b
			break
		}
	}
	if foundInline == nil {
		t.Fatalf("expected inline 'export Gallery Museum Blender (.py)' button on root library node")
	}
	if foundInline.Icon != string(buttons.BUTTON_blender) {
		t.Errorf("expected inline button icon %q, got %q", buttons.BUTTON_blender, foundInline.Icon)
	}

	// 2. Verify menu button on root node
	var foundMenu *tree.Button
	if rootNode.Menu != nil {
		for _, b := range rootNode.Menu.Buttons {
			if b.Name == "export Gallery Museum Blender (.py)" {
				foundMenu = b
				break
			}
		}
	}
	if foundMenu == nil {
		t.Fatalf("expected menu 'export Gallery Museum Blender (.py)' button on root library node")
	}

	// 3. Verify sub-library does NOT duplicate root gallery export button
	for _, child := range rootNode.Children {
		if child.Name == "SubCollection" {
			for _, b := range child.Buttons {
				if b.Name == "export Gallery Museum Blender (.py)" {
					t.Errorf("did not expect root gallery export button on non-root sub-library")
				}
			}
		}
	}

	// 4. Verify WritePyGalleryGueridonData emits 3 stacked rings even when Flower Pot StackHeight == 2
	var flowerPot, vaseTrapeze *PlantAbstract
	for p := range stage.PlantAbstracts {
		switch p.Name {
		case "Flower Pot":
			flowerPot = p
		case "Vase Trapeze":
			vaseTrapeze = p
		}
	}
	if flowerPot == nil || vaseTrapeze == nil {
		t.Fatalf("expected both Flower Pot and Vase Trapeze in stage.go")
	}

	var sb strings.Builder
	if !WritePyGalleryCrystalVaseData(&sb, vaseTrapeze) {
		t.Fatalf("expected WritePyGalleryCrystalVaseData to succeed on Vase Trapeze")
	}
	if !WritePyGalleryGueridonData(&sb, flowerPot, 3) {
		t.Fatalf("expected WritePyGalleryGueridonData to succeed on Flower Pot")
	}
	out := sb.String()
	if !strings.Contains(out, "VASE_HAS_DATA = True") || !strings.Contains(out, "GUERIDON_HAS_DATA = True") {
		t.Errorf("expected both VASE_HAS_DATA and GUERIDON_HAS_DATA = True")
	}
	if strings.Count(out[strings.Index(out, "GUERIDON_LAYERS = ["):], `"ring_index":`) != 3 {
		t.Errorf("expected exactly 3 rings in GUERIDON_LAYERS")
	}
}

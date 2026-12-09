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

	// 3. Verify sub-library does NOT duplicate root gallery export button,
	// and Clock plant node exposes 'export Clock Museum Blender (.py)'
	var foundClockBlenderBtn *tree.Button
	for _, child := range rootNode.Children {
		if child.Name == "SubCollection" {
			for _, b := range child.Buttons {
				if b.Name == "export Gallery Museum Blender (.py)" {
					t.Errorf("did not expect root gallery export button on non-root sub-library")
				}
			}
		}
		if child.Name == "Clock" && child.Menu != nil {
			for _, b := range child.Menu.Buttons {
				if b.Name == "export Clock Museum Blender (.py)" {
					foundClockBlenderBtn = b
					break
				}
			}
		}
	}
	if foundClockBlenderBtn == nil {
		t.Fatalf("expected 'export Clock Museum Blender (.py)' button in Clock plant menu")
	}
	if foundClockBlenderBtn.Icon != string(buttons.BUTTON_blender) {
		t.Errorf("expected Clock Blender button icon %q, got %q", buttons.BUTTON_blender, foundClockBlenderBtn.Icon)
	}

	// 4. Verify WritePyGalleryGueridonData, WritePyGalleryCrystalVaseData, and WritePyGallerySuspensionData
	var flowerPot, vaseTrapeze, tubeVase *PlantAbstract
	for p := range stage.PlantAbstracts {
		switch p.Name {
		case "Flower Pot":
			flowerPot = p
		case "Vase Trapeze":
			vaseTrapeze = p
		}
		if p.PlantType == Suspension && tubeVase == nil {
			tubeVase = p
		}
	}
	if flowerPot == nil || vaseTrapeze == nil || tubeVase == nil {
		t.Fatalf("expected Flower Pot, Vase Trapeze, and TubeVase in stage.go")
	}

	var sb strings.Builder
	if !WritePyGalleryCrystalVaseData(&sb, vaseTrapeze) {
		t.Fatalf("expected WritePyGalleryCrystalVaseData to succeed on Vase Trapeze")
	}
	if !WritePyGalleryGueridonData(&sb, flowerPot, 3) {
		t.Fatalf("expected WritePyGalleryGueridonData to succeed on Flower Pot")
	}
	if !WritePyGallerySuspensionData(&sb, tubeVase) {
		t.Fatalf("expected WritePyGallerySuspensionData to succeed on TubeVase")
	}
	out := sb.String()
	if !strings.Contains(out, "VASE_HAS_DATA = True") || !strings.Contains(out, "GUERIDON_HAS_DATA = True") || !strings.Contains(out, "SUSP_HAS_DATA = True") {
		t.Errorf("expected VASE_HAS_DATA, GUERIDON_HAS_DATA, and SUSP_HAS_DATA = True")
	}
	if !strings.Contains(out, "VASE_STACK_HEIGHT = 1") || !strings.Contains(out, "VASE_COLOR_COMBINATION = 2") || !strings.Contains(out, `VASE_BASE_COLOR_HEX = "#4a4e54"`) {
		t.Errorf("expected Vase Trapeze profile to emit VASE_STACK_HEIGHT=1, VASE_COLOR_COMBINATION=2, VASE_BASE_COLOR_HEX=#4a4e54")
	}
	vaseUpper := out[strings.Index(out, "VASE_UPPER_CRYSTAL_RINGS = ["):]
	vaseUpper = vaseUpper[:strings.Index(vaseUpper, "]\n")]
	if strings.Count(vaseUpper, `"ring_index":`) != 0 {
		t.Errorf("expected 0 upper rings when Vase Trapeze StackHeight=1, got:\n%s", vaseUpper)
	}
	if !strings.Contains(out, "SUSP_VOID_LAMPS = [") || !strings.Contains(out, "SUSP_VOID_LAMP_DIAMETER =") || !strings.Contains(out, `"sphere_radius_mm":`) {
		t.Errorf("expected SUSP_VOID_LAMPS, SUSP_VOID_LAMP_DIAMETER, and sphere_radius_mm in suspension profile output")
	}
	gueridonPart := out[strings.Index(out, "GUERIDON_LAYERS = ["):]
	gueridonPart = gueridonPart[:strings.Index(gueridonPart, "]\n")]
	if strings.Count(gueridonPart, `"ring_index":`) != 3 {
		t.Errorf("expected exactly 3 rings in GUERIDON_LAYERS")
	}
}

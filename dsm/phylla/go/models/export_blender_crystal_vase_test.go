package models

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestGenerateVaseTrapezeCrystalTableBlenderPyFromStage(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_blender_crystal_vase_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}

	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	var vaseTrapeze, flowerPot *PlantAbstract
	for plant := range stage.PlantAbstracts {
		switch plant.Name {
		case "Vase Trapeze":
			vaseTrapeze = plant
		case "Flower Pot":
			flowerPot = plant
		}
	}
	if vaseTrapeze == nil || vaseTrapeze.TubeVaseAbstract == nil {
		t.Fatalf("expected restored 'Vase Trapeze' PlantAbstract in stage.go")
	}
	if flowerPot == nil || flowerPot.TubeVaseAbstract == nil {
		t.Fatalf("expected 'Flower Pot' PlantAbstract beside 'Vase Trapeze' in stage.go")
	}

	// Verify restored Vase Trapeze (RadialRepetitions = 3) and Flower Pot (RadialRepetitions = 1) sit beside each other
	if vaseTrapeze.TubeVaseAbstract.RadialRepetitions != 3 {
		t.Errorf("expected Vase Trapeze RadialRepetitions=3, got %d", vaseTrapeze.TubeVaseAbstract.RadialRepetitions)
	}
	if flowerPot.TubeVaseAbstract.RadialRepetitions != 1 {
		t.Errorf("expected Flower Pot RadialRepetitions=1, got %d", flowerPot.TubeVaseAbstract.RadialRepetitions)
	}

	var lib *Library
	for l := range stage.Librarys {
		if l.IsRootLibrary {
			lib = l
			break
		}
	}
	if lib == nil {
		t.Fatalf("expected root Library in stage.go")
	}
	idxVase := slices.Index(lib.Plants, vaseTrapeze)
	idxPot := slices.Index(lib.Plants, flowerPot)
	if idxVase < 0 || idxPot < 0 || (idxPot-idxVase != 1 && idxVase-idxPot != 1) {
		t.Errorf("expected 'Vase Trapeze' (idx=%d) and 'Flower Pot' (idx=%d) to be adjacent in Library.Plants", idxVase, idxPot)
	}

	pyScript := GenerateVaseTrapezeCrystalTableBlenderPy(vaseTrapeze)
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Crystal Vase Blender Python script for %q", vaseTrapeze.Name)
	}

	requiredSnippets := []string{
		"East_France_Crystal_Vase_Table",
		"VASE_BASE_TARGET_HEIGHT_M = 0.250000",
		"TABLE_TOP_Z_M = 0.750000",
		"RADIAL_REPETITIONS = 3",
		"EAST_OF_FRANCE_CRYSTAL_PALETTE = [",
		"Bleu_Cobalt_de_Saint_Louis",
		"Rouge_a_l_Or_de_Baccarat",
		"Ambre_Imperial_Daum_Nancy",
		"Vert_Chartreuse_de_Saint_Louis",
		"Amethyste_de_Lorraine",
		"ShaderNodeVolumeAbsorption",
		"UPPER_CRYSTAL_RINGS = [",
		`"ring_index": 4`,
		"BASE_PROFILE = [",
		"RING_PROFILE = [",
		"Crystal_Vase_00_Base_25cm",
		"01_East_France_Crystal_Vase",
		"02_Water_And_Cut_Flowers",
		"03_French_Walnut_Table",
		"04_Lorraine_Salon_Backdrop",
		"build_crystal_vase",
		"build_flowers_and_water",
		"build_salon_table_and_interior",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(pyScript, snippet) {
			t.Errorf("expected generated Crystal Vase Blender script to contain %q", snippet)
		}
	}

	// Verify tree menu button on VaseTrapeze plant
	var nodes []*tree.Node
	stager.treePlant(vaseTrapeze, &nodes, vaseTrapeze.CurrentView)
	if len(nodes) == 0 {
		t.Fatalf("expected treePlant to append a plant node")
	}
	var foundBtn *tree.Button
	for _, btn := range nodes[0].Menu.Buttons {
		if btn.Name == "export Crystal Vase Blender (.py)" {
			foundBtn = btn
			break
		}
	}
	if foundBtn == nil {
		t.Fatalf("expected 'export Crystal Vase Blender (.py)' button in VaseTrapeze menu")
	}
	if foundBtn.Icon != string(buttons.BUTTON_blender) {
		t.Errorf("expected Blender button icon %q, got %q", buttons.BUTTON_blender, foundBtn.Icon)
	}

	tmpOut := filepath.Join("/tmp", "vase_trapeze_crystal_vase_blender.py")
	if err := os.WriteFile(tmpOut, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpOut, err)
	}
	t.Logf("Generated %s (%d bytes) for %q", tmpOut, len(pyScript), vaseTrapeze.Name)
}

func TestGenerateVaseTrapezeCrystalTableBlenderPyVariants(t *testing.T) {
	if got := GenerateVaseTrapezeCrystalTableBlenderPy(nil); got != "" {
		t.Errorf("expected empty output for nil plant")
	}

	stage := NewStage("test_crystal_vase_variants")
	lib := (&Library{
		Name:              "Herbarium",
		NbPixPerCharacter: 8.0,
		IsRootLibrary:     true,
	}).Stage(stage)

	plant := (&PlantAbstract{
		Name:               "Crystal Vase Variant",
		PlantType:          VaseTrapeze,
		CurrentView:        VIEW_VASE_TRAPEZE_3D,
		N:                  1,
		M:                  3,
		StackHeight:        6,
		RhombusInsideAngle: 130.0,
		RhombusSideLength:  100.0,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	vase := (&TubeVaseAbstract{
		Name:                         "Crystal Vase Variant-TubeVaseAbstract",
		Z_Ribbon:                     7.57,
		RibbonVerticalScale:          6.33,
		TopPlaneHeight:               0.65,
		BottomPlaneHeight:            0.15,
		BaseRingBottomPlaneHeight:    0.25,
		ProjectionAngle:              -14.90,
		BasePlateHeight:              0.26,
		CarvedOutTopRingsParameter:   0.35,
		BulbousStartTangentMagnitude: 7.79,
		BulbousEndAngle:              50.0,
		BulbousEndTangentMagnitude:   3.95,
		HasConstantThickness:         true,
		HasCurvedWall:                true,
		WallCurvature:                -0.20,
		HasLip:                       true,
		LipHeight:                    0.042,
		LipWidth:                     0.06,
		RelativeVerticalThickness:    0.08,
		RotationRatio:                1.0,
		RadialRepetitions:            3,
		ColorCombination:             8,
	}).Stage(stage)
	plant.TubeVaseAbstract = vase

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	pyCurvedLip := GenerateVaseTrapezeCrystalTableBlenderPy(plant)
	if !strings.Contains(pyCurvedLip, `"ring_index": 5`) || !strings.Contains(pyCurvedLip, "IS_CURVED_WALL = True") || !strings.Contains(pyCurvedLip, "HAS_LIP = True") {
		t.Errorf("expected curved + lip crystal vase script with 5 upper rings for StackHeight=6")
	}

	// Single-ring fallback when StackHeight == 1
	plant.StackHeight = 1
	stager.enforceSemantic()
	pySingle := GenerateVaseTrapezeCrystalTableBlenderPy(plant)
	if len(pySingle) == 0 || !strings.Contains(pySingle, `"ring_index": 1`) {
		t.Errorf("expected non-empty crystal vase script with 1 fallback upper ring when StackHeight=1")
	}
}

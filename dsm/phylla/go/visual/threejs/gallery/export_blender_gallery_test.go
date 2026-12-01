package gallery

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func TestGenerateGalleryMuseumBlenderPyFromStage(t *testing.T) {
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := models.NewStage("test_gallery_museum_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.SetGalleryExporter(NewGalleryExporter())
	stager.EnforceSemanticForTest()

	pyScript := stager.GenerateGalleryMuseumBlenderPy()
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Gallery Museum Blender Python script")
	}

	requiredSnippets := []string{
		"Phylla_Gallery_Museum_Collection",
		"HAS_STOOL_DATA = True",
		"HAS_LOW_TABLE_DATA = True",
		"HAS_MIRROR_DATA = True",
		"HAS_CLOCK_DATA = True",
		"VASE_HAS_DATA = True",
		"GUERIDON_HAS_DATA = True",
		"SUSP_HAS_DATA = True",
		"SUSP_VOID_LAMP_DIAMETER =",
		"SUSP_VOID_LAMPS = [",
		`"sphere_radius_mm":`,
		"Phylla_VoidLamp_Sphere_",
		`"ring_index": 1`,
		`"ring_index": 2`,
		`"ring_index": 3`,
		"Phylla_Stool_Hero_450mm",
		"Phylla_LowTable_Inner_Top",
		"Phylla_LowTable_Crescent_Extensions",
		"ADD_VASE_WATER_AND_FLOWERS = False",
		"Gallery_Crystal_Uniform_Iris_",
		"Phylla_VaseTrapeze_00_Base_25cm",
		"Phylla_Gueridon_Black_Ring_",
		"GUERIDON_TOP_GLASS_THICKNESS_M = 0.0030",
		"GUERIDON_CRESCENT_GLASS_THICKNESS_M = 0.0026",
		"Phylla_Gueridon_Window_Top_Horizontal",
		"Phylla_Gueridon_Window_Ring_",
		"build_beveled_glass_slab_2d",
		"Phylla_Mirror_Central_Core",
		"Phylla_Mirror_Crescent_Petals",
		"Phylla_Clock_Outer_Disc",
		"Phylla_Clock_Minutes_Disc",
		"Phylla_Clock_Hours_Disc",
		"Phylla_Clock_Back_Gold",
		"Phylla_Clock_Hours_Alabaster",
		"Phylla_Clock_Minutes_Platinum",
		"06_Phylla_Tube_Vase_Suspension",
		"Phylla_Suspension_MatteAluminium_RingMat_",
		"build_tube_vase_suspension_in_gallery",
		"build_gallery_sofa",
		"build_museum_gallery_architecture",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(pyScript, snippet) {
			t.Errorf("expected generated Gallery Museum Blender script to contain %q", snippet)
		}
	}

	// Ensure GUERIDON_LAYERS contains exactly 3 rotated/stacked rings (no 4th ring)
	gueridonSection := pyScript[strings.Index(pyScript, "GUERIDON_LAYERS = ["):]
	gueridonEnd := strings.Index(gueridonSection, "]\n")
	if gueridonEnd > 0 {
		gueridonSection = gueridonSection[:gueridonEnd]
	}
	if strings.Count(gueridonSection, `"ring_index":`) != 3 {
		t.Errorf("expected exactly 3 rings in GUERIDON_LAYERS, got:\n%s", gueridonSection)
	}

	tmpOut := filepath.Join("/tmp", "phylla_gallery_museum_blender.py")
	if err := os.WriteFile(tmpOut, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpOut, err)
	}
	t.Logf("Generated %s (%d bytes)", tmpOut, len(pyScript))

	// Also verify gallery export when Clock curved V cutout option is enabled
	for p := range stage.PlantAbstracts {
		if p.PlantType == models.Clock && p.ClockAbstract != nil {
			p.ClockAbstract.HasCurvedVCutout = true
			p.ClockAbstract.VCutoutHalfAngleDeg = 9.0
			p.ClockAbstract.VCutoutConvexity = 0.045
		}
	}
	pyScriptV := stager.GenerateGalleryMuseumBlenderPy()
	if !strings.Contains(pyScriptV, "HAS_CLOCK_DATA = True") {
		t.Fatalf("expected HAS_CLOCK_DATA = True when HasCurvedVCutout is enabled")
	}
	tmpOutV := filepath.Join("/tmp", "phylla_gallery_museum_clock_v_blender.py")
	if err := os.WriteFile(tmpOutV, []byte(pyScriptV), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpOutV, err)
	}
}

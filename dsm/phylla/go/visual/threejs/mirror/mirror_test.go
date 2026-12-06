package mirror

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func TestMirrorGeometryAndExports(t *testing.T) {
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_mirror")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("ParseAstFile failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.EnforceSemanticForTest()

	var plant *models.PlantAbstract
	for p := range stage.PlantAbstracts {
		if p.PlantType == models.Mirror {
			plant = p
			break
		}
	}
	if plant == nil {
		t.Fatalf("Mirror plant not found in stage.go")
	}

	contours := computeMirrorContours(plant)
	if contours == nil || len(contours.coreLoop) < 20 || len(contours.petalLoops) != plant.MirrorAbstract.PetalCount {
		t.Fatalf("expected %d mirror petals and valid core loop, got contours=%v", plant.MirrorAbstract.PetalCount, contours)
	}

	obj := GenerateMirrorOBJ(stager, plant)
	if !strings.Contains(obj, "o Mirror_Central_Core") || !strings.Contains(obj, "o Mirror_Crescent_Petals") {
		t.Fatalf("unexpected Mirror OBJ output (len=%d)", len(obj))
	}

	stl := GenerateMirrorSTL(stager, plant)
	if !strings.Contains(stl, "solid Phylla_Mirror") || !strings.Contains(stl, "facet normal") {
		t.Fatalf("unexpected Mirror STL output (len=%d)", len(stl))
	}

	dxf := GenerateMirror2DDXF(stager, plant)
	if !strings.Contains(dxf, "MIRROR_CORE") || !strings.Contains(dxf, "MIRROR_PETALS") {
		t.Fatalf("unexpected Mirror 2D DXF output (len=%d)", len(dxf))
	}

	py := GenerateMirrorMuseumBlenderPy(stager, plant)
	for _, snippet := range []string{
		"MIRROR_CORE_VERTS = [",
		"MIRROR_PETALS_VERTS = [",
		"01_Mirror_Front_Gallery_View",
		"02_Mirror_Three_Quarter_View",
		"PHYLLA_OUT_DIR",
	} {
		if !strings.Contains(py, snippet) {
			t.Errorf("Mirror Blender script missing %q", snippet)
		}
	}
}

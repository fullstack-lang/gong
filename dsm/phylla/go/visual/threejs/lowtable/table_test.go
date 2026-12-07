package lowtable

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func TestTableGeometryAndExports(t *testing.T) {
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_table")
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
		if p.PlantType == models.Table {
			plant = p
			break
		}
	}
	if plant == nil {
		t.Fatalf("Table plant not found in stage.go")
	}

	// 1. Default unstacked nested layout
	data := computeTableData(plant)
	if data == nil || len(data.extSections) != plant.TableAbstract.ExtensionCount || len(data.innerSection.legPts) != 3 {
		t.Fatalf("expected %d extension sections and 3 inner legs, got %v", plant.TableAbstract.ExtensionCount, data)
	}

	obj := GenerateTableOBJ(stager, plant)
	if !strings.Contains(obj, "o Table_Inner_Top") || !strings.Contains(obj, "o Table_Extension_Tops") || !strings.Contains(obj, "o Table_Cylindrical_Legs") {
		t.Fatalf("unexpected Table OBJ output (len=%d)", len(obj))
	}

	stl := GenerateTableSTL(stager, plant)
	if !strings.Contains(stl, "solid Phylla_Table") || !strings.Contains(stl, "facet normal") {
		t.Fatalf("unexpected Table STL output (len=%d)", len(stl))
	}

	dxf := GenerateTable2DDXF(stager, plant)
	if !strings.Contains(dxf, "TABLE_INNER_TOP") || !strings.Contains(dxf, "TABLE_EXTENSION_TOPS") || !strings.Contains(dxf, "TABLE_LEG_LOCATIONS") {
		t.Fatalf("unexpected Table 2D DXF output (len=%d)", len(dxf))
	}

	// 2. Stacked mode + explosion offset
	plant.TableAbstract.IsStackedMode = true
	plant.TableAbstract.ExplosionOffset = 0.25
	stackedData := computeTableData(plant)
	if stackedData == nil || stackedData.topY <= data.topY {
		t.Fatalf("expected stacked table topY (%.2f) > unstacked topY (%.2f)", stackedData.topY, data.topY)
	}

	py := GenerateTableMuseumBlenderPy(stager, plant)
	for _, snippet := range []string{
		"TABLE_INNER_VERTS = [",
		"TABLE_EXT_VERTS = [",
		"TABLE_LEGS_VERTS = [",
		"Parisian_Salon_Low_Table",
		"PHYLLA_OUT_DIR",
	} {
		if !strings.Contains(py, snippet) {
			t.Errorf("Low Table Blender script missing %q", snippet)
		}
	}

	// 3. Detached outer ring + companion stools configuration (must preserve caller's TableAbstract flags)
	pyDetached := GenerateTableStoolsDetachedBlenderPy(stager, plant)
	if !plant.TableAbstract.IsStackedMode || plant.TableAbstract.ExplosionOffset != 0.25 {
		t.Fatalf("GenerateTableStoolsDetachedBlenderPy mutated plant.TableAbstract")
	}
	for _, snippet := range []string{
		"MAIN_TABLE_INNER_VERTS = [",
		"MAIN_TABLE_EXT_VERTS = [",
		"MAIN_TABLE_LEGS_VERTS = [",
		"DETACHED_RING_TOP_VERTS = [",
		"DETACHED_RING_LEGS_VERTS = [",
		"STOOL_MONOLITH_VERTS = [",
		"STOOL_PLACEMENTS = [",
		"Salon_Low_Table_Beside_Stools_Detached_Ring",
		"Phylla_LowTable_Detached_Crescent_Ring",
	} {
		if !strings.Contains(pyDetached, snippet) {
			t.Errorf("Low Table + Stools (Detached Ring) Blender script missing %q", snippet)
		}
	}
	if outScript := os.Getenv("PHYLLA_WRITE_DETACHED_SCRIPT"); outScript != "" {
		if err := os.WriteFile(outScript, []byte(pyDetached), 0o644); err != nil {
			t.Fatalf("failed writing %s: %v", outScript, err)
		}
	}
}

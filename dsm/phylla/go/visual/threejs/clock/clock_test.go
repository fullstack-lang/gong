package clock

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func loadSpecimenPlant(t *testing.T, targetType models.PlantType) (*models.Stager, *models.PlantAbstract) {
	t.Helper()
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_clock")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("ParseAstFile failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.EnforceSemanticForTest()

	for p := range stage.PlantAbstracts {
		if p.PlantType == targetType {
			return stager, p
		}
	}
	t.Fatalf("plant of type %s not found in stage.go", targetType)
	return nil, nil
}

func TestClockGeometryAndExports(t *testing.T) {
	stager, plant := loadSpecimenPlant(t, models.Clock)

	obj := GenerateClockOBJ(stager, plant)
	if !strings.Contains(obj, "o Clock_Outer_Disc") || !strings.Contains(obj, "o Clock_Minutes_Disc") || !strings.Contains(obj, "o Clock_Hours_Disc") {
		t.Fatalf("unexpected Clock OBJ output (len=%d)", len(obj))
	}

	stl := GenerateClockSTL(stager, plant)
	if !strings.Contains(stl, "solid Phylla_Clock") || !strings.Contains(stl, "facet normal") {
		t.Fatalf("unexpected Clock STL output (len=%d)", len(stl))
	}

	plant.ClockAbstract.HasHangingKeyhole = true
	dxf := GenerateClock2DDXF(stager, plant)
	if !strings.Contains(dxf, "CLOCK_OUTER_DISC") || !strings.Contains(dxf, "CLOCK_MINUTES_DISC") || !strings.Contains(dxf, "CLOCK_HOURS_DISC") {
		t.Fatalf("unexpected Clock 2D DXF output (len=%d)", len(dxf))
	}
}

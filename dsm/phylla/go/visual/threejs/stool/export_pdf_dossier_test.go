package stool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func TestStoolManufacturingPDFUpperLegContours(t *testing.T) {
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := models.NewStage("test_stool_pdf_upper_legs")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.SetStool3DUpdater(&Stool3DStageUpdater{})
	stager.EnforceSemanticForTest()

	var stoolPlant *models.PlantAbstract
	for p := range stage.PlantAbstracts {
		if p.PlantType == models.Stool && p.StoolAbstract != nil {
			stoolPlant = p
			break
		}
	}
	if stoolPlant == nil {
		t.Fatalf("expected Stool plant in stage.go")
	}

	stage3d := threejs.NewStage("test_stool_metrics")
	res := ComputeStoolGeometries(stage3d, stager, stoolPlant)
	if res == nil {
		t.Fatalf("expected non-nil StoolGeometriesResult")
	}
	normalizeStoolResultToHeight(res, 450.0)
	m := computeDossierMetrics(stoolPlant, res)
	if len(m.UpperLegAtSeatTop0CAD) < 6 {
		t.Fatalf("expected UpperLegAtSeatTop0CAD to be populated, got %d pts", len(m.UpperLegAtSeatTop0CAD))
	}
	if len(m.UpperLegAtSeatBot0CAD) < 6 {
		t.Fatalf("expected UpperLegAtSeatBot0CAD to be populated, got %d pts", len(m.UpperLegAtSeatBot0CAD))
	}

	pdfBytes := GenerateStoolManufacturingPDF(stager, stoolPlant)
	if len(pdfBytes) < 10000 {
		t.Fatalf("expected substantial PDF dossier, got %d bytes", len(pdfBytes))
	}
	pdfStr := string(pdfBytes)
	for _, snippet := range []string{
		"UPPER LEGS @ SEAT TOP",
		"UPPER LEGS @ SEAT BOT",
		"FEET PROJECTED ON FLOOR",
		"ELEVATION 1",
		"ELEVATION 2",
		"DWG / CNC Z=0 PROJECTED CONTOUR SET",
	} {
		if !strings.Contains(pdfStr, snippet) {
			t.Errorf("expected PDF content stream to contain %q", snippet)
		}
	}
	if strings.Contains(pdfStr, "DXF") {
		t.Errorf("expected PDF dossier to reference DWG instead of DXF")
	}

	outPDF := "/tmp/stool_manufacturing_dossier.pdf"
	if err := os.WriteFile(outPDF, pdfBytes, 0644); err != nil {
		t.Fatalf("failed writing %s: %v", outPDF, err)
	}
}

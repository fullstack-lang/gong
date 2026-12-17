package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/archimate/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
)

func TestGenerateAndVerifyReferenceExamples(t *testing.T) {
	if os.Getenv("GENERATE_ARCHIMATE_EXAMPLES") == "1" {
		if err := os.MkdirAll("data", 0o755); err != nil {
			t.Fatalf("MkdirAll data failed: %v", err)
		}

		type seedSpec struct {
			fileName     string
			populate     func(*models.Stage)
			alsoArchiXML string
			alsoExchXML  string
		}
		specs := []seedSpec{
			{
				fileName:     "simple_layered_webapp.go",
				populate:     models.PopulateSimpleLayeredWebAppStage,
				alsoArchiXML: "simple_layered_webapp.archimate",
			},
			{
				fileName: "simple_cloud_migration_sketch.go",
				populate: models.PopulateCloudMigrationSketchCanvasStage,
			},
			{
				fileName:    "archisurance_enterprise.go",
				populate:    models.PopulateArchiSuranceEnterpriseStage,
				alsoExchXML: "archisurance_exchange.xml",
			},
			{
				fileName: "lara_swim_atm_archimate.go",
				populate: models.PopulateLaraSwimATMStage,
			},
			{
				fileName: "industrial_iiot_digital_twin.go",
				populate: models.PopulateIndustrialIIoTDigitalTwinStage,
			},
		}

		for idx, sp := range specs {
			st := models.NewStage("archimate")
			sp.populate(st)
			_ = models.NewStager(http.NewServeMux(), st, nil)
			st.Clean()
			outGo := filepath.Join("data", sp.fileName)
			_ = os.Remove(outGo)
			st.MarshallFile(outGo, "main")
			if idx == 0 {
				// Also write default data/stage.go from the first example
				defaultStage := filepath.Join("data", "stage.go")
				_ = os.Remove(defaultStage)
				st.MarshallFile(defaultStage, "main")
			}
			if sp.alsoArchiXML != "" {
				xmlBytes, err := models.MarshalArchiNativeXML(st)
				if err != nil {
					t.Fatalf("MarshalArchiNativeXML(%s): %v", sp.fileName, err)
				}
				if err := os.WriteFile(filepath.Join("data", sp.alsoArchiXML), xmlBytes, 0o644); err != nil {
					t.Fatalf("WriteFile(%s): %v", sp.alsoArchiXML, err)
				}
			}
			if sp.alsoExchXML != "" {
				xmlBytes, err := models.MarshalOpenExchangeXML(st)
				if err != nil {
					t.Fatalf("MarshalOpenExchangeXML(%s): %v", sp.fileName, err)
				}
				if err := os.WriteFile(filepath.Join("data", sp.alsoExchXML), xmlBytes, 0o644); err != nil {
					t.Fatalf("WriteFile(%s): %v", sp.alsoExchXML, err)
				}
			}
		}
	}

	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("ReadDir(data) failed: %v", err)
	}

	checkedCount := 0
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "dummy.go" {
			continue
		}
		name := entry.Name()
		path := filepath.Join("data", name)
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".go" && ext != ".archimate" && ext != ".xml" {
			continue
		}
		checkedCount++
		t.Run(name, func(t *testing.T) {
			if ext == ".go" {
				stack := level1stack.NewLevel1Stack("archimate", path, "", true, false, true)
				stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
				if len(stack.Stage.GetInstancesByOrder[*models.ArchimateElement]()) == 0 {
					t.Fatalf("%s: expected non-empty ArchimateElements", name)
				}
				if stager.GetSvgObject() == nil {
					t.Fatalf("%s: expected rendered SVG object", name)
				}
				// Round-trip export both XML dialects
				if _, err := models.MarshalArchiNativeXML(stack.Stage); err != nil {
					t.Fatalf("%s: MarshalArchiNativeXML failed: %v", name, err)
				}
				if _, err := models.MarshalOpenExchangeXML(stack.Stage); err != nil {
					t.Fatalf("%s: MarshalOpenExchangeXML failed: %v", name, err)
				}
			} else {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("ReadFile(%s): %v", path, err)
				}
				st := models.NewStage("archimate")
				if err := models.ImportArchimateXML(st, raw); err != nil {
					t.Fatalf("ImportArchimateXML(%s): %v", path, err)
				}
				stager := models.NewStager(http.NewServeMux(), st, nil)
				if len(st.GetInstancesByOrder[*models.ArchimateElement]()) == 0 {
					t.Fatalf("%s: expected non-empty ArchimateElements", name)
				}
				if stager.GetSvgObject() == nil {
					t.Fatalf("%s: expected rendered SVG object", name)
				}
			}
		})
	}

	if checkedCount < 6 {
		t.Fatalf("expected at least 6 example files in data/, checked %d", checkedCount)
	}
}

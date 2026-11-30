//go:build !js

package models_test

import (
	"encoding/xml"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	reqif_xsd "github.com/fullstack-lang/gong/app/reqif/go/models"
	reqif_embed "github.com/fullstack-lang/gong/dsm/reqif/go"
	reqif "github.com/fullstack-lang/gong/dsm/reqif/go/models"
	reqif_probe "github.com/fullstack-lang/gong/dsm/reqif/go/models/probe"
	trace "github.com/fullstack-lang/gong/dsm/reqif/trace/go/models"
)

func TestReqIFExportAndMultiDSMDirectoryLifecycle(t *testing.T) {
	traceStage := trace.NewStage("reqif_multidsm")
	trace.PopulateSampleMultiDSMStage(traceStage)

	// 1. Verify live reverse interfaces on SpecObjects
	req1 := traceStage.ReqifStage.GetInstancesMapByName[*reqif.SpecObject]()["SYS-REQ-001"]
	if req1 == nil {
		t.Fatal("expected SYS-REQ-001 in ReqifStage")
	}
	if len(req1.IF_to_allocations) != 1 || req1.IF_to_allocations[0].GetName() != "Alloc_AttitudeControlLoop" {
		t.Fatalf("expected SYS-REQ-001.IF_to_allocations == [Alloc_AttitudeControlLoop], got %+v", req1.IF_to_allocations)
	}
	if len(req1.IF_to_verifications) != 1 || req1.IF_to_verifications[0].GetVerificationMethod() != "Test" {
		t.Fatalf("expected SYS-REQ-001.IF_to_verifications == [Test], got %+v", req1.IF_to_verifications)
	}

	// 2. Verify "Export to ReqIF" button & MarshalReqIFXML produce valid OMG ReqIF 1.2 XML via app/reqif/go/models
	mux := http.NewServeMux()
	p := reqif_probe.NewProbe(mux, reqif_embed.GoModelsDir, reqif_embed.GoDiagramsDir, true, traceStage.ReqifStage)
	stager := reqif.NewStager(mux, traceStage.ReqifStage, p)
	stager.ExportReqIF()

	xmlBytes, err := reqif.MarshalReqIFXML(traceStage.ReqifStage)
	if err != nil {
		t.Fatalf("MarshalReqIFXML failed: %v", err)
	}
	xmlStr := string(xmlBytes)
	if !strings.Contains(xmlStr, `xmlns="http://www.omg.org/spec/ReqIF/20110401/reqif.xsd"`) ||
		!strings.Contains(xmlStr, `<xhtml:div>The flight controller shall maintain roll and pitch attitude`) ||
		!strings.Contains(xmlStr, `<SPEC-RELATION `) ||
		!strings.Contains(xmlStr, `<SPEC-HIERARCHY `) {
		t.Fatalf("unexpected ReqIF XML output:\n%s", xmlStr)
	}

	var parsedXSD reqif_xsd.REQ_IF
	if err := xml.Unmarshal(xmlBytes, &parsedXSD); err != nil {
		t.Fatalf("xml.Unmarshal into app/reqif/go/models.REQ_IF failed: %v", err)
	}
	if parsedXSD.THE_HEADER == nil || parsedXSD.THE_HEADER.REQ_IF_HEADER == nil ||
		parsedXSD.THE_HEADER.REQ_IF_HEADER.TITLE != "Autonomous Drone Flight Control System Requirements" {
		t.Fatalf("unexpected REQ-IF-HEADER after XML round-trip: %+v", parsedXSD.THE_HEADER)
	}
	if parsedXSD.CORE_CONTENT == nil || parsedXSD.CORE_CONTENT.REQ_IF_CONTENT == nil ||
		len(parsedXSD.CORE_CONTENT.REQ_IF_CONTENT.SPEC_OBJECTS.SPEC_OBJECT) != 4 ||
		len(parsedXSD.CORE_CONTENT.REQ_IF_CONTENT.SPEC_RELATIONS.SPEC_RELATION) != 2 ||
		len(parsedXSD.CORE_CONTENT.REQ_IF_CONTENT.SPECIFICATIONS.SPECIFICATION) != 1 {
		t.Fatalf("unexpected REQ-IF-CONTENT counts after XML round-trip")
	}

	// 3. Persist Multi-DSM directory (go.mod + stage_reqif.go + stage_trace.go) and compile & execute in reverse order
	bundleDir := filepath.Join(t.TempDir(), "reqif_multidsm_bundle")
	if err := traceStage.MarshallDirectory(bundleDir); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	stageReqIFBytes, err := os.ReadFile(filepath.Join(bundleDir, "stage_reqif.go"))
	if err != nil {
		t.Fatalf("missing stage_reqif.go: %v", err)
	}
	stageTraceBytes, err := os.ReadFile(filepath.Join(bundleDir, "stage_trace.go"))
	if err != nil {
		t.Fatalf("missing stage_trace.go: %v", err)
	}
	if !strings.Contains(string(stageReqIFBytes), "var E__reqif__SpecObject_000001 = &reqif.SpecObject{}") ||
		strings.Contains(string(stageReqIFBytes), "E__reqif__DiagramReqIF") {
		t.Fatalf("expected exported SpecObject E__ hook and stage-local DiagramReqIF in stage_reqif.go:\n%s", string(stageReqIFBytes))
	}
	if !strings.Contains(string(stageTraceBytes), "IF_to_allocations = append(") ||
		!strings.Contains(string(stageTraceBytes), "IF_to_verifications = append(") {
		t.Fatalf("expected static reverse IF wiring in stage_trace.go:\n%s", string(stageTraceBytes))
	}

	// Compile generated persistence module directly with go build ./...
	buildCmd := exec.Command("go", "build", "./...")
	buildCmd.Dir = bundleDir
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ./... in %s failed: %v\n%s", bundleDir, err, string(out))
	}

	// Also materialize sample files in dsm/reqif if GONG_MATERIALIZE_SAMPLE=1
	if os.Getenv("GONG_MATERIALIZE_SAMPLE") == "1" {
		sampleBundleDir := filepath.Clean("../../../sample_multidsm_data")
		_ = os.RemoveAll(sampleBundleDir)
		if err := traceStage.MarshallDirectory(sampleBundleDir); err != nil {
			t.Fatalf("materializing %s failed: %v", sampleBundleDir, err)
		}
		singleStageFile := filepath.Clean("../../../go/cmd/reqif/data/stage.go")
		traceStage.ReqifStage.MarshallFile(singleStageFile, "github.com/fullstack-lang/gong/dsm/reqif/go/models", "main")
		_ = os.Remove(filepath.Clean("../../../go/cmd/reqif/data/dummy.go"))
	}
}

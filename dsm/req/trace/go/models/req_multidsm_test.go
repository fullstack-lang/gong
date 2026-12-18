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
	req_embed "github.com/fullstack-lang/gong/dsm/req/go"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
	req_probe "github.com/fullstack-lang/gong/dsm/req/go/models/probe"
	trace "github.com/fullstack-lang/gong/dsm/req/trace/go/models"
)

func TestReqIFExportAndMultiDSMDirectoryLifecycle(t *testing.T) {
	traceStage := trace.NewStage("req_multidsm")
	trace.PopulateSampleMultiDSMStage(traceStage)

	// 1. Verify live reverse interfaces on SpecObjects
	req1 := traceStage.ReqStage.GetInstancesMapByName[*req.SpecObject]()["SYS-REQ-001"]
	if req1 == nil {
		t.Fatal("expected SYS-REQ-001 in ReqStage")
	}
	if len(req1.IF_to_allocations) != 1 || req1.IF_to_allocations[0].GetName() != "Alloc_AttitudeControlLoop" {
		t.Fatalf("expected SYS-REQ-001.IF_to_allocations == [Alloc_AttitudeControlLoop], got %+v", req1.IF_to_allocations)
	}
	if len(req1.IF_to_verifications) != 1 || req1.IF_to_verifications[0].GetVerificationMethod() != "Test" {
		t.Fatalf("expected SYS-REQ-001.IF_to_verifications == [Test], got %+v", req1.IF_to_verifications)
	}

	// 2. Verify "Export to ReqIF" button & MarshalReqIFXML produce valid OMG ReqIF 1.2 XML via app/reqif/go/models
	mux := http.NewServeMux()
	p := req_probe.NewProbe(mux, req_embed.GoModelsDir, req_embed.GoDiagramsDir, true, traceStage.ReqStage)
	stager := req.NewStager(mux, traceStage.ReqStage, p)
	stager.ExportReqIF()
	stager.ExportReqIFZ()
	stager.ExportReqIFRenderingConf()

	reqifzBytes, _, err := req.MarshalReqIFZWithRenderingConf(traceStage.ReqStage)
	if err != nil || len(reqifzBytes) == 0 {
		t.Fatalf("MarshalReqIFZWithRenderingConf failed: %v", err)
	}

	xmlBytes, confBytes, err := req.MarshalReqIFWithRenderingConf(traceStage.ReqStage)
	if err != nil {
		t.Fatalf("MarshalReqIFWithRenderingConf failed: %v", err)
	}
	confStr := string(confBytes)
	if !strings.Contains(confStr, `"github.com/fullstack-lang/gong/app/reqif/go/models"`) ||
		!strings.Contains(confStr, "SPECIFICATION_Rendering") ||
		!strings.Contains(confStr, "SPEC_OBJECT_TYPE_Rendering") ||
		!strings.Contains(confStr, "ATTRIBUTE_DEFINITION_XHTML_Rendering") {
		t.Fatalf("unexpected rendering conf Go output:\n%s", confStr)
	}
	parsedConfStage := reqif_xsd.NewStage("test_conf")
	if err := reqif_xsd.ParseAstFromBytes(parsedConfStage, confBytes); err != nil {
		t.Fatalf("reqif_xsd.ParseAstFromBytes failed on exported renderingConf.go: %v", err)
	}
	specRenderMap := parsedConfStage.GetInstancesMapByName[*reqif_xsd.SPECIFICATION_Rendering]()
	if sr := specRenderMap["_spec_srs_fcs_001"]; sr == nil || !sr.IsSelected || !sr.IsWithHeadingNumbering {
		t.Fatalf("expected _spec_srs_fcs_001 SPECIFICATION_Rendering selected with heading numbering, got %+v", sr)
	}
	sotRenderMap := parsedConfStage.GetInstancesMapByName[*reqif_xsd.SPEC_OBJECT_TYPE_Rendering]()
	if hr := sotRenderMap["_sot_heading"]; hr == nil || !hr.IsHeading || hr.ShowRelations {
		t.Fatalf("expected _sot_heading SPEC_OBJECT_TYPE_Rendering IsHeading=true ShowRelations=false, got %+v", hr)
	}
	if rr := sotRenderMap["_sot_sys_req"]; rr == nil || rr.IsHeading || !rr.ShowRelations {
		t.Fatalf("expected _sot_sys_req SPEC_OBJECT_TYPE_Rendering IsHeading=false ShowRelations=true, got %+v", rr)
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

	// 3. Persist Multi-DSM directory (go.mod + stage_req.go + stage_trace.go) and compile & execute in reverse order
	bundleDir := filepath.Join(t.TempDir(), "req_multidsm_bundle")
	if err := traceStage.MarshallDirectory(bundleDir); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	stageReqBytes, err := os.ReadFile(filepath.Join(bundleDir, "stage_req.go"))
	if err != nil {
		t.Fatalf("missing stage_req.go: %v", err)
	}
	stageTraceBytes, err := os.ReadFile(filepath.Join(bundleDir, "stage_trace.go"))
	if err != nil {
		t.Fatalf("missing stage_trace.go: %v", err)
	}
	if !strings.Contains(string(stageReqBytes), "var E__req__SpecObject_000001 = &req.SpecObject{Name: `SYS-REQ-001`}") ||
		strings.Contains(string(stageReqBytes), "E__req__DiagramReq") {
		t.Fatalf("expected exported SpecObject E__ hook and stage-local DiagramReq in stage_req.go:\n%s", string(stageReqBytes))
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

	// Also materialize sample files in dsm/req if GONG_MATERIALIZE_SAMPLE=1
	if os.Getenv("GONG_MATERIALIZE_SAMPLE") == "1" {
		sampleBundleDir := filepath.Clean("../../../sample_multidsm_data")
		_ = os.RemoveAll(sampleBundleDir)
		if err := traceStage.MarshallDirectory(sampleBundleDir, true); err != nil {
			t.Fatalf("materializing %s failed: %v", sampleBundleDir, err)
		}
		singleStageFile := filepath.Clean("../../../go/cmd/req/data/stage.go")
		traceStage.ReqStage.MarshallFile(singleStageFile, "github.com/fullstack-lang/gong/dsm/req/go/models", "main")
		_ = os.Remove(filepath.Clean("../../../go/cmd/req/data/dummy.go"))
	}
}

//go:build !js

package models_test

import (
	"archive/zip"
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/app/reqif/go/datatypes"
	"github.com/fullstack-lang/gong/app/reqif/go/exporter"
	reqif_xsd "github.com/fullstack-lang/gong/app/reqif/go/models"
	"github.com/fullstack-lang/gong/app/reqif/go/namer"
	"github.com/fullstack-lang/gong/app/reqif/go/reqifz"
	"github.com/fullstack-lang/gong/app/reqif/go/specifications"
	"github.com/fullstack-lang/gong/app/reqif/go/specobjects"
	"github.com/fullstack-lang/gong/app/reqif/go/specrelations"
	"github.com/fullstack-lang/gong/app/reqif/go/spectypes"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
)

func TestExportReqIFAndRenderingConfRoundTripInAppReqIF(t *testing.T) {
	stage := req.NewStage("req_roundtrip")

	lib := (&req.Library{
		Name:          "Avionics SRS",
		Identifier:    "_hdr_avionics",
		Title:         "Avionics System Requirements",
		CreationTime:  "2026-12-07T00:00:00Z",
		IsRootLibrary: true,
	}).Stage(stage)

	dtStr := (&req.DatatypeDefinition{
		Name:       "T_String",
		Identifier: "_dt_str",
		Kind:       req.DATATYPE_STRING,
		MaxLength:  512,
	}).Stage(stage)
	dtXHTML := (&req.DatatypeDefinition{
		Name:       "T_XHTML",
		Identifier: "_dt_xhtml",
		Kind:       req.DATATYPE_XHTML,
	}).Stage(stage)
	dtBool := (&req.DatatypeDefinition{
		Name:       "T_Bool",
		Identifier: "_dt_bool",
		Kind:       req.DATATYPE_BOOLEAN,
	}).Stage(stage)

	adChap := (&req.AttributeDefinition{
		Name:       "ReqIF.ChapterName",
		Identifier: "_ad_chap",
		Datatype:   dtXHTML,
	}).Stage(stage)
	adPUID := (&req.AttributeDefinition{
		Name:       "IE PUID",
		Identifier: "_ad_puid",
		Datatype:   dtStr,
	}).Stage(stage)
	adText := (&req.AttributeDefinition{
		Name:       "ReqIF.Text",
		Identifier: "_ad_text",
		Datatype:   dtXHTML,
	}).Stage(stage)
	adSafety := (&req.AttributeDefinition{
		Name:       "SafetyCritical",
		Identifier: "_ad_safety",
		Datatype:   dtBool,
	}).Stage(stage)

	// Leave rendering fields at zero values here to also verify smart defaults on unconfigured stages
	sotHeading := (&req.SpecObjectType{
		Name:           "Section Heading",
		Identifier:     "_sot_sec",
		SpecAttributes: []*req.AttributeDefinition{adChap, adText},
	}).Stage(stage)
	sotReq := (&req.SpecObjectType{
		Name:           "Requirement",
		Identifier:     "_sot_req",
		SpecAttributes: []*req.AttributeDefinition{adPUID, adText, adSafety},
	}).Stage(stage)

	soHeading := (&req.SpecObject{
		Name:        "SEC-1",
		Identifier:  "_so_sec_1",
		Type:        sotHeading,
		ChapterName: "Navigation Guidance",
		Text:        "Guidance accuracy and integrity requirements.",
	}).Stage(stage)

	avSafety := (&req.AttributeValue{
		Name:       "AV-REQ-001.SafetyCritical",
		Definition: adSafety,
		BoolValue:  true,
	}).Stage(stage)
	soReq := (&req.SpecObject{
		Name:       "AV-REQ-001",
		Identifier: "_so_av_req_001",
		Type:       sotReq,
		PUID:       "AV-REQ-001",
		Text:       "The navigation computer shall compute position at 50 Hz.",
		Values:     []*req.AttributeValue{avSafety},
	}).Stage(stage)

	srtRefines := (&req.SpecRelationType{
		Name:       "Refines",
		Identifier: "_srt_refines",
	}).Stage(stage)
	rel := (&req.SpecRelation{
		Name:       "REL-001",
		Identifier: "_sr_001",
		Type:       srtRefines,
		Source:     soReq,
		Target:     soHeading,
	}).Stage(stage)

	shReq := (&req.SpecHierarchy{
		Name:       "AV-REQ-001",
		Identifier: "_sh_req_1",
		IsEditable: true,
		Object:     soReq,
	}).Stage(stage)
	shSec := (&req.SpecHierarchy{
		Name:       "SEC-1",
		Identifier: "_sh_sec_1",
		IsEditable: true,
		Object:     soHeading,
		Children:   []*req.SpecHierarchy{shReq},
	}).Stage(stage)

	spec := (&req.Specification{
		Name:       "SPEC-AVIONICS",
		Identifier: "_spec_avionics",
		Children:   []*req.SpecHierarchy{shSec},
	}).Stage(stage)

	lib.DatatypeDefinitions = []*req.DatatypeDefinition{dtStr, dtXHTML, dtBool}
	lib.SpecObjectTypes = []*req.SpecObjectType{sotHeading, sotReq}
	lib.SpecRelationTypes = []*req.SpecRelationType{srtRefines}
	lib.SpecObjects = []*req.SpecObject{soHeading, soReq}
	lib.SpecRelations = []*req.SpecRelation{rel}
	lib.Specifications = []*req.Specification{spec}

	xmlBytes, confBytes, err := req.MarshalReqIFWithRenderingConf(stage)
	if err != nil {
		t.Fatalf("MarshalReqIFWithRenderingConf failed: %v", err)
	}

	tmpDir := t.TempDir()
	reqifPath := filepath.Join(tmpDir, "Avionics_SRS.reqif")
	confPath := req.ReqIFRenderingConfPath(reqifPath)
	if confPath != filepath.Join(tmpDir, "Avionics_SRS-renderingConf.go") {
		t.Fatalf("unexpected ReqIFRenderingConfPath: %s", confPath)
	}
	if err := os.WriteFile(reqifPath, xmlBytes, 0o644); err != nil {
		t.Fatalf("write .reqif failed: %v", err)
	}
	if err := os.WriteFile(confPath, confBytes, 0o644); err != nil {
		t.Fatalf("write -renderingConf.go failed: %v", err)
	}

	// Load both files directly into app/reqif Stager and verify rendered Markdown!
	mux := http.NewServeMux()
	appStage := reqif_xsd.NewStage("app_reqif_test")
	appStager := reqif_xsd.NewStager(
		mux,
		appStage,
		reqifPath,
		confPath,
		"",
		&datatypes.DataTypeTreeStageUpdater{},
		&spectypes.SpecTypesTreeStageUpdater{},
		&specobjects.SpecObjectsTreeStageUpdater{},
		&specrelations.SpecRelationsTreeStageUpdater{},
		&specifications.SpecificationsTreeStageUpdater{},
		&exporter.Exporter{},
		&namer.ObjectNamer{},
	)

	var rendered string
	for md := range *appStager.GetMarkdownStage().GetInstancesSet[*markdown.Content]() {
		rendered += md.Content
	}
	if !strings.Contains(rendered, "Navigation Guidance") ||
		!strings.Contains(rendered, "**AV-REQ-001**") ||
		!strings.Contains(rendered, "The navigation computer shall compute position at 50 Hz.") ||
		!strings.Contains(rendered, "SafetyCritical") ||
		!strings.Contains(rendered, "Refines") {
		t.Fatalf("expected app/reqif Markdown to render heading, PUID title, requirement text, SafetyCritical table row, and Refines relation; got:\n%s", rendered)
	}
}

func TestExportReqIFZAndRenderingConfRoundTripInAppReqIF(t *testing.T) {
	stage := req.NewStage("reqz_roundtrip")

	lib := (&req.Library{
		Name:          "Avionics SRS",
		Identifier:    "_hdr_avionics_z",
		Title:         "Avionics System Requirements",
		CreationTime:  "2026-12-07T00:00:00Z",
		IsRootLibrary: true,
	}).Stage(stage)

	dtStr := (&req.DatatypeDefinition{
		Name:       "T_String",
		Identifier: "_dt_str",
		Kind:       req.DATATYPE_STRING,
		MaxLength:  512,
	}).Stage(stage)
	dtXHTML := (&req.DatatypeDefinition{
		Name:       "T_XHTML",
		Identifier: "_dt_xhtml",
		Kind:       req.DATATYPE_XHTML,
	}).Stage(stage)

	adChap := (&req.AttributeDefinition{
		Name:       "ReqIF.ChapterName",
		Identifier: "_ad_chap",
		Datatype:   dtXHTML,
	}).Stage(stage)
	adPUID := (&req.AttributeDefinition{
		Name:       "IE PUID",
		Identifier: "_ad_puid",
		Datatype:   dtStr,
	}).Stage(stage)
	adText := (&req.AttributeDefinition{
		Name:       "ReqIF.Text",
		Identifier: "_ad_text",
		Datatype:   dtXHTML,
	}).Stage(stage)

	sotHeading := (&req.SpecObjectType{
		Name:           "Section Heading",
		Identifier:     "_sot_sec",
		SpecAttributes: []*req.AttributeDefinition{adChap, adText},
	}).Stage(stage)
	sotReq := (&req.SpecObjectType{
		Name:           "Requirement",
		Identifier:     "_sot_req",
		SpecAttributes: []*req.AttributeDefinition{adPUID, adText},
	}).Stage(stage)

	soHeading := (&req.SpecObject{
		Name:        "SEC-1",
		Identifier:  "_so_sec_1",
		Type:        sotHeading,
		ChapterName: "Architecture Overview",
		Text:        `<xhtml:div><xhtml:p>Overview diagram:</xhtml:p><xhtml:object data="diagrams/nav_overview.svg" type="image/svg">Overview Diagram</xhtml:object></xhtml:div>`,
	}).Stage(stage)
	soReq := (&req.SpecObject{
		Name:       "AV-REQ-002",
		Identifier: "_so_av_req_002",
		Type:       sotReq,
		PUID:       "AV-REQ-002",
		Text:       "The flight director shall provide guidance cues within 20 ms.",
	}).Stage(stage)

	shReq := (&req.SpecHierarchy{
		Name:       "AV-REQ-002",
		Identifier: "_sh_req_2",
		IsEditable: true,
		Object:     soReq,
	}).Stage(stage)
	shSec := (&req.SpecHierarchy{
		Name:       "SEC-1",
		Identifier: "_sh_sec_1",
		IsEditable: true,
		Object:     soHeading,
		Children:   []*req.SpecHierarchy{shReq},
	}).Stage(stage)

	spec := (&req.Specification{
		Name:       "SPEC-AVIONICS-Z",
		Identifier: "_spec_avionics_z",
		Children:   []*req.SpecHierarchy{shSec},
	}).Stage(stage)

	lib.DatatypeDefinitions = []*req.DatatypeDefinition{dtStr, dtXHTML}
	lib.SpecObjectTypes = []*req.SpecObjectType{sotHeading, sotReq}
	lib.SpecObjects = []*req.SpecObject{soHeading, soReq}
	lib.Specifications = []*req.Specification{spec}

	// 1. Default .reqifz export (no diagram attachments yet)
	plainZip, err := req.MarshalReqIFZ(stage)
	if err != nil {
		t.Fatalf("MarshalReqIFZ failed: %v", err)
	}
	zrPlain, err := zip.NewReader(bytes.NewReader(plainZip), int64(len(plainZip)))
	if err != nil {
		t.Fatalf("zip.NewReader on plain .reqifz failed: %v", err)
	}
	if len(zrPlain.File) != 1 || zrPlain.File[0].Name != "Avionics SRS.reqif" || zrPlain.File[0].Method != zip.Deflate {
		t.Fatalf("expected single deflated 'Avionics SRS.reqif' entry in plain .reqifz, got %+v", zrPlain.File)
	}

	// 2. .reqifz export with an SVG diagram attachment + companion -renderingConf.go
	svgDiagram := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="60"><rect width="120" height="60" fill="#eef"/></svg>`
	reqifzBytes, confBytes, err := req.MarshalReqIFZWithRenderingConf(stage, req.ReqIFZAttachment{
		Path:    "/diagrams/nav_overview.svg",
		Content: []byte(svgDiagram),
	})
	if err != nil {
		t.Fatalf("MarshalReqIFZWithRenderingConf failed: %v", err)
	}

	tmpDir := t.TempDir()
	reqifzPath := filepath.Join(tmpDir, "Avionics_SRS.reqifz")
	confPath := req.ReqIFRenderingConfPath(reqifzPath)
	if confPath != filepath.Join(tmpDir, "Avionics_SRS-renderingConf.go") {
		t.Fatalf("unexpected ReqIFRenderingConfPath for .reqifz: %s", confPath)
	}
	if err := os.WriteFile(reqifzPath, reqifzBytes, 0o644); err != nil {
		t.Fatalf("write .reqifz failed: %v", err)
	}
	if err := os.WriteFile(confPath, confBytes, 0o644); err != nil {
		t.Fatalf("write -renderingConf.go failed: %v", err)
	}

	// 3. Load .reqifz + -renderingConf.go directly into app/reqif Stager and verify both XML and SVG extraction
	mux := http.NewServeMux()
	appStage := reqif_xsd.NewStage("app_reqifz_test")
	appStager := reqif_xsd.NewStager(
		mux,
		appStage,
		reqifzPath,
		confPath,
		"",
		&datatypes.DataTypeTreeStageUpdater{},
		&spectypes.SpecTypesTreeStageUpdater{},
		&specobjects.SpecObjectsTreeStageUpdater{},
		&specrelations.SpecRelationsTreeStageUpdater{},
		&specifications.SpecificationsTreeStageUpdater{},
		&exporter.Exporter{},
		&namer.ObjectNamer{},
	)

	var rendered string
	for md := range *appStager.GetMarkdownStage().GetInstancesSet[*markdown.Content]() {
		rendered += md.Content
	}
	if !strings.Contains(rendered, "Architecture Overview") ||
		!strings.Contains(rendered, "**AV-REQ-002**") ||
		!strings.Contains(rendered, "The flight director shall provide guidance cues within 20 ms.") ||
		!strings.Contains(rendered, "svg:diagrams/nav_overview.svg") {
		t.Fatalf("expected app/reqif Markdown from .reqifz to render heading, PUID, text, and embedded SVG diagram reference; got:\n%s", rendered)
	}
	var extractedSVG *markdown.SvgImage
	for img := range *appStager.GetMarkdownStage().GetInstancesSet[*markdown.SvgImage]() {
		if img.Name == "diagrams/nav_overview.svg" {
			extractedSVG = img
			break
		}
	}
	if extractedSVG == nil || extractedSVG.Content != svgDiagram {
		t.Fatalf("expected app/reqif to extract EmbeddedSvgImage 'diagrams/nav_overview.svg', got %+v", extractedSVG)
	}

	// 4. Verify app/reqif/go/reqifz ConvertReQIFzToReqIF CLI helper also unzips the archive cleanly
	converted, err := reqifz.ConvertReQIFzToReqIF(reqifzPath)
	if err != nil || !converted {
		t.Fatalf("ConvertReQIFzToReqIF failed: converted=%v err=%v", converted, err)
	}
	extractedXML, err := os.ReadFile(filepath.Join(tmpDir, "Avionics_SRS.reqif"))
	if err != nil || !strings.Contains(string(extractedXML), "AV-REQ-002") {
		t.Fatalf("expected extracted Avionics_SRS.reqif to contain AV-REQ-002, err=%v", err)
	}
}

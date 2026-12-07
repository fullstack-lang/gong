package models

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type mockReqAllocation struct {
	name string
}

func (m *mockReqAllocation) GetName() string { return m.name }

type mockReqVerification struct {
	name   string
	method string
}

func (m *mockReqVerification) GetName() string               { return m.name }
func (m *mockReqVerification) GetVerificationMethod() string { return m.method }

func TestSpecificationMarkdownViewSelectionAndExport(t *testing.T) {
	stage := NewStage("req_markdown_test")

	root := (&Library{
		Name:                         "Flight Control ReqIF Bundle",
		Title:                        "Autonomous Drone FCS Bundle",
		ReqIFVersion:                 "1.2",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
	}).Stage(stage)

	dtEnum := (&DatatypeDefinition{Name: "T_Priority", Kind: DATATYPE_ENUMERATION}).Stage(stage)
	evCrit := (&EnumValue{Name: "Critical", Key: 1}).Stage(stage)
	evHigh := (&EnumValue{Name: "High", Key: 2}).Stage(stage)
	dtEnum.SpecifiedValues = []*EnumValue{evCrit, evHigh}
	dtXHTML := (&DatatypeDefinition{Name: "T_XHTML", Kind: DATATYPE_XHTML}).Stage(stage)
	dtStr := (&DatatypeDefinition{Name: "T_String", Kind: DATATYPE_STRING}).Stage(stage)
	root.DatatypeDefinitions = []*DatatypeDefinition{dtEnum, dtXHTML, dtStr}

	adPUID := (&AttributeDefinition{Name: "IE PUID", Datatype: dtStr}).Stage(stage)
	adChap := (&AttributeDefinition{Name: "ReqIF.ChapterName", Datatype: dtXHTML}).Stage(stage)
	adText := (&AttributeDefinition{Name: "ReqIF.Text", Datatype: dtXHTML}).Stage(stage)
	adPrio := (&AttributeDefinition{Name: "Priority", Datatype: dtEnum}).Stage(stage)

	sotHeading := (&SpecObjectType{
		Name:           "Heading Type",
		SpecAttributes: []*AttributeDefinition{adChap, adText},
	}).Stage(stage)
	sotReq := (&SpecObjectType{
		Name:           "System Requirement",
		SpecAttributes: []*AttributeDefinition{adPUID, adText, adPrio},
	}).Stage(stage)
	sptSRS := (&SpecificationType{Name: "System Requirements Specification"}).Stage(stage)
	srtRefines := (&SpecRelationType{Name: "Refines"}).Stage(stage)
	srtDerives := (&SpecRelationType{Name: "DerivesFrom"}).Stage(stage)

	root.SpecObjectTypes = []*SpecObjectType{sotHeading, sotReq}
	root.SpecificationTypes = []*SpecificationType{sptSRS}
	root.SpecRelationTypes = []*SpecRelationType{srtRefines, srtDerives}

	soSec1 := (&SpecObject{
		Name:        "SEC-1",
		Type:        sotHeading,
		PUID:        "SEC-1",
		ChapterName: "Flight Control & Safety",
		Text:        "Top-level stability and safety requirements.",
	}).Stage(stage)

	avPrio1 := (&AttributeValue{
		Name:       "SYS-REQ-001.Priority",
		Definition: adPrio,
		EnumValues: []*EnumValue{evCrit},
	}).Stage(stage)
	soReq1 := (&SpecObject{
		Name:   "SYS-REQ-001",
		Type:   sotReq,
		PUID:   "SYS-REQ-001",
		Text:   "<xhtml:div><xhtml:p>The flight controller shall maintain <xhtml:strong>roll and pitch</xhtml:strong> within 1.5 deg.</xhtml:p></xhtml:div>",
		Values: []*AttributeValue{avPrio1},
		IF_to_allocations: []IF_to_allocation{
			&mockReqAllocation{name: "Alloc_AttitudeLoop"},
		},
		IF_to_verifications: []IF_to_verification{
			&mockReqVerification{name: "VC_WindTunnel", method: "Test"},
		},
	}).Stage(stage)

	avPrio2 := (&AttributeValue{
		Name:       "SYS-REQ-002.Priority",
		Definition: adPrio,
		EnumValues: []*EnumValue{evHigh},
	}).Stage(stage)
	soReq2 := (&SpecObject{
		Name:   "SYS-REQ-002",
		Type:   sotReq,
		PUID:   "SYS-REQ-002",
		Text:   "The state estimator shall fuse IMU data at 400 Hz.",
		Values: []*AttributeValue{avPrio2},
	}).Stage(stage)

	soNav := (&SpecObject{
		Name: "NAV-REQ-001",
		Type: sotReq,
		PUID: "NAV-REQ-001",
		Text: "The navigation subsystem shall compute RTK fix at 20 Hz.",
	}).Stage(stage)

	root.SpecObjects = []*SpecObject{soSec1, soReq1, soReq2, soNav}

	relRefine := (&SpecRelation{Name: "REL-001", Type: srtRefines, Source: soReq1, Target: soSec1}).Stage(stage)
	relDerive := (&SpecRelation{Name: "REL-002", Type: srtDerives, Source: soReq2, Target: soReq1}).Stage(stage)
	root.SpecRelations = []*SpecRelation{relRefine, relDerive}

	shReq2 := (&SpecHierarchy{Name: "SYS-REQ-002", Object: soReq2}).Stage(stage)
	shReq1 := (&SpecHierarchy{Name: "SYS-REQ-001", Object: soReq1, Children: []*SpecHierarchy{shReq2}}).Stage(stage)
	shSec1 := (&SpecHierarchy{Name: "SEC-1", Object: soSec1, Children: []*SpecHierarchy{shReq1}}).Stage(stage)

	spec1 := (&Specification{
		Name:        "SRS-FCS-001",
		Description: "Primary flight control specification.",
		Type:        sptSRS,
		Children:    []*SpecHierarchy{shSec1},
	}).Stage(stage)

	shNav := (&SpecHierarchy{Name: "NAV-REQ-001", Object: soNav}).Stage(stage)
	spec2 := (&Specification{
		Name:        "SRS-NAV-002",
		Description: "Navigation guidance specification.",
		Type:        sptSRS,
		Children:    []*SpecHierarchy{shNav},
	}).Stage(stage)

	root.Specifications = []*Specification{spec1, spec2}

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	// 1. Verify top-banner "Specification Markdown" view is staged alongside "Req Specifications & Diagram"
	foundDiagramView := false
	foundMarkdownView := false
	for _, v := range stager.splitStage.GetInstancesSorted[*split.View]() {
		if v.Name == "Req Specifications & Diagram" {
			foundDiagramView = true
		}
		if v.Name == "Specification Markdown" {
			foundMarkdownView = true
		}
	}
	if !foundDiagramView || !foundMarkdownView {
		t.Fatalf("expected both 'Req Specifications & Diagram' and 'Specification Markdown' views in splitStage")
	}

	// 2. Verify first Specification (SRS-FCS-001) is selected by default and rendered in markdownStage
	if stager.GetSelectedSpecification() != spec1 || !spec1.IsSelected || spec2.IsSelected {
		t.Fatalf("expected spec1 selected by default, got spec1.IsSelected=%v, spec2.IsSelected=%v", spec1.IsSelected, spec2.IsSelected)
	}

	getLiveMarkdown := func() string {
		contents := stager.GetMarkdownStage().GetInstancesSorted[*markdown.Content]()
		if len(contents) != 1 {
			t.Fatalf("expected 1 markdown.Content in markdownStage, got %d", len(contents))
		}
		return contents[0].Content
	}

	md1 := getLiveMarkdown()
	for _, want := range []string{
		"# SRS-FCS-001",
		"*System Requirements Specification*",
		"Primary flight control specification.",
		"## 1 Flight Control & Safety",
		"### 1.1 **SYS-REQ-001** — *System Requirement*",
		"> The flight controller shall maintain **roll and pitch** within 1.5 deg.",
		"| *Priority* | Critical |",
		"| *Refines* → |",
		"| *DerivesFrom* ← | `SYS-REQ-002` |",
		"| *Allocated To* | `Alloc_AttitudeLoop` |",
		"| *Verified By* | `VC_WindTunnel` (Test) |",
		"#### 1.1.1 **SYS-REQ-002** — *System Requirement*",
		"## Traceability Matrix",
	} {
		if !strings.Contains(md1, want) {
			t.Fatalf("expected rendered Markdown for SRS-FCS-001 to contain %q, got:\n%s", want, md1)
		}
	}
	if strings.Contains(md1, "NAV-REQ-001") {
		t.Fatalf("did not expect unselected SRS-NAV-002 content in SRS-FCS-001 Markdown:\n%s", md1)
	}

	// 3. Toggle Heading Numbering off via SRS-FCS-001 tree node menu and verify live update
	findSpecTreeNode := func(name string) *tree.Node {
		for _, n := range stager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
			if n.Name == name && n.HasCheckboxButton {
				return n
			}
		}
		return nil
	}

	sp1Node := findSpecTreeNode("SRS-FCS-001")
	if sp1Node == nil || !sp1Node.IsChecked || sp1Node.Menu == nil {
		t.Fatalf("expected checked Specification tree node with menu for SRS-FCS-001")
	}
	toggledNumbering := false
	for _, btn := range sp1Node.Menu.Buttons {
		if btn.Name == "Disable Heading Numbering" {
			btn.OnClick()
			toggledNumbering = true
			break
		}
	}
	if !toggledNumbering {
		t.Fatalf("expected 'Disable Heading Numbering' menu button on SRS-FCS-001 node")
	}
	mdNoNum := getLiveMarkdown()
	if !strings.Contains(mdNoNum, "## Flight Control & Safety") || strings.Contains(mdNoNum, "## 1 Flight Control & Safety") {
		t.Fatalf("expected unnumbered heading when IsWithHeadingNumbering=false, got:\n%s", mdNoNum)
	}

	// 4. Switch active Specification to SRS-NAV-002 via tree checkbox (OnIsCheckedChanged)
	sp2Node := findSpecTreeNode("SRS-NAV-002")
	if sp2Node == nil || sp2Node.OnIsCheckedChanged == nil {
		t.Fatalf("expected Specification checkbox node for SRS-NAV-002")
	}
	sp2Node.OnIsCheckedChanged(true)

	if stager.GetSelectedSpecification() != spec2 || !spec2.IsSelected || spec1.IsSelected {
		t.Fatalf("expected spec2 selected after checking SRS-NAV-002, got spec1=%v, spec2=%v", spec1.IsSelected, spec2.IsSelected)
	}
	md2 := getLiveMarkdown()
	if !strings.Contains(md2, "# SRS-NAV-002") || !strings.Contains(md2, "**NAV-REQ-001**") || strings.Contains(md2, "SYS-REQ-001") {
		t.Fatalf("expected live Markdown stage to switch to SRS-NAV-002, got:\n%s", md2)
	}

	// 5. Export SRS-NAV-002 as standalone .md via tree node button
	sp2Node = findSpecTreeNode("SRS-NAV-002")
	exported := false
	for _, btn := range sp2Node.Buttons {
		if strings.HasSuffix(btn.Name, "-export-md") {
			btn.OnClick()
			exported = true
			break
		}
	}
	if !exported {
		t.Fatalf("expected -export-md button on SRS-NAV-002 tree node")
	}

	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || downloads[0].Name != "PROMPT_SAVE_FILE_DIALOG_srs-nav-002.md" {
		t.Fatalf("expected FileToDownload PROMPT_SAVE_FILE_DIALOG_srs-nav-002.md, got %+v", downloads)
	}
	decoded, err := base64.StdEncoding.DecodeString(downloads[0].Base64EncodedContent)
	if err != nil {
		t.Fatalf("decode exported .md base64: %v", err)
	}
	if !strings.Contains(string(decoded), "# SRS-NAV-002") || !strings.Contains(string(decoded), "RTK fix at 20 Hz") {
		t.Fatalf("unexpected exported .md content:\n%s", string(decoded))
	}
}

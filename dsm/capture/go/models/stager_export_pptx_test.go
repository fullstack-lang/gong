package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func assertValidPptxArchive(t *testing.T, pptxBytes []byte, expectedSlideCount int) map[string]string {
	t.Helper()
	if len(pptxBytes) == 0 {
		t.Fatalf("expected non-empty .pptx bytes")
	}

	zr, err := zip.NewReader(bytes.NewReader(pptxBytes), int64(len(pptxBytes)))
	if err != nil {
		t.Fatalf("zip.NewReader failed: %v", err)
	}

	files := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("failed opening zip entry %s: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("failed reading zip entry %s: %v", f.Name, err)
		}
		files[f.Name] = string(data)

		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			dec := xml.NewDecoder(bytes.NewReader(data))
			for {
				_, tokErr := dec.Token()
				if tokErr == io.EOF {
					break
				}
				if tokErr != nil {
					t.Fatalf("invalid XML in %s: %v\ncontent:\n%s", f.Name, tokErr, string(data))
				}
			}
		}
	}

	required := []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"ppt/presentation.xml",
		"ppt/_rels/presentation.xml.rels",
		"ppt/slideMasters/slideMaster1.xml",
		"ppt/slideMasters/_rels/slideMaster1.xml.rels",
		"ppt/slideLayouts/slideLayout1.xml",
		"ppt/slideLayouts/_rels/slideLayout1.xml.rels",
		"ppt/theme/theme1.xml",
	}
	for _, req := range required {
		if _, ok := files[req]; !ok {
			t.Fatalf("missing required OOXML entry %s", req)
		}
	}

	actualSlides := 0
	for name := range files {
		if strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml") {
			actualSlides++
		}
	}
	if actualSlides != expectedSlideCount {
		t.Fatalf("expected %d slides in archive, got %d", expectedSlideCount, actualSlides)
	}

	for i := 1; i <= expectedSlideCount; i++ {
		slideEntry := "ppt/slides/slide" + itoaTest(i) + ".xml"
		relsEntry := "ppt/slides/_rels/slide" + itoaTest(i) + ".xml.rels"
		if _, ok := files[slideEntry]; !ok {
			t.Fatalf("missing slide entry %s", slideEntry)
		}
		if _, ok := files[relsEntry]; !ok {
			t.Fatalf("missing slide rels entry %s", relsEntry)
		}
	}

	return files
}

func itoaTest(v int) string {
	if v == 0 {
		return "0"
	}
	var digits [20]byte
	pos := len(digits)
	for v > 0 {
		pos--
		digits[pos] = byte('0' + v%10)
		v /= 10
	}
	return string(digits[pos:])
}

func findTreeButtonByIcon(btns []*tree.Button, icon string) *tree.Button {
	for _, b := range btns {
		if b != nil && b.Icon == icon {
			return b
		}
	}
	return nil
}

func TestExportPPTX_TreeButtonAndHierarchy(t *testing.T) {
	stage := NewStage("testPptxHierarchy")
	mux := http.NewServeMux()
	stager := NewStager(mux, stage, newTestProbe())

	rootLib := stager.GetRootLibrary()
	rootLib.Name = "Systems Engineering"
	rootLib.IsExpanded = true
	rootLib.NbPixPerCharacter = 9.0

	var diag1 *Diagram
	if len(rootLib.Diagrams) > 0 {
		diag1 = rootLib.Diagrams[0]
		diag1.Name = "Overview Diagram"
	} else {
		diag1 = (&Diagram{Name: "Overview Diagram"}).Stage(stage)
		rootLib.Diagrams = append(rootLib.Diagrams, diag1)
	}
	diag1.IsChecked = true
	diag1.IsEditable_ = true

	deliv := (&Deliverable{Name: "System Architecture Description"}).Stage(stage)
	rootLib.RootDeliverables = append(rootLib.RootDeliverables, deliv)
	delivShape := (&DeliverableShape{
		Name:        "System Architecture Description-Overview Diagram",
		Deliverable: deliv,
		RectShape:   RectShape{X: 80, Y: 100, Width: 240, Height: 70},
	}).Stage(stage)
	diag1.Deliverable_Shapes = append(diag1.Deliverable_Shapes, delivShape)

	concern := (&Concern{
		Name:             "Define Architecture & Interfaces",
		IDAirbus:         "CON-01",
		IsWithCompletion: true,
		Completion:       PERCENT_075,
	}).Stage(stage)
	concern.Outputs = append(concern.Outputs, deliv)
	rootLib.RootConcerns = append(rootLib.RootConcerns, concern)
	concernShape := (&ConcernShape{
		Name:      "Define Architecture & Interfaces-Overview Diagram",
		Concern:   concern,
		RectShape: RectShape{X: 420, Y: 100, Width: 260, Height: 70},
	}).Stage(stage)
	diag1.Concern_Shapes = append(diag1.Concern_Shapes, concernShape)

	outLink := (&ConcernOutputShape{
		Name:        "Define Architecture & Interfaces to System Architecture Description",
		Concern:     concern,
		Deliverable: deliv,
	}).Stage(stage)
	cp := (&ControlPointShape{
		Name:                        "cp0",
		X_Relative:                  -0.4,
		Y_Relative:                  0.5,
		IsStartShapeTheClosestShape: true,
	}).Stage(stage)
	outLink.ControlPointShapes = append(outLink.ControlPointShapes, cp)
	diag1.ConcernOutputShapes = append(diag1.ConcernOutputShapes, outLink)

	hiddenConcept := (&Concept{Name: "Hidden Secret Concept"}).Stage(stage)
	rootLib.RootConcepts = append(rootLib.RootConcepts, hiddenConcept)
	hiddenShape := (&ConceptShape{
		Name:      "Hidden Secret Concept-Overview Diagram",
		Concept:   hiddenConcept,
		RectShape: RectShape{X: 100, Y: 280, Width: 220, Height: 70, IsHidden: true},
	}).Stage(stage)
	diag1.Concept_Shapes = append(diag1.Concept_Shapes, hiddenShape)

	// Second diagram on root library
	diag2 := (&Diagram{Name: "Default Diagram"}).Stage(stage)
	rootLib.Diagrams = append(rootLib.Diagrams, diag2)
	note := (&Note{Name: "Key Rationale\n\n- Keep traceability\n- Automate slides"}).Stage(stage)
	rootLib.Notes = append(rootLib.Notes, note)
	diag2.Note_Shapes = append(diag2.Note_Shapes, (&NoteShape{
		Name:      "Note-Default Diagram",
		Note:      note,
		RectShape: RectShape{X: 120, Y: 80, Width: 260, Height: 100},
	}).Stage(stage))

	// Sub-library with its own diagram
	subLib := (&Library{Name: "Avionics Sub-Library", IsExpanded: true}).Stage(stage)
	rootLib.SubLibraries = append(rootLib.SubLibraries, subLib)
	subDiag := (&Diagram{Name: "Stakeholder Context"}).Stage(stage)
	subLib.Diagrams = append(subLib.Diagrams, subDiag)
	sh := (&Stakeholder{Name: "Flight Test Lead", IDAirbus: "STK-07"}).Stage(stage)
	subLib.RootStakeholders = append(subLib.RootStakeholders, sh)
	subDiag.Stakeholder_Shapes = append(subDiag.Stakeholder_Shapes, (&StakeholderShape{
		Name:        "Flight Test Lead-Stakeholder Context",
		Stakeholder: sh,
		RectShape:   RectShape{X: 200, Y: 140, Width: 240, Height: 70},
	}).Stage(stage))

	stage.Commit()

	// Record active diagram & SVG state before export
	activeDiagramBefore := stager.diagram
	activeSvgBefore := stager.svgObject
	activeRectCountBefore := len(diag1.map_SvgRect_DeliverableShape)

	var treeInst *tree.Tree
	for _, tr := range stager.treeStage.GetInstancesSorted[*tree.Tree]() {
		treeInst = tr
		break
	}
	if treeInst == nil {
		t.Fatalf("expected tree instance in treeStage")
	}

	rootNode := findTreeNode(treeInst.RootNodes, "Systems Engineering")
	if rootNode == nil {
		t.Fatalf("expected root library node in tree")
	}
	if rootNode.Menu == nil || len(rootNode.Menu.Buttons) == 0 || rootNode.Menu.Buttons[0].Name != "Rename" {
		t.Fatalf("expected Rename button first in root library menu")
	}

	rootExportBtn := findTreeButtonByIcon(rootNode.Buttons, string(buttons.BUTTON_slideshow))
	if rootExportBtn == nil || rootExportBtn.OnClick == nil {
		t.Fatalf("expected inline PowerPoint export button on root library node")
	}
	if findTreeButtonByIcon(rootNode.Menu.Buttons, string(buttons.BUTTON_slideshow)) == nil {
		t.Fatalf("expected PowerPoint export button in root library menu")
	}

	// Trigger export on root library -> should export all 3 diagrams across root + sub-library
	rootExportBtn.OnClick()

	// Verify active SVG state was preserved untouched
	if stager.diagram != activeDiagramBefore || stager.svgObject != activeSvgBefore {
		t.Fatalf("ExportPPTX should not overwrite active stager.diagram or stager.svgObject")
	}
	if len(diag1.map_SvgRect_DeliverableShape) != activeRectCountBefore {
		t.Fatalf("ExportPPTX should preserve active diagram SVG rect maps")
	}

	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 {
		t.Fatalf("expected 1 FileToDownload in loadStage, got %d", len(downloads))
	}
	if !strings.HasSuffix(downloads[0].Name, "Systems Engineering.pptx") {
		t.Fatalf("unexpected download filename: %q", downloads[0].Name)
	}
	if len(stager.loadStage.GetInstancesSorted[*load.FileToUpload]()) != 1 {
		t.Fatalf("expected FileToUpload input to remain staged alongside download")
	}

	rawPptx, err := base64.StdEncoding.DecodeString(downloads[0].Base64EncodedContent)
	if err != nil {
		t.Fatalf("failed decoding base64 pptx content: %v", err)
	}

	files := assertValidPptxArchive(t, rawPptx, 3)

	slide1 := files["ppt/slides/slide1.xml"]
	if !strings.Contains(slide1, "Overview Diagram") {
		t.Errorf("slide1 missing diagram title 'Overview Diagram'")
	}
	if !strings.Contains(slide1, "System Architecture Description") {
		t.Errorf("slide1 missing Deliverable text")
	}
	if !strings.Contains(slide1, "Define Architecture &amp; Interfaces") {
		t.Errorf("slide1 missing XML-escaped Concern text")
	}
	if !strings.Contains(slide1, "CON-01") {
		t.Errorf("slide1 missing external IDAirbus text box")
	}
	if strings.Contains(slide1, "Hidden Secret Concept") {
		t.Errorf("slide1 should not render hidden shapes")
	}

	slide2 := files["ppt/slides/slide2.xml"]
	if !strings.Contains(slide2, "Systems Engineering") {
		t.Errorf("slide2 ('Default Diagram') should fall back to library name 'Systems Engineering' in title")
	}
	if !strings.Contains(slide2, "Key Rationale") {
		t.Errorf("slide2 missing Note text")
	}

	slide3 := files["ppt/slides/slide3.xml"]
	if !strings.Contains(slide3, "Avionics Sub-Library — Stakeholder Context") {
		t.Errorf("slide3 missing composite sub-library slide title")
	}
	if !strings.Contains(slide3, "Flight Test Lead") || !strings.Contains(slide3, "STK-07") {
		t.Errorf("slide3 missing Stakeholder shape or IDAirbus label")
	}

	// Trigger export on sub-library node -> should export only that sub-library's 1 diagram
	subNode := findTreeNode(treeInst.RootNodes, "Avionics Sub-Library")
	if subNode == nil {
		t.Fatalf("expected sub-library node in tree")
	}
	subExportBtn := findTreeButtonByIcon(subNode.Buttons, string(buttons.BUTTON_slideshow))
	if subExportBtn == nil || subExportBtn.OnClick == nil {
		t.Fatalf("expected inline PowerPoint export button on sub-library node")
	}
	subExportBtn.OnClick()

	subDownloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(subDownloads) != 1 {
		t.Fatalf("expected 1 FileToDownload after sub-library export, got %d", len(subDownloads))
	}
	subPptx, err := base64.StdEncoding.DecodeString(subDownloads[0].Base64EncodedContent)
	if err != nil {
		t.Fatalf("failed decoding sub-library base64 pptx: %v", err)
	}
	assertValidPptxArchive(t, subPptx, 1)
}

func TestExportPPTX_15288SampleDataset(t *testing.T) {
	dataPath := filepath.Join("..", "cmd", "capture", "data", "iso_15288_lifecycle.go")
	rawBytes, err := os.ReadFile(dataPath)
	if err != nil {
		t.Fatalf("failed reading %s: %v", dataPath, err)
	}

	stage := NewStage("test15288Pptx")
	if err := ParseAstFromBytes(stage, rawBytes); err != nil {
		t.Fatalf("ParseAstFromBytes failed on iso_15288_lifecycle.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, newTestProbe())

	pptxBytes, slideCount, err := stager.GeneratePPTX(stager.GetRootLibrary())
	if err != nil {
		t.Fatalf("GeneratePPTX failed on iso_15288_lifecycle.go: %v", err)
	}
	if slideCount != 35 {
		t.Fatalf("expected 35 slides from iso_15288_lifecycle.go, got %d", slideCount)
	}

	assertValidPptxArchive(t, pptxBytes, 35)
}

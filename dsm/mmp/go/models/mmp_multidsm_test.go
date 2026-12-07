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

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestMMPMultiDSMCompositionPersistenceAndWebsiteExport(t *testing.T) {
	stage := NewStage("mmp")
	SeedSampleMMP(stage)

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	// 1. Verify reverse interfaces are populated across both Capture and Book stages
	stakeholders := stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]()
	if len(stakeholders) == 0 || len(stakeholders[0].IF_to_book_correspondences) == 0 {
		t.Fatalf("expected Capture Stakeholder reverse IF_to_book_correspondences to be wired")
	}

	concerns := stage.CaptureStage.GetInstancesByOrder[*capture.Concern]()
	if len(concerns) == 0 || len(concerns[0].IF_to_book_correspondences) == 0 {
		t.Fatalf("expected Capture Concern reverse IF_to_book_correspondences to be wired")
	}

	capDiags := stage.CaptureStage.GetInstancesByOrder[*capture.Diagram]()
	if len(capDiags) == 0 || len(capDiags[0].IF_to_book_correspondences) == 0 {
		t.Fatalf("expected Capture Diagram reverse IF_to_book_correspondences to be wired")
	}

	paras := stage.BookStage.GetInstancesByOrder[*book.Paragraph]()
	foundLinkedPara := false
	for _, p := range paras {
		if len(p.IF_to_sources) > 0 {
			foundLinkedPara = true
			break
		}
	}
	if !foundLinkedPara {
		t.Fatalf("expected Book Paragraph reverse IF_to_sources to be wired")
	}

	imgs := stage.BookStage.GetInstancesByOrder[*book.Image]()
	if len(imgs) == 0 || len(imgs[0].IF_to_sources) == 0 {
		t.Fatalf("expected Book Image reverse IF_to_sources to be wired")
	}
	if !strings.Contains(imgs[0].SvgContent, "<svg") {
		t.Fatalf("expected Capture Diagram SVG to be rendered into Book Image SvgContent, got: %q", imgs[0].SvgContent)
	}

	// 2. Verify correspondence diagram materializes movable endpoint shapes and outgoing links from correspondences
	diag := stager.getCurrentDiagram()
	if diag == nil {
		t.Fatalf("expected active DiagramMmp")
	}
	if len(diag.CaptureStakeholder_Shapes) == 0 || len(diag.BookTargetParagraph_Shapes) == 0 || len(diag.BookTargetImage_Shapes) == 0 {
		t.Fatalf("expected endpoint shapes to be materialized on DiagramMmp")
	}
	if stager.svgObject == nil || len(stager.svgObject.Layers) < 3 {
		t.Fatalf("expected 3 SVG layers on DiagramMmp")
	}
	linksLayer := stager.svgObject.Layers[1]
	if len(linksLayer.Links) == 0 {
		t.Fatalf("expected correspondence links on DiagramMmp")
	}
	for _, lnk := range linksLayer.Links {
		if !lnk.HasEndArrow || lnk.Start == nil || lnk.End == nil {
			t.Fatalf("expected directed link from correspondence to endpoint: %+v", lnk)
		}
		// Start rect must be a correspondence shape (not an endpoint shape)
		startTarget := stager.map_SvgRect_Target[lnk.Start]
		switch startTarget.(type) {
		case *ContentCorrespondence, *DiagramCorrespondence:
			// valid: arrow originates FROM the correspondence
		default:
			t.Fatalf("expected arrow to originate FROM correspondence box, got start target %T", startTarget)
		}
	}

	// 3. Verify static website export weaves Capture Markdown tables & SVG diagrams into Book HTML pages
	zipB64, err := stager.ExportBookWebsite()
	if err != nil {
		t.Fatalf("ExportBookWebsite failed: %v", err)
	}
	rawZip, err := base64.StdEncoding.DecodeString(zipB64)
	if err != nil {
		t.Fatalf("decode zip: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}

	var allHTML strings.Builder
	foundSVGFile := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".svg") {
			foundSVGFile = true
		}
		if strings.HasSuffix(f.Name, ".html") {
			rc, err := f.Open()
			if err == nil {
				b, _ := io.ReadAll(rc)
				_ = rc.Close()
				allHTML.Write(b)
			}
		}
	}
	htmlCorpus := allHTML.String()
	if !strings.Contains(htmlCorpus, "Chief Systems Architect") || !strings.Contains(htmlCorpus, "Cross-Viewpoint Semantic Consistency") {
		t.Fatalf("expected exported Book HTML to contain projected Capture Stakeholder & Concern content")
	}
	if !foundSVGFile && !strings.Contains(htmlCorpus, "<svg") {
		t.Fatalf("expected exported Book website to include rendered Capture SVG figure")
	}

	// 3b. Verify live Book Markdown stage & standalone .md export weave Capture correspondences and rendered SVGs
	mdStage := stager.GetBookStager().GetMarkdownStage()
	if mdStage == nil {
		t.Fatalf("expected embedded BookStager to expose markdownStage")
	}
	mdContents := mdStage.GetInstancesSorted[*markdown.Content]()
	if len(mdContents) != 1 || !strings.Contains(mdContents[0].Content, "Chief Systems Architect") || !strings.Contains(mdContents[0].Content, "(svg:") {
		t.Fatalf("expected embedded Book markdownStage to contain woven Capture prose and svg: figure reference, got: %+v", mdContents)
	}
	mmpSvgImgs := mdStage.GetInstancesSorted[*markdown.SvgImage]()
	if len(mmpSvgImgs) == 0 {
		t.Fatalf("expected embedded Book markdownStage to stage rendered Capture SvgImage")
	}
	for _, svgImg := range mmpSvgImgs {
		dec := xml.NewDecoder(strings.NewReader(svgImg.Content))
		dec.Strict = true
		for {
			_, xmlErr := dec.Token()
			if xmlErr == io.EOF {
				break
			}
			if xmlErr != nil {
				t.Fatalf("expected strict well-formed XML in staged SvgImage %q, got XML parse error: %v\nSVG:\n%s", svgImg.Name, xmlErr, svgImg.Content)
			}
		}
	}
	var workbenchView, captureTopView, bookTopView *split.View
	for _, v := range stager.GetSplitStage().GetInstancesSorted[*split.View]() {
		if v.Name == "Book Markdown" {
			t.Fatalf("did not expect 'Book Markdown' split.View in dsm/mmp root top bar")
		}
		switch v.Name {
		case "Workbench: Capture | Correspondence | Book":
			workbenchView = v
		case "Capture":
			captureTopView = v
		case "Book":
			bookTopView = v
		}
	}
	if workbenchView == nil || len(workbenchView.RootAsSplitAreas) != 4 {
		t.Fatalf("expected 4 RootAsSplitAreas in MMP Workbench view, got %+v", workbenchView)
	}
	for i, wantStack := range []string{
		stager.GetWbCaptureSplitStage().GetName(),
		stager.GetCorrSplitStage().GetName(),
		stager.GetWbBookSplitStage().GetName(),
	} {
		area := workbenchView.RootAsSplitAreas[i]
		if area.Split == nil || area.Split.StackName != wantStack {
			t.Fatalf("expected Workbench column %d to mount workbench split stack %q, got %+v", i, wantStack, area.Split)
		}
	}

	if captureTopView == nil || len(captureTopView.RootAsSplitAreas) != 1 || captureTopView.RootAsSplitAreas[0].Split == nil ||
		captureTopView.RootAsSplitAreas[0].Split.StackName != stager.GetCaptureStager().GetSplitStage().GetName() {
		t.Fatalf("expected top-level 'Capture' view to mount Capture DSM splitStage, got %+v", captureTopView)
	}
	if bookTopView == nil || len(bookTopView.RootAsSplitAreas) != 1 || bookTopView.RootAsSplitAreas[0].Split == nil ||
		bookTopView.RootAsSplitAreas[0].Split.StackName != stager.GetBookStager().GetSplitStage().GetName() {
		t.Fatalf("expected top-level 'Book' view to mount Book DSM splitStage, got %+v", bookTopView)
	}

	bookStandaloneViews := make(map[string]bool)
	for _, v := range stager.GetBookStager().GetSplitStage().GetInstancesSorted[*split.View]() {
		bookStandaloneViews[v.Name] = true
	}
	for _, want := range []string{"Edit Book", "Markdown", "Probe"} {
		if !bookStandaloneViews[want] {
			t.Fatalf("expected Book splitStage to expose standalone %q view, got %v", want, bookStandaloneViews)
		}
	}

	captureStandaloneViews := make(map[string]bool)
	for _, v := range stager.GetCaptureStager().GetSplitStage().GetInstancesSorted[*split.View]() {
		captureStandaloneViews[v.Name] = true
	}
	for _, want := range []string{"Edit Capture", "Edit Capture with Probe", "Probe", "All"} {
		if !captureStandaloneViews[want] {
			t.Fatalf("expected Capture splitStage to expose standalone %q view, got %v", want, captureStandaloneViews)
		}
	}
	exportedMD, err := stager.ExportBookMarkdown()
	if err != nil {
		t.Fatalf("ExportBookMarkdown failed: %v", err)
	}
	if !strings.Contains(exportedMD, "Chief Systems Architect") || !strings.Contains(exportedMD, "data:image/svg+xml;base64,") {
		t.Fatalf("expected exported MMP Markdown to include Capture correspondences and inline SVG data URI")
	}
	extDownloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(extDownloads) != 1 || !strings.HasSuffix(extDownloads[0].Name, ".md") {
		t.Fatalf("expected .md FileToDownload staged on MMP external loadStage, got %+v", extDownloads)
	}

	// 4. Verify Multi-DSM Directory Persistence (stage_capture.go, stage_book.go, stage_mmp.go)
	// and standalone autonomy of both dsm/capture and dsm/book
	dir := filepath.Join(t.TempDir(), "mmp_dir")
	if err := stage.MarshallDirectory(dir, true); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	// Standalone Capture load: works cleanly with nil reverse interfaces
	standaloneCap := capture.NewStage("standalone_capture")
	if err := standaloneCap.ParseAstFile(filepath.Join(dir, "stage_capture.go"), true); err != nil {
		t.Fatalf("standalone capture ParseAstFile failed: %v", err)
	}
	capSH := standaloneCap.GetInstancesByOrder[*capture.Stakeholder]()
	if len(capSH) != 2 || len(capSH[0].IF_to_book_correspondences) != 0 {
		t.Fatalf("expected standalone capture to load 2 stakeholders with empty IF_to_book_correspondences, got %+v", capSH)
	}

	// Standalone Book load: works cleanly with nil reverse interfaces
	standaloneBook := book.NewStage("standalone_book")
	if err := standaloneBook.ParseAstFile(filepath.Join(dir, "stage_book.go"), true); err != nil {
		t.Fatalf("standalone book ParseAstFile failed: %v", err)
	}
	booksLoaded := standaloneBook.GetInstancesByOrder[*book.Book]()
	if len(booksLoaded) != 1 || len(booksLoaded[0].IF_to_sources) != 0 {
		t.Fatalf("expected standalone book to load 1 book with empty IF_to_sources, got %+v", booksLoaded)
	}

	// Composed MMP reload: restores all 3 stages and re-wires reverse interfaces
	reloadedMMP := NewStage("reloaded_mmp")
	if err := reloadedMMP.ParseAstFile(dir, true); err != nil {
		t.Fatalf("reloaded mmp ParseAstFile(dir) failed: %v", err)
	}
	reloadedMMP.SyncReverseInterfaces()
	reloadedSH := reloadedMMP.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]()
	if len(reloadedSH) != 2 || len(reloadedSH[0].IF_to_book_correspondences) == 0 {
		t.Fatalf("expected reloaded MMP to restore reverse IF_to_book_correspondences on Capture Stakeholders")
	}
}

func TestGenerateSampleDataFiles(t *testing.T) {
	if os.Getenv("GENERATE_SAMPLE_DATA") != "1" {
		t.Skip("set GENERATE_SAMPLE_DATA=1 to regenerate sample data files")
	}

	// 1. Standalone Book sample stage.go
	bStage := book.NewStage("book")
	book.SeedSampleBook(bStage)
	bMux := http.NewServeMux()
	_ = book.NewStager(bMux, bStage, nil)
	bStage.MarshallFile("../../../book/go/cmd/book/data/stage.go", "main")

	// 2. Composed MMP sample stage.go + multi-file fcs_mmp directory (skipGoMod=true)
	mStage := NewStage("mmp")
	SeedSampleMMP(mStage)
	mMux := http.NewServeMux()
	_ = NewStager(mMux, mStage, nil)
	mStage.MarshallFile("../cmd/mmp/data/stage.go", "main")
	if err := mStage.MarshallDirectory("../cmd/mmp/data/fcs_mmp", true); err != nil {
		t.Fatalf("MarshallDirectory fcs_mmp: %v", err)
	}
}

func TestSyncStageFromFCSDirectory(t *testing.T) {
	if os.Getenv("SYNC_STAGE_FROM_FCS") != "1" {
		t.Skip("set SYNC_STAGE_FROM_FCS=1 to sync data/stage.go from data/fcs_mmp")
	}

	mStage := NewStage("mmp")
	if err := mStage.ParseAstFile("../cmd/mmp/data/fcs_mmp", true); err != nil {
		t.Fatalf("ParseAstFile fcs_mmp: %v", err)
	}
	mStage.ComputeReverseMaps()
	mStage.ComputeInstancesNb()
	mStage.ComputeReferenceAndOrders()
	mMux := http.NewServeMux()
	_ = NewStager(mMux, mStage, nil)
	mStage.MarshallFile("../cmd/mmp/data/stage.go", "main")
}

func captureSvgContainsCorrespondenceBadge(svgStage *svg.Stage) bool {
	for txt := range *svgStage.GetInstancesSet[*svg.RectAnchoredText]() {
		if strings.Contains(txt.Content, "⇄") {
			return true
		}
	}
	return false
}

func findCapturePivotCorrespondencesButton(treeStage *tree.Stage) *tree.Button {
	for btn := range *treeStage.GetInstancesSet[*tree.Button]() {
		if btn.Name == "Diagram Pivot Correspondences" {
			return btn
		}
	}
	return nil
}

func TestMMPCaptureTogglePivotCorrespondencesButton(t *testing.T) {
	stage := NewStage("mmp")
	SeedSampleMMP(stage)

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)
	capStager := stager.GetCaptureStager()
	if capStager == nil {
		t.Fatal("expected embedded CaptureStager")
	}

	// Initially IsShowPivotCorrespondences is true in sample data: ⇄ badges are visible and icon is sync_disabled
	if !captureSvgContainsCorrespondenceBadge(capStager.GetSvgStage()) {
		t.Fatal("expected Capture SVG to show ⇄ correspondence badges initially")
	}
	btn := findCapturePivotCorrespondencesButton(capStager.GetTreeStage())
	if btn == nil {
		t.Fatal("expected 'Diagram Pivot Correspondences' button on Capture diagram tree node")
	}
	if btn.Icon != string(tree_buttons.BUTTON_sync_disabled) {
		t.Fatalf("expected BUTTON_sync_disabled when correspondences are shown, got %q", btn.Icon)
	}

	// Click button -> hides ⇄ badges on Capture SVG and switches icon to BUTTON_compare_arrows
	btn.OnClick()
	if captureSvgContainsCorrespondenceBadge(capStager.GetSvgStage()) {
		t.Fatal("expected Capture SVG to hide ⇄ correspondence badges after clicking toggle button")
	}
	btnAfterHide := findCapturePivotCorrespondencesButton(capStager.GetTreeStage())
	if btnAfterHide == nil || btnAfterHide.Icon != string(tree_buttons.BUTTON_compare_arrows) {
		t.Fatalf("expected BUTTON_compare_arrows when correspondences are hidden, got %+v", btnAfterHide)
	}

	// Click button again -> shows ⇄ badges on Capture SVG again
	btnAfterHide.OnClick()
	if !captureSvgContainsCorrespondenceBadge(capStager.GetSvgStage()) {
		t.Fatal("expected Capture SVG to restore ⇄ correspondence badges after clicking toggle button again")
	}
}

func TestRegenerateSimpleMmpFromGenericGenerator(t *testing.T) {
	if os.Getenv("GENERATE_SIMPLE_MMP") != "1" {
		t.Skip("set GENERATE_SIMPLE_MMP=1 to regenerate data/simple_mmp")
	}

	stage := NewStage("mmp")
	if err := stage.CaptureStage.ParseAstFile("../cmd/mmp/data/simple_mmp/stage_capture.go", true); err != nil {
		t.Fatalf("ParseAstFile simple_mmp/stage_capture.go: %v", err)
	}
	for _, cl := range stage.CaptureStage.GetInstancesByOrder[*capture.Library]() {
		if cl != nil && cl.IsRootLibrary && strings.TrimSpace(cl.Name) == "" {
			cl.Name = "A simple MMP example"
		}
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStager(http.NewServeMux(), stage, nil)
	stager.GenerateGenericMMP()

	if err := stage.MarshallDirectory("../cmd/mmp/data/simple_mmp", true); err != nil {
		t.Fatalf("MarshallDirectory simple_mmp: %v", err)
	}
}

func findGenerateGenericMMPButton(treeStage *tree.Stage) *tree.Button {
	for btn := range *treeStage.GetInstancesSet[*tree.Button]() {
		if btn.Name == "Generate Generic MMP" {
			return btn
		}
	}
	return nil
}

func TestMMPSimpleMmpGenericConceptSetsAndButton(t *testing.T) {
	stage := NewStage("mmp")
	if err := stage.ParseAstFile("../cmd/mmp/data/simple_mmp", true); err != nil {
		t.Fatalf("ParseAstFile simple_mmp failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	// 1. Verify all 8 canonical CaptureConceptSets exist
	conceptSets := stage.GetInstancesByOrder[*CaptureConceptSet]()
	if len(conceptSets) != len(AllCaptureConceptKinds()) {
		t.Fatalf("expected %d canonical CaptureConceptSets, got %d", len(AllCaptureConceptKinds()), len(conceptSets))
	}

	// 2. Verify simple_mmp uses generic ConceptSets (no hardcoded per-element slices)
	corrs := stage.GetInstancesByOrder[*ContentCorrespondence]()
	if len(corrs) != 7 {
		t.Fatalf("expected 7 concept-set ContentCorrespondences in simple_mmp, got %d", len(corrs))
	}
	for _, c := range corrs {
		if len(c.CaptureConceptSets) != 1 {
			t.Fatalf("expected ContentCorrespondence %q to reference 1 CaptureConceptSet, got %d", c.Name, len(c.CaptureConceptSets))
		}
		if len(c.CaptureStakeholders) != 0 || len(c.CaptureConcerns) != 0 || len(c.CaptureDeliverables) != 0 {
			t.Fatalf("expected generic ContentCorrespondence %q not to enumerate individual Capture items", c.Name)
		}
	}
	diagCorrs := stage.GetInstancesByOrder[*DiagramCorrespondence]()
	if len(diagCorrs) != 1 || !diagCorrs[0].HasConceptKind(CONCEPT_DIAGRAMS) {
		t.Fatalf("expected 1 DiagramCorrespondence with CONCEPT_DIAGRAMS in simple_mmp, got %+v", diagCorrs)
	}

	// 3. Verify rendered Book Markdown contains all existing Capture elements and live SVG diagram
	mdContents := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()
	if len(mdContents) != 1 {
		t.Fatalf("expected 1 markdown.Content in Book markdownStage, got %d", len(mdContents))
	}
	md := mdContents[0].Content
	for _, want := range []string{
		"Stakeholder #1", "Stakeholder #2", "Stakeholder #3",
		"Need a simple MMP example",
		"A simple MMP deliverable",
		"(svg:",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("expected Book Markdown to contain %q, got:\n%s", want, md)
		}
	}

	// 4. Dynamically add new instances across ALL Capture concepts (including a 2nd Capture Diagram!)
	// and verify they automatically appear in the MMP Book without touching correspondences
	capLib := stage.CaptureStage.GetInstancesByOrder[*capture.Library]()[0]

	sh4 := (&capture.Stakeholder{Name: "Stakeholder #4", IDAirbus: "SH-04", Description: "Fourth stakeholder"}).Stage(stage.CaptureStage)
	cn2 := (&capture.Concern{Name: "Dynamic Concern #2", IDAirbus: "CN-02", Priority: capture.High, Description: "Added dynamically"}).Stage(stage.CaptureStage)
	cp1 := (&capture.Concept{Name: "Dynamic Ontology Concept"}).Stage(stage.CaptureStage)
	vw1 := (&capture.View{Name: "Dynamic Functional Viewpoint", Description: "Frames dynamic concerns", Concepts: []*capture.Concept{cp1}}).Stage(stage.CaptureStage)
	rq1 := (&capture.Requirement{Name: "Dynamic Traceability Requirement", Concerns: []*capture.Concern{cn2}, Views: []*capture.View{vw1}}).Stage(stage.CaptureStage)
	nt1 := (&capture.Note{Name: "Dynamic architectural assumption note"}).Stage(stage.CaptureStage)
	diag2 := (&capture.Diagram{Name: "Second Capture Diagram", DefaultBoxWidth: 220, DefaultBoxHeigth: 70, Width: 600, Height: 400}).Stage(stage.CaptureStage)
	sh4Diag := (&capture.StakeholderShape{Name: "Stakeholder #4-Second Capture Diagram", Stakeholder: sh4}).Stage(stage.CaptureStage)
	sh4Diag.SetReceiver(sh4Diag)
	sh4Diag.SetX(40)
	sh4Diag.SetY(40)
	sh4Diag.SetWidth(220)
	sh4Diag.SetHeight(70)
	diag2.Stakeholder_Shapes = append(diag2.Stakeholder_Shapes, sh4Diag)

	capLib.RootStakeholders = append(capLib.RootStakeholders, sh4)
	capLib.RootConcerns = append(capLib.RootConcerns, cn2)
	capLib.RootConcepts = append(capLib.RootConcepts, cp1)
	capLib.RootViews = append(capLib.RootViews, vw1)
	capLib.RootRequirements = append(capLib.RootRequirements, rq1)
	capLib.Notes = append(capLib.Notes, nt1)
	capLib.Diagrams = append(capLib.Diagrams, diag2)

	stage.CaptureStage.Commit()

	mdAfter := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	for _, want := range []string{
		"Stakeholder #4",
		"Dynamic Concern #2",
		"Dynamic Ontology Concept",
		"Dynamic Functional Viewpoint",
		"Dynamic Traceability Requirement",
		"Dynamic architectural assumption note",
	} {
		if !strings.Contains(mdAfter, want) {
			t.Fatalf("expected dynamically added %q to appear automatically in Book Markdown, got:\n%s", want, mdAfter)
		}
	}

	// Verify both Capture diagrams are staged as separate valid XML SvgImages in Book markdownStage
	svgImgs := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.SvgImage]()
	if len(svgImgs) < 2 {
		t.Fatalf("expected at least 2 SvgImages in Book markdownStage for the 2 Capture diagrams, got %d", len(svgImgs))
	}
	for _, svgImg := range svgImgs {
		dec := xml.NewDecoder(strings.NewReader(svgImg.Content))
		dec.Strict = true
		for {
			_, xmlErr := dec.Token()
			if xmlErr == io.EOF {
				break
			}
			if xmlErr != nil {
				t.Fatalf("expected strict well-formed XML in multi-diagram SvgImage %q, got: %v", svgImg.Name, xmlErr)
			}
		}
	}

	// 5. Verify manual adjustment followed by clicking "Generate Generic MMP" button in tree
	paras := stage.BookStage.GetInstancesByOrder[*book.Paragraph]()
	paras[0].MarkdownText = "Manually customized stakeholder introduction."
	stage.BookStage.Commit()
	mdCustom := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	if !strings.Contains(mdCustom, "Manually customized stakeholder introduction.") {
		t.Fatalf("expected manual Book customization to be reflected")
	}

	genBtn := findGenerateGenericMMPButton(stager.GetTreeStage())
	if genBtn == nil {
		t.Fatalf("expected 'Generate Generic MMP' button on MMP root Library tree node")
	}
	genBtn.OnClick()

	mdRegen := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	if strings.Contains(mdRegen, "Manually customized stakeholder introduction.") {
		t.Fatalf("expected clicking 'Generate Generic MMP' to reset to standard MMP template")
	}
	if !strings.Contains(mdRegen, "Stakeholder #4") || !strings.Contains(mdRegen, "Dynamic Functional Viewpoint") {
		t.Fatalf("expected regenerated Generic MMP to project all Capture elements")
	}

	// 6. Verify static website export & directory round-trip persistence
	if _, err := stager.ExportBookWebsite(); err != nil {
		t.Fatalf("ExportBookWebsite failed on generic MMP: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "generic_mmp_rt")
	if err := stage.MarshallDirectory(dir, true); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}
	reloaded := NewStage("reloaded_generic_mmp")
	if err := reloaded.ParseAstFile(dir, true); err != nil {
		t.Fatalf("ParseAstFile round-trip failed: %v", err)
	}
	reloadedStager := NewStager(http.NewServeMux(), reloaded, nil)
	reloadedMD := reloadedStager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	if !strings.Contains(reloadedMD, "Stakeholder #4") || !strings.Contains(reloadedMD, "Dynamic Traceability Requirement") {
		t.Fatalf("expected round-tripped generic MMP Markdown to preserve all concept-set projections")
	}
}

func findTreeButtonByName(treeStage *tree.Stage, name string) *tree.Button {
	for btn := range *treeStage.GetInstancesSet[*tree.Button]() {
		if btn.Name == name {
			return btn
		}
	}
	return nil
}

func TestMMPFrenchGenericGenerationAndLanguageSwitch(t *testing.T) {
	stage := NewStage("mmp")
	if err := stage.ParseAstFile("../cmd/mmp/data/simple_mmp", true); err != nil {
		t.Fatalf("ParseAstFile simple_mmp failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStager(http.NewServeMux(), stage, nil)

	// 1. Trigger "Générer le PMM générique (Français)" menu button
	frMenuBtn := findTreeButtonByName(stager.GetTreeStage(), "Générer le PMM générique (Français)")
	if frMenuBtn == nil {
		t.Fatalf("expected 'Générer le PMM générique (Français)' menu button on MMP root Library node")
	}
	frMenuBtn.OnClick()

	if stage.ActiveLanguage() != LANG_FR {
		t.Fatalf("expected ActiveLanguage() == LANG_FR, got %q", stage.ActiveLanguage())
	}

	mdFR := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	for _, want := range []string{
		"Plan de Management de la Modélisation",
		"Parties prenantes et préoccupations de modélisation",
		"Points de vue d'architecture et ontologie de modélisation",
		"Livrables et exigences méthodologiques",
		"Diagrammes d'architecture Capture",
		"#### Parties prenantes",
		"| ID | Partie prenante | Description |",
		"Stakeholder #1", "Stakeholder #2", "Stakeholder #3",
		"#### Préoccupations des parties prenantes",
		"Need a simple MMP example",
		"#### Livrables",
		"A simple MMP deliverable",
		"*Aucun point de vue de modélisation défini dans Capture pour le moment.*",
	} {
		if !strings.Contains(mdFR, want) {
			t.Fatalf("expected French MMP Markdown to contain %q, got:\n%s", want, mdFR)
		}
	}
	if strings.Contains(mdFR, "#### Stakeholders") || strings.Contains(mdFR, "| ID | Stakeholder |") {
		t.Fatalf("did not expect leftover English table headings in French MMP Markdown:\n%s", mdFR)
	}

	// 2. Verify French ConceptSet names & round-trip directory persistence
	stCS := stage.GetConceptSet(CONCEPT_STAKEHOLDERS)
	if stCS == nil || stCS.Name != "Toutes les parties prenantes" {
		t.Fatalf("expected French concept set name 'Toutes les parties prenantes', got %+v", stCS)
	}

	dir := filepath.Join(t.TempDir(), "fr_mmp_rt")
	if err := stage.MarshallDirectory(dir, true); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}
	reloaded := NewStage("reloaded_fr_mmp")
	if err := reloaded.ParseAstFile(dir, true); err != nil {
		t.Fatalf("ParseAstFile round-trip failed: %v", err)
	}
	reloadedStager := NewStager(http.NewServeMux(), reloaded, nil)
	if reloaded.ActiveLanguage() != LANG_FR {
		t.Fatalf("expected reloaded ActiveLanguage() == LANG_FR, got %q", reloaded.ActiveLanguage())
	}
	reloadedMD := reloadedStager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	if !strings.Contains(reloadedMD, "#### Parties prenantes") || !strings.Contains(reloadedMD, "Plan de Management de la Modélisation") {
		t.Fatalf("expected reloaded French MMP Markdown to remain in French:\n%s", reloadedMD)
	}

	// 3. Verify toolbar language toggle button switches back to English
	toggleBtn := findTreeButtonByName(reloadedStager.GetTreeStage(), "Switch MMP Language")
	if toggleBtn == nil {
		t.Fatalf("expected 'Switch MMP Language' button on MMP root Library node")
	}
	toggleBtn.OnClick()
	if reloaded.ActiveLanguage() != LANG_EN {
		t.Fatalf("expected ActiveLanguage() == LANG_EN after toggle, got %q", reloaded.ActiveLanguage())
	}
	toggledMD := reloadedStager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()[0].Content
	if !strings.Contains(toggledMD, "#### Stakeholders") {
		t.Fatalf("expected Markdown table headings to switch back to English after toggling language:\n%s", toggledMD)
	}
}

func validateMmpDocxArchive(t *testing.T, docxB64 string) map[string][]byte {
	t.Helper()
	if docxB64 == "" {
		t.Fatalf("expected non-empty base64 .docx archive")
	}
	rawZip, err := base64.StdEncoding.DecodeString(docxB64)
	if err != nil {
		t.Fatalf("decode .docx base64: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("open .docx zip: %v", err)
	}
	entries := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		entries[f.Name] = data
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") || strings.HasSuffix(f.Name, ".svg") {
			dec := xml.NewDecoder(bytes.NewReader(data))
			dec.Strict = true
			for {
				_, xmlErr := dec.Token()
				if xmlErr == io.EOF {
					break
				}
				if xmlErr != nil {
					t.Fatalf("strict XML error in .docx entry %q: %v", f.Name, xmlErr)
				}
			}
		}
	}
	return entries
}

func extractDocxPlainText(t *testing.T, docXML []byte) string {
	t.Helper()
	var sb strings.Builder
	dec := xml.NewDecoder(bytes.NewReader(docXML))
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("extractDocxPlainText XML error: %v", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "t" {
				inText = true
			} else if el.Name.Local == "p" || el.Name.Local == "tr" {
				sb.WriteByte('\n')
			} else if el.Name.Local == "tc" {
				sb.WriteByte('\t')
			}
		case xml.EndElement:
			if el.Name.Local == "t" {
				inText = false
			}
		case xml.CharData:
			if inText {
				sb.Write(el)
			}
		}
	}
	return sb.String()
}

func findTreeButtonBySuffix(treeStage *tree.Stage, suffix string) *tree.Button {
	for btn := range *treeStage.GetInstancesSet[*tree.Button]() {
		if strings.HasSuffix(btn.Name, suffix) {
			return btn
		}
	}
	return nil
}

func TestMMPExportBookDocxEnglishAndFrench(t *testing.T) {
	stage := NewStage("mmp")
	if err := stage.ParseAstFile("../cmd/mmp/data/simple_mmp", true); err != nil {
		t.Fatalf("ParseAstFile simple_mmp failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStager(http.NewServeMux(), stage, nil)

	// 1. Ensure English generic MMP and export to Word (.docx) via the MMP UX tree toolbar button
	stager.GenerateGenericMMPWithLanguage(LANG_EN)
	enBtn := findTreeButtonBySuffix(stager.GetTreeStage(), "-export-mmp-docx")
	if enBtn == nil {
		t.Fatalf("expected '-export-mmp-docx' toolbar button on MMP root Library node")
	}
	enBtn.OnClick()

	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || !strings.HasSuffix(downloads[0].Name, ".docx") {
		t.Fatalf("expected .docx FileToDownload staged on MMP loadStage, got %+v", downloads)
	}

	enEntries := validateMmpDocxArchive(t, downloads[0].Base64EncodedContent)
	enDocXML := string(enEntries["word/document.xml"])
	enPlainText := extractDocxPlainText(t, enEntries["word/document.xml"])
	for _, wantXML := range []string{"<w:tbl>", "asvg:svgBlip"} {
		if !strings.Contains(enDocXML, wantXML) {
			t.Fatalf("expected English MMP word/document.xml to contain %q", wantXML)
		}
	}
	for _, wantText := range []string{
		"Modelling Management Plan",
		"Stakeholders & Modelling Concerns",
		"Stakeholder #1",
		"Stakeholder #2",
		"Stakeholder #3",
		"Need a simple MMP example",
		"A simple MMP deliverable",
	} {
		if !strings.Contains(enPlainText, wantText) {
			t.Fatalf("expected English MMP .docx text to contain %q, got:\n%s", wantText, enPlainText)
		}
	}

	hasVectorSVG := false
	for name := range enEntries {
		if strings.HasPrefix(name, "word/media/") && strings.HasSuffix(name, ".svg") {
			hasVectorSVG = true
			break
		}
	}
	if !hasVectorSVG {
		t.Fatalf("expected embedded Capture diagram .svg inside word/media/ of exported MMP .docx")
	}

	// 2. Switch to French PMM and export to Word (.docx)
	stager.GenerateGenericMMPWithLanguage(LANG_FR)
	frBtn := findTreeButtonBySuffix(stager.GetTreeStage(), "-export-mmp-docx")
	if frBtn == nil || !strings.Contains(frBtn.ToolTipText, "Exporter le Plan de Management") {
		t.Fatalf("expected localized French tooltip on '-export-mmp-docx' button, got %+v", frBtn)
	}

	frDocxB64, err := stager.ExportBookDocx()
	if err != nil {
		t.Fatalf("ExportBookDocx (French) failed: %v", err)
	}
	frEntries := validateMmpDocxArchive(t, frDocxB64)
	frDocXML := string(frEntries["word/document.xml"])
	frPlainText := extractDocxPlainText(t, frEntries["word/document.xml"])
	for _, wantXML := range []string{"<w:tbl>", "asvg:svgBlip"} {
		if !strings.Contains(frDocXML, wantXML) {
			t.Fatalf("expected French PMM word/document.xml to contain %q", wantXML)
		}
	}
	for _, wantText := range []string{
		"Plan de Management de la Modélisation",
		"Parties prenantes et préoccupations de modélisation",
		"Parties prenantes",
		"Partie prenante",
		"Préoccupations des parties prenantes",
		"Livrables",
		"Diagrammes d'architecture Capture",
		"Stakeholder #1",
		"Stakeholder #2",
		"Stakeholder #3",
	} {
		if !strings.Contains(frPlainText, wantText) {
			t.Fatalf("expected French PMM .docx text to contain %q, got:\n%s", wantText, frPlainText)
		}
	}
	if strings.Contains(frPlainText, "Stakeholders & Modelling Concerns") {
		t.Fatalf("did not expect English chapter headings in French PMM .docx")
	}
}





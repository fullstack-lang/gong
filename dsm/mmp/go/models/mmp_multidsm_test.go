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




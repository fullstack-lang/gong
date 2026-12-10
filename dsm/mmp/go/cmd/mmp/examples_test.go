//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	"github.com/fullstack-lang/gong/dsm/mmp/go/level1stack"
	mmp "github.com/fullstack-lang/gong/dsm/mmp/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type mmpExampleSpec struct {
	fileName string
	populate func(stage *mmp.Stage)
}

func mmpExamplesCatalog() []mmpExampleSpec {
	return []mmpExampleSpec{
		{
			fileName: "simple_mmp_overview.go",
			populate: populateSimpleMMPOverview,
		},
		{
			fileName: "simple_infusion_pump_mmp.go",
			populate: populateSimpleInfusionPumpMMP,
		},
		{
			fileName: "flight_control_mmp.go",
			populate: mmp.SeedSampleMMP,
		},
		{
			fileName: "sesar_tbo_swim_mmp.go",
			populate: populateSesarTboSwimMMP,
		},
		{
			fileName: "ertms_rail_signalling_mmp.go",
			populate: populateErtmsRailSignallingMMP,
		},
	}
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("set GENERATE_EXAMPLES=1 to materialize coordinated MMP examples in data/")
	}

	for idx, spec := range mmpExamplesCatalog() {
		stackName := fmt.Sprintf("mmp_example_gen_%d", idx)
		stack := level1stack.NewLevel1Stack(stackName, "", "", true, true, true)
		spec.populate(stack.Stage)

		_ = mmp.NewStager(stack.R, stack.Stage, stack.Probe)
		stack.Stage.CaptureStage.Commit()
		stack.Stage.BookStage.Commit()
		stack.Stage.Commit()
		stack.Stage.Squash()

		outPath := filepath.Join("data", spec.fileName)
		stack.Stage.MarshallFile(outPath, "main")
		t.Logf("materialized %s", outPath)
	}
}

func TestExamplesLoadAndMenu(t *testing.T) {
	// Ensure existing stage.go, data/fcs_mmp, and data/simple_mmp remain intact
	if _, err := os.Stat(filepath.Join("data", "stage.go")); err != nil {
		t.Fatalf("expected data/stage.go to remain intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join("data", "fcs_mmp", "stage_mmp.go")); err != nil {
		t.Fatalf("expected data/fcs_mmp/ package to remain intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join("data", "simple_mmp", "stage_mmp.go")); err != nil {
		t.Fatalf("expected data/simple_mmp/ package to remain intact: %v", err)
	}

	catalog := mmpExamplesCatalog()

	// 1. Verify Examples menu in ux_tree exposes all 5 coordinated examples and excludes stage.go
	mmp.DataFS = &dataFS
	menuStack := level1stack.NewLevel1Stack("mmp_examples_menu", filepath.Join("data", "stage.go"), "", true, true, true)
	menuStager := mmp.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe)
	menuStack.Stage.Commit()

	var examplesNode *tree.Node
	for _, n := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Examples" {
			examplesNode = n
			break
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatal("expected 'Examples' root node with menu in MMP tree")
	}

	buttonByName := make(map[string]*tree.Button)
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatal("stage.go must NOT appear in the MMP Examples menu")
		}
		buttonByName[btn.Name] = btn
	}

	for _, spec := range catalog {
		if buttonByName[spec.fileName] == nil {
			t.Fatalf("expected %q in MMP Examples menu buttons, got %v", spec.fileName, examplesNode.Menu.Buttons)
		}
	}

	// 2. Verify each example loads cleanly both via ParseAstFile and via 1-click Examples menu button
	for idx, spec := range catalog {
		path := filepath.Join("data", spec.fileName)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing MMP example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1Stack(fmt.Sprintf("mmp_verify_%d", idx), path, "", true, true, true)
		stager := mmp.NewStager(stack.R, stack.Stage, stack.Probe)
		stack.Stage.Commit()

		verifyCoordinatedMmpStage(t, spec.fileName, stack.Stage, stager)

		// Exercise 1-click UI Examples menu callback directly from embedded dataFS
		btn := buttonByName[spec.fileName]
		if btn.OnClick == nil {
			t.Fatalf("expected OnClick handler on MMP Examples button %q", spec.fileName)
		}
		btn.OnClick()
		verifyCoordinatedMmpStage(t, spec.fileName+" (via Examples menu click)", menuStack.Stage, menuStager)
	}
}

func verifyCoordinatedMmpStage(t *testing.T, label string, stage *mmp.Stage, stager *mmp.Stager) {
	t.Helper()

	if len(stage.CaptureStage.GetInstances()) == 0 {
		t.Fatalf("[%s] expected populated CaptureStage", label)
	}
	if len(stage.BookStage.GetInstances()) == 0 {
		t.Fatalf("[%s] expected populated BookStage", label)
	}
	contentCorrs := stage.GetInstancesByOrder[*mmp.ContentCorrespondence]()
	diagCorrs := stage.GetInstancesByOrder[*mmp.DiagramCorrespondence]()
	if len(contentCorrs) == 0 || len(diagCorrs) == 0 {
		t.Fatalf("[%s] expected non-empty ContentCorrespondences (%d) and DiagramCorrespondences (%d)", label, len(contentCorrs), len(diagCorrs))
	}

	// Checked diagram in each of the 3 viewpoints
	hasCheckedCap := slices.ContainsFunc(stage.CaptureStage.GetInstancesByOrder[*capture.Diagram](), func(d *capture.Diagram) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedCap {
		t.Fatalf("[%s] expected a checked capture.Diagram", label)
	}
	hasCheckedBook := slices.ContainsFunc(stage.BookStage.GetInstancesByOrder[*book.DiagramBook](), func(d *book.DiagramBook) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedBook {
		t.Fatalf("[%s] expected a checked book.DiagramBook", label)
	}
	hasCheckedMmp := slices.ContainsFunc(stage.GetInstancesByOrder[*mmp.DiagramMmp](), func(d *mmp.DiagramMmp) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedMmp {
		t.Fatalf("[%s] expected a checked mmp.DiagramMmp", label)
	}

	// Reverse interfaces wired across Capture & Book
	hasCapHook := slices.ContainsFunc(stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder](), func(s *capture.Stakeholder) bool {
		return s != nil && len(s.IF_to_book_correspondences) > 0
	})
	hasBookHook := slices.ContainsFunc(stage.BookStage.GetInstancesByOrder[*book.Paragraph](), func(p *book.Paragraph) bool {
		return p != nil && len(p.IF_to_sources) > 0
	})
	hasRenderedSvgImg := slices.ContainsFunc(stage.BookStage.GetInstancesByOrder[*book.Image](), func(img *book.Image) bool {
		return img != nil && len(img.IF_to_sources) > 0 && strings.Contains(img.SvgContent, "<svg")
	})
	if !hasCapHook || !hasBookHook || !hasRenderedSvgImg {
		t.Fatalf("[%s] expected reverse IF hooks & rendered SVG image (cap=%v book=%v svg=%v)", label, hasCapHook, hasBookHook, hasRenderedSvgImg)
	}

	// Live Book Markdown preview populated
	mdContents := stager.GetBookStager().GetMarkdownStage().GetInstancesSorted[*markdown.Content]()
	if len(mdContents) == 0 || !strings.Contains(mdContents[0].Content, "(svg:") {
		t.Fatalf("[%s] expected live Book Markdown preview with woven Capture tables and (svg:...) figure", label)
	}

	// Correspondence SVG links rendered
	if len(*stager.GetSvgStage().GetInstancesSet[*svg.Link]()) == 0 {
		t.Fatalf("[%s] expected rendered SVG correspondence links on active DiagramMmp", label)
	}
}

// =============================================================================
// Shared layout helpers for Capture, Book, and MMP Diagrams
// =============================================================================

func addCaptureOverviewDiagram(
	capStage *capture.Stage,
	capRoot *capture.Library,
	name string,
	checked bool,
	stakeholders []*capture.Stakeholder,
	concerns []*capture.Concern,
	views []*capture.View,
	deliverables []*capture.Deliverable,
) *capture.Diagram {
	maxRows := len(stakeholders)
	for _, n := range []int{len(concerns), len(views), len(deliverables)} {
		if n > maxRows {
			maxRows = n
		}
	}
	canvasW := 1060.0
	if len(views) > 0 && len(deliverables) > 0 {
		canvasW = 1320.0
	}
	canvasH := 560.0
	if h := 110.0 + float64(maxRows)*115.0; h > canvasH {
		canvasH = h
	}

	diag := (&capture.Diagram{
		Name:                       name,
		IsChecked:                  checked,
		IsEditable_:                true,
		IsShowPivotCorrespondences: true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            235,
		DefaultBoxHeigth:           74,
		Width:                      canvasW,
		Height:                     canvasH,
	}).Stage(capStage)
	capRoot.Diagrams = append(capRoot.Diagrams, diag)

	for i, st := range stakeholders {
		sh := (&capture.StakeholderShape{Name: st.Name, Stakeholder: st}).Stage(capStage)
		sh.SetReceiver(sh)
		sh.SetX(40)
		sh.SetY(55 + float64(i)*112)
		sh.SetWidth(240)
		sh.SetHeight(74)
		diag.Stakeholder_Shapes = append(diag.Stakeholder_Shapes, sh)
	}
	for i, cn := range concerns {
		sh := (&capture.ConcernShape{Name: cn.Name, Concern: cn}).Stage(capStage)
		sh.SetReceiver(sh)
		sh.SetX(355)
		sh.SetY(55 + float64(i)*112)
		sh.SetWidth(245)
		sh.SetHeight(74)
		diag.Concern_Shapes = append(diag.Concern_Shapes, sh)
	}
	nextColX := 675.0
	if len(views) > 0 {
		for i, vw := range views {
			sh := (&capture.ViewShape{Name: vw.Name, View: vw}).Stage(capStage)
			sh.SetReceiver(sh)
			sh.SetX(nextColX)
			sh.SetY(55 + float64(i)*112)
			sh.SetWidth(245)
			sh.SetHeight(74)
			diag.View_Shapes = append(diag.View_Shapes, sh)
		}
		nextColX = 995.0
	}
	for i, dl := range deliverables {
		sh := (&capture.DeliverableShape{Name: dl.Name, Deliverable: dl}).Stage(capStage)
		sh.SetReceiver(sh)
		sh.SetX(nextColX)
		sh.SetY(55 + float64(i)*112)
		sh.SetWidth(250)
		sh.SetHeight(76)
		diag.Deliverable_Shapes = append(diag.Deliverable_Shapes, sh)
	}
	return diag
}

func addBookStructureDiagram(
	bookStage *book.Stage,
	bookRoot *book.Library,
	mmpBook *book.Book,
	diagName string,
	chapters []*book.Chapter,
	images []*book.Image,
) *book.DiagramBook {
	colCount := len(chapters)
	if colCount < 2 {
		colCount = 2
	}
	canvasW := 180.0 + float64(colCount)*310.0
	if canvasW < 1240 {
		canvasW = 1240
	}

	bDiag := (&book.DiagramBook{
		Name:                       diagName,
		IsChecked:                  true,
		IsEditable_:                true,
		IsShowPrefix:               true,
		IsShowPivotCorrespondences: true,
		Width:                      canvasW,
		Height:                     760,
		DefaultBoxWidth:            260,
		DefaultBoxHeigth:           78,
	}).Stage(bookStage)
	bookRoot.Diagrams = append(bookRoot.Diagrams, bDiag)

	bShape := (&book.BookShape{Name: mmpBook.Name + "-" + bDiag.Name, Book: mmpBook}).Stage(bookStage)
	bShape.SetReceiver(bShape)
	bShape.SetX((canvasW - 340.0) / 2.0)
	bShape.SetY(38)
	bShape.SetWidth(340)
	bShape.SetHeight(80)
	bDiag.Book_Shapes = append(bDiag.Book_Shapes, bShape)

	for i, ch := range chapters {
		cs := (&book.ChapterShape{Name: ch.Name + "-" + bDiag.Name, Chapter: ch}).Stage(bookStage)
		cs.SetReceiver(cs)
		cs.SetX(75 + float64(i)*305)
		cs.SetY(185)
		cs.SetWidth(275)
		cs.SetHeight(80)
		bDiag.Chapter_Shapes = append(bDiag.Chapter_Shapes, cs)
	}
	for i, img := range images {
		is := (&book.ImageShape{Name: img.Name + "-" + bDiag.Name, Image: img}).Stage(bookStage)
		is.SetReceiver(is)
		is.SetX(75 + float64(i)*420)
		is.SetY(335)
		is.SetWidth(285)
		is.SetHeight(78)
		bDiag.Image_Shapes = append(bDiag.Image_Shapes, is)
	}
	return bDiag
}

func addMmpCorrespondenceDiagram(
	stage *mmp.Stage,
	mmpRoot *mmp.Library,
	diagName string,
	contentCorrs []*mmp.ContentCorrespondence,
	diagCorrs []*mmp.DiagramCorrespondence,
	approxLeftEndpoints int,
) *mmp.DiagramMmp {
	totalCenter := len(contentCorrs) + len(diagCorrs)
	canvasH := 960.0
	if h := 140.0 + float64(totalCenter)*130.0; h > canvasH {
		canvasH = h
	}
	if h := 140.0 + float64(approxLeftEndpoints)*86.0; h > canvasH {
		canvasH = h
	}

	mDiag := (&mmp.DiagramMmp{
		Name:                                 diagName,
		IsChecked:                            true,
		IsEditable_:                          true,
		Width:                                1420,
		Height:                               canvasH,
		DefaultBoxWidth:                      330,
		DefaultBoxHeigth:                     92,
		IsCaptureElementsNodeExpanded:        true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsBookElementsNodeExpanded:           true,
	}).Stage(stage)
	mmpRoot.Diagrams = append(mmpRoot.Diagrams, mDiag)
	mmpRoot.DiagramsWhoseNodeIsExpanded = append(mmpRoot.DiagramsWhoseNodeIsExpanded, mDiag)

	y := 96.0
	for _, c := range contentCorrs {
		cs := (&mmp.ContentCorrespondenceShape{
			Name:                  c.Name + "-" + mDiag.Name,
			ContentCorrespondence: c,
		}).Stage(stage)
		cs.SetReceiver(cs)
		cs.SetX(535)
		cs.SetY(y)
		cs.SetWidth(340)
		cs.SetHeight(92)
		mDiag.ContentCorrespondence_Shapes = append(mDiag.ContentCorrespondence_Shapes, cs)
		y += 132.0
	}
	y += 20.0
	for _, dc := range diagCorrs {
		ds := (&mmp.DiagramCorrespondenceShape{
			Name:                  dc.Name + "-" + mDiag.Name,
			DiagramCorrespondence: dc,
		}).Stage(stage)
		ds.SetReceiver(ds)
		ds.SetX(535)
		ds.SetY(y)
		ds.SetWidth(340)
		ds.SetHeight(92)
		mDiag.DiagramCorrespondence_Shapes = append(mDiag.DiagramCorrespondence_Shapes, ds)
		y += 132.0
	}

	return mDiag
}

// =============================================================================
// Example 1 (Simple 1): Introductory Systems Engineering Modelling Management Plan
// =============================================================================

func populateSimpleMMPOverview(stage *mmp.Stage) {
	capStage := stage.CaptureStage
	bookStage := stage.BookStage

	// 1. Capture Stage (2 Stakeholders, 2 Concerns, 2 Viewpoints, 2 Concepts, 2 Deliverables, 1 Requirement)
	capRoot := (&capture.Library{
		Name:              "Introductory SE Needs Capture",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(capStage)

	stLead := (&capture.Stakeholder{
		Name:        "Systems Engineering Lead",
		IDAirbus:    "SH-01",
		Description: "Owns the architectural baseline, MBSE methodology, and cross-team review gates.",
	}).Stage(capStage)
	stVnv := (&capture.Stakeholder{
		Name:        "Verification & QA Lead",
		IDAirbus:    "SH-02",
		Description: "Ensures every operational need and architectural interface is unambiguously verifiable.",
	}).Stage(capStage)

	cnCoherence := (&capture.Concern{
		Name:        "Operational-to-Logical Coherence",
		IDAirbus:    "CN-01",
		Priority:    capture.High,
		Description: "Maintain consistent terminology and interfaces between operational workflows and logical components.",
	}).Stage(capStage)
	cnVnv := (&capture.Concern{
		Name:        "Model-to-Verification Traceability",
		IDAirbus:    "CN-02",
		Priority:    capture.High,
		Description: "Derive acceptance criteria and test matrices directly from authoritative model views.",
	}).Stage(capStage)

	stLead.Concerns = []*capture.Concern{cnCoherence}
	stVnv.Concerns = []*capture.Concern{cnVnv}

	tlProc := (&capture.Tool{Name: "Gong Process DSM"}).Stage(capStage)
	tlStruct := (&capture.Tool{Name: "Gong Structure DSM"}).Stage(capStage)

	cptAct := (&capture.Concept{Name: "Operational Activity & DataFlow", Tools: []*capture.Tool{tlProc}}).Stage(capStage)
	cptComp := (&capture.Concept{Name: "Logical Component & Port", Tools: []*capture.Tool{tlStruct}}).Stage(capStage)

	vwOps := (&capture.View{
		Name:        "Operational Workflow Viewpoint",
		Description: "Frames actor swimlanes, activities, and exchanged operational information.",
		Concepts:    []*capture.Concept{cptAct},
	}).Stage(capStage)
	vwLog := (&capture.View{
		Name:        "Logical Component Viewpoint",
		Description: "Frames logical subsystems, typed ports, and interface protocols.",
		Concepts:    []*capture.Concept{cptComp},
	}).Stage(capStage)

	dlSAD := (&capture.Deliverable{
		Name:        "System Architecture Description (SAD)",
		Description: "Baseline architecture dossier exported at Preliminary and Critical Design Reviews.",
		Views:       []*capture.View{vwOps, vwLog},
		Concepts:    []*capture.Concept{cptAct, cptComp},
	}).Stage(capStage)
	dlVTM := (&capture.Deliverable{
		Name:        "Verification Traceability Matrix (VTM)",
		Description: "Auditable linkage from stakeholder concerns and viewpoints to test campaigns.",
		Views:       []*capture.View{vwOps, vwLog},
	}).Stage(capStage)

	cnCoherence.Outputs = []*capture.Deliverable{dlSAD}
	cnVnv.Outputs = []*capture.Deliverable{dlVTM}

	rqTrace := (&capture.Requirement{
		Name:     "Bidirectional Viewpoint-to-Deliverable Traceability",
		Concerns: []*capture.Concern{cnCoherence, cnVnv},
		Views:    []*capture.View{vwOps, vwLog},
		Concepts: []*capture.Concept{cptAct, cptComp},
	}).Stage(capStage)

	capRoot.RootStakeholders = []*capture.Stakeholder{stLead, stVnv}
	capRoot.RootConcerns = []*capture.Concern{cnCoherence, cnVnv}
	capRoot.RootConcepts = []*capture.Concept{cptAct, cptComp}
	capRoot.RootViews = []*capture.View{vwOps, vwLog}
	capRoot.RootDeliverables = []*capture.Deliverable{dlSAD, dlVTM}
	capRoot.RootRequirements = []*capture.Requirement{rqTrace}

	capDiag := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"Introductory SE Stakeholders, Viewpoints & Deliverables",
		true,
		capRoot.RootStakeholders,
		capRoot.RootConcerns,
		capRoot.RootViews,
		capRoot.RootDeliverables,
	)

	// 2. Book Stage (2-chapter MMP Book)
	bookRoot := (&book.Library{
		Name:                   "Introductory MMP Publication Library",
		Description:            "Concise starter Modelling Management Plan.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(bookStage)

	mmpBook := (&book.Book{
		Name:        "Introductory Systems Engineering Modelling Management Plan",
		Subtitle:    "Concise ISO/IEC/IEEE 42010 Starter Plan for Multi-Viewpoint MBSE",
		Authors:     "Systems Engineering Core Team",
		VersionInfo: "Release 1.0",
		Introduction: "This introductory **Modelling Management Plan (MMP)** illustrates how stakeholder needs " +
			"captured in `dsm/capture` are woven live into a structured `dsm/book` governance document.",
		IsChaptersNodeExpanded: true,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = []*book.Book{mmpBook}
	bookRoot.BooksWhoseNodeIsExpanded = []*book.Book{mmpBook}

	ch1 := (&book.Chapter{
		Name:                     "Programme Stakeholders & Modelling Concerns",
		Summary:                  "Defines the two primary engineering stakeholders and their modelling concerns.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch1.SetOwningLibrary(bookRoot)

	p1Table := (&book.Paragraph{
		Name:         "Stakeholders and Concerns Baseline",
		Style:        book.PARA_TABLE,
		MarkdownText: "The table below projects the authoritative programme stakeholders and concerns from `dsm/capture`:",
	}).Stage(bookStage)
	p1Table.SetOwningLibrary(bookRoot)

	figOverview := (&book.Image{
		Name:    "SE Needs & Deliverables Overview Figure",
		Caption: "Figure 1.1 — Stakeholder concerns, viewpoints, and deliverables rendered live from dsm/capture.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figOverview.SetOwningLibrary(bookRoot)
	bookRoot.Images = []*book.Image{figOverview}

	ch1.Paragraphs = []*book.Paragraph{p1Table}
	ch1.Images = []*book.Image{figOverview}

	ch2 := (&book.Chapter{
		Name:                     "Mandated Viewpoints, Ontology & Deliverables",
		Summary:                  "Specifies the operational and logical viewpoints, concepts, and review deliverables.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch2.SetOwningLibrary(bookRoot)

	p2Spec := (&book.Paragraph{
		Name:         "Viewpoints, Concepts & Milestone Deliverables",
		Style:        book.PARA_NORMAL,
		MarkdownText: "All project models adhere to the viewpoints, concepts, deliverables, and rules projected below:",
	}).Stage(bookStage)
	p2Spec.SetOwningLibrary(bookRoot)
	ch2.Paragraphs = []*book.Paragraph{p2Spec}

	mmpBook.Chapters = []*book.Chapter{ch1, ch2}
	addBookStructureDiagram(bookStage, bookRoot, mmpBook, "Introductory MMP Book Structure", mmpBook.Chapters, bookRoot.Images)

	// 3. MMP Correspondences Stage
	mmpRoot := (&mmp.Library{
		Name:                                 "Introductory SE MMP Correspondences",
		Description:                          "Links concise SE Capture needs and overview diagram into the 2-chapter MMP Book.",
		IsRootLibrary:                        true,
		Language:                             mmp.LANG_EN,
		IsExpanded:                           true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsDiagramsNodeExpanded:               true,
		NbPixPerCharacter:                    8.0,
	}).Stage(stage)

	c1 := (&mmp.ContentCorrespondence{
		Name:                "Stakeholders & Concerns -> Ch 1 Table",
		Role:                mmp.ROLE_SPECIFIES_TABLE,
		Rationale:           "Projects Systems Engineering & V&V stakeholders and concerns into Chapter 1.",
		CaptureStakeholders: []*capture.Stakeholder{stLead, stVnv},
		CaptureConcerns:     []*capture.Concern{cnCoherence, cnVnv},
		TargetParagraphs:    []*book.Paragraph{p1Table},
	}).Stage(stage)
	c1.SetOwningLibrary(mmpRoot)

	c2 := (&mmp.ContentCorrespondence{
		Name:                "Viewpoints, Ontology & Deliverables -> Ch 2",
		Role:                mmp.ROLE_DEFINES_VIEWPOINT,
		Rationale:           "Projects operational/logical viewpoints, concepts, deliverables, and traceability rule into Chapter 2.",
		CaptureViews:        []*capture.View{vwOps, vwLog},
		CaptureConcepts:     []*capture.Concept{cptAct, cptComp},
		CaptureDeliverables: []*capture.Deliverable{dlSAD, dlVTM},
		CaptureRequirements: []*capture.Requirement{rqTrace},
		TargetParagraphs:    []*book.Paragraph{p2Spec},
		TargetChapters:      []*book.Chapter{ch2},
	}).Stage(stage)
	c2.SetOwningLibrary(mmpRoot)

	dc1 := (&mmp.DiagramCorrespondence{
		Name:            "SE Overview Diagram -> Figure 1.1",
		CaptionOverride: "Introductory SE Stakeholders, Viewpoints & Deliverables projected live from dsm/capture.",
		CaptureDiagrams: []*capture.Diagram{capDiag},
		TargetImages:    []*book.Image{figOverview},
	}).Stage(stage)
	dc1.SetOwningLibrary(mmpRoot)

	mmpRoot.ContentCorrespondences = []*mmp.ContentCorrespondence{c1, c2}
	mmpRoot.DiagramCorrespondences = []*mmp.DiagramCorrespondence{dc1}

	addMmpCorrespondenceDiagram(
		stage,
		mmpRoot,
		"Introductory MMP Correspondence View",
		mmpRoot.ContentCorrespondences,
		mmpRoot.DiagramCorrespondences,
		11,
	)
}

// =============================================================================
// Example 2 (Simple 2): Smart Medical Infusion Pump IEC 62304 / ISO 14971 MMP
// =============================================================================

func populateSimpleInfusionPumpMMP(stage *mmp.Stage) {
	capStage := stage.CaptureStage
	bookStage := stage.BookStage

	// 1. Capture Stage: Medical Device IEC 62304 Class C & ISO 14971 Risk Governance
	capRoot := (&capture.Library{
		Name:              "Smart Infusion Pump IEC 62304 / ISO 14971 Capture",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(capStage)

	stClin := (&capture.Stakeholder{
		Name:        "ICU Clinical Nursing Lead",
		IDAirbus:    "SH-CLIN",
		Description: "Represents critical-care bedside clinicians programming drug-library dose rates and bolus limits.",
	}).Stage(capStage)
	stSafe := (&capture.Stakeholder{
		Name:        "ISO 14971 Risk & Regulatory Officer",
		IDAirbus:    "SH-RISK",
		Description: "Accountable for hazard identification, risk-control measures, and FDA / EU MDR technical file auditability.",
	}).Stage(capStage)
	stFmw := (&capture.Stakeholder{
		Name:        "IEC 62304 Class C Firmware Architect",
		IDAirbus:    "SH-FMW",
		Description: "Responsible for MCU safety partitioning, stepper-motor control loop, and independent watchdog architecture.",
	}).Stage(capStage)

	cnDose := (&capture.Concern{
		Name:        "Dose-Error Reduction & Use-Error Prevention",
		IDAirbus:    "CN-DOSE",
		Priority:    capture.High,
		Description: "Prevent programming over-infusion via hard/soft pharmacokinetic drug-library guardrails (IEC 62366-1).",
	}).Stage(capStage)
	cnHaz := (&capture.Concern{
		Name:        "Air-in-Line, Occlusion & Free-Flow Hazard Control",
		IDAirbus:    "CN-HAZ",
		Priority:    capture.High,
		Description: "Guarantee every hazardous situation traces to an independent hardware/software risk control measure.",
	}).Stage(capStage)
	cnPart := (&capture.Concern{
		Name:        "Class C Firmware Segregation & Watchdog Independence",
		IDAirbus:    "CN-SEG",
		Priority:    capture.High,
		Description: "Segregate UI/Wi-Fi Class A tasks from Class C peristaltic pump closed-loop dosing firmware.",
	}).Stage(capStage)

	stClin.Concerns = []*capture.Concern{cnDose}
	stSafe.Concerns = []*capture.Concern{cnHaz}
	stFmw.Concerns = []*capture.Concern{cnPart}

	tlProc := (&capture.Tool{Name: "Gong Process Clinical Workflow DSM"}).Stage(capStage)
	tlArchi := (&capture.Tool{Name: "Gong Structure & Archi Allocation DSM"}).Stage(capStage)

	cptProtocol := (&capture.Concept{Name: "Clinical Infusion Scenario & Guardrail", Tools: []*capture.Tool{tlProc}}).Stage(capStage)
	cptRiskCtrl := (&capture.Concept{Name: "ISO 14971 Hazard & Risk Control Measure", Tools: []*capture.Tool{tlArchi}}).Stage(capStage)
	cptSwItem := (&capture.Concept{Name: "IEC 62304 Class C Software Item & Watchdog MCU", Tools: []*capture.Tool{tlArchi}}).Stage(capStage)

	vwClin := (&capture.View{
		Name:        "Clinical Dosing & Alarm Workflow Viewpoint",
		Description: "Models nurse titration steps, soft/hard dose limits, and occlusion alarm recovery.",
		Concepts:    []*capture.Concept{cptProtocol},
	}).Stage(capStage)
	vwSafety := (&capture.View{
		Name:        "Hazard & Risk-Control Allocation Viewpoint",
		Description: "Traces hazardous situations to ultrasonic air-in-line sensors, pressure sensors, and clamp actuators.",
		Concepts:    []*capture.Concept{cptRiskCtrl, cptSwItem},
	}).Stage(capStage)
	vwHwSw := (&capture.View{
		Name:        "Dual-MCU Partitioned Firmware Viewpoint",
		Description: "Allocates Class C therapy control to lockstep Cortex-R MCU and Class A connectivity to application processor.",
		Concepts:    []*capture.Concept{cptSwItem},
	}).Stage(capStage)

	dlRMF := (&capture.Deliverable{
		Name:        "ISO 14971 Risk Management File (RMF) Model",
		Description: "Model-generated hazard traceability table linking clinical hazards to verified risk controls.",
		Views:       []*capture.View{vwClin, vwSafety},
		Concepts:    []*capture.Concept{cptProtocol, cptRiskCtrl},
	}).Stage(capStage)
	dlSAS := (&capture.Deliverable{
		Name:        "IEC 62304 Software Architecture Specification (SAS)",
		Description: "Design History File (DHF) software item decomposition, segregation rationale, and hardware allocation.",
		Views:       []*capture.View{vwSafety, vwHwSw},
		Concepts:    []*capture.Concept{cptRiskCtrl, cptSwItem},
	}).Stage(capStage)

	cnDose.Outputs = []*capture.Deliverable{dlRMF}
	cnHaz.Outputs = []*capture.Deliverable{dlRMF, dlSAS}
	cnPart.Outputs = []*capture.Deliverable{dlSAS}

	rqHazardTrace := (&capture.Requirement{
		Name:     "100% ISO 14971 Risk-Control to IEC 62304 Class C Item Traceability",
		Concerns: []*capture.Concern{cnHaz, cnPart},
		Views:    []*capture.View{vwSafety, vwHwSw},
		Concepts: []*capture.Concept{cptRiskCtrl, cptSwItem},
	}).Stage(capStage)

	ntMdr := (&capture.Note{
		Name:         "EU MDR Class IIb / FDA 510(k) Rule: Every risk control implemented in software inherits IEC 62304 Class C rigor unless mitigated by independent hardware.",
		Deliverables: []*capture.Deliverable{dlRMF, dlSAS},
	}).Stage(capStage)

	capRoot.RootStakeholders = []*capture.Stakeholder{stClin, stSafe, stFmw}
	capRoot.RootConcerns = []*capture.Concern{cnDose, cnHaz, cnPart}
	capRoot.RootConcepts = []*capture.Concept{cptProtocol, cptRiskCtrl, cptSwItem}
	capRoot.RootViews = []*capture.View{vwClin, vwSafety, vwHwSw}
	capRoot.RootDeliverables = []*capture.Deliverable{dlRMF, dlSAS}
	capRoot.RootRequirements = []*capture.Requirement{rqHazardTrace}
	capRoot.Notes = []*capture.Note{ntMdr}

	capDiag := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"Smart Infusion Pump Regulatory Needs & Viewpoints",
		true,
		capRoot.RootStakeholders,
		capRoot.RootConcerns,
		capRoot.RootViews,
		capRoot.RootDeliverables,
	)

	// 2. Book Stage: 3-Chapter Regulatory MMP Book
	bookRoot := (&book.Library{
		Name:                   "Medical Device DHF MMP Library",
		Description:            "Regulatory MBSE Modelling Management Plan for Smart Infusion Pump.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(bookStage)

	mmpBook := (&book.Book{
		Name:        "Smart Medical Infusion Pump Modelling Management Plan",
		Subtitle:    "IEC 62304 Class C, ISO 14971 & IEC 62366-1 MBSE Governance Dossier",
		Authors:     "Medical Systems & Regulatory Assurance Group",
		VersionInfo: "DHF Baseline 2.1",
		Introduction: "This **Regulatory Modelling Management Plan** governs the Model-Based Systems Engineering (MBSE) " +
			"artifacts entering the Design History File (DHF) of the Smart Peristaltic Infusion Pump.",
		IsChaptersNodeExpanded: true,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = []*book.Book{mmpBook}
	bookRoot.BooksWhoseNodeIsExpanded = []*book.Book{mmpBook}

	ch1 := (&book.Chapter{
		Name:                     "Clinical, Safety & Firmware Stakeholders",
		Summary:                  "Captures ICU clinical usability, ISO 14971 hazard mitigation, and Class C firmware concerns.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch1.SetOwningLibrary(bookRoot)

	p1Matrix := (&book.Paragraph{
		Name:         "Clinical & Regulatory Stakeholder Concerns",
		Style:        book.PARA_TABLE,
		MarkdownText: "Authoritative stakeholders and high-priority safety concerns governed across the DHF:",
	}).Stage(bookStage)
	p1Matrix.SetOwningLibrary(bookRoot)

	figPump := (&book.Image{
		Name:    "Infusion Pump Regulatory MBSE Landscape",
		Caption: "Figure 1.1 — Clinical, ISO 14971 Risk, and IEC 62304 Firmware concerns projected from dsm/capture.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figPump.SetOwningLibrary(bookRoot)
	bookRoot.Images = []*book.Image{figPump}

	ch1.Paragraphs = []*book.Paragraph{p1Matrix}
	ch1.Images = []*book.Image{figPump}

	ch2 := (&book.Chapter{
		Name:                     "Medical Device Viewpoints & Safety Ontology",
		Summary:                  "Defines clinical dosing, hazard control, and dual-MCU partitioning viewpoints.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch2.SetOwningLibrary(bookRoot)

	p2Views := (&book.Paragraph{
		Name:         "Mandated IEC 62304 / ISO 14971 Viewpoints & Concepts",
		Style:        book.PARA_NORMAL,
		MarkdownText: "All clinical workflows, risk controls, and Class C firmware partitions are modelled via:",
	}).Stage(bookStage)
	p2Views.SetOwningLibrary(bookRoot)
	ch2.Paragraphs = []*book.Paragraph{p2Views}

	ch3 := (&book.Chapter{
		Name:                     "Design History File Deliverables & Segregation Rules",
		Summary:                  "Specifies auditable RMF/SAS model deliverables and Class C classification rules.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch3.SetOwningLibrary(bookRoot)

	p3Deliv := (&book.Paragraph{
		Name:         "DHF Deliverables & Regulatory Compliance Rules",
		Style:        book.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Submission-ready regulatory deliverables and mandatory traceability requirements:",
	}).Stage(bookStage)
	p3Deliv.SetOwningLibrary(bookRoot)
	ch3.Paragraphs = []*book.Paragraph{p3Deliv}

	mmpBook.Chapters = []*book.Chapter{ch1, ch2, ch3}
	addBookStructureDiagram(bookStage, bookRoot, mmpBook, "Infusion Pump MMP Book Structure", mmpBook.Chapters, bookRoot.Images)

	// 3. MMP Correspondences Stage
	mmpRoot := (&mmp.Library{
		Name:                                 "Smart Infusion Pump MMP Correspondences",
		Description:                          "Weaves IEC 62304 / ISO 14971 Capture stakeholders, hazards, viewpoints, and DHF deliverables into the Regulatory MMP.",
		IsRootLibrary:                        true,
		Language:                             mmp.LANG_EN,
		IsExpanded:                           true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsDiagramsNodeExpanded:               true,
		NbPixPerCharacter:                    8.0,
	}).Stage(stage)

	c1 := (&mmp.ContentCorrespondence{
		Name:                "Clinical & Safety Stakeholders -> Ch 1",
		Role:                mmp.ROLE_SPECIFIES_TABLE,
		Rationale:           "Projects ICU clinical, ISO 14971 risk, and Class C firmware stakeholders and concerns into Chapter 1.",
		CaptureStakeholders: []*capture.Stakeholder{stClin, stSafe, stFmw},
		CaptureConcerns:     []*capture.Concern{cnDose, cnHaz, cnPart},
		TargetParagraphs:    []*book.Paragraph{p1Matrix},
	}).Stage(stage)
	c1.SetOwningLibrary(mmpRoot)

	c2 := (&mmp.ContentCorrespondence{
		Name:            "Medical Viewpoints & Ontology -> Ch 2",
		Role:            mmp.ROLE_DEFINES_VIEWPOINT,
		Rationale:       "Defines clinical workflow, hazard allocation, and dual-MCU partitioning viewpoints in Chapter 2.",
		CaptureViews:    []*capture.View{vwClin, vwSafety, vwHwSw},
		CaptureConcepts: []*capture.Concept{cptProtocol, cptRiskCtrl, cptSwItem},
		TargetParagraphs: []*book.Paragraph{p2Views},
		TargetChapters:  []*book.Chapter{ch2},
	}).Stage(stage)
	c2.SetOwningLibrary(mmpRoot)

	c3 := (&mmp.ContentCorrespondence{
		Name:                "DHF Deliverables & EU MDR Rule -> Ch 3",
		Role:                mmp.ROLE_ADDRESSES,
		Rationale:           "Weaves RMF/SAS deliverables, 100% hazard traceability rule, and Class C classification note into Chapter 3.",
		CaptureDeliverables: []*capture.Deliverable{dlRMF, dlSAS},
		CaptureRequirements: []*capture.Requirement{rqHazardTrace},
		CaptureNotes:        []*capture.Note{ntMdr},
		TargetParagraphs:    []*book.Paragraph{p3Deliv},
		TargetChapters:      []*book.Chapter{ch3},
	}).Stage(stage)
	c3.SetOwningLibrary(mmpRoot)

	dc1 := (&mmp.DiagramCorrespondence{
		Name:            "Regulatory Needs Diagram -> Figure 1.1",
		CaptionOverride: "Smart Infusion Pump IEC 62304 / ISO 14971 Needs & Deliverables Map.",
		CaptureDiagrams: []*capture.Diagram{capDiag},
		TargetImages:    []*book.Image{figPump},
	}).Stage(stage)
	dc1.SetOwningLibrary(mmpRoot)

	mmpRoot.ContentCorrespondences = []*mmp.ContentCorrespondence{c1, c2, c3}
	mmpRoot.DiagramCorrespondences = []*mmp.DiagramCorrespondence{dc1}

	addMmpCorrespondenceDiagram(
		stage,
		mmpRoot,
		"Infusion Pump Regulatory MMP Correspondence View",
		mmpRoot.ContentCorrespondences,
		mmpRoot.DiagramCorrespondences,
		16,
	)
}

// =============================================================================
// Example 4 (Complex 2): EUROCONTROL / SESAR Trajectory-Based Operations (TBO) & SWIM MMP
// =============================================================================

func populateSesarTboSwimMMP(stage *mmp.Stage) {
	capStage := stage.CaptureStage
	bookStage := stage.BookStage

	// 1. Capture Stage: Multi-Stakeholder European ATM / SESAR TBO & SWIM Needs
	capRoot := (&capture.Library{
		Name:              "EUROCONTROL / SESAR TBO & SWIM Needs Capture",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(capStage)

	stAnsp := (&capture.Stakeholder{
		Name:        "En-Route & TMA ANSP Operations",
		IDAirbus:    "SH-ANSP",
		Description: "Air Navigation Service Providers operating FDPS, CWP, and cross-border IOP trajectory synchronization.",
	}).Stage(capStage)
	stAirline := (&capture.Stakeholder{
		Name:        "Airline Flight Operations Center (FOC)",
		IDAirbus:    "SH-FOC",
		Description: "Airspace users filing FF-ICE/R1 4D Reference Business Trajectories (RBT) and negotiating CDM constraints.",
	}).Stage(capStage)
	stAmc := (&capture.Stakeholder{
		Name:        "Civil-Military Airspace Management Cell (AMC)",
		IDAirbus:    "SH-AMC",
		Description: "National civil-military cell coordinating dynamic ARES reservations and Mission Trajectories via LARA/SWIM.",
	}).Stage(capStage)
	stNm := (&capture.Stakeholder{
		Name:        "EUROCONTROL Network Manager (NM)",
		IDAirbus:    "SH-NM",
		Description: "Pan-European ATFCM, dynamic CDR availability, eAUP/eUUP validation, and network trajectory consistency.",
	}).Stage(capStage)
	stEasa := (&capture.Stakeholder{
		Name:        "EASA ATM/ANS Oversight Authority",
		IDAirbus:    "SH-EASA",
		Description: "Certifies SWIM services and ATM functional changes under EU Reg 2017/373 and ED-153 SWAL assurance.",
	}).Stage(capStage)

	cn4dt := (&capture.Concern{
		Name:        "4D Trajectory Consistency (ADS-C EPP, FOC & Ground FDPS)",
		IDAirbus:    "CN-4DT",
		Priority:    capture.High,
		Description: "Eliminate trajectory discrepancies between airborne FMS Extended Projected Profile, NM, and downstream ANSPs.",
	}).Stage(capStage)
	cnSwim := (&capture.Concern{
		Name:        "SWIM Yellow/Blue Profile Semantic Interoperability",
		IDAirbus:    "CN-SWIM",
		Priority:    capture.High,
		Description: "Guarantee loss-free exchange of AIXM 5.1, FIXM 4.3, and IWXXM payloads across AMQP 1.0 / mTLS brokers.",
	}).Stage(capStage)
	cnAfua := (&capture.Concern{
		Name:        "Dynamic AFUA Civil-Military Airspace Sharing",
		IDAirbus:    "CN-AFUA",
		Priority:    capture.High,
		Description: "Propagate D-0 real-time ARES tactical activations and early releases within 30 seconds across Europe.",
	}).Stage(capStage)
	cnSafety := (&capture.Concern{
		Name:        "EU 2017/373 Safety Case & SWIM PKI Cybersecurity",
		IDAirbus:    "CN-SAFE",
		Priority:    capture.High,
		Description: "Substantiate functional hazard assessments (FHA/PSSA) and mutual-TLS message integrity across trust domains.",
	}).Stage(capStage)
	cnDcb := (&capture.Concern{
		Name:        "Network Demand-Capacity Balancing (DCB) Predictability",
		IDAirbus:    "CN-DCB",
		Priority:    capture.Medium,
		Description: "Stabilize sector occupancy counts using shared FF-ICE pre-departure and airborne 4D constraints.",
	}).Stage(capStage)

	stAnsp.Concerns = []*capture.Concern{cn4dt, cnSwim}
	stAirline.Concerns = []*capture.Concern{cn4dt, cnDcb}
	stAmc.Concerns = []*capture.Concern{cnAfua, cnSwim}
	stNm.Concerns = []*capture.Concern{cnAfua, cnDcb}
	stEasa.Concerns = []*capture.Concern{cnSafety}

	tlProc := (&capture.Tool{Name: "Gong Process EATMA NOV Workflow Suite"}).Stage(capStage)
	tlStruct := (&capture.Tool{Name: "Gong Structure & SWIM Protocol Modeller"}).Stage(capStage)
	tlArchi := (&capture.Tool{Name: "Gong Archi Multi-DSM Allocation Workbench"}).Stage(capStage)
	tlCap := (&capture.Tool{Name: "Gong Capture & MMP Regulatory Publisher"}).Stage(capStage)

	cptFixm := (&capture.Concept{Name: "FIXM 4.3 Reference & Agreed 4D Trajectory", Tools: []*capture.Tool{tlProc, tlStruct}}).Stage(capStage)
	cptAixm := (&capture.Concept{Name: "AIXM 5.1 Airspace Reservation (ARES / eAUP / eUUP)", Tools: []*capture.Tool{tlStruct}}).Stage(capStage)
	cptIwxxm := (&capture.Concept{Name: "IWXXM 4D Aeronautical Weather Hazard Cube", Tools: []*capture.Tool{tlStruct}}).Stage(capStage)
	cptSwimSvc := (&capture.Concept{Name: "SWIM TI Yellow/Blue Profile Service Endpoint", Tools: []*capture.Tool{tlStruct, tlArchi}}).Stage(capStage)
	cptSafetyArg := (&capture.Concept{Name: "EU 2017/373 Functional Hazard & SWAL Assurance Goal", Tools: []*capture.Tool{tlCap}}).Stage(capStage)

	vwNov := (&capture.View{
		Name:        "EATMA Operational Process Viewpoint (NOV)",
		Description: "Captures multi-actor CDM scenarios across FOC, NM, AMC, and Executive/Planner Controllers.",
		Concepts:    []*capture.Concept{cptFixm, cptAixm},
	}).Stage(capStage)
	vwNsv := (&capture.View{
		Name:        "SWIM Service & Protocol Viewpoint (NSV)",
		Description: "Specifies SWIM Yellow/Blue service interfaces, AMQP 1.0 topics, QoS latencies, and PKI mutual-TLS profiles.",
		Concepts:    []*capture.Concept{cptSwimSvc},
	}).Stage(capStage)
	vwNiv := (&capture.View{
		Name:        "AIRM Information Exchange Viewpoint (NIV)",
		Description: "Maps operational ATM information items onto AIRM-compliant AIXM 5.1, FIXM 4.3, and IWXXM schemas.",
		Concepts:    []*capture.Concept{cptFixm, cptAixm, cptIwxxm},
	}).Stage(capStage)
	vwAssurance := (&capture.View{
		Name:        "ATM Safety & Cybersecurity Assurance Viewpoint",
		Description: "Traces operational hazards and threat vectors to architectural partitioning and ED-153 SWAL budgets.",
		Concepts:    []*capture.Concept{cptSwimSvc, cptSafetyArg},
	}).Stage(capStage)

	dlOsed := (&capture.Deliverable{
		Name:        "SESAR TBO Operational Service & Environment Definition (OSED)",
		Description: "Authoritative operational scenarios, CDM roles, and trajectory performance requirements (SPR-INTEROP).",
		Views:       []*capture.View{vwNov, vwNiv},
		Concepts:    []*capture.Concept{cptFixm, cptAixm},
	}).Stage(capStage)
	dlSwimSpec := (&capture.Deliverable{
		Name:        "EUROCONTROL SWIM Service Description & AIRM Mapping Dossier",
		Description: "Machine-verifiable SWIM service contracts, AMQP bindings, and AIXM/FIXM/IWXXM data correspondences.",
		Views:       []*capture.View{vwNsv, vwNiv},
		Concepts:    []*capture.Concept{cptFixm, cptAixm, cptIwxxm, cptSwimSvc},
	}).Stage(capStage)
	dlIopModel := (&capture.Deliverable{
		Name:        "Multi-ANSP IOP & iNM System Allocation Architecture",
		Description: "Logical-to-physical allocation across FDPS clusters, LARA servers, iNM engine, and SWIM brokers.",
		Views:       []*capture.View{vwNov, vwNsv},
		Concepts:    []*capture.Concept{cptSwimSvc},
	}).Stage(capStage)
	dlSafetyCase := (&capture.Deliverable{
		Name:        "EU 2017/373 Functional System Safety & Cyber Argument",
		Description: "Regulatory notification dossier for EASA and National Supervisory Authorities (NSAs).",
		Views:       []*capture.View{vwAssurance, vwNsv},
		Concepts:    []*capture.Concept{cptSafetyArg, cptSwimSvc},
	}).Stage(capStage)

	cn4dt.Outputs = []*capture.Deliverable{dlOsed, dlIopModel}
	cnSwim.Outputs = []*capture.Deliverable{dlSwimSpec}
	cnAfua.Outputs = []*capture.Deliverable{dlOsed, dlSwimSpec}
	cnSafety.Outputs = []*capture.Deliverable{dlSafetyCase}
	cnDcb.Outputs = []*capture.Deliverable{dlOsed}

	rqAirm := (&capture.Requirement{
		Name:     "Mandatory AIRM Semantic Alignment (AIXM 5.1 / FIXM 4.3 / IWXXM)",
		Concerns: []*capture.Concern{cn4dt, cnSwim, cnAfua},
		Views:    []*capture.View{vwNiv, vwNsv},
		Concepts: []*capture.Concept{cptFixm, cptAixm, cptIwxxm},
	}).Stage(capStage)
	rqAlloc := (&capture.Requirement{
		Name:     "Explicit NOV-to-NSV Process-Structure Allocation in Gong Archi",
		Concerns: []*capture.Concern{cn4dt, cnDcb},
		Views:    []*capture.View{vwNov, vwNsv},
		Concepts: []*capture.Concept{cptFixm, cptSwimSvc},
	}).Stage(capStage)
	rq373 := (&capture.Requirement{
		Name:     "Auditable FHA-to-SWIM-Service Traceability for EASA / NSA Review",
		Concerns: []*capture.Concern{cnSafety},
		Views:    []*capture.View{vwAssurance},
		Concepts: []*capture.Concept{cptSafetyArg},
	}).Stage(capStage)

	ntEatma := (&capture.Note{
		Name:         "EATMA / CP1 Compliance Mandate: All Common Project One (EU 2021/116) AF5 SWIM and AF6 Initial TBO models must conform to the European ATM Master Plan viewpoints.",
		Deliverables: []*capture.Deliverable{dlOsed, dlSwimSpec, dlSafetyCase},
	}).Stage(capStage)

	capRoot.RootStakeholders = []*capture.Stakeholder{stAnsp, stAirline, stAmc, stNm, stEasa}
	capRoot.RootConcerns = []*capture.Concern{cn4dt, cnSwim, cnAfua, cnSafety, cnDcb}
	capRoot.RootConcepts = []*capture.Concept{cptFixm, cptAixm, cptIwxxm, cptSwimSvc, cptSafetyArg}
	capRoot.RootViews = []*capture.View{vwNov, vwNsv, vwNiv, vwAssurance}
	capRoot.RootDeliverables = []*capture.Deliverable{dlOsed, dlSwimSpec, dlIopModel, dlSafetyCase}
	capRoot.RootRequirements = []*capture.Requirement{rqAirm, rqAlloc, rq373}
	capRoot.Notes = []*capture.Note{ntEatma}

	capDiag1 := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"SESAR TBO Multi-Stakeholder & Strategic Concern Landscape",
		true,
		capRoot.RootStakeholders,
		capRoot.RootConcerns,
		nil,
		[]*capture.Deliverable{dlOsed, dlSafetyCase},
	)
	capDiag2 := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"EATMA Viewpoints, AIRM Concepts & SWIM Deliverables",
		false,
		[]*capture.Stakeholder{stAnsp, stAmc, stNm},
		[]*capture.Concern{cn4dt, cnSwim, cnAfua},
		capRoot.RootViews,
		capRoot.RootDeliverables,
	)

	// 2. Book Stage: 4-Chapter SESAR MMP Publication
	bookRoot := (&book.Library{
		Name:                   "SESAR Joint Undertaking MMP Library",
		Description:            "Multi-stakeholder European ATM Modelling Management Plan.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(bookStage)

	mmpBook := (&book.Book{
		Name:        "SESAR Trajectory-Based Operations & SWIM Modelling Management Plan",
		Subtitle:    "EATMA / ISO 42010 Governance across ANSPs, Airlines, Military AMCs, Network Manager & EASA",
		Authors:     "European ATM Architecture & SWIM Governance Board",
		VersionInfo: "CP1 Baseline 3.0",
		Introduction: "This **SESAR Modelling Management Plan (MMP)** governs the collaborative Model-Based Systems Engineering " +
			"(MBSE) framework supporting **4D Trajectory-Based Operations (TBO)**, **AFUA Civil-Military coordination**, and **SWIM** deployment.",
		IsChaptersNodeExpanded: true,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = []*book.Book{mmpBook}
	bookRoot.BooksWhoseNodeIsExpanded = []*book.Book{mmpBook}

	ch1 := (&book.Chapter{
		Name:                     "European ATM Stakeholders & Strategic TBO Concerns",
		Summary:                  "Aligns ANSPs, Airline FOCs, Military AMCs, EUROCONTROL NM, and EASA around shared 4D trajectory concerns.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch1.SetOwningLibrary(bookRoot)

	p1Stake := (&book.Paragraph{
		Name:         "European ATM Stakeholder & Concern Matrix",
		Style:        book.PARA_TABLE,
		MarkdownText: "The multi-stakeholder governance perimeter and strategic TBO/SWIM concerns are projected live below:",
	}).Stage(bookStage)
	p1Stake.SetOwningLibrary(bookRoot)

	figStake := (&book.Image{
		Name:    "SESAR Stakeholder & Concern Landscape Figure",
		Caption: "Figure 1.1 — European ATM Stakeholders and Strategic TBO/SWIM Concerns.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figStake.SetOwningLibrary(bookRoot)

	ch1.Paragraphs = []*book.Paragraph{p1Stake}
	ch1.Images = []*book.Image{figStake}

	ch2 := (&book.Chapter{
		Name:                     "EATMA Architecture Viewpoints (NOV, NSV, NIV & Assurance)",
		Summary:                  "Mandates operational, service, AIRM information, and EU 2017/373 safety viewpoints.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch2.SetOwningLibrary(bookRoot)

	p2Views := (&book.Paragraph{
		Name:         "Mandated EATMA / ISO 42010 Viewpoints",
		Style:        book.PARA_NORMAL,
		MarkdownText: "Every SESAR Deployment Programme (SDP) family shall instantiate the following viewpoints:",
	}).Stage(bookStage)
	p2Views.SetOwningLibrary(bookRoot)
	ch2.Paragraphs = []*book.Paragraph{p2Views}

	ch3 := (&book.Chapter{
		Name:                     "AIRM Semantic Ontology (FIXM 4.3, AIXM 5.1, IWXXM)",
		Summary:                  "Standardizes the semantic domain concepts and Gong DSM toolchain bindings.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch3.SetOwningLibrary(bookRoot)

	p3Onto := (&book.Paragraph{
		Name:         "AIRM Information Concepts & Supporting DSM Toolchain",
		Style:        book.PARA_TABLE,
		MarkdownText: "Canonical ATM Information Reference Model (AIRM) ontology concepts and supporting modelling tools:",
	}).Stage(bookStage)
	p3Onto.SetOwningLibrary(bookRoot)

	figViews := (&book.Image{
		Name:    "EATMA Viewpoints & SWIM Deliverables Map",
		Caption: "Figure 3.1 — Traceability from TBO/SWIM Concerns through EATMA Viewpoints to CP1 Deliverables.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figViews.SetOwningLibrary(bookRoot)

	ch3.Paragraphs = []*book.Paragraph{p3Onto}
	ch3.Images = []*book.Image{figViews}

	ch4 := (&book.Chapter{
		Name:                     "CP1 Deliverables, OSED/IOP Gates & EASA Oversight Rules",
		Summary:                  "Defines OSED, SWIM Service Description, IOP Allocation, and EU 2017/373 Safety Case deliverables.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch4.SetOwningLibrary(bookRoot)

	p4Deliv := (&book.Paragraph{
		Name:         "Authoritative Deliverables & CP1 Verification Requirements",
		Style:        book.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Mandatory SESAR / EUROCONTROL deliverables and methodological compliance rules:",
	}).Stage(bookStage)
	p4Deliv.SetOwningLibrary(bookRoot)
	ch4.Paragraphs = []*book.Paragraph{p4Deliv}

	bookRoot.Images = []*book.Image{figStake, figViews}
	mmpBook.Chapters = []*book.Chapter{ch1, ch2, ch3, ch4}
	addBookStructureDiagram(bookStage, bookRoot, mmpBook, "SESAR TBO & SWIM MMP Book Structure", mmpBook.Chapters, bookRoot.Images)

	// 3. MMP Correspondences Stage
	mmpRoot := (&mmp.Library{
		Name:                                 "SESAR TBO & SWIM MMP Correspondences",
		Description:                          "Weaves European ATM stakeholders, EATMA viewpoints, AIRM ontology, and CP1 deliverables into the SESAR MMP publication.",
		IsRootLibrary:                        true,
		Language:                             mmp.LANG_EN,
		IsExpanded:                           true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsDiagramsNodeExpanded:               true,
		NbPixPerCharacter:                    8.0,
	}).Stage(stage)

	c1 := (&mmp.ContentCorrespondence{
		Name:                "ATM Stakeholders & TBO Concerns -> Ch 1",
		Role:                mmp.ROLE_SPECIFIES_TABLE,
		Rationale:           "Projects ANSP, Airline FOC, AMC, EUROCONTROL NM, and EASA stakeholders and TBO/SWIM concerns into Chapter 1.",
		CaptureStakeholders: capRoot.RootStakeholders,
		CaptureConcerns:     capRoot.RootConcerns,
		TargetParagraphs:    []*book.Paragraph{p1Stake},
	}).Stage(stage)
	c1.SetOwningLibrary(mmpRoot)

	c2 := (&mmp.ContentCorrespondence{
		Name:             "EATMA Viewpoints (NOV/NSV/NIV) -> Ch 2",
		Role:             mmp.ROLE_DEFINES_VIEWPOINT,
		Rationale:        "Specifies EATMA operational, SWIM service, AIRM information, and safety viewpoints in Chapter 2.",
		CaptureViews:     capRoot.RootViews,
		TargetParagraphs: []*book.Paragraph{p2Views},
		TargetChapters:   []*book.Chapter{ch2},
	}).Stage(stage)
	c2.SetOwningLibrary(mmpRoot)

	c3 := (&mmp.ContentCorrespondence{
		Name:             "AIRM Ontology Concepts (FIXM/AIXM/IWXXM) -> Ch 3",
		Role:             mmp.ROLE_SPECIFIES_TABLE,
		Rationale:        "Projects FIXM 4.3, AIXM 5.1, IWXXM, SWIM endpoint, and EU 2017/373 safety concepts into Chapter 3.",
		CaptureConcepts:  capRoot.RootConcepts,
		TargetParagraphs: []*book.Paragraph{p3Onto},
		TargetChapters:   []*book.Chapter{ch3},
	}).Stage(stage)
	c3.SetOwningLibrary(mmpRoot)

	c4 := (&mmp.ContentCorrespondence{
		Name:                "OSED, SWIM & Safety Case Deliverables -> Ch 4",
		Role:                mmp.ROLE_ADDRESSES,
		Rationale:           "Weaves CP1 deliverables, AIRM/EASA verification requirements, and EU 2021/116 mandate note into Chapter 4.",
		CaptureDeliverables: capRoot.RootDeliverables,
		CaptureRequirements: capRoot.RootRequirements,
		CaptureNotes:        capRoot.Notes,
		TargetParagraphs:    []*book.Paragraph{p4Deliv},
		TargetChapters:      []*book.Chapter{ch4},
	}).Stage(stage)
	c4.SetOwningLibrary(mmpRoot)

	dc1 := (&mmp.DiagramCorrespondence{
		Name:            "SESAR Stakeholder Landscape -> Figure 1.1",
		CaptionOverride: "Multi-Stakeholder European ATM & TBO Strategic Concerns.",
		CaptureDiagrams: []*capture.Diagram{capDiag1},
		TargetImages:    []*book.Image{figStake},
	}).Stage(stage)
	dc1.SetOwningLibrary(mmpRoot)

	dc2 := (&mmp.DiagramCorrespondence{
		Name:            "EATMA Viewpoints & Deliverables -> Figure 3.1",
		CaptionOverride: "EATMA Viewpoints, AIRM Concepts & CP1 Deliverables Map.",
		CaptureDiagrams: []*capture.Diagram{capDiag2},
		TargetImages:    []*book.Image{figViews},
	}).Stage(stage)
	dc2.SetOwningLibrary(mmpRoot)

	mmpRoot.ContentCorrespondences = []*mmp.ContentCorrespondence{c1, c2, c3, c4}
	mmpRoot.DiagramCorrespondences = []*mmp.DiagramCorrespondence{dc1, dc2}

	addMmpCorrespondenceDiagram(
		stage,
		mmpRoot,
		"SESAR TBO & SWIM MMP Correspondence View",
		mmpRoot.ContentCorrespondences,
		mmpRoot.DiagramCorrespondences,
		26,
	)
}

// =============================================================================
// Example 5 (Complex 3): European Rail Traffic Management System (ERTMS/ETCS Level 3) MMP
// =============================================================================

func populateErtmsRailSignallingMMP(stage *mmp.Stage) {
	capStage := stage.CaptureStage
	bookStage := stage.BookStage

	// 1. Capture Stage: ERTMS/ETCS Level 3 Moving-Block & CENELEC EN 50126/50128/50129 Needs
	capRoot := (&capture.Library{
		Name:              "ERTMS / ETCS Level 3 Moving-Block Needs Capture",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(capStage)

	stIm := (&capture.Stakeholder{
		Name:        "Rail Infrastructure Manager (Trackside RBC & IXL)",
		IDAirbus:    "SH-IM",
		Description: "Operates Radio Block Centres (RBC), electronic interlockings (IXL), Eurobalises, and FRMCS trackside radio.",
	}).Stage(capStage)
	stRu := (&capture.Stakeholder{
		Name:        "Railway Undertaking (High-Speed Train Ops)",
		IDAirbus:    "SH-RU",
		Description: "Operates rolling stock equipped with Vital On-Board European Vital Computer (EVC), DMI, and TIMS train integrity.",
	}).Stage(capStage)
	stNobo := (&capture.Stakeholder{
		Name:        "Notified Body (NoBo) & CENELEC ISA",
		IDAirbus:    "SH-NOBO",
		Description: "Assesses CCS TSI interoperability compliance and EN 50126/50128/50129 SIL-4 Safety Case evidence.",
	}).Stage(capStage)
	stSup := (&capture.Stakeholder{
		Name:        "Signalling & On-Board SIL-4 Supplier",
		IDAirbus:    "SH-SUP",
		Description: "Designs 2-out-of-3 (2oo3) vital RBC/EVC hardware platforms and UNISIG SUBSET-026 braking-curve software.",
	}).Stage(capStage)

	cnMb := (&capture.Concern{
		Name:        "Moving-Block Safe Rear-End & Braking Curve Integrity (SIL-4)",
		IDAirbus:    "CN-MB",
		Priority:    capture.High,
		Description: "Prevent collision under moving-block headway via continuous TIMS train-integrity reporting and EBD/SBD supervision.",
	}).Stage(capStage)
	cnTsi := (&capture.Concern{
		Name:        "Cross-Border CCS TSI & UNISIG SUBSET-026 Interoperability",
		IDAirbus:    "CN-TSI",
		Priority:    capture.High,
		Description: "Guarantee seamless RBC-to-RBC border handover across national rail networks without driver intervention.",
	}).Stage(capStage)
	cnFrmcs := (&capture.Concern{
		Name:        "GSM-R to FRMCS 5G Radio Bearer Continuity & Euroradio QoS",
		IDAirbus:    "CN-FRMCS",
		Priority:    capture.High,
		Description: "Bound end-to-end Movement Authority (MA) latency and Euroradio MAC cryptographic authenticity during cell handovers.",
	}).Stage(capStage)
	cnSil4 := (&capture.Concern{
		Name:        "CENELEC EN 50126 / 50128 / 50129 Hazard Log Traceability",
		IDAirbus:    "CN-SIL4",
		Priority:    capture.High,
		Description: "Maintain unbroken traceability from Tolerable Hazard Rates (THR <= 10^-9 /h) to vital 2oo3 software/hardware items.",
	}).Stage(capStage)

	stIm.Concerns = []*capture.Concern{cnMb, cnFrmcs}
	stRu.Concerns = []*capture.Concern{cnMb, cnTsi}
	stNobo.Concerns = []*capture.Concern{cnTsi, cnSil4}
	stSup.Concerns = []*capture.Concern{cnFrmcs, cnSil4}

	tlProc := (&capture.Tool{Name: "Gong Process Operational Headway & Handover DSM"}).Stage(capStage)
	tlStruct := (&capture.Tool{Name: "Gong Structure Trackside/On-Board Hardware DSM"}).Stage(capStage)
	tlArchi := (&capture.Tool{Name: "Gong Archi Vital 2oo3 Allocation DSM"}).Stage(capStage)
	tlMmp := (&capture.Tool{Name: "Gong Capture & MMP CENELEC Safety Publisher"}).Stage(capStage)

	cptMa := (&capture.Concept{Name: "ETCS Level 3 Movement Authority (MA) & Braking Curve", Tools: []*capture.Tool{tlProc}}).Stage(capStage)
	cptSubset := (&capture.Concept{Name: "UNISIG SUBSET-026 Packet & Euroradio Safety Layer", Tools: []*capture.Tool{tlStruct}}).Stage(capStage)
	cpt2oo3 := (&capture.Concept{Name: "Vital 2oo3 Computer Partition (EVC / RBC / TIMS)", Tools: []*capture.Tool{tlStruct, tlArchi}}).Stage(capStage)
	cptHazard := (&capture.Concept{Name: "CENELEC SIL-4 Hazard & Safety-Related Application Condition (SRAC)", Tools: []*capture.Tool{tlMmp}}).Stage(capStage)

	vwOps := (&capture.View{
		Name:        "Rail Corridor Operational Headway & RBC Handover Viewpoint",
		Description: "Models high-density moving-block train separation, degraded adhesion braking, and cross-border RBC transitions.",
		Concepts:    []*capture.Concept{cptMa},
	}).Stage(capStage)
	vwUnisig := (&capture.View{
		Name:        "UNISIG SUBSET-026 Functional & Protocol Viewpoint",
		Description: "Specifies Packet 15 Level 2/3 Movement Authorities, Packet 42 session management, and FRMCS/Euroradio framing.",
		Concepts:    []*capture.Concept{cptMa, cptSubset},
	}).Stage(capStage)
	vwVital := (&capture.View{
		Name:        "Vital 2oo3 Trackside & On-Board Physical Allocation Viewpoint",
		Description: "Allocates supervision functions across On-Board EVC, Odometry radar/doppler, TIMS, FRMCS cab radio, and Trackside RBC.",
		Concepts:    []*capture.Concept{cptSubset, cpt2oo3},
	}).Stage(capStage)
	vwSafety := (&capture.View{
		Name:        "CENELEC EN 50129 Safety Case & SRAC Viewpoint",
		Description: "Links core railway hazards (overspeed, roll-away, split-train) to SIL-4 architectural barriers and SRAC constraints.",
		Concepts:    []*capture.Concept{cpt2oo3, cptHazard},
	}).Stage(capStage)

	dlSysSpec := (&capture.Deliverable{
		Name:        "ETCS Level 3 Moving-Block Operational & UNISIG Specification",
		Description: "Authoritative corridor operational scenarios and SUBSET-026 message exchange models.",
		Views:       []*capture.View{vwOps, vwUnisig},
		Concepts:    []*capture.Concept{cptMa, cptSubset},
	}).Stage(capStage)
	dlVitalArchi := (&capture.Deliverable{
		Name:        "RBC / EVC / FRMCS Vital 2oo3 Physical Allocation Dossier",
		Description: "Complete functional-to-hardware allocation across trackside and on-board vital platforms.",
		Views:       []*capture.View{vwUnisig, vwVital},
		Concepts:    []*capture.Concept{cptSubset, cpt2oo3},
	}).Stage(capStage)
	dlSafetyCase := (&capture.Deliverable{
		Name:        "EN 50129 Generic & Specific Application Safety Case (GASC / SASC)",
		Description: "Formal Safety Case, Hazard Log export, and Exported SRAC catalogue for NoBo and ISA sign-off.",
		Views:       []*capture.View{vwVital, vwSafety},
		Concepts:    []*capture.Concept{cpt2oo3, cptHazard},
	}).Stage(capStage)

	cnMb.Outputs = []*capture.Deliverable{dlSysSpec, dlSafetyCase}
	cnTsi.Outputs = []*capture.Deliverable{dlSysSpec}
	cnFrmcs.Outputs = []*capture.Deliverable{dlVitalArchi}
	cnSil4.Outputs = []*capture.Deliverable{dlVitalArchi, dlSafetyCase}

	rqSubset := (&capture.Requirement{
		Name:     "Strict UNISIG SUBSET-026 Baseline 4 Packet Schema Conformance",
		Concerns: []*capture.Concern{cnTsi, cnFrmcs},
		Views:    []*capture.View{vwUnisig},
		Concepts: []*capture.Concept{cptSubset},
	}).Stage(capStage)
	rq2oo3 := (&capture.Requirement{
		Name:     "Independent 2oo3 Voting & Dissimilar Odometry Allocation",
		Concerns: []*capture.Concern{cnMb, cnSil4},
		Views:    []*capture.View{vwVital, vwSafety},
		Concepts: []*capture.Concept{cpt2oo3},
	}).Stage(capStage)
	rqIsa := (&capture.Requirement{
		Name:     "Automated Hazard-to-SRAC Matrix Generation for ISA Audit",
		Concerns: []*capture.Concern{cnSil4},
		Views:    []*capture.View{vwSafety},
		Concepts: []*capture.Concept{cptHazard},
	}).Stage(capStage)

	ntEra := (&capture.Note{
		Name:         "ERA CCS TSI & EN 50128 Rule: SIL-4 software components require strict organizational independence between Designer, Verifier, and Independent Safety Assessor (ISA).",
		Deliverables: []*capture.Deliverable{dlSysSpec, dlSafetyCase},
	}).Stage(capStage)

	capRoot.RootStakeholders = []*capture.Stakeholder{stIm, stRu, stNobo, stSup}
	capRoot.RootConcerns = []*capture.Concern{cnMb, cnTsi, cnFrmcs, cnSil4}
	capRoot.RootConcepts = []*capture.Concept{cptMa, cptSubset, cpt2oo3, cptHazard}
	capRoot.RootViews = []*capture.View{vwOps, vwUnisig, vwVital, vwSafety}
	capRoot.RootDeliverables = []*capture.Deliverable{dlSysSpec, dlVitalArchi, dlSafetyCase}
	capRoot.RootRequirements = []*capture.Requirement{rqSubset, rq2oo3, rqIsa}
	capRoot.Notes = []*capture.Note{ntEra}

	capDiag1 := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"ERTMS Level 3 Stakeholders & SIL-4 Safety Concerns",
		true,
		capRoot.RootStakeholders,
		capRoot.RootConcerns,
		nil,
		[]*capture.Deliverable{dlSysSpec, dlSafetyCase},
	)
	capDiag2 := addCaptureOverviewDiagram(
		capStage,
		capRoot,
		"UNISIG & CENELEC Viewpoints, Vital Concepts & NoBo Deliverables",
		false,
		[]*capture.Stakeholder{stIm, stRu, stNobo},
		[]*capture.Concern{cnMb, cnTsi, cnSil4},
		capRoot.RootViews,
		capRoot.RootDeliverables,
	)

	// 2. Book Stage: 4-Chapter ERTMS CENELEC MMP Book
	bookRoot := (&book.Library{
		Name:                   "ERTMS / CENELEC MMP Publication Library",
		Description:            "EN 50126 / EN 50128 / EN 50129 Systems Engineering & Safety Modelling Management Plan.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(bookStage)

	mmpBook := (&book.Book{
		Name:        "ERTMS / ETCS Level 3 Moving-Block Modelling Management Plan",
		Subtitle:    "CENELEC EN 50126 / 50128 / 50129 SIL-4 & ERA CCS TSI MBSE Governance",
		Authors:     "European Rail Signalling Architecture & Safety Authority",
		VersionInfo: "TSI Baseline 4.0",
		Introduction: "This **Modelling Management Plan (MMP)** defines the authoritative MBSE framework governing " +
			"**ERTMS/ETCS Level 3 Moving-Block** signalling, **FRMCS 5G** bearer integration, and **CENELEC SIL-4 Safety Case** certification.",
		IsChaptersNodeExpanded: true,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = []*book.Book{mmpBook}
	bookRoot.BooksWhoseNodeIsExpanded = []*book.Book{mmpBook}

	ch1 := (&book.Chapter{
		Name:                     "Rail Stakeholders, CCS TSI Interoperability & SIL-4 Concerns",
		Summary:                  "Captures Infrastructure Manager, Train Operator, NoBo/ISA, and Signalling Supplier concerns.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch1.SetOwningLibrary(bookRoot)

	p1Stake := (&book.Paragraph{
		Name:         "ERTMS Stakeholders & High-Priority Safety Concerns",
		Style:        book.PARA_TABLE,
		MarkdownText: "Authoritative railway stakeholders and SIL-4 / CCS TSI concerns projected live from `dsm/capture`:",
	}).Stage(bookStage)
	p1Stake.SetOwningLibrary(bookRoot)

	figStake := (&book.Image{
		Name:    "ERTMS Level 3 Stakeholder & SIL-4 Concerns Figure",
		Caption: "Figure 1.1 — Rail Infrastructure, Operator, NoBo/ISA, and Supplier Safety Concerns.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figStake.SetOwningLibrary(bookRoot)

	ch1.Paragraphs = []*book.Paragraph{p1Stake}
	ch1.Images = []*book.Image{figStake}

	ch2 := (&book.Chapter{
		Name:                     "UNISIG & CENELEC Architecture Viewpoints",
		Summary:                  "Specifies operational headway, UNISIG SUBSET-026 functional, vital 2oo3 physical, and EN 50129 safety viewpoints.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch2.SetOwningLibrary(bookRoot)

	p2Views := (&book.Paragraph{
		Name:         "Mandated ERTMS & CENELEC Viewpoints",
		Style:        book.PARA_NORMAL,
		MarkdownText: "Every trackside RBC and on-board EVC subsystem model shall maintain coherence across:",
	}).Stage(bookStage)
	p2Views.SetOwningLibrary(bookRoot)
	ch2.Paragraphs = []*book.Paragraph{p2Views}

	ch3 := (&book.Chapter{
		Name:                     "Moving-Block, Euroradio & Vital 2oo3 Modelling Ontology",
		Summary:                  "Defines Movement Authorities, SUBSET-026 packets, 2oo3 computer partitions, and SRAC hazards.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch3.SetOwningLibrary(bookRoot)

	p3Onto := (&book.Paragraph{
		Name:         "ERTMS Domain Ontology & DSM Tooling Allocation",
		Style:        book.PARA_TABLE,
		MarkdownText: "Standardized UNISIG/CENELEC modelling concepts and qualified Gong DSM tools:",
	}).Stage(bookStage)
	p3Onto.SetOwningLibrary(bookRoot)

	figViews := (&book.Image{
		Name:    "UNISIG Viewpoints & NoBo Safety Case Deliverables Map",
		Caption: "Figure 3.1 — Traceability across UNISIG Viewpoints, Vital 2oo3 Concepts, and EN 50129 Deliverables.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figViews.SetOwningLibrary(bookRoot)

	ch3.Paragraphs = []*book.Paragraph{p3Onto}
	ch3.Images = []*book.Image{figViews}

	ch4 := (&book.Chapter{
		Name:                     "EN 50129 Safety Case Deliverables & ISA Independence Rules",
		Summary:                  "Governs GASC/SASC safety dossiers, vital allocation files, and CENELEC independence mandates.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch4.SetOwningLibrary(bookRoot)

	p4Deliv := (&book.Paragraph{
		Name:         "NoBo / ISA Certification Deliverables & Methodological Rules",
		Style:        book.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Formal CENELEC certification deliverables and mandatory verification requirements:",
	}).Stage(bookStage)
	p4Deliv.SetOwningLibrary(bookRoot)
	ch4.Paragraphs = []*book.Paragraph{p4Deliv}

	bookRoot.Images = []*book.Image{figStake, figViews}
	mmpBook.Chapters = []*book.Chapter{ch1, ch2, ch3, ch4}
	addBookStructureDiagram(bookStage, bookRoot, mmpBook, "ERTMS Level 3 MMP Book Structure", mmpBook.Chapters, bookRoot.Images)

	// 3. MMP Correspondences Stage
	mmpRoot := (&mmp.Library{
		Name:                                 "ERTMS Level 3 Moving-Block MMP Correspondences",
		Description:                          "Weaves ERTMS stakeholders, UNISIG/CENELEC viewpoints, vital 2oo3 concepts, and EN 50129 Safety Case deliverables into the ERTMS MMP Book.",
		IsRootLibrary:                        true,
		Language:                             mmp.LANG_EN,
		IsExpanded:                           true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsDiagramsNodeExpanded:               true,
		NbPixPerCharacter:                    8.0,
	}).Stage(stage)

	c1 := (&mmp.ContentCorrespondence{
		Name:                "Rail Stakeholders & SIL-4 Concerns -> Ch 1",
		Role:                mmp.ROLE_SPECIFIES_TABLE,
		Rationale:           "Projects IM, RU, NoBo/ISA, and Supplier stakeholders and moving-block safety concerns into Chapter 1.",
		CaptureStakeholders: capRoot.RootStakeholders,
		CaptureConcerns:     capRoot.RootConcerns,
		TargetParagraphs:    []*book.Paragraph{p1Stake},
	}).Stage(stage)
	c1.SetOwningLibrary(mmpRoot)

	c2 := (&mmp.ContentCorrespondence{
		Name:             "UNISIG & CENELEC Viewpoints -> Ch 2",
		Role:             mmp.ROLE_DEFINES_VIEWPOINT,
		Rationale:        "Defines operational headway, SUBSET-026 functional, vital 2oo3 physical, and EN 50129 safety viewpoints in Chapter 2.",
		CaptureViews:     capRoot.RootViews,
		TargetParagraphs: []*book.Paragraph{p2Views},
		TargetChapters:   []*book.Chapter{ch2},
	}).Stage(stage)
	c2.SetOwningLibrary(mmpRoot)

	c3 := (&mmp.ContentCorrespondence{
		Name:             "ETCS Level 3 & Vital 2oo3 Ontology -> Ch 3",
		Role:             mmp.ROLE_SPECIFIES_TABLE,
		Rationale:        "Projects Movement Authority, SUBSET-026 Packet, Vital 2oo3 Partition, and SRAC Hazard concepts into Chapter 3.",
		CaptureConcepts:  capRoot.RootConcepts,
		TargetParagraphs: []*book.Paragraph{p3Onto},
		TargetChapters:   []*book.Chapter{ch3},
	}).Stage(stage)
	c3.SetOwningLibrary(mmpRoot)

	c4 := (&mmp.ContentCorrespondence{
		Name:                "EN 50129 Safety Case Deliverables & Rules -> Ch 4",
		Role:                mmp.ROLE_ADDRESSES,
		Rationale:           "Weaves UNISIG/2oo3/Safety-Case deliverables, ISA audit rules, and EN 50128 independence note into Chapter 4.",
		CaptureDeliverables: capRoot.RootDeliverables,
		CaptureRequirements: capRoot.RootRequirements,
		CaptureNotes:        capRoot.Notes,
		TargetParagraphs:    []*book.Paragraph{p4Deliv},
		TargetChapters:      []*book.Chapter{ch4},
	}).Stage(stage)
	c4.SetOwningLibrary(mmpRoot)

	dc1 := (&mmp.DiagramCorrespondence{
		Name:            "ERTMS Stakeholders & Safety Concerns -> Figure 1.1",
		CaptionOverride: "ERTMS Level 3 Stakeholders & CENELEC SIL-4 Safety Concerns.",
		CaptureDiagrams: []*capture.Diagram{capDiag1},
		TargetImages:    []*book.Image{figStake},
	}).Stage(stage)
	dc1.SetOwningLibrary(mmpRoot)

	dc2 := (&mmp.DiagramCorrespondence{
		Name:            "UNISIG Viewpoints & NoBo Deliverables -> Figure 3.1",
		CaptionOverride: "UNISIG Viewpoints, Vital 2oo3 Concepts & EN 50129 Deliverables.",
		CaptureDiagrams: []*capture.Diagram{capDiag2},
		TargetImages:    []*book.Image{figViews},
	}).Stage(stage)
	dc2.SetOwningLibrary(mmpRoot)

	mmpRoot.ContentCorrespondences = []*mmp.ContentCorrespondence{c1, c2, c3, c4}
	mmpRoot.DiagramCorrespondences = []*mmp.DiagramCorrespondence{dc1, dc2}

	addMmpCorrespondenceDiagram(
		stage,
		mmpRoot,
		"ERTMS Level 3 MMP Correspondence View",
		mmpRoot.ContentCorrespondences,
		mmpRoot.DiagramCorrespondences,
		23,
	)
}

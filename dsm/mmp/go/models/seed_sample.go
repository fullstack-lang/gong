package models

import (
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
)

// SeedSampleMMP populates a complete, coherent Multi-DSM Modelling Management Plan (MMP)
// across stage.CaptureStage, stage.BookStage, and the composing MMP stage.
func SeedSampleMMP(stage *Stage) {
	capStage := stage.CaptureStage
	bookStage := stage.BookStage

	// --- 1. Capture Stage: Stakeholders, Concerns, Views, Concepts, Deliverables, Diagram ---
	capRoot := (&capture.Library{
		Name:              "Flight Control System Needs Capture",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(capStage)

	stChiefEng := (&capture.Stakeholder{
		Name:        "Chief Systems Architect",
		IDAirbus:    "SH-01",
		Description: "Accountable for overall MBSE governance, viewpoint coherence, and architectural baseline.",
	}).Stage(capStage)
	stSafety := (&capture.Stakeholder{
		Name:        "Airworthiness & Safety Authority",
		IDAirbus:    "SH-02",
		Description: "Ensures traceability from operational hazards to functional and physical allocation views.",
	}).Stage(capStage)

	cnConsistency := (&capture.Concern{
		Name:        "Cross-Viewpoint Semantic Consistency",
		IDAirbus:    "CN-01",
		Priority:    capture.High,
		Description: "Ensure functional flows, physical interfaces, and safety budgets remain synchronized.",
	}).Stage(capStage)
	cnCertif := (&capture.Concern{
		Name:        "Certification Evidence Traceability",
		IDAirbus:    "CN-02",
		Priority:    capture.High,
		Description: "Produce auditable verification matrices directly from authoritative architecture models.",
	}).Stage(capStage)

	stChiefEng.Concerns = append(stChiefEng.Concerns, cnConsistency)
	stSafety.Concerns = append(stSafety.Concerns, cnCertif)

	cptFunc := (&capture.Concept{Name: "Operational & Functional Activity"}).Stage(capStage)
	cptPhys := (&capture.Concept{Name: "Physical Subsystem & Interface"}).Stage(capStage)

	vwFunc := (&capture.View{
		Name:        "Functional Behaviour Viewpoint",
		Description: "Captures operational scenarios, functional chains, and exchanged data items.",
		Concepts:    []*capture.Concept{cptFunc},
	}).Stage(capStage)
	vwPhys := (&capture.View{
		Name:        "Physical Architecture Viewpoint",
		Description: "Captures hardware/software hosting, ports, protocols, and redundancy.",
		Concepts:    []*capture.Concept{cptPhys},
	}).Stage(capStage)

	dlMMP := (&capture.Deliverable{
		Name:        "Modelling Management Plan (MMP)",
		Description: "Reference governance plan defining stakeholders, viewpoints, concepts, and rules.",
		Views:       []*capture.View{vwFunc, vwPhys},
		Concepts:    []*capture.Concept{cptFunc, cptPhys},
	}).Stage(capStage)
	cnConsistency.Outputs = append(cnConsistency.Outputs, dlMMP)

	reqSingleSource := (&capture.Requirement{
		Name:     "Authoritative Single Source of Truth",
		Concerns: []*capture.Concern{cnConsistency, cnCertif},
		Views:    []*capture.View{vwFunc, vwPhys},
	}).Stage(capStage)

	capRoot.RootStakeholders = append(capRoot.RootStakeholders, stChiefEng, stSafety)
	capRoot.RootConcerns = append(capRoot.RootConcerns, cnConsistency, cnCertif)
	capRoot.RootConcepts = append(capRoot.RootConcepts, cptFunc, cptPhys)
	capRoot.RootViews = append(capRoot.RootViews, vwFunc, vwPhys)
	capRoot.RootDeliverables = append(capRoot.RootDeliverables, dlMMP)
	capRoot.RootRequirements = append(capRoot.RootRequirements, reqSingleSource)

	capDiag := (&capture.Diagram{
		Name:                       "Stakeholder Needs & Viewpoints Overview",
		IsChecked:                  true,
		IsEditable_:                true,
		IsShowPivotCorrespondences: true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            220,
		DefaultBoxHeigth:           70,
		Width:                      1050,
		Height:                     620,
	}).Stage(capStage)
	capRoot.Diagrams = append(capRoot.Diagrams, capDiag)

	shSt1 := (&capture.StakeholderShape{Name: stChiefEng.Name, Stakeholder: stChiefEng}).Stage(capStage)
	shSt1.SetReceiver(shSt1)
	shSt1.SetX(40)
	shSt1.SetY(50)
	shSt1.SetWidth(230)
	shSt1.SetHeight(72)

	shSt2 := (&capture.StakeholderShape{Name: stSafety.Name, Stakeholder: stSafety}).Stage(capStage)
	shSt2.SetReceiver(shSt2)
	shSt2.SetX(40)
	shSt2.SetY(170)
	shSt2.SetWidth(230)
	shSt2.SetHeight(72)

	shCn1 := (&capture.ConcernShape{Name: cnConsistency.Name, Concern: cnConsistency}).Stage(capStage)
	shCn1.SetReceiver(shCn1)
	shCn1.SetX(360)
	shCn1.SetY(50)
	shCn1.SetWidth(240)
	shCn1.SetHeight(72)

	shCn2 := (&capture.ConcernShape{Name: cnCertif.Name, Concern: cnCertif}).Stage(capStage)
	shCn2.SetReceiver(shCn2)
	shCn2.SetX(360)
	shCn2.SetY(170)
	shCn2.SetWidth(240)
	shCn2.SetHeight(72)

	shDl := (&capture.DeliverableShape{Name: dlMMP.Name, Deliverable: dlMMP}).Stage(capStage)
	shDl.SetReceiver(shDl)
	shDl.SetX(690)
	shDl.SetY(110)
	shDl.SetWidth(240)
	shDl.SetHeight(78)

	capDiag.Stakeholder_Shapes = append(capDiag.Stakeholder_Shapes, shSt1, shSt2)
	capDiag.Concern_Shapes = append(capDiag.Concern_Shapes, shCn1, shCn2)
	capDiag.Deliverable_Shapes = append(capDiag.Deliverable_Shapes, dlMMPShapeOr(shDl))

	// --- 2. Book Stage: Modelling Management Plan Book, Chapters, Paragraphs, Figure ---
	bookRoot := (&book.Library{
		Name:                   "MMP Publications Library",
		Description:            "Reusable Book DSM library hosting the Modelling Management Plan.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(bookStage)

	mmpBook := (&book.Book{
		Name:        "Flight Control Modelling Management Plan",
		Subtitle:    "ISO/IEC/IEEE 42010 Governance, Stakeholders, Viewpoints & Ontology",
		Authors:     "Systems Engineering Governance Office",
		VersionInfo: "Issue 1.0",
		Introduction: "This **Modelling Management Plan (MMP)** is authored in the reusable `dsm/book` DSM " +
			"and woven with stakeholder needs from `dsm/capture` via `dsm/mmp` correspondences.",
		IsChaptersNodeExpanded: true,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = append(bookRoot.Books, mmpBook)
	bookRoot.BooksWhoseNodeIsExpanded = append(bookRoot.BooksWhoseNodeIsExpanded, mmpBook)

	ch1 := (&book.Chapter{
		Name:                     "Stakeholders and Modelling Concerns",
		Summary:                  "Identifies programme stakeholders and the key concerns governed by this plan.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(bookStage)
	ch1.SetOwningLibrary(bookRoot)

	p1Intro := (&book.Paragraph{
		Name:  "Governance Context",
		Style: book.PARA_NORMAL,
		MarkdownText: "All modelling activities across functional and physical domains shall address " +
			"the stakeholder concerns tabulated below.",
	}).Stage(bookStage)
	p1Intro.SetOwningLibrary(bookRoot)

	p1Matrix := (&book.Paragraph{
		Name:         "Authoritative Stakeholders & Concerns Matrix",
		Style:        book.PARA_TABLE,
		MarkdownText: "The following stakeholder and concern specifications are projected live from `dsm/capture`:",
	}).Stage(bookStage)
	p1Matrix.SetOwningLibrary(bookRoot)

	figNeeds := (&book.Image{
		Name:    "Stakeholder Needs Architecture Figure",
		Caption: "Figure 1.1 — Live SVG diagram projected from dsm/capture.",
		Format:  book.IMAGE_SVG,
	}).Stage(bookStage)
	figNeeds.SetOwningLibrary(bookRoot)
	bookRoot.Images = append(bookRoot.Images, figNeeds)

	ch1.Paragraphs = append(ch1.Paragraphs, p1Intro, p1Matrix)
	ch1.Images = append(ch1.Images, figNeeds)

	ch2 := (&book.Chapter{
		Name:                     "Architecture Viewpoints, Concepts & Deliverables",
		Summary:                  "Specifies the mandated MBSE viewpoints, ontology concepts, and deliverables.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(bookStage)
	ch2.SetOwningLibrary(bookRoot)

	p2Views := (&book.Paragraph{
		Name:         "Mandated Viewpoints and Ontology",
		Style:        book.PARA_NORMAL,
		MarkdownText: "Each viewpoint frames one or more stakeholder concerns using the concepts below:",
	}).Stage(bookStage)
	p2Views.SetOwningLibrary(bookRoot)
	ch2.Paragraphs = append(ch2.Paragraphs, p2Views)

	mmpBook.Chapters = append(mmpBook.Chapters, ch1, ch2)

	bookDiag := (&book.DiagramBook{
		Name:                       "MMP Book Structure",
		IsChecked:                  true,
		IsEditable_:                true,
		IsShowPrefix:               true,
		IsShowPivotCorrespondences: true,
		Width:                      1240,
		Height:                     820,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           76,
	}).Stage(bookStage)
	bookRoot.Diagrams = append(bookRoot.Diagrams, bookDiag)

	bShape := (&book.BookShape{Name: mmpBook.Name + "-" + bookDiag.Name, Book: mmpBook}).Stage(bookStage)
	bShape.SetReceiver(bShape)
	bShape.SetX(440)
	bShape.SetY(36)
	bShape.SetWidth(310)
	bShape.SetHeight(78)

	ch1Shape := (&book.ChapterShape{Name: ch1.Name + "-" + bookDiag.Name, Chapter: ch1}).Stage(bookStage)
	ch1Shape.SetReceiver(ch1Shape)
	ch1Shape.SetX(180)
	ch1Shape.SetY(170)
	ch1Shape.SetWidth(270)
	ch1Shape.SetHeight(78)

	ch2Shape := (&book.ChapterShape{Name: ch2.Name + "-" + bookDiag.Name, Chapter: ch2}).Stage(bookStage)
	ch2Shape.SetReceiver(ch2Shape)
	ch2Shape.SetX(700)
	ch2Shape.SetY(170)
	ch2Shape.SetWidth(270)
	ch2Shape.SetHeight(78)

	figShape := (&book.ImageShape{Name: figNeeds.Name + "-" + bookDiag.Name, Image: figNeeds}).Stage(bookStage)
	figShape.SetReceiver(figShape)
	figShape.SetX(180)
	figShape.SetY(315)
	figShape.SetWidth(270)
	figShape.SetHeight(78)

	bookDiag.Book_Shapes = append(bookDiag.Book_Shapes, bShape)
	bookDiag.Chapter_Shapes = append(bookDiag.Chapter_Shapes, ch1Shape, ch2Shape)
	bookDiag.Image_Shapes = append(bookDiag.Image_Shapes, figShape)

	// --- 3. Composing MMP Stage: Correspondences & Correspondence Diagram ---
	mmpRoot := (&Library{
		Name:                                 "Flight Control MMP Correspondences",
		Description:                          "Weaves Capture needs & diagrams into the Modelling Management Plan Book.",
		IsRootLibrary:                        true,
		IsExpanded:                           true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsDiagramsNodeExpanded:               true,
		NbPixPerCharacter:                    8.0,
	}).Stage(stage)

	corrStakeholders := (&ContentCorrespondence{
		Name:                "Stakeholders & Concerns -> Ch 1 Matrix",
		Role:                ROLE_SPECIFIES_TABLE,
		Rationale:           "Projects authoritative stakeholders and high-priority concerns into Chapter 1.",
		CaptureStakeholders: []*capture.Stakeholder{stChiefEng, stSafety},
		CaptureConcerns:     []*capture.Concern{cnConsistency, cnCertif},
		TargetParagraphs:    []*book.Paragraph{p1Matrix},
	}).Stage(stage)
	corrStakeholders.SetOwningLibrary(mmpRoot)

	corrViewpoints := (&ContentCorrespondence{
		Name:                "Views, Concepts & Deliverables -> Ch 2",
		Role:                ROLE_DEFINES_VIEWPOINT,
		Rationale:           "Defines mandated functional/physical viewpoints, concepts, and MMP deliverable in Chapter 2.",
		CaptureViews:        []*capture.View{vwFunc, vwPhys},
		CaptureConcepts:     []*capture.Concept{cptFunc, cptPhys},
		CaptureDeliverables: []*capture.Deliverable{dlMMP},
		CaptureRequirements: []*capture.Requirement{reqSingleSource},
		TargetParagraphs:    []*book.Paragraph{p2Views},
		TargetChapters:      []*book.Chapter{ch2},
	}).Stage(stage)
	corrViewpoints.SetOwningLibrary(mmpRoot)

	corrDiagram := (&DiagramCorrespondence{
		Name:            "Needs Overview Diagram -> Figure 1.1",
		CaptionOverride: "Stakeholder Needs & Deliverable Overview rendered live from dsm/capture.",
		CaptureDiagrams: []*capture.Diagram{capDiag},
		TargetImages:    []*book.Image{figNeeds},
	}).Stage(stage)
	corrDiagram.SetOwningLibrary(mmpRoot)

	mmpRoot.ContentCorrespondences = append(mmpRoot.ContentCorrespondences, corrStakeholders, corrViewpoints)
	mmpRoot.DiagramCorrespondences = append(mmpRoot.DiagramCorrespondences, corrDiagram)

	mmpDiag := (&DiagramMmp{
		Name:                                 "Capture-Book MMP Correspondence View",
		IsChecked:                            true,
		IsEditable_:                          true,
		Width:                                1320,
		Height:                               920,
		DefaultBoxWidth:                      310,
		DefaultBoxHeigth:                     92,
		IsCaptureElementsNodeExpanded:        true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsBookElementsNodeExpanded:           true,
	}).Stage(stage)
	mmpRoot.Diagrams = append(mmpRoot.Diagrams, mmpDiag)
	mmpRoot.DiagramsWhoseNodeIsExpanded = append(mmpRoot.DiagramsWhoseNodeIsExpanded, mmpDiag)

	cs1 := (&ContentCorrespondenceShape{
		Name:                  corrStakeholders.Name + "-" + mmpDiag.Name,
		ContentCorrespondence: corrStakeholders,
	}).Stage(stage)
	cs1.SetReceiver(cs1)
	cs1.SetX(485)
	cs1.SetY(110)
	cs1.SetWidth(315)
	cs1.SetHeight(92)

	cs2 := (&ContentCorrespondenceShape{
		Name:                  corrViewpoints.Name + "-" + mmpDiag.Name,
		ContentCorrespondence: corrViewpoints,
	}).Stage(stage)
	cs2.SetReceiver(cs2)
	cs2.SetX(485)
	cs2.SetY(260)
	cs2.SetWidth(315)
	cs2.SetHeight(92)

	ds1 := (&DiagramCorrespondenceShape{
		Name:                  corrDiagram.Name + "-" + mmpDiag.Name,
		DiagramCorrespondence: corrDiagram,
	}).Stage(stage)
	ds1.SetReceiver(ds1)
	ds1.SetX(485)
	ds1.SetY(430)
	ds1.SetWidth(315)
	ds1.SetHeight(92)

	mmpDiag.ContentCorrespondence_Shapes = append(mmpDiag.ContentCorrespondence_Shapes, cs1, cs2)
	mmpDiag.DiagramCorrespondence_Shapes = append(mmpDiag.DiagramCorrespondence_Shapes, ds1)
}

func dlMMPShapeOr(s *capture.DeliverableShape) *capture.DeliverableShape {
	return s
}

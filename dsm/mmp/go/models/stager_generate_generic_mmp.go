package models

import (
	"strings"
	"time"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
)

// GenerateGenericMMP resets the Book and MMP correspondence stages (preserving root
// libraries and monotonic IDs for full Undo/Redo support) and scaffolds a standard,
// customizable Modelling Management Plan wired via CaptureConceptSets to whatever
// Capture model is currently defined.
func (stager *Stager) GenerateGenericMMP() {
	if stager == nil || stager.stage == nil {
		return
	}
	stager.stage.GenerateGenericMMP()
	stager.stage.Commit()
	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), "Generated standard Modelling Management Plan from Capture")
	}
}

func (stage *Stage) GenerateGenericMMP() {
	if stage == nil || stage.BookStage == nil {
		return
	}

	bookStage := stage.BookStage

	// 1. Preserve or create root Book Library, unstaging previous Book elements cleanly for Delta Undo/Redo
	var bookRoot *book.Library
	for _, l := range bookStage.GetInstancesByOrder[*book.Library]() {
		if l != nil && l.IsRootLibrary {
			bookRoot = l
			break
		}
	}
	if bookRoot == nil {
		if libs := bookStage.GetInstancesByOrder[*book.Library](); len(libs) > 0 {
			bookRoot = libs[0]
			bookRoot.IsRootLibrary = true
		}
	}
	for _, sh := range bookStage.GetInstancesByOrder[*book.BookShape]() {
		sh.Unstage(bookStage)
	}
	for _, sh := range bookStage.GetInstancesByOrder[*book.ChapterShape]() {
		sh.Unstage(bookStage)
	}
	for _, sh := range bookStage.GetInstancesByOrder[*book.ParagraphShape]() {
		sh.Unstage(bookStage)
	}
	for _, sh := range bookStage.GetInstancesByOrder[*book.ImageShape]() {
		sh.Unstage(bookStage)
	}
	for _, d := range bookStage.GetInstancesByOrder[*book.DiagramBook]() {
		d.Unstage(bookStage)
	}
	for _, img := range bookStage.GetInstancesByOrder[*book.Image]() {
		img.Unstage(bookStage)
	}
	for _, p := range bookStage.GetInstancesByOrder[*book.Paragraph]() {
		p.Unstage(bookStage)
	}
	for _, ch := range bookStage.GetInstancesByOrder[*book.Chapter]() {
		ch.Unstage(bookStage)
	}
	for _, b := range bookStage.GetInstancesByOrder[*book.Book]() {
		b.Unstage(bookStage)
	}
	for _, l := range bookStage.GetInstancesByOrder[*book.Library]() {
		if l != bookRoot {
			l.Unstage(bookStage)
		}
	}
	if bookRoot == nil {
		bookRoot = (&book.Library{
			IsRootLibrary:     true,
			IsExpanded:        true,
			NbPixPerCharacter: 8.0,
		}).Stage(bookStage)
	}
	bookRoot.Books = nil
	bookRoot.Images = nil
	bookRoot.Diagrams = nil
	bookRoot.SubLibraries = nil
	bookRoot.BooksWhoseNodeIsExpanded = nil
	bookRoot.DiagramsWhoseNodeIsExpanded = nil
	bookRoot.SubLibrariesWhoseNodeIsExpanded = nil
	bookRoot.IsExpanded = true
	bookRoot.IsBooksNodeExpanded = true
	bookRoot.IsDiagramsNodeExpanded = false

	// 2. Preserve or create root MMP Library & canonical CaptureConceptSets, unstaging previous correspondences/diagrams
	var mmpRoot *Library
	for _, l := range stage.GetInstancesByOrder[*Library]() {
		if l != nil && l.IsRootLibrary {
			mmpRoot = l
			break
		}
	}
	if mmpRoot == nil {
		if libs := stage.GetInstancesByOrder[*Library](); len(libs) > 0 {
			mmpRoot = libs[0]
			mmpRoot.IsRootLibrary = true
		}
	}
	for _, sh := range stage.GetInstancesByOrder[*ContentCorrespondenceShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*DiagramCorrespondenceShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureConceptSetShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureStakeholderShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureConcernShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureDeliverableShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureRequirementShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureViewShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureConceptShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureNoteShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*CaptureDiagramShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*BookTargetBookShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*BookTargetChapterShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*BookTargetParagraphShape]() {
		sh.Unstage(stage)
	}
	for _, sh := range stage.GetInstancesByOrder[*BookTargetImageShape]() {
		sh.Unstage(stage)
	}
	for _, d := range stage.GetInstancesByOrder[*DiagramMmp]() {
		d.Unstage(stage)
	}
	for _, c := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
		c.Unstage(stage)
	}
	for _, d := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		d.Unstage(stage)
	}
	for _, l := range stage.GetInstancesByOrder[*Library]() {
		if l != mmpRoot {
			l.Unstage(stage)
		}
	}
	if mmpRoot == nil {
		mmpRoot = (&Library{
			IsRootLibrary:     true,
			IsExpanded:        true,
			NbPixPerCharacter: 8.0,
		}).Stage(stage)
	}
	mmpRoot.SubLibraries = nil
	mmpRoot.ContentCorrespondences = nil
	mmpRoot.DiagramCorrespondences = nil
	mmpRoot.Diagrams = nil
	mmpRoot.SubLibrariesWhoseNodeIsExpanded = nil
	mmpRoot.ContentCorrespondencesWhoseNodeIsExpanded = nil
	mmpRoot.DiagramCorrespondencesWhoseNodeIsExpanded = nil
	mmpRoot.DiagramsWhoseNodeIsExpanded = nil
	mmpRoot.IsExpanded = true
	mmpRoot.IsContentCorrespondencesNodeExpanded = true
	mmpRoot.IsDiagramCorrespondencesNodeExpanded = true
	mmpRoot.IsDiagramsNodeExpanded = true

	stage.EnsureCanonicalConceptSets(mmpRoot)

	// 3. Derive naming from Capture Library if set
	capPrefix := ""
	if stage.CaptureStage != nil {
		for _, cl := range stage.CaptureStage.GetInstancesByOrder[*capture.Library]() {
			if cl != nil && cl.IsRootLibrary {
				trimmed := strings.TrimSpace(cl.Name)
				if trimmed != "" && trimmed != "Root Library" {
					capPrefix = trimmed
				}
				break
			}
		}
	}
	bookTitle := "Modelling Management Plan"
	bookLibName := "MMP Book Library"
	mmpLibName := "Modelling Management Plan Correspondences"
	if capPrefix != "" {
		bookTitle = capPrefix + " — Modelling Management Plan"
		bookLibName = capPrefix + " — MMP Book Library"
		mmpLibName = capPrefix + " — MMP Correspondences"
	}
	bookRoot.Name = bookLibName
	mmpRoot.Name = mmpLibName

	// 4. Scaffold standard 4-chapter MMP Book & auto-laid-out DiagramBook
	mmpBook := (&book.Book{
		Name:        bookTitle,
		Subtitle:    "Stakeholders, Concerns, Architecture Viewpoints, Ontology, Deliverables & Requirements",
		VersionInfo: "1.0",
		Introduction: "This **Modelling Management Plan (MMP)** is dynamically woven from the Capture model " +
			"using concept-wide correspondences (`All Stakeholders`, `All Concerns`, `All Views`, `All Concepts`, " +
			"`All Deliverables`, `All Requirements`, `All Notes`, and `All Diagrams`). " +
			"All chapters, paragraphs, and correspondences can be adjusted manually.",
		IsChaptersNodeExpanded: true,
		LayoutDirection:        book.Vertical,
	}).Stage(bookStage)
	mmpBook.SetOwningLibrary(bookRoot)
	bookRoot.Books = append(bookRoot.Books, mmpBook)
	bookRoot.BooksWhoseNodeIsExpanded = append(bookRoot.BooksWhoseNodeIsExpanded, mmpBook)

	makeChapter := func(name, summary string) *book.Chapter {
		ch := (&book.Chapter{
			Name:                     name,
			Summary:                  summary,
			IsExpanded:               true,
			IsParagraphsNodeExpanded: true,
			IsImagesNodeExpanded:     true,
			LayoutDirection:          book.Vertical,
		}).Stage(bookStage)
		ch.SetOwningLibrary(bookRoot)
		mmpBook.Chapters = append(mmpBook.Chapters, ch)
		mmpBook.ChaptersWhoseNodeIsExpanded = append(mmpBook.ChaptersWhoseNodeIsExpanded, ch)
		return ch
	}

	makeParagraph := func(ch *book.Chapter, name string, style book.ParagraphStyle, prose string) *book.Paragraph {
		p := (&book.Paragraph{
			Name:                 name,
			IsShowNameInMarkdown: false,
			Style:                style,
			MarkdownText:         prose,
			LayoutDirection:      book.Vertical,
		}).Stage(bookStage)
		p.SetOwningLibrary(bookRoot)
		ch.Paragraphs = append(ch.Paragraphs, p)
		return p
	}

	ch1 := makeChapter(
		"Stakeholders & Modelling Concerns",
		"Identifies the programme stakeholders and the key engineering and architecture concerns governed by this plan.",
	)
	pStakeholders := makeParagraph(ch1, "Stakeholders", book.PARA_TABLE, "Authoritative stakeholders identified in the Capture model:")
	pConcerns := makeParagraph(ch1, "Stakeholder Concerns", book.PARA_TABLE, "Engineering and governance concerns addressed by the modelling effort:")
	pNotes := makeParagraph(ch1, "Modelling Context & Notes", book.PARA_NORMAL, "")

	ch2 := makeChapter(
		"Architecture Viewpoints & Modelling Ontology",
		"Defines the mandated architecture viewpoints and underlying modelling concepts framing the stakeholder concerns.",
	)
	pViews := makeParagraph(ch2, "Modelling Viewpoints", book.PARA_TABLE, "Mandated viewpoints and the ontology concepts they mobilize:")
	pConcepts := makeParagraph(ch2, "Modelling Concepts & Ontology", book.PARA_TABLE, "Core domain and architecture concepts used across viewpoints:")

	ch3 := makeChapter(
		"Deliverables & Methodological Requirements",
		"Specifies the expected modelling deliverables alongside methodological and tooling requirements.",
	)
	pDeliverables := makeParagraph(ch3, "Modelling Deliverables", book.PARA_TABLE, "Expected modelling artefacts and deliverables:")
	pRequirements := makeParagraph(ch3, "Tooling & Methodological Requirements", book.PARA_TABLE, "Methodological, traceability, and tooling requirements:")

	ch4 := makeChapter(
		"Capture Architecture Diagrams",
		"Live SVG architecture and stakeholder-needs figures projected from the Capture model.",
	)

	bookDiag := (&book.DiagramBook{
		Name:                       "MMP Book Structure",
		IsChecked:                  true,
		IsEditable_:                true,
		IsShowPrefix:               true,
		IsShowPivotCorrespondences: true,
		IsInAutoLayoutMode:         true,
		Width:                      1240,
		Height:                     860,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           76,
		IsBooksNodeExpanded:        true,
		IsChaptersNodeExpanded:     true,
		IsParagraphsNodeExpanded:   true,
	}).Stage(bookStage)
	bookRoot.Diagrams = append(bookRoot.Diagrams, bookDiag)
	bookRoot.DiagramsWhoseNodeIsExpanded = append(bookRoot.DiagramsWhoseNodeIsExpanded, bookDiag)

	bShape := (&book.BookShape{Name: mmpBook.Name + "-" + bookDiag.Name, Book: mmpBook}).Stage(bookStage)
	bShape.SetReceiver(bShape)
	bShape.SetWidth(260)
	bShape.SetHeight(76)
	bookDiag.Books = append(bookDiag.Books, mmpBook)
	bookDiag.Book_Shapes = append(bookDiag.Book_Shapes, bShape)

	for _, ch := range []*book.Chapter{ch1, ch2, ch3, ch4} {
		chSh := (&book.ChapterShape{Name: ch.Name + "-" + bookDiag.Name, Chapter: ch}).Stage(bookStage)
		chSh.SetReceiver(chSh)
		chSh.SetWidth(250)
		chSh.SetHeight(76)
		bookDiag.Chapters = append(bookDiag.Chapters, ch)
		bookDiag.Chapter_Shapes = append(bookDiag.Chapter_Shapes, chSh)
		for _, p := range ch.Paragraphs {
			pSh := (&book.ParagraphShape{Name: p.Name + "-" + bookDiag.Name, Paragraph: p}).Stage(bookStage)
			pSh.SetReceiver(pSh)
			pSh.SetWidth(250)
			pSh.SetHeight(76)
			bookDiag.Paragraphs = append(bookDiag.Paragraphs, p)
			bookDiag.Paragraph_Shapes = append(bookDiag.Paragraph_Shapes, pSh)
		}
	}

	// 5. Scaffold aligned 3-column DiagramMmp & ConceptSet Correspondences
	mmpDiag := (&DiagramMmp{
		Name:                                 "Standard MMP Correspondences",
		IsChecked:                            true,
		IsEditable_:                          true,
		Width:                                1320,
		Height:                               980,
		DefaultBoxWidth:                      325,
		DefaultBoxHeigth:                     92,
		IsCaptureElementsNodeExpanded:        true,
		IsContentCorrespondencesNodeExpanded: true,
		IsDiagramCorrespondencesNodeExpanded: true,
		IsBookElementsNodeExpanded:           true,
	}).Stage(stage)
	mmpRoot.Diagrams = append(mmpRoot.Diagrams, mmpDiag)
	mmpRoot.DiagramsWhoseNodeIsExpanded = append(mmpRoot.DiagramsWhoseNodeIsExpanded, mmpDiag)

	rightX := defaultRightEndpointX(mmpDiag.Width)

	type contentRowSpec struct {
		kind      CaptureConceptKind
		role      InclusionRole
		rationale string
		para      *book.Paragraph
	}
	rows := []contentRowSpec{
		{CONCEPT_STAKEHOLDERS, ROLE_SPECIFIES_TABLE, "Projects all Capture stakeholders into Chapter 1.", pStakeholders},
		{CONCEPT_CONCERNS, ROLE_SPECIFIES_TABLE, "Projects all Capture stakeholder concerns into Chapter 1.", pConcerns},
		{CONCEPT_NOTES, ROLE_SUMMARIZES, "Includes Capture modelling notes as callout blockquotes in Chapter 1.", pNotes},
		{CONCEPT_VIEWS, ROLE_DEFINES_VIEWPOINT, "Projects all Capture viewpoints and their linked concepts into Chapter 2.", pViews},
		{CONCEPT_CONCEPTS, ROLE_DEFINES_VIEWPOINT, "Projects all Capture ontology concepts and supporting tools into Chapter 2.", pConcepts},
		{CONCEPT_DELIVERABLES, ROLE_SPECIFIES_TABLE, "Projects all Capture deliverables into Chapter 3.", pDeliverables},
		{CONCEPT_REQUIREMENTS, ROLE_SPECIFIES_TABLE, "Projects all Capture methodological and tooling requirements into Chapter 3.", pRequirements},
	}

	for idx, spec := range rows {
		rowY := 92.0 + float64(idx)*108.0
		cs := stage.GetConceptSet(spec.kind)

		corr := (&ContentCorrespondence{
			Name:               cs.Name + " ⇄ " + spec.para.Name,
			Role:               spec.role,
			Rationale:          spec.rationale,
			CaptureConceptSets: []*CaptureConceptSet{cs},
			TargetParagraphs:   []*book.Paragraph{spec.para},
		}).Stage(stage)
		corr.SetOwningLibrary(mmpRoot)
		mmpRoot.ContentCorrespondences = append(mmpRoot.ContentCorrespondences, corr)

		leftSh := (&CaptureConceptSetShape{
			Name:              cs.Name + "-" + mmpDiag.Name,
			CaptureConceptSet: cs,
		}).Stage(stage)
		initEndpointRect(leftSh, defaultLeftEndpointX, rowY+13)
		mmpDiag.CaptureConceptSet_Shapes = append(mmpDiag.CaptureConceptSet_Shapes, leftSh)

		midSh := (&ContentCorrespondenceShape{
			Name:                  corr.Name + "-" + mmpDiag.Name,
			ContentCorrespondence: corr,
		}).Stage(stage)
		midSh.SetReceiver(midSh)
		midSh.SetX(485)
		midSh.SetY(rowY)
		midSh.SetWidth(325)
		midSh.SetHeight(92)
		mmpDiag.ContentCorrespondences = append(mmpDiag.ContentCorrespondences, corr)
		mmpDiag.ContentCorrespondence_Shapes = append(mmpDiag.ContentCorrespondence_Shapes, midSh)

		rightSh := (&BookTargetParagraphShape{
			Name:      spec.para.Name + "-" + mmpDiag.Name,
			Paragraph: spec.para,
		}).Stage(stage)
		initEndpointRect(rightSh, rightX, rowY+13)
		mmpDiag.BookTargetParagraph_Shapes = append(mmpDiag.BookTargetParagraph_Shapes, rightSh)
	}

	// Row 8: All Diagrams -> Chapter 4
	diagRowY := 92.0 + float64(len(rows))*108.0
	csDiags := stage.GetConceptSet(CONCEPT_DIAGRAMS)
	diagCorr := (&DiagramCorrespondence{
		Name:               csDiags.Name + " ⇄ " + ch4.Name,
		CaptionOverride:    "Live SVG diagram(s) projected from Capture.",
		CaptureConceptSets: []*CaptureConceptSet{csDiags},
		TargetChapters:     []*book.Chapter{ch4},
	}).Stage(stage)
	diagCorr.SetOwningLibrary(mmpRoot)
	mmpRoot.DiagramCorrespondences = append(mmpRoot.DiagramCorrespondences, diagCorr)

	leftDiagSetSh := (&CaptureConceptSetShape{
		Name:              csDiags.Name + "-" + mmpDiag.Name,
		CaptureConceptSet: csDiags,
	}).Stage(stage)
	initEndpointRect(leftDiagSetSh, defaultLeftEndpointX, diagRowY+13)
	mmpDiag.CaptureConceptSet_Shapes = append(mmpDiag.CaptureConceptSet_Shapes, leftDiagSetSh)

	midDiagSh := (&DiagramCorrespondenceShape{
		Name:                  diagCorr.Name + "-" + mmpDiag.Name,
		DiagramCorrespondence: diagCorr,
	}).Stage(stage)
	midDiagSh.SetReceiver(midDiagSh)
	midDiagSh.SetX(485)
	midDiagSh.SetY(diagRowY)
	midDiagSh.SetWidth(325)
	midDiagSh.SetHeight(92)
	mmpDiag.DiagramCorrespondences = append(mmpDiag.DiagramCorrespondences, diagCorr)
	mmpDiag.DiagramCorrespondence_Shapes = append(mmpDiag.DiagramCorrespondence_Shapes, midDiagSh)

	rightChSh := (&BookTargetChapterShape{
		Name:    ch4.Name + "-" + mmpDiag.Name,
		Chapter: ch4,
	}).Stage(stage)
	initEndpointRect(rightChSh, rightX, diagRowY+13)
	mmpDiag.BookTargetChapter_Shapes = append(mmpDiag.BookTargetChapter_Shapes, rightChSh)

	stage.SyncReverseInterfaces()
	stage.SyncContentCorrespondences()
}

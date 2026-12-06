package models

// SeedSampleBook populates a sample standalone Book with Chapters, SubChapters,
// Paragraphs, and an SVG Figure so dsm/book can be exercised independently of any upstream DSM.
func SeedSampleBook(stage *Stage) *Book {
	root := (&Library{
		Name:                   "Reusable Book Library",
		Description:            "Standalone library of structured technical books, chapters, paragraphs, and figures.",
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(stage)

	book := (&Book{
		Name:        "Systems Engineering Modelling Handbook",
		Subtitle:    "Structured Authoring with Chapters, Paragraphs & SVG Figures",
		Authors:     "Architecture & MBSE Team",
		VersionInfo: "v1.0",
		Introduction: "This book demonstrates the standalone, reusable **Book DSM** (`dsm/book`), " +
			"which organizes hierarchical chapters, narrative paragraphs, and embedded figures, " +
			"and publishes them directly to a static HTML website via `lib/ssg`.",
		IsChaptersNodeExpanded: true,
	}).Stage(stage)
	book.SetOwningLibrary(root)
	root.Books = append(root.Books, book)
	root.BooksWhoseNodeIsExpanded = append(root.BooksWhoseNodeIsExpanded, book)

	ch1 := (&Chapter{
		Name:                     "Purpose and Scope",
		Summary:                  "Defines the objectives, audience, and governance of the modelling effort.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	ch1.SetOwningLibrary(root)

	p1 := (&Paragraph{
		Name:  "Objectives",
		Style: PARA_NORMAL,
		MarkdownText: "The Modelling Management Plan establishes a single authoritative reference for " +
			"stakeholder concerns, viewpoints, modelling concepts, and verification deliverables.",
	}).Stage(stage)
	p1.SetOwningLibrary(root)

	p2 := (&Paragraph{
		Name:  "Governance Principle",
		Style: PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Domain models (`dsm/capture`, `dsm/process`, `dsm/structure`) remain completely independent " +
			"from publication layout (`dsm/book`) and are woven via explicit Multi-DSM correspondences.",
	}).Stage(stage)
	p2.SetOwningLibrary(root)
	ch1.Paragraphs = append(ch1.Paragraphs, p1, p2)

	ch2 := (&Chapter{
		Name:                     "Architecture Viewpoints & Figures",
		Summary:                  "Presents viewpoint conventions and visual figures.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	ch2.SetOwningLibrary(root)

	fig1 := (&Image{
		Name:    "Document Hierarchy Overview",
		Caption: "Figure 2.1 — Book, Chapter, Paragraph, and Image composition.",
		Format:  IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="420" height="110" viewBox="0 0 420 110">` +
			`<rect x="10" y="20" width="110" height="60" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.5"/>` +
			`<text x="65" y="55" text-anchor="middle" font-family="sans-serif" font-size="13" fill="#1E293B">Book</text>` +
			`<line x1="120" y1="50" x2="155" y2="50" stroke="#334155" stroke-width="1.5"/>` +
			`<rect x="155" y="20" width="110" height="60" rx="6" fill="#F8FAFC" stroke="#334155" stroke-width="1.5"/>` +
			`<text x="210" y="55" text-anchor="middle" font-family="sans-serif" font-size="13" fill="#1E293B">Chapters</text>` +
			`<line x1="265" y1="50" x2="300" y2="50" stroke="#047857" stroke-width="1.5"/>` +
			`<rect x="300" y="20" width="110" height="60" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.5"/>` +
			`<text x="355" y="55" text-anchor="middle" font-family="sans-serif" font-size="12" fill="#1E293B">Prose &amp; SVG</text>` +
			`</svg>`,
	}).Stage(stage)
	fig1.SetOwningLibrary(root)
	root.Images = append(root.Images, fig1)
	ch2.Images = append(ch2.Images, fig1)

	sub21 := (&Chapter{
		Name:       "Diagram Conventions",
		Summary:    "Visual notation rules for embedded SVG figures.",
		IsExpanded: true,
	}).Stage(stage)
	sub21.SetOwningLibrary(root)
	p21 := (&Paragraph{
		Name:         "SVG Vector Fidelity",
		Style:        PARA_CALLOUT_NOTE,
		MarkdownText: "All architecture diagrams are embedded as crisp inline `<svg>` vector graphics.",
	}).Stage(stage)
	p21.SetOwningLibrary(root)
	sub21.Paragraphs = append(sub21.Paragraphs, p21)
	ch2.SubChapters = append(ch2.SubChapters, sub21)

	book.Chapters = append(book.Chapters, ch1, ch2)

	diag := (&DiagramBook{
		Name:                     "Book Structure Overview",
		IsChecked:                true,
		IsEditable_:              true,
		IsShowPrefix:             true,
		IsInAutoLayoutMode:       true,
		Width:                    1240,
		Height:                   820,
		DefaultBoxWidth:          250,
		DefaultBoxHeigth:         76,
		IsBooksNodeExpanded:      true,
		IsChaptersNodeExpanded:   true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	root.Diagrams = append(root.Diagrams, diag)
	root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)

	toggleBookShapeOnDiagram(stage, diag, book, true, 440, 36)
	toggleChapterShapeOnDiagram(stage, diag, ch1, true, 180, 165)
	toggleChapterShapeOnDiagram(stage, diag, ch2, true, 700, 165)
	toggleParagraphShapeOnDiagram(stage, diag, p1, true, 60, 305)
	toggleParagraphShapeOnDiagram(stage, diag, p2, true, 330, 305)
	toggleImageShapeOnDiagram(stage, diag, fig1, true, 620, 305)
	toggleChapterShapeOnDiagram(stage, diag, sub21, true, 900, 305)

	return book
}

package models

// GONGNOTE(Note01MultiDSMPivot): 01. Multi-DSM Composing Pivot & Persistence
//
// [models.Library] owns [models.ContentCorrespondence] and [models.DiagramCorrespondence], which bridge autonomous Capture and Book stages without circular Go imports. Annotated with gong:export, they persist across stage_capture.go, stage_book.go, and stage_mmp.go so each base DSM can still load standalone.
const Note01MultiDSMPivot = ""

// GONGNOTE(Note02ReverseInterfaces): 02. Zero-Import Reverse Interface Hooks
//
// Both correspondences implement [models.IF_to_book_correspondence] and [models.IF_to_source]. On commit, SyncReverseInterfaces wires Capture elements ([models.Stakeholder], [models.Concern], [models.Diagram]) to display counterpart badges and wires Book targets ([models.Book], [models.Chapter], [models.Paragraph], [models.Image]) to pull woven content.
const Note02ReverseInterfaces = ""

// GONGNOTE(Note03ContentWeaving): 03. Capture Needs & Concept-Set Weaving
//
// [models.ContentCorrespondence] links whole [models.CaptureConceptSet] collections (qualified by [models.CaptureConceptKind]) as well as individual Capture elements ([models.Stakeholder], [models.Concern], [models.Deliverable], [models.Requirement], [models.View], [models.Concept], [models.Note]) to [models.Book], [models.Chapter], or [models.Paragraph] targets, qualified by [models.InclusionRole] and architectural Rationale.
const Note03ContentWeaving = ""

// GONGNOTE(Note04MarkdownProjection): 04. Static Website Markdown Projection
//
// When ExportBookWebsite runs via lib/ssg, [models.ContentCorrespondence] renders linked [models.Stakeholder], [models.Concern], [models.View], and [models.Deliverable] slices into Markdown tables, [models.Concept] and [models.Requirement] into bullet lists, and [models.Note] into blockquotes inside the target [models.Paragraph] or [models.Chapter].
const Note04MarkdownProjection = ""

// GONGNOTE(Note05DiagramSVGWeaving): 05. Live Capture Diagram SVG Weaving
//
// [models.DiagramCorrespondence] links [models.Diagram] views from Capture to [models.Image] figures or [models.Chapter] sections in Book. Before RefreshViews or website export, syncDiagramCorrespondenceSVGs renders each Capture diagram into renderedSVG and updates SVG [models.Image] SvgContent alongside CaptionOverride.
const Note05DiagramSVGWeaving = ""

// GONGNOTE(Note06DiagramMmpCaptureShapes): 06. DiagramMmp Center & Capture Shapes
//
// [models.DiagramMmp] visualizes correspondences in a 3-column canvas: center [models.ContentCorrespondenceShape] and [models.DiagramCorrespondenceShape] cards connect to movable left-column proxy shapes ([models.CaptureConceptSetShape] plus [models.CaptureStakeholderShape] through [models.CaptureDiagramShape]) wrapping concept sets and staged Capture elements, cleaned by enforceShapeOrphans.
const Note06DiagramMmpCaptureShapes = ""

// GONGNOTE(Note07DiagramMmpBookShapes): 07. DiagramMmp Right-Column Book Shapes
//
// On the right column of [models.DiagramMmp], [models.BookTargetBookShape], [models.BookTargetChapterShape], [models.BookTargetParagraphShape], and [models.BookTargetImageShape] give staged Book targets independent canvas coordinates. Directed orthogonal SVG arrows always originate from the center correspondence card toward both Capture and Book endpoints.
const Note07DiagramMmpBookShapes = ""

package models

// GONGNOTE(Note01BookHierarchy): 01. Standalone Book Publication Hierarchy
//
// [models.Library] organizes reusable SubLibraries, [models.DiagramBook] views, [models.Book] publications, and first-class [models.Image] figures. Each [models.Book] composes ordered [models.Chapter] trees (with recursive SubChapters), narrative [models.Paragraph] blocks, and captioned [models.Image] figures.
const Note01BookHierarchy = ""

// GONGNOTE(Note02NumberingAndViews): 02. Auto-Numbering & Dual Live Views
//
// On every commit, enforceSemantic computes hierarchical prefixes (1, 1.2, 1.2.P1, Fig 1.2.1) unless overridden by [models.Chapter] PrefixCode, and refreshes both the interactive [models.DiagramBook] SVG canvas and the live Markdown preview.
const Note02NumberingAndViews = ""

// GONGNOTE(Note03ParagraphAndImagePayloads): 03. Paragraph Styles & Image Formats
//
// [models.Paragraph] renders prose, Markdown tables, and Note or Important callouts via [models.ParagraphStyle] (with opt-in headings via IsShowNameInMarkdown). [models.Image] embeds XML-safe SvgContent or Base64 PNG/JPG payloads governed by [models.ImageFormat].
const Note03ParagraphAndImagePayloads = ""

// GONGNOTE(Note04MarkdownAndSSGExport): 04. Markdown & Static Website Publishing
//
// ExportMarkdown generates a self-contained .md file with inline RFC 2397 data URIs. ExportWebsite builds a downloadable HTML site ZIP via lib/ssg, mapping [models.Book] to Content, [models.Chapter] to Chapter, [models.Paragraph] to Page, and [models.Image] to Section.
const Note04MarkdownAndSSGExport = ""

// GONGNOTE(Note05ZeroImportWeaving): 05. Zero-Import Reverse Interface Hooks
//
// [models.Book], [models.Chapter], [models.Paragraph], and [models.Image] are annotated with gong:export and expose [models.IF_to_source] slices. Composing Multi-DSMs (such as dsm/mmp) wire upstream models automatically at runtime with zero circular Go imports.
const Note05ZeroImportWeaving = ""

// GONGNOTE(Note06WovenContentAndBadges): 06. Woven Markdown, Live SVGs & Badges
//
// During preview and export, each [models.IF_to_source] contributes rendered Markdown tables or prose via GetRenderedMarkdown and live figures via GetRenderedSVG (including fallback SVG payloads for [models.Image]), while GetSourceCounterpartLabel feeds diagram badges.
const Note06WovenContentAndBadges = ""

// GONGNOTE(Note07DiagramBookCanvas): 07. Concrete Shapes & SVG Composition Canvas
//
// [models.DiagramBook] positions [models.BookShape] (blue), [models.ChapterShape] (slate), [models.ParagraphShape] (amber), and [models.ImageShape] (emerald) cards embedding RectShape geometry and styling overrides, connected by orthogonal SVG composition arrows.
const Note07DiagramBookCanvas = ""

// GONGNOTE(Note08SemanticConsistency): 08. Diagram Inclusion Slices & Semantic Sync
//
// Checking elements under a [models.DiagramBook] tree node toggles concrete shapes for [models.Book], [models.Chapter], [models.Paragraph], and [models.Image]. Multi-pass enforceSemantic syncs abstract inclusion slices, enforces Element-Diagram shape names, and prunes orphan shapes.
const Note08SemanticConsistency = ""

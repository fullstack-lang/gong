package models

// IF_to_source is a reverse Multi-DSM hook allowing any composing DSM
// (e.g. dsm/mmp, req_book, archi_book) to weave upstream domain elements into
// Book elements and optionally contribute rendered Markdown or SVG figures
// without dsm/book importing any upstream DSM.
type IF_to_source interface {
	GetName() string
	GetSourceCounterpartLabel() string
	GetRenderedMarkdown() string
	GetRenderedSVG() string
}

// ParagraphStyle characterizes the presentation style of a Paragraph in exports and previews.
type ParagraphStyle string

const (
	PARA_NORMAL            ParagraphStyle = "Normal"
	PARA_CALLOUT_NOTE      ParagraphStyle = "Note"
	PARA_CALLOUT_IMPORTANT ParagraphStyle = "Important"
	PARA_TABLE             ParagraphStyle = "Table"
)

// ImageFormat enumerates supported image payload formats in a Book.
type ImageFormat string

const (
	IMAGE_SVG ImageFormat = "SVG"
	IMAGE_PNG ImageFormat = "PNG"
	IMAGE_JPG ImageFormat = "JPG"
)

// Book models a structured publication (e.g. a Modelling Management Plan, Specification, or Manual).
//
// gong:export
type Book struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:350 height:80
	Subtitle string

	Authors     string
	VersionInfo string

	//gong:text width:500 height:200
	Introduction string

	//gong:text width:500 height:160
	LogoSVG string

	Chapters []*Chapter

	// Reverse Multi-DSM hooks populated automatically when composed in a StageSet
	IF_to_sources []IF_to_source

	IsChaptersNodeExpanded      bool
	ChaptersWhoseNodeIsExpanded []*Chapter

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

var _ AbstractType = (*Book)(nil)
var _ TreeAbstractType = (*Book)(nil)

// Chapter models an ordered chapter or recursive sub-chapter in a Book.
//
// gong:export
type Chapter struct {
	//gong:text width:350 height:80
	Name string

	PrefixCode string

	//gong:text width:500 height:160
	Summary string

	Paragraphs  []*Paragraph
	Images      []*Image
	SubChapters []*Chapter

	// Reverse Multi-DSM hooks populated automatically when composed in a StageSet
	IF_to_sources []IF_to_source

	IsParagraphsNodeExpanded  bool
	IsImagesNodeExpanded      bool
	IsSubChaptersNodeExpanded bool

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

var _ AbstractType = (*Chapter)(nil)
var _ TreeAbstractType = (*Chapter)(nil)

// Paragraph models a narrative prose block, callout, or markdown table inside a Chapter.
//
// gong:export
type Paragraph struct {
	//gong:text width:350 height:80
	Name string

	IsShowNameInMarkdown bool

	Style ParagraphStyle

	//gong:text width:500 height:220
	MarkdownText string

	Images []*Image

	// Reverse Multi-DSM hooks populated automatically when composed in a StageSet
	IF_to_sources []IF_to_source

	IsImagesNodeExpanded bool

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

var _ AbstractType = (*Paragraph)(nil)
var _ TreeAbstractType = (*Paragraph)(nil)

// Image models an SVG diagram/figure or raster image (PNG/JPG) with a caption in a Book.
//
// gong:export
type Image struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:400 height:100
	Caption string

	Format ImageFormat

	//gong:text width:500 height:200
	SvgContent string

	//gong:text width:500 height:120
	Base64Content string

	// Reverse Multi-DSM hooks populated automatically when composed in a StageSet
	IF_to_sources []IF_to_source

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Image)(nil)

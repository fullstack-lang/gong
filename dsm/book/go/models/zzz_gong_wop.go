// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type Book_WOP struct {
	// insertion point

	Name string

	Subtitle string

	Authors string

	VersionInfo string

	Introduction string

	LogoSVG string

	IsChaptersNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	LayoutDirection LayoutDirection
}

func (from *Book) GongCopyBasicFields(to *Book) {
	// insertion point
	to.Name = from.Name
	to.Subtitle = from.Subtitle
	to.Authors = from.Authors
	to.VersionInfo = from.VersionInfo
	to.Introduction = from.Introduction
	to.LogoSVG = from.LogoSVG
	to.IsChaptersNodeExpanded = from.IsChaptersNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.LayoutDirection = from.LayoutDirection
}

type BookShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	IsLayoutDirectionDifferent bool
}

func (from *BookShape) GongCopyBasicFields(to *BookShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.IsLayoutDirectionDifferent = from.IsLayoutDirectionDifferent
}

type Chapter_WOP struct {
	// insertion point

	Name string

	PrefixCode string

	Summary string

	IsParagraphsNodeExpanded bool

	IsImagesNodeExpanded bool

	IsSubChaptersNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	LayoutDirection LayoutDirection
}

func (from *Chapter) GongCopyBasicFields(to *Chapter) {
	// insertion point
	to.Name = from.Name
	to.PrefixCode = from.PrefixCode
	to.Summary = from.Summary
	to.IsParagraphsNodeExpanded = from.IsParagraphsNodeExpanded
	to.IsImagesNodeExpanded = from.IsImagesNodeExpanded
	to.IsSubChaptersNodeExpanded = from.IsSubChaptersNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.LayoutDirection = from.LayoutDirection
}

type ChapterShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	IsLayoutDirectionDifferent bool
}

func (from *ChapterShape) GongCopyBasicFields(to *ChapterShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.IsLayoutDirectionDifferent = from.IsLayoutDirectionDifferent
}

type DiagramBook_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsChecked bool

	IsEditable_ bool

	IsShowPrefix bool

	IsShowPivotCorrespondences bool

	IsInAutoLayoutMode bool

	Width float64

	Height float64

	DefaultBoxWidth float64

	DefaultBoxHeigth float64

	IsBooksNodeExpanded bool

	IsChaptersNodeExpanded bool

	IsParagraphsNodeExpanded bool

	IsImagesNodeExpanded bool
}

func (from *DiagramBook) GongCopyBasicFields(to *DiagramBook) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsChecked = from.IsChecked
	to.IsEditable_ = from.IsEditable_
	to.IsShowPrefix = from.IsShowPrefix
	to.IsShowPivotCorrespondences = from.IsShowPivotCorrespondences
	to.IsInAutoLayoutMode = from.IsInAutoLayoutMode
	to.Width = from.Width
	to.Height = from.Height
	to.DefaultBoxWidth = from.DefaultBoxWidth
	to.DefaultBoxHeigth = from.DefaultBoxHeigth
	to.IsBooksNodeExpanded = from.IsBooksNodeExpanded
	to.IsChaptersNodeExpanded = from.IsChaptersNodeExpanded
	to.IsParagraphsNodeExpanded = from.IsParagraphsNodeExpanded
	to.IsImagesNodeExpanded = from.IsImagesNodeExpanded
}

type Image_WOP struct {
	// insertion point

	Name string

	Caption string

	Format ImageFormat

	SvgContent string

	Base64Content string

	ComputedPrefix string

	IsExpanded bool
}

func (from *Image) GongCopyBasicFields(to *Image) {
	// insertion point
	to.Name = from.Name
	to.Caption = from.Caption
	to.Format = from.Format
	to.SvgContent = from.SvgContent
	to.Base64Content = from.Base64Content
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type ImageShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	IsLayoutDirectionDifferent bool
}

func (from *ImageShape) GongCopyBasicFields(to *ImageShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.IsLayoutDirectionDifferent = from.IsLayoutDirectionDifferent
}

type Library_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsRootLibrary bool

	NbPixPerCharacter float64

	LogoSVGFile string

	IsSubLibrariesNodeExpanded bool

	IsBooksNodeExpanded bool

	IsImagesNodeExpanded bool

	IsDiagramsNodeExpanded bool
}

func (from *Library) GongCopyBasicFields(to *Library) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsRootLibrary = from.IsRootLibrary
	to.NbPixPerCharacter = from.NbPixPerCharacter
	to.LogoSVGFile = from.LogoSVGFile
	to.IsSubLibrariesNodeExpanded = from.IsSubLibrariesNodeExpanded
	to.IsBooksNodeExpanded = from.IsBooksNodeExpanded
	to.IsImagesNodeExpanded = from.IsImagesNodeExpanded
	to.IsDiagramsNodeExpanded = from.IsDiagramsNodeExpanded
}

type Paragraph_WOP struct {
	// insertion point

	Name string

	IsShowNameInMarkdown bool

	Style ParagraphStyle

	MarkdownText string

	IsImagesNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	LayoutDirection LayoutDirection
}

func (from *Paragraph) GongCopyBasicFields(to *Paragraph) {
	// insertion point
	to.Name = from.Name
	to.IsShowNameInMarkdown = from.IsShowNameInMarkdown
	to.Style = from.Style
	to.MarkdownText = from.MarkdownText
	to.IsImagesNodeExpanded = from.IsImagesNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.LayoutDirection = from.LayoutDirection
}

type ParagraphShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	IsLayoutDirectionDifferent bool
}

func (from *ParagraphShape) GongCopyBasicFields(to *ParagraphShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.IsLayoutDirectionDifferent = from.IsLayoutDirectionDifferent
}

// end of insertion point

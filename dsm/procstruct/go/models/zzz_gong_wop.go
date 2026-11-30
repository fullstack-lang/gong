// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type DataCorrespondence_WOP struct {
	// insertion point

	Name string

	MappingKind DataMappingKind

	TransformationRule string

	ComputedPrefix string

	IsExpanded bool
}

func (from *DataCorrespondence) GongCopyBasicFields(to *DataCorrespondence) {
	// insertion point
	*to = *from
}

type DataCorrespondenceShape_WOP struct {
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

func (from *DataCorrespondenceShape) GongCopyBasicFields(to *DataCorrespondenceShape) {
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

type DiagramProcstruct_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsChecked bool

	IsEditable_ bool

	IsShowPrefix bool

	IsInAutoLayoutMode bool

	Width float64

	Height float64

	DefaultBoxWidth float64

	DefaultBoxHeigth float64

	IsResourceAllocationsNodeExpanded bool

	IsDataCorrespondencesNodeExpanded bool
}

func (from *DiagramProcstruct) GongCopyBasicFields(to *DiagramProcstruct) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsChecked = from.IsChecked
	to.IsEditable_ = from.IsEditable_
	to.IsShowPrefix = from.IsShowPrefix
	to.IsInAutoLayoutMode = from.IsInAutoLayoutMode
	to.Width = from.Width
	to.Height = from.Height
	to.DefaultBoxWidth = from.DefaultBoxWidth
	to.DefaultBoxHeigth = from.DefaultBoxHeigth
	to.IsResourceAllocationsNodeExpanded = from.IsResourceAllocationsNodeExpanded
	to.IsDataCorrespondencesNodeExpanded = from.IsDataCorrespondencesNodeExpanded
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

	IsResourceAllocationsNodeExpanded bool

	IsDataCorrespondencesNodeExpanded bool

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
	to.IsResourceAllocationsNodeExpanded = from.IsResourceAllocationsNodeExpanded
	to.IsDataCorrespondencesNodeExpanded = from.IsDataCorrespondencesNodeExpanded
	to.IsDiagramsNodeExpanded = from.IsDiagramsNodeExpanded
}

type ResourceAllocation_WOP struct {
	// insertion point

	Name string

	Role AllocationRole

	Rationale string

	ComputedPrefix string

	IsExpanded bool
}

func (from *ResourceAllocation) GongCopyBasicFields(to *ResourceAllocation) {
	// insertion point
	*to = *from
}

type ResourceAllocationShape_WOP struct {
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

func (from *ResourceAllocationShape) GongCopyBasicFields(to *ResourceAllocationShape) {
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

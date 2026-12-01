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

type DiagramArchi_WOP struct {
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

	IsProcessElementsNodeExpanded bool

	IsResourceAllocationsNodeExpanded bool

	IsDataCorrespondencesNodeExpanded bool

	IsStructureElementsNodeExpanded bool
}

func (from *DiagramArchi) GongCopyBasicFields(to *DiagramArchi) {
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
	to.IsProcessElementsNodeExpanded = from.IsProcessElementsNodeExpanded
	to.IsResourceAllocationsNodeExpanded = from.IsResourceAllocationsNodeExpanded
	to.IsDataCorrespondencesNodeExpanded = from.IsDataCorrespondencesNodeExpanded
	to.IsStructureElementsNodeExpanded = from.IsStructureElementsNodeExpanded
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

	IsStructureToProcessNodeExpanded bool

	IsProcessToStructureNodeExpanded bool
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
	to.IsStructureToProcessNodeExpanded = from.IsStructureToProcessNodeExpanded
	to.IsProcessToStructureNodeExpanded = from.IsProcessToStructureNodeExpanded
}

type ProcessDataShape_WOP struct {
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

func (from *ProcessDataShape) GongCopyBasicFields(to *ProcessDataShape) {
	// insertion point
	*to = *from
}

type ProcessParticipantShape_WOP struct {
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

func (from *ProcessParticipantShape) GongCopyBasicFields(to *ProcessParticipantShape) {
	// insertion point
	*to = *from
}

type ProcessResourceShape_WOP struct {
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

func (from *ProcessResourceShape) GongCopyBasicFields(to *ProcessResourceShape) {
	// insertion point
	*to = *from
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

type StructureDataShape_WOP struct {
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

func (from *StructureDataShape) GongCopyBasicFields(to *StructureDataShape) {
	// insertion point
	*to = *from
}

type StructurePartShape_WOP struct {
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

func (from *StructurePartShape) GongCopyBasicFields(to *StructurePartShape) {
	// insertion point
	*to = *from
}

type StructureSystemShape_WOP struct {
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

func (from *StructureSystemShape) GongCopyBasicFields(to *StructureSystemShape) {
	// insertion point
	*to = *from
}

// end of insertion point

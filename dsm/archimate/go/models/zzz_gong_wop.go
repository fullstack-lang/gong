// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type ArchimateElement_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	Layer ArchimateLayer

	ElementType ElementType

	JunctionType JunctionType

	Specialization string

	Documentation string

	ComputedPrefix string

	IsExpanded bool

	IsPropertiesNodeExpanded bool
}

func (from *ArchimateElement) GongCopyBasicFields(to *ArchimateElement) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.Layer = from.Layer
	to.ElementType = from.ElementType
	to.JunctionType = from.JunctionType
	to.Specialization = from.Specialization
	to.Documentation = from.Documentation
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsPropertiesNodeExpanded = from.IsPropertiesNodeExpanded
}

type ConnectionShape_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	Label string

	Documentation string

	IsOrthogonal bool

	LineStyle int

	TextPosition int

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *ConnectionShape) GongCopyBasicFields(to *ConnectionShape) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.Label = from.Label
	to.Documentation = from.Documentation
	to.IsOrthogonal = from.IsOrthogonal
	to.LineStyle = from.LineStyle
	to.TextPosition = from.TextPosition
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type ControlPointShape_WOP struct {
	// insertion point

	Name string

	AbsX float64

	AbsY float64

	HasAbsCoords bool

	X_Relative float64

	Y_Relative float64

	IsStartShapeTheClosestShape bool
}

func (from *ControlPointShape) GongCopyBasicFields(to *ControlPointShape) {
	// insertion point
	*to = *from
}

type Diagram_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	DiagramKind DiagramKind

	Viewpoint ArchimateViewpoint

	ConnectionRouterType string

	Background int

	Documentation string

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

	IsStrategyNodeExpanded bool

	IsBusinessNodeExpanded bool

	IsApplicationNodeExpanded bool

	IsTechnologyNodeExpanded bool

	IsPhysicalNodeExpanded bool

	IsMotivationNodeExpanded bool

	IsImplementationNodeExpanded bool

	IsOtherNodeExpanded bool

	IsRelationshipsNodeExpanded bool

	IsAnnotationsNodeExpanded bool
}

func (from *Diagram) GongCopyBasicFields(to *Diagram) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.DiagramKind = from.DiagramKind
	to.Viewpoint = from.Viewpoint
	to.ConnectionRouterType = from.ConnectionRouterType
	to.Background = from.Background
	to.Documentation = from.Documentation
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
	to.IsStrategyNodeExpanded = from.IsStrategyNodeExpanded
	to.IsBusinessNodeExpanded = from.IsBusinessNodeExpanded
	to.IsApplicationNodeExpanded = from.IsApplicationNodeExpanded
	to.IsTechnologyNodeExpanded = from.IsTechnologyNodeExpanded
	to.IsPhysicalNodeExpanded = from.IsPhysicalNodeExpanded
	to.IsMotivationNodeExpanded = from.IsMotivationNodeExpanded
	to.IsImplementationNodeExpanded = from.IsImplementationNodeExpanded
	to.IsOtherNodeExpanded = from.IsOtherNodeExpanded
	to.IsRelationshipsNodeExpanded = from.IsRelationshipsNodeExpanded
	to.IsAnnotationsNodeExpanded = from.IsAnnotationsNodeExpanded
}

type DiagramGroupShape_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	Label string

	Documentation string

	BorderType int

	TextAlignment int

	TextPosition int

	IsLocked bool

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
}

func (from *DiagramGroupShape) GongCopyBasicFields(to *DiagramGroupShape) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.Label = from.Label
	to.Documentation = from.Documentation
	to.BorderType = from.BorderType
	to.TextAlignment = from.TextAlignment
	to.TextPosition = from.TextPosition
	to.IsLocked = from.IsLocked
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
}

type DiagramNoteShape_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	VisualKind VisualNoteKind

	Content string

	Notes string

	BorderType int

	TextAlignment int

	TextPosition int

	IsLocked bool

	ImagePath string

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
}

func (from *DiagramNoteShape) GongCopyBasicFields(to *DiagramNoteShape) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.VisualKind = from.VisualKind
	to.Content = from.Content
	to.Notes = from.Notes
	to.BorderType = from.BorderType
	to.TextAlignment = from.TextAlignment
	to.TextPosition = from.TextPosition
	to.IsLocked = from.IsLocked
	to.ImagePath = from.ImagePath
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
}

type ElementShape_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	TextAlignment int

	TextPosition int

	FigureType int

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

func (from *ElementShape) GongCopyBasicFields(to *ElementShape) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.TextAlignment = from.TextAlignment
	to.TextPosition = from.TextPosition
	to.FigureType = from.FigureType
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

type Folder_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	FolderType FolderType

	Documentation string

	ComputedPrefix string

	IsExpanded bool

	IsPropertiesNodeExpanded bool
}

func (from *Folder) GongCopyBasicFields(to *Folder) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.FolderType = from.FolderType
	to.Documentation = from.Documentation
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsPropertiesNodeExpanded = from.IsPropertiesNodeExpanded
}

type Library_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	Version string

	Purpose string

	ComputedPrefix string

	IsExpanded bool

	IsRootLibrary bool

	NbPixPerCharacter float64

	LogoSVGFile string

	IsSubLibrariesNodeExpanded bool

	IsFoldersNodeExpanded bool

	IsElementsNodeExpanded bool

	IsRelationshipsNodeExpanded bool

	IsDiagramsNodeExpanded bool

	IsPropertiesNodeExpanded bool
}

func (from *Library) GongCopyBasicFields(to *Library) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.Version = from.Version
	to.Purpose = from.Purpose
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsRootLibrary = from.IsRootLibrary
	to.NbPixPerCharacter = from.NbPixPerCharacter
	to.LogoSVGFile = from.LogoSVGFile
	to.IsSubLibrariesNodeExpanded = from.IsSubLibrariesNodeExpanded
	to.IsFoldersNodeExpanded = from.IsFoldersNodeExpanded
	to.IsElementsNodeExpanded = from.IsElementsNodeExpanded
	to.IsRelationshipsNodeExpanded = from.IsRelationshipsNodeExpanded
	to.IsDiagramsNodeExpanded = from.IsDiagramsNodeExpanded
	to.IsPropertiesNodeExpanded = from.IsPropertiesNodeExpanded
}

type Property_WOP struct {
	// insertion point

	Name string

	Value string

	ComputedPrefix string

	IsExpanded bool
}

func (from *Property) GongCopyBasicFields(to *Property) {
	// insertion point
	*to = *from
}

type Relationship_WOP struct {
	// insertion point

	Name string

	ArchimateID string

	RelationshipType RelationshipType

	AccessType AccessType

	InfluenceStrength string

	IsDirected bool

	Specialization string

	Documentation string

	ComputedPrefix string

	IsExpanded bool

	IsPropertiesNodeExpanded bool
}

func (from *Relationship) GongCopyBasicFields(to *Relationship) {
	// insertion point
	to.Name = from.Name
	to.ArchimateID = from.ArchimateID
	to.RelationshipType = from.RelationshipType
	to.AccessType = from.AccessType
	to.InfluenceStrength = from.InfluenceStrength
	to.IsDirected = from.IsDirected
	to.Specialization = from.Specialization
	to.Documentation = from.Documentation
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsPropertiesNodeExpanded = from.IsPropertiesNodeExpanded
}

// end of insertion point

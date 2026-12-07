// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type AttributeDefinition_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	IsEditable bool

	MultiValued bool

	DefaultValue string

	ShowInTable bool

	ShowInTitle bool

	ShowInSubject bool

	Rank int

	ComputedPrefix string

	IsExpanded bool
}

func (from *AttributeDefinition) GongCopyBasicFields(to *AttributeDefinition) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.IsEditable = from.IsEditable
	to.MultiValued = from.MultiValued
	to.DefaultValue = from.DefaultValue
	to.ShowInTable = from.ShowInTable
	to.ShowInTitle = from.ShowInTitle
	to.ShowInSubject = from.ShowInSubject
	to.Rank = from.Rank
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type AttributeValue_WOP struct {
	// insertion point

	Name string

	StringValue string

	XHTMLValue string

	IntValue int

	RealValue float64

	BoolValue bool

	DateValue string

	ComputedPrefix string

	IsExpanded bool
}

func (from *AttributeValue) GongCopyBasicFields(to *AttributeValue) {
	// insertion point
	to.Name = from.Name
	to.StringValue = from.StringValue
	to.XHTMLValue = from.XHTMLValue
	to.IntValue = from.IntValue
	to.RealValue = from.RealValue
	to.BoolValue = from.BoolValue
	to.DateValue = from.DateValue
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type DatatypeDefinition_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	Kind DatatypeKind

	MaxLength int

	Min int

	Max int

	Accuracy int

	ComputedPrefix string

	IsExpanded bool
}

func (from *DatatypeDefinition) GongCopyBasicFields(to *DatatypeDefinition) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.Kind = from.Kind
	to.MaxLength = from.MaxLength
	to.Min = from.Min
	to.Max = from.Max
	to.Accuracy = from.Accuracy
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type DiagramReq_WOP struct {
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

	IsSpecObjectsNodeExpanded bool

	IsSpecRelationsNodeExpanded bool
}

func (from *DiagramReq) GongCopyBasicFields(to *DiagramReq) {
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
	to.IsSpecObjectsNodeExpanded = from.IsSpecObjectsNodeExpanded
	to.IsSpecRelationsNodeExpanded = from.IsSpecRelationsNodeExpanded
}

type EnumValue_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	Key int

	OtherContent string

	ComputedPrefix string

	IsExpanded bool
}

func (from *EnumValue) GongCopyBasicFields(to *EnumValue) {
	// insertion point
	*to = *from
}

type Library_WOP struct {
	// insertion point

	Name string

	Description string

	Identifier string

	Title string

	Comment string

	CreationTime string

	RepositoryID string

	ReqIFToolID string

	ReqIFVersion string

	SourceToolID string

	ComputedPrefix string

	IsExpanded bool

	IsRootLibrary bool

	NbPixPerCharacter float64

	LogoSVGFile string

	IsSubLibrariesNodeExpanded bool

	IsSpecificationsNodeExpanded bool

	IsSpecObjectsNodeExpanded bool

	IsSpecRelationsNodeExpanded bool

	IsSpecTypesNodeExpanded bool

	IsDatatypesNodeExpanded bool

	IsDiagramsNodeExpanded bool
}

func (from *Library) GongCopyBasicFields(to *Library) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.Identifier = from.Identifier
	to.Title = from.Title
	to.Comment = from.Comment
	to.CreationTime = from.CreationTime
	to.RepositoryID = from.RepositoryID
	to.ReqIFToolID = from.ReqIFToolID
	to.ReqIFVersion = from.ReqIFVersion
	to.SourceToolID = from.SourceToolID
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsRootLibrary = from.IsRootLibrary
	to.NbPixPerCharacter = from.NbPixPerCharacter
	to.LogoSVGFile = from.LogoSVGFile
	to.IsSubLibrariesNodeExpanded = from.IsSubLibrariesNodeExpanded
	to.IsSpecificationsNodeExpanded = from.IsSpecificationsNodeExpanded
	to.IsSpecObjectsNodeExpanded = from.IsSpecObjectsNodeExpanded
	to.IsSpecRelationsNodeExpanded = from.IsSpecRelationsNodeExpanded
	to.IsSpecTypesNodeExpanded = from.IsSpecTypesNodeExpanded
	to.IsDatatypesNodeExpanded = from.IsDatatypesNodeExpanded
	to.IsDiagramsNodeExpanded = from.IsDiagramsNodeExpanded
}

type SpecHierarchy_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	IsEditable bool

	IsTableInternal bool

	IsChildrenNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *SpecHierarchy) GongCopyBasicFields(to *SpecHierarchy) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.IsEditable = from.IsEditable
	to.IsTableInternal = from.IsTableInternal
	to.IsChildrenNodeExpanded = from.IsChildrenNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type SpecObject_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	PUID string

	ChapterName string

	Text string

	ComputedPrefix string

	IsExpanded bool

	LayoutDirection LayoutDirection
}

func (from *SpecObject) GongCopyBasicFields(to *SpecObject) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.PUID = from.PUID
	to.ChapterName = from.ChapterName
	to.Text = from.Text
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.LayoutDirection = from.LayoutDirection
}

type SpecObjectShape_WOP struct {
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

func (from *SpecObjectShape) GongCopyBasicFields(to *SpecObjectShape) {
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

type SpecObjectType_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	IsNodeExpanded bool

	ShowIdentifier bool

	ShowName bool

	ShowRelations bool

	IsHeading bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *SpecObjectType) GongCopyBasicFields(to *SpecObjectType) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.IsNodeExpanded = from.IsNodeExpanded
	to.ShowIdentifier = from.ShowIdentifier
	to.ShowName = from.ShowName
	to.ShowRelations = from.ShowRelations
	to.IsHeading = from.IsHeading
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type SpecRelation_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	ComputedPrefix string

	IsExpanded bool
}

func (from *SpecRelation) GongCopyBasicFields(to *SpecRelation) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type SpecRelationShape_WOP struct {
	// insertion point

	Name string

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

func (from *SpecRelationShape) GongCopyBasicFields(to *SpecRelationShape) {
	// insertion point
	to.Name = from.Name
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

type SpecRelationType_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	ComputedPrefix string

	IsExpanded bool
}

func (from *SpecRelationType) GongCopyBasicFields(to *SpecRelationType) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type Specification_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	IsChildrenNodeExpanded bool

	IsNodeExpanded bool

	IsSelected bool

	IsWithHeadingNumbering bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Specification) GongCopyBasicFields(to *Specification) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.IsChildrenNodeExpanded = from.IsChildrenNodeExpanded
	to.IsNodeExpanded = from.IsNodeExpanded
	to.IsSelected = from.IsSelected
	to.IsWithHeadingNumbering = from.IsWithHeadingNumbering
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type SpecificationType_WOP struct {
	// insertion point

	Name string

	Identifier string

	Description string

	LastChange string

	ComputedPrefix string

	IsExpanded bool
}

func (from *SpecificationType) GongCopyBasicFields(to *SpecificationType) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Description = from.Description
	to.LastChange = from.LastChange
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

// end of insertion point

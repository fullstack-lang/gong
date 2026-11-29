// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type AttributeShape_WOP struct {
	// insertion point

	Name string

	IdentifierMeta any

	FieldTypeAsString string

	Structname string

	Fieldtypename string

	IsHidden bool
}

func (from *AttributeShape) GongCopyBasicFields(to *AttributeShape) {
	// insertion point
	*to = *from
}

type Classdiagram_WOP struct {
	// insertion point

	Name string

	Description string

	IsIncludedInStaticWebSite bool

	ShowNbInstances bool

	ShowMultiplicity bool

	ShowLinkNames bool

	IsInRenameMode bool

	IsExpanded bool

	NodeGongStructsIsExpanded bool

	NodeGongStructNodeExpansion string

	NodeGongInterfacesIsExpanded bool

	NodeGongInterfaceNodeExpansion string

	NodeGongEnumsIsExpanded bool

	NodeGongEnumNodeExpansion string

	NodeGongNotesIsExpanded bool

	NodeGongNoteNodeExpansion string
}

func (from *Classdiagram) GongCopyBasicFields(to *Classdiagram) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.IsIncludedInStaticWebSite = from.IsIncludedInStaticWebSite
	to.ShowNbInstances = from.ShowNbInstances
	to.ShowMultiplicity = from.ShowMultiplicity
	to.ShowLinkNames = from.ShowLinkNames
	to.IsInRenameMode = from.IsInRenameMode
	to.IsExpanded = from.IsExpanded
	to.NodeGongStructsIsExpanded = from.NodeGongStructsIsExpanded
	to.NodeGongStructNodeExpansion = from.NodeGongStructNodeExpansion
	to.NodeGongInterfacesIsExpanded = from.NodeGongInterfacesIsExpanded
	to.NodeGongInterfaceNodeExpansion = from.NodeGongInterfaceNodeExpansion
	to.NodeGongEnumsIsExpanded = from.NodeGongEnumsIsExpanded
	to.NodeGongEnumNodeExpansion = from.NodeGongEnumNodeExpansion
	to.NodeGongNotesIsExpanded = from.NodeGongNotesIsExpanded
	to.NodeGongNoteNodeExpansion = from.NodeGongNoteNodeExpansion
}

type DiagramPackage_WOP struct {
	// insertion point

	Name string

	Path string

	GongModelPath string

	AbsolutePathToDiagramPackage string
}

func (from *DiagramPackage) GongCopyBasicFields(to *DiagramPackage) {
	// insertion point
	to.Name = from.Name
	to.Path = from.Path
	to.GongModelPath = from.GongModelPath
	to.AbsolutePathToDiagramPackage = from.AbsolutePathToDiagramPackage
}

type GongEnumShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IdentifierMeta any

	IsExpanded bool
}

func (from *GongEnumShape) GongCopyBasicFields(to *GongEnumShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IdentifierMeta = from.IdentifierMeta
	to.IsExpanded = from.IsExpanded
}

type GongEnumValueShape_WOP struct {
	// insertion point

	Name string

	IdentifierMeta any

	IsHidden bool
}

func (from *GongEnumValueShape) GongCopyBasicFields(to *GongEnumValueShape) {
	// insertion point
	*to = *from
}

type GongInterfaceMethodShape_WOP struct {
	// insertion point

	Name string

	Signature string

	IsHidden bool
}

func (from *GongInterfaceMethodShape) GongCopyBasicFields(to *GongInterfaceMethodShape) {
	// insertion point
	*to = *from
}

type GongInterfaceShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IdentifierMeta any

	IsExpanded bool
}

func (from *GongInterfaceShape) GongCopyBasicFields(to *GongInterfaceShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IdentifierMeta = from.IdentifierMeta
	to.IsExpanded = from.IsExpanded
}

type GongNoteLinkShape_WOP struct {
	// insertion point

	Name string

	Identifier string

	Type NoteShapeLinkType

	IsHidden bool
}

func (from *GongNoteLinkShape) GongCopyBasicFields(to *GongNoteLinkShape) {
	// insertion point
	*to = *from
}

type GongNoteShape_WOP struct {
	// insertion point

	Name string

	Identifier string

	Body string

	BodyHTML string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	Matched bool

	IsExpanded bool
}

func (from *GongNoteShape) GongCopyBasicFields(to *GongNoteShape) {
	// insertion point
	to.Name = from.Name
	to.Identifier = from.Identifier
	to.Body = from.Body
	to.BodyHTML = from.BodyHTML
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.Matched = from.Matched
	to.IsExpanded = from.IsExpanded
}

type GongStructShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IdentifierMeta any

	IsSelected bool
}

func (from *GongStructShape) GongCopyBasicFields(to *GongStructShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IdentifierMeta = from.IdentifierMeta
	to.IsSelected = from.IsSelected
}

type ImplementsLinkShape_WOP struct {
	// insertion point

	Name string

	IdentifierMeta any

	InterfaceIdentifierMeta any

	StartOrientation OrientationType

	StartRatio float64

	EndOrientation OrientationType

	EndRatio float64

	CornerOffsetRatio float64

	IsHidden bool
}

func (from *ImplementsLinkShape) GongCopyBasicFields(to *ImplementsLinkShape) {
	// insertion point
	*to = *from
}

type LinkShape_WOP struct {
	// insertion point

	Name string

	IdentifierMeta any

	FieldTypeIdentifierMeta any

	FieldOffsetX float64

	FieldOffsetY float64

	TargetMultiplicity MultiplicityType

	TargetMultiplicityOffsetX float64

	TargetMultiplicityOffsetY float64

	SourceMultiplicity MultiplicityType

	SourceMultiplicityOffsetX float64

	SourceMultiplicityOffsetY float64

	X float64

	Y float64

	StartOrientation OrientationType

	StartRatio float64

	EndOrientation OrientationType

	EndRatio float64

	CornerOffsetRatio float64

	IsHidden bool
}

func (from *LinkShape) GongCopyBasicFields(to *LinkShape) {
	// insertion point
	*to = *from
}

// end of insertion point

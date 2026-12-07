package models

// IF_to_allocation is a reverse Multi-DSM hook allowing downstream architecture DSMs
// to allocate SpecObjects (requirements) to Systems/Parts without circular imports.
type IF_to_allocation interface {
	GetName() string
}

// IF_to_verification is a reverse Multi-DSM hook allowing downstream V&V DSMs
// to link verification/test cases back to SpecObjects without circular imports.
type IF_to_verification interface {
	GetName() string
	GetVerificationMethod() string
}

// DatatypeKind enumerates the 7 standard OMG ReqIF 1.2 DATATYPE-DEFINITION kinds.
type DatatypeKind string

const (
	DATATYPE_STRING      DatatypeKind = "STRING"
	DATATYPE_XHTML       DatatypeKind = "XHTML"
	DATATYPE_INTEGER     DatatypeKind = "INTEGER"
	DATATYPE_REAL        DatatypeKind = "REAL"
	DATATYPE_BOOLEAN     DatatypeKind = "BOOLEAN"
	DATATYPE_DATE        DatatypeKind = "DATE"
	DATATYPE_ENUMERATION DatatypeKind = "ENUMERATION"
)

// gong:export
type DatatypeDefinition struct {
	//gong:text
	Name string

	Identifier string

	//gong:text width:350 height:100
	Description string
	LastChange  string

	Kind DatatypeKind

	MaxLength int
	Min       int
	Max       int
	Accuracy  int

	SpecifiedValues []*EnumValue

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*DatatypeDefinition)(nil)

// gong:export
type EnumValue struct {
	//gong:text
	Name string

	Identifier   string
	Description  string
	LastChange   string
	Key          int
	OtherContent string

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*EnumValue)(nil)

// gong:export
type AttributeDefinition struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	Datatype     *DatatypeDefinition
	IsEditable   bool
	MultiValued  bool
	DefaultValue string

	// Rendering configuration for app/reqif
	ShowInTable   bool
	ShowInTitle   bool
	ShowInSubject bool
	Rank          int

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*AttributeDefinition)(nil)

// gong:export
type SpecObjectType struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	SpecAttributes []*AttributeDefinition

	// Rendering configuration for app/reqif
	IsNodeExpanded bool
	ShowIdentifier bool
	ShowName       bool
	ShowRelations  bool
	IsHeading      bool

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*SpecObjectType)(nil)

// gong:export
type SpecificationType struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	SpecAttributes []*AttributeDefinition

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*SpecificationType)(nil)

// gong:export
type SpecRelationType struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	SpecAttributes []*AttributeDefinition

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*SpecRelationType)(nil)

// SpecObject models an OMG ReqIF SPEC-OBJECT (requirement, heading, or information item).
//
// gong:export
type SpecObject struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	Type *SpecObjectType

	// Standard ReqIF convenience attributes (exported into VALUES alongside custom Values)
	PUID        string
	ChapterName string

	//gong:text width:500 height:180
	Text string

	Values []*AttributeValue

	// Reverse Multi-DSM interfaces populated automatically when composed in a StageSet
	IF_to_allocations   []IF_to_allocation
	IF_to_verifications []IF_to_verification

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

var _ AbstractType = (*SpecObject)(nil)
var _ TreeAbstractType = (*SpecObject)(nil)

// AttributeValue models an OMG ReqIF ATTRIBUTE-VALUE-* entry inside VALUES.
type AttributeValue struct {
	//gong:text
	Name string

	Definition *AttributeDefinition

	StringValue string

	//gong:text width:400 height:140
	XHTMLValue string

	IntValue   int
	RealValue  float64
	BoolValue  bool
	DateValue  string
	EnumValues []*EnumValue

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*AttributeValue)(nil)

// SpecRelation models an OMG ReqIF SPEC-RELATION directed link between two SpecObjects.
//
// gong:export
type SpecRelation struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	Type   *SpecRelationType
	Source *SpecObject
	Target *SpecObject

	Values []*AttributeValue

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*SpecRelation)(nil)

// Specification models an OMG ReqIF SPECIFICATION document/module organizing SpecHierarchy trees.
//
// gong:export
type Specification struct {
	//gong:text
	Name string

	Identifier  string
	Description string
	LastChange  string

	Type     *SpecificationType
	Children []*SpecHierarchy
	Values   []*AttributeValue

	IsChildrenNodeExpanded      bool
	ChildrenWhoseNodeIsExpanded []*SpecHierarchy

	// Rendering configuration for app/reqif
	IsNodeExpanded         bool
	IsSelected             bool
	IsWithHeadingNumbering bool

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Specification)(nil)

// SpecHierarchy models a recursive OMG ReqIF SPEC-HIERARCHY node pointing to a SpecObject.
//
// gong:export
type SpecHierarchy struct {
	//gong:text
	Name string

	Identifier      string
	Description     string
	LastChange      string
	IsEditable      bool
	IsTableInternal bool

	Object   *SpecObject
	Children []*SpecHierarchy

	IsChildrenNodeExpanded      bool
	ChildrenWhoseNodeIsExpanded []*SpecHierarchy

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*SpecHierarchy)(nil)

package models

// Property stores a key-value metadata pair attached to an ArchiMate model, folder, element,
// relationship, view, or visual diagram object.
//
// gong:export
type Property struct {
	//gong:text
	Name string

	//gong:text width:360 height:80
	Value string

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Property)(nil)

// Folder models Archi's hierarchical organization tree (Strategy, Business, Application,
// Technology & Physical, Motivation, Implementation & Migration, Other, Relations, Views, and user subfolders).
//
// gong:export
type Folder struct {
	//gong:text
	Name string

	ArchimateID string
	FolderType  FolderType

	//gong:text width:400 height:110
	Documentation string

	SubFolders    []*Folder
	Elements      []*ArchimateElement
	Relationships []*Relationship
	Diagrams      []*Diagram
	Properties    []*Property

	LibraryAbstractFields
	AbstractTypeFields

	SubFoldersWhoseNodeIsExpanded    []*Folder
	ElementsWhoseNodeIsExpanded      []*ArchimateElement
	RelationshipsWhoseNodeIsExpanded []*Relationship
	DiagramsWhoseNodeIsExpanded      []*Diagram
	IsPropertiesNodeExpanded         bool
}

var _ AbstractType = (*Folder)(nil)

// ArchimateElement represents any ArchiMate 3.2 model element across all layers
// (Strategy, Business, Application, Technology, Physical, Motivation, Implementation & Migration, and Other).
//
// gong:export
type ArchimateElement struct {
	//gong:text
	Name string

	ArchimateID    string
	Layer          ArchimateLayer
	ElementType    ElementType
	JunctionType   JunctionType
	Specialization string

	//gong:text width:400 height:120
	Documentation string

	Properties []*Property

	LibraryAbstractFields
	AbstractTypeFields

	IsPropertiesNodeExpanded bool
}

var _ AbstractType = (*ArchimateElement)(nil)

// Relationship represents an ArchiMate 3.2 semantic relationship connecting two model concepts.
//
// gong:export
type Relationship struct {
	//gong:text
	Name string

	ArchimateID      string
	RelationshipType RelationshipType

	Source *ArchimateElement
	Target *ArchimateElement

	// ArchiMate 3.x permits relationships whose source or target is another Relationship.
	SourceRelationship *Relationship
	TargetRelationship *Relationship

	AccessType        AccessType
	InfluenceStrength string
	IsDirected        bool
	Specialization    string

	//gong:text width:400 height:110
	Documentation string

	Properties []*Property

	LibraryAbstractFields
	AbstractTypeFields

	IsPropertiesNodeExpanded bool
}

var _ AbstractType = (*Relationship)(nil)

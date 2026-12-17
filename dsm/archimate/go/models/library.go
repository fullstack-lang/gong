package models

// Library represents the root ArchiMate 3.2 model repository (or a composable sub-library).
type Library struct {
	//gong:text
	Name string

	ArchimateID string
	Version     string

	//gong:text width:420 height:140
	Purpose string

	LibraryAbstractFields
	AbstractTypeFields

	SubLibraries  []*Library
	Folders       []*Folder
	Elements      []*ArchimateElement
	Relationships []*Relationship
	Diagrams      []*Diagram
	Properties    []*Property

	// Mandatory DSM technical fields
	IsRootLibrary     bool
	objects           []AbstractType
	NbPixPerCharacter float64

	//gong:width 600 gong:height 300
	LogoSVGFile string

	// UX tree expansion state
	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	IsFoldersNodeExpanded      bool
	FoldersWhoseNodeIsExpanded []*Folder

	IsElementsNodeExpanded      bool
	ElementsWhoseNodeIsExpanded []*ArchimateElement

	IsRelationshipsNodeExpanded      bool
	RelationshipsWhoseNodeIsExpanded []*Relationship

	IsDiagramsNodeExpanded      bool
	DiagramsWhoseNodeIsExpanded []*Diagram

	IsPropertiesNodeExpanded bool
}

var _ AbstractType = (*Library)(nil)

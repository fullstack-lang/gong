package models

type Library struct {
	//gong:text
	Name string

	//gong:text width:400 height:120
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	SubLibraries        []*Library
	ResourceAllocations []*ResourceAllocation
	DataCorrespondences []*DataCorrespondence
	Diagrams            []*DiagramArchi

	// Mandatory DSM technical fields
	IsRootLibrary     bool
	objects           []AbstractType
	NbPixPerCharacter float64

	//gong:width 600 gong:height 300
	LogoSVGFile string

	// UX tree expansion state
	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	IsResourceAllocationsNodeExpanded      bool
	ResourceAllocationsWhoseNodeIsExpanded []*ResourceAllocation

	IsDataCorrespondencesNodeExpanded      bool
	DataCorrespondencesWhoseNodeIsExpanded []*DataCorrespondence

	IsDiagramsNodeExpanded      bool
	DiagramsWhoseNodeIsExpanded []*DiagramArchi

	IsStructureToProcessNodeExpanded bool
	IsProcessToStructureNodeExpanded bool
}

var _ AbstractType = (*Library)(nil)

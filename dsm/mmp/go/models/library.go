package models

type Library struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:400 height:120
	Description string

	Language MmpLanguage

	LibraryAbstractFields
	AbstractTypeFields

	SubLibraries           []*Library
	CaptureConceptSets     []*CaptureConceptSet
	ContentCorrespondences []*ContentCorrespondence
	DiagramCorrespondences []*DiagramCorrespondence
	Diagrams               []*DiagramMmp

	// Mandatory DSM technical fields
	IsRootLibrary     bool
	objects           []AbstractType
	NbPixPerCharacter float64

	//gong:width 600 gong:height 300
	LogoSVGFile string

	// UX tree expansion state
	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	IsConceptSetsNodeExpanded bool

	IsContentCorrespondencesNodeExpanded      bool
	ContentCorrespondencesWhoseNodeIsExpanded []*ContentCorrespondence

	IsDiagramCorrespondencesNodeExpanded      bool
	DiagramCorrespondencesWhoseNodeIsExpanded []*DiagramCorrespondence

	IsDiagramsNodeExpanded      bool
	DiagramsWhoseNodeIsExpanded []*DiagramMmp

	IsCaptureToBookNodeExpanded bool
	IsBookToCaptureNodeExpanded bool
}

var _ AbstractType = (*Library)(nil)

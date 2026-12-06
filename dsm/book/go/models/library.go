package models

type Library struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:400 height:120
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	SubLibraries []*Library
	Books        []*Book
	Images       []*Image
	Diagrams     []*DiagramBook

	// Mandatory DSM technical fields
	IsRootLibrary     bool
	objects           []AbstractType
	NbPixPerCharacter float64

	//gong:width 600 gong:height 300
	LogoSVGFile string

	// UX tree expansion state
	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	IsBooksNodeExpanded      bool
	BooksWhoseNodeIsExpanded []*Book

	IsImagesNodeExpanded      bool
	ImagesWhoseNodeIsExpanded []*Image

	IsDiagramsNodeExpanded      bool
	DiagramsWhoseNodeIsExpanded []*DiagramBook
}

var _ AbstractType = (*Library)(nil)

package models

type Library struct {

	// DSM mandatory
	//gong:text
	Name string

	SubLibraries []*Library

	NbPixPerCharacter float64 // stored at the root Library only

	//gong:width 600 gong:height 300
	LogoSVGFile string // the content of the logo file, used for the static site generation

	LibraryAbstractFields
	AbstractTypeFields

	// There is one and only one root library per stage.
	IsRootLibrary bool

	// DSM specific
	Diagrams []*Diagram

	objects []AbstractType

	// DSM specific fields
	RootStateMachines               []*StateMachine
	IsStateMachinesNodeExpanded     bool
	StateMachinesWhoseNodeIsExpanded []*StateMachine

	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	// temporary persistance of the library expand status.
	IsExpandedTmp bool

	Roles               []*Role
	IsRolesNodeExpanded bool

	MessageTypes               []*MessageType
	IsMessageTypesNodeExpanded bool
}

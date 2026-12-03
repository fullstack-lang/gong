package models

type Library struct {
	//gong:text
	Name string

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	SubLibraries        []*Library
	RootSystems         []*System
	RootComplexitys     []*Complexity
	RootPerformances    []*Performance
	RootEfforts         []*Effort
	RootCompareAnalysis []*CompareAnalysis
	RootNotes           []*Note


	/*
	 technical fields further
	*/

	// There is one and only one root library per stage.
	IsRootLibrary bool

	// DSM specifc
	objects []AbstractType

	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	NbPixPerCharacter float64 // stored at the root Library only

	//gong:width 600 gong:height 300
	LogoSVGFile string // the content of the logo file, used for the static site generation

	// DSM specific fields

	IsSystemsNodeExpanded      bool
	SystemsWhoseNodeIsExpanded []*System

	IsComplexitysNodeExpanded      bool
	ComplexitysWhoseNodeIsExpanded []*Complexity

	IsPerformancesNodeExpanded      bool
	PerformancesWhoseNodeIsExpanded []*Performance

	IsEffortsNodeExpanded      bool
	EffortsWhoseNodeIsExpanded []*Effort

	IsCompareAnalysisNodeExpanded      bool
	CompareAnalysisWhoseNodeIsExpanded []*CompareAnalysis

	IsNotesNodeExpanded      bool
	NotesWhoseNodeIsExpanded []*Note

	// temporary persistance of the library expand status.

	IsExpandedTmp bool
}

package models

type System struct {
	//gong:text
	Name string

	//gong:text width:300 height:300
	Description string

	Complexities []*Complexity
	Performances []*Performance
	Efforts      []*Effort
	SubSystems   []*System

	// Option to compound CPEs from subsystems
	AreCPEsCompoundedFromSubSystems bool

	LibraryAbstractFields
	AbstractTypeFields

	// SVG_Path is a a SVG Path rendering an icon representing the system.
	//gong:width 600 gong:height 300
	SVG_Path string

	// $960$ is a "magic number" because it is perfectly divisible by $24, 40, 48,$ and $60$
	InverseAppliedScaling float64

	parentSystem *System

	DiagramFlossEquations                    []*DiagramFlossEquation
	DiagramFlossEquationsWhoseNodeIsExpanded []*DiagramFlossEquation

	IsSubSystemNodeExpanded bool

	IsComplexitysNodeExpanded      bool
	ComplexitysWhoseNodeIsExpanded []*Complexity

	IsPerformancesNodeExpanded      bool
	PerformancesWhoseNodeIsExpanded []*Performance

	IsEffortsNodeExpanded      bool
	EffortsWhoseNodeIsExpanded []*Effort
}

var _ AbstractType = (*System)(nil)

type ComplexityType string

const (
	ComponentComplexity   ComplexityType = "Component Complexity"
	InterfaceComplexity   ComplexityType = "Interface Complexity"
	TopologicalComplexity ComplexityType = "Topological Complexity"
)

type Complexity struct {
	//gong:text
	Name string

	Strength float64

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Complexity)(nil)

type Performance struct {
	//gong:text
	Name string

	Strength float64

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Performance)(nil)

type Effort struct {
	//gong:text
	Name string

	Strength float64

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*Effort)(nil)

// CompareAnalysis is the tool of tDe Weck's FLOSS
type CompareAnalysis struct {
	//gong:text
	Name string

	FromSystem *System
	ToSystem   *System

	Mu      float64
	Epsilon float64

	DiagramFlossEquations                    []*DiagramFlossEquation
	DiagramFlossEquationsWhoseNodeIsExpanded []*DiagramFlossEquation

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*CompareAnalysis)(nil)

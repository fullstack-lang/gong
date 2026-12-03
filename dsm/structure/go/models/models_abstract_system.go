package models

// IF_to_allocation is a reverse Multi-DSM hook allowing a composing DSM
// to allocate Systems and Parts to Process actors/resources without circular imports.
type IF_to_allocation interface {
	GetName() string
	GetProcessCounterpartLabel() string
}

// gong:export
type System struct {
	//gong:text
	Name string

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	// SVG_Path is a a SVG Path rendering an icon representing the system.
	//gong:width 600 gong:height 300
	SVG_Path string

	// $960$ is a "magic number" because it is perfectly divisible by $24, 40, 48,$ and $60$
	InverseAppliedScaling float64

	parentSystem *System

	DiagramStructures                   []*DiagramStructure
	DiagramStructureWhoseNodeIsExpanded []*DiagramStructure

	IsSubSystemNodeExpanded bool
	SubSystemes             []*System

	Parts                   []*Part
	PartWhoseNodeIsExpanded []*Part

	DataFlows               []*DataFlow
	IsDataFlowsNodeExpanded bool

	ExternalParts                   []*Part
	ExternalPartWhoseNodeIsExpanded []*Part

	// Reverse Multi-DSM interfaces populated automatically when composed in a StageSet
	IF_to_allocations []IF_to_allocation
}

var _ AbstractType = (*System)(nil)

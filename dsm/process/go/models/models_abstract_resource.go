package models

// IF_to_allocation is a reverse Multi-DSM hook allowing a composing DSM
// to link Process Resources and Participants to Structure Systems/Parts without circular imports.
type IF_to_allocation interface {
	GetName() string
	GetStructureCounterpartLabel() string
}

// gong:export
type Resource struct {
	//gong:text
	Name string

	// Acronym is a short name for the resource, used for instance in a data flow as a repalacement
	// of the full name.
	// For instance ATS for Air Traffic Service
	Acronym string

	//gong:text width:300 height:300
	Description string

	parentResource *Resource

	SubResources               []*Resource
	IsSubResourcesNodeExpanded bool

	LibraryAbstractFields
	AbstractTypeFields

	// SVG is a raw <svg>...</svg> string rendering an icon representing the resource.
	//gong:text gong:width 600 gong:height 300
	SVG string

	// IsSVG48x48 renders the SVG icon at 48x48 instead of the default compact size in diagrams.
	IsSVG48x48 bool

	// Reverse Multi-DSM interfaces populated automatically when composed in a StageSet
	IF_to_allocations []IF_to_allocation
}

var _ AbstractType = (*Resource)(nil)

func (s *Resource) GetOwningLibrary() *Library {
	return s.owningLibrary
}

func (s *Resource) SetOwningLibrary(library *Library) {
	s.owningLibrary = library
}

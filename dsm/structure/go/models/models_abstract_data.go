package models

// IF_to_data_correspondence is a reverse Multi-DSM hook allowing a composing DSM
// to map Structure Data items to Process Data items without circular imports.
type IF_to_data_correspondence interface {
	GetName() string
	GetProcessDataCounterpartLabel() string
}

// gong:export
type Data struct {
	//gong:text
	Name string

	// Acronym is a short name for the resource, used for instance in a data flow as a repalacement
	// of the full name.
	// For instance FPL For Flight Plan
	Acronym string

	//gong:text width:300 height:300
	Description string

	parentData *Data

	SubDatas               []*Data
	IsSubDatasNodeExpanded bool

	LibraryAbstractFields
	AbstractTypeFields

	// SVG_Path is a a SVG Path rendering an icon representing the resource.
	//gong:width 600 gong:height 300
	SVG_Path string

	// $960$ is a "magic number" because it is perfectly divisible by $24, 40, 48,$ and $60$
	//
	InverseAppliedScaling float64

	// Reverse Multi-DSM interfaces populated automatically when composed in a StageSet
	IF_to_data_correspondences []IF_to_data_correspondence
}

var _ AbstractType = (*Data)(nil)

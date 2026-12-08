package models

// IF_to_data_correspondence is a reverse Multi-DSM hook allowing a composing DSM
// to map Process Data items to Structure Data items without circular imports.
type IF_to_data_correspondence interface {
	GetName() string
	GetStructureDataCounterpartLabel() string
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

	// SVG is a raw <svg>...</svg> string rendering an icon representing the data item.
	//gong:text gong:width 600 gong:height 300
	SVG string

	// IsSVG48x48 renders the SVG icon at 48x48 instead of the default compact size in diagrams.
	IsSVG48x48 bool

	// Reverse Multi-DSM interfaces populated automatically when composed in a StageSet
	IF_to_data_correspondences []IF_to_data_correspondence
}

var _ AbstractType = (*Data)(nil)

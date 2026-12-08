package models

type DataStore struct {
	//gong:text
	Name string

	// Acronym is a short name for the data store, used optionally as a compact label.
	Acronym string

	//gong:text width:300 height:300
	Description string

	parentDataStore *DataStore

	SubDataStores               []*DataStore
	IsSubDataStoresNodeExpanded bool

	Datas               []*Data
	IsDatasNodeExpanded bool

	LibraryAbstractFields
	AbstractTypeFields

	// SVG is a raw <svg>...</svg> string rendering an optional icon on the data store.
	//gong:text gong:width 600 gong:height 300
	SVG string

	// IsSVG48x48 renders the SVG icon at 48x48 instead of the default compact size in diagrams.
	IsSVG48x48 bool

	inDataFlows  []*DataFlow
	outDataFlows []*DataFlow
}

var _ AbstractType = (*DataStore)(nil)

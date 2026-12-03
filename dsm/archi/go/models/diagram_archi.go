package models

// DiagramArchi is a concrete Multi-DSM correspondence diagram (stage-local, not // gong:export)
// visualizing ResourceAllocations and DataCorrespondences alongside their Process and Structure endpoints.
type DiagramArchi struct {
	//gong:text
	Name string

	//gong:text width:350 height:100
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	IsChecked          bool
	IsEditable_        bool
	IsShowPrefix       bool
	IsInAutoLayoutMode bool

	Width            float64
	Height           float64
	DefaultBoxWidth  float64
	DefaultBoxHeigth float64

	ResourceAllocations       []*ResourceAllocation
	ResourceAllocation_Shapes []*ResourceAllocationShape

	DataCorrespondences       []*DataCorrespondence
	DataCorrespondence_Shapes []*DataCorrespondenceShape

	ProcessParticipant_Shapes []*ProcessParticipantShape
	ProcessResource_Shapes    []*ProcessResourceShape
	ProcessData_Shapes        []*ProcessDataShape

	StructureSystem_Shapes []*StructureSystemShape
	StructurePart_Shapes   []*StructurePartShape
	StructureData_Shapes   []*StructureDataShape

	IsProcessElementsNodeExpanded     bool
	IsResourceAllocationsNodeExpanded bool
	IsDataCorrespondencesNodeExpanded bool
	IsStructureElementsNodeExpanded   bool

	diagramListElement AbstractType
}

func (d *DiagramArchi) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramArchi) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramArchi) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramArchi) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramArchi) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramArchi) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramArchi) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramArchi) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramArchi) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 300
	}
	return d.DefaultBoxWidth
}

func (d *DiagramArchi) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 100
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramArchi) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramArchi) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramArchi)(nil)
var _ DiagramIF = (*DiagramArchi)(nil)

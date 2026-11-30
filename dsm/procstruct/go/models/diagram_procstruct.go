package models

// DiagramProcstruct is a concrete Multi-DSM correspondence diagram (stage-local, not // gong:export)
// visualizing ResourceAllocations and DataCorrespondences alongside their Process and Structure endpoints.
type DiagramProcstruct struct {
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

	IsResourceAllocationsNodeExpanded bool
	IsDataCorrespondencesNodeExpanded bool

	diagramListElement AbstractType
}

func (d *DiagramProcstruct) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramProcstruct) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramProcstruct) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramProcstruct) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramProcstruct) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramProcstruct) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramProcstruct) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramProcstruct) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramProcstruct) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 300
	}
	return d.DefaultBoxWidth
}

func (d *DiagramProcstruct) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 100
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramProcstruct) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramProcstruct) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramProcstruct)(nil)
var _ DiagramIF = (*DiagramProcstruct)(nil)

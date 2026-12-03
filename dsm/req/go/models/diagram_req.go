package models

// DiagramReq is a concrete ReqIF requirements & traceability diagram (not // gong:export, stays stage-local).
type DiagramReq struct {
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

	SpecObjects         []*SpecObject
	SpecObject_Shapes   []*SpecObjectShape
	SpecRelations       []*SpecRelation
	SpecRelation_Shapes []*SpecRelationShape

	IsSpecObjectsNodeExpanded   bool
	IsSpecRelationsNodeExpanded bool

	diagramListElement AbstractType
}

func (d *DiagramReq) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramReq) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramReq) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramReq) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramReq) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramReq) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramReq) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramReq) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramReq) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 280
	}
	return d.DefaultBoxWidth
}

func (d *DiagramReq) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 110
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramReq) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramReq) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramReq)(nil)
var _ DiagramIF = (*DiagramReq)(nil)

package models

// DiagramReqIF is a concrete ReqIF requirements & traceability diagram (not // gong:export, stays stage-local).
type DiagramReqIF struct {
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

func (d *DiagramReqIF) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramReqIF) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramReqIF) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramReqIF) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramReqIF) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramReqIF) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramReqIF) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramReqIF) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramReqIF) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 280
	}
	return d.DefaultBoxWidth
}

func (d *DiagramReqIF) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 110
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramReqIF) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramReqIF) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramReqIF)(nil)
var _ DiagramIF = (*DiagramReqIF)(nil)

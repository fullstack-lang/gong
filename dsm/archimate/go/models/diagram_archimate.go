package models

// Diagram represents an ArchiMate View (with an ArchiMate 3.2 Viewpoint), an Archi Sketch View,
// or an Archi Canvas View.
type Diagram struct {
	//gong:text
	Name string

	ArchimateID string

	DiagramKind          DiagramKind
	Viewpoint            ArchimateViewpoint
	ConnectionRouterType string
	Background           int

	//gong:text width:400 height:110
	Documentation string

	Properties []*Property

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

	Elements       []*ArchimateElement
	Element_Shapes []*ElementShape

	Group_Shapes []*DiagramGroupShape
	Note_Shapes  []*DiagramNoteShape

	Relationships     []*Relationship
	Connection_Shapes []*ConnectionShape

	// UX tree expansion state under this diagram
	IsStrategyNodeExpanded       bool
	IsBusinessNodeExpanded       bool
	IsApplicationNodeExpanded    bool
	IsTechnologyNodeExpanded     bool
	IsPhysicalNodeExpanded       bool
	IsMotivationNodeExpanded     bool
	IsImplementationNodeExpanded bool
	IsOtherNodeExpanded          bool
	IsRelationshipsNodeExpanded  bool
	IsAnnotationsNodeExpanded    bool

	ElementsWhoseNodeIsExpanded []*ArchimateElement

	diagramListElement AbstractType
}

func (d *Diagram) GetIsChecked() bool {
	return d.IsChecked
}

func (d *Diagram) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *Diagram) IsEditable() bool {
	return d.IsEditable_
}

func (d *Diagram) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *Diagram) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *Diagram) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *Diagram) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *Diagram) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *Diagram) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 140
	}
	return d.DefaultBoxWidth
}

func (d *Diagram) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 60
	}
	return d.DefaultBoxHeigth
}

func (d *Diagram) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *Diagram) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*Diagram)(nil)
var _ DiagramIF = (*Diagram)(nil)

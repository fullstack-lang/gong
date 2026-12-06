package models

// DiagramMmp is a concrete Multi-DSM correspondence diagram visualizing ContentCorrespondences
// and DiagramCorrespondences alongside their Capture and Book endpoints.
type DiagramMmp struct {
	//gong:text width:350 height:80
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

	ContentCorrespondences       []*ContentCorrespondence
	ContentCorrespondence_Shapes []*ContentCorrespondenceShape

	DiagramCorrespondences       []*DiagramCorrespondence
	DiagramCorrespondence_Shapes []*DiagramCorrespondenceShape

	// Capture endpoint shapes (left column)
	CaptureConceptSet_Shapes  []*CaptureConceptSetShape
	CaptureStakeholder_Shapes []*CaptureStakeholderShape
	CaptureConcern_Shapes     []*CaptureConcernShape
	CaptureDeliverable_Shapes []*CaptureDeliverableShape
	CaptureRequirement_Shapes []*CaptureRequirementShape
	CaptureView_Shapes        []*CaptureViewShape
	CaptureConcept_Shapes     []*CaptureConceptShape
	CaptureNote_Shapes        []*CaptureNoteShape
	CaptureDiagram_Shapes     []*CaptureDiagramShape

	// Book endpoint shapes (right column)
	BookTargetBook_Shapes      []*BookTargetBookShape
	BookTargetChapter_Shapes   []*BookTargetChapterShape
	BookTargetParagraph_Shapes []*BookTargetParagraphShape
	BookTargetImage_Shapes     []*BookTargetImageShape

	IsCaptureElementsNodeExpanded        bool
	IsContentCorrespondencesNodeExpanded bool
	IsDiagramCorrespondencesNodeExpanded bool
	IsBookElementsNodeExpanded           bool

	diagramListElement AbstractType
}

func (d *DiagramMmp) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramMmp) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramMmp) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramMmp) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramMmp) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramMmp) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramMmp) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramMmp) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramMmp) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 310
	}
	return d.DefaultBoxWidth
}

func (d *DiagramMmp) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 92
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramMmp) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramMmp) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramMmp)(nil)
var _ DiagramIF = (*DiagramMmp)(nil)

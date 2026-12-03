package models

// DiagramBook is a concrete diagram visualizing the hierarchical structure of Books,
// Chapters, Paragraphs, and Images alongside optional Multi-DSM source badges.
type DiagramBook struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:350 height:100
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	IsChecked                  bool
	IsEditable_                bool
	IsShowPrefix               bool
	IsShowPivotCorrespondences bool
	IsInAutoLayoutMode         bool

	Width            float64
	Height           float64
	DefaultBoxWidth  float64
	DefaultBoxHeigth float64

	Books       []*Book
	Book_Shapes []*BookShape

	Chapters       []*Chapter
	Chapter_Shapes []*ChapterShape

	Paragraphs       []*Paragraph
	Paragraph_Shapes []*ParagraphShape

	Images       []*Image
	Image_Shapes []*ImageShape

	IsBooksNodeExpanded      bool
	IsChaptersNodeExpanded   bool
	IsParagraphsNodeExpanded bool
	IsImagesNodeExpanded     bool

	diagramListElement AbstractType
}

func (d *DiagramBook) GetIsChecked() bool {
	return d.IsChecked
}

func (d *DiagramBook) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *DiagramBook) IsEditable() bool {
	return d.IsEditable_
}

func (d *DiagramBook) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *DiagramBook) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *DiagramBook) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *DiagramBook) GetIsShowPivotCorrespondences() bool {
	return d.IsShowPivotCorrespondences
}

func (d *DiagramBook) SetIsShowPivotCorrespondences(v bool) {
	d.IsShowPivotCorrespondences = v
}

func (d *DiagramBook) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *DiagramBook) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *DiagramBook) GetDefaultBoxWidth() float64 {
	if d.DefaultBoxWidth <= 0 {
		return 250
	}
	return d.DefaultBoxWidth
}

func (d *DiagramBook) GetDefaultBoxHeigth() float64 {
	if d.DefaultBoxHeigth <= 0 {
		return 76
	}
	return d.DefaultBoxHeigth
}

func (d *DiagramBook) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *DiagramBook) SetDiagramListElement(e AbstractType) {
	d.diagramListElement = e
}

var _ AbstractType = (*DiagramBook)(nil)
var _ DiagramIF = (*DiagramBook)(nil)

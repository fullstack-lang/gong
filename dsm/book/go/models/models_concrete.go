package models

// BookShape is the concrete visual rectangle representing a Book on a DiagramBook.
type BookShape struct {
	Name string

	Book *Book

	RectShape
	ConcreteTypeFields
}

func (s *BookShape) GetAbstractElement() AbstractType {
	if s.Book == nil {
		return nil
	}
	return s.Book
}

func (s *BookShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.Book = nil
		return
	}
	s.Book = abstractElement.(*Book)
}

var _ ConcreteType = (*BookShape)(nil)
var _ LayoutConcreteType = (*BookShape)(nil)

// ChapterShape is the concrete visual rectangle representing a Chapter on a DiagramBook.
type ChapterShape struct {
	Name string

	Chapter *Chapter

	RectShape
	ConcreteTypeFields
}

func (s *ChapterShape) GetAbstractElement() AbstractType {
	if s.Chapter == nil {
		return nil
	}
	return s.Chapter
}

func (s *ChapterShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.Chapter = nil
		return
	}
	s.Chapter = abstractElement.(*Chapter)
}

var _ ConcreteType = (*ChapterShape)(nil)
var _ LayoutConcreteType = (*ChapterShape)(nil)

// ParagraphShape is the concrete visual rectangle representing a Paragraph on a DiagramBook.
type ParagraphShape struct {
	Name string

	Paragraph *Paragraph

	RectShape
	ConcreteTypeFields
}

func (s *ParagraphShape) GetAbstractElement() AbstractType {
	if s.Paragraph == nil {
		return nil
	}
	return s.Paragraph
}

func (s *ParagraphShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.Paragraph = nil
		return
	}
	s.Paragraph = abstractElement.(*Paragraph)
}

var _ ConcreteType = (*ParagraphShape)(nil)
var _ LayoutConcreteType = (*ParagraphShape)(nil)

// ImageShape is the concrete visual rectangle representing an Image on a DiagramBook.
type ImageShape struct {
	Name string

	Image *Image

	RectShape
	ConcreteTypeFields
}

func (s *ImageShape) GetAbstractElement() AbstractType {
	if s.Image == nil {
		return nil
	}
	return s.Image
}

func (s *ImageShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.Image = nil
		return
	}
	s.Image = abstractElement.(*Image)
}

var _ ConcreteType = (*ImageShape)(nil)
var _ LayoutConcreteType = (*ImageShape)(nil)

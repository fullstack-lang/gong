package models

// SpecObjectShape is the concrete visual rectangle representing a SpecObject on a DiagramReq.
type SpecObjectShape struct {
	Name string

	SpecObject *SpecObject

	RectShape
	ConcreteTypeFields
}

func (s *SpecObjectShape) GetAbstractElement() AbstractType {
	if s.SpecObject == nil {
		return nil
	}
	return s.SpecObject
}

func (s *SpecObjectShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.SpecObject = nil
		return
	}
	s.SpecObject = abstractElement.(*SpecObject)
}

var _ ConcreteType = (*SpecObjectShape)(nil)
var _ LayoutConcreteType = (*SpecObjectShape)(nil)

// SpecRelationShape is the concrete orthogonal link representing a SpecRelation between two SpecObjectShapes.
type SpecRelationShape struct {
	Name string

	SpecRelation *SpecRelation
	Start        *SpecObject
	End          *SpecObject

	LinkShape
}

func (s *SpecRelationShape) GetAbstractElement() AbstractType {
	if s.SpecRelation == nil {
		return nil
	}
	return s.SpecRelation
}

func (s *SpecRelationShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.SpecRelation = nil
		return
	}
	rel := abstractElement.(*SpecRelation)
	s.SpecRelation = rel
	s.Start = rel.Source
	s.End = rel.Target
}

func (s *SpecRelationShape) GetAbstractStartElement() AbstractType {
	if s.Start != nil {
		return s.Start
	}
	if s.SpecRelation != nil && s.SpecRelation.Source != nil {
		return s.SpecRelation.Source
	}
	return nil
}

func (s *SpecRelationShape) SetAbstractStartElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.Start = nil
		return
	}
	s.Start = abstractElement.(*SpecObject)
}

func (s *SpecRelationShape) GetAbstractEndElement() AbstractType {
	if s.End != nil {
		return s.End
	}
	if s.SpecRelation != nil && s.SpecRelation.Target != nil {
		return s.SpecRelation.Target
	}
	return nil
}

func (s *SpecRelationShape) SetAbstractEndElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.End = nil
		return
	}
	s.End = abstractElement.(*SpecObject)
}

var _ AssociationConcreteType = (*SpecRelationShape)(nil)
var _ LayoutAssociationType = (*SpecRelationShape)(nil)

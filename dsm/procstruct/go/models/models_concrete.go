package models

// ResourceAllocationShape is the concrete visual rectangle representing a ResourceAllocation on a DiagramProcstruct.
type ResourceAllocationShape struct {
	Name string

	ResourceAllocation *ResourceAllocation

	RectShape
	ConcreteTypeFields
}

func (s *ResourceAllocationShape) GetAbstractElement() AbstractType {
	if s.ResourceAllocation == nil {
		return nil
	}
	return s.ResourceAllocation
}

func (s *ResourceAllocationShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.ResourceAllocation = nil
		return
	}
	s.ResourceAllocation = abstractElement.(*ResourceAllocation)
}

var _ ConcreteType = (*ResourceAllocationShape)(nil)

// DataCorrespondenceShape is the concrete visual rectangle representing a DataCorrespondence on a DiagramProcstruct.
type DataCorrespondenceShape struct {
	Name string

	DataCorrespondence *DataCorrespondence

	RectShape
	ConcreteTypeFields
}

func (s *DataCorrespondenceShape) GetAbstractElement() AbstractType {
	if s.DataCorrespondence == nil {
		return nil
	}
	return s.DataCorrespondence
}

func (s *DataCorrespondenceShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.DataCorrespondence = nil
		return
	}
	s.DataCorrespondence = abstractElement.(*DataCorrespondence)
}

var _ ConcreteType = (*DataCorrespondenceShape)(nil)

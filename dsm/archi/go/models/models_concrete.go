package models

import (
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

// ResourceAllocationShape is the concrete visual rectangle representing a ResourceAllocation on a DiagramArchi.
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

// DataCorrespondenceShape is the concrete visual rectangle representing a DataCorrespondence on a DiagramArchi.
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

// ProcessParticipantShape is the concrete visual rectangle representing a Process Participant on a DiagramArchi.
type ProcessParticipantShape struct {
	Name string

	Participant *process.Participant

	RectShape
	ConcreteTypeFields
}

func (s *ProcessParticipantShape) GetAbstractElement() AbstractType      { return nil }
func (s *ProcessParticipantShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*ProcessParticipantShape)(nil)

// ProcessResourceShape is the concrete visual rectangle representing a Process Resource on a DiagramArchi.
type ProcessResourceShape struct {
	Name string

	Resource *process.Resource

	RectShape
	ConcreteTypeFields
}

func (s *ProcessResourceShape) GetAbstractElement() AbstractType      { return nil }
func (s *ProcessResourceShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*ProcessResourceShape)(nil)

// ProcessDataShape is the concrete visual rectangle representing a Process Data item on a DiagramArchi.
type ProcessDataShape struct {
	Name string

	Data *process.Data

	RectShape
	ConcreteTypeFields
}

func (s *ProcessDataShape) GetAbstractElement() AbstractType      { return nil }
func (s *ProcessDataShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*ProcessDataShape)(nil)

// StructureSystemShape is the concrete visual rectangle representing a Structure System on a DiagramArchi.
type StructureSystemShape struct {
	Name string

	System *structure.System

	RectShape
	ConcreteTypeFields
}

func (s *StructureSystemShape) GetAbstractElement() AbstractType      { return nil }
func (s *StructureSystemShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*StructureSystemShape)(nil)

// StructurePartShape is the concrete visual rectangle representing a Structure Part on a DiagramArchi.
type StructurePartShape struct {
	Name string

	Part *structure.Part

	RectShape
	ConcreteTypeFields
}

func (s *StructurePartShape) GetAbstractElement() AbstractType      { return nil }
func (s *StructurePartShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*StructurePartShape)(nil)

// StructureDataShape is the concrete visual rectangle representing a Structure Data item on a DiagramArchi.
type StructureDataShape struct {
	Name string

	Data *structure.Data

	RectShape
	ConcreteTypeFields
}

func (s *StructureDataShape) GetAbstractElement() AbstractType      { return nil }
func (s *StructureDataShape) SetAbstractElement(AbstractType)       {}

var _ ConcreteType = (*StructureDataShape)(nil)

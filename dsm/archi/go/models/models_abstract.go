package models

import (
	"strings"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

// AllocationRole characterizes how architectural Structure elements realize or host Process elements.
type AllocationRole string

const (
	ALLOC_REALIZES   AllocationRole = "Realizes"
	ALLOC_HOSTS      AllocationRole = "Hosts"
	ALLOC_OPERATES   AllocationRole = "Operates"
	ALLOC_INTERFACES AllocationRole = "Interfaces"
)

// DataMappingKind characterizes the correspondence between Process Data and Structure Data items.
type DataMappingKind string

const (
	DATA_EQUIVALENT   DataMappingKind = "Equivalent"
	DATA_REFINES      DataMappingKind = "Refines"
	DATA_ENCAPSULATES DataMappingKind = "Encapsulates"
	DATA_PROJECTS     DataMappingKind = "Projects"
)

// ResourceAllocation establishes a typed Multi-DSM correspondence between operational Process
// actors/resources (Participant, Resource) and architectural Structure elements (System, Part).
//
// It satisfies both process.IF_to_allocation and structure.IF_to_allocation without circular imports.
//
// gong:export
type ResourceAllocation struct {
	//gong:text
	Name string

	Role AllocationRole

	//gong:text width:400 height:110
	Rationale string

	// Process-side pivot concepts
	ProcessParticipants []*process.Participant
	ProcessResources    []*process.Resource

	// Structure-side pivot concepts
	StructureSystems []*structure.System
	StructureParts   []*structure.Part

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*ResourceAllocation)(nil)
var _ process.IF_to_allocation = (*ResourceAllocation)(nil)
var _ structure.IF_to_allocation = (*ResourceAllocation)(nil)

func (a *ResourceAllocation) GetStructureCounterpartLabel() string {
	if a == nil {
		return ""
	}
	var names []string
	for _, p := range a.StructureParts {
		if p != nil && p.Name != "" {
			if p.Type != nil && p.Type.Name != "" {
				names = append(names, p.Name+" : "+p.Type.Name)
			} else {
				names = append(names, p.Name)
			}
		}
	}
	if len(names) == 0 {
		for _, s := range a.StructureSystems {
			if s != nil && s.Name != "" {
				names = append(names, s.Name)
			}
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return a.Name
}

func (a *ResourceAllocation) GetProcessCounterpartLabel() string {
	if a == nil {
		return ""
	}
	var names []string
	for _, p := range a.ProcessParticipants {
		if p != nil && p.Name != "" {
			names = append(names, p.Name)
		}
	}
	for _, r := range a.ProcessResources {
		if r != nil && r.Name != "" {
			lbl := r.Name
			if r.Acronym != "" {
				lbl = r.Acronym
			}
			if ! containsString(names, lbl) && !containsString(names, r.Name) {
				names = append(names, lbl)
			}
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return a.Name
}

// DataCorrespondence establishes a semantic equivalence or refinement mapping between
// operational Process Data items and architectural Structure Data payloads.
//
// It satisfies both process.IF_to_data_correspondence and structure.IF_to_data_correspondence.
//
// gong:export
type DataCorrespondence struct {
	//gong:text
	Name string

	MappingKind DataMappingKind

	//gong:text width:400 height:110
	TransformationRule string

	// Process-side and Structure-side Data pivot concepts
	ProcessDatas   []*process.Data
	StructureDatas []*structure.Data

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*DataCorrespondence)(nil)
var _ process.IF_to_data_correspondence = (*DataCorrespondence)(nil)
var _ structure.IF_to_data_correspondence = (*DataCorrespondence)(nil)

func (c *DataCorrespondence) GetStructureDataCounterpartLabel() string {
	if c == nil {
		return ""
	}
	var names []string
	for _, d := range c.StructureDatas {
		if d != nil {
			lbl := d.Name
			if d.Acronym != "" {
				lbl = d.Acronym
			}
			if lbl != "" {
				names = append(names, lbl)
			}
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return c.Name
}

func (c *DataCorrespondence) GetProcessDataCounterpartLabel() string {
	if c == nil {
		return ""
	}
	var names []string
	for _, d := range c.ProcessDatas {
		if d != nil {
			lbl := d.Name
			if d.Acronym != "" {
				lbl = d.Acronym
			}
			if lbl != "" {
				names = append(names, lbl)
			}
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return c.Name
}

func containsString(items []string, target string) bool {
	for _, s := range items {
		if s == target {
			return true
		}
	}
	return false
}

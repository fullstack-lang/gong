// generated code - do not edit
package models

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

var (
	__GongSliceTemplate_time__dummyDeclaration time.Duration
	_                                          = __GongSliceTemplate_time__dummyDeclaration
)

// ComputeReverseMaps computes the reverse map, for all intances, for all slice to pointers field
// Its complexity is in O(n)O(p) where p is the number of pointers
func (stage *Stage) ComputeReverseMaps() {
	// insertion point per named struct
	// Compute reverse map for named struct ArchimateElement
	// insertion point per field
	stage.ArchimateElement_Properties_reverseMap = make(map[*Property]*ArchimateElement)
	for archimateelement := range stage.ArchimateElements {
		_ = archimateelement
		for _, _property := range archimateelement.Properties {
			stage.ArchimateElement_Properties_reverseMap[_property] = archimateelement
		}
	}

	// Compute reverse map for named struct ConnectionShape
	// insertion point per field
	stage.ConnectionShape_ControlPointShapes_reverseMap = make(map[*ControlPointShape]*ConnectionShape)
	for connectionshape := range stage.ConnectionShapes {
		_ = connectionshape
		for _, _controlpointshape := range connectionshape.ControlPointShapes {
			stage.ConnectionShape_ControlPointShapes_reverseMap[_controlpointshape] = connectionshape
		}
	}
	stage.ConnectionShape_Properties_reverseMap = make(map[*Property]*ConnectionShape)
	for connectionshape := range stage.ConnectionShapes {
		_ = connectionshape
		for _, _property := range connectionshape.Properties {
			stage.ConnectionShape_Properties_reverseMap[_property] = connectionshape
		}
	}

	// Compute reverse map for named struct Diagram
	// insertion point per field
	stage.Diagram_Properties_reverseMap = make(map[*Property]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _property := range diagram.Properties {
			stage.Diagram_Properties_reverseMap[_property] = diagram
		}
	}
	stage.Diagram_Elements_reverseMap = make(map[*ArchimateElement]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _archimateelement := range diagram.Elements {
			stage.Diagram_Elements_reverseMap[_archimateelement] = diagram
		}
	}
	stage.Diagram_Element_Shapes_reverseMap = make(map[*ElementShape]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _elementshape := range diagram.Element_Shapes {
			stage.Diagram_Element_Shapes_reverseMap[_elementshape] = diagram
		}
	}
	stage.Diagram_Group_Shapes_reverseMap = make(map[*DiagramGroupShape]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _diagramgroupshape := range diagram.Group_Shapes {
			stage.Diagram_Group_Shapes_reverseMap[_diagramgroupshape] = diagram
		}
	}
	stage.Diagram_Note_Shapes_reverseMap = make(map[*DiagramNoteShape]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _diagramnoteshape := range diagram.Note_Shapes {
			stage.Diagram_Note_Shapes_reverseMap[_diagramnoteshape] = diagram
		}
	}
	stage.Diagram_Relationships_reverseMap = make(map[*Relationship]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _relationship := range diagram.Relationships {
			stage.Diagram_Relationships_reverseMap[_relationship] = diagram
		}
	}
	stage.Diagram_Connection_Shapes_reverseMap = make(map[*ConnectionShape]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _connectionshape := range diagram.Connection_Shapes {
			stage.Diagram_Connection_Shapes_reverseMap[_connectionshape] = diagram
		}
	}
	stage.Diagram_ElementsWhoseNodeIsExpanded_reverseMap = make(map[*ArchimateElement]*Diagram)
	for diagram := range stage.Diagrams {
		_ = diagram
		for _, _archimateelement := range diagram.ElementsWhoseNodeIsExpanded {
			stage.Diagram_ElementsWhoseNodeIsExpanded_reverseMap[_archimateelement] = diagram
		}
	}

	// Compute reverse map for named struct DiagramGroupShape
	// insertion point per field
	stage.DiagramGroupShape_Properties_reverseMap = make(map[*Property]*DiagramGroupShape)
	for diagramgroupshape := range stage.DiagramGroupShapes {
		_ = diagramgroupshape
		for _, _property := range diagramgroupshape.Properties {
			stage.DiagramGroupShape_Properties_reverseMap[_property] = diagramgroupshape
		}
	}

	// Compute reverse map for named struct DiagramNoteShape
	// insertion point per field
	stage.DiagramNoteShape_Properties_reverseMap = make(map[*Property]*DiagramNoteShape)
	for diagramnoteshape := range stage.DiagramNoteShapes {
		_ = diagramnoteshape
		for _, _property := range diagramnoteshape.Properties {
			stage.DiagramNoteShape_Properties_reverseMap[_property] = diagramnoteshape
		}
	}

	// Compute reverse map for named struct ElementShape
	// insertion point per field
	stage.ElementShape_Properties_reverseMap = make(map[*Property]*ElementShape)
	for elementshape := range stage.ElementShapes {
		_ = elementshape
		for _, _property := range elementshape.Properties {
			stage.ElementShape_Properties_reverseMap[_property] = elementshape
		}
	}

	// Compute reverse map for named struct Folder
	// insertion point per field
	stage.Folder_SubFolders_reverseMap = make(map[*Folder]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _folder := range folder.SubFolders {
			stage.Folder_SubFolders_reverseMap[_folder] = folder
		}
	}
	stage.Folder_Elements_reverseMap = make(map[*ArchimateElement]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _archimateelement := range folder.Elements {
			stage.Folder_Elements_reverseMap[_archimateelement] = folder
		}
	}
	stage.Folder_Relationships_reverseMap = make(map[*Relationship]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _relationship := range folder.Relationships {
			stage.Folder_Relationships_reverseMap[_relationship] = folder
		}
	}
	stage.Folder_Diagrams_reverseMap = make(map[*Diagram]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _diagram := range folder.Diagrams {
			stage.Folder_Diagrams_reverseMap[_diagram] = folder
		}
	}
	stage.Folder_Properties_reverseMap = make(map[*Property]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _property := range folder.Properties {
			stage.Folder_Properties_reverseMap[_property] = folder
		}
	}
	stage.Folder_SubFoldersWhoseNodeIsExpanded_reverseMap = make(map[*Folder]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _folder := range folder.SubFoldersWhoseNodeIsExpanded {
			stage.Folder_SubFoldersWhoseNodeIsExpanded_reverseMap[_folder] = folder
		}
	}
	stage.Folder_ElementsWhoseNodeIsExpanded_reverseMap = make(map[*ArchimateElement]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _archimateelement := range folder.ElementsWhoseNodeIsExpanded {
			stage.Folder_ElementsWhoseNodeIsExpanded_reverseMap[_archimateelement] = folder
		}
	}
	stage.Folder_RelationshipsWhoseNodeIsExpanded_reverseMap = make(map[*Relationship]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _relationship := range folder.RelationshipsWhoseNodeIsExpanded {
			stage.Folder_RelationshipsWhoseNodeIsExpanded_reverseMap[_relationship] = folder
		}
	}
	stage.Folder_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*Diagram]*Folder)
	for folder := range stage.Folders {
		_ = folder
		for _, _diagram := range folder.DiagramsWhoseNodeIsExpanded {
			stage.Folder_DiagramsWhoseNodeIsExpanded_reverseMap[_diagram] = folder
		}
	}

	// Compute reverse map for named struct Library
	// insertion point per field
	stage.Library_SubLibraries_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibraries {
			stage.Library_SubLibraries_reverseMap[_library] = library
		}
	}
	stage.Library_Folders_reverseMap = make(map[*Folder]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _folder := range library.Folders {
			stage.Library_Folders_reverseMap[_folder] = library
		}
	}
	stage.Library_Elements_reverseMap = make(map[*ArchimateElement]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _archimateelement := range library.Elements {
			stage.Library_Elements_reverseMap[_archimateelement] = library
		}
	}
	stage.Library_Relationships_reverseMap = make(map[*Relationship]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _relationship := range library.Relationships {
			stage.Library_Relationships_reverseMap[_relationship] = library
		}
	}
	stage.Library_Diagrams_reverseMap = make(map[*Diagram]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagram := range library.Diagrams {
			stage.Library_Diagrams_reverseMap[_diagram] = library
		}
	}
	stage.Library_Properties_reverseMap = make(map[*Property]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _property := range library.Properties {
			stage.Library_Properties_reverseMap[_property] = library
		}
	}
	stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[_library] = library
		}
	}
	stage.Library_FoldersWhoseNodeIsExpanded_reverseMap = make(map[*Folder]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _folder := range library.FoldersWhoseNodeIsExpanded {
			stage.Library_FoldersWhoseNodeIsExpanded_reverseMap[_folder] = library
		}
	}
	stage.Library_ElementsWhoseNodeIsExpanded_reverseMap = make(map[*ArchimateElement]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _archimateelement := range library.ElementsWhoseNodeIsExpanded {
			stage.Library_ElementsWhoseNodeIsExpanded_reverseMap[_archimateelement] = library
		}
	}
	stage.Library_RelationshipsWhoseNodeIsExpanded_reverseMap = make(map[*Relationship]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _relationship := range library.RelationshipsWhoseNodeIsExpanded {
			stage.Library_RelationshipsWhoseNodeIsExpanded_reverseMap[_relationship] = library
		}
	}
	stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*Diagram]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagram := range library.DiagramsWhoseNodeIsExpanded {
			stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[_diagram] = library
		}
	}

	// Compute reverse map for named struct Relationship
	// insertion point per field
	stage.Relationship_Properties_reverseMap = make(map[*Property]*Relationship)
	for relationship := range stage.Relationships {
		_ = relationship
		for _, _property := range relationship.Properties {
			stage.Relationship_Properties_reverseMap[_property] = relationship
		}
	}

	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.ArchimateElements)

	res = __gong__appendInstances(res, stage.ConnectionShapes)

	res = __gong__appendInstances(res, stage.ControlPointShapes)

	res = __gong__appendInstances(res, stage.Diagrams)

	res = __gong__appendInstances(res, stage.DiagramGroupShapes)

	res = __gong__appendInstances(res, stage.DiagramNoteShapes)

	res = __gong__appendInstances(res, stage.ElementShapes)

	res = __gong__appendInstances(res, stage.Folders)

	res = __gong__appendInstances(res, stage.Librarys)

	res = __gong__appendInstances(res, stage.Propertys)

	res = __gong__appendInstances(res, stage.Relationships)

	return
}

// insertion point per named struct
func (archimateelement *ArchimateElement) GongCopy() GongstructIF {
	newInstance := new(ArchimateElement)
	archimateelement.GongCopyBasicFields(newInstance)
	return newInstance
}

func (connectionshape *ConnectionShape) GongCopy() GongstructIF {
	newInstance := new(ConnectionShape)
	connectionshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (controlpointshape *ControlPointShape) GongCopy() GongstructIF {
	newInstance := new(ControlPointShape)
	controlpointshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagram *Diagram) GongCopy() GongstructIF {
	newInstance := new(Diagram)
	diagram.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramgroupshape *DiagramGroupShape) GongCopy() GongstructIF {
	newInstance := new(DiagramGroupShape)
	diagramgroupshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramnoteshape *DiagramNoteShape) GongCopy() GongstructIF {
	newInstance := new(DiagramNoteShape)
	diagramnoteshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (elementshape *ElementShape) GongCopy() GongstructIF {
	newInstance := new(ElementShape)
	elementshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (folder *Folder) GongCopy() GongstructIF {
	newInstance := new(Folder)
	folder.GongCopyBasicFields(newInstance)
	return newInstance
}

func (library *Library) GongCopy() GongstructIF {
	newInstance := new(Library)
	library.GongCopyBasicFields(newInstance)
	return newInstance
}

func (property *Property) GongCopy() GongstructIF {
	newInstance := new(Property)
	property.GongCopyBasicFields(newInstance)
	return newInstance
}

func (relationship *Relationship) GongCopy() GongstructIF {
	newInstance := new(Relationship)
	relationship.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (archimateelement *ArchimateElement) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, archimateelement)
}

func (connectionshape *ConnectionShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, connectionshape)
}

func (controlpointshape *ControlPointShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, controlpointshape)
}

func (diagram *Diagram) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagram)
}

func (diagramgroupshape *DiagramGroupShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramgroupshape)
}

func (diagramnoteshape *DiagramNoteShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramnoteshape)
}

func (elementshape *ElementShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, elementshape)
}

func (folder *Folder) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, folder)
}

func (library *Library) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, library)
}

func (property *Property) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, property)
}

func (relationship *Relationship) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, relationship)
}


type GongstructDiffable[T any] interface {
	GongstructPtr
	GongMarshallIdentifier(stage *Stage) string
	GongMarshallUnstaging(stage *Stage) string
	GongMarshallAllFields(stage *Stage) (string, string)
	GongReconstructPointersFromInstances(stage *Stage)
	GongDiff(stage *Stage, other T) []string
}

func computeCommitsForType[T GongstructDiffable[T]](
	stage *Stage,
	stagedInstances map[T]struct{},
	stagedOrder map[T]uint,
	referenceInstances map[T]T,
	referenceOrder *map[T]uint,
	instancesMap map[T]T,
	newInstancesSlice *[]string,
	fieldsEditSlice *[]string,
	deletedInstancesSlice *[]string,
	newInstancesReverseSlice *[]string,
	fieldsEditReverseSlice *[]string,
	deletedInstancesReverseSlice *[]string,
	lenNewInstances *int,
	lenDeletedInstances *int,
	lenModifiedInstances *int,
) {
	var newInstances []T
	var deletedInstances []T

	// parse all staged instances and check if they have a reference
	for instance := range stagedInstances {
		if ref, ok := referenceInstances[instance]; !ok {
			newInstances = append(newInstances, instance)
			*newInstancesSlice = append(*newInstancesSlice, instance.GongMarshallIdentifier(stage))
			if *referenceOrder == nil {
				*referenceOrder = make(map[T]uint)
			}
			(*referenceOrder)[instance] = stagedOrder[instance]
			*newInstancesReverseSlice = append(*newInstancesReverseSlice, instance.GongMarshallUnstaging(stage))
			fieldInitializers, pointersInitializations := instance.GongMarshallAllFields(stage)
			*fieldsEditSlice = append(*fieldsEditSlice, fieldInitializers+pointersInitializations)
		} else {
			stagedOrder[ref] = stagedOrder[instance]
			ref.GongReconstructPointersFromInstances(stage) // reconstruct ref with pointers from the stage
			diffs := instance.GongDiff(stage, ref)
			reverseDiffs := ref.GongDiff(stage, instance)
			if len(diffs) > 0 {
				var fieldsEdit string
				if instance.GetName() != "" {
					fieldsEdit += fmt.Sprintf("\n\t// %s", instance.GetName())
				} else {
					fieldsEdit += "\n\t//"
				}
				for _, diff := range diffs {
					fieldsEdit += diff
				}
				*fieldsEditSlice = append(*fieldsEditSlice, fieldsEdit)
				for _, reverseDiff := range reverseDiffs {
					*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, reverseDiff)
				}
				*lenModifiedInstances++
			}
		}
	}

	// parse all reference instances and check if they are still staged
	for _, ref := range referenceInstances {
		instance := instancesMap[ref] // get the instance corresponding to the reference
		if _, ok := stagedInstances[instance]; !ok { // if the instance is not staged anymore, it means it has been unstaged
			deletedInstances = append(deletedInstances, ref)
			*deletedInstancesSlice = append(*deletedInstancesSlice, ref.GongMarshallUnstaging(stage))
			*deletedInstancesReverseSlice = append(*deletedInstancesReverseSlice, ref.GongMarshallIdentifier(stage))
			fieldInitializers, pointersInitializations := ref.GongMarshallAllFields(stage)
			*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, fieldInitializers+pointersInitializations)
		}
	}

	*lenNewInstances += len(newInstances)
	*lenDeletedInstances += len(deletedInstances)
}

func (stage *Stage) ComputeForwardAndBackwardCommits() {
	var lenNewInstances int
	var lenModifiedInstances int
	var lenDeletedInstances int

	var newInstancesSlice []string
	var fieldsEditSlice []string
	var deletedInstancesSlice []string

	var newInstancesReverseSlice []string
	var fieldsEditReverseSlice []string
	var deletedInstancesReverseSlice []string

	// first clean the staging area to remove non staged instances
	// from pointers fields and slices of pointers fields
	stage.Clean()

	// insertion point per named struct
	computeCommitsForType(
		stage,
		stage.ArchimateElements,
		stage.ArchimateElement_stagedOrder,
		stage.ArchimateElements_reference,
		&stage.ArchimateElements_referenceOrder,
		stage.ArchimateElements_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ConnectionShapes,
		stage.ConnectionShape_stagedOrder,
		stage.ConnectionShapes_reference,
		&stage.ConnectionShapes_referenceOrder,
		stage.ConnectionShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ControlPointShapes,
		stage.ControlPointShape_stagedOrder,
		stage.ControlPointShapes_reference,
		&stage.ControlPointShapes_referenceOrder,
		stage.ControlPointShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Diagrams,
		stage.Diagram_stagedOrder,
		stage.Diagrams_reference,
		&stage.Diagrams_referenceOrder,
		stage.Diagrams_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DiagramGroupShapes,
		stage.DiagramGroupShape_stagedOrder,
		stage.DiagramGroupShapes_reference,
		&stage.DiagramGroupShapes_referenceOrder,
		stage.DiagramGroupShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DiagramNoteShapes,
		stage.DiagramNoteShape_stagedOrder,
		stage.DiagramNoteShapes_reference,
		&stage.DiagramNoteShapes_referenceOrder,
		stage.DiagramNoteShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ElementShapes,
		stage.ElementShape_stagedOrder,
		stage.ElementShapes_reference,
		&stage.ElementShapes_referenceOrder,
		stage.ElementShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Folders,
		stage.Folder_stagedOrder,
		stage.Folders_reference,
		&stage.Folders_referenceOrder,
		stage.Folders_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Librarys,
		stage.Library_stagedOrder,
		stage.Librarys_reference,
		&stage.Librarys_referenceOrder,
		stage.Librarys_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Propertys,
		stage.Property_stagedOrder,
		stage.Propertys_reference,
		&stage.Propertys_referenceOrder,
		stage.Propertys_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Relationships,
		stage.Relationship_stagedOrder,
		stage.Relationships_reference,
		&stage.Relationships_referenceOrder,
		stage.Relationships_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)

	if lenNewInstances > 0 || lenDeletedInstances > 0 || lenModifiedInstances > 0 {

		// sort the stmt to have reproductible forward/backward commit
		sort.Strings(newInstancesSlice)
		newInstancesStmt := strings.Join(newInstancesSlice, "")
		sort.Strings(fieldsEditSlice)
		fieldsEditStmt := strings.Join(fieldsEditSlice, "")
		sort.Strings(deletedInstancesSlice)
		deletedInstancesStmt := strings.Join(deletedInstancesSlice, "")

		sort.Strings(newInstancesReverseSlice)
		newInstancesReverseStmt := strings.Join(newInstancesReverseSlice, "")
		sort.Strings(fieldsEditReverseSlice)
		fieldsEditReverseStmt := strings.Join(fieldsEditReverseSlice, "")
		sort.Strings(deletedInstancesReverseSlice)
		deletedInstancesReverseStmt := strings.Join(deletedInstancesReverseSlice, "")

		forwardCommit := newInstancesStmt + fieldsEditStmt + deletedInstancesStmt
		forwardCommit += "\n\tstage.Commit()"
		stage.AppendForwardCommit(forwardCommit)

		backwardCommit := deletedInstancesReverseStmt + fieldsEditReverseStmt + newInstancesReverseStmt
		backwardCommit += "\n\tstage.Commit()"
		// append to the end of the backward commits slice
		stage.AppendBackwardCommit(backwardCommit)
		stage.SetModified(true)
	} else {
		stage.SetModified(false)
	}
}

// ComputeReferenceAndOrders will creates a deep copy of each of the staged elements
func (stage *Stage) ComputeReferenceAndOrders() {
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.ArchimateElements, &stage.ArchimateElements_reference, &stage.ArchimateElements_referenceOrder, &stage.ArchimateElements_instance)

	__gong__computeReferencePass1(stage, stage.ConnectionShapes, &stage.ConnectionShapes_reference, &stage.ConnectionShapes_referenceOrder, &stage.ConnectionShapes_instance)

	__gong__computeReferencePass1(stage, stage.ControlPointShapes, &stage.ControlPointShapes_reference, &stage.ControlPointShapes_referenceOrder, &stage.ControlPointShapes_instance)

	__gong__computeReferencePass1(stage, stage.Diagrams, &stage.Diagrams_reference, &stage.Diagrams_referenceOrder, &stage.Diagrams_instance)

	__gong__computeReferencePass1(stage, stage.DiagramGroupShapes, &stage.DiagramGroupShapes_reference, &stage.DiagramGroupShapes_referenceOrder, &stage.DiagramGroupShapes_instance)

	__gong__computeReferencePass1(stage, stage.DiagramNoteShapes, &stage.DiagramNoteShapes_reference, &stage.DiagramNoteShapes_referenceOrder, &stage.DiagramNoteShapes_instance)

	__gong__computeReferencePass1(stage, stage.ElementShapes, &stage.ElementShapes_reference, &stage.ElementShapes_referenceOrder, &stage.ElementShapes_instance)

	__gong__computeReferencePass1(stage, stage.Folders, &stage.Folders_reference, &stage.Folders_referenceOrder, &stage.Folders_instance)

	__gong__computeReferencePass1(stage, stage.Librarys, &stage.Librarys_reference, &stage.Librarys_referenceOrder, &stage.Librarys_instance)

	__gong__computeReferencePass1(stage, stage.Propertys, &stage.Propertys_reference, &stage.Propertys_referenceOrder, &stage.Propertys_instance)

	__gong__computeReferencePass1(stage, stage.Relationships, &stage.Relationships_reference, &stage.Relationships_referenceOrder, &stage.Relationships_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.ArchimateElements, stage.ArchimateElements_reference, stage)

	__gong__computeReferencePass2(stage.ConnectionShapes, stage.ConnectionShapes_reference, stage)

	__gong__computeReferencePass2(stage.ControlPointShapes, stage.ControlPointShapes_reference, stage)

	__gong__computeReferencePass2(stage.Diagrams, stage.Diagrams_reference, stage)

	__gong__computeReferencePass2(stage.DiagramGroupShapes, stage.DiagramGroupShapes_reference, stage)

	__gong__computeReferencePass2(stage.DiagramNoteShapes, stage.DiagramNoteShapes_reference, stage)

	__gong__computeReferencePass2(stage.ElementShapes, stage.ElementShapes_reference, stage)

	__gong__computeReferencePass2(stage.Folders, stage.Folders_reference, stage)

	__gong__computeReferencePass2(stage.Librarys, stage.Librarys_reference, stage)

	__gong__computeReferencePass2(stage.Propertys, stage.Propertys_reference, stage)

	__gong__computeReferencePass2(stage.Relationships, stage.Relationships_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (archimateelement *ArchimateElement) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ArchimateElement_stagedOrder, stage.ArchimateElements_referenceOrder, archimateelement, "ArchimateElement")
}

func (connectionshape *ConnectionShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ConnectionShape_stagedOrder, stage.ConnectionShapes_referenceOrder, connectionshape, "ConnectionShape")
}

func (controlpointshape *ControlPointShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ControlPointShape_stagedOrder, stage.ControlPointShapes_referenceOrder, controlpointshape, "ControlPointShape")
}

func (diagram *Diagram) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Diagram_stagedOrder, stage.Diagrams_referenceOrder, diagram, "Diagram")
}

func (diagramgroupshape *DiagramGroupShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramGroupShape_stagedOrder, stage.DiagramGroupShapes_referenceOrder, diagramgroupshape, "DiagramGroupShape")
}

func (diagramnoteshape *DiagramNoteShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramNoteShape_stagedOrder, stage.DiagramNoteShapes_referenceOrder, diagramnoteshape, "DiagramNoteShape")
}

func (elementshape *ElementShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ElementShape_stagedOrder, stage.ElementShapes_referenceOrder, elementshape, "ElementShape")
}

func (folder *Folder) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Folder_stagedOrder, stage.Folders_referenceOrder, folder, "Folder")
}

func (library *Library) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Library_stagedOrder, stage.Librarys_referenceOrder, library, "Library")
}

func (property *Property) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Property_stagedOrder, stage.Propertys_referenceOrder, property, "Property")
}

func (relationship *Relationship) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Relationship_stagedOrder, stage.Relationships_referenceOrder, relationship, "Relationship")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (archimateelement *ArchimateElement) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(archimateelement, archimateelement.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (archimateelement *ArchimateElement) GongGetReferenceIdentifier(stage *Stage) string {
	return archimateelement.GongGetIdentifier(stage)
}

func (connectionshape *ConnectionShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(connectionshape, connectionshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (connectionshape *ConnectionShape) GongGetReferenceIdentifier(stage *Stage) string {
	return connectionshape.GongGetIdentifier(stage)
}

func (controlpointshape *ControlPointShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(controlpointshape, controlpointshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (controlpointshape *ControlPointShape) GongGetReferenceIdentifier(stage *Stage) string {
	return controlpointshape.GongGetIdentifier(stage)
}

func (diagram *Diagram) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagram, diagram.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagram *Diagram) GongGetReferenceIdentifier(stage *Stage) string {
	return diagram.GongGetIdentifier(stage)
}

func (diagramgroupshape *DiagramGroupShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramgroupshape, diagramgroupshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramgroupshape *DiagramGroupShape) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramgroupshape.GongGetIdentifier(stage)
}

func (diagramnoteshape *DiagramNoteShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramnoteshape, diagramnoteshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramnoteshape *DiagramNoteShape) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramnoteshape.GongGetIdentifier(stage)
}

func (elementshape *ElementShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(elementshape, elementshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (elementshape *ElementShape) GongGetReferenceIdentifier(stage *Stage) string {
	return elementshape.GongGetIdentifier(stage)
}

func (folder *Folder) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(folder, folder.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (folder *Folder) GongGetReferenceIdentifier(stage *Stage) string {
	return folder.GongGetIdentifier(stage)
}

func (library *Library) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(library, library.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (library *Library) GongGetReferenceIdentifier(stage *Stage) string {
	return library.GongGetIdentifier(stage)
}

func (property *Property) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(property, property.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (property *Property) GongGetReferenceIdentifier(stage *Stage) string {
	return property.GongGetIdentifier(stage)
}

func (relationship *Relationship) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(relationship, relationship.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (relationship *Relationship) GongGetReferenceIdentifier(stage *Stage) string {
	return relationship.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (archimateelement *ArchimateElement) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(archimateelement.GongGetIdentifier(stage), "ArchimateElement", archimateelement.Name)
}

func (connectionshape *ConnectionShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(connectionshape.GongGetIdentifier(stage), "ConnectionShape", connectionshape.Name)
}

func (controlpointshape *ControlPointShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(controlpointshape.GongGetIdentifier(stage), "ControlPointShape", controlpointshape.Name)
}

func (diagram *Diagram) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagram.GongGetIdentifier(stage), "Diagram", diagram.Name)
}

func (diagramgroupshape *DiagramGroupShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramgroupshape.GongGetIdentifier(stage), "DiagramGroupShape", diagramgroupshape.Name)
}

func (diagramnoteshape *DiagramNoteShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramnoteshape.GongGetIdentifier(stage), "DiagramNoteShape", diagramnoteshape.Name)
}

func (elementshape *ElementShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(elementshape.GongGetIdentifier(stage), "ElementShape", elementshape.Name)
}

func (folder *Folder) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(folder.GongGetIdentifier(stage), "Folder", folder.Name)
}

func (library *Library) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(library.GongGetIdentifier(stage), "Library", library.Name)
}

func (property *Property) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(property.GongGetIdentifier(stage), "Property", property.Name)
}

func (relationship *Relationship) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(relationship.GongGetIdentifier(stage), "Relationship", relationship.Name)
}

// insertion point for unstaging
func (archimateelement *ArchimateElement) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(archimateelement.GongGetReferenceIdentifier(stage))
}

func (connectionshape *ConnectionShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(connectionshape.GongGetReferenceIdentifier(stage))
}

func (controlpointshape *ControlPointShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(controlpointshape.GongGetReferenceIdentifier(stage))
}

func (diagram *Diagram) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagram.GongGetReferenceIdentifier(stage))
}

func (diagramgroupshape *DiagramGroupShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramgroupshape.GongGetReferenceIdentifier(stage))
}

func (diagramnoteshape *DiagramNoteShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramnoteshape.GongGetReferenceIdentifier(stage))
}

func (elementshape *ElementShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(elementshape.GongGetReferenceIdentifier(stage))
}

func (folder *Folder) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(folder.GongGetReferenceIdentifier(stage))
}

func (library *Library) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(library.GongGetReferenceIdentifier(stage))
}

func (property *Property) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(property.GongGetReferenceIdentifier(stage))
}

func (relationship *Relationship) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(relationship.GongGetReferenceIdentifier(stage))
}

func GongIntToLetters(number int32) (letters string) {
	number--
	if firstLetter := number / 26; firstLetter > 0 {
		letters += GongIntToLetters(firstLetter)
		letters += string('A' + number%26)
	} else {
		letters += string('A' + number)
	}

	return
}

// GongGenerateReproducibleUUIDv4 creates a deterministic UUIDv4 based on a string and a positive integer.
func GongGenerateReproducibleUUIDv4(seedStr string, seedInt uint64) string {
	// 1. Create a deterministic hash from the inputs using SHA-256
	h := sha256.New()

	// Write the string to the hash
	h.Write([]byte(seedStr))

	// Write the integer to the hash (using BigEndian to ensure consistency across architectures)
	intBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(intBytes, seedInt)
	h.Write(intBytes)

	// 2. Extract the first 16 bytes from our resulting hash
	hashBytes := h.Sum(nil)
	uuid := make([]byte, 16)
	copy(uuid, hashBytes[:16])

	// 3. Set the Version to 4 (0100 in binary)
	// We take the 7th byte, clear the top 4 bits with & 0x0f, and set the top bits to 0100 with | 0x40
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// 4. Set the Variant to RFC4122 (10 in binary)
	// We take the 9th byte, clear the top 2 bits with & 0x3f, and set the top bits to 10 with | 0x80
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	// 5. Format and return the byte array as a standard UUID string
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

func __gong__appendInstances[T interface {
	comparable
	GongstructIF
}](res []GongstructIF, m map[T]struct{}) []GongstructIF {
	for instance := range m {
		res = append(res, instance)
	}
	return res
}

func __gong__getUUID(stage *Stage, instance GongstructIF) string {
	if __gong__, ok := any(instance).(interface{ GongGetUUIDCustom(stage *Stage) string }); ok {
		return __gong__.GongGetUUIDCustom(stage)
	}
	return GongGenerateReproducibleUUIDv4(GongGetGongstructNameFromPointer(instance), uint64(stage.GetOrder(instance)))
}

func __gong__computeReferencePass1[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	staged map[T]struct{},
	ref *map[T]T,
	refOrder *map[T]uint,
	inst *map[T]T,
) {
	*ref = make(map[T]T, len(staged))
	*refOrder = make(map[T]uint, len(staged))
	*inst = make(map[T]T, len(staged))
	for instance := range staged {
		_copy := instance.GongCopy().(T)
		(*ref)[instance] = _copy
		(*inst)[_copy] = instance
		(*refOrder)[_copy] = instance.GongGetOrder(stage)
	}
}

func __gong__computeReferencePass2[T interface {
	comparable
	GongstructIF
	GongReconstructPointersFromReferences(*Stage, T)
}](staged map[T]struct{}, reference map[T]T, stage *Stage) {
	for instance := range staged {
		reference[instance].GongReconstructPointersFromReferences(stage, instance)
	}
}

func __gong__getOrder[T comparable](stagedOrder, refOrder map[T]uint, instance T, typeName string) uint {
	if order, ok := stagedOrder[instance]; ok {
		return order
	}
	if order, ok := refOrder[instance]; ok {
		return order
	}
	log.Printf("instance %p of type %s was not staged and does not have a reference order", any(instance), typeName)
	return 0
}

func __gong__formatIdentifier(s GongstructIF, order uint) string {
	return fmt.Sprintf("__models__%s__%08d_", s.GongGetGongstructName(), order)
}

func __gong__marshallIdentifier(identifier, structName, name string) string {
	decl := strings.ReplaceAll(GongIdentifiersDecls, "{{Identifier}}", identifier)
	decl = strings.ReplaceAll(decl, "{{GeneratedStructName}}", structName)
	return strings.ReplaceAll(decl, "{{GeneratedFieldNameValue}}", __gong__toRawStringLiteral(name))
}

func __gong__marshallUnstaging(identifier string) string {
	return strings.ReplaceAll(GongUnstageStmt, "{{Identifier}}", identifier)
}

// end of template

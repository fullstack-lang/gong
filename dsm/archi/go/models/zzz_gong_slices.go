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
	if stage.ProcessStage != nil {
		stage.ProcessStage.ComputeReverseMaps()
	}
	if stage.StructureStage != nil {
		stage.StructureStage.ComputeReverseMaps()
	}
	// insertion point per named struct
	// Compute reverse map for named struct DiagramArchi
	// insertion point per field
	stage.DiagramArchi_ResourceAllocations_reverseMap = make(map[*ResourceAllocation]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _resourceallocation := range diagramarchi.ResourceAllocations {
			stage.DiagramArchi_ResourceAllocations_reverseMap[_resourceallocation] = diagramarchi
		}
	}
	stage.DiagramArchi_ResourceAllocation_Shapes_reverseMap = make(map[*ResourceAllocationShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _resourceallocationshape := range diagramarchi.ResourceAllocation_Shapes {
			stage.DiagramArchi_ResourceAllocation_Shapes_reverseMap[_resourceallocationshape] = diagramarchi
		}
	}
	stage.DiagramArchi_DataCorrespondences_reverseMap = make(map[*DataCorrespondence]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _datacorrespondence := range diagramarchi.DataCorrespondences {
			stage.DiagramArchi_DataCorrespondences_reverseMap[_datacorrespondence] = diagramarchi
		}
	}
	stage.DiagramArchi_DataCorrespondence_Shapes_reverseMap = make(map[*DataCorrespondenceShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _datacorrespondenceshape := range diagramarchi.DataCorrespondence_Shapes {
			stage.DiagramArchi_DataCorrespondence_Shapes_reverseMap[_datacorrespondenceshape] = diagramarchi
		}
	}
	stage.DiagramArchi_ProcessParticipant_Shapes_reverseMap = make(map[*ProcessParticipantShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _processparticipantshape := range diagramarchi.ProcessParticipant_Shapes {
			stage.DiagramArchi_ProcessParticipant_Shapes_reverseMap[_processparticipantshape] = diagramarchi
		}
	}
	stage.DiagramArchi_ProcessResource_Shapes_reverseMap = make(map[*ProcessResourceShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _processresourceshape := range diagramarchi.ProcessResource_Shapes {
			stage.DiagramArchi_ProcessResource_Shapes_reverseMap[_processresourceshape] = diagramarchi
		}
	}
	stage.DiagramArchi_ProcessData_Shapes_reverseMap = make(map[*ProcessDataShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _processdatashape := range diagramarchi.ProcessData_Shapes {
			stage.DiagramArchi_ProcessData_Shapes_reverseMap[_processdatashape] = diagramarchi
		}
	}
	stage.DiagramArchi_StructureSystem_Shapes_reverseMap = make(map[*StructureSystemShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _structuresystemshape := range diagramarchi.StructureSystem_Shapes {
			stage.DiagramArchi_StructureSystem_Shapes_reverseMap[_structuresystemshape] = diagramarchi
		}
	}
	stage.DiagramArchi_StructurePart_Shapes_reverseMap = make(map[*StructurePartShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _structurepartshape := range diagramarchi.StructurePart_Shapes {
			stage.DiagramArchi_StructurePart_Shapes_reverseMap[_structurepartshape] = diagramarchi
		}
	}
	stage.DiagramArchi_StructureData_Shapes_reverseMap = make(map[*StructureDataShape]*DiagramArchi)
	for diagramarchi := range stage.DiagramArchis {
		_ = diagramarchi
		for _, _structuredatashape := range diagramarchi.StructureData_Shapes {
			stage.DiagramArchi_StructureData_Shapes_reverseMap[_structuredatashape] = diagramarchi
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
	stage.Library_ResourceAllocations_reverseMap = make(map[*ResourceAllocation]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _resourceallocation := range library.ResourceAllocations {
			stage.Library_ResourceAllocations_reverseMap[_resourceallocation] = library
		}
	}
	stage.Library_DataCorrespondences_reverseMap = make(map[*DataCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _datacorrespondence := range library.DataCorrespondences {
			stage.Library_DataCorrespondences_reverseMap[_datacorrespondence] = library
		}
	}
	stage.Library_Diagrams_reverseMap = make(map[*DiagramArchi]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramarchi := range library.Diagrams {
			stage.Library_Diagrams_reverseMap[_diagramarchi] = library
		}
	}
	stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[_library] = library
		}
	}
	stage.Library_ResourceAllocationsWhoseNodeIsExpanded_reverseMap = make(map[*ResourceAllocation]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _resourceallocation := range library.ResourceAllocationsWhoseNodeIsExpanded {
			stage.Library_ResourceAllocationsWhoseNodeIsExpanded_reverseMap[_resourceallocation] = library
		}
	}
	stage.Library_DataCorrespondencesWhoseNodeIsExpanded_reverseMap = make(map[*DataCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _datacorrespondence := range library.DataCorrespondencesWhoseNodeIsExpanded {
			stage.Library_DataCorrespondencesWhoseNodeIsExpanded_reverseMap[_datacorrespondence] = library
		}
	}
	stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*DiagramArchi]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramarchi := range library.DiagramsWhoseNodeIsExpanded {
			stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[_diagramarchi] = library
		}
	}

	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.DataCorrespondences)

	res = __gong__appendInstances(res, stage.DataCorrespondenceShapes)

	res = __gong__appendInstances(res, stage.DiagramArchis)

	res = __gong__appendInstances(res, stage.Librarys)

	res = __gong__appendInstances(res, stage.ProcessDataShapes)

	res = __gong__appendInstances(res, stage.ProcessParticipantShapes)

	res = __gong__appendInstances(res, stage.ProcessResourceShapes)

	res = __gong__appendInstances(res, stage.ResourceAllocations)

	res = __gong__appendInstances(res, stage.ResourceAllocationShapes)

	res = __gong__appendInstances(res, stage.StructureDataShapes)

	res = __gong__appendInstances(res, stage.StructurePartShapes)

	res = __gong__appendInstances(res, stage.StructureSystemShapes)

	return
}

// insertion point per named struct
func (datacorrespondence *DataCorrespondence) GongCopy() GongstructIF {
	newInstance := new(DataCorrespondence)
	datacorrespondence.GongCopyBasicFields(newInstance)
	return newInstance
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongCopy() GongstructIF {
	newInstance := new(DataCorrespondenceShape)
	datacorrespondenceshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramarchi *DiagramArchi) GongCopy() GongstructIF {
	newInstance := new(DiagramArchi)
	diagramarchi.GongCopyBasicFields(newInstance)
	return newInstance
}

func (library *Library) GongCopy() GongstructIF {
	newInstance := new(Library)
	library.GongCopyBasicFields(newInstance)
	return newInstance
}

func (processdatashape *ProcessDataShape) GongCopy() GongstructIF {
	newInstance := new(ProcessDataShape)
	processdatashape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (processparticipantshape *ProcessParticipantShape) GongCopy() GongstructIF {
	newInstance := new(ProcessParticipantShape)
	processparticipantshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (processresourceshape *ProcessResourceShape) GongCopy() GongstructIF {
	newInstance := new(ProcessResourceShape)
	processresourceshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (resourceallocation *ResourceAllocation) GongCopy() GongstructIF {
	newInstance := new(ResourceAllocation)
	resourceallocation.GongCopyBasicFields(newInstance)
	return newInstance
}

func (resourceallocationshape *ResourceAllocationShape) GongCopy() GongstructIF {
	newInstance := new(ResourceAllocationShape)
	resourceallocationshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (structuredatashape *StructureDataShape) GongCopy() GongstructIF {
	newInstance := new(StructureDataShape)
	structuredatashape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (structurepartshape *StructurePartShape) GongCopy() GongstructIF {
	newInstance := new(StructurePartShape)
	structurepartshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (structuresystemshape *StructureSystemShape) GongCopy() GongstructIF {
	newInstance := new(StructureSystemShape)
	structuresystemshape.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (datacorrespondence *DataCorrespondence) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, datacorrespondence)
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, datacorrespondenceshape)
}

func (diagramarchi *DiagramArchi) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramarchi)
}

func (library *Library) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, library)
}

func (processdatashape *ProcessDataShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, processdatashape)
}

func (processparticipantshape *ProcessParticipantShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, processparticipantshape)
}

func (processresourceshape *ProcessResourceShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, processresourceshape)
}

func (resourceallocation *ResourceAllocation) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, resourceallocation)
}

func (resourceallocationshape *ResourceAllocationShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, resourceallocationshape)
}

func (structuredatashape *StructureDataShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, structuredatashape)
}

func (structurepartshape *StructurePartShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, structurepartshape)
}

func (structuresystemshape *StructureSystemShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, structuresystemshape)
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
		stage.DataCorrespondences,
		stage.DataCorrespondence_stagedOrder,
		stage.DataCorrespondences_reference,
		&stage.DataCorrespondences_referenceOrder,
		stage.DataCorrespondences_instance,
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
		stage.DataCorrespondenceShapes,
		stage.DataCorrespondenceShape_stagedOrder,
		stage.DataCorrespondenceShapes_reference,
		&stage.DataCorrespondenceShapes_referenceOrder,
		stage.DataCorrespondenceShapes_instance,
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
		stage.DiagramArchis,
		stage.DiagramArchi_stagedOrder,
		stage.DiagramArchis_reference,
		&stage.DiagramArchis_referenceOrder,
		stage.DiagramArchis_instance,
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
		stage.ProcessDataShapes,
		stage.ProcessDataShape_stagedOrder,
		stage.ProcessDataShapes_reference,
		&stage.ProcessDataShapes_referenceOrder,
		stage.ProcessDataShapes_instance,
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
		stage.ProcessParticipantShapes,
		stage.ProcessParticipantShape_stagedOrder,
		stage.ProcessParticipantShapes_reference,
		&stage.ProcessParticipantShapes_referenceOrder,
		stage.ProcessParticipantShapes_instance,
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
		stage.ProcessResourceShapes,
		stage.ProcessResourceShape_stagedOrder,
		stage.ProcessResourceShapes_reference,
		&stage.ProcessResourceShapes_referenceOrder,
		stage.ProcessResourceShapes_instance,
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
		stage.ResourceAllocations,
		stage.ResourceAllocation_stagedOrder,
		stage.ResourceAllocations_reference,
		&stage.ResourceAllocations_referenceOrder,
		stage.ResourceAllocations_instance,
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
		stage.ResourceAllocationShapes,
		stage.ResourceAllocationShape_stagedOrder,
		stage.ResourceAllocationShapes_reference,
		&stage.ResourceAllocationShapes_referenceOrder,
		stage.ResourceAllocationShapes_instance,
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
		stage.StructureDataShapes,
		stage.StructureDataShape_stagedOrder,
		stage.StructureDataShapes_reference,
		&stage.StructureDataShapes_referenceOrder,
		stage.StructureDataShapes_instance,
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
		stage.StructurePartShapes,
		stage.StructurePartShape_stagedOrder,
		stage.StructurePartShapes_reference,
		&stage.StructurePartShapes_referenceOrder,
		stage.StructurePartShapes_instance,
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
		stage.StructureSystemShapes,
		stage.StructureSystemShape_stagedOrder,
		stage.StructureSystemShapes_reference,
		&stage.StructureSystemShapes_referenceOrder,
		stage.StructureSystemShapes_instance,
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
	if stage.ProcessStage != nil {
		stage.ProcessStage.ComputeReferenceAndOrders()
	}
	if stage.StructureStage != nil {
		stage.StructureStage.ComputeReferenceAndOrders()
	}
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.DataCorrespondences, &stage.DataCorrespondences_reference, &stage.DataCorrespondences_referenceOrder, &stage.DataCorrespondences_instance)

	__gong__computeReferencePass1(stage, stage.DataCorrespondenceShapes, &stage.DataCorrespondenceShapes_reference, &stage.DataCorrespondenceShapes_referenceOrder, &stage.DataCorrespondenceShapes_instance)

	__gong__computeReferencePass1(stage, stage.DiagramArchis, &stage.DiagramArchis_reference, &stage.DiagramArchis_referenceOrder, &stage.DiagramArchis_instance)

	__gong__computeReferencePass1(stage, stage.Librarys, &stage.Librarys_reference, &stage.Librarys_referenceOrder, &stage.Librarys_instance)

	__gong__computeReferencePass1(stage, stage.ProcessDataShapes, &stage.ProcessDataShapes_reference, &stage.ProcessDataShapes_referenceOrder, &stage.ProcessDataShapes_instance)

	__gong__computeReferencePass1(stage, stage.ProcessParticipantShapes, &stage.ProcessParticipantShapes_reference, &stage.ProcessParticipantShapes_referenceOrder, &stage.ProcessParticipantShapes_instance)

	__gong__computeReferencePass1(stage, stage.ProcessResourceShapes, &stage.ProcessResourceShapes_reference, &stage.ProcessResourceShapes_referenceOrder, &stage.ProcessResourceShapes_instance)

	__gong__computeReferencePass1(stage, stage.ResourceAllocations, &stage.ResourceAllocations_reference, &stage.ResourceAllocations_referenceOrder, &stage.ResourceAllocations_instance)

	__gong__computeReferencePass1(stage, stage.ResourceAllocationShapes, &stage.ResourceAllocationShapes_reference, &stage.ResourceAllocationShapes_referenceOrder, &stage.ResourceAllocationShapes_instance)

	__gong__computeReferencePass1(stage, stage.StructureDataShapes, &stage.StructureDataShapes_reference, &stage.StructureDataShapes_referenceOrder, &stage.StructureDataShapes_instance)

	__gong__computeReferencePass1(stage, stage.StructurePartShapes, &stage.StructurePartShapes_reference, &stage.StructurePartShapes_referenceOrder, &stage.StructurePartShapes_instance)

	__gong__computeReferencePass1(stage, stage.StructureSystemShapes, &stage.StructureSystemShapes_reference, &stage.StructureSystemShapes_referenceOrder, &stage.StructureSystemShapes_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.DataCorrespondences, stage.DataCorrespondences_reference, stage)

	__gong__computeReferencePass2(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShapes_reference, stage)

	__gong__computeReferencePass2(stage.DiagramArchis, stage.DiagramArchis_reference, stage)

	__gong__computeReferencePass2(stage.Librarys, stage.Librarys_reference, stage)

	__gong__computeReferencePass2(stage.ProcessDataShapes, stage.ProcessDataShapes_reference, stage)

	__gong__computeReferencePass2(stage.ProcessParticipantShapes, stage.ProcessParticipantShapes_reference, stage)

	__gong__computeReferencePass2(stage.ProcessResourceShapes, stage.ProcessResourceShapes_reference, stage)

	__gong__computeReferencePass2(stage.ResourceAllocations, stage.ResourceAllocations_reference, stage)

	__gong__computeReferencePass2(stage.ResourceAllocationShapes, stage.ResourceAllocationShapes_reference, stage)

	__gong__computeReferencePass2(stage.StructureDataShapes, stage.StructureDataShapes_reference, stage)

	__gong__computeReferencePass2(stage.StructurePartShapes, stage.StructurePartShapes_reference, stage)

	__gong__computeReferencePass2(stage.StructureSystemShapes, stage.StructureSystemShapes_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (datacorrespondence *DataCorrespondence) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DataCorrespondence_stagedOrder, stage.DataCorrespondences_referenceOrder, datacorrespondence, "DataCorrespondence")
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DataCorrespondenceShape_stagedOrder, stage.DataCorrespondenceShapes_referenceOrder, datacorrespondenceshape, "DataCorrespondenceShape")
}

func (diagramarchi *DiagramArchi) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramArchi_stagedOrder, stage.DiagramArchis_referenceOrder, diagramarchi, "DiagramArchi")
}

func (library *Library) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Library_stagedOrder, stage.Librarys_referenceOrder, library, "Library")
}

func (processdatashape *ProcessDataShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ProcessDataShape_stagedOrder, stage.ProcessDataShapes_referenceOrder, processdatashape, "ProcessDataShape")
}

func (processparticipantshape *ProcessParticipantShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ProcessParticipantShape_stagedOrder, stage.ProcessParticipantShapes_referenceOrder, processparticipantshape, "ProcessParticipantShape")
}

func (processresourceshape *ProcessResourceShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ProcessResourceShape_stagedOrder, stage.ProcessResourceShapes_referenceOrder, processresourceshape, "ProcessResourceShape")
}

func (resourceallocation *ResourceAllocation) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ResourceAllocation_stagedOrder, stage.ResourceAllocations_referenceOrder, resourceallocation, "ResourceAllocation")
}

func (resourceallocationshape *ResourceAllocationShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ResourceAllocationShape_stagedOrder, stage.ResourceAllocationShapes_referenceOrder, resourceallocationshape, "ResourceAllocationShape")
}

func (structuredatashape *StructureDataShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.StructureDataShape_stagedOrder, stage.StructureDataShapes_referenceOrder, structuredatashape, "StructureDataShape")
}

func (structurepartshape *StructurePartShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.StructurePartShape_stagedOrder, stage.StructurePartShapes_referenceOrder, structurepartshape, "StructurePartShape")
}

func (structuresystemshape *StructureSystemShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.StructureSystemShape_stagedOrder, stage.StructureSystemShapes_referenceOrder, structuresystemshape, "StructureSystemShape")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (datacorrespondence *DataCorrespondence) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(datacorrespondence, datacorrespondence.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (datacorrespondence *DataCorrespondence) GongGetReferenceIdentifier(stage *Stage) string {
	return datacorrespondence.GongGetIdentifier(stage)
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(datacorrespondenceshape, datacorrespondenceshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (datacorrespondenceshape *DataCorrespondenceShape) GongGetReferenceIdentifier(stage *Stage) string {
	return datacorrespondenceshape.GongGetIdentifier(stage)
}

func (diagramarchi *DiagramArchi) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramarchi, diagramarchi.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramarchi *DiagramArchi) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramarchi.GongGetIdentifier(stage)
}

func (library *Library) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(library, library.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (library *Library) GongGetReferenceIdentifier(stage *Stage) string {
	return library.GongGetIdentifier(stage)
}

func (processdatashape *ProcessDataShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(processdatashape, processdatashape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (processdatashape *ProcessDataShape) GongGetReferenceIdentifier(stage *Stage) string {
	return processdatashape.GongGetIdentifier(stage)
}

func (processparticipantshape *ProcessParticipantShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(processparticipantshape, processparticipantshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (processparticipantshape *ProcessParticipantShape) GongGetReferenceIdentifier(stage *Stage) string {
	return processparticipantshape.GongGetIdentifier(stage)
}

func (processresourceshape *ProcessResourceShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(processresourceshape, processresourceshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (processresourceshape *ProcessResourceShape) GongGetReferenceIdentifier(stage *Stage) string {
	return processresourceshape.GongGetIdentifier(stage)
}

func (resourceallocation *ResourceAllocation) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(resourceallocation, resourceallocation.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (resourceallocation *ResourceAllocation) GongGetReferenceIdentifier(stage *Stage) string {
	return resourceallocation.GongGetIdentifier(stage)
}

func (resourceallocationshape *ResourceAllocationShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(resourceallocationshape, resourceallocationshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (resourceallocationshape *ResourceAllocationShape) GongGetReferenceIdentifier(stage *Stage) string {
	return resourceallocationshape.GongGetIdentifier(stage)
}

func (structuredatashape *StructureDataShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(structuredatashape, structuredatashape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (structuredatashape *StructureDataShape) GongGetReferenceIdentifier(stage *Stage) string {
	return structuredatashape.GongGetIdentifier(stage)
}

func (structurepartshape *StructurePartShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(structurepartshape, structurepartshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (structurepartshape *StructurePartShape) GongGetReferenceIdentifier(stage *Stage) string {
	return structurepartshape.GongGetIdentifier(stage)
}

func (structuresystemshape *StructureSystemShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(structuresystemshape, structuresystemshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (structuresystemshape *StructureSystemShape) GongGetReferenceIdentifier(stage *Stage) string {
	return structuresystemshape.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (datacorrespondence *DataCorrespondence) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(datacorrespondence.GongGetIdentifier(stage), "DataCorrespondence", datacorrespondence.Name)
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(datacorrespondenceshape.GongGetIdentifier(stage), "DataCorrespondenceShape", datacorrespondenceshape.Name)
}

func (diagramarchi *DiagramArchi) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramarchi.GongGetIdentifier(stage), "DiagramArchi", diagramarchi.Name)
}

func (library *Library) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(library.GongGetIdentifier(stage), "Library", library.Name)
}

func (processdatashape *ProcessDataShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(processdatashape.GongGetIdentifier(stage), "ProcessDataShape", processdatashape.Name)
}

func (processparticipantshape *ProcessParticipantShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(processparticipantshape.GongGetIdentifier(stage), "ProcessParticipantShape", processparticipantshape.Name)
}

func (processresourceshape *ProcessResourceShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(processresourceshape.GongGetIdentifier(stage), "ProcessResourceShape", processresourceshape.Name)
}

func (resourceallocation *ResourceAllocation) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(resourceallocation.GongGetIdentifier(stage), "ResourceAllocation", resourceallocation.Name)
}

func (resourceallocationshape *ResourceAllocationShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(resourceallocationshape.GongGetIdentifier(stage), "ResourceAllocationShape", resourceallocationshape.Name)
}

func (structuredatashape *StructureDataShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(structuredatashape.GongGetIdentifier(stage), "StructureDataShape", structuredatashape.Name)
}

func (structurepartshape *StructurePartShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(structurepartshape.GongGetIdentifier(stage), "StructurePartShape", structurepartshape.Name)
}

func (structuresystemshape *StructureSystemShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(structuresystemshape.GongGetIdentifier(stage), "StructureSystemShape", structuresystemshape.Name)
}

// insertion point for unstaging
func (datacorrespondence *DataCorrespondence) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(datacorrespondence.GongGetReferenceIdentifier(stage))
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(datacorrespondenceshape.GongGetReferenceIdentifier(stage))
}

func (diagramarchi *DiagramArchi) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramarchi.GongGetReferenceIdentifier(stage))
}

func (library *Library) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(library.GongGetReferenceIdentifier(stage))
}

func (processdatashape *ProcessDataShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(processdatashape.GongGetReferenceIdentifier(stage))
}

func (processparticipantshape *ProcessParticipantShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(processparticipantshape.GongGetReferenceIdentifier(stage))
}

func (processresourceshape *ProcessResourceShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(processresourceshape.GongGetReferenceIdentifier(stage))
}

func (resourceallocation *ResourceAllocation) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(resourceallocation.GongGetReferenceIdentifier(stage))
}

func (resourceallocationshape *ResourceAllocationShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(resourceallocationshape.GongGetReferenceIdentifier(stage))
}

func (structuredatashape *StructureDataShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(structuredatashape.GongGetReferenceIdentifier(stage))
}

func (structurepartshape *StructurePartShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(structurepartshape.GongGetReferenceIdentifier(stage))
}

func (structuresystemshape *StructureSystemShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(structuresystemshape.GongGetReferenceIdentifier(stage))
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

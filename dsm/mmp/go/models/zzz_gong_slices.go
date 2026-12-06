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
	if stage.BookStage != nil {
		stage.BookStage.ComputeReverseMaps()
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.ComputeReverseMaps()
	}
	// insertion point per named struct
	// Compute reverse map for named struct ContentCorrespondence
	// insertion point per field
	stage.ContentCorrespondence_CaptureConceptSets_reverseMap = make(map[*CaptureConceptSet]*ContentCorrespondence)
	for contentcorrespondence := range stage.ContentCorrespondences {
		_ = contentcorrespondence
		for _, _captureconceptset := range contentcorrespondence.CaptureConceptSets {
			stage.ContentCorrespondence_CaptureConceptSets_reverseMap[_captureconceptset] = contentcorrespondence
		}
	}

	// Compute reverse map for named struct DiagramCorrespondence
	// insertion point per field
	stage.DiagramCorrespondence_CaptureConceptSets_reverseMap = make(map[*CaptureConceptSet]*DiagramCorrespondence)
	for diagramcorrespondence := range stage.DiagramCorrespondences {
		_ = diagramcorrespondence
		for _, _captureconceptset := range diagramcorrespondence.CaptureConceptSets {
			stage.DiagramCorrespondence_CaptureConceptSets_reverseMap[_captureconceptset] = diagramcorrespondence
		}
	}

	// Compute reverse map for named struct DiagramMmp
	// insertion point per field
	stage.DiagramMmp_ContentCorrespondences_reverseMap = make(map[*ContentCorrespondence]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _contentcorrespondence := range diagrammmp.ContentCorrespondences {
			stage.DiagramMmp_ContentCorrespondences_reverseMap[_contentcorrespondence] = diagrammmp
		}
	}
	stage.DiagramMmp_ContentCorrespondence_Shapes_reverseMap = make(map[*ContentCorrespondenceShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _contentcorrespondenceshape := range diagrammmp.ContentCorrespondence_Shapes {
			stage.DiagramMmp_ContentCorrespondence_Shapes_reverseMap[_contentcorrespondenceshape] = diagrammmp
		}
	}
	stage.DiagramMmp_DiagramCorrespondences_reverseMap = make(map[*DiagramCorrespondence]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _diagramcorrespondence := range diagrammmp.DiagramCorrespondences {
			stage.DiagramMmp_DiagramCorrespondences_reverseMap[_diagramcorrespondence] = diagrammmp
		}
	}
	stage.DiagramMmp_DiagramCorrespondence_Shapes_reverseMap = make(map[*DiagramCorrespondenceShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _diagramcorrespondenceshape := range diagrammmp.DiagramCorrespondence_Shapes {
			stage.DiagramMmp_DiagramCorrespondence_Shapes_reverseMap[_diagramcorrespondenceshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureConceptSet_Shapes_reverseMap = make(map[*CaptureConceptSetShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _captureconceptsetshape := range diagrammmp.CaptureConceptSet_Shapes {
			stage.DiagramMmp_CaptureConceptSet_Shapes_reverseMap[_captureconceptsetshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureStakeholder_Shapes_reverseMap = make(map[*CaptureStakeholderShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _capturestakeholdershape := range diagrammmp.CaptureStakeholder_Shapes {
			stage.DiagramMmp_CaptureStakeholder_Shapes_reverseMap[_capturestakeholdershape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureConcern_Shapes_reverseMap = make(map[*CaptureConcernShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _captureconcernshape := range diagrammmp.CaptureConcern_Shapes {
			stage.DiagramMmp_CaptureConcern_Shapes_reverseMap[_captureconcernshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureDeliverable_Shapes_reverseMap = make(map[*CaptureDeliverableShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _capturedeliverableshape := range diagrammmp.CaptureDeliverable_Shapes {
			stage.DiagramMmp_CaptureDeliverable_Shapes_reverseMap[_capturedeliverableshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureRequirement_Shapes_reverseMap = make(map[*CaptureRequirementShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _capturerequirementshape := range diagrammmp.CaptureRequirement_Shapes {
			stage.DiagramMmp_CaptureRequirement_Shapes_reverseMap[_capturerequirementshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureView_Shapes_reverseMap = make(map[*CaptureViewShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _captureviewshape := range diagrammmp.CaptureView_Shapes {
			stage.DiagramMmp_CaptureView_Shapes_reverseMap[_captureviewshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureConcept_Shapes_reverseMap = make(map[*CaptureConceptShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _captureconceptshape := range diagrammmp.CaptureConcept_Shapes {
			stage.DiagramMmp_CaptureConcept_Shapes_reverseMap[_captureconceptshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureNote_Shapes_reverseMap = make(map[*CaptureNoteShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _capturenoteshape := range diagrammmp.CaptureNote_Shapes {
			stage.DiagramMmp_CaptureNote_Shapes_reverseMap[_capturenoteshape] = diagrammmp
		}
	}
	stage.DiagramMmp_CaptureDiagram_Shapes_reverseMap = make(map[*CaptureDiagramShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _capturediagramshape := range diagrammmp.CaptureDiagram_Shapes {
			stage.DiagramMmp_CaptureDiagram_Shapes_reverseMap[_capturediagramshape] = diagrammmp
		}
	}
	stage.DiagramMmp_BookTargetBook_Shapes_reverseMap = make(map[*BookTargetBookShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _booktargetbookshape := range diagrammmp.BookTargetBook_Shapes {
			stage.DiagramMmp_BookTargetBook_Shapes_reverseMap[_booktargetbookshape] = diagrammmp
		}
	}
	stage.DiagramMmp_BookTargetChapter_Shapes_reverseMap = make(map[*BookTargetChapterShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _booktargetchaptershape := range diagrammmp.BookTargetChapter_Shapes {
			stage.DiagramMmp_BookTargetChapter_Shapes_reverseMap[_booktargetchaptershape] = diagrammmp
		}
	}
	stage.DiagramMmp_BookTargetParagraph_Shapes_reverseMap = make(map[*BookTargetParagraphShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _booktargetparagraphshape := range diagrammmp.BookTargetParagraph_Shapes {
			stage.DiagramMmp_BookTargetParagraph_Shapes_reverseMap[_booktargetparagraphshape] = diagrammmp
		}
	}
	stage.DiagramMmp_BookTargetImage_Shapes_reverseMap = make(map[*BookTargetImageShape]*DiagramMmp)
	for diagrammmp := range stage.DiagramMmps {
		_ = diagrammmp
		for _, _booktargetimageshape := range diagrammmp.BookTargetImage_Shapes {
			stage.DiagramMmp_BookTargetImage_Shapes_reverseMap[_booktargetimageshape] = diagrammmp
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
	stage.Library_CaptureConceptSets_reverseMap = make(map[*CaptureConceptSet]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _captureconceptset := range library.CaptureConceptSets {
			stage.Library_CaptureConceptSets_reverseMap[_captureconceptset] = library
		}
	}
	stage.Library_ContentCorrespondences_reverseMap = make(map[*ContentCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _contentcorrespondence := range library.ContentCorrespondences {
			stage.Library_ContentCorrespondences_reverseMap[_contentcorrespondence] = library
		}
	}
	stage.Library_DiagramCorrespondences_reverseMap = make(map[*DiagramCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramcorrespondence := range library.DiagramCorrespondences {
			stage.Library_DiagramCorrespondences_reverseMap[_diagramcorrespondence] = library
		}
	}
	stage.Library_Diagrams_reverseMap = make(map[*DiagramMmp]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagrammmp := range library.Diagrams {
			stage.Library_Diagrams_reverseMap[_diagrammmp] = library
		}
	}
	stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[_library] = library
		}
	}
	stage.Library_ContentCorrespondencesWhoseNodeIsExpanded_reverseMap = make(map[*ContentCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _contentcorrespondence := range library.ContentCorrespondencesWhoseNodeIsExpanded {
			stage.Library_ContentCorrespondencesWhoseNodeIsExpanded_reverseMap[_contentcorrespondence] = library
		}
	}
	stage.Library_DiagramCorrespondencesWhoseNodeIsExpanded_reverseMap = make(map[*DiagramCorrespondence]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramcorrespondence := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
			stage.Library_DiagramCorrespondencesWhoseNodeIsExpanded_reverseMap[_diagramcorrespondence] = library
		}
	}
	stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*DiagramMmp]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagrammmp := range library.DiagramsWhoseNodeIsExpanded {
			stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[_diagrammmp] = library
		}
	}

	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.BookTargetBookShapes)

	res = __gong__appendInstances(res, stage.BookTargetChapterShapes)

	res = __gong__appendInstances(res, stage.BookTargetImageShapes)

	res = __gong__appendInstances(res, stage.BookTargetParagraphShapes)

	res = __gong__appendInstances(res, stage.CaptureConceptSets)

	res = __gong__appendInstances(res, stage.CaptureConceptSetShapes)

	res = __gong__appendInstances(res, stage.CaptureConceptShapes)

	res = __gong__appendInstances(res, stage.CaptureConcernShapes)

	res = __gong__appendInstances(res, stage.CaptureDeliverableShapes)

	res = __gong__appendInstances(res, stage.CaptureDiagramShapes)

	res = __gong__appendInstances(res, stage.CaptureNoteShapes)

	res = __gong__appendInstances(res, stage.CaptureRequirementShapes)

	res = __gong__appendInstances(res, stage.CaptureStakeholderShapes)

	res = __gong__appendInstances(res, stage.CaptureViewShapes)

	res = __gong__appendInstances(res, stage.ContentCorrespondences)

	res = __gong__appendInstances(res, stage.ContentCorrespondenceShapes)

	res = __gong__appendInstances(res, stage.DiagramCorrespondences)

	res = __gong__appendInstances(res, stage.DiagramCorrespondenceShapes)

	res = __gong__appendInstances(res, stage.DiagramMmps)

	res = __gong__appendInstances(res, stage.Librarys)

	return
}

// insertion point per named struct
func (booktargetbookshape *BookTargetBookShape) GongCopy() GongstructIF {
	newInstance := new(BookTargetBookShape)
	booktargetbookshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (booktargetchaptershape *BookTargetChapterShape) GongCopy() GongstructIF {
	newInstance := new(BookTargetChapterShape)
	booktargetchaptershape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (booktargetimageshape *BookTargetImageShape) GongCopy() GongstructIF {
	newInstance := new(BookTargetImageShape)
	booktargetimageshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongCopy() GongstructIF {
	newInstance := new(BookTargetParagraphShape)
	booktargetparagraphshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (captureconceptset *CaptureConceptSet) GongCopy() GongstructIF {
	newInstance := new(CaptureConceptSet)
	captureconceptset.GongCopyBasicFields(newInstance)
	return newInstance
}

func (captureconceptsetshape *CaptureConceptSetShape) GongCopy() GongstructIF {
	newInstance := new(CaptureConceptSetShape)
	captureconceptsetshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (captureconceptshape *CaptureConceptShape) GongCopy() GongstructIF {
	newInstance := new(CaptureConceptShape)
	captureconceptshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (captureconcernshape *CaptureConcernShape) GongCopy() GongstructIF {
	newInstance := new(CaptureConcernShape)
	captureconcernshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (capturedeliverableshape *CaptureDeliverableShape) GongCopy() GongstructIF {
	newInstance := new(CaptureDeliverableShape)
	capturedeliverableshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (capturediagramshape *CaptureDiagramShape) GongCopy() GongstructIF {
	newInstance := new(CaptureDiagramShape)
	capturediagramshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (capturenoteshape *CaptureNoteShape) GongCopy() GongstructIF {
	newInstance := new(CaptureNoteShape)
	capturenoteshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (capturerequirementshape *CaptureRequirementShape) GongCopy() GongstructIF {
	newInstance := new(CaptureRequirementShape)
	capturerequirementshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (capturestakeholdershape *CaptureStakeholderShape) GongCopy() GongstructIF {
	newInstance := new(CaptureStakeholderShape)
	capturestakeholdershape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (captureviewshape *CaptureViewShape) GongCopy() GongstructIF {
	newInstance := new(CaptureViewShape)
	captureviewshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (contentcorrespondence *ContentCorrespondence) GongCopy() GongstructIF {
	newInstance := new(ContentCorrespondence)
	contentcorrespondence.GongCopyBasicFields(newInstance)
	return newInstance
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongCopy() GongstructIF {
	newInstance := new(ContentCorrespondenceShape)
	contentcorrespondenceshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramcorrespondence *DiagramCorrespondence) GongCopy() GongstructIF {
	newInstance := new(DiagramCorrespondence)
	diagramcorrespondence.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongCopy() GongstructIF {
	newInstance := new(DiagramCorrespondenceShape)
	diagramcorrespondenceshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagrammmp *DiagramMmp) GongCopy() GongstructIF {
	newInstance := new(DiagramMmp)
	diagrammmp.GongCopyBasicFields(newInstance)
	return newInstance
}

func (library *Library) GongCopy() GongstructIF {
	newInstance := new(Library)
	library.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (booktargetbookshape *BookTargetBookShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, booktargetbookshape)
}

func (booktargetchaptershape *BookTargetChapterShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, booktargetchaptershape)
}

func (booktargetimageshape *BookTargetImageShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, booktargetimageshape)
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, booktargetparagraphshape)
}

func (captureconceptset *CaptureConceptSet) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, captureconceptset)
}

func (captureconceptsetshape *CaptureConceptSetShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, captureconceptsetshape)
}

func (captureconceptshape *CaptureConceptShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, captureconceptshape)
}

func (captureconcernshape *CaptureConcernShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, captureconcernshape)
}

func (capturedeliverableshape *CaptureDeliverableShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, capturedeliverableshape)
}

func (capturediagramshape *CaptureDiagramShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, capturediagramshape)
}

func (capturenoteshape *CaptureNoteShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, capturenoteshape)
}

func (capturerequirementshape *CaptureRequirementShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, capturerequirementshape)
}

func (capturestakeholdershape *CaptureStakeholderShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, capturestakeholdershape)
}

func (captureviewshape *CaptureViewShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, captureviewshape)
}

func (contentcorrespondence *ContentCorrespondence) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, contentcorrespondence)
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, contentcorrespondenceshape)
}

func (diagramcorrespondence *DiagramCorrespondence) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramcorrespondence)
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramcorrespondenceshape)
}

func (diagrammmp *DiagramMmp) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagrammmp)
}

func (library *Library) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, library)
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
		stage.BookTargetBookShapes,
		stage.BookTargetBookShape_stagedOrder,
		stage.BookTargetBookShapes_reference,
		&stage.BookTargetBookShapes_referenceOrder,
		stage.BookTargetBookShapes_instance,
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
		stage.BookTargetChapterShapes,
		stage.BookTargetChapterShape_stagedOrder,
		stage.BookTargetChapterShapes_reference,
		&stage.BookTargetChapterShapes_referenceOrder,
		stage.BookTargetChapterShapes_instance,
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
		stage.BookTargetImageShapes,
		stage.BookTargetImageShape_stagedOrder,
		stage.BookTargetImageShapes_reference,
		&stage.BookTargetImageShapes_referenceOrder,
		stage.BookTargetImageShapes_instance,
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
		stage.BookTargetParagraphShapes,
		stage.BookTargetParagraphShape_stagedOrder,
		stage.BookTargetParagraphShapes_reference,
		&stage.BookTargetParagraphShapes_referenceOrder,
		stage.BookTargetParagraphShapes_instance,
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
		stage.CaptureConceptSets,
		stage.CaptureConceptSet_stagedOrder,
		stage.CaptureConceptSets_reference,
		&stage.CaptureConceptSets_referenceOrder,
		stage.CaptureConceptSets_instance,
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
		stage.CaptureConceptSetShapes,
		stage.CaptureConceptSetShape_stagedOrder,
		stage.CaptureConceptSetShapes_reference,
		&stage.CaptureConceptSetShapes_referenceOrder,
		stage.CaptureConceptSetShapes_instance,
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
		stage.CaptureConceptShapes,
		stage.CaptureConceptShape_stagedOrder,
		stage.CaptureConceptShapes_reference,
		&stage.CaptureConceptShapes_referenceOrder,
		stage.CaptureConceptShapes_instance,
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
		stage.CaptureConcernShapes,
		stage.CaptureConcernShape_stagedOrder,
		stage.CaptureConcernShapes_reference,
		&stage.CaptureConcernShapes_referenceOrder,
		stage.CaptureConcernShapes_instance,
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
		stage.CaptureDeliverableShapes,
		stage.CaptureDeliverableShape_stagedOrder,
		stage.CaptureDeliverableShapes_reference,
		&stage.CaptureDeliverableShapes_referenceOrder,
		stage.CaptureDeliverableShapes_instance,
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
		stage.CaptureDiagramShapes,
		stage.CaptureDiagramShape_stagedOrder,
		stage.CaptureDiagramShapes_reference,
		&stage.CaptureDiagramShapes_referenceOrder,
		stage.CaptureDiagramShapes_instance,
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
		stage.CaptureNoteShapes,
		stage.CaptureNoteShape_stagedOrder,
		stage.CaptureNoteShapes_reference,
		&stage.CaptureNoteShapes_referenceOrder,
		stage.CaptureNoteShapes_instance,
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
		stage.CaptureRequirementShapes,
		stage.CaptureRequirementShape_stagedOrder,
		stage.CaptureRequirementShapes_reference,
		&stage.CaptureRequirementShapes_referenceOrder,
		stage.CaptureRequirementShapes_instance,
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
		stage.CaptureStakeholderShapes,
		stage.CaptureStakeholderShape_stagedOrder,
		stage.CaptureStakeholderShapes_reference,
		&stage.CaptureStakeholderShapes_referenceOrder,
		stage.CaptureStakeholderShapes_instance,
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
		stage.CaptureViewShapes,
		stage.CaptureViewShape_stagedOrder,
		stage.CaptureViewShapes_reference,
		&stage.CaptureViewShapes_referenceOrder,
		stage.CaptureViewShapes_instance,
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
		stage.ContentCorrespondences,
		stage.ContentCorrespondence_stagedOrder,
		stage.ContentCorrespondences_reference,
		&stage.ContentCorrespondences_referenceOrder,
		stage.ContentCorrespondences_instance,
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
		stage.ContentCorrespondenceShapes,
		stage.ContentCorrespondenceShape_stagedOrder,
		stage.ContentCorrespondenceShapes_reference,
		&stage.ContentCorrespondenceShapes_referenceOrder,
		stage.ContentCorrespondenceShapes_instance,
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
		stage.DiagramCorrespondences,
		stage.DiagramCorrespondence_stagedOrder,
		stage.DiagramCorrespondences_reference,
		&stage.DiagramCorrespondences_referenceOrder,
		stage.DiagramCorrespondences_instance,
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
		stage.DiagramCorrespondenceShapes,
		stage.DiagramCorrespondenceShape_stagedOrder,
		stage.DiagramCorrespondenceShapes_reference,
		&stage.DiagramCorrespondenceShapes_referenceOrder,
		stage.DiagramCorrespondenceShapes_instance,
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
		stage.DiagramMmps,
		stage.DiagramMmp_stagedOrder,
		stage.DiagramMmps_reference,
		&stage.DiagramMmps_referenceOrder,
		stage.DiagramMmps_instance,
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
	if stage.BookStage != nil {
		stage.BookStage.ComputeReferenceAndOrders()
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.ComputeReferenceAndOrders()
	}
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.BookTargetBookShapes, &stage.BookTargetBookShapes_reference, &stage.BookTargetBookShapes_referenceOrder, &stage.BookTargetBookShapes_instance)

	__gong__computeReferencePass1(stage, stage.BookTargetChapterShapes, &stage.BookTargetChapterShapes_reference, &stage.BookTargetChapterShapes_referenceOrder, &stage.BookTargetChapterShapes_instance)

	__gong__computeReferencePass1(stage, stage.BookTargetImageShapes, &stage.BookTargetImageShapes_reference, &stage.BookTargetImageShapes_referenceOrder, &stage.BookTargetImageShapes_instance)

	__gong__computeReferencePass1(stage, stage.BookTargetParagraphShapes, &stage.BookTargetParagraphShapes_reference, &stage.BookTargetParagraphShapes_referenceOrder, &stage.BookTargetParagraphShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureConceptSets, &stage.CaptureConceptSets_reference, &stage.CaptureConceptSets_referenceOrder, &stage.CaptureConceptSets_instance)

	__gong__computeReferencePass1(stage, stage.CaptureConceptSetShapes, &stage.CaptureConceptSetShapes_reference, &stage.CaptureConceptSetShapes_referenceOrder, &stage.CaptureConceptSetShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureConceptShapes, &stage.CaptureConceptShapes_reference, &stage.CaptureConceptShapes_referenceOrder, &stage.CaptureConceptShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureConcernShapes, &stage.CaptureConcernShapes_reference, &stage.CaptureConcernShapes_referenceOrder, &stage.CaptureConcernShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureDeliverableShapes, &stage.CaptureDeliverableShapes_reference, &stage.CaptureDeliverableShapes_referenceOrder, &stage.CaptureDeliverableShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureDiagramShapes, &stage.CaptureDiagramShapes_reference, &stage.CaptureDiagramShapes_referenceOrder, &stage.CaptureDiagramShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureNoteShapes, &stage.CaptureNoteShapes_reference, &stage.CaptureNoteShapes_referenceOrder, &stage.CaptureNoteShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureRequirementShapes, &stage.CaptureRequirementShapes_reference, &stage.CaptureRequirementShapes_referenceOrder, &stage.CaptureRequirementShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureStakeholderShapes, &stage.CaptureStakeholderShapes_reference, &stage.CaptureStakeholderShapes_referenceOrder, &stage.CaptureStakeholderShapes_instance)

	__gong__computeReferencePass1(stage, stage.CaptureViewShapes, &stage.CaptureViewShapes_reference, &stage.CaptureViewShapes_referenceOrder, &stage.CaptureViewShapes_instance)

	__gong__computeReferencePass1(stage, stage.ContentCorrespondences, &stage.ContentCorrespondences_reference, &stage.ContentCorrespondences_referenceOrder, &stage.ContentCorrespondences_instance)

	__gong__computeReferencePass1(stage, stage.ContentCorrespondenceShapes, &stage.ContentCorrespondenceShapes_reference, &stage.ContentCorrespondenceShapes_referenceOrder, &stage.ContentCorrespondenceShapes_instance)

	__gong__computeReferencePass1(stage, stage.DiagramCorrespondences, &stage.DiagramCorrespondences_reference, &stage.DiagramCorrespondences_referenceOrder, &stage.DiagramCorrespondences_instance)

	__gong__computeReferencePass1(stage, stage.DiagramCorrespondenceShapes, &stage.DiagramCorrespondenceShapes_reference, &stage.DiagramCorrespondenceShapes_referenceOrder, &stage.DiagramCorrespondenceShapes_instance)

	__gong__computeReferencePass1(stage, stage.DiagramMmps, &stage.DiagramMmps_reference, &stage.DiagramMmps_referenceOrder, &stage.DiagramMmps_instance)

	__gong__computeReferencePass1(stage, stage.Librarys, &stage.Librarys_reference, &stage.Librarys_referenceOrder, &stage.Librarys_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.BookTargetBookShapes, stage.BookTargetBookShapes_reference, stage)

	__gong__computeReferencePass2(stage.BookTargetChapterShapes, stage.BookTargetChapterShapes_reference, stage)

	__gong__computeReferencePass2(stage.BookTargetImageShapes, stage.BookTargetImageShapes_reference, stage)

	__gong__computeReferencePass2(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureConceptSets, stage.CaptureConceptSets_reference, stage)

	__gong__computeReferencePass2(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureConceptShapes, stage.CaptureConceptShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureConcernShapes, stage.CaptureConcernShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureDiagramShapes, stage.CaptureDiagramShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureNoteShapes, stage.CaptureNoteShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureRequirementShapes, stage.CaptureRequirementShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShapes_reference, stage)

	__gong__computeReferencePass2(stage.CaptureViewShapes, stage.CaptureViewShapes_reference, stage)

	__gong__computeReferencePass2(stage.ContentCorrespondences, stage.ContentCorrespondences_reference, stage)

	__gong__computeReferencePass2(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShapes_reference, stage)

	__gong__computeReferencePass2(stage.DiagramCorrespondences, stage.DiagramCorrespondences_reference, stage)

	__gong__computeReferencePass2(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShapes_reference, stage)

	__gong__computeReferencePass2(stage.DiagramMmps, stage.DiagramMmps_reference, stage)

	__gong__computeReferencePass2(stage.Librarys, stage.Librarys_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (booktargetbookshape *BookTargetBookShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.BookTargetBookShape_stagedOrder, stage.BookTargetBookShapes_referenceOrder, booktargetbookshape, "BookTargetBookShape")
}

func (booktargetchaptershape *BookTargetChapterShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.BookTargetChapterShape_stagedOrder, stage.BookTargetChapterShapes_referenceOrder, booktargetchaptershape, "BookTargetChapterShape")
}

func (booktargetimageshape *BookTargetImageShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.BookTargetImageShape_stagedOrder, stage.BookTargetImageShapes_referenceOrder, booktargetimageshape, "BookTargetImageShape")
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.BookTargetParagraphShape_stagedOrder, stage.BookTargetParagraphShapes_referenceOrder, booktargetparagraphshape, "BookTargetParagraphShape")
}

func (captureconceptset *CaptureConceptSet) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureConceptSet_stagedOrder, stage.CaptureConceptSets_referenceOrder, captureconceptset, "CaptureConceptSet")
}

func (captureconceptsetshape *CaptureConceptSetShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureConceptSetShape_stagedOrder, stage.CaptureConceptSetShapes_referenceOrder, captureconceptsetshape, "CaptureConceptSetShape")
}

func (captureconceptshape *CaptureConceptShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureConceptShape_stagedOrder, stage.CaptureConceptShapes_referenceOrder, captureconceptshape, "CaptureConceptShape")
}

func (captureconcernshape *CaptureConcernShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureConcernShape_stagedOrder, stage.CaptureConcernShapes_referenceOrder, captureconcernshape, "CaptureConcernShape")
}

func (capturedeliverableshape *CaptureDeliverableShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureDeliverableShape_stagedOrder, stage.CaptureDeliverableShapes_referenceOrder, capturedeliverableshape, "CaptureDeliverableShape")
}

func (capturediagramshape *CaptureDiagramShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureDiagramShape_stagedOrder, stage.CaptureDiagramShapes_referenceOrder, capturediagramshape, "CaptureDiagramShape")
}

func (capturenoteshape *CaptureNoteShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureNoteShape_stagedOrder, stage.CaptureNoteShapes_referenceOrder, capturenoteshape, "CaptureNoteShape")
}

func (capturerequirementshape *CaptureRequirementShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureRequirementShape_stagedOrder, stage.CaptureRequirementShapes_referenceOrder, capturerequirementshape, "CaptureRequirementShape")
}

func (capturestakeholdershape *CaptureStakeholderShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureStakeholderShape_stagedOrder, stage.CaptureStakeholderShapes_referenceOrder, capturestakeholdershape, "CaptureStakeholderShape")
}

func (captureviewshape *CaptureViewShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.CaptureViewShape_stagedOrder, stage.CaptureViewShapes_referenceOrder, captureviewshape, "CaptureViewShape")
}

func (contentcorrespondence *ContentCorrespondence) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ContentCorrespondence_stagedOrder, stage.ContentCorrespondences_referenceOrder, contentcorrespondence, "ContentCorrespondence")
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ContentCorrespondenceShape_stagedOrder, stage.ContentCorrespondenceShapes_referenceOrder, contentcorrespondenceshape, "ContentCorrespondenceShape")
}

func (diagramcorrespondence *DiagramCorrespondence) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramCorrespondence_stagedOrder, stage.DiagramCorrespondences_referenceOrder, diagramcorrespondence, "DiagramCorrespondence")
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramCorrespondenceShape_stagedOrder, stage.DiagramCorrespondenceShapes_referenceOrder, diagramcorrespondenceshape, "DiagramCorrespondenceShape")
}

func (diagrammmp *DiagramMmp) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramMmp_stagedOrder, stage.DiagramMmps_referenceOrder, diagrammmp, "DiagramMmp")
}

func (library *Library) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Library_stagedOrder, stage.Librarys_referenceOrder, library, "Library")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (booktargetbookshape *BookTargetBookShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(booktargetbookshape, booktargetbookshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (booktargetbookshape *BookTargetBookShape) GongGetReferenceIdentifier(stage *Stage) string {
	return booktargetbookshape.GongGetIdentifier(stage)
}

func (booktargetchaptershape *BookTargetChapterShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(booktargetchaptershape, booktargetchaptershape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (booktargetchaptershape *BookTargetChapterShape) GongGetReferenceIdentifier(stage *Stage) string {
	return booktargetchaptershape.GongGetIdentifier(stage)
}

func (booktargetimageshape *BookTargetImageShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(booktargetimageshape, booktargetimageshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (booktargetimageshape *BookTargetImageShape) GongGetReferenceIdentifier(stage *Stage) string {
	return booktargetimageshape.GongGetIdentifier(stage)
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(booktargetparagraphshape, booktargetparagraphshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (booktargetparagraphshape *BookTargetParagraphShape) GongGetReferenceIdentifier(stage *Stage) string {
	return booktargetparagraphshape.GongGetIdentifier(stage)
}

func (captureconceptset *CaptureConceptSet) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(captureconceptset, captureconceptset.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (captureconceptset *CaptureConceptSet) GongGetReferenceIdentifier(stage *Stage) string {
	return captureconceptset.GongGetIdentifier(stage)
}

func (captureconceptsetshape *CaptureConceptSetShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(captureconceptsetshape, captureconceptsetshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (captureconceptsetshape *CaptureConceptSetShape) GongGetReferenceIdentifier(stage *Stage) string {
	return captureconceptsetshape.GongGetIdentifier(stage)
}

func (captureconceptshape *CaptureConceptShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(captureconceptshape, captureconceptshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (captureconceptshape *CaptureConceptShape) GongGetReferenceIdentifier(stage *Stage) string {
	return captureconceptshape.GongGetIdentifier(stage)
}

func (captureconcernshape *CaptureConcernShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(captureconcernshape, captureconcernshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (captureconcernshape *CaptureConcernShape) GongGetReferenceIdentifier(stage *Stage) string {
	return captureconcernshape.GongGetIdentifier(stage)
}

func (capturedeliverableshape *CaptureDeliverableShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(capturedeliverableshape, capturedeliverableshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (capturedeliverableshape *CaptureDeliverableShape) GongGetReferenceIdentifier(stage *Stage) string {
	return capturedeliverableshape.GongGetIdentifier(stage)
}

func (capturediagramshape *CaptureDiagramShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(capturediagramshape, capturediagramshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (capturediagramshape *CaptureDiagramShape) GongGetReferenceIdentifier(stage *Stage) string {
	return capturediagramshape.GongGetIdentifier(stage)
}

func (capturenoteshape *CaptureNoteShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(capturenoteshape, capturenoteshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (capturenoteshape *CaptureNoteShape) GongGetReferenceIdentifier(stage *Stage) string {
	return capturenoteshape.GongGetIdentifier(stage)
}

func (capturerequirementshape *CaptureRequirementShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(capturerequirementshape, capturerequirementshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (capturerequirementshape *CaptureRequirementShape) GongGetReferenceIdentifier(stage *Stage) string {
	return capturerequirementshape.GongGetIdentifier(stage)
}

func (capturestakeholdershape *CaptureStakeholderShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(capturestakeholdershape, capturestakeholdershape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (capturestakeholdershape *CaptureStakeholderShape) GongGetReferenceIdentifier(stage *Stage) string {
	return capturestakeholdershape.GongGetIdentifier(stage)
}

func (captureviewshape *CaptureViewShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(captureviewshape, captureviewshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (captureviewshape *CaptureViewShape) GongGetReferenceIdentifier(stage *Stage) string {
	return captureviewshape.GongGetIdentifier(stage)
}

func (contentcorrespondence *ContentCorrespondence) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(contentcorrespondence, contentcorrespondence.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (contentcorrespondence *ContentCorrespondence) GongGetReferenceIdentifier(stage *Stage) string {
	return contentcorrespondence.GongGetIdentifier(stage)
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(contentcorrespondenceshape, contentcorrespondenceshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetReferenceIdentifier(stage *Stage) string {
	return contentcorrespondenceshape.GongGetIdentifier(stage)
}

func (diagramcorrespondence *DiagramCorrespondence) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramcorrespondence, diagramcorrespondence.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramcorrespondence *DiagramCorrespondence) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramcorrespondence.GongGetIdentifier(stage)
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramcorrespondenceshape, diagramcorrespondenceshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramcorrespondenceshape.GongGetIdentifier(stage)
}

func (diagrammmp *DiagramMmp) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagrammmp, diagrammmp.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagrammmp *DiagramMmp) GongGetReferenceIdentifier(stage *Stage) string {
	return diagrammmp.GongGetIdentifier(stage)
}

func (library *Library) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(library, library.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (library *Library) GongGetReferenceIdentifier(stage *Stage) string {
	return library.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (booktargetbookshape *BookTargetBookShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(booktargetbookshape.GongGetIdentifier(stage), "BookTargetBookShape", booktargetbookshape.Name)
}

func (booktargetchaptershape *BookTargetChapterShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(booktargetchaptershape.GongGetIdentifier(stage), "BookTargetChapterShape", booktargetchaptershape.Name)
}

func (booktargetimageshape *BookTargetImageShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(booktargetimageshape.GongGetIdentifier(stage), "BookTargetImageShape", booktargetimageshape.Name)
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(booktargetparagraphshape.GongGetIdentifier(stage), "BookTargetParagraphShape", booktargetparagraphshape.Name)
}

func (captureconceptset *CaptureConceptSet) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(captureconceptset.GongGetIdentifier(stage), "CaptureConceptSet", captureconceptset.Name)
}

func (captureconceptsetshape *CaptureConceptSetShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(captureconceptsetshape.GongGetIdentifier(stage), "CaptureConceptSetShape", captureconceptsetshape.Name)
}

func (captureconceptshape *CaptureConceptShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(captureconceptshape.GongGetIdentifier(stage), "CaptureConceptShape", captureconceptshape.Name)
}

func (captureconcernshape *CaptureConcernShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(captureconcernshape.GongGetIdentifier(stage), "CaptureConcernShape", captureconcernshape.Name)
}

func (capturedeliverableshape *CaptureDeliverableShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(capturedeliverableshape.GongGetIdentifier(stage), "CaptureDeliverableShape", capturedeliverableshape.Name)
}

func (capturediagramshape *CaptureDiagramShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(capturediagramshape.GongGetIdentifier(stage), "CaptureDiagramShape", capturediagramshape.Name)
}

func (capturenoteshape *CaptureNoteShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(capturenoteshape.GongGetIdentifier(stage), "CaptureNoteShape", capturenoteshape.Name)
}

func (capturerequirementshape *CaptureRequirementShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(capturerequirementshape.GongGetIdentifier(stage), "CaptureRequirementShape", capturerequirementshape.Name)
}

func (capturestakeholdershape *CaptureStakeholderShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(capturestakeholdershape.GongGetIdentifier(stage), "CaptureStakeholderShape", capturestakeholdershape.Name)
}

func (captureviewshape *CaptureViewShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(captureviewshape.GongGetIdentifier(stage), "CaptureViewShape", captureviewshape.Name)
}

func (contentcorrespondence *ContentCorrespondence) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(contentcorrespondence.GongGetIdentifier(stage), "ContentCorrespondence", contentcorrespondence.Name)
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(contentcorrespondenceshape.GongGetIdentifier(stage), "ContentCorrespondenceShape", contentcorrespondenceshape.Name)
}

func (diagramcorrespondence *DiagramCorrespondence) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramcorrespondence.GongGetIdentifier(stage), "DiagramCorrespondence", diagramcorrespondence.Name)
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramcorrespondenceshape.GongGetIdentifier(stage), "DiagramCorrespondenceShape", diagramcorrespondenceshape.Name)
}

func (diagrammmp *DiagramMmp) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagrammmp.GongGetIdentifier(stage), "DiagramMmp", diagrammmp.Name)
}

func (library *Library) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(library.GongGetIdentifier(stage), "Library", library.Name)
}

// insertion point for unstaging
func (booktargetbookshape *BookTargetBookShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(booktargetbookshape.GongGetReferenceIdentifier(stage))
}

func (booktargetchaptershape *BookTargetChapterShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(booktargetchaptershape.GongGetReferenceIdentifier(stage))
}

func (booktargetimageshape *BookTargetImageShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(booktargetimageshape.GongGetReferenceIdentifier(stage))
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(booktargetparagraphshape.GongGetReferenceIdentifier(stage))
}

func (captureconceptset *CaptureConceptSet) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(captureconceptset.GongGetReferenceIdentifier(stage))
}

func (captureconceptsetshape *CaptureConceptSetShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(captureconceptsetshape.GongGetReferenceIdentifier(stage))
}

func (captureconceptshape *CaptureConceptShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(captureconceptshape.GongGetReferenceIdentifier(stage))
}

func (captureconcernshape *CaptureConcernShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(captureconcernshape.GongGetReferenceIdentifier(stage))
}

func (capturedeliverableshape *CaptureDeliverableShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(capturedeliverableshape.GongGetReferenceIdentifier(stage))
}

func (capturediagramshape *CaptureDiagramShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(capturediagramshape.GongGetReferenceIdentifier(stage))
}

func (capturenoteshape *CaptureNoteShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(capturenoteshape.GongGetReferenceIdentifier(stage))
}

func (capturerequirementshape *CaptureRequirementShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(capturerequirementshape.GongGetReferenceIdentifier(stage))
}

func (capturestakeholdershape *CaptureStakeholderShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(capturestakeholdershape.GongGetReferenceIdentifier(stage))
}

func (captureviewshape *CaptureViewShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(captureviewshape.GongGetReferenceIdentifier(stage))
}

func (contentcorrespondence *ContentCorrespondence) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(contentcorrespondence.GongGetReferenceIdentifier(stage))
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(contentcorrespondenceshape.GongGetReferenceIdentifier(stage))
}

func (diagramcorrespondence *DiagramCorrespondence) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramcorrespondence.GongGetReferenceIdentifier(stage))
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramcorrespondenceshape.GongGetReferenceIdentifier(stage))
}

func (diagrammmp *DiagramMmp) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagrammmp.GongGetReferenceIdentifier(stage))
}

func (library *Library) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(library.GongGetReferenceIdentifier(stage))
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

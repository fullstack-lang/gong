package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableAllocationShapes := make(map[*ResourceAllocationShape]struct{})
	reachableDataCorrespondenceShapes := make(map[*DataCorrespondenceShape]struct{})
	reachableProcessParticipantShapes := make(map[*ProcessParticipantShape]struct{})
	reachableProcessResourceShapes := make(map[*ProcessResourceShape]struct{})
	reachableProcessDataShapes := make(map[*ProcessDataShape]struct{})
	reachableStructureSystemShapes := make(map[*StructureSystemShape]struct{})
	reachableStructurePartShapes := make(map[*StructurePartShape]struct{})
	reachableStructureDataShapes := make(map[*StructureDataShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramArchi]() {
		collectShapes(diagram.ResourceAllocation_Shapes, reachableAllocationShapes)
		collectShapes(diagram.DataCorrespondence_Shapes, reachableDataCorrespondenceShapes)
		collectShapes(diagram.ProcessParticipant_Shapes, reachableProcessParticipantShapes)
		collectShapes(diagram.ProcessResource_Shapes, reachableProcessResourceShapes)
		collectShapes(diagram.ProcessData_Shapes, reachableProcessDataShapes)
		collectShapes(diagram.StructureSystem_Shapes, reachableStructureSystemShapes)
		collectShapes(diagram.StructurePart_Shapes, reachableStructurePartShapes)
		collectShapes(diagram.StructureData_Shapes, reachableStructureDataShapes)
	}

	needCommit = unstageUnreachableOrphans(stager, reachableAllocationShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableDataCorrespondenceShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableProcessParticipantShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableProcessResourceShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableProcessDataShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableStructureSystemShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableStructurePartShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableStructureDataShapes) || needCommit

	return
}

func collectShapes[T comparable](shapes []T, reachable map[T]struct{}) {
	for _, shape := range shapes {
		reachable[shape] = struct{}{}
	}
}

func unstageUnreachableOrphans[T PointerToGongstruct](stager *Stager, reachable map[T]struct{}) (needCommit bool) {
	for _, object := range stager.stage.GetInstancesSorted[T]() {
		if _, ok := reachable[object]; !ok {
			object.UnstageVoid(stager.stage)
			needCommit = true
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaging orphan shape object \"%s\" of type \"%s\"",
					object.GetName(), object.GongGetGongstructName()))
			}
		}
	}
	return
}

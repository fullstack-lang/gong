package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableAllocationShapes := make(map[*ResourceAllocationShape]struct{})
	reachableDataCorrespondenceShapes := make(map[*DataCorrespondenceShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramProcstruct]() {
		collectShapes(diagram.ResourceAllocation_Shapes, reachableAllocationShapes)
		collectShapes(diagram.DataCorrespondence_Shapes, reachableDataCorrespondenceShapes)
	}

	needCommit = unstageUnreachableOrphans(stager, reachableAllocationShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableDataCorrespondenceShapes) || needCommit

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

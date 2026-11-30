package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableSpecObjectShapes := make(map[*SpecObjectShape]struct{})
	reachableSpecRelationShapes := make(map[*SpecRelationShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramReqIF]() {
		collectShapes(diagram.SpecObject_Shapes, reachableSpecObjectShapes)
		collectShapes(diagram.SpecRelation_Shapes, reachableSpecRelationShapes)
	}

	needCommit = unstageUnreachableOrphans(stager, reachableSpecObjectShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableSpecRelationShapes) || needCommit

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

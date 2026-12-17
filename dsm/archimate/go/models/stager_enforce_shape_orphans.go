package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableElementShapes := make(map[*ElementShape]struct{})
	reachableGroupShapes := make(map[*DiagramGroupShape]struct{})
	reachableNoteShapes := make(map[*DiagramNoteShape]struct{})
	reachableConnectionShapes := make(map[*ConnectionShape]struct{})
	reachableControlPointShapes := make(map[*ControlPointShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*Diagram]() {
		collectShapes(diagram.Element_Shapes, reachableElementShapes)
		collectShapes(diagram.Group_Shapes, reachableGroupShapes)
		collectShapes(diagram.Note_Shapes, reachableNoteShapes)
		collectShapes(diagram.Connection_Shapes, reachableConnectionShapes)
		for _, cs := range diagram.Connection_Shapes {
			if cs != nil {
				collectShapes(cs.ControlPointShapes, reachableControlPointShapes)
			}
		}
	}

	needCommit = unstageUnreachableOrphans(stager, reachableElementShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableGroupShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableConnectionShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableControlPointShapes) || needCommit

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

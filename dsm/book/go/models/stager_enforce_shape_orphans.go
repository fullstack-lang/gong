package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableBookShapes := make(map[*BookShape]struct{})
	reachableChapterShapes := make(map[*ChapterShape]struct{})
	reachableParagraphShapes := make(map[*ParagraphShape]struct{})
	reachableImageShapes := make(map[*ImageShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramBook]() {
		collectShapes(diagram.Book_Shapes, reachableBookShapes)
		collectShapes(diagram.Chapter_Shapes, reachableChapterShapes)
		collectShapes(diagram.Paragraph_Shapes, reachableParagraphShapes)
		collectShapes(diagram.Image_Shapes, reachableImageShapes)
	}

	needCommit = unstageUnreachableOrphans(stager, reachableBookShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableChapterShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableParagraphShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableImageShapes) || needCommit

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

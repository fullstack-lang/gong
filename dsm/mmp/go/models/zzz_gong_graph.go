// generated code - do not edit
package models

import (
	"fmt"
	"slices"
)

// IsStaged is the Stage method checking if a gongstruct instance is staged.
func (stage *Stage) IsStaged(instance GongstructIF) (ok bool) {
	if instance != nil {
		return instance.GongIsStaged(stage)
	}
	return false
}

// insertion point for stage per struct
func (booktargetbookshape *BookTargetBookShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.BookTargetBookShapes[booktargetbookshape]
	return ok
}

func (booktargetchaptershape *BookTargetChapterShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.BookTargetChapterShapes[booktargetchaptershape]
	return ok
}

func (booktargetimageshape *BookTargetImageShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.BookTargetImageShapes[booktargetimageshape]
	return ok
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.BookTargetParagraphShapes[booktargetparagraphshape]
	return ok
}

func (captureconceptset *CaptureConceptSet) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureConceptSets[captureconceptset]
	return ok
}

func (captureconceptsetshape *CaptureConceptSetShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureConceptSetShapes[captureconceptsetshape]
	return ok
}

func (captureconceptshape *CaptureConceptShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureConceptShapes[captureconceptshape]
	return ok
}

func (captureconcernshape *CaptureConcernShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureConcernShapes[captureconcernshape]
	return ok
}

func (capturedeliverableshape *CaptureDeliverableShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureDeliverableShapes[capturedeliverableshape]
	return ok
}

func (capturediagramshape *CaptureDiagramShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureDiagramShapes[capturediagramshape]
	return ok
}

func (capturenoteshape *CaptureNoteShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureNoteShapes[capturenoteshape]
	return ok
}

func (capturerequirementshape *CaptureRequirementShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureRequirementShapes[capturerequirementshape]
	return ok
}

func (capturestakeholdershape *CaptureStakeholderShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureStakeholderShapes[capturestakeholdershape]
	return ok
}

func (captureviewshape *CaptureViewShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CaptureViewShapes[captureviewshape]
	return ok
}

func (contentcorrespondence *ContentCorrespondence) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ContentCorrespondences[contentcorrespondence]
	return ok
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ContentCorrespondenceShapes[contentcorrespondenceshape]
	return ok
}

func (diagramcorrespondence *DiagramCorrespondence) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramCorrespondences[diagramcorrespondence]
	return ok
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramCorrespondenceShapes[diagramcorrespondenceshape]
	return ok
}

func (diagrammmp *DiagramMmp) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramMmps[diagrammmp]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (booktargetbookshape *BookTargetBookShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(booktargetbookshape) {
		return
	}

	booktargetbookshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetchaptershape *BookTargetChapterShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(booktargetchaptershape) {
		return
	}

	booktargetchaptershape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetimageshape *BookTargetImageShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(booktargetimageshape) {
		return
	}

	booktargetimageshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetparagraphshape *BookTargetParagraphShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(booktargetparagraphshape) {
		return
	}

	booktargetparagraphshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptset *CaptureConceptSet) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(captureconceptset) {
		return
	}

	captureconceptset.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptsetshape *CaptureConceptSetShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(captureconceptsetshape) {
		return
	}

	captureconceptsetshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if captureconceptsetshape.CaptureConceptSet != nil {
		stage.StageBranch(captureconceptsetshape.CaptureConceptSet)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptshape *CaptureConceptShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(captureconceptshape) {
		return
	}

	captureconceptshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconcernshape *CaptureConcernShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(captureconcernshape) {
		return
	}

	captureconcernshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturedeliverableshape *CaptureDeliverableShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(capturedeliverableshape) {
		return
	}

	capturedeliverableshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturediagramshape *CaptureDiagramShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(capturediagramshape) {
		return
	}

	capturediagramshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturenoteshape *CaptureNoteShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(capturenoteshape) {
		return
	}

	capturenoteshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturerequirementshape *CaptureRequirementShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(capturerequirementshape) {
		return
	}

	capturerequirementshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturestakeholdershape *CaptureStakeholderShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(capturestakeholdershape) {
		return
	}

	capturestakeholdershape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureviewshape *CaptureViewShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(captureviewshape) {
		return
	}

	captureviewshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (contentcorrespondence *ContentCorrespondence) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(contentcorrespondence) {
		return
	}

	contentcorrespondence.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range contentcorrespondence.CaptureConceptSets {
		stage.StageBranch(_captureconceptset)
	}

}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(contentcorrespondenceshape) {
		return
	}

	contentcorrespondenceshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if contentcorrespondenceshape.ContentCorrespondence != nil {
		stage.StageBranch(contentcorrespondenceshape.ContentCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramcorrespondence *DiagramCorrespondence) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramcorrespondence) {
		return
	}

	diagramcorrespondence.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range diagramcorrespondence.CaptureConceptSets {
		stage.StageBranch(_captureconceptset)
	}

}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramcorrespondenceshape) {
		return
	}

	diagramcorrespondenceshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramcorrespondenceshape.DiagramCorrespondence != nil {
		stage.StageBranch(diagramcorrespondenceshape.DiagramCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagrammmp *DiagramMmp) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagrammmp) {
		return
	}

	diagrammmp.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _contentcorrespondence := range diagrammmp.ContentCorrespondences {
		stage.StageBranch(_contentcorrespondence)
	}
	for _, _contentcorrespondenceshape := range diagrammmp.ContentCorrespondence_Shapes {
		stage.StageBranch(_contentcorrespondenceshape)
	}
	for _, _diagramcorrespondence := range diagrammmp.DiagramCorrespondences {
		stage.StageBranch(_diagramcorrespondence)
	}
	for _, _diagramcorrespondenceshape := range diagrammmp.DiagramCorrespondence_Shapes {
		stage.StageBranch(_diagramcorrespondenceshape)
	}
	for _, _captureconceptsetshape := range diagrammmp.CaptureConceptSet_Shapes {
		stage.StageBranch(_captureconceptsetshape)
	}
	for _, _capturestakeholdershape := range diagrammmp.CaptureStakeholder_Shapes {
		stage.StageBranch(_capturestakeholdershape)
	}
	for _, _captureconcernshape := range diagrammmp.CaptureConcern_Shapes {
		stage.StageBranch(_captureconcernshape)
	}
	for _, _capturedeliverableshape := range diagrammmp.CaptureDeliverable_Shapes {
		stage.StageBranch(_capturedeliverableshape)
	}
	for _, _capturerequirementshape := range diagrammmp.CaptureRequirement_Shapes {
		stage.StageBranch(_capturerequirementshape)
	}
	for _, _captureviewshape := range diagrammmp.CaptureView_Shapes {
		stage.StageBranch(_captureviewshape)
	}
	for _, _captureconceptshape := range diagrammmp.CaptureConcept_Shapes {
		stage.StageBranch(_captureconceptshape)
	}
	for _, _capturenoteshape := range diagrammmp.CaptureNote_Shapes {
		stage.StageBranch(_capturenoteshape)
	}
	for _, _capturediagramshape := range diagrammmp.CaptureDiagram_Shapes {
		stage.StageBranch(_capturediagramshape)
	}
	for _, _booktargetbookshape := range diagrammmp.BookTargetBook_Shapes {
		stage.StageBranch(_booktargetbookshape)
	}
	for _, _booktargetchaptershape := range diagrammmp.BookTargetChapter_Shapes {
		stage.StageBranch(_booktargetchaptershape)
	}
	for _, _booktargetparagraphshape := range diagrammmp.BookTargetParagraph_Shapes {
		stage.StageBranch(_booktargetparagraphshape)
	}
	for _, _booktargetimageshape := range diagrammmp.BookTargetImage_Shapes {
		stage.StageBranch(_booktargetimageshape)
	}

}

func (library *Library) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(library) {
		return
	}

	library.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.StageBranch(_library)
	}
	for _, _captureconceptset := range library.CaptureConceptSets {
		stage.StageBranch(_captureconceptset)
	}
	for _, _contentcorrespondence := range library.ContentCorrespondences {
		stage.StageBranch(_contentcorrespondence)
	}
	for _, _diagramcorrespondence := range library.DiagramCorrespondences {
		stage.StageBranch(_diagramcorrespondence)
	}
	for _, _diagrammmp := range library.Diagrams {
		stage.StageBranch(_diagrammmp)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _contentcorrespondence := range library.ContentCorrespondencesWhoseNodeIsExpanded {
		stage.StageBranch(_contentcorrespondence)
	}
	for _, _diagramcorrespondence := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
		stage.StageBranch(_diagramcorrespondence)
	}
	for _, _diagrammmp := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagrammmp)
	}

}

// GongCopyBranch stages instance and apply GongCopyBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the instance
//
// the algorithm stops along the course of graph if a vertex is already staged
func GongCopyBranch[Type Gongstruct](from *Type) (to *Type) {

	mapOrigCopy := make(map[any]any)
	_ = mapOrigCopy

	switch fromT := any(from).(type) {
	// insertion point for stage branch
	case *BookTargetBookShape:
		toT := GongCopyBranchBookTargetBookShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *BookTargetChapterShape:
		toT := GongCopyBranchBookTargetChapterShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *BookTargetImageShape:
		toT := GongCopyBranchBookTargetImageShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *BookTargetParagraphShape:
		toT := GongCopyBranchBookTargetParagraphShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureConceptSet:
		toT := GongCopyBranchCaptureConceptSet(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureConceptSetShape:
		toT := GongCopyBranchCaptureConceptSetShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureConceptShape:
		toT := GongCopyBranchCaptureConceptShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureConcernShape:
		toT := GongCopyBranchCaptureConcernShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureDeliverableShape:
		toT := GongCopyBranchCaptureDeliverableShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureDiagramShape:
		toT := GongCopyBranchCaptureDiagramShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureNoteShape:
		toT := GongCopyBranchCaptureNoteShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureRequirementShape:
		toT := GongCopyBranchCaptureRequirementShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureStakeholderShape:
		toT := GongCopyBranchCaptureStakeholderShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *CaptureViewShape:
		toT := GongCopyBranchCaptureViewShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ContentCorrespondence:
		toT := GongCopyBranchContentCorrespondence(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ContentCorrespondenceShape:
		toT := GongCopyBranchContentCorrespondenceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramCorrespondence:
		toT := GongCopyBranchDiagramCorrespondence(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramCorrespondenceShape:
		toT := GongCopyBranchDiagramCorrespondenceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramMmp:
		toT := GongCopyBranchDiagramMmp(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchBookTargetBookShape(mapOrigCopy map[any]any, booktargetbookshapeFrom *BookTargetBookShape) (booktargetbookshapeTo *BookTargetBookShape) {
	var alreadyCopied bool
	booktargetbookshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, booktargetbookshapeFrom)
	if alreadyCopied {
		return
	}
	booktargetbookshapeFrom.GongCopyBasicFields(booktargetbookshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchBookTargetChapterShape(mapOrigCopy map[any]any, booktargetchaptershapeFrom *BookTargetChapterShape) (booktargetchaptershapeTo *BookTargetChapterShape) {
	var alreadyCopied bool
	booktargetchaptershapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, booktargetchaptershapeFrom)
	if alreadyCopied {
		return
	}
	booktargetchaptershapeFrom.GongCopyBasicFields(booktargetchaptershapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchBookTargetImageShape(mapOrigCopy map[any]any, booktargetimageshapeFrom *BookTargetImageShape) (booktargetimageshapeTo *BookTargetImageShape) {
	var alreadyCopied bool
	booktargetimageshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, booktargetimageshapeFrom)
	if alreadyCopied {
		return
	}
	booktargetimageshapeFrom.GongCopyBasicFields(booktargetimageshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchBookTargetParagraphShape(mapOrigCopy map[any]any, booktargetparagraphshapeFrom *BookTargetParagraphShape) (booktargetparagraphshapeTo *BookTargetParagraphShape) {
	var alreadyCopied bool
	booktargetparagraphshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, booktargetparagraphshapeFrom)
	if alreadyCopied {
		return
	}
	booktargetparagraphshapeFrom.GongCopyBasicFields(booktargetparagraphshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureConceptSet(mapOrigCopy map[any]any, captureconceptsetFrom *CaptureConceptSet) (captureconceptsetTo *CaptureConceptSet) {
	var alreadyCopied bool
	captureconceptsetTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, captureconceptsetFrom)
	if alreadyCopied {
		return
	}
	captureconceptsetFrom.GongCopyBasicFields(captureconceptsetTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureConceptSetShape(mapOrigCopy map[any]any, captureconceptsetshapeFrom *CaptureConceptSetShape) (captureconceptsetshapeTo *CaptureConceptSetShape) {
	var alreadyCopied bool
	captureconceptsetshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, captureconceptsetshapeFrom)
	if alreadyCopied {
		return
	}
	captureconceptsetshapeFrom.GongCopyBasicFields(captureconceptsetshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if captureconceptsetshapeFrom.CaptureConceptSet != nil {
		captureconceptsetshapeTo.CaptureConceptSet = GongCopyBranchCaptureConceptSet(mapOrigCopy, captureconceptsetshapeFrom.CaptureConceptSet)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureConceptShape(mapOrigCopy map[any]any, captureconceptshapeFrom *CaptureConceptShape) (captureconceptshapeTo *CaptureConceptShape) {
	var alreadyCopied bool
	captureconceptshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, captureconceptshapeFrom)
	if alreadyCopied {
		return
	}
	captureconceptshapeFrom.GongCopyBasicFields(captureconceptshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureConcernShape(mapOrigCopy map[any]any, captureconcernshapeFrom *CaptureConcernShape) (captureconcernshapeTo *CaptureConcernShape) {
	var alreadyCopied bool
	captureconcernshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, captureconcernshapeFrom)
	if alreadyCopied {
		return
	}
	captureconcernshapeFrom.GongCopyBasicFields(captureconcernshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureDeliverableShape(mapOrigCopy map[any]any, capturedeliverableshapeFrom *CaptureDeliverableShape) (capturedeliverableshapeTo *CaptureDeliverableShape) {
	var alreadyCopied bool
	capturedeliverableshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, capturedeliverableshapeFrom)
	if alreadyCopied {
		return
	}
	capturedeliverableshapeFrom.GongCopyBasicFields(capturedeliverableshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureDiagramShape(mapOrigCopy map[any]any, capturediagramshapeFrom *CaptureDiagramShape) (capturediagramshapeTo *CaptureDiagramShape) {
	var alreadyCopied bool
	capturediagramshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, capturediagramshapeFrom)
	if alreadyCopied {
		return
	}
	capturediagramshapeFrom.GongCopyBasicFields(capturediagramshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureNoteShape(mapOrigCopy map[any]any, capturenoteshapeFrom *CaptureNoteShape) (capturenoteshapeTo *CaptureNoteShape) {
	var alreadyCopied bool
	capturenoteshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, capturenoteshapeFrom)
	if alreadyCopied {
		return
	}
	capturenoteshapeFrom.GongCopyBasicFields(capturenoteshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureRequirementShape(mapOrigCopy map[any]any, capturerequirementshapeFrom *CaptureRequirementShape) (capturerequirementshapeTo *CaptureRequirementShape) {
	var alreadyCopied bool
	capturerequirementshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, capturerequirementshapeFrom)
	if alreadyCopied {
		return
	}
	capturerequirementshapeFrom.GongCopyBasicFields(capturerequirementshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureStakeholderShape(mapOrigCopy map[any]any, capturestakeholdershapeFrom *CaptureStakeholderShape) (capturestakeholdershapeTo *CaptureStakeholderShape) {
	var alreadyCopied bool
	capturestakeholdershapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, capturestakeholdershapeFrom)
	if alreadyCopied {
		return
	}
	capturestakeholdershapeFrom.GongCopyBasicFields(capturestakeholdershapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchCaptureViewShape(mapOrigCopy map[any]any, captureviewshapeFrom *CaptureViewShape) (captureviewshapeTo *CaptureViewShape) {
	var alreadyCopied bool
	captureviewshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, captureviewshapeFrom)
	if alreadyCopied {
		return
	}
	captureviewshapeFrom.GongCopyBasicFields(captureviewshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchContentCorrespondence(mapOrigCopy map[any]any, contentcorrespondenceFrom *ContentCorrespondence) (contentcorrespondenceTo *ContentCorrespondence) {
	var alreadyCopied bool
	contentcorrespondenceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, contentcorrespondenceFrom)
	if alreadyCopied {
		return
	}
	contentcorrespondenceFrom.GongCopyBasicFields(contentcorrespondenceTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range contentcorrespondenceFrom.CaptureConceptSets {
		contentcorrespondenceTo.CaptureConceptSets = append(contentcorrespondenceTo.CaptureConceptSets, GongCopyBranchCaptureConceptSet(mapOrigCopy, _captureconceptset))
	}

	return
}

func GongCopyBranchContentCorrespondenceShape(mapOrigCopy map[any]any, contentcorrespondenceshapeFrom *ContentCorrespondenceShape) (contentcorrespondenceshapeTo *ContentCorrespondenceShape) {
	var alreadyCopied bool
	contentcorrespondenceshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, contentcorrespondenceshapeFrom)
	if alreadyCopied {
		return
	}
	contentcorrespondenceshapeFrom.GongCopyBasicFields(contentcorrespondenceshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if contentcorrespondenceshapeFrom.ContentCorrespondence != nil {
		contentcorrespondenceshapeTo.ContentCorrespondence = GongCopyBranchContentCorrespondence(mapOrigCopy, contentcorrespondenceshapeFrom.ContentCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagramCorrespondence(mapOrigCopy map[any]any, diagramcorrespondenceFrom *DiagramCorrespondence) (diagramcorrespondenceTo *DiagramCorrespondence) {
	var alreadyCopied bool
	diagramcorrespondenceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramcorrespondenceFrom)
	if alreadyCopied {
		return
	}
	diagramcorrespondenceFrom.GongCopyBasicFields(diagramcorrespondenceTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range diagramcorrespondenceFrom.CaptureConceptSets {
		diagramcorrespondenceTo.CaptureConceptSets = append(diagramcorrespondenceTo.CaptureConceptSets, GongCopyBranchCaptureConceptSet(mapOrigCopy, _captureconceptset))
	}

	return
}

func GongCopyBranchDiagramCorrespondenceShape(mapOrigCopy map[any]any, diagramcorrespondenceshapeFrom *DiagramCorrespondenceShape) (diagramcorrespondenceshapeTo *DiagramCorrespondenceShape) {
	var alreadyCopied bool
	diagramcorrespondenceshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramcorrespondenceshapeFrom)
	if alreadyCopied {
		return
	}
	diagramcorrespondenceshapeFrom.GongCopyBasicFields(diagramcorrespondenceshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if diagramcorrespondenceshapeFrom.DiagramCorrespondence != nil {
		diagramcorrespondenceshapeTo.DiagramCorrespondence = GongCopyBranchDiagramCorrespondence(mapOrigCopy, diagramcorrespondenceshapeFrom.DiagramCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagramMmp(mapOrigCopy map[any]any, diagrammmpFrom *DiagramMmp) (diagrammmpTo *DiagramMmp) {
	var alreadyCopied bool
	diagrammmpTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagrammmpFrom)
	if alreadyCopied {
		return
	}
	diagrammmpFrom.GongCopyBasicFields(diagrammmpTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _contentcorrespondence := range diagrammmpFrom.ContentCorrespondences {
		diagrammmpTo.ContentCorrespondences = append(diagrammmpTo.ContentCorrespondences, GongCopyBranchContentCorrespondence(mapOrigCopy, _contentcorrespondence))
	}
	for _, _contentcorrespondenceshape := range diagrammmpFrom.ContentCorrespondence_Shapes {
		diagrammmpTo.ContentCorrespondence_Shapes = append(diagrammmpTo.ContentCorrespondence_Shapes, GongCopyBranchContentCorrespondenceShape(mapOrigCopy, _contentcorrespondenceshape))
	}
	for _, _diagramcorrespondence := range diagrammmpFrom.DiagramCorrespondences {
		diagrammmpTo.DiagramCorrespondences = append(diagrammmpTo.DiagramCorrespondences, GongCopyBranchDiagramCorrespondence(mapOrigCopy, _diagramcorrespondence))
	}
	for _, _diagramcorrespondenceshape := range diagrammmpFrom.DiagramCorrespondence_Shapes {
		diagrammmpTo.DiagramCorrespondence_Shapes = append(diagrammmpTo.DiagramCorrespondence_Shapes, GongCopyBranchDiagramCorrespondenceShape(mapOrigCopy, _diagramcorrespondenceshape))
	}
	for _, _captureconceptsetshape := range diagrammmpFrom.CaptureConceptSet_Shapes {
		diagrammmpTo.CaptureConceptSet_Shapes = append(diagrammmpTo.CaptureConceptSet_Shapes, GongCopyBranchCaptureConceptSetShape(mapOrigCopy, _captureconceptsetshape))
	}
	for _, _capturestakeholdershape := range diagrammmpFrom.CaptureStakeholder_Shapes {
		diagrammmpTo.CaptureStakeholder_Shapes = append(diagrammmpTo.CaptureStakeholder_Shapes, GongCopyBranchCaptureStakeholderShape(mapOrigCopy, _capturestakeholdershape))
	}
	for _, _captureconcernshape := range diagrammmpFrom.CaptureConcern_Shapes {
		diagrammmpTo.CaptureConcern_Shapes = append(diagrammmpTo.CaptureConcern_Shapes, GongCopyBranchCaptureConcernShape(mapOrigCopy, _captureconcernshape))
	}
	for _, _capturedeliverableshape := range diagrammmpFrom.CaptureDeliverable_Shapes {
		diagrammmpTo.CaptureDeliverable_Shapes = append(diagrammmpTo.CaptureDeliverable_Shapes, GongCopyBranchCaptureDeliverableShape(mapOrigCopy, _capturedeliverableshape))
	}
	for _, _capturerequirementshape := range diagrammmpFrom.CaptureRequirement_Shapes {
		diagrammmpTo.CaptureRequirement_Shapes = append(diagrammmpTo.CaptureRequirement_Shapes, GongCopyBranchCaptureRequirementShape(mapOrigCopy, _capturerequirementshape))
	}
	for _, _captureviewshape := range diagrammmpFrom.CaptureView_Shapes {
		diagrammmpTo.CaptureView_Shapes = append(diagrammmpTo.CaptureView_Shapes, GongCopyBranchCaptureViewShape(mapOrigCopy, _captureviewshape))
	}
	for _, _captureconceptshape := range diagrammmpFrom.CaptureConcept_Shapes {
		diagrammmpTo.CaptureConcept_Shapes = append(diagrammmpTo.CaptureConcept_Shapes, GongCopyBranchCaptureConceptShape(mapOrigCopy, _captureconceptshape))
	}
	for _, _capturenoteshape := range diagrammmpFrom.CaptureNote_Shapes {
		diagrammmpTo.CaptureNote_Shapes = append(diagrammmpTo.CaptureNote_Shapes, GongCopyBranchCaptureNoteShape(mapOrigCopy, _capturenoteshape))
	}
	for _, _capturediagramshape := range diagrammmpFrom.CaptureDiagram_Shapes {
		diagrammmpTo.CaptureDiagram_Shapes = append(diagrammmpTo.CaptureDiagram_Shapes, GongCopyBranchCaptureDiagramShape(mapOrigCopy, _capturediagramshape))
	}
	for _, _booktargetbookshape := range diagrammmpFrom.BookTargetBook_Shapes {
		diagrammmpTo.BookTargetBook_Shapes = append(diagrammmpTo.BookTargetBook_Shapes, GongCopyBranchBookTargetBookShape(mapOrigCopy, _booktargetbookshape))
	}
	for _, _booktargetchaptershape := range diagrammmpFrom.BookTargetChapter_Shapes {
		diagrammmpTo.BookTargetChapter_Shapes = append(diagrammmpTo.BookTargetChapter_Shapes, GongCopyBranchBookTargetChapterShape(mapOrigCopy, _booktargetchaptershape))
	}
	for _, _booktargetparagraphshape := range diagrammmpFrom.BookTargetParagraph_Shapes {
		diagrammmpTo.BookTargetParagraph_Shapes = append(diagrammmpTo.BookTargetParagraph_Shapes, GongCopyBranchBookTargetParagraphShape(mapOrigCopy, _booktargetparagraphshape))
	}
	for _, _booktargetimageshape := range diagrammmpFrom.BookTargetImage_Shapes {
		diagrammmpTo.BookTargetImage_Shapes = append(diagrammmpTo.BookTargetImage_Shapes, GongCopyBranchBookTargetImageShape(mapOrigCopy, _booktargetimageshape))
	}

	return
}

func GongCopyBranchLibrary(mapOrigCopy map[any]any, libraryFrom *Library) (libraryTo *Library) {
	var alreadyCopied bool
	libraryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, libraryFrom)
	if alreadyCopied {
		return
	}
	libraryFrom.GongCopyBasicFields(libraryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range libraryFrom.SubLibraries {
		libraryTo.SubLibraries = append(libraryTo.SubLibraries, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _captureconceptset := range libraryFrom.CaptureConceptSets {
		libraryTo.CaptureConceptSets = append(libraryTo.CaptureConceptSets, GongCopyBranchCaptureConceptSet(mapOrigCopy, _captureconceptset))
	}
	for _, _contentcorrespondence := range libraryFrom.ContentCorrespondences {
		libraryTo.ContentCorrespondences = append(libraryTo.ContentCorrespondences, GongCopyBranchContentCorrespondence(mapOrigCopy, _contentcorrespondence))
	}
	for _, _diagramcorrespondence := range libraryFrom.DiagramCorrespondences {
		libraryTo.DiagramCorrespondences = append(libraryTo.DiagramCorrespondences, GongCopyBranchDiagramCorrespondence(mapOrigCopy, _diagramcorrespondence))
	}
	for _, _diagrammmp := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagramMmp(mapOrigCopy, _diagrammmp))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _contentcorrespondence := range libraryFrom.ContentCorrespondencesWhoseNodeIsExpanded {
		libraryTo.ContentCorrespondencesWhoseNodeIsExpanded = append(libraryTo.ContentCorrespondencesWhoseNodeIsExpanded, GongCopyBranchContentCorrespondence(mapOrigCopy, _contentcorrespondence))
	}
	for _, _diagramcorrespondence := range libraryFrom.DiagramCorrespondencesWhoseNodeIsExpanded {
		libraryTo.DiagramCorrespondencesWhoseNodeIsExpanded = append(libraryTo.DiagramCorrespondencesWhoseNodeIsExpanded, GongCopyBranchDiagramCorrespondence(mapOrigCopy, _diagramcorrespondence))
	}
	for _, _diagrammmp := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagramMmp(mapOrigCopy, _diagrammmp))
	}

	return
}

// UnstageBranch stages instance and apply UnstageBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the insance
//
// the algorithm stops along the course of graph if a vertex is already staged
// UnstageBranch is the Stage method that unstages instance and applies UnstageBranch recursively.
func (stage *Stage) UnstageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongUnstageBranch(stage)
	}
}

// insertion point for unstage branch per struct
func (booktargetbookshape *BookTargetBookShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(booktargetbookshape) {
		return
	}

	booktargetbookshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetchaptershape *BookTargetChapterShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(booktargetchaptershape) {
		return
	}

	booktargetchaptershape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetimageshape *BookTargetImageShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(booktargetimageshape) {
		return
	}

	booktargetimageshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (booktargetparagraphshape *BookTargetParagraphShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(booktargetparagraphshape) {
		return
	}

	booktargetparagraphshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptset *CaptureConceptSet) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(captureconceptset) {
		return
	}

	captureconceptset.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptsetshape *CaptureConceptSetShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(captureconceptsetshape) {
		return
	}

	captureconceptsetshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if captureconceptsetshape.CaptureConceptSet != nil {
		stage.UnstageBranch(captureconceptsetshape.CaptureConceptSet)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconceptshape *CaptureConceptShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(captureconceptshape) {
		return
	}

	captureconceptshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureconcernshape *CaptureConcernShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(captureconcernshape) {
		return
	}

	captureconcernshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturedeliverableshape *CaptureDeliverableShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(capturedeliverableshape) {
		return
	}

	capturedeliverableshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturediagramshape *CaptureDiagramShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(capturediagramshape) {
		return
	}

	capturediagramshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturenoteshape *CaptureNoteShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(capturenoteshape) {
		return
	}

	capturenoteshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturerequirementshape *CaptureRequirementShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(capturerequirementshape) {
		return
	}

	capturerequirementshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (capturestakeholdershape *CaptureStakeholderShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(capturestakeholdershape) {
		return
	}

	capturestakeholdershape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (captureviewshape *CaptureViewShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(captureviewshape) {
		return
	}

	captureviewshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (contentcorrespondence *ContentCorrespondence) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(contentcorrespondence) {
		return
	}

	contentcorrespondence.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range contentcorrespondence.CaptureConceptSets {
		stage.UnstageBranch(_captureconceptset)
	}

}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(contentcorrespondenceshape) {
		return
	}

	contentcorrespondenceshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if contentcorrespondenceshape.ContentCorrespondence != nil {
		stage.UnstageBranch(contentcorrespondenceshape.ContentCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramcorrespondence *DiagramCorrespondence) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramcorrespondence) {
		return
	}

	diagramcorrespondence.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _captureconceptset := range diagramcorrespondence.CaptureConceptSets {
		stage.UnstageBranch(_captureconceptset)
	}

}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramcorrespondenceshape) {
		return
	}

	diagramcorrespondenceshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramcorrespondenceshape.DiagramCorrespondence != nil {
		stage.UnstageBranch(diagramcorrespondenceshape.DiagramCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagrammmp *DiagramMmp) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagrammmp) {
		return
	}

	diagrammmp.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _contentcorrespondence := range diagrammmp.ContentCorrespondences {
		stage.UnstageBranch(_contentcorrespondence)
	}
	for _, _contentcorrespondenceshape := range diagrammmp.ContentCorrespondence_Shapes {
		stage.UnstageBranch(_contentcorrespondenceshape)
	}
	for _, _diagramcorrespondence := range diagrammmp.DiagramCorrespondences {
		stage.UnstageBranch(_diagramcorrespondence)
	}
	for _, _diagramcorrespondenceshape := range diagrammmp.DiagramCorrespondence_Shapes {
		stage.UnstageBranch(_diagramcorrespondenceshape)
	}
	for _, _captureconceptsetshape := range diagrammmp.CaptureConceptSet_Shapes {
		stage.UnstageBranch(_captureconceptsetshape)
	}
	for _, _capturestakeholdershape := range diagrammmp.CaptureStakeholder_Shapes {
		stage.UnstageBranch(_capturestakeholdershape)
	}
	for _, _captureconcernshape := range diagrammmp.CaptureConcern_Shapes {
		stage.UnstageBranch(_captureconcernshape)
	}
	for _, _capturedeliverableshape := range diagrammmp.CaptureDeliverable_Shapes {
		stage.UnstageBranch(_capturedeliverableshape)
	}
	for _, _capturerequirementshape := range diagrammmp.CaptureRequirement_Shapes {
		stage.UnstageBranch(_capturerequirementshape)
	}
	for _, _captureviewshape := range diagrammmp.CaptureView_Shapes {
		stage.UnstageBranch(_captureviewshape)
	}
	for _, _captureconceptshape := range diagrammmp.CaptureConcept_Shapes {
		stage.UnstageBranch(_captureconceptshape)
	}
	for _, _capturenoteshape := range diagrammmp.CaptureNote_Shapes {
		stage.UnstageBranch(_capturenoteshape)
	}
	for _, _capturediagramshape := range diagrammmp.CaptureDiagram_Shapes {
		stage.UnstageBranch(_capturediagramshape)
	}
	for _, _booktargetbookshape := range diagrammmp.BookTargetBook_Shapes {
		stage.UnstageBranch(_booktargetbookshape)
	}
	for _, _booktargetchaptershape := range diagrammmp.BookTargetChapter_Shapes {
		stage.UnstageBranch(_booktargetchaptershape)
	}
	for _, _booktargetparagraphshape := range diagrammmp.BookTargetParagraph_Shapes {
		stage.UnstageBranch(_booktargetparagraphshape)
	}
	for _, _booktargetimageshape := range diagrammmp.BookTargetImage_Shapes {
		stage.UnstageBranch(_booktargetimageshape)
	}

}

func (library *Library) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(library) {
		return
	}

	library.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.UnstageBranch(_library)
	}
	for _, _captureconceptset := range library.CaptureConceptSets {
		stage.UnstageBranch(_captureconceptset)
	}
	for _, _contentcorrespondence := range library.ContentCorrespondences {
		stage.UnstageBranch(_contentcorrespondence)
	}
	for _, _diagramcorrespondence := range library.DiagramCorrespondences {
		stage.UnstageBranch(_diagramcorrespondence)
	}
	for _, _diagrammmp := range library.Diagrams {
		stage.UnstageBranch(_diagrammmp)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _contentcorrespondence := range library.ContentCorrespondencesWhoseNodeIsExpanded {
		stage.UnstageBranch(_contentcorrespondence)
	}
	for _, _diagramcorrespondence := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagramcorrespondence)
	}
	for _, _diagrammmp := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagrammmp)
	}

}

// insertion point for pointer reconstruction from references
func (reference *BookTargetBookShape) GongReconstructPointersFromReferences(stage *Stage, instance *BookTargetBookShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *BookTargetChapterShape) GongReconstructPointersFromReferences(stage *Stage, instance *BookTargetChapterShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *BookTargetImageShape) GongReconstructPointersFromReferences(stage *Stage, instance *BookTargetImageShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *BookTargetParagraphShape) GongReconstructPointersFromReferences(stage *Stage, instance *BookTargetParagraphShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureConceptSet) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureConceptSet) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureConceptSetShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureConceptSetShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.CaptureConceptSet, stage.CaptureConceptSets_reference, instance.CaptureConceptSet)
	// insertion point for slice of pointers field
}

func (reference *CaptureConceptShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureConceptShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureConcernShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureConcernShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureDeliverableShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureDeliverableShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureDiagramShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureDiagramShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureNoteShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureNoteShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureRequirementShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureRequirementShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureStakeholderShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureStakeholderShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *CaptureViewShape) GongReconstructPointersFromReferences(stage *Stage, instance *CaptureViewShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *ContentCorrespondence) GongReconstructPointersFromReferences(stage *Stage, instance *ContentCorrespondence) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConceptSets, stage.CaptureConceptSets_reference, instance.CaptureConceptSets)
}

func (reference *ContentCorrespondenceShape) GongReconstructPointersFromReferences(stage *Stage, instance *ContentCorrespondenceShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ContentCorrespondence, stage.ContentCorrespondences_reference, instance.ContentCorrespondence)
	// insertion point for slice of pointers field
}

func (reference *DiagramCorrespondence) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramCorrespondence) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConceptSets, stage.CaptureConceptSets_reference, instance.CaptureConceptSets)
}

func (reference *DiagramCorrespondenceShape) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramCorrespondenceShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.DiagramCorrespondence, stage.DiagramCorrespondences_reference, instance.DiagramCorrespondence)
	// insertion point for slice of pointers field
}

func (reference *DiagramMmp) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramMmp) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.ContentCorrespondences, stage.ContentCorrespondences_reference, instance.ContentCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ContentCorrespondence_Shapes, stage.ContentCorrespondenceShapes_reference, instance.ContentCorrespondence_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramCorrespondences, stage.DiagramCorrespondences_reference, instance.DiagramCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramCorrespondence_Shapes, stage.DiagramCorrespondenceShapes_reference, instance.DiagramCorrespondence_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConceptSet_Shapes, stage.CaptureConceptSetShapes_reference, instance.CaptureConceptSet_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureStakeholder_Shapes, stage.CaptureStakeholderShapes_reference, instance.CaptureStakeholder_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConcern_Shapes, stage.CaptureConcernShapes_reference, instance.CaptureConcern_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureDeliverable_Shapes, stage.CaptureDeliverableShapes_reference, instance.CaptureDeliverable_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureRequirement_Shapes, stage.CaptureRequirementShapes_reference, instance.CaptureRequirement_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureView_Shapes, stage.CaptureViewShapes_reference, instance.CaptureView_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConcept_Shapes, stage.CaptureConceptShapes_reference, instance.CaptureConcept_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureNote_Shapes, stage.CaptureNoteShapes_reference, instance.CaptureNote_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureDiagram_Shapes, stage.CaptureDiagramShapes_reference, instance.CaptureDiagram_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.BookTargetBook_Shapes, stage.BookTargetBookShapes_reference, instance.BookTargetBook_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.BookTargetChapter_Shapes, stage.BookTargetChapterShapes_reference, instance.BookTargetChapter_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.BookTargetParagraph_Shapes, stage.BookTargetParagraphShapes_reference, instance.BookTargetParagraph_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.BookTargetImage_Shapes, stage.BookTargetImageShapes_reference, instance.BookTargetImage_Shapes)
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.CaptureConceptSets, stage.CaptureConceptSets_reference, instance.CaptureConceptSets)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ContentCorrespondences, stage.ContentCorrespondences_reference, instance.ContentCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramCorrespondences, stage.DiagramCorrespondences_reference, instance.DiagramCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.DiagramMmps_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ContentCorrespondencesWhoseNodeIsExpanded, stage.ContentCorrespondences_reference, instance.ContentCorrespondencesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramCorrespondencesWhoseNodeIsExpanded, stage.DiagramCorrespondences_reference, instance.DiagramCorrespondencesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramMmps_reference, instance.DiagramsWhoseNodeIsExpanded)
}

// insertion point for pointer reconstruction from instances
func (reference *BookTargetBookShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *BookTargetChapterShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *BookTargetImageShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *BookTargetParagraphShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureConceptSet) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureConceptSetShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.CaptureConceptSet, stage.CaptureConceptSets_instance)
	// insertion point for slice of pointers fields
}

func (reference *CaptureConceptShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureConcernShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureDeliverableShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureDiagramShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureNoteShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureRequirementShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureStakeholderShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *CaptureViewShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *ContentCorrespondence) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConceptSets, stage.CaptureConceptSets_instance)
}

func (reference *ContentCorrespondenceShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ContentCorrespondence, stage.ContentCorrespondences_instance)
	// insertion point for slice of pointers fields
}

func (reference *DiagramCorrespondence) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConceptSets, stage.CaptureConceptSets_instance)
}

func (reference *DiagramCorrespondenceShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.DiagramCorrespondence, stage.DiagramCorrespondences_instance)
	// insertion point for slice of pointers fields
}

func (reference *DiagramMmp) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.ContentCorrespondences, stage.ContentCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ContentCorrespondence_Shapes, stage.ContentCorrespondenceShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramCorrespondences, stage.DiagramCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramCorrespondence_Shapes, stage.DiagramCorrespondenceShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConceptSet_Shapes, stage.CaptureConceptSetShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureStakeholder_Shapes, stage.CaptureStakeholderShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConcern_Shapes, stage.CaptureConcernShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureDeliverable_Shapes, stage.CaptureDeliverableShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureRequirement_Shapes, stage.CaptureRequirementShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureView_Shapes, stage.CaptureViewShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConcept_Shapes, stage.CaptureConceptShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureNote_Shapes, stage.CaptureNoteShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureDiagram_Shapes, stage.CaptureDiagramShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.BookTargetBook_Shapes, stage.BookTargetBookShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.BookTargetChapter_Shapes, stage.BookTargetChapterShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.BookTargetParagraph_Shapes, stage.BookTargetParagraphShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.BookTargetImage_Shapes, stage.BookTargetImageShapes_instance)
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.CaptureConceptSets, stage.CaptureConceptSets_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ContentCorrespondences, stage.ContentCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramCorrespondences, stage.DiagramCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.DiagramMmps_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ContentCorrespondencesWhoseNodeIsExpanded, stage.ContentCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramCorrespondencesWhoseNodeIsExpanded, stage.DiagramCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramMmps_instance)
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (booktargetbookshape *BookTargetBookShape) GongDiff(stage *Stage, booktargetbookshapeOther *BookTargetBookShape) (diffs []string) {
	// insertion point for field diffs
	if booktargetbookshape.Name != booktargetbookshapeOther.Name {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Name"))
	}
	if booktargetbookshape.X != booktargetbookshapeOther.X {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "X"))
	}
	if booktargetbookshape.Y != booktargetbookshapeOther.Y {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Y"))
	}
	if booktargetbookshape.Width != booktargetbookshapeOther.Width {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Width"))
	}
	if booktargetbookshape.Height != booktargetbookshapeOther.Height {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Height"))
	}
	if booktargetbookshape.IsHidden != booktargetbookshapeOther.IsHidden {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "IsHidden"))
	}
	if booktargetbookshape.IsPresentationOverridden != booktargetbookshapeOther.IsPresentationOverridden {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if booktargetbookshape.Color != booktargetbookshapeOther.Color {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Color"))
	}
	if booktargetbookshape.FillOpacity != booktargetbookshapeOther.FillOpacity {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "FillOpacity"))
	}
	if booktargetbookshape.Stroke != booktargetbookshapeOther.Stroke {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "Stroke"))
	}
	if booktargetbookshape.StrokeWidth != booktargetbookshapeOther.StrokeWidth {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if booktargetbookshape.StrokeOpacity != booktargetbookshapeOther.StrokeOpacity {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if booktargetbookshape.StrokeDashArray != booktargetbookshapeOther.StrokeDashArray {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if booktargetbookshape.RX != booktargetbookshapeOther.RX {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "RX"))
	}
	if booktargetbookshape.FontSize != booktargetbookshapeOther.FontSize {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "FontSize"))
	}
	if booktargetbookshape.FontWeight != booktargetbookshapeOther.FontWeight {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "FontWeight"))
	}
	if booktargetbookshape.FontColor != booktargetbookshapeOther.FontColor {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "FontColor"))
	}
	if booktargetbookshape.IsLayoutDirectionDifferent != booktargetbookshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, booktargetbookshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (booktargetchaptershape *BookTargetChapterShape) GongDiff(stage *Stage, booktargetchaptershapeOther *BookTargetChapterShape) (diffs []string) {
	// insertion point for field diffs
	if booktargetchaptershape.Name != booktargetchaptershapeOther.Name {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Name"))
	}
	if booktargetchaptershape.X != booktargetchaptershapeOther.X {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "X"))
	}
	if booktargetchaptershape.Y != booktargetchaptershapeOther.Y {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Y"))
	}
	if booktargetchaptershape.Width != booktargetchaptershapeOther.Width {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Width"))
	}
	if booktargetchaptershape.Height != booktargetchaptershapeOther.Height {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Height"))
	}
	if booktargetchaptershape.IsHidden != booktargetchaptershapeOther.IsHidden {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "IsHidden"))
	}
	if booktargetchaptershape.IsPresentationOverridden != booktargetchaptershapeOther.IsPresentationOverridden {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if booktargetchaptershape.Color != booktargetchaptershapeOther.Color {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Color"))
	}
	if booktargetchaptershape.FillOpacity != booktargetchaptershapeOther.FillOpacity {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "FillOpacity"))
	}
	if booktargetchaptershape.Stroke != booktargetchaptershapeOther.Stroke {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "Stroke"))
	}
	if booktargetchaptershape.StrokeWidth != booktargetchaptershapeOther.StrokeWidth {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "StrokeWidth"))
	}
	if booktargetchaptershape.StrokeOpacity != booktargetchaptershapeOther.StrokeOpacity {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if booktargetchaptershape.StrokeDashArray != booktargetchaptershapeOther.StrokeDashArray {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if booktargetchaptershape.RX != booktargetchaptershapeOther.RX {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "RX"))
	}
	if booktargetchaptershape.FontSize != booktargetchaptershapeOther.FontSize {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "FontSize"))
	}
	if booktargetchaptershape.FontWeight != booktargetchaptershapeOther.FontWeight {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "FontWeight"))
	}
	if booktargetchaptershape.FontColor != booktargetchaptershapeOther.FontColor {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "FontColor"))
	}
	if booktargetchaptershape.IsLayoutDirectionDifferent != booktargetchaptershapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, booktargetchaptershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (booktargetimageshape *BookTargetImageShape) GongDiff(stage *Stage, booktargetimageshapeOther *BookTargetImageShape) (diffs []string) {
	// insertion point for field diffs
	if booktargetimageshape.Name != booktargetimageshapeOther.Name {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Name"))
	}
	if booktargetimageshape.X != booktargetimageshapeOther.X {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "X"))
	}
	if booktargetimageshape.Y != booktargetimageshapeOther.Y {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Y"))
	}
	if booktargetimageshape.Width != booktargetimageshapeOther.Width {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Width"))
	}
	if booktargetimageshape.Height != booktargetimageshapeOther.Height {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Height"))
	}
	if booktargetimageshape.IsHidden != booktargetimageshapeOther.IsHidden {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "IsHidden"))
	}
	if booktargetimageshape.IsPresentationOverridden != booktargetimageshapeOther.IsPresentationOverridden {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if booktargetimageshape.Color != booktargetimageshapeOther.Color {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Color"))
	}
	if booktargetimageshape.FillOpacity != booktargetimageshapeOther.FillOpacity {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "FillOpacity"))
	}
	if booktargetimageshape.Stroke != booktargetimageshapeOther.Stroke {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "Stroke"))
	}
	if booktargetimageshape.StrokeWidth != booktargetimageshapeOther.StrokeWidth {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if booktargetimageshape.StrokeOpacity != booktargetimageshapeOther.StrokeOpacity {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if booktargetimageshape.StrokeDashArray != booktargetimageshapeOther.StrokeDashArray {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if booktargetimageshape.RX != booktargetimageshapeOther.RX {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "RX"))
	}
	if booktargetimageshape.FontSize != booktargetimageshapeOther.FontSize {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "FontSize"))
	}
	if booktargetimageshape.FontWeight != booktargetimageshapeOther.FontWeight {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "FontWeight"))
	}
	if booktargetimageshape.FontColor != booktargetimageshapeOther.FontColor {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "FontColor"))
	}
	if booktargetimageshape.IsLayoutDirectionDifferent != booktargetimageshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, booktargetimageshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (booktargetparagraphshape *BookTargetParagraphShape) GongDiff(stage *Stage, booktargetparagraphshapeOther *BookTargetParagraphShape) (diffs []string) {
	// insertion point for field diffs
	if booktargetparagraphshape.Name != booktargetparagraphshapeOther.Name {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Name"))
	}
	if booktargetparagraphshape.X != booktargetparagraphshapeOther.X {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "X"))
	}
	if booktargetparagraphshape.Y != booktargetparagraphshapeOther.Y {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Y"))
	}
	if booktargetparagraphshape.Width != booktargetparagraphshapeOther.Width {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Width"))
	}
	if booktargetparagraphshape.Height != booktargetparagraphshapeOther.Height {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Height"))
	}
	if booktargetparagraphshape.IsHidden != booktargetparagraphshapeOther.IsHidden {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "IsHidden"))
	}
	if booktargetparagraphshape.IsPresentationOverridden != booktargetparagraphshapeOther.IsPresentationOverridden {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if booktargetparagraphshape.Color != booktargetparagraphshapeOther.Color {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Color"))
	}
	if booktargetparagraphshape.FillOpacity != booktargetparagraphshapeOther.FillOpacity {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "FillOpacity"))
	}
	if booktargetparagraphshape.Stroke != booktargetparagraphshapeOther.Stroke {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "Stroke"))
	}
	if booktargetparagraphshape.StrokeWidth != booktargetparagraphshapeOther.StrokeWidth {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if booktargetparagraphshape.StrokeOpacity != booktargetparagraphshapeOther.StrokeOpacity {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if booktargetparagraphshape.StrokeDashArray != booktargetparagraphshapeOther.StrokeDashArray {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if booktargetparagraphshape.RX != booktargetparagraphshapeOther.RX {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "RX"))
	}
	if booktargetparagraphshape.FontSize != booktargetparagraphshapeOther.FontSize {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "FontSize"))
	}
	if booktargetparagraphshape.FontWeight != booktargetparagraphshapeOther.FontWeight {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "FontWeight"))
	}
	if booktargetparagraphshape.FontColor != booktargetparagraphshapeOther.FontColor {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "FontColor"))
	}
	if booktargetparagraphshape.IsLayoutDirectionDifferent != booktargetparagraphshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, booktargetparagraphshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (captureconceptset *CaptureConceptSet) GongDiff(stage *Stage, captureconceptsetOther *CaptureConceptSet) (diffs []string) {
	// insertion point for field diffs
	if captureconceptset.Name != captureconceptsetOther.Name {
		diffs = append(diffs, captureconceptset.GongMarshallField(stage, "Name"))
	}
	if captureconceptset.Kind != captureconceptsetOther.Kind {
		diffs = append(diffs, captureconceptset.GongMarshallField(stage, "Kind"))
	}
	if captureconceptset.ComputedPrefix != captureconceptsetOther.ComputedPrefix {
		diffs = append(diffs, captureconceptset.GongMarshallField(stage, "ComputedPrefix"))
	}
	if captureconceptset.IsExpanded != captureconceptsetOther.IsExpanded {
		diffs = append(diffs, captureconceptset.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (captureconceptsetshape *CaptureConceptSetShape) GongDiff(stage *Stage, captureconceptsetshapeOther *CaptureConceptSetShape) (diffs []string) {
	// insertion point for field diffs
	if captureconceptsetshape.Name != captureconceptsetshapeOther.Name {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Name"))
	}
	if captureconceptsetshape.CaptureConceptSet != captureconceptsetshapeOther.CaptureConceptSet {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "CaptureConceptSet"))
	}
	if captureconceptsetshape.X != captureconceptsetshapeOther.X {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "X"))
	}
	if captureconceptsetshape.Y != captureconceptsetshapeOther.Y {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Y"))
	}
	if captureconceptsetshape.Width != captureconceptsetshapeOther.Width {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Width"))
	}
	if captureconceptsetshape.Height != captureconceptsetshapeOther.Height {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Height"))
	}
	if captureconceptsetshape.IsHidden != captureconceptsetshapeOther.IsHidden {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "IsHidden"))
	}
	if captureconceptsetshape.IsPresentationOverridden != captureconceptsetshapeOther.IsPresentationOverridden {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if captureconceptsetshape.Color != captureconceptsetshapeOther.Color {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Color"))
	}
	if captureconceptsetshape.FillOpacity != captureconceptsetshapeOther.FillOpacity {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "FillOpacity"))
	}
	if captureconceptsetshape.Stroke != captureconceptsetshapeOther.Stroke {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "Stroke"))
	}
	if captureconceptsetshape.StrokeWidth != captureconceptsetshapeOther.StrokeWidth {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if captureconceptsetshape.StrokeOpacity != captureconceptsetshapeOther.StrokeOpacity {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if captureconceptsetshape.StrokeDashArray != captureconceptsetshapeOther.StrokeDashArray {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if captureconceptsetshape.RX != captureconceptsetshapeOther.RX {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "RX"))
	}
	if captureconceptsetshape.FontSize != captureconceptsetshapeOther.FontSize {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "FontSize"))
	}
	if captureconceptsetshape.FontWeight != captureconceptsetshapeOther.FontWeight {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "FontWeight"))
	}
	if captureconceptsetshape.FontColor != captureconceptsetshapeOther.FontColor {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "FontColor"))
	}
	if captureconceptsetshape.IsLayoutDirectionDifferent != captureconceptsetshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, captureconceptsetshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (captureconceptshape *CaptureConceptShape) GongDiff(stage *Stage, captureconceptshapeOther *CaptureConceptShape) (diffs []string) {
	// insertion point for field diffs
	if captureconceptshape.Name != captureconceptshapeOther.Name {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Name"))
	}
	if captureconceptshape.X != captureconceptshapeOther.X {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "X"))
	}
	if captureconceptshape.Y != captureconceptshapeOther.Y {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Y"))
	}
	if captureconceptshape.Width != captureconceptshapeOther.Width {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Width"))
	}
	if captureconceptshape.Height != captureconceptshapeOther.Height {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Height"))
	}
	if captureconceptshape.IsHidden != captureconceptshapeOther.IsHidden {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "IsHidden"))
	}
	if captureconceptshape.IsPresentationOverridden != captureconceptshapeOther.IsPresentationOverridden {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if captureconceptshape.Color != captureconceptshapeOther.Color {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Color"))
	}
	if captureconceptshape.FillOpacity != captureconceptshapeOther.FillOpacity {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "FillOpacity"))
	}
	if captureconceptshape.Stroke != captureconceptshapeOther.Stroke {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "Stroke"))
	}
	if captureconceptshape.StrokeWidth != captureconceptshapeOther.StrokeWidth {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if captureconceptshape.StrokeOpacity != captureconceptshapeOther.StrokeOpacity {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if captureconceptshape.StrokeDashArray != captureconceptshapeOther.StrokeDashArray {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if captureconceptshape.RX != captureconceptshapeOther.RX {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "RX"))
	}
	if captureconceptshape.FontSize != captureconceptshapeOther.FontSize {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "FontSize"))
	}
	if captureconceptshape.FontWeight != captureconceptshapeOther.FontWeight {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "FontWeight"))
	}
	if captureconceptshape.FontColor != captureconceptshapeOther.FontColor {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "FontColor"))
	}
	if captureconceptshape.IsLayoutDirectionDifferent != captureconceptshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, captureconceptshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (captureconcernshape *CaptureConcernShape) GongDiff(stage *Stage, captureconcernshapeOther *CaptureConcernShape) (diffs []string) {
	// insertion point for field diffs
	if captureconcernshape.Name != captureconcernshapeOther.Name {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Name"))
	}
	if captureconcernshape.X != captureconcernshapeOther.X {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "X"))
	}
	if captureconcernshape.Y != captureconcernshapeOther.Y {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Y"))
	}
	if captureconcernshape.Width != captureconcernshapeOther.Width {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Width"))
	}
	if captureconcernshape.Height != captureconcernshapeOther.Height {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Height"))
	}
	if captureconcernshape.IsHidden != captureconcernshapeOther.IsHidden {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "IsHidden"))
	}
	if captureconcernshape.IsPresentationOverridden != captureconcernshapeOther.IsPresentationOverridden {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if captureconcernshape.Color != captureconcernshapeOther.Color {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Color"))
	}
	if captureconcernshape.FillOpacity != captureconcernshapeOther.FillOpacity {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "FillOpacity"))
	}
	if captureconcernshape.Stroke != captureconcernshapeOther.Stroke {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "Stroke"))
	}
	if captureconcernshape.StrokeWidth != captureconcernshapeOther.StrokeWidth {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if captureconcernshape.StrokeOpacity != captureconcernshapeOther.StrokeOpacity {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if captureconcernshape.StrokeDashArray != captureconcernshapeOther.StrokeDashArray {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if captureconcernshape.RX != captureconcernshapeOther.RX {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "RX"))
	}
	if captureconcernshape.FontSize != captureconcernshapeOther.FontSize {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "FontSize"))
	}
	if captureconcernshape.FontWeight != captureconcernshapeOther.FontWeight {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "FontWeight"))
	}
	if captureconcernshape.FontColor != captureconcernshapeOther.FontColor {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "FontColor"))
	}
	if captureconcernshape.IsLayoutDirectionDifferent != captureconcernshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, captureconcernshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (capturedeliverableshape *CaptureDeliverableShape) GongDiff(stage *Stage, capturedeliverableshapeOther *CaptureDeliverableShape) (diffs []string) {
	// insertion point for field diffs
	if capturedeliverableshape.Name != capturedeliverableshapeOther.Name {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Name"))
	}
	if capturedeliverableshape.X != capturedeliverableshapeOther.X {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "X"))
	}
	if capturedeliverableshape.Y != capturedeliverableshapeOther.Y {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Y"))
	}
	if capturedeliverableshape.Width != capturedeliverableshapeOther.Width {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Width"))
	}
	if capturedeliverableshape.Height != capturedeliverableshapeOther.Height {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Height"))
	}
	if capturedeliverableshape.IsHidden != capturedeliverableshapeOther.IsHidden {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "IsHidden"))
	}
	if capturedeliverableshape.IsPresentationOverridden != capturedeliverableshapeOther.IsPresentationOverridden {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if capturedeliverableshape.Color != capturedeliverableshapeOther.Color {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Color"))
	}
	if capturedeliverableshape.FillOpacity != capturedeliverableshapeOther.FillOpacity {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "FillOpacity"))
	}
	if capturedeliverableshape.Stroke != capturedeliverableshapeOther.Stroke {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "Stroke"))
	}
	if capturedeliverableshape.StrokeWidth != capturedeliverableshapeOther.StrokeWidth {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if capturedeliverableshape.StrokeOpacity != capturedeliverableshapeOther.StrokeOpacity {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if capturedeliverableshape.StrokeDashArray != capturedeliverableshapeOther.StrokeDashArray {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if capturedeliverableshape.RX != capturedeliverableshapeOther.RX {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "RX"))
	}
	if capturedeliverableshape.FontSize != capturedeliverableshapeOther.FontSize {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "FontSize"))
	}
	if capturedeliverableshape.FontWeight != capturedeliverableshapeOther.FontWeight {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "FontWeight"))
	}
	if capturedeliverableshape.FontColor != capturedeliverableshapeOther.FontColor {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "FontColor"))
	}
	if capturedeliverableshape.IsLayoutDirectionDifferent != capturedeliverableshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, capturedeliverableshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (capturediagramshape *CaptureDiagramShape) GongDiff(stage *Stage, capturediagramshapeOther *CaptureDiagramShape) (diffs []string) {
	// insertion point for field diffs
	if capturediagramshape.Name != capturediagramshapeOther.Name {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Name"))
	}
	if capturediagramshape.X != capturediagramshapeOther.X {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "X"))
	}
	if capturediagramshape.Y != capturediagramshapeOther.Y {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Y"))
	}
	if capturediagramshape.Width != capturediagramshapeOther.Width {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Width"))
	}
	if capturediagramshape.Height != capturediagramshapeOther.Height {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Height"))
	}
	if capturediagramshape.IsHidden != capturediagramshapeOther.IsHidden {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "IsHidden"))
	}
	if capturediagramshape.IsPresentationOverridden != capturediagramshapeOther.IsPresentationOverridden {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if capturediagramshape.Color != capturediagramshapeOther.Color {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Color"))
	}
	if capturediagramshape.FillOpacity != capturediagramshapeOther.FillOpacity {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "FillOpacity"))
	}
	if capturediagramshape.Stroke != capturediagramshapeOther.Stroke {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "Stroke"))
	}
	if capturediagramshape.StrokeWidth != capturediagramshapeOther.StrokeWidth {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if capturediagramshape.StrokeOpacity != capturediagramshapeOther.StrokeOpacity {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if capturediagramshape.StrokeDashArray != capturediagramshapeOther.StrokeDashArray {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if capturediagramshape.RX != capturediagramshapeOther.RX {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "RX"))
	}
	if capturediagramshape.FontSize != capturediagramshapeOther.FontSize {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "FontSize"))
	}
	if capturediagramshape.FontWeight != capturediagramshapeOther.FontWeight {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "FontWeight"))
	}
	if capturediagramshape.FontColor != capturediagramshapeOther.FontColor {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "FontColor"))
	}
	if capturediagramshape.IsLayoutDirectionDifferent != capturediagramshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, capturediagramshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (capturenoteshape *CaptureNoteShape) GongDiff(stage *Stage, capturenoteshapeOther *CaptureNoteShape) (diffs []string) {
	// insertion point for field diffs
	if capturenoteshape.Name != capturenoteshapeOther.Name {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Name"))
	}
	if capturenoteshape.X != capturenoteshapeOther.X {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "X"))
	}
	if capturenoteshape.Y != capturenoteshapeOther.Y {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Y"))
	}
	if capturenoteshape.Width != capturenoteshapeOther.Width {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Width"))
	}
	if capturenoteshape.Height != capturenoteshapeOther.Height {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Height"))
	}
	if capturenoteshape.IsHidden != capturenoteshapeOther.IsHidden {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "IsHidden"))
	}
	if capturenoteshape.IsPresentationOverridden != capturenoteshapeOther.IsPresentationOverridden {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if capturenoteshape.Color != capturenoteshapeOther.Color {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Color"))
	}
	if capturenoteshape.FillOpacity != capturenoteshapeOther.FillOpacity {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "FillOpacity"))
	}
	if capturenoteshape.Stroke != capturenoteshapeOther.Stroke {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "Stroke"))
	}
	if capturenoteshape.StrokeWidth != capturenoteshapeOther.StrokeWidth {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if capturenoteshape.StrokeOpacity != capturenoteshapeOther.StrokeOpacity {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if capturenoteshape.StrokeDashArray != capturenoteshapeOther.StrokeDashArray {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if capturenoteshape.RX != capturenoteshapeOther.RX {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "RX"))
	}
	if capturenoteshape.FontSize != capturenoteshapeOther.FontSize {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "FontSize"))
	}
	if capturenoteshape.FontWeight != capturenoteshapeOther.FontWeight {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "FontWeight"))
	}
	if capturenoteshape.FontColor != capturenoteshapeOther.FontColor {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "FontColor"))
	}
	if capturenoteshape.IsLayoutDirectionDifferent != capturenoteshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, capturenoteshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (capturerequirementshape *CaptureRequirementShape) GongDiff(stage *Stage, capturerequirementshapeOther *CaptureRequirementShape) (diffs []string) {
	// insertion point for field diffs
	if capturerequirementshape.Name != capturerequirementshapeOther.Name {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Name"))
	}
	if capturerequirementshape.X != capturerequirementshapeOther.X {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "X"))
	}
	if capturerequirementshape.Y != capturerequirementshapeOther.Y {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Y"))
	}
	if capturerequirementshape.Width != capturerequirementshapeOther.Width {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Width"))
	}
	if capturerequirementshape.Height != capturerequirementshapeOther.Height {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Height"))
	}
	if capturerequirementshape.IsHidden != capturerequirementshapeOther.IsHidden {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "IsHidden"))
	}
	if capturerequirementshape.IsPresentationOverridden != capturerequirementshapeOther.IsPresentationOverridden {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if capturerequirementshape.Color != capturerequirementshapeOther.Color {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Color"))
	}
	if capturerequirementshape.FillOpacity != capturerequirementshapeOther.FillOpacity {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "FillOpacity"))
	}
	if capturerequirementshape.Stroke != capturerequirementshapeOther.Stroke {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "Stroke"))
	}
	if capturerequirementshape.StrokeWidth != capturerequirementshapeOther.StrokeWidth {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if capturerequirementshape.StrokeOpacity != capturerequirementshapeOther.StrokeOpacity {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if capturerequirementshape.StrokeDashArray != capturerequirementshapeOther.StrokeDashArray {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if capturerequirementshape.RX != capturerequirementshapeOther.RX {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "RX"))
	}
	if capturerequirementshape.FontSize != capturerequirementshapeOther.FontSize {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "FontSize"))
	}
	if capturerequirementshape.FontWeight != capturerequirementshapeOther.FontWeight {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "FontWeight"))
	}
	if capturerequirementshape.FontColor != capturerequirementshapeOther.FontColor {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "FontColor"))
	}
	if capturerequirementshape.IsLayoutDirectionDifferent != capturerequirementshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, capturerequirementshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (capturestakeholdershape *CaptureStakeholderShape) GongDiff(stage *Stage, capturestakeholdershapeOther *CaptureStakeholderShape) (diffs []string) {
	// insertion point for field diffs
	if capturestakeholdershape.Name != capturestakeholdershapeOther.Name {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Name"))
	}
	if capturestakeholdershape.X != capturestakeholdershapeOther.X {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "X"))
	}
	if capturestakeholdershape.Y != capturestakeholdershapeOther.Y {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Y"))
	}
	if capturestakeholdershape.Width != capturestakeholdershapeOther.Width {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Width"))
	}
	if capturestakeholdershape.Height != capturestakeholdershapeOther.Height {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Height"))
	}
	if capturestakeholdershape.IsHidden != capturestakeholdershapeOther.IsHidden {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "IsHidden"))
	}
	if capturestakeholdershape.IsPresentationOverridden != capturestakeholdershapeOther.IsPresentationOverridden {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if capturestakeholdershape.Color != capturestakeholdershapeOther.Color {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Color"))
	}
	if capturestakeholdershape.FillOpacity != capturestakeholdershapeOther.FillOpacity {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "FillOpacity"))
	}
	if capturestakeholdershape.Stroke != capturestakeholdershapeOther.Stroke {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "Stroke"))
	}
	if capturestakeholdershape.StrokeWidth != capturestakeholdershapeOther.StrokeWidth {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "StrokeWidth"))
	}
	if capturestakeholdershape.StrokeOpacity != capturestakeholdershapeOther.StrokeOpacity {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if capturestakeholdershape.StrokeDashArray != capturestakeholdershapeOther.StrokeDashArray {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if capturestakeholdershape.RX != capturestakeholdershapeOther.RX {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "RX"))
	}
	if capturestakeholdershape.FontSize != capturestakeholdershapeOther.FontSize {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "FontSize"))
	}
	if capturestakeholdershape.FontWeight != capturestakeholdershapeOther.FontWeight {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "FontWeight"))
	}
	if capturestakeholdershape.FontColor != capturestakeholdershapeOther.FontColor {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "FontColor"))
	}
	if capturestakeholdershape.IsLayoutDirectionDifferent != capturestakeholdershapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, capturestakeholdershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (captureviewshape *CaptureViewShape) GongDiff(stage *Stage, captureviewshapeOther *CaptureViewShape) (diffs []string) {
	// insertion point for field diffs
	if captureviewshape.Name != captureviewshapeOther.Name {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Name"))
	}
	if captureviewshape.X != captureviewshapeOther.X {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "X"))
	}
	if captureviewshape.Y != captureviewshapeOther.Y {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Y"))
	}
	if captureviewshape.Width != captureviewshapeOther.Width {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Width"))
	}
	if captureviewshape.Height != captureviewshapeOther.Height {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Height"))
	}
	if captureviewshape.IsHidden != captureviewshapeOther.IsHidden {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "IsHidden"))
	}
	if captureviewshape.IsPresentationOverridden != captureviewshapeOther.IsPresentationOverridden {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if captureviewshape.Color != captureviewshapeOther.Color {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Color"))
	}
	if captureviewshape.FillOpacity != captureviewshapeOther.FillOpacity {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "FillOpacity"))
	}
	if captureviewshape.Stroke != captureviewshapeOther.Stroke {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "Stroke"))
	}
	if captureviewshape.StrokeWidth != captureviewshapeOther.StrokeWidth {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if captureviewshape.StrokeOpacity != captureviewshapeOther.StrokeOpacity {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if captureviewshape.StrokeDashArray != captureviewshapeOther.StrokeDashArray {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if captureviewshape.RX != captureviewshapeOther.RX {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "RX"))
	}
	if captureviewshape.FontSize != captureviewshapeOther.FontSize {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "FontSize"))
	}
	if captureviewshape.FontWeight != captureviewshapeOther.FontWeight {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "FontWeight"))
	}
	if captureviewshape.FontColor != captureviewshapeOther.FontColor {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "FontColor"))
	}
	if captureviewshape.IsLayoutDirectionDifferent != captureviewshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, captureviewshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (contentcorrespondence *ContentCorrespondence) GongDiff(stage *Stage, contentcorrespondenceOther *ContentCorrespondence) (diffs []string) {
	// insertion point for field diffs
	if contentcorrespondence.Name != contentcorrespondenceOther.Name {
		diffs = append(diffs, contentcorrespondence.GongMarshallField(stage, "Name"))
	}
	if contentcorrespondence.Role != contentcorrespondenceOther.Role {
		diffs = append(diffs, contentcorrespondence.GongMarshallField(stage, "Role"))
	}
	if contentcorrespondence.Rationale != contentcorrespondenceOther.Rationale {
		diffs = append(diffs, contentcorrespondence.GongMarshallField(stage, "Rationale"))
	}
	if ops := __gong__diffSliceOfPointers(stage, contentcorrespondence, "CaptureConceptSets", contentcorrespondenceOther.CaptureConceptSets, contentcorrespondence.CaptureConceptSets); ops != "" {
		diffs = append(diffs, ops)
	}
	if contentcorrespondence.ComputedPrefix != contentcorrespondenceOther.ComputedPrefix {
		diffs = append(diffs, contentcorrespondence.GongMarshallField(stage, "ComputedPrefix"))
	}
	if contentcorrespondence.IsExpanded != contentcorrespondenceOther.IsExpanded {
		diffs = append(diffs, contentcorrespondence.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (contentcorrespondenceshape *ContentCorrespondenceShape) GongDiff(stage *Stage, contentcorrespondenceshapeOther *ContentCorrespondenceShape) (diffs []string) {
	// insertion point for field diffs
	if contentcorrespondenceshape.Name != contentcorrespondenceshapeOther.Name {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Name"))
	}
	if contentcorrespondenceshape.ContentCorrespondence != contentcorrespondenceshapeOther.ContentCorrespondence {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "ContentCorrespondence"))
	}
	if contentcorrespondenceshape.X != contentcorrespondenceshapeOther.X {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "X"))
	}
	if contentcorrespondenceshape.Y != contentcorrespondenceshapeOther.Y {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Y"))
	}
	if contentcorrespondenceshape.Width != contentcorrespondenceshapeOther.Width {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Width"))
	}
	if contentcorrespondenceshape.Height != contentcorrespondenceshapeOther.Height {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Height"))
	}
	if contentcorrespondenceshape.IsHidden != contentcorrespondenceshapeOther.IsHidden {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "IsHidden"))
	}
	if contentcorrespondenceshape.IsPresentationOverridden != contentcorrespondenceshapeOther.IsPresentationOverridden {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if contentcorrespondenceshape.Color != contentcorrespondenceshapeOther.Color {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Color"))
	}
	if contentcorrespondenceshape.FillOpacity != contentcorrespondenceshapeOther.FillOpacity {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
	}
	if contentcorrespondenceshape.Stroke != contentcorrespondenceshapeOther.Stroke {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "Stroke"))
	}
	if contentcorrespondenceshape.StrokeWidth != contentcorrespondenceshapeOther.StrokeWidth {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if contentcorrespondenceshape.StrokeOpacity != contentcorrespondenceshapeOther.StrokeOpacity {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if contentcorrespondenceshape.StrokeDashArray != contentcorrespondenceshapeOther.StrokeDashArray {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if contentcorrespondenceshape.RX != contentcorrespondenceshapeOther.RX {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "RX"))
	}
	if contentcorrespondenceshape.FontSize != contentcorrespondenceshapeOther.FontSize {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "FontSize"))
	}
	if contentcorrespondenceshape.FontWeight != contentcorrespondenceshapeOther.FontWeight {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "FontWeight"))
	}
	if contentcorrespondenceshape.FontColor != contentcorrespondenceshapeOther.FontColor {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "FontColor"))
	}
	if contentcorrespondenceshape.IsLayoutDirectionDifferent != contentcorrespondenceshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, contentcorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramcorrespondence *DiagramCorrespondence) GongDiff(stage *Stage, diagramcorrespondenceOther *DiagramCorrespondence) (diffs []string) {
	// insertion point for field diffs
	if diagramcorrespondence.Name != diagramcorrespondenceOther.Name {
		diffs = append(diffs, diagramcorrespondence.GongMarshallField(stage, "Name"))
	}
	if diagramcorrespondence.CaptionOverride != diagramcorrespondenceOther.CaptionOverride {
		diffs = append(diffs, diagramcorrespondence.GongMarshallField(stage, "CaptionOverride"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramcorrespondence, "CaptureConceptSets", diagramcorrespondenceOther.CaptureConceptSets, diagramcorrespondence.CaptureConceptSets); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramcorrespondence.ComputedPrefix != diagramcorrespondenceOther.ComputedPrefix {
		diffs = append(diffs, diagramcorrespondence.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagramcorrespondence.IsExpanded != diagramcorrespondenceOther.IsExpanded {
		diffs = append(diffs, diagramcorrespondence.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongDiff(stage *Stage, diagramcorrespondenceshapeOther *DiagramCorrespondenceShape) (diffs []string) {
	// insertion point for field diffs
	if diagramcorrespondenceshape.Name != diagramcorrespondenceshapeOther.Name {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Name"))
	}
	if diagramcorrespondenceshape.DiagramCorrespondence != diagramcorrespondenceshapeOther.DiagramCorrespondence {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "DiagramCorrespondence"))
	}
	if diagramcorrespondenceshape.X != diagramcorrespondenceshapeOther.X {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "X"))
	}
	if diagramcorrespondenceshape.Y != diagramcorrespondenceshapeOther.Y {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Y"))
	}
	if diagramcorrespondenceshape.Width != diagramcorrespondenceshapeOther.Width {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Width"))
	}
	if diagramcorrespondenceshape.Height != diagramcorrespondenceshapeOther.Height {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Height"))
	}
	if diagramcorrespondenceshape.IsHidden != diagramcorrespondenceshapeOther.IsHidden {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "IsHidden"))
	}
	if diagramcorrespondenceshape.IsPresentationOverridden != diagramcorrespondenceshapeOther.IsPresentationOverridden {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if diagramcorrespondenceshape.Color != diagramcorrespondenceshapeOther.Color {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Color"))
	}
	if diagramcorrespondenceshape.FillOpacity != diagramcorrespondenceshapeOther.FillOpacity {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
	}
	if diagramcorrespondenceshape.Stroke != diagramcorrespondenceshapeOther.Stroke {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "Stroke"))
	}
	if diagramcorrespondenceshape.StrokeWidth != diagramcorrespondenceshapeOther.StrokeWidth {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if diagramcorrespondenceshape.StrokeOpacity != diagramcorrespondenceshapeOther.StrokeOpacity {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if diagramcorrespondenceshape.StrokeDashArray != diagramcorrespondenceshapeOther.StrokeDashArray {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if diagramcorrespondenceshape.RX != diagramcorrespondenceshapeOther.RX {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "RX"))
	}
	if diagramcorrespondenceshape.FontSize != diagramcorrespondenceshapeOther.FontSize {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "FontSize"))
	}
	if diagramcorrespondenceshape.FontWeight != diagramcorrespondenceshapeOther.FontWeight {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "FontWeight"))
	}
	if diagramcorrespondenceshape.FontColor != diagramcorrespondenceshapeOther.FontColor {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "FontColor"))
	}
	if diagramcorrespondenceshape.IsLayoutDirectionDifferent != diagramcorrespondenceshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, diagramcorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagrammmp *DiagramMmp) GongDiff(stage *Stage, diagrammmpOther *DiagramMmp) (diffs []string) {
	// insertion point for field diffs
	if diagrammmp.Name != diagrammmpOther.Name {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "Name"))
	}
	if diagrammmp.Description != diagrammmpOther.Description {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "Description"))
	}
	if diagrammmp.ComputedPrefix != diagrammmpOther.ComputedPrefix {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagrammmp.IsExpanded != diagrammmpOther.IsExpanded {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsExpanded"))
	}
	if diagrammmp.IsChecked != diagrammmpOther.IsChecked {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsChecked"))
	}
	if diagrammmp.IsEditable_ != diagrammmpOther.IsEditable_ {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsEditable_"))
	}
	if diagrammmp.IsShowPrefix != diagrammmpOther.IsShowPrefix {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagrammmp.IsInAutoLayoutMode != diagrammmpOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagrammmp.Width != diagrammmpOther.Width {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "Width"))
	}
	if diagrammmp.Height != diagrammmpOther.Height {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "Height"))
	}
	if diagrammmp.DefaultBoxWidth != diagrammmpOther.DefaultBoxWidth {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagrammmp.DefaultBoxHeigth != diagrammmpOther.DefaultBoxHeigth {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "ContentCorrespondences", diagrammmpOther.ContentCorrespondences, diagrammmp.ContentCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "ContentCorrespondence_Shapes", diagrammmpOther.ContentCorrespondence_Shapes, diagrammmp.ContentCorrespondence_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "DiagramCorrespondences", diagrammmpOther.DiagramCorrespondences, diagrammmp.DiagramCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "DiagramCorrespondence_Shapes", diagrammmpOther.DiagramCorrespondence_Shapes, diagrammmp.DiagramCorrespondence_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureConceptSet_Shapes", diagrammmpOther.CaptureConceptSet_Shapes, diagrammmp.CaptureConceptSet_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureStakeholder_Shapes", diagrammmpOther.CaptureStakeholder_Shapes, diagrammmp.CaptureStakeholder_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureConcern_Shapes", diagrammmpOther.CaptureConcern_Shapes, diagrammmp.CaptureConcern_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureDeliverable_Shapes", diagrammmpOther.CaptureDeliverable_Shapes, diagrammmp.CaptureDeliverable_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureRequirement_Shapes", diagrammmpOther.CaptureRequirement_Shapes, diagrammmp.CaptureRequirement_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureView_Shapes", diagrammmpOther.CaptureView_Shapes, diagrammmp.CaptureView_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureConcept_Shapes", diagrammmpOther.CaptureConcept_Shapes, diagrammmp.CaptureConcept_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureNote_Shapes", diagrammmpOther.CaptureNote_Shapes, diagrammmp.CaptureNote_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "CaptureDiagram_Shapes", diagrammmpOther.CaptureDiagram_Shapes, diagrammmp.CaptureDiagram_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "BookTargetBook_Shapes", diagrammmpOther.BookTargetBook_Shapes, diagrammmp.BookTargetBook_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "BookTargetChapter_Shapes", diagrammmpOther.BookTargetChapter_Shapes, diagrammmp.BookTargetChapter_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "BookTargetParagraph_Shapes", diagrammmpOther.BookTargetParagraph_Shapes, diagrammmp.BookTargetParagraph_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrammmp, "BookTargetImage_Shapes", diagrammmpOther.BookTargetImage_Shapes, diagrammmp.BookTargetImage_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagrammmp.IsCaptureElementsNodeExpanded != diagrammmpOther.IsCaptureElementsNodeExpanded {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsCaptureElementsNodeExpanded"))
	}
	if diagrammmp.IsContentCorrespondencesNodeExpanded != diagrammmpOther.IsContentCorrespondencesNodeExpanded {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsContentCorrespondencesNodeExpanded"))
	}
	if diagrammmp.IsDiagramCorrespondencesNodeExpanded != diagrammmpOther.IsDiagramCorrespondencesNodeExpanded {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsDiagramCorrespondencesNodeExpanded"))
	}
	if diagrammmp.IsBookElementsNodeExpanded != diagrammmpOther.IsBookElementsNodeExpanded {
		diffs = append(diffs, diagrammmp.GongMarshallField(stage, "IsBookElementsNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (library *Library) GongDiff(stage *Stage, libraryOther *Library) (diffs []string) {
	// insertion point for field diffs
	if library.Name != libraryOther.Name {
		diffs = append(diffs, library.GongMarshallField(stage, "Name"))
	}
	if library.Description != libraryOther.Description {
		diffs = append(diffs, library.GongMarshallField(stage, "Description"))
	}
	if library.Language != libraryOther.Language {
		diffs = append(diffs, library.GongMarshallField(stage, "Language"))
	}
	if library.ComputedPrefix != libraryOther.ComputedPrefix {
		diffs = append(diffs, library.GongMarshallField(stage, "ComputedPrefix"))
	}
	if library.IsExpanded != libraryOther.IsExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibraries", libraryOther.SubLibraries, library.SubLibraries); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "CaptureConceptSets", libraryOther.CaptureConceptSets, library.CaptureConceptSets); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ContentCorrespondences", libraryOther.ContentCorrespondences, library.ContentCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramCorrespondences", libraryOther.DiagramCorrespondences, library.DiagramCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Diagrams", libraryOther.Diagrams, library.Diagrams); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsRootLibrary != libraryOther.IsRootLibrary {
		diffs = append(diffs, library.GongMarshallField(stage, "IsRootLibrary"))
	}
	if library.NbPixPerCharacter != libraryOther.NbPixPerCharacter {
		diffs = append(diffs, library.GongMarshallField(stage, "NbPixPerCharacter"))
	}
	if library.LogoSVGFile != libraryOther.LogoSVGFile {
		diffs = append(diffs, library.GongMarshallField(stage, "LogoSVGFile"))
	}
	if library.IsSubLibrariesNodeExpanded != libraryOther.IsSubLibrariesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibrariesWhoseNodeIsExpanded", libraryOther.SubLibrariesWhoseNodeIsExpanded, library.SubLibrariesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsConceptSetsNodeExpanded != libraryOther.IsConceptSetsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsConceptSetsNodeExpanded"))
	}
	if library.IsContentCorrespondencesNodeExpanded != libraryOther.IsContentCorrespondencesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsContentCorrespondencesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ContentCorrespondencesWhoseNodeIsExpanded", libraryOther.ContentCorrespondencesWhoseNodeIsExpanded, library.ContentCorrespondencesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramCorrespondencesNodeExpanded != libraryOther.IsDiagramCorrespondencesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramCorrespondencesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramCorrespondencesWhoseNodeIsExpanded", libraryOther.DiagramCorrespondencesWhoseNodeIsExpanded, library.DiagramCorrespondencesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramsNodeExpanded != libraryOther.IsDiagramsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramsWhoseNodeIsExpanded", libraryOther.DiagramsWhoseNodeIsExpanded, library.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsCaptureToBookNodeExpanded != libraryOther.IsCaptureToBookNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsCaptureToBookNodeExpanded"))
	}
	if library.IsBookToCaptureNodeExpanded != libraryOther.IsBookToCaptureNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsBookToCaptureNodeExpanded"))
	}

	return
}

// Diff is the Stage method that returns the sequence of operations to transform oldSlice into newSlice.
func (stage *Stage) Diff(
	a GongstructIF,
	fieldName string,
	lenOld, lenNew int,
	equal func(i, j int) bool,
	getNewIdentifier func(j int) string,
) (ops string) {
	m, n := lenOld, lenNew

	// 1. Build the LCS (Longest Common Subsequence) Matrix
	// This helps us find the "anchor" elements that shouldn't move.
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if equal(i, j) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				// Take the maximum of previous options
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	// 2. Backtrack to find which indices in oldSlice are part of the LCS
	// We use a map for O(1) lookups.
	keptIndices := make(map[int]bool)
	i, j := m, n
	for i > 0 && j > 0 {
		if equal(i-1, j-1) {
			keptIndices[i-1] = true
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// 3. PHASE 1: Generate Deletions
	// MUST go from High Index -> Low Index to preserve validity of lower indices.
	for k := m - 1; k >= 0; k-- {
		if !keptIndices[k] {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Delete( %s.%s, %d, %d)", a.GongGetReferenceIdentifier(stage), fieldName, a.GongGetReferenceIdentifier(stage), fieldName, k, k+1)
		}
	}

	// 4. PHASE 2: Generate Insertions
	// We simulate the state of the slice after deletions to determine insertion points.
	// The 'current' slice essentially consists of only the kept LCS items.

	// Track kept indices in old slice
	keptOldIndices := make([]int, 0, len(keptIndices))
	for k := range m {
		if keptIndices[k] {
			keptOldIndices = append(keptOldIndices, k)
		}
	}

	lcsIdx := 0
	// Iterate through the NEW slice. If it matches the current LCS head, we keep it.
	// If it doesn't match, it must be inserted here.
	for k := range n {
		if lcsIdx < len(keptOldIndices) && equal(keptOldIndices[lcsIdx], k) {
			lcsIdx++
		} else {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Insert( %s.%s, %d, %s)", a.GongGetIdentifier(stage), fieldName, a.GongGetIdentifier(stage), fieldName, k, getNewIdentifier(k))
		}
	}

	return ops
}

func __gong__copyBranchCheck[T any](mapOrigCopy map[any]any, from *T) (*T, bool) {
	if to, ok := mapOrigCopy[from]; ok {
		return to.(*T), true
	}
	to := new(T)
	mapOrigCopy[from] = to
	return to, false
}

func __gong__reconstructPointer[T comparable](field *T, refMap map[T]T, instanceField T) {
	var zero T
	if instanceField != zero {
		*field = refMap[instanceField]
	}
}

func __gong__reconstructPointerFromInstance[T comparable](field *T, instMap map[T]T) {
	ref := *field
	var zero T
	if ref != zero {
		*field = zero
		if inst, ok := instMap[ref]; ok {
			*field = inst
		}
	}
}

func __gong__reconstructSliceOfPointersFromReferences[T comparable](field *[]T, refMap map[T]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, b := range instanceSlice {
		*field = append(*field, refMap[b])
	}
}

func __gong__reconstructSliceOfPointersFromInstances[T comparable](field *[]T, instMap map[T]T) {
	var res []T
	for _, ref := range *field {
		if inst, ok := instMap[ref]; ok {
			res = append(res, inst)
		}
	}
	*field = res
}

func __gong__diffSliceOfPointers[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	if slices.Equal(oldSlice, newSlice) {
		return ""
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldSlice),
		len(newSlice),
		func(i, j int) bool {
			return oldSlice[i] == newSlice[j]
		},
		func(j int) string {
			return newSlice[j].GongGetIdentifier(stage)
		},
	)
}

func (stage *Stage) __gong__lookupReference(v any) any {
	switch inst := v.(type) { // insertion point for reference lookup
	case *BookTargetBookShape:
		if inst != nil {
			return stage.BookTargetBookShapes_reference[inst]
		}
	case *BookTargetChapterShape:
		if inst != nil {
			return stage.BookTargetChapterShapes_reference[inst]
		}
	case *BookTargetImageShape:
		if inst != nil {
			return stage.BookTargetImageShapes_reference[inst]
		}
	case *BookTargetParagraphShape:
		if inst != nil {
			return stage.BookTargetParagraphShapes_reference[inst]
		}
	case *CaptureConceptSet:
		if inst != nil {
			return stage.CaptureConceptSets_reference[inst]
		}
	case *CaptureConceptSetShape:
		if inst != nil {
			return stage.CaptureConceptSetShapes_reference[inst]
		}
	case *CaptureConceptShape:
		if inst != nil {
			return stage.CaptureConceptShapes_reference[inst]
		}
	case *CaptureConcernShape:
		if inst != nil {
			return stage.CaptureConcernShapes_reference[inst]
		}
	case *CaptureDeliverableShape:
		if inst != nil {
			return stage.CaptureDeliverableShapes_reference[inst]
		}
	case *CaptureDiagramShape:
		if inst != nil {
			return stage.CaptureDiagramShapes_reference[inst]
		}
	case *CaptureNoteShape:
		if inst != nil {
			return stage.CaptureNoteShapes_reference[inst]
		}
	case *CaptureRequirementShape:
		if inst != nil {
			return stage.CaptureRequirementShapes_reference[inst]
		}
	case *CaptureStakeholderShape:
		if inst != nil {
			return stage.CaptureStakeholderShapes_reference[inst]
		}
	case *CaptureViewShape:
		if inst != nil {
			return stage.CaptureViewShapes_reference[inst]
		}
	case *ContentCorrespondence:
		if inst != nil {
			return stage.ContentCorrespondences_reference[inst]
		}
	case *ContentCorrespondenceShape:
		if inst != nil {
			return stage.ContentCorrespondenceShapes_reference[inst]
		}
	case *DiagramCorrespondence:
		if inst != nil {
			return stage.DiagramCorrespondences_reference[inst]
		}
	case *DiagramCorrespondenceShape:
		if inst != nil {
			return stage.DiagramCorrespondenceShapes_reference[inst]
		}
	case *DiagramMmp:
		if inst != nil {
			return stage.DiagramMmps_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *BookTargetBookShape:
		if ref != nil {
			if inst, ok := stage.BookTargetBookShapes_instance[ref]; ok {
				return inst
			}
		}
	case *BookTargetChapterShape:
		if ref != nil {
			if inst, ok := stage.BookTargetChapterShapes_instance[ref]; ok {
				return inst
			}
		}
	case *BookTargetImageShape:
		if ref != nil {
			if inst, ok := stage.BookTargetImageShapes_instance[ref]; ok {
				return inst
			}
		}
	case *BookTargetParagraphShape:
		if ref != nil {
			if inst, ok := stage.BookTargetParagraphShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureConceptSet:
		if ref != nil {
			if inst, ok := stage.CaptureConceptSets_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureConceptSetShape:
		if ref != nil {
			if inst, ok := stage.CaptureConceptSetShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureConceptShape:
		if ref != nil {
			if inst, ok := stage.CaptureConceptShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureConcernShape:
		if ref != nil {
			if inst, ok := stage.CaptureConcernShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureDeliverableShape:
		if ref != nil {
			if inst, ok := stage.CaptureDeliverableShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureDiagramShape:
		if ref != nil {
			if inst, ok := stage.CaptureDiagramShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureNoteShape:
		if ref != nil {
			if inst, ok := stage.CaptureNoteShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureRequirementShape:
		if ref != nil {
			if inst, ok := stage.CaptureRequirementShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureStakeholderShape:
		if ref != nil {
			if inst, ok := stage.CaptureStakeholderShapes_instance[ref]; ok {
				return inst
			}
		}
	case *CaptureViewShape:
		if ref != nil {
			if inst, ok := stage.CaptureViewShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ContentCorrespondence:
		if ref != nil {
			if inst, ok := stage.ContentCorrespondences_instance[ref]; ok {
				return inst
			}
		}
	case *ContentCorrespondenceShape:
		if ref != nil {
			if inst, ok := stage.ContentCorrespondenceShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramCorrespondence:
		if ref != nil {
			if inst, ok := stage.DiagramCorrespondences_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramCorrespondenceShape:
		if ref != nil {
			if inst, ok := stage.DiagramCorrespondenceShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramMmp:
		if ref != nil {
			if inst, ok := stage.DiagramMmps_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	default:
		_ = ref
	}
	return nil
}

func __gong__reconstructInterfaceFromReferences[T any](stage *Stage, field *T, instanceField T) {
	if r := stage.__gong__lookupReference(instanceField); r != nil {
		if typed, ok := r.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructInterfaceFromInstances[T any](stage *Stage, field *T) {
	if inst := stage.__gong__lookupInstance(*field); inst != nil {
		if typed, ok := inst.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructSliceOfInterfacesFromReferences[T any](stage *Stage, field *[]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, elem := range instanceSlice {
		if r := stage.__gong__lookupReference(elem); r != nil {
			if typed, ok := r.(T); ok {
				*field = append(*field, typed)
			}
		}
	}
}

func __gong__reconstructSliceOfInterfacesFromInstances[T any](stage *Stage, field *[]T) {
	var res []T
	for _, ref := range *field {
		if inst := stage.__gong__lookupInstance(ref); inst != nil {
			if typed, ok := inst.(T); ok {
				res = append(res, typed)
			}
		}
	}
	*field = res
}

func __gong__diffSliceOfInterfaces[T any](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	var oldInsts, newInsts []GongstructIF
	for _, e := range oldSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			oldInsts = append(oldInsts, inst)
		}
	}
	for _, e := range newSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			newInsts = append(newInsts, inst)
		}
	}
	if len(oldInsts) == len(newInsts) {
		same := true
		for i := range oldInsts {
			if any(oldInsts[i]) != any(newInsts[i]) {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldInsts),
		len(newInsts),
		func(i, j int) bool {
			return any(oldInsts[i]) == any(newInsts[j])
		},
		func(j int) string {
			return newInsts[j].GongGetIdentifier(stage)
		},
	)
}

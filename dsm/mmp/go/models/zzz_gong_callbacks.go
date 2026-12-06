// generated code - do not edit
package models

// AfterCreateFromFront is the Stage method called after a create from front.
func (stage *Stage) AfterCreateFromFront(instance GongstructIF) {
	if instance != nil {
		instance.GongAfterCreateFromFront(stage)
	}
}

type Gong__MouseEvent struct {
	ShiftKey bool
}

// OnAfterUpdateFromFront is the Stage method called after an update from front.
func (stage *Stage) OnAfterUpdateFromFront(old, new GongstructIF) {
	if old != nil {
		old.GongOnAfterUpdateFromFront(stage, new)
	}
}

// AfterDeleteFromFront is the Stage method called after a delete from front.
func (stage *Stage) AfterDeleteFromFront(staged, front GongstructIF) {
	if staged != nil {
		staged.GongAfterDeleteFromFront(stage, front)
	}
}

// insertion point
func (booktargetbookshape *BookTargetBookShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookTargetBookShapeCreateCallback != nil {
		stage.OnAfterBookTargetBookShapeCreateCallback.OnAfterCreate(stage, booktargetbookshape)
	}
}

func (booktargetbookshape *BookTargetBookShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetBookShapeUpdateCallback != nil {
		var frontBookTargetBookShape *BookTargetBookShape
		if front != nil {
			frontBookTargetBookShape, _ = front.(*BookTargetBookShape)
		}
		stage.OnAfterBookTargetBookShapeUpdateCallback.OnAfterUpdate(stage, booktargetbookshape, frontBookTargetBookShape)
	}
}

func (booktargetbookshape *BookTargetBookShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetBookShapeDeleteCallback != nil {
		var frontBookTargetBookShape *BookTargetBookShape
		if front != nil {
			frontBookTargetBookShape, _ = front.(*BookTargetBookShape)
		}
		stage.OnAfterBookTargetBookShapeDeleteCallback.OnAfterDelete(stage, booktargetbookshape, frontBookTargetBookShape)
	}
}

func (booktargetchaptershape *BookTargetChapterShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookTargetChapterShapeCreateCallback != nil {
		stage.OnAfterBookTargetChapterShapeCreateCallback.OnAfterCreate(stage, booktargetchaptershape)
	}
}

func (booktargetchaptershape *BookTargetChapterShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetChapterShapeUpdateCallback != nil {
		var frontBookTargetChapterShape *BookTargetChapterShape
		if front != nil {
			frontBookTargetChapterShape, _ = front.(*BookTargetChapterShape)
		}
		stage.OnAfterBookTargetChapterShapeUpdateCallback.OnAfterUpdate(stage, booktargetchaptershape, frontBookTargetChapterShape)
	}
}

func (booktargetchaptershape *BookTargetChapterShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetChapterShapeDeleteCallback != nil {
		var frontBookTargetChapterShape *BookTargetChapterShape
		if front != nil {
			frontBookTargetChapterShape, _ = front.(*BookTargetChapterShape)
		}
		stage.OnAfterBookTargetChapterShapeDeleteCallback.OnAfterDelete(stage, booktargetchaptershape, frontBookTargetChapterShape)
	}
}

func (booktargetimageshape *BookTargetImageShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookTargetImageShapeCreateCallback != nil {
		stage.OnAfterBookTargetImageShapeCreateCallback.OnAfterCreate(stage, booktargetimageshape)
	}
}

func (booktargetimageshape *BookTargetImageShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetImageShapeUpdateCallback != nil {
		var frontBookTargetImageShape *BookTargetImageShape
		if front != nil {
			frontBookTargetImageShape, _ = front.(*BookTargetImageShape)
		}
		stage.OnAfterBookTargetImageShapeUpdateCallback.OnAfterUpdate(stage, booktargetimageshape, frontBookTargetImageShape)
	}
}

func (booktargetimageshape *BookTargetImageShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetImageShapeDeleteCallback != nil {
		var frontBookTargetImageShape *BookTargetImageShape
		if front != nil {
			frontBookTargetImageShape, _ = front.(*BookTargetImageShape)
		}
		stage.OnAfterBookTargetImageShapeDeleteCallback.OnAfterDelete(stage, booktargetimageshape, frontBookTargetImageShape)
	}
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookTargetParagraphShapeCreateCallback != nil {
		stage.OnAfterBookTargetParagraphShapeCreateCallback.OnAfterCreate(stage, booktargetparagraphshape)
	}
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetParagraphShapeUpdateCallback != nil {
		var frontBookTargetParagraphShape *BookTargetParagraphShape
		if front != nil {
			frontBookTargetParagraphShape, _ = front.(*BookTargetParagraphShape)
		}
		stage.OnAfterBookTargetParagraphShapeUpdateCallback.OnAfterUpdate(stage, booktargetparagraphshape, frontBookTargetParagraphShape)
	}
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookTargetParagraphShapeDeleteCallback != nil {
		var frontBookTargetParagraphShape *BookTargetParagraphShape
		if front != nil {
			frontBookTargetParagraphShape, _ = front.(*BookTargetParagraphShape)
		}
		stage.OnAfterBookTargetParagraphShapeDeleteCallback.OnAfterDelete(stage, booktargetparagraphshape, frontBookTargetParagraphShape)
	}
}

func (captureconceptset *CaptureConceptSet) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureConceptSetCreateCallback != nil {
		stage.OnAfterCaptureConceptSetCreateCallback.OnAfterCreate(stage, captureconceptset)
	}
}

func (captureconceptset *CaptureConceptSet) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptSetUpdateCallback != nil {
		var frontCaptureConceptSet *CaptureConceptSet
		if front != nil {
			frontCaptureConceptSet, _ = front.(*CaptureConceptSet)
		}
		stage.OnAfterCaptureConceptSetUpdateCallback.OnAfterUpdate(stage, captureconceptset, frontCaptureConceptSet)
	}
}

func (captureconceptset *CaptureConceptSet) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptSetDeleteCallback != nil {
		var frontCaptureConceptSet *CaptureConceptSet
		if front != nil {
			frontCaptureConceptSet, _ = front.(*CaptureConceptSet)
		}
		stage.OnAfterCaptureConceptSetDeleteCallback.OnAfterDelete(stage, captureconceptset, frontCaptureConceptSet)
	}
}

func (captureconceptsetshape *CaptureConceptSetShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureConceptSetShapeCreateCallback != nil {
		stage.OnAfterCaptureConceptSetShapeCreateCallback.OnAfterCreate(stage, captureconceptsetshape)
	}
}

func (captureconceptsetshape *CaptureConceptSetShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptSetShapeUpdateCallback != nil {
		var frontCaptureConceptSetShape *CaptureConceptSetShape
		if front != nil {
			frontCaptureConceptSetShape, _ = front.(*CaptureConceptSetShape)
		}
		stage.OnAfterCaptureConceptSetShapeUpdateCallback.OnAfterUpdate(stage, captureconceptsetshape, frontCaptureConceptSetShape)
	}
}

func (captureconceptsetshape *CaptureConceptSetShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptSetShapeDeleteCallback != nil {
		var frontCaptureConceptSetShape *CaptureConceptSetShape
		if front != nil {
			frontCaptureConceptSetShape, _ = front.(*CaptureConceptSetShape)
		}
		stage.OnAfterCaptureConceptSetShapeDeleteCallback.OnAfterDelete(stage, captureconceptsetshape, frontCaptureConceptSetShape)
	}
}

func (captureconceptshape *CaptureConceptShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureConceptShapeCreateCallback != nil {
		stage.OnAfterCaptureConceptShapeCreateCallback.OnAfterCreate(stage, captureconceptshape)
	}
}

func (captureconceptshape *CaptureConceptShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptShapeUpdateCallback != nil {
		var frontCaptureConceptShape *CaptureConceptShape
		if front != nil {
			frontCaptureConceptShape, _ = front.(*CaptureConceptShape)
		}
		stage.OnAfterCaptureConceptShapeUpdateCallback.OnAfterUpdate(stage, captureconceptshape, frontCaptureConceptShape)
	}
}

func (captureconceptshape *CaptureConceptShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConceptShapeDeleteCallback != nil {
		var frontCaptureConceptShape *CaptureConceptShape
		if front != nil {
			frontCaptureConceptShape, _ = front.(*CaptureConceptShape)
		}
		stage.OnAfterCaptureConceptShapeDeleteCallback.OnAfterDelete(stage, captureconceptshape, frontCaptureConceptShape)
	}
}

func (captureconcernshape *CaptureConcernShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureConcernShapeCreateCallback != nil {
		stage.OnAfterCaptureConcernShapeCreateCallback.OnAfterCreate(stage, captureconcernshape)
	}
}

func (captureconcernshape *CaptureConcernShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConcernShapeUpdateCallback != nil {
		var frontCaptureConcernShape *CaptureConcernShape
		if front != nil {
			frontCaptureConcernShape, _ = front.(*CaptureConcernShape)
		}
		stage.OnAfterCaptureConcernShapeUpdateCallback.OnAfterUpdate(stage, captureconcernshape, frontCaptureConcernShape)
	}
}

func (captureconcernshape *CaptureConcernShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureConcernShapeDeleteCallback != nil {
		var frontCaptureConcernShape *CaptureConcernShape
		if front != nil {
			frontCaptureConcernShape, _ = front.(*CaptureConcernShape)
		}
		stage.OnAfterCaptureConcernShapeDeleteCallback.OnAfterDelete(stage, captureconcernshape, frontCaptureConcernShape)
	}
}

func (capturedeliverableshape *CaptureDeliverableShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureDeliverableShapeCreateCallback != nil {
		stage.OnAfterCaptureDeliverableShapeCreateCallback.OnAfterCreate(stage, capturedeliverableshape)
	}
}

func (capturedeliverableshape *CaptureDeliverableShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureDeliverableShapeUpdateCallback != nil {
		var frontCaptureDeliverableShape *CaptureDeliverableShape
		if front != nil {
			frontCaptureDeliverableShape, _ = front.(*CaptureDeliverableShape)
		}
		stage.OnAfterCaptureDeliverableShapeUpdateCallback.OnAfterUpdate(stage, capturedeliverableshape, frontCaptureDeliverableShape)
	}
}

func (capturedeliverableshape *CaptureDeliverableShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureDeliverableShapeDeleteCallback != nil {
		var frontCaptureDeliverableShape *CaptureDeliverableShape
		if front != nil {
			frontCaptureDeliverableShape, _ = front.(*CaptureDeliverableShape)
		}
		stage.OnAfterCaptureDeliverableShapeDeleteCallback.OnAfterDelete(stage, capturedeliverableshape, frontCaptureDeliverableShape)
	}
}

func (capturediagramshape *CaptureDiagramShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureDiagramShapeCreateCallback != nil {
		stage.OnAfterCaptureDiagramShapeCreateCallback.OnAfterCreate(stage, capturediagramshape)
	}
}

func (capturediagramshape *CaptureDiagramShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureDiagramShapeUpdateCallback != nil {
		var frontCaptureDiagramShape *CaptureDiagramShape
		if front != nil {
			frontCaptureDiagramShape, _ = front.(*CaptureDiagramShape)
		}
		stage.OnAfterCaptureDiagramShapeUpdateCallback.OnAfterUpdate(stage, capturediagramshape, frontCaptureDiagramShape)
	}
}

func (capturediagramshape *CaptureDiagramShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureDiagramShapeDeleteCallback != nil {
		var frontCaptureDiagramShape *CaptureDiagramShape
		if front != nil {
			frontCaptureDiagramShape, _ = front.(*CaptureDiagramShape)
		}
		stage.OnAfterCaptureDiagramShapeDeleteCallback.OnAfterDelete(stage, capturediagramshape, frontCaptureDiagramShape)
	}
}

func (capturenoteshape *CaptureNoteShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureNoteShapeCreateCallback != nil {
		stage.OnAfterCaptureNoteShapeCreateCallback.OnAfterCreate(stage, capturenoteshape)
	}
}

func (capturenoteshape *CaptureNoteShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureNoteShapeUpdateCallback != nil {
		var frontCaptureNoteShape *CaptureNoteShape
		if front != nil {
			frontCaptureNoteShape, _ = front.(*CaptureNoteShape)
		}
		stage.OnAfterCaptureNoteShapeUpdateCallback.OnAfterUpdate(stage, capturenoteshape, frontCaptureNoteShape)
	}
}

func (capturenoteshape *CaptureNoteShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureNoteShapeDeleteCallback != nil {
		var frontCaptureNoteShape *CaptureNoteShape
		if front != nil {
			frontCaptureNoteShape, _ = front.(*CaptureNoteShape)
		}
		stage.OnAfterCaptureNoteShapeDeleteCallback.OnAfterDelete(stage, capturenoteshape, frontCaptureNoteShape)
	}
}

func (capturerequirementshape *CaptureRequirementShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureRequirementShapeCreateCallback != nil {
		stage.OnAfterCaptureRequirementShapeCreateCallback.OnAfterCreate(stage, capturerequirementshape)
	}
}

func (capturerequirementshape *CaptureRequirementShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureRequirementShapeUpdateCallback != nil {
		var frontCaptureRequirementShape *CaptureRequirementShape
		if front != nil {
			frontCaptureRequirementShape, _ = front.(*CaptureRequirementShape)
		}
		stage.OnAfterCaptureRequirementShapeUpdateCallback.OnAfterUpdate(stage, capturerequirementshape, frontCaptureRequirementShape)
	}
}

func (capturerequirementshape *CaptureRequirementShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureRequirementShapeDeleteCallback != nil {
		var frontCaptureRequirementShape *CaptureRequirementShape
		if front != nil {
			frontCaptureRequirementShape, _ = front.(*CaptureRequirementShape)
		}
		stage.OnAfterCaptureRequirementShapeDeleteCallback.OnAfterDelete(stage, capturerequirementshape, frontCaptureRequirementShape)
	}
}

func (capturestakeholdershape *CaptureStakeholderShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureStakeholderShapeCreateCallback != nil {
		stage.OnAfterCaptureStakeholderShapeCreateCallback.OnAfterCreate(stage, capturestakeholdershape)
	}
}

func (capturestakeholdershape *CaptureStakeholderShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureStakeholderShapeUpdateCallback != nil {
		var frontCaptureStakeholderShape *CaptureStakeholderShape
		if front != nil {
			frontCaptureStakeholderShape, _ = front.(*CaptureStakeholderShape)
		}
		stage.OnAfterCaptureStakeholderShapeUpdateCallback.OnAfterUpdate(stage, capturestakeholdershape, frontCaptureStakeholderShape)
	}
}

func (capturestakeholdershape *CaptureStakeholderShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureStakeholderShapeDeleteCallback != nil {
		var frontCaptureStakeholderShape *CaptureStakeholderShape
		if front != nil {
			frontCaptureStakeholderShape, _ = front.(*CaptureStakeholderShape)
		}
		stage.OnAfterCaptureStakeholderShapeDeleteCallback.OnAfterDelete(stage, capturestakeholdershape, frontCaptureStakeholderShape)
	}
}

func (captureviewshape *CaptureViewShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCaptureViewShapeCreateCallback != nil {
		stage.OnAfterCaptureViewShapeCreateCallback.OnAfterCreate(stage, captureviewshape)
	}
}

func (captureviewshape *CaptureViewShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureViewShapeUpdateCallback != nil {
		var frontCaptureViewShape *CaptureViewShape
		if front != nil {
			frontCaptureViewShape, _ = front.(*CaptureViewShape)
		}
		stage.OnAfterCaptureViewShapeUpdateCallback.OnAfterUpdate(stage, captureviewshape, frontCaptureViewShape)
	}
}

func (captureviewshape *CaptureViewShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCaptureViewShapeDeleteCallback != nil {
		var frontCaptureViewShape *CaptureViewShape
		if front != nil {
			frontCaptureViewShape, _ = front.(*CaptureViewShape)
		}
		stage.OnAfterCaptureViewShapeDeleteCallback.OnAfterDelete(stage, captureviewshape, frontCaptureViewShape)
	}
}

func (contentcorrespondence *ContentCorrespondence) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterContentCorrespondenceCreateCallback != nil {
		stage.OnAfterContentCorrespondenceCreateCallback.OnAfterCreate(stage, contentcorrespondence)
	}
}

func (contentcorrespondence *ContentCorrespondence) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterContentCorrespondenceUpdateCallback != nil {
		var frontContentCorrespondence *ContentCorrespondence
		if front != nil {
			frontContentCorrespondence, _ = front.(*ContentCorrespondence)
		}
		stage.OnAfterContentCorrespondenceUpdateCallback.OnAfterUpdate(stage, contentcorrespondence, frontContentCorrespondence)
	}
}

func (contentcorrespondence *ContentCorrespondence) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterContentCorrespondenceDeleteCallback != nil {
		var frontContentCorrespondence *ContentCorrespondence
		if front != nil {
			frontContentCorrespondence, _ = front.(*ContentCorrespondence)
		}
		stage.OnAfterContentCorrespondenceDeleteCallback.OnAfterDelete(stage, contentcorrespondence, frontContentCorrespondence)
	}
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterContentCorrespondenceShapeCreateCallback != nil {
		stage.OnAfterContentCorrespondenceShapeCreateCallback.OnAfterCreate(stage, contentcorrespondenceshape)
	}
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterContentCorrespondenceShapeUpdateCallback != nil {
		var frontContentCorrespondenceShape *ContentCorrespondenceShape
		if front != nil {
			frontContentCorrespondenceShape, _ = front.(*ContentCorrespondenceShape)
		}
		stage.OnAfterContentCorrespondenceShapeUpdateCallback.OnAfterUpdate(stage, contentcorrespondenceshape, frontContentCorrespondenceShape)
	}
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterContentCorrespondenceShapeDeleteCallback != nil {
		var frontContentCorrespondenceShape *ContentCorrespondenceShape
		if front != nil {
			frontContentCorrespondenceShape, _ = front.(*ContentCorrespondenceShape)
		}
		stage.OnAfterContentCorrespondenceShapeDeleteCallback.OnAfterDelete(stage, contentcorrespondenceshape, frontContentCorrespondenceShape)
	}
}

func (diagramcorrespondence *DiagramCorrespondence) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramCorrespondenceCreateCallback != nil {
		stage.OnAfterDiagramCorrespondenceCreateCallback.OnAfterCreate(stage, diagramcorrespondence)
	}
}

func (diagramcorrespondence *DiagramCorrespondence) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramCorrespondenceUpdateCallback != nil {
		var frontDiagramCorrespondence *DiagramCorrespondence
		if front != nil {
			frontDiagramCorrespondence, _ = front.(*DiagramCorrespondence)
		}
		stage.OnAfterDiagramCorrespondenceUpdateCallback.OnAfterUpdate(stage, diagramcorrespondence, frontDiagramCorrespondence)
	}
}

func (diagramcorrespondence *DiagramCorrespondence) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramCorrespondenceDeleteCallback != nil {
		var frontDiagramCorrespondence *DiagramCorrespondence
		if front != nil {
			frontDiagramCorrespondence, _ = front.(*DiagramCorrespondence)
		}
		stage.OnAfterDiagramCorrespondenceDeleteCallback.OnAfterDelete(stage, diagramcorrespondence, frontDiagramCorrespondence)
	}
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramCorrespondenceShapeCreateCallback != nil {
		stage.OnAfterDiagramCorrespondenceShapeCreateCallback.OnAfterCreate(stage, diagramcorrespondenceshape)
	}
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramCorrespondenceShapeUpdateCallback != nil {
		var frontDiagramCorrespondenceShape *DiagramCorrespondenceShape
		if front != nil {
			frontDiagramCorrespondenceShape, _ = front.(*DiagramCorrespondenceShape)
		}
		stage.OnAfterDiagramCorrespondenceShapeUpdateCallback.OnAfterUpdate(stage, diagramcorrespondenceshape, frontDiagramCorrespondenceShape)
	}
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramCorrespondenceShapeDeleteCallback != nil {
		var frontDiagramCorrespondenceShape *DiagramCorrespondenceShape
		if front != nil {
			frontDiagramCorrespondenceShape, _ = front.(*DiagramCorrespondenceShape)
		}
		stage.OnAfterDiagramCorrespondenceShapeDeleteCallback.OnAfterDelete(stage, diagramcorrespondenceshape, frontDiagramCorrespondenceShape)
	}
}

func (diagrammmp *DiagramMmp) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramMmpCreateCallback != nil {
		stage.OnAfterDiagramMmpCreateCallback.OnAfterCreate(stage, diagrammmp)
	}
}

func (diagrammmp *DiagramMmp) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramMmpUpdateCallback != nil {
		var frontDiagramMmp *DiagramMmp
		if front != nil {
			frontDiagramMmp, _ = front.(*DiagramMmp)
		}
		stage.OnAfterDiagramMmpUpdateCallback.OnAfterUpdate(stage, diagrammmp, frontDiagramMmp)
	}
}

func (diagrammmp *DiagramMmp) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramMmpDeleteCallback != nil {
		var frontDiagramMmp *DiagramMmp
		if front != nil {
			frontDiagramMmp, _ = front.(*DiagramMmp)
		}
		stage.OnAfterDiagramMmpDeleteCallback.OnAfterDelete(stage, diagrammmp, frontDiagramMmp)
	}
}

func (library *Library) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterLibraryCreateCallback != nil {
		stage.OnAfterLibraryCreateCallback.OnAfterCreate(stage, library)
	}
}

func (library *Library) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterLibraryUpdateCallback != nil {
		var frontLibrary *Library
		if front != nil {
			frontLibrary, _ = front.(*Library)
		}
		stage.OnAfterLibraryUpdateCallback.OnAfterUpdate(stage, library, frontLibrary)
	}
}

func (library *Library) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterLibraryDeleteCallback != nil {
		var frontLibrary *Library
		if front != nil {
			frontLibrary, _ = front.(*Library)
		}
		stage.OnAfterLibraryDeleteCallback.OnAfterDelete(stage, library, frontLibrary)
	}
}


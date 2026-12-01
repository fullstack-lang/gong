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
func (datacorrespondence *DataCorrespondence) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDataCorrespondenceCreateCallback != nil {
		stage.OnAfterDataCorrespondenceCreateCallback.OnAfterCreate(stage, datacorrespondence)
	}
}

func (datacorrespondence *DataCorrespondence) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDataCorrespondenceUpdateCallback != nil {
		var frontDataCorrespondence *DataCorrespondence
		if front != nil {
			frontDataCorrespondence, _ = front.(*DataCorrespondence)
		}
		stage.OnAfterDataCorrespondenceUpdateCallback.OnAfterUpdate(stage, datacorrespondence, frontDataCorrespondence)
	}
}

func (datacorrespondence *DataCorrespondence) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDataCorrespondenceDeleteCallback != nil {
		var frontDataCorrespondence *DataCorrespondence
		if front != nil {
			frontDataCorrespondence, _ = front.(*DataCorrespondence)
		}
		stage.OnAfterDataCorrespondenceDeleteCallback.OnAfterDelete(stage, datacorrespondence, frontDataCorrespondence)
	}
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDataCorrespondenceShapeCreateCallback != nil {
		stage.OnAfterDataCorrespondenceShapeCreateCallback.OnAfterCreate(stage, datacorrespondenceshape)
	}
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDataCorrespondenceShapeUpdateCallback != nil {
		var frontDataCorrespondenceShape *DataCorrespondenceShape
		if front != nil {
			frontDataCorrespondenceShape, _ = front.(*DataCorrespondenceShape)
		}
		stage.OnAfterDataCorrespondenceShapeUpdateCallback.OnAfterUpdate(stage, datacorrespondenceshape, frontDataCorrespondenceShape)
	}
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDataCorrespondenceShapeDeleteCallback != nil {
		var frontDataCorrespondenceShape *DataCorrespondenceShape
		if front != nil {
			frontDataCorrespondenceShape, _ = front.(*DataCorrespondenceShape)
		}
		stage.OnAfterDataCorrespondenceShapeDeleteCallback.OnAfterDelete(stage, datacorrespondenceshape, frontDataCorrespondenceShape)
	}
}

func (diagramarchi *DiagramArchi) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramArchiCreateCallback != nil {
		stage.OnAfterDiagramArchiCreateCallback.OnAfterCreate(stage, diagramarchi)
	}
}

func (diagramarchi *DiagramArchi) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramArchiUpdateCallback != nil {
		var frontDiagramArchi *DiagramArchi
		if front != nil {
			frontDiagramArchi, _ = front.(*DiagramArchi)
		}
		stage.OnAfterDiagramArchiUpdateCallback.OnAfterUpdate(stage, diagramarchi, frontDiagramArchi)
	}
}

func (diagramarchi *DiagramArchi) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramArchiDeleteCallback != nil {
		var frontDiagramArchi *DiagramArchi
		if front != nil {
			frontDiagramArchi, _ = front.(*DiagramArchi)
		}
		stage.OnAfterDiagramArchiDeleteCallback.OnAfterDelete(stage, diagramarchi, frontDiagramArchi)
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

func (processdatashape *ProcessDataShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterProcessDataShapeCreateCallback != nil {
		stage.OnAfterProcessDataShapeCreateCallback.OnAfterCreate(stage, processdatashape)
	}
}

func (processdatashape *ProcessDataShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessDataShapeUpdateCallback != nil {
		var frontProcessDataShape *ProcessDataShape
		if front != nil {
			frontProcessDataShape, _ = front.(*ProcessDataShape)
		}
		stage.OnAfterProcessDataShapeUpdateCallback.OnAfterUpdate(stage, processdatashape, frontProcessDataShape)
	}
}

func (processdatashape *ProcessDataShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessDataShapeDeleteCallback != nil {
		var frontProcessDataShape *ProcessDataShape
		if front != nil {
			frontProcessDataShape, _ = front.(*ProcessDataShape)
		}
		stage.OnAfterProcessDataShapeDeleteCallback.OnAfterDelete(stage, processdatashape, frontProcessDataShape)
	}
}

func (processparticipantshape *ProcessParticipantShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterProcessParticipantShapeCreateCallback != nil {
		stage.OnAfterProcessParticipantShapeCreateCallback.OnAfterCreate(stage, processparticipantshape)
	}
}

func (processparticipantshape *ProcessParticipantShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessParticipantShapeUpdateCallback != nil {
		var frontProcessParticipantShape *ProcessParticipantShape
		if front != nil {
			frontProcessParticipantShape, _ = front.(*ProcessParticipantShape)
		}
		stage.OnAfterProcessParticipantShapeUpdateCallback.OnAfterUpdate(stage, processparticipantshape, frontProcessParticipantShape)
	}
}

func (processparticipantshape *ProcessParticipantShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessParticipantShapeDeleteCallback != nil {
		var frontProcessParticipantShape *ProcessParticipantShape
		if front != nil {
			frontProcessParticipantShape, _ = front.(*ProcessParticipantShape)
		}
		stage.OnAfterProcessParticipantShapeDeleteCallback.OnAfterDelete(stage, processparticipantshape, frontProcessParticipantShape)
	}
}

func (processresourceshape *ProcessResourceShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterProcessResourceShapeCreateCallback != nil {
		stage.OnAfterProcessResourceShapeCreateCallback.OnAfterCreate(stage, processresourceshape)
	}
}

func (processresourceshape *ProcessResourceShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessResourceShapeUpdateCallback != nil {
		var frontProcessResourceShape *ProcessResourceShape
		if front != nil {
			frontProcessResourceShape, _ = front.(*ProcessResourceShape)
		}
		stage.OnAfterProcessResourceShapeUpdateCallback.OnAfterUpdate(stage, processresourceshape, frontProcessResourceShape)
	}
}

func (processresourceshape *ProcessResourceShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterProcessResourceShapeDeleteCallback != nil {
		var frontProcessResourceShape *ProcessResourceShape
		if front != nil {
			frontProcessResourceShape, _ = front.(*ProcessResourceShape)
		}
		stage.OnAfterProcessResourceShapeDeleteCallback.OnAfterDelete(stage, processresourceshape, frontProcessResourceShape)
	}
}

func (resourceallocation *ResourceAllocation) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterResourceAllocationCreateCallback != nil {
		stage.OnAfterResourceAllocationCreateCallback.OnAfterCreate(stage, resourceallocation)
	}
}

func (resourceallocation *ResourceAllocation) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterResourceAllocationUpdateCallback != nil {
		var frontResourceAllocation *ResourceAllocation
		if front != nil {
			frontResourceAllocation, _ = front.(*ResourceAllocation)
		}
		stage.OnAfterResourceAllocationUpdateCallback.OnAfterUpdate(stage, resourceallocation, frontResourceAllocation)
	}
}

func (resourceallocation *ResourceAllocation) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterResourceAllocationDeleteCallback != nil {
		var frontResourceAllocation *ResourceAllocation
		if front != nil {
			frontResourceAllocation, _ = front.(*ResourceAllocation)
		}
		stage.OnAfterResourceAllocationDeleteCallback.OnAfterDelete(stage, resourceallocation, frontResourceAllocation)
	}
}

func (resourceallocationshape *ResourceAllocationShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterResourceAllocationShapeCreateCallback != nil {
		stage.OnAfterResourceAllocationShapeCreateCallback.OnAfterCreate(stage, resourceallocationshape)
	}
}

func (resourceallocationshape *ResourceAllocationShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterResourceAllocationShapeUpdateCallback != nil {
		var frontResourceAllocationShape *ResourceAllocationShape
		if front != nil {
			frontResourceAllocationShape, _ = front.(*ResourceAllocationShape)
		}
		stage.OnAfterResourceAllocationShapeUpdateCallback.OnAfterUpdate(stage, resourceallocationshape, frontResourceAllocationShape)
	}
}

func (resourceallocationshape *ResourceAllocationShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterResourceAllocationShapeDeleteCallback != nil {
		var frontResourceAllocationShape *ResourceAllocationShape
		if front != nil {
			frontResourceAllocationShape, _ = front.(*ResourceAllocationShape)
		}
		stage.OnAfterResourceAllocationShapeDeleteCallback.OnAfterDelete(stage, resourceallocationshape, frontResourceAllocationShape)
	}
}

func (structuredatashape *StructureDataShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterStructureDataShapeCreateCallback != nil {
		stage.OnAfterStructureDataShapeCreateCallback.OnAfterCreate(stage, structuredatashape)
	}
}

func (structuredatashape *StructureDataShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructureDataShapeUpdateCallback != nil {
		var frontStructureDataShape *StructureDataShape
		if front != nil {
			frontStructureDataShape, _ = front.(*StructureDataShape)
		}
		stage.OnAfterStructureDataShapeUpdateCallback.OnAfterUpdate(stage, structuredatashape, frontStructureDataShape)
	}
}

func (structuredatashape *StructureDataShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructureDataShapeDeleteCallback != nil {
		var frontStructureDataShape *StructureDataShape
		if front != nil {
			frontStructureDataShape, _ = front.(*StructureDataShape)
		}
		stage.OnAfterStructureDataShapeDeleteCallback.OnAfterDelete(stage, structuredatashape, frontStructureDataShape)
	}
}

func (structurepartshape *StructurePartShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterStructurePartShapeCreateCallback != nil {
		stage.OnAfterStructurePartShapeCreateCallback.OnAfterCreate(stage, structurepartshape)
	}
}

func (structurepartshape *StructurePartShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructurePartShapeUpdateCallback != nil {
		var frontStructurePartShape *StructurePartShape
		if front != nil {
			frontStructurePartShape, _ = front.(*StructurePartShape)
		}
		stage.OnAfterStructurePartShapeUpdateCallback.OnAfterUpdate(stage, structurepartshape, frontStructurePartShape)
	}
}

func (structurepartshape *StructurePartShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructurePartShapeDeleteCallback != nil {
		var frontStructurePartShape *StructurePartShape
		if front != nil {
			frontStructurePartShape, _ = front.(*StructurePartShape)
		}
		stage.OnAfterStructurePartShapeDeleteCallback.OnAfterDelete(stage, structurepartshape, frontStructurePartShape)
	}
}

func (structuresystemshape *StructureSystemShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterStructureSystemShapeCreateCallback != nil {
		stage.OnAfterStructureSystemShapeCreateCallback.OnAfterCreate(stage, structuresystemshape)
	}
}

func (structuresystemshape *StructureSystemShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructureSystemShapeUpdateCallback != nil {
		var frontStructureSystemShape *StructureSystemShape
		if front != nil {
			frontStructureSystemShape, _ = front.(*StructureSystemShape)
		}
		stage.OnAfterStructureSystemShapeUpdateCallback.OnAfterUpdate(stage, structuresystemshape, frontStructureSystemShape)
	}
}

func (structuresystemshape *StructureSystemShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterStructureSystemShapeDeleteCallback != nil {
		var frontStructureSystemShape *StructureSystemShape
		if front != nil {
			frontStructureSystemShape, _ = front.(*StructureSystemShape)
		}
		stage.OnAfterStructureSystemShapeDeleteCallback.OnAfterDelete(stage, structuresystemshape, frontStructureSystemShape)
	}
}


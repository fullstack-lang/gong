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

func (diagramprocstruct *DiagramProcstruct) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramProcstructCreateCallback != nil {
		stage.OnAfterDiagramProcstructCreateCallback.OnAfterCreate(stage, diagramprocstruct)
	}
}

func (diagramprocstruct *DiagramProcstruct) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramProcstructUpdateCallback != nil {
		var frontDiagramProcstruct *DiagramProcstruct
		if front != nil {
			frontDiagramProcstruct, _ = front.(*DiagramProcstruct)
		}
		stage.OnAfterDiagramProcstructUpdateCallback.OnAfterUpdate(stage, diagramprocstruct, frontDiagramProcstruct)
	}
}

func (diagramprocstruct *DiagramProcstruct) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramProcstructDeleteCallback != nil {
		var frontDiagramProcstruct *DiagramProcstruct
		if front != nil {
			frontDiagramProcstruct, _ = front.(*DiagramProcstruct)
		}
		stage.OnAfterDiagramProcstructDeleteCallback.OnAfterDelete(stage, diagramprocstruct, frontDiagramProcstruct)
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


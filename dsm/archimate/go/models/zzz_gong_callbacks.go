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
func (archimateelement *ArchimateElement) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterArchimateElementCreateCallback != nil {
		stage.OnAfterArchimateElementCreateCallback.OnAfterCreate(stage, archimateelement)
	}
}

func (archimateelement *ArchimateElement) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterArchimateElementUpdateCallback != nil {
		var frontArchimateElement *ArchimateElement
		if front != nil {
			frontArchimateElement, _ = front.(*ArchimateElement)
		}
		stage.OnAfterArchimateElementUpdateCallback.OnAfterUpdate(stage, archimateelement, frontArchimateElement)
	}
}

func (archimateelement *ArchimateElement) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterArchimateElementDeleteCallback != nil {
		var frontArchimateElement *ArchimateElement
		if front != nil {
			frontArchimateElement, _ = front.(*ArchimateElement)
		}
		stage.OnAfterArchimateElementDeleteCallback.OnAfterDelete(stage, archimateelement, frontArchimateElement)
	}
}

func (connectionshape *ConnectionShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterConnectionShapeCreateCallback != nil {
		stage.OnAfterConnectionShapeCreateCallback.OnAfterCreate(stage, connectionshape)
	}
}

func (connectionshape *ConnectionShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterConnectionShapeUpdateCallback != nil {
		var frontConnectionShape *ConnectionShape
		if front != nil {
			frontConnectionShape, _ = front.(*ConnectionShape)
		}
		stage.OnAfterConnectionShapeUpdateCallback.OnAfterUpdate(stage, connectionshape, frontConnectionShape)
	}
}

func (connectionshape *ConnectionShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterConnectionShapeDeleteCallback != nil {
		var frontConnectionShape *ConnectionShape
		if front != nil {
			frontConnectionShape, _ = front.(*ConnectionShape)
		}
		stage.OnAfterConnectionShapeDeleteCallback.OnAfterDelete(stage, connectionshape, frontConnectionShape)
	}
}

func (controlpointshape *ControlPointShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterControlPointShapeCreateCallback != nil {
		stage.OnAfterControlPointShapeCreateCallback.OnAfterCreate(stage, controlpointshape)
	}
}

func (controlpointshape *ControlPointShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterControlPointShapeUpdateCallback != nil {
		var frontControlPointShape *ControlPointShape
		if front != nil {
			frontControlPointShape, _ = front.(*ControlPointShape)
		}
		stage.OnAfterControlPointShapeUpdateCallback.OnAfterUpdate(stage, controlpointshape, frontControlPointShape)
	}
}

func (controlpointshape *ControlPointShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterControlPointShapeDeleteCallback != nil {
		var frontControlPointShape *ControlPointShape
		if front != nil {
			frontControlPointShape, _ = front.(*ControlPointShape)
		}
		stage.OnAfterControlPointShapeDeleteCallback.OnAfterDelete(stage, controlpointshape, frontControlPointShape)
	}
}

func (diagram *Diagram) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramCreateCallback != nil {
		stage.OnAfterDiagramCreateCallback.OnAfterCreate(stage, diagram)
	}
}

func (diagram *Diagram) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramUpdateCallback != nil {
		var frontDiagram *Diagram
		if front != nil {
			frontDiagram, _ = front.(*Diagram)
		}
		stage.OnAfterDiagramUpdateCallback.OnAfterUpdate(stage, diagram, frontDiagram)
	}
}

func (diagram *Diagram) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramDeleteCallback != nil {
		var frontDiagram *Diagram
		if front != nil {
			frontDiagram, _ = front.(*Diagram)
		}
		stage.OnAfterDiagramDeleteCallback.OnAfterDelete(stage, diagram, frontDiagram)
	}
}

func (diagramgroupshape *DiagramGroupShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramGroupShapeCreateCallback != nil {
		stage.OnAfterDiagramGroupShapeCreateCallback.OnAfterCreate(stage, diagramgroupshape)
	}
}

func (diagramgroupshape *DiagramGroupShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramGroupShapeUpdateCallback != nil {
		var frontDiagramGroupShape *DiagramGroupShape
		if front != nil {
			frontDiagramGroupShape, _ = front.(*DiagramGroupShape)
		}
		stage.OnAfterDiagramGroupShapeUpdateCallback.OnAfterUpdate(stage, diagramgroupshape, frontDiagramGroupShape)
	}
}

func (diagramgroupshape *DiagramGroupShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramGroupShapeDeleteCallback != nil {
		var frontDiagramGroupShape *DiagramGroupShape
		if front != nil {
			frontDiagramGroupShape, _ = front.(*DiagramGroupShape)
		}
		stage.OnAfterDiagramGroupShapeDeleteCallback.OnAfterDelete(stage, diagramgroupshape, frontDiagramGroupShape)
	}
}

func (diagramnoteshape *DiagramNoteShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramNoteShapeCreateCallback != nil {
		stage.OnAfterDiagramNoteShapeCreateCallback.OnAfterCreate(stage, diagramnoteshape)
	}
}

func (diagramnoteshape *DiagramNoteShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramNoteShapeUpdateCallback != nil {
		var frontDiagramNoteShape *DiagramNoteShape
		if front != nil {
			frontDiagramNoteShape, _ = front.(*DiagramNoteShape)
		}
		stage.OnAfterDiagramNoteShapeUpdateCallback.OnAfterUpdate(stage, diagramnoteshape, frontDiagramNoteShape)
	}
}

func (diagramnoteshape *DiagramNoteShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramNoteShapeDeleteCallback != nil {
		var frontDiagramNoteShape *DiagramNoteShape
		if front != nil {
			frontDiagramNoteShape, _ = front.(*DiagramNoteShape)
		}
		stage.OnAfterDiagramNoteShapeDeleteCallback.OnAfterDelete(stage, diagramnoteshape, frontDiagramNoteShape)
	}
}

func (elementshape *ElementShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterElementShapeCreateCallback != nil {
		stage.OnAfterElementShapeCreateCallback.OnAfterCreate(stage, elementshape)
	}
}

func (elementshape *ElementShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterElementShapeUpdateCallback != nil {
		var frontElementShape *ElementShape
		if front != nil {
			frontElementShape, _ = front.(*ElementShape)
		}
		stage.OnAfterElementShapeUpdateCallback.OnAfterUpdate(stage, elementshape, frontElementShape)
	}
}

func (elementshape *ElementShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterElementShapeDeleteCallback != nil {
		var frontElementShape *ElementShape
		if front != nil {
			frontElementShape, _ = front.(*ElementShape)
		}
		stage.OnAfterElementShapeDeleteCallback.OnAfterDelete(stage, elementshape, frontElementShape)
	}
}

func (folder *Folder) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterFolderCreateCallback != nil {
		stage.OnAfterFolderCreateCallback.OnAfterCreate(stage, folder)
	}
}

func (folder *Folder) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterFolderUpdateCallback != nil {
		var frontFolder *Folder
		if front != nil {
			frontFolder, _ = front.(*Folder)
		}
		stage.OnAfterFolderUpdateCallback.OnAfterUpdate(stage, folder, frontFolder)
	}
}

func (folder *Folder) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterFolderDeleteCallback != nil {
		var frontFolder *Folder
		if front != nil {
			frontFolder, _ = front.(*Folder)
		}
		stage.OnAfterFolderDeleteCallback.OnAfterDelete(stage, folder, frontFolder)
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

func (property *Property) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterPropertyCreateCallback != nil {
		stage.OnAfterPropertyCreateCallback.OnAfterCreate(stage, property)
	}
}

func (property *Property) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterPropertyUpdateCallback != nil {
		var frontProperty *Property
		if front != nil {
			frontProperty, _ = front.(*Property)
		}
		stage.OnAfterPropertyUpdateCallback.OnAfterUpdate(stage, property, frontProperty)
	}
}

func (property *Property) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterPropertyDeleteCallback != nil {
		var frontProperty *Property
		if front != nil {
			frontProperty, _ = front.(*Property)
		}
		stage.OnAfterPropertyDeleteCallback.OnAfterDelete(stage, property, frontProperty)
	}
}

func (relationship *Relationship) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterRelationshipCreateCallback != nil {
		stage.OnAfterRelationshipCreateCallback.OnAfterCreate(stage, relationship)
	}
}

func (relationship *Relationship) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterRelationshipUpdateCallback != nil {
		var frontRelationship *Relationship
		if front != nil {
			frontRelationship, _ = front.(*Relationship)
		}
		stage.OnAfterRelationshipUpdateCallback.OnAfterUpdate(stage, relationship, frontRelationship)
	}
}

func (relationship *Relationship) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterRelationshipDeleteCallback != nil {
		var frontRelationship *Relationship
		if front != nil {
			frontRelationship, _ = front.(*Relationship)
		}
		stage.OnAfterRelationshipDeleteCallback.OnAfterDelete(stage, relationship, frontRelationship)
	}
}


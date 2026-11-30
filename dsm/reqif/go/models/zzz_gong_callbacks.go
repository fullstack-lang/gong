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
func (attributedefinition *AttributeDefinition) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterAttributeDefinitionCreateCallback != nil {
		stage.OnAfterAttributeDefinitionCreateCallback.OnAfterCreate(stage, attributedefinition)
	}
}

func (attributedefinition *AttributeDefinition) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterAttributeDefinitionUpdateCallback != nil {
		var frontAttributeDefinition *AttributeDefinition
		if front != nil {
			frontAttributeDefinition, _ = front.(*AttributeDefinition)
		}
		stage.OnAfterAttributeDefinitionUpdateCallback.OnAfterUpdate(stage, attributedefinition, frontAttributeDefinition)
	}
}

func (attributedefinition *AttributeDefinition) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterAttributeDefinitionDeleteCallback != nil {
		var frontAttributeDefinition *AttributeDefinition
		if front != nil {
			frontAttributeDefinition, _ = front.(*AttributeDefinition)
		}
		stage.OnAfterAttributeDefinitionDeleteCallback.OnAfterDelete(stage, attributedefinition, frontAttributeDefinition)
	}
}

func (attributevalue *AttributeValue) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterAttributeValueCreateCallback != nil {
		stage.OnAfterAttributeValueCreateCallback.OnAfterCreate(stage, attributevalue)
	}
}

func (attributevalue *AttributeValue) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterAttributeValueUpdateCallback != nil {
		var frontAttributeValue *AttributeValue
		if front != nil {
			frontAttributeValue, _ = front.(*AttributeValue)
		}
		stage.OnAfterAttributeValueUpdateCallback.OnAfterUpdate(stage, attributevalue, frontAttributeValue)
	}
}

func (attributevalue *AttributeValue) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterAttributeValueDeleteCallback != nil {
		var frontAttributeValue *AttributeValue
		if front != nil {
			frontAttributeValue, _ = front.(*AttributeValue)
		}
		stage.OnAfterAttributeValueDeleteCallback.OnAfterDelete(stage, attributevalue, frontAttributeValue)
	}
}

func (datatypedefinition *DatatypeDefinition) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDatatypeDefinitionCreateCallback != nil {
		stage.OnAfterDatatypeDefinitionCreateCallback.OnAfterCreate(stage, datatypedefinition)
	}
}

func (datatypedefinition *DatatypeDefinition) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDatatypeDefinitionUpdateCallback != nil {
		var frontDatatypeDefinition *DatatypeDefinition
		if front != nil {
			frontDatatypeDefinition, _ = front.(*DatatypeDefinition)
		}
		stage.OnAfterDatatypeDefinitionUpdateCallback.OnAfterUpdate(stage, datatypedefinition, frontDatatypeDefinition)
	}
}

func (datatypedefinition *DatatypeDefinition) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDatatypeDefinitionDeleteCallback != nil {
		var frontDatatypeDefinition *DatatypeDefinition
		if front != nil {
			frontDatatypeDefinition, _ = front.(*DatatypeDefinition)
		}
		stage.OnAfterDatatypeDefinitionDeleteCallback.OnAfterDelete(stage, datatypedefinition, frontDatatypeDefinition)
	}
}

func (diagramreqif *DiagramReqIF) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramReqIFCreateCallback != nil {
		stage.OnAfterDiagramReqIFCreateCallback.OnAfterCreate(stage, diagramreqif)
	}
}

func (diagramreqif *DiagramReqIF) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramReqIFUpdateCallback != nil {
		var frontDiagramReqIF *DiagramReqIF
		if front != nil {
			frontDiagramReqIF, _ = front.(*DiagramReqIF)
		}
		stage.OnAfterDiagramReqIFUpdateCallback.OnAfterUpdate(stage, diagramreqif, frontDiagramReqIF)
	}
}

func (diagramreqif *DiagramReqIF) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramReqIFDeleteCallback != nil {
		var frontDiagramReqIF *DiagramReqIF
		if front != nil {
			frontDiagramReqIF, _ = front.(*DiagramReqIF)
		}
		stage.OnAfterDiagramReqIFDeleteCallback.OnAfterDelete(stage, diagramreqif, frontDiagramReqIF)
	}
}

func (enumvalue *EnumValue) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterEnumValueCreateCallback != nil {
		stage.OnAfterEnumValueCreateCallback.OnAfterCreate(stage, enumvalue)
	}
}

func (enumvalue *EnumValue) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterEnumValueUpdateCallback != nil {
		var frontEnumValue *EnumValue
		if front != nil {
			frontEnumValue, _ = front.(*EnumValue)
		}
		stage.OnAfterEnumValueUpdateCallback.OnAfterUpdate(stage, enumvalue, frontEnumValue)
	}
}

func (enumvalue *EnumValue) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterEnumValueDeleteCallback != nil {
		var frontEnumValue *EnumValue
		if front != nil {
			frontEnumValue, _ = front.(*EnumValue)
		}
		stage.OnAfterEnumValueDeleteCallback.OnAfterDelete(stage, enumvalue, frontEnumValue)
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

func (spechierarchy *SpecHierarchy) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecHierarchyCreateCallback != nil {
		stage.OnAfterSpecHierarchyCreateCallback.OnAfterCreate(stage, spechierarchy)
	}
}

func (spechierarchy *SpecHierarchy) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecHierarchyUpdateCallback != nil {
		var frontSpecHierarchy *SpecHierarchy
		if front != nil {
			frontSpecHierarchy, _ = front.(*SpecHierarchy)
		}
		stage.OnAfterSpecHierarchyUpdateCallback.OnAfterUpdate(stage, spechierarchy, frontSpecHierarchy)
	}
}

func (spechierarchy *SpecHierarchy) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecHierarchyDeleteCallback != nil {
		var frontSpecHierarchy *SpecHierarchy
		if front != nil {
			frontSpecHierarchy, _ = front.(*SpecHierarchy)
		}
		stage.OnAfterSpecHierarchyDeleteCallback.OnAfterDelete(stage, spechierarchy, frontSpecHierarchy)
	}
}

func (specobject *SpecObject) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecObjectCreateCallback != nil {
		stage.OnAfterSpecObjectCreateCallback.OnAfterCreate(stage, specobject)
	}
}

func (specobject *SpecObject) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectUpdateCallback != nil {
		var frontSpecObject *SpecObject
		if front != nil {
			frontSpecObject, _ = front.(*SpecObject)
		}
		stage.OnAfterSpecObjectUpdateCallback.OnAfterUpdate(stage, specobject, frontSpecObject)
	}
}

func (specobject *SpecObject) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectDeleteCallback != nil {
		var frontSpecObject *SpecObject
		if front != nil {
			frontSpecObject, _ = front.(*SpecObject)
		}
		stage.OnAfterSpecObjectDeleteCallback.OnAfterDelete(stage, specobject, frontSpecObject)
	}
}

func (specobjectshape *SpecObjectShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecObjectShapeCreateCallback != nil {
		stage.OnAfterSpecObjectShapeCreateCallback.OnAfterCreate(stage, specobjectshape)
	}
}

func (specobjectshape *SpecObjectShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectShapeUpdateCallback != nil {
		var frontSpecObjectShape *SpecObjectShape
		if front != nil {
			frontSpecObjectShape, _ = front.(*SpecObjectShape)
		}
		stage.OnAfterSpecObjectShapeUpdateCallback.OnAfterUpdate(stage, specobjectshape, frontSpecObjectShape)
	}
}

func (specobjectshape *SpecObjectShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectShapeDeleteCallback != nil {
		var frontSpecObjectShape *SpecObjectShape
		if front != nil {
			frontSpecObjectShape, _ = front.(*SpecObjectShape)
		}
		stage.OnAfterSpecObjectShapeDeleteCallback.OnAfterDelete(stage, specobjectshape, frontSpecObjectShape)
	}
}

func (specobjecttype *SpecObjectType) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecObjectTypeCreateCallback != nil {
		stage.OnAfterSpecObjectTypeCreateCallback.OnAfterCreate(stage, specobjecttype)
	}
}

func (specobjecttype *SpecObjectType) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectTypeUpdateCallback != nil {
		var frontSpecObjectType *SpecObjectType
		if front != nil {
			frontSpecObjectType, _ = front.(*SpecObjectType)
		}
		stage.OnAfterSpecObjectTypeUpdateCallback.OnAfterUpdate(stage, specobjecttype, frontSpecObjectType)
	}
}

func (specobjecttype *SpecObjectType) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecObjectTypeDeleteCallback != nil {
		var frontSpecObjectType *SpecObjectType
		if front != nil {
			frontSpecObjectType, _ = front.(*SpecObjectType)
		}
		stage.OnAfterSpecObjectTypeDeleteCallback.OnAfterDelete(stage, specobjecttype, frontSpecObjectType)
	}
}

func (specrelation *SpecRelation) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecRelationCreateCallback != nil {
		stage.OnAfterSpecRelationCreateCallback.OnAfterCreate(stage, specrelation)
	}
}

func (specrelation *SpecRelation) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationUpdateCallback != nil {
		var frontSpecRelation *SpecRelation
		if front != nil {
			frontSpecRelation, _ = front.(*SpecRelation)
		}
		stage.OnAfterSpecRelationUpdateCallback.OnAfterUpdate(stage, specrelation, frontSpecRelation)
	}
}

func (specrelation *SpecRelation) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationDeleteCallback != nil {
		var frontSpecRelation *SpecRelation
		if front != nil {
			frontSpecRelation, _ = front.(*SpecRelation)
		}
		stage.OnAfterSpecRelationDeleteCallback.OnAfterDelete(stage, specrelation, frontSpecRelation)
	}
}

func (specrelationshape *SpecRelationShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecRelationShapeCreateCallback != nil {
		stage.OnAfterSpecRelationShapeCreateCallback.OnAfterCreate(stage, specrelationshape)
	}
}

func (specrelationshape *SpecRelationShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationShapeUpdateCallback != nil {
		var frontSpecRelationShape *SpecRelationShape
		if front != nil {
			frontSpecRelationShape, _ = front.(*SpecRelationShape)
		}
		stage.OnAfterSpecRelationShapeUpdateCallback.OnAfterUpdate(stage, specrelationshape, frontSpecRelationShape)
	}
}

func (specrelationshape *SpecRelationShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationShapeDeleteCallback != nil {
		var frontSpecRelationShape *SpecRelationShape
		if front != nil {
			frontSpecRelationShape, _ = front.(*SpecRelationShape)
		}
		stage.OnAfterSpecRelationShapeDeleteCallback.OnAfterDelete(stage, specrelationshape, frontSpecRelationShape)
	}
}

func (specrelationtype *SpecRelationType) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecRelationTypeCreateCallback != nil {
		stage.OnAfterSpecRelationTypeCreateCallback.OnAfterCreate(stage, specrelationtype)
	}
}

func (specrelationtype *SpecRelationType) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationTypeUpdateCallback != nil {
		var frontSpecRelationType *SpecRelationType
		if front != nil {
			frontSpecRelationType, _ = front.(*SpecRelationType)
		}
		stage.OnAfterSpecRelationTypeUpdateCallback.OnAfterUpdate(stage, specrelationtype, frontSpecRelationType)
	}
}

func (specrelationtype *SpecRelationType) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecRelationTypeDeleteCallback != nil {
		var frontSpecRelationType *SpecRelationType
		if front != nil {
			frontSpecRelationType, _ = front.(*SpecRelationType)
		}
		stage.OnAfterSpecRelationTypeDeleteCallback.OnAfterDelete(stage, specrelationtype, frontSpecRelationType)
	}
}

func (specification *Specification) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecificationCreateCallback != nil {
		stage.OnAfterSpecificationCreateCallback.OnAfterCreate(stage, specification)
	}
}

func (specification *Specification) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecificationUpdateCallback != nil {
		var frontSpecification *Specification
		if front != nil {
			frontSpecification, _ = front.(*Specification)
		}
		stage.OnAfterSpecificationUpdateCallback.OnAfterUpdate(stage, specification, frontSpecification)
	}
}

func (specification *Specification) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecificationDeleteCallback != nil {
		var frontSpecification *Specification
		if front != nil {
			frontSpecification, _ = front.(*Specification)
		}
		stage.OnAfterSpecificationDeleteCallback.OnAfterDelete(stage, specification, frontSpecification)
	}
}

func (specificationtype *SpecificationType) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSpecificationTypeCreateCallback != nil {
		stage.OnAfterSpecificationTypeCreateCallback.OnAfterCreate(stage, specificationtype)
	}
}

func (specificationtype *SpecificationType) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecificationTypeUpdateCallback != nil {
		var frontSpecificationType *SpecificationType
		if front != nil {
			frontSpecificationType, _ = front.(*SpecificationType)
		}
		stage.OnAfterSpecificationTypeUpdateCallback.OnAfterUpdate(stage, specificationtype, frontSpecificationType)
	}
}

func (specificationtype *SpecificationType) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSpecificationTypeDeleteCallback != nil {
		var frontSpecificationType *SpecificationType
		if front != nil {
			frontSpecificationType, _ = front.(*SpecificationType)
		}
		stage.OnAfterSpecificationTypeDeleteCallback.OnAfterDelete(stage, specificationtype, frontSpecificationType)
	}
}


// generated code - do not edit
package models

// insertion point
func (inst *AttributeDefinition) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "SpecObjectType":
		switch reverseField.Fieldname {
		case "SpecAttributes":
			if _specobjecttype, ok := stage.SpecObjectType_SpecAttributes_reverseMap[inst]; ok {
				res = _specobjecttype.Name
			}
		}
	case "SpecRelationType":
		switch reverseField.Fieldname {
		case "SpecAttributes":
			if _specrelationtype, ok := stage.SpecRelationType_SpecAttributes_reverseMap[inst]; ok {
				res = _specrelationtype.Name
			}
		}
	case "SpecificationType":
		switch reverseField.Fieldname {
		case "SpecAttributes":
			if _specificationtype, ok := stage.SpecificationType_SpecAttributes_reverseMap[inst]; ok {
				res = _specificationtype.Name
			}
		}
	}
	return
}

func (inst *AttributeValue) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "SpecObject":
		switch reverseField.Fieldname {
		case "Values":
			if _specobject, ok := stage.SpecObject_Values_reverseMap[inst]; ok {
				res = _specobject.Name
			}
		}
	case "SpecRelation":
		switch reverseField.Fieldname {
		case "Values":
			if _specrelation, ok := stage.SpecRelation_Values_reverseMap[inst]; ok {
				res = _specrelation.Name
			}
		}
	case "Specification":
		switch reverseField.Fieldname {
		case "Values":
			if _specification, ok := stage.Specification_Values_reverseMap[inst]; ok {
				res = _specification.Name
			}
		}
	}
	return
}

func (inst *DatatypeDefinition) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "DatatypeDefinitions":
			if _library, ok := stage.Library_DatatypeDefinitions_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "DatatypesWhoseNodeIsExpanded":
			if _library, ok := stage.Library_DatatypesWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *DiagramReqIF) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "Diagrams":
			if _library, ok := stage.Library_Diagrams_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "DiagramsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *EnumValue) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "AttributeValue":
		switch reverseField.Fieldname {
		case "EnumValues":
			if _attributevalue, ok := stage.AttributeValue_EnumValues_reverseMap[inst]; ok {
				res = _attributevalue.Name
			}
		}
	case "DatatypeDefinition":
		switch reverseField.Fieldname {
		case "SpecifiedValues":
			if _datatypedefinition, ok := stage.DatatypeDefinition_SpecifiedValues_reverseMap[inst]; ok {
				res = _datatypedefinition.Name
			}
		}
	}
	return
}

func (inst *Library) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "SubLibraries":
			if _library, ok := stage.Library_SubLibraries_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SubLibrariesWhoseNodeIsExpanded":
			if _library, ok := stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *SpecHierarchy) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "SpecHierarchy":
		switch reverseField.Fieldname {
		case "Children":
			if _spechierarchy, ok := stage.SpecHierarchy_Children_reverseMap[inst]; ok {
				res = _spechierarchy.Name
			}
		case "ChildrenWhoseNodeIsExpanded":
			if _spechierarchy, ok := stage.SpecHierarchy_ChildrenWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _spechierarchy.Name
			}
		}
	case "Specification":
		switch reverseField.Fieldname {
		case "Children":
			if _specification, ok := stage.Specification_Children_reverseMap[inst]; ok {
				res = _specification.Name
			}
		case "ChildrenWhoseNodeIsExpanded":
			if _specification, ok := stage.Specification_ChildrenWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _specification.Name
			}
		}
	}
	return
}

func (inst *SpecObject) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramReqIF":
		switch reverseField.Fieldname {
		case "SpecObjects":
			if _diagramreqif, ok := stage.DiagramReqIF_SpecObjects_reverseMap[inst]; ok {
				res = _diagramreqif.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "SpecObjects":
			if _library, ok := stage.Library_SpecObjects_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecObjectsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_SpecObjectsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *SpecObjectShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramReqIF":
		switch reverseField.Fieldname {
		case "SpecObject_Shapes":
			if _diagramreqif, ok := stage.DiagramReqIF_SpecObject_Shapes_reverseMap[inst]; ok {
				res = _diagramreqif.Name
			}
		}
	}
	return
}

func (inst *SpecObjectType) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "SpecObjectTypes":
			if _library, ok := stage.Library_SpecObjectTypes_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecObjectTypesNodeExpanded":
			if _library, ok := stage.Library_SpecObjectTypesNodeExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *SpecRelation) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramReqIF":
		switch reverseField.Fieldname {
		case "SpecRelations":
			if _diagramreqif, ok := stage.DiagramReqIF_SpecRelations_reverseMap[inst]; ok {
				res = _diagramreqif.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "SpecRelations":
			if _library, ok := stage.Library_SpecRelations_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecRelationsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_SpecRelationsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *SpecRelationShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramReqIF":
		switch reverseField.Fieldname {
		case "SpecRelation_Shapes":
			if _diagramreqif, ok := stage.DiagramReqIF_SpecRelation_Shapes_reverseMap[inst]; ok {
				res = _diagramreqif.Name
			}
		}
	}
	return
}

func (inst *SpecRelationType) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "SpecRelationTypes":
			if _library, ok := stage.Library_SpecRelationTypes_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecRelationTypesNodeExpanded":
			if _library, ok := stage.Library_SpecRelationTypesNodeExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *Specification) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "Specifications":
			if _library, ok := stage.Library_Specifications_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecificationsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_SpecificationsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *SpecificationType) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "SpecificationTypes":
			if _library, ok := stage.Library_SpecificationTypes_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SpecificationTypesExpanded":
			if _library, ok := stage.Library_SpecificationTypesExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

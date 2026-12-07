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
func (attributedefinition *AttributeDefinition) GongIsStaged(stage *Stage) bool {
	_, ok := stage.AttributeDefinitions[attributedefinition]
	return ok
}

func (attributevalue *AttributeValue) GongIsStaged(stage *Stage) bool {
	_, ok := stage.AttributeValues[attributevalue]
	return ok
}

func (datatypedefinition *DatatypeDefinition) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DatatypeDefinitions[datatypedefinition]
	return ok
}

func (diagramreq *DiagramReq) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramReqs[diagramreq]
	return ok
}

func (enumvalue *EnumValue) GongIsStaged(stage *Stage) bool {
	_, ok := stage.EnumValues[enumvalue]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (spechierarchy *SpecHierarchy) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecHierarchys[spechierarchy]
	return ok
}

func (specobject *SpecObject) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecObjects[specobject]
	return ok
}

func (specobjectshape *SpecObjectShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecObjectShapes[specobjectshape]
	return ok
}

func (specobjecttype *SpecObjectType) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecObjectTypes[specobjecttype]
	return ok
}

func (specrelation *SpecRelation) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecRelations[specrelation]
	return ok
}

func (specrelationshape *SpecRelationShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecRelationShapes[specrelationshape]
	return ok
}

func (specrelationtype *SpecRelationType) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecRelationTypes[specrelationtype]
	return ok
}

func (specification *Specification) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Specifications[specification]
	return ok
}

func (specificationtype *SpecificationType) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SpecificationTypes[specificationtype]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (attributedefinition *AttributeDefinition) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(attributedefinition) {
		return
	}

	attributedefinition.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributedefinition.Datatype != nil {
		stage.StageBranch(attributedefinition.Datatype)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (attributevalue *AttributeValue) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(attributevalue) {
		return
	}

	attributevalue.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributevalue.Definition != nil {
		stage.StageBranch(attributevalue.Definition)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range attributevalue.EnumValues {
		stage.StageBranch(_enumvalue)
	}

}

func (datatypedefinition *DatatypeDefinition) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datatypedefinition) {
		return
	}

	datatypedefinition.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range datatypedefinition.SpecifiedValues {
		stage.StageBranch(_enumvalue)
	}

}

func (diagramreq *DiagramReq) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramreq) {
		return
	}

	diagramreq.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _specobject := range diagramreq.SpecObjects {
		stage.StageBranch(_specobject)
	}
	for _, _specobjectshape := range diagramreq.SpecObject_Shapes {
		stage.StageBranch(_specobjectshape)
	}
	for _, _specrelation := range diagramreq.SpecRelations {
		stage.StageBranch(_specrelation)
	}
	for _, _specrelationshape := range diagramreq.SpecRelation_Shapes {
		stage.StageBranch(_specrelationshape)
	}

}

func (enumvalue *EnumValue) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(enumvalue) {
		return
	}

	enumvalue.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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
	for _, _datatypedefinition := range library.DatatypeDefinitions {
		stage.StageBranch(_datatypedefinition)
	}
	for _, _specobjecttype := range library.SpecObjectTypes {
		stage.StageBranch(_specobjecttype)
	}
	for _, _specificationtype := range library.SpecificationTypes {
		stage.StageBranch(_specificationtype)
	}
	for _, _specrelationtype := range library.SpecRelationTypes {
		stage.StageBranch(_specrelationtype)
	}
	for _, _specobject := range library.SpecObjects {
		stage.StageBranch(_specobject)
	}
	for _, _specrelation := range library.SpecRelations {
		stage.StageBranch(_specrelation)
	}
	for _, _specification := range library.Specifications {
		stage.StageBranch(_specification)
	}
	for _, _diagramreq := range library.Diagrams {
		stage.StageBranch(_diagramreq)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _specification := range library.SpecificationsWhoseNodeIsExpanded {
		stage.StageBranch(_specification)
	}
	for _, _specobject := range library.SpecObjectsWhoseNodeIsExpanded {
		stage.StageBranch(_specobject)
	}
	for _, _specrelation := range library.SpecRelationsWhoseNodeIsExpanded {
		stage.StageBranch(_specrelation)
	}
	for _, _specobjecttype := range library.SpecObjectTypesNodeExpanded {
		stage.StageBranch(_specobjecttype)
	}
	for _, _specificationtype := range library.SpecificationTypesExpanded {
		stage.StageBranch(_specificationtype)
	}
	for _, _specrelationtype := range library.SpecRelationTypesNodeExpanded {
		stage.StageBranch(_specrelationtype)
	}
	for _, _datatypedefinition := range library.DatatypesWhoseNodeIsExpanded {
		stage.StageBranch(_datatypedefinition)
	}
	for _, _diagramreq := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagramreq)
	}

}

func (spechierarchy *SpecHierarchy) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(spechierarchy) {
		return
	}

	spechierarchy.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if spechierarchy.Object != nil {
		stage.StageBranch(spechierarchy.Object)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range spechierarchy.Children {
		stage.StageBranch(_spechierarchy)
	}
	for _, _spechierarchy := range spechierarchy.ChildrenWhoseNodeIsExpanded {
		stage.StageBranch(_spechierarchy)
	}

}

func (specobject *SpecObject) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specobject) {
		return
	}

	specobject.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specobject.Type != nil {
		stage.StageBranch(specobject.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specobject.Values {
		stage.StageBranch(_attributevalue)
	}

}

func (specobjectshape *SpecObjectShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specobjectshape) {
		return
	}

	specobjectshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specobjectshape.SpecObject != nil {
		stage.StageBranch(specobjectshape.SpecObject)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (specobjecttype *SpecObjectType) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specobjecttype) {
		return
	}

	specobjecttype.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specobjecttype.SpecAttributes {
		stage.StageBranch(_attributedefinition)
	}

}

func (specrelation *SpecRelation) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specrelation) {
		return
	}

	specrelation.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specrelation.Type != nil {
		stage.StageBranch(specrelation.Type)
	}
	if specrelation.Source != nil {
		stage.StageBranch(specrelation.Source)
	}
	if specrelation.Target != nil {
		stage.StageBranch(specrelation.Target)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specrelation.Values {
		stage.StageBranch(_attributevalue)
	}

}

func (specrelationshape *SpecRelationShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specrelationshape) {
		return
	}

	specrelationshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specrelationshape.SpecRelation != nil {
		stage.StageBranch(specrelationshape.SpecRelation)
	}
	if specrelationshape.Start != nil {
		stage.StageBranch(specrelationshape.Start)
	}
	if specrelationshape.End != nil {
		stage.StageBranch(specrelationshape.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (specrelationtype *SpecRelationType) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specrelationtype) {
		return
	}

	specrelationtype.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specrelationtype.SpecAttributes {
		stage.StageBranch(_attributedefinition)
	}

}

func (specification *Specification) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specification) {
		return
	}

	specification.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specification.Type != nil {
		stage.StageBranch(specification.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range specification.Children {
		stage.StageBranch(_spechierarchy)
	}
	for _, _attributevalue := range specification.Values {
		stage.StageBranch(_attributevalue)
	}
	for _, _spechierarchy := range specification.ChildrenWhoseNodeIsExpanded {
		stage.StageBranch(_spechierarchy)
	}

}

func (specificationtype *SpecificationType) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(specificationtype) {
		return
	}

	specificationtype.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specificationtype.SpecAttributes {
		stage.StageBranch(_attributedefinition)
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
	case *AttributeDefinition:
		toT := GongCopyBranchAttributeDefinition(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *AttributeValue:
		toT := GongCopyBranchAttributeValue(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DatatypeDefinition:
		toT := GongCopyBranchDatatypeDefinition(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramReq:
		toT := GongCopyBranchDiagramReq(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *EnumValue:
		toT := GongCopyBranchEnumValue(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecHierarchy:
		toT := GongCopyBranchSpecHierarchy(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecObject:
		toT := GongCopyBranchSpecObject(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecObjectShape:
		toT := GongCopyBranchSpecObjectShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecObjectType:
		toT := GongCopyBranchSpecObjectType(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecRelation:
		toT := GongCopyBranchSpecRelation(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecRelationShape:
		toT := GongCopyBranchSpecRelationShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecRelationType:
		toT := GongCopyBranchSpecRelationType(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Specification:
		toT := GongCopyBranchSpecification(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SpecificationType:
		toT := GongCopyBranchSpecificationType(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchAttributeDefinition(mapOrigCopy map[any]any, attributedefinitionFrom *AttributeDefinition) (attributedefinitionTo *AttributeDefinition) {
	var alreadyCopied bool
	attributedefinitionTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, attributedefinitionFrom)
	if alreadyCopied {
		return
	}
	attributedefinitionFrom.GongCopyBasicFields(attributedefinitionTo)

	//insertion point for the staging of instances referenced by pointers
	if attributedefinitionFrom.Datatype != nil {
		attributedefinitionTo.Datatype = GongCopyBranchDatatypeDefinition(mapOrigCopy, attributedefinitionFrom.Datatype)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchAttributeValue(mapOrigCopy map[any]any, attributevalueFrom *AttributeValue) (attributevalueTo *AttributeValue) {
	var alreadyCopied bool
	attributevalueTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, attributevalueFrom)
	if alreadyCopied {
		return
	}
	attributevalueFrom.GongCopyBasicFields(attributevalueTo)

	//insertion point for the staging of instances referenced by pointers
	if attributevalueFrom.Definition != nil {
		attributevalueTo.Definition = GongCopyBranchAttributeDefinition(mapOrigCopy, attributevalueFrom.Definition)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range attributevalueFrom.EnumValues {
		attributevalueTo.EnumValues = append(attributevalueTo.EnumValues, GongCopyBranchEnumValue(mapOrigCopy, _enumvalue))
	}

	return
}

func GongCopyBranchDatatypeDefinition(mapOrigCopy map[any]any, datatypedefinitionFrom *DatatypeDefinition) (datatypedefinitionTo *DatatypeDefinition) {
	var alreadyCopied bool
	datatypedefinitionTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datatypedefinitionFrom)
	if alreadyCopied {
		return
	}
	datatypedefinitionFrom.GongCopyBasicFields(datatypedefinitionTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range datatypedefinitionFrom.SpecifiedValues {
		datatypedefinitionTo.SpecifiedValues = append(datatypedefinitionTo.SpecifiedValues, GongCopyBranchEnumValue(mapOrigCopy, _enumvalue))
	}

	return
}

func GongCopyBranchDiagramReq(mapOrigCopy map[any]any, diagramreqFrom *DiagramReq) (diagramreqTo *DiagramReq) {
	var alreadyCopied bool
	diagramreqTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramreqFrom)
	if alreadyCopied {
		return
	}
	diagramreqFrom.GongCopyBasicFields(diagramreqTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _specobject := range diagramreqFrom.SpecObjects {
		diagramreqTo.SpecObjects = append(diagramreqTo.SpecObjects, GongCopyBranchSpecObject(mapOrigCopy, _specobject))
	}
	for _, _specobjectshape := range diagramreqFrom.SpecObject_Shapes {
		diagramreqTo.SpecObject_Shapes = append(diagramreqTo.SpecObject_Shapes, GongCopyBranchSpecObjectShape(mapOrigCopy, _specobjectshape))
	}
	for _, _specrelation := range diagramreqFrom.SpecRelations {
		diagramreqTo.SpecRelations = append(diagramreqTo.SpecRelations, GongCopyBranchSpecRelation(mapOrigCopy, _specrelation))
	}
	for _, _specrelationshape := range diagramreqFrom.SpecRelation_Shapes {
		diagramreqTo.SpecRelation_Shapes = append(diagramreqTo.SpecRelation_Shapes, GongCopyBranchSpecRelationShape(mapOrigCopy, _specrelationshape))
	}

	return
}

func GongCopyBranchEnumValue(mapOrigCopy map[any]any, enumvalueFrom *EnumValue) (enumvalueTo *EnumValue) {
	var alreadyCopied bool
	enumvalueTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, enumvalueFrom)
	if alreadyCopied {
		return
	}
	enumvalueFrom.GongCopyBasicFields(enumvalueTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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
	for _, _datatypedefinition := range libraryFrom.DatatypeDefinitions {
		libraryTo.DatatypeDefinitions = append(libraryTo.DatatypeDefinitions, GongCopyBranchDatatypeDefinition(mapOrigCopy, _datatypedefinition))
	}
	for _, _specobjecttype := range libraryFrom.SpecObjectTypes {
		libraryTo.SpecObjectTypes = append(libraryTo.SpecObjectTypes, GongCopyBranchSpecObjectType(mapOrigCopy, _specobjecttype))
	}
	for _, _specificationtype := range libraryFrom.SpecificationTypes {
		libraryTo.SpecificationTypes = append(libraryTo.SpecificationTypes, GongCopyBranchSpecificationType(mapOrigCopy, _specificationtype))
	}
	for _, _specrelationtype := range libraryFrom.SpecRelationTypes {
		libraryTo.SpecRelationTypes = append(libraryTo.SpecRelationTypes, GongCopyBranchSpecRelationType(mapOrigCopy, _specrelationtype))
	}
	for _, _specobject := range libraryFrom.SpecObjects {
		libraryTo.SpecObjects = append(libraryTo.SpecObjects, GongCopyBranchSpecObject(mapOrigCopy, _specobject))
	}
	for _, _specrelation := range libraryFrom.SpecRelations {
		libraryTo.SpecRelations = append(libraryTo.SpecRelations, GongCopyBranchSpecRelation(mapOrigCopy, _specrelation))
	}
	for _, _specification := range libraryFrom.Specifications {
		libraryTo.Specifications = append(libraryTo.Specifications, GongCopyBranchSpecification(mapOrigCopy, _specification))
	}
	for _, _diagramreq := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagramReq(mapOrigCopy, _diagramreq))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _specification := range libraryFrom.SpecificationsWhoseNodeIsExpanded {
		libraryTo.SpecificationsWhoseNodeIsExpanded = append(libraryTo.SpecificationsWhoseNodeIsExpanded, GongCopyBranchSpecification(mapOrigCopy, _specification))
	}
	for _, _specobject := range libraryFrom.SpecObjectsWhoseNodeIsExpanded {
		libraryTo.SpecObjectsWhoseNodeIsExpanded = append(libraryTo.SpecObjectsWhoseNodeIsExpanded, GongCopyBranchSpecObject(mapOrigCopy, _specobject))
	}
	for _, _specrelation := range libraryFrom.SpecRelationsWhoseNodeIsExpanded {
		libraryTo.SpecRelationsWhoseNodeIsExpanded = append(libraryTo.SpecRelationsWhoseNodeIsExpanded, GongCopyBranchSpecRelation(mapOrigCopy, _specrelation))
	}
	for _, _specobjecttype := range libraryFrom.SpecObjectTypesNodeExpanded {
		libraryTo.SpecObjectTypesNodeExpanded = append(libraryTo.SpecObjectTypesNodeExpanded, GongCopyBranchSpecObjectType(mapOrigCopy, _specobjecttype))
	}
	for _, _specificationtype := range libraryFrom.SpecificationTypesExpanded {
		libraryTo.SpecificationTypesExpanded = append(libraryTo.SpecificationTypesExpanded, GongCopyBranchSpecificationType(mapOrigCopy, _specificationtype))
	}
	for _, _specrelationtype := range libraryFrom.SpecRelationTypesNodeExpanded {
		libraryTo.SpecRelationTypesNodeExpanded = append(libraryTo.SpecRelationTypesNodeExpanded, GongCopyBranchSpecRelationType(mapOrigCopy, _specrelationtype))
	}
	for _, _datatypedefinition := range libraryFrom.DatatypesWhoseNodeIsExpanded {
		libraryTo.DatatypesWhoseNodeIsExpanded = append(libraryTo.DatatypesWhoseNodeIsExpanded, GongCopyBranchDatatypeDefinition(mapOrigCopy, _datatypedefinition))
	}
	for _, _diagramreq := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagramReq(mapOrigCopy, _diagramreq))
	}

	return
}

func GongCopyBranchSpecHierarchy(mapOrigCopy map[any]any, spechierarchyFrom *SpecHierarchy) (spechierarchyTo *SpecHierarchy) {
	var alreadyCopied bool
	spechierarchyTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, spechierarchyFrom)
	if alreadyCopied {
		return
	}
	spechierarchyFrom.GongCopyBasicFields(spechierarchyTo)

	//insertion point for the staging of instances referenced by pointers
	if spechierarchyFrom.Object != nil {
		spechierarchyTo.Object = GongCopyBranchSpecObject(mapOrigCopy, spechierarchyFrom.Object)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range spechierarchyFrom.Children {
		spechierarchyTo.Children = append(spechierarchyTo.Children, GongCopyBranchSpecHierarchy(mapOrigCopy, _spechierarchy))
	}
	for _, _spechierarchy := range spechierarchyFrom.ChildrenWhoseNodeIsExpanded {
		spechierarchyTo.ChildrenWhoseNodeIsExpanded = append(spechierarchyTo.ChildrenWhoseNodeIsExpanded, GongCopyBranchSpecHierarchy(mapOrigCopy, _spechierarchy))
	}

	return
}

func GongCopyBranchSpecObject(mapOrigCopy map[any]any, specobjectFrom *SpecObject) (specobjectTo *SpecObject) {
	var alreadyCopied bool
	specobjectTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specobjectFrom)
	if alreadyCopied {
		return
	}
	specobjectFrom.GongCopyBasicFields(specobjectTo)

	//insertion point for the staging of instances referenced by pointers
	if specobjectFrom.Type != nil {
		specobjectTo.Type = GongCopyBranchSpecObjectType(mapOrigCopy, specobjectFrom.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specobjectFrom.Values {
		specobjectTo.Values = append(specobjectTo.Values, GongCopyBranchAttributeValue(mapOrigCopy, _attributevalue))
	}

	return
}

func GongCopyBranchSpecObjectShape(mapOrigCopy map[any]any, specobjectshapeFrom *SpecObjectShape) (specobjectshapeTo *SpecObjectShape) {
	var alreadyCopied bool
	specobjectshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specobjectshapeFrom)
	if alreadyCopied {
		return
	}
	specobjectshapeFrom.GongCopyBasicFields(specobjectshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if specobjectshapeFrom.SpecObject != nil {
		specobjectshapeTo.SpecObject = GongCopyBranchSpecObject(mapOrigCopy, specobjectshapeFrom.SpecObject)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchSpecObjectType(mapOrigCopy map[any]any, specobjecttypeFrom *SpecObjectType) (specobjecttypeTo *SpecObjectType) {
	var alreadyCopied bool
	specobjecttypeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specobjecttypeFrom)
	if alreadyCopied {
		return
	}
	specobjecttypeFrom.GongCopyBasicFields(specobjecttypeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specobjecttypeFrom.SpecAttributes {
		specobjecttypeTo.SpecAttributes = append(specobjecttypeTo.SpecAttributes, GongCopyBranchAttributeDefinition(mapOrigCopy, _attributedefinition))
	}

	return
}

func GongCopyBranchSpecRelation(mapOrigCopy map[any]any, specrelationFrom *SpecRelation) (specrelationTo *SpecRelation) {
	var alreadyCopied bool
	specrelationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specrelationFrom)
	if alreadyCopied {
		return
	}
	specrelationFrom.GongCopyBasicFields(specrelationTo)

	//insertion point for the staging of instances referenced by pointers
	if specrelationFrom.Type != nil {
		specrelationTo.Type = GongCopyBranchSpecRelationType(mapOrigCopy, specrelationFrom.Type)
	}
	if specrelationFrom.Source != nil {
		specrelationTo.Source = GongCopyBranchSpecObject(mapOrigCopy, specrelationFrom.Source)
	}
	if specrelationFrom.Target != nil {
		specrelationTo.Target = GongCopyBranchSpecObject(mapOrigCopy, specrelationFrom.Target)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specrelationFrom.Values {
		specrelationTo.Values = append(specrelationTo.Values, GongCopyBranchAttributeValue(mapOrigCopy, _attributevalue))
	}

	return
}

func GongCopyBranchSpecRelationShape(mapOrigCopy map[any]any, specrelationshapeFrom *SpecRelationShape) (specrelationshapeTo *SpecRelationShape) {
	var alreadyCopied bool
	specrelationshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specrelationshapeFrom)
	if alreadyCopied {
		return
	}
	specrelationshapeFrom.GongCopyBasicFields(specrelationshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if specrelationshapeFrom.SpecRelation != nil {
		specrelationshapeTo.SpecRelation = GongCopyBranchSpecRelation(mapOrigCopy, specrelationshapeFrom.SpecRelation)
	}
	if specrelationshapeFrom.Start != nil {
		specrelationshapeTo.Start = GongCopyBranchSpecObject(mapOrigCopy, specrelationshapeFrom.Start)
	}
	if specrelationshapeFrom.End != nil {
		specrelationshapeTo.End = GongCopyBranchSpecObject(mapOrigCopy, specrelationshapeFrom.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchSpecRelationType(mapOrigCopy map[any]any, specrelationtypeFrom *SpecRelationType) (specrelationtypeTo *SpecRelationType) {
	var alreadyCopied bool
	specrelationtypeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specrelationtypeFrom)
	if alreadyCopied {
		return
	}
	specrelationtypeFrom.GongCopyBasicFields(specrelationtypeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specrelationtypeFrom.SpecAttributes {
		specrelationtypeTo.SpecAttributes = append(specrelationtypeTo.SpecAttributes, GongCopyBranchAttributeDefinition(mapOrigCopy, _attributedefinition))
	}

	return
}

func GongCopyBranchSpecification(mapOrigCopy map[any]any, specificationFrom *Specification) (specificationTo *Specification) {
	var alreadyCopied bool
	specificationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specificationFrom)
	if alreadyCopied {
		return
	}
	specificationFrom.GongCopyBasicFields(specificationTo)

	//insertion point for the staging of instances referenced by pointers
	if specificationFrom.Type != nil {
		specificationTo.Type = GongCopyBranchSpecificationType(mapOrigCopy, specificationFrom.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range specificationFrom.Children {
		specificationTo.Children = append(specificationTo.Children, GongCopyBranchSpecHierarchy(mapOrigCopy, _spechierarchy))
	}
	for _, _attributevalue := range specificationFrom.Values {
		specificationTo.Values = append(specificationTo.Values, GongCopyBranchAttributeValue(mapOrigCopy, _attributevalue))
	}
	for _, _spechierarchy := range specificationFrom.ChildrenWhoseNodeIsExpanded {
		specificationTo.ChildrenWhoseNodeIsExpanded = append(specificationTo.ChildrenWhoseNodeIsExpanded, GongCopyBranchSpecHierarchy(mapOrigCopy, _spechierarchy))
	}

	return
}

func GongCopyBranchSpecificationType(mapOrigCopy map[any]any, specificationtypeFrom *SpecificationType) (specificationtypeTo *SpecificationType) {
	var alreadyCopied bool
	specificationtypeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, specificationtypeFrom)
	if alreadyCopied {
		return
	}
	specificationtypeFrom.GongCopyBasicFields(specificationtypeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specificationtypeFrom.SpecAttributes {
		specificationtypeTo.SpecAttributes = append(specificationtypeTo.SpecAttributes, GongCopyBranchAttributeDefinition(mapOrigCopy, _attributedefinition))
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
func (attributedefinition *AttributeDefinition) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(attributedefinition) {
		return
	}

	attributedefinition.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributedefinition.Datatype != nil {
		stage.UnstageBranch(attributedefinition.Datatype)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (attributevalue *AttributeValue) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(attributevalue) {
		return
	}

	attributevalue.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributevalue.Definition != nil {
		stage.UnstageBranch(attributevalue.Definition)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range attributevalue.EnumValues {
		stage.UnstageBranch(_enumvalue)
	}

}

func (datatypedefinition *DatatypeDefinition) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datatypedefinition) {
		return
	}

	datatypedefinition.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumvalue := range datatypedefinition.SpecifiedValues {
		stage.UnstageBranch(_enumvalue)
	}

}

func (diagramreq *DiagramReq) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramreq) {
		return
	}

	diagramreq.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _specobject := range diagramreq.SpecObjects {
		stage.UnstageBranch(_specobject)
	}
	for _, _specobjectshape := range diagramreq.SpecObject_Shapes {
		stage.UnstageBranch(_specobjectshape)
	}
	for _, _specrelation := range diagramreq.SpecRelations {
		stage.UnstageBranch(_specrelation)
	}
	for _, _specrelationshape := range diagramreq.SpecRelation_Shapes {
		stage.UnstageBranch(_specrelationshape)
	}

}

func (enumvalue *EnumValue) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(enumvalue) {
		return
	}

	enumvalue.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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
	for _, _datatypedefinition := range library.DatatypeDefinitions {
		stage.UnstageBranch(_datatypedefinition)
	}
	for _, _specobjecttype := range library.SpecObjectTypes {
		stage.UnstageBranch(_specobjecttype)
	}
	for _, _specificationtype := range library.SpecificationTypes {
		stage.UnstageBranch(_specificationtype)
	}
	for _, _specrelationtype := range library.SpecRelationTypes {
		stage.UnstageBranch(_specrelationtype)
	}
	for _, _specobject := range library.SpecObjects {
		stage.UnstageBranch(_specobject)
	}
	for _, _specrelation := range library.SpecRelations {
		stage.UnstageBranch(_specrelation)
	}
	for _, _specification := range library.Specifications {
		stage.UnstageBranch(_specification)
	}
	for _, _diagramreq := range library.Diagrams {
		stage.UnstageBranch(_diagramreq)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _specification := range library.SpecificationsWhoseNodeIsExpanded {
		stage.UnstageBranch(_specification)
	}
	for _, _specobject := range library.SpecObjectsWhoseNodeIsExpanded {
		stage.UnstageBranch(_specobject)
	}
	for _, _specrelation := range library.SpecRelationsWhoseNodeIsExpanded {
		stage.UnstageBranch(_specrelation)
	}
	for _, _specobjecttype := range library.SpecObjectTypesNodeExpanded {
		stage.UnstageBranch(_specobjecttype)
	}
	for _, _specificationtype := range library.SpecificationTypesExpanded {
		stage.UnstageBranch(_specificationtype)
	}
	for _, _specrelationtype := range library.SpecRelationTypesNodeExpanded {
		stage.UnstageBranch(_specrelationtype)
	}
	for _, _datatypedefinition := range library.DatatypesWhoseNodeIsExpanded {
		stage.UnstageBranch(_datatypedefinition)
	}
	for _, _diagramreq := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagramreq)
	}

}

func (spechierarchy *SpecHierarchy) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(spechierarchy) {
		return
	}

	spechierarchy.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if spechierarchy.Object != nil {
		stage.UnstageBranch(spechierarchy.Object)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range spechierarchy.Children {
		stage.UnstageBranch(_spechierarchy)
	}
	for _, _spechierarchy := range spechierarchy.ChildrenWhoseNodeIsExpanded {
		stage.UnstageBranch(_spechierarchy)
	}

}

func (specobject *SpecObject) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specobject) {
		return
	}

	specobject.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specobject.Type != nil {
		stage.UnstageBranch(specobject.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specobject.Values {
		stage.UnstageBranch(_attributevalue)
	}

}

func (specobjectshape *SpecObjectShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specobjectshape) {
		return
	}

	specobjectshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specobjectshape.SpecObject != nil {
		stage.UnstageBranch(specobjectshape.SpecObject)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (specobjecttype *SpecObjectType) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specobjecttype) {
		return
	}

	specobjecttype.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specobjecttype.SpecAttributes {
		stage.UnstageBranch(_attributedefinition)
	}

}

func (specrelation *SpecRelation) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specrelation) {
		return
	}

	specrelation.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specrelation.Type != nil {
		stage.UnstageBranch(specrelation.Type)
	}
	if specrelation.Source != nil {
		stage.UnstageBranch(specrelation.Source)
	}
	if specrelation.Target != nil {
		stage.UnstageBranch(specrelation.Target)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributevalue := range specrelation.Values {
		stage.UnstageBranch(_attributevalue)
	}

}

func (specrelationshape *SpecRelationShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specrelationshape) {
		return
	}

	specrelationshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specrelationshape.SpecRelation != nil {
		stage.UnstageBranch(specrelationshape.SpecRelation)
	}
	if specrelationshape.Start != nil {
		stage.UnstageBranch(specrelationshape.Start)
	}
	if specrelationshape.End != nil {
		stage.UnstageBranch(specrelationshape.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (specrelationtype *SpecRelationType) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specrelationtype) {
		return
	}

	specrelationtype.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specrelationtype.SpecAttributes {
		stage.UnstageBranch(_attributedefinition)
	}

}

func (specification *Specification) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specification) {
		return
	}

	specification.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if specification.Type != nil {
		stage.UnstageBranch(specification.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _spechierarchy := range specification.Children {
		stage.UnstageBranch(_spechierarchy)
	}
	for _, _attributevalue := range specification.Values {
		stage.UnstageBranch(_attributevalue)
	}
	for _, _spechierarchy := range specification.ChildrenWhoseNodeIsExpanded {
		stage.UnstageBranch(_spechierarchy)
	}

}

func (specificationtype *SpecificationType) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(specificationtype) {
		return
	}

	specificationtype.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributedefinition := range specificationtype.SpecAttributes {
		stage.UnstageBranch(_attributedefinition)
	}

}

// insertion point for pointer reconstruction from references
func (reference *AttributeDefinition) GongReconstructPointersFromReferences(stage *Stage, instance *AttributeDefinition) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Datatype, stage.DatatypeDefinitions_reference, instance.Datatype)
	// insertion point for slice of pointers field
}

func (reference *AttributeValue) GongReconstructPointersFromReferences(stage *Stage, instance *AttributeValue) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Definition, stage.AttributeDefinitions_reference, instance.Definition)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.EnumValues, stage.EnumValues_reference, instance.EnumValues)
}

func (reference *DatatypeDefinition) GongReconstructPointersFromReferences(stage *Stage, instance *DatatypeDefinition) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecifiedValues, stage.EnumValues_reference, instance.SpecifiedValues)
}

func (reference *DiagramReq) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramReq) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObjects, stage.SpecObjects_reference, instance.SpecObjects)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObject_Shapes, stage.SpecObjectShapes_reference, instance.SpecObject_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelations, stage.SpecRelations_reference, instance.SpecRelations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelation_Shapes, stage.SpecRelationShapes_reference, instance.SpecRelation_Shapes)
}

func (reference *EnumValue) GongReconstructPointersFromReferences(stage *Stage, instance *EnumValue) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DatatypeDefinitions, stage.DatatypeDefinitions_reference, instance.DatatypeDefinitions)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObjectTypes, stage.SpecObjectTypes_reference, instance.SpecObjectTypes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecificationTypes, stage.SpecificationTypes_reference, instance.SpecificationTypes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelationTypes, stage.SpecRelationTypes_reference, instance.SpecRelationTypes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObjects, stage.SpecObjects_reference, instance.SpecObjects)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelations, stage.SpecRelations_reference, instance.SpecRelations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Specifications, stage.Specifications_reference, instance.Specifications)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.DiagramReqs_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecificationsWhoseNodeIsExpanded, stage.Specifications_reference, instance.SpecificationsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObjectsWhoseNodeIsExpanded, stage.SpecObjects_reference, instance.SpecObjectsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelationsWhoseNodeIsExpanded, stage.SpecRelations_reference, instance.SpecRelationsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecObjectTypesNodeExpanded, stage.SpecObjectTypes_reference, instance.SpecObjectTypesNodeExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecificationTypesExpanded, stage.SpecificationTypes_reference, instance.SpecificationTypesExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecRelationTypesNodeExpanded, stage.SpecRelationTypes_reference, instance.SpecRelationTypesNodeExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DatatypesWhoseNodeIsExpanded, stage.DatatypeDefinitions_reference, instance.DatatypesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramReqs_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *SpecHierarchy) GongReconstructPointersFromReferences(stage *Stage, instance *SpecHierarchy) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Object, stage.SpecObjects_reference, instance.Object)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Children, stage.SpecHierarchys_reference, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ChildrenWhoseNodeIsExpanded, stage.SpecHierarchys_reference, instance.ChildrenWhoseNodeIsExpanded)
}

func (reference *SpecObject) GongReconstructPointersFromReferences(stage *Stage, instance *SpecObject) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Type, stage.SpecObjectTypes_reference, instance.Type)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Values, stage.AttributeValues_reference, instance.Values)
}

func (reference *SpecObjectShape) GongReconstructPointersFromReferences(stage *Stage, instance *SpecObjectShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.SpecObject, stage.SpecObjects_reference, instance.SpecObject)
	// insertion point for slice of pointers field
}

func (reference *SpecObjectType) GongReconstructPointersFromReferences(stage *Stage, instance *SpecObjectType) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecAttributes, stage.AttributeDefinitions_reference, instance.SpecAttributes)
}

func (reference *SpecRelation) GongReconstructPointersFromReferences(stage *Stage, instance *SpecRelation) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Type, stage.SpecRelationTypes_reference, instance.Type)
	__gong__reconstructPointer(&reference.Source, stage.SpecObjects_reference, instance.Source)
	__gong__reconstructPointer(&reference.Target, stage.SpecObjects_reference, instance.Target)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Values, stage.AttributeValues_reference, instance.Values)
}

func (reference *SpecRelationShape) GongReconstructPointersFromReferences(stage *Stage, instance *SpecRelationShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.SpecRelation, stage.SpecRelations_reference, instance.SpecRelation)
	__gong__reconstructPointer(&reference.Start, stage.SpecObjects_reference, instance.Start)
	__gong__reconstructPointer(&reference.End, stage.SpecObjects_reference, instance.End)
	// insertion point for slice of pointers field
}

func (reference *SpecRelationType) GongReconstructPointersFromReferences(stage *Stage, instance *SpecRelationType) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecAttributes, stage.AttributeDefinitions_reference, instance.SpecAttributes)
}

func (reference *Specification) GongReconstructPointersFromReferences(stage *Stage, instance *Specification) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Type, stage.SpecificationTypes_reference, instance.Type)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Children, stage.SpecHierarchys_reference, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Values, stage.AttributeValues_reference, instance.Values)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ChildrenWhoseNodeIsExpanded, stage.SpecHierarchys_reference, instance.ChildrenWhoseNodeIsExpanded)
}

func (reference *SpecificationType) GongReconstructPointersFromReferences(stage *Stage, instance *SpecificationType) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SpecAttributes, stage.AttributeDefinitions_reference, instance.SpecAttributes)
}

// insertion point for pointer reconstruction from instances
func (reference *AttributeDefinition) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Datatype, stage.DatatypeDefinitions_instance)
	// insertion point for slice of pointers fields
}

func (reference *AttributeValue) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Definition, stage.AttributeDefinitions_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.EnumValues, stage.EnumValues_instance)
}

func (reference *DatatypeDefinition) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecifiedValues, stage.EnumValues_instance)
}

func (reference *DiagramReq) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObjects, stage.SpecObjects_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObject_Shapes, stage.SpecObjectShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelations, stage.SpecRelations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelation_Shapes, stage.SpecRelationShapes_instance)
}

func (reference *EnumValue) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DatatypeDefinitions, stage.DatatypeDefinitions_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObjectTypes, stage.SpecObjectTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecificationTypes, stage.SpecificationTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelationTypes, stage.SpecRelationTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObjects, stage.SpecObjects_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelations, stage.SpecRelations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Specifications, stage.Specifications_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.DiagramReqs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecificationsWhoseNodeIsExpanded, stage.Specifications_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObjectsWhoseNodeIsExpanded, stage.SpecObjects_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelationsWhoseNodeIsExpanded, stage.SpecRelations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecObjectTypesNodeExpanded, stage.SpecObjectTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecificationTypesExpanded, stage.SpecificationTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecRelationTypesNodeExpanded, stage.SpecRelationTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DatatypesWhoseNodeIsExpanded, stage.DatatypeDefinitions_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramReqs_instance)
}

func (reference *SpecHierarchy) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Object, stage.SpecObjects_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Children, stage.SpecHierarchys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ChildrenWhoseNodeIsExpanded, stage.SpecHierarchys_instance)
}

func (reference *SpecObject) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Type, stage.SpecObjectTypes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Values, stage.AttributeValues_instance)
}

func (reference *SpecObjectShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.SpecObject, stage.SpecObjects_instance)
	// insertion point for slice of pointers fields
}

func (reference *SpecObjectType) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecAttributes, stage.AttributeDefinitions_instance)
}

func (reference *SpecRelation) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Type, stage.SpecRelationTypes_instance)
	__gong__reconstructPointerFromInstance(&reference.Source, stage.SpecObjects_instance)
	__gong__reconstructPointerFromInstance(&reference.Target, stage.SpecObjects_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Values, stage.AttributeValues_instance)
}

func (reference *SpecRelationShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.SpecRelation, stage.SpecRelations_instance)
	__gong__reconstructPointerFromInstance(&reference.Start, stage.SpecObjects_instance)
	__gong__reconstructPointerFromInstance(&reference.End, stage.SpecObjects_instance)
	// insertion point for slice of pointers fields
}

func (reference *SpecRelationType) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecAttributes, stage.AttributeDefinitions_instance)
}

func (reference *Specification) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Type, stage.SpecificationTypes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Children, stage.SpecHierarchys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Values, stage.AttributeValues_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ChildrenWhoseNodeIsExpanded, stage.SpecHierarchys_instance)
}

func (reference *SpecificationType) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SpecAttributes, stage.AttributeDefinitions_instance)
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (attributedefinition *AttributeDefinition) GongDiff(stage *Stage, attributedefinitionOther *AttributeDefinition) (diffs []string) {
	// insertion point for field diffs
	if attributedefinition.Name != attributedefinitionOther.Name {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "Name"))
	}
	if attributedefinition.Identifier != attributedefinitionOther.Identifier {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "Identifier"))
	}
	if attributedefinition.Description != attributedefinitionOther.Description {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "Description"))
	}
	if attributedefinition.LastChange != attributedefinitionOther.LastChange {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "LastChange"))
	}
	if attributedefinition.Datatype != attributedefinitionOther.Datatype {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "Datatype"))
	}
	if attributedefinition.IsEditable != attributedefinitionOther.IsEditable {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "IsEditable"))
	}
	if attributedefinition.MultiValued != attributedefinitionOther.MultiValued {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "MultiValued"))
	}
	if attributedefinition.DefaultValue != attributedefinitionOther.DefaultValue {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "DefaultValue"))
	}
	if attributedefinition.ShowInTable != attributedefinitionOther.ShowInTable {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "ShowInTable"))
	}
	if attributedefinition.ShowInTitle != attributedefinitionOther.ShowInTitle {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "ShowInTitle"))
	}
	if attributedefinition.ShowInSubject != attributedefinitionOther.ShowInSubject {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "ShowInSubject"))
	}
	if attributedefinition.Rank != attributedefinitionOther.Rank {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "Rank"))
	}
	if attributedefinition.ComputedPrefix != attributedefinitionOther.ComputedPrefix {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "ComputedPrefix"))
	}
	if attributedefinition.IsExpanded != attributedefinitionOther.IsExpanded {
		diffs = append(diffs, attributedefinition.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (attributevalue *AttributeValue) GongDiff(stage *Stage, attributevalueOther *AttributeValue) (diffs []string) {
	// insertion point for field diffs
	if attributevalue.Name != attributevalueOther.Name {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "Name"))
	}
	if attributevalue.Definition != attributevalueOther.Definition {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "Definition"))
	}
	if attributevalue.StringValue != attributevalueOther.StringValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "StringValue"))
	}
	if attributevalue.XHTMLValue != attributevalueOther.XHTMLValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "XHTMLValue"))
	}
	if attributevalue.IntValue != attributevalueOther.IntValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "IntValue"))
	}
	if attributevalue.RealValue != attributevalueOther.RealValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "RealValue"))
	}
	if attributevalue.BoolValue != attributevalueOther.BoolValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "BoolValue"))
	}
	if attributevalue.DateValue != attributevalueOther.DateValue {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "DateValue"))
	}
	if ops := __gong__diffSliceOfPointers(stage, attributevalue, "EnumValues", attributevalueOther.EnumValues, attributevalue.EnumValues); ops != "" {
		diffs = append(diffs, ops)
	}
	if attributevalue.ComputedPrefix != attributevalueOther.ComputedPrefix {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "ComputedPrefix"))
	}
	if attributevalue.IsExpanded != attributevalueOther.IsExpanded {
		diffs = append(diffs, attributevalue.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datatypedefinition *DatatypeDefinition) GongDiff(stage *Stage, datatypedefinitionOther *DatatypeDefinition) (diffs []string) {
	// insertion point for field diffs
	if datatypedefinition.Name != datatypedefinitionOther.Name {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Name"))
	}
	if datatypedefinition.Identifier != datatypedefinitionOther.Identifier {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Identifier"))
	}
	if datatypedefinition.Description != datatypedefinitionOther.Description {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Description"))
	}
	if datatypedefinition.LastChange != datatypedefinitionOther.LastChange {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "LastChange"))
	}
	if datatypedefinition.Kind != datatypedefinitionOther.Kind {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Kind"))
	}
	if datatypedefinition.MaxLength != datatypedefinitionOther.MaxLength {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "MaxLength"))
	}
	if datatypedefinition.Min != datatypedefinitionOther.Min {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Min"))
	}
	if datatypedefinition.Max != datatypedefinitionOther.Max {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Max"))
	}
	if datatypedefinition.Accuracy != datatypedefinitionOther.Accuracy {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "Accuracy"))
	}
	if ops := __gong__diffSliceOfPointers(stage, datatypedefinition, "SpecifiedValues", datatypedefinitionOther.SpecifiedValues, datatypedefinition.SpecifiedValues); ops != "" {
		diffs = append(diffs, ops)
	}
	if datatypedefinition.ComputedPrefix != datatypedefinitionOther.ComputedPrefix {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "ComputedPrefix"))
	}
	if datatypedefinition.IsExpanded != datatypedefinitionOther.IsExpanded {
		diffs = append(diffs, datatypedefinition.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramreq *DiagramReq) GongDiff(stage *Stage, diagramreqOther *DiagramReq) (diffs []string) {
	// insertion point for field diffs
	if diagramreq.Name != diagramreqOther.Name {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "Name"))
	}
	if diagramreq.Description != diagramreqOther.Description {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "Description"))
	}
	if diagramreq.ComputedPrefix != diagramreqOther.ComputedPrefix {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagramreq.IsExpanded != diagramreqOther.IsExpanded {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsExpanded"))
	}
	if diagramreq.IsChecked != diagramreqOther.IsChecked {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsChecked"))
	}
	if diagramreq.IsEditable_ != diagramreqOther.IsEditable_ {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsEditable_"))
	}
	if diagramreq.IsShowPrefix != diagramreqOther.IsShowPrefix {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagramreq.IsInAutoLayoutMode != diagramreqOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagramreq.Width != diagramreqOther.Width {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "Width"))
	}
	if diagramreq.Height != diagramreqOther.Height {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "Height"))
	}
	if diagramreq.DefaultBoxWidth != diagramreqOther.DefaultBoxWidth {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagramreq.DefaultBoxHeigth != diagramreqOther.DefaultBoxHeigth {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramreq, "SpecObjects", diagramreqOther.SpecObjects, diagramreq.SpecObjects); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramreq, "SpecObject_Shapes", diagramreqOther.SpecObject_Shapes, diagramreq.SpecObject_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramreq, "SpecRelations", diagramreqOther.SpecRelations, diagramreq.SpecRelations); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramreq, "SpecRelation_Shapes", diagramreqOther.SpecRelation_Shapes, diagramreq.SpecRelation_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramreq.IsSpecObjectsNodeExpanded != diagramreqOther.IsSpecObjectsNodeExpanded {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsSpecObjectsNodeExpanded"))
	}
	if diagramreq.IsSpecRelationsNodeExpanded != diagramreqOther.IsSpecRelationsNodeExpanded {
		diffs = append(diffs, diagramreq.GongMarshallField(stage, "IsSpecRelationsNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (enumvalue *EnumValue) GongDiff(stage *Stage, enumvalueOther *EnumValue) (diffs []string) {
	// insertion point for field diffs
	if enumvalue.Name != enumvalueOther.Name {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "Name"))
	}
	if enumvalue.Identifier != enumvalueOther.Identifier {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "Identifier"))
	}
	if enumvalue.Description != enumvalueOther.Description {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "Description"))
	}
	if enumvalue.LastChange != enumvalueOther.LastChange {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "LastChange"))
	}
	if enumvalue.Key != enumvalueOther.Key {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "Key"))
	}
	if enumvalue.OtherContent != enumvalueOther.OtherContent {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "OtherContent"))
	}
	if enumvalue.ComputedPrefix != enumvalueOther.ComputedPrefix {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "ComputedPrefix"))
	}
	if enumvalue.IsExpanded != enumvalueOther.IsExpanded {
		diffs = append(diffs, enumvalue.GongMarshallField(stage, "IsExpanded"))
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
	if library.Identifier != libraryOther.Identifier {
		diffs = append(diffs, library.GongMarshallField(stage, "Identifier"))
	}
	if library.Title != libraryOther.Title {
		diffs = append(diffs, library.GongMarshallField(stage, "Title"))
	}
	if library.Comment != libraryOther.Comment {
		diffs = append(diffs, library.GongMarshallField(stage, "Comment"))
	}
	if library.CreationTime != libraryOther.CreationTime {
		diffs = append(diffs, library.GongMarshallField(stage, "CreationTime"))
	}
	if library.RepositoryID != libraryOther.RepositoryID {
		diffs = append(diffs, library.GongMarshallField(stage, "RepositoryID"))
	}
	if library.ReqIFToolID != libraryOther.ReqIFToolID {
		diffs = append(diffs, library.GongMarshallField(stage, "ReqIFToolID"))
	}
	if library.ReqIFVersion != libraryOther.ReqIFVersion {
		diffs = append(diffs, library.GongMarshallField(stage, "ReqIFVersion"))
	}
	if library.SourceToolID != libraryOther.SourceToolID {
		diffs = append(diffs, library.GongMarshallField(stage, "SourceToolID"))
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
	if ops := __gong__diffSliceOfPointers(stage, library, "DatatypeDefinitions", libraryOther.DatatypeDefinitions, library.DatatypeDefinitions); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecObjectTypes", libraryOther.SpecObjectTypes, library.SpecObjectTypes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecificationTypes", libraryOther.SpecificationTypes, library.SpecificationTypes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecRelationTypes", libraryOther.SpecRelationTypes, library.SpecRelationTypes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecObjects", libraryOther.SpecObjects, library.SpecObjects); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecRelations", libraryOther.SpecRelations, library.SpecRelations); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Specifications", libraryOther.Specifications, library.Specifications); ops != "" {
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
	if library.IsSpecificationsNodeExpanded != libraryOther.IsSpecificationsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSpecificationsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecificationsWhoseNodeIsExpanded", libraryOther.SpecificationsWhoseNodeIsExpanded, library.SpecificationsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsSpecObjectsNodeExpanded != libraryOther.IsSpecObjectsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSpecObjectsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecObjectsWhoseNodeIsExpanded", libraryOther.SpecObjectsWhoseNodeIsExpanded, library.SpecObjectsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsSpecRelationsNodeExpanded != libraryOther.IsSpecRelationsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSpecRelationsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecRelationsWhoseNodeIsExpanded", libraryOther.SpecRelationsWhoseNodeIsExpanded, library.SpecRelationsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsSpecTypesNodeExpanded != libraryOther.IsSpecTypesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSpecTypesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecObjectTypesNodeExpanded", libraryOther.SpecObjectTypesNodeExpanded, library.SpecObjectTypesNodeExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecificationTypesExpanded", libraryOther.SpecificationTypesExpanded, library.SpecificationTypesExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SpecRelationTypesNodeExpanded", libraryOther.SpecRelationTypesNodeExpanded, library.SpecRelationTypesNodeExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDatatypesNodeExpanded != libraryOther.IsDatatypesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDatatypesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DatatypesWhoseNodeIsExpanded", libraryOther.DatatypesWhoseNodeIsExpanded, library.DatatypesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramsNodeExpanded != libraryOther.IsDiagramsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramsWhoseNodeIsExpanded", libraryOther.DiagramsWhoseNodeIsExpanded, library.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (spechierarchy *SpecHierarchy) GongDiff(stage *Stage, spechierarchyOther *SpecHierarchy) (diffs []string) {
	// insertion point for field diffs
	if spechierarchy.Name != spechierarchyOther.Name {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "Name"))
	}
	if spechierarchy.Identifier != spechierarchyOther.Identifier {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "Identifier"))
	}
	if spechierarchy.Description != spechierarchyOther.Description {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "Description"))
	}
	if spechierarchy.LastChange != spechierarchyOther.LastChange {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "LastChange"))
	}
	if spechierarchy.IsEditable != spechierarchyOther.IsEditable {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "IsEditable"))
	}
	if spechierarchy.IsTableInternal != spechierarchyOther.IsTableInternal {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "IsTableInternal"))
	}
	if spechierarchy.Object != spechierarchyOther.Object {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "Object"))
	}
	if ops := __gong__diffSliceOfPointers(stage, spechierarchy, "Children", spechierarchyOther.Children, spechierarchy.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if spechierarchy.IsChildrenNodeExpanded != spechierarchyOther.IsChildrenNodeExpanded {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "IsChildrenNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, spechierarchy, "ChildrenWhoseNodeIsExpanded", spechierarchyOther.ChildrenWhoseNodeIsExpanded, spechierarchy.ChildrenWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if spechierarchy.ComputedPrefix != spechierarchyOther.ComputedPrefix {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "ComputedPrefix"))
	}
	if spechierarchy.IsExpanded != spechierarchyOther.IsExpanded {
		diffs = append(diffs, spechierarchy.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specobject *SpecObject) GongDiff(stage *Stage, specobjectOther *SpecObject) (diffs []string) {
	// insertion point for field diffs
	if specobject.Name != specobjectOther.Name {
		diffs = append(diffs, specobject.GongMarshallField(stage, "Name"))
	}
	if specobject.Identifier != specobjectOther.Identifier {
		diffs = append(diffs, specobject.GongMarshallField(stage, "Identifier"))
	}
	if specobject.Description != specobjectOther.Description {
		diffs = append(diffs, specobject.GongMarshallField(stage, "Description"))
	}
	if specobject.LastChange != specobjectOther.LastChange {
		diffs = append(diffs, specobject.GongMarshallField(stage, "LastChange"))
	}
	if specobject.Type != specobjectOther.Type {
		diffs = append(diffs, specobject.GongMarshallField(stage, "Type"))
	}
	if specobject.PUID != specobjectOther.PUID {
		diffs = append(diffs, specobject.GongMarshallField(stage, "PUID"))
	}
	if specobject.ChapterName != specobjectOther.ChapterName {
		diffs = append(diffs, specobject.GongMarshallField(stage, "ChapterName"))
	}
	if specobject.Text != specobjectOther.Text {
		diffs = append(diffs, specobject.GongMarshallField(stage, "Text"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specobject, "Values", specobjectOther.Values, specobject.Values); ops != "" {
		diffs = append(diffs, ops)
	}
	if specobject.ComputedPrefix != specobjectOther.ComputedPrefix {
		diffs = append(diffs, specobject.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specobject.IsExpanded != specobjectOther.IsExpanded {
		diffs = append(diffs, specobject.GongMarshallField(stage, "IsExpanded"))
	}
	if specobject.LayoutDirection != specobjectOther.LayoutDirection {
		diffs = append(diffs, specobject.GongMarshallField(stage, "LayoutDirection"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specobjectshape *SpecObjectShape) GongDiff(stage *Stage, specobjectshapeOther *SpecObjectShape) (diffs []string) {
	// insertion point for field diffs
	if specobjectshape.Name != specobjectshapeOther.Name {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Name"))
	}
	if specobjectshape.SpecObject != specobjectshapeOther.SpecObject {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "SpecObject"))
	}
	if specobjectshape.X != specobjectshapeOther.X {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "X"))
	}
	if specobjectshape.Y != specobjectshapeOther.Y {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Y"))
	}
	if specobjectshape.Width != specobjectshapeOther.Width {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Width"))
	}
	if specobjectshape.Height != specobjectshapeOther.Height {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Height"))
	}
	if specobjectshape.IsHidden != specobjectshapeOther.IsHidden {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "IsHidden"))
	}
	if specobjectshape.IsPresentationOverridden != specobjectshapeOther.IsPresentationOverridden {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if specobjectshape.Color != specobjectshapeOther.Color {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Color"))
	}
	if specobjectshape.FillOpacity != specobjectshapeOther.FillOpacity {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "FillOpacity"))
	}
	if specobjectshape.Stroke != specobjectshapeOther.Stroke {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "Stroke"))
	}
	if specobjectshape.StrokeWidth != specobjectshapeOther.StrokeWidth {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if specobjectshape.StrokeOpacity != specobjectshapeOther.StrokeOpacity {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if specobjectshape.StrokeDashArray != specobjectshapeOther.StrokeDashArray {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if specobjectshape.RX != specobjectshapeOther.RX {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "RX"))
	}
	if specobjectshape.FontSize != specobjectshapeOther.FontSize {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "FontSize"))
	}
	if specobjectshape.FontWeight != specobjectshapeOther.FontWeight {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "FontWeight"))
	}
	if specobjectshape.FontColor != specobjectshapeOther.FontColor {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "FontColor"))
	}
	if specobjectshape.IsLayoutDirectionDifferent != specobjectshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, specobjectshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specobjecttype *SpecObjectType) GongDiff(stage *Stage, specobjecttypeOther *SpecObjectType) (diffs []string) {
	// insertion point for field diffs
	if specobjecttype.Name != specobjecttypeOther.Name {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "Name"))
	}
	if specobjecttype.Identifier != specobjecttypeOther.Identifier {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "Identifier"))
	}
	if specobjecttype.Description != specobjecttypeOther.Description {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "Description"))
	}
	if specobjecttype.LastChange != specobjecttypeOther.LastChange {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "LastChange"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specobjecttype, "SpecAttributes", specobjecttypeOther.SpecAttributes, specobjecttype.SpecAttributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if specobjecttype.IsNodeExpanded != specobjecttypeOther.IsNodeExpanded {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "IsNodeExpanded"))
	}
	if specobjecttype.ShowIdentifier != specobjecttypeOther.ShowIdentifier {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "ShowIdentifier"))
	}
	if specobjecttype.ShowName != specobjecttypeOther.ShowName {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "ShowName"))
	}
	if specobjecttype.ShowRelations != specobjecttypeOther.ShowRelations {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "ShowRelations"))
	}
	if specobjecttype.IsHeading != specobjecttypeOther.IsHeading {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "IsHeading"))
	}
	if specobjecttype.ComputedPrefix != specobjecttypeOther.ComputedPrefix {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specobjecttype.IsExpanded != specobjecttypeOther.IsExpanded {
		diffs = append(diffs, specobjecttype.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specrelation *SpecRelation) GongDiff(stage *Stage, specrelationOther *SpecRelation) (diffs []string) {
	// insertion point for field diffs
	if specrelation.Name != specrelationOther.Name {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Name"))
	}
	if specrelation.Identifier != specrelationOther.Identifier {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Identifier"))
	}
	if specrelation.Description != specrelationOther.Description {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Description"))
	}
	if specrelation.LastChange != specrelationOther.LastChange {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "LastChange"))
	}
	if specrelation.Type != specrelationOther.Type {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Type"))
	}
	if specrelation.Source != specrelationOther.Source {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Source"))
	}
	if specrelation.Target != specrelationOther.Target {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "Target"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specrelation, "Values", specrelationOther.Values, specrelation.Values); ops != "" {
		diffs = append(diffs, ops)
	}
	if specrelation.ComputedPrefix != specrelationOther.ComputedPrefix {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specrelation.IsExpanded != specrelationOther.IsExpanded {
		diffs = append(diffs, specrelation.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specrelationshape *SpecRelationShape) GongDiff(stage *Stage, specrelationshapeOther *SpecRelationShape) (diffs []string) {
	// insertion point for field diffs
	if specrelationshape.Name != specrelationshapeOther.Name {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "Name"))
	}
	if specrelationshape.SpecRelation != specrelationshapeOther.SpecRelation {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "SpecRelation"))
	}
	if specrelationshape.Start != specrelationshapeOther.Start {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "Start"))
	}
	if specrelationshape.End != specrelationshapeOther.End {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "End"))
	}
	if specrelationshape.StartRatio != specrelationshapeOther.StartRatio {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "StartRatio"))
	}
	if specrelationshape.EndRatio != specrelationshapeOther.EndRatio {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "EndRatio"))
	}
	if specrelationshape.StartOrientation != specrelationshapeOther.StartOrientation {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "StartOrientation"))
	}
	if specrelationshape.EndOrientation != specrelationshapeOther.EndOrientation {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "EndOrientation"))
	}
	if specrelationshape.CornerOffsetRatio != specrelationshapeOther.CornerOffsetRatio {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if specrelationshape.IsHidden != specrelationshapeOther.IsHidden {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "IsHidden"))
	}
	if specrelationshape.IsPresentationOverridden != specrelationshapeOther.IsPresentationOverridden {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if specrelationshape.Stroke != specrelationshapeOther.Stroke {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "Stroke"))
	}
	if specrelationshape.StrokeWidth != specrelationshapeOther.StrokeWidth {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if specrelationshape.StrokeOpacity != specrelationshapeOther.StrokeOpacity {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if specrelationshape.StrokeDashArray != specrelationshapeOther.StrokeDashArray {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if specrelationshape.FontSize != specrelationshapeOther.FontSize {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "FontSize"))
	}
	if specrelationshape.FontColor != specrelationshapeOther.FontColor {
		diffs = append(diffs, specrelationshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specrelationtype *SpecRelationType) GongDiff(stage *Stage, specrelationtypeOther *SpecRelationType) (diffs []string) {
	// insertion point for field diffs
	if specrelationtype.Name != specrelationtypeOther.Name {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "Name"))
	}
	if specrelationtype.Identifier != specrelationtypeOther.Identifier {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "Identifier"))
	}
	if specrelationtype.Description != specrelationtypeOther.Description {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "Description"))
	}
	if specrelationtype.LastChange != specrelationtypeOther.LastChange {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "LastChange"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specrelationtype, "SpecAttributes", specrelationtypeOther.SpecAttributes, specrelationtype.SpecAttributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if specrelationtype.ComputedPrefix != specrelationtypeOther.ComputedPrefix {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specrelationtype.IsExpanded != specrelationtypeOther.IsExpanded {
		diffs = append(diffs, specrelationtype.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specification *Specification) GongDiff(stage *Stage, specificationOther *Specification) (diffs []string) {
	// insertion point for field diffs
	if specification.Name != specificationOther.Name {
		diffs = append(diffs, specification.GongMarshallField(stage, "Name"))
	}
	if specification.Identifier != specificationOther.Identifier {
		diffs = append(diffs, specification.GongMarshallField(stage, "Identifier"))
	}
	if specification.Description != specificationOther.Description {
		diffs = append(diffs, specification.GongMarshallField(stage, "Description"))
	}
	if specification.LastChange != specificationOther.LastChange {
		diffs = append(diffs, specification.GongMarshallField(stage, "LastChange"))
	}
	if specification.Type != specificationOther.Type {
		diffs = append(diffs, specification.GongMarshallField(stage, "Type"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specification, "Children", specificationOther.Children, specification.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, specification, "Values", specificationOther.Values, specification.Values); ops != "" {
		diffs = append(diffs, ops)
	}
	if specification.IsChildrenNodeExpanded != specificationOther.IsChildrenNodeExpanded {
		diffs = append(diffs, specification.GongMarshallField(stage, "IsChildrenNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specification, "ChildrenWhoseNodeIsExpanded", specificationOther.ChildrenWhoseNodeIsExpanded, specification.ChildrenWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if specification.IsNodeExpanded != specificationOther.IsNodeExpanded {
		diffs = append(diffs, specification.GongMarshallField(stage, "IsNodeExpanded"))
	}
	if specification.IsSelected != specificationOther.IsSelected {
		diffs = append(diffs, specification.GongMarshallField(stage, "IsSelected"))
	}
	if specification.IsWithHeadingNumbering != specificationOther.IsWithHeadingNumbering {
		diffs = append(diffs, specification.GongMarshallField(stage, "IsWithHeadingNumbering"))
	}
	if specification.ComputedPrefix != specificationOther.ComputedPrefix {
		diffs = append(diffs, specification.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specification.IsExpanded != specificationOther.IsExpanded {
		diffs = append(diffs, specification.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (specificationtype *SpecificationType) GongDiff(stage *Stage, specificationtypeOther *SpecificationType) (diffs []string) {
	// insertion point for field diffs
	if specificationtype.Name != specificationtypeOther.Name {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "Name"))
	}
	if specificationtype.Identifier != specificationtypeOther.Identifier {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "Identifier"))
	}
	if specificationtype.Description != specificationtypeOther.Description {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "Description"))
	}
	if specificationtype.LastChange != specificationtypeOther.LastChange {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "LastChange"))
	}
	if ops := __gong__diffSliceOfPointers(stage, specificationtype, "SpecAttributes", specificationtypeOther.SpecAttributes, specificationtype.SpecAttributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if specificationtype.ComputedPrefix != specificationtypeOther.ComputedPrefix {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "ComputedPrefix"))
	}
	if specificationtype.IsExpanded != specificationtypeOther.IsExpanded {
		diffs = append(diffs, specificationtype.GongMarshallField(stage, "IsExpanded"))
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
	case *AttributeDefinition:
		if inst != nil {
			return stage.AttributeDefinitions_reference[inst]
		}
	case *AttributeValue:
		if inst != nil {
			return stage.AttributeValues_reference[inst]
		}
	case *DatatypeDefinition:
		if inst != nil {
			return stage.DatatypeDefinitions_reference[inst]
		}
	case *DiagramReq:
		if inst != nil {
			return stage.DiagramReqs_reference[inst]
		}
	case *EnumValue:
		if inst != nil {
			return stage.EnumValues_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *SpecHierarchy:
		if inst != nil {
			return stage.SpecHierarchys_reference[inst]
		}
	case *SpecObject:
		if inst != nil {
			return stage.SpecObjects_reference[inst]
		}
	case *SpecObjectShape:
		if inst != nil {
			return stage.SpecObjectShapes_reference[inst]
		}
	case *SpecObjectType:
		if inst != nil {
			return stage.SpecObjectTypes_reference[inst]
		}
	case *SpecRelation:
		if inst != nil {
			return stage.SpecRelations_reference[inst]
		}
	case *SpecRelationShape:
		if inst != nil {
			return stage.SpecRelationShapes_reference[inst]
		}
	case *SpecRelationType:
		if inst != nil {
			return stage.SpecRelationTypes_reference[inst]
		}
	case *Specification:
		if inst != nil {
			return stage.Specifications_reference[inst]
		}
	case *SpecificationType:
		if inst != nil {
			return stage.SpecificationTypes_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *AttributeDefinition:
		if ref != nil {
			if inst, ok := stage.AttributeDefinitions_instance[ref]; ok {
				return inst
			}
		}
	case *AttributeValue:
		if ref != nil {
			if inst, ok := stage.AttributeValues_instance[ref]; ok {
				return inst
			}
		}
	case *DatatypeDefinition:
		if ref != nil {
			if inst, ok := stage.DatatypeDefinitions_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramReq:
		if ref != nil {
			if inst, ok := stage.DiagramReqs_instance[ref]; ok {
				return inst
			}
		}
	case *EnumValue:
		if ref != nil {
			if inst, ok := stage.EnumValues_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *SpecHierarchy:
		if ref != nil {
			if inst, ok := stage.SpecHierarchys_instance[ref]; ok {
				return inst
			}
		}
	case *SpecObject:
		if ref != nil {
			if inst, ok := stage.SpecObjects_instance[ref]; ok {
				return inst
			}
		}
	case *SpecObjectShape:
		if ref != nil {
			if inst, ok := stage.SpecObjectShapes_instance[ref]; ok {
				return inst
			}
		}
	case *SpecObjectType:
		if ref != nil {
			if inst, ok := stage.SpecObjectTypes_instance[ref]; ok {
				return inst
			}
		}
	case *SpecRelation:
		if ref != nil {
			if inst, ok := stage.SpecRelations_instance[ref]; ok {
				return inst
			}
		}
	case *SpecRelationShape:
		if ref != nil {
			if inst, ok := stage.SpecRelationShapes_instance[ref]; ok {
				return inst
			}
		}
	case *SpecRelationType:
		if ref != nil {
			if inst, ok := stage.SpecRelationTypes_instance[ref]; ok {
				return inst
			}
		}
	case *Specification:
		if ref != nil {
			if inst, ok := stage.Specifications_instance[ref]; ok {
				return inst
			}
		}
	case *SpecificationType:
		if ref != nil {
			if inst, ok := stage.SpecificationTypes_instance[ref]; ok {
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

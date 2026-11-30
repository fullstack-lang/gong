// generated code - do not edit
package models

import "time"

// CleanSlice is the Stage method that removes unstaged elements from a slice of pointers.
func (stage *Stage) CleanSlice[T GongstructPtr](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if stage.IsStaged(element) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

// CleanPointer is the Stage method that sets the pointer to nil if the referenced element is not staged.
func (stage *Stage) CleanPointer[T GongstructPtr](element *T) (modified bool) {
	var zero T
	if *element == zero {
		return
	}

	if !stage.IsStaged(*element) {
		*element = zero
		modified = true
		return
	}
	return
}

// CleanInterface is the Stage method that sets the interface field to nil if the referenced element is nil, typed-nil, or not staged.
func (stage *Stage) CleanInterface[T any](element *T) (modified bool) {
	if any(*element) == nil {
		return false
	}
	inst, ok := GongUnwrapInterface(*element)
	if !ok || !stage.IsStaged(inst) {
		var zero T
		*element = zero
		return true
	}
	return false
}

// CleanInterfaceSlice is the Stage method that removes nil, typed-nil, and unstaged elements from a slice of interfaces.
func (stage *Stage) CleanInterfaceSlice[T any](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if inst, ok := GongUnwrapInterface(element); ok && stage.IsStaged(inst) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

type GongCleaner interface {
	GongClean(stage *Stage) (modified bool)
}

// insertion point per named struct
// Clean garbage collect unstaged instances that are referenced by AttributeDefinition
func (attributedefinition *AttributeDefinition) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&attributedefinition.Datatype) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AttributeValue
func (attributevalue *AttributeValue) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&attributevalue.EnumValues) || modified
	// insertion point per field
	modified = stage.CleanPointer(&attributevalue.Definition) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DatatypeDefinition
func (datatypedefinition *DatatypeDefinition) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&datatypedefinition.SpecifiedValues) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramReqIF
func (diagramreqif *DiagramReqIF) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagramreqif.SpecObjects) || modified
	modified = stage.CleanSlice(&diagramreqif.SpecObject_Shapes) || modified
	modified = stage.CleanSlice(&diagramreqif.SpecRelations) || modified
	modified = stage.CleanSlice(&diagramreqif.SpecRelation_Shapes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Library
func (library *Library) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&library.SubLibraries) || modified
	modified = stage.CleanSlice(&library.DatatypeDefinitions) || modified
	modified = stage.CleanSlice(&library.SpecObjectTypes) || modified
	modified = stage.CleanSlice(&library.SpecificationTypes) || modified
	modified = stage.CleanSlice(&library.SpecRelationTypes) || modified
	modified = stage.CleanSlice(&library.SpecObjects) || modified
	modified = stage.CleanSlice(&library.SpecRelations) || modified
	modified = stage.CleanSlice(&library.Specifications) || modified
	modified = stage.CleanSlice(&library.Diagrams) || modified
	modified = stage.CleanSlice(&library.SubLibrariesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.SpecificationsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.SpecObjectsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.SpecRelationsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.SpecObjectTypesNodeExpanded) || modified
	modified = stage.CleanSlice(&library.SpecificationTypesExpanded) || modified
	modified = stage.CleanSlice(&library.SpecRelationTypesNodeExpanded) || modified
	modified = stage.CleanSlice(&library.DatatypesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DiagramsWhoseNodeIsExpanded) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecHierarchy
func (spechierarchy *SpecHierarchy) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&spechierarchy.Children) || modified
	modified = stage.CleanSlice(&spechierarchy.ChildrenWhoseNodeIsExpanded) || modified
	// insertion point per field
	modified = stage.CleanPointer(&spechierarchy.Object) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecObject
func (specobject *SpecObject) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specobject.Values) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specobject.Type) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecObjectShape
func (specobjectshape *SpecObjectShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specobjectshape.SpecObject) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecObjectType
func (specobjecttype *SpecObjectType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specobjecttype.SpecAttributes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecRelation
func (specrelation *SpecRelation) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specrelation.Values) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specrelation.Type) || modified
	modified = stage.CleanPointer(&specrelation.Source) || modified
	modified = stage.CleanPointer(&specrelation.Target) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecRelationShape
func (specrelationshape *SpecRelationShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specrelationshape.SpecRelation) || modified
	modified = stage.CleanPointer(&specrelationshape.Start) || modified
	modified = stage.CleanPointer(&specrelationshape.End) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecRelationType
func (specrelationtype *SpecRelationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specrelationtype.SpecAttributes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Specification
func (specification *Specification) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specification.Children) || modified
	modified = stage.CleanSlice(&specification.Values) || modified
	modified = stage.CleanSlice(&specification.ChildrenWhoseNodeIsExpanded) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specification.Type) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecificationType
func (specificationtype *SpecificationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specificationtype.SpecAttributes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by staged elements
func (stage *Stage) Clean() (modified bool) {
	return stage.GongCleanOnce(make(map[any]bool))
}

func (stage *Stage) GongCleanOnce(visited map[any]bool) (modified bool) {
	if visited[stage] {
		return false
	}
	visited[stage] = true
	for _, instance := range stage.GetInstances() {
		if cleaner, ok := any(instance).(GongCleaner); ok {
			modified = cleaner.GongClean(stage) || modified
		}
	}
	stage.SyncReverseInterfaces()
	if modified {
		if stage.probeIF != nil {
			stage.probeIF.AddNotification(time.Now(), "Stage clean generated a modification")
		}
	}
	return
}

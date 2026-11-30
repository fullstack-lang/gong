// generated code - do not edit
package models

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

var (
	__GongSliceTemplate_time__dummyDeclaration time.Duration
	_                                          = __GongSliceTemplate_time__dummyDeclaration
)

// ComputeReverseMaps computes the reverse map, for all intances, for all slice to pointers field
// Its complexity is in O(n)O(p) where p is the number of pointers
func (stage *Stage) ComputeReverseMaps() {
	// insertion point per named struct
	// Compute reverse map for named struct AttributeValue
	// insertion point per field
	stage.AttributeValue_EnumValues_reverseMap = make(map[*EnumValue]*AttributeValue)
	for attributevalue := range stage.AttributeValues {
		_ = attributevalue
		for _, _enumvalue := range attributevalue.EnumValues {
			stage.AttributeValue_EnumValues_reverseMap[_enumvalue] = attributevalue
		}
	}

	// Compute reverse map for named struct DatatypeDefinition
	// insertion point per field
	stage.DatatypeDefinition_SpecifiedValues_reverseMap = make(map[*EnumValue]*DatatypeDefinition)
	for datatypedefinition := range stage.DatatypeDefinitions {
		_ = datatypedefinition
		for _, _enumvalue := range datatypedefinition.SpecifiedValues {
			stage.DatatypeDefinition_SpecifiedValues_reverseMap[_enumvalue] = datatypedefinition
		}
	}

	// Compute reverse map for named struct DiagramReqIF
	// insertion point per field
	stage.DiagramReqIF_SpecObjects_reverseMap = make(map[*SpecObject]*DiagramReqIF)
	for diagramreqif := range stage.DiagramReqIFs {
		_ = diagramreqif
		for _, _specobject := range diagramreqif.SpecObjects {
			stage.DiagramReqIF_SpecObjects_reverseMap[_specobject] = diagramreqif
		}
	}
	stage.DiagramReqIF_SpecObject_Shapes_reverseMap = make(map[*SpecObjectShape]*DiagramReqIF)
	for diagramreqif := range stage.DiagramReqIFs {
		_ = diagramreqif
		for _, _specobjectshape := range diagramreqif.SpecObject_Shapes {
			stage.DiagramReqIF_SpecObject_Shapes_reverseMap[_specobjectshape] = diagramreqif
		}
	}
	stage.DiagramReqIF_SpecRelations_reverseMap = make(map[*SpecRelation]*DiagramReqIF)
	for diagramreqif := range stage.DiagramReqIFs {
		_ = diagramreqif
		for _, _specrelation := range diagramreqif.SpecRelations {
			stage.DiagramReqIF_SpecRelations_reverseMap[_specrelation] = diagramreqif
		}
	}
	stage.DiagramReqIF_SpecRelation_Shapes_reverseMap = make(map[*SpecRelationShape]*DiagramReqIF)
	for diagramreqif := range stage.DiagramReqIFs {
		_ = diagramreqif
		for _, _specrelationshape := range diagramreqif.SpecRelation_Shapes {
			stage.DiagramReqIF_SpecRelation_Shapes_reverseMap[_specrelationshape] = diagramreqif
		}
	}

	// Compute reverse map for named struct Library
	// insertion point per field
	stage.Library_SubLibraries_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibraries {
			stage.Library_SubLibraries_reverseMap[_library] = library
		}
	}
	stage.Library_DatatypeDefinitions_reverseMap = make(map[*DatatypeDefinition]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _datatypedefinition := range library.DatatypeDefinitions {
			stage.Library_DatatypeDefinitions_reverseMap[_datatypedefinition] = library
		}
	}
	stage.Library_SpecObjectTypes_reverseMap = make(map[*SpecObjectType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specobjecttype := range library.SpecObjectTypes {
			stage.Library_SpecObjectTypes_reverseMap[_specobjecttype] = library
		}
	}
	stage.Library_SpecificationTypes_reverseMap = make(map[*SpecificationType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specificationtype := range library.SpecificationTypes {
			stage.Library_SpecificationTypes_reverseMap[_specificationtype] = library
		}
	}
	stage.Library_SpecRelationTypes_reverseMap = make(map[*SpecRelationType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specrelationtype := range library.SpecRelationTypes {
			stage.Library_SpecRelationTypes_reverseMap[_specrelationtype] = library
		}
	}
	stage.Library_SpecObjects_reverseMap = make(map[*SpecObject]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specobject := range library.SpecObjects {
			stage.Library_SpecObjects_reverseMap[_specobject] = library
		}
	}
	stage.Library_SpecRelations_reverseMap = make(map[*SpecRelation]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specrelation := range library.SpecRelations {
			stage.Library_SpecRelations_reverseMap[_specrelation] = library
		}
	}
	stage.Library_Specifications_reverseMap = make(map[*Specification]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specification := range library.Specifications {
			stage.Library_Specifications_reverseMap[_specification] = library
		}
	}
	stage.Library_Diagrams_reverseMap = make(map[*DiagramReqIF]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramreqif := range library.Diagrams {
			stage.Library_Diagrams_reverseMap[_diagramreqif] = library
		}
	}
	stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[_library] = library
		}
	}
	stage.Library_SpecificationsWhoseNodeIsExpanded_reverseMap = make(map[*Specification]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specification := range library.SpecificationsWhoseNodeIsExpanded {
			stage.Library_SpecificationsWhoseNodeIsExpanded_reverseMap[_specification] = library
		}
	}
	stage.Library_SpecObjectsWhoseNodeIsExpanded_reverseMap = make(map[*SpecObject]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specobject := range library.SpecObjectsWhoseNodeIsExpanded {
			stage.Library_SpecObjectsWhoseNodeIsExpanded_reverseMap[_specobject] = library
		}
	}
	stage.Library_SpecRelationsWhoseNodeIsExpanded_reverseMap = make(map[*SpecRelation]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specrelation := range library.SpecRelationsWhoseNodeIsExpanded {
			stage.Library_SpecRelationsWhoseNodeIsExpanded_reverseMap[_specrelation] = library
		}
	}
	stage.Library_SpecObjectTypesNodeExpanded_reverseMap = make(map[*SpecObjectType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specobjecttype := range library.SpecObjectTypesNodeExpanded {
			stage.Library_SpecObjectTypesNodeExpanded_reverseMap[_specobjecttype] = library
		}
	}
	stage.Library_SpecificationTypesExpanded_reverseMap = make(map[*SpecificationType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specificationtype := range library.SpecificationTypesExpanded {
			stage.Library_SpecificationTypesExpanded_reverseMap[_specificationtype] = library
		}
	}
	stage.Library_SpecRelationTypesNodeExpanded_reverseMap = make(map[*SpecRelationType]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _specrelationtype := range library.SpecRelationTypesNodeExpanded {
			stage.Library_SpecRelationTypesNodeExpanded_reverseMap[_specrelationtype] = library
		}
	}
	stage.Library_DatatypesWhoseNodeIsExpanded_reverseMap = make(map[*DatatypeDefinition]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _datatypedefinition := range library.DatatypesWhoseNodeIsExpanded {
			stage.Library_DatatypesWhoseNodeIsExpanded_reverseMap[_datatypedefinition] = library
		}
	}
	stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*DiagramReqIF]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagramreqif := range library.DiagramsWhoseNodeIsExpanded {
			stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[_diagramreqif] = library
		}
	}

	// Compute reverse map for named struct SpecHierarchy
	// insertion point per field
	stage.SpecHierarchy_Children_reverseMap = make(map[*SpecHierarchy]*SpecHierarchy)
	for spechierarchy := range stage.SpecHierarchys {
		_ = spechierarchy
		for _, _spechierarchy := range spechierarchy.Children {
			stage.SpecHierarchy_Children_reverseMap[_spechierarchy] = spechierarchy
		}
	}
	stage.SpecHierarchy_ChildrenWhoseNodeIsExpanded_reverseMap = make(map[*SpecHierarchy]*SpecHierarchy)
	for spechierarchy := range stage.SpecHierarchys {
		_ = spechierarchy
		for _, _spechierarchy := range spechierarchy.ChildrenWhoseNodeIsExpanded {
			stage.SpecHierarchy_ChildrenWhoseNodeIsExpanded_reverseMap[_spechierarchy] = spechierarchy
		}
	}

	// Compute reverse map for named struct SpecObject
	// insertion point per field
	stage.SpecObject_Values_reverseMap = make(map[*AttributeValue]*SpecObject)
	for specobject := range stage.SpecObjects {
		_ = specobject
		for _, _attributevalue := range specobject.Values {
			stage.SpecObject_Values_reverseMap[_attributevalue] = specobject
		}
	}

	// Compute reverse map for named struct SpecObjectType
	// insertion point per field
	stage.SpecObjectType_SpecAttributes_reverseMap = make(map[*AttributeDefinition]*SpecObjectType)
	for specobjecttype := range stage.SpecObjectTypes {
		_ = specobjecttype
		for _, _attributedefinition := range specobjecttype.SpecAttributes {
			stage.SpecObjectType_SpecAttributes_reverseMap[_attributedefinition] = specobjecttype
		}
	}

	// Compute reverse map for named struct SpecRelation
	// insertion point per field
	stage.SpecRelation_Values_reverseMap = make(map[*AttributeValue]*SpecRelation)
	for specrelation := range stage.SpecRelations {
		_ = specrelation
		for _, _attributevalue := range specrelation.Values {
			stage.SpecRelation_Values_reverseMap[_attributevalue] = specrelation
		}
	}

	// Compute reverse map for named struct SpecRelationType
	// insertion point per field
	stage.SpecRelationType_SpecAttributes_reverseMap = make(map[*AttributeDefinition]*SpecRelationType)
	for specrelationtype := range stage.SpecRelationTypes {
		_ = specrelationtype
		for _, _attributedefinition := range specrelationtype.SpecAttributes {
			stage.SpecRelationType_SpecAttributes_reverseMap[_attributedefinition] = specrelationtype
		}
	}

	// Compute reverse map for named struct Specification
	// insertion point per field
	stage.Specification_Children_reverseMap = make(map[*SpecHierarchy]*Specification)
	for specification := range stage.Specifications {
		_ = specification
		for _, _spechierarchy := range specification.Children {
			stage.Specification_Children_reverseMap[_spechierarchy] = specification
		}
	}
	stage.Specification_Values_reverseMap = make(map[*AttributeValue]*Specification)
	for specification := range stage.Specifications {
		_ = specification
		for _, _attributevalue := range specification.Values {
			stage.Specification_Values_reverseMap[_attributevalue] = specification
		}
	}
	stage.Specification_ChildrenWhoseNodeIsExpanded_reverseMap = make(map[*SpecHierarchy]*Specification)
	for specification := range stage.Specifications {
		_ = specification
		for _, _spechierarchy := range specification.ChildrenWhoseNodeIsExpanded {
			stage.Specification_ChildrenWhoseNodeIsExpanded_reverseMap[_spechierarchy] = specification
		}
	}

	// Compute reverse map for named struct SpecificationType
	// insertion point per field
	stage.SpecificationType_SpecAttributes_reverseMap = make(map[*AttributeDefinition]*SpecificationType)
	for specificationtype := range stage.SpecificationTypes {
		_ = specificationtype
		for _, _attributedefinition := range specificationtype.SpecAttributes {
			stage.SpecificationType_SpecAttributes_reverseMap[_attributedefinition] = specificationtype
		}
	}

	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.AttributeDefinitions)

	res = __gong__appendInstances(res, stage.AttributeValues)

	res = __gong__appendInstances(res, stage.DatatypeDefinitions)

	res = __gong__appendInstances(res, stage.DiagramReqIFs)

	res = __gong__appendInstances(res, stage.EnumValues)

	res = __gong__appendInstances(res, stage.Librarys)

	res = __gong__appendInstances(res, stage.SpecHierarchys)

	res = __gong__appendInstances(res, stage.SpecObjects)

	res = __gong__appendInstances(res, stage.SpecObjectShapes)

	res = __gong__appendInstances(res, stage.SpecObjectTypes)

	res = __gong__appendInstances(res, stage.SpecRelations)

	res = __gong__appendInstances(res, stage.SpecRelationShapes)

	res = __gong__appendInstances(res, stage.SpecRelationTypes)

	res = __gong__appendInstances(res, stage.Specifications)

	res = __gong__appendInstances(res, stage.SpecificationTypes)

	return
}

// insertion point per named struct
func (attributedefinition *AttributeDefinition) GongCopy() GongstructIF {
	newInstance := new(AttributeDefinition)
	attributedefinition.GongCopyBasicFields(newInstance)
	return newInstance
}

func (attributevalue *AttributeValue) GongCopy() GongstructIF {
	newInstance := new(AttributeValue)
	attributevalue.GongCopyBasicFields(newInstance)
	return newInstance
}

func (datatypedefinition *DatatypeDefinition) GongCopy() GongstructIF {
	newInstance := new(DatatypeDefinition)
	datatypedefinition.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagramreqif *DiagramReqIF) GongCopy() GongstructIF {
	newInstance := new(DiagramReqIF)
	diagramreqif.GongCopyBasicFields(newInstance)
	return newInstance
}

func (enumvalue *EnumValue) GongCopy() GongstructIF {
	newInstance := new(EnumValue)
	enumvalue.GongCopyBasicFields(newInstance)
	return newInstance
}

func (library *Library) GongCopy() GongstructIF {
	newInstance := new(Library)
	library.GongCopyBasicFields(newInstance)
	return newInstance
}

func (spechierarchy *SpecHierarchy) GongCopy() GongstructIF {
	newInstance := new(SpecHierarchy)
	spechierarchy.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specobject *SpecObject) GongCopy() GongstructIF {
	newInstance := new(SpecObject)
	specobject.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specobjectshape *SpecObjectShape) GongCopy() GongstructIF {
	newInstance := new(SpecObjectShape)
	specobjectshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specobjecttype *SpecObjectType) GongCopy() GongstructIF {
	newInstance := new(SpecObjectType)
	specobjecttype.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specrelation *SpecRelation) GongCopy() GongstructIF {
	newInstance := new(SpecRelation)
	specrelation.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specrelationshape *SpecRelationShape) GongCopy() GongstructIF {
	newInstance := new(SpecRelationShape)
	specrelationshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specrelationtype *SpecRelationType) GongCopy() GongstructIF {
	newInstance := new(SpecRelationType)
	specrelationtype.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specification *Specification) GongCopy() GongstructIF {
	newInstance := new(Specification)
	specification.GongCopyBasicFields(newInstance)
	return newInstance
}

func (specificationtype *SpecificationType) GongCopy() GongstructIF {
	newInstance := new(SpecificationType)
	specificationtype.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (attributedefinition *AttributeDefinition) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, attributedefinition)
}

func (attributevalue *AttributeValue) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, attributevalue)
}

func (datatypedefinition *DatatypeDefinition) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, datatypedefinition)
}

func (diagramreqif *DiagramReqIF) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagramreqif)
}

func (enumvalue *EnumValue) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, enumvalue)
}

func (library *Library) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, library)
}

func (spechierarchy *SpecHierarchy) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, spechierarchy)
}

func (specobject *SpecObject) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specobject)
}

func (specobjectshape *SpecObjectShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specobjectshape)
}

func (specobjecttype *SpecObjectType) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specobjecttype)
}

func (specrelation *SpecRelation) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specrelation)
}

func (specrelationshape *SpecRelationShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specrelationshape)
}

func (specrelationtype *SpecRelationType) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specrelationtype)
}

func (specification *Specification) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specification)
}

func (specificationtype *SpecificationType) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, specificationtype)
}


type GongstructDiffable[T any] interface {
	GongstructPtr
	GongMarshallIdentifier(stage *Stage) string
	GongMarshallUnstaging(stage *Stage) string
	GongMarshallAllFields(stage *Stage) (string, string)
	GongReconstructPointersFromInstances(stage *Stage)
	GongDiff(stage *Stage, other T) []string
}

func computeCommitsForType[T GongstructDiffable[T]](
	stage *Stage,
	stagedInstances map[T]struct{},
	stagedOrder map[T]uint,
	referenceInstances map[T]T,
	referenceOrder *map[T]uint,
	instancesMap map[T]T,
	newInstancesSlice *[]string,
	fieldsEditSlice *[]string,
	deletedInstancesSlice *[]string,
	newInstancesReverseSlice *[]string,
	fieldsEditReverseSlice *[]string,
	deletedInstancesReverseSlice *[]string,
	lenNewInstances *int,
	lenDeletedInstances *int,
	lenModifiedInstances *int,
) {
	var newInstances []T
	var deletedInstances []T

	// parse all staged instances and check if they have a reference
	for instance := range stagedInstances {
		if ref, ok := referenceInstances[instance]; !ok {
			newInstances = append(newInstances, instance)
			*newInstancesSlice = append(*newInstancesSlice, instance.GongMarshallIdentifier(stage))
			if *referenceOrder == nil {
				*referenceOrder = make(map[T]uint)
			}
			(*referenceOrder)[instance] = stagedOrder[instance]
			*newInstancesReverseSlice = append(*newInstancesReverseSlice, instance.GongMarshallUnstaging(stage))
			fieldInitializers, pointersInitializations := instance.GongMarshallAllFields(stage)
			*fieldsEditSlice = append(*fieldsEditSlice, fieldInitializers+pointersInitializations)
		} else {
			stagedOrder[ref] = stagedOrder[instance]
			ref.GongReconstructPointersFromInstances(stage) // reconstruct ref with pointers from the stage
			diffs := instance.GongDiff(stage, ref)
			reverseDiffs := ref.GongDiff(stage, instance)
			if len(diffs) > 0 {
				var fieldsEdit string
				if instance.GetName() != "" {
					fieldsEdit += fmt.Sprintf("\n\t// %s", instance.GetName())
				} else {
					fieldsEdit += "\n\t//"
				}
				for _, diff := range diffs {
					fieldsEdit += diff
				}
				*fieldsEditSlice = append(*fieldsEditSlice, fieldsEdit)
				for _, reverseDiff := range reverseDiffs {
					*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, reverseDiff)
				}
				*lenModifiedInstances++
			}
		}
	}

	// parse all reference instances and check if they are still staged
	for _, ref := range referenceInstances {
		instance := instancesMap[ref] // get the instance corresponding to the reference
		if _, ok := stagedInstances[instance]; !ok { // if the instance is not staged anymore, it means it has been unstaged
			deletedInstances = append(deletedInstances, ref)
			*deletedInstancesSlice = append(*deletedInstancesSlice, ref.GongMarshallUnstaging(stage))
			*deletedInstancesReverseSlice = append(*deletedInstancesReverseSlice, ref.GongMarshallIdentifier(stage))
			fieldInitializers, pointersInitializations := ref.GongMarshallAllFields(stage)
			*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, fieldInitializers+pointersInitializations)
		}
	}

	*lenNewInstances += len(newInstances)
	*lenDeletedInstances += len(deletedInstances)
}

func (stage *Stage) ComputeForwardAndBackwardCommits() {
	var lenNewInstances int
	var lenModifiedInstances int
	var lenDeletedInstances int

	var newInstancesSlice []string
	var fieldsEditSlice []string
	var deletedInstancesSlice []string

	var newInstancesReverseSlice []string
	var fieldsEditReverseSlice []string
	var deletedInstancesReverseSlice []string

	// first clean the staging area to remove non staged instances
	// from pointers fields and slices of pointers fields
	stage.Clean()

	// insertion point per named struct
	computeCommitsForType(
		stage,
		stage.AttributeDefinitions,
		stage.AttributeDefinition_stagedOrder,
		stage.AttributeDefinitions_reference,
		&stage.AttributeDefinitions_referenceOrder,
		stage.AttributeDefinitions_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.AttributeValues,
		stage.AttributeValue_stagedOrder,
		stage.AttributeValues_reference,
		&stage.AttributeValues_referenceOrder,
		stage.AttributeValues_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DatatypeDefinitions,
		stage.DatatypeDefinition_stagedOrder,
		stage.DatatypeDefinitions_reference,
		&stage.DatatypeDefinitions_referenceOrder,
		stage.DatatypeDefinitions_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DiagramReqIFs,
		stage.DiagramReqIF_stagedOrder,
		stage.DiagramReqIFs_reference,
		&stage.DiagramReqIFs_referenceOrder,
		stage.DiagramReqIFs_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.EnumValues,
		stage.EnumValue_stagedOrder,
		stage.EnumValues_reference,
		&stage.EnumValues_referenceOrder,
		stage.EnumValues_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Librarys,
		stage.Library_stagedOrder,
		stage.Librarys_reference,
		&stage.Librarys_referenceOrder,
		stage.Librarys_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecHierarchys,
		stage.SpecHierarchy_stagedOrder,
		stage.SpecHierarchys_reference,
		&stage.SpecHierarchys_referenceOrder,
		stage.SpecHierarchys_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecObjects,
		stage.SpecObject_stagedOrder,
		stage.SpecObjects_reference,
		&stage.SpecObjects_referenceOrder,
		stage.SpecObjects_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecObjectShapes,
		stage.SpecObjectShape_stagedOrder,
		stage.SpecObjectShapes_reference,
		&stage.SpecObjectShapes_referenceOrder,
		stage.SpecObjectShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecObjectTypes,
		stage.SpecObjectType_stagedOrder,
		stage.SpecObjectTypes_reference,
		&stage.SpecObjectTypes_referenceOrder,
		stage.SpecObjectTypes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecRelations,
		stage.SpecRelation_stagedOrder,
		stage.SpecRelations_reference,
		&stage.SpecRelations_referenceOrder,
		stage.SpecRelations_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecRelationShapes,
		stage.SpecRelationShape_stagedOrder,
		stage.SpecRelationShapes_reference,
		&stage.SpecRelationShapes_referenceOrder,
		stage.SpecRelationShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecRelationTypes,
		stage.SpecRelationType_stagedOrder,
		stage.SpecRelationTypes_reference,
		&stage.SpecRelationTypes_referenceOrder,
		stage.SpecRelationTypes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Specifications,
		stage.Specification_stagedOrder,
		stage.Specifications_reference,
		&stage.Specifications_referenceOrder,
		stage.Specifications_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.SpecificationTypes,
		stage.SpecificationType_stagedOrder,
		stage.SpecificationTypes_reference,
		&stage.SpecificationTypes_referenceOrder,
		stage.SpecificationTypes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)

	if lenNewInstances > 0 || lenDeletedInstances > 0 || lenModifiedInstances > 0 {

		// sort the stmt to have reproductible forward/backward commit
		sort.Strings(newInstancesSlice)
		newInstancesStmt := strings.Join(newInstancesSlice, "")
		sort.Strings(fieldsEditSlice)
		fieldsEditStmt := strings.Join(fieldsEditSlice, "")
		sort.Strings(deletedInstancesSlice)
		deletedInstancesStmt := strings.Join(deletedInstancesSlice, "")

		sort.Strings(newInstancesReverseSlice)
		newInstancesReverseStmt := strings.Join(newInstancesReverseSlice, "")
		sort.Strings(fieldsEditReverseSlice)
		fieldsEditReverseStmt := strings.Join(fieldsEditReverseSlice, "")
		sort.Strings(deletedInstancesReverseSlice)
		deletedInstancesReverseStmt := strings.Join(deletedInstancesReverseSlice, "")

		forwardCommit := newInstancesStmt + fieldsEditStmt + deletedInstancesStmt
		forwardCommit += "\n\tstage.Commit()"
		stage.AppendForwardCommit(forwardCommit)

		backwardCommit := deletedInstancesReverseStmt + fieldsEditReverseStmt + newInstancesReverseStmt
		backwardCommit += "\n\tstage.Commit()"
		// append to the end of the backward commits slice
		stage.AppendBackwardCommit(backwardCommit)
		stage.SetModified(true)
	} else {
		stage.SetModified(false)
	}
}

// ComputeReferenceAndOrders will creates a deep copy of each of the staged elements
func (stage *Stage) ComputeReferenceAndOrders() {
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.AttributeDefinitions, &stage.AttributeDefinitions_reference, &stage.AttributeDefinitions_referenceOrder, &stage.AttributeDefinitions_instance)

	__gong__computeReferencePass1(stage, stage.AttributeValues, &stage.AttributeValues_reference, &stage.AttributeValues_referenceOrder, &stage.AttributeValues_instance)

	__gong__computeReferencePass1(stage, stage.DatatypeDefinitions, &stage.DatatypeDefinitions_reference, &stage.DatatypeDefinitions_referenceOrder, &stage.DatatypeDefinitions_instance)

	__gong__computeReferencePass1(stage, stage.DiagramReqIFs, &stage.DiagramReqIFs_reference, &stage.DiagramReqIFs_referenceOrder, &stage.DiagramReqIFs_instance)

	__gong__computeReferencePass1(stage, stage.EnumValues, &stage.EnumValues_reference, &stage.EnumValues_referenceOrder, &stage.EnumValues_instance)

	__gong__computeReferencePass1(stage, stage.Librarys, &stage.Librarys_reference, &stage.Librarys_referenceOrder, &stage.Librarys_instance)

	__gong__computeReferencePass1(stage, stage.SpecHierarchys, &stage.SpecHierarchys_reference, &stage.SpecHierarchys_referenceOrder, &stage.SpecHierarchys_instance)

	__gong__computeReferencePass1(stage, stage.SpecObjects, &stage.SpecObjects_reference, &stage.SpecObjects_referenceOrder, &stage.SpecObjects_instance)

	__gong__computeReferencePass1(stage, stage.SpecObjectShapes, &stage.SpecObjectShapes_reference, &stage.SpecObjectShapes_referenceOrder, &stage.SpecObjectShapes_instance)

	__gong__computeReferencePass1(stage, stage.SpecObjectTypes, &stage.SpecObjectTypes_reference, &stage.SpecObjectTypes_referenceOrder, &stage.SpecObjectTypes_instance)

	__gong__computeReferencePass1(stage, stage.SpecRelations, &stage.SpecRelations_reference, &stage.SpecRelations_referenceOrder, &stage.SpecRelations_instance)

	__gong__computeReferencePass1(stage, stage.SpecRelationShapes, &stage.SpecRelationShapes_reference, &stage.SpecRelationShapes_referenceOrder, &stage.SpecRelationShapes_instance)

	__gong__computeReferencePass1(stage, stage.SpecRelationTypes, &stage.SpecRelationTypes_reference, &stage.SpecRelationTypes_referenceOrder, &stage.SpecRelationTypes_instance)

	__gong__computeReferencePass1(stage, stage.Specifications, &stage.Specifications_reference, &stage.Specifications_referenceOrder, &stage.Specifications_instance)

	__gong__computeReferencePass1(stage, stage.SpecificationTypes, &stage.SpecificationTypes_reference, &stage.SpecificationTypes_referenceOrder, &stage.SpecificationTypes_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.AttributeDefinitions, stage.AttributeDefinitions_reference, stage)

	__gong__computeReferencePass2(stage.AttributeValues, stage.AttributeValues_reference, stage)

	__gong__computeReferencePass2(stage.DatatypeDefinitions, stage.DatatypeDefinitions_reference, stage)

	__gong__computeReferencePass2(stage.DiagramReqIFs, stage.DiagramReqIFs_reference, stage)

	__gong__computeReferencePass2(stage.EnumValues, stage.EnumValues_reference, stage)

	__gong__computeReferencePass2(stage.Librarys, stage.Librarys_reference, stage)

	__gong__computeReferencePass2(stage.SpecHierarchys, stage.SpecHierarchys_reference, stage)

	__gong__computeReferencePass2(stage.SpecObjects, stage.SpecObjects_reference, stage)

	__gong__computeReferencePass2(stage.SpecObjectShapes, stage.SpecObjectShapes_reference, stage)

	__gong__computeReferencePass2(stage.SpecObjectTypes, stage.SpecObjectTypes_reference, stage)

	__gong__computeReferencePass2(stage.SpecRelations, stage.SpecRelations_reference, stage)

	__gong__computeReferencePass2(stage.SpecRelationShapes, stage.SpecRelationShapes_reference, stage)

	__gong__computeReferencePass2(stage.SpecRelationTypes, stage.SpecRelationTypes_reference, stage)

	__gong__computeReferencePass2(stage.Specifications, stage.Specifications_reference, stage)

	__gong__computeReferencePass2(stage.SpecificationTypes, stage.SpecificationTypes_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (attributedefinition *AttributeDefinition) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.AttributeDefinition_stagedOrder, stage.AttributeDefinitions_referenceOrder, attributedefinition, "AttributeDefinition")
}

func (attributevalue *AttributeValue) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.AttributeValue_stagedOrder, stage.AttributeValues_referenceOrder, attributevalue, "AttributeValue")
}

func (datatypedefinition *DatatypeDefinition) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DatatypeDefinition_stagedOrder, stage.DatatypeDefinitions_referenceOrder, datatypedefinition, "DatatypeDefinition")
}

func (diagramreqif *DiagramReqIF) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramReqIF_stagedOrder, stage.DiagramReqIFs_referenceOrder, diagramreqif, "DiagramReqIF")
}

func (enumvalue *EnumValue) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.EnumValue_stagedOrder, stage.EnumValues_referenceOrder, enumvalue, "EnumValue")
}

func (library *Library) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Library_stagedOrder, stage.Librarys_referenceOrder, library, "Library")
}

func (spechierarchy *SpecHierarchy) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecHierarchy_stagedOrder, stage.SpecHierarchys_referenceOrder, spechierarchy, "SpecHierarchy")
}

func (specobject *SpecObject) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecObject_stagedOrder, stage.SpecObjects_referenceOrder, specobject, "SpecObject")
}

func (specobjectshape *SpecObjectShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecObjectShape_stagedOrder, stage.SpecObjectShapes_referenceOrder, specobjectshape, "SpecObjectShape")
}

func (specobjecttype *SpecObjectType) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecObjectType_stagedOrder, stage.SpecObjectTypes_referenceOrder, specobjecttype, "SpecObjectType")
}

func (specrelation *SpecRelation) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecRelation_stagedOrder, stage.SpecRelations_referenceOrder, specrelation, "SpecRelation")
}

func (specrelationshape *SpecRelationShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecRelationShape_stagedOrder, stage.SpecRelationShapes_referenceOrder, specrelationshape, "SpecRelationShape")
}

func (specrelationtype *SpecRelationType) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecRelationType_stagedOrder, stage.SpecRelationTypes_referenceOrder, specrelationtype, "SpecRelationType")
}

func (specification *Specification) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Specification_stagedOrder, stage.Specifications_referenceOrder, specification, "Specification")
}

func (specificationtype *SpecificationType) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.SpecificationType_stagedOrder, stage.SpecificationTypes_referenceOrder, specificationtype, "SpecificationType")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (attributedefinition *AttributeDefinition) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(attributedefinition, attributedefinition.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (attributedefinition *AttributeDefinition) GongGetReferenceIdentifier(stage *Stage) string {
	return attributedefinition.GongGetIdentifier(stage)
}

func (attributevalue *AttributeValue) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(attributevalue, attributevalue.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (attributevalue *AttributeValue) GongGetReferenceIdentifier(stage *Stage) string {
	return attributevalue.GongGetIdentifier(stage)
}

func (datatypedefinition *DatatypeDefinition) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(datatypedefinition, datatypedefinition.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (datatypedefinition *DatatypeDefinition) GongGetReferenceIdentifier(stage *Stage) string {
	return datatypedefinition.GongGetIdentifier(stage)
}

func (diagramreqif *DiagramReqIF) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagramreqif, diagramreqif.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagramreqif *DiagramReqIF) GongGetReferenceIdentifier(stage *Stage) string {
	return diagramreqif.GongGetIdentifier(stage)
}

func (enumvalue *EnumValue) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(enumvalue, enumvalue.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (enumvalue *EnumValue) GongGetReferenceIdentifier(stage *Stage) string {
	return enumvalue.GongGetIdentifier(stage)
}

func (library *Library) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(library, library.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (library *Library) GongGetReferenceIdentifier(stage *Stage) string {
	return library.GongGetIdentifier(stage)
}

func (spechierarchy *SpecHierarchy) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(spechierarchy, spechierarchy.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (spechierarchy *SpecHierarchy) GongGetReferenceIdentifier(stage *Stage) string {
	return spechierarchy.GongGetIdentifier(stage)
}

func (specobject *SpecObject) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specobject, specobject.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specobject *SpecObject) GongGetReferenceIdentifier(stage *Stage) string {
	return specobject.GongGetIdentifier(stage)
}

func (specobjectshape *SpecObjectShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specobjectshape, specobjectshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specobjectshape *SpecObjectShape) GongGetReferenceIdentifier(stage *Stage) string {
	return specobjectshape.GongGetIdentifier(stage)
}

func (specobjecttype *SpecObjectType) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specobjecttype, specobjecttype.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specobjecttype *SpecObjectType) GongGetReferenceIdentifier(stage *Stage) string {
	return specobjecttype.GongGetIdentifier(stage)
}

func (specrelation *SpecRelation) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specrelation, specrelation.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specrelation *SpecRelation) GongGetReferenceIdentifier(stage *Stage) string {
	return specrelation.GongGetIdentifier(stage)
}

func (specrelationshape *SpecRelationShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specrelationshape, specrelationshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specrelationshape *SpecRelationShape) GongGetReferenceIdentifier(stage *Stage) string {
	return specrelationshape.GongGetIdentifier(stage)
}

func (specrelationtype *SpecRelationType) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specrelationtype, specrelationtype.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specrelationtype *SpecRelationType) GongGetReferenceIdentifier(stage *Stage) string {
	return specrelationtype.GongGetIdentifier(stage)
}

func (specification *Specification) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specification, specification.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specification *Specification) GongGetReferenceIdentifier(stage *Stage) string {
	return specification.GongGetIdentifier(stage)
}

func (specificationtype *SpecificationType) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(specificationtype, specificationtype.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (specificationtype *SpecificationType) GongGetReferenceIdentifier(stage *Stage) string {
	return specificationtype.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (attributedefinition *AttributeDefinition) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(attributedefinition.GongGetIdentifier(stage), "AttributeDefinition", attributedefinition.Name)
}

func (attributevalue *AttributeValue) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(attributevalue.GongGetIdentifier(stage), "AttributeValue", attributevalue.Name)
}

func (datatypedefinition *DatatypeDefinition) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(datatypedefinition.GongGetIdentifier(stage), "DatatypeDefinition", datatypedefinition.Name)
}

func (diagramreqif *DiagramReqIF) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagramreqif.GongGetIdentifier(stage), "DiagramReqIF", diagramreqif.Name)
}

func (enumvalue *EnumValue) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(enumvalue.GongGetIdentifier(stage), "EnumValue", enumvalue.Name)
}

func (library *Library) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(library.GongGetIdentifier(stage), "Library", library.Name)
}

func (spechierarchy *SpecHierarchy) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(spechierarchy.GongGetIdentifier(stage), "SpecHierarchy", spechierarchy.Name)
}

func (specobject *SpecObject) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specobject.GongGetIdentifier(stage), "SpecObject", specobject.Name)
}

func (specobjectshape *SpecObjectShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specobjectshape.GongGetIdentifier(stage), "SpecObjectShape", specobjectshape.Name)
}

func (specobjecttype *SpecObjectType) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specobjecttype.GongGetIdentifier(stage), "SpecObjectType", specobjecttype.Name)
}

func (specrelation *SpecRelation) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specrelation.GongGetIdentifier(stage), "SpecRelation", specrelation.Name)
}

func (specrelationshape *SpecRelationShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specrelationshape.GongGetIdentifier(stage), "SpecRelationShape", specrelationshape.Name)
}

func (specrelationtype *SpecRelationType) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specrelationtype.GongGetIdentifier(stage), "SpecRelationType", specrelationtype.Name)
}

func (specification *Specification) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specification.GongGetIdentifier(stage), "Specification", specification.Name)
}

func (specificationtype *SpecificationType) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(specificationtype.GongGetIdentifier(stage), "SpecificationType", specificationtype.Name)
}

// insertion point for unstaging
func (attributedefinition *AttributeDefinition) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(attributedefinition.GongGetReferenceIdentifier(stage))
}

func (attributevalue *AttributeValue) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(attributevalue.GongGetReferenceIdentifier(stage))
}

func (datatypedefinition *DatatypeDefinition) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(datatypedefinition.GongGetReferenceIdentifier(stage))
}

func (diagramreqif *DiagramReqIF) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagramreqif.GongGetReferenceIdentifier(stage))
}

func (enumvalue *EnumValue) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(enumvalue.GongGetReferenceIdentifier(stage))
}

func (library *Library) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(library.GongGetReferenceIdentifier(stage))
}

func (spechierarchy *SpecHierarchy) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(spechierarchy.GongGetReferenceIdentifier(stage))
}

func (specobject *SpecObject) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specobject.GongGetReferenceIdentifier(stage))
}

func (specobjectshape *SpecObjectShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specobjectshape.GongGetReferenceIdentifier(stage))
}

func (specobjecttype *SpecObjectType) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specobjecttype.GongGetReferenceIdentifier(stage))
}

func (specrelation *SpecRelation) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specrelation.GongGetReferenceIdentifier(stage))
}

func (specrelationshape *SpecRelationShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specrelationshape.GongGetReferenceIdentifier(stage))
}

func (specrelationtype *SpecRelationType) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specrelationtype.GongGetReferenceIdentifier(stage))
}

func (specification *Specification) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specification.GongGetReferenceIdentifier(stage))
}

func (specificationtype *SpecificationType) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(specificationtype.GongGetReferenceIdentifier(stage))
}

func GongIntToLetters(number int32) (letters string) {
	number--
	if firstLetter := number / 26; firstLetter > 0 {
		letters += GongIntToLetters(firstLetter)
		letters += string('A' + number%26)
	} else {
		letters += string('A' + number)
	}

	return
}

// GongGenerateReproducibleUUIDv4 creates a deterministic UUIDv4 based on a string and a positive integer.
func GongGenerateReproducibleUUIDv4(seedStr string, seedInt uint64) string {
	// 1. Create a deterministic hash from the inputs using SHA-256
	h := sha256.New()

	// Write the string to the hash
	h.Write([]byte(seedStr))

	// Write the integer to the hash (using BigEndian to ensure consistency across architectures)
	intBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(intBytes, seedInt)
	h.Write(intBytes)

	// 2. Extract the first 16 bytes from our resulting hash
	hashBytes := h.Sum(nil)
	uuid := make([]byte, 16)
	copy(uuid, hashBytes[:16])

	// 3. Set the Version to 4 (0100 in binary)
	// We take the 7th byte, clear the top 4 bits with & 0x0f, and set the top bits to 0100 with | 0x40
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// 4. Set the Variant to RFC4122 (10 in binary)
	// We take the 9th byte, clear the top 2 bits with & 0x3f, and set the top bits to 10 with | 0x80
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	// 5. Format and return the byte array as a standard UUID string
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

func __gong__appendInstances[T interface {
	comparable
	GongstructIF
}](res []GongstructIF, m map[T]struct{}) []GongstructIF {
	for instance := range m {
		res = append(res, instance)
	}
	return res
}

func __gong__getUUID(stage *Stage, instance GongstructIF) string {
	if __gong__, ok := any(instance).(interface{ GongGetUUIDCustom(stage *Stage) string }); ok {
		return __gong__.GongGetUUIDCustom(stage)
	}
	return GongGenerateReproducibleUUIDv4(GongGetGongstructNameFromPointer(instance), uint64(stage.GetOrder(instance)))
}

func __gong__computeReferencePass1[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	staged map[T]struct{},
	ref *map[T]T,
	refOrder *map[T]uint,
	inst *map[T]T,
) {
	*ref = make(map[T]T, len(staged))
	*refOrder = make(map[T]uint, len(staged))
	*inst = make(map[T]T, len(staged))
	for instance := range staged {
		_copy := instance.GongCopy().(T)
		(*ref)[instance] = _copy
		(*inst)[_copy] = instance
		(*refOrder)[_copy] = instance.GongGetOrder(stage)
	}
}

func __gong__computeReferencePass2[T interface {
	comparable
	GongstructIF
	GongReconstructPointersFromReferences(*Stage, T)
}](staged map[T]struct{}, reference map[T]T, stage *Stage) {
	for instance := range staged {
		reference[instance].GongReconstructPointersFromReferences(stage, instance)
	}
}

func __gong__getOrder[T comparable](stagedOrder, refOrder map[T]uint, instance T, typeName string) uint {
	if order, ok := stagedOrder[instance]; ok {
		return order
	}
	if order, ok := refOrder[instance]; ok {
		return order
	}
	log.Printf("instance %p of type %s was not staged and does not have a reference order", any(instance), typeName)
	return 0
}

func __gong__formatIdentifier(s GongstructIF, order uint) string {
	return fmt.Sprintf("__models__%s__%08d_", s.GongGetGongstructName(), order)
}

func __gong__marshallIdentifier(identifier, structName, name string) string {
	decl := strings.ReplaceAll(GongIdentifiersDecls, "{{Identifier}}", identifier)
	decl = strings.ReplaceAll(decl, "{{GeneratedStructName}}", structName)
	return strings.ReplaceAll(decl, "{{GeneratedFieldNameValue}}", __gong__toRawStringLiteral(name))
}

func __gong__marshallUnstaging(identifier string) string {
	return strings.ReplaceAll(GongUnstageStmt, "{{Identifier}}", identifier)
}

// end of template

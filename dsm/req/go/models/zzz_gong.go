// generated code - do not edit
package models

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
)

// can be used for
//
//	days := __gong__abs(int(int(inferedInstance.ComputedDuration.Hours()) / 24))
func __gong__abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

var (
	_ = __gong__abs
	_ = strings.Clone("")
)

type GongMarshallingMode = gong_runtime.GongMarshallingMode

const (
	// the whole stage is generated at each marshall. This is the default
	GongMarshallingNormal = gong_runtime.GongMarshallingNormal

	// only the last commit is append to the marshall file
	GongMarshallingAppendCommit = gong_runtime.GongMarshallingAppendCommit
)

type gongStageNavigationMode = gong_runtime.StageNavigationMode

const (
	GongNavigationModeNormal     = gong_runtime.GongNavigationModeNormal
	GongNavigationModeNavigating = gong_runtime.GongNavigationModeNavigating
)

const (
	GongProbeTreeSidebarSuffix           = gong_runtime.GongProbeTreeSidebarSuffix
	GongProbeNavigationTreeSidebarSuffix = gong_runtime.GongProbeNavigationTreeSidebarSuffix
	GongProbeTableSuffix                 = gong_runtime.GongProbeTableSuffix
	GongProbeNotificationTableSuffix     = gong_runtime.GongProbeNotificationTableSuffix
	GongProbeFormSuffix                  = gong_runtime.GongProbeFormSuffix
	GongProbeSplitSuffix                 = gong_runtime.GongProbeSplitSuffix
	GongProbeLoadSuffix                  = gong_runtime.GongProbeLoadSuffix
)

func (stage *Stage) GetProbeTreeSidebarStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeTreeSidebarSuffix
}

func (stage *Stage) GetProbeNavigationTreeSidebarStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeNavigationTreeSidebarSuffix
}

func (stage *Stage) GetProbeFormStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeFormSuffix
}

func (stage *Stage) GetProbeTableStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeTableSuffix
}

func (stage *Stage) GetProbeNotificationTableStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeNotificationTableSuffix
}

func (stage *Stage) GetProbeSplitStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeSplitSuffix
}

func (stage *Stage) GetProbeLoadStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeLoadSuffix
}

// errUnkownEnum is returns when a value cannot match enum values
var (
	errUnkownEnum = errors.New("unkown enum")
	_             = errUnkownEnum
)

// needed to avoid when fmt package is not needed by generated code
var _ = fmt.Sprintf

// idem for math package when not need by generated code
var _ = math.E

// swagger:ignore
type __void any

// needed for creating set of instances in the stage
var (
	__member __void
	_        = __member
)

// MetaPackageImport represents a package import needed by a meta/diagram file
type MetaPackageImport struct {
	Alias string
	Path  string
}

// Stage enables storage of staged instances
type Stage struct {
	gong_runtime.StageCore

	// insertion point for definition of arrays registering instances
	AttributeDefinitions                map[*AttributeDefinition]struct{}
	AttributeDefinitions_instance       map[*AttributeDefinition]*AttributeDefinition
	AttributeDefinitions_mapString      map[string]*AttributeDefinition
	AttributeDefinitionOrder            uint
	AttributeDefinition_stagedOrder     map[*AttributeDefinition]uint
	AttributeDefinition_orderStaged     map[uint]*AttributeDefinition
	AttributeDefinitions_reference      map[*AttributeDefinition]*AttributeDefinition
	AttributeDefinitions_referenceOrder map[*AttributeDefinition]uint

	// insertion point for slice of pointers maps
	OnAfterAttributeDefinitionCreateCallback GongOnAfterCreateInterface[AttributeDefinition]
	OnAfterAttributeDefinitionUpdateCallback GongOnAfterUpdateInterface[AttributeDefinition]
	OnAfterAttributeDefinitionDeleteCallback GongOnAfterDeleteInterface[AttributeDefinition]

	AttributeValues                map[*AttributeValue]struct{}
	AttributeValues_instance       map[*AttributeValue]*AttributeValue
	AttributeValues_mapString      map[string]*AttributeValue
	AttributeValueOrder            uint
	AttributeValue_stagedOrder     map[*AttributeValue]uint
	AttributeValue_orderStaged     map[uint]*AttributeValue
	AttributeValues_reference      map[*AttributeValue]*AttributeValue
	AttributeValues_referenceOrder map[*AttributeValue]uint

	// insertion point for slice of pointers maps
	AttributeValue_EnumValues_reverseMap map[*EnumValue]*AttributeValue

	OnAfterAttributeValueCreateCallback GongOnAfterCreateInterface[AttributeValue]
	OnAfterAttributeValueUpdateCallback GongOnAfterUpdateInterface[AttributeValue]
	OnAfterAttributeValueDeleteCallback GongOnAfterDeleteInterface[AttributeValue]

	DatatypeDefinitions                map[*DatatypeDefinition]struct{}
	DatatypeDefinitions_instance       map[*DatatypeDefinition]*DatatypeDefinition
	DatatypeDefinitions_mapString      map[string]*DatatypeDefinition
	DatatypeDefinitionOrder            uint
	DatatypeDefinition_stagedOrder     map[*DatatypeDefinition]uint
	DatatypeDefinition_orderStaged     map[uint]*DatatypeDefinition
	DatatypeDefinitions_reference      map[*DatatypeDefinition]*DatatypeDefinition
	DatatypeDefinitions_referenceOrder map[*DatatypeDefinition]uint

	// insertion point for slice of pointers maps
	DatatypeDefinition_SpecifiedValues_reverseMap map[*EnumValue]*DatatypeDefinition

	OnAfterDatatypeDefinitionCreateCallback GongOnAfterCreateInterface[DatatypeDefinition]
	OnAfterDatatypeDefinitionUpdateCallback GongOnAfterUpdateInterface[DatatypeDefinition]
	OnAfterDatatypeDefinitionDeleteCallback GongOnAfterDeleteInterface[DatatypeDefinition]

	DiagramReqs                map[*DiagramReq]struct{}
	DiagramReqs_instance       map[*DiagramReq]*DiagramReq
	DiagramReqs_mapString      map[string]*DiagramReq
	DiagramReqOrder            uint
	DiagramReq_stagedOrder     map[*DiagramReq]uint
	DiagramReq_orderStaged     map[uint]*DiagramReq
	DiagramReqs_reference      map[*DiagramReq]*DiagramReq
	DiagramReqs_referenceOrder map[*DiagramReq]uint

	// insertion point for slice of pointers maps
	DiagramReq_SpecObjects_reverseMap map[*SpecObject]*DiagramReq

	DiagramReq_SpecObject_Shapes_reverseMap map[*SpecObjectShape]*DiagramReq

	DiagramReq_SpecRelations_reverseMap map[*SpecRelation]*DiagramReq

	DiagramReq_SpecRelation_Shapes_reverseMap map[*SpecRelationShape]*DiagramReq

	OnAfterDiagramReqCreateCallback GongOnAfterCreateInterface[DiagramReq]
	OnAfterDiagramReqUpdateCallback GongOnAfterUpdateInterface[DiagramReq]
	OnAfterDiagramReqDeleteCallback GongOnAfterDeleteInterface[DiagramReq]

	EnumValues                map[*EnumValue]struct{}
	EnumValues_instance       map[*EnumValue]*EnumValue
	EnumValues_mapString      map[string]*EnumValue
	EnumValueOrder            uint
	EnumValue_stagedOrder     map[*EnumValue]uint
	EnumValue_orderStaged     map[uint]*EnumValue
	EnumValues_reference      map[*EnumValue]*EnumValue
	EnumValues_referenceOrder map[*EnumValue]uint

	// insertion point for slice of pointers maps
	OnAfterEnumValueCreateCallback GongOnAfterCreateInterface[EnumValue]
	OnAfterEnumValueUpdateCallback GongOnAfterUpdateInterface[EnumValue]
	OnAfterEnumValueDeleteCallback GongOnAfterDeleteInterface[EnumValue]

	Librarys                map[*Library]struct{}
	Librarys_instance       map[*Library]*Library
	Librarys_mapString      map[string]*Library
	LibraryOrder            uint
	Library_stagedOrder     map[*Library]uint
	Library_orderStaged     map[uint]*Library
	Librarys_reference      map[*Library]*Library
	Librarys_referenceOrder map[*Library]uint

	// insertion point for slice of pointers maps
	Library_SubLibraries_reverseMap map[*Library]*Library

	Library_DatatypeDefinitions_reverseMap map[*DatatypeDefinition]*Library

	Library_SpecObjectTypes_reverseMap map[*SpecObjectType]*Library

	Library_SpecificationTypes_reverseMap map[*SpecificationType]*Library

	Library_SpecRelationTypes_reverseMap map[*SpecRelationType]*Library

	Library_SpecObjects_reverseMap map[*SpecObject]*Library

	Library_SpecRelations_reverseMap map[*SpecRelation]*Library

	Library_Specifications_reverseMap map[*Specification]*Library

	Library_Diagrams_reverseMap map[*DiagramReq]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_SpecificationsWhoseNodeIsExpanded_reverseMap map[*Specification]*Library

	Library_SpecObjectsWhoseNodeIsExpanded_reverseMap map[*SpecObject]*Library

	Library_SpecRelationsWhoseNodeIsExpanded_reverseMap map[*SpecRelation]*Library

	Library_SpecObjectTypesNodeExpanded_reverseMap map[*SpecObjectType]*Library

	Library_SpecificationTypesExpanded_reverseMap map[*SpecificationType]*Library

	Library_SpecRelationTypesNodeExpanded_reverseMap map[*SpecRelationType]*Library

	Library_DatatypesWhoseNodeIsExpanded_reverseMap map[*DatatypeDefinition]*Library

	Library_DiagramsWhoseNodeIsExpanded_reverseMap map[*DiagramReq]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	SpecHierarchys                map[*SpecHierarchy]struct{}
	SpecHierarchys_instance       map[*SpecHierarchy]*SpecHierarchy
	SpecHierarchys_mapString      map[string]*SpecHierarchy
	SpecHierarchyOrder            uint
	SpecHierarchy_stagedOrder     map[*SpecHierarchy]uint
	SpecHierarchy_orderStaged     map[uint]*SpecHierarchy
	SpecHierarchys_reference      map[*SpecHierarchy]*SpecHierarchy
	SpecHierarchys_referenceOrder map[*SpecHierarchy]uint

	// insertion point for slice of pointers maps
	SpecHierarchy_Children_reverseMap map[*SpecHierarchy]*SpecHierarchy

	SpecHierarchy_ChildrenWhoseNodeIsExpanded_reverseMap map[*SpecHierarchy]*SpecHierarchy

	OnAfterSpecHierarchyCreateCallback GongOnAfterCreateInterface[SpecHierarchy]
	OnAfterSpecHierarchyUpdateCallback GongOnAfterUpdateInterface[SpecHierarchy]
	OnAfterSpecHierarchyDeleteCallback GongOnAfterDeleteInterface[SpecHierarchy]

	SpecObjects                map[*SpecObject]struct{}
	SpecObjects_instance       map[*SpecObject]*SpecObject
	SpecObjects_mapString      map[string]*SpecObject
	SpecObjectOrder            uint
	SpecObject_stagedOrder     map[*SpecObject]uint
	SpecObject_orderStaged     map[uint]*SpecObject
	SpecObjects_reference      map[*SpecObject]*SpecObject
	SpecObjects_referenceOrder map[*SpecObject]uint

	// insertion point for slice of pointers maps
	SpecObject_Values_reverseMap map[*AttributeValue]*SpecObject

	OnAfterSpecObjectCreateCallback GongOnAfterCreateInterface[SpecObject]
	OnAfterSpecObjectUpdateCallback GongOnAfterUpdateInterface[SpecObject]
	OnAfterSpecObjectDeleteCallback GongOnAfterDeleteInterface[SpecObject]

	SpecObjectShapes                map[*SpecObjectShape]struct{}
	SpecObjectShapes_instance       map[*SpecObjectShape]*SpecObjectShape
	SpecObjectShapes_mapString      map[string]*SpecObjectShape
	SpecObjectShapeOrder            uint
	SpecObjectShape_stagedOrder     map[*SpecObjectShape]uint
	SpecObjectShape_orderStaged     map[uint]*SpecObjectShape
	SpecObjectShapes_reference      map[*SpecObjectShape]*SpecObjectShape
	SpecObjectShapes_referenceOrder map[*SpecObjectShape]uint

	// insertion point for slice of pointers maps
	OnAfterSpecObjectShapeCreateCallback GongOnAfterCreateInterface[SpecObjectShape]
	OnAfterSpecObjectShapeUpdateCallback GongOnAfterUpdateInterface[SpecObjectShape]
	OnAfterSpecObjectShapeDeleteCallback GongOnAfterDeleteInterface[SpecObjectShape]

	SpecObjectTypes                map[*SpecObjectType]struct{}
	SpecObjectTypes_instance       map[*SpecObjectType]*SpecObjectType
	SpecObjectTypes_mapString      map[string]*SpecObjectType
	SpecObjectTypeOrder            uint
	SpecObjectType_stagedOrder     map[*SpecObjectType]uint
	SpecObjectType_orderStaged     map[uint]*SpecObjectType
	SpecObjectTypes_reference      map[*SpecObjectType]*SpecObjectType
	SpecObjectTypes_referenceOrder map[*SpecObjectType]uint

	// insertion point for slice of pointers maps
	SpecObjectType_SpecAttributes_reverseMap map[*AttributeDefinition]*SpecObjectType

	OnAfterSpecObjectTypeCreateCallback GongOnAfterCreateInterface[SpecObjectType]
	OnAfterSpecObjectTypeUpdateCallback GongOnAfterUpdateInterface[SpecObjectType]
	OnAfterSpecObjectTypeDeleteCallback GongOnAfterDeleteInterface[SpecObjectType]

	SpecRelations                map[*SpecRelation]struct{}
	SpecRelations_instance       map[*SpecRelation]*SpecRelation
	SpecRelations_mapString      map[string]*SpecRelation
	SpecRelationOrder            uint
	SpecRelation_stagedOrder     map[*SpecRelation]uint
	SpecRelation_orderStaged     map[uint]*SpecRelation
	SpecRelations_reference      map[*SpecRelation]*SpecRelation
	SpecRelations_referenceOrder map[*SpecRelation]uint

	// insertion point for slice of pointers maps
	SpecRelation_Values_reverseMap map[*AttributeValue]*SpecRelation

	OnAfterSpecRelationCreateCallback GongOnAfterCreateInterface[SpecRelation]
	OnAfterSpecRelationUpdateCallback GongOnAfterUpdateInterface[SpecRelation]
	OnAfterSpecRelationDeleteCallback GongOnAfterDeleteInterface[SpecRelation]

	SpecRelationShapes                map[*SpecRelationShape]struct{}
	SpecRelationShapes_instance       map[*SpecRelationShape]*SpecRelationShape
	SpecRelationShapes_mapString      map[string]*SpecRelationShape
	SpecRelationShapeOrder            uint
	SpecRelationShape_stagedOrder     map[*SpecRelationShape]uint
	SpecRelationShape_orderStaged     map[uint]*SpecRelationShape
	SpecRelationShapes_reference      map[*SpecRelationShape]*SpecRelationShape
	SpecRelationShapes_referenceOrder map[*SpecRelationShape]uint

	// insertion point for slice of pointers maps
	OnAfterSpecRelationShapeCreateCallback GongOnAfterCreateInterface[SpecRelationShape]
	OnAfterSpecRelationShapeUpdateCallback GongOnAfterUpdateInterface[SpecRelationShape]
	OnAfterSpecRelationShapeDeleteCallback GongOnAfterDeleteInterface[SpecRelationShape]

	SpecRelationTypes                map[*SpecRelationType]struct{}
	SpecRelationTypes_instance       map[*SpecRelationType]*SpecRelationType
	SpecRelationTypes_mapString      map[string]*SpecRelationType
	SpecRelationTypeOrder            uint
	SpecRelationType_stagedOrder     map[*SpecRelationType]uint
	SpecRelationType_orderStaged     map[uint]*SpecRelationType
	SpecRelationTypes_reference      map[*SpecRelationType]*SpecRelationType
	SpecRelationTypes_referenceOrder map[*SpecRelationType]uint

	// insertion point for slice of pointers maps
	SpecRelationType_SpecAttributes_reverseMap map[*AttributeDefinition]*SpecRelationType

	OnAfterSpecRelationTypeCreateCallback GongOnAfterCreateInterface[SpecRelationType]
	OnAfterSpecRelationTypeUpdateCallback GongOnAfterUpdateInterface[SpecRelationType]
	OnAfterSpecRelationTypeDeleteCallback GongOnAfterDeleteInterface[SpecRelationType]

	Specifications                map[*Specification]struct{}
	Specifications_instance       map[*Specification]*Specification
	Specifications_mapString      map[string]*Specification
	SpecificationOrder            uint
	Specification_stagedOrder     map[*Specification]uint
	Specification_orderStaged     map[uint]*Specification
	Specifications_reference      map[*Specification]*Specification
	Specifications_referenceOrder map[*Specification]uint

	// insertion point for slice of pointers maps
	Specification_Children_reverseMap map[*SpecHierarchy]*Specification

	Specification_Values_reverseMap map[*AttributeValue]*Specification

	Specification_ChildrenWhoseNodeIsExpanded_reverseMap map[*SpecHierarchy]*Specification

	OnAfterSpecificationCreateCallback GongOnAfterCreateInterface[Specification]
	OnAfterSpecificationUpdateCallback GongOnAfterUpdateInterface[Specification]
	OnAfterSpecificationDeleteCallback GongOnAfterDeleteInterface[Specification]

	SpecificationTypes                map[*SpecificationType]struct{}
	SpecificationTypes_instance       map[*SpecificationType]*SpecificationType
	SpecificationTypes_mapString      map[string]*SpecificationType
	SpecificationTypeOrder            uint
	SpecificationType_stagedOrder     map[*SpecificationType]uint
	SpecificationType_orderStaged     map[uint]*SpecificationType
	SpecificationTypes_reference      map[*SpecificationType]*SpecificationType
	SpecificationTypes_referenceOrder map[*SpecificationType]uint

	// insertion point for slice of pointers maps
	SpecificationType_SpecAttributes_reverseMap map[*AttributeDefinition]*SpecificationType

	OnAfterSpecificationTypeCreateCallback GongOnAfterCreateInterface[SpecificationType]
	OnAfterSpecificationTypeUpdateCallback GongOnAfterUpdateInterface[SpecificationType]
	OnAfterSpecificationTypeDeleteCallback GongOnAfterDeleteInterface[SpecificationType]

	BackRepo GongBackRepoInterface

	// if set will be called before each commit to the back repo
	OnInitCommitCallback          GongOnInitCommitInterface
	OnInitCommitFromFrontCallback GongOnInitCommitInterface
	OnInitCommitFromBackCallback  GongOnInitCommitInterface

	// store the number of instance per gongstruct
	Map_GongStructName_InstancesNb map[string]int

	// store meta package import
	MetaPackageImportPath  string
	MetaPackageImportAlias string
	MetaPackageImports     []*MetaPackageImport

	// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
	// map to enable docLink renaming when an identifier is renamed
	Map_DocLink_Renaming map[string]GONG__Identifier
	// the to be removed stops here

	// store the stage order of each instance in order to
	// preserve this order when serializing them
	// insertion point for order fields declaration
	// end of insertion point

	// GongUnmarshallers is the registry of all model unmarshallers
	GongUnmarshallers map[string]GongModelUnmarshaller

	// probeIF is the interface to the probe that allows log
	// commit event to the probe
	probeIF GongProbeIF
}

type GongStage = Stage

// RegisterBeforeCommit adds a hook that runs before the commit happens
func (s *Stage) RegisterBeforeCommit(hook func(stage *Stage)) {
	s.StageCore.RegisterBeforeCommitHook(func() { hook(s) })
}

// RegisterAfterCommit adds a hook that runs after the commit succeeds
func (s *Stage) RegisterAfterCommit(hook func(stage *Stage)) {
	s.StageCore.RegisterAfterCommitHook(func() { hook(s) })
}

// ApplyBackwardCommit applies the commit before the current one
func (stage *Stage) ApplyBackwardCommit() error {
	return stage.StageCore.ApplyBackwardCommit(stage.ParseAstString, stage.ComputeReferenceAndOrders)
}

// ApplyForwardCommit applies the commit after the current one
func (stage *Stage) ApplyForwardCommit() error {
	return stage.StageCore.ApplyForwardCommit(stage.ParseAstString, stage.ComputeReferenceAndOrders)
}

// ResetHard removes the more recent
// commitsBehind forward/backward Commits from the
// stage
func (stage *Stage) ResetHard() {
	stage.StageCore.ResetHardCore()

	stage.ComputeInstancesNb()
	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()

	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

// Squash removes all commits and marshals the stage as a single commit
func (stage *Stage) Squash() {
	stage.Clean()
	stage.GongSquashSubStages(make(map[any]bool))
	stage.StageCore.SquashCore()

	// insertion point for clear references
	__gong__clearReferences(&stage.AttributeDefinitions_reference, &stage.AttributeDefinitions_instance, &stage.AttributeDefinitions_referenceOrder)

	__gong__clearReferences(&stage.AttributeValues_reference, &stage.AttributeValues_instance, &stage.AttributeValues_referenceOrder)

	__gong__clearReferences(&stage.DatatypeDefinitions_reference, &stage.DatatypeDefinitions_instance, &stage.DatatypeDefinitions_referenceOrder)

	__gong__clearReferences(&stage.DiagramReqs_reference, &stage.DiagramReqs_instance, &stage.DiagramReqs_referenceOrder)

	__gong__clearReferences(&stage.EnumValues_reference, &stage.EnumValues_instance, &stage.EnumValues_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.SpecHierarchys_reference, &stage.SpecHierarchys_instance, &stage.SpecHierarchys_referenceOrder)

	__gong__clearReferences(&stage.SpecObjects_reference, &stage.SpecObjects_instance, &stage.SpecObjects_referenceOrder)

	__gong__clearReferences(&stage.SpecObjectShapes_reference, &stage.SpecObjectShapes_instance, &stage.SpecObjectShapes_referenceOrder)

	__gong__clearReferences(&stage.SpecObjectTypes_reference, &stage.SpecObjectTypes_instance, &stage.SpecObjectTypes_referenceOrder)

	__gong__clearReferences(&stage.SpecRelations_reference, &stage.SpecRelations_instance, &stage.SpecRelations_referenceOrder)

	__gong__clearReferences(&stage.SpecRelationShapes_reference, &stage.SpecRelationShapes_instance, &stage.SpecRelationShapes_referenceOrder)

	__gong__clearReferences(&stage.SpecRelationTypes_reference, &stage.SpecRelationTypes_instance, &stage.SpecRelationTypes_referenceOrder)

	__gong__clearReferences(&stage.Specifications_reference, &stage.Specifications_instance, &stage.Specifications_referenceOrder)

	__gong__clearReferences(&stage.SpecificationTypes_reference, &stage.SpecificationTypes_instance, &stage.SpecificationTypes_referenceOrder)

	stage.ComputeInstancesNb()
	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()

	stage.StageCore.EndSquash()

	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

// GongSquashSubStages clears history and references across coordinated sub-stages
func (stage *Stage) GongSquashSubStages(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
}

// GongSquashSubStage clears history and references on this stage as a sub-stage of a parent Squash
func (stage *Stage) GongSquashSubStage(visited map[any]bool) {
	if visited[stage] {
		return
	}
	stage.GongSquashSubStages(visited)
	stage.StageCore.SquashCore()
	// insertion point for clear references
	__gong__clearReferences(&stage.AttributeDefinitions_reference, &stage.AttributeDefinitions_instance, &stage.AttributeDefinitions_referenceOrder)

	__gong__clearReferences(&stage.AttributeValues_reference, &stage.AttributeValues_instance, &stage.AttributeValues_referenceOrder)

	__gong__clearReferences(&stage.DatatypeDefinitions_reference, &stage.DatatypeDefinitions_instance, &stage.DatatypeDefinitions_referenceOrder)

	__gong__clearReferences(&stage.DiagramReqs_reference, &stage.DiagramReqs_instance, &stage.DiagramReqs_referenceOrder)

	__gong__clearReferences(&stage.EnumValues_reference, &stage.EnumValues_instance, &stage.EnumValues_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.SpecHierarchys_reference, &stage.SpecHierarchys_instance, &stage.SpecHierarchys_referenceOrder)

	__gong__clearReferences(&stage.SpecObjects_reference, &stage.SpecObjects_instance, &stage.SpecObjects_referenceOrder)

	__gong__clearReferences(&stage.SpecObjectShapes_reference, &stage.SpecObjectShapes_instance, &stage.SpecObjectShapes_referenceOrder)

	__gong__clearReferences(&stage.SpecObjectTypes_reference, &stage.SpecObjectTypes_instance, &stage.SpecObjectTypes_referenceOrder)

	__gong__clearReferences(&stage.SpecRelations_reference, &stage.SpecRelations_instance, &stage.SpecRelations_referenceOrder)

	__gong__clearReferences(&stage.SpecRelationShapes_reference, &stage.SpecRelationShapes_instance, &stage.SpecRelationShapes_referenceOrder)

	__gong__clearReferences(&stage.SpecRelationTypes_reference, &stage.SpecRelationTypes_instance, &stage.SpecRelationTypes_referenceOrder)

	__gong__clearReferences(&stage.Specifications_reference, &stage.Specifications_instance, &stage.Specifications_referenceOrder)

	__gong__clearReferences(&stage.SpecificationTypes_reference, &stage.SpecificationTypes_instance, &stage.SpecificationTypes_referenceOrder)

	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	stage.StageCore.EndSquash()
}

// GongCompactForSquash compacts local instance orders and prunes unreferenced tombstones
func (stage *Stage) GongCompactForSquash(visited map[any]bool, keepExportIdents map[string]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.PruneKnownExports(keepExportIdents)
	// insertion point for compacting orders
	__gong__compactStructOrders(stage, stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder, stage.AttributeDefinition_orderStaged, &stage.AttributeDefinitionOrder, "req", "AttributeDefinition", keepExportIdents)

	__gong__compactStructOrders(stage, stage.AttributeValues, stage.AttributeValue_stagedOrder, stage.AttributeValue_orderStaged, &stage.AttributeValueOrder, "req", "AttributeValue", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder, stage.DatatypeDefinition_orderStaged, &stage.DatatypeDefinitionOrder, "req", "DatatypeDefinition", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramReqs, stage.DiagramReq_stagedOrder, stage.DiagramReq_orderStaged, &stage.DiagramReqOrder, "req", "DiagramReq", keepExportIdents)

	__gong__compactStructOrders(stage, stage.EnumValues, stage.EnumValue_stagedOrder, stage.EnumValue_orderStaged, &stage.EnumValueOrder, "req", "EnumValue", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "req", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder, stage.SpecHierarchy_orderStaged, &stage.SpecHierarchyOrder, "req", "SpecHierarchy", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecObjects, stage.SpecObject_stagedOrder, stage.SpecObject_orderStaged, &stage.SpecObjectOrder, "req", "SpecObject", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder, stage.SpecObjectShape_orderStaged, &stage.SpecObjectShapeOrder, "req", "SpecObjectShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder, stage.SpecObjectType_orderStaged, &stage.SpecObjectTypeOrder, "req", "SpecObjectType", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecRelations, stage.SpecRelation_stagedOrder, stage.SpecRelation_orderStaged, &stage.SpecRelationOrder, "req", "SpecRelation", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder, stage.SpecRelationShape_orderStaged, &stage.SpecRelationShapeOrder, "req", "SpecRelationShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder, stage.SpecRelationType_orderStaged, &stage.SpecRelationTypeOrder, "req", "SpecRelationType", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Specifications, stage.Specification_stagedOrder, stage.Specification_orderStaged, &stage.SpecificationOrder, "req", "Specification", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SpecificationTypes, stage.SpecificationType_stagedOrder, stage.SpecificationType_orderStaged, &stage.SpecificationTypeOrder, "req", "SpecificationType", keepExportIdents)

	stage.ResetMapStrings()
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
}

// SyncReverseInterfaces wires reverse Multi-DSM interface fields on imported stage instances
func (stage *Stage) SyncReverseInterfaces() {
	stage.GongSyncReverseInterfacesOnce(make(map[any]bool))
}

func (stage *Stage) GongSyncReverseInterfacesOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
}

// recomputeOrders recomputes the next order for each struct
// this is necessary because the order might have been incremented
// during the commits that have been discarded
// insertion point for max order recomputation
func (stage *Stage) recomputeOrders() {
	// insertion point for max order recomputation
	stage.AttributeDefinitionOrder = __gong__recomputeOrder(stage, stage.AttributeDefinition_stagedOrder)

	stage.AttributeValueOrder = __gong__recomputeOrder(stage, stage.AttributeValue_stagedOrder)

	stage.DatatypeDefinitionOrder = __gong__recomputeOrder(stage, stage.DatatypeDefinition_stagedOrder)

	stage.DiagramReqOrder = __gong__recomputeOrder(stage, stage.DiagramReq_stagedOrder)

	stage.EnumValueOrder = __gong__recomputeOrder(stage, stage.EnumValue_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.SpecHierarchyOrder = __gong__recomputeOrder(stage, stage.SpecHierarchy_stagedOrder)

	stage.SpecObjectOrder = __gong__recomputeOrder(stage, stage.SpecObject_stagedOrder)

	stage.SpecObjectShapeOrder = __gong__recomputeOrder(stage, stage.SpecObjectShape_stagedOrder)

	stage.SpecObjectTypeOrder = __gong__recomputeOrder(stage, stage.SpecObjectType_stagedOrder)

	stage.SpecRelationOrder = __gong__recomputeOrder(stage, stage.SpecRelation_stagedOrder)

	stage.SpecRelationShapeOrder = __gong__recomputeOrder(stage, stage.SpecRelationShape_stagedOrder)

	stage.SpecRelationTypeOrder = __gong__recomputeOrder(stage, stage.SpecRelationType_stagedOrder)

	stage.SpecificationOrder = __gong__recomputeOrder(stage, stage.Specification_stagedOrder)

	stage.SpecificationTypeOrder = __gong__recomputeOrder(stage, stage.SpecificationType_stagedOrder)

	// end of insertion point for max order recomputation
}

func (stage *Stage) SetProbeIF(probeIF GongProbeIF) {
	stage.probeIF = probeIF
}

func (stage *Stage) GetProbeIF() GongProbeIF {
	if stage.probeIF == nil {
		return nil
	}

	return stage.probeIF
}

// insertion point for stage ops
func (*AttributeDefinition) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder)
}

func (*AttributeDefinition) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AttributeDefinition_orderStaged[order]
}

func (*AttributeDefinition) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AttributeDefinitions_mapString
}

func (*AttributeDefinition) GongGetInstancesSet(stage *Stage) any {
	return &stage.AttributeDefinitions
}

func (*AttributeDefinition) GongNewInstance() any {
	return new(AttributeDefinition)
}

func (*AttributeValue) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AttributeValues, stage.AttributeValue_stagedOrder)
}

func (*AttributeValue) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AttributeValue_orderStaged[order]
}

func (*AttributeValue) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AttributeValues_mapString
}

func (*AttributeValue) GongGetInstancesSet(stage *Stage) any {
	return &stage.AttributeValues
}

func (*AttributeValue) GongNewInstance() any {
	return new(AttributeValue)
}

func (*DatatypeDefinition) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder)
}

func (*DatatypeDefinition) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DatatypeDefinition_orderStaged[order]
}

func (*DatatypeDefinition) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DatatypeDefinitions_mapString
}

func (*DatatypeDefinition) GongGetInstancesSet(stage *Stage) any {
	return &stage.DatatypeDefinitions
}

func (*DatatypeDefinition) GongNewInstance() any {
	return new(DatatypeDefinition)
}

func (*DiagramReq) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramReqs, stage.DiagramReq_stagedOrder)
}

func (*DiagramReq) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramReq_orderStaged[order]
}

func (*DiagramReq) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramReqs_mapString
}

func (*DiagramReq) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramReqs
}

func (*DiagramReq) GongNewInstance() any {
	return new(DiagramReq)
}

func (*EnumValue) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.EnumValues, stage.EnumValue_stagedOrder)
}

func (*EnumValue) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.EnumValue_orderStaged[order]
}

func (*EnumValue) GongGetInstancesMapByName(stage *Stage) any {
	return stage.EnumValues_mapString
}

func (*EnumValue) GongGetInstancesSet(stage *Stage) any {
	return &stage.EnumValues
}

func (*EnumValue) GongNewInstance() any {
	return new(EnumValue)
}

func (*Library) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Librarys, stage.Library_stagedOrder)
}

func (*Library) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Library_orderStaged[order]
}

func (*Library) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Librarys_mapString
}

func (*Library) GongGetInstancesSet(stage *Stage) any {
	return &stage.Librarys
}

func (*Library) GongNewInstance() any {
	return new(Library)
}

func (*SpecHierarchy) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder)
}

func (*SpecHierarchy) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecHierarchy_orderStaged[order]
}

func (*SpecHierarchy) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecHierarchys_mapString
}

func (*SpecHierarchy) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecHierarchys
}

func (*SpecHierarchy) GongNewInstance() any {
	return new(SpecHierarchy)
}

func (*SpecObject) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecObjects, stage.SpecObject_stagedOrder)
}

func (*SpecObject) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecObject_orderStaged[order]
}

func (*SpecObject) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecObjects_mapString
}

func (*SpecObject) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecObjects
}

func (*SpecObject) GongNewInstance() any {
	return new(SpecObject)
}

func (*SpecObjectShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder)
}

func (*SpecObjectShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecObjectShape_orderStaged[order]
}

func (*SpecObjectShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecObjectShapes_mapString
}

func (*SpecObjectShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecObjectShapes
}

func (*SpecObjectShape) GongNewInstance() any {
	return new(SpecObjectShape)
}

func (*SpecObjectType) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder)
}

func (*SpecObjectType) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecObjectType_orderStaged[order]
}

func (*SpecObjectType) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecObjectTypes_mapString
}

func (*SpecObjectType) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecObjectTypes
}

func (*SpecObjectType) GongNewInstance() any {
	return new(SpecObjectType)
}

func (*SpecRelation) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecRelations, stage.SpecRelation_stagedOrder)
}

func (*SpecRelation) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecRelation_orderStaged[order]
}

func (*SpecRelation) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecRelations_mapString
}

func (*SpecRelation) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecRelations
}

func (*SpecRelation) GongNewInstance() any {
	return new(SpecRelation)
}

func (*SpecRelationShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder)
}

func (*SpecRelationShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecRelationShape_orderStaged[order]
}

func (*SpecRelationShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecRelationShapes_mapString
}

func (*SpecRelationShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecRelationShapes
}

func (*SpecRelationShape) GongNewInstance() any {
	return new(SpecRelationShape)
}

func (*SpecRelationType) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder)
}

func (*SpecRelationType) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecRelationType_orderStaged[order]
}

func (*SpecRelationType) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecRelationTypes_mapString
}

func (*SpecRelationType) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecRelationTypes
}

func (*SpecRelationType) GongNewInstance() any {
	return new(SpecRelationType)
}

func (*Specification) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Specifications, stage.Specification_stagedOrder)
}

func (*Specification) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Specification_orderStaged[order]
}

func (*Specification) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Specifications_mapString
}

func (*Specification) GongGetInstancesSet(stage *Stage) any {
	return &stage.Specifications
}

func (*Specification) GongNewInstance() any {
	return new(Specification)
}

func (*SpecificationType) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SpecificationTypes, stage.SpecificationType_stagedOrder)
}

func (*SpecificationType) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SpecificationType_orderStaged[order]
}

func (*SpecificationType) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SpecificationTypes_mapString
}

func (*SpecificationType) GongGetInstancesSet(stage *Stage) any {
	return &stage.SpecificationTypes
}

func (*SpecificationType) GongNewInstance() any {
	return new(SpecificationType)
}


// GetInstancesByOrder is the Stage method returning a slice of generic pointers to gongstructs
// ordered by their order in the stage.
func (stage *Stage) GetInstancesByOrder[T GongstructPtr]() (res []T) {
	if stage == nil {
		return nil
	}
	var t T
	return t.GongGetInstancesByOrder(stage).([]T)
}

func __gong__getStructInstancesByOrder[T GongstructPtr](set map[T]struct{}, order map[T]uint) (res []T) {
	orderedSet := []T{}
	for instance := range set {
		orderedSet = append(orderedSet, instance)
	}
	sort.Slice(orderedSet[:], func(i, j int) bool {
		instancei := orderedSet[i]
		instancej := orderedSet[j]
		i_order, oki := order[instancei]
		j_order, okj := order[instancej]
		if !oki || !okj {
			log.Fatalf("getStructInstancesByOrder: pointer not found")
		}
		return i_order < j_order
	})

	res = append(res, orderedSet...)

	return
}

func __gong__castSlice[T any, S any](s []S) []T {
	res := make([]T, len(s))
	for i, v := range s {
		res[i] = any(v).(T)
	}
	return res
}

func __gong__stage[T comparable](
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	order *uint,
	mapString map[string]T,
	instance T,
	name string,
) {
	if _, ok := instances[instance]; !ok {
		instances[instance] = struct{}{}
		stagedOrder[instance] = *order
		orderStaged[*order] = instance
		*order++
	}
	mapString[name] = instance
}

func __gong__stagePreserveOrder[T comparable](
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	currentOrder *uint,
	mapString map[string]T,
	instance T,
	order uint,
	name string,
) {
	if _, ok := instances[instance]; !ok {
		instances[instance] = struct{}{}
		if order > *currentOrder {
			*currentOrder = order
		}
		stagedOrder[instance] = order
		orderStaged[order] = instance
		*currentOrder++
	}
	mapString[name] = instance
}

func __gong__unstage[T comparable](
	instances map[T]struct{},
	mapString map[string]T,
	instance T,
	name string,
) {
	delete(instances, instance)
	delete(mapString, name)
}

func __gong__recomputeOrder[T comparable](stage *Stage, stagedOrder map[T]uint) uint {
	var maxOrder uint
	var found bool
	for inst, order := range stagedOrder {
		if stage != nil && stage.IsExternalInstance(inst) {
			continue
		}
		if !found || order > maxOrder {
			maxOrder = order
			found = true
		}
	}
	if found {
		return maxOrder + 1
	}
	return 0
}

// RecomputeOrders recomputes the next order counters for all GongStructs on stage
func (stage *Stage) RecomputeOrders() {
	stage.recomputeOrders()
}

func __gong__rebuildMapString[T interface {
	comparable
	GetName() string
}](staged map[T]struct{}, mapString *map[string]T) {
	*mapString = make(map[string]T, len(staged))
	for instance := range staged {
		(*mapString)[instance.GetName()] = instance
	}
}

func __gong__clearReferences[T comparable](ref *map[T]T, inst *map[T]T, refOrder *map[T]uint) {
	*ref = make(map[T]T)
	*inst = make(map[T]T)
	*refOrder = make(map[T]uint)
}

func __gong__compactStructOrders[T comparable](
	stage *Stage,
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	nextOrder *uint,
	dirAlias string,
	structName string,
	keepExportIdents map[string]bool,
) {
	ordered := make([]T, 0, len(instances))
	for inst := range instances {
		ordered = append(ordered, inst)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return stagedOrder[ordered[i]] < stagedOrder[ordered[j]]
	})
	clear(stagedOrder)
	clear(orderStaged)
	usedOrders := make(map[uint]bool)

	defaultPrefix := "E__" + dirAlias + "__" + structName + "_"
	for _, inst := range ordered {
		if stage.IsExternalInstance(inst) {
			continue
		}
		if exp := stage.GetInstanceExportIdent(inst); exp != "" {
			if keepExportIdents != nil && keepExportIdents[exp] {
				if ord, err := gong_runtime.ExtractMiddleUint(exp); err == nil {
					stagedOrder[inst] = ord
					orderStaged[ord] = inst
					usedOrders[ord] = true
				}
				continue
			}
			if strings.HasPrefix(exp, defaultPrefix) {
				stage.SetInstanceExportIdent(inst, "")
			}
		}
	}

	var cursor uint
	for _, inst := range ordered {
		if stage.IsExternalInstance(inst) {
			continue
		}
		if _, already := stagedOrder[inst]; already {
			continue
		}
		for usedOrders[cursor] {
			cursor++
		}
		stagedOrder[inst] = cursor
		orderStaged[cursor] = inst
		usedOrders[cursor] = true
		cursor++
	}

	var maxOrd uint
	var hasAny bool
	for _, ord := range stagedOrder {
		if !hasAny || ord > maxOrd {
			maxOrd = ord
			hasAny = true
		}
	}
	if hasAny {
		*nextOrder = maxOrd + 1
	} else {
		*nextOrder = 0
	}

	extCursor := *nextOrder + 1000000
	for _, inst := range ordered {
		if !stage.IsExternalInstance(inst) {
			continue
		}
		stagedOrder[inst] = extCursor
		orderStaged[extCursor] = inst
		extCursor++
	}
}

// HasLocalInstances reports whether stage contains at least one non-external staged instance
func (stage *Stage) HasLocalInstances() bool {
	for _, inst := range stage.GetInstances() {
		if !stage.IsExternalInstance(inst) {
			return true
		}
	}
	return false
}

func __gong__resetStageType[T comparable](staged *map[T]struct{}, mapString *map[string]T, stagedOrder *map[T]uint, order *uint) {
	*staged = make(map[T]struct{})
	*mapString = make(map[string]T)
	*stagedOrder = make(map[T]uint)
	*order = 0
}

func (stage *Stage) GetType() string {
	return "github.com/fullstack-lang/gong/dsm/req/go/models"
}

type GONG__Identifier struct {
	Ident string
	Type  GONG__ExpressionType
}

type GongOnInitCommitInterface interface {
	BeforeCommit(stage *Stage)
}

type OnInitCommitInterface = GongOnInitCommitInterface

// GongOnAfterCreateInterface callback when an instance is updated from the front
type GongOnAfterCreateInterface[Type Gongstruct] interface {
	OnAfterCreate(stage *Stage,
		instance *Type)
}

type OnAfterCreateInterface[Type Gongstruct] = GongOnAfterCreateInterface[Type]

// GongOnAfterUpdateInterface callback when an instance is updated from the front
type GongOnAfterUpdateInterface[Type Gongstruct] interface {
	OnAfterUpdate(stage *Stage, old, new *Type)
}

type OnAfterUpdateInterface[Type Gongstruct] = GongOnAfterUpdateInterface[Type]

// GongOnAfterDeleteInterface callback when an instance is updated from the front
type GongOnAfterDeleteInterface[Type Gongstruct] interface {
	OnAfterDelete(stage *Stage,
		staged, front *Type)
}

type OnAfterDeleteInterface[Type Gongstruct] = GongOnAfterDeleteInterface[Type]

type GongBackRepoInterface interface {
	Commit(stage *Stage)
	Checkout(stage *Stage)
	Backup(stage *Stage, dirPath string)
	Restore(stage *Stage, dirPath string)
	BackupXL(stage *Stage, dirPath string)
	RestoreXL(stage *Stage, dirPath string)
	GetLastCommitFromBackNb() uint
	GetLastPushFromFrontNb() uint
}

type BackRepoInterface = GongBackRepoInterface

func NewStage(name string) (stage *Stage) {
	stage = &Stage{ // insertion point for array initiatialisation
		AttributeDefinitions:           make(map[*AttributeDefinition]struct{}),
		AttributeDefinitions_mapString: make(map[string]*AttributeDefinition),

		AttributeValues:           make(map[*AttributeValue]struct{}),
		AttributeValues_mapString: make(map[string]*AttributeValue),

		DatatypeDefinitions:           make(map[*DatatypeDefinition]struct{}),
		DatatypeDefinitions_mapString: make(map[string]*DatatypeDefinition),

		DiagramReqs:           make(map[*DiagramReq]struct{}),
		DiagramReqs_mapString: make(map[string]*DiagramReq),

		EnumValues:           make(map[*EnumValue]struct{}),
		EnumValues_mapString: make(map[string]*EnumValue),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		SpecHierarchys:           make(map[*SpecHierarchy]struct{}),
		SpecHierarchys_mapString: make(map[string]*SpecHierarchy),

		SpecObjects:           make(map[*SpecObject]struct{}),
		SpecObjects_mapString: make(map[string]*SpecObject),

		SpecObjectShapes:           make(map[*SpecObjectShape]struct{}),
		SpecObjectShapes_mapString: make(map[string]*SpecObjectShape),

		SpecObjectTypes:           make(map[*SpecObjectType]struct{}),
		SpecObjectTypes_mapString: make(map[string]*SpecObjectType),

		SpecRelations:           make(map[*SpecRelation]struct{}),
		SpecRelations_mapString: make(map[string]*SpecRelation),

		SpecRelationShapes:           make(map[*SpecRelationShape]struct{}),
		SpecRelationShapes_mapString: make(map[string]*SpecRelationShape),

		SpecRelationTypes:           make(map[*SpecRelationType]struct{}),
		SpecRelationTypes_mapString: make(map[string]*SpecRelationType),

		Specifications:           make(map[*Specification]struct{}),
		Specifications_mapString: make(map[string]*Specification),

		SpecificationTypes:           make(map[*SpecificationType]struct{}),
		SpecificationTypes_mapString: make(map[string]*SpecificationType),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		AttributeDefinition_stagedOrder: make(map[*AttributeDefinition]uint),
		AttributeDefinition_orderStaged: make(map[uint]*AttributeDefinition),
		AttributeDefinitions_reference:  make(map[*AttributeDefinition]*AttributeDefinition),

		AttributeValue_stagedOrder: make(map[*AttributeValue]uint),
		AttributeValue_orderStaged: make(map[uint]*AttributeValue),
		AttributeValues_reference:  make(map[*AttributeValue]*AttributeValue),

		DatatypeDefinition_stagedOrder: make(map[*DatatypeDefinition]uint),
		DatatypeDefinition_orderStaged: make(map[uint]*DatatypeDefinition),
		DatatypeDefinitions_reference:  make(map[*DatatypeDefinition]*DatatypeDefinition),

		DiagramReq_stagedOrder: make(map[*DiagramReq]uint),
		DiagramReq_orderStaged: make(map[uint]*DiagramReq),
		DiagramReqs_reference:  make(map[*DiagramReq]*DiagramReq),

		EnumValue_stagedOrder: make(map[*EnumValue]uint),
		EnumValue_orderStaged: make(map[uint]*EnumValue),
		EnumValues_reference:  make(map[*EnumValue]*EnumValue),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		SpecHierarchy_stagedOrder: make(map[*SpecHierarchy]uint),
		SpecHierarchy_orderStaged: make(map[uint]*SpecHierarchy),
		SpecHierarchys_reference:  make(map[*SpecHierarchy]*SpecHierarchy),

		SpecObject_stagedOrder: make(map[*SpecObject]uint),
		SpecObject_orderStaged: make(map[uint]*SpecObject),
		SpecObjects_reference:  make(map[*SpecObject]*SpecObject),

		SpecObjectShape_stagedOrder: make(map[*SpecObjectShape]uint),
		SpecObjectShape_orderStaged: make(map[uint]*SpecObjectShape),
		SpecObjectShapes_reference:  make(map[*SpecObjectShape]*SpecObjectShape),

		SpecObjectType_stagedOrder: make(map[*SpecObjectType]uint),
		SpecObjectType_orderStaged: make(map[uint]*SpecObjectType),
		SpecObjectTypes_reference:  make(map[*SpecObjectType]*SpecObjectType),

		SpecRelation_stagedOrder: make(map[*SpecRelation]uint),
		SpecRelation_orderStaged: make(map[uint]*SpecRelation),
		SpecRelations_reference:  make(map[*SpecRelation]*SpecRelation),

		SpecRelationShape_stagedOrder: make(map[*SpecRelationShape]uint),
		SpecRelationShape_orderStaged: make(map[uint]*SpecRelationShape),
		SpecRelationShapes_reference:  make(map[*SpecRelationShape]*SpecRelationShape),

		SpecRelationType_stagedOrder: make(map[*SpecRelationType]uint),
		SpecRelationType_orderStaged: make(map[uint]*SpecRelationType),
		SpecRelationTypes_reference:  make(map[*SpecRelationType]*SpecRelationType),

		Specification_stagedOrder: make(map[*Specification]uint),
		Specification_orderStaged: make(map[uint]*Specification),
		Specifications_reference:  make(map[*Specification]*Specification),

		SpecificationType_stagedOrder: make(map[*SpecificationType]uint),
		SpecificationType_orderStaged: make(map[uint]*SpecificationType),
		SpecificationTypes_reference:  make(map[*SpecificationType]*SpecificationType),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"AttributeDefinition": &AttributeDefinitionUnmarshaller{},

			"AttributeValue": &AttributeValueUnmarshaller{},

			"DatatypeDefinition": &DatatypeDefinitionUnmarshaller{},

			"DiagramReq": &DiagramReqUnmarshaller{},

			"EnumValue": &EnumValueUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"SpecHierarchy": &SpecHierarchyUnmarshaller{},

			"SpecObject": &SpecObjectUnmarshaller{},

			"SpecObjectShape": &SpecObjectShapeUnmarshaller{},

			"SpecObjectType": &SpecObjectTypeUnmarshaller{},

			"SpecRelation": &SpecRelationUnmarshaller{},

			"SpecRelationShape": &SpecRelationShapeUnmarshaller{},

			"SpecRelationType": &SpecRelationTypeUnmarshaller{},

			"Specification": &SpecificationUnmarshaller{},

			"SpecificationType": &SpecificationTypeUnmarshaller{},

			// end of insertion point
		},
	}
	stage.StageCore.SetName(name)
	stage.StageCore.SetNavigationMode(GongNavigationModeNormal)

	return
}

// GetOrder is the Stage method returning the order of a gongstruct instance.
func (stage *Stage) GetOrder(instance GongstructIF) uint {
	if instance != nil {
		return instance.GongGetOrder(stage)
	}
	return 0
}

// GetInstanceFromOrder is the Stage method returning a gongstruct instance from its order.
func (stage *Stage) GetInstanceFromOrder[Type GongstructPtr](order uint) (res Type) {
	if stage == nil {
		return
	}
	var t Type
	val := t.GongGetInstanceFromOrder(stage, order)
	if val != nil {
		res = val.(Type)
	}
	return
}

func (stage *Stage) CommitWithSuspendedCallbacks() {
	tmp := stage.OnInitCommitFromBackCallback
	stage.OnInitCommitFromBackCallback = nil
	tmp2 := stage.StageCore.GetBeforeCommitHooks()
	stage.StageCore.ClearBeforeCommitHooks()
	tmp3 := stage.StageCore.GetAfterCommitHooks()
	stage.StageCore.ClearAfterCommitHooks()
	stage.GongCommitOnce(make(map[any]bool))
	stage.OnInitCommitFromBackCallback = tmp
	stage.StageCore.SetBeforeCommitHooks(tmp2)
	stage.StageCore.SetAfterCommitHooks(tmp3)
}

func (stage *Stage) Commit() {
	stage.GongCommitOnce(make(map[any]bool))
	stage.GongAfterCommitOnce(make(map[any]bool))
}

func (stage *Stage) GongCommitOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.SyncReverseInterfaces()
	stage.ComputeReverseMaps()

	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()
	stage.SyncReverseInterfaces()

	if stage.BackRepo != nil {
		stage.BackRepo.Commit(stage)
	}
	stage.ComputeInstancesNb()

	// if a commit is applied when in navigation mode
	// this will reset the commits behind and swith the
	// naviagation
	if stage.IsInDeltaMode() && stage.GetNavigationMode() == GongNavigationModeNavigating && stage.GetCommitsBehind() > 0 {
		stage.ResetHard()
	}

	if stage.IsInDeltaMode() {
		stage.ComputeForwardAndBackwardCommits()
		stage.ComputeReferenceAndOrders()
		if stage.probeIF != nil {
			stage.probeIF.RefreshNavigationTree()
		}
	}
}

func (stage *Stage) GongAfterCommitOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

func (stage *Stage) ComputeInstancesNb() {
	// insertion point for computing the map of number of instances per gongstruct
	stage.Map_GongStructName_InstancesNb["AttributeDefinition"] = len(stage.AttributeDefinitions)
	stage.Map_GongStructName_InstancesNb["AttributeValue"] = len(stage.AttributeValues)
	stage.Map_GongStructName_InstancesNb["DatatypeDefinition"] = len(stage.DatatypeDefinitions)
	stage.Map_GongStructName_InstancesNb["DiagramReq"] = len(stage.DiagramReqs)
	stage.Map_GongStructName_InstancesNb["EnumValue"] = len(stage.EnumValues)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["SpecHierarchy"] = len(stage.SpecHierarchys)
	stage.Map_GongStructName_InstancesNb["SpecObject"] = len(stage.SpecObjects)
	stage.Map_GongStructName_InstancesNb["SpecObjectShape"] = len(stage.SpecObjectShapes)
	stage.Map_GongStructName_InstancesNb["SpecObjectType"] = len(stage.SpecObjectTypes)
	stage.Map_GongStructName_InstancesNb["SpecRelation"] = len(stage.SpecRelations)
	stage.Map_GongStructName_InstancesNb["SpecRelationShape"] = len(stage.SpecRelationShapes)
	stage.Map_GongStructName_InstancesNb["SpecRelationType"] = len(stage.SpecRelationTypes)
	stage.Map_GongStructName_InstancesNb["Specification"] = len(stage.Specifications)
	stage.Map_GongStructName_InstancesNb["SpecificationType"] = len(stage.SpecificationTypes)
}

func (stage *Stage) Checkout() {
	stage.GongCheckoutOnce(make(map[any]bool))
}

func (stage *Stage) GongCheckoutOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	if stage.BackRepo != nil {
		stage.BackRepo.Checkout(stage)
	}

	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
}

// backup generates backup files in the dirPath
func (stage *Stage) Backup(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.Backup(stage, dirPath)
	}
}

// Restore resets Stage & BackRepo and restores their content from the restore files in dirPath
func (stage *Stage) Restore(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.Restore(stage, dirPath)
	}
}

// backup generates backup files in the dirPath
func (stage *Stage) BackupXL(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.BackupXL(stage, dirPath)
	}
}

// Restore resets Stage & BackRepo and restores their content from the restore files in dirPath
func (stage *Stage) RestoreXL(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.RestoreXL(stage, dirPath)
	}
}

// insertion point for cumulative sub template with model space calls
// Stage puts attributedefinition to the model stage
func (attributedefinition *AttributeDefinition) Stage(stage *Stage) *AttributeDefinition {
	__gong__stage(stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder, stage.AttributeDefinition_orderStaged, &stage.AttributeDefinitionOrder, stage.AttributeDefinitions_mapString, attributedefinition, attributedefinition.Name)
	return attributedefinition
}

// StagePreserveOrder puts attributedefinition to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AttributeDefinitionOrder
// - update stage.AttributeDefinitionOrder accordingly
func (attributedefinition *AttributeDefinition) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder, stage.AttributeDefinition_orderStaged, &stage.AttributeDefinitionOrder, stage.AttributeDefinitions_mapString, attributedefinition, order, attributedefinition.Name)
}

// Unstage removes attributedefinition off the model stage
func (attributedefinition *AttributeDefinition) Unstage(stage *Stage) *AttributeDefinition {
	__gong__unstage(stage.AttributeDefinitions, stage.AttributeDefinitions_mapString, attributedefinition, attributedefinition.Name)
	return attributedefinition
}

// UnstageVoid removes attributedefinition off the model stage
func (attributedefinition *AttributeDefinition) UnstageVoid(stage *Stage) {
	attributedefinition.Unstage(stage)
}

func (attributedefinition *AttributeDefinition) StageVoid(stage *Stage) {
	attributedefinition.Stage(stage)
}

// for satisfaction of GongStruct interface
func (attributedefinition *AttributeDefinition) GetName() (res string) {
	if attributedefinition == nil {
		return ""
	}
	return attributedefinition.Name
}

// for satisfaction of GongStruct interface
func (attributedefinition *AttributeDefinition) SetName(name string) {
	attributedefinition.Name = name
}

// Stage puts attributevalue to the model stage
func (attributevalue *AttributeValue) Stage(stage *Stage) *AttributeValue {
	__gong__stage(stage.AttributeValues, stage.AttributeValue_stagedOrder, stage.AttributeValue_orderStaged, &stage.AttributeValueOrder, stage.AttributeValues_mapString, attributevalue, attributevalue.Name)
	return attributevalue
}

// StagePreserveOrder puts attributevalue to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AttributeValueOrder
// - update stage.AttributeValueOrder accordingly
func (attributevalue *AttributeValue) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AttributeValues, stage.AttributeValue_stagedOrder, stage.AttributeValue_orderStaged, &stage.AttributeValueOrder, stage.AttributeValues_mapString, attributevalue, order, attributevalue.Name)
}

// Unstage removes attributevalue off the model stage
func (attributevalue *AttributeValue) Unstage(stage *Stage) *AttributeValue {
	__gong__unstage(stage.AttributeValues, stage.AttributeValues_mapString, attributevalue, attributevalue.Name)
	return attributevalue
}

// UnstageVoid removes attributevalue off the model stage
func (attributevalue *AttributeValue) UnstageVoid(stage *Stage) {
	attributevalue.Unstage(stage)
}

func (attributevalue *AttributeValue) StageVoid(stage *Stage) {
	attributevalue.Stage(stage)
}

// for satisfaction of GongStruct interface
func (attributevalue *AttributeValue) GetName() (res string) {
	if attributevalue == nil {
		return ""
	}
	return attributevalue.Name
}

// for satisfaction of GongStruct interface
func (attributevalue *AttributeValue) SetName(name string) {
	attributevalue.Name = name
}

// Stage puts datatypedefinition to the model stage
func (datatypedefinition *DatatypeDefinition) Stage(stage *Stage) *DatatypeDefinition {
	__gong__stage(stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder, stage.DatatypeDefinition_orderStaged, &stage.DatatypeDefinitionOrder, stage.DatatypeDefinitions_mapString, datatypedefinition, datatypedefinition.Name)
	return datatypedefinition
}

// StagePreserveOrder puts datatypedefinition to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DatatypeDefinitionOrder
// - update stage.DatatypeDefinitionOrder accordingly
func (datatypedefinition *DatatypeDefinition) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder, stage.DatatypeDefinition_orderStaged, &stage.DatatypeDefinitionOrder, stage.DatatypeDefinitions_mapString, datatypedefinition, order, datatypedefinition.Name)
}

// Unstage removes datatypedefinition off the model stage
func (datatypedefinition *DatatypeDefinition) Unstage(stage *Stage) *DatatypeDefinition {
	__gong__unstage(stage.DatatypeDefinitions, stage.DatatypeDefinitions_mapString, datatypedefinition, datatypedefinition.Name)
	return datatypedefinition
}

// UnstageVoid removes datatypedefinition off the model stage
func (datatypedefinition *DatatypeDefinition) UnstageVoid(stage *Stage) {
	datatypedefinition.Unstage(stage)
}

func (datatypedefinition *DatatypeDefinition) StageVoid(stage *Stage) {
	datatypedefinition.Stage(stage)
}

// for satisfaction of GongStruct interface
func (datatypedefinition *DatatypeDefinition) GetName() (res string) {
	if datatypedefinition == nil {
		return ""
	}
	return datatypedefinition.Name
}

// for satisfaction of GongStruct interface
func (datatypedefinition *DatatypeDefinition) SetName(name string) {
	datatypedefinition.Name = name
}

// Stage puts diagramreq to the model stage
func (diagramreq *DiagramReq) Stage(stage *Stage) *DiagramReq {
	__gong__stage(stage.DiagramReqs, stage.DiagramReq_stagedOrder, stage.DiagramReq_orderStaged, &stage.DiagramReqOrder, stage.DiagramReqs_mapString, diagramreq, diagramreq.Name)
	return diagramreq
}

// StagePreserveOrder puts diagramreq to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramReqOrder
// - update stage.DiagramReqOrder accordingly
func (diagramreq *DiagramReq) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramReqs, stage.DiagramReq_stagedOrder, stage.DiagramReq_orderStaged, &stage.DiagramReqOrder, stage.DiagramReqs_mapString, diagramreq, order, diagramreq.Name)
}

// Unstage removes diagramreq off the model stage
func (diagramreq *DiagramReq) Unstage(stage *Stage) *DiagramReq {
	__gong__unstage(stage.DiagramReqs, stage.DiagramReqs_mapString, diagramreq, diagramreq.Name)
	return diagramreq
}

// UnstageVoid removes diagramreq off the model stage
func (diagramreq *DiagramReq) UnstageVoid(stage *Stage) {
	diagramreq.Unstage(stage)
}

func (diagramreq *DiagramReq) StageVoid(stage *Stage) {
	diagramreq.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramreq *DiagramReq) GetName() (res string) {
	if diagramreq == nil {
		return ""
	}
	return diagramreq.Name
}

// for satisfaction of GongStruct interface
func (diagramreq *DiagramReq) SetName(name string) {
	diagramreq.Name = name
}

// Stage puts enumvalue to the model stage
func (enumvalue *EnumValue) Stage(stage *Stage) *EnumValue {
	__gong__stage(stage.EnumValues, stage.EnumValue_stagedOrder, stage.EnumValue_orderStaged, &stage.EnumValueOrder, stage.EnumValues_mapString, enumvalue, enumvalue.Name)
	return enumvalue
}

// StagePreserveOrder puts enumvalue to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.EnumValueOrder
// - update stage.EnumValueOrder accordingly
func (enumvalue *EnumValue) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.EnumValues, stage.EnumValue_stagedOrder, stage.EnumValue_orderStaged, &stage.EnumValueOrder, stage.EnumValues_mapString, enumvalue, order, enumvalue.Name)
}

// Unstage removes enumvalue off the model stage
func (enumvalue *EnumValue) Unstage(stage *Stage) *EnumValue {
	__gong__unstage(stage.EnumValues, stage.EnumValues_mapString, enumvalue, enumvalue.Name)
	return enumvalue
}

// UnstageVoid removes enumvalue off the model stage
func (enumvalue *EnumValue) UnstageVoid(stage *Stage) {
	enumvalue.Unstage(stage)
}

func (enumvalue *EnumValue) StageVoid(stage *Stage) {
	enumvalue.Stage(stage)
}

// for satisfaction of GongStruct interface
func (enumvalue *EnumValue) GetName() (res string) {
	if enumvalue == nil {
		return ""
	}
	return enumvalue.Name
}

// for satisfaction of GongStruct interface
func (enumvalue *EnumValue) SetName(name string) {
	enumvalue.Name = name
}

// Stage puts library to the model stage
func (library *Library) Stage(stage *Stage) *Library {
	__gong__stage(stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, stage.Librarys_mapString, library, library.Name)
	return library
}

// StagePreserveOrder puts library to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LibraryOrder
// - update stage.LibraryOrder accordingly
func (library *Library) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, stage.Librarys_mapString, library, order, library.Name)
}

// Unstage removes library off the model stage
func (library *Library) Unstage(stage *Stage) *Library {
	__gong__unstage(stage.Librarys, stage.Librarys_mapString, library, library.Name)
	return library
}

// UnstageVoid removes library off the model stage
func (library *Library) UnstageVoid(stage *Stage) {
	library.Unstage(stage)
}

func (library *Library) StageVoid(stage *Stage) {
	library.Stage(stage)
}

// for satisfaction of GongStruct interface
func (library *Library) GetName() (res string) {
	if library == nil {
		return ""
	}
	return library.Name
}

// for satisfaction of GongStruct interface
func (library *Library) SetName(name string) {
	library.Name = name
}

// Stage puts spechierarchy to the model stage
func (spechierarchy *SpecHierarchy) Stage(stage *Stage) *SpecHierarchy {
	__gong__stage(stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder, stage.SpecHierarchy_orderStaged, &stage.SpecHierarchyOrder, stage.SpecHierarchys_mapString, spechierarchy, spechierarchy.Name)
	return spechierarchy
}

// StagePreserveOrder puts spechierarchy to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecHierarchyOrder
// - update stage.SpecHierarchyOrder accordingly
func (spechierarchy *SpecHierarchy) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder, stage.SpecHierarchy_orderStaged, &stage.SpecHierarchyOrder, stage.SpecHierarchys_mapString, spechierarchy, order, spechierarchy.Name)
}

// Unstage removes spechierarchy off the model stage
func (spechierarchy *SpecHierarchy) Unstage(stage *Stage) *SpecHierarchy {
	__gong__unstage(stage.SpecHierarchys, stage.SpecHierarchys_mapString, spechierarchy, spechierarchy.Name)
	return spechierarchy
}

// UnstageVoid removes spechierarchy off the model stage
func (spechierarchy *SpecHierarchy) UnstageVoid(stage *Stage) {
	spechierarchy.Unstage(stage)
}

func (spechierarchy *SpecHierarchy) StageVoid(stage *Stage) {
	spechierarchy.Stage(stage)
}

// for satisfaction of GongStruct interface
func (spechierarchy *SpecHierarchy) GetName() (res string) {
	if spechierarchy == nil {
		return ""
	}
	return spechierarchy.Name
}

// for satisfaction of GongStruct interface
func (spechierarchy *SpecHierarchy) SetName(name string) {
	spechierarchy.Name = name
}

// Stage puts specobject to the model stage
func (specobject *SpecObject) Stage(stage *Stage) *SpecObject {
	__gong__stage(stage.SpecObjects, stage.SpecObject_stagedOrder, stage.SpecObject_orderStaged, &stage.SpecObjectOrder, stage.SpecObjects_mapString, specobject, specobject.Name)
	return specobject
}

// StagePreserveOrder puts specobject to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecObjectOrder
// - update stage.SpecObjectOrder accordingly
func (specobject *SpecObject) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecObjects, stage.SpecObject_stagedOrder, stage.SpecObject_orderStaged, &stage.SpecObjectOrder, stage.SpecObjects_mapString, specobject, order, specobject.Name)
}

// Unstage removes specobject off the model stage
func (specobject *SpecObject) Unstage(stage *Stage) *SpecObject {
	__gong__unstage(stage.SpecObjects, stage.SpecObjects_mapString, specobject, specobject.Name)
	return specobject
}

// UnstageVoid removes specobject off the model stage
func (specobject *SpecObject) UnstageVoid(stage *Stage) {
	specobject.Unstage(stage)
}

func (specobject *SpecObject) StageVoid(stage *Stage) {
	specobject.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specobject *SpecObject) GetName() (res string) {
	if specobject == nil {
		return ""
	}
	return specobject.Name
}

// for satisfaction of GongStruct interface
func (specobject *SpecObject) SetName(name string) {
	specobject.Name = name
}

// Stage puts specobjectshape to the model stage
func (specobjectshape *SpecObjectShape) Stage(stage *Stage) *SpecObjectShape {
	__gong__stage(stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder, stage.SpecObjectShape_orderStaged, &stage.SpecObjectShapeOrder, stage.SpecObjectShapes_mapString, specobjectshape, specobjectshape.Name)
	return specobjectshape
}

// StagePreserveOrder puts specobjectshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecObjectShapeOrder
// - update stage.SpecObjectShapeOrder accordingly
func (specobjectshape *SpecObjectShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder, stage.SpecObjectShape_orderStaged, &stage.SpecObjectShapeOrder, stage.SpecObjectShapes_mapString, specobjectshape, order, specobjectshape.Name)
}

// Unstage removes specobjectshape off the model stage
func (specobjectshape *SpecObjectShape) Unstage(stage *Stage) *SpecObjectShape {
	__gong__unstage(stage.SpecObjectShapes, stage.SpecObjectShapes_mapString, specobjectshape, specobjectshape.Name)
	return specobjectshape
}

// UnstageVoid removes specobjectshape off the model stage
func (specobjectshape *SpecObjectShape) UnstageVoid(stage *Stage) {
	specobjectshape.Unstage(stage)
}

func (specobjectshape *SpecObjectShape) StageVoid(stage *Stage) {
	specobjectshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specobjectshape *SpecObjectShape) GetName() (res string) {
	if specobjectshape == nil {
		return ""
	}
	return specobjectshape.Name
}

// for satisfaction of GongStruct interface
func (specobjectshape *SpecObjectShape) SetName(name string) {
	specobjectshape.Name = name
}

// Stage puts specobjecttype to the model stage
func (specobjecttype *SpecObjectType) Stage(stage *Stage) *SpecObjectType {
	__gong__stage(stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder, stage.SpecObjectType_orderStaged, &stage.SpecObjectTypeOrder, stage.SpecObjectTypes_mapString, specobjecttype, specobjecttype.Name)
	return specobjecttype
}

// StagePreserveOrder puts specobjecttype to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecObjectTypeOrder
// - update stage.SpecObjectTypeOrder accordingly
func (specobjecttype *SpecObjectType) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder, stage.SpecObjectType_orderStaged, &stage.SpecObjectTypeOrder, stage.SpecObjectTypes_mapString, specobjecttype, order, specobjecttype.Name)
}

// Unstage removes specobjecttype off the model stage
func (specobjecttype *SpecObjectType) Unstage(stage *Stage) *SpecObjectType {
	__gong__unstage(stage.SpecObjectTypes, stage.SpecObjectTypes_mapString, specobjecttype, specobjecttype.Name)
	return specobjecttype
}

// UnstageVoid removes specobjecttype off the model stage
func (specobjecttype *SpecObjectType) UnstageVoid(stage *Stage) {
	specobjecttype.Unstage(stage)
}

func (specobjecttype *SpecObjectType) StageVoid(stage *Stage) {
	specobjecttype.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specobjecttype *SpecObjectType) GetName() (res string) {
	if specobjecttype == nil {
		return ""
	}
	return specobjecttype.Name
}

// for satisfaction of GongStruct interface
func (specobjecttype *SpecObjectType) SetName(name string) {
	specobjecttype.Name = name
}

// Stage puts specrelation to the model stage
func (specrelation *SpecRelation) Stage(stage *Stage) *SpecRelation {
	__gong__stage(stage.SpecRelations, stage.SpecRelation_stagedOrder, stage.SpecRelation_orderStaged, &stage.SpecRelationOrder, stage.SpecRelations_mapString, specrelation, specrelation.Name)
	return specrelation
}

// StagePreserveOrder puts specrelation to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecRelationOrder
// - update stage.SpecRelationOrder accordingly
func (specrelation *SpecRelation) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecRelations, stage.SpecRelation_stagedOrder, stage.SpecRelation_orderStaged, &stage.SpecRelationOrder, stage.SpecRelations_mapString, specrelation, order, specrelation.Name)
}

// Unstage removes specrelation off the model stage
func (specrelation *SpecRelation) Unstage(stage *Stage) *SpecRelation {
	__gong__unstage(stage.SpecRelations, stage.SpecRelations_mapString, specrelation, specrelation.Name)
	return specrelation
}

// UnstageVoid removes specrelation off the model stage
func (specrelation *SpecRelation) UnstageVoid(stage *Stage) {
	specrelation.Unstage(stage)
}

func (specrelation *SpecRelation) StageVoid(stage *Stage) {
	specrelation.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specrelation *SpecRelation) GetName() (res string) {
	if specrelation == nil {
		return ""
	}
	return specrelation.Name
}

// for satisfaction of GongStruct interface
func (specrelation *SpecRelation) SetName(name string) {
	specrelation.Name = name
}

// Stage puts specrelationshape to the model stage
func (specrelationshape *SpecRelationShape) Stage(stage *Stage) *SpecRelationShape {
	__gong__stage(stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder, stage.SpecRelationShape_orderStaged, &stage.SpecRelationShapeOrder, stage.SpecRelationShapes_mapString, specrelationshape, specrelationshape.Name)
	return specrelationshape
}

// StagePreserveOrder puts specrelationshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecRelationShapeOrder
// - update stage.SpecRelationShapeOrder accordingly
func (specrelationshape *SpecRelationShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder, stage.SpecRelationShape_orderStaged, &stage.SpecRelationShapeOrder, stage.SpecRelationShapes_mapString, specrelationshape, order, specrelationshape.Name)
}

// Unstage removes specrelationshape off the model stage
func (specrelationshape *SpecRelationShape) Unstage(stage *Stage) *SpecRelationShape {
	__gong__unstage(stage.SpecRelationShapes, stage.SpecRelationShapes_mapString, specrelationshape, specrelationshape.Name)
	return specrelationshape
}

// UnstageVoid removes specrelationshape off the model stage
func (specrelationshape *SpecRelationShape) UnstageVoid(stage *Stage) {
	specrelationshape.Unstage(stage)
}

func (specrelationshape *SpecRelationShape) StageVoid(stage *Stage) {
	specrelationshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specrelationshape *SpecRelationShape) GetName() (res string) {
	if specrelationshape == nil {
		return ""
	}
	return specrelationshape.Name
}

// for satisfaction of GongStruct interface
func (specrelationshape *SpecRelationShape) SetName(name string) {
	specrelationshape.Name = name
}

// Stage puts specrelationtype to the model stage
func (specrelationtype *SpecRelationType) Stage(stage *Stage) *SpecRelationType {
	__gong__stage(stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder, stage.SpecRelationType_orderStaged, &stage.SpecRelationTypeOrder, stage.SpecRelationTypes_mapString, specrelationtype, specrelationtype.Name)
	return specrelationtype
}

// StagePreserveOrder puts specrelationtype to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecRelationTypeOrder
// - update stage.SpecRelationTypeOrder accordingly
func (specrelationtype *SpecRelationType) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder, stage.SpecRelationType_orderStaged, &stage.SpecRelationTypeOrder, stage.SpecRelationTypes_mapString, specrelationtype, order, specrelationtype.Name)
}

// Unstage removes specrelationtype off the model stage
func (specrelationtype *SpecRelationType) Unstage(stage *Stage) *SpecRelationType {
	__gong__unstage(stage.SpecRelationTypes, stage.SpecRelationTypes_mapString, specrelationtype, specrelationtype.Name)
	return specrelationtype
}

// UnstageVoid removes specrelationtype off the model stage
func (specrelationtype *SpecRelationType) UnstageVoid(stage *Stage) {
	specrelationtype.Unstage(stage)
}

func (specrelationtype *SpecRelationType) StageVoid(stage *Stage) {
	specrelationtype.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specrelationtype *SpecRelationType) GetName() (res string) {
	if specrelationtype == nil {
		return ""
	}
	return specrelationtype.Name
}

// for satisfaction of GongStruct interface
func (specrelationtype *SpecRelationType) SetName(name string) {
	specrelationtype.Name = name
}

// Stage puts specification to the model stage
func (specification *Specification) Stage(stage *Stage) *Specification {
	__gong__stage(stage.Specifications, stage.Specification_stagedOrder, stage.Specification_orderStaged, &stage.SpecificationOrder, stage.Specifications_mapString, specification, specification.Name)
	return specification
}

// StagePreserveOrder puts specification to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecificationOrder
// - update stage.SpecificationOrder accordingly
func (specification *Specification) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Specifications, stage.Specification_stagedOrder, stage.Specification_orderStaged, &stage.SpecificationOrder, stage.Specifications_mapString, specification, order, specification.Name)
}

// Unstage removes specification off the model stage
func (specification *Specification) Unstage(stage *Stage) *Specification {
	__gong__unstage(stage.Specifications, stage.Specifications_mapString, specification, specification.Name)
	return specification
}

// UnstageVoid removes specification off the model stage
func (specification *Specification) UnstageVoid(stage *Stage) {
	specification.Unstage(stage)
}

func (specification *Specification) StageVoid(stage *Stage) {
	specification.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specification *Specification) GetName() (res string) {
	if specification == nil {
		return ""
	}
	return specification.Name
}

// for satisfaction of GongStruct interface
func (specification *Specification) SetName(name string) {
	specification.Name = name
}

// Stage puts specificationtype to the model stage
func (specificationtype *SpecificationType) Stage(stage *Stage) *SpecificationType {
	__gong__stage(stage.SpecificationTypes, stage.SpecificationType_stagedOrder, stage.SpecificationType_orderStaged, &stage.SpecificationTypeOrder, stage.SpecificationTypes_mapString, specificationtype, specificationtype.Name)
	return specificationtype
}

// StagePreserveOrder puts specificationtype to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SpecificationTypeOrder
// - update stage.SpecificationTypeOrder accordingly
func (specificationtype *SpecificationType) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SpecificationTypes, stage.SpecificationType_stagedOrder, stage.SpecificationType_orderStaged, &stage.SpecificationTypeOrder, stage.SpecificationTypes_mapString, specificationtype, order, specificationtype.Name)
}

// Unstage removes specificationtype off the model stage
func (specificationtype *SpecificationType) Unstage(stage *Stage) *SpecificationType {
	__gong__unstage(stage.SpecificationTypes, stage.SpecificationTypes_mapString, specificationtype, specificationtype.Name)
	return specificationtype
}

// UnstageVoid removes specificationtype off the model stage
func (specificationtype *SpecificationType) UnstageVoid(stage *Stage) {
	specificationtype.Unstage(stage)
}

func (specificationtype *SpecificationType) StageVoid(stage *Stage) {
	specificationtype.Stage(stage)
}

// for satisfaction of GongStruct interface
func (specificationtype *SpecificationType) GetName() (res string) {
	if specificationtype == nil {
		return ""
	}
	return specificationtype.Name
}

// for satisfaction of GongStruct interface
func (specificationtype *SpecificationType) SetName(name string) {
	specificationtype.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.AttributeDefinitions, &stage.AttributeDefinitions_mapString, &stage.AttributeDefinition_stagedOrder, &stage.AttributeDefinitionOrder)

	__gong__resetStageType(&stage.AttributeValues, &stage.AttributeValues_mapString, &stage.AttributeValue_stagedOrder, &stage.AttributeValueOrder)

	__gong__resetStageType(&stage.DatatypeDefinitions, &stage.DatatypeDefinitions_mapString, &stage.DatatypeDefinition_stagedOrder, &stage.DatatypeDefinitionOrder)

	__gong__resetStageType(&stage.DiagramReqs, &stage.DiagramReqs_mapString, &stage.DiagramReq_stagedOrder, &stage.DiagramReqOrder)

	__gong__resetStageType(&stage.EnumValues, &stage.EnumValues_mapString, &stage.EnumValue_stagedOrder, &stage.EnumValueOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.SpecHierarchys, &stage.SpecHierarchys_mapString, &stage.SpecHierarchy_stagedOrder, &stage.SpecHierarchyOrder)

	__gong__resetStageType(&stage.SpecObjects, &stage.SpecObjects_mapString, &stage.SpecObject_stagedOrder, &stage.SpecObjectOrder)

	__gong__resetStageType(&stage.SpecObjectShapes, &stage.SpecObjectShapes_mapString, &stage.SpecObjectShape_stagedOrder, &stage.SpecObjectShapeOrder)

	__gong__resetStageType(&stage.SpecObjectTypes, &stage.SpecObjectTypes_mapString, &stage.SpecObjectType_stagedOrder, &stage.SpecObjectTypeOrder)

	__gong__resetStageType(&stage.SpecRelations, &stage.SpecRelations_mapString, &stage.SpecRelation_stagedOrder, &stage.SpecRelationOrder)

	__gong__resetStageType(&stage.SpecRelationShapes, &stage.SpecRelationShapes_mapString, &stage.SpecRelationShape_stagedOrder, &stage.SpecRelationShapeOrder)

	__gong__resetStageType(&stage.SpecRelationTypes, &stage.SpecRelationTypes_mapString, &stage.SpecRelationType_stagedOrder, &stage.SpecRelationTypeOrder)

	__gong__resetStageType(&stage.Specifications, &stage.Specifications_mapString, &stage.Specification_stagedOrder, &stage.SpecificationOrder)

	__gong__resetStageType(&stage.SpecificationTypes, &stage.SpecificationTypes_mapString, &stage.SpecificationType_stagedOrder, &stage.SpecificationTypeOrder)

	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.StageCore.ResetExportState()
	if stage.GetProbeIF() != nil {
		stage.GetProbeIF().ResetNotifications()
	}
	if stage.IsInDeltaMode() {
		stage.ComputeReferenceAndOrders()
	}
}

// Gongstruct is the type parameter for generated generic function that allows
// - access to staged instances
// - navigation between staged instances by going backward association links between gongstruct
// - full refactoring of Gongstruct identifiers / fields
type Gongstruct interface {
	GongGetAssociationName() any
}

type GongstructBasicField interface {
	int | float64 | bool | string | time.Time | time.Duration
}

type GongtructBasicField = GongstructBasicField

// Gongstruct is the type parameter for generated generic function that allows
// - access to staged instances
// - navigation between staged instances by going backward association links between gongstruct
// - full refactoring of Gongstruct identifiers / fields
type GongstructIF interface {
	GetName() string
	SetName(string)
	StageVoid(*Stage)
	UnstageVoid(stage *Stage)
	GongGetFieldHeaders() []GongFieldHeader
	GongGetFieldValue(fieldName string, stage *Stage) GongFieldValue
	GongGetGongstructName() string
	GongGetOrder(stage *Stage) uint
	GongGetReferenceIdentifier(stage *Stage) string
	GongGetIdentifier(stage *Stage) string
	GongCopy() GongstructIF
	GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) string
	GongGetUUID(stage *Stage) string
	GongAfterCreateFromFront(stage *Stage)
	GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF)
	GongAfterDeleteFromFront(stage *Stage, front GongstructIF)
	GongIsStaged(stage *Stage) bool
	GongStageBranch(stage *Stage)
	GongUnstageBranch(stage *Stage)

	GongGetInstancesByOrder(stage *Stage) any
	GongGetInstanceFromOrder(stage *Stage, order uint) any
	GongGetInstancesMapByName(stage *Stage) any
	GongGetInstancesSet(stage *Stage) any
	GongNewInstance() any
	GongGetReverseFields() []GongReverseField
}
type GongstructPtr interface {
	GongstructIF
	comparable
}

type PointerToGongstruct = GongstructPtr

// GongUnwrapInterface extracts a non-nil GongstructIF from an interface value
// without using reflect, guarding against typed-nil concrete pointers.
func GongUnwrapInterface(v any) (GongstructIF, bool) {
	if v == nil {
		return nil, false
	}
	switch inst := v.(type) { // insertion point for interface unwrap
	case *AttributeDefinition:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *AttributeValue:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DatatypeDefinition:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramReq:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *EnumValue:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecHierarchy:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecObject:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecObjectShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecObjectType:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecRelation:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecRelationShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecRelationType:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Specification:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SpecificationType:
		if inst == nil {
			return nil, false
		}
		return inst, true
	default:
		_ = inst
	}
	return nil, false
}

// GongEqualInterface compares two interface values by their underlying staged pointer identity,
// treating both untyped nil and typed-nil concrete pointers as equal.
func GongEqualInterface(a, b any) bool {
	ia, oka := GongUnwrapInterface(a)
	ib, okb := GongUnwrapInterface(b)
	if !oka && !okb {
		return true
	}
	if oka != okb {
		return false
	}
	return any(ia) == any(ib)
}

func GongCompareGongstructByName[T GongstructPtr](a, b T) int {
	return cmp.Compare(a.GetName(), b.GetName())
}

func GongSortGongstructSetByName[T GongstructPtr](set map[T]struct{}) (sortedSlice []T) {
	for key := range set {
		sortedSlice = append(sortedSlice, key)
	}
	slices.SortFunc(sortedSlice, GongCompareGongstructByName)

	return
}

// GetInstancesSorted is the Stage method returning sorted instances of a gongstruct.
func (stage *Stage) GetInstancesSorted[T GongstructPtr]() (sortedSlice []T) {
	set := stage.GetInstancesSet[T]()
	sortedSlice = GongSortGongstructSetByName(*set)

	return
}

// GetInstancesMapByName is the Stage method returning a map of staged instances by their name.
func (stage *Stage) GetInstancesMapByName[Type GongstructIF]() map[string]Type {
	if stage == nil {
		return nil
	}
	var t Type
	if any(t) == nil {
		return nil
	}
	return t.GongGetInstancesMapByName(stage).(map[string]Type)
}

// GetInstancesSet is the Stage method returning the set of staged instances (pointer-type constraint).
func (stage *Stage) GetInstancesSet[Type GongstructPtr]() *map[Type]struct{} {
	if stage == nil {
		return nil
	}
	var t Type
	return t.GongGetInstancesSet(stage).(*map[Type]struct{})
}

// insertion point for instance with special fields
func (AttributeDefinition) GongGetAssociationName() any {
	return &AttributeDefinition{
			Datatype: &DatatypeDefinition{Name: "Datatype"},
	}
}

func (AttributeValue) GongGetAssociationName() any {
	return &AttributeValue{
			Definition: &AttributeDefinition{Name: "Definition"},
			EnumValues: []*EnumValue{{Name: "EnumValues"}},
	}
}

func (DatatypeDefinition) GongGetAssociationName() any {
	return &DatatypeDefinition{
			SpecifiedValues: []*EnumValue{{Name: "SpecifiedValues"}},
	}
}

func (DiagramReq) GongGetAssociationName() any {
	return &DiagramReq{
			SpecObjects: []*SpecObject{{Name: "SpecObjects"}},
			SpecObject_Shapes: []*SpecObjectShape{{Name: "SpecObject_Shapes"}},
			SpecRelations: []*SpecRelation{{Name: "SpecRelations"}},
			SpecRelation_Shapes: []*SpecRelationShape{{Name: "SpecRelation_Shapes"}},
	}
}

func (EnumValue) GongGetAssociationName() any {
	return &EnumValue{
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			DatatypeDefinitions: []*DatatypeDefinition{{Name: "DatatypeDefinitions"}},
			SpecObjectTypes: []*SpecObjectType{{Name: "SpecObjectTypes"}},
			SpecificationTypes: []*SpecificationType{{Name: "SpecificationTypes"}},
			SpecRelationTypes: []*SpecRelationType{{Name: "SpecRelationTypes"}},
			SpecObjects: []*SpecObject{{Name: "SpecObjects"}},
			SpecRelations: []*SpecRelation{{Name: "SpecRelations"}},
			Specifications: []*Specification{{Name: "Specifications"}},
			Diagrams: []*DiagramReq{{Name: "Diagrams"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			SpecificationsWhoseNodeIsExpanded: []*Specification{{Name: "SpecificationsWhoseNodeIsExpanded"}},
			SpecObjectsWhoseNodeIsExpanded: []*SpecObject{{Name: "SpecObjectsWhoseNodeIsExpanded"}},
			SpecRelationsWhoseNodeIsExpanded: []*SpecRelation{{Name: "SpecRelationsWhoseNodeIsExpanded"}},
			SpecObjectTypesNodeExpanded: []*SpecObjectType{{Name: "SpecObjectTypesNodeExpanded"}},
			SpecificationTypesExpanded: []*SpecificationType{{Name: "SpecificationTypesExpanded"}},
			SpecRelationTypesNodeExpanded: []*SpecRelationType{{Name: "SpecRelationTypesNodeExpanded"}},
			DatatypesWhoseNodeIsExpanded: []*DatatypeDefinition{{Name: "DatatypesWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*DiagramReq{{Name: "DiagramsWhoseNodeIsExpanded"}},
	}
}

func (SpecHierarchy) GongGetAssociationName() any {
	return &SpecHierarchy{
			Object: &SpecObject{Name: "Object"},
			Children: []*SpecHierarchy{{Name: "Children"}},
			ChildrenWhoseNodeIsExpanded: []*SpecHierarchy{{Name: "ChildrenWhoseNodeIsExpanded"}},
	}
}

func (SpecObject) GongGetAssociationName() any {
	return &SpecObject{
			Type: &SpecObjectType{Name: "Type"},
			Values: []*AttributeValue{{Name: "Values"}},
	}
}

func (SpecObjectShape) GongGetAssociationName() any {
	return &SpecObjectShape{
			SpecObject: &SpecObject{Name: "SpecObject"},
	}
}

func (SpecObjectType) GongGetAssociationName() any {
	return &SpecObjectType{
			SpecAttributes: []*AttributeDefinition{{Name: "SpecAttributes"}},
	}
}

func (SpecRelation) GongGetAssociationName() any {
	return &SpecRelation{
			Type: &SpecRelationType{Name: "Type"},
			Source: &SpecObject{Name: "Source"},
			Target: &SpecObject{Name: "Target"},
			Values: []*AttributeValue{{Name: "Values"}},
	}
}

func (SpecRelationShape) GongGetAssociationName() any {
	return &SpecRelationShape{
			SpecRelation: &SpecRelation{Name: "SpecRelation"},
			Start: &SpecObject{Name: "Start"},
			End: &SpecObject{Name: "End"},
	}
}

func (SpecRelationType) GongGetAssociationName() any {
	return &SpecRelationType{
			SpecAttributes: []*AttributeDefinition{{Name: "SpecAttributes"}},
	}
}

func (Specification) GongGetAssociationName() any {
	return &Specification{
			Type: &SpecificationType{Name: "Type"},
			Children: []*SpecHierarchy{{Name: "Children"}},
			Values: []*AttributeValue{{Name: "Values"}},
			ChildrenWhoseNodeIsExpanded: []*SpecHierarchy{{Name: "ChildrenWhoseNodeIsExpanded"}},
	}
}

func (SpecificationType) GongGetAssociationName() any {
	return &SpecificationType{
			SpecAttributes: []*AttributeDefinition{{Name: "SpecAttributes"}},
	}
}


// GongGetAssociationName is a generic function that returns an instance of Type
// where each association is filled with an instance whose name is the name of the association
//
// This function can be handy for generating navigation function that are refactorable
func GongGetAssociationName[Type Gongstruct]() *Type {
	var t Type
	return t.GongGetAssociationName().(*Type)
}

// GetPointerReverseMap allows backtrack navigation of any Start.Fieldname
// associations (0..1) that is a pointer from one staged Gongstruct (type Start)
// instances to another (type End)
//
// The function provides a map with keys as instances of End and values to arrays of *Start
// the map is construed by iterating over all Start instances and populationg keys with End instances
// and values with slice of Start instances
// GetPointerReverseMap is the Stage method for backtrack navigation of pointer associations.
func (stage *Stage) GetPointerReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of AttributeDefinition
	case AttributeDefinition:
		switch fieldname {
		// insertion point for per direct association field
		case "Datatype":
			res := make(map[*DatatypeDefinition][]*AttributeDefinition)
			for attributedefinition := range stage.AttributeDefinitions {
				if attributedefinition.Datatype != nil {
					datatypedefinition_ := attributedefinition.Datatype
					var attributedefinitions []*AttributeDefinition
					_, ok := res[datatypedefinition_]
					if ok {
						attributedefinitions = res[datatypedefinition_]
					} else {
						attributedefinitions = make([]*AttributeDefinition, 0)
					}
					attributedefinitions = append(attributedefinitions, attributedefinition)
					res[datatypedefinition_] = attributedefinitions
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AttributeValue
	case AttributeValue:
		switch fieldname {
		// insertion point for per direct association field
		case "Definition":
			res := make(map[*AttributeDefinition][]*AttributeValue)
			for attributevalue := range stage.AttributeValues {
				if attributevalue.Definition != nil {
					attributedefinition_ := attributevalue.Definition
					var attributevalues []*AttributeValue
					_, ok := res[attributedefinition_]
					if ok {
						attributevalues = res[attributedefinition_]
					} else {
						attributevalues = make([]*AttributeValue, 0)
					}
					attributevalues = append(attributevalues, attributevalue)
					res[attributedefinition_] = attributevalues
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DatatypeDefinition
	case DatatypeDefinition:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramReq
	case DiagramReq:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of EnumValue
	case EnumValue:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SpecHierarchy
	case SpecHierarchy:
		switch fieldname {
		// insertion point for per direct association field
		case "Object":
			res := make(map[*SpecObject][]*SpecHierarchy)
			for spechierarchy := range stage.SpecHierarchys {
				if spechierarchy.Object != nil {
					specobject_ := spechierarchy.Object
					var spechierarchys []*SpecHierarchy
					_, ok := res[specobject_]
					if ok {
						spechierarchys = res[specobject_]
					} else {
						spechierarchys = make([]*SpecHierarchy, 0)
					}
					spechierarchys = append(spechierarchys, spechierarchy)
					res[specobject_] = spechierarchys
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecObject
	case SpecObject:
		switch fieldname {
		// insertion point for per direct association field
		case "Type":
			res := make(map[*SpecObjectType][]*SpecObject)
			for specobject := range stage.SpecObjects {
				if specobject.Type != nil {
					specobjecttype_ := specobject.Type
					var specobjects []*SpecObject
					_, ok := res[specobjecttype_]
					if ok {
						specobjects = res[specobjecttype_]
					} else {
						specobjects = make([]*SpecObject, 0)
					}
					specobjects = append(specobjects, specobject)
					res[specobjecttype_] = specobjects
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecObjectShape
	case SpecObjectShape:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecObject":
			res := make(map[*SpecObject][]*SpecObjectShape)
			for specobjectshape := range stage.SpecObjectShapes {
				if specobjectshape.SpecObject != nil {
					specobject_ := specobjectshape.SpecObject
					var specobjectshapes []*SpecObjectShape
					_, ok := res[specobject_]
					if ok {
						specobjectshapes = res[specobject_]
					} else {
						specobjectshapes = make([]*SpecObjectShape, 0)
					}
					specobjectshapes = append(specobjectshapes, specobjectshape)
					res[specobject_] = specobjectshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecObjectType
	case SpecObjectType:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SpecRelation
	case SpecRelation:
		switch fieldname {
		// insertion point for per direct association field
		case "Type":
			res := make(map[*SpecRelationType][]*SpecRelation)
			for specrelation := range stage.SpecRelations {
				if specrelation.Type != nil {
					specrelationtype_ := specrelation.Type
					var specrelations []*SpecRelation
					_, ok := res[specrelationtype_]
					if ok {
						specrelations = res[specrelationtype_]
					} else {
						specrelations = make([]*SpecRelation, 0)
					}
					specrelations = append(specrelations, specrelation)
					res[specrelationtype_] = specrelations
				}
			}
			return any(res).(map[*End][]*Start)
		case "Source":
			res := make(map[*SpecObject][]*SpecRelation)
			for specrelation := range stage.SpecRelations {
				if specrelation.Source != nil {
					specobject_ := specrelation.Source
					var specrelations []*SpecRelation
					_, ok := res[specobject_]
					if ok {
						specrelations = res[specobject_]
					} else {
						specrelations = make([]*SpecRelation, 0)
					}
					specrelations = append(specrelations, specrelation)
					res[specobject_] = specrelations
				}
			}
			return any(res).(map[*End][]*Start)
		case "Target":
			res := make(map[*SpecObject][]*SpecRelation)
			for specrelation := range stage.SpecRelations {
				if specrelation.Target != nil {
					specobject_ := specrelation.Target
					var specrelations []*SpecRelation
					_, ok := res[specobject_]
					if ok {
						specrelations = res[specobject_]
					} else {
						specrelations = make([]*SpecRelation, 0)
					}
					specrelations = append(specrelations, specrelation)
					res[specobject_] = specrelations
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecRelationShape
	case SpecRelationShape:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecRelation":
			res := make(map[*SpecRelation][]*SpecRelationShape)
			for specrelationshape := range stage.SpecRelationShapes {
				if specrelationshape.SpecRelation != nil {
					specrelation_ := specrelationshape.SpecRelation
					var specrelationshapes []*SpecRelationShape
					_, ok := res[specrelation_]
					if ok {
						specrelationshapes = res[specrelation_]
					} else {
						specrelationshapes = make([]*SpecRelationShape, 0)
					}
					specrelationshapes = append(specrelationshapes, specrelationshape)
					res[specrelation_] = specrelationshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Start":
			res := make(map[*SpecObject][]*SpecRelationShape)
			for specrelationshape := range stage.SpecRelationShapes {
				if specrelationshape.Start != nil {
					specobject_ := specrelationshape.Start
					var specrelationshapes []*SpecRelationShape
					_, ok := res[specobject_]
					if ok {
						specrelationshapes = res[specobject_]
					} else {
						specrelationshapes = make([]*SpecRelationShape, 0)
					}
					specrelationshapes = append(specrelationshapes, specrelationshape)
					res[specobject_] = specrelationshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "End":
			res := make(map[*SpecObject][]*SpecRelationShape)
			for specrelationshape := range stage.SpecRelationShapes {
				if specrelationshape.End != nil {
					specobject_ := specrelationshape.End
					var specrelationshapes []*SpecRelationShape
					_, ok := res[specobject_]
					if ok {
						specrelationshapes = res[specobject_]
					} else {
						specrelationshapes = make([]*SpecRelationShape, 0)
					}
					specrelationshapes = append(specrelationshapes, specrelationshape)
					res[specobject_] = specrelationshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecRelationType
	case SpecRelationType:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Specification
	case Specification:
		switch fieldname {
		// insertion point for per direct association field
		case "Type":
			res := make(map[*SpecificationType][]*Specification)
			for specification := range stage.Specifications {
				if specification.Type != nil {
					specificationtype_ := specification.Type
					var specifications []*Specification
					_, ok := res[specificationtype_]
					if ok {
						specifications = res[specificationtype_]
					} else {
						specifications = make([]*Specification, 0)
					}
					specifications = append(specifications, specification)
					res[specificationtype_] = specifications
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecificationType
	case SpecificationType:
		switch fieldname {
		// insertion point for per direct association field
		}
	}
	return nil
}

// GetSliceOfPointersReverseMap is the Stage method for backtrack navigation of slice-of-pointers associations.
func (stage *Stage) GetSliceOfPointersReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of AttributeDefinition
	case AttributeDefinition:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of AttributeValue
	case AttributeValue:
		switch fieldname {
		// insertion point for per direct association field
		case "EnumValues":
			res := make(map[*EnumValue][]*AttributeValue)
			for attributevalue := range stage.AttributeValues {
				for _, enumvalue_ := range attributevalue.EnumValues {
					res[enumvalue_] = append(res[enumvalue_], attributevalue)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DatatypeDefinition
	case DatatypeDefinition:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecifiedValues":
			res := make(map[*EnumValue][]*DatatypeDefinition)
			for datatypedefinition := range stage.DatatypeDefinitions {
				for _, enumvalue_ := range datatypedefinition.SpecifiedValues {
					res[enumvalue_] = append(res[enumvalue_], datatypedefinition)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramReq
	case DiagramReq:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecObjects":
			res := make(map[*SpecObject][]*DiagramReq)
			for diagramreq := range stage.DiagramReqs {
				for _, specobject_ := range diagramreq.SpecObjects {
					res[specobject_] = append(res[specobject_], diagramreq)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecObject_Shapes":
			res := make(map[*SpecObjectShape][]*DiagramReq)
			for diagramreq := range stage.DiagramReqs {
				for _, specobjectshape_ := range diagramreq.SpecObject_Shapes {
					res[specobjectshape_] = append(res[specobjectshape_], diagramreq)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelations":
			res := make(map[*SpecRelation][]*DiagramReq)
			for diagramreq := range stage.DiagramReqs {
				for _, specrelation_ := range diagramreq.SpecRelations {
					res[specrelation_] = append(res[specrelation_], diagramreq)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelation_Shapes":
			res := make(map[*SpecRelationShape][]*DiagramReq)
			for diagramreq := range stage.DiagramReqs {
				for _, specrelationshape_ := range diagramreq.SpecRelation_Shapes {
					res[specrelationshape_] = append(res[specrelationshape_], diagramreq)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of EnumValue
	case EnumValue:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		case "SubLibraries":
			res := make(map[*Library][]*Library)
			for library := range stage.Librarys {
				for _, library_ := range library.SubLibraries {
					res[library_] = append(res[library_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DatatypeDefinitions":
			res := make(map[*DatatypeDefinition][]*Library)
			for library := range stage.Librarys {
				for _, datatypedefinition_ := range library.DatatypeDefinitions {
					res[datatypedefinition_] = append(res[datatypedefinition_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecObjectTypes":
			res := make(map[*SpecObjectType][]*Library)
			for library := range stage.Librarys {
				for _, specobjecttype_ := range library.SpecObjectTypes {
					res[specobjecttype_] = append(res[specobjecttype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecificationTypes":
			res := make(map[*SpecificationType][]*Library)
			for library := range stage.Librarys {
				for _, specificationtype_ := range library.SpecificationTypes {
					res[specificationtype_] = append(res[specificationtype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelationTypes":
			res := make(map[*SpecRelationType][]*Library)
			for library := range stage.Librarys {
				for _, specrelationtype_ := range library.SpecRelationTypes {
					res[specrelationtype_] = append(res[specrelationtype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecObjects":
			res := make(map[*SpecObject][]*Library)
			for library := range stage.Librarys {
				for _, specobject_ := range library.SpecObjects {
					res[specobject_] = append(res[specobject_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelations":
			res := make(map[*SpecRelation][]*Library)
			for library := range stage.Librarys {
				for _, specrelation_ := range library.SpecRelations {
					res[specrelation_] = append(res[specrelation_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Specifications":
			res := make(map[*Specification][]*Library)
			for library := range stage.Librarys {
				for _, specification_ := range library.Specifications {
					res[specification_] = append(res[specification_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*DiagramReq][]*Library)
			for library := range stage.Librarys {
				for _, diagramreq_ := range library.Diagrams {
					res[diagramreq_] = append(res[diagramreq_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubLibrariesWhoseNodeIsExpanded":
			res := make(map[*Library][]*Library)
			for library := range stage.Librarys {
				for _, library_ := range library.SubLibrariesWhoseNodeIsExpanded {
					res[library_] = append(res[library_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecificationsWhoseNodeIsExpanded":
			res := make(map[*Specification][]*Library)
			for library := range stage.Librarys {
				for _, specification_ := range library.SpecificationsWhoseNodeIsExpanded {
					res[specification_] = append(res[specification_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecObjectsWhoseNodeIsExpanded":
			res := make(map[*SpecObject][]*Library)
			for library := range stage.Librarys {
				for _, specobject_ := range library.SpecObjectsWhoseNodeIsExpanded {
					res[specobject_] = append(res[specobject_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelationsWhoseNodeIsExpanded":
			res := make(map[*SpecRelation][]*Library)
			for library := range stage.Librarys {
				for _, specrelation_ := range library.SpecRelationsWhoseNodeIsExpanded {
					res[specrelation_] = append(res[specrelation_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecObjectTypesNodeExpanded":
			res := make(map[*SpecObjectType][]*Library)
			for library := range stage.Librarys {
				for _, specobjecttype_ := range library.SpecObjectTypesNodeExpanded {
					res[specobjecttype_] = append(res[specobjecttype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecificationTypesExpanded":
			res := make(map[*SpecificationType][]*Library)
			for library := range stage.Librarys {
				for _, specificationtype_ := range library.SpecificationTypesExpanded {
					res[specificationtype_] = append(res[specificationtype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SpecRelationTypesNodeExpanded":
			res := make(map[*SpecRelationType][]*Library)
			for library := range stage.Librarys {
				for _, specrelationtype_ := range library.SpecRelationTypesNodeExpanded {
					res[specrelationtype_] = append(res[specrelationtype_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DatatypesWhoseNodeIsExpanded":
			res := make(map[*DatatypeDefinition][]*Library)
			for library := range stage.Librarys {
				for _, datatypedefinition_ := range library.DatatypesWhoseNodeIsExpanded {
					res[datatypedefinition_] = append(res[datatypedefinition_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*DiagramReq][]*Library)
			for library := range stage.Librarys {
				for _, diagramreq_ := range library.DiagramsWhoseNodeIsExpanded {
					res[diagramreq_] = append(res[diagramreq_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecHierarchy
	case SpecHierarchy:
		switch fieldname {
		// insertion point for per direct association field
		case "Children":
			res := make(map[*SpecHierarchy][]*SpecHierarchy)
			for spechierarchy := range stage.SpecHierarchys {
				for _, spechierarchy_ := range spechierarchy.Children {
					res[spechierarchy_] = append(res[spechierarchy_], spechierarchy)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ChildrenWhoseNodeIsExpanded":
			res := make(map[*SpecHierarchy][]*SpecHierarchy)
			for spechierarchy := range stage.SpecHierarchys {
				for _, spechierarchy_ := range spechierarchy.ChildrenWhoseNodeIsExpanded {
					res[spechierarchy_] = append(res[spechierarchy_], spechierarchy)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecObject
	case SpecObject:
		switch fieldname {
		// insertion point for per direct association field
		case "Values":
			res := make(map[*AttributeValue][]*SpecObject)
			for specobject := range stage.SpecObjects {
				for _, attributevalue_ := range specobject.Values {
					res[attributevalue_] = append(res[attributevalue_], specobject)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecObjectShape
	case SpecObjectShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SpecObjectType
	case SpecObjectType:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecAttributes":
			res := make(map[*AttributeDefinition][]*SpecObjectType)
			for specobjecttype := range stage.SpecObjectTypes {
				for _, attributedefinition_ := range specobjecttype.SpecAttributes {
					res[attributedefinition_] = append(res[attributedefinition_], specobjecttype)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecRelation
	case SpecRelation:
		switch fieldname {
		// insertion point for per direct association field
		case "Values":
			res := make(map[*AttributeValue][]*SpecRelation)
			for specrelation := range stage.SpecRelations {
				for _, attributevalue_ := range specrelation.Values {
					res[attributevalue_] = append(res[attributevalue_], specrelation)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecRelationShape
	case SpecRelationShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SpecRelationType
	case SpecRelationType:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecAttributes":
			res := make(map[*AttributeDefinition][]*SpecRelationType)
			for specrelationtype := range stage.SpecRelationTypes {
				for _, attributedefinition_ := range specrelationtype.SpecAttributes {
					res[attributedefinition_] = append(res[attributedefinition_], specrelationtype)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Specification
	case Specification:
		switch fieldname {
		// insertion point for per direct association field
		case "Children":
			res := make(map[*SpecHierarchy][]*Specification)
			for specification := range stage.Specifications {
				for _, spechierarchy_ := range specification.Children {
					res[spechierarchy_] = append(res[spechierarchy_], specification)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Values":
			res := make(map[*AttributeValue][]*Specification)
			for specification := range stage.Specifications {
				for _, attributevalue_ := range specification.Values {
					res[attributevalue_] = append(res[attributevalue_], specification)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ChildrenWhoseNodeIsExpanded":
			res := make(map[*SpecHierarchy][]*Specification)
			for specification := range stage.Specifications {
				for _, spechierarchy_ := range specification.ChildrenWhoseNodeIsExpanded {
					res[spechierarchy_] = append(res[spechierarchy_], specification)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SpecificationType
	case SpecificationType:
		switch fieldname {
		// insertion point for per direct association field
		case "SpecAttributes":
			res := make(map[*AttributeDefinition][]*SpecificationType)
			for specificationtype := range stage.SpecificationTypes {
				for _, attributedefinition_ := range specificationtype.SpecAttributes {
					res[attributedefinition_] = append(res[attributedefinition_], specificationtype)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	}
	return nil
}

// GongNewInstance creates a new instance of the Gongstruct
func GongNewInstance[Type GongstructPtr]() (res Type) {
	var t Type
	return t.GongNewInstance().(Type)
}

func NewInstance[Type GongstructPtr]() (res Type) {
	return GongNewInstance[Type]()
}

func (stage *Stage) GongNewInstance[Type GongstructPtr]() (res Type) {
	res = GongNewInstance[Type]()
	var zero Type
	if res != zero {
		res.StageVoid(stage)
	}
	return res
}

func (stage *Stage) NewInstance[Type GongstructPtr]() (res Type) {
	return stage.GongNewInstance[Type]()
}

// GongGetPointerToGongstructName returns the name of the Gongstruct
// this can be usefull if one want program robust to refactoring
func GongGetPointerToGongstructName[Type GongstructIF]() (res string) {
	var t Type
	if any(t) == nil {
		return ""
	}
	return t.GongGetGongstructName()
}

func GetPointerToGongstructName[Type GongstructIF]() (res string) {
	return GongGetPointerToGongstructName[Type]()
}

type GongReverseField struct {
	GongstructName string
	Fieldname      string
}

type ReverseField = GongReverseField

// insertion point for generic get reverse fields
func (*AttributeDefinition) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "SpecObjectType",
			Fieldname: "SpecAttributes",
		},
		{
			GongstructName: "SpecRelationType",
			Fieldname: "SpecAttributes",
		},
		{
			GongstructName: "SpecificationType",
			Fieldname: "SpecAttributes",
		},
	}
}

func (*AttributeValue) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "SpecObject",
			Fieldname: "Values",
		},
		{
			GongstructName: "SpecRelation",
			Fieldname: "Values",
		},
		{
			GongstructName: "Specification",
			Fieldname: "Values",
		},
	}
}

func (*DatatypeDefinition) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "DatatypeDefinitions",
		},
		{
			GongstructName: "Library",
			Fieldname: "DatatypesWhoseNodeIsExpanded",
		},
	}
}

func (*DiagramReq) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "Diagrams",
		},
		{
			GongstructName: "Library",
			Fieldname: "DiagramsWhoseNodeIsExpanded",
		},
	}
}

func (*EnumValue) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "AttributeValue",
			Fieldname: "EnumValues",
		},
		{
			GongstructName: "DatatypeDefinition",
			Fieldname: "SpecifiedValues",
		},
	}
}

func (*Library) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "SubLibraries",
		},
		{
			GongstructName: "Library",
			Fieldname: "SubLibrariesWhoseNodeIsExpanded",
		},
	}
}

func (*SpecHierarchy) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "SpecHierarchy",
			Fieldname: "Children",
		},
		{
			GongstructName: "SpecHierarchy",
			Fieldname: "ChildrenWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Specification",
			Fieldname: "Children",
		},
		{
			GongstructName: "Specification",
			Fieldname: "ChildrenWhoseNodeIsExpanded",
		},
	}
}

func (*SpecObject) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramReq",
			Fieldname: "SpecObjects",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecObjects",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecObjectsWhoseNodeIsExpanded",
		},
	}
}

func (*SpecObjectShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramReq",
			Fieldname: "SpecObject_Shapes",
		},
	}
}

func (*SpecObjectType) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "SpecObjectTypes",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecObjectTypesNodeExpanded",
		},
	}
}

func (*SpecRelation) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramReq",
			Fieldname: "SpecRelations",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecRelations",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecRelationsWhoseNodeIsExpanded",
		},
	}
}

func (*SpecRelationShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramReq",
			Fieldname: "SpecRelation_Shapes",
		},
	}
}

func (*SpecRelationType) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "SpecRelationTypes",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecRelationTypesNodeExpanded",
		},
	}
}

func (*Specification) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "Specifications",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecificationsWhoseNodeIsExpanded",
		},
	}
}

func (*SpecificationType) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "SpecificationTypes",
		},
		{
			GongstructName: "Library",
			Fieldname: "SpecificationTypesExpanded",
		},
	}
}


func GongGetReverseFields[Type GongstructIF]() (res []GongReverseField) {
	var t Type
	if any(t) == nil {
		return nil
	}
	return t.GongGetReverseFields()
}

func GetReverseFields[Type GongstructIF]() (res []GongReverseField) {
	return GongGetReverseFields[Type]()
}

// insertion point for get fields header method
func (attributedefinition *AttributeDefinition) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Datatype",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DatatypeDefinition",
		},
		{
			Name:               "IsEditable",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "MultiValued",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "DefaultValue",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ShowInTable",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowInTitle",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowInSubject",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Rank",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (attributevalue *AttributeValue) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Definition",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "AttributeDefinition",
		},
		{
			Name:               "StringValue",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "XHTMLValue",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IntValue",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "RealValue",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "BoolValue",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "DateValue",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "EnumValues",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "EnumValue",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (datatypedefinition *DatatypeDefinition) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Kind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "DatatypeKind",
		},
		{
			Name:               "MaxLength",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Min",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Max",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Accuracy",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:                 "SpecifiedValues",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "EnumValue",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (diagramreq *DiagramReq) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsChecked",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsEditable_",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsShowPrefix",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsInAutoLayoutMode",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "DefaultBoxWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "DefaultBoxHeigth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "SpecObjects",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "SpecObject_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObjectShape",
		},
		{
			Name:                 "SpecRelations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelation",
		},
		{
			Name:                 "SpecRelation_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelationShape",
		},
		{
			Name:               "IsSpecObjectsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsSpecRelationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (enumvalue *EnumValue) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Key",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "OtherContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (library *Library) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Title",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Comment",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "CreationTime",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RepositoryID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ReqIFToolID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ReqIFVersion",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "SourceToolID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubLibraries",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
		},
		{
			Name:                 "DatatypeDefinitions",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DatatypeDefinition",
		},
		{
			Name:                 "SpecObjectTypes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObjectType",
		},
		{
			Name:                 "SpecificationTypes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecificationType",
		},
		{
			Name:                 "SpecRelationTypes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelationType",
		},
		{
			Name:                 "SpecObjects",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "SpecRelations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelation",
		},
		{
			Name:                 "Specifications",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Specification",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramReq",
		},
		{
			Name:               "IsRootLibrary",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NbPixPerCharacter",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "LogoSVGFile",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsSubLibrariesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubLibrariesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
		},
		{
			Name:               "IsSpecificationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SpecificationsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Specification",
		},
		{
			Name:               "IsSpecObjectsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SpecObjectsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:               "IsSpecRelationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SpecRelationsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelation",
		},
		{
			Name:               "IsSpecTypesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SpecObjectTypesNodeExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecObjectType",
		},
		{
			Name:                 "SpecificationTypesExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecificationType",
		},
		{
			Name:                 "SpecRelationTypesNodeExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecRelationType",
		},
		{
			Name:               "IsDatatypesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DatatypesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DatatypeDefinition",
		},
		{
			Name:               "IsDiagramsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramReq",
		},
	}
	return
}

func (spechierarchy *SpecHierarchy) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsEditable",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTableInternal",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Object",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "Children",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecHierarchy",
		},
		{
			Name:               "IsChildrenNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ChildrenWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecHierarchy",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specobject *SpecObject) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObjectType",
		},
		{
			Name:               "PUID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ChapterName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Text",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Values",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeValue",
		},
		{
			Name:                 "IF_to_allocations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_allocation",
		},
		{
			Name:                 "IF_to_verifications",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_verification",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "LayoutDirection",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "LayoutDirection",
		},
	}
	return
}

func (specobjectshape *SpecObjectShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SpecObject",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsLayoutDirectionDifferent",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specobjecttype *SpecObjectType) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SpecAttributes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeDefinition",
		},
		{
			Name:               "IsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowIdentifier",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowName",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowRelations",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsHeading",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specrelation *SpecRelation) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecRelationType",
		},
		{
			Name:                 "Source",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "Target",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "Values",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeValue",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specrelationshape *SpecRelationShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SpecRelation",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecRelation",
		},
		{
			Name:                 "Start",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:                 "End",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecObject",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (specrelationtype *SpecRelationType) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SpecAttributes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeDefinition",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specification *Specification) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SpecificationType",
		},
		{
			Name:                 "Children",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecHierarchy",
		},
		{
			Name:                 "Values",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeValue",
		},
		{
			Name:               "IsChildrenNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ChildrenWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SpecHierarchy",
		},
		{
			Name:               "IsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsSelected",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsWithHeadingNumbering",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (specificationtype *SpecificationType) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Identifier",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LastChange",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SpecAttributes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeDefinition",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

// GongGetFieldsFromPointer return the array of the fields
func GongGetFieldsFromPointer[Type GongstructPtr]() (res []GongFieldHeader) {
	var ret Type
	return ret.GongGetFieldHeaders()
}

func GetFieldsFromPointer[Type GongstructPtr]() (res []GongFieldHeader) {
	return GongGetFieldsFromPointer[Type]()
}

type GongFieldValueType string

const (
	GongFieldValueTypeInt             GongFieldValueType = "GongFieldValueTypeInt"
	GongFieldValueTypeIntDuration     GongFieldValueType = "GongFieldValueTypeIntDuration"
	GongFieldValueTypeFloat           GongFieldValueType = "GongFieldValueTypeFloat"
	GongFieldValueTypeBool            GongFieldValueType = "GongFieldValueTypeBool"
	GongFieldValueTypeString          GongFieldValueType = "GongFieldValueTypeString"
	GongFieldValueTypeDate            GongFieldValueType = "GongFieldValueTypeDate"
	GongFieldValueTypeBasicKind       GongFieldValueType = "GongFieldValueTypeBasicKind"
	GongFieldValueTypePointer         GongFieldValueType = "GongFieldValueTypePointer"
	GongFieldValueTypeSliceOfPointers GongFieldValueType = "GongFieldValueTypeSliceOfPointers"
)

type GongFieldValue struct {
	GongFieldValueType
	valueString string
	valueInt    int
	valueFloat  float64
	valueBool   bool

	// in case of a pointer, the ID of the pointed element
	// in case of a slice of pointers, the IDs, separated by semi columbs
	ids string
}

type GongFieldHeader struct {
	Name string
	GongFieldValueType
	TargetGongstructName string
}

func (gongValueField *GongFieldValue) GetValueString() string {
	return gongValueField.valueString
}

func (gongValueField *GongFieldValue) GetValueInt() int {
	return gongValueField.valueInt
}

func (gongValueField *GongFieldValue) GetValueFloat() float64 {
	return gongValueField.valueFloat
}

func (gongValueField *GongFieldValue) GetValueBool() bool {
	return gongValueField.valueBool
}

// insertion point for generic get gongstruct field value
func (attributedefinition *AttributeDefinition) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = attributedefinition.Name
	case "Identifier":
		res.valueString = attributedefinition.Identifier
	case "Description":
		res.valueString = attributedefinition.Description
	case "LastChange":
		res.valueString = attributedefinition.LastChange
	case "Datatype":
		res.GongFieldValueType = GongFieldValueTypePointer
		if attributedefinition.Datatype != nil {
			res.valueString = attributedefinition.Datatype.Name
			res.ids = attributedefinition.Datatype.GongGetUUID(stage)
		}
	case "IsEditable":
		res.valueString = fmt.Sprintf("%t", attributedefinition.IsEditable)
		res.valueBool = attributedefinition.IsEditable
		res.GongFieldValueType = GongFieldValueTypeBool
	case "MultiValued":
		res.valueString = fmt.Sprintf("%t", attributedefinition.MultiValued)
		res.valueBool = attributedefinition.MultiValued
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DefaultValue":
		res.valueString = attributedefinition.DefaultValue
	case "ShowInTable":
		res.valueString = fmt.Sprintf("%t", attributedefinition.ShowInTable)
		res.valueBool = attributedefinition.ShowInTable
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowInTitle":
		res.valueString = fmt.Sprintf("%t", attributedefinition.ShowInTitle)
		res.valueBool = attributedefinition.ShowInTitle
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowInSubject":
		res.valueString = fmt.Sprintf("%t", attributedefinition.ShowInSubject)
		res.valueBool = attributedefinition.ShowInSubject
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Rank":
		res.valueString = fmt.Sprintf("%d", attributedefinition.Rank)
		res.valueInt = attributedefinition.Rank
		res.GongFieldValueType = GongFieldValueTypeInt
	case "ComputedPrefix":
		res.valueString = attributedefinition.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", attributedefinition.IsExpanded)
		res.valueBool = attributedefinition.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (attributevalue *AttributeValue) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = attributevalue.Name
	case "Definition":
		res.GongFieldValueType = GongFieldValueTypePointer
		if attributevalue.Definition != nil {
			res.valueString = attributevalue.Definition.Name
			res.ids = attributevalue.Definition.GongGetUUID(stage)
		}
	case "StringValue":
		res.valueString = attributevalue.StringValue
	case "XHTMLValue":
		res.valueString = attributevalue.XHTMLValue
	case "IntValue":
		res.valueString = fmt.Sprintf("%d", attributevalue.IntValue)
		res.valueInt = attributevalue.IntValue
		res.GongFieldValueType = GongFieldValueTypeInt
	case "RealValue":
		res.valueString = fmt.Sprintf("%f", attributevalue.RealValue)
		res.valueFloat = attributevalue.RealValue
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "BoolValue":
		res.valueString = fmt.Sprintf("%t", attributevalue.BoolValue)
		res.valueBool = attributevalue.BoolValue
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DateValue":
		res.valueString = attributevalue.DateValue
	case "EnumValues":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range attributevalue.EnumValues {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = attributevalue.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", attributevalue.IsExpanded)
		res.valueBool = attributevalue.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (datatypedefinition *DatatypeDefinition) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = datatypedefinition.Name
	case "Identifier":
		res.valueString = datatypedefinition.Identifier
	case "Description":
		res.valueString = datatypedefinition.Description
	case "LastChange":
		res.valueString = datatypedefinition.LastChange
	case "Kind":
		enum := datatypedefinition.Kind
		res.valueString = enum.ToCodeString()
	case "MaxLength":
		res.valueString = fmt.Sprintf("%d", datatypedefinition.MaxLength)
		res.valueInt = datatypedefinition.MaxLength
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Min":
		res.valueString = fmt.Sprintf("%d", datatypedefinition.Min)
		res.valueInt = datatypedefinition.Min
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Max":
		res.valueString = fmt.Sprintf("%d", datatypedefinition.Max)
		res.valueInt = datatypedefinition.Max
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Accuracy":
		res.valueString = fmt.Sprintf("%d", datatypedefinition.Accuracy)
		res.valueInt = datatypedefinition.Accuracy
		res.GongFieldValueType = GongFieldValueTypeInt
	case "SpecifiedValues":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range datatypedefinition.SpecifiedValues {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = datatypedefinition.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", datatypedefinition.IsExpanded)
		res.valueBool = datatypedefinition.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagramreq *DiagramReq) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramreq.Name
	case "Description":
		res.valueString = diagramreq.Description
	case "ComputedPrefix":
		res.valueString = diagramreq.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsExpanded)
		res.valueBool = diagramreq.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsChecked)
		res.valueBool = diagramreq.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsEditable_)
		res.valueBool = diagramreq.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsShowPrefix)
		res.valueBool = diagramreq.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInAutoLayoutMode":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsInAutoLayoutMode)
		res.valueBool = diagramreq.IsInAutoLayoutMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramreq.Width)
		res.valueFloat = diagramreq.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramreq.Height)
		res.valueFloat = diagramreq.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagramreq.DefaultBoxWidth)
		res.valueFloat = diagramreq.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagramreq.DefaultBoxHeigth)
		res.valueFloat = diagramreq.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "SpecObjects":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramreq.SpecObjects {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecObject_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramreq.SpecObject_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecRelations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramreq.SpecRelations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecRelation_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramreq.SpecRelation_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSpecObjectsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsSpecObjectsNodeExpanded)
		res.valueBool = diagramreq.IsSpecObjectsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsSpecRelationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramreq.IsSpecRelationsNodeExpanded)
		res.valueBool = diagramreq.IsSpecRelationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (enumvalue *EnumValue) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = enumvalue.Name
	case "Identifier":
		res.valueString = enumvalue.Identifier
	case "Description":
		res.valueString = enumvalue.Description
	case "LastChange":
		res.valueString = enumvalue.LastChange
	case "Key":
		res.valueString = fmt.Sprintf("%d", enumvalue.Key)
		res.valueInt = enumvalue.Key
		res.GongFieldValueType = GongFieldValueTypeInt
	case "OtherContent":
		res.valueString = enumvalue.OtherContent
	case "ComputedPrefix":
		res.valueString = enumvalue.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", enumvalue.IsExpanded)
		res.valueBool = enumvalue.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (library *Library) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = library.Name
	case "Description":
		res.valueString = library.Description
	case "Identifier":
		res.valueString = library.Identifier
	case "Title":
		res.valueString = library.Title
	case "Comment":
		res.valueString = library.Comment
	case "CreationTime":
		res.valueString = library.CreationTime
	case "RepositoryID":
		res.valueString = library.RepositoryID
	case "ReqIFToolID":
		res.valueString = library.ReqIFToolID
	case "ReqIFVersion":
		res.valueString = library.ReqIFVersion
	case "SourceToolID":
		res.valueString = library.SourceToolID
	case "ComputedPrefix":
		res.valueString = library.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsExpanded)
		res.valueBool = library.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubLibraries":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SubLibraries {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DatatypeDefinitions":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DatatypeDefinitions {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecObjectTypes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecObjectTypes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecificationTypes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecificationTypes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecRelationTypes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecRelationTypes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecObjects":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecObjects {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecRelations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecRelations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Specifications":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Specifications {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Diagrams":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Diagrams {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsRootLibrary":
		res.valueString = fmt.Sprintf("%t", library.IsRootLibrary)
		res.valueBool = library.IsRootLibrary
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NbPixPerCharacter":
		res.valueString = fmt.Sprintf("%f", library.NbPixPerCharacter)
		res.valueFloat = library.NbPixPerCharacter
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "LogoSVGFile":
		res.valueString = library.LogoSVGFile
	case "IsSubLibrariesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSubLibrariesNodeExpanded)
		res.valueBool = library.IsSubLibrariesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubLibrariesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SubLibrariesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSpecificationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSpecificationsNodeExpanded)
		res.valueBool = library.IsSpecificationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SpecificationsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecificationsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSpecObjectsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSpecObjectsNodeExpanded)
		res.valueBool = library.IsSpecObjectsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SpecObjectsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecObjectsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSpecRelationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSpecRelationsNodeExpanded)
		res.valueBool = library.IsSpecRelationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SpecRelationsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecRelationsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSpecTypesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSpecTypesNodeExpanded)
		res.valueBool = library.IsSpecTypesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SpecObjectTypesNodeExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecObjectTypesNodeExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecificationTypesExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecificationTypesExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SpecRelationTypesNodeExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SpecRelationTypesNodeExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDatatypesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDatatypesNodeExpanded)
		res.valueBool = library.IsDatatypesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DatatypesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DatatypesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDiagramsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDiagramsNodeExpanded)
		res.valueBool = library.IsDiagramsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DiagramsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DiagramsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (spechierarchy *SpecHierarchy) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = spechierarchy.Name
	case "Identifier":
		res.valueString = spechierarchy.Identifier
	case "Description":
		res.valueString = spechierarchy.Description
	case "LastChange":
		res.valueString = spechierarchy.LastChange
	case "IsEditable":
		res.valueString = fmt.Sprintf("%t", spechierarchy.IsEditable)
		res.valueBool = spechierarchy.IsEditable
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTableInternal":
		res.valueString = fmt.Sprintf("%t", spechierarchy.IsTableInternal)
		res.valueBool = spechierarchy.IsTableInternal
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Object":
		res.GongFieldValueType = GongFieldValueTypePointer
		if spechierarchy.Object != nil {
			res.valueString = spechierarchy.Object.Name
			res.ids = spechierarchy.Object.GongGetUUID(stage)
		}
	case "Children":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range spechierarchy.Children {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsChildrenNodeExpanded":
		res.valueString = fmt.Sprintf("%t", spechierarchy.IsChildrenNodeExpanded)
		res.valueBool = spechierarchy.IsChildrenNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ChildrenWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range spechierarchy.ChildrenWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = spechierarchy.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", spechierarchy.IsExpanded)
		res.valueBool = spechierarchy.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specobject *SpecObject) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specobject.Name
	case "Identifier":
		res.valueString = specobject.Identifier
	case "Description":
		res.valueString = specobject.Description
	case "LastChange":
		res.valueString = specobject.LastChange
	case "Type":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specobject.Type != nil {
			res.valueString = specobject.Type.Name
			res.ids = specobject.Type.GongGetUUID(stage)
		}
	case "PUID":
		res.valueString = specobject.PUID
	case "ChapterName":
		res.valueString = specobject.ChapterName
	case "Text":
		res.valueString = specobject.Text
	case "Values":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specobject.Values {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_allocations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range specobject.IF_to_allocations {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}
	case "IF_to_verifications":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range specobject.IF_to_verifications {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}
	case "ComputedPrefix":
		res.valueString = specobject.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specobject.IsExpanded)
		res.valueBool = specobject.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LayoutDirection":
		enum := specobject.LayoutDirection
		res.valueString = enum.ToCodeString()
	}
	return
}

func (specobjectshape *SpecObjectShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specobjectshape.Name
	case "SpecObject":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specobjectshape.SpecObject != nil {
			res.valueString = specobjectshape.SpecObject.Name
			res.ids = specobjectshape.SpecObject.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", specobjectshape.X)
		res.valueFloat = specobjectshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", specobjectshape.Y)
		res.valueFloat = specobjectshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", specobjectshape.Width)
		res.valueFloat = specobjectshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", specobjectshape.Height)
		res.valueFloat = specobjectshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", specobjectshape.IsHidden)
		res.valueBool = specobjectshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", specobjectshape.IsPresentationOverridden)
		res.valueBool = specobjectshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = specobjectshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", specobjectshape.FillOpacity)
		res.valueFloat = specobjectshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = specobjectshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", specobjectshape.StrokeWidth)
		res.valueFloat = specobjectshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", specobjectshape.StrokeOpacity)
		res.valueFloat = specobjectshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = specobjectshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", specobjectshape.RX)
		res.valueFloat = specobjectshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = specobjectshape.FontSize
	case "FontWeight":
		res.valueString = specobjectshape.FontWeight
	case "FontColor":
		res.valueString = specobjectshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", specobjectshape.IsLayoutDirectionDifferent)
		res.valueBool = specobjectshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specobjecttype *SpecObjectType) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specobjecttype.Name
	case "Identifier":
		res.valueString = specobjecttype.Identifier
	case "Description":
		res.valueString = specobjecttype.Description
	case "LastChange":
		res.valueString = specobjecttype.LastChange
	case "SpecAttributes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specobjecttype.SpecAttributes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", specobjecttype.IsNodeExpanded)
		res.valueBool = specobjecttype.IsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowIdentifier":
		res.valueString = fmt.Sprintf("%t", specobjecttype.ShowIdentifier)
		res.valueBool = specobjecttype.ShowIdentifier
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowName":
		res.valueString = fmt.Sprintf("%t", specobjecttype.ShowName)
		res.valueBool = specobjecttype.ShowName
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowRelations":
		res.valueString = fmt.Sprintf("%t", specobjecttype.ShowRelations)
		res.valueBool = specobjecttype.ShowRelations
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsHeading":
		res.valueString = fmt.Sprintf("%t", specobjecttype.IsHeading)
		res.valueBool = specobjecttype.IsHeading
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = specobjecttype.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specobjecttype.IsExpanded)
		res.valueBool = specobjecttype.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specrelation *SpecRelation) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specrelation.Name
	case "Identifier":
		res.valueString = specrelation.Identifier
	case "Description":
		res.valueString = specrelation.Description
	case "LastChange":
		res.valueString = specrelation.LastChange
	case "Type":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelation.Type != nil {
			res.valueString = specrelation.Type.Name
			res.ids = specrelation.Type.GongGetUUID(stage)
		}
	case "Source":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelation.Source != nil {
			res.valueString = specrelation.Source.Name
			res.ids = specrelation.Source.GongGetUUID(stage)
		}
	case "Target":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelation.Target != nil {
			res.valueString = specrelation.Target.Name
			res.ids = specrelation.Target.GongGetUUID(stage)
		}
	case "Values":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specrelation.Values {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = specrelation.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specrelation.IsExpanded)
		res.valueBool = specrelation.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specrelationshape *SpecRelationShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specrelationshape.Name
	case "SpecRelation":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelationshape.SpecRelation != nil {
			res.valueString = specrelationshape.SpecRelation.Name
			res.ids = specrelationshape.SpecRelation.GongGetUUID(stage)
		}
	case "Start":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelationshape.Start != nil {
			res.valueString = specrelationshape.Start.Name
			res.ids = specrelationshape.Start.GongGetUUID(stage)
		}
	case "End":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specrelationshape.End != nil {
			res.valueString = specrelationshape.End.Name
			res.ids = specrelationshape.End.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", specrelationshape.StartRatio)
		res.valueFloat = specrelationshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", specrelationshape.EndRatio)
		res.valueFloat = specrelationshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := specrelationshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := specrelationshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", specrelationshape.CornerOffsetRatio)
		res.valueFloat = specrelationshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", specrelationshape.IsHidden)
		res.valueBool = specrelationshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", specrelationshape.IsPresentationOverridden)
		res.valueBool = specrelationshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = specrelationshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", specrelationshape.StrokeWidth)
		res.valueFloat = specrelationshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", specrelationshape.StrokeOpacity)
		res.valueFloat = specrelationshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = specrelationshape.StrokeDashArray
	case "FontSize":
		res.valueString = specrelationshape.FontSize
	case "FontColor":
		res.valueString = specrelationshape.FontColor
	}
	return
}

func (specrelationtype *SpecRelationType) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specrelationtype.Name
	case "Identifier":
		res.valueString = specrelationtype.Identifier
	case "Description":
		res.valueString = specrelationtype.Description
	case "LastChange":
		res.valueString = specrelationtype.LastChange
	case "SpecAttributes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specrelationtype.SpecAttributes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = specrelationtype.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specrelationtype.IsExpanded)
		res.valueBool = specrelationtype.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specification *Specification) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specification.Name
	case "Identifier":
		res.valueString = specification.Identifier
	case "Description":
		res.valueString = specification.Description
	case "LastChange":
		res.valueString = specification.LastChange
	case "Type":
		res.GongFieldValueType = GongFieldValueTypePointer
		if specification.Type != nil {
			res.valueString = specification.Type.Name
			res.ids = specification.Type.GongGetUUID(stage)
		}
	case "Children":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specification.Children {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Values":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specification.Values {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsChildrenNodeExpanded":
		res.valueString = fmt.Sprintf("%t", specification.IsChildrenNodeExpanded)
		res.valueBool = specification.IsChildrenNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ChildrenWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specification.ChildrenWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", specification.IsNodeExpanded)
		res.valueBool = specification.IsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsSelected":
		res.valueString = fmt.Sprintf("%t", specification.IsSelected)
		res.valueBool = specification.IsSelected
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsWithHeadingNumbering":
		res.valueString = fmt.Sprintf("%t", specification.IsWithHeadingNumbering)
		res.valueBool = specification.IsWithHeadingNumbering
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = specification.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specification.IsExpanded)
		res.valueBool = specification.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (specificationtype *SpecificationType) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = specificationtype.Name
	case "Identifier":
		res.valueString = specificationtype.Identifier
	case "Description":
		res.valueString = specificationtype.Description
	case "LastChange":
		res.valueString = specificationtype.LastChange
	case "SpecAttributes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range specificationtype.SpecAttributes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = specificationtype.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", specificationtype.IsExpanded)
		res.valueBool = specificationtype.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (stage *Stage) GetFieldStringValueFromPointer(instance GongstructIF, fieldName string) (res GongFieldValue) {
	res = instance.GongGetFieldValue(fieldName, stage)
	return
}

func GetFieldStringValueFromPointer(instance GongstructIF, fieldName string, stage *Stage) (res GongFieldValue) {
	return stage.GetFieldStringValueFromPointer(instance, fieldName)
}

// insertion point for generic get gongstruct name
func (attributedefinition *AttributeDefinition) GongGetGongstructName() string {
	return "AttributeDefinition"
}

func (attributevalue *AttributeValue) GongGetGongstructName() string {
	return "AttributeValue"
}

func (datatypedefinition *DatatypeDefinition) GongGetGongstructName() string {
	return "DatatypeDefinition"
}

func (diagramreq *DiagramReq) GongGetGongstructName() string {
	return "DiagramReq"
}

func (enumvalue *EnumValue) GongGetGongstructName() string {
	return "EnumValue"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (spechierarchy *SpecHierarchy) GongGetGongstructName() string {
	return "SpecHierarchy"
}

func (specobject *SpecObject) GongGetGongstructName() string {
	return "SpecObject"
}

func (specobjectshape *SpecObjectShape) GongGetGongstructName() string {
	return "SpecObjectShape"
}

func (specobjecttype *SpecObjectType) GongGetGongstructName() string {
	return "SpecObjectType"
}

func (specrelation *SpecRelation) GongGetGongstructName() string {
	return "SpecRelation"
}

func (specrelationshape *SpecRelationShape) GongGetGongstructName() string {
	return "SpecRelationShape"
}

func (specrelationtype *SpecRelationType) GongGetGongstructName() string {
	return "SpecRelationType"
}

func (specification *Specification) GongGetGongstructName() string {
	return "Specification"
}

func (specificationtype *SpecificationType) GongGetGongstructName() string {
	return "SpecificationType"
}

func GongGetGongstructNameFromPointer(instance GongstructIF) (res string) {
	res = instance.GongGetGongstructName()
	return
}

func GetGongstructNameFromPointer(instance GongstructIF) (res string) {
	return GongGetGongstructNameFromPointer(instance)
}

func (stage *Stage) ResetMapStrings() {
	// insertion point for generic get gongstruct name
	__gong__rebuildMapString(stage.AttributeDefinitions, &stage.AttributeDefinitions_mapString)

	__gong__rebuildMapString(stage.AttributeValues, &stage.AttributeValues_mapString)

	__gong__rebuildMapString(stage.DatatypeDefinitions, &stage.DatatypeDefinitions_mapString)

	__gong__rebuildMapString(stage.DiagramReqs, &stage.DiagramReqs_mapString)

	__gong__rebuildMapString(stage.EnumValues, &stage.EnumValues_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.SpecHierarchys, &stage.SpecHierarchys_mapString)

	__gong__rebuildMapString(stage.SpecObjects, &stage.SpecObjects_mapString)

	__gong__rebuildMapString(stage.SpecObjectShapes, &stage.SpecObjectShapes_mapString)

	__gong__rebuildMapString(stage.SpecObjectTypes, &stage.SpecObjectTypes_mapString)

	__gong__rebuildMapString(stage.SpecRelations, &stage.SpecRelations_mapString)

	__gong__rebuildMapString(stage.SpecRelationShapes, &stage.SpecRelationShapes_mapString)

	__gong__rebuildMapString(stage.SpecRelationTypes, &stage.SpecRelationTypes_mapString)

	__gong__rebuildMapString(stage.Specifications, &stage.Specifications_mapString)

	__gong__rebuildMapString(stage.SpecificationTypes, &stage.SpecificationTypes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

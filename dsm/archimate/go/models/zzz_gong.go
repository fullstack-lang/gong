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
	ArchimateElements                map[*ArchimateElement]struct{}
	ArchimateElements_instance       map[*ArchimateElement]*ArchimateElement
	ArchimateElements_mapString      map[string]*ArchimateElement
	ArchimateElementOrder            uint
	ArchimateElement_stagedOrder     map[*ArchimateElement]uint
	ArchimateElement_orderStaged     map[uint]*ArchimateElement
	ArchimateElements_reference      map[*ArchimateElement]*ArchimateElement
	ArchimateElements_referenceOrder map[*ArchimateElement]uint

	// insertion point for slice of pointers maps
	ArchimateElement_Properties_reverseMap map[*Property]*ArchimateElement

	OnAfterArchimateElementCreateCallback GongOnAfterCreateInterface[ArchimateElement]
	OnAfterArchimateElementUpdateCallback GongOnAfterUpdateInterface[ArchimateElement]
	OnAfterArchimateElementDeleteCallback GongOnAfterDeleteInterface[ArchimateElement]

	ConnectionShapes                map[*ConnectionShape]struct{}
	ConnectionShapes_instance       map[*ConnectionShape]*ConnectionShape
	ConnectionShapes_mapString      map[string]*ConnectionShape
	ConnectionShapeOrder            uint
	ConnectionShape_stagedOrder     map[*ConnectionShape]uint
	ConnectionShape_orderStaged     map[uint]*ConnectionShape
	ConnectionShapes_reference      map[*ConnectionShape]*ConnectionShape
	ConnectionShapes_referenceOrder map[*ConnectionShape]uint

	// insertion point for slice of pointers maps
	ConnectionShape_ControlPointShapes_reverseMap map[*ControlPointShape]*ConnectionShape

	ConnectionShape_Properties_reverseMap map[*Property]*ConnectionShape

	OnAfterConnectionShapeCreateCallback GongOnAfterCreateInterface[ConnectionShape]
	OnAfterConnectionShapeUpdateCallback GongOnAfterUpdateInterface[ConnectionShape]
	OnAfterConnectionShapeDeleteCallback GongOnAfterDeleteInterface[ConnectionShape]

	ControlPointShapes                map[*ControlPointShape]struct{}
	ControlPointShapes_instance       map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_mapString      map[string]*ControlPointShape
	ControlPointShapeOrder            uint
	ControlPointShape_stagedOrder     map[*ControlPointShape]uint
	ControlPointShape_orderStaged     map[uint]*ControlPointShape
	ControlPointShapes_reference      map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_referenceOrder map[*ControlPointShape]uint

	// insertion point for slice of pointers maps
	OnAfterControlPointShapeCreateCallback GongOnAfterCreateInterface[ControlPointShape]
	OnAfterControlPointShapeUpdateCallback GongOnAfterUpdateInterface[ControlPointShape]
	OnAfterControlPointShapeDeleteCallback GongOnAfterDeleteInterface[ControlPointShape]

	Diagrams                map[*Diagram]struct{}
	Diagrams_instance       map[*Diagram]*Diagram
	Diagrams_mapString      map[string]*Diagram
	DiagramOrder            uint
	Diagram_stagedOrder     map[*Diagram]uint
	Diagram_orderStaged     map[uint]*Diagram
	Diagrams_reference      map[*Diagram]*Diagram
	Diagrams_referenceOrder map[*Diagram]uint

	// insertion point for slice of pointers maps
	Diagram_Properties_reverseMap map[*Property]*Diagram

	Diagram_Elements_reverseMap map[*ArchimateElement]*Diagram

	Diagram_Element_Shapes_reverseMap map[*ElementShape]*Diagram

	Diagram_Group_Shapes_reverseMap map[*DiagramGroupShape]*Diagram

	Diagram_Note_Shapes_reverseMap map[*DiagramNoteShape]*Diagram

	Diagram_Relationships_reverseMap map[*Relationship]*Diagram

	Diagram_Connection_Shapes_reverseMap map[*ConnectionShape]*Diagram

	Diagram_ElementsWhoseNodeIsExpanded_reverseMap map[*ArchimateElement]*Diagram

	OnAfterDiagramCreateCallback GongOnAfterCreateInterface[Diagram]
	OnAfterDiagramUpdateCallback GongOnAfterUpdateInterface[Diagram]
	OnAfterDiagramDeleteCallback GongOnAfterDeleteInterface[Diagram]

	DiagramGroupShapes                map[*DiagramGroupShape]struct{}
	DiagramGroupShapes_instance       map[*DiagramGroupShape]*DiagramGroupShape
	DiagramGroupShapes_mapString      map[string]*DiagramGroupShape
	DiagramGroupShapeOrder            uint
	DiagramGroupShape_stagedOrder     map[*DiagramGroupShape]uint
	DiagramGroupShape_orderStaged     map[uint]*DiagramGroupShape
	DiagramGroupShapes_reference      map[*DiagramGroupShape]*DiagramGroupShape
	DiagramGroupShapes_referenceOrder map[*DiagramGroupShape]uint

	// insertion point for slice of pointers maps
	DiagramGroupShape_Properties_reverseMap map[*Property]*DiagramGroupShape

	OnAfterDiagramGroupShapeCreateCallback GongOnAfterCreateInterface[DiagramGroupShape]
	OnAfterDiagramGroupShapeUpdateCallback GongOnAfterUpdateInterface[DiagramGroupShape]
	OnAfterDiagramGroupShapeDeleteCallback GongOnAfterDeleteInterface[DiagramGroupShape]

	DiagramNoteShapes                map[*DiagramNoteShape]struct{}
	DiagramNoteShapes_instance       map[*DiagramNoteShape]*DiagramNoteShape
	DiagramNoteShapes_mapString      map[string]*DiagramNoteShape
	DiagramNoteShapeOrder            uint
	DiagramNoteShape_stagedOrder     map[*DiagramNoteShape]uint
	DiagramNoteShape_orderStaged     map[uint]*DiagramNoteShape
	DiagramNoteShapes_reference      map[*DiagramNoteShape]*DiagramNoteShape
	DiagramNoteShapes_referenceOrder map[*DiagramNoteShape]uint

	// insertion point for slice of pointers maps
	DiagramNoteShape_Properties_reverseMap map[*Property]*DiagramNoteShape

	OnAfterDiagramNoteShapeCreateCallback GongOnAfterCreateInterface[DiagramNoteShape]
	OnAfterDiagramNoteShapeUpdateCallback GongOnAfterUpdateInterface[DiagramNoteShape]
	OnAfterDiagramNoteShapeDeleteCallback GongOnAfterDeleteInterface[DiagramNoteShape]

	ElementShapes                map[*ElementShape]struct{}
	ElementShapes_instance       map[*ElementShape]*ElementShape
	ElementShapes_mapString      map[string]*ElementShape
	ElementShapeOrder            uint
	ElementShape_stagedOrder     map[*ElementShape]uint
	ElementShape_orderStaged     map[uint]*ElementShape
	ElementShapes_reference      map[*ElementShape]*ElementShape
	ElementShapes_referenceOrder map[*ElementShape]uint

	// insertion point for slice of pointers maps
	ElementShape_Properties_reverseMap map[*Property]*ElementShape

	OnAfterElementShapeCreateCallback GongOnAfterCreateInterface[ElementShape]
	OnAfterElementShapeUpdateCallback GongOnAfterUpdateInterface[ElementShape]
	OnAfterElementShapeDeleteCallback GongOnAfterDeleteInterface[ElementShape]

	Folders                map[*Folder]struct{}
	Folders_instance       map[*Folder]*Folder
	Folders_mapString      map[string]*Folder
	FolderOrder            uint
	Folder_stagedOrder     map[*Folder]uint
	Folder_orderStaged     map[uint]*Folder
	Folders_reference      map[*Folder]*Folder
	Folders_referenceOrder map[*Folder]uint

	// insertion point for slice of pointers maps
	Folder_SubFolders_reverseMap map[*Folder]*Folder

	Folder_Elements_reverseMap map[*ArchimateElement]*Folder

	Folder_Relationships_reverseMap map[*Relationship]*Folder

	Folder_Diagrams_reverseMap map[*Diagram]*Folder

	Folder_Properties_reverseMap map[*Property]*Folder

	Folder_SubFoldersWhoseNodeIsExpanded_reverseMap map[*Folder]*Folder

	Folder_ElementsWhoseNodeIsExpanded_reverseMap map[*ArchimateElement]*Folder

	Folder_RelationshipsWhoseNodeIsExpanded_reverseMap map[*Relationship]*Folder

	Folder_DiagramsWhoseNodeIsExpanded_reverseMap map[*Diagram]*Folder

	OnAfterFolderCreateCallback GongOnAfterCreateInterface[Folder]
	OnAfterFolderUpdateCallback GongOnAfterUpdateInterface[Folder]
	OnAfterFolderDeleteCallback GongOnAfterDeleteInterface[Folder]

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

	Library_Folders_reverseMap map[*Folder]*Library

	Library_Elements_reverseMap map[*ArchimateElement]*Library

	Library_Relationships_reverseMap map[*Relationship]*Library

	Library_Diagrams_reverseMap map[*Diagram]*Library

	Library_Properties_reverseMap map[*Property]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_FoldersWhoseNodeIsExpanded_reverseMap map[*Folder]*Library

	Library_ElementsWhoseNodeIsExpanded_reverseMap map[*ArchimateElement]*Library

	Library_RelationshipsWhoseNodeIsExpanded_reverseMap map[*Relationship]*Library

	Library_DiagramsWhoseNodeIsExpanded_reverseMap map[*Diagram]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	Propertys                map[*Property]struct{}
	Propertys_instance       map[*Property]*Property
	Propertys_mapString      map[string]*Property
	PropertyOrder            uint
	Property_stagedOrder     map[*Property]uint
	Property_orderStaged     map[uint]*Property
	Propertys_reference      map[*Property]*Property
	Propertys_referenceOrder map[*Property]uint

	// insertion point for slice of pointers maps
	OnAfterPropertyCreateCallback GongOnAfterCreateInterface[Property]
	OnAfterPropertyUpdateCallback GongOnAfterUpdateInterface[Property]
	OnAfterPropertyDeleteCallback GongOnAfterDeleteInterface[Property]

	Relationships                map[*Relationship]struct{}
	Relationships_instance       map[*Relationship]*Relationship
	Relationships_mapString      map[string]*Relationship
	RelationshipOrder            uint
	Relationship_stagedOrder     map[*Relationship]uint
	Relationship_orderStaged     map[uint]*Relationship
	Relationships_reference      map[*Relationship]*Relationship
	Relationships_referenceOrder map[*Relationship]uint

	// insertion point for slice of pointers maps
	Relationship_Properties_reverseMap map[*Property]*Relationship

	OnAfterRelationshipCreateCallback GongOnAfterCreateInterface[Relationship]
	OnAfterRelationshipUpdateCallback GongOnAfterUpdateInterface[Relationship]
	OnAfterRelationshipDeleteCallback GongOnAfterDeleteInterface[Relationship]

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
	__gong__clearReferences(&stage.ArchimateElements_reference, &stage.ArchimateElements_instance, &stage.ArchimateElements_referenceOrder)

	__gong__clearReferences(&stage.ConnectionShapes_reference, &stage.ConnectionShapes_instance, &stage.ConnectionShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Diagrams_reference, &stage.Diagrams_instance, &stage.Diagrams_referenceOrder)

	__gong__clearReferences(&stage.DiagramGroupShapes_reference, &stage.DiagramGroupShapes_instance, &stage.DiagramGroupShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramNoteShapes_reference, &stage.DiagramNoteShapes_instance, &stage.DiagramNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.ElementShapes_reference, &stage.ElementShapes_instance, &stage.ElementShapes_referenceOrder)

	__gong__clearReferences(&stage.Folders_reference, &stage.Folders_instance, &stage.Folders_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Propertys_reference, &stage.Propertys_instance, &stage.Propertys_referenceOrder)

	__gong__clearReferences(&stage.Relationships_reference, &stage.Relationships_instance, &stage.Relationships_referenceOrder)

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
	__gong__clearReferences(&stage.ArchimateElements_reference, &stage.ArchimateElements_instance, &stage.ArchimateElements_referenceOrder)

	__gong__clearReferences(&stage.ConnectionShapes_reference, &stage.ConnectionShapes_instance, &stage.ConnectionShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Diagrams_reference, &stage.Diagrams_instance, &stage.Diagrams_referenceOrder)

	__gong__clearReferences(&stage.DiagramGroupShapes_reference, &stage.DiagramGroupShapes_instance, &stage.DiagramGroupShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramNoteShapes_reference, &stage.DiagramNoteShapes_instance, &stage.DiagramNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.ElementShapes_reference, &stage.ElementShapes_instance, &stage.ElementShapes_referenceOrder)

	__gong__clearReferences(&stage.Folders_reference, &stage.Folders_instance, &stage.Folders_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Propertys_reference, &stage.Propertys_instance, &stage.Propertys_referenceOrder)

	__gong__clearReferences(&stage.Relationships_reference, &stage.Relationships_instance, &stage.Relationships_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.ArchimateElements, stage.ArchimateElement_stagedOrder, stage.ArchimateElement_orderStaged, &stage.ArchimateElementOrder, "archimate", "ArchimateElement", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConnectionShapes, stage.ConnectionShape_stagedOrder, stage.ConnectionShape_orderStaged, &stage.ConnectionShapeOrder, "archimate", "ConnectionShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, "archimate", "ControlPointShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, "archimate", "Diagram", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder, stage.DiagramGroupShape_orderStaged, &stage.DiagramGroupShapeOrder, "archimate", "DiagramGroupShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder, stage.DiagramNoteShape_orderStaged, &stage.DiagramNoteShapeOrder, "archimate", "DiagramNoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ElementShapes, stage.ElementShape_stagedOrder, stage.ElementShape_orderStaged, &stage.ElementShapeOrder, "archimate", "ElementShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Folders, stage.Folder_stagedOrder, stage.Folder_orderStaged, &stage.FolderOrder, "archimate", "Folder", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "archimate", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Propertys, stage.Property_stagedOrder, stage.Property_orderStaged, &stage.PropertyOrder, "archimate", "Property", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Relationships, stage.Relationship_stagedOrder, stage.Relationship_orderStaged, &stage.RelationshipOrder, "archimate", "Relationship", keepExportIdents)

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
	stage.ArchimateElementOrder = __gong__recomputeOrder(stage, stage.ArchimateElement_stagedOrder)

	stage.ConnectionShapeOrder = __gong__recomputeOrder(stage, stage.ConnectionShape_stagedOrder)

	stage.ControlPointShapeOrder = __gong__recomputeOrder(stage, stage.ControlPointShape_stagedOrder)

	stage.DiagramOrder = __gong__recomputeOrder(stage, stage.Diagram_stagedOrder)

	stage.DiagramGroupShapeOrder = __gong__recomputeOrder(stage, stage.DiagramGroupShape_stagedOrder)

	stage.DiagramNoteShapeOrder = __gong__recomputeOrder(stage, stage.DiagramNoteShape_stagedOrder)

	stage.ElementShapeOrder = __gong__recomputeOrder(stage, stage.ElementShape_stagedOrder)

	stage.FolderOrder = __gong__recomputeOrder(stage, stage.Folder_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.PropertyOrder = __gong__recomputeOrder(stage, stage.Property_stagedOrder)

	stage.RelationshipOrder = __gong__recomputeOrder(stage, stage.Relationship_stagedOrder)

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
func (*ArchimateElement) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ArchimateElements, stage.ArchimateElement_stagedOrder)
}

func (*ArchimateElement) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ArchimateElement_orderStaged[order]
}

func (*ArchimateElement) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ArchimateElements_mapString
}

func (*ArchimateElement) GongGetInstancesSet(stage *Stage) any {
	return &stage.ArchimateElements
}

func (*ArchimateElement) GongNewInstance() any {
	return new(ArchimateElement)
}

func (*ConnectionShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConnectionShapes, stage.ConnectionShape_stagedOrder)
}

func (*ConnectionShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConnectionShape_orderStaged[order]
}

func (*ConnectionShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConnectionShapes_mapString
}

func (*ConnectionShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConnectionShapes
}

func (*ConnectionShape) GongNewInstance() any {
	return new(ConnectionShape)
}

func (*ControlPointShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder)
}

func (*ControlPointShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ControlPointShape_orderStaged[order]
}

func (*ControlPointShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ControlPointShapes_mapString
}

func (*ControlPointShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ControlPointShapes
}

func (*ControlPointShape) GongNewInstance() any {
	return new(ControlPointShape)
}

func (*Diagram) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Diagrams, stage.Diagram_stagedOrder)
}

func (*Diagram) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Diagram_orderStaged[order]
}

func (*Diagram) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Diagrams_mapString
}

func (*Diagram) GongGetInstancesSet(stage *Stage) any {
	return &stage.Diagrams
}

func (*Diagram) GongNewInstance() any {
	return new(Diagram)
}

func (*DiagramGroupShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder)
}

func (*DiagramGroupShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramGroupShape_orderStaged[order]
}

func (*DiagramGroupShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramGroupShapes_mapString
}

func (*DiagramGroupShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramGroupShapes
}

func (*DiagramGroupShape) GongNewInstance() any {
	return new(DiagramGroupShape)
}

func (*DiagramNoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder)
}

func (*DiagramNoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramNoteShape_orderStaged[order]
}

func (*DiagramNoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramNoteShapes_mapString
}

func (*DiagramNoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramNoteShapes
}

func (*DiagramNoteShape) GongNewInstance() any {
	return new(DiagramNoteShape)
}

func (*ElementShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ElementShapes, stage.ElementShape_stagedOrder)
}

func (*ElementShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ElementShape_orderStaged[order]
}

func (*ElementShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ElementShapes_mapString
}

func (*ElementShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ElementShapes
}

func (*ElementShape) GongNewInstance() any {
	return new(ElementShape)
}

func (*Folder) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Folders, stage.Folder_stagedOrder)
}

func (*Folder) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Folder_orderStaged[order]
}

func (*Folder) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Folders_mapString
}

func (*Folder) GongGetInstancesSet(stage *Stage) any {
	return &stage.Folders
}

func (*Folder) GongNewInstance() any {
	return new(Folder)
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

func (*Property) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Propertys, stage.Property_stagedOrder)
}

func (*Property) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Property_orderStaged[order]
}

func (*Property) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Propertys_mapString
}

func (*Property) GongGetInstancesSet(stage *Stage) any {
	return &stage.Propertys
}

func (*Property) GongNewInstance() any {
	return new(Property)
}

func (*Relationship) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Relationships, stage.Relationship_stagedOrder)
}

func (*Relationship) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Relationship_orderStaged[order]
}

func (*Relationship) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Relationships_mapString
}

func (*Relationship) GongGetInstancesSet(stage *Stage) any {
	return &stage.Relationships
}

func (*Relationship) GongNewInstance() any {
	return new(Relationship)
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
	return "github.com/fullstack-lang/gong/dsm/archimate/go/models"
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
		ArchimateElements:           make(map[*ArchimateElement]struct{}),
		ArchimateElements_mapString: make(map[string]*ArchimateElement),

		ConnectionShapes:           make(map[*ConnectionShape]struct{}),
		ConnectionShapes_mapString: make(map[string]*ConnectionShape),

		ControlPointShapes:           make(map[*ControlPointShape]struct{}),
		ControlPointShapes_mapString: make(map[string]*ControlPointShape),

		Diagrams:           make(map[*Diagram]struct{}),
		Diagrams_mapString: make(map[string]*Diagram),

		DiagramGroupShapes:           make(map[*DiagramGroupShape]struct{}),
		DiagramGroupShapes_mapString: make(map[string]*DiagramGroupShape),

		DiagramNoteShapes:           make(map[*DiagramNoteShape]struct{}),
		DiagramNoteShapes_mapString: make(map[string]*DiagramNoteShape),

		ElementShapes:           make(map[*ElementShape]struct{}),
		ElementShapes_mapString: make(map[string]*ElementShape),

		Folders:           make(map[*Folder]struct{}),
		Folders_mapString: make(map[string]*Folder),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		Propertys:           make(map[*Property]struct{}),
		Propertys_mapString: make(map[string]*Property),

		Relationships:           make(map[*Relationship]struct{}),
		Relationships_mapString: make(map[string]*Relationship),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		ArchimateElement_stagedOrder: make(map[*ArchimateElement]uint),
		ArchimateElement_orderStaged: make(map[uint]*ArchimateElement),
		ArchimateElements_reference:  make(map[*ArchimateElement]*ArchimateElement),

		ConnectionShape_stagedOrder: make(map[*ConnectionShape]uint),
		ConnectionShape_orderStaged: make(map[uint]*ConnectionShape),
		ConnectionShapes_reference:  make(map[*ConnectionShape]*ConnectionShape),

		ControlPointShape_stagedOrder: make(map[*ControlPointShape]uint),
		ControlPointShape_orderStaged: make(map[uint]*ControlPointShape),
		ControlPointShapes_reference:  make(map[*ControlPointShape]*ControlPointShape),

		Diagram_stagedOrder: make(map[*Diagram]uint),
		Diagram_orderStaged: make(map[uint]*Diagram),
		Diagrams_reference:  make(map[*Diagram]*Diagram),

		DiagramGroupShape_stagedOrder: make(map[*DiagramGroupShape]uint),
		DiagramGroupShape_orderStaged: make(map[uint]*DiagramGroupShape),
		DiagramGroupShapes_reference:  make(map[*DiagramGroupShape]*DiagramGroupShape),

		DiagramNoteShape_stagedOrder: make(map[*DiagramNoteShape]uint),
		DiagramNoteShape_orderStaged: make(map[uint]*DiagramNoteShape),
		DiagramNoteShapes_reference:  make(map[*DiagramNoteShape]*DiagramNoteShape),

		ElementShape_stagedOrder: make(map[*ElementShape]uint),
		ElementShape_orderStaged: make(map[uint]*ElementShape),
		ElementShapes_reference:  make(map[*ElementShape]*ElementShape),

		Folder_stagedOrder: make(map[*Folder]uint),
		Folder_orderStaged: make(map[uint]*Folder),
		Folders_reference:  make(map[*Folder]*Folder),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		Property_stagedOrder: make(map[*Property]uint),
		Property_orderStaged: make(map[uint]*Property),
		Propertys_reference:  make(map[*Property]*Property),

		Relationship_stagedOrder: make(map[*Relationship]uint),
		Relationship_orderStaged: make(map[uint]*Relationship),
		Relationships_reference:  make(map[*Relationship]*Relationship),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"ArchimateElement": &ArchimateElementUnmarshaller{},

			"ConnectionShape": &ConnectionShapeUnmarshaller{},

			"ControlPointShape": &ControlPointShapeUnmarshaller{},

			"Diagram": &DiagramUnmarshaller{},

			"DiagramGroupShape": &DiagramGroupShapeUnmarshaller{},

			"DiagramNoteShape": &DiagramNoteShapeUnmarshaller{},

			"ElementShape": &ElementShapeUnmarshaller{},

			"Folder": &FolderUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"Property": &PropertyUnmarshaller{},

			"Relationship": &RelationshipUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["ArchimateElement"] = len(stage.ArchimateElements)
	stage.Map_GongStructName_InstancesNb["ConnectionShape"] = len(stage.ConnectionShapes)
	stage.Map_GongStructName_InstancesNb["ControlPointShape"] = len(stage.ControlPointShapes)
	stage.Map_GongStructName_InstancesNb["Diagram"] = len(stage.Diagrams)
	stage.Map_GongStructName_InstancesNb["DiagramGroupShape"] = len(stage.DiagramGroupShapes)
	stage.Map_GongStructName_InstancesNb["DiagramNoteShape"] = len(stage.DiagramNoteShapes)
	stage.Map_GongStructName_InstancesNb["ElementShape"] = len(stage.ElementShapes)
	stage.Map_GongStructName_InstancesNb["Folder"] = len(stage.Folders)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["Property"] = len(stage.Propertys)
	stage.Map_GongStructName_InstancesNb["Relationship"] = len(stage.Relationships)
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
// Stage puts archimateelement to the model stage
func (archimateelement *ArchimateElement) Stage(stage *Stage) *ArchimateElement {
	__gong__stage(stage.ArchimateElements, stage.ArchimateElement_stagedOrder, stage.ArchimateElement_orderStaged, &stage.ArchimateElementOrder, stage.ArchimateElements_mapString, archimateelement, archimateelement.Name)
	return archimateelement
}

// StagePreserveOrder puts archimateelement to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ArchimateElementOrder
// - update stage.ArchimateElementOrder accordingly
func (archimateelement *ArchimateElement) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ArchimateElements, stage.ArchimateElement_stagedOrder, stage.ArchimateElement_orderStaged, &stage.ArchimateElementOrder, stage.ArchimateElements_mapString, archimateelement, order, archimateelement.Name)
}

// Unstage removes archimateelement off the model stage
func (archimateelement *ArchimateElement) Unstage(stage *Stage) *ArchimateElement {
	__gong__unstage(stage.ArchimateElements, stage.ArchimateElements_mapString, archimateelement, archimateelement.Name)
	return archimateelement
}

// UnstageVoid removes archimateelement off the model stage
func (archimateelement *ArchimateElement) UnstageVoid(stage *Stage) {
	archimateelement.Unstage(stage)
}

func (archimateelement *ArchimateElement) StageVoid(stage *Stage) {
	archimateelement.Stage(stage)
}

// for satisfaction of GongStruct interface
func (archimateelement *ArchimateElement) GetName() (res string) {
	if archimateelement == nil {
		return ""
	}
	return archimateelement.Name
}

// for satisfaction of GongStruct interface
func (archimateelement *ArchimateElement) SetName(name string) {
	archimateelement.Name = name
}

// Stage puts connectionshape to the model stage
func (connectionshape *ConnectionShape) Stage(stage *Stage) *ConnectionShape {
	__gong__stage(stage.ConnectionShapes, stage.ConnectionShape_stagedOrder, stage.ConnectionShape_orderStaged, &stage.ConnectionShapeOrder, stage.ConnectionShapes_mapString, connectionshape, connectionshape.Name)
	return connectionshape
}

// StagePreserveOrder puts connectionshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConnectionShapeOrder
// - update stage.ConnectionShapeOrder accordingly
func (connectionshape *ConnectionShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConnectionShapes, stage.ConnectionShape_stagedOrder, stage.ConnectionShape_orderStaged, &stage.ConnectionShapeOrder, stage.ConnectionShapes_mapString, connectionshape, order, connectionshape.Name)
}

// Unstage removes connectionshape off the model stage
func (connectionshape *ConnectionShape) Unstage(stage *Stage) *ConnectionShape {
	__gong__unstage(stage.ConnectionShapes, stage.ConnectionShapes_mapString, connectionshape, connectionshape.Name)
	return connectionshape
}

// UnstageVoid removes connectionshape off the model stage
func (connectionshape *ConnectionShape) UnstageVoid(stage *Stage) {
	connectionshape.Unstage(stage)
}

func (connectionshape *ConnectionShape) StageVoid(stage *Stage) {
	connectionshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (connectionshape *ConnectionShape) GetName() (res string) {
	if connectionshape == nil {
		return ""
	}
	return connectionshape.Name
}

// for satisfaction of GongStruct interface
func (connectionshape *ConnectionShape) SetName(name string) {
	connectionshape.Name = name
}

// Stage puts controlpointshape to the model stage
func (controlpointshape *ControlPointShape) Stage(stage *Stage) *ControlPointShape {
	__gong__stage(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// StagePreserveOrder puts controlpointshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ControlPointShapeOrder
// - update stage.ControlPointShapeOrder accordingly
func (controlpointshape *ControlPointShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, order, controlpointshape.Name)
}

// Unstage removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) Unstage(stage *Stage) *ControlPointShape {
	__gong__unstage(stage.ControlPointShapes, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// UnstageVoid removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) UnstageVoid(stage *Stage) {
	controlpointshape.Unstage(stage)
}

func (controlpointshape *ControlPointShape) StageVoid(stage *Stage) {
	controlpointshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) GetName() (res string) {
	if controlpointshape == nil {
		return ""
	}
	return controlpointshape.Name
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) SetName(name string) {
	controlpointshape.Name = name
}

// Stage puts diagram to the model stage
func (diagram *Diagram) Stage(stage *Stage) *Diagram {
	__gong__stage(stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, stage.Diagrams_mapString, diagram, diagram.Name)
	return diagram
}

// StagePreserveOrder puts diagram to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramOrder
// - update stage.DiagramOrder accordingly
func (diagram *Diagram) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, stage.Diagrams_mapString, diagram, order, diagram.Name)
}

// Unstage removes diagram off the model stage
func (diagram *Diagram) Unstage(stage *Stage) *Diagram {
	__gong__unstage(stage.Diagrams, stage.Diagrams_mapString, diagram, diagram.Name)
	return diagram
}

// UnstageVoid removes diagram off the model stage
func (diagram *Diagram) UnstageVoid(stage *Stage) {
	diagram.Unstage(stage)
}

func (diagram *Diagram) StageVoid(stage *Stage) {
	diagram.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagram *Diagram) GetName() (res string) {
	if diagram == nil {
		return ""
	}
	return diagram.Name
}

// for satisfaction of GongStruct interface
func (diagram *Diagram) SetName(name string) {
	diagram.Name = name
}

// Stage puts diagramgroupshape to the model stage
func (diagramgroupshape *DiagramGroupShape) Stage(stage *Stage) *DiagramGroupShape {
	__gong__stage(stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder, stage.DiagramGroupShape_orderStaged, &stage.DiagramGroupShapeOrder, stage.DiagramGroupShapes_mapString, diagramgroupshape, diagramgroupshape.Name)
	return diagramgroupshape
}

// StagePreserveOrder puts diagramgroupshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramGroupShapeOrder
// - update stage.DiagramGroupShapeOrder accordingly
func (diagramgroupshape *DiagramGroupShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder, stage.DiagramGroupShape_orderStaged, &stage.DiagramGroupShapeOrder, stage.DiagramGroupShapes_mapString, diagramgroupshape, order, diagramgroupshape.Name)
}

// Unstage removes diagramgroupshape off the model stage
func (diagramgroupshape *DiagramGroupShape) Unstage(stage *Stage) *DiagramGroupShape {
	__gong__unstage(stage.DiagramGroupShapes, stage.DiagramGroupShapes_mapString, diagramgroupshape, diagramgroupshape.Name)
	return diagramgroupshape
}

// UnstageVoid removes diagramgroupshape off the model stage
func (diagramgroupshape *DiagramGroupShape) UnstageVoid(stage *Stage) {
	diagramgroupshape.Unstage(stage)
}

func (diagramgroupshape *DiagramGroupShape) StageVoid(stage *Stage) {
	diagramgroupshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramgroupshape *DiagramGroupShape) GetName() (res string) {
	if diagramgroupshape == nil {
		return ""
	}
	return diagramgroupshape.Name
}

// for satisfaction of GongStruct interface
func (diagramgroupshape *DiagramGroupShape) SetName(name string) {
	diagramgroupshape.Name = name
}

// Stage puts diagramnoteshape to the model stage
func (diagramnoteshape *DiagramNoteShape) Stage(stage *Stage) *DiagramNoteShape {
	__gong__stage(stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder, stage.DiagramNoteShape_orderStaged, &stage.DiagramNoteShapeOrder, stage.DiagramNoteShapes_mapString, diagramnoteshape, diagramnoteshape.Name)
	return diagramnoteshape
}

// StagePreserveOrder puts diagramnoteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramNoteShapeOrder
// - update stage.DiagramNoteShapeOrder accordingly
func (diagramnoteshape *DiagramNoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder, stage.DiagramNoteShape_orderStaged, &stage.DiagramNoteShapeOrder, stage.DiagramNoteShapes_mapString, diagramnoteshape, order, diagramnoteshape.Name)
}

// Unstage removes diagramnoteshape off the model stage
func (diagramnoteshape *DiagramNoteShape) Unstage(stage *Stage) *DiagramNoteShape {
	__gong__unstage(stage.DiagramNoteShapes, stage.DiagramNoteShapes_mapString, diagramnoteshape, diagramnoteshape.Name)
	return diagramnoteshape
}

// UnstageVoid removes diagramnoteshape off the model stage
func (diagramnoteshape *DiagramNoteShape) UnstageVoid(stage *Stage) {
	diagramnoteshape.Unstage(stage)
}

func (diagramnoteshape *DiagramNoteShape) StageVoid(stage *Stage) {
	diagramnoteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramnoteshape *DiagramNoteShape) GetName() (res string) {
	if diagramnoteshape == nil {
		return ""
	}
	return diagramnoteshape.Name
}

// for satisfaction of GongStruct interface
func (diagramnoteshape *DiagramNoteShape) SetName(name string) {
	diagramnoteshape.Name = name
}

// Stage puts elementshape to the model stage
func (elementshape *ElementShape) Stage(stage *Stage) *ElementShape {
	__gong__stage(stage.ElementShapes, stage.ElementShape_stagedOrder, stage.ElementShape_orderStaged, &stage.ElementShapeOrder, stage.ElementShapes_mapString, elementshape, elementshape.Name)
	return elementshape
}

// StagePreserveOrder puts elementshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ElementShapeOrder
// - update stage.ElementShapeOrder accordingly
func (elementshape *ElementShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ElementShapes, stage.ElementShape_stagedOrder, stage.ElementShape_orderStaged, &stage.ElementShapeOrder, stage.ElementShapes_mapString, elementshape, order, elementshape.Name)
}

// Unstage removes elementshape off the model stage
func (elementshape *ElementShape) Unstage(stage *Stage) *ElementShape {
	__gong__unstage(stage.ElementShapes, stage.ElementShapes_mapString, elementshape, elementshape.Name)
	return elementshape
}

// UnstageVoid removes elementshape off the model stage
func (elementshape *ElementShape) UnstageVoid(stage *Stage) {
	elementshape.Unstage(stage)
}

func (elementshape *ElementShape) StageVoid(stage *Stage) {
	elementshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (elementshape *ElementShape) GetName() (res string) {
	if elementshape == nil {
		return ""
	}
	return elementshape.Name
}

// for satisfaction of GongStruct interface
func (elementshape *ElementShape) SetName(name string) {
	elementshape.Name = name
}

// Stage puts folder to the model stage
func (folder *Folder) Stage(stage *Stage) *Folder {
	__gong__stage(stage.Folders, stage.Folder_stagedOrder, stage.Folder_orderStaged, &stage.FolderOrder, stage.Folders_mapString, folder, folder.Name)
	return folder
}

// StagePreserveOrder puts folder to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FolderOrder
// - update stage.FolderOrder accordingly
func (folder *Folder) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Folders, stage.Folder_stagedOrder, stage.Folder_orderStaged, &stage.FolderOrder, stage.Folders_mapString, folder, order, folder.Name)
}

// Unstage removes folder off the model stage
func (folder *Folder) Unstage(stage *Stage) *Folder {
	__gong__unstage(stage.Folders, stage.Folders_mapString, folder, folder.Name)
	return folder
}

// UnstageVoid removes folder off the model stage
func (folder *Folder) UnstageVoid(stage *Stage) {
	folder.Unstage(stage)
}

func (folder *Folder) StageVoid(stage *Stage) {
	folder.Stage(stage)
}

// for satisfaction of GongStruct interface
func (folder *Folder) GetName() (res string) {
	if folder == nil {
		return ""
	}
	return folder.Name
}

// for satisfaction of GongStruct interface
func (folder *Folder) SetName(name string) {
	folder.Name = name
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

// Stage puts property to the model stage
func (property *Property) Stage(stage *Stage) *Property {
	__gong__stage(stage.Propertys, stage.Property_stagedOrder, stage.Property_orderStaged, &stage.PropertyOrder, stage.Propertys_mapString, property, property.Name)
	return property
}

// StagePreserveOrder puts property to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PropertyOrder
// - update stage.PropertyOrder accordingly
func (property *Property) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Propertys, stage.Property_stagedOrder, stage.Property_orderStaged, &stage.PropertyOrder, stage.Propertys_mapString, property, order, property.Name)
}

// Unstage removes property off the model stage
func (property *Property) Unstage(stage *Stage) *Property {
	__gong__unstage(stage.Propertys, stage.Propertys_mapString, property, property.Name)
	return property
}

// UnstageVoid removes property off the model stage
func (property *Property) UnstageVoid(stage *Stage) {
	property.Unstage(stage)
}

func (property *Property) StageVoid(stage *Stage) {
	property.Stage(stage)
}

// for satisfaction of GongStruct interface
func (property *Property) GetName() (res string) {
	if property == nil {
		return ""
	}
	return property.Name
}

// for satisfaction of GongStruct interface
func (property *Property) SetName(name string) {
	property.Name = name
}

// Stage puts relationship to the model stage
func (relationship *Relationship) Stage(stage *Stage) *Relationship {
	__gong__stage(stage.Relationships, stage.Relationship_stagedOrder, stage.Relationship_orderStaged, &stage.RelationshipOrder, stage.Relationships_mapString, relationship, relationship.Name)
	return relationship
}

// StagePreserveOrder puts relationship to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RelationshipOrder
// - update stage.RelationshipOrder accordingly
func (relationship *Relationship) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Relationships, stage.Relationship_stagedOrder, stage.Relationship_orderStaged, &stage.RelationshipOrder, stage.Relationships_mapString, relationship, order, relationship.Name)
}

// Unstage removes relationship off the model stage
func (relationship *Relationship) Unstage(stage *Stage) *Relationship {
	__gong__unstage(stage.Relationships, stage.Relationships_mapString, relationship, relationship.Name)
	return relationship
}

// UnstageVoid removes relationship off the model stage
func (relationship *Relationship) UnstageVoid(stage *Stage) {
	relationship.Unstage(stage)
}

func (relationship *Relationship) StageVoid(stage *Stage) {
	relationship.Stage(stage)
}

// for satisfaction of GongStruct interface
func (relationship *Relationship) GetName() (res string) {
	if relationship == nil {
		return ""
	}
	return relationship.Name
}

// for satisfaction of GongStruct interface
func (relationship *Relationship) SetName(name string) {
	relationship.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.ArchimateElements, &stage.ArchimateElements_mapString, &stage.ArchimateElement_stagedOrder, &stage.ArchimateElementOrder)

	__gong__resetStageType(&stage.ConnectionShapes, &stage.ConnectionShapes_mapString, &stage.ConnectionShape_stagedOrder, &stage.ConnectionShapeOrder)

	__gong__resetStageType(&stage.ControlPointShapes, &stage.ControlPointShapes_mapString, &stage.ControlPointShape_stagedOrder, &stage.ControlPointShapeOrder)

	__gong__resetStageType(&stage.Diagrams, &stage.Diagrams_mapString, &stage.Diagram_stagedOrder, &stage.DiagramOrder)

	__gong__resetStageType(&stage.DiagramGroupShapes, &stage.DiagramGroupShapes_mapString, &stage.DiagramGroupShape_stagedOrder, &stage.DiagramGroupShapeOrder)

	__gong__resetStageType(&stage.DiagramNoteShapes, &stage.DiagramNoteShapes_mapString, &stage.DiagramNoteShape_stagedOrder, &stage.DiagramNoteShapeOrder)

	__gong__resetStageType(&stage.ElementShapes, &stage.ElementShapes_mapString, &stage.ElementShape_stagedOrder, &stage.ElementShapeOrder)

	__gong__resetStageType(&stage.Folders, &stage.Folders_mapString, &stage.Folder_stagedOrder, &stage.FolderOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.Propertys, &stage.Propertys_mapString, &stage.Property_stagedOrder, &stage.PropertyOrder)

	__gong__resetStageType(&stage.Relationships, &stage.Relationships_mapString, &stage.Relationship_stagedOrder, &stage.RelationshipOrder)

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
	case *ArchimateElement:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConnectionShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ControlPointShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Diagram:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramGroupShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramNoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ElementShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Folder:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Property:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Relationship:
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
func (ArchimateElement) GongGetAssociationName() any {
	return &ArchimateElement{
			Properties: []*Property{{Name: "Properties"}},
	}
}

func (ConnectionShape) GongGetAssociationName() any {
	return &ConnectionShape{
			Relationship: &Relationship{Name: "Relationship"},
			SourceElementShape: &ElementShape{Name: "SourceElementShape"},
			TargetElementShape: &ElementShape{Name: "TargetElementShape"},
			SourceGroupShape: &DiagramGroupShape{Name: "SourceGroupShape"},
			TargetGroupShape: &DiagramGroupShape{Name: "TargetGroupShape"},
			SourceNoteShape: &DiagramNoteShape{Name: "SourceNoteShape"},
			TargetNoteShape: &DiagramNoteShape{Name: "TargetNoteShape"},
			SourceConnectionShape: &ConnectionShape{Name: "SourceConnectionShape"},
			TargetConnectionShape: &ConnectionShape{Name: "TargetConnectionShape"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
			Properties: []*Property{{Name: "Properties"}},
	}
}

func (ControlPointShape) GongGetAssociationName() any {
	return &ControlPointShape{
	}
}

func (Diagram) GongGetAssociationName() any {
	return &Diagram{
			Properties: []*Property{{Name: "Properties"}},
			Elements: []*ArchimateElement{{Name: "Elements"}},
			Element_Shapes: []*ElementShape{{Name: "Element_Shapes"}},
			Group_Shapes: []*DiagramGroupShape{{Name: "Group_Shapes"}},
			Note_Shapes: []*DiagramNoteShape{{Name: "Note_Shapes"}},
			Relationships: []*Relationship{{Name: "Relationships"}},
			Connection_Shapes: []*ConnectionShape{{Name: "Connection_Shapes"}},
			ElementsWhoseNodeIsExpanded: []*ArchimateElement{{Name: "ElementsWhoseNodeIsExpanded"}},
	}
}

func (DiagramGroupShape) GongGetAssociationName() any {
	return &DiagramGroupShape{
			ParentGroupShape: &DiagramGroupShape{Name: "ParentGroupShape"},
			ParentElementShape: &ElementShape{Name: "ParentElementShape"},
			Properties: []*Property{{Name: "Properties"}},
	}
}

func (DiagramNoteShape) GongGetAssociationName() any {
	return &DiagramNoteShape{
			ReferencedDiagram: &Diagram{Name: "ReferencedDiagram"},
			ParentGroupShape: &DiagramGroupShape{Name: "ParentGroupShape"},
			ParentElementShape: &ElementShape{Name: "ParentElementShape"},
			Properties: []*Property{{Name: "Properties"}},
	}
}

func (ElementShape) GongGetAssociationName() any {
	return &ElementShape{
			Element: &ArchimateElement{Name: "Element"},
			ParentElementShape: &ElementShape{Name: "ParentElementShape"},
			ParentGroupShape: &DiagramGroupShape{Name: "ParentGroupShape"},
			Properties: []*Property{{Name: "Properties"}},
	}
}

func (Folder) GongGetAssociationName() any {
	return &Folder{
			SubFolders: []*Folder{{Name: "SubFolders"}},
			Elements: []*ArchimateElement{{Name: "Elements"}},
			Relationships: []*Relationship{{Name: "Relationships"}},
			Diagrams: []*Diagram{{Name: "Diagrams"}},
			Properties: []*Property{{Name: "Properties"}},
			SubFoldersWhoseNodeIsExpanded: []*Folder{{Name: "SubFoldersWhoseNodeIsExpanded"}},
			ElementsWhoseNodeIsExpanded: []*ArchimateElement{{Name: "ElementsWhoseNodeIsExpanded"}},
			RelationshipsWhoseNodeIsExpanded: []*Relationship{{Name: "RelationshipsWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*Diagram{{Name: "DiagramsWhoseNodeIsExpanded"}},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			Folders: []*Folder{{Name: "Folders"}},
			Elements: []*ArchimateElement{{Name: "Elements"}},
			Relationships: []*Relationship{{Name: "Relationships"}},
			Diagrams: []*Diagram{{Name: "Diagrams"}},
			Properties: []*Property{{Name: "Properties"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			FoldersWhoseNodeIsExpanded: []*Folder{{Name: "FoldersWhoseNodeIsExpanded"}},
			ElementsWhoseNodeIsExpanded: []*ArchimateElement{{Name: "ElementsWhoseNodeIsExpanded"}},
			RelationshipsWhoseNodeIsExpanded: []*Relationship{{Name: "RelationshipsWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*Diagram{{Name: "DiagramsWhoseNodeIsExpanded"}},
	}
}

func (Property) GongGetAssociationName() any {
	return &Property{
	}
}

func (Relationship) GongGetAssociationName() any {
	return &Relationship{
			Source: &ArchimateElement{Name: "Source"},
			Target: &ArchimateElement{Name: "Target"},
			SourceRelationship: &Relationship{Name: "SourceRelationship"},
			TargetRelationship: &Relationship{Name: "TargetRelationship"},
			Properties: []*Property{{Name: "Properties"}},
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
	// reverse maps of direct associations of ArchimateElement
	case ArchimateElement:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ConnectionShape
	case ConnectionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Relationship":
			res := make(map[*Relationship][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.Relationship != nil {
					relationship_ := connectionshape.Relationship
					var connectionshapes []*ConnectionShape
					_, ok := res[relationship_]
					if ok {
						connectionshapes = res[relationship_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[relationship_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "SourceElementShape":
			res := make(map[*ElementShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.SourceElementShape != nil {
					elementshape_ := connectionshape.SourceElementShape
					var connectionshapes []*ConnectionShape
					_, ok := res[elementshape_]
					if ok {
						connectionshapes = res[elementshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[elementshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "TargetElementShape":
			res := make(map[*ElementShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.TargetElementShape != nil {
					elementshape_ := connectionshape.TargetElementShape
					var connectionshapes []*ConnectionShape
					_, ok := res[elementshape_]
					if ok {
						connectionshapes = res[elementshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[elementshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "SourceGroupShape":
			res := make(map[*DiagramGroupShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.SourceGroupShape != nil {
					diagramgroupshape_ := connectionshape.SourceGroupShape
					var connectionshapes []*ConnectionShape
					_, ok := res[diagramgroupshape_]
					if ok {
						connectionshapes = res[diagramgroupshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[diagramgroupshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "TargetGroupShape":
			res := make(map[*DiagramGroupShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.TargetGroupShape != nil {
					diagramgroupshape_ := connectionshape.TargetGroupShape
					var connectionshapes []*ConnectionShape
					_, ok := res[diagramgroupshape_]
					if ok {
						connectionshapes = res[diagramgroupshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[diagramgroupshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "SourceNoteShape":
			res := make(map[*DiagramNoteShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.SourceNoteShape != nil {
					diagramnoteshape_ := connectionshape.SourceNoteShape
					var connectionshapes []*ConnectionShape
					_, ok := res[diagramnoteshape_]
					if ok {
						connectionshapes = res[diagramnoteshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[diagramnoteshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "TargetNoteShape":
			res := make(map[*DiagramNoteShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.TargetNoteShape != nil {
					diagramnoteshape_ := connectionshape.TargetNoteShape
					var connectionshapes []*ConnectionShape
					_, ok := res[diagramnoteshape_]
					if ok {
						connectionshapes = res[diagramnoteshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[diagramnoteshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "SourceConnectionShape":
			res := make(map[*ConnectionShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.SourceConnectionShape != nil {
					connectionshape_ := connectionshape.SourceConnectionShape
					var connectionshapes []*ConnectionShape
					_, ok := res[connectionshape_]
					if ok {
						connectionshapes = res[connectionshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[connectionshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "TargetConnectionShape":
			res := make(map[*ConnectionShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				if connectionshape.TargetConnectionShape != nil {
					connectionshape_ := connectionshape.TargetConnectionShape
					var connectionshapes []*ConnectionShape
					_, ok := res[connectionshape_]
					if ok {
						connectionshapes = res[connectionshape_]
					} else {
						connectionshapes = make([]*ConnectionShape, 0)
					}
					connectionshapes = append(connectionshapes, connectionshape)
					res[connectionshape_] = connectionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Diagram
	case Diagram:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramGroupShape
	case DiagramGroupShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ParentGroupShape":
			res := make(map[*DiagramGroupShape][]*DiagramGroupShape)
			for diagramgroupshape := range stage.DiagramGroupShapes {
				if diagramgroupshape.ParentGroupShape != nil {
					diagramgroupshape_ := diagramgroupshape.ParentGroupShape
					var diagramgroupshapes []*DiagramGroupShape
					_, ok := res[diagramgroupshape_]
					if ok {
						diagramgroupshapes = res[diagramgroupshape_]
					} else {
						diagramgroupshapes = make([]*DiagramGroupShape, 0)
					}
					diagramgroupshapes = append(diagramgroupshapes, diagramgroupshape)
					res[diagramgroupshape_] = diagramgroupshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentElementShape":
			res := make(map[*ElementShape][]*DiagramGroupShape)
			for diagramgroupshape := range stage.DiagramGroupShapes {
				if diagramgroupshape.ParentElementShape != nil {
					elementshape_ := diagramgroupshape.ParentElementShape
					var diagramgroupshapes []*DiagramGroupShape
					_, ok := res[elementshape_]
					if ok {
						diagramgroupshapes = res[elementshape_]
					} else {
						diagramgroupshapes = make([]*DiagramGroupShape, 0)
					}
					diagramgroupshapes = append(diagramgroupshapes, diagramgroupshape)
					res[elementshape_] = diagramgroupshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramNoteShape
	case DiagramNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ReferencedDiagram":
			res := make(map[*Diagram][]*DiagramNoteShape)
			for diagramnoteshape := range stage.DiagramNoteShapes {
				if diagramnoteshape.ReferencedDiagram != nil {
					diagram_ := diagramnoteshape.ReferencedDiagram
					var diagramnoteshapes []*DiagramNoteShape
					_, ok := res[diagram_]
					if ok {
						diagramnoteshapes = res[diagram_]
					} else {
						diagramnoteshapes = make([]*DiagramNoteShape, 0)
					}
					diagramnoteshapes = append(diagramnoteshapes, diagramnoteshape)
					res[diagram_] = diagramnoteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentGroupShape":
			res := make(map[*DiagramGroupShape][]*DiagramNoteShape)
			for diagramnoteshape := range stage.DiagramNoteShapes {
				if diagramnoteshape.ParentGroupShape != nil {
					diagramgroupshape_ := diagramnoteshape.ParentGroupShape
					var diagramnoteshapes []*DiagramNoteShape
					_, ok := res[diagramgroupshape_]
					if ok {
						diagramnoteshapes = res[diagramgroupshape_]
					} else {
						diagramnoteshapes = make([]*DiagramNoteShape, 0)
					}
					diagramnoteshapes = append(diagramnoteshapes, diagramnoteshape)
					res[diagramgroupshape_] = diagramnoteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentElementShape":
			res := make(map[*ElementShape][]*DiagramNoteShape)
			for diagramnoteshape := range stage.DiagramNoteShapes {
				if diagramnoteshape.ParentElementShape != nil {
					elementshape_ := diagramnoteshape.ParentElementShape
					var diagramnoteshapes []*DiagramNoteShape
					_, ok := res[elementshape_]
					if ok {
						diagramnoteshapes = res[elementshape_]
					} else {
						diagramnoteshapes = make([]*DiagramNoteShape, 0)
					}
					diagramnoteshapes = append(diagramnoteshapes, diagramnoteshape)
					res[elementshape_] = diagramnoteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ElementShape
	case ElementShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Element":
			res := make(map[*ArchimateElement][]*ElementShape)
			for elementshape := range stage.ElementShapes {
				if elementshape.Element != nil {
					archimateelement_ := elementshape.Element
					var elementshapes []*ElementShape
					_, ok := res[archimateelement_]
					if ok {
						elementshapes = res[archimateelement_]
					} else {
						elementshapes = make([]*ElementShape, 0)
					}
					elementshapes = append(elementshapes, elementshape)
					res[archimateelement_] = elementshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentElementShape":
			res := make(map[*ElementShape][]*ElementShape)
			for elementshape := range stage.ElementShapes {
				if elementshape.ParentElementShape != nil {
					elementshape_ := elementshape.ParentElementShape
					var elementshapes []*ElementShape
					_, ok := res[elementshape_]
					if ok {
						elementshapes = res[elementshape_]
					} else {
						elementshapes = make([]*ElementShape, 0)
					}
					elementshapes = append(elementshapes, elementshape)
					res[elementshape_] = elementshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentGroupShape":
			res := make(map[*DiagramGroupShape][]*ElementShape)
			for elementshape := range stage.ElementShapes {
				if elementshape.ParentGroupShape != nil {
					diagramgroupshape_ := elementshape.ParentGroupShape
					var elementshapes []*ElementShape
					_, ok := res[diagramgroupshape_]
					if ok {
						elementshapes = res[diagramgroupshape_]
					} else {
						elementshapes = make([]*ElementShape, 0)
					}
					elementshapes = append(elementshapes, elementshape)
					res[diagramgroupshape_] = elementshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Folder
	case Folder:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Property
	case Property:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Relationship
	case Relationship:
		switch fieldname {
		// insertion point for per direct association field
		case "Source":
			res := make(map[*ArchimateElement][]*Relationship)
			for relationship := range stage.Relationships {
				if relationship.Source != nil {
					archimateelement_ := relationship.Source
					var relationships []*Relationship
					_, ok := res[archimateelement_]
					if ok {
						relationships = res[archimateelement_]
					} else {
						relationships = make([]*Relationship, 0)
					}
					relationships = append(relationships, relationship)
					res[archimateelement_] = relationships
				}
			}
			return any(res).(map[*End][]*Start)
		case "Target":
			res := make(map[*ArchimateElement][]*Relationship)
			for relationship := range stage.Relationships {
				if relationship.Target != nil {
					archimateelement_ := relationship.Target
					var relationships []*Relationship
					_, ok := res[archimateelement_]
					if ok {
						relationships = res[archimateelement_]
					} else {
						relationships = make([]*Relationship, 0)
					}
					relationships = append(relationships, relationship)
					res[archimateelement_] = relationships
				}
			}
			return any(res).(map[*End][]*Start)
		case "SourceRelationship":
			res := make(map[*Relationship][]*Relationship)
			for relationship := range stage.Relationships {
				if relationship.SourceRelationship != nil {
					relationship_ := relationship.SourceRelationship
					var relationships []*Relationship
					_, ok := res[relationship_]
					if ok {
						relationships = res[relationship_]
					} else {
						relationships = make([]*Relationship, 0)
					}
					relationships = append(relationships, relationship)
					res[relationship_] = relationships
				}
			}
			return any(res).(map[*End][]*Start)
		case "TargetRelationship":
			res := make(map[*Relationship][]*Relationship)
			for relationship := range stage.Relationships {
				if relationship.TargetRelationship != nil {
					relationship_ := relationship.TargetRelationship
					var relationships []*Relationship
					_, ok := res[relationship_]
					if ok {
						relationships = res[relationship_]
					} else {
						relationships = make([]*Relationship, 0)
					}
					relationships = append(relationships, relationship)
					res[relationship_] = relationships
				}
			}
			return any(res).(map[*End][]*Start)
		}
	}
	return nil
}

// GetSliceOfPointersReverseMap is the Stage method for backtrack navigation of slice-of-pointers associations.
func (stage *Stage) GetSliceOfPointersReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of ArchimateElement
	case ArchimateElement:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*ArchimateElement)
			for archimateelement := range stage.ArchimateElements {
				for _, property_ := range archimateelement.Properties {
					res[property_] = append(res[property_], archimateelement)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConnectionShape
	case ConnectionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				for _, controlpointshape_ := range connectionshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], connectionshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Properties":
			res := make(map[*Property][]*ConnectionShape)
			for connectionshape := range stage.ConnectionShapes {
				for _, property_ := range connectionshape.Properties {
					res[property_] = append(res[property_], connectionshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Diagram
	case Diagram:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, property_ := range diagram.Properties {
					res[property_] = append(res[property_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Elements":
			res := make(map[*ArchimateElement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, archimateelement_ := range diagram.Elements {
					res[archimateelement_] = append(res[archimateelement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Element_Shapes":
			res := make(map[*ElementShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, elementshape_ := range diagram.Element_Shapes {
					res[elementshape_] = append(res[elementshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Group_Shapes":
			res := make(map[*DiagramGroupShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, diagramgroupshape_ := range diagram.Group_Shapes {
					res[diagramgroupshape_] = append(res[diagramgroupshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Note_Shapes":
			res := make(map[*DiagramNoteShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, diagramnoteshape_ := range diagram.Note_Shapes {
					res[diagramnoteshape_] = append(res[diagramnoteshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Relationships":
			res := make(map[*Relationship][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, relationship_ := range diagram.Relationships {
					res[relationship_] = append(res[relationship_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Connection_Shapes":
			res := make(map[*ConnectionShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, connectionshape_ := range diagram.Connection_Shapes {
					res[connectionshape_] = append(res[connectionshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ElementsWhoseNodeIsExpanded":
			res := make(map[*ArchimateElement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, archimateelement_ := range diagram.ElementsWhoseNodeIsExpanded {
					res[archimateelement_] = append(res[archimateelement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramGroupShape
	case DiagramGroupShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*DiagramGroupShape)
			for diagramgroupshape := range stage.DiagramGroupShapes {
				for _, property_ := range diagramgroupshape.Properties {
					res[property_] = append(res[property_], diagramgroupshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramNoteShape
	case DiagramNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*DiagramNoteShape)
			for diagramnoteshape := range stage.DiagramNoteShapes {
				for _, property_ := range diagramnoteshape.Properties {
					res[property_] = append(res[property_], diagramnoteshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ElementShape
	case ElementShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*ElementShape)
			for elementshape := range stage.ElementShapes {
				for _, property_ := range elementshape.Properties {
					res[property_] = append(res[property_], elementshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Folder
	case Folder:
		switch fieldname {
		// insertion point for per direct association field
		case "SubFolders":
			res := make(map[*Folder][]*Folder)
			for folder := range stage.Folders {
				for _, folder_ := range folder.SubFolders {
					res[folder_] = append(res[folder_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Elements":
			res := make(map[*ArchimateElement][]*Folder)
			for folder := range stage.Folders {
				for _, archimateelement_ := range folder.Elements {
					res[archimateelement_] = append(res[archimateelement_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Relationships":
			res := make(map[*Relationship][]*Folder)
			for folder := range stage.Folders {
				for _, relationship_ := range folder.Relationships {
					res[relationship_] = append(res[relationship_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*Diagram][]*Folder)
			for folder := range stage.Folders {
				for _, diagram_ := range folder.Diagrams {
					res[diagram_] = append(res[diagram_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Properties":
			res := make(map[*Property][]*Folder)
			for folder := range stage.Folders {
				for _, property_ := range folder.Properties {
					res[property_] = append(res[property_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubFoldersWhoseNodeIsExpanded":
			res := make(map[*Folder][]*Folder)
			for folder := range stage.Folders {
				for _, folder_ := range folder.SubFoldersWhoseNodeIsExpanded {
					res[folder_] = append(res[folder_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ElementsWhoseNodeIsExpanded":
			res := make(map[*ArchimateElement][]*Folder)
			for folder := range stage.Folders {
				for _, archimateelement_ := range folder.ElementsWhoseNodeIsExpanded {
					res[archimateelement_] = append(res[archimateelement_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RelationshipsWhoseNodeIsExpanded":
			res := make(map[*Relationship][]*Folder)
			for folder := range stage.Folders {
				for _, relationship_ := range folder.RelationshipsWhoseNodeIsExpanded {
					res[relationship_] = append(res[relationship_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*Diagram][]*Folder)
			for folder := range stage.Folders {
				for _, diagram_ := range folder.DiagramsWhoseNodeIsExpanded {
					res[diagram_] = append(res[diagram_], folder)
				}
			}
			return any(res).(map[*End][]*Start)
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
		case "Folders":
			res := make(map[*Folder][]*Library)
			for library := range stage.Librarys {
				for _, folder_ := range library.Folders {
					res[folder_] = append(res[folder_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Elements":
			res := make(map[*ArchimateElement][]*Library)
			for library := range stage.Librarys {
				for _, archimateelement_ := range library.Elements {
					res[archimateelement_] = append(res[archimateelement_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Relationships":
			res := make(map[*Relationship][]*Library)
			for library := range stage.Librarys {
				for _, relationship_ := range library.Relationships {
					res[relationship_] = append(res[relationship_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*Diagram][]*Library)
			for library := range stage.Librarys {
				for _, diagram_ := range library.Diagrams {
					res[diagram_] = append(res[diagram_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Properties":
			res := make(map[*Property][]*Library)
			for library := range stage.Librarys {
				for _, property_ := range library.Properties {
					res[property_] = append(res[property_], library)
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
		case "FoldersWhoseNodeIsExpanded":
			res := make(map[*Folder][]*Library)
			for library := range stage.Librarys {
				for _, folder_ := range library.FoldersWhoseNodeIsExpanded {
					res[folder_] = append(res[folder_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ElementsWhoseNodeIsExpanded":
			res := make(map[*ArchimateElement][]*Library)
			for library := range stage.Librarys {
				for _, archimateelement_ := range library.ElementsWhoseNodeIsExpanded {
					res[archimateelement_] = append(res[archimateelement_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RelationshipsWhoseNodeIsExpanded":
			res := make(map[*Relationship][]*Library)
			for library := range stage.Librarys {
				for _, relationship_ := range library.RelationshipsWhoseNodeIsExpanded {
					res[relationship_] = append(res[relationship_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*Diagram][]*Library)
			for library := range stage.Librarys {
				for _, diagram_ := range library.DiagramsWhoseNodeIsExpanded {
					res[diagram_] = append(res[diagram_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Property
	case Property:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Relationship
	case Relationship:
		switch fieldname {
		// insertion point for per direct association field
		case "Properties":
			res := make(map[*Property][]*Relationship)
			for relationship := range stage.Relationships {
				for _, property_ := range relationship.Properties {
					res[property_] = append(res[property_], relationship)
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
func (*ArchimateElement) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Elements",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ElementsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Folder",
			Fieldname: "Elements",
		},
		{
			GongstructName: "Folder",
			Fieldname: "ElementsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "Elements",
		},
		{
			GongstructName: "Library",
			Fieldname: "ElementsWhoseNodeIsExpanded",
		},
	}
}

func (*ConnectionShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Connection_Shapes",
		},
	}
}

func (*ControlPointShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "ConnectionShape",
			Fieldname: "ControlPointShapes",
		},
	}
}

func (*Diagram) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Folder",
			Fieldname: "Diagrams",
		},
		{
			GongstructName: "Folder",
			Fieldname: "DiagramsWhoseNodeIsExpanded",
		},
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

func (*DiagramGroupShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Group_Shapes",
		},
	}
}

func (*DiagramNoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Note_Shapes",
		},
	}
}

func (*ElementShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Element_Shapes",
		},
	}
}

func (*Folder) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Folder",
			Fieldname: "SubFolders",
		},
		{
			GongstructName: "Folder",
			Fieldname: "SubFoldersWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "Folders",
		},
		{
			GongstructName: "Library",
			Fieldname: "FoldersWhoseNodeIsExpanded",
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

func (*Property) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "ArchimateElement",
			Fieldname: "Properties",
		},
		{
			GongstructName: "ConnectionShape",
			Fieldname: "Properties",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "Properties",
		},
		{
			GongstructName: "DiagramGroupShape",
			Fieldname: "Properties",
		},
		{
			GongstructName: "DiagramNoteShape",
			Fieldname: "Properties",
		},
		{
			GongstructName: "ElementShape",
			Fieldname: "Properties",
		},
		{
			GongstructName: "Folder",
			Fieldname: "Properties",
		},
		{
			GongstructName: "Library",
			Fieldname: "Properties",
		},
		{
			GongstructName: "Relationship",
			Fieldname: "Properties",
		},
	}
}

func (*Relationship) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Relationships",
		},
		{
			GongstructName: "Folder",
			Fieldname: "Relationships",
		},
		{
			GongstructName: "Folder",
			Fieldname: "RelationshipsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "Relationships",
		},
		{
			GongstructName: "Library",
			Fieldname: "RelationshipsWhoseNodeIsExpanded",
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
func (archimateelement *ArchimateElement) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Layer",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ArchimateLayer",
		},
		{
			Name:                 "ElementType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ElementType",
		},
		{
			Name:                 "JunctionType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "JunctionType",
		},
		{
			Name:               "Specialization",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
			Name:               "IsPropertiesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (connectionshape *ConnectionShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Label",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Relationship",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "SourceElementShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:                 "TargetElementShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:                 "SourceGroupShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:                 "TargetGroupShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:                 "SourceNoteShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramNoteShape",
		},
		{
			Name:                 "TargetNoteShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramNoteShape",
		},
		{
			Name:                 "SourceConnectionShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ConnectionShape",
		},
		{
			Name:                 "TargetConnectionShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ConnectionShape",
		},
		{
			Name:               "IsOrthogonal",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "LineStyle",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextPosition",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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

func (controlpointshape *ControlPointShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "AbsX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "AbsY",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "HasAbsCoords",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "X_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsStartShapeTheClosestShape",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (diagram *Diagram) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "DiagramKind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "DiagramKind",
		},
		{
			Name:                 "Viewpoint",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ArchimateViewpoint",
		},
		{
			Name:               "ConnectionRouterType",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Background",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
			Name:                 "Elements",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "Element_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:                 "Group_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:                 "Note_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramNoteShape",
		},
		{
			Name:                 "Relationships",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "Connection_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConnectionShape",
		},
		{
			Name:               "IsStrategyNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsBusinessNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsApplicationNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTechnologyNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPhysicalNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsMotivationNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsImplementationNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsOtherNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsRelationshipsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsAnnotationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ElementsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
	}
	return
}

func (diagramgroupshape *DiagramGroupShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Label",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ParentGroupShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:                 "ParentElementShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:               "BorderType",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextAlignment",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextPosition",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "IsLocked",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
	}
	return
}

func (diagramnoteshape *DiagramNoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "VisualKind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "VisualNoteKind",
		},
		{
			Name:               "Content",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Notes",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ReferencedDiagram",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Diagram",
		},
		{
			Name:                 "ParentGroupShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:                 "ParentElementShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:               "BorderType",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextAlignment",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextPosition",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "IsLocked",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ImagePath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
	}
	return
}

func (elementshape *ElementShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Element",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "ParentElementShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ElementShape",
		},
		{
			Name:                 "ParentGroupShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramGroupShape",
		},
		{
			Name:               "TextAlignment",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "TextPosition",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "FigureType",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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

func (folder *Folder) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "FolderType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "FolderType",
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SubFolders",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Folder",
		},
		{
			Name:                 "Elements",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "Relationships",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Diagram",
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
			Name:                 "SubFoldersWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Folder",
		},
		{
			Name:                 "ElementsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "RelationshipsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Diagram",
		},
		{
			Name:               "IsPropertiesNodeExpanded",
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
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Version",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Purpose",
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
			Name:                 "Folders",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Folder",
		},
		{
			Name:                 "Elements",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "Relationships",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Diagram",
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
			Name:               "IsFoldersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "FoldersWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Folder",
		},
		{
			Name:               "IsElementsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ElementsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:               "IsRelationshipsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "RelationshipsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Relationship",
		},
		{
			Name:               "IsDiagramsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Diagram",
		},
		{
			Name:               "IsPropertiesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (property *Property) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Value",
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

func (relationship *Relationship) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ArchimateID",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "RelationshipType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "RelationshipType",
		},
		{
			Name:                 "Source",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "Target",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ArchimateElement",
		},
		{
			Name:                 "SourceRelationship",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "TargetRelationship",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Relationship",
		},
		{
			Name:                 "AccessType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "AccessType",
		},
		{
			Name:               "InfluenceStrength",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsDirected",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Specialization",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Documentation",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Properties",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Property",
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
			Name:               "IsPropertiesNodeExpanded",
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
func (archimateelement *ArchimateElement) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = archimateelement.Name
	case "ArchimateID":
		res.valueString = archimateelement.ArchimateID
	case "Layer":
		enum := archimateelement.Layer
		res.valueString = enum.ToCodeString()
	case "ElementType":
		enum := archimateelement.ElementType
		res.valueString = enum.ToCodeString()
	case "JunctionType":
		enum := archimateelement.JunctionType
		res.valueString = enum.ToCodeString()
	case "Specialization":
		res.valueString = archimateelement.Specialization
	case "Documentation":
		res.valueString = archimateelement.Documentation
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range archimateelement.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = archimateelement.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", archimateelement.IsExpanded)
		res.valueBool = archimateelement.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPropertiesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", archimateelement.IsPropertiesNodeExpanded)
		res.valueBool = archimateelement.IsPropertiesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (connectionshape *ConnectionShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = connectionshape.Name
	case "ArchimateID":
		res.valueString = connectionshape.ArchimateID
	case "Label":
		res.valueString = connectionshape.Label
	case "Documentation":
		res.valueString = connectionshape.Documentation
	case "Relationship":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.Relationship != nil {
			res.valueString = connectionshape.Relationship.Name
			res.ids = connectionshape.Relationship.GongGetUUID(stage)
		}
	case "SourceElementShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.SourceElementShape != nil {
			res.valueString = connectionshape.SourceElementShape.Name
			res.ids = connectionshape.SourceElementShape.GongGetUUID(stage)
		}
	case "TargetElementShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.TargetElementShape != nil {
			res.valueString = connectionshape.TargetElementShape.Name
			res.ids = connectionshape.TargetElementShape.GongGetUUID(stage)
		}
	case "SourceGroupShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.SourceGroupShape != nil {
			res.valueString = connectionshape.SourceGroupShape.Name
			res.ids = connectionshape.SourceGroupShape.GongGetUUID(stage)
		}
	case "TargetGroupShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.TargetGroupShape != nil {
			res.valueString = connectionshape.TargetGroupShape.Name
			res.ids = connectionshape.TargetGroupShape.GongGetUUID(stage)
		}
	case "SourceNoteShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.SourceNoteShape != nil {
			res.valueString = connectionshape.SourceNoteShape.Name
			res.ids = connectionshape.SourceNoteShape.GongGetUUID(stage)
		}
	case "TargetNoteShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.TargetNoteShape != nil {
			res.valueString = connectionshape.TargetNoteShape.Name
			res.ids = connectionshape.TargetNoteShape.GongGetUUID(stage)
		}
	case "SourceConnectionShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.SourceConnectionShape != nil {
			res.valueString = connectionshape.SourceConnectionShape.Name
			res.ids = connectionshape.SourceConnectionShape.GongGetUUID(stage)
		}
	case "TargetConnectionShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if connectionshape.TargetConnectionShape != nil {
			res.valueString = connectionshape.TargetConnectionShape.Name
			res.ids = connectionshape.TargetConnectionShape.GongGetUUID(stage)
		}
	case "IsOrthogonal":
		res.valueString = fmt.Sprintf("%t", connectionshape.IsOrthogonal)
		res.valueBool = connectionshape.IsOrthogonal
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LineStyle":
		res.valueString = fmt.Sprintf("%d", connectionshape.LineStyle)
		res.valueInt = connectionshape.LineStyle
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextPosition":
		res.valueString = fmt.Sprintf("%d", connectionshape.TextPosition)
		res.valueInt = connectionshape.TextPosition
		res.GongFieldValueType = GongFieldValueTypeInt
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range connectionshape.ControlPointShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range connectionshape.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", connectionshape.StartRatio)
		res.valueFloat = connectionshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", connectionshape.EndRatio)
		res.valueFloat = connectionshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := connectionshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := connectionshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", connectionshape.CornerOffsetRatio)
		res.valueFloat = connectionshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", connectionshape.IsHidden)
		res.valueBool = connectionshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", connectionshape.IsPresentationOverridden)
		res.valueBool = connectionshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = connectionshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", connectionshape.StrokeWidth)
		res.valueFloat = connectionshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", connectionshape.StrokeOpacity)
		res.valueFloat = connectionshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = connectionshape.StrokeDashArray
	case "FontSize":
		res.valueString = connectionshape.FontSize
	case "FontColor":
		res.valueString = connectionshape.FontColor
	}
	return
}

func (controlpointshape *ControlPointShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = controlpointshape.Name
	case "AbsX":
		res.valueString = fmt.Sprintf("%f", controlpointshape.AbsX)
		res.valueFloat = controlpointshape.AbsX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "AbsY":
		res.valueString = fmt.Sprintf("%f", controlpointshape.AbsY)
		res.valueFloat = controlpointshape.AbsY
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "HasAbsCoords":
		res.valueString = fmt.Sprintf("%t", controlpointshape.HasAbsCoords)
		res.valueBool = controlpointshape.HasAbsCoords
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.X_Relative)
		res.valueFloat = controlpointshape.X_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.Y_Relative)
		res.valueFloat = controlpointshape.Y_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsStartShapeTheClosestShape":
		res.valueString = fmt.Sprintf("%t", controlpointshape.IsStartShapeTheClosestShape)
		res.valueBool = controlpointshape.IsStartShapeTheClosestShape
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagram *Diagram) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagram.Name
	case "ArchimateID":
		res.valueString = diagram.ArchimateID
	case "DiagramKind":
		enum := diagram.DiagramKind
		res.valueString = enum.ToCodeString()
	case "Viewpoint":
		enum := diagram.Viewpoint
		res.valueString = enum.ToCodeString()
	case "ConnectionRouterType":
		res.valueString = diagram.ConnectionRouterType
	case "Background":
		res.valueString = fmt.Sprintf("%d", diagram.Background)
		res.valueInt = diagram.Background
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Documentation":
		res.valueString = diagram.Documentation
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = diagram.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsExpanded)
		res.valueBool = diagram.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagram.IsChecked)
		res.valueBool = diagram.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagram.IsEditable_)
		res.valueBool = diagram.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagram.IsShowPrefix)
		res.valueBool = diagram.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInAutoLayoutMode":
		res.valueString = fmt.Sprintf("%t", diagram.IsInAutoLayoutMode)
		res.valueBool = diagram.IsInAutoLayoutMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagram.Width)
		res.valueFloat = diagram.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagram.Height)
		res.valueFloat = diagram.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagram.DefaultBoxWidth)
		res.valueFloat = diagram.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagram.DefaultBoxHeigth)
		res.valueFloat = diagram.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Elements":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Elements {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Element_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Element_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Group_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Group_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Note_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Note_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Relationships":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Relationships {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Connection_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Connection_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsStrategyNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsStrategyNodeExpanded)
		res.valueBool = diagram.IsStrategyNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsBusinessNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsBusinessNodeExpanded)
		res.valueBool = diagram.IsBusinessNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsApplicationNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsApplicationNodeExpanded)
		res.valueBool = diagram.IsApplicationNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTechnologyNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsTechnologyNodeExpanded)
		res.valueBool = diagram.IsTechnologyNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPhysicalNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsPhysicalNodeExpanded)
		res.valueBool = diagram.IsPhysicalNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsMotivationNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsMotivationNodeExpanded)
		res.valueBool = diagram.IsMotivationNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsImplementationNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsImplementationNodeExpanded)
		res.valueBool = diagram.IsImplementationNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsOtherNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsOtherNodeExpanded)
		res.valueBool = diagram.IsOtherNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsRelationshipsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsRelationshipsNodeExpanded)
		res.valueBool = diagram.IsRelationshipsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsAnnotationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsAnnotationsNodeExpanded)
		res.valueBool = diagram.IsAnnotationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ElementsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ElementsWhoseNodeIsExpanded {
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

func (diagramgroupshape *DiagramGroupShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramgroupshape.Name
	case "ArchimateID":
		res.valueString = diagramgroupshape.ArchimateID
	case "Label":
		res.valueString = diagramgroupshape.Label
	case "Documentation":
		res.valueString = diagramgroupshape.Documentation
	case "ParentGroupShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramgroupshape.ParentGroupShape != nil {
			res.valueString = diagramgroupshape.ParentGroupShape.Name
			res.ids = diagramgroupshape.ParentGroupShape.GongGetUUID(stage)
		}
	case "ParentElementShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramgroupshape.ParentElementShape != nil {
			res.valueString = diagramgroupshape.ParentElementShape.Name
			res.ids = diagramgroupshape.ParentElementShape.GongGetUUID(stage)
		}
	case "BorderType":
		res.valueString = fmt.Sprintf("%d", diagramgroupshape.BorderType)
		res.valueInt = diagramgroupshape.BorderType
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextAlignment":
		res.valueString = fmt.Sprintf("%d", diagramgroupshape.TextAlignment)
		res.valueInt = diagramgroupshape.TextAlignment
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextPosition":
		res.valueString = fmt.Sprintf("%d", diagramgroupshape.TextPosition)
		res.valueInt = diagramgroupshape.TextPosition
		res.GongFieldValueType = GongFieldValueTypeInt
	case "IsLocked":
		res.valueString = fmt.Sprintf("%t", diagramgroupshape.IsLocked)
		res.valueBool = diagramgroupshape.IsLocked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramgroupshape.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.X)
		res.valueFloat = diagramgroupshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.Y)
		res.valueFloat = diagramgroupshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.Width)
		res.valueFloat = diagramgroupshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.Height)
		res.valueFloat = diagramgroupshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", diagramgroupshape.IsHidden)
		res.valueBool = diagramgroupshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", diagramgroupshape.IsPresentationOverridden)
		res.valueBool = diagramgroupshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = diagramgroupshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.FillOpacity)
		res.valueFloat = diagramgroupshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = diagramgroupshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.StrokeWidth)
		res.valueFloat = diagramgroupshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.StrokeOpacity)
		res.valueFloat = diagramgroupshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = diagramgroupshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", diagramgroupshape.RX)
		res.valueFloat = diagramgroupshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = diagramgroupshape.FontSize
	case "FontWeight":
		res.valueString = diagramgroupshape.FontWeight
	case "FontColor":
		res.valueString = diagramgroupshape.FontColor
	}
	return
}

func (diagramnoteshape *DiagramNoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramnoteshape.Name
	case "ArchimateID":
		res.valueString = diagramnoteshape.ArchimateID
	case "VisualKind":
		enum := diagramnoteshape.VisualKind
		res.valueString = enum.ToCodeString()
	case "Content":
		res.valueString = diagramnoteshape.Content
	case "Notes":
		res.valueString = diagramnoteshape.Notes
	case "ReferencedDiagram":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramnoteshape.ReferencedDiagram != nil {
			res.valueString = diagramnoteshape.ReferencedDiagram.Name
			res.ids = diagramnoteshape.ReferencedDiagram.GongGetUUID(stage)
		}
	case "ParentGroupShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramnoteshape.ParentGroupShape != nil {
			res.valueString = diagramnoteshape.ParentGroupShape.Name
			res.ids = diagramnoteshape.ParentGroupShape.GongGetUUID(stage)
		}
	case "ParentElementShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramnoteshape.ParentElementShape != nil {
			res.valueString = diagramnoteshape.ParentElementShape.Name
			res.ids = diagramnoteshape.ParentElementShape.GongGetUUID(stage)
		}
	case "BorderType":
		res.valueString = fmt.Sprintf("%d", diagramnoteshape.BorderType)
		res.valueInt = diagramnoteshape.BorderType
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextAlignment":
		res.valueString = fmt.Sprintf("%d", diagramnoteshape.TextAlignment)
		res.valueInt = diagramnoteshape.TextAlignment
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextPosition":
		res.valueString = fmt.Sprintf("%d", diagramnoteshape.TextPosition)
		res.valueInt = diagramnoteshape.TextPosition
		res.GongFieldValueType = GongFieldValueTypeInt
	case "IsLocked":
		res.valueString = fmt.Sprintf("%t", diagramnoteshape.IsLocked)
		res.valueBool = diagramnoteshape.IsLocked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ImagePath":
		res.valueString = diagramnoteshape.ImagePath
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramnoteshape.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.X)
		res.valueFloat = diagramnoteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.Y)
		res.valueFloat = diagramnoteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.Width)
		res.valueFloat = diagramnoteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.Height)
		res.valueFloat = diagramnoteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", diagramnoteshape.IsHidden)
		res.valueBool = diagramnoteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", diagramnoteshape.IsPresentationOverridden)
		res.valueBool = diagramnoteshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = diagramnoteshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.FillOpacity)
		res.valueFloat = diagramnoteshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = diagramnoteshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.StrokeWidth)
		res.valueFloat = diagramnoteshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.StrokeOpacity)
		res.valueFloat = diagramnoteshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = diagramnoteshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", diagramnoteshape.RX)
		res.valueFloat = diagramnoteshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = diagramnoteshape.FontSize
	case "FontWeight":
		res.valueString = diagramnoteshape.FontWeight
	case "FontColor":
		res.valueString = diagramnoteshape.FontColor
	}
	return
}

func (elementshape *ElementShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = elementshape.Name
	case "ArchimateID":
		res.valueString = elementshape.ArchimateID
	case "Element":
		res.GongFieldValueType = GongFieldValueTypePointer
		if elementshape.Element != nil {
			res.valueString = elementshape.Element.Name
			res.ids = elementshape.Element.GongGetUUID(stage)
		}
	case "ParentElementShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if elementshape.ParentElementShape != nil {
			res.valueString = elementshape.ParentElementShape.Name
			res.ids = elementshape.ParentElementShape.GongGetUUID(stage)
		}
	case "ParentGroupShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if elementshape.ParentGroupShape != nil {
			res.valueString = elementshape.ParentGroupShape.Name
			res.ids = elementshape.ParentGroupShape.GongGetUUID(stage)
		}
	case "TextAlignment":
		res.valueString = fmt.Sprintf("%d", elementshape.TextAlignment)
		res.valueInt = elementshape.TextAlignment
		res.GongFieldValueType = GongFieldValueTypeInt
	case "TextPosition":
		res.valueString = fmt.Sprintf("%d", elementshape.TextPosition)
		res.valueInt = elementshape.TextPosition
		res.GongFieldValueType = GongFieldValueTypeInt
	case "FigureType":
		res.valueString = fmt.Sprintf("%d", elementshape.FigureType)
		res.valueInt = elementshape.FigureType
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range elementshape.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", elementshape.X)
		res.valueFloat = elementshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", elementshape.Y)
		res.valueFloat = elementshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", elementshape.Width)
		res.valueFloat = elementshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", elementshape.Height)
		res.valueFloat = elementshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", elementshape.IsHidden)
		res.valueBool = elementshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", elementshape.IsPresentationOverridden)
		res.valueBool = elementshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = elementshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", elementshape.FillOpacity)
		res.valueFloat = elementshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = elementshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", elementshape.StrokeWidth)
		res.valueFloat = elementshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", elementshape.StrokeOpacity)
		res.valueFloat = elementshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = elementshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", elementshape.RX)
		res.valueFloat = elementshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = elementshape.FontSize
	case "FontWeight":
		res.valueString = elementshape.FontWeight
	case "FontColor":
		res.valueString = elementshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", elementshape.IsLayoutDirectionDifferent)
		res.valueBool = elementshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (folder *Folder) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = folder.Name
	case "ArchimateID":
		res.valueString = folder.ArchimateID
	case "FolderType":
		enum := folder.FolderType
		res.valueString = enum.ToCodeString()
	case "Documentation":
		res.valueString = folder.Documentation
	case "SubFolders":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.SubFolders {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Elements":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.Elements {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Relationships":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.Relationships {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Diagrams":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.Diagrams {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = folder.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", folder.IsExpanded)
		res.valueBool = folder.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubFoldersWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.SubFoldersWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ElementsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.ElementsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RelationshipsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.RelationshipsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range folder.DiagramsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPropertiesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", folder.IsPropertiesNodeExpanded)
		res.valueBool = folder.IsPropertiesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (library *Library) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = library.Name
	case "ArchimateID":
		res.valueString = library.ArchimateID
	case "Version":
		res.valueString = library.Version
	case "Purpose":
		res.valueString = library.Purpose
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
	case "Folders":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Folders {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Elements":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Elements {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Relationships":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Relationships {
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
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Properties {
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
	case "IsFoldersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsFoldersNodeExpanded)
		res.valueBool = library.IsFoldersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "FoldersWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.FoldersWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsElementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsElementsNodeExpanded)
		res.valueBool = library.IsElementsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ElementsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ElementsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsRelationshipsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsRelationshipsNodeExpanded)
		res.valueBool = library.IsRelationshipsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "RelationshipsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RelationshipsWhoseNodeIsExpanded {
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
	case "IsPropertiesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsPropertiesNodeExpanded)
		res.valueBool = library.IsPropertiesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (property *Property) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = property.Name
	case "Value":
		res.valueString = property.Value
	case "ComputedPrefix":
		res.valueString = property.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", property.IsExpanded)
		res.valueBool = property.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (relationship *Relationship) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = relationship.Name
	case "ArchimateID":
		res.valueString = relationship.ArchimateID
	case "RelationshipType":
		enum := relationship.RelationshipType
		res.valueString = enum.ToCodeString()
	case "Source":
		res.GongFieldValueType = GongFieldValueTypePointer
		if relationship.Source != nil {
			res.valueString = relationship.Source.Name
			res.ids = relationship.Source.GongGetUUID(stage)
		}
	case "Target":
		res.GongFieldValueType = GongFieldValueTypePointer
		if relationship.Target != nil {
			res.valueString = relationship.Target.Name
			res.ids = relationship.Target.GongGetUUID(stage)
		}
	case "SourceRelationship":
		res.GongFieldValueType = GongFieldValueTypePointer
		if relationship.SourceRelationship != nil {
			res.valueString = relationship.SourceRelationship.Name
			res.ids = relationship.SourceRelationship.GongGetUUID(stage)
		}
	case "TargetRelationship":
		res.GongFieldValueType = GongFieldValueTypePointer
		if relationship.TargetRelationship != nil {
			res.valueString = relationship.TargetRelationship.Name
			res.ids = relationship.TargetRelationship.GongGetUUID(stage)
		}
	case "AccessType":
		enum := relationship.AccessType
		res.valueString = enum.ToCodeString()
	case "InfluenceStrength":
		res.valueString = relationship.InfluenceStrength
	case "IsDirected":
		res.valueString = fmt.Sprintf("%t", relationship.IsDirected)
		res.valueBool = relationship.IsDirected
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Specialization":
		res.valueString = relationship.Specialization
	case "Documentation":
		res.valueString = relationship.Documentation
	case "Properties":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range relationship.Properties {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = relationship.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", relationship.IsExpanded)
		res.valueBool = relationship.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPropertiesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", relationship.IsPropertiesNodeExpanded)
		res.valueBool = relationship.IsPropertiesNodeExpanded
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
func (archimateelement *ArchimateElement) GongGetGongstructName() string {
	return "ArchimateElement"
}

func (connectionshape *ConnectionShape) GongGetGongstructName() string {
	return "ConnectionShape"
}

func (controlpointshape *ControlPointShape) GongGetGongstructName() string {
	return "ControlPointShape"
}

func (diagram *Diagram) GongGetGongstructName() string {
	return "Diagram"
}

func (diagramgroupshape *DiagramGroupShape) GongGetGongstructName() string {
	return "DiagramGroupShape"
}

func (diagramnoteshape *DiagramNoteShape) GongGetGongstructName() string {
	return "DiagramNoteShape"
}

func (elementshape *ElementShape) GongGetGongstructName() string {
	return "ElementShape"
}

func (folder *Folder) GongGetGongstructName() string {
	return "Folder"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (property *Property) GongGetGongstructName() string {
	return "Property"
}

func (relationship *Relationship) GongGetGongstructName() string {
	return "Relationship"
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
	__gong__rebuildMapString(stage.ArchimateElements, &stage.ArchimateElements_mapString)

	__gong__rebuildMapString(stage.ConnectionShapes, &stage.ConnectionShapes_mapString)

	__gong__rebuildMapString(stage.ControlPointShapes, &stage.ControlPointShapes_mapString)

	__gong__rebuildMapString(stage.Diagrams, &stage.Diagrams_mapString)

	__gong__rebuildMapString(stage.DiagramGroupShapes, &stage.DiagramGroupShapes_mapString)

	__gong__rebuildMapString(stage.DiagramNoteShapes, &stage.DiagramNoteShapes_mapString)

	__gong__rebuildMapString(stage.ElementShapes, &stage.ElementShapes_mapString)

	__gong__rebuildMapString(stage.Folders, &stage.Folders_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.Propertys, &stage.Propertys_mapString)

	__gong__rebuildMapString(stage.Relationships, &stage.Relationships_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

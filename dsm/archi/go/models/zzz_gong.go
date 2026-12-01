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
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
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
	DataCorrespondences                map[*DataCorrespondence]struct{}
	DataCorrespondences_instance       map[*DataCorrespondence]*DataCorrespondence
	DataCorrespondences_mapString      map[string]*DataCorrespondence
	DataCorrespondenceOrder            uint
	DataCorrespondence_stagedOrder     map[*DataCorrespondence]uint
	DataCorrespondence_orderStaged     map[uint]*DataCorrespondence
	DataCorrespondences_reference      map[*DataCorrespondence]*DataCorrespondence
	DataCorrespondences_referenceOrder map[*DataCorrespondence]uint

	// insertion point for slice of pointers maps
	OnAfterDataCorrespondenceCreateCallback GongOnAfterCreateInterface[DataCorrespondence]
	OnAfterDataCorrespondenceUpdateCallback GongOnAfterUpdateInterface[DataCorrespondence]
	OnAfterDataCorrespondenceDeleteCallback GongOnAfterDeleteInterface[DataCorrespondence]

	DataCorrespondenceShapes                map[*DataCorrespondenceShape]struct{}
	DataCorrespondenceShapes_instance       map[*DataCorrespondenceShape]*DataCorrespondenceShape
	DataCorrespondenceShapes_mapString      map[string]*DataCorrespondenceShape
	DataCorrespondenceShapeOrder            uint
	DataCorrespondenceShape_stagedOrder     map[*DataCorrespondenceShape]uint
	DataCorrespondenceShape_orderStaged     map[uint]*DataCorrespondenceShape
	DataCorrespondenceShapes_reference      map[*DataCorrespondenceShape]*DataCorrespondenceShape
	DataCorrespondenceShapes_referenceOrder map[*DataCorrespondenceShape]uint

	// insertion point for slice of pointers maps
	OnAfterDataCorrespondenceShapeCreateCallback GongOnAfterCreateInterface[DataCorrespondenceShape]
	OnAfterDataCorrespondenceShapeUpdateCallback GongOnAfterUpdateInterface[DataCorrespondenceShape]
	OnAfterDataCorrespondenceShapeDeleteCallback GongOnAfterDeleteInterface[DataCorrespondenceShape]

	DiagramArchis                map[*DiagramArchi]struct{}
	DiagramArchis_instance       map[*DiagramArchi]*DiagramArchi
	DiagramArchis_mapString      map[string]*DiagramArchi
	DiagramArchiOrder            uint
	DiagramArchi_stagedOrder     map[*DiagramArchi]uint
	DiagramArchi_orderStaged     map[uint]*DiagramArchi
	DiagramArchis_reference      map[*DiagramArchi]*DiagramArchi
	DiagramArchis_referenceOrder map[*DiagramArchi]uint

	// insertion point for slice of pointers maps
	DiagramArchi_ResourceAllocations_reverseMap map[*ResourceAllocation]*DiagramArchi

	DiagramArchi_ResourceAllocation_Shapes_reverseMap map[*ResourceAllocationShape]*DiagramArchi

	DiagramArchi_DataCorrespondences_reverseMap map[*DataCorrespondence]*DiagramArchi

	DiagramArchi_DataCorrespondence_Shapes_reverseMap map[*DataCorrespondenceShape]*DiagramArchi

	DiagramArchi_ProcessParticipant_Shapes_reverseMap map[*ProcessParticipantShape]*DiagramArchi

	DiagramArchi_ProcessResource_Shapes_reverseMap map[*ProcessResourceShape]*DiagramArchi

	DiagramArchi_ProcessData_Shapes_reverseMap map[*ProcessDataShape]*DiagramArchi

	DiagramArchi_StructureSystem_Shapes_reverseMap map[*StructureSystemShape]*DiagramArchi

	DiagramArchi_StructurePart_Shapes_reverseMap map[*StructurePartShape]*DiagramArchi

	DiagramArchi_StructureData_Shapes_reverseMap map[*StructureDataShape]*DiagramArchi

	OnAfterDiagramArchiCreateCallback GongOnAfterCreateInterface[DiagramArchi]
	OnAfterDiagramArchiUpdateCallback GongOnAfterUpdateInterface[DiagramArchi]
	OnAfterDiagramArchiDeleteCallback GongOnAfterDeleteInterface[DiagramArchi]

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

	Library_ResourceAllocations_reverseMap map[*ResourceAllocation]*Library

	Library_DataCorrespondences_reverseMap map[*DataCorrespondence]*Library

	Library_Diagrams_reverseMap map[*DiagramArchi]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_ResourceAllocationsWhoseNodeIsExpanded_reverseMap map[*ResourceAllocation]*Library

	Library_DataCorrespondencesWhoseNodeIsExpanded_reverseMap map[*DataCorrespondence]*Library

	Library_DiagramsWhoseNodeIsExpanded_reverseMap map[*DiagramArchi]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	ProcessDataShapes                map[*ProcessDataShape]struct{}
	ProcessDataShapes_instance       map[*ProcessDataShape]*ProcessDataShape
	ProcessDataShapes_mapString      map[string]*ProcessDataShape
	ProcessDataShapeOrder            uint
	ProcessDataShape_stagedOrder     map[*ProcessDataShape]uint
	ProcessDataShape_orderStaged     map[uint]*ProcessDataShape
	ProcessDataShapes_reference      map[*ProcessDataShape]*ProcessDataShape
	ProcessDataShapes_referenceOrder map[*ProcessDataShape]uint

	// insertion point for slice of pointers maps
	OnAfterProcessDataShapeCreateCallback GongOnAfterCreateInterface[ProcessDataShape]
	OnAfterProcessDataShapeUpdateCallback GongOnAfterUpdateInterface[ProcessDataShape]
	OnAfterProcessDataShapeDeleteCallback GongOnAfterDeleteInterface[ProcessDataShape]

	ProcessParticipantShapes                map[*ProcessParticipantShape]struct{}
	ProcessParticipantShapes_instance       map[*ProcessParticipantShape]*ProcessParticipantShape
	ProcessParticipantShapes_mapString      map[string]*ProcessParticipantShape
	ProcessParticipantShapeOrder            uint
	ProcessParticipantShape_stagedOrder     map[*ProcessParticipantShape]uint
	ProcessParticipantShape_orderStaged     map[uint]*ProcessParticipantShape
	ProcessParticipantShapes_reference      map[*ProcessParticipantShape]*ProcessParticipantShape
	ProcessParticipantShapes_referenceOrder map[*ProcessParticipantShape]uint

	// insertion point for slice of pointers maps
	OnAfterProcessParticipantShapeCreateCallback GongOnAfterCreateInterface[ProcessParticipantShape]
	OnAfterProcessParticipantShapeUpdateCallback GongOnAfterUpdateInterface[ProcessParticipantShape]
	OnAfterProcessParticipantShapeDeleteCallback GongOnAfterDeleteInterface[ProcessParticipantShape]

	ProcessResourceShapes                map[*ProcessResourceShape]struct{}
	ProcessResourceShapes_instance       map[*ProcessResourceShape]*ProcessResourceShape
	ProcessResourceShapes_mapString      map[string]*ProcessResourceShape
	ProcessResourceShapeOrder            uint
	ProcessResourceShape_stagedOrder     map[*ProcessResourceShape]uint
	ProcessResourceShape_orderStaged     map[uint]*ProcessResourceShape
	ProcessResourceShapes_reference      map[*ProcessResourceShape]*ProcessResourceShape
	ProcessResourceShapes_referenceOrder map[*ProcessResourceShape]uint

	// insertion point for slice of pointers maps
	OnAfterProcessResourceShapeCreateCallback GongOnAfterCreateInterface[ProcessResourceShape]
	OnAfterProcessResourceShapeUpdateCallback GongOnAfterUpdateInterface[ProcessResourceShape]
	OnAfterProcessResourceShapeDeleteCallback GongOnAfterDeleteInterface[ProcessResourceShape]

	ResourceAllocations                map[*ResourceAllocation]struct{}
	ResourceAllocations_instance       map[*ResourceAllocation]*ResourceAllocation
	ResourceAllocations_mapString      map[string]*ResourceAllocation
	ResourceAllocationOrder            uint
	ResourceAllocation_stagedOrder     map[*ResourceAllocation]uint
	ResourceAllocation_orderStaged     map[uint]*ResourceAllocation
	ResourceAllocations_reference      map[*ResourceAllocation]*ResourceAllocation
	ResourceAllocations_referenceOrder map[*ResourceAllocation]uint

	// insertion point for slice of pointers maps
	OnAfterResourceAllocationCreateCallback GongOnAfterCreateInterface[ResourceAllocation]
	OnAfterResourceAllocationUpdateCallback GongOnAfterUpdateInterface[ResourceAllocation]
	OnAfterResourceAllocationDeleteCallback GongOnAfterDeleteInterface[ResourceAllocation]

	ResourceAllocationShapes                map[*ResourceAllocationShape]struct{}
	ResourceAllocationShapes_instance       map[*ResourceAllocationShape]*ResourceAllocationShape
	ResourceAllocationShapes_mapString      map[string]*ResourceAllocationShape
	ResourceAllocationShapeOrder            uint
	ResourceAllocationShape_stagedOrder     map[*ResourceAllocationShape]uint
	ResourceAllocationShape_orderStaged     map[uint]*ResourceAllocationShape
	ResourceAllocationShapes_reference      map[*ResourceAllocationShape]*ResourceAllocationShape
	ResourceAllocationShapes_referenceOrder map[*ResourceAllocationShape]uint

	// insertion point for slice of pointers maps
	OnAfterResourceAllocationShapeCreateCallback GongOnAfterCreateInterface[ResourceAllocationShape]
	OnAfterResourceAllocationShapeUpdateCallback GongOnAfterUpdateInterface[ResourceAllocationShape]
	OnAfterResourceAllocationShapeDeleteCallback GongOnAfterDeleteInterface[ResourceAllocationShape]

	StructureDataShapes                map[*StructureDataShape]struct{}
	StructureDataShapes_instance       map[*StructureDataShape]*StructureDataShape
	StructureDataShapes_mapString      map[string]*StructureDataShape
	StructureDataShapeOrder            uint
	StructureDataShape_stagedOrder     map[*StructureDataShape]uint
	StructureDataShape_orderStaged     map[uint]*StructureDataShape
	StructureDataShapes_reference      map[*StructureDataShape]*StructureDataShape
	StructureDataShapes_referenceOrder map[*StructureDataShape]uint

	// insertion point for slice of pointers maps
	OnAfterStructureDataShapeCreateCallback GongOnAfterCreateInterface[StructureDataShape]
	OnAfterStructureDataShapeUpdateCallback GongOnAfterUpdateInterface[StructureDataShape]
	OnAfterStructureDataShapeDeleteCallback GongOnAfterDeleteInterface[StructureDataShape]

	StructurePartShapes                map[*StructurePartShape]struct{}
	StructurePartShapes_instance       map[*StructurePartShape]*StructurePartShape
	StructurePartShapes_mapString      map[string]*StructurePartShape
	StructurePartShapeOrder            uint
	StructurePartShape_stagedOrder     map[*StructurePartShape]uint
	StructurePartShape_orderStaged     map[uint]*StructurePartShape
	StructurePartShapes_reference      map[*StructurePartShape]*StructurePartShape
	StructurePartShapes_referenceOrder map[*StructurePartShape]uint

	// insertion point for slice of pointers maps
	OnAfterStructurePartShapeCreateCallback GongOnAfterCreateInterface[StructurePartShape]
	OnAfterStructurePartShapeUpdateCallback GongOnAfterUpdateInterface[StructurePartShape]
	OnAfterStructurePartShapeDeleteCallback GongOnAfterDeleteInterface[StructurePartShape]

	StructureSystemShapes                map[*StructureSystemShape]struct{}
	StructureSystemShapes_instance       map[*StructureSystemShape]*StructureSystemShape
	StructureSystemShapes_mapString      map[string]*StructureSystemShape
	StructureSystemShapeOrder            uint
	StructureSystemShape_stagedOrder     map[*StructureSystemShape]uint
	StructureSystemShape_orderStaged     map[uint]*StructureSystemShape
	StructureSystemShapes_reference      map[*StructureSystemShape]*StructureSystemShape
	StructureSystemShapes_referenceOrder map[*StructureSystemShape]uint

	// insertion point for slice of pointers maps
	OnAfterStructureSystemShapeCreateCallback GongOnAfterCreateInterface[StructureSystemShape]
	OnAfterStructureSystemShapeUpdateCallback GongOnAfterUpdateInterface[StructureSystemShape]
	OnAfterStructureSystemShapeDeleteCallback GongOnAfterDeleteInterface[StructureSystemShape]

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
	StructureStage *structure.Stage
	ProcessStage *process.Stage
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
	__gong__clearReferences(&stage.DataCorrespondences_reference, &stage.DataCorrespondences_instance, &stage.DataCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.DataCorrespondenceShapes_reference, &stage.DataCorrespondenceShapes_instance, &stage.DataCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramArchis_reference, &stage.DiagramArchis_instance, &stage.DiagramArchis_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.ProcessDataShapes_reference, &stage.ProcessDataShapes_instance, &stage.ProcessDataShapes_referenceOrder)

	__gong__clearReferences(&stage.ProcessParticipantShapes_reference, &stage.ProcessParticipantShapes_instance, &stage.ProcessParticipantShapes_referenceOrder)

	__gong__clearReferences(&stage.ProcessResourceShapes_reference, &stage.ProcessResourceShapes_instance, &stage.ProcessResourceShapes_referenceOrder)

	__gong__clearReferences(&stage.ResourceAllocations_reference, &stage.ResourceAllocations_instance, &stage.ResourceAllocations_referenceOrder)

	__gong__clearReferences(&stage.ResourceAllocationShapes_reference, &stage.ResourceAllocationShapes_instance, &stage.ResourceAllocationShapes_referenceOrder)

	__gong__clearReferences(&stage.StructureDataShapes_reference, &stage.StructureDataShapes_instance, &stage.StructureDataShapes_referenceOrder)

	__gong__clearReferences(&stage.StructurePartShapes_reference, &stage.StructurePartShapes_instance, &stage.StructurePartShapes_referenceOrder)

	__gong__clearReferences(&stage.StructureSystemShapes_reference, &stage.StructureSystemShapes_instance, &stage.StructureSystemShapes_referenceOrder)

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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
			cs.GongSquashSubStage(visited)
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
			cs.GongSquashSubStage(visited)
		}
	}
}

// GongSquashSubStage clears history and references on this stage as a sub-stage of a parent Squash
func (stage *Stage) GongSquashSubStage(visited map[any]bool) {
	if visited[stage] {
		return
	}
	stage.GongSquashSubStages(visited)
	stage.StageCore.SquashCore()
	// insertion point for clear references
	__gong__clearReferences(&stage.DataCorrespondences_reference, &stage.DataCorrespondences_instance, &stage.DataCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.DataCorrespondenceShapes_reference, &stage.DataCorrespondenceShapes_instance, &stage.DataCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramArchis_reference, &stage.DiagramArchis_instance, &stage.DiagramArchis_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.ProcessDataShapes_reference, &stage.ProcessDataShapes_instance, &stage.ProcessDataShapes_referenceOrder)

	__gong__clearReferences(&stage.ProcessParticipantShapes_reference, &stage.ProcessParticipantShapes_instance, &stage.ProcessParticipantShapes_referenceOrder)

	__gong__clearReferences(&stage.ProcessResourceShapes_reference, &stage.ProcessResourceShapes_instance, &stage.ProcessResourceShapes_referenceOrder)

	__gong__clearReferences(&stage.ResourceAllocations_reference, &stage.ResourceAllocations_instance, &stage.ResourceAllocations_referenceOrder)

	__gong__clearReferences(&stage.ResourceAllocationShapes_reference, &stage.ResourceAllocationShapes_instance, &stage.ResourceAllocationShapes_referenceOrder)

	__gong__clearReferences(&stage.StructureDataShapes_reference, &stage.StructureDataShapes_instance, &stage.StructureDataShapes_referenceOrder)

	__gong__clearReferences(&stage.StructurePartShapes_reference, &stage.StructurePartShapes_instance, &stage.StructurePartShapes_referenceOrder)

	__gong__clearReferences(&stage.StructureSystemShapes_reference, &stage.StructureSystemShapes_instance, &stage.StructureSystemShapes_referenceOrder)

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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	stage.PruneKnownExports(keepExportIdents)
	// insertion point for compacting orders
	__gong__compactStructOrders(stage, stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder, stage.DataCorrespondence_orderStaged, &stage.DataCorrespondenceOrder, "archi", "DataCorrespondence", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder, stage.DataCorrespondenceShape_orderStaged, &stage.DataCorrespondenceShapeOrder, "archi", "DataCorrespondenceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramArchis, stage.DiagramArchi_stagedOrder, stage.DiagramArchi_orderStaged, &stage.DiagramArchiOrder, "archi", "DiagramArchi", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "archi", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder, stage.ProcessDataShape_orderStaged, &stage.ProcessDataShapeOrder, "archi", "ProcessDataShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder, stage.ProcessParticipantShape_orderStaged, &stage.ProcessParticipantShapeOrder, "archi", "ProcessParticipantShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder, stage.ProcessResourceShape_orderStaged, &stage.ProcessResourceShapeOrder, "archi", "ProcessResourceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder, stage.ResourceAllocation_orderStaged, &stage.ResourceAllocationOrder, "archi", "ResourceAllocation", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder, stage.ResourceAllocationShape_orderStaged, &stage.ResourceAllocationShapeOrder, "archi", "ResourceAllocationShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StructureDataShapes, stage.StructureDataShape_stagedOrder, stage.StructureDataShape_orderStaged, &stage.StructureDataShapeOrder, "archi", "StructureDataShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StructurePartShapes, stage.StructurePartShape_stagedOrder, stage.StructurePartShape_orderStaged, &stage.StructurePartShapeOrder, "archi", "StructurePartShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder, stage.StructureSystemShape_orderStaged, &stage.StructureSystemShapeOrder, "archi", "StructureSystemShape", keepExportIdents)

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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
	if stage.ProcessStage != nil {
		for targetInst := range stage.ProcessStage.Datas {
			targetInst.IF_to_data_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*DataCorrespondence]() {
			for _, t := range srcInst.ProcessDatas {
				if t != nil && stage.ProcessStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_data_correspondences, func(v process.IF_to_data_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_data_correspondences = append(t.IF_to_data_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.ProcessStage != nil {
		for targetInst := range stage.ProcessStage.Participants {
			targetInst.IF_to_allocations = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ResourceAllocation]() {
			for _, t := range srcInst.ProcessParticipants {
				if t != nil && stage.ProcessStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_allocations, func(v process.IF_to_allocation) bool { return any(v) == any(srcInst) }) {
						t.IF_to_allocations = append(t.IF_to_allocations, srcInst)
					}
				}
			}
		}
	}
	if stage.ProcessStage != nil {
		for targetInst := range stage.ProcessStage.Resources {
			targetInst.IF_to_allocations = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ResourceAllocation]() {
			for _, t := range srcInst.ProcessResources {
				if t != nil && stage.ProcessStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_allocations, func(v process.IF_to_allocation) bool { return any(v) == any(srcInst) }) {
						t.IF_to_allocations = append(t.IF_to_allocations, srcInst)
					}
				}
			}
		}
	}
	if stage.StructureStage != nil {
		for targetInst := range stage.StructureStage.Datas {
			targetInst.IF_to_data_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*DataCorrespondence]() {
			for _, t := range srcInst.StructureDatas {
				if t != nil && stage.StructureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_data_correspondences, func(v structure.IF_to_data_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_data_correspondences = append(t.IF_to_data_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.StructureStage != nil {
		for targetInst := range stage.StructureStage.Parts {
			targetInst.IF_to_allocations = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ResourceAllocation]() {
			for _, t := range srcInst.StructureParts {
				if t != nil && stage.StructureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_allocations, func(v structure.IF_to_allocation) bool { return any(v) == any(srcInst) }) {
						t.IF_to_allocations = append(t.IF_to_allocations, srcInst)
					}
				}
			}
		}
	}
	if stage.StructureStage != nil {
		for targetInst := range stage.StructureStage.Systems {
			targetInst.IF_to_allocations = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ResourceAllocation]() {
			for _, t := range srcInst.StructureSystems {
				if t != nil && stage.StructureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_allocations, func(v structure.IF_to_allocation) bool { return any(v) == any(srcInst) }) {
						t.IF_to_allocations = append(t.IF_to_allocations, srcInst)
					}
				}
			}
		}
	}
}

// recomputeOrders recomputes the next order for each struct
// this is necessary because the order might have been incremented
// during the commits that have been discarded
// insertion point for max order recomputation
func (stage *Stage) recomputeOrders() {
	// insertion point for max order recomputation
	stage.DataCorrespondenceOrder = __gong__recomputeOrder(stage, stage.DataCorrespondence_stagedOrder)

	stage.DataCorrespondenceShapeOrder = __gong__recomputeOrder(stage, stage.DataCorrespondenceShape_stagedOrder)

	stage.DiagramArchiOrder = __gong__recomputeOrder(stage, stage.DiagramArchi_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.ProcessDataShapeOrder = __gong__recomputeOrder(stage, stage.ProcessDataShape_stagedOrder)

	stage.ProcessParticipantShapeOrder = __gong__recomputeOrder(stage, stage.ProcessParticipantShape_stagedOrder)

	stage.ProcessResourceShapeOrder = __gong__recomputeOrder(stage, stage.ProcessResourceShape_stagedOrder)

	stage.ResourceAllocationOrder = __gong__recomputeOrder(stage, stage.ResourceAllocation_stagedOrder)

	stage.ResourceAllocationShapeOrder = __gong__recomputeOrder(stage, stage.ResourceAllocationShape_stagedOrder)

	stage.StructureDataShapeOrder = __gong__recomputeOrder(stage, stage.StructureDataShape_stagedOrder)

	stage.StructurePartShapeOrder = __gong__recomputeOrder(stage, stage.StructurePartShape_stagedOrder)

	stage.StructureSystemShapeOrder = __gong__recomputeOrder(stage, stage.StructureSystemShape_stagedOrder)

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
func (*DataCorrespondence) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder)
}

func (*DataCorrespondence) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DataCorrespondence_orderStaged[order]
}

func (*DataCorrespondence) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DataCorrespondences_mapString
}

func (*DataCorrespondence) GongGetInstancesSet(stage *Stage) any {
	return &stage.DataCorrespondences
}

func (*DataCorrespondence) GongNewInstance() any {
	return new(DataCorrespondence)
}

func (*DataCorrespondenceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder)
}

func (*DataCorrespondenceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DataCorrespondenceShape_orderStaged[order]
}

func (*DataCorrespondenceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DataCorrespondenceShapes_mapString
}

func (*DataCorrespondenceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DataCorrespondenceShapes
}

func (*DataCorrespondenceShape) GongNewInstance() any {
	return new(DataCorrespondenceShape)
}

func (*DiagramArchi) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramArchis, stage.DiagramArchi_stagedOrder)
}

func (*DiagramArchi) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramArchi_orderStaged[order]
}

func (*DiagramArchi) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramArchis_mapString
}

func (*DiagramArchi) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramArchis
}

func (*DiagramArchi) GongNewInstance() any {
	return new(DiagramArchi)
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

func (*ProcessDataShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder)
}

func (*ProcessDataShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProcessDataShape_orderStaged[order]
}

func (*ProcessDataShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProcessDataShapes_mapString
}

func (*ProcessDataShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProcessDataShapes
}

func (*ProcessDataShape) GongNewInstance() any {
	return new(ProcessDataShape)
}

func (*ProcessParticipantShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder)
}

func (*ProcessParticipantShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProcessParticipantShape_orderStaged[order]
}

func (*ProcessParticipantShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProcessParticipantShapes_mapString
}

func (*ProcessParticipantShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProcessParticipantShapes
}

func (*ProcessParticipantShape) GongNewInstance() any {
	return new(ProcessParticipantShape)
}

func (*ProcessResourceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder)
}

func (*ProcessResourceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProcessResourceShape_orderStaged[order]
}

func (*ProcessResourceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProcessResourceShapes_mapString
}

func (*ProcessResourceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProcessResourceShapes
}

func (*ProcessResourceShape) GongNewInstance() any {
	return new(ProcessResourceShape)
}

func (*ResourceAllocation) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder)
}

func (*ResourceAllocation) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ResourceAllocation_orderStaged[order]
}

func (*ResourceAllocation) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ResourceAllocations_mapString
}

func (*ResourceAllocation) GongGetInstancesSet(stage *Stage) any {
	return &stage.ResourceAllocations
}

func (*ResourceAllocation) GongNewInstance() any {
	return new(ResourceAllocation)
}

func (*ResourceAllocationShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder)
}

func (*ResourceAllocationShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ResourceAllocationShape_orderStaged[order]
}

func (*ResourceAllocationShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ResourceAllocationShapes_mapString
}

func (*ResourceAllocationShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ResourceAllocationShapes
}

func (*ResourceAllocationShape) GongNewInstance() any {
	return new(ResourceAllocationShape)
}

func (*StructureDataShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StructureDataShapes, stage.StructureDataShape_stagedOrder)
}

func (*StructureDataShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StructureDataShape_orderStaged[order]
}

func (*StructureDataShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StructureDataShapes_mapString
}

func (*StructureDataShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StructureDataShapes
}

func (*StructureDataShape) GongNewInstance() any {
	return new(StructureDataShape)
}

func (*StructurePartShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StructurePartShapes, stage.StructurePartShape_stagedOrder)
}

func (*StructurePartShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StructurePartShape_orderStaged[order]
}

func (*StructurePartShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StructurePartShapes_mapString
}

func (*StructurePartShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StructurePartShapes
}

func (*StructurePartShape) GongNewInstance() any {
	return new(StructurePartShape)
}

func (*StructureSystemShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder)
}

func (*StructureSystemShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StructureSystemShape_orderStaged[order]
}

func (*StructureSystemShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StructureSystemShapes_mapString
}

func (*StructureSystemShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StructureSystemShapes
}

func (*StructureSystemShape) GongNewInstance() any {
	return new(StructureSystemShape)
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
	return "github.com/fullstack-lang/gong/dsm/archi/go/models"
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
		DataCorrespondences:           make(map[*DataCorrespondence]struct{}),
		DataCorrespondences_mapString: make(map[string]*DataCorrespondence),

		DataCorrespondenceShapes:           make(map[*DataCorrespondenceShape]struct{}),
		DataCorrespondenceShapes_mapString: make(map[string]*DataCorrespondenceShape),

		DiagramArchis:           make(map[*DiagramArchi]struct{}),
		DiagramArchis_mapString: make(map[string]*DiagramArchi),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		ProcessDataShapes:           make(map[*ProcessDataShape]struct{}),
		ProcessDataShapes_mapString: make(map[string]*ProcessDataShape),

		ProcessParticipantShapes:           make(map[*ProcessParticipantShape]struct{}),
		ProcessParticipantShapes_mapString: make(map[string]*ProcessParticipantShape),

		ProcessResourceShapes:           make(map[*ProcessResourceShape]struct{}),
		ProcessResourceShapes_mapString: make(map[string]*ProcessResourceShape),

		ResourceAllocations:           make(map[*ResourceAllocation]struct{}),
		ResourceAllocations_mapString: make(map[string]*ResourceAllocation),

		ResourceAllocationShapes:           make(map[*ResourceAllocationShape]struct{}),
		ResourceAllocationShapes_mapString: make(map[string]*ResourceAllocationShape),

		StructureDataShapes:           make(map[*StructureDataShape]struct{}),
		StructureDataShapes_mapString: make(map[string]*StructureDataShape),

		StructurePartShapes:           make(map[*StructurePartShape]struct{}),
		StructurePartShapes_mapString: make(map[string]*StructurePartShape),

		StructureSystemShapes:           make(map[*StructureSystemShape]struct{}),
		StructureSystemShapes_mapString: make(map[string]*StructureSystemShape),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		DataCorrespondence_stagedOrder: make(map[*DataCorrespondence]uint),
		DataCorrespondence_orderStaged: make(map[uint]*DataCorrespondence),
		DataCorrespondences_reference:  make(map[*DataCorrespondence]*DataCorrespondence),

		DataCorrespondenceShape_stagedOrder: make(map[*DataCorrespondenceShape]uint),
		DataCorrespondenceShape_orderStaged: make(map[uint]*DataCorrespondenceShape),
		DataCorrespondenceShapes_reference:  make(map[*DataCorrespondenceShape]*DataCorrespondenceShape),

		DiagramArchi_stagedOrder: make(map[*DiagramArchi]uint),
		DiagramArchi_orderStaged: make(map[uint]*DiagramArchi),
		DiagramArchis_reference:  make(map[*DiagramArchi]*DiagramArchi),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		ProcessDataShape_stagedOrder: make(map[*ProcessDataShape]uint),
		ProcessDataShape_orderStaged: make(map[uint]*ProcessDataShape),
		ProcessDataShapes_reference:  make(map[*ProcessDataShape]*ProcessDataShape),

		ProcessParticipantShape_stagedOrder: make(map[*ProcessParticipantShape]uint),
		ProcessParticipantShape_orderStaged: make(map[uint]*ProcessParticipantShape),
		ProcessParticipantShapes_reference:  make(map[*ProcessParticipantShape]*ProcessParticipantShape),

		ProcessResourceShape_stagedOrder: make(map[*ProcessResourceShape]uint),
		ProcessResourceShape_orderStaged: make(map[uint]*ProcessResourceShape),
		ProcessResourceShapes_reference:  make(map[*ProcessResourceShape]*ProcessResourceShape),

		ResourceAllocation_stagedOrder: make(map[*ResourceAllocation]uint),
		ResourceAllocation_orderStaged: make(map[uint]*ResourceAllocation),
		ResourceAllocations_reference:  make(map[*ResourceAllocation]*ResourceAllocation),

		ResourceAllocationShape_stagedOrder: make(map[*ResourceAllocationShape]uint),
		ResourceAllocationShape_orderStaged: make(map[uint]*ResourceAllocationShape),
		ResourceAllocationShapes_reference:  make(map[*ResourceAllocationShape]*ResourceAllocationShape),

		StructureDataShape_stagedOrder: make(map[*StructureDataShape]uint),
		StructureDataShape_orderStaged: make(map[uint]*StructureDataShape),
		StructureDataShapes_reference:  make(map[*StructureDataShape]*StructureDataShape),

		StructurePartShape_stagedOrder: make(map[*StructurePartShape]uint),
		StructurePartShape_orderStaged: make(map[uint]*StructurePartShape),
		StructurePartShapes_reference:  make(map[*StructurePartShape]*StructurePartShape),

		StructureSystemShape_stagedOrder: make(map[*StructureSystemShape]uint),
		StructureSystemShape_orderStaged: make(map[uint]*StructureSystemShape),
		StructureSystemShapes_reference:  make(map[*StructureSystemShape]*StructureSystemShape),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"DataCorrespondence": &DataCorrespondenceUnmarshaller{},

			"DataCorrespondenceShape": &DataCorrespondenceShapeUnmarshaller{},

			"DiagramArchi": &DiagramArchiUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"ProcessDataShape": &ProcessDataShapeUnmarshaller{},

			"ProcessParticipantShape": &ProcessParticipantShapeUnmarshaller{},

			"ProcessResourceShape": &ProcessResourceShapeUnmarshaller{},

			"ResourceAllocation": &ResourceAllocationUnmarshaller{},

			"ResourceAllocationShape": &ResourceAllocationShapeUnmarshaller{},

			"StructureDataShape": &StructureDataShapeUnmarshaller{},

			"StructurePartShape": &StructurePartShapeUnmarshaller{},

			"StructureSystemShape": &StructureSystemShapeUnmarshaller{},

			// end of insertion point
		},
	}
	stage.StageCore.SetName(name)
	stage.StageCore.SetNavigationMode(GongNavigationModeNormal)
	subPath_ProcessStage := "process"
	if name != "" {
		subPath_ProcessStage = name + "_process"
	}
	stage.ProcessStage = process.NewStage(subPath_ProcessStage)
	subPath_StructureStage := "structure"
	if name != "" {
		subPath_StructureStage = name + "_structure"
	}
	stage.StructureStage = structure.NewStage(subPath_StructureStage)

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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.ProcessStage.Commit()
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.StructureStage.Commit()
		}
	}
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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

func (stage *Stage) ComputeInstancesNb() {
	if stage.ProcessStage != nil {
		stage.ProcessStage.ComputeInstancesNb()
	}
	if stage.StructureStage != nil {
		stage.StructureStage.ComputeInstancesNb()
	}
	// insertion point for computing the map of number of instances per gongstruct
	stage.Map_GongStructName_InstancesNb["DataCorrespondence"] = len(stage.DataCorrespondences)
	stage.Map_GongStructName_InstancesNb["DataCorrespondenceShape"] = len(stage.DataCorrespondenceShapes)
	stage.Map_GongStructName_InstancesNb["DiagramArchi"] = len(stage.DiagramArchis)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["ProcessDataShape"] = len(stage.ProcessDataShapes)
	stage.Map_GongStructName_InstancesNb["ProcessParticipantShape"] = len(stage.ProcessParticipantShapes)
	stage.Map_GongStructName_InstancesNb["ProcessResourceShape"] = len(stage.ProcessResourceShapes)
	stage.Map_GongStructName_InstancesNb["ResourceAllocation"] = len(stage.ResourceAllocations)
	stage.Map_GongStructName_InstancesNb["ResourceAllocationShape"] = len(stage.ResourceAllocationShapes)
	stage.Map_GongStructName_InstancesNb["StructureDataShape"] = len(stage.StructureDataShapes)
	stage.Map_GongStructName_InstancesNb["StructurePartShape"] = len(stage.StructurePartShapes)
	stage.Map_GongStructName_InstancesNb["StructureSystemShape"] = len(stage.StructureSystemShapes)
}

func (stage *Stage) Checkout() {
	stage.GongCheckoutOnce(make(map[any]bool))
}

func (stage *Stage) GongCheckoutOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.ProcessStage.Checkout()
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.StructureStage.Checkout()
		}
	}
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
// Stage puts datacorrespondence to the model stage
func (datacorrespondence *DataCorrespondence) Stage(stage *Stage) *DataCorrespondence {
	__gong__stage(stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder, stage.DataCorrespondence_orderStaged, &stage.DataCorrespondenceOrder, stage.DataCorrespondences_mapString, datacorrespondence, datacorrespondence.Name)
	return datacorrespondence
}

// StagePreserveOrder puts datacorrespondence to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataCorrespondenceOrder
// - update stage.DataCorrespondenceOrder accordingly
func (datacorrespondence *DataCorrespondence) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder, stage.DataCorrespondence_orderStaged, &stage.DataCorrespondenceOrder, stage.DataCorrespondences_mapString, datacorrespondence, order, datacorrespondence.Name)
}

// Unstage removes datacorrespondence off the model stage
func (datacorrespondence *DataCorrespondence) Unstage(stage *Stage) *DataCorrespondence {
	__gong__unstage(stage.DataCorrespondences, stage.DataCorrespondences_mapString, datacorrespondence, datacorrespondence.Name)
	return datacorrespondence
}

// UnstageVoid removes datacorrespondence off the model stage
func (datacorrespondence *DataCorrespondence) UnstageVoid(stage *Stage) {
	datacorrespondence.Unstage(stage)
}

func (datacorrespondence *DataCorrespondence) StageVoid(stage *Stage) {
	datacorrespondence.Stage(stage)
}

// for satisfaction of GongStruct interface
func (datacorrespondence *DataCorrespondence) GetName() (res string) {
	if datacorrespondence == nil {
		return ""
	}
	return datacorrespondence.Name
}

// for satisfaction of GongStruct interface
func (datacorrespondence *DataCorrespondence) SetName(name string) {
	datacorrespondence.Name = name
}

// Stage puts datacorrespondenceshape to the model stage
func (datacorrespondenceshape *DataCorrespondenceShape) Stage(stage *Stage) *DataCorrespondenceShape {
	__gong__stage(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder, stage.DataCorrespondenceShape_orderStaged, &stage.DataCorrespondenceShapeOrder, stage.DataCorrespondenceShapes_mapString, datacorrespondenceshape, datacorrespondenceshape.Name)
	return datacorrespondenceshape
}

// StagePreserveOrder puts datacorrespondenceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataCorrespondenceShapeOrder
// - update stage.DataCorrespondenceShapeOrder accordingly
func (datacorrespondenceshape *DataCorrespondenceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder, stage.DataCorrespondenceShape_orderStaged, &stage.DataCorrespondenceShapeOrder, stage.DataCorrespondenceShapes_mapString, datacorrespondenceshape, order, datacorrespondenceshape.Name)
}

// Unstage removes datacorrespondenceshape off the model stage
func (datacorrespondenceshape *DataCorrespondenceShape) Unstage(stage *Stage) *DataCorrespondenceShape {
	__gong__unstage(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShapes_mapString, datacorrespondenceshape, datacorrespondenceshape.Name)
	return datacorrespondenceshape
}

// UnstageVoid removes datacorrespondenceshape off the model stage
func (datacorrespondenceshape *DataCorrespondenceShape) UnstageVoid(stage *Stage) {
	datacorrespondenceshape.Unstage(stage)
}

func (datacorrespondenceshape *DataCorrespondenceShape) StageVoid(stage *Stage) {
	datacorrespondenceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (datacorrespondenceshape *DataCorrespondenceShape) GetName() (res string) {
	if datacorrespondenceshape == nil {
		return ""
	}
	return datacorrespondenceshape.Name
}

// for satisfaction of GongStruct interface
func (datacorrespondenceshape *DataCorrespondenceShape) SetName(name string) {
	datacorrespondenceshape.Name = name
}

// Stage puts diagramarchi to the model stage
func (diagramarchi *DiagramArchi) Stage(stage *Stage) *DiagramArchi {
	__gong__stage(stage.DiagramArchis, stage.DiagramArchi_stagedOrder, stage.DiagramArchi_orderStaged, &stage.DiagramArchiOrder, stage.DiagramArchis_mapString, diagramarchi, diagramarchi.Name)
	return diagramarchi
}

// StagePreserveOrder puts diagramarchi to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramArchiOrder
// - update stage.DiagramArchiOrder accordingly
func (diagramarchi *DiagramArchi) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramArchis, stage.DiagramArchi_stagedOrder, stage.DiagramArchi_orderStaged, &stage.DiagramArchiOrder, stage.DiagramArchis_mapString, diagramarchi, order, diagramarchi.Name)
}

// Unstage removes diagramarchi off the model stage
func (diagramarchi *DiagramArchi) Unstage(stage *Stage) *DiagramArchi {
	__gong__unstage(stage.DiagramArchis, stage.DiagramArchis_mapString, diagramarchi, diagramarchi.Name)
	return diagramarchi
}

// UnstageVoid removes diagramarchi off the model stage
func (diagramarchi *DiagramArchi) UnstageVoid(stage *Stage) {
	diagramarchi.Unstage(stage)
}

func (diagramarchi *DiagramArchi) StageVoid(stage *Stage) {
	diagramarchi.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramarchi *DiagramArchi) GetName() (res string) {
	if diagramarchi == nil {
		return ""
	}
	return diagramarchi.Name
}

// for satisfaction of GongStruct interface
func (diagramarchi *DiagramArchi) SetName(name string) {
	diagramarchi.Name = name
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

// Stage puts processdatashape to the model stage
func (processdatashape *ProcessDataShape) Stage(stage *Stage) *ProcessDataShape {
	__gong__stage(stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder, stage.ProcessDataShape_orderStaged, &stage.ProcessDataShapeOrder, stage.ProcessDataShapes_mapString, processdatashape, processdatashape.Name)
	return processdatashape
}

// StagePreserveOrder puts processdatashape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProcessDataShapeOrder
// - update stage.ProcessDataShapeOrder accordingly
func (processdatashape *ProcessDataShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder, stage.ProcessDataShape_orderStaged, &stage.ProcessDataShapeOrder, stage.ProcessDataShapes_mapString, processdatashape, order, processdatashape.Name)
}

// Unstage removes processdatashape off the model stage
func (processdatashape *ProcessDataShape) Unstage(stage *Stage) *ProcessDataShape {
	__gong__unstage(stage.ProcessDataShapes, stage.ProcessDataShapes_mapString, processdatashape, processdatashape.Name)
	return processdatashape
}

// UnstageVoid removes processdatashape off the model stage
func (processdatashape *ProcessDataShape) UnstageVoid(stage *Stage) {
	processdatashape.Unstage(stage)
}

func (processdatashape *ProcessDataShape) StageVoid(stage *Stage) {
	processdatashape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (processdatashape *ProcessDataShape) GetName() (res string) {
	if processdatashape == nil {
		return ""
	}
	return processdatashape.Name
}

// for satisfaction of GongStruct interface
func (processdatashape *ProcessDataShape) SetName(name string) {
	processdatashape.Name = name
}

// Stage puts processparticipantshape to the model stage
func (processparticipantshape *ProcessParticipantShape) Stage(stage *Stage) *ProcessParticipantShape {
	__gong__stage(stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder, stage.ProcessParticipantShape_orderStaged, &stage.ProcessParticipantShapeOrder, stage.ProcessParticipantShapes_mapString, processparticipantshape, processparticipantshape.Name)
	return processparticipantshape
}

// StagePreserveOrder puts processparticipantshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProcessParticipantShapeOrder
// - update stage.ProcessParticipantShapeOrder accordingly
func (processparticipantshape *ProcessParticipantShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder, stage.ProcessParticipantShape_orderStaged, &stage.ProcessParticipantShapeOrder, stage.ProcessParticipantShapes_mapString, processparticipantshape, order, processparticipantshape.Name)
}

// Unstage removes processparticipantshape off the model stage
func (processparticipantshape *ProcessParticipantShape) Unstage(stage *Stage) *ProcessParticipantShape {
	__gong__unstage(stage.ProcessParticipantShapes, stage.ProcessParticipantShapes_mapString, processparticipantshape, processparticipantshape.Name)
	return processparticipantshape
}

// UnstageVoid removes processparticipantshape off the model stage
func (processparticipantshape *ProcessParticipantShape) UnstageVoid(stage *Stage) {
	processparticipantshape.Unstage(stage)
}

func (processparticipantshape *ProcessParticipantShape) StageVoid(stage *Stage) {
	processparticipantshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (processparticipantshape *ProcessParticipantShape) GetName() (res string) {
	if processparticipantshape == nil {
		return ""
	}
	return processparticipantshape.Name
}

// for satisfaction of GongStruct interface
func (processparticipantshape *ProcessParticipantShape) SetName(name string) {
	processparticipantshape.Name = name
}

// Stage puts processresourceshape to the model stage
func (processresourceshape *ProcessResourceShape) Stage(stage *Stage) *ProcessResourceShape {
	__gong__stage(stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder, stage.ProcessResourceShape_orderStaged, &stage.ProcessResourceShapeOrder, stage.ProcessResourceShapes_mapString, processresourceshape, processresourceshape.Name)
	return processresourceshape
}

// StagePreserveOrder puts processresourceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProcessResourceShapeOrder
// - update stage.ProcessResourceShapeOrder accordingly
func (processresourceshape *ProcessResourceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder, stage.ProcessResourceShape_orderStaged, &stage.ProcessResourceShapeOrder, stage.ProcessResourceShapes_mapString, processresourceshape, order, processresourceshape.Name)
}

// Unstage removes processresourceshape off the model stage
func (processresourceshape *ProcessResourceShape) Unstage(stage *Stage) *ProcessResourceShape {
	__gong__unstage(stage.ProcessResourceShapes, stage.ProcessResourceShapes_mapString, processresourceshape, processresourceshape.Name)
	return processresourceshape
}

// UnstageVoid removes processresourceshape off the model stage
func (processresourceshape *ProcessResourceShape) UnstageVoid(stage *Stage) {
	processresourceshape.Unstage(stage)
}

func (processresourceshape *ProcessResourceShape) StageVoid(stage *Stage) {
	processresourceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (processresourceshape *ProcessResourceShape) GetName() (res string) {
	if processresourceshape == nil {
		return ""
	}
	return processresourceshape.Name
}

// for satisfaction of GongStruct interface
func (processresourceshape *ProcessResourceShape) SetName(name string) {
	processresourceshape.Name = name
}

// Stage puts resourceallocation to the model stage
func (resourceallocation *ResourceAllocation) Stage(stage *Stage) *ResourceAllocation {
	__gong__stage(stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder, stage.ResourceAllocation_orderStaged, &stage.ResourceAllocationOrder, stage.ResourceAllocations_mapString, resourceallocation, resourceallocation.Name)
	return resourceallocation
}

// StagePreserveOrder puts resourceallocation to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ResourceAllocationOrder
// - update stage.ResourceAllocationOrder accordingly
func (resourceallocation *ResourceAllocation) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder, stage.ResourceAllocation_orderStaged, &stage.ResourceAllocationOrder, stage.ResourceAllocations_mapString, resourceallocation, order, resourceallocation.Name)
}

// Unstage removes resourceallocation off the model stage
func (resourceallocation *ResourceAllocation) Unstage(stage *Stage) *ResourceAllocation {
	__gong__unstage(stage.ResourceAllocations, stage.ResourceAllocations_mapString, resourceallocation, resourceallocation.Name)
	return resourceallocation
}

// UnstageVoid removes resourceallocation off the model stage
func (resourceallocation *ResourceAllocation) UnstageVoid(stage *Stage) {
	resourceallocation.Unstage(stage)
}

func (resourceallocation *ResourceAllocation) StageVoid(stage *Stage) {
	resourceallocation.Stage(stage)
}

// for satisfaction of GongStruct interface
func (resourceallocation *ResourceAllocation) GetName() (res string) {
	if resourceallocation == nil {
		return ""
	}
	return resourceallocation.Name
}

// for satisfaction of GongStruct interface
func (resourceallocation *ResourceAllocation) SetName(name string) {
	resourceallocation.Name = name
}

// Stage puts resourceallocationshape to the model stage
func (resourceallocationshape *ResourceAllocationShape) Stage(stage *Stage) *ResourceAllocationShape {
	__gong__stage(stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder, stage.ResourceAllocationShape_orderStaged, &stage.ResourceAllocationShapeOrder, stage.ResourceAllocationShapes_mapString, resourceallocationshape, resourceallocationshape.Name)
	return resourceallocationshape
}

// StagePreserveOrder puts resourceallocationshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ResourceAllocationShapeOrder
// - update stage.ResourceAllocationShapeOrder accordingly
func (resourceallocationshape *ResourceAllocationShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder, stage.ResourceAllocationShape_orderStaged, &stage.ResourceAllocationShapeOrder, stage.ResourceAllocationShapes_mapString, resourceallocationshape, order, resourceallocationshape.Name)
}

// Unstage removes resourceallocationshape off the model stage
func (resourceallocationshape *ResourceAllocationShape) Unstage(stage *Stage) *ResourceAllocationShape {
	__gong__unstage(stage.ResourceAllocationShapes, stage.ResourceAllocationShapes_mapString, resourceallocationshape, resourceallocationshape.Name)
	return resourceallocationshape
}

// UnstageVoid removes resourceallocationshape off the model stage
func (resourceallocationshape *ResourceAllocationShape) UnstageVoid(stage *Stage) {
	resourceallocationshape.Unstage(stage)
}

func (resourceallocationshape *ResourceAllocationShape) StageVoid(stage *Stage) {
	resourceallocationshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (resourceallocationshape *ResourceAllocationShape) GetName() (res string) {
	if resourceallocationshape == nil {
		return ""
	}
	return resourceallocationshape.Name
}

// for satisfaction of GongStruct interface
func (resourceallocationshape *ResourceAllocationShape) SetName(name string) {
	resourceallocationshape.Name = name
}

// Stage puts structuredatashape to the model stage
func (structuredatashape *StructureDataShape) Stage(stage *Stage) *StructureDataShape {
	__gong__stage(stage.StructureDataShapes, stage.StructureDataShape_stagedOrder, stage.StructureDataShape_orderStaged, &stage.StructureDataShapeOrder, stage.StructureDataShapes_mapString, structuredatashape, structuredatashape.Name)
	return structuredatashape
}

// StagePreserveOrder puts structuredatashape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StructureDataShapeOrder
// - update stage.StructureDataShapeOrder accordingly
func (structuredatashape *StructureDataShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StructureDataShapes, stage.StructureDataShape_stagedOrder, stage.StructureDataShape_orderStaged, &stage.StructureDataShapeOrder, stage.StructureDataShapes_mapString, structuredatashape, order, structuredatashape.Name)
}

// Unstage removes structuredatashape off the model stage
func (structuredatashape *StructureDataShape) Unstage(stage *Stage) *StructureDataShape {
	__gong__unstage(stage.StructureDataShapes, stage.StructureDataShapes_mapString, structuredatashape, structuredatashape.Name)
	return structuredatashape
}

// UnstageVoid removes structuredatashape off the model stage
func (structuredatashape *StructureDataShape) UnstageVoid(stage *Stage) {
	structuredatashape.Unstage(stage)
}

func (structuredatashape *StructureDataShape) StageVoid(stage *Stage) {
	structuredatashape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (structuredatashape *StructureDataShape) GetName() (res string) {
	if structuredatashape == nil {
		return ""
	}
	return structuredatashape.Name
}

// for satisfaction of GongStruct interface
func (structuredatashape *StructureDataShape) SetName(name string) {
	structuredatashape.Name = name
}

// Stage puts structurepartshape to the model stage
func (structurepartshape *StructurePartShape) Stage(stage *Stage) *StructurePartShape {
	__gong__stage(stage.StructurePartShapes, stage.StructurePartShape_stagedOrder, stage.StructurePartShape_orderStaged, &stage.StructurePartShapeOrder, stage.StructurePartShapes_mapString, structurepartshape, structurepartshape.Name)
	return structurepartshape
}

// StagePreserveOrder puts structurepartshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StructurePartShapeOrder
// - update stage.StructurePartShapeOrder accordingly
func (structurepartshape *StructurePartShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StructurePartShapes, stage.StructurePartShape_stagedOrder, stage.StructurePartShape_orderStaged, &stage.StructurePartShapeOrder, stage.StructurePartShapes_mapString, structurepartshape, order, structurepartshape.Name)
}

// Unstage removes structurepartshape off the model stage
func (structurepartshape *StructurePartShape) Unstage(stage *Stage) *StructurePartShape {
	__gong__unstage(stage.StructurePartShapes, stage.StructurePartShapes_mapString, structurepartshape, structurepartshape.Name)
	return structurepartshape
}

// UnstageVoid removes structurepartshape off the model stage
func (structurepartshape *StructurePartShape) UnstageVoid(stage *Stage) {
	structurepartshape.Unstage(stage)
}

func (structurepartshape *StructurePartShape) StageVoid(stage *Stage) {
	structurepartshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (structurepartshape *StructurePartShape) GetName() (res string) {
	if structurepartshape == nil {
		return ""
	}
	return structurepartshape.Name
}

// for satisfaction of GongStruct interface
func (structurepartshape *StructurePartShape) SetName(name string) {
	structurepartshape.Name = name
}

// Stage puts structuresystemshape to the model stage
func (structuresystemshape *StructureSystemShape) Stage(stage *Stage) *StructureSystemShape {
	__gong__stage(stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder, stage.StructureSystemShape_orderStaged, &stage.StructureSystemShapeOrder, stage.StructureSystemShapes_mapString, structuresystemshape, structuresystemshape.Name)
	return structuresystemshape
}

// StagePreserveOrder puts structuresystemshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StructureSystemShapeOrder
// - update stage.StructureSystemShapeOrder accordingly
func (structuresystemshape *StructureSystemShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder, stage.StructureSystemShape_orderStaged, &stage.StructureSystemShapeOrder, stage.StructureSystemShapes_mapString, structuresystemshape, order, structuresystemshape.Name)
}

// Unstage removes structuresystemshape off the model stage
func (structuresystemshape *StructureSystemShape) Unstage(stage *Stage) *StructureSystemShape {
	__gong__unstage(stage.StructureSystemShapes, stage.StructureSystemShapes_mapString, structuresystemshape, structuresystemshape.Name)
	return structuresystemshape
}

// UnstageVoid removes structuresystemshape off the model stage
func (structuresystemshape *StructureSystemShape) UnstageVoid(stage *Stage) {
	structuresystemshape.Unstage(stage)
}

func (structuresystemshape *StructureSystemShape) StageVoid(stage *Stage) {
	structuresystemshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (structuresystemshape *StructureSystemShape) GetName() (res string) {
	if structuresystemshape == nil {
		return ""
	}
	return structuresystemshape.Name
}

// for satisfaction of GongStruct interface
func (structuresystemshape *StructureSystemShape) SetName(name string) {
	structuresystemshape.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.DataCorrespondences, &stage.DataCorrespondences_mapString, &stage.DataCorrespondence_stagedOrder, &stage.DataCorrespondenceOrder)

	__gong__resetStageType(&stage.DataCorrespondenceShapes, &stage.DataCorrespondenceShapes_mapString, &stage.DataCorrespondenceShape_stagedOrder, &stage.DataCorrespondenceShapeOrder)

	__gong__resetStageType(&stage.DiagramArchis, &stage.DiagramArchis_mapString, &stage.DiagramArchi_stagedOrder, &stage.DiagramArchiOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.ProcessDataShapes, &stage.ProcessDataShapes_mapString, &stage.ProcessDataShape_stagedOrder, &stage.ProcessDataShapeOrder)

	__gong__resetStageType(&stage.ProcessParticipantShapes, &stage.ProcessParticipantShapes_mapString, &stage.ProcessParticipantShape_stagedOrder, &stage.ProcessParticipantShapeOrder)

	__gong__resetStageType(&stage.ProcessResourceShapes, &stage.ProcessResourceShapes_mapString, &stage.ProcessResourceShape_stagedOrder, &stage.ProcessResourceShapeOrder)

	__gong__resetStageType(&stage.ResourceAllocations, &stage.ResourceAllocations_mapString, &stage.ResourceAllocation_stagedOrder, &stage.ResourceAllocationOrder)

	__gong__resetStageType(&stage.ResourceAllocationShapes, &stage.ResourceAllocationShapes_mapString, &stage.ResourceAllocationShape_stagedOrder, &stage.ResourceAllocationShapeOrder)

	__gong__resetStageType(&stage.StructureDataShapes, &stage.StructureDataShapes_mapString, &stage.StructureDataShape_stagedOrder, &stage.StructureDataShapeOrder)

	__gong__resetStageType(&stage.StructurePartShapes, &stage.StructurePartShapes_mapString, &stage.StructurePartShape_stagedOrder, &stage.StructurePartShapeOrder)

	__gong__resetStageType(&stage.StructureSystemShapes, &stage.StructureSystemShapes_mapString, &stage.StructureSystemShape_stagedOrder, &stage.StructureSystemShapeOrder)

	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.StageCore.ResetExportState()
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.ProcessStage.Reset()
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.StructureStage.Reset()
		}
	}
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
	case *DataCorrespondence:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DataCorrespondenceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramArchi:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProcessDataShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProcessParticipantShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProcessResourceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ResourceAllocation:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ResourceAllocationShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StructureDataShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StructurePartShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StructureSystemShape:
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
func (DataCorrespondence) GongGetAssociationName() any {
	return &DataCorrespondence{
	}
}

func (DataCorrespondenceShape) GongGetAssociationName() any {
	return &DataCorrespondenceShape{
			DataCorrespondence: &DataCorrespondence{Name: "DataCorrespondence"},
	}
}

func (DiagramArchi) GongGetAssociationName() any {
	return &DiagramArchi{
			ResourceAllocations: []*ResourceAllocation{{Name: "ResourceAllocations"}},
			ResourceAllocation_Shapes: []*ResourceAllocationShape{{Name: "ResourceAllocation_Shapes"}},
			DataCorrespondences: []*DataCorrespondence{{Name: "DataCorrespondences"}},
			DataCorrespondence_Shapes: []*DataCorrespondenceShape{{Name: "DataCorrespondence_Shapes"}},
			ProcessParticipant_Shapes: []*ProcessParticipantShape{{Name: "ProcessParticipant_Shapes"}},
			ProcessResource_Shapes: []*ProcessResourceShape{{Name: "ProcessResource_Shapes"}},
			ProcessData_Shapes: []*ProcessDataShape{{Name: "ProcessData_Shapes"}},
			StructureSystem_Shapes: []*StructureSystemShape{{Name: "StructureSystem_Shapes"}},
			StructurePart_Shapes: []*StructurePartShape{{Name: "StructurePart_Shapes"}},
			StructureData_Shapes: []*StructureDataShape{{Name: "StructureData_Shapes"}},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			ResourceAllocations: []*ResourceAllocation{{Name: "ResourceAllocations"}},
			DataCorrespondences: []*DataCorrespondence{{Name: "DataCorrespondences"}},
			Diagrams: []*DiagramArchi{{Name: "Diagrams"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			ResourceAllocationsWhoseNodeIsExpanded: []*ResourceAllocation{{Name: "ResourceAllocationsWhoseNodeIsExpanded"}},
			DataCorrespondencesWhoseNodeIsExpanded: []*DataCorrespondence{{Name: "DataCorrespondencesWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*DiagramArchi{{Name: "DiagramsWhoseNodeIsExpanded"}},
	}
}

func (ProcessDataShape) GongGetAssociationName() any {
	return &ProcessDataShape{
	}
}

func (ProcessParticipantShape) GongGetAssociationName() any {
	return &ProcessParticipantShape{
	}
}

func (ProcessResourceShape) GongGetAssociationName() any {
	return &ProcessResourceShape{
	}
}

func (ResourceAllocation) GongGetAssociationName() any {
	return &ResourceAllocation{
	}
}

func (ResourceAllocationShape) GongGetAssociationName() any {
	return &ResourceAllocationShape{
			ResourceAllocation: &ResourceAllocation{Name: "ResourceAllocation"},
	}
}

func (StructureDataShape) GongGetAssociationName() any {
	return &StructureDataShape{
	}
}

func (StructurePartShape) GongGetAssociationName() any {
	return &StructurePartShape{
	}
}

func (StructureSystemShape) GongGetAssociationName() any {
	return &StructureSystemShape{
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
	// reverse maps of direct associations of DataCorrespondence
	case DataCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DataCorrespondenceShape
	case DataCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "DataCorrespondence":
			res := make(map[*DataCorrespondence][]*DataCorrespondenceShape)
			for datacorrespondenceshape := range stage.DataCorrespondenceShapes {
				if datacorrespondenceshape.DataCorrespondence != nil {
					datacorrespondence_ := datacorrespondenceshape.DataCorrespondence
					var datacorrespondenceshapes []*DataCorrespondenceShape
					_, ok := res[datacorrespondence_]
					if ok {
						datacorrespondenceshapes = res[datacorrespondence_]
					} else {
						datacorrespondenceshapes = make([]*DataCorrespondenceShape, 0)
					}
					datacorrespondenceshapes = append(datacorrespondenceshapes, datacorrespondenceshape)
					res[datacorrespondence_] = datacorrespondenceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramArchi
	case DiagramArchi:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProcessDataShape
	case ProcessDataShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProcessParticipantShape
	case ProcessParticipantShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProcessResourceShape
	case ProcessResourceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ResourceAllocation
	case ResourceAllocation:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ResourceAllocationShape
	case ResourceAllocationShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ResourceAllocation":
			res := make(map[*ResourceAllocation][]*ResourceAllocationShape)
			for resourceallocationshape := range stage.ResourceAllocationShapes {
				if resourceallocationshape.ResourceAllocation != nil {
					resourceallocation_ := resourceallocationshape.ResourceAllocation
					var resourceallocationshapes []*ResourceAllocationShape
					_, ok := res[resourceallocation_]
					if ok {
						resourceallocationshapes = res[resourceallocation_]
					} else {
						resourceallocationshapes = make([]*ResourceAllocationShape, 0)
					}
					resourceallocationshapes = append(resourceallocationshapes, resourceallocationshape)
					res[resourceallocation_] = resourceallocationshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StructureDataShape
	case StructureDataShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StructurePartShape
	case StructurePartShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StructureSystemShape
	case StructureSystemShape:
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
	// reverse maps of direct associations of DataCorrespondence
	case DataCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DataCorrespondenceShape
	case DataCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramArchi
	case DiagramArchi:
		switch fieldname {
		// insertion point for per direct association field
		case "ResourceAllocations":
			res := make(map[*ResourceAllocation][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, resourceallocation_ := range diagramarchi.ResourceAllocations {
					res[resourceallocation_] = append(res[resourceallocation_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ResourceAllocation_Shapes":
			res := make(map[*ResourceAllocationShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, resourceallocationshape_ := range diagramarchi.ResourceAllocation_Shapes {
					res[resourceallocationshape_] = append(res[resourceallocationshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataCorrespondences":
			res := make(map[*DataCorrespondence][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, datacorrespondence_ := range diagramarchi.DataCorrespondences {
					res[datacorrespondence_] = append(res[datacorrespondence_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataCorrespondence_Shapes":
			res := make(map[*DataCorrespondenceShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, datacorrespondenceshape_ := range diagramarchi.DataCorrespondence_Shapes {
					res[datacorrespondenceshape_] = append(res[datacorrespondenceshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProcessParticipant_Shapes":
			res := make(map[*ProcessParticipantShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, processparticipantshape_ := range diagramarchi.ProcessParticipant_Shapes {
					res[processparticipantshape_] = append(res[processparticipantshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProcessResource_Shapes":
			res := make(map[*ProcessResourceShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, processresourceshape_ := range diagramarchi.ProcessResource_Shapes {
					res[processresourceshape_] = append(res[processresourceshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProcessData_Shapes":
			res := make(map[*ProcessDataShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, processdatashape_ := range diagramarchi.ProcessData_Shapes {
					res[processdatashape_] = append(res[processdatashape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "StructureSystem_Shapes":
			res := make(map[*StructureSystemShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, structuresystemshape_ := range diagramarchi.StructureSystem_Shapes {
					res[structuresystemshape_] = append(res[structuresystemshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "StructurePart_Shapes":
			res := make(map[*StructurePartShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, structurepartshape_ := range diagramarchi.StructurePart_Shapes {
					res[structurepartshape_] = append(res[structurepartshape_], diagramarchi)
				}
			}
			return any(res).(map[*End][]*Start)
		case "StructureData_Shapes":
			res := make(map[*StructureDataShape][]*DiagramArchi)
			for diagramarchi := range stage.DiagramArchis {
				for _, structuredatashape_ := range diagramarchi.StructureData_Shapes {
					res[structuredatashape_] = append(res[structuredatashape_], diagramarchi)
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
		case "ResourceAllocations":
			res := make(map[*ResourceAllocation][]*Library)
			for library := range stage.Librarys {
				for _, resourceallocation_ := range library.ResourceAllocations {
					res[resourceallocation_] = append(res[resourceallocation_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataCorrespondences":
			res := make(map[*DataCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, datacorrespondence_ := range library.DataCorrespondences {
					res[datacorrespondence_] = append(res[datacorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*DiagramArchi][]*Library)
			for library := range stage.Librarys {
				for _, diagramarchi_ := range library.Diagrams {
					res[diagramarchi_] = append(res[diagramarchi_], library)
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
		case "ResourceAllocationsWhoseNodeIsExpanded":
			res := make(map[*ResourceAllocation][]*Library)
			for library := range stage.Librarys {
				for _, resourceallocation_ := range library.ResourceAllocationsWhoseNodeIsExpanded {
					res[resourceallocation_] = append(res[resourceallocation_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataCorrespondencesWhoseNodeIsExpanded":
			res := make(map[*DataCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, datacorrespondence_ := range library.DataCorrespondencesWhoseNodeIsExpanded {
					res[datacorrespondence_] = append(res[datacorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*DiagramArchi][]*Library)
			for library := range stage.Librarys {
				for _, diagramarchi_ := range library.DiagramsWhoseNodeIsExpanded {
					res[diagramarchi_] = append(res[diagramarchi_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ProcessDataShape
	case ProcessDataShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProcessParticipantShape
	case ProcessParticipantShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProcessResourceShape
	case ProcessResourceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ResourceAllocation
	case ResourceAllocation:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ResourceAllocationShape
	case ResourceAllocationShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StructureDataShape
	case StructureDataShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StructurePartShape
	case StructurePartShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StructureSystemShape
	case StructureSystemShape:
		switch fieldname {
		// insertion point for per direct association field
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
func (*DataCorrespondence) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "DataCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "DataCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "DataCorrespondencesWhoseNodeIsExpanded",
		},
	}
}

func (*DataCorrespondenceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "DataCorrespondence_Shapes",
		},
	}
}

func (*DiagramArchi) GongGetReverseFields() []GongReverseField {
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

func (*ProcessDataShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "ProcessData_Shapes",
		},
	}
}

func (*ProcessParticipantShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "ProcessParticipant_Shapes",
		},
	}
}

func (*ProcessResourceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "ProcessResource_Shapes",
		},
	}
}

func (*ResourceAllocation) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "ResourceAllocations",
		},
		{
			GongstructName: "Library",
			Fieldname: "ResourceAllocations",
		},
		{
			GongstructName: "Library",
			Fieldname: "ResourceAllocationsWhoseNodeIsExpanded",
		},
	}
}

func (*ResourceAllocationShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "ResourceAllocation_Shapes",
		},
	}
}

func (*StructureDataShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "StructureData_Shapes",
		},
	}
}

func (*StructurePartShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "StructurePart_Shapes",
		},
	}
}

func (*StructureSystemShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramArchi",
			Fieldname: "StructureSystem_Shapes",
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
func (datacorrespondence *DataCorrespondence) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "MappingKind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "DataMappingKind",
		},
		{
			Name:               "TransformationRule",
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

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "DataCorrespondence",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataCorrespondence",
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

func (diagramarchi *DiagramArchi) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:                 "ResourceAllocations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ResourceAllocation",
		},
		{
			Name:                 "ResourceAllocation_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ResourceAllocationShape",
		},
		{
			Name:                 "DataCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataCorrespondence",
		},
		{
			Name:                 "DataCorrespondence_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataCorrespondenceShape",
		},
		{
			Name:                 "ProcessParticipant_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProcessParticipantShape",
		},
		{
			Name:                 "ProcessResource_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProcessResourceShape",
		},
		{
			Name:                 "ProcessData_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProcessDataShape",
		},
		{
			Name:                 "StructureSystem_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StructureSystemShape",
		},
		{
			Name:                 "StructurePart_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StructurePartShape",
		},
		{
			Name:                 "StructureData_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StructureDataShape",
		},
		{
			Name:               "IsProcessElementsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsResourceAllocationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsDataCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsStructureElementsNodeExpanded",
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
			Name:                 "ResourceAllocations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ResourceAllocation",
		},
		{
			Name:                 "DataCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataCorrespondence",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramArchi",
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
			Name:               "IsResourceAllocationsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ResourceAllocationsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ResourceAllocation",
		},
		{
			Name:               "IsDataCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DataCorrespondencesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataCorrespondence",
		},
		{
			Name:               "IsDiagramsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramArchi",
		},
		{
			Name:               "IsStructureToProcessNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsProcessToStructureNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (processdatashape *ProcessDataShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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

func (processparticipantshape *ProcessParticipantShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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

func (processresourceshape *ProcessResourceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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

func (resourceallocation *ResourceAllocation) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Role",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "AllocationRole",
		},
		{
			Name:               "Rationale",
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

func (resourceallocationshape *ResourceAllocationShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ResourceAllocation",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ResourceAllocation",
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

func (structuredatashape *StructureDataShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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

func (structurepartshape *StructurePartShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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

func (structuresystemshape *StructureSystemShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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
func (datacorrespondence *DataCorrespondence) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = datacorrespondence.Name
	case "MappingKind":
		enum := datacorrespondence.MappingKind
		res.valueString = enum.ToCodeString()
	case "TransformationRule":
		res.valueString = datacorrespondence.TransformationRule
	case "ComputedPrefix":
		res.valueString = datacorrespondence.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", datacorrespondence.IsExpanded)
		res.valueBool = datacorrespondence.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = datacorrespondenceshape.Name
	case "DataCorrespondence":
		res.GongFieldValueType = GongFieldValueTypePointer
		if datacorrespondenceshape.DataCorrespondence != nil {
			res.valueString = datacorrespondenceshape.DataCorrespondence.Name
			res.ids = datacorrespondenceshape.DataCorrespondence.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.X)
		res.valueFloat = datacorrespondenceshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.Y)
		res.valueFloat = datacorrespondenceshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.Width)
		res.valueFloat = datacorrespondenceshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.Height)
		res.valueFloat = datacorrespondenceshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", datacorrespondenceshape.IsHidden)
		res.valueBool = datacorrespondenceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", datacorrespondenceshape.IsPresentationOverridden)
		res.valueBool = datacorrespondenceshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = datacorrespondenceshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.FillOpacity)
		res.valueFloat = datacorrespondenceshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = datacorrespondenceshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.StrokeWidth)
		res.valueFloat = datacorrespondenceshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.StrokeOpacity)
		res.valueFloat = datacorrespondenceshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = datacorrespondenceshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", datacorrespondenceshape.RX)
		res.valueFloat = datacorrespondenceshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = datacorrespondenceshape.FontSize
	case "FontWeight":
		res.valueString = datacorrespondenceshape.FontWeight
	case "FontColor":
		res.valueString = datacorrespondenceshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", datacorrespondenceshape.IsLayoutDirectionDifferent)
		res.valueBool = datacorrespondenceshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagramarchi *DiagramArchi) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramarchi.Name
	case "Description":
		res.valueString = diagramarchi.Description
	case "ComputedPrefix":
		res.valueString = diagramarchi.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsExpanded)
		res.valueBool = diagramarchi.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsChecked)
		res.valueBool = diagramarchi.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsEditable_)
		res.valueBool = diagramarchi.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsShowPrefix)
		res.valueBool = diagramarchi.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInAutoLayoutMode":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsInAutoLayoutMode)
		res.valueBool = diagramarchi.IsInAutoLayoutMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramarchi.Width)
		res.valueFloat = diagramarchi.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramarchi.Height)
		res.valueFloat = diagramarchi.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagramarchi.DefaultBoxWidth)
		res.valueFloat = diagramarchi.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagramarchi.DefaultBoxHeigth)
		res.valueFloat = diagramarchi.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "ResourceAllocations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.ResourceAllocations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ResourceAllocation_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.ResourceAllocation_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.DataCorrespondences {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataCorrespondence_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.DataCorrespondence_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ProcessParticipant_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.ProcessParticipant_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ProcessResource_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.ProcessResource_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ProcessData_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.ProcessData_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "StructureSystem_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.StructureSystem_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "StructurePart_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.StructurePart_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "StructureData_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramarchi.StructureData_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsProcessElementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsProcessElementsNodeExpanded)
		res.valueBool = diagramarchi.IsProcessElementsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsResourceAllocationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsResourceAllocationsNodeExpanded)
		res.valueBool = diagramarchi.IsResourceAllocationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsDataCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsDataCorrespondencesNodeExpanded)
		res.valueBool = diagramarchi.IsDataCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsStructureElementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramarchi.IsStructureElementsNodeExpanded)
		res.valueBool = diagramarchi.IsStructureElementsNodeExpanded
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
	case "ResourceAllocations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ResourceAllocations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DataCorrespondences {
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
	case "IsResourceAllocationsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsResourceAllocationsNodeExpanded)
		res.valueBool = library.IsResourceAllocationsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ResourceAllocationsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ResourceAllocationsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDataCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDataCorrespondencesNodeExpanded)
		res.valueBool = library.IsDataCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DataCorrespondencesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DataCorrespondencesWhoseNodeIsExpanded {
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
	case "IsStructureToProcessNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsStructureToProcessNodeExpanded)
		res.valueBool = library.IsStructureToProcessNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsProcessToStructureNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsProcessToStructureNodeExpanded)
		res.valueBool = library.IsProcessToStructureNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (processdatashape *ProcessDataShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = processdatashape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", processdatashape.X)
		res.valueFloat = processdatashape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", processdatashape.Y)
		res.valueFloat = processdatashape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", processdatashape.Width)
		res.valueFloat = processdatashape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", processdatashape.Height)
		res.valueFloat = processdatashape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", processdatashape.IsHidden)
		res.valueBool = processdatashape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", processdatashape.IsPresentationOverridden)
		res.valueBool = processdatashape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = processdatashape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", processdatashape.FillOpacity)
		res.valueFloat = processdatashape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = processdatashape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", processdatashape.StrokeWidth)
		res.valueFloat = processdatashape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", processdatashape.StrokeOpacity)
		res.valueFloat = processdatashape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = processdatashape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", processdatashape.RX)
		res.valueFloat = processdatashape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = processdatashape.FontSize
	case "FontWeight":
		res.valueString = processdatashape.FontWeight
	case "FontColor":
		res.valueString = processdatashape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", processdatashape.IsLayoutDirectionDifferent)
		res.valueBool = processdatashape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (processparticipantshape *ProcessParticipantShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = processparticipantshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.X)
		res.valueFloat = processparticipantshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.Y)
		res.valueFloat = processparticipantshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.Width)
		res.valueFloat = processparticipantshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.Height)
		res.valueFloat = processparticipantshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", processparticipantshape.IsHidden)
		res.valueBool = processparticipantshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", processparticipantshape.IsPresentationOverridden)
		res.valueBool = processparticipantshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = processparticipantshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.FillOpacity)
		res.valueFloat = processparticipantshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = processparticipantshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.StrokeWidth)
		res.valueFloat = processparticipantshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.StrokeOpacity)
		res.valueFloat = processparticipantshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = processparticipantshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", processparticipantshape.RX)
		res.valueFloat = processparticipantshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = processparticipantshape.FontSize
	case "FontWeight":
		res.valueString = processparticipantshape.FontWeight
	case "FontColor":
		res.valueString = processparticipantshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", processparticipantshape.IsLayoutDirectionDifferent)
		res.valueBool = processparticipantshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (processresourceshape *ProcessResourceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = processresourceshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", processresourceshape.X)
		res.valueFloat = processresourceshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", processresourceshape.Y)
		res.valueFloat = processresourceshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", processresourceshape.Width)
		res.valueFloat = processresourceshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", processresourceshape.Height)
		res.valueFloat = processresourceshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", processresourceshape.IsHidden)
		res.valueBool = processresourceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", processresourceshape.IsPresentationOverridden)
		res.valueBool = processresourceshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = processresourceshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", processresourceshape.FillOpacity)
		res.valueFloat = processresourceshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = processresourceshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", processresourceshape.StrokeWidth)
		res.valueFloat = processresourceshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", processresourceshape.StrokeOpacity)
		res.valueFloat = processresourceshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = processresourceshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", processresourceshape.RX)
		res.valueFloat = processresourceshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = processresourceshape.FontSize
	case "FontWeight":
		res.valueString = processresourceshape.FontWeight
	case "FontColor":
		res.valueString = processresourceshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", processresourceshape.IsLayoutDirectionDifferent)
		res.valueBool = processresourceshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (resourceallocation *ResourceAllocation) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = resourceallocation.Name
	case "Role":
		enum := resourceallocation.Role
		res.valueString = enum.ToCodeString()
	case "Rationale":
		res.valueString = resourceallocation.Rationale
	case "ComputedPrefix":
		res.valueString = resourceallocation.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", resourceallocation.IsExpanded)
		res.valueBool = resourceallocation.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (resourceallocationshape *ResourceAllocationShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = resourceallocationshape.Name
	case "ResourceAllocation":
		res.GongFieldValueType = GongFieldValueTypePointer
		if resourceallocationshape.ResourceAllocation != nil {
			res.valueString = resourceallocationshape.ResourceAllocation.Name
			res.ids = resourceallocationshape.ResourceAllocation.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.X)
		res.valueFloat = resourceallocationshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.Y)
		res.valueFloat = resourceallocationshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.Width)
		res.valueFloat = resourceallocationshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.Height)
		res.valueFloat = resourceallocationshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", resourceallocationshape.IsHidden)
		res.valueBool = resourceallocationshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", resourceallocationshape.IsPresentationOverridden)
		res.valueBool = resourceallocationshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = resourceallocationshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.FillOpacity)
		res.valueFloat = resourceallocationshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = resourceallocationshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.StrokeWidth)
		res.valueFloat = resourceallocationshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.StrokeOpacity)
		res.valueFloat = resourceallocationshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = resourceallocationshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", resourceallocationshape.RX)
		res.valueFloat = resourceallocationshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = resourceallocationshape.FontSize
	case "FontWeight":
		res.valueString = resourceallocationshape.FontWeight
	case "FontColor":
		res.valueString = resourceallocationshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", resourceallocationshape.IsLayoutDirectionDifferent)
		res.valueBool = resourceallocationshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (structuredatashape *StructureDataShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = structuredatashape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", structuredatashape.X)
		res.valueFloat = structuredatashape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", structuredatashape.Y)
		res.valueFloat = structuredatashape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", structuredatashape.Width)
		res.valueFloat = structuredatashape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", structuredatashape.Height)
		res.valueFloat = structuredatashape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", structuredatashape.IsHidden)
		res.valueBool = structuredatashape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", structuredatashape.IsPresentationOverridden)
		res.valueBool = structuredatashape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = structuredatashape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", structuredatashape.FillOpacity)
		res.valueFloat = structuredatashape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = structuredatashape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", structuredatashape.StrokeWidth)
		res.valueFloat = structuredatashape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", structuredatashape.StrokeOpacity)
		res.valueFloat = structuredatashape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = structuredatashape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", structuredatashape.RX)
		res.valueFloat = structuredatashape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = structuredatashape.FontSize
	case "FontWeight":
		res.valueString = structuredatashape.FontWeight
	case "FontColor":
		res.valueString = structuredatashape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", structuredatashape.IsLayoutDirectionDifferent)
		res.valueBool = structuredatashape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (structurepartshape *StructurePartShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = structurepartshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", structurepartshape.X)
		res.valueFloat = structurepartshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", structurepartshape.Y)
		res.valueFloat = structurepartshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", structurepartshape.Width)
		res.valueFloat = structurepartshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", structurepartshape.Height)
		res.valueFloat = structurepartshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", structurepartshape.IsHidden)
		res.valueBool = structurepartshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", structurepartshape.IsPresentationOverridden)
		res.valueBool = structurepartshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = structurepartshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", structurepartshape.FillOpacity)
		res.valueFloat = structurepartshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = structurepartshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", structurepartshape.StrokeWidth)
		res.valueFloat = structurepartshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", structurepartshape.StrokeOpacity)
		res.valueFloat = structurepartshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = structurepartshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", structurepartshape.RX)
		res.valueFloat = structurepartshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = structurepartshape.FontSize
	case "FontWeight":
		res.valueString = structurepartshape.FontWeight
	case "FontColor":
		res.valueString = structurepartshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", structurepartshape.IsLayoutDirectionDifferent)
		res.valueBool = structurepartshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (structuresystemshape *StructureSystemShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = structuresystemshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.X)
		res.valueFloat = structuresystemshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.Y)
		res.valueFloat = structuresystemshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.Width)
		res.valueFloat = structuresystemshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.Height)
		res.valueFloat = structuresystemshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", structuresystemshape.IsHidden)
		res.valueBool = structuresystemshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", structuresystemshape.IsPresentationOverridden)
		res.valueBool = structuresystemshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = structuresystemshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.FillOpacity)
		res.valueFloat = structuresystemshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = structuresystemshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.StrokeWidth)
		res.valueFloat = structuresystemshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.StrokeOpacity)
		res.valueFloat = structuresystemshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = structuresystemshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", structuresystemshape.RX)
		res.valueFloat = structuresystemshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = structuresystemshape.FontSize
	case "FontWeight":
		res.valueString = structuresystemshape.FontWeight
	case "FontColor":
		res.valueString = structuresystemshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", structuresystemshape.IsLayoutDirectionDifferent)
		res.valueBool = structuresystemshape.IsLayoutDirectionDifferent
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
func (datacorrespondence *DataCorrespondence) GongGetGongstructName() string {
	return "DataCorrespondence"
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongGetGongstructName() string {
	return "DataCorrespondenceShape"
}

func (diagramarchi *DiagramArchi) GongGetGongstructName() string {
	return "DiagramArchi"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (processdatashape *ProcessDataShape) GongGetGongstructName() string {
	return "ProcessDataShape"
}

func (processparticipantshape *ProcessParticipantShape) GongGetGongstructName() string {
	return "ProcessParticipantShape"
}

func (processresourceshape *ProcessResourceShape) GongGetGongstructName() string {
	return "ProcessResourceShape"
}

func (resourceallocation *ResourceAllocation) GongGetGongstructName() string {
	return "ResourceAllocation"
}

func (resourceallocationshape *ResourceAllocationShape) GongGetGongstructName() string {
	return "ResourceAllocationShape"
}

func (structuredatashape *StructureDataShape) GongGetGongstructName() string {
	return "StructureDataShape"
}

func (structurepartshape *StructurePartShape) GongGetGongstructName() string {
	return "StructurePartShape"
}

func (structuresystemshape *StructureSystemShape) GongGetGongstructName() string {
	return "StructureSystemShape"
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
	__gong__rebuildMapString(stage.DataCorrespondences, &stage.DataCorrespondences_mapString)

	__gong__rebuildMapString(stage.DataCorrespondenceShapes, &stage.DataCorrespondenceShapes_mapString)

	__gong__rebuildMapString(stage.DiagramArchis, &stage.DiagramArchis_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.ProcessDataShapes, &stage.ProcessDataShapes_mapString)

	__gong__rebuildMapString(stage.ProcessParticipantShapes, &stage.ProcessParticipantShapes_mapString)

	__gong__rebuildMapString(stage.ProcessResourceShapes, &stage.ProcessResourceShapes_mapString)

	__gong__rebuildMapString(stage.ResourceAllocations, &stage.ResourceAllocations_mapString)

	__gong__rebuildMapString(stage.ResourceAllocationShapes, &stage.ResourceAllocationShapes_mapString)

	__gong__rebuildMapString(stage.StructureDataShapes, &stage.StructureDataShapes_mapString)

	__gong__rebuildMapString(stage.StructurePartShapes, &stage.StructurePartShapes_mapString)

	__gong__rebuildMapString(stage.StructureSystemShapes, &stage.StructureSystemShapes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

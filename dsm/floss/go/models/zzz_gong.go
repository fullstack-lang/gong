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
	CompareAnalysiss                map[*CompareAnalysis]struct{}
	CompareAnalysiss_instance       map[*CompareAnalysis]*CompareAnalysis
	CompareAnalysiss_mapString      map[string]*CompareAnalysis
	CompareAnalysisOrder            uint
	CompareAnalysis_stagedOrder     map[*CompareAnalysis]uint
	CompareAnalysis_orderStaged     map[uint]*CompareAnalysis
	CompareAnalysiss_reference      map[*CompareAnalysis]*CompareAnalysis
	CompareAnalysiss_referenceOrder map[*CompareAnalysis]uint

	// insertion point for slice of pointers maps
	CompareAnalysis_DiagramFlossEquations_reverseMap map[*DiagramFlossEquation]*CompareAnalysis

	CompareAnalysis_DiagramFlossEquationsWhoseNodeIsExpanded_reverseMap map[*DiagramFlossEquation]*CompareAnalysis

	OnAfterCompareAnalysisCreateCallback GongOnAfterCreateInterface[CompareAnalysis]
	OnAfterCompareAnalysisUpdateCallback GongOnAfterUpdateInterface[CompareAnalysis]
	OnAfterCompareAnalysisDeleteCallback GongOnAfterDeleteInterface[CompareAnalysis]

	Complexitys                map[*Complexity]struct{}
	Complexitys_instance       map[*Complexity]*Complexity
	Complexitys_mapString      map[string]*Complexity
	ComplexityOrder            uint
	Complexity_stagedOrder     map[*Complexity]uint
	Complexity_orderStaged     map[uint]*Complexity
	Complexitys_reference      map[*Complexity]*Complexity
	Complexitys_referenceOrder map[*Complexity]uint

	// insertion point for slice of pointers maps
	OnAfterComplexityCreateCallback GongOnAfterCreateInterface[Complexity]
	OnAfterComplexityUpdateCallback GongOnAfterUpdateInterface[Complexity]
	OnAfterComplexityDeleteCallback GongOnAfterDeleteInterface[Complexity]

	DiagramFlossEquations                map[*DiagramFlossEquation]struct{}
	DiagramFlossEquations_instance       map[*DiagramFlossEquation]*DiagramFlossEquation
	DiagramFlossEquations_mapString      map[string]*DiagramFlossEquation
	DiagramFlossEquationOrder            uint
	DiagramFlossEquation_stagedOrder     map[*DiagramFlossEquation]uint
	DiagramFlossEquation_orderStaged     map[uint]*DiagramFlossEquation
	DiagramFlossEquations_reference      map[*DiagramFlossEquation]*DiagramFlossEquation
	DiagramFlossEquations_referenceOrder map[*DiagramFlossEquation]uint

	// insertion point for slice of pointers maps
	DiagramFlossEquation_Note_Shapes_reverseMap map[*NoteShape]*DiagramFlossEquation

	DiagramFlossEquation_NoteComplexityShapes_reverseMap map[*NoteComplexityShape]*DiagramFlossEquation

	DiagramFlossEquation_NotePerformanceShapes_reverseMap map[*NotePerformanceShape]*DiagramFlossEquation

	DiagramFlossEquation_NoteEffortShapes_reverseMap map[*NoteEffortShape]*DiagramFlossEquation

	DiagramFlossEquation_NotesWhoseNodeIsExpanded_reverseMap map[*Note]*DiagramFlossEquation

	DiagramFlossEquation_ComplexitysWhoseNodeIsExpanded_reverseMap map[*Complexity]*DiagramFlossEquation

	DiagramFlossEquation_PerformancesWhoseNodeIsExpanded_reverseMap map[*Performance]*DiagramFlossEquation

	DiagramFlossEquation_EffortsWhoseNodeIsExpanded_reverseMap map[*Effort]*DiagramFlossEquation

	OnAfterDiagramFlossEquationCreateCallback GongOnAfterCreateInterface[DiagramFlossEquation]
	OnAfterDiagramFlossEquationUpdateCallback GongOnAfterUpdateInterface[DiagramFlossEquation]
	OnAfterDiagramFlossEquationDeleteCallback GongOnAfterDeleteInterface[DiagramFlossEquation]

	Efforts                map[*Effort]struct{}
	Efforts_instance       map[*Effort]*Effort
	Efforts_mapString      map[string]*Effort
	EffortOrder            uint
	Effort_stagedOrder     map[*Effort]uint
	Effort_orderStaged     map[uint]*Effort
	Efforts_reference      map[*Effort]*Effort
	Efforts_referenceOrder map[*Effort]uint

	// insertion point for slice of pointers maps
	OnAfterEffortCreateCallback GongOnAfterCreateInterface[Effort]
	OnAfterEffortUpdateCallback GongOnAfterUpdateInterface[Effort]
	OnAfterEffortDeleteCallback GongOnAfterDeleteInterface[Effort]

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

	Library_RootSystems_reverseMap map[*System]*Library

	Library_RootComplexitys_reverseMap map[*Complexity]*Library

	Library_RootPerformances_reverseMap map[*Performance]*Library

	Library_RootEfforts_reverseMap map[*Effort]*Library

	Library_RootCompareAnalysis_reverseMap map[*CompareAnalysis]*Library

	Library_RootNotes_reverseMap map[*Note]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_SystemsWhoseNodeIsExpanded_reverseMap map[*System]*Library

	Library_ComplexitysWhoseNodeIsExpanded_reverseMap map[*Complexity]*Library

	Library_PerformancesWhoseNodeIsExpanded_reverseMap map[*Performance]*Library

	Library_EffortsWhoseNodeIsExpanded_reverseMap map[*Effort]*Library

	Library_CompareAnalysisWhoseNodeIsExpanded_reverseMap map[*CompareAnalysis]*Library

	Library_NotesWhoseNodeIsExpanded_reverseMap map[*Note]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	Notes                map[*Note]struct{}
	Notes_instance       map[*Note]*Note
	Notes_mapString      map[string]*Note
	NoteOrder            uint
	Note_stagedOrder     map[*Note]uint
	Note_orderStaged     map[uint]*Note
	Notes_reference      map[*Note]*Note
	Notes_referenceOrder map[*Note]uint

	// insertion point for slice of pointers maps
	Note_Complexities_reverseMap map[*Complexity]*Note

	Note_Performances_reverseMap map[*Performance]*Note

	Note_Efforts_reverseMap map[*Effort]*Note

	OnAfterNoteCreateCallback GongOnAfterCreateInterface[Note]
	OnAfterNoteUpdateCallback GongOnAfterUpdateInterface[Note]
	OnAfterNoteDeleteCallback GongOnAfterDeleteInterface[Note]

	NoteComplexityShapes                map[*NoteComplexityShape]struct{}
	NoteComplexityShapes_instance       map[*NoteComplexityShape]*NoteComplexityShape
	NoteComplexityShapes_mapString      map[string]*NoteComplexityShape
	NoteComplexityShapeOrder            uint
	NoteComplexityShape_stagedOrder     map[*NoteComplexityShape]uint
	NoteComplexityShape_orderStaged     map[uint]*NoteComplexityShape
	NoteComplexityShapes_reference      map[*NoteComplexityShape]*NoteComplexityShape
	NoteComplexityShapes_referenceOrder map[*NoteComplexityShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteComplexityShapeCreateCallback GongOnAfterCreateInterface[NoteComplexityShape]
	OnAfterNoteComplexityShapeUpdateCallback GongOnAfterUpdateInterface[NoteComplexityShape]
	OnAfterNoteComplexityShapeDeleteCallback GongOnAfterDeleteInterface[NoteComplexityShape]

	NoteEffortShapes                map[*NoteEffortShape]struct{}
	NoteEffortShapes_instance       map[*NoteEffortShape]*NoteEffortShape
	NoteEffortShapes_mapString      map[string]*NoteEffortShape
	NoteEffortShapeOrder            uint
	NoteEffortShape_stagedOrder     map[*NoteEffortShape]uint
	NoteEffortShape_orderStaged     map[uint]*NoteEffortShape
	NoteEffortShapes_reference      map[*NoteEffortShape]*NoteEffortShape
	NoteEffortShapes_referenceOrder map[*NoteEffortShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteEffortShapeCreateCallback GongOnAfterCreateInterface[NoteEffortShape]
	OnAfterNoteEffortShapeUpdateCallback GongOnAfterUpdateInterface[NoteEffortShape]
	OnAfterNoteEffortShapeDeleteCallback GongOnAfterDeleteInterface[NoteEffortShape]

	NotePerformanceShapes                map[*NotePerformanceShape]struct{}
	NotePerformanceShapes_instance       map[*NotePerformanceShape]*NotePerformanceShape
	NotePerformanceShapes_mapString      map[string]*NotePerformanceShape
	NotePerformanceShapeOrder            uint
	NotePerformanceShape_stagedOrder     map[*NotePerformanceShape]uint
	NotePerformanceShape_orderStaged     map[uint]*NotePerformanceShape
	NotePerformanceShapes_reference      map[*NotePerformanceShape]*NotePerformanceShape
	NotePerformanceShapes_referenceOrder map[*NotePerformanceShape]uint

	// insertion point for slice of pointers maps
	OnAfterNotePerformanceShapeCreateCallback GongOnAfterCreateInterface[NotePerformanceShape]
	OnAfterNotePerformanceShapeUpdateCallback GongOnAfterUpdateInterface[NotePerformanceShape]
	OnAfterNotePerformanceShapeDeleteCallback GongOnAfterDeleteInterface[NotePerformanceShape]

	NoteShapes                map[*NoteShape]struct{}
	NoteShapes_instance       map[*NoteShape]*NoteShape
	NoteShapes_mapString      map[string]*NoteShape
	NoteShapeOrder            uint
	NoteShape_stagedOrder     map[*NoteShape]uint
	NoteShape_orderStaged     map[uint]*NoteShape
	NoteShapes_reference      map[*NoteShape]*NoteShape
	NoteShapes_referenceOrder map[*NoteShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteShapeCreateCallback GongOnAfterCreateInterface[NoteShape]
	OnAfterNoteShapeUpdateCallback GongOnAfterUpdateInterface[NoteShape]
	OnAfterNoteShapeDeleteCallback GongOnAfterDeleteInterface[NoteShape]

	Performances                map[*Performance]struct{}
	Performances_instance       map[*Performance]*Performance
	Performances_mapString      map[string]*Performance
	PerformanceOrder            uint
	Performance_stagedOrder     map[*Performance]uint
	Performance_orderStaged     map[uint]*Performance
	Performances_reference      map[*Performance]*Performance
	Performances_referenceOrder map[*Performance]uint

	// insertion point for slice of pointers maps
	OnAfterPerformanceCreateCallback GongOnAfterCreateInterface[Performance]
	OnAfterPerformanceUpdateCallback GongOnAfterUpdateInterface[Performance]
	OnAfterPerformanceDeleteCallback GongOnAfterDeleteInterface[Performance]

	Systems                map[*System]struct{}
	Systems_instance       map[*System]*System
	Systems_mapString      map[string]*System
	SystemOrder            uint
	System_stagedOrder     map[*System]uint
	System_orderStaged     map[uint]*System
	Systems_reference      map[*System]*System
	Systems_referenceOrder map[*System]uint

	// insertion point for slice of pointers maps
	System_Complexities_reverseMap map[*Complexity]*System

	System_Performances_reverseMap map[*Performance]*System

	System_Efforts_reverseMap map[*Effort]*System

	System_SubSystems_reverseMap map[*System]*System

	System_DiagramFlossEquations_reverseMap map[*DiagramFlossEquation]*System

	System_DiagramFlossEquationsWhoseNodeIsExpanded_reverseMap map[*DiagramFlossEquation]*System

	System_ComplexitysWhoseNodeIsExpanded_reverseMap map[*Complexity]*System

	System_PerformancesWhoseNodeIsExpanded_reverseMap map[*Performance]*System

	System_EffortsWhoseNodeIsExpanded_reverseMap map[*Effort]*System

	OnAfterSystemCreateCallback GongOnAfterCreateInterface[System]
	OnAfterSystemUpdateCallback GongOnAfterUpdateInterface[System]
	OnAfterSystemDeleteCallback GongOnAfterDeleteInterface[System]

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
	__gong__clearReferences(&stage.CompareAnalysiss_reference, &stage.CompareAnalysiss_instance, &stage.CompareAnalysiss_referenceOrder)

	__gong__clearReferences(&stage.Complexitys_reference, &stage.Complexitys_instance, &stage.Complexitys_referenceOrder)

	__gong__clearReferences(&stage.DiagramFlossEquations_reference, &stage.DiagramFlossEquations_instance, &stage.DiagramFlossEquations_referenceOrder)

	__gong__clearReferences(&stage.Efforts_reference, &stage.Efforts_instance, &stage.Efforts_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteComplexityShapes_reference, &stage.NoteComplexityShapes_instance, &stage.NoteComplexityShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteEffortShapes_reference, &stage.NoteEffortShapes_instance, &stage.NoteEffortShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePerformanceShapes_reference, &stage.NotePerformanceShapes_instance, &stage.NotePerformanceShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.Performances_reference, &stage.Performances_instance, &stage.Performances_referenceOrder)

	__gong__clearReferences(&stage.Systems_reference, &stage.Systems_instance, &stage.Systems_referenceOrder)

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
	__gong__clearReferences(&stage.CompareAnalysiss_reference, &stage.CompareAnalysiss_instance, &stage.CompareAnalysiss_referenceOrder)

	__gong__clearReferences(&stage.Complexitys_reference, &stage.Complexitys_instance, &stage.Complexitys_referenceOrder)

	__gong__clearReferences(&stage.DiagramFlossEquations_reference, &stage.DiagramFlossEquations_instance, &stage.DiagramFlossEquations_referenceOrder)

	__gong__clearReferences(&stage.Efforts_reference, &stage.Efforts_instance, &stage.Efforts_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteComplexityShapes_reference, &stage.NoteComplexityShapes_instance, &stage.NoteComplexityShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteEffortShapes_reference, &stage.NoteEffortShapes_instance, &stage.NoteEffortShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePerformanceShapes_reference, &stage.NotePerformanceShapes_instance, &stage.NotePerformanceShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.Performances_reference, &stage.Performances_instance, &stage.Performances_referenceOrder)

	__gong__clearReferences(&stage.Systems_reference, &stage.Systems_instance, &stage.Systems_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.CompareAnalysiss, stage.CompareAnalysis_stagedOrder, stage.CompareAnalysis_orderStaged, &stage.CompareAnalysisOrder, "floss", "CompareAnalysis", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Complexitys, stage.Complexity_stagedOrder, stage.Complexity_orderStaged, &stage.ComplexityOrder, "floss", "Complexity", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramFlossEquations, stage.DiagramFlossEquation_stagedOrder, stage.DiagramFlossEquation_orderStaged, &stage.DiagramFlossEquationOrder, "floss", "DiagramFlossEquation", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Efforts, stage.Effort_stagedOrder, stage.Effort_orderStaged, &stage.EffortOrder, "floss", "Effort", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "floss", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, "floss", "Note", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteComplexityShapes, stage.NoteComplexityShape_stagedOrder, stage.NoteComplexityShape_orderStaged, &stage.NoteComplexityShapeOrder, "floss", "NoteComplexityShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteEffortShapes, stage.NoteEffortShape_stagedOrder, stage.NoteEffortShape_orderStaged, &stage.NoteEffortShapeOrder, "floss", "NoteEffortShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NotePerformanceShapes, stage.NotePerformanceShape_stagedOrder, stage.NotePerformanceShape_orderStaged, &stage.NotePerformanceShapeOrder, "floss", "NotePerformanceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, "floss", "NoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Performances, stage.Performance_stagedOrder, stage.Performance_orderStaged, &stage.PerformanceOrder, "floss", "Performance", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, "floss", "System", keepExportIdents)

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
	stage.CompareAnalysisOrder = __gong__recomputeOrder(stage, stage.CompareAnalysis_stagedOrder)

	stage.ComplexityOrder = __gong__recomputeOrder(stage, stage.Complexity_stagedOrder)

	stage.DiagramFlossEquationOrder = __gong__recomputeOrder(stage, stage.DiagramFlossEquation_stagedOrder)

	stage.EffortOrder = __gong__recomputeOrder(stage, stage.Effort_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.NoteOrder = __gong__recomputeOrder(stage, stage.Note_stagedOrder)

	stage.NoteComplexityShapeOrder = __gong__recomputeOrder(stage, stage.NoteComplexityShape_stagedOrder)

	stage.NoteEffortShapeOrder = __gong__recomputeOrder(stage, stage.NoteEffortShape_stagedOrder)

	stage.NotePerformanceShapeOrder = __gong__recomputeOrder(stage, stage.NotePerformanceShape_stagedOrder)

	stage.NoteShapeOrder = __gong__recomputeOrder(stage, stage.NoteShape_stagedOrder)

	stage.PerformanceOrder = __gong__recomputeOrder(stage, stage.Performance_stagedOrder)

	stage.SystemOrder = __gong__recomputeOrder(stage, stage.System_stagedOrder)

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
func (*CompareAnalysis) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CompareAnalysiss, stage.CompareAnalysis_stagedOrder)
}

func (*CompareAnalysis) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CompareAnalysis_orderStaged[order]
}

func (*CompareAnalysis) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CompareAnalysiss_mapString
}

func (*CompareAnalysis) GongGetInstancesSet(stage *Stage) any {
	return &stage.CompareAnalysiss
}

func (*CompareAnalysis) GongNewInstance() any {
	return new(CompareAnalysis)
}

func (*Complexity) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Complexitys, stage.Complexity_stagedOrder)
}

func (*Complexity) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Complexity_orderStaged[order]
}

func (*Complexity) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Complexitys_mapString
}

func (*Complexity) GongGetInstancesSet(stage *Stage) any {
	return &stage.Complexitys
}

func (*Complexity) GongNewInstance() any {
	return new(Complexity)
}

func (*DiagramFlossEquation) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramFlossEquations, stage.DiagramFlossEquation_stagedOrder)
}

func (*DiagramFlossEquation) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramFlossEquation_orderStaged[order]
}

func (*DiagramFlossEquation) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramFlossEquations_mapString
}

func (*DiagramFlossEquation) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramFlossEquations
}

func (*DiagramFlossEquation) GongNewInstance() any {
	return new(DiagramFlossEquation)
}

func (*Effort) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Efforts, stage.Effort_stagedOrder)
}

func (*Effort) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Effort_orderStaged[order]
}

func (*Effort) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Efforts_mapString
}

func (*Effort) GongGetInstancesSet(stage *Stage) any {
	return &stage.Efforts
}

func (*Effort) GongNewInstance() any {
	return new(Effort)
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

func (*Note) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Notes, stage.Note_stagedOrder)
}

func (*Note) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Note_orderStaged[order]
}

func (*Note) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Notes_mapString
}

func (*Note) GongGetInstancesSet(stage *Stage) any {
	return &stage.Notes
}

func (*Note) GongNewInstance() any {
	return new(Note)
}

func (*NoteComplexityShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteComplexityShapes, stage.NoteComplexityShape_stagedOrder)
}

func (*NoteComplexityShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteComplexityShape_orderStaged[order]
}

func (*NoteComplexityShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteComplexityShapes_mapString
}

func (*NoteComplexityShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteComplexityShapes
}

func (*NoteComplexityShape) GongNewInstance() any {
	return new(NoteComplexityShape)
}

func (*NoteEffortShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteEffortShapes, stage.NoteEffortShape_stagedOrder)
}

func (*NoteEffortShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteEffortShape_orderStaged[order]
}

func (*NoteEffortShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteEffortShapes_mapString
}

func (*NoteEffortShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteEffortShapes
}

func (*NoteEffortShape) GongNewInstance() any {
	return new(NoteEffortShape)
}

func (*NotePerformanceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NotePerformanceShapes, stage.NotePerformanceShape_stagedOrder)
}

func (*NotePerformanceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NotePerformanceShape_orderStaged[order]
}

func (*NotePerformanceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NotePerformanceShapes_mapString
}

func (*NotePerformanceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NotePerformanceShapes
}

func (*NotePerformanceShape) GongNewInstance() any {
	return new(NotePerformanceShape)
}

func (*NoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteShapes, stage.NoteShape_stagedOrder)
}

func (*NoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteShape_orderStaged[order]
}

func (*NoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteShapes_mapString
}

func (*NoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteShapes
}

func (*NoteShape) GongNewInstance() any {
	return new(NoteShape)
}

func (*Performance) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Performances, stage.Performance_stagedOrder)
}

func (*Performance) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Performance_orderStaged[order]
}

func (*Performance) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Performances_mapString
}

func (*Performance) GongGetInstancesSet(stage *Stage) any {
	return &stage.Performances
}

func (*Performance) GongNewInstance() any {
	return new(Performance)
}

func (*System) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Systems, stage.System_stagedOrder)
}

func (*System) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.System_orderStaged[order]
}

func (*System) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Systems_mapString
}

func (*System) GongGetInstancesSet(stage *Stage) any {
	return &stage.Systems
}

func (*System) GongNewInstance() any {
	return new(System)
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
	return "github.com/fullstack-lang/gong/dsm/floss/go/models"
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
		CompareAnalysiss:           make(map[*CompareAnalysis]struct{}),
		CompareAnalysiss_mapString: make(map[string]*CompareAnalysis),

		Complexitys:           make(map[*Complexity]struct{}),
		Complexitys_mapString: make(map[string]*Complexity),

		DiagramFlossEquations:           make(map[*DiagramFlossEquation]struct{}),
		DiagramFlossEquations_mapString: make(map[string]*DiagramFlossEquation),

		Efforts:           make(map[*Effort]struct{}),
		Efforts_mapString: make(map[string]*Effort),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		Notes:           make(map[*Note]struct{}),
		Notes_mapString: make(map[string]*Note),

		NoteComplexityShapes:           make(map[*NoteComplexityShape]struct{}),
		NoteComplexityShapes_mapString: make(map[string]*NoteComplexityShape),

		NoteEffortShapes:           make(map[*NoteEffortShape]struct{}),
		NoteEffortShapes_mapString: make(map[string]*NoteEffortShape),

		NotePerformanceShapes:           make(map[*NotePerformanceShape]struct{}),
		NotePerformanceShapes_mapString: make(map[string]*NotePerformanceShape),

		NoteShapes:           make(map[*NoteShape]struct{}),
		NoteShapes_mapString: make(map[string]*NoteShape),

		Performances:           make(map[*Performance]struct{}),
		Performances_mapString: make(map[string]*Performance),

		Systems:           make(map[*System]struct{}),
		Systems_mapString: make(map[string]*System),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		CompareAnalysis_stagedOrder: make(map[*CompareAnalysis]uint),
		CompareAnalysis_orderStaged: make(map[uint]*CompareAnalysis),
		CompareAnalysiss_reference:  make(map[*CompareAnalysis]*CompareAnalysis),

		Complexity_stagedOrder: make(map[*Complexity]uint),
		Complexity_orderStaged: make(map[uint]*Complexity),
		Complexitys_reference:  make(map[*Complexity]*Complexity),

		DiagramFlossEquation_stagedOrder: make(map[*DiagramFlossEquation]uint),
		DiagramFlossEquation_orderStaged: make(map[uint]*DiagramFlossEquation),
		DiagramFlossEquations_reference:  make(map[*DiagramFlossEquation]*DiagramFlossEquation),

		Effort_stagedOrder: make(map[*Effort]uint),
		Effort_orderStaged: make(map[uint]*Effort),
		Efforts_reference:  make(map[*Effort]*Effort),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		Note_stagedOrder: make(map[*Note]uint),
		Note_orderStaged: make(map[uint]*Note),
		Notes_reference:  make(map[*Note]*Note),

		NoteComplexityShape_stagedOrder: make(map[*NoteComplexityShape]uint),
		NoteComplexityShape_orderStaged: make(map[uint]*NoteComplexityShape),
		NoteComplexityShapes_reference:  make(map[*NoteComplexityShape]*NoteComplexityShape),

		NoteEffortShape_stagedOrder: make(map[*NoteEffortShape]uint),
		NoteEffortShape_orderStaged: make(map[uint]*NoteEffortShape),
		NoteEffortShapes_reference:  make(map[*NoteEffortShape]*NoteEffortShape),

		NotePerformanceShape_stagedOrder: make(map[*NotePerformanceShape]uint),
		NotePerformanceShape_orderStaged: make(map[uint]*NotePerformanceShape),
		NotePerformanceShapes_reference:  make(map[*NotePerformanceShape]*NotePerformanceShape),

		NoteShape_stagedOrder: make(map[*NoteShape]uint),
		NoteShape_orderStaged: make(map[uint]*NoteShape),
		NoteShapes_reference:  make(map[*NoteShape]*NoteShape),

		Performance_stagedOrder: make(map[*Performance]uint),
		Performance_orderStaged: make(map[uint]*Performance),
		Performances_reference:  make(map[*Performance]*Performance),

		System_stagedOrder: make(map[*System]uint),
		System_orderStaged: make(map[uint]*System),
		Systems_reference:  make(map[*System]*System),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"CompareAnalysis": &CompareAnalysisUnmarshaller{},

			"Complexity": &ComplexityUnmarshaller{},

			"DiagramFlossEquation": &DiagramFlossEquationUnmarshaller{},

			"Effort": &EffortUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"Note": &NoteUnmarshaller{},

			"NoteComplexityShape": &NoteComplexityShapeUnmarshaller{},

			"NoteEffortShape": &NoteEffortShapeUnmarshaller{},

			"NotePerformanceShape": &NotePerformanceShapeUnmarshaller{},

			"NoteShape": &NoteShapeUnmarshaller{},

			"Performance": &PerformanceUnmarshaller{},

			"System": &SystemUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["CompareAnalysis"] = len(stage.CompareAnalysiss)
	stage.Map_GongStructName_InstancesNb["Complexity"] = len(stage.Complexitys)
	stage.Map_GongStructName_InstancesNb["DiagramFlossEquation"] = len(stage.DiagramFlossEquations)
	stage.Map_GongStructName_InstancesNb["Effort"] = len(stage.Efforts)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["Note"] = len(stage.Notes)
	stage.Map_GongStructName_InstancesNb["NoteComplexityShape"] = len(stage.NoteComplexityShapes)
	stage.Map_GongStructName_InstancesNb["NoteEffortShape"] = len(stage.NoteEffortShapes)
	stage.Map_GongStructName_InstancesNb["NotePerformanceShape"] = len(stage.NotePerformanceShapes)
	stage.Map_GongStructName_InstancesNb["NoteShape"] = len(stage.NoteShapes)
	stage.Map_GongStructName_InstancesNb["Performance"] = len(stage.Performances)
	stage.Map_GongStructName_InstancesNb["System"] = len(stage.Systems)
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
// Stage puts compareanalysis to the model stage
func (compareanalysis *CompareAnalysis) Stage(stage *Stage) *CompareAnalysis {
	__gong__stage(stage.CompareAnalysiss, stage.CompareAnalysis_stagedOrder, stage.CompareAnalysis_orderStaged, &stage.CompareAnalysisOrder, stage.CompareAnalysiss_mapString, compareanalysis, compareanalysis.Name)
	return compareanalysis
}

// StagePreserveOrder puts compareanalysis to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CompareAnalysisOrder
// - update stage.CompareAnalysisOrder accordingly
func (compareanalysis *CompareAnalysis) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CompareAnalysiss, stage.CompareAnalysis_stagedOrder, stage.CompareAnalysis_orderStaged, &stage.CompareAnalysisOrder, stage.CompareAnalysiss_mapString, compareanalysis, order, compareanalysis.Name)
}

// Unstage removes compareanalysis off the model stage
func (compareanalysis *CompareAnalysis) Unstage(stage *Stage) *CompareAnalysis {
	__gong__unstage(stage.CompareAnalysiss, stage.CompareAnalysiss_mapString, compareanalysis, compareanalysis.Name)
	return compareanalysis
}

// UnstageVoid removes compareanalysis off the model stage
func (compareanalysis *CompareAnalysis) UnstageVoid(stage *Stage) {
	compareanalysis.Unstage(stage)
}

func (compareanalysis *CompareAnalysis) StageVoid(stage *Stage) {
	compareanalysis.Stage(stage)
}

// for satisfaction of GongStruct interface
func (compareanalysis *CompareAnalysis) GetName() (res string) {
	if compareanalysis == nil {
		return ""
	}
	return compareanalysis.Name
}

// for satisfaction of GongStruct interface
func (compareanalysis *CompareAnalysis) SetName(name string) {
	compareanalysis.Name = name
}

// Stage puts complexity to the model stage
func (complexity *Complexity) Stage(stage *Stage) *Complexity {
	__gong__stage(stage.Complexitys, stage.Complexity_stagedOrder, stage.Complexity_orderStaged, &stage.ComplexityOrder, stage.Complexitys_mapString, complexity, complexity.Name)
	return complexity
}

// StagePreserveOrder puts complexity to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ComplexityOrder
// - update stage.ComplexityOrder accordingly
func (complexity *Complexity) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Complexitys, stage.Complexity_stagedOrder, stage.Complexity_orderStaged, &stage.ComplexityOrder, stage.Complexitys_mapString, complexity, order, complexity.Name)
}

// Unstage removes complexity off the model stage
func (complexity *Complexity) Unstage(stage *Stage) *Complexity {
	__gong__unstage(stage.Complexitys, stage.Complexitys_mapString, complexity, complexity.Name)
	return complexity
}

// UnstageVoid removes complexity off the model stage
func (complexity *Complexity) UnstageVoid(stage *Stage) {
	complexity.Unstage(stage)
}

func (complexity *Complexity) StageVoid(stage *Stage) {
	complexity.Stage(stage)
}

// for satisfaction of GongStruct interface
func (complexity *Complexity) GetName() (res string) {
	if complexity == nil {
		return ""
	}
	return complexity.Name
}

// for satisfaction of GongStruct interface
func (complexity *Complexity) SetName(name string) {
	complexity.Name = name
}

// Stage puts diagramflossequation to the model stage
func (diagramflossequation *DiagramFlossEquation) Stage(stage *Stage) *DiagramFlossEquation {
	__gong__stage(stage.DiagramFlossEquations, stage.DiagramFlossEquation_stagedOrder, stage.DiagramFlossEquation_orderStaged, &stage.DiagramFlossEquationOrder, stage.DiagramFlossEquations_mapString, diagramflossequation, diagramflossequation.Name)
	return diagramflossequation
}

// StagePreserveOrder puts diagramflossequation to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramFlossEquationOrder
// - update stage.DiagramFlossEquationOrder accordingly
func (diagramflossequation *DiagramFlossEquation) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramFlossEquations, stage.DiagramFlossEquation_stagedOrder, stage.DiagramFlossEquation_orderStaged, &stage.DiagramFlossEquationOrder, stage.DiagramFlossEquations_mapString, diagramflossequation, order, diagramflossequation.Name)
}

// Unstage removes diagramflossequation off the model stage
func (diagramflossequation *DiagramFlossEquation) Unstage(stage *Stage) *DiagramFlossEquation {
	__gong__unstage(stage.DiagramFlossEquations, stage.DiagramFlossEquations_mapString, diagramflossequation, diagramflossequation.Name)
	return diagramflossequation
}

// UnstageVoid removes diagramflossequation off the model stage
func (diagramflossequation *DiagramFlossEquation) UnstageVoid(stage *Stage) {
	diagramflossequation.Unstage(stage)
}

func (diagramflossequation *DiagramFlossEquation) StageVoid(stage *Stage) {
	diagramflossequation.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramflossequation *DiagramFlossEquation) GetName() (res string) {
	if diagramflossequation == nil {
		return ""
	}
	return diagramflossequation.Name
}

// for satisfaction of GongStruct interface
func (diagramflossequation *DiagramFlossEquation) SetName(name string) {
	diagramflossequation.Name = name
}

// Stage puts effort to the model stage
func (effort *Effort) Stage(stage *Stage) *Effort {
	__gong__stage(stage.Efforts, stage.Effort_stagedOrder, stage.Effort_orderStaged, &stage.EffortOrder, stage.Efforts_mapString, effort, effort.Name)
	return effort
}

// StagePreserveOrder puts effort to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.EffortOrder
// - update stage.EffortOrder accordingly
func (effort *Effort) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Efforts, stage.Effort_stagedOrder, stage.Effort_orderStaged, &stage.EffortOrder, stage.Efforts_mapString, effort, order, effort.Name)
}

// Unstage removes effort off the model stage
func (effort *Effort) Unstage(stage *Stage) *Effort {
	__gong__unstage(stage.Efforts, stage.Efforts_mapString, effort, effort.Name)
	return effort
}

// UnstageVoid removes effort off the model stage
func (effort *Effort) UnstageVoid(stage *Stage) {
	effort.Unstage(stage)
}

func (effort *Effort) StageVoid(stage *Stage) {
	effort.Stage(stage)
}

// for satisfaction of GongStruct interface
func (effort *Effort) GetName() (res string) {
	if effort == nil {
		return ""
	}
	return effort.Name
}

// for satisfaction of GongStruct interface
func (effort *Effort) SetName(name string) {
	effort.Name = name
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

// Stage puts note to the model stage
func (note *Note) Stage(stage *Stage) *Note {
	__gong__stage(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, note.Name)
	return note
}

// StagePreserveOrder puts note to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteOrder
// - update stage.NoteOrder accordingly
func (note *Note) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, order, note.Name)
}

// Unstage removes note off the model stage
func (note *Note) Unstage(stage *Stage) *Note {
	__gong__unstage(stage.Notes, stage.Notes_mapString, note, note.Name)
	return note
}

// UnstageVoid removes note off the model stage
func (note *Note) UnstageVoid(stage *Stage) {
	note.Unstage(stage)
}

func (note *Note) StageVoid(stage *Stage) {
	note.Stage(stage)
}

// for satisfaction of GongStruct interface
func (note *Note) GetName() (res string) {
	if note == nil {
		return ""
	}
	return note.Name
}

// for satisfaction of GongStruct interface
func (note *Note) SetName(name string) {
	note.Name = name
}

// Stage puts notecomplexityshape to the model stage
func (notecomplexityshape *NoteComplexityShape) Stage(stage *Stage) *NoteComplexityShape {
	__gong__stage(stage.NoteComplexityShapes, stage.NoteComplexityShape_stagedOrder, stage.NoteComplexityShape_orderStaged, &stage.NoteComplexityShapeOrder, stage.NoteComplexityShapes_mapString, notecomplexityshape, notecomplexityshape.Name)
	return notecomplexityshape
}

// StagePreserveOrder puts notecomplexityshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteComplexityShapeOrder
// - update stage.NoteComplexityShapeOrder accordingly
func (notecomplexityshape *NoteComplexityShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteComplexityShapes, stage.NoteComplexityShape_stagedOrder, stage.NoteComplexityShape_orderStaged, &stage.NoteComplexityShapeOrder, stage.NoteComplexityShapes_mapString, notecomplexityshape, order, notecomplexityshape.Name)
}

// Unstage removes notecomplexityshape off the model stage
func (notecomplexityshape *NoteComplexityShape) Unstage(stage *Stage) *NoteComplexityShape {
	__gong__unstage(stage.NoteComplexityShapes, stage.NoteComplexityShapes_mapString, notecomplexityshape, notecomplexityshape.Name)
	return notecomplexityshape
}

// UnstageVoid removes notecomplexityshape off the model stage
func (notecomplexityshape *NoteComplexityShape) UnstageVoid(stage *Stage) {
	notecomplexityshape.Unstage(stage)
}

func (notecomplexityshape *NoteComplexityShape) StageVoid(stage *Stage) {
	notecomplexityshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notecomplexityshape *NoteComplexityShape) GetName() (res string) {
	if notecomplexityshape == nil {
		return ""
	}
	return notecomplexityshape.Name
}

// for satisfaction of GongStruct interface
func (notecomplexityshape *NoteComplexityShape) SetName(name string) {
	notecomplexityshape.Name = name
}

// Stage puts noteeffortshape to the model stage
func (noteeffortshape *NoteEffortShape) Stage(stage *Stage) *NoteEffortShape {
	__gong__stage(stage.NoteEffortShapes, stage.NoteEffortShape_stagedOrder, stage.NoteEffortShape_orderStaged, &stage.NoteEffortShapeOrder, stage.NoteEffortShapes_mapString, noteeffortshape, noteeffortshape.Name)
	return noteeffortshape
}

// StagePreserveOrder puts noteeffortshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteEffortShapeOrder
// - update stage.NoteEffortShapeOrder accordingly
func (noteeffortshape *NoteEffortShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteEffortShapes, stage.NoteEffortShape_stagedOrder, stage.NoteEffortShape_orderStaged, &stage.NoteEffortShapeOrder, stage.NoteEffortShapes_mapString, noteeffortshape, order, noteeffortshape.Name)
}

// Unstage removes noteeffortshape off the model stage
func (noteeffortshape *NoteEffortShape) Unstage(stage *Stage) *NoteEffortShape {
	__gong__unstage(stage.NoteEffortShapes, stage.NoteEffortShapes_mapString, noteeffortshape, noteeffortshape.Name)
	return noteeffortshape
}

// UnstageVoid removes noteeffortshape off the model stage
func (noteeffortshape *NoteEffortShape) UnstageVoid(stage *Stage) {
	noteeffortshape.Unstage(stage)
}

func (noteeffortshape *NoteEffortShape) StageVoid(stage *Stage) {
	noteeffortshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteeffortshape *NoteEffortShape) GetName() (res string) {
	if noteeffortshape == nil {
		return ""
	}
	return noteeffortshape.Name
}

// for satisfaction of GongStruct interface
func (noteeffortshape *NoteEffortShape) SetName(name string) {
	noteeffortshape.Name = name
}

// Stage puts noteperformanceshape to the model stage
func (noteperformanceshape *NotePerformanceShape) Stage(stage *Stage) *NotePerformanceShape {
	__gong__stage(stage.NotePerformanceShapes, stage.NotePerformanceShape_stagedOrder, stage.NotePerformanceShape_orderStaged, &stage.NotePerformanceShapeOrder, stage.NotePerformanceShapes_mapString, noteperformanceshape, noteperformanceshape.Name)
	return noteperformanceshape
}

// StagePreserveOrder puts noteperformanceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NotePerformanceShapeOrder
// - update stage.NotePerformanceShapeOrder accordingly
func (noteperformanceshape *NotePerformanceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NotePerformanceShapes, stage.NotePerformanceShape_stagedOrder, stage.NotePerformanceShape_orderStaged, &stage.NotePerformanceShapeOrder, stage.NotePerformanceShapes_mapString, noteperformanceshape, order, noteperformanceshape.Name)
}

// Unstage removes noteperformanceshape off the model stage
func (noteperformanceshape *NotePerformanceShape) Unstage(stage *Stage) *NotePerformanceShape {
	__gong__unstage(stage.NotePerformanceShapes, stage.NotePerformanceShapes_mapString, noteperformanceshape, noteperformanceshape.Name)
	return noteperformanceshape
}

// UnstageVoid removes noteperformanceshape off the model stage
func (noteperformanceshape *NotePerformanceShape) UnstageVoid(stage *Stage) {
	noteperformanceshape.Unstage(stage)
}

func (noteperformanceshape *NotePerformanceShape) StageVoid(stage *Stage) {
	noteperformanceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteperformanceshape *NotePerformanceShape) GetName() (res string) {
	if noteperformanceshape == nil {
		return ""
	}
	return noteperformanceshape.Name
}

// for satisfaction of GongStruct interface
func (noteperformanceshape *NotePerformanceShape) SetName(name string) {
	noteperformanceshape.Name = name
}

// Stage puts noteshape to the model stage
func (noteshape *NoteShape) Stage(stage *Stage) *NoteShape {
	__gong__stage(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// StagePreserveOrder puts noteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteShapeOrder
// - update stage.NoteShapeOrder accordingly
func (noteshape *NoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, order, noteshape.Name)
}

// Unstage removes noteshape off the model stage
func (noteshape *NoteShape) Unstage(stage *Stage) *NoteShape {
	__gong__unstage(stage.NoteShapes, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// UnstageVoid removes noteshape off the model stage
func (noteshape *NoteShape) UnstageVoid(stage *Stage) {
	noteshape.Unstage(stage)
}

func (noteshape *NoteShape) StageVoid(stage *Stage) {
	noteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) GetName() (res string) {
	if noteshape == nil {
		return ""
	}
	return noteshape.Name
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) SetName(name string) {
	noteshape.Name = name
}

// Stage puts performance to the model stage
func (performance *Performance) Stage(stage *Stage) *Performance {
	__gong__stage(stage.Performances, stage.Performance_stagedOrder, stage.Performance_orderStaged, &stage.PerformanceOrder, stage.Performances_mapString, performance, performance.Name)
	return performance
}

// StagePreserveOrder puts performance to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PerformanceOrder
// - update stage.PerformanceOrder accordingly
func (performance *Performance) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Performances, stage.Performance_stagedOrder, stage.Performance_orderStaged, &stage.PerformanceOrder, stage.Performances_mapString, performance, order, performance.Name)
}

// Unstage removes performance off the model stage
func (performance *Performance) Unstage(stage *Stage) *Performance {
	__gong__unstage(stage.Performances, stage.Performances_mapString, performance, performance.Name)
	return performance
}

// UnstageVoid removes performance off the model stage
func (performance *Performance) UnstageVoid(stage *Stage) {
	performance.Unstage(stage)
}

func (performance *Performance) StageVoid(stage *Stage) {
	performance.Stage(stage)
}

// for satisfaction of GongStruct interface
func (performance *Performance) GetName() (res string) {
	if performance == nil {
		return ""
	}
	return performance.Name
}

// for satisfaction of GongStruct interface
func (performance *Performance) SetName(name string) {
	performance.Name = name
}

// Stage puts system to the model stage
func (system *System) Stage(stage *Stage) *System {
	__gong__stage(stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, stage.Systems_mapString, system, system.Name)
	return system
}

// StagePreserveOrder puts system to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SystemOrder
// - update stage.SystemOrder accordingly
func (system *System) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, stage.Systems_mapString, system, order, system.Name)
}

// Unstage removes system off the model stage
func (system *System) Unstage(stage *Stage) *System {
	__gong__unstage(stage.Systems, stage.Systems_mapString, system, system.Name)
	return system
}

// UnstageVoid removes system off the model stage
func (system *System) UnstageVoid(stage *Stage) {
	system.Unstage(stage)
}

func (system *System) StageVoid(stage *Stage) {
	system.Stage(stage)
}

// for satisfaction of GongStruct interface
func (system *System) GetName() (res string) {
	if system == nil {
		return ""
	}
	return system.Name
}

// for satisfaction of GongStruct interface
func (system *System) SetName(name string) {
	system.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.CompareAnalysiss, &stage.CompareAnalysiss_mapString, &stage.CompareAnalysis_stagedOrder, &stage.CompareAnalysisOrder)

	__gong__resetStageType(&stage.Complexitys, &stage.Complexitys_mapString, &stage.Complexity_stagedOrder, &stage.ComplexityOrder)

	__gong__resetStageType(&stage.DiagramFlossEquations, &stage.DiagramFlossEquations_mapString, &stage.DiagramFlossEquation_stagedOrder, &stage.DiagramFlossEquationOrder)

	__gong__resetStageType(&stage.Efforts, &stage.Efforts_mapString, &stage.Effort_stagedOrder, &stage.EffortOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.Notes, &stage.Notes_mapString, &stage.Note_stagedOrder, &stage.NoteOrder)

	__gong__resetStageType(&stage.NoteComplexityShapes, &stage.NoteComplexityShapes_mapString, &stage.NoteComplexityShape_stagedOrder, &stage.NoteComplexityShapeOrder)

	__gong__resetStageType(&stage.NoteEffortShapes, &stage.NoteEffortShapes_mapString, &stage.NoteEffortShape_stagedOrder, &stage.NoteEffortShapeOrder)

	__gong__resetStageType(&stage.NotePerformanceShapes, &stage.NotePerformanceShapes_mapString, &stage.NotePerformanceShape_stagedOrder, &stage.NotePerformanceShapeOrder)

	__gong__resetStageType(&stage.NoteShapes, &stage.NoteShapes_mapString, &stage.NoteShape_stagedOrder, &stage.NoteShapeOrder)

	__gong__resetStageType(&stage.Performances, &stage.Performances_mapString, &stage.Performance_stagedOrder, &stage.PerformanceOrder)

	__gong__resetStageType(&stage.Systems, &stage.Systems_mapString, &stage.System_stagedOrder, &stage.SystemOrder)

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
	case *CompareAnalysis:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Complexity:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramFlossEquation:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Effort:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Note:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteComplexityShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteEffortShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NotePerformanceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Performance:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *System:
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
func (CompareAnalysis) GongGetAssociationName() any {
	return &CompareAnalysis{
			FromSystem: &System{Name: "FromSystem"},
			ToSystem: &System{Name: "ToSystem"},
			DiagramFlossEquations: []*DiagramFlossEquation{{Name: "DiagramFlossEquations"}},
			DiagramFlossEquationsWhoseNodeIsExpanded: []*DiagramFlossEquation{{Name: "DiagramFlossEquationsWhoseNodeIsExpanded"}},
	}
}

func (Complexity) GongGetAssociationName() any {
	return &Complexity{
	}
}

func (DiagramFlossEquation) GongGetAssociationName() any {
	return &DiagramFlossEquation{
			Note_Shapes: []*NoteShape{{Name: "Note_Shapes"}},
			NoteComplexityShapes: []*NoteComplexityShape{{Name: "NoteComplexityShapes"}},
			NotePerformanceShapes: []*NotePerformanceShape{{Name: "NotePerformanceShapes"}},
			NoteEffortShapes: []*NoteEffortShape{{Name: "NoteEffortShapes"}},
			NotesWhoseNodeIsExpanded: []*Note{{Name: "NotesWhoseNodeIsExpanded"}},
			ComplexitysWhoseNodeIsExpanded: []*Complexity{{Name: "ComplexitysWhoseNodeIsExpanded"}},
			PerformancesWhoseNodeIsExpanded: []*Performance{{Name: "PerformancesWhoseNodeIsExpanded"}},
			EffortsWhoseNodeIsExpanded: []*Effort{{Name: "EffortsWhoseNodeIsExpanded"}},
	}
}

func (Effort) GongGetAssociationName() any {
	return &Effort{
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			RootSystems: []*System{{Name: "RootSystems"}},
			RootComplexitys: []*Complexity{{Name: "RootComplexitys"}},
			RootPerformances: []*Performance{{Name: "RootPerformances"}},
			RootEfforts: []*Effort{{Name: "RootEfforts"}},
			RootCompareAnalysis: []*CompareAnalysis{{Name: "RootCompareAnalysis"}},
			RootNotes: []*Note{{Name: "RootNotes"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			SystemsWhoseNodeIsExpanded: []*System{{Name: "SystemsWhoseNodeIsExpanded"}},
			ComplexitysWhoseNodeIsExpanded: []*Complexity{{Name: "ComplexitysWhoseNodeIsExpanded"}},
			PerformancesWhoseNodeIsExpanded: []*Performance{{Name: "PerformancesWhoseNodeIsExpanded"}},
			EffortsWhoseNodeIsExpanded: []*Effort{{Name: "EffortsWhoseNodeIsExpanded"}},
			CompareAnalysisWhoseNodeIsExpanded: []*CompareAnalysis{{Name: "CompareAnalysisWhoseNodeIsExpanded"}},
			NotesWhoseNodeIsExpanded: []*Note{{Name: "NotesWhoseNodeIsExpanded"}},
	}
}

func (Note) GongGetAssociationName() any {
	return &Note{
			Complexities: []*Complexity{{Name: "Complexities"}},
			Performances: []*Performance{{Name: "Performances"}},
			Efforts: []*Effort{{Name: "Efforts"}},
	}
}

func (NoteComplexityShape) GongGetAssociationName() any {
	return &NoteComplexityShape{
			Note: &Note{Name: "Note"},
			Complexity: &Complexity{Name: "Complexity"},
	}
}

func (NoteEffortShape) GongGetAssociationName() any {
	return &NoteEffortShape{
			Note: &Note{Name: "Note"},
			Effort: &Effort{Name: "Effort"},
	}
}

func (NotePerformanceShape) GongGetAssociationName() any {
	return &NotePerformanceShape{
			Note: &Note{Name: "Note"},
			Performance: &Performance{Name: "Performance"},
	}
}

func (NoteShape) GongGetAssociationName() any {
	return &NoteShape{
			Note: &Note{Name: "Note"},
	}
}

func (Performance) GongGetAssociationName() any {
	return &Performance{
	}
}

func (System) GongGetAssociationName() any {
	return &System{
			Complexities: []*Complexity{{Name: "Complexities"}},
			Performances: []*Performance{{Name: "Performances"}},
			Efforts: []*Effort{{Name: "Efforts"}},
			SubSystems: []*System{{Name: "SubSystems"}},
			DiagramFlossEquations: []*DiagramFlossEquation{{Name: "DiagramFlossEquations"}},
			DiagramFlossEquationsWhoseNodeIsExpanded: []*DiagramFlossEquation{{Name: "DiagramFlossEquationsWhoseNodeIsExpanded"}},
			ComplexitysWhoseNodeIsExpanded: []*Complexity{{Name: "ComplexitysWhoseNodeIsExpanded"}},
			PerformancesWhoseNodeIsExpanded: []*Performance{{Name: "PerformancesWhoseNodeIsExpanded"}},
			EffortsWhoseNodeIsExpanded: []*Effort{{Name: "EffortsWhoseNodeIsExpanded"}},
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
	// reverse maps of direct associations of CompareAnalysis
	case CompareAnalysis:
		switch fieldname {
		// insertion point for per direct association field
		case "FromSystem":
			res := make(map[*System][]*CompareAnalysis)
			for compareanalysis := range stage.CompareAnalysiss {
				if compareanalysis.FromSystem != nil {
					system_ := compareanalysis.FromSystem
					var compareanalysiss []*CompareAnalysis
					_, ok := res[system_]
					if ok {
						compareanalysiss = res[system_]
					} else {
						compareanalysiss = make([]*CompareAnalysis, 0)
					}
					compareanalysiss = append(compareanalysiss, compareanalysis)
					res[system_] = compareanalysiss
				}
			}
			return any(res).(map[*End][]*Start)
		case "ToSystem":
			res := make(map[*System][]*CompareAnalysis)
			for compareanalysis := range stage.CompareAnalysiss {
				if compareanalysis.ToSystem != nil {
					system_ := compareanalysis.ToSystem
					var compareanalysiss []*CompareAnalysis
					_, ok := res[system_]
					if ok {
						compareanalysiss = res[system_]
					} else {
						compareanalysiss = make([]*CompareAnalysis, 0)
					}
					compareanalysiss = append(compareanalysiss, compareanalysis)
					res[system_] = compareanalysiss
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Complexity
	case Complexity:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramFlossEquation
	case DiagramFlossEquation:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Effort
	case Effort:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteComplexityShape
	case NoteComplexityShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteComplexityShape)
			for notecomplexityshape := range stage.NoteComplexityShapes {
				if notecomplexityshape.Note != nil {
					note_ := notecomplexityshape.Note
					var notecomplexityshapes []*NoteComplexityShape
					_, ok := res[note_]
					if ok {
						notecomplexityshapes = res[note_]
					} else {
						notecomplexityshapes = make([]*NoteComplexityShape, 0)
					}
					notecomplexityshapes = append(notecomplexityshapes, notecomplexityshape)
					res[note_] = notecomplexityshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Complexity":
			res := make(map[*Complexity][]*NoteComplexityShape)
			for notecomplexityshape := range stage.NoteComplexityShapes {
				if notecomplexityshape.Complexity != nil {
					complexity_ := notecomplexityshape.Complexity
					var notecomplexityshapes []*NoteComplexityShape
					_, ok := res[complexity_]
					if ok {
						notecomplexityshapes = res[complexity_]
					} else {
						notecomplexityshapes = make([]*NoteComplexityShape, 0)
					}
					notecomplexityshapes = append(notecomplexityshapes, notecomplexityshape)
					res[complexity_] = notecomplexityshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteEffortShape
	case NoteEffortShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteEffortShape)
			for noteeffortshape := range stage.NoteEffortShapes {
				if noteeffortshape.Note != nil {
					note_ := noteeffortshape.Note
					var noteeffortshapes []*NoteEffortShape
					_, ok := res[note_]
					if ok {
						noteeffortshapes = res[note_]
					} else {
						noteeffortshapes = make([]*NoteEffortShape, 0)
					}
					noteeffortshapes = append(noteeffortshapes, noteeffortshape)
					res[note_] = noteeffortshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Effort":
			res := make(map[*Effort][]*NoteEffortShape)
			for noteeffortshape := range stage.NoteEffortShapes {
				if noteeffortshape.Effort != nil {
					effort_ := noteeffortshape.Effort
					var noteeffortshapes []*NoteEffortShape
					_, ok := res[effort_]
					if ok {
						noteeffortshapes = res[effort_]
					} else {
						noteeffortshapes = make([]*NoteEffortShape, 0)
					}
					noteeffortshapes = append(noteeffortshapes, noteeffortshape)
					res[effort_] = noteeffortshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NotePerformanceShape
	case NotePerformanceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NotePerformanceShape)
			for noteperformanceshape := range stage.NotePerformanceShapes {
				if noteperformanceshape.Note != nil {
					note_ := noteperformanceshape.Note
					var noteperformanceshapes []*NotePerformanceShape
					_, ok := res[note_]
					if ok {
						noteperformanceshapes = res[note_]
					} else {
						noteperformanceshapes = make([]*NotePerformanceShape, 0)
					}
					noteperformanceshapes = append(noteperformanceshapes, noteperformanceshape)
					res[note_] = noteperformanceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Performance":
			res := make(map[*Performance][]*NotePerformanceShape)
			for noteperformanceshape := range stage.NotePerformanceShapes {
				if noteperformanceshape.Performance != nil {
					performance_ := noteperformanceshape.Performance
					var noteperformanceshapes []*NotePerformanceShape
					_, ok := res[performance_]
					if ok {
						noteperformanceshapes = res[performance_]
					} else {
						noteperformanceshapes = make([]*NotePerformanceShape, 0)
					}
					noteperformanceshapes = append(noteperformanceshapes, noteperformanceshape)
					res[performance_] = noteperformanceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteShape)
			for noteshape := range stage.NoteShapes {
				if noteshape.Note != nil {
					note_ := noteshape.Note
					var noteshapes []*NoteShape
					_, ok := res[note_]
					if ok {
						noteshapes = res[note_]
					} else {
						noteshapes = make([]*NoteShape, 0)
					}
					noteshapes = append(noteshapes, noteshape)
					res[note_] = noteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Performance
	case Performance:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of System
	case System:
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
	// reverse maps of direct associations of CompareAnalysis
	case CompareAnalysis:
		switch fieldname {
		// insertion point for per direct association field
		case "DiagramFlossEquations":
			res := make(map[*DiagramFlossEquation][]*CompareAnalysis)
			for compareanalysis := range stage.CompareAnalysiss {
				for _, diagramflossequation_ := range compareanalysis.DiagramFlossEquations {
					res[diagramflossequation_] = append(res[diagramflossequation_], compareanalysis)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramFlossEquationsWhoseNodeIsExpanded":
			res := make(map[*DiagramFlossEquation][]*CompareAnalysis)
			for compareanalysis := range stage.CompareAnalysiss {
				for _, diagramflossequation_ := range compareanalysis.DiagramFlossEquationsWhoseNodeIsExpanded {
					res[diagramflossequation_] = append(res[diagramflossequation_], compareanalysis)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Complexity
	case Complexity:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramFlossEquation
	case DiagramFlossEquation:
		switch fieldname {
		// insertion point for per direct association field
		case "Note_Shapes":
			res := make(map[*NoteShape][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, noteshape_ := range diagramflossequation.Note_Shapes {
					res[noteshape_] = append(res[noteshape_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteComplexityShapes":
			res := make(map[*NoteComplexityShape][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, notecomplexityshape_ := range diagramflossequation.NoteComplexityShapes {
					res[notecomplexityshape_] = append(res[notecomplexityshape_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotePerformanceShapes":
			res := make(map[*NotePerformanceShape][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, noteperformanceshape_ := range diagramflossequation.NotePerformanceShapes {
					res[noteperformanceshape_] = append(res[noteperformanceshape_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteEffortShapes":
			res := make(map[*NoteEffortShape][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, noteeffortshape_ := range diagramflossequation.NoteEffortShapes {
					res[noteeffortshape_] = append(res[noteeffortshape_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotesWhoseNodeIsExpanded":
			res := make(map[*Note][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, note_ := range diagramflossequation.NotesWhoseNodeIsExpanded {
					res[note_] = append(res[note_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ComplexitysWhoseNodeIsExpanded":
			res := make(map[*Complexity][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, complexity_ := range diagramflossequation.ComplexitysWhoseNodeIsExpanded {
					res[complexity_] = append(res[complexity_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PerformancesWhoseNodeIsExpanded":
			res := make(map[*Performance][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, performance_ := range diagramflossequation.PerformancesWhoseNodeIsExpanded {
					res[performance_] = append(res[performance_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		case "EffortsWhoseNodeIsExpanded":
			res := make(map[*Effort][]*DiagramFlossEquation)
			for diagramflossequation := range stage.DiagramFlossEquations {
				for _, effort_ := range diagramflossequation.EffortsWhoseNodeIsExpanded {
					res[effort_] = append(res[effort_], diagramflossequation)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Effort
	case Effort:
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
		case "RootSystems":
			res := make(map[*System][]*Library)
			for library := range stage.Librarys {
				for _, system_ := range library.RootSystems {
					res[system_] = append(res[system_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootComplexitys":
			res := make(map[*Complexity][]*Library)
			for library := range stage.Librarys {
				for _, complexity_ := range library.RootComplexitys {
					res[complexity_] = append(res[complexity_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootPerformances":
			res := make(map[*Performance][]*Library)
			for library := range stage.Librarys {
				for _, performance_ := range library.RootPerformances {
					res[performance_] = append(res[performance_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootEfforts":
			res := make(map[*Effort][]*Library)
			for library := range stage.Librarys {
				for _, effort_ := range library.RootEfforts {
					res[effort_] = append(res[effort_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootCompareAnalysis":
			res := make(map[*CompareAnalysis][]*Library)
			for library := range stage.Librarys {
				for _, compareanalysis_ := range library.RootCompareAnalysis {
					res[compareanalysis_] = append(res[compareanalysis_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootNotes":
			res := make(map[*Note][]*Library)
			for library := range stage.Librarys {
				for _, note_ := range library.RootNotes {
					res[note_] = append(res[note_], library)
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
		case "SystemsWhoseNodeIsExpanded":
			res := make(map[*System][]*Library)
			for library := range stage.Librarys {
				for _, system_ := range library.SystemsWhoseNodeIsExpanded {
					res[system_] = append(res[system_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ComplexitysWhoseNodeIsExpanded":
			res := make(map[*Complexity][]*Library)
			for library := range stage.Librarys {
				for _, complexity_ := range library.ComplexitysWhoseNodeIsExpanded {
					res[complexity_] = append(res[complexity_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PerformancesWhoseNodeIsExpanded":
			res := make(map[*Performance][]*Library)
			for library := range stage.Librarys {
				for _, performance_ := range library.PerformancesWhoseNodeIsExpanded {
					res[performance_] = append(res[performance_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "EffortsWhoseNodeIsExpanded":
			res := make(map[*Effort][]*Library)
			for library := range stage.Librarys {
				for _, effort_ := range library.EffortsWhoseNodeIsExpanded {
					res[effort_] = append(res[effort_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CompareAnalysisWhoseNodeIsExpanded":
			res := make(map[*CompareAnalysis][]*Library)
			for library := range stage.Librarys {
				for _, compareanalysis_ := range library.CompareAnalysisWhoseNodeIsExpanded {
					res[compareanalysis_] = append(res[compareanalysis_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotesWhoseNodeIsExpanded":
			res := make(map[*Note][]*Library)
			for library := range stage.Librarys {
				for _, note_ := range library.NotesWhoseNodeIsExpanded {
					res[note_] = append(res[note_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		case "Complexities":
			res := make(map[*Complexity][]*Note)
			for note := range stage.Notes {
				for _, complexity_ := range note.Complexities {
					res[complexity_] = append(res[complexity_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Performances":
			res := make(map[*Performance][]*Note)
			for note := range stage.Notes {
				for _, performance_ := range note.Performances {
					res[performance_] = append(res[performance_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Efforts":
			res := make(map[*Effort][]*Note)
			for note := range stage.Notes {
				for _, effort_ := range note.Efforts {
					res[effort_] = append(res[effort_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteComplexityShape
	case NoteComplexityShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteEffortShape
	case NoteEffortShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NotePerformanceShape
	case NotePerformanceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Performance
	case Performance:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of System
	case System:
		switch fieldname {
		// insertion point for per direct association field
		case "Complexities":
			res := make(map[*Complexity][]*System)
			for system := range stage.Systems {
				for _, complexity_ := range system.Complexities {
					res[complexity_] = append(res[complexity_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Performances":
			res := make(map[*Performance][]*System)
			for system := range stage.Systems {
				for _, performance_ := range system.Performances {
					res[performance_] = append(res[performance_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Efforts":
			res := make(map[*Effort][]*System)
			for system := range stage.Systems {
				for _, effort_ := range system.Efforts {
					res[effort_] = append(res[effort_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubSystems":
			res := make(map[*System][]*System)
			for system := range stage.Systems {
				for _, system_ := range system.SubSystems {
					res[system_] = append(res[system_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramFlossEquations":
			res := make(map[*DiagramFlossEquation][]*System)
			for system := range stage.Systems {
				for _, diagramflossequation_ := range system.DiagramFlossEquations {
					res[diagramflossequation_] = append(res[diagramflossequation_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramFlossEquationsWhoseNodeIsExpanded":
			res := make(map[*DiagramFlossEquation][]*System)
			for system := range stage.Systems {
				for _, diagramflossequation_ := range system.DiagramFlossEquationsWhoseNodeIsExpanded {
					res[diagramflossequation_] = append(res[diagramflossequation_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ComplexitysWhoseNodeIsExpanded":
			res := make(map[*Complexity][]*System)
			for system := range stage.Systems {
				for _, complexity_ := range system.ComplexitysWhoseNodeIsExpanded {
					res[complexity_] = append(res[complexity_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PerformancesWhoseNodeIsExpanded":
			res := make(map[*Performance][]*System)
			for system := range stage.Systems {
				for _, performance_ := range system.PerformancesWhoseNodeIsExpanded {
					res[performance_] = append(res[performance_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "EffortsWhoseNodeIsExpanded":
			res := make(map[*Effort][]*System)
			for system := range stage.Systems {
				for _, effort_ := range system.EffortsWhoseNodeIsExpanded {
					res[effort_] = append(res[effort_], system)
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
func (*CompareAnalysis) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "RootCompareAnalysis",
		},
		{
			GongstructName: "Library",
			Fieldname: "CompareAnalysisWhoseNodeIsExpanded",
		},
	}
}

func (*Complexity) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "ComplexitysWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootComplexitys",
		},
		{
			GongstructName: "Library",
			Fieldname: "ComplexitysWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "Complexities",
		},
		{
			GongstructName: "System",
			Fieldname: "Complexities",
		},
		{
			GongstructName: "System",
			Fieldname: "ComplexitysWhoseNodeIsExpanded",
		},
	}
}

func (*DiagramFlossEquation) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "CompareAnalysis",
			Fieldname: "DiagramFlossEquations",
		},
		{
			GongstructName: "CompareAnalysis",
			Fieldname: "DiagramFlossEquationsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "System",
			Fieldname: "DiagramFlossEquations",
		},
		{
			GongstructName: "System",
			Fieldname: "DiagramFlossEquationsWhoseNodeIsExpanded",
		},
	}
}

func (*Effort) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "EffortsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootEfforts",
		},
		{
			GongstructName: "Library",
			Fieldname: "EffortsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "Efforts",
		},
		{
			GongstructName: "System",
			Fieldname: "Efforts",
		},
		{
			GongstructName: "System",
			Fieldname: "EffortsWhoseNodeIsExpanded",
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

func (*Note) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "NotesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootNotes",
		},
		{
			GongstructName: "Library",
			Fieldname: "NotesWhoseNodeIsExpanded",
		},
	}
}

func (*NoteComplexityShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "NoteComplexityShapes",
		},
	}
}

func (*NoteEffortShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "NoteEffortShapes",
		},
	}
}

func (*NotePerformanceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "NotePerformanceShapes",
		},
	}
}

func (*NoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "Note_Shapes",
		},
	}
}

func (*Performance) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramFlossEquation",
			Fieldname: "PerformancesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootPerformances",
		},
		{
			GongstructName: "Library",
			Fieldname: "PerformancesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "Performances",
		},
		{
			GongstructName: "System",
			Fieldname: "Performances",
		},
		{
			GongstructName: "System",
			Fieldname: "PerformancesWhoseNodeIsExpanded",
		},
	}
}

func (*System) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "RootSystems",
		},
		{
			GongstructName: "Library",
			Fieldname: "SystemsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "System",
			Fieldname: "SubSystems",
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
func (compareanalysis *CompareAnalysis) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "FromSystem",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "System",
		},
		{
			Name:                 "ToSystem",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "System",
		},
		{
			Name:               "Mu",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Epsilon",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "DiagramFlossEquations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramFlossEquation",
		},
		{
			Name:                 "DiagramFlossEquationsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramFlossEquation",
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

func (complexity *Complexity) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Strength",
			GongFieldValueType: GongFieldValueTypeFloat,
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
	}
	return
}

func (diagramflossequation *DiagramFlossEquation) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "Scale",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "FontSize",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "FontSize",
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
			Name:               "IsInDelta3ColumnsMode",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AreQuantitativeElementsVisible",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AreSubsystemsVisible",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AreCommonElementsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AreCPEArrowsVisible",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AreColumnTitlesVisible",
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
			Name:                 "Note_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteShape",
		},
		{
			Name:                 "NoteComplexityShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteComplexityShape",
		},
		{
			Name:                 "NotePerformanceShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NotePerformanceShape",
		},
		{
			Name:                 "NoteEffortShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteEffortShape",
		},
		{
			Name:               "IsNotesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "NotesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsComplexitysNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ComplexitysWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:               "IsPerformancesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "PerformancesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:               "IsEffortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "EffortsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
		},
	}
	return
}

func (effort *Effort) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Strength",
			GongFieldValueType: GongFieldValueTypeFloat,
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
			Name:                 "RootSystems",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:                 "RootComplexitys",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:                 "RootPerformances",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:                 "RootEfforts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
		},
		{
			Name:                 "RootCompareAnalysis",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CompareAnalysis",
		},
		{
			Name:                 "RootNotes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsRootLibrary",
			GongFieldValueType: GongFieldValueTypeBool,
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
			Name:               "NbPixPerCharacter",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "LogoSVGFile",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsSystemsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SystemsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:               "IsComplexitysNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ComplexitysWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:               "IsPerformancesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "PerformancesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:               "IsEffortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "EffortsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
		},
		{
			Name:               "IsCompareAnalysisNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "CompareAnalysisWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CompareAnalysis",
		},
		{
			Name:               "IsNotesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "NotesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsExpandedTmp",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (note *Note) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:                 "Complexities",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:                 "Performances",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:                 "Efforts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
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
			Name:               "IsComplexitysNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPerformancesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsEffortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (notecomplexityshape *NoteComplexityShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Complexity",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Complexity",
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

func (noteeffortshape *NoteEffortShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Effort",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Effort",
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

func (noteperformanceshape *NotePerformanceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Performance",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Performance",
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

func (noteshape *NoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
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

func (performance *Performance) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Strength",
			GongFieldValueType: GongFieldValueTypeFloat,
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
	}
	return
}

func (system *System) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:                 "Complexities",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:                 "Performances",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:                 "Efforts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
		},
		{
			Name:                 "SubSystems",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:               "AreCPEsCompoundedFromSubSystems",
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
		{
			Name:               "SVG_Path",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "InverseAppliedScaling",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "DiagramFlossEquations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramFlossEquation",
		},
		{
			Name:                 "DiagramFlossEquationsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramFlossEquation",
		},
		{
			Name:               "IsSubSystemNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsComplexitysNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ComplexitysWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Complexity",
		},
		{
			Name:               "IsPerformancesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "PerformancesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Performance",
		},
		{
			Name:               "IsEffortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "EffortsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Effort",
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
func (compareanalysis *CompareAnalysis) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = compareanalysis.Name
	case "FromSystem":
		res.GongFieldValueType = GongFieldValueTypePointer
		if compareanalysis.FromSystem != nil {
			res.valueString = compareanalysis.FromSystem.Name
			res.ids = compareanalysis.FromSystem.GongGetUUID(stage)
		}
	case "ToSystem":
		res.GongFieldValueType = GongFieldValueTypePointer
		if compareanalysis.ToSystem != nil {
			res.valueString = compareanalysis.ToSystem.Name
			res.ids = compareanalysis.ToSystem.GongGetUUID(stage)
		}
	case "Mu":
		res.valueString = fmt.Sprintf("%f", compareanalysis.Mu)
		res.valueFloat = compareanalysis.Mu
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Epsilon":
		res.valueString = fmt.Sprintf("%f", compareanalysis.Epsilon)
		res.valueFloat = compareanalysis.Epsilon
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DiagramFlossEquations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range compareanalysis.DiagramFlossEquations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramFlossEquationsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range compareanalysis.DiagramFlossEquationsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = compareanalysis.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", compareanalysis.IsExpanded)
		res.valueBool = compareanalysis.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (complexity *Complexity) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = complexity.Name
	case "Strength":
		res.valueString = fmt.Sprintf("%f", complexity.Strength)
		res.valueFloat = complexity.Strength
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Description":
		res.valueString = complexity.Description
	case "ComputedPrefix":
		res.valueString = complexity.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", complexity.IsExpanded)
		res.valueBool = complexity.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagramflossequation *DiagramFlossEquation) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramflossequation.Name
	case "Description":
		res.valueString = diagramflossequation.Description
	case "Scale":
		res.valueString = fmt.Sprintf("%f", diagramflossequation.Scale)
		res.valueFloat = diagramflossequation.Scale
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		enum := diagramflossequation.FontSize
		res.valueString = enum.ToCodeString()
	case "ComputedPrefix":
		res.valueString = diagramflossequation.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsExpanded)
		res.valueBool = diagramflossequation.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsChecked)
		res.valueBool = diagramflossequation.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsEditable_)
		res.valueBool = diagramflossequation.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInDelta3ColumnsMode":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsInDelta3ColumnsMode)
		res.valueBool = diagramflossequation.IsInDelta3ColumnsMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AreQuantitativeElementsVisible":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.AreQuantitativeElementsVisible)
		res.valueBool = diagramflossequation.AreQuantitativeElementsVisible
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AreSubsystemsVisible":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.AreSubsystemsVisible)
		res.valueBool = diagramflossequation.AreSubsystemsVisible
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AreCommonElementsHidden":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.AreCommonElementsHidden)
		res.valueBool = diagramflossequation.AreCommonElementsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AreCPEArrowsVisible":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.AreCPEArrowsVisible)
		res.valueBool = diagramflossequation.AreCPEArrowsVisible
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AreColumnTitlesVisible":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.AreColumnTitlesVisible)
		res.valueBool = diagramflossequation.AreColumnTitlesVisible
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramflossequation.Width)
		res.valueFloat = diagramflossequation.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramflossequation.Height)
		res.valueFloat = diagramflossequation.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagramflossequation.DefaultBoxWidth)
		res.valueFloat = diagramflossequation.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagramflossequation.DefaultBoxHeigth)
		res.valueFloat = diagramflossequation.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Note_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.Note_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteComplexityShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.NoteComplexityShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NotePerformanceShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.NotePerformanceShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteEffortShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.NoteEffortShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNotesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsNotesNodeExpanded)
		res.valueBool = diagramflossequation.IsNotesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NotesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.NotesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsComplexitysNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsComplexitysNodeExpanded)
		res.valueBool = diagramflossequation.IsComplexitysNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComplexitysWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.ComplexitysWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPerformancesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsPerformancesNodeExpanded)
		res.valueBool = diagramflossequation.IsPerformancesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "PerformancesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.PerformancesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsEffortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramflossequation.IsEffortsNodeExpanded)
		res.valueBool = diagramflossequation.IsEffortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "EffortsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramflossequation.EffortsWhoseNodeIsExpanded {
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

func (effort *Effort) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = effort.Name
	case "Strength":
		res.valueString = fmt.Sprintf("%f", effort.Strength)
		res.valueFloat = effort.Strength
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Description":
		res.valueString = effort.Description
	case "ComputedPrefix":
		res.valueString = effort.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", effort.IsExpanded)
		res.valueBool = effort.IsExpanded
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
	case "RootSystems":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootSystems {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootComplexitys":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootComplexitys {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootPerformances":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootPerformances {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootEfforts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootEfforts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootCompareAnalysis":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootCompareAnalysis {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootNotes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootNotes {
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
	case "NbPixPerCharacter":
		res.valueString = fmt.Sprintf("%f", library.NbPixPerCharacter)
		res.valueFloat = library.NbPixPerCharacter
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "LogoSVGFile":
		res.valueString = library.LogoSVGFile
	case "IsSystemsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSystemsNodeExpanded)
		res.valueBool = library.IsSystemsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SystemsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SystemsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsComplexitysNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsComplexitysNodeExpanded)
		res.valueBool = library.IsComplexitysNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComplexitysWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ComplexitysWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPerformancesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsPerformancesNodeExpanded)
		res.valueBool = library.IsPerformancesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "PerformancesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.PerformancesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsEffortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsEffortsNodeExpanded)
		res.valueBool = library.IsEffortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "EffortsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.EffortsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsCompareAnalysisNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsCompareAnalysisNodeExpanded)
		res.valueBool = library.IsCompareAnalysisNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "CompareAnalysisWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.CompareAnalysisWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNotesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsNotesNodeExpanded)
		res.valueBool = library.IsNotesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NotesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.NotesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExpandedTmp":
		res.valueString = fmt.Sprintf("%t", library.IsExpandedTmp)
		res.valueBool = library.IsExpandedTmp
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (note *Note) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = note.Name
	case "Description":
		res.valueString = note.Description
	case "Complexities":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Complexities {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Performances":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Performances {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Efforts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Efforts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = note.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsExpanded)
		res.valueBool = note.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsComplexitysNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsComplexitysNodeExpanded)
		res.valueBool = note.IsComplexitysNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPerformancesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsPerformancesNodeExpanded)
		res.valueBool = note.IsPerformancesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEffortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsEffortsNodeExpanded)
		res.valueBool = note.IsEffortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (notecomplexityshape *NoteComplexityShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notecomplexityshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notecomplexityshape.Note != nil {
			res.valueString = notecomplexityshape.Note.Name
			res.ids = notecomplexityshape.Note.GongGetUUID(stage)
		}
	case "Complexity":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notecomplexityshape.Complexity != nil {
			res.valueString = notecomplexityshape.Complexity.Name
			res.ids = notecomplexityshape.Complexity.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notecomplexityshape.StartRatio)
		res.valueFloat = notecomplexityshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notecomplexityshape.EndRatio)
		res.valueFloat = notecomplexityshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notecomplexityshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notecomplexityshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notecomplexityshape.CornerOffsetRatio)
		res.valueFloat = notecomplexityshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notecomplexityshape.IsHidden)
		res.valueBool = notecomplexityshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notecomplexityshape.IsPresentationOverridden)
		res.valueBool = notecomplexityshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notecomplexityshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notecomplexityshape.StrokeWidth)
		res.valueFloat = notecomplexityshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notecomplexityshape.StrokeOpacity)
		res.valueFloat = notecomplexityshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notecomplexityshape.StrokeDashArray
	case "FontSize":
		res.valueString = notecomplexityshape.FontSize
	case "FontColor":
		res.valueString = notecomplexityshape.FontColor
	}
	return
}

func (noteeffortshape *NoteEffortShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteeffortshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteeffortshape.Note != nil {
			res.valueString = noteeffortshape.Note.Name
			res.ids = noteeffortshape.Note.GongGetUUID(stage)
		}
	case "Effort":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteeffortshape.Effort != nil {
			res.valueString = noteeffortshape.Effort.Name
			res.ids = noteeffortshape.Effort.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", noteeffortshape.StartRatio)
		res.valueFloat = noteeffortshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", noteeffortshape.EndRatio)
		res.valueFloat = noteeffortshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := noteeffortshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := noteeffortshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", noteeffortshape.CornerOffsetRatio)
		res.valueFloat = noteeffortshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteeffortshape.IsHidden)
		res.valueBool = noteeffortshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteeffortshape.IsPresentationOverridden)
		res.valueBool = noteeffortshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = noteeffortshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteeffortshape.StrokeWidth)
		res.valueFloat = noteeffortshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteeffortshape.StrokeOpacity)
		res.valueFloat = noteeffortshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteeffortshape.StrokeDashArray
	case "FontSize":
		res.valueString = noteeffortshape.FontSize
	case "FontColor":
		res.valueString = noteeffortshape.FontColor
	}
	return
}

func (noteperformanceshape *NotePerformanceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteperformanceshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteperformanceshape.Note != nil {
			res.valueString = noteperformanceshape.Note.Name
			res.ids = noteperformanceshape.Note.GongGetUUID(stage)
		}
	case "Performance":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteperformanceshape.Performance != nil {
			res.valueString = noteperformanceshape.Performance.Name
			res.ids = noteperformanceshape.Performance.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", noteperformanceshape.StartRatio)
		res.valueFloat = noteperformanceshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", noteperformanceshape.EndRatio)
		res.valueFloat = noteperformanceshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := noteperformanceshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := noteperformanceshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", noteperformanceshape.CornerOffsetRatio)
		res.valueFloat = noteperformanceshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteperformanceshape.IsHidden)
		res.valueBool = noteperformanceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteperformanceshape.IsPresentationOverridden)
		res.valueBool = noteperformanceshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = noteperformanceshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteperformanceshape.StrokeWidth)
		res.valueFloat = noteperformanceshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteperformanceshape.StrokeOpacity)
		res.valueFloat = noteperformanceshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteperformanceshape.StrokeDashArray
	case "FontSize":
		res.valueString = noteperformanceshape.FontSize
	case "FontColor":
		res.valueString = noteperformanceshape.FontColor
	}
	return
}

func (noteshape *NoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteshape.Note != nil {
			res.valueString = noteshape.Note.Name
			res.ids = noteshape.Note.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", noteshape.X)
		res.valueFloat = noteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", noteshape.Y)
		res.valueFloat = noteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", noteshape.Width)
		res.valueFloat = noteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", noteshape.Height)
		res.valueFloat = noteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsHidden)
		res.valueBool = noteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsPresentationOverridden)
		res.valueBool = noteshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = noteshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.FillOpacity)
		res.valueFloat = noteshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = noteshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeWidth)
		res.valueFloat = noteshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeOpacity)
		res.valueFloat = noteshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", noteshape.RX)
		res.valueFloat = noteshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = noteshape.FontSize
	case "FontWeight":
		res.valueString = noteshape.FontWeight
	case "FontColor":
		res.valueString = noteshape.FontColor
	}
	return
}

func (performance *Performance) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = performance.Name
	case "Strength":
		res.valueString = fmt.Sprintf("%f", performance.Strength)
		res.valueFloat = performance.Strength
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Description":
		res.valueString = performance.Description
	case "ComputedPrefix":
		res.valueString = performance.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", performance.IsExpanded)
		res.valueBool = performance.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (system *System) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = system.Name
	case "Description":
		res.valueString = system.Description
	case "Complexities":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.Complexities {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Performances":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.Performances {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Efforts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.Efforts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SubSystems":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.SubSystems {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AreCPEsCompoundedFromSubSystems":
		res.valueString = fmt.Sprintf("%t", system.AreCPEsCompoundedFromSubSystems)
		res.valueBool = system.AreCPEsCompoundedFromSubSystems
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = system.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsExpanded)
		res.valueBool = system.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SVG_Path":
		res.valueString = system.SVG_Path
	case "InverseAppliedScaling":
		res.valueString = fmt.Sprintf("%f", system.InverseAppliedScaling)
		res.valueFloat = system.InverseAppliedScaling
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DiagramFlossEquations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.DiagramFlossEquations {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramFlossEquationsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.DiagramFlossEquationsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSubSystemNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsSubSystemNodeExpanded)
		res.valueBool = system.IsSubSystemNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsComplexitysNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsComplexitysNodeExpanded)
		res.valueBool = system.IsComplexitysNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComplexitysWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.ComplexitysWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPerformancesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsPerformancesNodeExpanded)
		res.valueBool = system.IsPerformancesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "PerformancesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.PerformancesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsEffortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsEffortsNodeExpanded)
		res.valueBool = system.IsEffortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "EffortsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.EffortsWhoseNodeIsExpanded {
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

func (stage *Stage) GetFieldStringValueFromPointer(instance GongstructIF, fieldName string) (res GongFieldValue) {
	res = instance.GongGetFieldValue(fieldName, stage)
	return
}

func GetFieldStringValueFromPointer(instance GongstructIF, fieldName string, stage *Stage) (res GongFieldValue) {
	return stage.GetFieldStringValueFromPointer(instance, fieldName)
}

// insertion point for generic get gongstruct name
func (compareanalysis *CompareAnalysis) GongGetGongstructName() string {
	return "CompareAnalysis"
}

func (complexity *Complexity) GongGetGongstructName() string {
	return "Complexity"
}

func (diagramflossequation *DiagramFlossEquation) GongGetGongstructName() string {
	return "DiagramFlossEquation"
}

func (effort *Effort) GongGetGongstructName() string {
	return "Effort"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (note *Note) GongGetGongstructName() string {
	return "Note"
}

func (notecomplexityshape *NoteComplexityShape) GongGetGongstructName() string {
	return "NoteComplexityShape"
}

func (noteeffortshape *NoteEffortShape) GongGetGongstructName() string {
	return "NoteEffortShape"
}

func (noteperformanceshape *NotePerformanceShape) GongGetGongstructName() string {
	return "NotePerformanceShape"
}

func (noteshape *NoteShape) GongGetGongstructName() string {
	return "NoteShape"
}

func (performance *Performance) GongGetGongstructName() string {
	return "Performance"
}

func (system *System) GongGetGongstructName() string {
	return "System"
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
	__gong__rebuildMapString(stage.CompareAnalysiss, &stage.CompareAnalysiss_mapString)

	__gong__rebuildMapString(stage.Complexitys, &stage.Complexitys_mapString)

	__gong__rebuildMapString(stage.DiagramFlossEquations, &stage.DiagramFlossEquations_mapString)

	__gong__rebuildMapString(stage.Efforts, &stage.Efforts_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.Notes, &stage.Notes_mapString)

	__gong__rebuildMapString(stage.NoteComplexityShapes, &stage.NoteComplexityShapes_mapString)

	__gong__rebuildMapString(stage.NoteEffortShapes, &stage.NoteEffortShapes_mapString)

	__gong__rebuildMapString(stage.NotePerformanceShapes, &stage.NotePerformanceShapes_mapString)

	__gong__rebuildMapString(stage.NoteShapes, &stage.NoteShapes_mapString)

	__gong__rebuildMapString(stage.Performances, &stage.Performances_mapString)

	__gong__rebuildMapString(stage.Systems, &stage.Systems_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

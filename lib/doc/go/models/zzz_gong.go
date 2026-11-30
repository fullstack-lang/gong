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
	AttributeShapes                map[*AttributeShape]struct{}
	AttributeShapes_instance       map[*AttributeShape]*AttributeShape
	AttributeShapes_mapString      map[string]*AttributeShape
	AttributeShapeOrder            uint
	AttributeShape_stagedOrder     map[*AttributeShape]uint
	AttributeShape_orderStaged     map[uint]*AttributeShape
	AttributeShapes_reference      map[*AttributeShape]*AttributeShape
	AttributeShapes_referenceOrder map[*AttributeShape]uint

	// insertion point for slice of pointers maps
	OnAfterAttributeShapeCreateCallback GongOnAfterCreateInterface[AttributeShape]
	OnAfterAttributeShapeUpdateCallback GongOnAfterUpdateInterface[AttributeShape]
	OnAfterAttributeShapeDeleteCallback GongOnAfterDeleteInterface[AttributeShape]

	Classdiagrams                map[*Classdiagram]struct{}
	Classdiagrams_instance       map[*Classdiagram]*Classdiagram
	Classdiagrams_mapString      map[string]*Classdiagram
	ClassdiagramOrder            uint
	Classdiagram_stagedOrder     map[*Classdiagram]uint
	Classdiagram_orderStaged     map[uint]*Classdiagram
	Classdiagrams_reference      map[*Classdiagram]*Classdiagram
	Classdiagrams_referenceOrder map[*Classdiagram]uint

	// insertion point for slice of pointers maps
	Classdiagram_GongStructShapes_reverseMap map[*GongStructShape]*Classdiagram

	Classdiagram_GongInterfaceShapes_reverseMap map[*GongInterfaceShape]*Classdiagram

	Classdiagram_GongEnumShapes_reverseMap map[*GongEnumShape]*Classdiagram

	Classdiagram_GongNoteShapes_reverseMap map[*GongNoteShape]*Classdiagram

	OnAfterClassdiagramCreateCallback GongOnAfterCreateInterface[Classdiagram]
	OnAfterClassdiagramUpdateCallback GongOnAfterUpdateInterface[Classdiagram]
	OnAfterClassdiagramDeleteCallback GongOnAfterDeleteInterface[Classdiagram]

	DiagramPackages                map[*DiagramPackage]struct{}
	DiagramPackages_instance       map[*DiagramPackage]*DiagramPackage
	DiagramPackages_mapString      map[string]*DiagramPackage
	DiagramPackageOrder            uint
	DiagramPackage_stagedOrder     map[*DiagramPackage]uint
	DiagramPackage_orderStaged     map[uint]*DiagramPackage
	DiagramPackages_reference      map[*DiagramPackage]*DiagramPackage
	DiagramPackages_referenceOrder map[*DiagramPackage]uint

	// insertion point for slice of pointers maps
	DiagramPackage_Classdiagrams_reverseMap map[*Classdiagram]*DiagramPackage

	OnAfterDiagramPackageCreateCallback GongOnAfterCreateInterface[DiagramPackage]
	OnAfterDiagramPackageUpdateCallback GongOnAfterUpdateInterface[DiagramPackage]
	OnAfterDiagramPackageDeleteCallback GongOnAfterDeleteInterface[DiagramPackage]

	GongEnumShapes                map[*GongEnumShape]struct{}
	GongEnumShapes_instance       map[*GongEnumShape]*GongEnumShape
	GongEnumShapes_mapString      map[string]*GongEnumShape
	GongEnumShapeOrder            uint
	GongEnumShape_stagedOrder     map[*GongEnumShape]uint
	GongEnumShape_orderStaged     map[uint]*GongEnumShape
	GongEnumShapes_reference      map[*GongEnumShape]*GongEnumShape
	GongEnumShapes_referenceOrder map[*GongEnumShape]uint

	// insertion point for slice of pointers maps
	GongEnumShape_GongEnumValueShapes_reverseMap map[*GongEnumValueShape]*GongEnumShape

	OnAfterGongEnumShapeCreateCallback GongOnAfterCreateInterface[GongEnumShape]
	OnAfterGongEnumShapeUpdateCallback GongOnAfterUpdateInterface[GongEnumShape]
	OnAfterGongEnumShapeDeleteCallback GongOnAfterDeleteInterface[GongEnumShape]

	GongEnumValueShapes                map[*GongEnumValueShape]struct{}
	GongEnumValueShapes_instance       map[*GongEnumValueShape]*GongEnumValueShape
	GongEnumValueShapes_mapString      map[string]*GongEnumValueShape
	GongEnumValueShapeOrder            uint
	GongEnumValueShape_stagedOrder     map[*GongEnumValueShape]uint
	GongEnumValueShape_orderStaged     map[uint]*GongEnumValueShape
	GongEnumValueShapes_reference      map[*GongEnumValueShape]*GongEnumValueShape
	GongEnumValueShapes_referenceOrder map[*GongEnumValueShape]uint

	// insertion point for slice of pointers maps
	OnAfterGongEnumValueShapeCreateCallback GongOnAfterCreateInterface[GongEnumValueShape]
	OnAfterGongEnumValueShapeUpdateCallback GongOnAfterUpdateInterface[GongEnumValueShape]
	OnAfterGongEnumValueShapeDeleteCallback GongOnAfterDeleteInterface[GongEnumValueShape]

	GongInterfaceMethodShapes                map[*GongInterfaceMethodShape]struct{}
	GongInterfaceMethodShapes_instance       map[*GongInterfaceMethodShape]*GongInterfaceMethodShape
	GongInterfaceMethodShapes_mapString      map[string]*GongInterfaceMethodShape
	GongInterfaceMethodShapeOrder            uint
	GongInterfaceMethodShape_stagedOrder     map[*GongInterfaceMethodShape]uint
	GongInterfaceMethodShape_orderStaged     map[uint]*GongInterfaceMethodShape
	GongInterfaceMethodShapes_reference      map[*GongInterfaceMethodShape]*GongInterfaceMethodShape
	GongInterfaceMethodShapes_referenceOrder map[*GongInterfaceMethodShape]uint

	// insertion point for slice of pointers maps
	OnAfterGongInterfaceMethodShapeCreateCallback GongOnAfterCreateInterface[GongInterfaceMethodShape]
	OnAfterGongInterfaceMethodShapeUpdateCallback GongOnAfterUpdateInterface[GongInterfaceMethodShape]
	OnAfterGongInterfaceMethodShapeDeleteCallback GongOnAfterDeleteInterface[GongInterfaceMethodShape]

	GongInterfaceShapes                map[*GongInterfaceShape]struct{}
	GongInterfaceShapes_instance       map[*GongInterfaceShape]*GongInterfaceShape
	GongInterfaceShapes_mapString      map[string]*GongInterfaceShape
	GongInterfaceShapeOrder            uint
	GongInterfaceShape_stagedOrder     map[*GongInterfaceShape]uint
	GongInterfaceShape_orderStaged     map[uint]*GongInterfaceShape
	GongInterfaceShapes_reference      map[*GongInterfaceShape]*GongInterfaceShape
	GongInterfaceShapes_referenceOrder map[*GongInterfaceShape]uint

	// insertion point for slice of pointers maps
	GongInterfaceShape_GongInterfaceMethodShapes_reverseMap map[*GongInterfaceMethodShape]*GongInterfaceShape

	OnAfterGongInterfaceShapeCreateCallback GongOnAfterCreateInterface[GongInterfaceShape]
	OnAfterGongInterfaceShapeUpdateCallback GongOnAfterUpdateInterface[GongInterfaceShape]
	OnAfterGongInterfaceShapeDeleteCallback GongOnAfterDeleteInterface[GongInterfaceShape]

	GongNoteLinkShapes                map[*GongNoteLinkShape]struct{}
	GongNoteLinkShapes_instance       map[*GongNoteLinkShape]*GongNoteLinkShape
	GongNoteLinkShapes_mapString      map[string]*GongNoteLinkShape
	GongNoteLinkShapeOrder            uint
	GongNoteLinkShape_stagedOrder     map[*GongNoteLinkShape]uint
	GongNoteLinkShape_orderStaged     map[uint]*GongNoteLinkShape
	GongNoteLinkShapes_reference      map[*GongNoteLinkShape]*GongNoteLinkShape
	GongNoteLinkShapes_referenceOrder map[*GongNoteLinkShape]uint

	// insertion point for slice of pointers maps
	OnAfterGongNoteLinkShapeCreateCallback GongOnAfterCreateInterface[GongNoteLinkShape]
	OnAfterGongNoteLinkShapeUpdateCallback GongOnAfterUpdateInterface[GongNoteLinkShape]
	OnAfterGongNoteLinkShapeDeleteCallback GongOnAfterDeleteInterface[GongNoteLinkShape]

	GongNoteShapes                map[*GongNoteShape]struct{}
	GongNoteShapes_instance       map[*GongNoteShape]*GongNoteShape
	GongNoteShapes_mapString      map[string]*GongNoteShape
	GongNoteShapeOrder            uint
	GongNoteShape_stagedOrder     map[*GongNoteShape]uint
	GongNoteShape_orderStaged     map[uint]*GongNoteShape
	GongNoteShapes_reference      map[*GongNoteShape]*GongNoteShape
	GongNoteShapes_referenceOrder map[*GongNoteShape]uint

	// insertion point for slice of pointers maps
	GongNoteShape_GongNoteLinkShapes_reverseMap map[*GongNoteLinkShape]*GongNoteShape

	OnAfterGongNoteShapeCreateCallback GongOnAfterCreateInterface[GongNoteShape]
	OnAfterGongNoteShapeUpdateCallback GongOnAfterUpdateInterface[GongNoteShape]
	OnAfterGongNoteShapeDeleteCallback GongOnAfterDeleteInterface[GongNoteShape]

	GongStructShapes                map[*GongStructShape]struct{}
	GongStructShapes_instance       map[*GongStructShape]*GongStructShape
	GongStructShapes_mapString      map[string]*GongStructShape
	GongStructShapeOrder            uint
	GongStructShape_stagedOrder     map[*GongStructShape]uint
	GongStructShape_orderStaged     map[uint]*GongStructShape
	GongStructShapes_reference      map[*GongStructShape]*GongStructShape
	GongStructShapes_referenceOrder map[*GongStructShape]uint

	// insertion point for slice of pointers maps
	GongStructShape_AttributeShapes_reverseMap map[*AttributeShape]*GongStructShape

	GongStructShape_LinkShapes_reverseMap map[*LinkShape]*GongStructShape

	GongStructShape_ImplementsLinkShapes_reverseMap map[*ImplementsLinkShape]*GongStructShape

	OnAfterGongStructShapeCreateCallback GongOnAfterCreateInterface[GongStructShape]
	OnAfterGongStructShapeUpdateCallback GongOnAfterUpdateInterface[GongStructShape]
	OnAfterGongStructShapeDeleteCallback GongOnAfterDeleteInterface[GongStructShape]

	ImplementsLinkShapes                map[*ImplementsLinkShape]struct{}
	ImplementsLinkShapes_instance       map[*ImplementsLinkShape]*ImplementsLinkShape
	ImplementsLinkShapes_mapString      map[string]*ImplementsLinkShape
	ImplementsLinkShapeOrder            uint
	ImplementsLinkShape_stagedOrder     map[*ImplementsLinkShape]uint
	ImplementsLinkShape_orderStaged     map[uint]*ImplementsLinkShape
	ImplementsLinkShapes_reference      map[*ImplementsLinkShape]*ImplementsLinkShape
	ImplementsLinkShapes_referenceOrder map[*ImplementsLinkShape]uint

	// insertion point for slice of pointers maps
	OnAfterImplementsLinkShapeCreateCallback GongOnAfterCreateInterface[ImplementsLinkShape]
	OnAfterImplementsLinkShapeUpdateCallback GongOnAfterUpdateInterface[ImplementsLinkShape]
	OnAfterImplementsLinkShapeDeleteCallback GongOnAfterDeleteInterface[ImplementsLinkShape]

	LinkShapes                map[*LinkShape]struct{}
	LinkShapes_instance       map[*LinkShape]*LinkShape
	LinkShapes_mapString      map[string]*LinkShape
	LinkShapeOrder            uint
	LinkShape_stagedOrder     map[*LinkShape]uint
	LinkShape_orderStaged     map[uint]*LinkShape
	LinkShapes_reference      map[*LinkShape]*LinkShape
	LinkShapes_referenceOrder map[*LinkShape]uint

	// insertion point for slice of pointers maps
	OnAfterLinkShapeCreateCallback GongOnAfterCreateInterface[LinkShape]
	OnAfterLinkShapeUpdateCallback GongOnAfterUpdateInterface[LinkShape]
	OnAfterLinkShapeDeleteCallback GongOnAfterDeleteInterface[LinkShape]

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
	__gong__clearReferences(&stage.AttributeShapes_reference, &stage.AttributeShapes_instance, &stage.AttributeShapes_referenceOrder)

	__gong__clearReferences(&stage.Classdiagrams_reference, &stage.Classdiagrams_instance, &stage.Classdiagrams_referenceOrder)

	__gong__clearReferences(&stage.DiagramPackages_reference, &stage.DiagramPackages_instance, &stage.DiagramPackages_referenceOrder)

	__gong__clearReferences(&stage.GongEnumShapes_reference, &stage.GongEnumShapes_instance, &stage.GongEnumShapes_referenceOrder)

	__gong__clearReferences(&stage.GongEnumValueShapes_reference, &stage.GongEnumValueShapes_instance, &stage.GongEnumValueShapes_referenceOrder)

	__gong__clearReferences(&stage.GongInterfaceMethodShapes_reference, &stage.GongInterfaceMethodShapes_instance, &stage.GongInterfaceMethodShapes_referenceOrder)

	__gong__clearReferences(&stage.GongInterfaceShapes_reference, &stage.GongInterfaceShapes_instance, &stage.GongInterfaceShapes_referenceOrder)

	__gong__clearReferences(&stage.GongNoteLinkShapes_reference, &stage.GongNoteLinkShapes_instance, &stage.GongNoteLinkShapes_referenceOrder)

	__gong__clearReferences(&stage.GongNoteShapes_reference, &stage.GongNoteShapes_instance, &stage.GongNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.GongStructShapes_reference, &stage.GongStructShapes_instance, &stage.GongStructShapes_referenceOrder)

	__gong__clearReferences(&stage.ImplementsLinkShapes_reference, &stage.ImplementsLinkShapes_instance, &stage.ImplementsLinkShapes_referenceOrder)

	__gong__clearReferences(&stage.LinkShapes_reference, &stage.LinkShapes_instance, &stage.LinkShapes_referenceOrder)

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
	__gong__clearReferences(&stage.AttributeShapes_reference, &stage.AttributeShapes_instance, &stage.AttributeShapes_referenceOrder)

	__gong__clearReferences(&stage.Classdiagrams_reference, &stage.Classdiagrams_instance, &stage.Classdiagrams_referenceOrder)

	__gong__clearReferences(&stage.DiagramPackages_reference, &stage.DiagramPackages_instance, &stage.DiagramPackages_referenceOrder)

	__gong__clearReferences(&stage.GongEnumShapes_reference, &stage.GongEnumShapes_instance, &stage.GongEnumShapes_referenceOrder)

	__gong__clearReferences(&stage.GongEnumValueShapes_reference, &stage.GongEnumValueShapes_instance, &stage.GongEnumValueShapes_referenceOrder)

	__gong__clearReferences(&stage.GongInterfaceMethodShapes_reference, &stage.GongInterfaceMethodShapes_instance, &stage.GongInterfaceMethodShapes_referenceOrder)

	__gong__clearReferences(&stage.GongInterfaceShapes_reference, &stage.GongInterfaceShapes_instance, &stage.GongInterfaceShapes_referenceOrder)

	__gong__clearReferences(&stage.GongNoteLinkShapes_reference, &stage.GongNoteLinkShapes_instance, &stage.GongNoteLinkShapes_referenceOrder)

	__gong__clearReferences(&stage.GongNoteShapes_reference, &stage.GongNoteShapes_instance, &stage.GongNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.GongStructShapes_reference, &stage.GongStructShapes_instance, &stage.GongStructShapes_referenceOrder)

	__gong__clearReferences(&stage.ImplementsLinkShapes_reference, &stage.ImplementsLinkShapes_instance, &stage.ImplementsLinkShapes_referenceOrder)

	__gong__clearReferences(&stage.LinkShapes_reference, &stage.LinkShapes_instance, &stage.LinkShapes_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.AttributeShapes, stage.AttributeShape_stagedOrder, stage.AttributeShape_orderStaged, &stage.AttributeShapeOrder, "doc", "AttributeShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Classdiagrams, stage.Classdiagram_stagedOrder, stage.Classdiagram_orderStaged, &stage.ClassdiagramOrder, "doc", "Classdiagram", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramPackages, stage.DiagramPackage_stagedOrder, stage.DiagramPackage_orderStaged, &stage.DiagramPackageOrder, "doc", "DiagramPackage", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongEnumShapes, stage.GongEnumShape_stagedOrder, stage.GongEnumShape_orderStaged, &stage.GongEnumShapeOrder, "doc", "GongEnumShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder, stage.GongEnumValueShape_orderStaged, &stage.GongEnumValueShapeOrder, "doc", "GongEnumValueShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder, stage.GongInterfaceMethodShape_orderStaged, &stage.GongInterfaceMethodShapeOrder, "doc", "GongInterfaceMethodShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder, stage.GongInterfaceShape_orderStaged, &stage.GongInterfaceShapeOrder, "doc", "GongInterfaceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder, stage.GongNoteLinkShape_orderStaged, &stage.GongNoteLinkShapeOrder, "doc", "GongNoteLinkShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongNoteShapes, stage.GongNoteShape_stagedOrder, stage.GongNoteShape_orderStaged, &stage.GongNoteShapeOrder, "doc", "GongNoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GongStructShapes, stage.GongStructShape_stagedOrder, stage.GongStructShape_orderStaged, &stage.GongStructShapeOrder, "doc", "GongStructShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder, stage.ImplementsLinkShape_orderStaged, &stage.ImplementsLinkShapeOrder, "doc", "ImplementsLinkShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.LinkShapes, stage.LinkShape_stagedOrder, stage.LinkShape_orderStaged, &stage.LinkShapeOrder, "doc", "LinkShape", keepExportIdents)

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
	stage.AttributeShapeOrder = __gong__recomputeOrder(stage, stage.AttributeShape_stagedOrder)

	stage.ClassdiagramOrder = __gong__recomputeOrder(stage, stage.Classdiagram_stagedOrder)

	stage.DiagramPackageOrder = __gong__recomputeOrder(stage, stage.DiagramPackage_stagedOrder)

	stage.GongEnumShapeOrder = __gong__recomputeOrder(stage, stage.GongEnumShape_stagedOrder)

	stage.GongEnumValueShapeOrder = __gong__recomputeOrder(stage, stage.GongEnumValueShape_stagedOrder)

	stage.GongInterfaceMethodShapeOrder = __gong__recomputeOrder(stage, stage.GongInterfaceMethodShape_stagedOrder)

	stage.GongInterfaceShapeOrder = __gong__recomputeOrder(stage, stage.GongInterfaceShape_stagedOrder)

	stage.GongNoteLinkShapeOrder = __gong__recomputeOrder(stage, stage.GongNoteLinkShape_stagedOrder)

	stage.GongNoteShapeOrder = __gong__recomputeOrder(stage, stage.GongNoteShape_stagedOrder)

	stage.GongStructShapeOrder = __gong__recomputeOrder(stage, stage.GongStructShape_stagedOrder)

	stage.ImplementsLinkShapeOrder = __gong__recomputeOrder(stage, stage.ImplementsLinkShape_stagedOrder)

	stage.LinkShapeOrder = __gong__recomputeOrder(stage, stage.LinkShape_stagedOrder)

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
func (*AttributeShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AttributeShapes, stage.AttributeShape_stagedOrder)
}

func (*AttributeShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AttributeShape_orderStaged[order]
}

func (*AttributeShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AttributeShapes_mapString
}

func (*AttributeShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.AttributeShapes
}

func (*AttributeShape) GongNewInstance() any {
	return new(AttributeShape)
}

func (*Classdiagram) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Classdiagrams, stage.Classdiagram_stagedOrder)
}

func (*Classdiagram) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Classdiagram_orderStaged[order]
}

func (*Classdiagram) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Classdiagrams_mapString
}

func (*Classdiagram) GongGetInstancesSet(stage *Stage) any {
	return &stage.Classdiagrams
}

func (*Classdiagram) GongNewInstance() any {
	return new(Classdiagram)
}

func (*DiagramPackage) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramPackages, stage.DiagramPackage_stagedOrder)
}

func (*DiagramPackage) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramPackage_orderStaged[order]
}

func (*DiagramPackage) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramPackages_mapString
}

func (*DiagramPackage) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramPackages
}

func (*DiagramPackage) GongNewInstance() any {
	return new(DiagramPackage)
}

func (*GongEnumShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongEnumShapes, stage.GongEnumShape_stagedOrder)
}

func (*GongEnumShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongEnumShape_orderStaged[order]
}

func (*GongEnumShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongEnumShapes_mapString
}

func (*GongEnumShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongEnumShapes
}

func (*GongEnumShape) GongNewInstance() any {
	return new(GongEnumShape)
}

func (*GongEnumValueShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder)
}

func (*GongEnumValueShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongEnumValueShape_orderStaged[order]
}

func (*GongEnumValueShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongEnumValueShapes_mapString
}

func (*GongEnumValueShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongEnumValueShapes
}

func (*GongEnumValueShape) GongNewInstance() any {
	return new(GongEnumValueShape)
}

func (*GongInterfaceMethodShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder)
}

func (*GongInterfaceMethodShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongInterfaceMethodShape_orderStaged[order]
}

func (*GongInterfaceMethodShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongInterfaceMethodShapes_mapString
}

func (*GongInterfaceMethodShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongInterfaceMethodShapes
}

func (*GongInterfaceMethodShape) GongNewInstance() any {
	return new(GongInterfaceMethodShape)
}

func (*GongInterfaceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder)
}

func (*GongInterfaceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongInterfaceShape_orderStaged[order]
}

func (*GongInterfaceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongInterfaceShapes_mapString
}

func (*GongInterfaceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongInterfaceShapes
}

func (*GongInterfaceShape) GongNewInstance() any {
	return new(GongInterfaceShape)
}

func (*GongNoteLinkShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder)
}

func (*GongNoteLinkShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongNoteLinkShape_orderStaged[order]
}

func (*GongNoteLinkShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongNoteLinkShapes_mapString
}

func (*GongNoteLinkShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongNoteLinkShapes
}

func (*GongNoteLinkShape) GongNewInstance() any {
	return new(GongNoteLinkShape)
}

func (*GongNoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongNoteShapes, stage.GongNoteShape_stagedOrder)
}

func (*GongNoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongNoteShape_orderStaged[order]
}

func (*GongNoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongNoteShapes_mapString
}

func (*GongNoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongNoteShapes
}

func (*GongNoteShape) GongNewInstance() any {
	return new(GongNoteShape)
}

func (*GongStructShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GongStructShapes, stage.GongStructShape_stagedOrder)
}

func (*GongStructShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GongStructShape_orderStaged[order]
}

func (*GongStructShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GongStructShapes_mapString
}

func (*GongStructShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.GongStructShapes
}

func (*GongStructShape) GongNewInstance() any {
	return new(GongStructShape)
}

func (*ImplementsLinkShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder)
}

func (*ImplementsLinkShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ImplementsLinkShape_orderStaged[order]
}

func (*ImplementsLinkShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ImplementsLinkShapes_mapString
}

func (*ImplementsLinkShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ImplementsLinkShapes
}

func (*ImplementsLinkShape) GongNewInstance() any {
	return new(ImplementsLinkShape)
}

func (*LinkShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.LinkShapes, stage.LinkShape_stagedOrder)
}

func (*LinkShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.LinkShape_orderStaged[order]
}

func (*LinkShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.LinkShapes_mapString
}

func (*LinkShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.LinkShapes
}

func (*LinkShape) GongNewInstance() any {
	return new(LinkShape)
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
	return "github.com/fullstack-lang/gong/lib/doc/go/models"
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
		AttributeShapes:           make(map[*AttributeShape]struct{}),
		AttributeShapes_mapString: make(map[string]*AttributeShape),

		Classdiagrams:           make(map[*Classdiagram]struct{}),
		Classdiagrams_mapString: make(map[string]*Classdiagram),

		DiagramPackages:           make(map[*DiagramPackage]struct{}),
		DiagramPackages_mapString: make(map[string]*DiagramPackage),

		GongEnumShapes:           make(map[*GongEnumShape]struct{}),
		GongEnumShapes_mapString: make(map[string]*GongEnumShape),

		GongEnumValueShapes:           make(map[*GongEnumValueShape]struct{}),
		GongEnumValueShapes_mapString: make(map[string]*GongEnumValueShape),

		GongInterfaceMethodShapes:           make(map[*GongInterfaceMethodShape]struct{}),
		GongInterfaceMethodShapes_mapString: make(map[string]*GongInterfaceMethodShape),

		GongInterfaceShapes:           make(map[*GongInterfaceShape]struct{}),
		GongInterfaceShapes_mapString: make(map[string]*GongInterfaceShape),

		GongNoteLinkShapes:           make(map[*GongNoteLinkShape]struct{}),
		GongNoteLinkShapes_mapString: make(map[string]*GongNoteLinkShape),

		GongNoteShapes:           make(map[*GongNoteShape]struct{}),
		GongNoteShapes_mapString: make(map[string]*GongNoteShape),

		GongStructShapes:           make(map[*GongStructShape]struct{}),
		GongStructShapes_mapString: make(map[string]*GongStructShape),

		ImplementsLinkShapes:           make(map[*ImplementsLinkShape]struct{}),
		ImplementsLinkShapes_mapString: make(map[string]*ImplementsLinkShape),

		LinkShapes:           make(map[*LinkShape]struct{}),
		LinkShapes_mapString: make(map[string]*LinkShape),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		AttributeShape_stagedOrder: make(map[*AttributeShape]uint),
		AttributeShape_orderStaged: make(map[uint]*AttributeShape),
		AttributeShapes_reference:  make(map[*AttributeShape]*AttributeShape),

		Classdiagram_stagedOrder: make(map[*Classdiagram]uint),
		Classdiagram_orderStaged: make(map[uint]*Classdiagram),
		Classdiagrams_reference:  make(map[*Classdiagram]*Classdiagram),

		DiagramPackage_stagedOrder: make(map[*DiagramPackage]uint),
		DiagramPackage_orderStaged: make(map[uint]*DiagramPackage),
		DiagramPackages_reference:  make(map[*DiagramPackage]*DiagramPackage),

		GongEnumShape_stagedOrder: make(map[*GongEnumShape]uint),
		GongEnumShape_orderStaged: make(map[uint]*GongEnumShape),
		GongEnumShapes_reference:  make(map[*GongEnumShape]*GongEnumShape),

		GongEnumValueShape_stagedOrder: make(map[*GongEnumValueShape]uint),
		GongEnumValueShape_orderStaged: make(map[uint]*GongEnumValueShape),
		GongEnumValueShapes_reference:  make(map[*GongEnumValueShape]*GongEnumValueShape),

		GongInterfaceMethodShape_stagedOrder: make(map[*GongInterfaceMethodShape]uint),
		GongInterfaceMethodShape_orderStaged: make(map[uint]*GongInterfaceMethodShape),
		GongInterfaceMethodShapes_reference:  make(map[*GongInterfaceMethodShape]*GongInterfaceMethodShape),

		GongInterfaceShape_stagedOrder: make(map[*GongInterfaceShape]uint),
		GongInterfaceShape_orderStaged: make(map[uint]*GongInterfaceShape),
		GongInterfaceShapes_reference:  make(map[*GongInterfaceShape]*GongInterfaceShape),

		GongNoteLinkShape_stagedOrder: make(map[*GongNoteLinkShape]uint),
		GongNoteLinkShape_orderStaged: make(map[uint]*GongNoteLinkShape),
		GongNoteLinkShapes_reference:  make(map[*GongNoteLinkShape]*GongNoteLinkShape),

		GongNoteShape_stagedOrder: make(map[*GongNoteShape]uint),
		GongNoteShape_orderStaged: make(map[uint]*GongNoteShape),
		GongNoteShapes_reference:  make(map[*GongNoteShape]*GongNoteShape),

		GongStructShape_stagedOrder: make(map[*GongStructShape]uint),
		GongStructShape_orderStaged: make(map[uint]*GongStructShape),
		GongStructShapes_reference:  make(map[*GongStructShape]*GongStructShape),

		ImplementsLinkShape_stagedOrder: make(map[*ImplementsLinkShape]uint),
		ImplementsLinkShape_orderStaged: make(map[uint]*ImplementsLinkShape),
		ImplementsLinkShapes_reference:  make(map[*ImplementsLinkShape]*ImplementsLinkShape),

		LinkShape_stagedOrder: make(map[*LinkShape]uint),
		LinkShape_orderStaged: make(map[uint]*LinkShape),
		LinkShapes_reference:  make(map[*LinkShape]*LinkShape),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"AttributeShape": &AttributeShapeUnmarshaller{},

			"Classdiagram": &ClassdiagramUnmarshaller{},

			"DiagramPackage": &DiagramPackageUnmarshaller{},

			"GongEnumShape": &GongEnumShapeUnmarshaller{},

			"GongEnumValueShape": &GongEnumValueShapeUnmarshaller{},

			"GongInterfaceMethodShape": &GongInterfaceMethodShapeUnmarshaller{},

			"GongInterfaceShape": &GongInterfaceShapeUnmarshaller{},

			"GongNoteLinkShape": &GongNoteLinkShapeUnmarshaller{},

			"GongNoteShape": &GongNoteShapeUnmarshaller{},

			"GongStructShape": &GongStructShapeUnmarshaller{},

			"ImplementsLinkShape": &ImplementsLinkShapeUnmarshaller{},

			"LinkShape": &LinkShapeUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["AttributeShape"] = len(stage.AttributeShapes)
	stage.Map_GongStructName_InstancesNb["Classdiagram"] = len(stage.Classdiagrams)
	stage.Map_GongStructName_InstancesNb["DiagramPackage"] = len(stage.DiagramPackages)
	stage.Map_GongStructName_InstancesNb["GongEnumShape"] = len(stage.GongEnumShapes)
	stage.Map_GongStructName_InstancesNb["GongEnumValueShape"] = len(stage.GongEnumValueShapes)
	stage.Map_GongStructName_InstancesNb["GongInterfaceMethodShape"] = len(stage.GongInterfaceMethodShapes)
	stage.Map_GongStructName_InstancesNb["GongInterfaceShape"] = len(stage.GongInterfaceShapes)
	stage.Map_GongStructName_InstancesNb["GongNoteLinkShape"] = len(stage.GongNoteLinkShapes)
	stage.Map_GongStructName_InstancesNb["GongNoteShape"] = len(stage.GongNoteShapes)
	stage.Map_GongStructName_InstancesNb["GongStructShape"] = len(stage.GongStructShapes)
	stage.Map_GongStructName_InstancesNb["ImplementsLinkShape"] = len(stage.ImplementsLinkShapes)
	stage.Map_GongStructName_InstancesNb["LinkShape"] = len(stage.LinkShapes)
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
// Stage puts attributeshape to the model stage
func (attributeshape *AttributeShape) Stage(stage *Stage) *AttributeShape {
	__gong__stage(stage.AttributeShapes, stage.AttributeShape_stagedOrder, stage.AttributeShape_orderStaged, &stage.AttributeShapeOrder, stage.AttributeShapes_mapString, attributeshape, attributeshape.Name)
	return attributeshape
}

// StagePreserveOrder puts attributeshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AttributeShapeOrder
// - update stage.AttributeShapeOrder accordingly
func (attributeshape *AttributeShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AttributeShapes, stage.AttributeShape_stagedOrder, stage.AttributeShape_orderStaged, &stage.AttributeShapeOrder, stage.AttributeShapes_mapString, attributeshape, order, attributeshape.Name)
}

// Unstage removes attributeshape off the model stage
func (attributeshape *AttributeShape) Unstage(stage *Stage) *AttributeShape {
	__gong__unstage(stage.AttributeShapes, stage.AttributeShapes_mapString, attributeshape, attributeshape.Name)
	return attributeshape
}

// UnstageVoid removes attributeshape off the model stage
func (attributeshape *AttributeShape) UnstageVoid(stage *Stage) {
	attributeshape.Unstage(stage)
}

func (attributeshape *AttributeShape) StageVoid(stage *Stage) {
	attributeshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (attributeshape *AttributeShape) GetName() (res string) {
	if attributeshape == nil {
		return ""
	}
	return attributeshape.Name
}

// for satisfaction of GongStruct interface
func (attributeshape *AttributeShape) SetName(name string) {
	attributeshape.Name = name
}

// Stage puts classdiagram to the model stage
func (classdiagram *Classdiagram) Stage(stage *Stage) *Classdiagram {
	__gong__stage(stage.Classdiagrams, stage.Classdiagram_stagedOrder, stage.Classdiagram_orderStaged, &stage.ClassdiagramOrder, stage.Classdiagrams_mapString, classdiagram, classdiagram.Name)
	return classdiagram
}

// StagePreserveOrder puts classdiagram to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ClassdiagramOrder
// - update stage.ClassdiagramOrder accordingly
func (classdiagram *Classdiagram) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Classdiagrams, stage.Classdiagram_stagedOrder, stage.Classdiagram_orderStaged, &stage.ClassdiagramOrder, stage.Classdiagrams_mapString, classdiagram, order, classdiagram.Name)
}

// Unstage removes classdiagram off the model stage
func (classdiagram *Classdiagram) Unstage(stage *Stage) *Classdiagram {
	__gong__unstage(stage.Classdiagrams, stage.Classdiagrams_mapString, classdiagram, classdiagram.Name)
	return classdiagram
}

// UnstageVoid removes classdiagram off the model stage
func (classdiagram *Classdiagram) UnstageVoid(stage *Stage) {
	classdiagram.Unstage(stage)
}

func (classdiagram *Classdiagram) StageVoid(stage *Stage) {
	classdiagram.Stage(stage)
}

// for satisfaction of GongStruct interface
func (classdiagram *Classdiagram) GetName() (res string) {
	if classdiagram == nil {
		return ""
	}
	return classdiagram.Name
}

// for satisfaction of GongStruct interface
func (classdiagram *Classdiagram) SetName(name string) {
	classdiagram.Name = name
}

// Stage puts diagrampackage to the model stage
func (diagrampackage *DiagramPackage) Stage(stage *Stage) *DiagramPackage {
	__gong__stage(stage.DiagramPackages, stage.DiagramPackage_stagedOrder, stage.DiagramPackage_orderStaged, &stage.DiagramPackageOrder, stage.DiagramPackages_mapString, diagrampackage, diagrampackage.Name)
	return diagrampackage
}

// StagePreserveOrder puts diagrampackage to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramPackageOrder
// - update stage.DiagramPackageOrder accordingly
func (diagrampackage *DiagramPackage) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramPackages, stage.DiagramPackage_stagedOrder, stage.DiagramPackage_orderStaged, &stage.DiagramPackageOrder, stage.DiagramPackages_mapString, diagrampackage, order, diagrampackage.Name)
}

// Unstage removes diagrampackage off the model stage
func (diagrampackage *DiagramPackage) Unstage(stage *Stage) *DiagramPackage {
	__gong__unstage(stage.DiagramPackages, stage.DiagramPackages_mapString, diagrampackage, diagrampackage.Name)
	return diagrampackage
}

// UnstageVoid removes diagrampackage off the model stage
func (diagrampackage *DiagramPackage) UnstageVoid(stage *Stage) {
	diagrampackage.Unstage(stage)
}

func (diagrampackage *DiagramPackage) StageVoid(stage *Stage) {
	diagrampackage.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagrampackage *DiagramPackage) GetName() (res string) {
	if diagrampackage == nil {
		return ""
	}
	return diagrampackage.Name
}

// for satisfaction of GongStruct interface
func (diagrampackage *DiagramPackage) SetName(name string) {
	diagrampackage.Name = name
}

// Stage puts gongenumshape to the model stage
func (gongenumshape *GongEnumShape) Stage(stage *Stage) *GongEnumShape {
	__gong__stage(stage.GongEnumShapes, stage.GongEnumShape_stagedOrder, stage.GongEnumShape_orderStaged, &stage.GongEnumShapeOrder, stage.GongEnumShapes_mapString, gongenumshape, gongenumshape.Name)
	return gongenumshape
}

// StagePreserveOrder puts gongenumshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongEnumShapeOrder
// - update stage.GongEnumShapeOrder accordingly
func (gongenumshape *GongEnumShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongEnumShapes, stage.GongEnumShape_stagedOrder, stage.GongEnumShape_orderStaged, &stage.GongEnumShapeOrder, stage.GongEnumShapes_mapString, gongenumshape, order, gongenumshape.Name)
}

// Unstage removes gongenumshape off the model stage
func (gongenumshape *GongEnumShape) Unstage(stage *Stage) *GongEnumShape {
	__gong__unstage(stage.GongEnumShapes, stage.GongEnumShapes_mapString, gongenumshape, gongenumshape.Name)
	return gongenumshape
}

// UnstageVoid removes gongenumshape off the model stage
func (gongenumshape *GongEnumShape) UnstageVoid(stage *Stage) {
	gongenumshape.Unstage(stage)
}

func (gongenumshape *GongEnumShape) StageVoid(stage *Stage) {
	gongenumshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gongenumshape *GongEnumShape) GetName() (res string) {
	if gongenumshape == nil {
		return ""
	}
	return gongenumshape.Name
}

// for satisfaction of GongStruct interface
func (gongenumshape *GongEnumShape) SetName(name string) {
	gongenumshape.Name = name
}

// Stage puts gongenumvalueshape to the model stage
func (gongenumvalueshape *GongEnumValueShape) Stage(stage *Stage) *GongEnumValueShape {
	__gong__stage(stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder, stage.GongEnumValueShape_orderStaged, &stage.GongEnumValueShapeOrder, stage.GongEnumValueShapes_mapString, gongenumvalueshape, gongenumvalueshape.Name)
	return gongenumvalueshape
}

// StagePreserveOrder puts gongenumvalueshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongEnumValueShapeOrder
// - update stage.GongEnumValueShapeOrder accordingly
func (gongenumvalueshape *GongEnumValueShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder, stage.GongEnumValueShape_orderStaged, &stage.GongEnumValueShapeOrder, stage.GongEnumValueShapes_mapString, gongenumvalueshape, order, gongenumvalueshape.Name)
}

// Unstage removes gongenumvalueshape off the model stage
func (gongenumvalueshape *GongEnumValueShape) Unstage(stage *Stage) *GongEnumValueShape {
	__gong__unstage(stage.GongEnumValueShapes, stage.GongEnumValueShapes_mapString, gongenumvalueshape, gongenumvalueshape.Name)
	return gongenumvalueshape
}

// UnstageVoid removes gongenumvalueshape off the model stage
func (gongenumvalueshape *GongEnumValueShape) UnstageVoid(stage *Stage) {
	gongenumvalueshape.Unstage(stage)
}

func (gongenumvalueshape *GongEnumValueShape) StageVoid(stage *Stage) {
	gongenumvalueshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gongenumvalueshape *GongEnumValueShape) GetName() (res string) {
	if gongenumvalueshape == nil {
		return ""
	}
	return gongenumvalueshape.Name
}

// for satisfaction of GongStruct interface
func (gongenumvalueshape *GongEnumValueShape) SetName(name string) {
	gongenumvalueshape.Name = name
}

// Stage puts gonginterfacemethodshape to the model stage
func (gonginterfacemethodshape *GongInterfaceMethodShape) Stage(stage *Stage) *GongInterfaceMethodShape {
	__gong__stage(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder, stage.GongInterfaceMethodShape_orderStaged, &stage.GongInterfaceMethodShapeOrder, stage.GongInterfaceMethodShapes_mapString, gonginterfacemethodshape, gonginterfacemethodshape.Name)
	return gonginterfacemethodshape
}

// StagePreserveOrder puts gonginterfacemethodshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongInterfaceMethodShapeOrder
// - update stage.GongInterfaceMethodShapeOrder accordingly
func (gonginterfacemethodshape *GongInterfaceMethodShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder, stage.GongInterfaceMethodShape_orderStaged, &stage.GongInterfaceMethodShapeOrder, stage.GongInterfaceMethodShapes_mapString, gonginterfacemethodshape, order, gonginterfacemethodshape.Name)
}

// Unstage removes gonginterfacemethodshape off the model stage
func (gonginterfacemethodshape *GongInterfaceMethodShape) Unstage(stage *Stage) *GongInterfaceMethodShape {
	__gong__unstage(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShapes_mapString, gonginterfacemethodshape, gonginterfacemethodshape.Name)
	return gonginterfacemethodshape
}

// UnstageVoid removes gonginterfacemethodshape off the model stage
func (gonginterfacemethodshape *GongInterfaceMethodShape) UnstageVoid(stage *Stage) {
	gonginterfacemethodshape.Unstage(stage)
}

func (gonginterfacemethodshape *GongInterfaceMethodShape) StageVoid(stage *Stage) {
	gonginterfacemethodshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gonginterfacemethodshape *GongInterfaceMethodShape) GetName() (res string) {
	if gonginterfacemethodshape == nil {
		return ""
	}
	return gonginterfacemethodshape.Name
}

// for satisfaction of GongStruct interface
func (gonginterfacemethodshape *GongInterfaceMethodShape) SetName(name string) {
	gonginterfacemethodshape.Name = name
}

// Stage puts gonginterfaceshape to the model stage
func (gonginterfaceshape *GongInterfaceShape) Stage(stage *Stage) *GongInterfaceShape {
	__gong__stage(stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder, stage.GongInterfaceShape_orderStaged, &stage.GongInterfaceShapeOrder, stage.GongInterfaceShapes_mapString, gonginterfaceshape, gonginterfaceshape.Name)
	return gonginterfaceshape
}

// StagePreserveOrder puts gonginterfaceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongInterfaceShapeOrder
// - update stage.GongInterfaceShapeOrder accordingly
func (gonginterfaceshape *GongInterfaceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder, stage.GongInterfaceShape_orderStaged, &stage.GongInterfaceShapeOrder, stage.GongInterfaceShapes_mapString, gonginterfaceshape, order, gonginterfaceshape.Name)
}

// Unstage removes gonginterfaceshape off the model stage
func (gonginterfaceshape *GongInterfaceShape) Unstage(stage *Stage) *GongInterfaceShape {
	__gong__unstage(stage.GongInterfaceShapes, stage.GongInterfaceShapes_mapString, gonginterfaceshape, gonginterfaceshape.Name)
	return gonginterfaceshape
}

// UnstageVoid removes gonginterfaceshape off the model stage
func (gonginterfaceshape *GongInterfaceShape) UnstageVoid(stage *Stage) {
	gonginterfaceshape.Unstage(stage)
}

func (gonginterfaceshape *GongInterfaceShape) StageVoid(stage *Stage) {
	gonginterfaceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gonginterfaceshape *GongInterfaceShape) GetName() (res string) {
	if gonginterfaceshape == nil {
		return ""
	}
	return gonginterfaceshape.Name
}

// for satisfaction of GongStruct interface
func (gonginterfaceshape *GongInterfaceShape) SetName(name string) {
	gonginterfaceshape.Name = name
}

// Stage puts gongnotelinkshape to the model stage
func (gongnotelinkshape *GongNoteLinkShape) Stage(stage *Stage) *GongNoteLinkShape {
	__gong__stage(stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder, stage.GongNoteLinkShape_orderStaged, &stage.GongNoteLinkShapeOrder, stage.GongNoteLinkShapes_mapString, gongnotelinkshape, gongnotelinkshape.Name)
	return gongnotelinkshape
}

// StagePreserveOrder puts gongnotelinkshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongNoteLinkShapeOrder
// - update stage.GongNoteLinkShapeOrder accordingly
func (gongnotelinkshape *GongNoteLinkShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder, stage.GongNoteLinkShape_orderStaged, &stage.GongNoteLinkShapeOrder, stage.GongNoteLinkShapes_mapString, gongnotelinkshape, order, gongnotelinkshape.Name)
}

// Unstage removes gongnotelinkshape off the model stage
func (gongnotelinkshape *GongNoteLinkShape) Unstage(stage *Stage) *GongNoteLinkShape {
	__gong__unstage(stage.GongNoteLinkShapes, stage.GongNoteLinkShapes_mapString, gongnotelinkshape, gongnotelinkshape.Name)
	return gongnotelinkshape
}

// UnstageVoid removes gongnotelinkshape off the model stage
func (gongnotelinkshape *GongNoteLinkShape) UnstageVoid(stage *Stage) {
	gongnotelinkshape.Unstage(stage)
}

func (gongnotelinkshape *GongNoteLinkShape) StageVoid(stage *Stage) {
	gongnotelinkshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gongnotelinkshape *GongNoteLinkShape) GetName() (res string) {
	if gongnotelinkshape == nil {
		return ""
	}
	return gongnotelinkshape.Name
}

// for satisfaction of GongStruct interface
func (gongnotelinkshape *GongNoteLinkShape) SetName(name string) {
	gongnotelinkshape.Name = name
}

// Stage puts gongnoteshape to the model stage
func (gongnoteshape *GongNoteShape) Stage(stage *Stage) *GongNoteShape {
	__gong__stage(stage.GongNoteShapes, stage.GongNoteShape_stagedOrder, stage.GongNoteShape_orderStaged, &stage.GongNoteShapeOrder, stage.GongNoteShapes_mapString, gongnoteshape, gongnoteshape.Name)
	return gongnoteshape
}

// StagePreserveOrder puts gongnoteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongNoteShapeOrder
// - update stage.GongNoteShapeOrder accordingly
func (gongnoteshape *GongNoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongNoteShapes, stage.GongNoteShape_stagedOrder, stage.GongNoteShape_orderStaged, &stage.GongNoteShapeOrder, stage.GongNoteShapes_mapString, gongnoteshape, order, gongnoteshape.Name)
}

// Unstage removes gongnoteshape off the model stage
func (gongnoteshape *GongNoteShape) Unstage(stage *Stage) *GongNoteShape {
	__gong__unstage(stage.GongNoteShapes, stage.GongNoteShapes_mapString, gongnoteshape, gongnoteshape.Name)
	return gongnoteshape
}

// UnstageVoid removes gongnoteshape off the model stage
func (gongnoteshape *GongNoteShape) UnstageVoid(stage *Stage) {
	gongnoteshape.Unstage(stage)
}

func (gongnoteshape *GongNoteShape) StageVoid(stage *Stage) {
	gongnoteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gongnoteshape *GongNoteShape) GetName() (res string) {
	if gongnoteshape == nil {
		return ""
	}
	return gongnoteshape.Name
}

// for satisfaction of GongStruct interface
func (gongnoteshape *GongNoteShape) SetName(name string) {
	gongnoteshape.Name = name
}

// Stage puts gongstructshape to the model stage
func (gongstructshape *GongStructShape) Stage(stage *Stage) *GongStructShape {
	__gong__stage(stage.GongStructShapes, stage.GongStructShape_stagedOrder, stage.GongStructShape_orderStaged, &stage.GongStructShapeOrder, stage.GongStructShapes_mapString, gongstructshape, gongstructshape.Name)
	return gongstructshape
}

// StagePreserveOrder puts gongstructshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GongStructShapeOrder
// - update stage.GongStructShapeOrder accordingly
func (gongstructshape *GongStructShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GongStructShapes, stage.GongStructShape_stagedOrder, stage.GongStructShape_orderStaged, &stage.GongStructShapeOrder, stage.GongStructShapes_mapString, gongstructshape, order, gongstructshape.Name)
}

// Unstage removes gongstructshape off the model stage
func (gongstructshape *GongStructShape) Unstage(stage *Stage) *GongStructShape {
	__gong__unstage(stage.GongStructShapes, stage.GongStructShapes_mapString, gongstructshape, gongstructshape.Name)
	return gongstructshape
}

// UnstageVoid removes gongstructshape off the model stage
func (gongstructshape *GongStructShape) UnstageVoid(stage *Stage) {
	gongstructshape.Unstage(stage)
}

func (gongstructshape *GongStructShape) StageVoid(stage *Stage) {
	gongstructshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gongstructshape *GongStructShape) GetName() (res string) {
	if gongstructshape == nil {
		return ""
	}
	return gongstructshape.Name
}

// for satisfaction of GongStruct interface
func (gongstructshape *GongStructShape) SetName(name string) {
	gongstructshape.Name = name
}

// Stage puts implementslinkshape to the model stage
func (implementslinkshape *ImplementsLinkShape) Stage(stage *Stage) *ImplementsLinkShape {
	__gong__stage(stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder, stage.ImplementsLinkShape_orderStaged, &stage.ImplementsLinkShapeOrder, stage.ImplementsLinkShapes_mapString, implementslinkshape, implementslinkshape.Name)
	return implementslinkshape
}

// StagePreserveOrder puts implementslinkshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ImplementsLinkShapeOrder
// - update stage.ImplementsLinkShapeOrder accordingly
func (implementslinkshape *ImplementsLinkShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder, stage.ImplementsLinkShape_orderStaged, &stage.ImplementsLinkShapeOrder, stage.ImplementsLinkShapes_mapString, implementslinkshape, order, implementslinkshape.Name)
}

// Unstage removes implementslinkshape off the model stage
func (implementslinkshape *ImplementsLinkShape) Unstage(stage *Stage) *ImplementsLinkShape {
	__gong__unstage(stage.ImplementsLinkShapes, stage.ImplementsLinkShapes_mapString, implementslinkshape, implementslinkshape.Name)
	return implementslinkshape
}

// UnstageVoid removes implementslinkshape off the model stage
func (implementslinkshape *ImplementsLinkShape) UnstageVoid(stage *Stage) {
	implementslinkshape.Unstage(stage)
}

func (implementslinkshape *ImplementsLinkShape) StageVoid(stage *Stage) {
	implementslinkshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (implementslinkshape *ImplementsLinkShape) GetName() (res string) {
	if implementslinkshape == nil {
		return ""
	}
	return implementslinkshape.Name
}

// for satisfaction of GongStruct interface
func (implementslinkshape *ImplementsLinkShape) SetName(name string) {
	implementslinkshape.Name = name
}

// Stage puts linkshape to the model stage
func (linkshape *LinkShape) Stage(stage *Stage) *LinkShape {
	__gong__stage(stage.LinkShapes, stage.LinkShape_stagedOrder, stage.LinkShape_orderStaged, &stage.LinkShapeOrder, stage.LinkShapes_mapString, linkshape, linkshape.Name)
	return linkshape
}

// StagePreserveOrder puts linkshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LinkShapeOrder
// - update stage.LinkShapeOrder accordingly
func (linkshape *LinkShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.LinkShapes, stage.LinkShape_stagedOrder, stage.LinkShape_orderStaged, &stage.LinkShapeOrder, stage.LinkShapes_mapString, linkshape, order, linkshape.Name)
}

// Unstage removes linkshape off the model stage
func (linkshape *LinkShape) Unstage(stage *Stage) *LinkShape {
	__gong__unstage(stage.LinkShapes, stage.LinkShapes_mapString, linkshape, linkshape.Name)
	return linkshape
}

// UnstageVoid removes linkshape off the model stage
func (linkshape *LinkShape) UnstageVoid(stage *Stage) {
	linkshape.Unstage(stage)
}

func (linkshape *LinkShape) StageVoid(stage *Stage) {
	linkshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (linkshape *LinkShape) GetName() (res string) {
	if linkshape == nil {
		return ""
	}
	return linkshape.Name
}

// for satisfaction of GongStruct interface
func (linkshape *LinkShape) SetName(name string) {
	linkshape.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.AttributeShapes, &stage.AttributeShapes_mapString, &stage.AttributeShape_stagedOrder, &stage.AttributeShapeOrder)

	__gong__resetStageType(&stage.Classdiagrams, &stage.Classdiagrams_mapString, &stage.Classdiagram_stagedOrder, &stage.ClassdiagramOrder)

	__gong__resetStageType(&stage.DiagramPackages, &stage.DiagramPackages_mapString, &stage.DiagramPackage_stagedOrder, &stage.DiagramPackageOrder)

	__gong__resetStageType(&stage.GongEnumShapes, &stage.GongEnumShapes_mapString, &stage.GongEnumShape_stagedOrder, &stage.GongEnumShapeOrder)

	__gong__resetStageType(&stage.GongEnumValueShapes, &stage.GongEnumValueShapes_mapString, &stage.GongEnumValueShape_stagedOrder, &stage.GongEnumValueShapeOrder)

	__gong__resetStageType(&stage.GongInterfaceMethodShapes, &stage.GongInterfaceMethodShapes_mapString, &stage.GongInterfaceMethodShape_stagedOrder, &stage.GongInterfaceMethodShapeOrder)

	__gong__resetStageType(&stage.GongInterfaceShapes, &stage.GongInterfaceShapes_mapString, &stage.GongInterfaceShape_stagedOrder, &stage.GongInterfaceShapeOrder)

	__gong__resetStageType(&stage.GongNoteLinkShapes, &stage.GongNoteLinkShapes_mapString, &stage.GongNoteLinkShape_stagedOrder, &stage.GongNoteLinkShapeOrder)

	__gong__resetStageType(&stage.GongNoteShapes, &stage.GongNoteShapes_mapString, &stage.GongNoteShape_stagedOrder, &stage.GongNoteShapeOrder)

	__gong__resetStageType(&stage.GongStructShapes, &stage.GongStructShapes_mapString, &stage.GongStructShape_stagedOrder, &stage.GongStructShapeOrder)

	__gong__resetStageType(&stage.ImplementsLinkShapes, &stage.ImplementsLinkShapes_mapString, &stage.ImplementsLinkShape_stagedOrder, &stage.ImplementsLinkShapeOrder)

	__gong__resetStageType(&stage.LinkShapes, &stage.LinkShapes_mapString, &stage.LinkShape_stagedOrder, &stage.LinkShapeOrder)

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
	case *AttributeShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Classdiagram:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramPackage:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongEnumShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongEnumValueShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongInterfaceMethodShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongInterfaceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongNoteLinkShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongNoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GongStructShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ImplementsLinkShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *LinkShape:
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
func (AttributeShape) GongGetAssociationName() any {
	return &AttributeShape{
	}
}

func (Classdiagram) GongGetAssociationName() any {
	return &Classdiagram{
			GongStructShapes: []*GongStructShape{{Name: "GongStructShapes"}},
			GongInterfaceShapes: []*GongInterfaceShape{{Name: "GongInterfaceShapes"}},
			GongEnumShapes: []*GongEnumShape{{Name: "GongEnumShapes"}},
			GongNoteShapes: []*GongNoteShape{{Name: "GongNoteShapes"}},
	}
}

func (DiagramPackage) GongGetAssociationName() any {
	return &DiagramPackage{
			Classdiagrams: []*Classdiagram{{Name: "Classdiagrams"}},
			SelectedClassdiagram: &Classdiagram{Name: "SelectedClassdiagram"},
	}
}

func (GongEnumShape) GongGetAssociationName() any {
	return &GongEnumShape{
			GongEnumValueShapes: []*GongEnumValueShape{{Name: "GongEnumValueShapes"}},
	}
}

func (GongEnumValueShape) GongGetAssociationName() any {
	return &GongEnumValueShape{
	}
}

func (GongInterfaceMethodShape) GongGetAssociationName() any {
	return &GongInterfaceMethodShape{
	}
}

func (GongInterfaceShape) GongGetAssociationName() any {
	return &GongInterfaceShape{
			GongInterfaceMethodShapes: []*GongInterfaceMethodShape{{Name: "GongInterfaceMethodShapes"}},
	}
}

func (GongNoteLinkShape) GongGetAssociationName() any {
	return &GongNoteLinkShape{
	}
}

func (GongNoteShape) GongGetAssociationName() any {
	return &GongNoteShape{
			GongNoteLinkShapes: []*GongNoteLinkShape{{Name: "GongNoteLinkShapes"}},
	}
}

func (GongStructShape) GongGetAssociationName() any {
	return &GongStructShape{
			AttributeShapes: []*AttributeShape{{Name: "AttributeShapes"}},
			LinkShapes: []*LinkShape{{Name: "LinkShapes"}},
			ImplementsLinkShapes: []*ImplementsLinkShape{{Name: "ImplementsLinkShapes"}},
	}
}

func (ImplementsLinkShape) GongGetAssociationName() any {
	return &ImplementsLinkShape{
	}
}

func (LinkShape) GongGetAssociationName() any {
	return &LinkShape{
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
	// reverse maps of direct associations of AttributeShape
	case AttributeShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Classdiagram
	case Classdiagram:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramPackage
	case DiagramPackage:
		switch fieldname {
		// insertion point for per direct association field
		case "SelectedClassdiagram":
			res := make(map[*Classdiagram][]*DiagramPackage)
			for diagrampackage := range stage.DiagramPackages {
				if diagrampackage.SelectedClassdiagram != nil {
					classdiagram_ := diagrampackage.SelectedClassdiagram
					var diagrampackages []*DiagramPackage
					_, ok := res[classdiagram_]
					if ok {
						diagrampackages = res[classdiagram_]
					} else {
						diagrampackages = make([]*DiagramPackage, 0)
					}
					diagrampackages = append(diagrampackages, diagrampackage)
					res[classdiagram_] = diagrampackages
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GongEnumShape
	case GongEnumShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongEnumValueShape
	case GongEnumValueShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongInterfaceMethodShape
	case GongInterfaceMethodShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongInterfaceShape
	case GongInterfaceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongNoteLinkShape
	case GongNoteLinkShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongNoteShape
	case GongNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongStructShape
	case GongStructShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ImplementsLinkShape
	case ImplementsLinkShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LinkShape
	case LinkShape:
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
	// reverse maps of direct associations of AttributeShape
	case AttributeShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Classdiagram
	case Classdiagram:
		switch fieldname {
		// insertion point for per direct association field
		case "GongStructShapes":
			res := make(map[*GongStructShape][]*Classdiagram)
			for classdiagram := range stage.Classdiagrams {
				for _, gongstructshape_ := range classdiagram.GongStructShapes {
					res[gongstructshape_] = append(res[gongstructshape_], classdiagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "GongInterfaceShapes":
			res := make(map[*GongInterfaceShape][]*Classdiagram)
			for classdiagram := range stage.Classdiagrams {
				for _, gonginterfaceshape_ := range classdiagram.GongInterfaceShapes {
					res[gonginterfaceshape_] = append(res[gonginterfaceshape_], classdiagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "GongEnumShapes":
			res := make(map[*GongEnumShape][]*Classdiagram)
			for classdiagram := range stage.Classdiagrams {
				for _, gongenumshape_ := range classdiagram.GongEnumShapes {
					res[gongenumshape_] = append(res[gongenumshape_], classdiagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "GongNoteShapes":
			res := make(map[*GongNoteShape][]*Classdiagram)
			for classdiagram := range stage.Classdiagrams {
				for _, gongnoteshape_ := range classdiagram.GongNoteShapes {
					res[gongnoteshape_] = append(res[gongnoteshape_], classdiagram)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramPackage
	case DiagramPackage:
		switch fieldname {
		// insertion point for per direct association field
		case "Classdiagrams":
			res := make(map[*Classdiagram][]*DiagramPackage)
			for diagrampackage := range stage.DiagramPackages {
				for _, classdiagram_ := range diagrampackage.Classdiagrams {
					res[classdiagram_] = append(res[classdiagram_], diagrampackage)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GongEnumShape
	case GongEnumShape:
		switch fieldname {
		// insertion point for per direct association field
		case "GongEnumValueShapes":
			res := make(map[*GongEnumValueShape][]*GongEnumShape)
			for gongenumshape := range stage.GongEnumShapes {
				for _, gongenumvalueshape_ := range gongenumshape.GongEnumValueShapes {
					res[gongenumvalueshape_] = append(res[gongenumvalueshape_], gongenumshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GongEnumValueShape
	case GongEnumValueShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongInterfaceMethodShape
	case GongInterfaceMethodShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongInterfaceShape
	case GongInterfaceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "GongInterfaceMethodShapes":
			res := make(map[*GongInterfaceMethodShape][]*GongInterfaceShape)
			for gonginterfaceshape := range stage.GongInterfaceShapes {
				for _, gonginterfacemethodshape_ := range gonginterfaceshape.GongInterfaceMethodShapes {
					res[gonginterfacemethodshape_] = append(res[gonginterfacemethodshape_], gonginterfaceshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GongNoteLinkShape
	case GongNoteLinkShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GongNoteShape
	case GongNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "GongNoteLinkShapes":
			res := make(map[*GongNoteLinkShape][]*GongNoteShape)
			for gongnoteshape := range stage.GongNoteShapes {
				for _, gongnotelinkshape_ := range gongnoteshape.GongNoteLinkShapes {
					res[gongnotelinkshape_] = append(res[gongnotelinkshape_], gongnoteshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GongStructShape
	case GongStructShape:
		switch fieldname {
		// insertion point for per direct association field
		case "AttributeShapes":
			res := make(map[*AttributeShape][]*GongStructShape)
			for gongstructshape := range stage.GongStructShapes {
				for _, attributeshape_ := range gongstructshape.AttributeShapes {
					res[attributeshape_] = append(res[attributeshape_], gongstructshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "LinkShapes":
			res := make(map[*LinkShape][]*GongStructShape)
			for gongstructshape := range stage.GongStructShapes {
				for _, linkshape_ := range gongstructshape.LinkShapes {
					res[linkshape_] = append(res[linkshape_], gongstructshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ImplementsLinkShapes":
			res := make(map[*ImplementsLinkShape][]*GongStructShape)
			for gongstructshape := range stage.GongStructShapes {
				for _, implementslinkshape_ := range gongstructshape.ImplementsLinkShapes {
					res[implementslinkshape_] = append(res[implementslinkshape_], gongstructshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ImplementsLinkShape
	case ImplementsLinkShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LinkShape
	case LinkShape:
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
func (*AttributeShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongStructShape",
			Fieldname: "AttributeShapes",
		},
	}
}

func (*Classdiagram) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramPackage",
			Fieldname: "Classdiagrams",
		},
	}
}

func (*DiagramPackage) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*GongEnumShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Classdiagram",
			Fieldname: "GongEnumShapes",
		},
	}
}

func (*GongEnumValueShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongEnumShape",
			Fieldname: "GongEnumValueShapes",
		},
	}
}

func (*GongInterfaceMethodShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongInterfaceShape",
			Fieldname: "GongInterfaceMethodShapes",
		},
	}
}

func (*GongInterfaceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Classdiagram",
			Fieldname: "GongInterfaceShapes",
		},
	}
}

func (*GongNoteLinkShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongNoteShape",
			Fieldname: "GongNoteLinkShapes",
		},
	}
}

func (*GongNoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Classdiagram",
			Fieldname: "GongNoteShapes",
		},
	}
}

func (*GongStructShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Classdiagram",
			Fieldname: "GongStructShapes",
		},
	}
}

func (*ImplementsLinkShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongStructShape",
			Fieldname: "ImplementsLinkShapes",
		},
	}
}

func (*LinkShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GongStructShape",
			Fieldname: "LinkShapes",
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
func (attributeshape *AttributeShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:               "FieldTypeAsString",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Structname",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Fieldtypename",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (classdiagram *Classdiagram) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "IsIncludedInStaticWebSite",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "GongStructShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongStructShape",
		},
		{
			Name:                 "GongInterfaceShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongInterfaceShape",
		},
		{
			Name:                 "GongEnumShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongEnumShape",
		},
		{
			Name:                 "GongNoteShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongNoteShape",
		},
		{
			Name:               "ShowNbInstances",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowMultiplicity",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowLinkNames",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsInRenameMode",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NodeGongStructsIsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NodeGongStructNodeExpansion",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "NodeGongInterfacesIsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NodeGongInterfaceNodeExpansion",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "NodeGongEnumsIsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NodeGongEnumNodeExpansion",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "NodeGongNotesIsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "NodeGongNoteNodeExpansion",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (diagrampackage *DiagramPackage) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Path",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "GongModelPath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Classdiagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Classdiagram",
		},
		{
			Name:                 "SelectedClassdiagram",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Classdiagram",
		},
		{
			Name:               "AbsolutePathToDiagramPackage",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (gongenumshape *GongEnumShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:                 "GongEnumValueShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongEnumValueShape",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gongenumvalueshape *GongEnumValueShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gonginterfacemethodshape *GongInterfaceMethodShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Signature",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gonginterfaceshape *GongInterfaceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:                 "GongInterfaceMethodShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongInterfaceMethodShape",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gongnotelinkshape *GongNoteLinkShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "NoteShapeLinkType",
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gongnoteshape *GongNoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "Body",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "BodyHTML",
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
			Name:               "Matched",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "GongNoteLinkShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GongNoteLinkShape",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (gongstructshape *GongStructShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:                 "AttributeShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AttributeShape",
		},
		{
			Name:                 "LinkShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "LinkShape",
		},
		{
			Name:                 "ImplementsLinkShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ImplementsLinkShape",
		},
		{
			Name:               "IsSelected",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (implementslinkshape *ImplementsLinkShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:               "InterfaceIdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (linkshape *LinkShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:               "FieldTypeIdentifierMeta",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:               "FieldOffsetX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FieldOffsetY",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "TargetMultiplicity",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MultiplicityType",
		},
		{
			Name:               "TargetMultiplicityOffsetX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "TargetMultiplicityOffsetY",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "SourceMultiplicity",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MultiplicityType",
		},
		{
			Name:               "SourceMultiplicityOffsetX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "SourceMultiplicityOffsetY",
			GongFieldValueType: GongFieldValueTypeFloat,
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
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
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
func (attributeshape *AttributeShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = attributeshape.Name
	case "FieldTypeAsString":
		res.valueString = attributeshape.FieldTypeAsString
	case "Structname":
		res.valueString = attributeshape.Structname
	case "Fieldtypename":
		res.valueString = attributeshape.Fieldtypename
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", attributeshape.IsHidden)
		res.valueBool = attributeshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (classdiagram *Classdiagram) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = classdiagram.Name
	case "Description":
		res.valueString = classdiagram.Description
	case "IsIncludedInStaticWebSite":
		res.valueString = fmt.Sprintf("%t", classdiagram.IsIncludedInStaticWebSite)
		res.valueBool = classdiagram.IsIncludedInStaticWebSite
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GongStructShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range classdiagram.GongStructShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "GongInterfaceShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range classdiagram.GongInterfaceShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "GongEnumShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range classdiagram.GongEnumShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "GongNoteShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range classdiagram.GongNoteShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ShowNbInstances":
		res.valueString = fmt.Sprintf("%t", classdiagram.ShowNbInstances)
		res.valueBool = classdiagram.ShowNbInstances
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowMultiplicity":
		res.valueString = fmt.Sprintf("%t", classdiagram.ShowMultiplicity)
		res.valueBool = classdiagram.ShowMultiplicity
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowLinkNames":
		res.valueString = fmt.Sprintf("%t", classdiagram.ShowLinkNames)
		res.valueBool = classdiagram.ShowLinkNames
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInRenameMode":
		res.valueString = fmt.Sprintf("%t", classdiagram.IsInRenameMode)
		res.valueBool = classdiagram.IsInRenameMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", classdiagram.IsExpanded)
		res.valueBool = classdiagram.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NodeGongStructsIsExpanded":
		res.valueString = fmt.Sprintf("%t", classdiagram.NodeGongStructsIsExpanded)
		res.valueBool = classdiagram.NodeGongStructsIsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NodeGongStructNodeExpansion":
		res.valueString = classdiagram.NodeGongStructNodeExpansion
	case "NodeGongInterfacesIsExpanded":
		res.valueString = fmt.Sprintf("%t", classdiagram.NodeGongInterfacesIsExpanded)
		res.valueBool = classdiagram.NodeGongInterfacesIsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NodeGongInterfaceNodeExpansion":
		res.valueString = classdiagram.NodeGongInterfaceNodeExpansion
	case "NodeGongEnumsIsExpanded":
		res.valueString = fmt.Sprintf("%t", classdiagram.NodeGongEnumsIsExpanded)
		res.valueBool = classdiagram.NodeGongEnumsIsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NodeGongEnumNodeExpansion":
		res.valueString = classdiagram.NodeGongEnumNodeExpansion
	case "NodeGongNotesIsExpanded":
		res.valueString = fmt.Sprintf("%t", classdiagram.NodeGongNotesIsExpanded)
		res.valueBool = classdiagram.NodeGongNotesIsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NodeGongNoteNodeExpansion":
		res.valueString = classdiagram.NodeGongNoteNodeExpansion
	}
	return
}

func (diagrampackage *DiagramPackage) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagrampackage.Name
	case "Path":
		res.valueString = diagrampackage.Path
	case "GongModelPath":
		res.valueString = diagrampackage.GongModelPath
	case "Classdiagrams":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrampackage.Classdiagrams {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SelectedClassdiagram":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagrampackage.SelectedClassdiagram != nil {
			res.valueString = diagrampackage.SelectedClassdiagram.Name
			res.ids = diagrampackage.SelectedClassdiagram.GongGetUUID(stage)
		}
	case "AbsolutePathToDiagramPackage":
		res.valueString = diagrampackage.AbsolutePathToDiagramPackage
	}
	return
}

func (gongenumshape *GongEnumShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gongenumshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", gongenumshape.X)
		res.valueFloat = gongenumshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", gongenumshape.Y)
		res.valueFloat = gongenumshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", gongenumshape.Width)
		res.valueFloat = gongenumshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", gongenumshape.Height)
		res.valueFloat = gongenumshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gongenumshape.IsHidden)
		res.valueBool = gongenumshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GongEnumValueShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gongenumshape.GongEnumValueShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", gongenumshape.IsExpanded)
		res.valueBool = gongenumshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gongenumvalueshape *GongEnumValueShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gongenumvalueshape.Name
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gongenumvalueshape.IsHidden)
		res.valueBool = gongenumvalueshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gonginterfacemethodshape *GongInterfaceMethodShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gonginterfacemethodshape.Name
	case "Signature":
		res.valueString = gonginterfacemethodshape.Signature
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gonginterfacemethodshape.IsHidden)
		res.valueBool = gonginterfacemethodshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gonginterfaceshape *GongInterfaceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gonginterfaceshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", gonginterfaceshape.X)
		res.valueFloat = gonginterfaceshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", gonginterfaceshape.Y)
		res.valueFloat = gonginterfaceshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", gonginterfaceshape.Width)
		res.valueFloat = gonginterfaceshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", gonginterfaceshape.Height)
		res.valueFloat = gonginterfaceshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gonginterfaceshape.IsHidden)
		res.valueBool = gonginterfaceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GongInterfaceMethodShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gonginterfaceshape.GongInterfaceMethodShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", gonginterfaceshape.IsExpanded)
		res.valueBool = gonginterfaceshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gongnotelinkshape *GongNoteLinkShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gongnotelinkshape.Name
	case "Identifier":
		res.valueString = gongnotelinkshape.Identifier
	case "Type":
		enum := gongnotelinkshape.Type
		res.valueString = enum.ToCodeString()
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gongnotelinkshape.IsHidden)
		res.valueBool = gongnotelinkshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gongnoteshape *GongNoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gongnoteshape.Name
	case "Identifier":
		res.valueString = gongnoteshape.Identifier
	case "Body":
		res.valueString = gongnoteshape.Body
	case "BodyHTML":
		res.valueString = gongnoteshape.BodyHTML
	case "X":
		res.valueString = fmt.Sprintf("%f", gongnoteshape.X)
		res.valueFloat = gongnoteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", gongnoteshape.Y)
		res.valueFloat = gongnoteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", gongnoteshape.Width)
		res.valueFloat = gongnoteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", gongnoteshape.Height)
		res.valueFloat = gongnoteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gongnoteshape.IsHidden)
		res.valueBool = gongnoteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Matched":
		res.valueString = fmt.Sprintf("%t", gongnoteshape.Matched)
		res.valueBool = gongnoteshape.Matched
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GongNoteLinkShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gongnoteshape.GongNoteLinkShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", gongnoteshape.IsExpanded)
		res.valueBool = gongnoteshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (gongstructshape *GongStructShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gongstructshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", gongstructshape.X)
		res.valueFloat = gongstructshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", gongstructshape.Y)
		res.valueFloat = gongstructshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", gongstructshape.Width)
		res.valueFloat = gongstructshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", gongstructshape.Height)
		res.valueFloat = gongstructshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", gongstructshape.IsHidden)
		res.valueBool = gongstructshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AttributeShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gongstructshape.AttributeShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "LinkShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gongstructshape.LinkShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ImplementsLinkShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range gongstructshape.ImplementsLinkShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSelected":
		res.valueString = fmt.Sprintf("%t", gongstructshape.IsSelected)
		res.valueBool = gongstructshape.IsSelected
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (implementslinkshape *ImplementsLinkShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = implementslinkshape.Name
	case "StartOrientation":
		enum := implementslinkshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", implementslinkshape.StartRatio)
		res.valueFloat = implementslinkshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndOrientation":
		enum := implementslinkshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", implementslinkshape.EndRatio)
		res.valueFloat = implementslinkshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", implementslinkshape.CornerOffsetRatio)
		res.valueFloat = implementslinkshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", implementslinkshape.IsHidden)
		res.valueBool = implementslinkshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (linkshape *LinkShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = linkshape.Name
	case "FieldOffsetX":
		res.valueString = fmt.Sprintf("%f", linkshape.FieldOffsetX)
		res.valueFloat = linkshape.FieldOffsetX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FieldOffsetY":
		res.valueString = fmt.Sprintf("%f", linkshape.FieldOffsetY)
		res.valueFloat = linkshape.FieldOffsetY
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "TargetMultiplicity":
		enum := linkshape.TargetMultiplicity
		res.valueString = enum.ToCodeString()
	case "TargetMultiplicityOffsetX":
		res.valueString = fmt.Sprintf("%f", linkshape.TargetMultiplicityOffsetX)
		res.valueFloat = linkshape.TargetMultiplicityOffsetX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "TargetMultiplicityOffsetY":
		res.valueString = fmt.Sprintf("%f", linkshape.TargetMultiplicityOffsetY)
		res.valueFloat = linkshape.TargetMultiplicityOffsetY
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "SourceMultiplicity":
		enum := linkshape.SourceMultiplicity
		res.valueString = enum.ToCodeString()
	case "SourceMultiplicityOffsetX":
		res.valueString = fmt.Sprintf("%f", linkshape.SourceMultiplicityOffsetX)
		res.valueFloat = linkshape.SourceMultiplicityOffsetX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "SourceMultiplicityOffsetY":
		res.valueString = fmt.Sprintf("%f", linkshape.SourceMultiplicityOffsetY)
		res.valueFloat = linkshape.SourceMultiplicityOffsetY
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "X":
		res.valueString = fmt.Sprintf("%f", linkshape.X)
		res.valueFloat = linkshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", linkshape.Y)
		res.valueFloat = linkshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := linkshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", linkshape.StartRatio)
		res.valueFloat = linkshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndOrientation":
		enum := linkshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", linkshape.EndRatio)
		res.valueFloat = linkshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", linkshape.CornerOffsetRatio)
		res.valueFloat = linkshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", linkshape.IsHidden)
		res.valueBool = linkshape.IsHidden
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
func (attributeshape *AttributeShape) GongGetGongstructName() string {
	return "AttributeShape"
}

func (classdiagram *Classdiagram) GongGetGongstructName() string {
	return "Classdiagram"
}

func (diagrampackage *DiagramPackage) GongGetGongstructName() string {
	return "DiagramPackage"
}

func (gongenumshape *GongEnumShape) GongGetGongstructName() string {
	return "GongEnumShape"
}

func (gongenumvalueshape *GongEnumValueShape) GongGetGongstructName() string {
	return "GongEnumValueShape"
}

func (gonginterfacemethodshape *GongInterfaceMethodShape) GongGetGongstructName() string {
	return "GongInterfaceMethodShape"
}

func (gonginterfaceshape *GongInterfaceShape) GongGetGongstructName() string {
	return "GongInterfaceShape"
}

func (gongnotelinkshape *GongNoteLinkShape) GongGetGongstructName() string {
	return "GongNoteLinkShape"
}

func (gongnoteshape *GongNoteShape) GongGetGongstructName() string {
	return "GongNoteShape"
}

func (gongstructshape *GongStructShape) GongGetGongstructName() string {
	return "GongStructShape"
}

func (implementslinkshape *ImplementsLinkShape) GongGetGongstructName() string {
	return "ImplementsLinkShape"
}

func (linkshape *LinkShape) GongGetGongstructName() string {
	return "LinkShape"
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
	__gong__rebuildMapString(stage.AttributeShapes, &stage.AttributeShapes_mapString)

	__gong__rebuildMapString(stage.Classdiagrams, &stage.Classdiagrams_mapString)

	__gong__rebuildMapString(stage.DiagramPackages, &stage.DiagramPackages_mapString)

	__gong__rebuildMapString(stage.GongEnumShapes, &stage.GongEnumShapes_mapString)

	__gong__rebuildMapString(stage.GongEnumValueShapes, &stage.GongEnumValueShapes_mapString)

	__gong__rebuildMapString(stage.GongInterfaceMethodShapes, &stage.GongInterfaceMethodShapes_mapString)

	__gong__rebuildMapString(stage.GongInterfaceShapes, &stage.GongInterfaceShapes_mapString)

	__gong__rebuildMapString(stage.GongNoteLinkShapes, &stage.GongNoteLinkShapes_mapString)

	__gong__rebuildMapString(stage.GongNoteShapes, &stage.GongNoteShapes_mapString)

	__gong__rebuildMapString(stage.GongStructShapes, &stage.GongStructShapes_mapString)

	__gong__rebuildMapString(stage.ImplementsLinkShapes, &stage.ImplementsLinkShapes_mapString)

	__gong__rebuildMapString(stage.LinkShapes, &stage.LinkShapes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

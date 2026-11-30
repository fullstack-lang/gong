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
	Astructs                map[*Astruct]struct{}
	Astructs_instance       map[*Astruct]*Astruct
	Astructs_mapString      map[string]*Astruct
	AstructOrder            uint
	Astruct_stagedOrder     map[*Astruct]uint
	Astruct_orderStaged     map[uint]*Astruct
	Astructs_reference      map[*Astruct]*Astruct
	Astructs_referenceOrder map[*Astruct]uint

	// insertion point for slice of pointers maps
	Astruct_Anarrayofb_reverseMap map[*Bstruct]*Astruct

	Astruct_Dstruct4s_reverseMap map[*Dstruct]*Astruct

	Astruct_Anarrayofa_reverseMap map[*Astruct]*Astruct

	Astruct_Anotherarrayofb_reverseMap map[*Bstruct]*Astruct

	Astruct_AnarrayofbUse_reverseMap map[*AstructBstructUse]*Astruct

	Astruct_Anarrayofb2Use_reverseMap map[*AstructBstruct2Use]*Astruct

	OnAfterAstructCreateCallback GongOnAfterCreateInterface[Astruct]
	OnAfterAstructUpdateCallback GongOnAfterUpdateInterface[Astruct]
	OnAfterAstructDeleteCallback GongOnAfterDeleteInterface[Astruct]

	AstructBstruct2Uses                map[*AstructBstruct2Use]struct{}
	AstructBstruct2Uses_instance       map[*AstructBstruct2Use]*AstructBstruct2Use
	AstructBstruct2Uses_mapString      map[string]*AstructBstruct2Use
	AstructBstruct2UseOrder            uint
	AstructBstruct2Use_stagedOrder     map[*AstructBstruct2Use]uint
	AstructBstruct2Use_orderStaged     map[uint]*AstructBstruct2Use
	AstructBstruct2Uses_reference      map[*AstructBstruct2Use]*AstructBstruct2Use
	AstructBstruct2Uses_referenceOrder map[*AstructBstruct2Use]uint

	// insertion point for slice of pointers maps
	OnAfterAstructBstruct2UseCreateCallback GongOnAfterCreateInterface[AstructBstruct2Use]
	OnAfterAstructBstruct2UseUpdateCallback GongOnAfterUpdateInterface[AstructBstruct2Use]
	OnAfterAstructBstruct2UseDeleteCallback GongOnAfterDeleteInterface[AstructBstruct2Use]

	AstructBstructUses                map[*AstructBstructUse]struct{}
	AstructBstructUses_instance       map[*AstructBstructUse]*AstructBstructUse
	AstructBstructUses_mapString      map[string]*AstructBstructUse
	AstructBstructUseOrder            uint
	AstructBstructUse_stagedOrder     map[*AstructBstructUse]uint
	AstructBstructUse_orderStaged     map[uint]*AstructBstructUse
	AstructBstructUses_reference      map[*AstructBstructUse]*AstructBstructUse
	AstructBstructUses_referenceOrder map[*AstructBstructUse]uint

	// insertion point for slice of pointers maps
	OnAfterAstructBstructUseCreateCallback GongOnAfterCreateInterface[AstructBstructUse]
	OnAfterAstructBstructUseUpdateCallback GongOnAfterUpdateInterface[AstructBstructUse]
	OnAfterAstructBstructUseDeleteCallback GongOnAfterDeleteInterface[AstructBstructUse]

	Bstructs                map[*Bstruct]struct{}
	Bstructs_instance       map[*Bstruct]*Bstruct
	Bstructs_mapString      map[string]*Bstruct
	BstructOrder            uint
	Bstruct_stagedOrder     map[*Bstruct]uint
	Bstruct_orderStaged     map[uint]*Bstruct
	Bstructs_reference      map[*Bstruct]*Bstruct
	Bstructs_referenceOrder map[*Bstruct]uint

	// insertion point for slice of pointers maps
	OnAfterBstructCreateCallback GongOnAfterCreateInterface[Bstruct]
	OnAfterBstructUpdateCallback GongOnAfterUpdateInterface[Bstruct]
	OnAfterBstructDeleteCallback GongOnAfterDeleteInterface[Bstruct]

	Dstructs                map[*Dstruct]struct{}
	Dstructs_instance       map[*Dstruct]*Dstruct
	Dstructs_mapString      map[string]*Dstruct
	DstructOrder            uint
	Dstruct_stagedOrder     map[*Dstruct]uint
	Dstruct_orderStaged     map[uint]*Dstruct
	Dstructs_reference      map[*Dstruct]*Dstruct
	Dstructs_referenceOrder map[*Dstruct]uint

	// insertion point for slice of pointers maps
	Dstruct_Anarrayofb_reverseMap map[*Bstruct]*Dstruct

	Dstruct_Gstructs_reverseMap map[*Gstruct]*Dstruct

	OnAfterDstructCreateCallback GongOnAfterCreateInterface[Dstruct]
	OnAfterDstructUpdateCallback GongOnAfterUpdateInterface[Dstruct]
	OnAfterDstructDeleteCallback GongOnAfterDeleteInterface[Dstruct]

	F0123456789012345678901234567890s                map[*F0123456789012345678901234567890]struct{}
	F0123456789012345678901234567890s_instance       map[*F0123456789012345678901234567890]*F0123456789012345678901234567890
	F0123456789012345678901234567890s_mapString      map[string]*F0123456789012345678901234567890
	F0123456789012345678901234567890Order            uint
	F0123456789012345678901234567890_stagedOrder     map[*F0123456789012345678901234567890]uint
	F0123456789012345678901234567890_orderStaged     map[uint]*F0123456789012345678901234567890
	F0123456789012345678901234567890s_reference      map[*F0123456789012345678901234567890]*F0123456789012345678901234567890
	F0123456789012345678901234567890s_referenceOrder map[*F0123456789012345678901234567890]uint

	// insertion point for slice of pointers maps
	OnAfterF0123456789012345678901234567890CreateCallback GongOnAfterCreateInterface[F0123456789012345678901234567890]
	OnAfterF0123456789012345678901234567890UpdateCallback GongOnAfterUpdateInterface[F0123456789012345678901234567890]
	OnAfterF0123456789012345678901234567890DeleteCallback GongOnAfterDeleteInterface[F0123456789012345678901234567890]

	Gstructs                map[*Gstruct]struct{}
	Gstructs_instance       map[*Gstruct]*Gstruct
	Gstructs_mapString      map[string]*Gstruct
	GstructOrder            uint
	Gstruct_stagedOrder     map[*Gstruct]uint
	Gstruct_orderStaged     map[uint]*Gstruct
	Gstructs_reference      map[*Gstruct]*Gstruct
	Gstructs_referenceOrder map[*Gstruct]uint

	// insertion point for slice of pointers maps
	OnAfterGstructCreateCallback GongOnAfterCreateInterface[Gstruct]
	OnAfterGstructUpdateCallback GongOnAfterUpdateInterface[Gstruct]
	OnAfterGstructDeleteCallback GongOnAfterDeleteInterface[Gstruct]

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
	__gong__clearReferences(&stage.Astructs_reference, &stage.Astructs_instance, &stage.Astructs_referenceOrder)

	__gong__clearReferences(&stage.AstructBstruct2Uses_reference, &stage.AstructBstruct2Uses_instance, &stage.AstructBstruct2Uses_referenceOrder)

	__gong__clearReferences(&stage.AstructBstructUses_reference, &stage.AstructBstructUses_instance, &stage.AstructBstructUses_referenceOrder)

	__gong__clearReferences(&stage.Bstructs_reference, &stage.Bstructs_instance, &stage.Bstructs_referenceOrder)

	__gong__clearReferences(&stage.Dstructs_reference, &stage.Dstructs_instance, &stage.Dstructs_referenceOrder)

	__gong__clearReferences(&stage.F0123456789012345678901234567890s_reference, &stage.F0123456789012345678901234567890s_instance, &stage.F0123456789012345678901234567890s_referenceOrder)

	__gong__clearReferences(&stage.Gstructs_reference, &stage.Gstructs_instance, &stage.Gstructs_referenceOrder)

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
	__gong__clearReferences(&stage.Astructs_reference, &stage.Astructs_instance, &stage.Astructs_referenceOrder)

	__gong__clearReferences(&stage.AstructBstruct2Uses_reference, &stage.AstructBstruct2Uses_instance, &stage.AstructBstruct2Uses_referenceOrder)

	__gong__clearReferences(&stage.AstructBstructUses_reference, &stage.AstructBstructUses_instance, &stage.AstructBstructUses_referenceOrder)

	__gong__clearReferences(&stage.Bstructs_reference, &stage.Bstructs_instance, &stage.Bstructs_referenceOrder)

	__gong__clearReferences(&stage.Dstructs_reference, &stage.Dstructs_instance, &stage.Dstructs_referenceOrder)

	__gong__clearReferences(&stage.F0123456789012345678901234567890s_reference, &stage.F0123456789012345678901234567890s_instance, &stage.F0123456789012345678901234567890s_referenceOrder)

	__gong__clearReferences(&stage.Gstructs_reference, &stage.Gstructs_instance, &stage.Gstructs_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.Astructs, stage.Astruct_stagedOrder, stage.Astruct_orderStaged, &stage.AstructOrder, "test1", "Astruct", keepExportIdents)

	__gong__compactStructOrders(stage, stage.AstructBstruct2Uses, stage.AstructBstruct2Use_stagedOrder, stage.AstructBstruct2Use_orderStaged, &stage.AstructBstruct2UseOrder, "test1", "AstructBstruct2Use", keepExportIdents)

	__gong__compactStructOrders(stage, stage.AstructBstructUses, stage.AstructBstructUse_stagedOrder, stage.AstructBstructUse_orderStaged, &stage.AstructBstructUseOrder, "test1", "AstructBstructUse", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Bstructs, stage.Bstruct_stagedOrder, stage.Bstruct_orderStaged, &stage.BstructOrder, "test1", "Bstruct", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Dstructs, stage.Dstruct_stagedOrder, stage.Dstruct_orderStaged, &stage.DstructOrder, "test1", "Dstruct", keepExportIdents)

	__gong__compactStructOrders(stage, stage.F0123456789012345678901234567890s, stage.F0123456789012345678901234567890_stagedOrder, stage.F0123456789012345678901234567890_orderStaged, &stage.F0123456789012345678901234567890Order, "test1", "F0123456789012345678901234567890", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Gstructs, stage.Gstruct_stagedOrder, stage.Gstruct_orderStaged, &stage.GstructOrder, "test1", "Gstruct", keepExportIdents)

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
	stage.AstructOrder = __gong__recomputeOrder(stage, stage.Astruct_stagedOrder)

	stage.AstructBstruct2UseOrder = __gong__recomputeOrder(stage, stage.AstructBstruct2Use_stagedOrder)

	stage.AstructBstructUseOrder = __gong__recomputeOrder(stage, stage.AstructBstructUse_stagedOrder)

	stage.BstructOrder = __gong__recomputeOrder(stage, stage.Bstruct_stagedOrder)

	stage.DstructOrder = __gong__recomputeOrder(stage, stage.Dstruct_stagedOrder)

	stage.F0123456789012345678901234567890Order = __gong__recomputeOrder(stage, stage.F0123456789012345678901234567890_stagedOrder)

	stage.GstructOrder = __gong__recomputeOrder(stage, stage.Gstruct_stagedOrder)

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
func (*Astruct) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Astructs, stage.Astruct_stagedOrder)
}

func (*Astruct) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Astruct_orderStaged[order]
}

func (*Astruct) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Astructs_mapString
}

func (*Astruct) GongGetInstancesSet(stage *Stage) any {
	return &stage.Astructs
}

func (*Astruct) GongNewInstance() any {
	return new(Astruct)
}

func (*AstructBstruct2Use) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AstructBstruct2Uses, stage.AstructBstruct2Use_stagedOrder)
}

func (*AstructBstruct2Use) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AstructBstruct2Use_orderStaged[order]
}

func (*AstructBstruct2Use) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AstructBstruct2Uses_mapString
}

func (*AstructBstruct2Use) GongGetInstancesSet(stage *Stage) any {
	return &stage.AstructBstruct2Uses
}

func (*AstructBstruct2Use) GongNewInstance() any {
	return new(AstructBstruct2Use)
}

func (*AstructBstructUse) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AstructBstructUses, stage.AstructBstructUse_stagedOrder)
}

func (*AstructBstructUse) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AstructBstructUse_orderStaged[order]
}

func (*AstructBstructUse) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AstructBstructUses_mapString
}

func (*AstructBstructUse) GongGetInstancesSet(stage *Stage) any {
	return &stage.AstructBstructUses
}

func (*AstructBstructUse) GongNewInstance() any {
	return new(AstructBstructUse)
}

func (*Bstruct) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Bstructs, stage.Bstruct_stagedOrder)
}

func (*Bstruct) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Bstruct_orderStaged[order]
}

func (*Bstruct) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Bstructs_mapString
}

func (*Bstruct) GongGetInstancesSet(stage *Stage) any {
	return &stage.Bstructs
}

func (*Bstruct) GongNewInstance() any {
	return new(Bstruct)
}

func (*Dstruct) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Dstructs, stage.Dstruct_stagedOrder)
}

func (*Dstruct) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Dstruct_orderStaged[order]
}

func (*Dstruct) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Dstructs_mapString
}

func (*Dstruct) GongGetInstancesSet(stage *Stage) any {
	return &stage.Dstructs
}

func (*Dstruct) GongNewInstance() any {
	return new(Dstruct)
}

func (*F0123456789012345678901234567890) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.F0123456789012345678901234567890s, stage.F0123456789012345678901234567890_stagedOrder)
}

func (*F0123456789012345678901234567890) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.F0123456789012345678901234567890_orderStaged[order]
}

func (*F0123456789012345678901234567890) GongGetInstancesMapByName(stage *Stage) any {
	return stage.F0123456789012345678901234567890s_mapString
}

func (*F0123456789012345678901234567890) GongGetInstancesSet(stage *Stage) any {
	return &stage.F0123456789012345678901234567890s
}

func (*F0123456789012345678901234567890) GongNewInstance() any {
	return new(F0123456789012345678901234567890)
}

func (*Gstruct) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Gstructs, stage.Gstruct_stagedOrder)
}

func (*Gstruct) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Gstruct_orderStaged[order]
}

func (*Gstruct) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Gstructs_mapString
}

func (*Gstruct) GongGetInstancesSet(stage *Stage) any {
	return &stage.Gstructs
}

func (*Gstruct) GongNewInstance() any {
	return new(Gstruct)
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
	return "github.com/fullstack-lang/gong/test/test1/go/models"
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
		Astructs:           make(map[*Astruct]struct{}),
		Astructs_mapString: make(map[string]*Astruct),

		AstructBstruct2Uses:           make(map[*AstructBstruct2Use]struct{}),
		AstructBstruct2Uses_mapString: make(map[string]*AstructBstruct2Use),

		AstructBstructUses:           make(map[*AstructBstructUse]struct{}),
		AstructBstructUses_mapString: make(map[string]*AstructBstructUse),

		Bstructs:           make(map[*Bstruct]struct{}),
		Bstructs_mapString: make(map[string]*Bstruct),

		Dstructs:           make(map[*Dstruct]struct{}),
		Dstructs_mapString: make(map[string]*Dstruct),

		F0123456789012345678901234567890s:           make(map[*F0123456789012345678901234567890]struct{}),
		F0123456789012345678901234567890s_mapString: make(map[string]*F0123456789012345678901234567890),

		Gstructs:           make(map[*Gstruct]struct{}),
		Gstructs_mapString: make(map[string]*Gstruct),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		Astruct_stagedOrder: make(map[*Astruct]uint),
		Astruct_orderStaged: make(map[uint]*Astruct),
		Astructs_reference:  make(map[*Astruct]*Astruct),

		AstructBstruct2Use_stagedOrder: make(map[*AstructBstruct2Use]uint),
		AstructBstruct2Use_orderStaged: make(map[uint]*AstructBstruct2Use),
		AstructBstruct2Uses_reference:  make(map[*AstructBstruct2Use]*AstructBstruct2Use),

		AstructBstructUse_stagedOrder: make(map[*AstructBstructUse]uint),
		AstructBstructUse_orderStaged: make(map[uint]*AstructBstructUse),
		AstructBstructUses_reference:  make(map[*AstructBstructUse]*AstructBstructUse),

		Bstruct_stagedOrder: make(map[*Bstruct]uint),
		Bstruct_orderStaged: make(map[uint]*Bstruct),
		Bstructs_reference:  make(map[*Bstruct]*Bstruct),

		Dstruct_stagedOrder: make(map[*Dstruct]uint),
		Dstruct_orderStaged: make(map[uint]*Dstruct),
		Dstructs_reference:  make(map[*Dstruct]*Dstruct),

		F0123456789012345678901234567890_stagedOrder: make(map[*F0123456789012345678901234567890]uint),
		F0123456789012345678901234567890_orderStaged: make(map[uint]*F0123456789012345678901234567890),
		F0123456789012345678901234567890s_reference:  make(map[*F0123456789012345678901234567890]*F0123456789012345678901234567890),

		Gstruct_stagedOrder: make(map[*Gstruct]uint),
		Gstruct_orderStaged: make(map[uint]*Gstruct),
		Gstructs_reference:  make(map[*Gstruct]*Gstruct),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"Astruct": &AstructUnmarshaller{},

			"AstructBstruct2Use": &AstructBstruct2UseUnmarshaller{},

			"AstructBstructUse": &AstructBstructUseUnmarshaller{},

			"Bstruct": &BstructUnmarshaller{},

			"Dstruct": &DstructUnmarshaller{},

			"F0123456789012345678901234567890": &F0123456789012345678901234567890Unmarshaller{},

			"Gstruct": &GstructUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["Astruct"] = len(stage.Astructs)
	stage.Map_GongStructName_InstancesNb["AstructBstruct2Use"] = len(stage.AstructBstruct2Uses)
	stage.Map_GongStructName_InstancesNb["AstructBstructUse"] = len(stage.AstructBstructUses)
	stage.Map_GongStructName_InstancesNb["Bstruct"] = len(stage.Bstructs)
	stage.Map_GongStructName_InstancesNb["Dstruct"] = len(stage.Dstructs)
	stage.Map_GongStructName_InstancesNb["F0123456789012345678901234567890"] = len(stage.F0123456789012345678901234567890s)
	stage.Map_GongStructName_InstancesNb["Gstruct"] = len(stage.Gstructs)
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
// Stage puts astruct to the model stage
func (astruct *Astruct) Stage(stage *Stage) *Astruct {
	__gong__stage(stage.Astructs, stage.Astruct_stagedOrder, stage.Astruct_orderStaged, &stage.AstructOrder, stage.Astructs_mapString, astruct, astruct.Name)
	return astruct
}

// StagePreserveOrder puts astruct to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AstructOrder
// - update stage.AstructOrder accordingly
func (astruct *Astruct) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Astructs, stage.Astruct_stagedOrder, stage.Astruct_orderStaged, &stage.AstructOrder, stage.Astructs_mapString, astruct, order, astruct.Name)
}

// Unstage removes astruct off the model stage
func (astruct *Astruct) Unstage(stage *Stage) *Astruct {
	__gong__unstage(stage.Astructs, stage.Astructs_mapString, astruct, astruct.Name)
	return astruct
}

// UnstageVoid removes astruct off the model stage
func (astruct *Astruct) UnstageVoid(stage *Stage) {
	astruct.Unstage(stage)
}

func (astruct *Astruct) StageVoid(stage *Stage) {
	astruct.Stage(stage)
}

// for satisfaction of GongStruct interface
func (astruct *Astruct) GetName() (res string) {
	if astruct == nil {
		return ""
	}
	return astruct.Name
}

// for satisfaction of GongStruct interface
func (astruct *Astruct) SetName(name string) {
	astruct.Name = name
}

// Stage puts astructbstruct2use to the model stage
func (astructbstruct2use *AstructBstruct2Use) Stage(stage *Stage) *AstructBstruct2Use {
	__gong__stage(stage.AstructBstruct2Uses, stage.AstructBstruct2Use_stagedOrder, stage.AstructBstruct2Use_orderStaged, &stage.AstructBstruct2UseOrder, stage.AstructBstruct2Uses_mapString, astructbstruct2use, astructbstruct2use.Name)
	return astructbstruct2use
}

// StagePreserveOrder puts astructbstruct2use to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AstructBstruct2UseOrder
// - update stage.AstructBstruct2UseOrder accordingly
func (astructbstruct2use *AstructBstruct2Use) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AstructBstruct2Uses, stage.AstructBstruct2Use_stagedOrder, stage.AstructBstruct2Use_orderStaged, &stage.AstructBstruct2UseOrder, stage.AstructBstruct2Uses_mapString, astructbstruct2use, order, astructbstruct2use.Name)
}

// Unstage removes astructbstruct2use off the model stage
func (astructbstruct2use *AstructBstruct2Use) Unstage(stage *Stage) *AstructBstruct2Use {
	__gong__unstage(stage.AstructBstruct2Uses, stage.AstructBstruct2Uses_mapString, astructbstruct2use, astructbstruct2use.Name)
	return astructbstruct2use
}

// UnstageVoid removes astructbstruct2use off the model stage
func (astructbstruct2use *AstructBstruct2Use) UnstageVoid(stage *Stage) {
	astructbstruct2use.Unstage(stage)
}

func (astructbstruct2use *AstructBstruct2Use) StageVoid(stage *Stage) {
	astructbstruct2use.Stage(stage)
}

// for satisfaction of GongStruct interface
func (astructbstruct2use *AstructBstruct2Use) GetName() (res string) {
	if astructbstruct2use == nil {
		return ""
	}
	return astructbstruct2use.Name
}

// for satisfaction of GongStruct interface
func (astructbstruct2use *AstructBstruct2Use) SetName(name string) {
	astructbstruct2use.Name = name
}

// Stage puts astructbstructuse to the model stage
func (astructbstructuse *AstructBstructUse) Stage(stage *Stage) *AstructBstructUse {
	__gong__stage(stage.AstructBstructUses, stage.AstructBstructUse_stagedOrder, stage.AstructBstructUse_orderStaged, &stage.AstructBstructUseOrder, stage.AstructBstructUses_mapString, astructbstructuse, astructbstructuse.Name)
	return astructbstructuse
}

// StagePreserveOrder puts astructbstructuse to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AstructBstructUseOrder
// - update stage.AstructBstructUseOrder accordingly
func (astructbstructuse *AstructBstructUse) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AstructBstructUses, stage.AstructBstructUse_stagedOrder, stage.AstructBstructUse_orderStaged, &stage.AstructBstructUseOrder, stage.AstructBstructUses_mapString, astructbstructuse, order, astructbstructuse.Name)
}

// Unstage removes astructbstructuse off the model stage
func (astructbstructuse *AstructBstructUse) Unstage(stage *Stage) *AstructBstructUse {
	__gong__unstage(stage.AstructBstructUses, stage.AstructBstructUses_mapString, astructbstructuse, astructbstructuse.Name)
	return astructbstructuse
}

// UnstageVoid removes astructbstructuse off the model stage
func (astructbstructuse *AstructBstructUse) UnstageVoid(stage *Stage) {
	astructbstructuse.Unstage(stage)
}

func (astructbstructuse *AstructBstructUse) StageVoid(stage *Stage) {
	astructbstructuse.Stage(stage)
}

// for satisfaction of GongStruct interface
func (astructbstructuse *AstructBstructUse) GetName() (res string) {
	if astructbstructuse == nil {
		return ""
	}
	return astructbstructuse.Name
}

// for satisfaction of GongStruct interface
func (astructbstructuse *AstructBstructUse) SetName(name string) {
	astructbstructuse.Name = name
}

// Stage puts bstruct to the model stage
func (bstruct *Bstruct) Stage(stage *Stage) *Bstruct {
	__gong__stage(stage.Bstructs, stage.Bstruct_stagedOrder, stage.Bstruct_orderStaged, &stage.BstructOrder, stage.Bstructs_mapString, bstruct, bstruct.Name)
	return bstruct
}

// StagePreserveOrder puts bstruct to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BstructOrder
// - update stage.BstructOrder accordingly
func (bstruct *Bstruct) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Bstructs, stage.Bstruct_stagedOrder, stage.Bstruct_orderStaged, &stage.BstructOrder, stage.Bstructs_mapString, bstruct, order, bstruct.Name)
}

// Unstage removes bstruct off the model stage
func (bstruct *Bstruct) Unstage(stage *Stage) *Bstruct {
	__gong__unstage(stage.Bstructs, stage.Bstructs_mapString, bstruct, bstruct.Name)
	return bstruct
}

// UnstageVoid removes bstruct off the model stage
func (bstruct *Bstruct) UnstageVoid(stage *Stage) {
	bstruct.Unstage(stage)
}

func (bstruct *Bstruct) StageVoid(stage *Stage) {
	bstruct.Stage(stage)
}

// for satisfaction of GongStruct interface
func (bstruct *Bstruct) GetName() (res string) {
	if bstruct == nil {
		return ""
	}
	return bstruct.Name
}

// for satisfaction of GongStruct interface
func (bstruct *Bstruct) SetName(name string) {
	bstruct.Name = name
}

// Stage puts dstruct to the model stage
func (dstruct *Dstruct) Stage(stage *Stage) *Dstruct {
	__gong__stage(stage.Dstructs, stage.Dstruct_stagedOrder, stage.Dstruct_orderStaged, &stage.DstructOrder, stage.Dstructs_mapString, dstruct, dstruct.Name)
	return dstruct
}

// StagePreserveOrder puts dstruct to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DstructOrder
// - update stage.DstructOrder accordingly
func (dstruct *Dstruct) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Dstructs, stage.Dstruct_stagedOrder, stage.Dstruct_orderStaged, &stage.DstructOrder, stage.Dstructs_mapString, dstruct, order, dstruct.Name)
}

// Unstage removes dstruct off the model stage
func (dstruct *Dstruct) Unstage(stage *Stage) *Dstruct {
	__gong__unstage(stage.Dstructs, stage.Dstructs_mapString, dstruct, dstruct.Name)
	return dstruct
}

// UnstageVoid removes dstruct off the model stage
func (dstruct *Dstruct) UnstageVoid(stage *Stage) {
	dstruct.Unstage(stage)
}

func (dstruct *Dstruct) StageVoid(stage *Stage) {
	dstruct.Stage(stage)
}

// for satisfaction of GongStruct interface
func (dstruct *Dstruct) GetName() (res string) {
	if dstruct == nil {
		return ""
	}
	return dstruct.Name
}

// for satisfaction of GongStruct interface
func (dstruct *Dstruct) SetName(name string) {
	dstruct.Name = name
}

// Stage puts f0123456789012345678901234567890 to the model stage
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) Stage(stage *Stage) *F0123456789012345678901234567890 {
	__gong__stage(stage.F0123456789012345678901234567890s, stage.F0123456789012345678901234567890_stagedOrder, stage.F0123456789012345678901234567890_orderStaged, &stage.F0123456789012345678901234567890Order, stage.F0123456789012345678901234567890s_mapString, f0123456789012345678901234567890, f0123456789012345678901234567890.Name)
	return f0123456789012345678901234567890
}

// StagePreserveOrder puts f0123456789012345678901234567890 to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.F0123456789012345678901234567890Order
// - update stage.F0123456789012345678901234567890Order accordingly
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.F0123456789012345678901234567890s, stage.F0123456789012345678901234567890_stagedOrder, stage.F0123456789012345678901234567890_orderStaged, &stage.F0123456789012345678901234567890Order, stage.F0123456789012345678901234567890s_mapString, f0123456789012345678901234567890, order, f0123456789012345678901234567890.Name)
}

// Unstage removes f0123456789012345678901234567890 off the model stage
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) Unstage(stage *Stage) *F0123456789012345678901234567890 {
	__gong__unstage(stage.F0123456789012345678901234567890s, stage.F0123456789012345678901234567890s_mapString, f0123456789012345678901234567890, f0123456789012345678901234567890.Name)
	return f0123456789012345678901234567890
}

// UnstageVoid removes f0123456789012345678901234567890 off the model stage
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) UnstageVoid(stage *Stage) {
	f0123456789012345678901234567890.Unstage(stage)
}

func (f0123456789012345678901234567890 *F0123456789012345678901234567890) StageVoid(stage *Stage) {
	f0123456789012345678901234567890.Stage(stage)
}

// for satisfaction of GongStruct interface
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) GetName() (res string) {
	if f0123456789012345678901234567890 == nil {
		return ""
	}
	return f0123456789012345678901234567890.Name
}

// for satisfaction of GongStruct interface
func (f0123456789012345678901234567890 *F0123456789012345678901234567890) SetName(name string) {
	f0123456789012345678901234567890.Name = name
}

// Stage puts gstruct to the model stage
func (gstruct *Gstruct) Stage(stage *Stage) *Gstruct {
	__gong__stage(stage.Gstructs, stage.Gstruct_stagedOrder, stage.Gstruct_orderStaged, &stage.GstructOrder, stage.Gstructs_mapString, gstruct, gstruct.Name)
	return gstruct
}

// StagePreserveOrder puts gstruct to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GstructOrder
// - update stage.GstructOrder accordingly
func (gstruct *Gstruct) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Gstructs, stage.Gstruct_stagedOrder, stage.Gstruct_orderStaged, &stage.GstructOrder, stage.Gstructs_mapString, gstruct, order, gstruct.Name)
}

// Unstage removes gstruct off the model stage
func (gstruct *Gstruct) Unstage(stage *Stage) *Gstruct {
	__gong__unstage(stage.Gstructs, stage.Gstructs_mapString, gstruct, gstruct.Name)
	return gstruct
}

// UnstageVoid removes gstruct off the model stage
func (gstruct *Gstruct) UnstageVoid(stage *Stage) {
	gstruct.Unstage(stage)
}

func (gstruct *Gstruct) StageVoid(stage *Stage) {
	gstruct.Stage(stage)
}

// for satisfaction of GongStruct interface
func (gstruct *Gstruct) GetName() (res string) {
	if gstruct == nil {
		return ""
	}
	return gstruct.Name
}

// for satisfaction of GongStruct interface
func (gstruct *Gstruct) SetName(name string) {
	gstruct.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.Astructs, &stage.Astructs_mapString, &stage.Astruct_stagedOrder, &stage.AstructOrder)

	__gong__resetStageType(&stage.AstructBstruct2Uses, &stage.AstructBstruct2Uses_mapString, &stage.AstructBstruct2Use_stagedOrder, &stage.AstructBstruct2UseOrder)

	__gong__resetStageType(&stage.AstructBstructUses, &stage.AstructBstructUses_mapString, &stage.AstructBstructUse_stagedOrder, &stage.AstructBstructUseOrder)

	__gong__resetStageType(&stage.Bstructs, &stage.Bstructs_mapString, &stage.Bstruct_stagedOrder, &stage.BstructOrder)

	__gong__resetStageType(&stage.Dstructs, &stage.Dstructs_mapString, &stage.Dstruct_stagedOrder, &stage.DstructOrder)

	__gong__resetStageType(&stage.F0123456789012345678901234567890s, &stage.F0123456789012345678901234567890s_mapString, &stage.F0123456789012345678901234567890_stagedOrder, &stage.F0123456789012345678901234567890Order)

	__gong__resetStageType(&stage.Gstructs, &stage.Gstructs_mapString, &stage.Gstruct_stagedOrder, &stage.GstructOrder)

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
	case *Astruct:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *AstructBstruct2Use:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *AstructBstructUse:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Bstruct:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Dstruct:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *F0123456789012345678901234567890:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Gstruct:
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
func (Astruct) GongGetAssociationName() any {
	return &Astruct{
			Associationtob: &Bstruct{Name: "Associationtob"},
			Anarrayofb: []*Bstruct{{Name: "Anarrayofb"}},
			Anotherassociationtob_2: &Bstruct{Name: "Anotherassociationtob_2"},
			Bstruct: &Bstruct{Name: "Bstruct"},
			Bstruct2: &Bstruct{Name: "Bstruct2"},
			Dstruct: &Dstruct{Name: "Dstruct"},
			Dstruct2: &Dstruct{Name: "Dstruct2"},
			Dstruct3: &Dstruct{Name: "Dstruct3"},
			Dstruct4: &Dstruct{Name: "Dstruct4"},
			Dstruct4s: []*Dstruct{{Name: "Dstruct4s"}},
			Anarrayofa: []*Astruct{{Name: "Anarrayofa"}},
			Anotherarrayofb: []*Bstruct{{Name: "Anotherarrayofb"}},
			AnarrayofbUse: []*AstructBstructUse{{Name: "AnarrayofbUse"}},
			Anarrayofb2Use: []*AstructBstruct2Use{{Name: "Anarrayofb2Use"}},
			AnAstruct: &Astruct{Name: "AnAstruct"},
	}
}

func (AstructBstruct2Use) GongGetAssociationName() any {
	return &AstructBstruct2Use{
			Bstrcut2: &Bstruct{Name: "Bstrcut2"},
	}
}

func (AstructBstructUse) GongGetAssociationName() any {
	return &AstructBstructUse{
			Bstruct2: &Bstruct{Name: "Bstruct2"},
	}
}

func (Bstruct) GongGetAssociationName() any {
	return &Bstruct{
	}
}

func (Dstruct) GongGetAssociationName() any {
	return &Dstruct{
			Anarrayofb: []*Bstruct{{Name: "Anarrayofb"}},
			Gstruct: &Gstruct{Name: "Gstruct"},
			Gstructs: []*Gstruct{{Name: "Gstructs"}},
	}
}

func (F0123456789012345678901234567890) GongGetAssociationName() any {
	return &F0123456789012345678901234567890{
	}
}

func (Gstruct) GongGetAssociationName() any {
	return &Gstruct{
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
	// reverse maps of direct associations of Astruct
	case Astruct:
		switch fieldname {
		// insertion point for per direct association field
		case "Associationtob":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Associationtob != nil {
					bstruct_ := astruct.Associationtob
					var astructs []*Astruct
					_, ok := res[bstruct_]
					if ok {
						astructs = res[bstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[bstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Anotherassociationtob_2":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Anotherassociationtob_2 != nil {
					bstruct_ := astruct.Anotherassociationtob_2
					var astructs []*Astruct
					_, ok := res[bstruct_]
					if ok {
						astructs = res[bstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[bstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Bstruct":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Bstruct != nil {
					bstruct_ := astruct.Bstruct
					var astructs []*Astruct
					_, ok := res[bstruct_]
					if ok {
						astructs = res[bstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[bstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Bstruct2":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Bstruct2 != nil {
					bstruct_ := astruct.Bstruct2
					var astructs []*Astruct
					_, ok := res[bstruct_]
					if ok {
						astructs = res[bstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[bstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Dstruct":
			res := make(map[*Dstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Dstruct != nil {
					dstruct_ := astruct.Dstruct
					var astructs []*Astruct
					_, ok := res[dstruct_]
					if ok {
						astructs = res[dstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[dstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Dstruct2":
			res := make(map[*Dstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Dstruct2 != nil {
					dstruct_ := astruct.Dstruct2
					var astructs []*Astruct
					_, ok := res[dstruct_]
					if ok {
						astructs = res[dstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[dstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Dstruct3":
			res := make(map[*Dstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Dstruct3 != nil {
					dstruct_ := astruct.Dstruct3
					var astructs []*Astruct
					_, ok := res[dstruct_]
					if ok {
						astructs = res[dstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[dstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "Dstruct4":
			res := make(map[*Dstruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.Dstruct4 != nil {
					dstruct_ := astruct.Dstruct4
					var astructs []*Astruct
					_, ok := res[dstruct_]
					if ok {
						astructs = res[dstruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[dstruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		case "AnAstruct":
			res := make(map[*Astruct][]*Astruct)
			for astruct := range stage.Astructs {
				if astruct.AnAstruct != nil {
					astruct_ := astruct.AnAstruct
					var astructs []*Astruct
					_, ok := res[astruct_]
					if ok {
						astructs = res[astruct_]
					} else {
						astructs = make([]*Astruct, 0)
					}
					astructs = append(astructs, astruct)
					res[astruct_] = astructs
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AstructBstruct2Use
	case AstructBstruct2Use:
		switch fieldname {
		// insertion point for per direct association field
		case "Bstrcut2":
			res := make(map[*Bstruct][]*AstructBstruct2Use)
			for astructbstruct2use := range stage.AstructBstruct2Uses {
				if astructbstruct2use.Bstrcut2 != nil {
					bstruct_ := astructbstruct2use.Bstrcut2
					var astructbstruct2uses []*AstructBstruct2Use
					_, ok := res[bstruct_]
					if ok {
						astructbstruct2uses = res[bstruct_]
					} else {
						astructbstruct2uses = make([]*AstructBstruct2Use, 0)
					}
					astructbstruct2uses = append(astructbstruct2uses, astructbstruct2use)
					res[bstruct_] = astructbstruct2uses
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AstructBstructUse
	case AstructBstructUse:
		switch fieldname {
		// insertion point for per direct association field
		case "Bstruct2":
			res := make(map[*Bstruct][]*AstructBstructUse)
			for astructbstructuse := range stage.AstructBstructUses {
				if astructbstructuse.Bstruct2 != nil {
					bstruct_ := astructbstructuse.Bstruct2
					var astructbstructuses []*AstructBstructUse
					_, ok := res[bstruct_]
					if ok {
						astructbstructuses = res[bstruct_]
					} else {
						astructbstructuses = make([]*AstructBstructUse, 0)
					}
					astructbstructuses = append(astructbstructuses, astructbstructuse)
					res[bstruct_] = astructbstructuses
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Bstruct
	case Bstruct:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Dstruct
	case Dstruct:
		switch fieldname {
		// insertion point for per direct association field
		case "Gstruct":
			res := make(map[*Gstruct][]*Dstruct)
			for dstruct := range stage.Dstructs {
				if dstruct.Gstruct != nil {
					gstruct_ := dstruct.Gstruct
					var dstructs []*Dstruct
					_, ok := res[gstruct_]
					if ok {
						dstructs = res[gstruct_]
					} else {
						dstructs = make([]*Dstruct, 0)
					}
					dstructs = append(dstructs, dstruct)
					res[gstruct_] = dstructs
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of F0123456789012345678901234567890
	case F0123456789012345678901234567890:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Gstruct
	case Gstruct:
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
	// reverse maps of direct associations of Astruct
	case Astruct:
		switch fieldname {
		// insertion point for per direct association field
		case "Anarrayofb":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				for _, bstruct_ := range astruct.Anarrayofb {
					res[bstruct_] = append(res[bstruct_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Dstruct4s":
			res := make(map[*Dstruct][]*Astruct)
			for astruct := range stage.Astructs {
				for _, dstruct_ := range astruct.Dstruct4s {
					res[dstruct_] = append(res[dstruct_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Anarrayofa":
			res := make(map[*Astruct][]*Astruct)
			for astruct := range stage.Astructs {
				for _, astruct_ := range astruct.Anarrayofa {
					res[astruct_] = append(res[astruct_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Anotherarrayofb":
			res := make(map[*Bstruct][]*Astruct)
			for astruct := range stage.Astructs {
				for _, bstruct_ := range astruct.Anotherarrayofb {
					res[bstruct_] = append(res[bstruct_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AnarrayofbUse":
			res := make(map[*AstructBstructUse][]*Astruct)
			for astruct := range stage.Astructs {
				for _, astructbstructuse_ := range astruct.AnarrayofbUse {
					res[astructbstructuse_] = append(res[astructbstructuse_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Anarrayofb2Use":
			res := make(map[*AstructBstruct2Use][]*Astruct)
			for astruct := range stage.Astructs {
				for _, astructbstruct2use_ := range astruct.Anarrayofb2Use {
					res[astructbstruct2use_] = append(res[astructbstruct2use_], astruct)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AstructBstruct2Use
	case AstructBstruct2Use:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of AstructBstructUse
	case AstructBstructUse:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Bstruct
	case Bstruct:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Dstruct
	case Dstruct:
		switch fieldname {
		// insertion point for per direct association field
		case "Anarrayofb":
			res := make(map[*Bstruct][]*Dstruct)
			for dstruct := range stage.Dstructs {
				for _, bstruct_ := range dstruct.Anarrayofb {
					res[bstruct_] = append(res[bstruct_], dstruct)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Gstructs":
			res := make(map[*Gstruct][]*Dstruct)
			for dstruct := range stage.Dstructs {
				for _, gstruct_ := range dstruct.Gstructs {
					res[gstruct_] = append(res[gstruct_], dstruct)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of F0123456789012345678901234567890
	case F0123456789012345678901234567890:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Gstruct
	case Gstruct:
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
func (*Astruct) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Astruct",
			Fieldname: "Anarrayofa",
		},
	}
}

func (*AstructBstruct2Use) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Astruct",
			Fieldname: "Anarrayofb2Use",
		},
	}
}

func (*AstructBstructUse) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Astruct",
			Fieldname: "AnarrayofbUse",
		},
	}
}

func (*Bstruct) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Astruct",
			Fieldname: "Anarrayofb",
		},
		{
			GongstructName: "Astruct",
			Fieldname: "Anotherarrayofb",
		},
		{
			GongstructName: "Dstruct",
			Fieldname: "Anarrayofb",
		},
	}
}

func (*Dstruct) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Astruct",
			Fieldname: "Dstruct4s",
		},
	}
}

func (*F0123456789012345678901234567890) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Gstruct) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Dstruct",
			Fieldname: "Gstructs",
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
func (astruct *Astruct) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Field",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},
		{
			Name:                 "Associationtob",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "Anarrayofb",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "Anotherassociationtob_2",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:               "Date",
			GongFieldValueType: GongFieldValueTypeDate,
		},
		{
			Name:               "Date2",
			GongFieldValueType: GongFieldValueTypeDate,
		},
		{
			Name:               "Booleanfield",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Aenum",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "AEnumType",
		},
		{
			Name:                 "Aenum_2",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "AEnumType",
		},
		{
			Name:                 "Benum",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "BEnumType",
		},
		{
			Name:                 "CEnum",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "CEnumTypeInt",
		},
		{
			Name:               "CName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "CFloatfield",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "Bstruct",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "Bstruct2",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "Dstruct",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Dstruct",
		},
		{
			Name:                 "Dstruct2",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Dstruct",
		},
		{
			Name:                 "Dstruct3",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Dstruct",
		},
		{
			Name:                 "Dstruct4",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Dstruct",
		},
		{
			Name:                 "Dstruct4s",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Dstruct",
		},
		{
			Name:               "Floatfield",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Intfield",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Anotherbooleanfield",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Duration1",
			GongFieldValueType: GongFieldValueTypeIntDuration,
		},
		{
			Name:                 "Anarrayofa",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Astruct",
		},
		{
			Name:                 "Anotherarrayofb",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "AnarrayofbUse",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AstructBstructUse",
		},
		{
			Name:                 "Anarrayofb2Use",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AstructBstruct2Use",
		},
		{
			Name:                 "AnAstruct",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Astruct",
		},
		{
			Name:               "TextFieldBespokeSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "TextArea",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "AnInterface",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "TelementsIF",
		},
		{
			Name:                 "AnInterfaceSlice",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "TelementsIF",
		},
	}
	return
}

func (astructbstruct2use *AstructBstruct2Use) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Bstrcut2",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
	}
	return
}

func (astructbstructuse *AstructBstructUse) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Bstruct2",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Bstruct",
		},
	}
	return
}

func (bstruct *Bstruct) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Floatfield",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Floatfield2",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Intfield",
			GongFieldValueType: GongFieldValueTypeInt,
		},
	}
	return
}

func (dstruct *Dstruct) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Anarrayofb",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Bstruct",
		},
		{
			Name:                 "Gstruct",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Gstruct",
		},
		{
			Name:                 "Gstructs",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Gstruct",
		},
	}
	return
}

func (f0123456789012345678901234567890 *F0123456789012345678901234567890) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Date",
			GongFieldValueType: GongFieldValueTypeDate,
		},
	}
	return
}

func (gstruct *Gstruct) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Floatfield",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Floatfield2",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Intfield",
			GongFieldValueType: GongFieldValueTypeInt,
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
func (astruct *Astruct) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = astruct.Name
	case "Associationtob":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Associationtob != nil {
			res.valueString = astruct.Associationtob.Name
			res.ids = astruct.Associationtob.GongGetUUID(stage)
		}
	case "Anarrayofb":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.Anarrayofb {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Anotherassociationtob_2":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Anotherassociationtob_2 != nil {
			res.valueString = astruct.Anotherassociationtob_2.Name
			res.ids = astruct.Anotherassociationtob_2.GongGetUUID(stage)
		}
	case "Date":
		res.valueString = astruct.Date.String()
	case "Date2":
		res.valueString = astruct.Date2.Format("2006-01-02")
	case "Booleanfield":
		res.valueString = fmt.Sprintf("%t", astruct.Booleanfield)
		res.valueBool = astruct.Booleanfield
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Aenum":
		enum := astruct.Aenum
		res.valueString = enum.ToCodeString()
	case "Aenum_2":
		enum := astruct.Aenum_2
		res.valueString = enum.ToCodeString()
	case "Benum":
		enum := astruct.Benum
		res.valueString = enum.ToCodeString()
	case "CEnum":
		enum := astruct.CEnum
		res.valueString = enum.ToCodeString()
	case "CName":
		res.valueString = astruct.CName
	case "CFloatfield":
		res.valueString = fmt.Sprintf("%f", astruct.CFloatfield)
		res.valueFloat = astruct.CFloatfield
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Bstruct":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Bstruct != nil {
			res.valueString = astruct.Bstruct.Name
			res.ids = astruct.Bstruct.GongGetUUID(stage)
		}
	case "Bstruct2":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Bstruct2 != nil {
			res.valueString = astruct.Bstruct2.Name
			res.ids = astruct.Bstruct2.GongGetUUID(stage)
		}
	case "Dstruct":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Dstruct != nil {
			res.valueString = astruct.Dstruct.Name
			res.ids = astruct.Dstruct.GongGetUUID(stage)
		}
	case "Dstruct2":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Dstruct2 != nil {
			res.valueString = astruct.Dstruct2.Name
			res.ids = astruct.Dstruct2.GongGetUUID(stage)
		}
	case "Dstruct3":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Dstruct3 != nil {
			res.valueString = astruct.Dstruct3.Name
			res.ids = astruct.Dstruct3.GongGetUUID(stage)
		}
	case "Dstruct4":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.Dstruct4 != nil {
			res.valueString = astruct.Dstruct4.Name
			res.ids = astruct.Dstruct4.GongGetUUID(stage)
		}
	case "Dstruct4s":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.Dstruct4s {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Floatfield":
		res.valueString = fmt.Sprintf("%f", astruct.Floatfield)
		res.valueFloat = astruct.Floatfield
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Intfield":
		res.valueString = fmt.Sprintf("%d", astruct.Intfield)
		res.valueInt = astruct.Intfield
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Anotherbooleanfield":
		res.valueString = fmt.Sprintf("%t", astruct.Anotherbooleanfield)
		res.valueBool = astruct.Anotherbooleanfield
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Duration1":
		if math.Abs(astruct.Duration1.Hours()) >= 24 {
			days := __gong__abs(int(int(astruct.Duration1.Hours()) / 24))
			months := int(days / 31)
			days = days - months*31

			remainingHours := int(astruct.Duration1.Hours()) % 24
			remainingMinutes := int(astruct.Duration1.Minutes()) % 60
			remainingSeconds := int(astruct.Duration1.Seconds()) % 60

			if astruct.Duration1.Hours() < 0 {
				res.valueString = "- "
			}

			if months > 0 {
				if months > 1 {
					res.valueString = res.valueString + fmt.Sprintf("%d months", months)
				} else {
					res.valueString = res.valueString + fmt.Sprintf("%d month", months)
				}
			}
			if days > 0 {
				if months != 0 {
					res.valueString = res.valueString + ", "
				}
				if days > 1 {
					res.valueString = res.valueString + fmt.Sprintf("%d days", days)
				} else {
					res.valueString = res.valueString + fmt.Sprintf("%d day", days)
				}

			}
			if remainingHours != 0 || remainingMinutes != 0 || remainingSeconds != 0 {
				if days != 0 || (days == 0 && months != 0) {
					res.valueString = res.valueString + ", "
				}
				res.valueString = res.valueString + fmt.Sprintf("%d hours, %d minutes, %d seconds\n", remainingHours, remainingMinutes, remainingSeconds)
			}
		} else {
			res.valueString = fmt.Sprintf("%s\n", astruct.Duration1.String())
		}
	case "Anarrayofa":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.Anarrayofa {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Anotherarrayofb":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.Anotherarrayofb {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AnarrayofbUse":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.AnarrayofbUse {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Anarrayofb2Use":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range astruct.Anarrayofb2Use {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AnAstruct":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astruct.AnAstruct != nil {
			res.valueString = astruct.AnAstruct.Name
			res.ids = astruct.AnAstruct.GongGetUUID(stage)
		}
	case "TextFieldBespokeSize":
		res.valueString = astruct.TextFieldBespokeSize
	case "TextArea":
		res.valueString = astruct.TextArea
	case "AnInterface":
		res.GongFieldValueType = GongFieldValueTypePointer
		if __inst__, ok := GongUnwrapInterface(astruct.AnInterface); ok {
			res.valueString = __inst__.GetName()
			res.ids = __inst__.GongGetUUID(stage)
		} else if astruct.AnInterface != nil {
			if __named__, ok := any(astruct.AnInterface).(interface{ GetName() string }); ok {
				res.valueString = __named__.GetName()
			}
		}
	case "AnInterfaceSlice":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range astruct.AnInterfaceSlice {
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
	}
	return
}

func (astructbstruct2use *AstructBstruct2Use) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = astructbstruct2use.Name
	case "Bstrcut2":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astructbstruct2use.Bstrcut2 != nil {
			res.valueString = astructbstruct2use.Bstrcut2.Name
			res.ids = astructbstruct2use.Bstrcut2.GongGetUUID(stage)
		}
	}
	return
}

func (astructbstructuse *AstructBstructUse) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = astructbstructuse.Name
	case "Bstruct2":
		res.GongFieldValueType = GongFieldValueTypePointer
		if astructbstructuse.Bstruct2 != nil {
			res.valueString = astructbstructuse.Bstruct2.Name
			res.ids = astructbstructuse.Bstruct2.GongGetUUID(stage)
		}
	}
	return
}

func (bstruct *Bstruct) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = bstruct.Name
	case "Floatfield":
		res.valueString = fmt.Sprintf("%f", bstruct.Floatfield)
		res.valueFloat = bstruct.Floatfield
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Floatfield2":
		res.valueString = fmt.Sprintf("%f", bstruct.Floatfield2)
		res.valueFloat = bstruct.Floatfield2
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Intfield":
		res.valueString = fmt.Sprintf("%d", bstruct.Intfield)
		res.valueInt = bstruct.Intfield
		res.GongFieldValueType = GongFieldValueTypeInt
	}
	return
}

func (dstruct *Dstruct) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = dstruct.Name
	case "Anarrayofb":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range dstruct.Anarrayofb {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Gstruct":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dstruct.Gstruct != nil {
			res.valueString = dstruct.Gstruct.Name
			res.ids = dstruct.Gstruct.GongGetUUID(stage)
		}
	case "Gstructs":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range dstruct.Gstructs {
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

func (f0123456789012345678901234567890 *F0123456789012345678901234567890) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = f0123456789012345678901234567890.Name
	case "Date":
		res.valueString = f0123456789012345678901234567890.Date.String()
	}
	return
}

func (gstruct *Gstruct) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = gstruct.Name
	case "Floatfield":
		res.valueString = fmt.Sprintf("%f", gstruct.Floatfield)
		res.valueFloat = gstruct.Floatfield
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Floatfield2":
		res.valueString = fmt.Sprintf("%f", gstruct.Floatfield2)
		res.valueFloat = gstruct.Floatfield2
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Intfield":
		res.valueString = fmt.Sprintf("%d", gstruct.Intfield)
		res.valueInt = gstruct.Intfield
		res.GongFieldValueType = GongFieldValueTypeInt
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
func (astruct *Astruct) GongGetGongstructName() string {
	return "Astruct"
}

func (astructbstruct2use *AstructBstruct2Use) GongGetGongstructName() string {
	return "AstructBstruct2Use"
}

func (astructbstructuse *AstructBstructUse) GongGetGongstructName() string {
	return "AstructBstructUse"
}

func (bstruct *Bstruct) GongGetGongstructName() string {
	return "Bstruct"
}

func (dstruct *Dstruct) GongGetGongstructName() string {
	return "Dstruct"
}

func (f0123456789012345678901234567890 *F0123456789012345678901234567890) GongGetGongstructName() string {
	return "F0123456789012345678901234567890"
}

func (gstruct *Gstruct) GongGetGongstructName() string {
	return "Gstruct"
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
	__gong__rebuildMapString(stage.Astructs, &stage.Astructs_mapString)

	__gong__rebuildMapString(stage.AstructBstruct2Uses, &stage.AstructBstruct2Uses_mapString)

	__gong__rebuildMapString(stage.AstructBstructUses, &stage.AstructBstructUses_mapString)

	__gong__rebuildMapString(stage.Bstructs, &stage.Bstructs_mapString)

	__gong__rebuildMapString(stage.Dstructs, &stage.Dstructs_mapString)

	__gong__rebuildMapString(stage.F0123456789012345678901234567890s, &stage.F0123456789012345678901234567890s_mapString)

	__gong__rebuildMapString(stage.Gstructs, &stage.Gstructs_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

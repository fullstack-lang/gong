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
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common"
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
	Catalogs                map[*Catalog]struct{}
	Catalogs_instance       map[*Catalog]*Catalog
	Catalogs_mapString      map[string]*Catalog
	CatalogOrder            uint
	Catalog_stagedOrder     map[*Catalog]uint
	Catalog_orderStaged     map[uint]*Catalog
	Catalogs_reference      map[*Catalog]*Catalog
	Catalogs_referenceOrder map[*Catalog]uint

	// insertion point for slice of pointers maps
	Catalog_Item_reverseMap map[*DerivedItemType]*Catalog

	OnAfterCatalogCreateCallback GongOnAfterCreateInterface[Catalog]
	OnAfterCatalogUpdateCallback GongOnAfterUpdateInterface[Catalog]
	OnAfterCatalogDeleteCallback GongOnAfterDeleteInterface[Catalog]

	DerivedItemTypes                map[*DerivedItemType]struct{}
	DerivedItemTypes_instance       map[*DerivedItemType]*DerivedItemType
	DerivedItemTypes_mapString      map[string]*DerivedItemType
	DerivedItemTypeOrder            uint
	DerivedItemType_stagedOrder     map[*DerivedItemType]uint
	DerivedItemType_orderStaged     map[uint]*DerivedItemType
	DerivedItemTypes_reference      map[*DerivedItemType]*DerivedItemType
	DerivedItemTypes_referenceOrder map[*DerivedItemType]uint

	// insertion point for slice of pointers maps
	OnAfterDerivedItemTypeCreateCallback GongOnAfterCreateInterface[DerivedItemType]
	OnAfterDerivedItemTypeUpdateCallback GongOnAfterUpdateInterface[DerivedItemType]
	OnAfterDerivedItemTypeDeleteCallback GongOnAfterDeleteInterface[DerivedItemType]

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
	RefsStage *refs.Stage
	CommonStage *common.Stage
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
	__gong__clearReferences(&stage.Catalogs_reference, &stage.Catalogs_instance, &stage.Catalogs_referenceOrder)

	__gong__clearReferences(&stage.DerivedItemTypes_reference, &stage.DerivedItemTypes_instance, &stage.DerivedItemTypes_referenceOrder)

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
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
			cs.GongSquashSubStage(visited)
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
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
	__gong__clearReferences(&stage.Catalogs_reference, &stage.Catalogs_instance, &stage.Catalogs_referenceOrder)

	__gong__clearReferences(&stage.DerivedItemTypes_reference, &stage.DerivedItemTypes_instance, &stage.DerivedItemTypes_referenceOrder)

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
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	stage.PruneKnownExports(keepExportIdents)
	// insertion point for compacting orders
	__gong__compactStructOrders(stage, stage.Catalogs, stage.Catalog_stagedOrder, stage.Catalog_orderStaged, &stage.CatalogOrder, "complexrules", "Catalog", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder, stage.DerivedItemType_orderStaged, &stage.DerivedItemTypeOrder, "complexrules", "DerivedItemType", keepExportIdents)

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
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
}

// recomputeOrders recomputes the next order for each struct
// this is necessary because the order might have been incremented
// during the commits that have been discarded
// insertion point for max order recomputation
func (stage *Stage) recomputeOrders() {
	// insertion point for max order recomputation
	stage.CatalogOrder = __gong__recomputeOrder(stage, stage.Catalog_stagedOrder)

	stage.DerivedItemTypeOrder = __gong__recomputeOrder(stage, stage.DerivedItemType_stagedOrder)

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
func (*Catalog) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Catalogs, stage.Catalog_stagedOrder)
}

func (*Catalog) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Catalog_orderStaged[order]
}

func (*Catalog) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Catalogs_mapString
}

func (*Catalog) GongGetInstancesSet(stage *Stage) any {
	return &stage.Catalogs
}

func (*Catalog) GongNewInstance() any {
	return new(Catalog)
}

func (*DerivedItemType) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder)
}

func (*DerivedItemType) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DerivedItemType_orderStaged[order]
}

func (*DerivedItemType) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DerivedItemTypes_mapString
}

func (*DerivedItemType) GongGetInstancesSet(stage *Stage) any {
	return &stage.DerivedItemTypes
}

func (*DerivedItemType) GongNewInstance() any {
	return new(DerivedItemType)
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
	return "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models"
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
		Catalogs:           make(map[*Catalog]struct{}),
		Catalogs_mapString: make(map[string]*Catalog),

		DerivedItemTypes:           make(map[*DerivedItemType]struct{}),
		DerivedItemTypes_mapString: make(map[string]*DerivedItemType),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		Catalog_stagedOrder: make(map[*Catalog]uint),
		Catalog_orderStaged: make(map[uint]*Catalog),
		Catalogs_reference:  make(map[*Catalog]*Catalog),

		DerivedItemType_stagedOrder: make(map[*DerivedItemType]uint),
		DerivedItemType_orderStaged: make(map[uint]*DerivedItemType),
		DerivedItemTypes_reference:  make(map[*DerivedItemType]*DerivedItemType),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"Catalog": &CatalogUnmarshaller{},

			"DerivedItemType": &DerivedItemTypeUnmarshaller{},

			// end of insertion point
		},
	}
	stage.StageCore.SetName(name)
	stage.StageCore.SetNavigationMode(GongNavigationModeNormal)
	subPath_CommonStage := "common"
	if name != "" {
		subPath_CommonStage = name + "_common"
	}
	stage.CommonStage = common.NewStage(subPath_CommonStage)
	subPath_RefsStage := "refs"
	if name != "" {
		subPath_RefsStage = name + "_refs"
	}
	stage.RefsStage = refs.NewStage(subPath_RefsStage)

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
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.CommonStage.Commit()
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.RefsStage.Commit()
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
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

func (stage *Stage) ComputeInstancesNb() {
	if stage.CommonStage != nil {
		stage.CommonStage.ComputeInstancesNb()
	}
	if stage.RefsStage != nil {
		stage.RefsStage.ComputeInstancesNb()
	}
	// insertion point for computing the map of number of instances per gongstruct
	stage.Map_GongStructName_InstancesNb["Catalog"] = len(stage.Catalogs)
	stage.Map_GongStructName_InstancesNb["DerivedItemType"] = len(stage.DerivedItemTypes)
}

func (stage *Stage) Checkout() {
	stage.GongCheckoutOnce(make(map[any]bool))
}

func (stage *Stage) GongCheckoutOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.CommonStage.Checkout()
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.RefsStage.Checkout()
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
// Stage puts catalog to the model stage
func (catalog *Catalog) Stage(stage *Stage) *Catalog {
	__gong__stage(stage.Catalogs, stage.Catalog_stagedOrder, stage.Catalog_orderStaged, &stage.CatalogOrder, stage.Catalogs_mapString, catalog, catalog.Name)
	return catalog
}

// StagePreserveOrder puts catalog to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CatalogOrder
// - update stage.CatalogOrder accordingly
func (catalog *Catalog) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Catalogs, stage.Catalog_stagedOrder, stage.Catalog_orderStaged, &stage.CatalogOrder, stage.Catalogs_mapString, catalog, order, catalog.Name)
}

// Unstage removes catalog off the model stage
func (catalog *Catalog) Unstage(stage *Stage) *Catalog {
	__gong__unstage(stage.Catalogs, stage.Catalogs_mapString, catalog, catalog.Name)
	return catalog
}

// UnstageVoid removes catalog off the model stage
func (catalog *Catalog) UnstageVoid(stage *Stage) {
	catalog.Unstage(stage)
}

func (catalog *Catalog) StageVoid(stage *Stage) {
	catalog.Stage(stage)
}

// for satisfaction of GongStruct interface
func (catalog *Catalog) GetName() (res string) {
	if catalog == nil {
		return ""
	}
	return catalog.Name
}

// for satisfaction of GongStruct interface
func (catalog *Catalog) SetName(name string) {
	catalog.Name = name
}

// Stage puts deriveditemtype to the model stage
func (deriveditemtype *DerivedItemType) Stage(stage *Stage) *DerivedItemType {
	__gong__stage(stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder, stage.DerivedItemType_orderStaged, &stage.DerivedItemTypeOrder, stage.DerivedItemTypes_mapString, deriveditemtype, deriveditemtype.Name)
	return deriveditemtype
}

// StagePreserveOrder puts deriveditemtype to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DerivedItemTypeOrder
// - update stage.DerivedItemTypeOrder accordingly
func (deriveditemtype *DerivedItemType) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder, stage.DerivedItemType_orderStaged, &stage.DerivedItemTypeOrder, stage.DerivedItemTypes_mapString, deriveditemtype, order, deriveditemtype.Name)
}

// Unstage removes deriveditemtype off the model stage
func (deriveditemtype *DerivedItemType) Unstage(stage *Stage) *DerivedItemType {
	__gong__unstage(stage.DerivedItemTypes, stage.DerivedItemTypes_mapString, deriveditemtype, deriveditemtype.Name)
	return deriveditemtype
}

// UnstageVoid removes deriveditemtype off the model stage
func (deriveditemtype *DerivedItemType) UnstageVoid(stage *Stage) {
	deriveditemtype.Unstage(stage)
}

func (deriveditemtype *DerivedItemType) StageVoid(stage *Stage) {
	deriveditemtype.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deriveditemtype *DerivedItemType) GetName() (res string) {
	if deriveditemtype == nil {
		return ""
	}
	return deriveditemtype.Name
}

// for satisfaction of GongStruct interface
func (deriveditemtype *DerivedItemType) SetName(name string) {
	deriveditemtype.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.Catalogs, &stage.Catalogs_mapString, &stage.Catalog_stagedOrder, &stage.CatalogOrder)

	__gong__resetStageType(&stage.DerivedItemTypes, &stage.DerivedItemTypes_mapString, &stage.DerivedItemType_stagedOrder, &stage.DerivedItemTypeOrder)

	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.StageCore.ResetExportState()
	if stage.CommonStage != nil {
		if cs, ok := any(stage.CommonStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.CommonStage.Reset()
		}
	}
	if stage.RefsStage != nil {
		if cs, ok := any(stage.RefsStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.RefsStage.Reset()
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
	case *Catalog:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DerivedItemType:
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
func (Catalog) GongGetAssociationName() any {
	return &Catalog{
			Item: []*DerivedItemType{{Name: "Item"}},
	}
}

func (DerivedItemType) GongGetAssociationName() any {
	return &DerivedItemType{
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
	// reverse maps of direct associations of Catalog
	case Catalog:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DerivedItemType
	case DerivedItemType:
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
	// reverse maps of direct associations of Catalog
	case Catalog:
		switch fieldname {
		// insertion point for per direct association field
		case "Item":
			res := make(map[*DerivedItemType][]*Catalog)
			for catalog := range stage.Catalogs {
				for _, deriveditemtype_ := range catalog.Item {
					res[deriveditemtype_] = append(res[deriveditemtype_], catalog)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DerivedItemType
	case DerivedItemType:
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
func (*Catalog) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*DerivedItemType) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Catalog",
			Fieldname: "Item",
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
func (catalog *Catalog) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Item",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DerivedItemType",
		},
	}
	return
}

func (deriveditemtype *DerivedItemType) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Code",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Score",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "TargetRef",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "OptionA",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "OptionB",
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
func (catalog *Catalog) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = catalog.Name
	case "Item":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range catalog.Item {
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

func (deriveditemtype *DerivedItemType) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deriveditemtype.Name
	case "Code":
		res.valueString = deriveditemtype.Code
	case "Score":
		res.valueString = deriveditemtype.Score
	case "TargetRef":
		res.valueString = deriveditemtype.TargetRef
	case "OptionA":
		res.valueString = deriveditemtype.OptionA
	case "OptionB":
		res.valueString = fmt.Sprintf("%d", deriveditemtype.OptionB)
		res.valueInt = deriveditemtype.OptionB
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
func (catalog *Catalog) GongGetGongstructName() string {
	return "Catalog"
}

func (deriveditemtype *DerivedItemType) GongGetGongstructName() string {
	return "DerivedItemType"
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
	__gong__rebuildMapString(stage.Catalogs, &stage.Catalogs_mapString)

	__gong__rebuildMapString(stage.DerivedItemTypes, &stage.DerivedItemTypes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

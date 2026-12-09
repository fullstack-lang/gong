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
	CommitEntrys                map[*CommitEntry]struct{}
	CommitEntrys_instance       map[*CommitEntry]*CommitEntry
	CommitEntrys_mapString      map[string]*CommitEntry
	CommitEntryOrder            uint
	CommitEntry_stagedOrder     map[*CommitEntry]uint
	CommitEntry_orderStaged     map[uint]*CommitEntry
	CommitEntrys_reference      map[*CommitEntry]*CommitEntry
	CommitEntrys_referenceOrder map[*CommitEntry]uint

	// insertion point for slice of pointers maps
	OnAfterCommitEntryCreateCallback GongOnAfterCreateInterface[CommitEntry]
	OnAfterCommitEntryUpdateCallback GongOnAfterUpdateInterface[CommitEntry]
	OnAfterCommitEntryDeleteCallback GongOnAfterDeleteInterface[CommitEntry]

	FileStatuss                map[*FileStatus]struct{}
	FileStatuss_instance       map[*FileStatus]*FileStatus
	FileStatuss_mapString      map[string]*FileStatus
	FileStatusOrder            uint
	FileStatus_stagedOrder     map[*FileStatus]uint
	FileStatus_orderStaged     map[uint]*FileStatus
	FileStatuss_reference      map[*FileStatus]*FileStatus
	FileStatuss_referenceOrder map[*FileStatus]uint

	// insertion point for slice of pointers maps
	OnAfterFileStatusCreateCallback GongOnAfterCreateInterface[FileStatus]
	OnAfterFileStatusUpdateCallback GongOnAfterUpdateInterface[FileStatus]
	OnAfterFileStatusDeleteCallback GongOnAfterDeleteInterface[FileStatus]

	Repositorys                map[*Repository]struct{}
	Repositorys_instance       map[*Repository]*Repository
	Repositorys_mapString      map[string]*Repository
	RepositoryOrder            uint
	Repository_stagedOrder     map[*Repository]uint
	Repository_orderStaged     map[uint]*Repository
	Repositorys_reference      map[*Repository]*Repository
	Repositorys_referenceOrder map[*Repository]uint

	// insertion point for slice of pointers maps
	Repository_StagedFiles_reverseMap map[*FileStatus]*Repository

	Repository_UnstagedFiles_reverseMap map[*FileStatus]*Repository

	Repository_Commits_reverseMap map[*CommitEntry]*Repository

	OnAfterRepositoryCreateCallback GongOnAfterCreateInterface[Repository]
	OnAfterRepositoryUpdateCallback GongOnAfterUpdateInterface[Repository]
	OnAfterRepositoryDeleteCallback GongOnAfterDeleteInterface[Repository]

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
	__gong__clearReferences(&stage.CommitEntrys_reference, &stage.CommitEntrys_instance, &stage.CommitEntrys_referenceOrder)

	__gong__clearReferences(&stage.FileStatuss_reference, &stage.FileStatuss_instance, &stage.FileStatuss_referenceOrder)

	__gong__clearReferences(&stage.Repositorys_reference, &stage.Repositorys_instance, &stage.Repositorys_referenceOrder)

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
	__gong__clearReferences(&stage.CommitEntrys_reference, &stage.CommitEntrys_instance, &stage.CommitEntrys_referenceOrder)

	__gong__clearReferences(&stage.FileStatuss_reference, &stage.FileStatuss_instance, &stage.FileStatuss_referenceOrder)

	__gong__clearReferences(&stage.Repositorys_reference, &stage.Repositorys_instance, &stage.Repositorys_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.CommitEntrys, stage.CommitEntry_stagedOrder, stage.CommitEntry_orderStaged, &stage.CommitEntryOrder, "git", "CommitEntry", keepExportIdents)

	__gong__compactStructOrders(stage, stage.FileStatuss, stage.FileStatus_stagedOrder, stage.FileStatus_orderStaged, &stage.FileStatusOrder, "git", "FileStatus", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Repositorys, stage.Repository_stagedOrder, stage.Repository_orderStaged, &stage.RepositoryOrder, "git", "Repository", keepExportIdents)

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
	stage.CommitEntryOrder = __gong__recomputeOrder(stage, stage.CommitEntry_stagedOrder)

	stage.FileStatusOrder = __gong__recomputeOrder(stage, stage.FileStatus_stagedOrder)

	stage.RepositoryOrder = __gong__recomputeOrder(stage, stage.Repository_stagedOrder)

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
func (*CommitEntry) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CommitEntrys, stage.CommitEntry_stagedOrder)
}

func (*CommitEntry) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CommitEntry_orderStaged[order]
}

func (*CommitEntry) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CommitEntrys_mapString
}

func (*CommitEntry) GongGetInstancesSet(stage *Stage) any {
	return &stage.CommitEntrys
}

func (*CommitEntry) GongNewInstance() any {
	return new(CommitEntry)
}

func (*FileStatus) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.FileStatuss, stage.FileStatus_stagedOrder)
}

func (*FileStatus) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.FileStatus_orderStaged[order]
}

func (*FileStatus) GongGetInstancesMapByName(stage *Stage) any {
	return stage.FileStatuss_mapString
}

func (*FileStatus) GongGetInstancesSet(stage *Stage) any {
	return &stage.FileStatuss
}

func (*FileStatus) GongNewInstance() any {
	return new(FileStatus)
}

func (*Repository) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Repositorys, stage.Repository_stagedOrder)
}

func (*Repository) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Repository_orderStaged[order]
}

func (*Repository) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Repositorys_mapString
}

func (*Repository) GongGetInstancesSet(stage *Stage) any {
	return &stage.Repositorys
}

func (*Repository) GongNewInstance() any {
	return new(Repository)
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
	return "github.com/fullstack-lang/gong/app/git/go/models"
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
		CommitEntrys:           make(map[*CommitEntry]struct{}),
		CommitEntrys_mapString: make(map[string]*CommitEntry),

		FileStatuss:           make(map[*FileStatus]struct{}),
		FileStatuss_mapString: make(map[string]*FileStatus),

		Repositorys:           make(map[*Repository]struct{}),
		Repositorys_mapString: make(map[string]*Repository),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		CommitEntry_stagedOrder: make(map[*CommitEntry]uint),
		CommitEntry_orderStaged: make(map[uint]*CommitEntry),
		CommitEntrys_reference:  make(map[*CommitEntry]*CommitEntry),

		FileStatus_stagedOrder: make(map[*FileStatus]uint),
		FileStatus_orderStaged: make(map[uint]*FileStatus),
		FileStatuss_reference:  make(map[*FileStatus]*FileStatus),

		Repository_stagedOrder: make(map[*Repository]uint),
		Repository_orderStaged: make(map[uint]*Repository),
		Repositorys_reference:  make(map[*Repository]*Repository),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"CommitEntry": &CommitEntryUnmarshaller{},

			"FileStatus": &FileStatusUnmarshaller{},

			"Repository": &RepositoryUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["CommitEntry"] = len(stage.CommitEntrys)
	stage.Map_GongStructName_InstancesNb["FileStatus"] = len(stage.FileStatuss)
	stage.Map_GongStructName_InstancesNb["Repository"] = len(stage.Repositorys)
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
// Stage puts commitentry to the model stage
func (commitentry *CommitEntry) Stage(stage *Stage) *CommitEntry {
	__gong__stage(stage.CommitEntrys, stage.CommitEntry_stagedOrder, stage.CommitEntry_orderStaged, &stage.CommitEntryOrder, stage.CommitEntrys_mapString, commitentry, commitentry.Name)
	return commitentry
}

// StagePreserveOrder puts commitentry to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CommitEntryOrder
// - update stage.CommitEntryOrder accordingly
func (commitentry *CommitEntry) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CommitEntrys, stage.CommitEntry_stagedOrder, stage.CommitEntry_orderStaged, &stage.CommitEntryOrder, stage.CommitEntrys_mapString, commitentry, order, commitentry.Name)
}

// Unstage removes commitentry off the model stage
func (commitentry *CommitEntry) Unstage(stage *Stage) *CommitEntry {
	__gong__unstage(stage.CommitEntrys, stage.CommitEntrys_mapString, commitentry, commitentry.Name)
	return commitentry
}

// UnstageVoid removes commitentry off the model stage
func (commitentry *CommitEntry) UnstageVoid(stage *Stage) {
	commitentry.Unstage(stage)
}

func (commitentry *CommitEntry) StageVoid(stage *Stage) {
	commitentry.Stage(stage)
}

// for satisfaction of GongStruct interface
func (commitentry *CommitEntry) GetName() (res string) {
	if commitentry == nil {
		return ""
	}
	return commitentry.Name
}

// for satisfaction of GongStruct interface
func (commitentry *CommitEntry) SetName(name string) {
	commitentry.Name = name
}

// Stage puts filestatus to the model stage
func (filestatus *FileStatus) Stage(stage *Stage) *FileStatus {
	__gong__stage(stage.FileStatuss, stage.FileStatus_stagedOrder, stage.FileStatus_orderStaged, &stage.FileStatusOrder, stage.FileStatuss_mapString, filestatus, filestatus.Name)
	return filestatus
}

// StagePreserveOrder puts filestatus to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FileStatusOrder
// - update stage.FileStatusOrder accordingly
func (filestatus *FileStatus) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.FileStatuss, stage.FileStatus_stagedOrder, stage.FileStatus_orderStaged, &stage.FileStatusOrder, stage.FileStatuss_mapString, filestatus, order, filestatus.Name)
}

// Unstage removes filestatus off the model stage
func (filestatus *FileStatus) Unstage(stage *Stage) *FileStatus {
	__gong__unstage(stage.FileStatuss, stage.FileStatuss_mapString, filestatus, filestatus.Name)
	return filestatus
}

// UnstageVoid removes filestatus off the model stage
func (filestatus *FileStatus) UnstageVoid(stage *Stage) {
	filestatus.Unstage(stage)
}

func (filestatus *FileStatus) StageVoid(stage *Stage) {
	filestatus.Stage(stage)
}

// for satisfaction of GongStruct interface
func (filestatus *FileStatus) GetName() (res string) {
	if filestatus == nil {
		return ""
	}
	return filestatus.Name
}

// for satisfaction of GongStruct interface
func (filestatus *FileStatus) SetName(name string) {
	filestatus.Name = name
}

// Stage puts repository to the model stage
func (repository *Repository) Stage(stage *Stage) *Repository {
	__gong__stage(stage.Repositorys, stage.Repository_stagedOrder, stage.Repository_orderStaged, &stage.RepositoryOrder, stage.Repositorys_mapString, repository, repository.Name)
	return repository
}

// StagePreserveOrder puts repository to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RepositoryOrder
// - update stage.RepositoryOrder accordingly
func (repository *Repository) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Repositorys, stage.Repository_stagedOrder, stage.Repository_orderStaged, &stage.RepositoryOrder, stage.Repositorys_mapString, repository, order, repository.Name)
}

// Unstage removes repository off the model stage
func (repository *Repository) Unstage(stage *Stage) *Repository {
	__gong__unstage(stage.Repositorys, stage.Repositorys_mapString, repository, repository.Name)
	return repository
}

// UnstageVoid removes repository off the model stage
func (repository *Repository) UnstageVoid(stage *Stage) {
	repository.Unstage(stage)
}

func (repository *Repository) StageVoid(stage *Stage) {
	repository.Stage(stage)
}

// for satisfaction of GongStruct interface
func (repository *Repository) GetName() (res string) {
	if repository == nil {
		return ""
	}
	return repository.Name
}

// for satisfaction of GongStruct interface
func (repository *Repository) SetName(name string) {
	repository.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.CommitEntrys, &stage.CommitEntrys_mapString, &stage.CommitEntry_stagedOrder, &stage.CommitEntryOrder)

	__gong__resetStageType(&stage.FileStatuss, &stage.FileStatuss_mapString, &stage.FileStatus_stagedOrder, &stage.FileStatusOrder)

	__gong__resetStageType(&stage.Repositorys, &stage.Repositorys_mapString, &stage.Repository_stagedOrder, &stage.RepositoryOrder)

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
	case *CommitEntry:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *FileStatus:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Repository:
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
func (CommitEntry) GongGetAssociationName() any {
	return &CommitEntry{
	}
}

func (FileStatus) GongGetAssociationName() any {
	return &FileStatus{
	}
}

func (Repository) GongGetAssociationName() any {
	return &Repository{
			StagedFiles: []*FileStatus{{Name: "StagedFiles"}},
			UnstagedFiles: []*FileStatus{{Name: "UnstagedFiles"}},
			Commits: []*CommitEntry{{Name: "Commits"}},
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
	// reverse maps of direct associations of CommitEntry
	case CommitEntry:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileStatus
	case FileStatus:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Repository
	case Repository:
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
	// reverse maps of direct associations of CommitEntry
	case CommitEntry:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileStatus
	case FileStatus:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Repository
	case Repository:
		switch fieldname {
		// insertion point for per direct association field
		case "StagedFiles":
			res := make(map[*FileStatus][]*Repository)
			for repository := range stage.Repositorys {
				for _, filestatus_ := range repository.StagedFiles {
					res[filestatus_] = append(res[filestatus_], repository)
				}
			}
			return any(res).(map[*End][]*Start)
		case "UnstagedFiles":
			res := make(map[*FileStatus][]*Repository)
			for repository := range stage.Repositorys {
				for _, filestatus_ := range repository.UnstagedFiles {
					res[filestatus_] = append(res[filestatus_], repository)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Commits":
			res := make(map[*CommitEntry][]*Repository)
			for repository := range stage.Repositorys {
				for _, commitentry_ := range repository.Commits {
					res[commitentry_] = append(res[commitentry_], repository)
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
func (*CommitEntry) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Repository",
			Fieldname: "Commits",
		},
	}
}

func (*FileStatus) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Repository",
			Fieldname: "StagedFiles",
		},
		{
			GongstructName: "Repository",
			Fieldname: "UnstagedFiles",
		},
	}
}

func (*Repository) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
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
func (commitentry *CommitEntry) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Hash",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ShortHash",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Subject",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "AuthorName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "AuthorEmail",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "CommittedAt",
			GongFieldValueType: GongFieldValueTypeDate,
		},
		{
			Name:               "FilesChanged",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Additions",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Deletions",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Message",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "UnifiedPatch",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (filestatus *FileStatus) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FilePath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Area",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "FileAreaEnum",
		},
		{
			Name:               "StatusCode",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsStaged",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsBinary",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Additions",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Deletions",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "UnifiedDiff",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (repository *Repository) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "RepoState",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "RepoStateEnum",
		},
		{
			Name:               "BranchName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "HeadShortHash",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "TotalFilesCount",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "AuthorName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "AuthorEmail",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "CommitMessage",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "AutoStageAll",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "StatusBanner",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SelectionKind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "SelectionKindEnum",
		},
		{
			Name:               "SelectedKey",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsStagedNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsUnstagedNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsCommitsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "StagedFiles",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "FileStatus",
		},
		{
			Name:                 "UnstagedFiles",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "FileStatus",
		},
		{
			Name:                 "Commits",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CommitEntry",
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
func (commitentry *CommitEntry) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = commitentry.Name
	case "Hash":
		res.valueString = commitentry.Hash
	case "ShortHash":
		res.valueString = commitentry.ShortHash
	case "Subject":
		res.valueString = commitentry.Subject
	case "AuthorName":
		res.valueString = commitentry.AuthorName
	case "AuthorEmail":
		res.valueString = commitentry.AuthorEmail
	case "CommittedAt":
		res.valueString = commitentry.CommittedAt.String()
	case "FilesChanged":
		res.valueString = fmt.Sprintf("%d", commitentry.FilesChanged)
		res.valueInt = commitentry.FilesChanged
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Additions":
		res.valueString = fmt.Sprintf("%d", commitentry.Additions)
		res.valueInt = commitentry.Additions
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Deletions":
		res.valueString = fmt.Sprintf("%d", commitentry.Deletions)
		res.valueInt = commitentry.Deletions
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Message":
		res.valueString = commitentry.Message
	case "UnifiedPatch":
		res.valueString = commitentry.UnifiedPatch
	}
	return
}

func (filestatus *FileStatus) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = filestatus.Name
	case "FilePath":
		res.valueString = filestatus.FilePath
	case "Area":
		enum := filestatus.Area
		res.valueString = enum.ToCodeString()
	case "StatusCode":
		res.valueString = filestatus.StatusCode
	case "IsStaged":
		res.valueString = fmt.Sprintf("%t", filestatus.IsStaged)
		res.valueBool = filestatus.IsStaged
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsBinary":
		res.valueString = fmt.Sprintf("%t", filestatus.IsBinary)
		res.valueBool = filestatus.IsBinary
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Additions":
		res.valueString = fmt.Sprintf("%d", filestatus.Additions)
		res.valueInt = filestatus.Additions
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Deletions":
		res.valueString = fmt.Sprintf("%d", filestatus.Deletions)
		res.valueInt = filestatus.Deletions
		res.GongFieldValueType = GongFieldValueTypeInt
	case "UnifiedDiff":
		res.valueString = filestatus.UnifiedDiff
	}
	return
}

func (repository *Repository) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = repository.Name
	case "RepoState":
		enum := repository.RepoState
		res.valueString = enum.ToCodeString()
	case "BranchName":
		res.valueString = repository.BranchName
	case "HeadShortHash":
		res.valueString = repository.HeadShortHash
	case "TotalFilesCount":
		res.valueString = fmt.Sprintf("%d", repository.TotalFilesCount)
		res.valueInt = repository.TotalFilesCount
		res.GongFieldValueType = GongFieldValueTypeInt
	case "AuthorName":
		res.valueString = repository.AuthorName
	case "AuthorEmail":
		res.valueString = repository.AuthorEmail
	case "CommitMessage":
		res.valueString = repository.CommitMessage
	case "AutoStageAll":
		res.valueString = fmt.Sprintf("%t", repository.AutoStageAll)
		res.valueBool = repository.AutoStageAll
		res.GongFieldValueType = GongFieldValueTypeBool
	case "StatusBanner":
		res.valueString = repository.StatusBanner
	case "SelectionKind":
		enum := repository.SelectionKind
		res.valueString = enum.ToCodeString()
	case "SelectedKey":
		res.valueString = repository.SelectedKey
	case "IsStagedNodeExpanded":
		res.valueString = fmt.Sprintf("%t", repository.IsStagedNodeExpanded)
		res.valueBool = repository.IsStagedNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsUnstagedNodeExpanded":
		res.valueString = fmt.Sprintf("%t", repository.IsUnstagedNodeExpanded)
		res.valueBool = repository.IsUnstagedNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsCommitsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", repository.IsCommitsNodeExpanded)
		res.valueBool = repository.IsCommitsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "StagedFiles":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range repository.StagedFiles {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "UnstagedFiles":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range repository.UnstagedFiles {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Commits":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range repository.Commits {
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
func (commitentry *CommitEntry) GongGetGongstructName() string {
	return "CommitEntry"
}

func (filestatus *FileStatus) GongGetGongstructName() string {
	return "FileStatus"
}

func (repository *Repository) GongGetGongstructName() string {
	return "Repository"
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
	__gong__rebuildMapString(stage.CommitEntrys, &stage.CommitEntrys_mapString)

	__gong__rebuildMapString(stage.FileStatuss, &stage.FileStatuss_mapString)

	__gong__rebuildMapString(stage.Repositorys, &stage.Repositorys_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

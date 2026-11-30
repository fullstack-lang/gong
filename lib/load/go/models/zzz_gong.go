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
	DirectoryToSyncs                map[*DirectoryToSync]struct{}
	DirectoryToSyncs_instance       map[*DirectoryToSync]*DirectoryToSync
	DirectoryToSyncs_mapString      map[string]*DirectoryToSync
	DirectoryToSyncOrder            uint
	DirectoryToSync_stagedOrder     map[*DirectoryToSync]uint
	DirectoryToSync_orderStaged     map[uint]*DirectoryToSync
	DirectoryToSyncs_reference      map[*DirectoryToSync]*DirectoryToSync
	DirectoryToSyncs_referenceOrder map[*DirectoryToSync]uint

	// insertion point for slice of pointers maps
	OnAfterDirectoryToSyncCreateCallback GongOnAfterCreateInterface[DirectoryToSync]
	OnAfterDirectoryToSyncUpdateCallback GongOnAfterUpdateInterface[DirectoryToSync]
	OnAfterDirectoryToSyncDeleteCallback GongOnAfterDeleteInterface[DirectoryToSync]

	DirectoryToUploads                map[*DirectoryToUpload]struct{}
	DirectoryToUploads_instance       map[*DirectoryToUpload]*DirectoryToUpload
	DirectoryToUploads_mapString      map[string]*DirectoryToUpload
	DirectoryToUploadOrder            uint
	DirectoryToUpload_stagedOrder     map[*DirectoryToUpload]uint
	DirectoryToUpload_orderStaged     map[uint]*DirectoryToUpload
	DirectoryToUploads_reference      map[*DirectoryToUpload]*DirectoryToUpload
	DirectoryToUploads_referenceOrder map[*DirectoryToUpload]uint

	// insertion point for slice of pointers maps
	OnAfterDirectoryToUploadCreateCallback GongOnAfterCreateInterface[DirectoryToUpload]
	OnAfterDirectoryToUploadUpdateCallback GongOnAfterUpdateInterface[DirectoryToUpload]
	OnAfterDirectoryToUploadDeleteCallback GongOnAfterDeleteInterface[DirectoryToUpload]

	FileToDownloads                map[*FileToDownload]struct{}
	FileToDownloads_instance       map[*FileToDownload]*FileToDownload
	FileToDownloads_mapString      map[string]*FileToDownload
	FileToDownloadOrder            uint
	FileToDownload_stagedOrder     map[*FileToDownload]uint
	FileToDownload_orderStaged     map[uint]*FileToDownload
	FileToDownloads_reference      map[*FileToDownload]*FileToDownload
	FileToDownloads_referenceOrder map[*FileToDownload]uint

	// insertion point for slice of pointers maps
	OnAfterFileToDownloadCreateCallback GongOnAfterCreateInterface[FileToDownload]
	OnAfterFileToDownloadUpdateCallback GongOnAfterUpdateInterface[FileToDownload]
	OnAfterFileToDownloadDeleteCallback GongOnAfterDeleteInterface[FileToDownload]

	FileToUploads                map[*FileToUpload]struct{}
	FileToUploads_instance       map[*FileToUpload]*FileToUpload
	FileToUploads_mapString      map[string]*FileToUpload
	FileToUploadOrder            uint
	FileToUpload_stagedOrder     map[*FileToUpload]uint
	FileToUpload_orderStaged     map[uint]*FileToUpload
	FileToUploads_reference      map[*FileToUpload]*FileToUpload
	FileToUploads_referenceOrder map[*FileToUpload]uint

	// insertion point for slice of pointers maps
	OnAfterFileToUploadCreateCallback GongOnAfterCreateInterface[FileToUpload]
	OnAfterFileToUploadUpdateCallback GongOnAfterUpdateInterface[FileToUpload]
	OnAfterFileToUploadDeleteCallback GongOnAfterDeleteInterface[FileToUpload]

	Messages                map[*Message]struct{}
	Messages_instance       map[*Message]*Message
	Messages_mapString      map[string]*Message
	MessageOrder            uint
	Message_stagedOrder     map[*Message]uint
	Message_orderStaged     map[uint]*Message
	Messages_reference      map[*Message]*Message
	Messages_referenceOrder map[*Message]uint

	// insertion point for slice of pointers maps
	OnAfterMessageCreateCallback GongOnAfterCreateInterface[Message]
	OnAfterMessageUpdateCallback GongOnAfterUpdateInterface[Message]
	OnAfterMessageDeleteCallback GongOnAfterDeleteInterface[Message]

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
	__gong__clearReferences(&stage.DirectoryToSyncs_reference, &stage.DirectoryToSyncs_instance, &stage.DirectoryToSyncs_referenceOrder)

	__gong__clearReferences(&stage.DirectoryToUploads_reference, &stage.DirectoryToUploads_instance, &stage.DirectoryToUploads_referenceOrder)

	__gong__clearReferences(&stage.FileToDownloads_reference, &stage.FileToDownloads_instance, &stage.FileToDownloads_referenceOrder)

	__gong__clearReferences(&stage.FileToUploads_reference, &stage.FileToUploads_instance, &stage.FileToUploads_referenceOrder)

	__gong__clearReferences(&stage.Messages_reference, &stage.Messages_instance, &stage.Messages_referenceOrder)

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
	__gong__clearReferences(&stage.DirectoryToSyncs_reference, &stage.DirectoryToSyncs_instance, &stage.DirectoryToSyncs_referenceOrder)

	__gong__clearReferences(&stage.DirectoryToUploads_reference, &stage.DirectoryToUploads_instance, &stage.DirectoryToUploads_referenceOrder)

	__gong__clearReferences(&stage.FileToDownloads_reference, &stage.FileToDownloads_instance, &stage.FileToDownloads_referenceOrder)

	__gong__clearReferences(&stage.FileToUploads_reference, &stage.FileToUploads_instance, &stage.FileToUploads_referenceOrder)

	__gong__clearReferences(&stage.Messages_reference, &stage.Messages_instance, &stage.Messages_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder, stage.DirectoryToSync_orderStaged, &stage.DirectoryToSyncOrder, "load", "DirectoryToSync", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder, stage.DirectoryToUpload_orderStaged, &stage.DirectoryToUploadOrder, "load", "DirectoryToUpload", keepExportIdents)

	__gong__compactStructOrders(stage, stage.FileToDownloads, stage.FileToDownload_stagedOrder, stage.FileToDownload_orderStaged, &stage.FileToDownloadOrder, "load", "FileToDownload", keepExportIdents)

	__gong__compactStructOrders(stage, stage.FileToUploads, stage.FileToUpload_stagedOrder, stage.FileToUpload_orderStaged, &stage.FileToUploadOrder, "load", "FileToUpload", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Messages, stage.Message_stagedOrder, stage.Message_orderStaged, &stage.MessageOrder, "load", "Message", keepExportIdents)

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
	stage.DirectoryToSyncOrder = __gong__recomputeOrder(stage, stage.DirectoryToSync_stagedOrder)

	stage.DirectoryToUploadOrder = __gong__recomputeOrder(stage, stage.DirectoryToUpload_stagedOrder)

	stage.FileToDownloadOrder = __gong__recomputeOrder(stage, stage.FileToDownload_stagedOrder)

	stage.FileToUploadOrder = __gong__recomputeOrder(stage, stage.FileToUpload_stagedOrder)

	stage.MessageOrder = __gong__recomputeOrder(stage, stage.Message_stagedOrder)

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
func (*DirectoryToSync) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder)
}

func (*DirectoryToSync) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DirectoryToSync_orderStaged[order]
}

func (*DirectoryToSync) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DirectoryToSyncs_mapString
}

func (*DirectoryToSync) GongGetInstancesSet(stage *Stage) any {
	return &stage.DirectoryToSyncs
}

func (*DirectoryToSync) GongNewInstance() any {
	return new(DirectoryToSync)
}

func (*DirectoryToUpload) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder)
}

func (*DirectoryToUpload) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DirectoryToUpload_orderStaged[order]
}

func (*DirectoryToUpload) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DirectoryToUploads_mapString
}

func (*DirectoryToUpload) GongGetInstancesSet(stage *Stage) any {
	return &stage.DirectoryToUploads
}

func (*DirectoryToUpload) GongNewInstance() any {
	return new(DirectoryToUpload)
}

func (*FileToDownload) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.FileToDownloads, stage.FileToDownload_stagedOrder)
}

func (*FileToDownload) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.FileToDownload_orderStaged[order]
}

func (*FileToDownload) GongGetInstancesMapByName(stage *Stage) any {
	return stage.FileToDownloads_mapString
}

func (*FileToDownload) GongGetInstancesSet(stage *Stage) any {
	return &stage.FileToDownloads
}

func (*FileToDownload) GongNewInstance() any {
	return new(FileToDownload)
}

func (*FileToUpload) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.FileToUploads, stage.FileToUpload_stagedOrder)
}

func (*FileToUpload) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.FileToUpload_orderStaged[order]
}

func (*FileToUpload) GongGetInstancesMapByName(stage *Stage) any {
	return stage.FileToUploads_mapString
}

func (*FileToUpload) GongGetInstancesSet(stage *Stage) any {
	return &stage.FileToUploads
}

func (*FileToUpload) GongNewInstance() any {
	return new(FileToUpload)
}

func (*Message) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Messages, stage.Message_stagedOrder)
}

func (*Message) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Message_orderStaged[order]
}

func (*Message) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Messages_mapString
}

func (*Message) GongGetInstancesSet(stage *Stage) any {
	return &stage.Messages
}

func (*Message) GongNewInstance() any {
	return new(Message)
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
	return "github.com/fullstack-lang/gong/lib/load/go/models"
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
		DirectoryToSyncs:           make(map[*DirectoryToSync]struct{}),
		DirectoryToSyncs_mapString: make(map[string]*DirectoryToSync),

		DirectoryToUploads:           make(map[*DirectoryToUpload]struct{}),
		DirectoryToUploads_mapString: make(map[string]*DirectoryToUpload),

		FileToDownloads:           make(map[*FileToDownload]struct{}),
		FileToDownloads_mapString: make(map[string]*FileToDownload),

		FileToUploads:           make(map[*FileToUpload]struct{}),
		FileToUploads_mapString: make(map[string]*FileToUpload),

		Messages:           make(map[*Message]struct{}),
		Messages_mapString: make(map[string]*Message),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		DirectoryToSync_stagedOrder: make(map[*DirectoryToSync]uint),
		DirectoryToSync_orderStaged: make(map[uint]*DirectoryToSync),
		DirectoryToSyncs_reference:  make(map[*DirectoryToSync]*DirectoryToSync),

		DirectoryToUpload_stagedOrder: make(map[*DirectoryToUpload]uint),
		DirectoryToUpload_orderStaged: make(map[uint]*DirectoryToUpload),
		DirectoryToUploads_reference:  make(map[*DirectoryToUpload]*DirectoryToUpload),

		FileToDownload_stagedOrder: make(map[*FileToDownload]uint),
		FileToDownload_orderStaged: make(map[uint]*FileToDownload),
		FileToDownloads_reference:  make(map[*FileToDownload]*FileToDownload),

		FileToUpload_stagedOrder: make(map[*FileToUpload]uint),
		FileToUpload_orderStaged: make(map[uint]*FileToUpload),
		FileToUploads_reference:  make(map[*FileToUpload]*FileToUpload),

		Message_stagedOrder: make(map[*Message]uint),
		Message_orderStaged: make(map[uint]*Message),
		Messages_reference:  make(map[*Message]*Message),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"DirectoryToSync": &DirectoryToSyncUnmarshaller{},

			"DirectoryToUpload": &DirectoryToUploadUnmarshaller{},

			"FileToDownload": &FileToDownloadUnmarshaller{},

			"FileToUpload": &FileToUploadUnmarshaller{},

			"Message": &MessageUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["DirectoryToSync"] = len(stage.DirectoryToSyncs)
	stage.Map_GongStructName_InstancesNb["DirectoryToUpload"] = len(stage.DirectoryToUploads)
	stage.Map_GongStructName_InstancesNb["FileToDownload"] = len(stage.FileToDownloads)
	stage.Map_GongStructName_InstancesNb["FileToUpload"] = len(stage.FileToUploads)
	stage.Map_GongStructName_InstancesNb["Message"] = len(stage.Messages)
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
// Stage puts directorytosync to the model stage
func (directorytosync *DirectoryToSync) Stage(stage *Stage) *DirectoryToSync {
	__gong__stage(stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder, stage.DirectoryToSync_orderStaged, &stage.DirectoryToSyncOrder, stage.DirectoryToSyncs_mapString, directorytosync, directorytosync.Name)
	return directorytosync
}

// StagePreserveOrder puts directorytosync to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DirectoryToSyncOrder
// - update stage.DirectoryToSyncOrder accordingly
func (directorytosync *DirectoryToSync) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder, stage.DirectoryToSync_orderStaged, &stage.DirectoryToSyncOrder, stage.DirectoryToSyncs_mapString, directorytosync, order, directorytosync.Name)
}

// Unstage removes directorytosync off the model stage
func (directorytosync *DirectoryToSync) Unstage(stage *Stage) *DirectoryToSync {
	__gong__unstage(stage.DirectoryToSyncs, stage.DirectoryToSyncs_mapString, directorytosync, directorytosync.Name)
	return directorytosync
}

// UnstageVoid removes directorytosync off the model stage
func (directorytosync *DirectoryToSync) UnstageVoid(stage *Stage) {
	directorytosync.Unstage(stage)
}

func (directorytosync *DirectoryToSync) StageVoid(stage *Stage) {
	directorytosync.Stage(stage)
}

// for satisfaction of GongStruct interface
func (directorytosync *DirectoryToSync) GetName() (res string) {
	if directorytosync == nil {
		return ""
	}
	return directorytosync.Name
}

// for satisfaction of GongStruct interface
func (directorytosync *DirectoryToSync) SetName(name string) {
	directorytosync.Name = name
}

// Stage puts directorytoupload to the model stage
func (directorytoupload *DirectoryToUpload) Stage(stage *Stage) *DirectoryToUpload {
	__gong__stage(stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder, stage.DirectoryToUpload_orderStaged, &stage.DirectoryToUploadOrder, stage.DirectoryToUploads_mapString, directorytoupload, directorytoupload.Name)
	return directorytoupload
}

// StagePreserveOrder puts directorytoupload to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DirectoryToUploadOrder
// - update stage.DirectoryToUploadOrder accordingly
func (directorytoupload *DirectoryToUpload) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder, stage.DirectoryToUpload_orderStaged, &stage.DirectoryToUploadOrder, stage.DirectoryToUploads_mapString, directorytoupload, order, directorytoupload.Name)
}

// Unstage removes directorytoupload off the model stage
func (directorytoupload *DirectoryToUpload) Unstage(stage *Stage) *DirectoryToUpload {
	__gong__unstage(stage.DirectoryToUploads, stage.DirectoryToUploads_mapString, directorytoupload, directorytoupload.Name)
	return directorytoupload
}

// UnstageVoid removes directorytoupload off the model stage
func (directorytoupload *DirectoryToUpload) UnstageVoid(stage *Stage) {
	directorytoupload.Unstage(stage)
}

func (directorytoupload *DirectoryToUpload) StageVoid(stage *Stage) {
	directorytoupload.Stage(stage)
}

// for satisfaction of GongStruct interface
func (directorytoupload *DirectoryToUpload) GetName() (res string) {
	if directorytoupload == nil {
		return ""
	}
	return directorytoupload.Name
}

// for satisfaction of GongStruct interface
func (directorytoupload *DirectoryToUpload) SetName(name string) {
	directorytoupload.Name = name
}

// Stage puts filetodownload to the model stage
func (filetodownload *FileToDownload) Stage(stage *Stage) *FileToDownload {
	__gong__stage(stage.FileToDownloads, stage.FileToDownload_stagedOrder, stage.FileToDownload_orderStaged, &stage.FileToDownloadOrder, stage.FileToDownloads_mapString, filetodownload, filetodownload.Name)
	return filetodownload
}

// StagePreserveOrder puts filetodownload to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FileToDownloadOrder
// - update stage.FileToDownloadOrder accordingly
func (filetodownload *FileToDownload) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.FileToDownloads, stage.FileToDownload_stagedOrder, stage.FileToDownload_orderStaged, &stage.FileToDownloadOrder, stage.FileToDownloads_mapString, filetodownload, order, filetodownload.Name)
}

// Unstage removes filetodownload off the model stage
func (filetodownload *FileToDownload) Unstage(stage *Stage) *FileToDownload {
	__gong__unstage(stage.FileToDownloads, stage.FileToDownloads_mapString, filetodownload, filetodownload.Name)
	return filetodownload
}

// UnstageVoid removes filetodownload off the model stage
func (filetodownload *FileToDownload) UnstageVoid(stage *Stage) {
	filetodownload.Unstage(stage)
}

func (filetodownload *FileToDownload) StageVoid(stage *Stage) {
	filetodownload.Stage(stage)
}

// for satisfaction of GongStruct interface
func (filetodownload *FileToDownload) GetName() (res string) {
	if filetodownload == nil {
		return ""
	}
	return filetodownload.Name
}

// for satisfaction of GongStruct interface
func (filetodownload *FileToDownload) SetName(name string) {
	filetodownload.Name = name
}

// Stage puts filetoupload to the model stage
func (filetoupload *FileToUpload) Stage(stage *Stage) *FileToUpload {
	__gong__stage(stage.FileToUploads, stage.FileToUpload_stagedOrder, stage.FileToUpload_orderStaged, &stage.FileToUploadOrder, stage.FileToUploads_mapString, filetoupload, filetoupload.Name)
	return filetoupload
}

// StagePreserveOrder puts filetoupload to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FileToUploadOrder
// - update stage.FileToUploadOrder accordingly
func (filetoupload *FileToUpload) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.FileToUploads, stage.FileToUpload_stagedOrder, stage.FileToUpload_orderStaged, &stage.FileToUploadOrder, stage.FileToUploads_mapString, filetoupload, order, filetoupload.Name)
}

// Unstage removes filetoupload off the model stage
func (filetoupload *FileToUpload) Unstage(stage *Stage) *FileToUpload {
	__gong__unstage(stage.FileToUploads, stage.FileToUploads_mapString, filetoupload, filetoupload.Name)
	return filetoupload
}

// UnstageVoid removes filetoupload off the model stage
func (filetoupload *FileToUpload) UnstageVoid(stage *Stage) {
	filetoupload.Unstage(stage)
}

func (filetoupload *FileToUpload) StageVoid(stage *Stage) {
	filetoupload.Stage(stage)
}

// for satisfaction of GongStruct interface
func (filetoupload *FileToUpload) GetName() (res string) {
	if filetoupload == nil {
		return ""
	}
	return filetoupload.Name
}

// for satisfaction of GongStruct interface
func (filetoupload *FileToUpload) SetName(name string) {
	filetoupload.Name = name
}

// Stage puts message to the model stage
func (message *Message) Stage(stage *Stage) *Message {
	__gong__stage(stage.Messages, stage.Message_stagedOrder, stage.Message_orderStaged, &stage.MessageOrder, stage.Messages_mapString, message, message.Name)
	return message
}

// StagePreserveOrder puts message to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.MessageOrder
// - update stage.MessageOrder accordingly
func (message *Message) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Messages, stage.Message_stagedOrder, stage.Message_orderStaged, &stage.MessageOrder, stage.Messages_mapString, message, order, message.Name)
}

// Unstage removes message off the model stage
func (message *Message) Unstage(stage *Stage) *Message {
	__gong__unstage(stage.Messages, stage.Messages_mapString, message, message.Name)
	return message
}

// UnstageVoid removes message off the model stage
func (message *Message) UnstageVoid(stage *Stage) {
	message.Unstage(stage)
}

func (message *Message) StageVoid(stage *Stage) {
	message.Stage(stage)
}

// for satisfaction of GongStruct interface
func (message *Message) GetName() (res string) {
	if message == nil {
		return ""
	}
	return message.Name
}

// for satisfaction of GongStruct interface
func (message *Message) SetName(name string) {
	message.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.DirectoryToSyncs, &stage.DirectoryToSyncs_mapString, &stage.DirectoryToSync_stagedOrder, &stage.DirectoryToSyncOrder)

	__gong__resetStageType(&stage.DirectoryToUploads, &stage.DirectoryToUploads_mapString, &stage.DirectoryToUpload_stagedOrder, &stage.DirectoryToUploadOrder)

	__gong__resetStageType(&stage.FileToDownloads, &stage.FileToDownloads_mapString, &stage.FileToDownload_stagedOrder, &stage.FileToDownloadOrder)

	__gong__resetStageType(&stage.FileToUploads, &stage.FileToUploads_mapString, &stage.FileToUpload_stagedOrder, &stage.FileToUploadOrder)

	__gong__resetStageType(&stage.Messages, &stage.Messages_mapString, &stage.Message_stagedOrder, &stage.MessageOrder)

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
	case *DirectoryToSync:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DirectoryToUpload:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *FileToDownload:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *FileToUpload:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Message:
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
func (DirectoryToSync) GongGetAssociationName() any {
	return &DirectoryToSync{
	}
}

func (DirectoryToUpload) GongGetAssociationName() any {
	return &DirectoryToUpload{
	}
}

func (FileToDownload) GongGetAssociationName() any {
	return &FileToDownload{
	}
}

func (FileToUpload) GongGetAssociationName() any {
	return &FileToUpload{
	}
}

func (Message) GongGetAssociationName() any {
	return &Message{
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
	// reverse maps of direct associations of DirectoryToSync
	case DirectoryToSync:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DirectoryToUpload
	case DirectoryToUpload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileToDownload
	case FileToDownload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileToUpload
	case FileToUpload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Message
	case Message:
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
	// reverse maps of direct associations of DirectoryToSync
	case DirectoryToSync:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DirectoryToUpload
	case DirectoryToUpload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileToDownload
	case FileToDownload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FileToUpload
	case FileToUpload:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Message
	case Message:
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
func (*DirectoryToSync) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*DirectoryToUpload) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*FileToDownload) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*FileToUpload) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Message) GongGetReverseFields() []GongReverseField {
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
func (directorytosync *DirectoryToSync) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "SyncToken",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "EncodedFiles",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "DeletedFiles",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (directorytoupload *DirectoryToUpload) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "EncodedFiles",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (filetodownload *FileToDownload) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64EncodedContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (filetoupload *FileToUpload) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64EncodedContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (message *Message) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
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
func (directorytosync *DirectoryToSync) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = directorytosync.Name
	case "SyncToken":
		res.valueString = directorytosync.SyncToken
	case "EncodedFiles":
		res.valueString = directorytosync.EncodedFiles
	case "DeletedFiles":
		res.valueString = directorytosync.DeletedFiles
	}
	return
}

func (directorytoupload *DirectoryToUpload) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = directorytoupload.Name
	case "EncodedFiles":
		res.valueString = directorytoupload.EncodedFiles
	}
	return
}

func (filetodownload *FileToDownload) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = filetodownload.Name
	case "Base64EncodedContent":
		res.valueString = filetodownload.Base64EncodedContent
	}
	return
}

func (filetoupload *FileToUpload) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = filetoupload.Name
	case "Base64EncodedContent":
		res.valueString = filetoupload.Base64EncodedContent
	}
	return
}

func (message *Message) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = message.Name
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
func (directorytosync *DirectoryToSync) GongGetGongstructName() string {
	return "DirectoryToSync"
}

func (directorytoupload *DirectoryToUpload) GongGetGongstructName() string {
	return "DirectoryToUpload"
}

func (filetodownload *FileToDownload) GongGetGongstructName() string {
	return "FileToDownload"
}

func (filetoupload *FileToUpload) GongGetGongstructName() string {
	return "FileToUpload"
}

func (message *Message) GongGetGongstructName() string {
	return "Message"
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
	__gong__rebuildMapString(stage.DirectoryToSyncs, &stage.DirectoryToSyncs_mapString)

	__gong__rebuildMapString(stage.DirectoryToUploads, &stage.DirectoryToUploads_mapString)

	__gong__rebuildMapString(stage.FileToDownloads, &stage.FileToDownloads_mapString)

	__gong__rebuildMapString(stage.FileToUploads, &stage.FileToUploads_mapString)

	__gong__rebuildMapString(stage.Messages, &stage.Messages_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

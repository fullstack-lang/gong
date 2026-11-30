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
	Buttons                map[*Button]struct{}
	Buttons_instance       map[*Button]*Button
	Buttons_mapString      map[string]*Button
	ButtonOrder            uint
	Button_stagedOrder     map[*Button]uint
	Button_orderStaged     map[uint]*Button
	Buttons_reference      map[*Button]*Button
	Buttons_referenceOrder map[*Button]uint

	// insertion point for slice of pointers maps
	OnAfterButtonCreateCallback GongOnAfterCreateInterface[Button]
	OnAfterButtonUpdateCallback GongOnAfterUpdateInterface[Button]
	OnAfterButtonDeleteCallback GongOnAfterDeleteInterface[Button]

	ButtonToggles                map[*ButtonToggle]struct{}
	ButtonToggles_instance       map[*ButtonToggle]*ButtonToggle
	ButtonToggles_mapString      map[string]*ButtonToggle
	ButtonToggleOrder            uint
	ButtonToggle_stagedOrder     map[*ButtonToggle]uint
	ButtonToggle_orderStaged     map[uint]*ButtonToggle
	ButtonToggles_reference      map[*ButtonToggle]*ButtonToggle
	ButtonToggles_referenceOrder map[*ButtonToggle]uint

	// insertion point for slice of pointers maps
	OnAfterButtonToggleCreateCallback GongOnAfterCreateInterface[ButtonToggle]
	OnAfterButtonToggleUpdateCallback GongOnAfterUpdateInterface[ButtonToggle]
	OnAfterButtonToggleDeleteCallback GongOnAfterDeleteInterface[ButtonToggle]

	Groups                map[*Group]struct{}
	Groups_instance       map[*Group]*Group
	Groups_mapString      map[string]*Group
	GroupOrder            uint
	Group_stagedOrder     map[*Group]uint
	Group_orderStaged     map[uint]*Group
	Groups_reference      map[*Group]*Group
	Groups_referenceOrder map[*Group]uint

	// insertion point for slice of pointers maps
	Group_Buttons_reverseMap map[*Button]*Group

	OnAfterGroupCreateCallback GongOnAfterCreateInterface[Group]
	OnAfterGroupUpdateCallback GongOnAfterUpdateInterface[Group]
	OnAfterGroupDeleteCallback GongOnAfterDeleteInterface[Group]

	GroupToogles                map[*GroupToogle]struct{}
	GroupToogles_instance       map[*GroupToogle]*GroupToogle
	GroupToogles_mapString      map[string]*GroupToogle
	GroupToogleOrder            uint
	GroupToogle_stagedOrder     map[*GroupToogle]uint
	GroupToogle_orderStaged     map[uint]*GroupToogle
	GroupToogles_reference      map[*GroupToogle]*GroupToogle
	GroupToogles_referenceOrder map[*GroupToogle]uint

	// insertion point for slice of pointers maps
	GroupToogle_ButtonToggles_reverseMap map[*ButtonToggle]*GroupToogle

	OnAfterGroupToogleCreateCallback GongOnAfterCreateInterface[GroupToogle]
	OnAfterGroupToogleUpdateCallback GongOnAfterUpdateInterface[GroupToogle]
	OnAfterGroupToogleDeleteCallback GongOnAfterDeleteInterface[GroupToogle]

	Layouts                map[*Layout]struct{}
	Layouts_instance       map[*Layout]*Layout
	Layouts_mapString      map[string]*Layout
	LayoutOrder            uint
	Layout_stagedOrder     map[*Layout]uint
	Layout_orderStaged     map[uint]*Layout
	Layouts_reference      map[*Layout]*Layout
	Layouts_referenceOrder map[*Layout]uint

	// insertion point for slice of pointers maps
	Layout_Groups_reverseMap map[*Group]*Layout

	Layout_GroupToogles_reverseMap map[*GroupToogle]*Layout

	OnAfterLayoutCreateCallback GongOnAfterCreateInterface[Layout]
	OnAfterLayoutUpdateCallback GongOnAfterUpdateInterface[Layout]
	OnAfterLayoutDeleteCallback GongOnAfterDeleteInterface[Layout]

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
	__gong__clearReferences(&stage.Buttons_reference, &stage.Buttons_instance, &stage.Buttons_referenceOrder)

	__gong__clearReferences(&stage.ButtonToggles_reference, &stage.ButtonToggles_instance, &stage.ButtonToggles_referenceOrder)

	__gong__clearReferences(&stage.Groups_reference, &stage.Groups_instance, &stage.Groups_referenceOrder)

	__gong__clearReferences(&stage.GroupToogles_reference, &stage.GroupToogles_instance, &stage.GroupToogles_referenceOrder)

	__gong__clearReferences(&stage.Layouts_reference, &stage.Layouts_instance, &stage.Layouts_referenceOrder)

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
	__gong__clearReferences(&stage.Buttons_reference, &stage.Buttons_instance, &stage.Buttons_referenceOrder)

	__gong__clearReferences(&stage.ButtonToggles_reference, &stage.ButtonToggles_instance, &stage.ButtonToggles_referenceOrder)

	__gong__clearReferences(&stage.Groups_reference, &stage.Groups_instance, &stage.Groups_referenceOrder)

	__gong__clearReferences(&stage.GroupToogles_reference, &stage.GroupToogles_instance, &stage.GroupToogles_referenceOrder)

	__gong__clearReferences(&stage.Layouts_reference, &stage.Layouts_instance, &stage.Layouts_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.Buttons, stage.Button_stagedOrder, stage.Button_orderStaged, &stage.ButtonOrder, "button", "Button", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ButtonToggles, stage.ButtonToggle_stagedOrder, stage.ButtonToggle_orderStaged, &stage.ButtonToggleOrder, "button", "ButtonToggle", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Groups, stage.Group_stagedOrder, stage.Group_orderStaged, &stage.GroupOrder, "button", "Group", keepExportIdents)

	__gong__compactStructOrders(stage, stage.GroupToogles, stage.GroupToogle_stagedOrder, stage.GroupToogle_orderStaged, &stage.GroupToogleOrder, "button", "GroupToogle", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Layouts, stage.Layout_stagedOrder, stage.Layout_orderStaged, &stage.LayoutOrder, "button", "Layout", keepExportIdents)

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
	stage.ButtonOrder = __gong__recomputeOrder(stage, stage.Button_stagedOrder)

	stage.ButtonToggleOrder = __gong__recomputeOrder(stage, stage.ButtonToggle_stagedOrder)

	stage.GroupOrder = __gong__recomputeOrder(stage, stage.Group_stagedOrder)

	stage.GroupToogleOrder = __gong__recomputeOrder(stage, stage.GroupToogle_stagedOrder)

	stage.LayoutOrder = __gong__recomputeOrder(stage, stage.Layout_stagedOrder)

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
func (*Button) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Buttons, stage.Button_stagedOrder)
}

func (*Button) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Button_orderStaged[order]
}

func (*Button) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Buttons_mapString
}

func (*Button) GongGetInstancesSet(stage *Stage) any {
	return &stage.Buttons
}

func (*Button) GongNewInstance() any {
	return new(Button)
}

func (*ButtonToggle) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ButtonToggles, stage.ButtonToggle_stagedOrder)
}

func (*ButtonToggle) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ButtonToggle_orderStaged[order]
}

func (*ButtonToggle) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ButtonToggles_mapString
}

func (*ButtonToggle) GongGetInstancesSet(stage *Stage) any {
	return &stage.ButtonToggles
}

func (*ButtonToggle) GongNewInstance() any {
	return new(ButtonToggle)
}

func (*Group) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Groups, stage.Group_stagedOrder)
}

func (*Group) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Group_orderStaged[order]
}

func (*Group) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Groups_mapString
}

func (*Group) GongGetInstancesSet(stage *Stage) any {
	return &stage.Groups
}

func (*Group) GongNewInstance() any {
	return new(Group)
}

func (*GroupToogle) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.GroupToogles, stage.GroupToogle_stagedOrder)
}

func (*GroupToogle) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.GroupToogle_orderStaged[order]
}

func (*GroupToogle) GongGetInstancesMapByName(stage *Stage) any {
	return stage.GroupToogles_mapString
}

func (*GroupToogle) GongGetInstancesSet(stage *Stage) any {
	return &stage.GroupToogles
}

func (*GroupToogle) GongNewInstance() any {
	return new(GroupToogle)
}

func (*Layout) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Layouts, stage.Layout_stagedOrder)
}

func (*Layout) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Layout_orderStaged[order]
}

func (*Layout) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Layouts_mapString
}

func (*Layout) GongGetInstancesSet(stage *Stage) any {
	return &stage.Layouts
}

func (*Layout) GongNewInstance() any {
	return new(Layout)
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
	return "github.com/fullstack-lang/gong/lib/button/go/models"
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
		Buttons:           make(map[*Button]struct{}),
		Buttons_mapString: make(map[string]*Button),

		ButtonToggles:           make(map[*ButtonToggle]struct{}),
		ButtonToggles_mapString: make(map[string]*ButtonToggle),

		Groups:           make(map[*Group]struct{}),
		Groups_mapString: make(map[string]*Group),

		GroupToogles:           make(map[*GroupToogle]struct{}),
		GroupToogles_mapString: make(map[string]*GroupToogle),

		Layouts:           make(map[*Layout]struct{}),
		Layouts_mapString: make(map[string]*Layout),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		Button_stagedOrder: make(map[*Button]uint),
		Button_orderStaged: make(map[uint]*Button),
		Buttons_reference:  make(map[*Button]*Button),

		ButtonToggle_stagedOrder: make(map[*ButtonToggle]uint),
		ButtonToggle_orderStaged: make(map[uint]*ButtonToggle),
		ButtonToggles_reference:  make(map[*ButtonToggle]*ButtonToggle),

		Group_stagedOrder: make(map[*Group]uint),
		Group_orderStaged: make(map[uint]*Group),
		Groups_reference:  make(map[*Group]*Group),

		GroupToogle_stagedOrder: make(map[*GroupToogle]uint),
		GroupToogle_orderStaged: make(map[uint]*GroupToogle),
		GroupToogles_reference:  make(map[*GroupToogle]*GroupToogle),

		Layout_stagedOrder: make(map[*Layout]uint),
		Layout_orderStaged: make(map[uint]*Layout),
		Layouts_reference:  make(map[*Layout]*Layout),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"Button": &ButtonUnmarshaller{},

			"ButtonToggle": &ButtonToggleUnmarshaller{},

			"Group": &GroupUnmarshaller{},

			"GroupToogle": &GroupToogleUnmarshaller{},

			"Layout": &LayoutUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["Button"] = len(stage.Buttons)
	stage.Map_GongStructName_InstancesNb["ButtonToggle"] = len(stage.ButtonToggles)
	stage.Map_GongStructName_InstancesNb["Group"] = len(stage.Groups)
	stage.Map_GongStructName_InstancesNb["GroupToogle"] = len(stage.GroupToogles)
	stage.Map_GongStructName_InstancesNb["Layout"] = len(stage.Layouts)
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
// Stage puts button to the model stage
func (button *Button) Stage(stage *Stage) *Button {
	__gong__stage(stage.Buttons, stage.Button_stagedOrder, stage.Button_orderStaged, &stage.ButtonOrder, stage.Buttons_mapString, button, button.Name)
	return button
}

// StagePreserveOrder puts button to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ButtonOrder
// - update stage.ButtonOrder accordingly
func (button *Button) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Buttons, stage.Button_stagedOrder, stage.Button_orderStaged, &stage.ButtonOrder, stage.Buttons_mapString, button, order, button.Name)
}

// Unstage removes button off the model stage
func (button *Button) Unstage(stage *Stage) *Button {
	__gong__unstage(stage.Buttons, stage.Buttons_mapString, button, button.Name)
	return button
}

// UnstageVoid removes button off the model stage
func (button *Button) UnstageVoid(stage *Stage) {
	button.Unstage(stage)
}

func (button *Button) StageVoid(stage *Stage) {
	button.Stage(stage)
}

// for satisfaction of GongStruct interface
func (button *Button) GetName() (res string) {
	if button == nil {
		return ""
	}
	return button.Name
}

// for satisfaction of GongStruct interface
func (button *Button) SetName(name string) {
	button.Name = name
}

// Stage puts buttontoggle to the model stage
func (buttontoggle *ButtonToggle) Stage(stage *Stage) *ButtonToggle {
	__gong__stage(stage.ButtonToggles, stage.ButtonToggle_stagedOrder, stage.ButtonToggle_orderStaged, &stage.ButtonToggleOrder, stage.ButtonToggles_mapString, buttontoggle, buttontoggle.Name)
	return buttontoggle
}

// StagePreserveOrder puts buttontoggle to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ButtonToggleOrder
// - update stage.ButtonToggleOrder accordingly
func (buttontoggle *ButtonToggle) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ButtonToggles, stage.ButtonToggle_stagedOrder, stage.ButtonToggle_orderStaged, &stage.ButtonToggleOrder, stage.ButtonToggles_mapString, buttontoggle, order, buttontoggle.Name)
}

// Unstage removes buttontoggle off the model stage
func (buttontoggle *ButtonToggle) Unstage(stage *Stage) *ButtonToggle {
	__gong__unstage(stage.ButtonToggles, stage.ButtonToggles_mapString, buttontoggle, buttontoggle.Name)
	return buttontoggle
}

// UnstageVoid removes buttontoggle off the model stage
func (buttontoggle *ButtonToggle) UnstageVoid(stage *Stage) {
	buttontoggle.Unstage(stage)
}

func (buttontoggle *ButtonToggle) StageVoid(stage *Stage) {
	buttontoggle.Stage(stage)
}

// for satisfaction of GongStruct interface
func (buttontoggle *ButtonToggle) GetName() (res string) {
	if buttontoggle == nil {
		return ""
	}
	return buttontoggle.Name
}

// for satisfaction of GongStruct interface
func (buttontoggle *ButtonToggle) SetName(name string) {
	buttontoggle.Name = name
}

// Stage puts group to the model stage
func (group *Group) Stage(stage *Stage) *Group {
	__gong__stage(stage.Groups, stage.Group_stagedOrder, stage.Group_orderStaged, &stage.GroupOrder, stage.Groups_mapString, group, group.Name)
	return group
}

// StagePreserveOrder puts group to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GroupOrder
// - update stage.GroupOrder accordingly
func (group *Group) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Groups, stage.Group_stagedOrder, stage.Group_orderStaged, &stage.GroupOrder, stage.Groups_mapString, group, order, group.Name)
}

// Unstage removes group off the model stage
func (group *Group) Unstage(stage *Stage) *Group {
	__gong__unstage(stage.Groups, stage.Groups_mapString, group, group.Name)
	return group
}

// UnstageVoid removes group off the model stage
func (group *Group) UnstageVoid(stage *Stage) {
	group.Unstage(stage)
}

func (group *Group) StageVoid(stage *Stage) {
	group.Stage(stage)
}

// for satisfaction of GongStruct interface
func (group *Group) GetName() (res string) {
	if group == nil {
		return ""
	}
	return group.Name
}

// for satisfaction of GongStruct interface
func (group *Group) SetName(name string) {
	group.Name = name
}

// Stage puts grouptoogle to the model stage
func (grouptoogle *GroupToogle) Stage(stage *Stage) *GroupToogle {
	__gong__stage(stage.GroupToogles, stage.GroupToogle_stagedOrder, stage.GroupToogle_orderStaged, &stage.GroupToogleOrder, stage.GroupToogles_mapString, grouptoogle, grouptoogle.Name)
	return grouptoogle
}

// StagePreserveOrder puts grouptoogle to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.GroupToogleOrder
// - update stage.GroupToogleOrder accordingly
func (grouptoogle *GroupToogle) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.GroupToogles, stage.GroupToogle_stagedOrder, stage.GroupToogle_orderStaged, &stage.GroupToogleOrder, stage.GroupToogles_mapString, grouptoogle, order, grouptoogle.Name)
}

// Unstage removes grouptoogle off the model stage
func (grouptoogle *GroupToogle) Unstage(stage *Stage) *GroupToogle {
	__gong__unstage(stage.GroupToogles, stage.GroupToogles_mapString, grouptoogle, grouptoogle.Name)
	return grouptoogle
}

// UnstageVoid removes grouptoogle off the model stage
func (grouptoogle *GroupToogle) UnstageVoid(stage *Stage) {
	grouptoogle.Unstage(stage)
}

func (grouptoogle *GroupToogle) StageVoid(stage *Stage) {
	grouptoogle.Stage(stage)
}

// for satisfaction of GongStruct interface
func (grouptoogle *GroupToogle) GetName() (res string) {
	if grouptoogle == nil {
		return ""
	}
	return grouptoogle.Name
}

// for satisfaction of GongStruct interface
func (grouptoogle *GroupToogle) SetName(name string) {
	grouptoogle.Name = name
}

// Stage puts layout to the model stage
func (layout *Layout) Stage(stage *Stage) *Layout {
	__gong__stage(stage.Layouts, stage.Layout_stagedOrder, stage.Layout_orderStaged, &stage.LayoutOrder, stage.Layouts_mapString, layout, layout.Name)
	return layout
}

// StagePreserveOrder puts layout to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LayoutOrder
// - update stage.LayoutOrder accordingly
func (layout *Layout) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Layouts, stage.Layout_stagedOrder, stage.Layout_orderStaged, &stage.LayoutOrder, stage.Layouts_mapString, layout, order, layout.Name)
}

// Unstage removes layout off the model stage
func (layout *Layout) Unstage(stage *Stage) *Layout {
	__gong__unstage(stage.Layouts, stage.Layouts_mapString, layout, layout.Name)
	return layout
}

// UnstageVoid removes layout off the model stage
func (layout *Layout) UnstageVoid(stage *Stage) {
	layout.Unstage(stage)
}

func (layout *Layout) StageVoid(stage *Stage) {
	layout.Stage(stage)
}

// for satisfaction of GongStruct interface
func (layout *Layout) GetName() (res string) {
	if layout == nil {
		return ""
	}
	return layout.Name
}

// for satisfaction of GongStruct interface
func (layout *Layout) SetName(name string) {
	layout.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.Buttons, &stage.Buttons_mapString, &stage.Button_stagedOrder, &stage.ButtonOrder)

	__gong__resetStageType(&stage.ButtonToggles, &stage.ButtonToggles_mapString, &stage.ButtonToggle_stagedOrder, &stage.ButtonToggleOrder)

	__gong__resetStageType(&stage.Groups, &stage.Groups_mapString, &stage.Group_stagedOrder, &stage.GroupOrder)

	__gong__resetStageType(&stage.GroupToogles, &stage.GroupToogles_mapString, &stage.GroupToogle_stagedOrder, &stage.GroupToogleOrder)

	__gong__resetStageType(&stage.Layouts, &stage.Layouts_mapString, &stage.Layout_stagedOrder, &stage.LayoutOrder)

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
	case *Button:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ButtonToggle:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Group:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *GroupToogle:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Layout:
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
func (Button) GongGetAssociationName() any {
	return &Button{
	}
}

func (ButtonToggle) GongGetAssociationName() any {
	return &ButtonToggle{
	}
}

func (Group) GongGetAssociationName() any {
	return &Group{
			Buttons: []*Button{{Name: "Buttons"}},
	}
}

func (GroupToogle) GongGetAssociationName() any {
	return &GroupToogle{
			ButtonToggles: []*ButtonToggle{{Name: "ButtonToggles"}},
	}
}

func (Layout) GongGetAssociationName() any {
	return &Layout{
			Groups: []*Group{{Name: "Groups"}},
			GroupToogles: []*GroupToogle{{Name: "GroupToogles"}},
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
	// reverse maps of direct associations of Button
	case Button:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ButtonToggle
	case ButtonToggle:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Group
	case Group:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of GroupToogle
	case GroupToogle:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Layout
	case Layout:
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
	// reverse maps of direct associations of Button
	case Button:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ButtonToggle
	case ButtonToggle:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Group
	case Group:
		switch fieldname {
		// insertion point for per direct association field
		case "Buttons":
			res := make(map[*Button][]*Group)
			for group := range stage.Groups {
				for _, button_ := range group.Buttons {
					res[button_] = append(res[button_], group)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of GroupToogle
	case GroupToogle:
		switch fieldname {
		// insertion point for per direct association field
		case "ButtonToggles":
			res := make(map[*ButtonToggle][]*GroupToogle)
			for grouptoogle := range stage.GroupToogles {
				for _, buttontoggle_ := range grouptoogle.ButtonToggles {
					res[buttontoggle_] = append(res[buttontoggle_], grouptoogle)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Layout
	case Layout:
		switch fieldname {
		// insertion point for per direct association field
		case "Groups":
			res := make(map[*Group][]*Layout)
			for layout := range stage.Layouts {
				for _, group_ := range layout.Groups {
					res[group_] = append(res[group_], layout)
				}
			}
			return any(res).(map[*End][]*Start)
		case "GroupToogles":
			res := make(map[*GroupToogle][]*Layout)
			for layout := range stage.Layouts {
				for _, grouptoogle_ := range layout.GroupToogles {
					res[grouptoogle_] = append(res[grouptoogle_], layout)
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
func (*Button) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Group",
			Fieldname: "Buttons",
		},
	}
}

func (*ButtonToggle) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "GroupToogle",
			Fieldname: "ButtonToggles",
		},
	}
}

func (*Group) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Layout",
			Fieldname: "Groups",
		},
	}
}

func (*GroupToogle) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Layout",
			Fieldname: "GroupToogles",
		},
	}
}

func (*Layout) GongGetReverseFields() []GongReverseField {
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
func (button *Button) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Label",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Icon",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsDisabled",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Color",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MatButtonPaletteType",
		},
		{
			Name:                 "MatButtonType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MatButtonType",
		},
		{
			Name:                 "MatButtonAppearance",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MatButtonAppearance",
		},
		{
			Name:               "HasToolTip",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ToolTipText",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ToolTipPosition",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ToolTipPositionEnum",
		},
	}
	return
}

func (buttontoggle *ButtonToggle) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Label",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Icon",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsDisabled",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsChecked",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (group *Group) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Percentage",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "Buttons",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Button",
		},
		{
			Name:               "NbColumns",
			GongFieldValueType: GongFieldValueTypeInt,
		},
	}
	return
}

func (grouptoogle *GroupToogle) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Percentage",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "ButtonToggles",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ButtonToggle",
		},
		{
			Name:               "IsSingleSelector",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (layout *Layout) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Groups",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Group",
		},
		{
			Name:                 "GroupToogles",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "GroupToogle",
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
func (button *Button) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = button.Name
	case "Label":
		res.valueString = button.Label
	case "Icon":
		res.valueString = button.Icon
	case "IsDisabled":
		res.valueString = fmt.Sprintf("%t", button.IsDisabled)
		res.valueBool = button.IsDisabled
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		enum := button.Color
		res.valueString = enum.ToCodeString()
	case "MatButtonType":
		enum := button.MatButtonType
		res.valueString = enum.ToCodeString()
	case "MatButtonAppearance":
		enum := button.MatButtonAppearance
		res.valueString = enum.ToCodeString()
	case "HasToolTip":
		res.valueString = fmt.Sprintf("%t", button.HasToolTip)
		res.valueBool = button.HasToolTip
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ToolTipText":
		res.valueString = button.ToolTipText
	case "ToolTipPosition":
		enum := button.ToolTipPosition
		res.valueString = enum.ToCodeString()
	}
	return
}

func (buttontoggle *ButtonToggle) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = buttontoggle.Name
	case "Label":
		res.valueString = buttontoggle.Label
	case "Icon":
		res.valueString = buttontoggle.Icon
	case "IsDisabled":
		res.valueString = fmt.Sprintf("%t", buttontoggle.IsDisabled)
		res.valueBool = buttontoggle.IsDisabled
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", buttontoggle.IsChecked)
		res.valueBool = buttontoggle.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (group *Group) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = group.Name
	case "Percentage":
		res.valueString = fmt.Sprintf("%f", group.Percentage)
		res.valueFloat = group.Percentage
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Buttons":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range group.Buttons {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NbColumns":
		res.valueString = fmt.Sprintf("%d", group.NbColumns)
		res.valueInt = group.NbColumns
		res.GongFieldValueType = GongFieldValueTypeInt
	}
	return
}

func (grouptoogle *GroupToogle) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = grouptoogle.Name
	case "Percentage":
		res.valueString = fmt.Sprintf("%f", grouptoogle.Percentage)
		res.valueFloat = grouptoogle.Percentage
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "ButtonToggles":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range grouptoogle.ButtonToggles {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSingleSelector":
		res.valueString = fmt.Sprintf("%t", grouptoogle.IsSingleSelector)
		res.valueBool = grouptoogle.IsSingleSelector
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (layout *Layout) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = layout.Name
	case "Groups":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range layout.Groups {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "GroupToogles":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range layout.GroupToogles {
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
func (button *Button) GongGetGongstructName() string {
	return "Button"
}

func (buttontoggle *ButtonToggle) GongGetGongstructName() string {
	return "ButtonToggle"
}

func (group *Group) GongGetGongstructName() string {
	return "Group"
}

func (grouptoogle *GroupToogle) GongGetGongstructName() string {
	return "GroupToogle"
}

func (layout *Layout) GongGetGongstructName() string {
	return "Layout"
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
	__gong__rebuildMapString(stage.Buttons, &stage.Buttons_mapString)

	__gong__rebuildMapString(stage.ButtonToggles, &stage.ButtonToggles_mapString)

	__gong__rebuildMapString(stage.Groups, &stage.Groups_mapString)

	__gong__rebuildMapString(stage.GroupToogles, &stage.GroupToogles_mapString)

	__gong__rebuildMapString(stage.Layouts, &stage.Layouts_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

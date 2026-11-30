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
	Chapters                map[*Chapter]struct{}
	Chapters_instance       map[*Chapter]*Chapter
	Chapters_mapString      map[string]*Chapter
	ChapterOrder            uint
	Chapter_stagedOrder     map[*Chapter]uint
	Chapter_orderStaged     map[uint]*Chapter
	Chapters_reference      map[*Chapter]*Chapter
	Chapters_referenceOrder map[*Chapter]uint

	// insertion point for slice of pointers maps
	Chapter_Sections_reverseMap map[*Section]*Chapter

	Chapter_Pages_reverseMap map[*Page]*Chapter

	Chapter_SubChapters_reverseMap map[*Chapter]*Chapter

	OnAfterChapterCreateCallback GongOnAfterCreateInterface[Chapter]
	OnAfterChapterUpdateCallback GongOnAfterUpdateInterface[Chapter]
	OnAfterChapterDeleteCallback GongOnAfterDeleteInterface[Chapter]

	Contents                map[*Content]struct{}
	Contents_instance       map[*Content]*Content
	Contents_mapString      map[string]*Content
	ContentOrder            uint
	Content_stagedOrder     map[*Content]uint
	Content_orderStaged     map[uint]*Content
	Contents_reference      map[*Content]*Content
	Contents_referenceOrder map[*Content]uint

	// insertion point for slice of pointers maps
	Content_Chapters_reverseMap map[*Chapter]*Content

	OnAfterContentCreateCallback GongOnAfterCreateInterface[Content]
	OnAfterContentUpdateCallback GongOnAfterUpdateInterface[Content]
	OnAfterContentDeleteCallback GongOnAfterDeleteInterface[Content]

	DownloadableFiles                map[*DownloadableFile]struct{}
	DownloadableFiles_instance       map[*DownloadableFile]*DownloadableFile
	DownloadableFiles_mapString      map[string]*DownloadableFile
	DownloadableFileOrder            uint
	DownloadableFile_stagedOrder     map[*DownloadableFile]uint
	DownloadableFile_orderStaged     map[uint]*DownloadableFile
	DownloadableFiles_reference      map[*DownloadableFile]*DownloadableFile
	DownloadableFiles_referenceOrder map[*DownloadableFile]uint

	// insertion point for slice of pointers maps
	OnAfterDownloadableFileCreateCallback GongOnAfterCreateInterface[DownloadableFile]
	OnAfterDownloadableFileUpdateCallback GongOnAfterUpdateInterface[DownloadableFile]
	OnAfterDownloadableFileDeleteCallback GongOnAfterDeleteInterface[DownloadableFile]

	JpgImages                map[*JpgImage]struct{}
	JpgImages_instance       map[*JpgImage]*JpgImage
	JpgImages_mapString      map[string]*JpgImage
	JpgImageOrder            uint
	JpgImage_stagedOrder     map[*JpgImage]uint
	JpgImage_orderStaged     map[uint]*JpgImage
	JpgImages_reference      map[*JpgImage]*JpgImage
	JpgImages_referenceOrder map[*JpgImage]uint

	// insertion point for slice of pointers maps
	OnAfterJpgImageCreateCallback GongOnAfterCreateInterface[JpgImage]
	OnAfterJpgImageUpdateCallback GongOnAfterUpdateInterface[JpgImage]
	OnAfterJpgImageDeleteCallback GongOnAfterDeleteInterface[JpgImage]

	Pages                map[*Page]struct{}
	Pages_instance       map[*Page]*Page
	Pages_mapString      map[string]*Page
	PageOrder            uint
	Page_stagedOrder     map[*Page]uint
	Page_orderStaged     map[uint]*Page
	Pages_reference      map[*Page]*Page
	Pages_referenceOrder map[*Page]uint

	// insertion point for slice of pointers maps
	Page_Sections_reverseMap map[*Section]*Page

	OnAfterPageCreateCallback GongOnAfterCreateInterface[Page]
	OnAfterPageUpdateCallback GongOnAfterUpdateInterface[Page]
	OnAfterPageDeleteCallback GongOnAfterDeleteInterface[Page]

	PngImages                map[*PngImage]struct{}
	PngImages_instance       map[*PngImage]*PngImage
	PngImages_mapString      map[string]*PngImage
	PngImageOrder            uint
	PngImage_stagedOrder     map[*PngImage]uint
	PngImage_orderStaged     map[uint]*PngImage
	PngImages_reference      map[*PngImage]*PngImage
	PngImages_referenceOrder map[*PngImage]uint

	// insertion point for slice of pointers maps
	OnAfterPngImageCreateCallback GongOnAfterCreateInterface[PngImage]
	OnAfterPngImageUpdateCallback GongOnAfterUpdateInterface[PngImage]
	OnAfterPngImageDeleteCallback GongOnAfterDeleteInterface[PngImage]

	Sections                map[*Section]struct{}
	Sections_instance       map[*Section]*Section
	Sections_mapString      map[string]*Section
	SectionOrder            uint
	Section_stagedOrder     map[*Section]uint
	Section_orderStaged     map[uint]*Section
	Sections_reference      map[*Section]*Section
	Sections_referenceOrder map[*Section]uint

	// insertion point for slice of pointers maps
	OnAfterSectionCreateCallback GongOnAfterCreateInterface[Section]
	OnAfterSectionUpdateCallback GongOnAfterUpdateInterface[Section]
	OnAfterSectionDeleteCallback GongOnAfterDeleteInterface[Section]

	SvgImages                map[*SvgImage]struct{}
	SvgImages_instance       map[*SvgImage]*SvgImage
	SvgImages_mapString      map[string]*SvgImage
	SvgImageOrder            uint
	SvgImage_stagedOrder     map[*SvgImage]uint
	SvgImage_orderStaged     map[uint]*SvgImage
	SvgImages_reference      map[*SvgImage]*SvgImage
	SvgImages_referenceOrder map[*SvgImage]uint

	// insertion point for slice of pointers maps
	OnAfterSvgImageCreateCallback GongOnAfterCreateInterface[SvgImage]
	OnAfterSvgImageUpdateCallback GongOnAfterUpdateInterface[SvgImage]
	OnAfterSvgImageDeleteCallback GongOnAfterDeleteInterface[SvgImage]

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
	__gong__clearReferences(&stage.Chapters_reference, &stage.Chapters_instance, &stage.Chapters_referenceOrder)

	__gong__clearReferences(&stage.Contents_reference, &stage.Contents_instance, &stage.Contents_referenceOrder)

	__gong__clearReferences(&stage.DownloadableFiles_reference, &stage.DownloadableFiles_instance, &stage.DownloadableFiles_referenceOrder)

	__gong__clearReferences(&stage.JpgImages_reference, &stage.JpgImages_instance, &stage.JpgImages_referenceOrder)

	__gong__clearReferences(&stage.Pages_reference, &stage.Pages_instance, &stage.Pages_referenceOrder)

	__gong__clearReferences(&stage.PngImages_reference, &stage.PngImages_instance, &stage.PngImages_referenceOrder)

	__gong__clearReferences(&stage.Sections_reference, &stage.Sections_instance, &stage.Sections_referenceOrder)

	__gong__clearReferences(&stage.SvgImages_reference, &stage.SvgImages_instance, &stage.SvgImages_referenceOrder)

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
	__gong__clearReferences(&stage.Chapters_reference, &stage.Chapters_instance, &stage.Chapters_referenceOrder)

	__gong__clearReferences(&stage.Contents_reference, &stage.Contents_instance, &stage.Contents_referenceOrder)

	__gong__clearReferences(&stage.DownloadableFiles_reference, &stage.DownloadableFiles_instance, &stage.DownloadableFiles_referenceOrder)

	__gong__clearReferences(&stage.JpgImages_reference, &stage.JpgImages_instance, &stage.JpgImages_referenceOrder)

	__gong__clearReferences(&stage.Pages_reference, &stage.Pages_instance, &stage.Pages_referenceOrder)

	__gong__clearReferences(&stage.PngImages_reference, &stage.PngImages_instance, &stage.PngImages_referenceOrder)

	__gong__clearReferences(&stage.Sections_reference, &stage.Sections_instance, &stage.Sections_referenceOrder)

	__gong__clearReferences(&stage.SvgImages_reference, &stage.SvgImages_instance, &stage.SvgImages_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.Chapters, stage.Chapter_stagedOrder, stage.Chapter_orderStaged, &stage.ChapterOrder, "ssg", "Chapter", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Contents, stage.Content_stagedOrder, stage.Content_orderStaged, &stage.ContentOrder, "ssg", "Content", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DownloadableFiles, stage.DownloadableFile_stagedOrder, stage.DownloadableFile_orderStaged, &stage.DownloadableFileOrder, "ssg", "DownloadableFile", keepExportIdents)

	__gong__compactStructOrders(stage, stage.JpgImages, stage.JpgImage_stagedOrder, stage.JpgImage_orderStaged, &stage.JpgImageOrder, "ssg", "JpgImage", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Pages, stage.Page_stagedOrder, stage.Page_orderStaged, &stage.PageOrder, "ssg", "Page", keepExportIdents)

	__gong__compactStructOrders(stage, stage.PngImages, stage.PngImage_stagedOrder, stage.PngImage_orderStaged, &stage.PngImageOrder, "ssg", "PngImage", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Sections, stage.Section_stagedOrder, stage.Section_orderStaged, &stage.SectionOrder, "ssg", "Section", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SvgImages, stage.SvgImage_stagedOrder, stage.SvgImage_orderStaged, &stage.SvgImageOrder, "ssg", "SvgImage", keepExportIdents)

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
	stage.ChapterOrder = __gong__recomputeOrder(stage, stage.Chapter_stagedOrder)

	stage.ContentOrder = __gong__recomputeOrder(stage, stage.Content_stagedOrder)

	stage.DownloadableFileOrder = __gong__recomputeOrder(stage, stage.DownloadableFile_stagedOrder)

	stage.JpgImageOrder = __gong__recomputeOrder(stage, stage.JpgImage_stagedOrder)

	stage.PageOrder = __gong__recomputeOrder(stage, stage.Page_stagedOrder)

	stage.PngImageOrder = __gong__recomputeOrder(stage, stage.PngImage_stagedOrder)

	stage.SectionOrder = __gong__recomputeOrder(stage, stage.Section_stagedOrder)

	stage.SvgImageOrder = __gong__recomputeOrder(stage, stage.SvgImage_stagedOrder)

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
func (*Chapter) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Chapters, stage.Chapter_stagedOrder)
}

func (*Chapter) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Chapter_orderStaged[order]
}

func (*Chapter) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Chapters_mapString
}

func (*Chapter) GongGetInstancesSet(stage *Stage) any {
	return &stage.Chapters
}

func (*Chapter) GongNewInstance() any {
	return new(Chapter)
}

func (*Content) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Contents, stage.Content_stagedOrder)
}

func (*Content) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Content_orderStaged[order]
}

func (*Content) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Contents_mapString
}

func (*Content) GongGetInstancesSet(stage *Stage) any {
	return &stage.Contents
}

func (*Content) GongNewInstance() any {
	return new(Content)
}

func (*DownloadableFile) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DownloadableFiles, stage.DownloadableFile_stagedOrder)
}

func (*DownloadableFile) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DownloadableFile_orderStaged[order]
}

func (*DownloadableFile) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DownloadableFiles_mapString
}

func (*DownloadableFile) GongGetInstancesSet(stage *Stage) any {
	return &stage.DownloadableFiles
}

func (*DownloadableFile) GongNewInstance() any {
	return new(DownloadableFile)
}

func (*JpgImage) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.JpgImages, stage.JpgImage_stagedOrder)
}

func (*JpgImage) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.JpgImage_orderStaged[order]
}

func (*JpgImage) GongGetInstancesMapByName(stage *Stage) any {
	return stage.JpgImages_mapString
}

func (*JpgImage) GongGetInstancesSet(stage *Stage) any {
	return &stage.JpgImages
}

func (*JpgImage) GongNewInstance() any {
	return new(JpgImage)
}

func (*Page) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Pages, stage.Page_stagedOrder)
}

func (*Page) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Page_orderStaged[order]
}

func (*Page) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Pages_mapString
}

func (*Page) GongGetInstancesSet(stage *Stage) any {
	return &stage.Pages
}

func (*Page) GongNewInstance() any {
	return new(Page)
}

func (*PngImage) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.PngImages, stage.PngImage_stagedOrder)
}

func (*PngImage) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.PngImage_orderStaged[order]
}

func (*PngImage) GongGetInstancesMapByName(stage *Stage) any {
	return stage.PngImages_mapString
}

func (*PngImage) GongGetInstancesSet(stage *Stage) any {
	return &stage.PngImages
}

func (*PngImage) GongNewInstance() any {
	return new(PngImage)
}

func (*Section) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Sections, stage.Section_stagedOrder)
}

func (*Section) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Section_orderStaged[order]
}

func (*Section) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Sections_mapString
}

func (*Section) GongGetInstancesSet(stage *Stage) any {
	return &stage.Sections
}

func (*Section) GongNewInstance() any {
	return new(Section)
}

func (*SvgImage) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SvgImages, stage.SvgImage_stagedOrder)
}

func (*SvgImage) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SvgImage_orderStaged[order]
}

func (*SvgImage) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SvgImages_mapString
}

func (*SvgImage) GongGetInstancesSet(stage *Stage) any {
	return &stage.SvgImages
}

func (*SvgImage) GongNewInstance() any {
	return new(SvgImage)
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
	return "github.com/fullstack-lang/gong/lib/ssg/go/models"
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
		Chapters:           make(map[*Chapter]struct{}),
		Chapters_mapString: make(map[string]*Chapter),

		Contents:           make(map[*Content]struct{}),
		Contents_mapString: make(map[string]*Content),

		DownloadableFiles:           make(map[*DownloadableFile]struct{}),
		DownloadableFiles_mapString: make(map[string]*DownloadableFile),

		JpgImages:           make(map[*JpgImage]struct{}),
		JpgImages_mapString: make(map[string]*JpgImage),

		Pages:           make(map[*Page]struct{}),
		Pages_mapString: make(map[string]*Page),

		PngImages:           make(map[*PngImage]struct{}),
		PngImages_mapString: make(map[string]*PngImage),

		Sections:           make(map[*Section]struct{}),
		Sections_mapString: make(map[string]*Section),

		SvgImages:           make(map[*SvgImage]struct{}),
		SvgImages_mapString: make(map[string]*SvgImage),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		Chapter_stagedOrder: make(map[*Chapter]uint),
		Chapter_orderStaged: make(map[uint]*Chapter),
		Chapters_reference:  make(map[*Chapter]*Chapter),

		Content_stagedOrder: make(map[*Content]uint),
		Content_orderStaged: make(map[uint]*Content),
		Contents_reference:  make(map[*Content]*Content),

		DownloadableFile_stagedOrder: make(map[*DownloadableFile]uint),
		DownloadableFile_orderStaged: make(map[uint]*DownloadableFile),
		DownloadableFiles_reference:  make(map[*DownloadableFile]*DownloadableFile),

		JpgImage_stagedOrder: make(map[*JpgImage]uint),
		JpgImage_orderStaged: make(map[uint]*JpgImage),
		JpgImages_reference:  make(map[*JpgImage]*JpgImage),

		Page_stagedOrder: make(map[*Page]uint),
		Page_orderStaged: make(map[uint]*Page),
		Pages_reference:  make(map[*Page]*Page),

		PngImage_stagedOrder: make(map[*PngImage]uint),
		PngImage_orderStaged: make(map[uint]*PngImage),
		PngImages_reference:  make(map[*PngImage]*PngImage),

		Section_stagedOrder: make(map[*Section]uint),
		Section_orderStaged: make(map[uint]*Section),
		Sections_reference:  make(map[*Section]*Section),

		SvgImage_stagedOrder: make(map[*SvgImage]uint),
		SvgImage_orderStaged: make(map[uint]*SvgImage),
		SvgImages_reference:  make(map[*SvgImage]*SvgImage),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"Chapter": &ChapterUnmarshaller{},

			"Content": &ContentUnmarshaller{},

			"DownloadableFile": &DownloadableFileUnmarshaller{},

			"JpgImage": &JpgImageUnmarshaller{},

			"Page": &PageUnmarshaller{},

			"PngImage": &PngImageUnmarshaller{},

			"Section": &SectionUnmarshaller{},

			"SvgImage": &SvgImageUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["Chapter"] = len(stage.Chapters)
	stage.Map_GongStructName_InstancesNb["Content"] = len(stage.Contents)
	stage.Map_GongStructName_InstancesNb["DownloadableFile"] = len(stage.DownloadableFiles)
	stage.Map_GongStructName_InstancesNb["JpgImage"] = len(stage.JpgImages)
	stage.Map_GongStructName_InstancesNb["Page"] = len(stage.Pages)
	stage.Map_GongStructName_InstancesNb["PngImage"] = len(stage.PngImages)
	stage.Map_GongStructName_InstancesNb["Section"] = len(stage.Sections)
	stage.Map_GongStructName_InstancesNb["SvgImage"] = len(stage.SvgImages)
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
// Stage puts chapter to the model stage
func (chapter *Chapter) Stage(stage *Stage) *Chapter {
	__gong__stage(stage.Chapters, stage.Chapter_stagedOrder, stage.Chapter_orderStaged, &stage.ChapterOrder, stage.Chapters_mapString, chapter, chapter.Name)
	return chapter
}

// StagePreserveOrder puts chapter to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ChapterOrder
// - update stage.ChapterOrder accordingly
func (chapter *Chapter) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Chapters, stage.Chapter_stagedOrder, stage.Chapter_orderStaged, &stage.ChapterOrder, stage.Chapters_mapString, chapter, order, chapter.Name)
}

// Unstage removes chapter off the model stage
func (chapter *Chapter) Unstage(stage *Stage) *Chapter {
	__gong__unstage(stage.Chapters, stage.Chapters_mapString, chapter, chapter.Name)
	return chapter
}

// UnstageVoid removes chapter off the model stage
func (chapter *Chapter) UnstageVoid(stage *Stage) {
	chapter.Unstage(stage)
}

func (chapter *Chapter) StageVoid(stage *Stage) {
	chapter.Stage(stage)
}

// for satisfaction of GongStruct interface
func (chapter *Chapter) GetName() (res string) {
	if chapter == nil {
		return ""
	}
	return chapter.Name
}

// for satisfaction of GongStruct interface
func (chapter *Chapter) SetName(name string) {
	chapter.Name = name
}

// Stage puts content to the model stage
func (content *Content) Stage(stage *Stage) *Content {
	__gong__stage(stage.Contents, stage.Content_stagedOrder, stage.Content_orderStaged, &stage.ContentOrder, stage.Contents_mapString, content, content.Name)
	return content
}

// StagePreserveOrder puts content to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ContentOrder
// - update stage.ContentOrder accordingly
func (content *Content) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Contents, stage.Content_stagedOrder, stage.Content_orderStaged, &stage.ContentOrder, stage.Contents_mapString, content, order, content.Name)
}

// Unstage removes content off the model stage
func (content *Content) Unstage(stage *Stage) *Content {
	__gong__unstage(stage.Contents, stage.Contents_mapString, content, content.Name)
	return content
}

// UnstageVoid removes content off the model stage
func (content *Content) UnstageVoid(stage *Stage) {
	content.Unstage(stage)
}

func (content *Content) StageVoid(stage *Stage) {
	content.Stage(stage)
}

// for satisfaction of GongStruct interface
func (content *Content) GetName() (res string) {
	if content == nil {
		return ""
	}
	return content.Name
}

// for satisfaction of GongStruct interface
func (content *Content) SetName(name string) {
	content.Name = name
}

// Stage puts downloadablefile to the model stage
func (downloadablefile *DownloadableFile) Stage(stage *Stage) *DownloadableFile {
	__gong__stage(stage.DownloadableFiles, stage.DownloadableFile_stagedOrder, stage.DownloadableFile_orderStaged, &stage.DownloadableFileOrder, stage.DownloadableFiles_mapString, downloadablefile, downloadablefile.Name)
	return downloadablefile
}

// StagePreserveOrder puts downloadablefile to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DownloadableFileOrder
// - update stage.DownloadableFileOrder accordingly
func (downloadablefile *DownloadableFile) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DownloadableFiles, stage.DownloadableFile_stagedOrder, stage.DownloadableFile_orderStaged, &stage.DownloadableFileOrder, stage.DownloadableFiles_mapString, downloadablefile, order, downloadablefile.Name)
}

// Unstage removes downloadablefile off the model stage
func (downloadablefile *DownloadableFile) Unstage(stage *Stage) *DownloadableFile {
	__gong__unstage(stage.DownloadableFiles, stage.DownloadableFiles_mapString, downloadablefile, downloadablefile.Name)
	return downloadablefile
}

// UnstageVoid removes downloadablefile off the model stage
func (downloadablefile *DownloadableFile) UnstageVoid(stage *Stage) {
	downloadablefile.Unstage(stage)
}

func (downloadablefile *DownloadableFile) StageVoid(stage *Stage) {
	downloadablefile.Stage(stage)
}

// for satisfaction of GongStruct interface
func (downloadablefile *DownloadableFile) GetName() (res string) {
	if downloadablefile == nil {
		return ""
	}
	return downloadablefile.Name
}

// for satisfaction of GongStruct interface
func (downloadablefile *DownloadableFile) SetName(name string) {
	downloadablefile.Name = name
}

// Stage puts jpgimage to the model stage
func (jpgimage *JpgImage) Stage(stage *Stage) *JpgImage {
	__gong__stage(stage.JpgImages, stage.JpgImage_stagedOrder, stage.JpgImage_orderStaged, &stage.JpgImageOrder, stage.JpgImages_mapString, jpgimage, jpgimage.Name)
	return jpgimage
}

// StagePreserveOrder puts jpgimage to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.JpgImageOrder
// - update stage.JpgImageOrder accordingly
func (jpgimage *JpgImage) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.JpgImages, stage.JpgImage_stagedOrder, stage.JpgImage_orderStaged, &stage.JpgImageOrder, stage.JpgImages_mapString, jpgimage, order, jpgimage.Name)
}

// Unstage removes jpgimage off the model stage
func (jpgimage *JpgImage) Unstage(stage *Stage) *JpgImage {
	__gong__unstage(stage.JpgImages, stage.JpgImages_mapString, jpgimage, jpgimage.Name)
	return jpgimage
}

// UnstageVoid removes jpgimage off the model stage
func (jpgimage *JpgImage) UnstageVoid(stage *Stage) {
	jpgimage.Unstage(stage)
}

func (jpgimage *JpgImage) StageVoid(stage *Stage) {
	jpgimage.Stage(stage)
}

// for satisfaction of GongStruct interface
func (jpgimage *JpgImage) GetName() (res string) {
	if jpgimage == nil {
		return ""
	}
	return jpgimage.Name
}

// for satisfaction of GongStruct interface
func (jpgimage *JpgImage) SetName(name string) {
	jpgimage.Name = name
}

// Stage puts page to the model stage
func (page *Page) Stage(stage *Stage) *Page {
	__gong__stage(stage.Pages, stage.Page_stagedOrder, stage.Page_orderStaged, &stage.PageOrder, stage.Pages_mapString, page, page.Name)
	return page
}

// StagePreserveOrder puts page to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PageOrder
// - update stage.PageOrder accordingly
func (page *Page) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Pages, stage.Page_stagedOrder, stage.Page_orderStaged, &stage.PageOrder, stage.Pages_mapString, page, order, page.Name)
}

// Unstage removes page off the model stage
func (page *Page) Unstage(stage *Stage) *Page {
	__gong__unstage(stage.Pages, stage.Pages_mapString, page, page.Name)
	return page
}

// UnstageVoid removes page off the model stage
func (page *Page) UnstageVoid(stage *Stage) {
	page.Unstage(stage)
}

func (page *Page) StageVoid(stage *Stage) {
	page.Stage(stage)
}

// for satisfaction of GongStruct interface
func (page *Page) GetName() (res string) {
	if page == nil {
		return ""
	}
	return page.Name
}

// for satisfaction of GongStruct interface
func (page *Page) SetName(name string) {
	page.Name = name
}

// Stage puts pngimage to the model stage
func (pngimage *PngImage) Stage(stage *Stage) *PngImage {
	__gong__stage(stage.PngImages, stage.PngImage_stagedOrder, stage.PngImage_orderStaged, &stage.PngImageOrder, stage.PngImages_mapString, pngimage, pngimage.Name)
	return pngimage
}

// StagePreserveOrder puts pngimage to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PngImageOrder
// - update stage.PngImageOrder accordingly
func (pngimage *PngImage) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.PngImages, stage.PngImage_stagedOrder, stage.PngImage_orderStaged, &stage.PngImageOrder, stage.PngImages_mapString, pngimage, order, pngimage.Name)
}

// Unstage removes pngimage off the model stage
func (pngimage *PngImage) Unstage(stage *Stage) *PngImage {
	__gong__unstage(stage.PngImages, stage.PngImages_mapString, pngimage, pngimage.Name)
	return pngimage
}

// UnstageVoid removes pngimage off the model stage
func (pngimage *PngImage) UnstageVoid(stage *Stage) {
	pngimage.Unstage(stage)
}

func (pngimage *PngImage) StageVoid(stage *Stage) {
	pngimage.Stage(stage)
}

// for satisfaction of GongStruct interface
func (pngimage *PngImage) GetName() (res string) {
	if pngimage == nil {
		return ""
	}
	return pngimage.Name
}

// for satisfaction of GongStruct interface
func (pngimage *PngImage) SetName(name string) {
	pngimage.Name = name
}

// Stage puts section to the model stage
func (section *Section) Stage(stage *Stage) *Section {
	__gong__stage(stage.Sections, stage.Section_stagedOrder, stage.Section_orderStaged, &stage.SectionOrder, stage.Sections_mapString, section, section.Name)
	return section
}

// StagePreserveOrder puts section to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SectionOrder
// - update stage.SectionOrder accordingly
func (section *Section) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Sections, stage.Section_stagedOrder, stage.Section_orderStaged, &stage.SectionOrder, stage.Sections_mapString, section, order, section.Name)
}

// Unstage removes section off the model stage
func (section *Section) Unstage(stage *Stage) *Section {
	__gong__unstage(stage.Sections, stage.Sections_mapString, section, section.Name)
	return section
}

// UnstageVoid removes section off the model stage
func (section *Section) UnstageVoid(stage *Stage) {
	section.Unstage(stage)
}

func (section *Section) StageVoid(stage *Stage) {
	section.Stage(stage)
}

// for satisfaction of GongStruct interface
func (section *Section) GetName() (res string) {
	if section == nil {
		return ""
	}
	return section.Name
}

// for satisfaction of GongStruct interface
func (section *Section) SetName(name string) {
	section.Name = name
}

// Stage puts svgimage to the model stage
func (svgimage *SvgImage) Stage(stage *Stage) *SvgImage {
	__gong__stage(stage.SvgImages, stage.SvgImage_stagedOrder, stage.SvgImage_orderStaged, &stage.SvgImageOrder, stage.SvgImages_mapString, svgimage, svgimage.Name)
	return svgimage
}

// StagePreserveOrder puts svgimage to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SvgImageOrder
// - update stage.SvgImageOrder accordingly
func (svgimage *SvgImage) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SvgImages, stage.SvgImage_stagedOrder, stage.SvgImage_orderStaged, &stage.SvgImageOrder, stage.SvgImages_mapString, svgimage, order, svgimage.Name)
}

// Unstage removes svgimage off the model stage
func (svgimage *SvgImage) Unstage(stage *Stage) *SvgImage {
	__gong__unstage(stage.SvgImages, stage.SvgImages_mapString, svgimage, svgimage.Name)
	return svgimage
}

// UnstageVoid removes svgimage off the model stage
func (svgimage *SvgImage) UnstageVoid(stage *Stage) {
	svgimage.Unstage(stage)
}

func (svgimage *SvgImage) StageVoid(stage *Stage) {
	svgimage.Stage(stage)
}

// for satisfaction of GongStruct interface
func (svgimage *SvgImage) GetName() (res string) {
	if svgimage == nil {
		return ""
	}
	return svgimage.Name
}

// for satisfaction of GongStruct interface
func (svgimage *SvgImage) SetName(name string) {
	svgimage.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.Chapters, &stage.Chapters_mapString, &stage.Chapter_stagedOrder, &stage.ChapterOrder)

	__gong__resetStageType(&stage.Contents, &stage.Contents_mapString, &stage.Content_stagedOrder, &stage.ContentOrder)

	__gong__resetStageType(&stage.DownloadableFiles, &stage.DownloadableFiles_mapString, &stage.DownloadableFile_stagedOrder, &stage.DownloadableFileOrder)

	__gong__resetStageType(&stage.JpgImages, &stage.JpgImages_mapString, &stage.JpgImage_stagedOrder, &stage.JpgImageOrder)

	__gong__resetStageType(&stage.Pages, &stage.Pages_mapString, &stage.Page_stagedOrder, &stage.PageOrder)

	__gong__resetStageType(&stage.PngImages, &stage.PngImages_mapString, &stage.PngImage_stagedOrder, &stage.PngImageOrder)

	__gong__resetStageType(&stage.Sections, &stage.Sections_mapString, &stage.Section_stagedOrder, &stage.SectionOrder)

	__gong__resetStageType(&stage.SvgImages, &stage.SvgImages_mapString, &stage.SvgImage_stagedOrder, &stage.SvgImageOrder)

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
	case *Chapter:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Content:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DownloadableFile:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *JpgImage:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Page:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *PngImage:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Section:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SvgImage:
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
func (Chapter) GongGetAssociationName() any {
	return &Chapter{
			Sections: []*Section{{Name: "Sections"}},
			Pages: []*Page{{Name: "Pages"}},
			SubChapters: []*Chapter{{Name: "SubChapters"}},
	}
}

func (Content) GongGetAssociationName() any {
	return &Content{
			Chapters: []*Chapter{{Name: "Chapters"}},
	}
}

func (DownloadableFile) GongGetAssociationName() any {
	return &DownloadableFile{
	}
}

func (JpgImage) GongGetAssociationName() any {
	return &JpgImage{
	}
}

func (Page) GongGetAssociationName() any {
	return &Page{
			Sections: []*Section{{Name: "Sections"}},
	}
}

func (PngImage) GongGetAssociationName() any {
	return &PngImage{
	}
}

func (Section) GongGetAssociationName() any {
	return &Section{
			SvgImage: &SvgImage{Name: "SvgImage"},
			PngImage: &PngImage{Name: "PngImage"},
			JpgImage: &JpgImage{Name: "JpgImage"},
			DownloadableFile: &DownloadableFile{Name: "DownloadableFile"},
	}
}

func (SvgImage) GongGetAssociationName() any {
	return &SvgImage{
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
	// reverse maps of direct associations of Chapter
	case Chapter:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Content
	case Content:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DownloadableFile
	case DownloadableFile:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of JpgImage
	case JpgImage:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Page
	case Page:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of PngImage
	case PngImage:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Section
	case Section:
		switch fieldname {
		// insertion point for per direct association field
		case "SvgImage":
			res := make(map[*SvgImage][]*Section)
			for section := range stage.Sections {
				if section.SvgImage != nil {
					svgimage_ := section.SvgImage
					var sections []*Section
					_, ok := res[svgimage_]
					if ok {
						sections = res[svgimage_]
					} else {
						sections = make([]*Section, 0)
					}
					sections = append(sections, section)
					res[svgimage_] = sections
				}
			}
			return any(res).(map[*End][]*Start)
		case "PngImage":
			res := make(map[*PngImage][]*Section)
			for section := range stage.Sections {
				if section.PngImage != nil {
					pngimage_ := section.PngImage
					var sections []*Section
					_, ok := res[pngimage_]
					if ok {
						sections = res[pngimage_]
					} else {
						sections = make([]*Section, 0)
					}
					sections = append(sections, section)
					res[pngimage_] = sections
				}
			}
			return any(res).(map[*End][]*Start)
		case "JpgImage":
			res := make(map[*JpgImage][]*Section)
			for section := range stage.Sections {
				if section.JpgImage != nil {
					jpgimage_ := section.JpgImage
					var sections []*Section
					_, ok := res[jpgimage_]
					if ok {
						sections = res[jpgimage_]
					} else {
						sections = make([]*Section, 0)
					}
					sections = append(sections, section)
					res[jpgimage_] = sections
				}
			}
			return any(res).(map[*End][]*Start)
		case "DownloadableFile":
			res := make(map[*DownloadableFile][]*Section)
			for section := range stage.Sections {
				if section.DownloadableFile != nil {
					downloadablefile_ := section.DownloadableFile
					var sections []*Section
					_, ok := res[downloadablefile_]
					if ok {
						sections = res[downloadablefile_]
					} else {
						sections = make([]*Section, 0)
					}
					sections = append(sections, section)
					res[downloadablefile_] = sections
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SvgImage
	case SvgImage:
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
	// reverse maps of direct associations of Chapter
	case Chapter:
		switch fieldname {
		// insertion point for per direct association field
		case "Sections":
			res := make(map[*Section][]*Chapter)
			for chapter := range stage.Chapters {
				for _, section_ := range chapter.Sections {
					res[section_] = append(res[section_], chapter)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Pages":
			res := make(map[*Page][]*Chapter)
			for chapter := range stage.Chapters {
				for _, page_ := range chapter.Pages {
					res[page_] = append(res[page_], chapter)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubChapters":
			res := make(map[*Chapter][]*Chapter)
			for chapter := range stage.Chapters {
				for _, chapter_ := range chapter.SubChapters {
					res[chapter_] = append(res[chapter_], chapter)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Content
	case Content:
		switch fieldname {
		// insertion point for per direct association field
		case "Chapters":
			res := make(map[*Chapter][]*Content)
			for content := range stage.Contents {
				for _, chapter_ := range content.Chapters {
					res[chapter_] = append(res[chapter_], content)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DownloadableFile
	case DownloadableFile:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of JpgImage
	case JpgImage:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Page
	case Page:
		switch fieldname {
		// insertion point for per direct association field
		case "Sections":
			res := make(map[*Section][]*Page)
			for page := range stage.Pages {
				for _, section_ := range page.Sections {
					res[section_] = append(res[section_], page)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of PngImage
	case PngImage:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Section
	case Section:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SvgImage
	case SvgImage:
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
func (*Chapter) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Chapter",
			Fieldname: "SubChapters",
		},
		{
			GongstructName: "Content",
			Fieldname: "Chapters",
		},
	}
}

func (*Content) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*DownloadableFile) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*JpgImage) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Page) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Chapter",
			Fieldname: "Pages",
		},
	}
}

func (*PngImage) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Section) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Chapter",
			Fieldname: "Sections",
		},
		{
			GongstructName: "Page",
			Fieldname: "Sections",
		},
	}
}

func (*SvgImage) GongGetReverseFields() []GongReverseField {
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
func (chapter *Chapter) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "MardownContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Sections",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Section",
		},
		{
			Name:                 "Pages",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Page",
		},
		{
			Name:                 "SubChapters",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
		},
	}
	return
}

func (content *Content) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "MardownContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ContentPath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "OutputPath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StaticPath",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LogoSVGFile",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsBespokeLogoFileName",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "BespokeLogoFileName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsBespokePageTileLogoFileName",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "BespokePageTileLogoFileName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Target",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "Target",
		},
		{
			Name:                 "Chapters",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
		},
		{
			Name:               "VersionInfo",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (downloadablefile *DownloadableFile) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64Content",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (jpgimage *JpgImage) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64Content",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (page *Page) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "MardownContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Sections",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Section",
		},
	}
	return
}

func (pngimage *PngImage) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64Content",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (section *Section) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "MardownContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsImage",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SvgImage",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "SvgImage",
		},
		{
			Name:                 "PngImage",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PngImage",
		},
		{
			Name:                 "JpgImage",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "JpgImage",
		},
		{
			Name:               "IsDownloadableFile",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DownloadableFile",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DownloadableFile",
		},
	}
	return
}

func (svgimage *SvgImage) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Content",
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
func (chapter *Chapter) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = chapter.Name
	case "MardownContent":
		res.valueString = chapter.MardownContent
	case "Sections":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range chapter.Sections {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Pages":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range chapter.Pages {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SubChapters":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range chapter.SubChapters {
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

func (content *Content) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = content.Name
	case "MardownContent":
		res.valueString = content.MardownContent
	case "ContentPath":
		res.valueString = content.ContentPath
	case "OutputPath":
		res.valueString = content.OutputPath
	case "StaticPath":
		res.valueString = content.StaticPath
	case "LogoSVGFile":
		res.valueString = content.LogoSVGFile
	case "IsBespokeLogoFileName":
		res.valueString = fmt.Sprintf("%t", content.IsBespokeLogoFileName)
		res.valueBool = content.IsBespokeLogoFileName
		res.GongFieldValueType = GongFieldValueTypeBool
	case "BespokeLogoFileName":
		res.valueString = content.BespokeLogoFileName
	case "IsBespokePageTileLogoFileName":
		res.valueString = fmt.Sprintf("%t", content.IsBespokePageTileLogoFileName)
		res.valueBool = content.IsBespokePageTileLogoFileName
		res.GongFieldValueType = GongFieldValueTypeBool
	case "BespokePageTileLogoFileName":
		res.valueString = content.BespokePageTileLogoFileName
	case "Target":
		enum := content.Target
		res.valueString = enum.ToCodeString()
	case "Chapters":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range content.Chapters {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "VersionInfo":
		res.valueString = content.VersionInfo
	}
	return
}

func (downloadablefile *DownloadableFile) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = downloadablefile.Name
	case "Base64Content":
		res.valueString = downloadablefile.Base64Content
	}
	return
}

func (jpgimage *JpgImage) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = jpgimage.Name
	case "Base64Content":
		res.valueString = jpgimage.Base64Content
	}
	return
}

func (page *Page) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = page.Name
	case "MardownContent":
		res.valueString = page.MardownContent
	case "Sections":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range page.Sections {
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

func (pngimage *PngImage) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = pngimage.Name
	case "Base64Content":
		res.valueString = pngimage.Base64Content
	}
	return
}

func (section *Section) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = section.Name
	case "MardownContent":
		res.valueString = section.MardownContent
	case "IsImage":
		res.valueString = fmt.Sprintf("%t", section.IsImage)
		res.valueBool = section.IsImage
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SvgImage":
		res.GongFieldValueType = GongFieldValueTypePointer
		if section.SvgImage != nil {
			res.valueString = section.SvgImage.Name
			res.ids = section.SvgImage.GongGetUUID(stage)
		}
	case "PngImage":
		res.GongFieldValueType = GongFieldValueTypePointer
		if section.PngImage != nil {
			res.valueString = section.PngImage.Name
			res.ids = section.PngImage.GongGetUUID(stage)
		}
	case "JpgImage":
		res.GongFieldValueType = GongFieldValueTypePointer
		if section.JpgImage != nil {
			res.valueString = section.JpgImage.Name
			res.ids = section.JpgImage.GongGetUUID(stage)
		}
	case "IsDownloadableFile":
		res.valueString = fmt.Sprintf("%t", section.IsDownloadableFile)
		res.valueBool = section.IsDownloadableFile
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DownloadableFile":
		res.GongFieldValueType = GongFieldValueTypePointer
		if section.DownloadableFile != nil {
			res.valueString = section.DownloadableFile.Name
			res.ids = section.DownloadableFile.GongGetUUID(stage)
		}
	}
	return
}

func (svgimage *SvgImage) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = svgimage.Name
	case "Content":
		res.valueString = svgimage.Content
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
func (chapter *Chapter) GongGetGongstructName() string {
	return "Chapter"
}

func (content *Content) GongGetGongstructName() string {
	return "Content"
}

func (downloadablefile *DownloadableFile) GongGetGongstructName() string {
	return "DownloadableFile"
}

func (jpgimage *JpgImage) GongGetGongstructName() string {
	return "JpgImage"
}

func (page *Page) GongGetGongstructName() string {
	return "Page"
}

func (pngimage *PngImage) GongGetGongstructName() string {
	return "PngImage"
}

func (section *Section) GongGetGongstructName() string {
	return "Section"
}

func (svgimage *SvgImage) GongGetGongstructName() string {
	return "SvgImage"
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
	__gong__rebuildMapString(stage.Chapters, &stage.Chapters_mapString)

	__gong__rebuildMapString(stage.Contents, &stage.Contents_mapString)

	__gong__rebuildMapString(stage.DownloadableFiles, &stage.DownloadableFiles_mapString)

	__gong__rebuildMapString(stage.JpgImages, &stage.JpgImages_mapString)

	__gong__rebuildMapString(stage.Pages, &stage.Pages_mapString)

	__gong__rebuildMapString(stage.PngImages, &stage.PngImages_mapString)

	__gong__rebuildMapString(stage.Sections, &stage.Sections_mapString)

	__gong__rebuildMapString(stage.SvgImages, &stage.SvgImages_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

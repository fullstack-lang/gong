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
	AsSplits                map[*AsSplit]struct{}
	AsSplits_instance       map[*AsSplit]*AsSplit
	AsSplits_mapString      map[string]*AsSplit
	AsSplitOrder            uint
	AsSplit_stagedOrder     map[*AsSplit]uint
	AsSplit_orderStaged     map[uint]*AsSplit
	AsSplits_reference      map[*AsSplit]*AsSplit
	AsSplits_referenceOrder map[*AsSplit]uint

	// insertion point for slice of pointers maps
	AsSplit_AsSplitAreas_reverseMap map[*AsSplitArea]*AsSplit

	OnAfterAsSplitCreateCallback GongOnAfterCreateInterface[AsSplit]
	OnAfterAsSplitUpdateCallback GongOnAfterUpdateInterface[AsSplit]
	OnAfterAsSplitDeleteCallback GongOnAfterDeleteInterface[AsSplit]

	AsSplitAreas                map[*AsSplitArea]struct{}
	AsSplitAreas_instance       map[*AsSplitArea]*AsSplitArea
	AsSplitAreas_mapString      map[string]*AsSplitArea
	AsSplitAreaOrder            uint
	AsSplitArea_stagedOrder     map[*AsSplitArea]uint
	AsSplitArea_orderStaged     map[uint]*AsSplitArea
	AsSplitAreas_reference      map[*AsSplitArea]*AsSplitArea
	AsSplitAreas_referenceOrder map[*AsSplitArea]uint

	// insertion point for slice of pointers maps
	OnAfterAsSplitAreaCreateCallback GongOnAfterCreateInterface[AsSplitArea]
	OnAfterAsSplitAreaUpdateCallback GongOnAfterUpdateInterface[AsSplitArea]
	OnAfterAsSplitAreaDeleteCallback GongOnAfterDeleteInterface[AsSplitArea]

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

	Cesiums                map[*Cesium]struct{}
	Cesiums_instance       map[*Cesium]*Cesium
	Cesiums_mapString      map[string]*Cesium
	CesiumOrder            uint
	Cesium_stagedOrder     map[*Cesium]uint
	Cesium_orderStaged     map[uint]*Cesium
	Cesiums_reference      map[*Cesium]*Cesium
	Cesiums_referenceOrder map[*Cesium]uint

	// insertion point for slice of pointers maps
	OnAfterCesiumCreateCallback GongOnAfterCreateInterface[Cesium]
	OnAfterCesiumUpdateCallback GongOnAfterUpdateInterface[Cesium]
	OnAfterCesiumDeleteCallback GongOnAfterDeleteInterface[Cesium]

	Cursors                map[*Cursor]struct{}
	Cursors_instance       map[*Cursor]*Cursor
	Cursors_mapString      map[string]*Cursor
	CursorOrder            uint
	Cursor_stagedOrder     map[*Cursor]uint
	Cursor_orderStaged     map[uint]*Cursor
	Cursors_reference      map[*Cursor]*Cursor
	Cursors_referenceOrder map[*Cursor]uint

	// insertion point for slice of pointers maps
	OnAfterCursorCreateCallback GongOnAfterCreateInterface[Cursor]
	OnAfterCursorUpdateCallback GongOnAfterUpdateInterface[Cursor]
	OnAfterCursorDeleteCallback GongOnAfterDeleteInterface[Cursor]

	FavIcons                map[*FavIcon]struct{}
	FavIcons_instance       map[*FavIcon]*FavIcon
	FavIcons_mapString      map[string]*FavIcon
	FavIconOrder            uint
	FavIcon_stagedOrder     map[*FavIcon]uint
	FavIcon_orderStaged     map[uint]*FavIcon
	FavIcons_reference      map[*FavIcon]*FavIcon
	FavIcons_referenceOrder map[*FavIcon]uint

	// insertion point for slice of pointers maps
	OnAfterFavIconCreateCallback GongOnAfterCreateInterface[FavIcon]
	OnAfterFavIconUpdateCallback GongOnAfterUpdateInterface[FavIcon]
	OnAfterFavIconDeleteCallback GongOnAfterDeleteInterface[FavIcon]

	Forms                map[*Form]struct{}
	Forms_instance       map[*Form]*Form
	Forms_mapString      map[string]*Form
	FormOrder            uint
	Form_stagedOrder     map[*Form]uint
	Form_orderStaged     map[uint]*Form
	Forms_reference      map[*Form]*Form
	Forms_referenceOrder map[*Form]uint

	// insertion point for slice of pointers maps
	OnAfterFormCreateCallback GongOnAfterCreateInterface[Form]
	OnAfterFormUpdateCallback GongOnAfterUpdateInterface[Form]
	OnAfterFormDeleteCallback GongOnAfterDeleteInterface[Form]

	Loads                map[*Load]struct{}
	Loads_instance       map[*Load]*Load
	Loads_mapString      map[string]*Load
	LoadOrder            uint
	Load_stagedOrder     map[*Load]uint
	Load_orderStaged     map[uint]*Load
	Loads_reference      map[*Load]*Load
	Loads_referenceOrder map[*Load]uint

	// insertion point for slice of pointers maps
	OnAfterLoadCreateCallback GongOnAfterCreateInterface[Load]
	OnAfterLoadUpdateCallback GongOnAfterUpdateInterface[Load]
	OnAfterLoadDeleteCallback GongOnAfterDeleteInterface[Load]

	LogoOnTheLefts                map[*LogoOnTheLeft]struct{}
	LogoOnTheLefts_instance       map[*LogoOnTheLeft]*LogoOnTheLeft
	LogoOnTheLefts_mapString      map[string]*LogoOnTheLeft
	LogoOnTheLeftOrder            uint
	LogoOnTheLeft_stagedOrder     map[*LogoOnTheLeft]uint
	LogoOnTheLeft_orderStaged     map[uint]*LogoOnTheLeft
	LogoOnTheLefts_reference      map[*LogoOnTheLeft]*LogoOnTheLeft
	LogoOnTheLefts_referenceOrder map[*LogoOnTheLeft]uint

	// insertion point for slice of pointers maps
	OnAfterLogoOnTheLeftCreateCallback GongOnAfterCreateInterface[LogoOnTheLeft]
	OnAfterLogoOnTheLeftUpdateCallback GongOnAfterUpdateInterface[LogoOnTheLeft]
	OnAfterLogoOnTheLeftDeleteCallback GongOnAfterDeleteInterface[LogoOnTheLeft]

	LogoOnTheRights                map[*LogoOnTheRight]struct{}
	LogoOnTheRights_instance       map[*LogoOnTheRight]*LogoOnTheRight
	LogoOnTheRights_mapString      map[string]*LogoOnTheRight
	LogoOnTheRightOrder            uint
	LogoOnTheRight_stagedOrder     map[*LogoOnTheRight]uint
	LogoOnTheRight_orderStaged     map[uint]*LogoOnTheRight
	LogoOnTheRights_reference      map[*LogoOnTheRight]*LogoOnTheRight
	LogoOnTheRights_referenceOrder map[*LogoOnTheRight]uint

	// insertion point for slice of pointers maps
	OnAfterLogoOnTheRightCreateCallback GongOnAfterCreateInterface[LogoOnTheRight]
	OnAfterLogoOnTheRightUpdateCallback GongOnAfterUpdateInterface[LogoOnTheRight]
	OnAfterLogoOnTheRightDeleteCallback GongOnAfterDeleteInterface[LogoOnTheRight]

	Maplibres                map[*Maplibre]struct{}
	Maplibres_instance       map[*Maplibre]*Maplibre
	Maplibres_mapString      map[string]*Maplibre
	MaplibreOrder            uint
	Maplibre_stagedOrder     map[*Maplibre]uint
	Maplibre_orderStaged     map[uint]*Maplibre
	Maplibres_reference      map[*Maplibre]*Maplibre
	Maplibres_referenceOrder map[*Maplibre]uint

	// insertion point for slice of pointers maps
	OnAfterMaplibreCreateCallback GongOnAfterCreateInterface[Maplibre]
	OnAfterMaplibreUpdateCallback GongOnAfterUpdateInterface[Maplibre]
	OnAfterMaplibreDeleteCallback GongOnAfterDeleteInterface[Maplibre]

	Markdowns                map[*Markdown]struct{}
	Markdowns_instance       map[*Markdown]*Markdown
	Markdowns_mapString      map[string]*Markdown
	MarkdownOrder            uint
	Markdown_stagedOrder     map[*Markdown]uint
	Markdown_orderStaged     map[uint]*Markdown
	Markdowns_reference      map[*Markdown]*Markdown
	Markdowns_referenceOrder map[*Markdown]uint

	// insertion point for slice of pointers maps
	OnAfterMarkdownCreateCallback GongOnAfterCreateInterface[Markdown]
	OnAfterMarkdownUpdateCallback GongOnAfterUpdateInterface[Markdown]
	OnAfterMarkdownDeleteCallback GongOnAfterDeleteInterface[Markdown]

	Splits                map[*Split]struct{}
	Splits_instance       map[*Split]*Split
	Splits_mapString      map[string]*Split
	SplitOrder            uint
	Split_stagedOrder     map[*Split]uint
	Split_orderStaged     map[uint]*Split
	Splits_reference      map[*Split]*Split
	Splits_referenceOrder map[*Split]uint

	// insertion point for slice of pointers maps
	OnAfterSplitCreateCallback GongOnAfterCreateInterface[Split]
	OnAfterSplitUpdateCallback GongOnAfterUpdateInterface[Split]
	OnAfterSplitDeleteCallback GongOnAfterDeleteInterface[Split]

	Svgs                map[*Svg]struct{}
	Svgs_instance       map[*Svg]*Svg
	Svgs_mapString      map[string]*Svg
	SvgOrder            uint
	Svg_stagedOrder     map[*Svg]uint
	Svg_orderStaged     map[uint]*Svg
	Svgs_reference      map[*Svg]*Svg
	Svgs_referenceOrder map[*Svg]uint

	// insertion point for slice of pointers maps
	OnAfterSvgCreateCallback GongOnAfterCreateInterface[Svg]
	OnAfterSvgUpdateCallback GongOnAfterUpdateInterface[Svg]
	OnAfterSvgDeleteCallback GongOnAfterDeleteInterface[Svg]

	Tables                map[*Table]struct{}
	Tables_instance       map[*Table]*Table
	Tables_mapString      map[string]*Table
	TableOrder            uint
	Table_stagedOrder     map[*Table]uint
	Table_orderStaged     map[uint]*Table
	Tables_reference      map[*Table]*Table
	Tables_referenceOrder map[*Table]uint

	// insertion point for slice of pointers maps
	OnAfterTableCreateCallback GongOnAfterCreateInterface[Table]
	OnAfterTableUpdateCallback GongOnAfterUpdateInterface[Table]
	OnAfterTableDeleteCallback GongOnAfterDeleteInterface[Table]

	Threejss                map[*Threejs]struct{}
	Threejss_instance       map[*Threejs]*Threejs
	Threejss_mapString      map[string]*Threejs
	ThreejsOrder            uint
	Threejs_stagedOrder     map[*Threejs]uint
	Threejs_orderStaged     map[uint]*Threejs
	Threejss_reference      map[*Threejs]*Threejs
	Threejss_referenceOrder map[*Threejs]uint

	// insertion point for slice of pointers maps
	OnAfterThreejsCreateCallback GongOnAfterCreateInterface[Threejs]
	OnAfterThreejsUpdateCallback GongOnAfterUpdateInterface[Threejs]
	OnAfterThreejsDeleteCallback GongOnAfterDeleteInterface[Threejs]

	Titles                map[*Title]struct{}
	Titles_instance       map[*Title]*Title
	Titles_mapString      map[string]*Title
	TitleOrder            uint
	Title_stagedOrder     map[*Title]uint
	Title_orderStaged     map[uint]*Title
	Titles_reference      map[*Title]*Title
	Titles_referenceOrder map[*Title]uint

	// insertion point for slice of pointers maps
	OnAfterTitleCreateCallback GongOnAfterCreateInterface[Title]
	OnAfterTitleUpdateCallback GongOnAfterUpdateInterface[Title]
	OnAfterTitleDeleteCallback GongOnAfterDeleteInterface[Title]

	Tones                map[*Tone]struct{}
	Tones_instance       map[*Tone]*Tone
	Tones_mapString      map[string]*Tone
	ToneOrder            uint
	Tone_stagedOrder     map[*Tone]uint
	Tone_orderStaged     map[uint]*Tone
	Tones_reference      map[*Tone]*Tone
	Tones_referenceOrder map[*Tone]uint

	// insertion point for slice of pointers maps
	OnAfterToneCreateCallback GongOnAfterCreateInterface[Tone]
	OnAfterToneUpdateCallback GongOnAfterUpdateInterface[Tone]
	OnAfterToneDeleteCallback GongOnAfterDeleteInterface[Tone]

	Trees                map[*Tree]struct{}
	Trees_instance       map[*Tree]*Tree
	Trees_mapString      map[string]*Tree
	TreeOrder            uint
	Tree_stagedOrder     map[*Tree]uint
	Tree_orderStaged     map[uint]*Tree
	Trees_reference      map[*Tree]*Tree
	Trees_referenceOrder map[*Tree]uint

	// insertion point for slice of pointers maps
	OnAfterTreeCreateCallback GongOnAfterCreateInterface[Tree]
	OnAfterTreeUpdateCallback GongOnAfterUpdateInterface[Tree]
	OnAfterTreeDeleteCallback GongOnAfterDeleteInterface[Tree]

	Views                map[*View]struct{}
	Views_instance       map[*View]*View
	Views_mapString      map[string]*View
	ViewOrder            uint
	View_stagedOrder     map[*View]uint
	View_orderStaged     map[uint]*View
	Views_reference      map[*View]*View
	Views_referenceOrder map[*View]uint

	// insertion point for slice of pointers maps
	View_RootAsSplitAreas_reverseMap map[*AsSplitArea]*View

	OnAfterViewCreateCallback GongOnAfterCreateInterface[View]
	OnAfterViewUpdateCallback GongOnAfterUpdateInterface[View]
	OnAfterViewDeleteCallback GongOnAfterDeleteInterface[View]

	Xlsxs                map[*Xlsx]struct{}
	Xlsxs_instance       map[*Xlsx]*Xlsx
	Xlsxs_mapString      map[string]*Xlsx
	XlsxOrder            uint
	Xlsx_stagedOrder     map[*Xlsx]uint
	Xlsx_orderStaged     map[uint]*Xlsx
	Xlsxs_reference      map[*Xlsx]*Xlsx
	Xlsxs_referenceOrder map[*Xlsx]uint

	// insertion point for slice of pointers maps
	OnAfterXlsxCreateCallback GongOnAfterCreateInterface[Xlsx]
	OnAfterXlsxUpdateCallback GongOnAfterUpdateInterface[Xlsx]
	OnAfterXlsxDeleteCallback GongOnAfterDeleteInterface[Xlsx]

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
	__gong__clearReferences(&stage.AsSplits_reference, &stage.AsSplits_instance, &stage.AsSplits_referenceOrder)

	__gong__clearReferences(&stage.AsSplitAreas_reference, &stage.AsSplitAreas_instance, &stage.AsSplitAreas_referenceOrder)

	__gong__clearReferences(&stage.Buttons_reference, &stage.Buttons_instance, &stage.Buttons_referenceOrder)

	__gong__clearReferences(&stage.Cesiums_reference, &stage.Cesiums_instance, &stage.Cesiums_referenceOrder)

	__gong__clearReferences(&stage.Cursors_reference, &stage.Cursors_instance, &stage.Cursors_referenceOrder)

	__gong__clearReferences(&stage.FavIcons_reference, &stage.FavIcons_instance, &stage.FavIcons_referenceOrder)

	__gong__clearReferences(&stage.Forms_reference, &stage.Forms_instance, &stage.Forms_referenceOrder)

	__gong__clearReferences(&stage.Loads_reference, &stage.Loads_instance, &stage.Loads_referenceOrder)

	__gong__clearReferences(&stage.LogoOnTheLefts_reference, &stage.LogoOnTheLefts_instance, &stage.LogoOnTheLefts_referenceOrder)

	__gong__clearReferences(&stage.LogoOnTheRights_reference, &stage.LogoOnTheRights_instance, &stage.LogoOnTheRights_referenceOrder)

	__gong__clearReferences(&stage.Maplibres_reference, &stage.Maplibres_instance, &stage.Maplibres_referenceOrder)

	__gong__clearReferences(&stage.Markdowns_reference, &stage.Markdowns_instance, &stage.Markdowns_referenceOrder)

	__gong__clearReferences(&stage.Splits_reference, &stage.Splits_instance, &stage.Splits_referenceOrder)

	__gong__clearReferences(&stage.Svgs_reference, &stage.Svgs_instance, &stage.Svgs_referenceOrder)

	__gong__clearReferences(&stage.Tables_reference, &stage.Tables_instance, &stage.Tables_referenceOrder)

	__gong__clearReferences(&stage.Threejss_reference, &stage.Threejss_instance, &stage.Threejss_referenceOrder)

	__gong__clearReferences(&stage.Titles_reference, &stage.Titles_instance, &stage.Titles_referenceOrder)

	__gong__clearReferences(&stage.Tones_reference, &stage.Tones_instance, &stage.Tones_referenceOrder)

	__gong__clearReferences(&stage.Trees_reference, &stage.Trees_instance, &stage.Trees_referenceOrder)

	__gong__clearReferences(&stage.Views_reference, &stage.Views_instance, &stage.Views_referenceOrder)

	__gong__clearReferences(&stage.Xlsxs_reference, &stage.Xlsxs_instance, &stage.Xlsxs_referenceOrder)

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
	__gong__clearReferences(&stage.AsSplits_reference, &stage.AsSplits_instance, &stage.AsSplits_referenceOrder)

	__gong__clearReferences(&stage.AsSplitAreas_reference, &stage.AsSplitAreas_instance, &stage.AsSplitAreas_referenceOrder)

	__gong__clearReferences(&stage.Buttons_reference, &stage.Buttons_instance, &stage.Buttons_referenceOrder)

	__gong__clearReferences(&stage.Cesiums_reference, &stage.Cesiums_instance, &stage.Cesiums_referenceOrder)

	__gong__clearReferences(&stage.Cursors_reference, &stage.Cursors_instance, &stage.Cursors_referenceOrder)

	__gong__clearReferences(&stage.FavIcons_reference, &stage.FavIcons_instance, &stage.FavIcons_referenceOrder)

	__gong__clearReferences(&stage.Forms_reference, &stage.Forms_instance, &stage.Forms_referenceOrder)

	__gong__clearReferences(&stage.Loads_reference, &stage.Loads_instance, &stage.Loads_referenceOrder)

	__gong__clearReferences(&stage.LogoOnTheLefts_reference, &stage.LogoOnTheLefts_instance, &stage.LogoOnTheLefts_referenceOrder)

	__gong__clearReferences(&stage.LogoOnTheRights_reference, &stage.LogoOnTheRights_instance, &stage.LogoOnTheRights_referenceOrder)

	__gong__clearReferences(&stage.Maplibres_reference, &stage.Maplibres_instance, &stage.Maplibres_referenceOrder)

	__gong__clearReferences(&stage.Markdowns_reference, &stage.Markdowns_instance, &stage.Markdowns_referenceOrder)

	__gong__clearReferences(&stage.Splits_reference, &stage.Splits_instance, &stage.Splits_referenceOrder)

	__gong__clearReferences(&stage.Svgs_reference, &stage.Svgs_instance, &stage.Svgs_referenceOrder)

	__gong__clearReferences(&stage.Tables_reference, &stage.Tables_instance, &stage.Tables_referenceOrder)

	__gong__clearReferences(&stage.Threejss_reference, &stage.Threejss_instance, &stage.Threejss_referenceOrder)

	__gong__clearReferences(&stage.Titles_reference, &stage.Titles_instance, &stage.Titles_referenceOrder)

	__gong__clearReferences(&stage.Tones_reference, &stage.Tones_instance, &stage.Tones_referenceOrder)

	__gong__clearReferences(&stage.Trees_reference, &stage.Trees_instance, &stage.Trees_referenceOrder)

	__gong__clearReferences(&stage.Views_reference, &stage.Views_instance, &stage.Views_referenceOrder)

	__gong__clearReferences(&stage.Xlsxs_reference, &stage.Xlsxs_instance, &stage.Xlsxs_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.AsSplits, stage.AsSplit_stagedOrder, stage.AsSplit_orderStaged, &stage.AsSplitOrder, "split", "AsSplit", keepExportIdents)

	__gong__compactStructOrders(stage, stage.AsSplitAreas, stage.AsSplitArea_stagedOrder, stage.AsSplitArea_orderStaged, &stage.AsSplitAreaOrder, "split", "AsSplitArea", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Buttons, stage.Button_stagedOrder, stage.Button_orderStaged, &stage.ButtonOrder, "split", "Button", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Cesiums, stage.Cesium_stagedOrder, stage.Cesium_orderStaged, &stage.CesiumOrder, "split", "Cesium", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Cursors, stage.Cursor_stagedOrder, stage.Cursor_orderStaged, &stage.CursorOrder, "split", "Cursor", keepExportIdents)

	__gong__compactStructOrders(stage, stage.FavIcons, stage.FavIcon_stagedOrder, stage.FavIcon_orderStaged, &stage.FavIconOrder, "split", "FavIcon", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Forms, stage.Form_stagedOrder, stage.Form_orderStaged, &stage.FormOrder, "split", "Form", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Loads, stage.Load_stagedOrder, stage.Load_orderStaged, &stage.LoadOrder, "split", "Load", keepExportIdents)

	__gong__compactStructOrders(stage, stage.LogoOnTheLefts, stage.LogoOnTheLeft_stagedOrder, stage.LogoOnTheLeft_orderStaged, &stage.LogoOnTheLeftOrder, "split", "LogoOnTheLeft", keepExportIdents)

	__gong__compactStructOrders(stage, stage.LogoOnTheRights, stage.LogoOnTheRight_stagedOrder, stage.LogoOnTheRight_orderStaged, &stage.LogoOnTheRightOrder, "split", "LogoOnTheRight", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Maplibres, stage.Maplibre_stagedOrder, stage.Maplibre_orderStaged, &stage.MaplibreOrder, "split", "Maplibre", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Markdowns, stage.Markdown_stagedOrder, stage.Markdown_orderStaged, &stage.MarkdownOrder, "split", "Markdown", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Splits, stage.Split_stagedOrder, stage.Split_orderStaged, &stage.SplitOrder, "split", "Split", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Svgs, stage.Svg_stagedOrder, stage.Svg_orderStaged, &stage.SvgOrder, "split", "Svg", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Tables, stage.Table_stagedOrder, stage.Table_orderStaged, &stage.TableOrder, "split", "Table", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Threejss, stage.Threejs_stagedOrder, stage.Threejs_orderStaged, &stage.ThreejsOrder, "split", "Threejs", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Titles, stage.Title_stagedOrder, stage.Title_orderStaged, &stage.TitleOrder, "split", "Title", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Tones, stage.Tone_stagedOrder, stage.Tone_orderStaged, &stage.ToneOrder, "split", "Tone", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Trees, stage.Tree_stagedOrder, stage.Tree_orderStaged, &stage.TreeOrder, "split", "Tree", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Views, stage.View_stagedOrder, stage.View_orderStaged, &stage.ViewOrder, "split", "View", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Xlsxs, stage.Xlsx_stagedOrder, stage.Xlsx_orderStaged, &stage.XlsxOrder, "split", "Xlsx", keepExportIdents)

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
	stage.AsSplitOrder = __gong__recomputeOrder(stage, stage.AsSplit_stagedOrder)

	stage.AsSplitAreaOrder = __gong__recomputeOrder(stage, stage.AsSplitArea_stagedOrder)

	stage.ButtonOrder = __gong__recomputeOrder(stage, stage.Button_stagedOrder)

	stage.CesiumOrder = __gong__recomputeOrder(stage, stage.Cesium_stagedOrder)

	stage.CursorOrder = __gong__recomputeOrder(stage, stage.Cursor_stagedOrder)

	stage.FavIconOrder = __gong__recomputeOrder(stage, stage.FavIcon_stagedOrder)

	stage.FormOrder = __gong__recomputeOrder(stage, stage.Form_stagedOrder)

	stage.LoadOrder = __gong__recomputeOrder(stage, stage.Load_stagedOrder)

	stage.LogoOnTheLeftOrder = __gong__recomputeOrder(stage, stage.LogoOnTheLeft_stagedOrder)

	stage.LogoOnTheRightOrder = __gong__recomputeOrder(stage, stage.LogoOnTheRight_stagedOrder)

	stage.MaplibreOrder = __gong__recomputeOrder(stage, stage.Maplibre_stagedOrder)

	stage.MarkdownOrder = __gong__recomputeOrder(stage, stage.Markdown_stagedOrder)

	stage.SplitOrder = __gong__recomputeOrder(stage, stage.Split_stagedOrder)

	stage.SvgOrder = __gong__recomputeOrder(stage, stage.Svg_stagedOrder)

	stage.TableOrder = __gong__recomputeOrder(stage, stage.Table_stagedOrder)

	stage.ThreejsOrder = __gong__recomputeOrder(stage, stage.Threejs_stagedOrder)

	stage.TitleOrder = __gong__recomputeOrder(stage, stage.Title_stagedOrder)

	stage.ToneOrder = __gong__recomputeOrder(stage, stage.Tone_stagedOrder)

	stage.TreeOrder = __gong__recomputeOrder(stage, stage.Tree_stagedOrder)

	stage.ViewOrder = __gong__recomputeOrder(stage, stage.View_stagedOrder)

	stage.XlsxOrder = __gong__recomputeOrder(stage, stage.Xlsx_stagedOrder)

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
func (*AsSplit) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AsSplits, stage.AsSplit_stagedOrder)
}

func (*AsSplit) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AsSplit_orderStaged[order]
}

func (*AsSplit) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AsSplits_mapString
}

func (*AsSplit) GongGetInstancesSet(stage *Stage) any {
	return &stage.AsSplits
}

func (*AsSplit) GongNewInstance() any {
	return new(AsSplit)
}

func (*AsSplitArea) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AsSplitAreas, stage.AsSplitArea_stagedOrder)
}

func (*AsSplitArea) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AsSplitArea_orderStaged[order]
}

func (*AsSplitArea) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AsSplitAreas_mapString
}

func (*AsSplitArea) GongGetInstancesSet(stage *Stage) any {
	return &stage.AsSplitAreas
}

func (*AsSplitArea) GongNewInstance() any {
	return new(AsSplitArea)
}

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

func (*Cesium) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Cesiums, stage.Cesium_stagedOrder)
}

func (*Cesium) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Cesium_orderStaged[order]
}

func (*Cesium) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Cesiums_mapString
}

func (*Cesium) GongGetInstancesSet(stage *Stage) any {
	return &stage.Cesiums
}

func (*Cesium) GongNewInstance() any {
	return new(Cesium)
}

func (*Cursor) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Cursors, stage.Cursor_stagedOrder)
}

func (*Cursor) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Cursor_orderStaged[order]
}

func (*Cursor) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Cursors_mapString
}

func (*Cursor) GongGetInstancesSet(stage *Stage) any {
	return &stage.Cursors
}

func (*Cursor) GongNewInstance() any {
	return new(Cursor)
}

func (*FavIcon) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.FavIcons, stage.FavIcon_stagedOrder)
}

func (*FavIcon) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.FavIcon_orderStaged[order]
}

func (*FavIcon) GongGetInstancesMapByName(stage *Stage) any {
	return stage.FavIcons_mapString
}

func (*FavIcon) GongGetInstancesSet(stage *Stage) any {
	return &stage.FavIcons
}

func (*FavIcon) GongNewInstance() any {
	return new(FavIcon)
}

func (*Form) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Forms, stage.Form_stagedOrder)
}

func (*Form) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Form_orderStaged[order]
}

func (*Form) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Forms_mapString
}

func (*Form) GongGetInstancesSet(stage *Stage) any {
	return &stage.Forms
}

func (*Form) GongNewInstance() any {
	return new(Form)
}

func (*Load) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Loads, stage.Load_stagedOrder)
}

func (*Load) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Load_orderStaged[order]
}

func (*Load) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Loads_mapString
}

func (*Load) GongGetInstancesSet(stage *Stage) any {
	return &stage.Loads
}

func (*Load) GongNewInstance() any {
	return new(Load)
}

func (*LogoOnTheLeft) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.LogoOnTheLefts, stage.LogoOnTheLeft_stagedOrder)
}

func (*LogoOnTheLeft) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.LogoOnTheLeft_orderStaged[order]
}

func (*LogoOnTheLeft) GongGetInstancesMapByName(stage *Stage) any {
	return stage.LogoOnTheLefts_mapString
}

func (*LogoOnTheLeft) GongGetInstancesSet(stage *Stage) any {
	return &stage.LogoOnTheLefts
}

func (*LogoOnTheLeft) GongNewInstance() any {
	return new(LogoOnTheLeft)
}

func (*LogoOnTheRight) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.LogoOnTheRights, stage.LogoOnTheRight_stagedOrder)
}

func (*LogoOnTheRight) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.LogoOnTheRight_orderStaged[order]
}

func (*LogoOnTheRight) GongGetInstancesMapByName(stage *Stage) any {
	return stage.LogoOnTheRights_mapString
}

func (*LogoOnTheRight) GongGetInstancesSet(stage *Stage) any {
	return &stage.LogoOnTheRights
}

func (*LogoOnTheRight) GongNewInstance() any {
	return new(LogoOnTheRight)
}

func (*Maplibre) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Maplibres, stage.Maplibre_stagedOrder)
}

func (*Maplibre) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Maplibre_orderStaged[order]
}

func (*Maplibre) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Maplibres_mapString
}

func (*Maplibre) GongGetInstancesSet(stage *Stage) any {
	return &stage.Maplibres
}

func (*Maplibre) GongNewInstance() any {
	return new(Maplibre)
}

func (*Markdown) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Markdowns, stage.Markdown_stagedOrder)
}

func (*Markdown) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Markdown_orderStaged[order]
}

func (*Markdown) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Markdowns_mapString
}

func (*Markdown) GongGetInstancesSet(stage *Stage) any {
	return &stage.Markdowns
}

func (*Markdown) GongNewInstance() any {
	return new(Markdown)
}

func (*Split) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Splits, stage.Split_stagedOrder)
}

func (*Split) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Split_orderStaged[order]
}

func (*Split) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Splits_mapString
}

func (*Split) GongGetInstancesSet(stage *Stage) any {
	return &stage.Splits
}

func (*Split) GongNewInstance() any {
	return new(Split)
}

func (*Svg) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Svgs, stage.Svg_stagedOrder)
}

func (*Svg) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Svg_orderStaged[order]
}

func (*Svg) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Svgs_mapString
}

func (*Svg) GongGetInstancesSet(stage *Stage) any {
	return &stage.Svgs
}

func (*Svg) GongNewInstance() any {
	return new(Svg)
}

func (*Table) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Tables, stage.Table_stagedOrder)
}

func (*Table) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Table_orderStaged[order]
}

func (*Table) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Tables_mapString
}

func (*Table) GongGetInstancesSet(stage *Stage) any {
	return &stage.Tables
}

func (*Table) GongNewInstance() any {
	return new(Table)
}

func (*Threejs) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Threejss, stage.Threejs_stagedOrder)
}

func (*Threejs) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Threejs_orderStaged[order]
}

func (*Threejs) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Threejss_mapString
}

func (*Threejs) GongGetInstancesSet(stage *Stage) any {
	return &stage.Threejss
}

func (*Threejs) GongNewInstance() any {
	return new(Threejs)
}

func (*Title) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Titles, stage.Title_stagedOrder)
}

func (*Title) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Title_orderStaged[order]
}

func (*Title) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Titles_mapString
}

func (*Title) GongGetInstancesSet(stage *Stage) any {
	return &stage.Titles
}

func (*Title) GongNewInstance() any {
	return new(Title)
}

func (*Tone) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Tones, stage.Tone_stagedOrder)
}

func (*Tone) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Tone_orderStaged[order]
}

func (*Tone) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Tones_mapString
}

func (*Tone) GongGetInstancesSet(stage *Stage) any {
	return &stage.Tones
}

func (*Tone) GongNewInstance() any {
	return new(Tone)
}

func (*Tree) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Trees, stage.Tree_stagedOrder)
}

func (*Tree) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Tree_orderStaged[order]
}

func (*Tree) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Trees_mapString
}

func (*Tree) GongGetInstancesSet(stage *Stage) any {
	return &stage.Trees
}

func (*Tree) GongNewInstance() any {
	return new(Tree)
}

func (*View) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Views, stage.View_stagedOrder)
}

func (*View) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.View_orderStaged[order]
}

func (*View) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Views_mapString
}

func (*View) GongGetInstancesSet(stage *Stage) any {
	return &stage.Views
}

func (*View) GongNewInstance() any {
	return new(View)
}

func (*Xlsx) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Xlsxs, stage.Xlsx_stagedOrder)
}

func (*Xlsx) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Xlsx_orderStaged[order]
}

func (*Xlsx) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Xlsxs_mapString
}

func (*Xlsx) GongGetInstancesSet(stage *Stage) any {
	return &stage.Xlsxs
}

func (*Xlsx) GongNewInstance() any {
	return new(Xlsx)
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
	return "github.com/fullstack-lang/gong/lib/split/go/models"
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
		AsSplits:           make(map[*AsSplit]struct{}),
		AsSplits_mapString: make(map[string]*AsSplit),

		AsSplitAreas:           make(map[*AsSplitArea]struct{}),
		AsSplitAreas_mapString: make(map[string]*AsSplitArea),

		Buttons:           make(map[*Button]struct{}),
		Buttons_mapString: make(map[string]*Button),

		Cesiums:           make(map[*Cesium]struct{}),
		Cesiums_mapString: make(map[string]*Cesium),

		Cursors:           make(map[*Cursor]struct{}),
		Cursors_mapString: make(map[string]*Cursor),

		FavIcons:           make(map[*FavIcon]struct{}),
		FavIcons_mapString: make(map[string]*FavIcon),

		Forms:           make(map[*Form]struct{}),
		Forms_mapString: make(map[string]*Form),

		Loads:           make(map[*Load]struct{}),
		Loads_mapString: make(map[string]*Load),

		LogoOnTheLefts:           make(map[*LogoOnTheLeft]struct{}),
		LogoOnTheLefts_mapString: make(map[string]*LogoOnTheLeft),

		LogoOnTheRights:           make(map[*LogoOnTheRight]struct{}),
		LogoOnTheRights_mapString: make(map[string]*LogoOnTheRight),

		Maplibres:           make(map[*Maplibre]struct{}),
		Maplibres_mapString: make(map[string]*Maplibre),

		Markdowns:           make(map[*Markdown]struct{}),
		Markdowns_mapString: make(map[string]*Markdown),

		Splits:           make(map[*Split]struct{}),
		Splits_mapString: make(map[string]*Split),

		Svgs:           make(map[*Svg]struct{}),
		Svgs_mapString: make(map[string]*Svg),

		Tables:           make(map[*Table]struct{}),
		Tables_mapString: make(map[string]*Table),

		Threejss:           make(map[*Threejs]struct{}),
		Threejss_mapString: make(map[string]*Threejs),

		Titles:           make(map[*Title]struct{}),
		Titles_mapString: make(map[string]*Title),

		Tones:           make(map[*Tone]struct{}),
		Tones_mapString: make(map[string]*Tone),

		Trees:           make(map[*Tree]struct{}),
		Trees_mapString: make(map[string]*Tree),

		Views:           make(map[*View]struct{}),
		Views_mapString: make(map[string]*View),

		Xlsxs:           make(map[*Xlsx]struct{}),
		Xlsxs_mapString: make(map[string]*Xlsx),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		AsSplit_stagedOrder: make(map[*AsSplit]uint),
		AsSplit_orderStaged: make(map[uint]*AsSplit),
		AsSplits_reference:  make(map[*AsSplit]*AsSplit),

		AsSplitArea_stagedOrder: make(map[*AsSplitArea]uint),
		AsSplitArea_orderStaged: make(map[uint]*AsSplitArea),
		AsSplitAreas_reference:  make(map[*AsSplitArea]*AsSplitArea),

		Button_stagedOrder: make(map[*Button]uint),
		Button_orderStaged: make(map[uint]*Button),
		Buttons_reference:  make(map[*Button]*Button),

		Cesium_stagedOrder: make(map[*Cesium]uint),
		Cesium_orderStaged: make(map[uint]*Cesium),
		Cesiums_reference:  make(map[*Cesium]*Cesium),

		Cursor_stagedOrder: make(map[*Cursor]uint),
		Cursor_orderStaged: make(map[uint]*Cursor),
		Cursors_reference:  make(map[*Cursor]*Cursor),

		FavIcon_stagedOrder: make(map[*FavIcon]uint),
		FavIcon_orderStaged: make(map[uint]*FavIcon),
		FavIcons_reference:  make(map[*FavIcon]*FavIcon),

		Form_stagedOrder: make(map[*Form]uint),
		Form_orderStaged: make(map[uint]*Form),
		Forms_reference:  make(map[*Form]*Form),

		Load_stagedOrder: make(map[*Load]uint),
		Load_orderStaged: make(map[uint]*Load),
		Loads_reference:  make(map[*Load]*Load),

		LogoOnTheLeft_stagedOrder: make(map[*LogoOnTheLeft]uint),
		LogoOnTheLeft_orderStaged: make(map[uint]*LogoOnTheLeft),
		LogoOnTheLefts_reference:  make(map[*LogoOnTheLeft]*LogoOnTheLeft),

		LogoOnTheRight_stagedOrder: make(map[*LogoOnTheRight]uint),
		LogoOnTheRight_orderStaged: make(map[uint]*LogoOnTheRight),
		LogoOnTheRights_reference:  make(map[*LogoOnTheRight]*LogoOnTheRight),

		Maplibre_stagedOrder: make(map[*Maplibre]uint),
		Maplibre_orderStaged: make(map[uint]*Maplibre),
		Maplibres_reference:  make(map[*Maplibre]*Maplibre),

		Markdown_stagedOrder: make(map[*Markdown]uint),
		Markdown_orderStaged: make(map[uint]*Markdown),
		Markdowns_reference:  make(map[*Markdown]*Markdown),

		Split_stagedOrder: make(map[*Split]uint),
		Split_orderStaged: make(map[uint]*Split),
		Splits_reference:  make(map[*Split]*Split),

		Svg_stagedOrder: make(map[*Svg]uint),
		Svg_orderStaged: make(map[uint]*Svg),
		Svgs_reference:  make(map[*Svg]*Svg),

		Table_stagedOrder: make(map[*Table]uint),
		Table_orderStaged: make(map[uint]*Table),
		Tables_reference:  make(map[*Table]*Table),

		Threejs_stagedOrder: make(map[*Threejs]uint),
		Threejs_orderStaged: make(map[uint]*Threejs),
		Threejss_reference:  make(map[*Threejs]*Threejs),

		Title_stagedOrder: make(map[*Title]uint),
		Title_orderStaged: make(map[uint]*Title),
		Titles_reference:  make(map[*Title]*Title),

		Tone_stagedOrder: make(map[*Tone]uint),
		Tone_orderStaged: make(map[uint]*Tone),
		Tones_reference:  make(map[*Tone]*Tone),

		Tree_stagedOrder: make(map[*Tree]uint),
		Tree_orderStaged: make(map[uint]*Tree),
		Trees_reference:  make(map[*Tree]*Tree),

		View_stagedOrder: make(map[*View]uint),
		View_orderStaged: make(map[uint]*View),
		Views_reference:  make(map[*View]*View),

		Xlsx_stagedOrder: make(map[*Xlsx]uint),
		Xlsx_orderStaged: make(map[uint]*Xlsx),
		Xlsxs_reference:  make(map[*Xlsx]*Xlsx),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"AsSplit": &AsSplitUnmarshaller{},

			"AsSplitArea": &AsSplitAreaUnmarshaller{},

			"Button": &ButtonUnmarshaller{},

			"Cesium": &CesiumUnmarshaller{},

			"Cursor": &CursorUnmarshaller{},

			"FavIcon": &FavIconUnmarshaller{},

			"Form": &FormUnmarshaller{},

			"Load": &LoadUnmarshaller{},

			"LogoOnTheLeft": &LogoOnTheLeftUnmarshaller{},

			"LogoOnTheRight": &LogoOnTheRightUnmarshaller{},

			"Maplibre": &MaplibreUnmarshaller{},

			"Markdown": &MarkdownUnmarshaller{},

			"Split": &SplitUnmarshaller{},

			"Svg": &SvgUnmarshaller{},

			"Table": &TableUnmarshaller{},

			"Threejs": &ThreejsUnmarshaller{},

			"Title": &TitleUnmarshaller{},

			"Tone": &ToneUnmarshaller{},

			"Tree": &TreeUnmarshaller{},

			"View": &ViewUnmarshaller{},

			"Xlsx": &XlsxUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["AsSplit"] = len(stage.AsSplits)
	stage.Map_GongStructName_InstancesNb["AsSplitArea"] = len(stage.AsSplitAreas)
	stage.Map_GongStructName_InstancesNb["Button"] = len(stage.Buttons)
	stage.Map_GongStructName_InstancesNb["Cesium"] = len(stage.Cesiums)
	stage.Map_GongStructName_InstancesNb["Cursor"] = len(stage.Cursors)
	stage.Map_GongStructName_InstancesNb["FavIcon"] = len(stage.FavIcons)
	stage.Map_GongStructName_InstancesNb["Form"] = len(stage.Forms)
	stage.Map_GongStructName_InstancesNb["Load"] = len(stage.Loads)
	stage.Map_GongStructName_InstancesNb["LogoOnTheLeft"] = len(stage.LogoOnTheLefts)
	stage.Map_GongStructName_InstancesNb["LogoOnTheRight"] = len(stage.LogoOnTheRights)
	stage.Map_GongStructName_InstancesNb["Maplibre"] = len(stage.Maplibres)
	stage.Map_GongStructName_InstancesNb["Markdown"] = len(stage.Markdowns)
	stage.Map_GongStructName_InstancesNb["Split"] = len(stage.Splits)
	stage.Map_GongStructName_InstancesNb["Svg"] = len(stage.Svgs)
	stage.Map_GongStructName_InstancesNb["Table"] = len(stage.Tables)
	stage.Map_GongStructName_InstancesNb["Threejs"] = len(stage.Threejss)
	stage.Map_GongStructName_InstancesNb["Title"] = len(stage.Titles)
	stage.Map_GongStructName_InstancesNb["Tone"] = len(stage.Tones)
	stage.Map_GongStructName_InstancesNb["Tree"] = len(stage.Trees)
	stage.Map_GongStructName_InstancesNb["View"] = len(stage.Views)
	stage.Map_GongStructName_InstancesNb["Xlsx"] = len(stage.Xlsxs)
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
// Stage puts assplit to the model stage
func (assplit *AsSplit) Stage(stage *Stage) *AsSplit {
	__gong__stage(stage.AsSplits, stage.AsSplit_stagedOrder, stage.AsSplit_orderStaged, &stage.AsSplitOrder, stage.AsSplits_mapString, assplit, assplit.Name)
	return assplit
}

// StagePreserveOrder puts assplit to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AsSplitOrder
// - update stage.AsSplitOrder accordingly
func (assplit *AsSplit) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AsSplits, stage.AsSplit_stagedOrder, stage.AsSplit_orderStaged, &stage.AsSplitOrder, stage.AsSplits_mapString, assplit, order, assplit.Name)
}

// Unstage removes assplit off the model stage
func (assplit *AsSplit) Unstage(stage *Stage) *AsSplit {
	__gong__unstage(stage.AsSplits, stage.AsSplits_mapString, assplit, assplit.Name)
	return assplit
}

// UnstageVoid removes assplit off the model stage
func (assplit *AsSplit) UnstageVoid(stage *Stage) {
	assplit.Unstage(stage)
}

func (assplit *AsSplit) StageVoid(stage *Stage) {
	assplit.Stage(stage)
}

// for satisfaction of GongStruct interface
func (assplit *AsSplit) GetName() (res string) {
	if assplit == nil {
		return ""
	}
	return assplit.Name
}

// for satisfaction of GongStruct interface
func (assplit *AsSplit) SetName(name string) {
	assplit.Name = name
}

// Stage puts assplitarea to the model stage
func (assplitarea *AsSplitArea) Stage(stage *Stage) *AsSplitArea {
	__gong__stage(stage.AsSplitAreas, stage.AsSplitArea_stagedOrder, stage.AsSplitArea_orderStaged, &stage.AsSplitAreaOrder, stage.AsSplitAreas_mapString, assplitarea, assplitarea.Name)
	return assplitarea
}

// StagePreserveOrder puts assplitarea to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AsSplitAreaOrder
// - update stage.AsSplitAreaOrder accordingly
func (assplitarea *AsSplitArea) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AsSplitAreas, stage.AsSplitArea_stagedOrder, stage.AsSplitArea_orderStaged, &stage.AsSplitAreaOrder, stage.AsSplitAreas_mapString, assplitarea, order, assplitarea.Name)
}

// Unstage removes assplitarea off the model stage
func (assplitarea *AsSplitArea) Unstage(stage *Stage) *AsSplitArea {
	__gong__unstage(stage.AsSplitAreas, stage.AsSplitAreas_mapString, assplitarea, assplitarea.Name)
	return assplitarea
}

// UnstageVoid removes assplitarea off the model stage
func (assplitarea *AsSplitArea) UnstageVoid(stage *Stage) {
	assplitarea.Unstage(stage)
}

func (assplitarea *AsSplitArea) StageVoid(stage *Stage) {
	assplitarea.Stage(stage)
}

// for satisfaction of GongStruct interface
func (assplitarea *AsSplitArea) GetName() (res string) {
	if assplitarea == nil {
		return ""
	}
	return assplitarea.Name
}

// for satisfaction of GongStruct interface
func (assplitarea *AsSplitArea) SetName(name string) {
	assplitarea.Name = name
}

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

// Stage puts cesium to the model stage
func (cesium *Cesium) Stage(stage *Stage) *Cesium {
	__gong__stage(stage.Cesiums, stage.Cesium_stagedOrder, stage.Cesium_orderStaged, &stage.CesiumOrder, stage.Cesiums_mapString, cesium, cesium.Name)
	return cesium
}

// StagePreserveOrder puts cesium to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CesiumOrder
// - update stage.CesiumOrder accordingly
func (cesium *Cesium) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Cesiums, stage.Cesium_stagedOrder, stage.Cesium_orderStaged, &stage.CesiumOrder, stage.Cesiums_mapString, cesium, order, cesium.Name)
}

// Unstage removes cesium off the model stage
func (cesium *Cesium) Unstage(stage *Stage) *Cesium {
	__gong__unstage(stage.Cesiums, stage.Cesiums_mapString, cesium, cesium.Name)
	return cesium
}

// UnstageVoid removes cesium off the model stage
func (cesium *Cesium) UnstageVoid(stage *Stage) {
	cesium.Unstage(stage)
}

func (cesium *Cesium) StageVoid(stage *Stage) {
	cesium.Stage(stage)
}

// for satisfaction of GongStruct interface
func (cesium *Cesium) GetName() (res string) {
	if cesium == nil {
		return ""
	}
	return cesium.Name
}

// for satisfaction of GongStruct interface
func (cesium *Cesium) SetName(name string) {
	cesium.Name = name
}

// Stage puts cursor to the model stage
func (cursor *Cursor) Stage(stage *Stage) *Cursor {
	__gong__stage(stage.Cursors, stage.Cursor_stagedOrder, stage.Cursor_orderStaged, &stage.CursorOrder, stage.Cursors_mapString, cursor, cursor.Name)
	return cursor
}

// StagePreserveOrder puts cursor to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CursorOrder
// - update stage.CursorOrder accordingly
func (cursor *Cursor) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Cursors, stage.Cursor_stagedOrder, stage.Cursor_orderStaged, &stage.CursorOrder, stage.Cursors_mapString, cursor, order, cursor.Name)
}

// Unstage removes cursor off the model stage
func (cursor *Cursor) Unstage(stage *Stage) *Cursor {
	__gong__unstage(stage.Cursors, stage.Cursors_mapString, cursor, cursor.Name)
	return cursor
}

// UnstageVoid removes cursor off the model stage
func (cursor *Cursor) UnstageVoid(stage *Stage) {
	cursor.Unstage(stage)
}

func (cursor *Cursor) StageVoid(stage *Stage) {
	cursor.Stage(stage)
}

// for satisfaction of GongStruct interface
func (cursor *Cursor) GetName() (res string) {
	if cursor == nil {
		return ""
	}
	return cursor.Name
}

// for satisfaction of GongStruct interface
func (cursor *Cursor) SetName(name string) {
	cursor.Name = name
}

// Stage puts favicon to the model stage
func (favicon *FavIcon) Stage(stage *Stage) *FavIcon {
	__gong__stage(stage.FavIcons, stage.FavIcon_stagedOrder, stage.FavIcon_orderStaged, &stage.FavIconOrder, stage.FavIcons_mapString, favicon, favicon.Name)
	return favicon
}

// StagePreserveOrder puts favicon to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FavIconOrder
// - update stage.FavIconOrder accordingly
func (favicon *FavIcon) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.FavIcons, stage.FavIcon_stagedOrder, stage.FavIcon_orderStaged, &stage.FavIconOrder, stage.FavIcons_mapString, favicon, order, favicon.Name)
}

// Unstage removes favicon off the model stage
func (favicon *FavIcon) Unstage(stage *Stage) *FavIcon {
	__gong__unstage(stage.FavIcons, stage.FavIcons_mapString, favicon, favicon.Name)
	return favicon
}

// UnstageVoid removes favicon off the model stage
func (favicon *FavIcon) UnstageVoid(stage *Stage) {
	favicon.Unstage(stage)
}

func (favicon *FavIcon) StageVoid(stage *Stage) {
	favicon.Stage(stage)
}

// for satisfaction of GongStruct interface
func (favicon *FavIcon) GetName() (res string) {
	if favicon == nil {
		return ""
	}
	return favicon.Name
}

// for satisfaction of GongStruct interface
func (favicon *FavIcon) SetName(name string) {
	favicon.Name = name
}

// Stage puts form to the model stage
func (form *Form) Stage(stage *Stage) *Form {
	__gong__stage(stage.Forms, stage.Form_stagedOrder, stage.Form_orderStaged, &stage.FormOrder, stage.Forms_mapString, form, form.Name)
	return form
}

// StagePreserveOrder puts form to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.FormOrder
// - update stage.FormOrder accordingly
func (form *Form) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Forms, stage.Form_stagedOrder, stage.Form_orderStaged, &stage.FormOrder, stage.Forms_mapString, form, order, form.Name)
}

// Unstage removes form off the model stage
func (form *Form) Unstage(stage *Stage) *Form {
	__gong__unstage(stage.Forms, stage.Forms_mapString, form, form.Name)
	return form
}

// UnstageVoid removes form off the model stage
func (form *Form) UnstageVoid(stage *Stage) {
	form.Unstage(stage)
}

func (form *Form) StageVoid(stage *Stage) {
	form.Stage(stage)
}

// for satisfaction of GongStruct interface
func (form *Form) GetName() (res string) {
	if form == nil {
		return ""
	}
	return form.Name
}

// for satisfaction of GongStruct interface
func (form *Form) SetName(name string) {
	form.Name = name
}

// Stage puts load to the model stage
func (load *Load) Stage(stage *Stage) *Load {
	__gong__stage(stage.Loads, stage.Load_stagedOrder, stage.Load_orderStaged, &stage.LoadOrder, stage.Loads_mapString, load, load.Name)
	return load
}

// StagePreserveOrder puts load to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LoadOrder
// - update stage.LoadOrder accordingly
func (load *Load) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Loads, stage.Load_stagedOrder, stage.Load_orderStaged, &stage.LoadOrder, stage.Loads_mapString, load, order, load.Name)
}

// Unstage removes load off the model stage
func (load *Load) Unstage(stage *Stage) *Load {
	__gong__unstage(stage.Loads, stage.Loads_mapString, load, load.Name)
	return load
}

// UnstageVoid removes load off the model stage
func (load *Load) UnstageVoid(stage *Stage) {
	load.Unstage(stage)
}

func (load *Load) StageVoid(stage *Stage) {
	load.Stage(stage)
}

// for satisfaction of GongStruct interface
func (load *Load) GetName() (res string) {
	if load == nil {
		return ""
	}
	return load.Name
}

// for satisfaction of GongStruct interface
func (load *Load) SetName(name string) {
	load.Name = name
}

// Stage puts logoontheleft to the model stage
func (logoontheleft *LogoOnTheLeft) Stage(stage *Stage) *LogoOnTheLeft {
	__gong__stage(stage.LogoOnTheLefts, stage.LogoOnTheLeft_stagedOrder, stage.LogoOnTheLeft_orderStaged, &stage.LogoOnTheLeftOrder, stage.LogoOnTheLefts_mapString, logoontheleft, logoontheleft.Name)
	return logoontheleft
}

// StagePreserveOrder puts logoontheleft to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LogoOnTheLeftOrder
// - update stage.LogoOnTheLeftOrder accordingly
func (logoontheleft *LogoOnTheLeft) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.LogoOnTheLefts, stage.LogoOnTheLeft_stagedOrder, stage.LogoOnTheLeft_orderStaged, &stage.LogoOnTheLeftOrder, stage.LogoOnTheLefts_mapString, logoontheleft, order, logoontheleft.Name)
}

// Unstage removes logoontheleft off the model stage
func (logoontheleft *LogoOnTheLeft) Unstage(stage *Stage) *LogoOnTheLeft {
	__gong__unstage(stage.LogoOnTheLefts, stage.LogoOnTheLefts_mapString, logoontheleft, logoontheleft.Name)
	return logoontheleft
}

// UnstageVoid removes logoontheleft off the model stage
func (logoontheleft *LogoOnTheLeft) UnstageVoid(stage *Stage) {
	logoontheleft.Unstage(stage)
}

func (logoontheleft *LogoOnTheLeft) StageVoid(stage *Stage) {
	logoontheleft.Stage(stage)
}

// for satisfaction of GongStruct interface
func (logoontheleft *LogoOnTheLeft) GetName() (res string) {
	if logoontheleft == nil {
		return ""
	}
	return logoontheleft.Name
}

// for satisfaction of GongStruct interface
func (logoontheleft *LogoOnTheLeft) SetName(name string) {
	logoontheleft.Name = name
}

// Stage puts logoontheright to the model stage
func (logoontheright *LogoOnTheRight) Stage(stage *Stage) *LogoOnTheRight {
	__gong__stage(stage.LogoOnTheRights, stage.LogoOnTheRight_stagedOrder, stage.LogoOnTheRight_orderStaged, &stage.LogoOnTheRightOrder, stage.LogoOnTheRights_mapString, logoontheright, logoontheright.Name)
	return logoontheright
}

// StagePreserveOrder puts logoontheright to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LogoOnTheRightOrder
// - update stage.LogoOnTheRightOrder accordingly
func (logoontheright *LogoOnTheRight) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.LogoOnTheRights, stage.LogoOnTheRight_stagedOrder, stage.LogoOnTheRight_orderStaged, &stage.LogoOnTheRightOrder, stage.LogoOnTheRights_mapString, logoontheright, order, logoontheright.Name)
}

// Unstage removes logoontheright off the model stage
func (logoontheright *LogoOnTheRight) Unstage(stage *Stage) *LogoOnTheRight {
	__gong__unstage(stage.LogoOnTheRights, stage.LogoOnTheRights_mapString, logoontheright, logoontheright.Name)
	return logoontheright
}

// UnstageVoid removes logoontheright off the model stage
func (logoontheright *LogoOnTheRight) UnstageVoid(stage *Stage) {
	logoontheright.Unstage(stage)
}

func (logoontheright *LogoOnTheRight) StageVoid(stage *Stage) {
	logoontheright.Stage(stage)
}

// for satisfaction of GongStruct interface
func (logoontheright *LogoOnTheRight) GetName() (res string) {
	if logoontheright == nil {
		return ""
	}
	return logoontheright.Name
}

// for satisfaction of GongStruct interface
func (logoontheright *LogoOnTheRight) SetName(name string) {
	logoontheright.Name = name
}

// Stage puts maplibre to the model stage
func (maplibre *Maplibre) Stage(stage *Stage) *Maplibre {
	__gong__stage(stage.Maplibres, stage.Maplibre_stagedOrder, stage.Maplibre_orderStaged, &stage.MaplibreOrder, stage.Maplibres_mapString, maplibre, maplibre.Name)
	return maplibre
}

// StagePreserveOrder puts maplibre to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.MaplibreOrder
// - update stage.MaplibreOrder accordingly
func (maplibre *Maplibre) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Maplibres, stage.Maplibre_stagedOrder, stage.Maplibre_orderStaged, &stage.MaplibreOrder, stage.Maplibres_mapString, maplibre, order, maplibre.Name)
}

// Unstage removes maplibre off the model stage
func (maplibre *Maplibre) Unstage(stage *Stage) *Maplibre {
	__gong__unstage(stage.Maplibres, stage.Maplibres_mapString, maplibre, maplibre.Name)
	return maplibre
}

// UnstageVoid removes maplibre off the model stage
func (maplibre *Maplibre) UnstageVoid(stage *Stage) {
	maplibre.Unstage(stage)
}

func (maplibre *Maplibre) StageVoid(stage *Stage) {
	maplibre.Stage(stage)
}

// for satisfaction of GongStruct interface
func (maplibre *Maplibre) GetName() (res string) {
	if maplibre == nil {
		return ""
	}
	return maplibre.Name
}

// for satisfaction of GongStruct interface
func (maplibre *Maplibre) SetName(name string) {
	maplibre.Name = name
}

// Stage puts markdown to the model stage
func (markdown *Markdown) Stage(stage *Stage) *Markdown {
	__gong__stage(stage.Markdowns, stage.Markdown_stagedOrder, stage.Markdown_orderStaged, &stage.MarkdownOrder, stage.Markdowns_mapString, markdown, markdown.Name)
	return markdown
}

// StagePreserveOrder puts markdown to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.MarkdownOrder
// - update stage.MarkdownOrder accordingly
func (markdown *Markdown) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Markdowns, stage.Markdown_stagedOrder, stage.Markdown_orderStaged, &stage.MarkdownOrder, stage.Markdowns_mapString, markdown, order, markdown.Name)
}

// Unstage removes markdown off the model stage
func (markdown *Markdown) Unstage(stage *Stage) *Markdown {
	__gong__unstage(stage.Markdowns, stage.Markdowns_mapString, markdown, markdown.Name)
	return markdown
}

// UnstageVoid removes markdown off the model stage
func (markdown *Markdown) UnstageVoid(stage *Stage) {
	markdown.Unstage(stage)
}

func (markdown *Markdown) StageVoid(stage *Stage) {
	markdown.Stage(stage)
}

// for satisfaction of GongStruct interface
func (markdown *Markdown) GetName() (res string) {
	if markdown == nil {
		return ""
	}
	return markdown.Name
}

// for satisfaction of GongStruct interface
func (markdown *Markdown) SetName(name string) {
	markdown.Name = name
}

// Stage puts split to the model stage
func (split *Split) Stage(stage *Stage) *Split {
	__gong__stage(stage.Splits, stage.Split_stagedOrder, stage.Split_orderStaged, &stage.SplitOrder, stage.Splits_mapString, split, split.Name)
	return split
}

// StagePreserveOrder puts split to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SplitOrder
// - update stage.SplitOrder accordingly
func (split *Split) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Splits, stage.Split_stagedOrder, stage.Split_orderStaged, &stage.SplitOrder, stage.Splits_mapString, split, order, split.Name)
}

// Unstage removes split off the model stage
func (split *Split) Unstage(stage *Stage) *Split {
	__gong__unstage(stage.Splits, stage.Splits_mapString, split, split.Name)
	return split
}

// UnstageVoid removes split off the model stage
func (split *Split) UnstageVoid(stage *Stage) {
	split.Unstage(stage)
}

func (split *Split) StageVoid(stage *Stage) {
	split.Stage(stage)
}

// for satisfaction of GongStruct interface
func (split *Split) GetName() (res string) {
	if split == nil {
		return ""
	}
	return split.Name
}

// for satisfaction of GongStruct interface
func (split *Split) SetName(name string) {
	split.Name = name
}

// Stage puts svg to the model stage
func (svg *Svg) Stage(stage *Stage) *Svg {
	__gong__stage(stage.Svgs, stage.Svg_stagedOrder, stage.Svg_orderStaged, &stage.SvgOrder, stage.Svgs_mapString, svg, svg.Name)
	return svg
}

// StagePreserveOrder puts svg to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SvgOrder
// - update stage.SvgOrder accordingly
func (svg *Svg) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Svgs, stage.Svg_stagedOrder, stage.Svg_orderStaged, &stage.SvgOrder, stage.Svgs_mapString, svg, order, svg.Name)
}

// Unstage removes svg off the model stage
func (svg *Svg) Unstage(stage *Stage) *Svg {
	__gong__unstage(stage.Svgs, stage.Svgs_mapString, svg, svg.Name)
	return svg
}

// UnstageVoid removes svg off the model stage
func (svg *Svg) UnstageVoid(stage *Stage) {
	svg.Unstage(stage)
}

func (svg *Svg) StageVoid(stage *Stage) {
	svg.Stage(stage)
}

// for satisfaction of GongStruct interface
func (svg *Svg) GetName() (res string) {
	if svg == nil {
		return ""
	}
	return svg.Name
}

// for satisfaction of GongStruct interface
func (svg *Svg) SetName(name string) {
	svg.Name = name
}

// Stage puts table to the model stage
func (table *Table) Stage(stage *Stage) *Table {
	__gong__stage(stage.Tables, stage.Table_stagedOrder, stage.Table_orderStaged, &stage.TableOrder, stage.Tables_mapString, table, table.Name)
	return table
}

// StagePreserveOrder puts table to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.TableOrder
// - update stage.TableOrder accordingly
func (table *Table) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Tables, stage.Table_stagedOrder, stage.Table_orderStaged, &stage.TableOrder, stage.Tables_mapString, table, order, table.Name)
}

// Unstage removes table off the model stage
func (table *Table) Unstage(stage *Stage) *Table {
	__gong__unstage(stage.Tables, stage.Tables_mapString, table, table.Name)
	return table
}

// UnstageVoid removes table off the model stage
func (table *Table) UnstageVoid(stage *Stage) {
	table.Unstage(stage)
}

func (table *Table) StageVoid(stage *Stage) {
	table.Stage(stage)
}

// for satisfaction of GongStruct interface
func (table *Table) GetName() (res string) {
	if table == nil {
		return ""
	}
	return table.Name
}

// for satisfaction of GongStruct interface
func (table *Table) SetName(name string) {
	table.Name = name
}

// Stage puts threejs to the model stage
func (threejs *Threejs) Stage(stage *Stage) *Threejs {
	__gong__stage(stage.Threejss, stage.Threejs_stagedOrder, stage.Threejs_orderStaged, &stage.ThreejsOrder, stage.Threejss_mapString, threejs, threejs.Name)
	return threejs
}

// StagePreserveOrder puts threejs to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ThreejsOrder
// - update stage.ThreejsOrder accordingly
func (threejs *Threejs) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Threejss, stage.Threejs_stagedOrder, stage.Threejs_orderStaged, &stage.ThreejsOrder, stage.Threejss_mapString, threejs, order, threejs.Name)
}

// Unstage removes threejs off the model stage
func (threejs *Threejs) Unstage(stage *Stage) *Threejs {
	__gong__unstage(stage.Threejss, stage.Threejss_mapString, threejs, threejs.Name)
	return threejs
}

// UnstageVoid removes threejs off the model stage
func (threejs *Threejs) UnstageVoid(stage *Stage) {
	threejs.Unstage(stage)
}

func (threejs *Threejs) StageVoid(stage *Stage) {
	threejs.Stage(stage)
}

// for satisfaction of GongStruct interface
func (threejs *Threejs) GetName() (res string) {
	if threejs == nil {
		return ""
	}
	return threejs.Name
}

// for satisfaction of GongStruct interface
func (threejs *Threejs) SetName(name string) {
	threejs.Name = name
}

// Stage puts title to the model stage
func (title *Title) Stage(stage *Stage) *Title {
	__gong__stage(stage.Titles, stage.Title_stagedOrder, stage.Title_orderStaged, &stage.TitleOrder, stage.Titles_mapString, title, title.Name)
	return title
}

// StagePreserveOrder puts title to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.TitleOrder
// - update stage.TitleOrder accordingly
func (title *Title) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Titles, stage.Title_stagedOrder, stage.Title_orderStaged, &stage.TitleOrder, stage.Titles_mapString, title, order, title.Name)
}

// Unstage removes title off the model stage
func (title *Title) Unstage(stage *Stage) *Title {
	__gong__unstage(stage.Titles, stage.Titles_mapString, title, title.Name)
	return title
}

// UnstageVoid removes title off the model stage
func (title *Title) UnstageVoid(stage *Stage) {
	title.Unstage(stage)
}

func (title *Title) StageVoid(stage *Stage) {
	title.Stage(stage)
}

// for satisfaction of GongStruct interface
func (title *Title) GetName() (res string) {
	if title == nil {
		return ""
	}
	return title.Name
}

// for satisfaction of GongStruct interface
func (title *Title) SetName(name string) {
	title.Name = name
}

// Stage puts tone to the model stage
func (tone *Tone) Stage(stage *Stage) *Tone {
	__gong__stage(stage.Tones, stage.Tone_stagedOrder, stage.Tone_orderStaged, &stage.ToneOrder, stage.Tones_mapString, tone, tone.Name)
	return tone
}

// StagePreserveOrder puts tone to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ToneOrder
// - update stage.ToneOrder accordingly
func (tone *Tone) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Tones, stage.Tone_stagedOrder, stage.Tone_orderStaged, &stage.ToneOrder, stage.Tones_mapString, tone, order, tone.Name)
}

// Unstage removes tone off the model stage
func (tone *Tone) Unstage(stage *Stage) *Tone {
	__gong__unstage(stage.Tones, stage.Tones_mapString, tone, tone.Name)
	return tone
}

// UnstageVoid removes tone off the model stage
func (tone *Tone) UnstageVoid(stage *Stage) {
	tone.Unstage(stage)
}

func (tone *Tone) StageVoid(stage *Stage) {
	tone.Stage(stage)
}

// for satisfaction of GongStruct interface
func (tone *Tone) GetName() (res string) {
	if tone == nil {
		return ""
	}
	return tone.Name
}

// for satisfaction of GongStruct interface
func (tone *Tone) SetName(name string) {
	tone.Name = name
}

// Stage puts tree to the model stage
func (tree *Tree) Stage(stage *Stage) *Tree {
	__gong__stage(stage.Trees, stage.Tree_stagedOrder, stage.Tree_orderStaged, &stage.TreeOrder, stage.Trees_mapString, tree, tree.Name)
	return tree
}

// StagePreserveOrder puts tree to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.TreeOrder
// - update stage.TreeOrder accordingly
func (tree *Tree) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Trees, stage.Tree_stagedOrder, stage.Tree_orderStaged, &stage.TreeOrder, stage.Trees_mapString, tree, order, tree.Name)
}

// Unstage removes tree off the model stage
func (tree *Tree) Unstage(stage *Stage) *Tree {
	__gong__unstage(stage.Trees, stage.Trees_mapString, tree, tree.Name)
	return tree
}

// UnstageVoid removes tree off the model stage
func (tree *Tree) UnstageVoid(stage *Stage) {
	tree.Unstage(stage)
}

func (tree *Tree) StageVoid(stage *Stage) {
	tree.Stage(stage)
}

// for satisfaction of GongStruct interface
func (tree *Tree) GetName() (res string) {
	if tree == nil {
		return ""
	}
	return tree.Name
}

// for satisfaction of GongStruct interface
func (tree *Tree) SetName(name string) {
	tree.Name = name
}

// Stage puts view to the model stage
func (view *View) Stage(stage *Stage) *View {
	__gong__stage(stage.Views, stage.View_stagedOrder, stage.View_orderStaged, &stage.ViewOrder, stage.Views_mapString, view, view.Name)
	return view
}

// StagePreserveOrder puts view to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ViewOrder
// - update stage.ViewOrder accordingly
func (view *View) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Views, stage.View_stagedOrder, stage.View_orderStaged, &stage.ViewOrder, stage.Views_mapString, view, order, view.Name)
}

// Unstage removes view off the model stage
func (view *View) Unstage(stage *Stage) *View {
	__gong__unstage(stage.Views, stage.Views_mapString, view, view.Name)
	return view
}

// UnstageVoid removes view off the model stage
func (view *View) UnstageVoid(stage *Stage) {
	view.Unstage(stage)
}

func (view *View) StageVoid(stage *Stage) {
	view.Stage(stage)
}

// for satisfaction of GongStruct interface
func (view *View) GetName() (res string) {
	if view == nil {
		return ""
	}
	return view.Name
}

// for satisfaction of GongStruct interface
func (view *View) SetName(name string) {
	view.Name = name
}

// Stage puts xlsx to the model stage
func (xlsx *Xlsx) Stage(stage *Stage) *Xlsx {
	__gong__stage(stage.Xlsxs, stage.Xlsx_stagedOrder, stage.Xlsx_orderStaged, &stage.XlsxOrder, stage.Xlsxs_mapString, xlsx, xlsx.Name)
	return xlsx
}

// StagePreserveOrder puts xlsx to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.XlsxOrder
// - update stage.XlsxOrder accordingly
func (xlsx *Xlsx) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Xlsxs, stage.Xlsx_stagedOrder, stage.Xlsx_orderStaged, &stage.XlsxOrder, stage.Xlsxs_mapString, xlsx, order, xlsx.Name)
}

// Unstage removes xlsx off the model stage
func (xlsx *Xlsx) Unstage(stage *Stage) *Xlsx {
	__gong__unstage(stage.Xlsxs, stage.Xlsxs_mapString, xlsx, xlsx.Name)
	return xlsx
}

// UnstageVoid removes xlsx off the model stage
func (xlsx *Xlsx) UnstageVoid(stage *Stage) {
	xlsx.Unstage(stage)
}

func (xlsx *Xlsx) StageVoid(stage *Stage) {
	xlsx.Stage(stage)
}

// for satisfaction of GongStruct interface
func (xlsx *Xlsx) GetName() (res string) {
	if xlsx == nil {
		return ""
	}
	return xlsx.Name
}

// for satisfaction of GongStruct interface
func (xlsx *Xlsx) SetName(name string) {
	xlsx.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.AsSplits, &stage.AsSplits_mapString, &stage.AsSplit_stagedOrder, &stage.AsSplitOrder)

	__gong__resetStageType(&stage.AsSplitAreas, &stage.AsSplitAreas_mapString, &stage.AsSplitArea_stagedOrder, &stage.AsSplitAreaOrder)

	__gong__resetStageType(&stage.Buttons, &stage.Buttons_mapString, &stage.Button_stagedOrder, &stage.ButtonOrder)

	__gong__resetStageType(&stage.Cesiums, &stage.Cesiums_mapString, &stage.Cesium_stagedOrder, &stage.CesiumOrder)

	__gong__resetStageType(&stage.Cursors, &stage.Cursors_mapString, &stage.Cursor_stagedOrder, &stage.CursorOrder)

	__gong__resetStageType(&stage.FavIcons, &stage.FavIcons_mapString, &stage.FavIcon_stagedOrder, &stage.FavIconOrder)

	__gong__resetStageType(&stage.Forms, &stage.Forms_mapString, &stage.Form_stagedOrder, &stage.FormOrder)

	__gong__resetStageType(&stage.Loads, &stage.Loads_mapString, &stage.Load_stagedOrder, &stage.LoadOrder)

	__gong__resetStageType(&stage.LogoOnTheLefts, &stage.LogoOnTheLefts_mapString, &stage.LogoOnTheLeft_stagedOrder, &stage.LogoOnTheLeftOrder)

	__gong__resetStageType(&stage.LogoOnTheRights, &stage.LogoOnTheRights_mapString, &stage.LogoOnTheRight_stagedOrder, &stage.LogoOnTheRightOrder)

	__gong__resetStageType(&stage.Maplibres, &stage.Maplibres_mapString, &stage.Maplibre_stagedOrder, &stage.MaplibreOrder)

	__gong__resetStageType(&stage.Markdowns, &stage.Markdowns_mapString, &stage.Markdown_stagedOrder, &stage.MarkdownOrder)

	__gong__resetStageType(&stage.Splits, &stage.Splits_mapString, &stage.Split_stagedOrder, &stage.SplitOrder)

	__gong__resetStageType(&stage.Svgs, &stage.Svgs_mapString, &stage.Svg_stagedOrder, &stage.SvgOrder)

	__gong__resetStageType(&stage.Tables, &stage.Tables_mapString, &stage.Table_stagedOrder, &stage.TableOrder)

	__gong__resetStageType(&stage.Threejss, &stage.Threejss_mapString, &stage.Threejs_stagedOrder, &stage.ThreejsOrder)

	__gong__resetStageType(&stage.Titles, &stage.Titles_mapString, &stage.Title_stagedOrder, &stage.TitleOrder)

	__gong__resetStageType(&stage.Tones, &stage.Tones_mapString, &stage.Tone_stagedOrder, &stage.ToneOrder)

	__gong__resetStageType(&stage.Trees, &stage.Trees_mapString, &stage.Tree_stagedOrder, &stage.TreeOrder)

	__gong__resetStageType(&stage.Views, &stage.Views_mapString, &stage.View_stagedOrder, &stage.ViewOrder)

	__gong__resetStageType(&stage.Xlsxs, &stage.Xlsxs_mapString, &stage.Xlsx_stagedOrder, &stage.XlsxOrder)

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
	case *AsSplit:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *AsSplitArea:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Button:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Cesium:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Cursor:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *FavIcon:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Form:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Load:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *LogoOnTheLeft:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *LogoOnTheRight:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Maplibre:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Markdown:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Split:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Svg:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Table:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Threejs:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Title:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Tone:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Tree:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *View:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Xlsx:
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
func (AsSplit) GongGetAssociationName() any {
	return &AsSplit{
			AsSplitAreas: []*AsSplitArea{{Name: "AsSplitAreas"}},
	}
}

func (AsSplitArea) GongGetAssociationName() any {
	return &AsSplitArea{
			AsSplit: &AsSplit{Name: "AsSplit"},
			Button: &Button{Name: "Button"},
			Cesium: &Cesium{Name: "Cesium"},
			Cursor: &Cursor{Name: "Cursor"},
			Form: &Form{Name: "Form"},
			Load: &Load{Name: "Load"},
			Maplibre: &Maplibre{Name: "Maplibre"},
			Markdown: &Markdown{Name: "Markdown"},
			Split: &Split{Name: "Split"},
			Svg: &Svg{Name: "Svg"},
			Table: &Table{Name: "Table"},
			Tone: &Tone{Name: "Tone"},
			Tree: &Tree{Name: "Tree"},
			Threejs: &Threejs{Name: "Threejs"},
			Xlsx: &Xlsx{Name: "Xlsx"},
	}
}

func (Button) GongGetAssociationName() any {
	return &Button{
	}
}

func (Cesium) GongGetAssociationName() any {
	return &Cesium{
	}
}

func (Cursor) GongGetAssociationName() any {
	return &Cursor{
	}
}

func (FavIcon) GongGetAssociationName() any {
	return &FavIcon{
	}
}

func (Form) GongGetAssociationName() any {
	return &Form{
	}
}

func (Load) GongGetAssociationName() any {
	return &Load{
	}
}

func (LogoOnTheLeft) GongGetAssociationName() any {
	return &LogoOnTheLeft{
	}
}

func (LogoOnTheRight) GongGetAssociationName() any {
	return &LogoOnTheRight{
	}
}

func (Maplibre) GongGetAssociationName() any {
	return &Maplibre{
	}
}

func (Markdown) GongGetAssociationName() any {
	return &Markdown{
	}
}

func (Split) GongGetAssociationName() any {
	return &Split{
	}
}

func (Svg) GongGetAssociationName() any {
	return &Svg{
	}
}

func (Table) GongGetAssociationName() any {
	return &Table{
	}
}

func (Threejs) GongGetAssociationName() any {
	return &Threejs{
	}
}

func (Title) GongGetAssociationName() any {
	return &Title{
	}
}

func (Tone) GongGetAssociationName() any {
	return &Tone{
	}
}

func (Tree) GongGetAssociationName() any {
	return &Tree{
	}
}

func (View) GongGetAssociationName() any {
	return &View{
			RootAsSplitAreas: []*AsSplitArea{{Name: "RootAsSplitAreas"}},
	}
}

func (Xlsx) GongGetAssociationName() any {
	return &Xlsx{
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
	// reverse maps of direct associations of AsSplit
	case AsSplit:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of AsSplitArea
	case AsSplitArea:
		switch fieldname {
		// insertion point for per direct association field
		case "AsSplit":
			res := make(map[*AsSplit][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.AsSplit != nil {
					assplit_ := assplitarea.AsSplit
					var assplitareas []*AsSplitArea
					_, ok := res[assplit_]
					if ok {
						assplitareas = res[assplit_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[assplit_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Button":
			res := make(map[*Button][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Button != nil {
					button_ := assplitarea.Button
					var assplitareas []*AsSplitArea
					_, ok := res[button_]
					if ok {
						assplitareas = res[button_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[button_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Cesium":
			res := make(map[*Cesium][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Cesium != nil {
					cesium_ := assplitarea.Cesium
					var assplitareas []*AsSplitArea
					_, ok := res[cesium_]
					if ok {
						assplitareas = res[cesium_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[cesium_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Cursor":
			res := make(map[*Cursor][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Cursor != nil {
					cursor_ := assplitarea.Cursor
					var assplitareas []*AsSplitArea
					_, ok := res[cursor_]
					if ok {
						assplitareas = res[cursor_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[cursor_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Form":
			res := make(map[*Form][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Form != nil {
					form_ := assplitarea.Form
					var assplitareas []*AsSplitArea
					_, ok := res[form_]
					if ok {
						assplitareas = res[form_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[form_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Load":
			res := make(map[*Load][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Load != nil {
					load_ := assplitarea.Load
					var assplitareas []*AsSplitArea
					_, ok := res[load_]
					if ok {
						assplitareas = res[load_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[load_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Maplibre":
			res := make(map[*Maplibre][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Maplibre != nil {
					maplibre_ := assplitarea.Maplibre
					var assplitareas []*AsSplitArea
					_, ok := res[maplibre_]
					if ok {
						assplitareas = res[maplibre_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[maplibre_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Markdown":
			res := make(map[*Markdown][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Markdown != nil {
					markdown_ := assplitarea.Markdown
					var assplitareas []*AsSplitArea
					_, ok := res[markdown_]
					if ok {
						assplitareas = res[markdown_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[markdown_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Split":
			res := make(map[*Split][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Split != nil {
					split_ := assplitarea.Split
					var assplitareas []*AsSplitArea
					_, ok := res[split_]
					if ok {
						assplitareas = res[split_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[split_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Svg":
			res := make(map[*Svg][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Svg != nil {
					svg_ := assplitarea.Svg
					var assplitareas []*AsSplitArea
					_, ok := res[svg_]
					if ok {
						assplitareas = res[svg_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[svg_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Table":
			res := make(map[*Table][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Table != nil {
					table_ := assplitarea.Table
					var assplitareas []*AsSplitArea
					_, ok := res[table_]
					if ok {
						assplitareas = res[table_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[table_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Tone":
			res := make(map[*Tone][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Tone != nil {
					tone_ := assplitarea.Tone
					var assplitareas []*AsSplitArea
					_, ok := res[tone_]
					if ok {
						assplitareas = res[tone_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[tone_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Tree":
			res := make(map[*Tree][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Tree != nil {
					tree_ := assplitarea.Tree
					var assplitareas []*AsSplitArea
					_, ok := res[tree_]
					if ok {
						assplitareas = res[tree_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[tree_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Threejs":
			res := make(map[*Threejs][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Threejs != nil {
					threejs_ := assplitarea.Threejs
					var assplitareas []*AsSplitArea
					_, ok := res[threejs_]
					if ok {
						assplitareas = res[threejs_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[threejs_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		case "Xlsx":
			res := make(map[*Xlsx][]*AsSplitArea)
			for assplitarea := range stage.AsSplitAreas {
				if assplitarea.Xlsx != nil {
					xlsx_ := assplitarea.Xlsx
					var assplitareas []*AsSplitArea
					_, ok := res[xlsx_]
					if ok {
						assplitareas = res[xlsx_]
					} else {
						assplitareas = make([]*AsSplitArea, 0)
					}
					assplitareas = append(assplitareas, assplitarea)
					res[xlsx_] = assplitareas
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Button
	case Button:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Cesium
	case Cesium:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Cursor
	case Cursor:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FavIcon
	case FavIcon:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Form
	case Form:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Load
	case Load:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LogoOnTheLeft
	case LogoOnTheLeft:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LogoOnTheRight
	case LogoOnTheRight:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Maplibre
	case Maplibre:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Markdown
	case Markdown:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Split
	case Split:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Svg
	case Svg:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Table
	case Table:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Threejs
	case Threejs:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Title
	case Title:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Tone
	case Tone:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Tree
	case Tree:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of View
	case View:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Xlsx
	case Xlsx:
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
	// reverse maps of direct associations of AsSplit
	case AsSplit:
		switch fieldname {
		// insertion point for per direct association field
		case "AsSplitAreas":
			res := make(map[*AsSplitArea][]*AsSplit)
			for assplit := range stage.AsSplits {
				for _, assplitarea_ := range assplit.AsSplitAreas {
					res[assplitarea_] = append(res[assplitarea_], assplit)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AsSplitArea
	case AsSplitArea:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Button
	case Button:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Cesium
	case Cesium:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Cursor
	case Cursor:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of FavIcon
	case FavIcon:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Form
	case Form:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Load
	case Load:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LogoOnTheLeft
	case LogoOnTheLeft:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LogoOnTheRight
	case LogoOnTheRight:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Maplibre
	case Maplibre:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Markdown
	case Markdown:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Split
	case Split:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Svg
	case Svg:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Table
	case Table:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Threejs
	case Threejs:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Title
	case Title:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Tone
	case Tone:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Tree
	case Tree:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of View
	case View:
		switch fieldname {
		// insertion point for per direct association field
		case "RootAsSplitAreas":
			res := make(map[*AsSplitArea][]*View)
			for view := range stage.Views {
				for _, assplitarea_ := range view.RootAsSplitAreas {
					res[assplitarea_] = append(res[assplitarea_], view)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Xlsx
	case Xlsx:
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
func (*AsSplit) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*AsSplitArea) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "AsSplit",
			Fieldname: "AsSplitAreas",
		},
		{
			GongstructName: "View",
			Fieldname: "RootAsSplitAreas",
		},
	}
}

func (*Button) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Cesium) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Cursor) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*FavIcon) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Form) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Load) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*LogoOnTheLeft) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*LogoOnTheRight) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Maplibre) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Markdown) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Split) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Svg) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Table) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Threejs) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Title) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Tone) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Tree) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*View) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Xlsx) GongGetReverseFields() []GongReverseField {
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
func (assplit *AsSplit) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Direction",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "Direction",
		},
		{
			Name:                 "AsSplitAreas",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AsSplitArea",
		},
		{
			Name:               "IsSizeInPixel",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsWithCustomGutterSize",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "GutterSize",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
	}
	return
}

func (assplitarea *AsSplitArea) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ShowNameInHeader",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Size",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsAny",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "AsSplit",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "AsSplit",
		},
		{
			Name:                 "Button",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Button",
		},
		{
			Name:                 "Cesium",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Cesium",
		},
		{
			Name:                 "Cursor",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Cursor",
		},
		{
			Name:                 "Form",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Form",
		},
		{
			Name:                 "Load",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Load",
		},
		{
			Name:                 "Maplibre",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Maplibre",
		},
		{
			Name:                 "Markdown",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Markdown",
		},
		{
			Name:                 "Split",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Split",
		},
		{
			Name:                 "Svg",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Svg",
		},
		{
			Name:                 "Table",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Table",
		},
		{
			Name:                 "Tone",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Tone",
		},
		{
			Name:                 "Tree",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Tree",
		},
		{
			Name:                 "Threejs",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Threejs",
		},
		{
			Name:                 "Xlsx",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Xlsx",
		},
		{
			Name:               "HasDiv",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "DivStyle",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (button *Button) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (cesium *Cesium) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (cursor *Cursor) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Style",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (favicon *FavIcon) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "SVG",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (form *Form) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (load *Load) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (logoontheleft *LogoOnTheLeft) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "SVG",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (logoontheright *LogoOnTheRight) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeInt,
		},
		{
			Name:               "SVG",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (maplibre *Maplibre) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (markdown *Markdown) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (split *Split) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (svg *Svg) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Style",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (table *Table) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (threejs *Threejs) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (title *Title) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (tone *Tone) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (tree *Tree) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (view *View) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ShowViewName",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "RootAsSplitAreas",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AsSplitArea",
		},
		{
			Name:               "IsSelectedView",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Direction",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "Direction",
		},
		{
			Name:               "IsSecondaryView",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsSizeInPixel",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsWithCustomGutterSize",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "GutterSize",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
	}
	return
}

func (xlsx *Xlsx) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StackName",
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
func (assplit *AsSplit) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = assplit.Name
	case "Direction":
		enum := assplit.Direction
		res.valueString = enum.ToCodeString()
	case "AsSplitAreas":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range assplit.AsSplitAreas {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSizeInPixel":
		res.valueString = fmt.Sprintf("%t", assplit.IsSizeInPixel)
		res.valueBool = assplit.IsSizeInPixel
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsWithCustomGutterSize":
		res.valueString = fmt.Sprintf("%t", assplit.IsWithCustomGutterSize)
		res.valueBool = assplit.IsWithCustomGutterSize
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GutterSize":
		res.valueString = fmt.Sprintf("%f", assplit.GutterSize)
		res.valueFloat = assplit.GutterSize
		res.GongFieldValueType = GongFieldValueTypeFloat
	}
	return
}

func (assplitarea *AsSplitArea) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = assplitarea.Name
	case "ShowNameInHeader":
		res.valueString = fmt.Sprintf("%t", assplitarea.ShowNameInHeader)
		res.valueBool = assplitarea.ShowNameInHeader
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Size":
		res.valueString = fmt.Sprintf("%f", assplitarea.Size)
		res.valueFloat = assplitarea.Size
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsAny":
		res.valueString = fmt.Sprintf("%t", assplitarea.IsAny)
		res.valueBool = assplitarea.IsAny
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AsSplit":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.AsSplit != nil {
			res.valueString = assplitarea.AsSplit.Name
			res.ids = assplitarea.AsSplit.GongGetUUID(stage)
		}
	case "Button":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Button != nil {
			res.valueString = assplitarea.Button.Name
			res.ids = assplitarea.Button.GongGetUUID(stage)
		}
	case "Cesium":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Cesium != nil {
			res.valueString = assplitarea.Cesium.Name
			res.ids = assplitarea.Cesium.GongGetUUID(stage)
		}
	case "Cursor":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Cursor != nil {
			res.valueString = assplitarea.Cursor.Name
			res.ids = assplitarea.Cursor.GongGetUUID(stage)
		}
	case "Form":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Form != nil {
			res.valueString = assplitarea.Form.Name
			res.ids = assplitarea.Form.GongGetUUID(stage)
		}
	case "Load":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Load != nil {
			res.valueString = assplitarea.Load.Name
			res.ids = assplitarea.Load.GongGetUUID(stage)
		}
	case "Maplibre":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Maplibre != nil {
			res.valueString = assplitarea.Maplibre.Name
			res.ids = assplitarea.Maplibre.GongGetUUID(stage)
		}
	case "Markdown":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Markdown != nil {
			res.valueString = assplitarea.Markdown.Name
			res.ids = assplitarea.Markdown.GongGetUUID(stage)
		}
	case "Split":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Split != nil {
			res.valueString = assplitarea.Split.Name
			res.ids = assplitarea.Split.GongGetUUID(stage)
		}
	case "Svg":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Svg != nil {
			res.valueString = assplitarea.Svg.Name
			res.ids = assplitarea.Svg.GongGetUUID(stage)
		}
	case "Table":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Table != nil {
			res.valueString = assplitarea.Table.Name
			res.ids = assplitarea.Table.GongGetUUID(stage)
		}
	case "Tone":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Tone != nil {
			res.valueString = assplitarea.Tone.Name
			res.ids = assplitarea.Tone.GongGetUUID(stage)
		}
	case "Tree":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Tree != nil {
			res.valueString = assplitarea.Tree.Name
			res.ids = assplitarea.Tree.GongGetUUID(stage)
		}
	case "Threejs":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Threejs != nil {
			res.valueString = assplitarea.Threejs.Name
			res.ids = assplitarea.Threejs.GongGetUUID(stage)
		}
	case "Xlsx":
		res.GongFieldValueType = GongFieldValueTypePointer
		if assplitarea.Xlsx != nil {
			res.valueString = assplitarea.Xlsx.Name
			res.ids = assplitarea.Xlsx.GongGetUUID(stage)
		}
	case "HasDiv":
		res.valueString = fmt.Sprintf("%t", assplitarea.HasDiv)
		res.valueBool = assplitarea.HasDiv
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DivStyle":
		res.valueString = assplitarea.DivStyle
	}
	return
}

func (button *Button) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = button.Name
	case "StackName":
		res.valueString = button.StackName
	}
	return
}

func (cesium *Cesium) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = cesium.Name
	case "StackName":
		res.valueString = cesium.StackName
	}
	return
}

func (cursor *Cursor) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = cursor.Name
	case "StackName":
		res.valueString = cursor.StackName
	case "Style":
		res.valueString = cursor.Style
	}
	return
}

func (favicon *FavIcon) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = favicon.Name
	case "SVG":
		res.valueString = favicon.SVG
	}
	return
}

func (form *Form) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = form.Name
	case "StackName":
		res.valueString = form.StackName
	}
	return
}

func (load *Load) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = load.Name
	case "StackName":
		res.valueString = load.StackName
	}
	return
}

func (logoontheleft *LogoOnTheLeft) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = logoontheleft.Name
	case "Width":
		res.valueString = fmt.Sprintf("%d", logoontheleft.Width)
		res.valueInt = logoontheleft.Width
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Height":
		res.valueString = fmt.Sprintf("%d", logoontheleft.Height)
		res.valueInt = logoontheleft.Height
		res.GongFieldValueType = GongFieldValueTypeInt
	case "SVG":
		res.valueString = logoontheleft.SVG
	}
	return
}

func (logoontheright *LogoOnTheRight) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = logoontheright.Name
	case "Width":
		res.valueString = fmt.Sprintf("%d", logoontheright.Width)
		res.valueInt = logoontheright.Width
		res.GongFieldValueType = GongFieldValueTypeInt
	case "Height":
		res.valueString = fmt.Sprintf("%d", logoontheright.Height)
		res.valueInt = logoontheright.Height
		res.GongFieldValueType = GongFieldValueTypeInt
	case "SVG":
		res.valueString = logoontheright.SVG
	}
	return
}

func (maplibre *Maplibre) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = maplibre.Name
	case "StackName":
		res.valueString = maplibre.StackName
	}
	return
}

func (markdown *Markdown) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = markdown.Name
	case "StackName":
		res.valueString = markdown.StackName
	}
	return
}

func (split *Split) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = split.Name
	case "StackName":
		res.valueString = split.StackName
	}
	return
}

func (svg *Svg) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = svg.Name
	case "StackName":
		res.valueString = svg.StackName
	case "Style":
		res.valueString = svg.Style
	}
	return
}

func (table *Table) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = table.Name
	case "StackName":
		res.valueString = table.StackName
	}
	return
}

func (threejs *Threejs) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = threejs.Name
	case "StackName":
		res.valueString = threejs.StackName
	}
	return
}

func (title *Title) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = title.Name
	}
	return
}

func (tone *Tone) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = tone.Name
	case "StackName":
		res.valueString = tone.StackName
	}
	return
}

func (tree *Tree) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = tree.Name
	case "StackName":
		res.valueString = tree.StackName
	}
	return
}

func (view *View) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = view.Name
	case "ShowViewName":
		res.valueString = fmt.Sprintf("%t", view.ShowViewName)
		res.valueBool = view.ShowViewName
		res.GongFieldValueType = GongFieldValueTypeBool
	case "RootAsSplitAreas":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range view.RootAsSplitAreas {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSelectedView":
		res.valueString = fmt.Sprintf("%t", view.IsSelectedView)
		res.valueBool = view.IsSelectedView
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Direction":
		enum := view.Direction
		res.valueString = enum.ToCodeString()
	case "IsSecondaryView":
		res.valueString = fmt.Sprintf("%t", view.IsSecondaryView)
		res.valueBool = view.IsSecondaryView
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsSizeInPixel":
		res.valueString = fmt.Sprintf("%t", view.IsSizeInPixel)
		res.valueBool = view.IsSizeInPixel
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsWithCustomGutterSize":
		res.valueString = fmt.Sprintf("%t", view.IsWithCustomGutterSize)
		res.valueBool = view.IsWithCustomGutterSize
		res.GongFieldValueType = GongFieldValueTypeBool
	case "GutterSize":
		res.valueString = fmt.Sprintf("%f", view.GutterSize)
		res.valueFloat = view.GutterSize
		res.GongFieldValueType = GongFieldValueTypeFloat
	}
	return
}

func (xlsx *Xlsx) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = xlsx.Name
	case "StackName":
		res.valueString = xlsx.StackName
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
func (assplit *AsSplit) GongGetGongstructName() string {
	return "AsSplit"
}

func (assplitarea *AsSplitArea) GongGetGongstructName() string {
	return "AsSplitArea"
}

func (button *Button) GongGetGongstructName() string {
	return "Button"
}

func (cesium *Cesium) GongGetGongstructName() string {
	return "Cesium"
}

func (cursor *Cursor) GongGetGongstructName() string {
	return "Cursor"
}

func (favicon *FavIcon) GongGetGongstructName() string {
	return "FavIcon"
}

func (form *Form) GongGetGongstructName() string {
	return "Form"
}

func (load *Load) GongGetGongstructName() string {
	return "Load"
}

func (logoontheleft *LogoOnTheLeft) GongGetGongstructName() string {
	return "LogoOnTheLeft"
}

func (logoontheright *LogoOnTheRight) GongGetGongstructName() string {
	return "LogoOnTheRight"
}

func (maplibre *Maplibre) GongGetGongstructName() string {
	return "Maplibre"
}

func (markdown *Markdown) GongGetGongstructName() string {
	return "Markdown"
}

func (split *Split) GongGetGongstructName() string {
	return "Split"
}

func (svg *Svg) GongGetGongstructName() string {
	return "Svg"
}

func (table *Table) GongGetGongstructName() string {
	return "Table"
}

func (threejs *Threejs) GongGetGongstructName() string {
	return "Threejs"
}

func (title *Title) GongGetGongstructName() string {
	return "Title"
}

func (tone *Tone) GongGetGongstructName() string {
	return "Tone"
}

func (tree *Tree) GongGetGongstructName() string {
	return "Tree"
}

func (view *View) GongGetGongstructName() string {
	return "View"
}

func (xlsx *Xlsx) GongGetGongstructName() string {
	return "Xlsx"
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
	__gong__rebuildMapString(stage.AsSplits, &stage.AsSplits_mapString)

	__gong__rebuildMapString(stage.AsSplitAreas, &stage.AsSplitAreas_mapString)

	__gong__rebuildMapString(stage.Buttons, &stage.Buttons_mapString)

	__gong__rebuildMapString(stage.Cesiums, &stage.Cesiums_mapString)

	__gong__rebuildMapString(stage.Cursors, &stage.Cursors_mapString)

	__gong__rebuildMapString(stage.FavIcons, &stage.FavIcons_mapString)

	__gong__rebuildMapString(stage.Forms, &stage.Forms_mapString)

	__gong__rebuildMapString(stage.Loads, &stage.Loads_mapString)

	__gong__rebuildMapString(stage.LogoOnTheLefts, &stage.LogoOnTheLefts_mapString)

	__gong__rebuildMapString(stage.LogoOnTheRights, &stage.LogoOnTheRights_mapString)

	__gong__rebuildMapString(stage.Maplibres, &stage.Maplibres_mapString)

	__gong__rebuildMapString(stage.Markdowns, &stage.Markdowns_mapString)

	__gong__rebuildMapString(stage.Splits, &stage.Splits_mapString)

	__gong__rebuildMapString(stage.Svgs, &stage.Svgs_mapString)

	__gong__rebuildMapString(stage.Tables, &stage.Tables_mapString)

	__gong__rebuildMapString(stage.Threejss, &stage.Threejss_mapString)

	__gong__rebuildMapString(stage.Titles, &stage.Titles_mapString)

	__gong__rebuildMapString(stage.Tones, &stage.Tones_mapString)

	__gong__rebuildMapString(stage.Trees, &stage.Trees_mapString)

	__gong__rebuildMapString(stage.Views, &stage.Views_mapString)

	__gong__rebuildMapString(stage.Xlsxs, &stage.Xlsxs_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

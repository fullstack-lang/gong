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
	Books                map[*Book]struct{}
	Books_instance       map[*Book]*Book
	Books_mapString      map[string]*Book
	BookOrder            uint
	Book_stagedOrder     map[*Book]uint
	Book_orderStaged     map[uint]*Book
	Books_reference      map[*Book]*Book
	Books_referenceOrder map[*Book]uint

	// insertion point for slice of pointers maps
	Book_Chapters_reverseMap map[*Chapter]*Book

	Book_ChaptersWhoseNodeIsExpanded_reverseMap map[*Chapter]*Book

	OnAfterBookCreateCallback GongOnAfterCreateInterface[Book]
	OnAfterBookUpdateCallback GongOnAfterUpdateInterface[Book]
	OnAfterBookDeleteCallback GongOnAfterDeleteInterface[Book]

	BookShapes                map[*BookShape]struct{}
	BookShapes_instance       map[*BookShape]*BookShape
	BookShapes_mapString      map[string]*BookShape
	BookShapeOrder            uint
	BookShape_stagedOrder     map[*BookShape]uint
	BookShape_orderStaged     map[uint]*BookShape
	BookShapes_reference      map[*BookShape]*BookShape
	BookShapes_referenceOrder map[*BookShape]uint

	// insertion point for slice of pointers maps
	OnAfterBookShapeCreateCallback GongOnAfterCreateInterface[BookShape]
	OnAfterBookShapeUpdateCallback GongOnAfterUpdateInterface[BookShape]
	OnAfterBookShapeDeleteCallback GongOnAfterDeleteInterface[BookShape]

	Chapters                map[*Chapter]struct{}
	Chapters_instance       map[*Chapter]*Chapter
	Chapters_mapString      map[string]*Chapter
	ChapterOrder            uint
	Chapter_stagedOrder     map[*Chapter]uint
	Chapter_orderStaged     map[uint]*Chapter
	Chapters_reference      map[*Chapter]*Chapter
	Chapters_referenceOrder map[*Chapter]uint

	// insertion point for slice of pointers maps
	Chapter_Paragraphs_reverseMap map[*Paragraph]*Chapter

	Chapter_Images_reverseMap map[*Image]*Chapter

	Chapter_SubChapters_reverseMap map[*Chapter]*Chapter

	OnAfterChapterCreateCallback GongOnAfterCreateInterface[Chapter]
	OnAfterChapterUpdateCallback GongOnAfterUpdateInterface[Chapter]
	OnAfterChapterDeleteCallback GongOnAfterDeleteInterface[Chapter]

	ChapterShapes                map[*ChapterShape]struct{}
	ChapterShapes_instance       map[*ChapterShape]*ChapterShape
	ChapterShapes_mapString      map[string]*ChapterShape
	ChapterShapeOrder            uint
	ChapterShape_stagedOrder     map[*ChapterShape]uint
	ChapterShape_orderStaged     map[uint]*ChapterShape
	ChapterShapes_reference      map[*ChapterShape]*ChapterShape
	ChapterShapes_referenceOrder map[*ChapterShape]uint

	// insertion point for slice of pointers maps
	OnAfterChapterShapeCreateCallback GongOnAfterCreateInterface[ChapterShape]
	OnAfterChapterShapeUpdateCallback GongOnAfterUpdateInterface[ChapterShape]
	OnAfterChapterShapeDeleteCallback GongOnAfterDeleteInterface[ChapterShape]

	DiagramBooks                map[*DiagramBook]struct{}
	DiagramBooks_instance       map[*DiagramBook]*DiagramBook
	DiagramBooks_mapString      map[string]*DiagramBook
	DiagramBookOrder            uint
	DiagramBook_stagedOrder     map[*DiagramBook]uint
	DiagramBook_orderStaged     map[uint]*DiagramBook
	DiagramBooks_reference      map[*DiagramBook]*DiagramBook
	DiagramBooks_referenceOrder map[*DiagramBook]uint

	// insertion point for slice of pointers maps
	DiagramBook_Books_reverseMap map[*Book]*DiagramBook

	DiagramBook_Book_Shapes_reverseMap map[*BookShape]*DiagramBook

	DiagramBook_Chapters_reverseMap map[*Chapter]*DiagramBook

	DiagramBook_Chapter_Shapes_reverseMap map[*ChapterShape]*DiagramBook

	DiagramBook_Paragraphs_reverseMap map[*Paragraph]*DiagramBook

	DiagramBook_Paragraph_Shapes_reverseMap map[*ParagraphShape]*DiagramBook

	DiagramBook_Images_reverseMap map[*Image]*DiagramBook

	DiagramBook_Image_Shapes_reverseMap map[*ImageShape]*DiagramBook

	OnAfterDiagramBookCreateCallback GongOnAfterCreateInterface[DiagramBook]
	OnAfterDiagramBookUpdateCallback GongOnAfterUpdateInterface[DiagramBook]
	OnAfterDiagramBookDeleteCallback GongOnAfterDeleteInterface[DiagramBook]

	Images                map[*Image]struct{}
	Images_instance       map[*Image]*Image
	Images_mapString      map[string]*Image
	ImageOrder            uint
	Image_stagedOrder     map[*Image]uint
	Image_orderStaged     map[uint]*Image
	Images_reference      map[*Image]*Image
	Images_referenceOrder map[*Image]uint

	// insertion point for slice of pointers maps
	OnAfterImageCreateCallback GongOnAfterCreateInterface[Image]
	OnAfterImageUpdateCallback GongOnAfterUpdateInterface[Image]
	OnAfterImageDeleteCallback GongOnAfterDeleteInterface[Image]

	ImageShapes                map[*ImageShape]struct{}
	ImageShapes_instance       map[*ImageShape]*ImageShape
	ImageShapes_mapString      map[string]*ImageShape
	ImageShapeOrder            uint
	ImageShape_stagedOrder     map[*ImageShape]uint
	ImageShape_orderStaged     map[uint]*ImageShape
	ImageShapes_reference      map[*ImageShape]*ImageShape
	ImageShapes_referenceOrder map[*ImageShape]uint

	// insertion point for slice of pointers maps
	OnAfterImageShapeCreateCallback GongOnAfterCreateInterface[ImageShape]
	OnAfterImageShapeUpdateCallback GongOnAfterUpdateInterface[ImageShape]
	OnAfterImageShapeDeleteCallback GongOnAfterDeleteInterface[ImageShape]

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

	Library_Books_reverseMap map[*Book]*Library

	Library_Images_reverseMap map[*Image]*Library

	Library_Diagrams_reverseMap map[*DiagramBook]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_BooksWhoseNodeIsExpanded_reverseMap map[*Book]*Library

	Library_ImagesWhoseNodeIsExpanded_reverseMap map[*Image]*Library

	Library_DiagramsWhoseNodeIsExpanded_reverseMap map[*DiagramBook]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	Paragraphs                map[*Paragraph]struct{}
	Paragraphs_instance       map[*Paragraph]*Paragraph
	Paragraphs_mapString      map[string]*Paragraph
	ParagraphOrder            uint
	Paragraph_stagedOrder     map[*Paragraph]uint
	Paragraph_orderStaged     map[uint]*Paragraph
	Paragraphs_reference      map[*Paragraph]*Paragraph
	Paragraphs_referenceOrder map[*Paragraph]uint

	// insertion point for slice of pointers maps
	Paragraph_Images_reverseMap map[*Image]*Paragraph

	OnAfterParagraphCreateCallback GongOnAfterCreateInterface[Paragraph]
	OnAfterParagraphUpdateCallback GongOnAfterUpdateInterface[Paragraph]
	OnAfterParagraphDeleteCallback GongOnAfterDeleteInterface[Paragraph]

	ParagraphShapes                map[*ParagraphShape]struct{}
	ParagraphShapes_instance       map[*ParagraphShape]*ParagraphShape
	ParagraphShapes_mapString      map[string]*ParagraphShape
	ParagraphShapeOrder            uint
	ParagraphShape_stagedOrder     map[*ParagraphShape]uint
	ParagraphShape_orderStaged     map[uint]*ParagraphShape
	ParagraphShapes_reference      map[*ParagraphShape]*ParagraphShape
	ParagraphShapes_referenceOrder map[*ParagraphShape]uint

	// insertion point for slice of pointers maps
	OnAfterParagraphShapeCreateCallback GongOnAfterCreateInterface[ParagraphShape]
	OnAfterParagraphShapeUpdateCallback GongOnAfterUpdateInterface[ParagraphShape]
	OnAfterParagraphShapeDeleteCallback GongOnAfterDeleteInterface[ParagraphShape]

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
	__gong__clearReferences(&stage.Books_reference, &stage.Books_instance, &stage.Books_referenceOrder)

	__gong__clearReferences(&stage.BookShapes_reference, &stage.BookShapes_instance, &stage.BookShapes_referenceOrder)

	__gong__clearReferences(&stage.Chapters_reference, &stage.Chapters_instance, &stage.Chapters_referenceOrder)

	__gong__clearReferences(&stage.ChapterShapes_reference, &stage.ChapterShapes_instance, &stage.ChapterShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramBooks_reference, &stage.DiagramBooks_instance, &stage.DiagramBooks_referenceOrder)

	__gong__clearReferences(&stage.Images_reference, &stage.Images_instance, &stage.Images_referenceOrder)

	__gong__clearReferences(&stage.ImageShapes_reference, &stage.ImageShapes_instance, &stage.ImageShapes_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Paragraphs_reference, &stage.Paragraphs_instance, &stage.Paragraphs_referenceOrder)

	__gong__clearReferences(&stage.ParagraphShapes_reference, &stage.ParagraphShapes_instance, &stage.ParagraphShapes_referenceOrder)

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
	__gong__clearReferences(&stage.Books_reference, &stage.Books_instance, &stage.Books_referenceOrder)

	__gong__clearReferences(&stage.BookShapes_reference, &stage.BookShapes_instance, &stage.BookShapes_referenceOrder)

	__gong__clearReferences(&stage.Chapters_reference, &stage.Chapters_instance, &stage.Chapters_referenceOrder)

	__gong__clearReferences(&stage.ChapterShapes_reference, &stage.ChapterShapes_instance, &stage.ChapterShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramBooks_reference, &stage.DiagramBooks_instance, &stage.DiagramBooks_referenceOrder)

	__gong__clearReferences(&stage.Images_reference, &stage.Images_instance, &stage.Images_referenceOrder)

	__gong__clearReferences(&stage.ImageShapes_reference, &stage.ImageShapes_instance, &stage.ImageShapes_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Paragraphs_reference, &stage.Paragraphs_instance, &stage.Paragraphs_referenceOrder)

	__gong__clearReferences(&stage.ParagraphShapes_reference, &stage.ParagraphShapes_instance, &stage.ParagraphShapes_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.Books, stage.Book_stagedOrder, stage.Book_orderStaged, &stage.BookOrder, "book", "Book", keepExportIdents)

	__gong__compactStructOrders(stage, stage.BookShapes, stage.BookShape_stagedOrder, stage.BookShape_orderStaged, &stage.BookShapeOrder, "book", "BookShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Chapters, stage.Chapter_stagedOrder, stage.Chapter_orderStaged, &stage.ChapterOrder, "book", "Chapter", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ChapterShapes, stage.ChapterShape_stagedOrder, stage.ChapterShape_orderStaged, &stage.ChapterShapeOrder, "book", "ChapterShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramBooks, stage.DiagramBook_stagedOrder, stage.DiagramBook_orderStaged, &stage.DiagramBookOrder, "book", "DiagramBook", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Images, stage.Image_stagedOrder, stage.Image_orderStaged, &stage.ImageOrder, "book", "Image", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ImageShapes, stage.ImageShape_stagedOrder, stage.ImageShape_orderStaged, &stage.ImageShapeOrder, "book", "ImageShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "book", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Paragraphs, stage.Paragraph_stagedOrder, stage.Paragraph_orderStaged, &stage.ParagraphOrder, "book", "Paragraph", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ParagraphShapes, stage.ParagraphShape_stagedOrder, stage.ParagraphShape_orderStaged, &stage.ParagraphShapeOrder, "book", "ParagraphShape", keepExportIdents)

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
	stage.BookOrder = __gong__recomputeOrder(stage, stage.Book_stagedOrder)

	stage.BookShapeOrder = __gong__recomputeOrder(stage, stage.BookShape_stagedOrder)

	stage.ChapterOrder = __gong__recomputeOrder(stage, stage.Chapter_stagedOrder)

	stage.ChapterShapeOrder = __gong__recomputeOrder(stage, stage.ChapterShape_stagedOrder)

	stage.DiagramBookOrder = __gong__recomputeOrder(stage, stage.DiagramBook_stagedOrder)

	stage.ImageOrder = __gong__recomputeOrder(stage, stage.Image_stagedOrder)

	stage.ImageShapeOrder = __gong__recomputeOrder(stage, stage.ImageShape_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.ParagraphOrder = __gong__recomputeOrder(stage, stage.Paragraph_stagedOrder)

	stage.ParagraphShapeOrder = __gong__recomputeOrder(stage, stage.ParagraphShape_stagedOrder)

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
func (*Book) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Books, stage.Book_stagedOrder)
}

func (*Book) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Book_orderStaged[order]
}

func (*Book) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Books_mapString
}

func (*Book) GongGetInstancesSet(stage *Stage) any {
	return &stage.Books
}

func (*Book) GongNewInstance() any {
	return new(Book)
}

func (*BookShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.BookShapes, stage.BookShape_stagedOrder)
}

func (*BookShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.BookShape_orderStaged[order]
}

func (*BookShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.BookShapes_mapString
}

func (*BookShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.BookShapes
}

func (*BookShape) GongNewInstance() any {
	return new(BookShape)
}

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

func (*ChapterShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ChapterShapes, stage.ChapterShape_stagedOrder)
}

func (*ChapterShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ChapterShape_orderStaged[order]
}

func (*ChapterShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ChapterShapes_mapString
}

func (*ChapterShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ChapterShapes
}

func (*ChapterShape) GongNewInstance() any {
	return new(ChapterShape)
}

func (*DiagramBook) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramBooks, stage.DiagramBook_stagedOrder)
}

func (*DiagramBook) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramBook_orderStaged[order]
}

func (*DiagramBook) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramBooks_mapString
}

func (*DiagramBook) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramBooks
}

func (*DiagramBook) GongNewInstance() any {
	return new(DiagramBook)
}

func (*Image) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Images, stage.Image_stagedOrder)
}

func (*Image) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Image_orderStaged[order]
}

func (*Image) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Images_mapString
}

func (*Image) GongGetInstancesSet(stage *Stage) any {
	return &stage.Images
}

func (*Image) GongNewInstance() any {
	return new(Image)
}

func (*ImageShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ImageShapes, stage.ImageShape_stagedOrder)
}

func (*ImageShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ImageShape_orderStaged[order]
}

func (*ImageShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ImageShapes_mapString
}

func (*ImageShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ImageShapes
}

func (*ImageShape) GongNewInstance() any {
	return new(ImageShape)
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

func (*Paragraph) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Paragraphs, stage.Paragraph_stagedOrder)
}

func (*Paragraph) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Paragraph_orderStaged[order]
}

func (*Paragraph) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Paragraphs_mapString
}

func (*Paragraph) GongGetInstancesSet(stage *Stage) any {
	return &stage.Paragraphs
}

func (*Paragraph) GongNewInstance() any {
	return new(Paragraph)
}

func (*ParagraphShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ParagraphShapes, stage.ParagraphShape_stagedOrder)
}

func (*ParagraphShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ParagraphShape_orderStaged[order]
}

func (*ParagraphShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ParagraphShapes_mapString
}

func (*ParagraphShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ParagraphShapes
}

func (*ParagraphShape) GongNewInstance() any {
	return new(ParagraphShape)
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
	return "github.com/fullstack-lang/gong/dsm/book/go/models"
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
		Books:           make(map[*Book]struct{}),
		Books_mapString: make(map[string]*Book),

		BookShapes:           make(map[*BookShape]struct{}),
		BookShapes_mapString: make(map[string]*BookShape),

		Chapters:           make(map[*Chapter]struct{}),
		Chapters_mapString: make(map[string]*Chapter),

		ChapterShapes:           make(map[*ChapterShape]struct{}),
		ChapterShapes_mapString: make(map[string]*ChapterShape),

		DiagramBooks:           make(map[*DiagramBook]struct{}),
		DiagramBooks_mapString: make(map[string]*DiagramBook),

		Images:           make(map[*Image]struct{}),
		Images_mapString: make(map[string]*Image),

		ImageShapes:           make(map[*ImageShape]struct{}),
		ImageShapes_mapString: make(map[string]*ImageShape),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		Paragraphs:           make(map[*Paragraph]struct{}),
		Paragraphs_mapString: make(map[string]*Paragraph),

		ParagraphShapes:           make(map[*ParagraphShape]struct{}),
		ParagraphShapes_mapString: make(map[string]*ParagraphShape),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		Book_stagedOrder: make(map[*Book]uint),
		Book_orderStaged: make(map[uint]*Book),
		Books_reference:  make(map[*Book]*Book),

		BookShape_stagedOrder: make(map[*BookShape]uint),
		BookShape_orderStaged: make(map[uint]*BookShape),
		BookShapes_reference:  make(map[*BookShape]*BookShape),

		Chapter_stagedOrder: make(map[*Chapter]uint),
		Chapter_orderStaged: make(map[uint]*Chapter),
		Chapters_reference:  make(map[*Chapter]*Chapter),

		ChapterShape_stagedOrder: make(map[*ChapterShape]uint),
		ChapterShape_orderStaged: make(map[uint]*ChapterShape),
		ChapterShapes_reference:  make(map[*ChapterShape]*ChapterShape),

		DiagramBook_stagedOrder: make(map[*DiagramBook]uint),
		DiagramBook_orderStaged: make(map[uint]*DiagramBook),
		DiagramBooks_reference:  make(map[*DiagramBook]*DiagramBook),

		Image_stagedOrder: make(map[*Image]uint),
		Image_orderStaged: make(map[uint]*Image),
		Images_reference:  make(map[*Image]*Image),

		ImageShape_stagedOrder: make(map[*ImageShape]uint),
		ImageShape_orderStaged: make(map[uint]*ImageShape),
		ImageShapes_reference:  make(map[*ImageShape]*ImageShape),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		Paragraph_stagedOrder: make(map[*Paragraph]uint),
		Paragraph_orderStaged: make(map[uint]*Paragraph),
		Paragraphs_reference:  make(map[*Paragraph]*Paragraph),

		ParagraphShape_stagedOrder: make(map[*ParagraphShape]uint),
		ParagraphShape_orderStaged: make(map[uint]*ParagraphShape),
		ParagraphShapes_reference:  make(map[*ParagraphShape]*ParagraphShape),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"Book": &BookUnmarshaller{},

			"BookShape": &BookShapeUnmarshaller{},

			"Chapter": &ChapterUnmarshaller{},

			"ChapterShape": &ChapterShapeUnmarshaller{},

			"DiagramBook": &DiagramBookUnmarshaller{},

			"Image": &ImageUnmarshaller{},

			"ImageShape": &ImageShapeUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"Paragraph": &ParagraphUnmarshaller{},

			"ParagraphShape": &ParagraphShapeUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["Book"] = len(stage.Books)
	stage.Map_GongStructName_InstancesNb["BookShape"] = len(stage.BookShapes)
	stage.Map_GongStructName_InstancesNb["Chapter"] = len(stage.Chapters)
	stage.Map_GongStructName_InstancesNb["ChapterShape"] = len(stage.ChapterShapes)
	stage.Map_GongStructName_InstancesNb["DiagramBook"] = len(stage.DiagramBooks)
	stage.Map_GongStructName_InstancesNb["Image"] = len(stage.Images)
	stage.Map_GongStructName_InstancesNb["ImageShape"] = len(stage.ImageShapes)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["Paragraph"] = len(stage.Paragraphs)
	stage.Map_GongStructName_InstancesNb["ParagraphShape"] = len(stage.ParagraphShapes)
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
// Stage puts book to the model stage
func (book *Book) Stage(stage *Stage) *Book {
	__gong__stage(stage.Books, stage.Book_stagedOrder, stage.Book_orderStaged, &stage.BookOrder, stage.Books_mapString, book, book.Name)
	return book
}

// StagePreserveOrder puts book to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookOrder
// - update stage.BookOrder accordingly
func (book *Book) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Books, stage.Book_stagedOrder, stage.Book_orderStaged, &stage.BookOrder, stage.Books_mapString, book, order, book.Name)
}

// Unstage removes book off the model stage
func (book *Book) Unstage(stage *Stage) *Book {
	__gong__unstage(stage.Books, stage.Books_mapString, book, book.Name)
	return book
}

// UnstageVoid removes book off the model stage
func (book *Book) UnstageVoid(stage *Stage) {
	book.Unstage(stage)
}

func (book *Book) StageVoid(stage *Stage) {
	book.Stage(stage)
}

// for satisfaction of GongStruct interface
func (book *Book) GetName() (res string) {
	if book == nil {
		return ""
	}
	return book.Name
}

// for satisfaction of GongStruct interface
func (book *Book) SetName(name string) {
	book.Name = name
}

// Stage puts bookshape to the model stage
func (bookshape *BookShape) Stage(stage *Stage) *BookShape {
	__gong__stage(stage.BookShapes, stage.BookShape_stagedOrder, stage.BookShape_orderStaged, &stage.BookShapeOrder, stage.BookShapes_mapString, bookshape, bookshape.Name)
	return bookshape
}

// StagePreserveOrder puts bookshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookShapeOrder
// - update stage.BookShapeOrder accordingly
func (bookshape *BookShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.BookShapes, stage.BookShape_stagedOrder, stage.BookShape_orderStaged, &stage.BookShapeOrder, stage.BookShapes_mapString, bookshape, order, bookshape.Name)
}

// Unstage removes bookshape off the model stage
func (bookshape *BookShape) Unstage(stage *Stage) *BookShape {
	__gong__unstage(stage.BookShapes, stage.BookShapes_mapString, bookshape, bookshape.Name)
	return bookshape
}

// UnstageVoid removes bookshape off the model stage
func (bookshape *BookShape) UnstageVoid(stage *Stage) {
	bookshape.Unstage(stage)
}

func (bookshape *BookShape) StageVoid(stage *Stage) {
	bookshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (bookshape *BookShape) GetName() (res string) {
	if bookshape == nil {
		return ""
	}
	return bookshape.Name
}

// for satisfaction of GongStruct interface
func (bookshape *BookShape) SetName(name string) {
	bookshape.Name = name
}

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

// Stage puts chaptershape to the model stage
func (chaptershape *ChapterShape) Stage(stage *Stage) *ChapterShape {
	__gong__stage(stage.ChapterShapes, stage.ChapterShape_stagedOrder, stage.ChapterShape_orderStaged, &stage.ChapterShapeOrder, stage.ChapterShapes_mapString, chaptershape, chaptershape.Name)
	return chaptershape
}

// StagePreserveOrder puts chaptershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ChapterShapeOrder
// - update stage.ChapterShapeOrder accordingly
func (chaptershape *ChapterShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ChapterShapes, stage.ChapterShape_stagedOrder, stage.ChapterShape_orderStaged, &stage.ChapterShapeOrder, stage.ChapterShapes_mapString, chaptershape, order, chaptershape.Name)
}

// Unstage removes chaptershape off the model stage
func (chaptershape *ChapterShape) Unstage(stage *Stage) *ChapterShape {
	__gong__unstage(stage.ChapterShapes, stage.ChapterShapes_mapString, chaptershape, chaptershape.Name)
	return chaptershape
}

// UnstageVoid removes chaptershape off the model stage
func (chaptershape *ChapterShape) UnstageVoid(stage *Stage) {
	chaptershape.Unstage(stage)
}

func (chaptershape *ChapterShape) StageVoid(stage *Stage) {
	chaptershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (chaptershape *ChapterShape) GetName() (res string) {
	if chaptershape == nil {
		return ""
	}
	return chaptershape.Name
}

// for satisfaction of GongStruct interface
func (chaptershape *ChapterShape) SetName(name string) {
	chaptershape.Name = name
}

// Stage puts diagrambook to the model stage
func (diagrambook *DiagramBook) Stage(stage *Stage) *DiagramBook {
	__gong__stage(stage.DiagramBooks, stage.DiagramBook_stagedOrder, stage.DiagramBook_orderStaged, &stage.DiagramBookOrder, stage.DiagramBooks_mapString, diagrambook, diagrambook.Name)
	return diagrambook
}

// StagePreserveOrder puts diagrambook to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramBookOrder
// - update stage.DiagramBookOrder accordingly
func (diagrambook *DiagramBook) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramBooks, stage.DiagramBook_stagedOrder, stage.DiagramBook_orderStaged, &stage.DiagramBookOrder, stage.DiagramBooks_mapString, diagrambook, order, diagrambook.Name)
}

// Unstage removes diagrambook off the model stage
func (diagrambook *DiagramBook) Unstage(stage *Stage) *DiagramBook {
	__gong__unstage(stage.DiagramBooks, stage.DiagramBooks_mapString, diagrambook, diagrambook.Name)
	return diagrambook
}

// UnstageVoid removes diagrambook off the model stage
func (diagrambook *DiagramBook) UnstageVoid(stage *Stage) {
	diagrambook.Unstage(stage)
}

func (diagrambook *DiagramBook) StageVoid(stage *Stage) {
	diagrambook.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagrambook *DiagramBook) GetName() (res string) {
	if diagrambook == nil {
		return ""
	}
	return diagrambook.Name
}

// for satisfaction of GongStruct interface
func (diagrambook *DiagramBook) SetName(name string) {
	diagrambook.Name = name
}

// Stage puts image to the model stage
func (image *Image) Stage(stage *Stage) *Image {
	__gong__stage(stage.Images, stage.Image_stagedOrder, stage.Image_orderStaged, &stage.ImageOrder, stage.Images_mapString, image, image.Name)
	return image
}

// StagePreserveOrder puts image to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ImageOrder
// - update stage.ImageOrder accordingly
func (image *Image) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Images, stage.Image_stagedOrder, stage.Image_orderStaged, &stage.ImageOrder, stage.Images_mapString, image, order, image.Name)
}

// Unstage removes image off the model stage
func (image *Image) Unstage(stage *Stage) *Image {
	__gong__unstage(stage.Images, stage.Images_mapString, image, image.Name)
	return image
}

// UnstageVoid removes image off the model stage
func (image *Image) UnstageVoid(stage *Stage) {
	image.Unstage(stage)
}

func (image *Image) StageVoid(stage *Stage) {
	image.Stage(stage)
}

// for satisfaction of GongStruct interface
func (image *Image) GetName() (res string) {
	if image == nil {
		return ""
	}
	return image.Name
}

// for satisfaction of GongStruct interface
func (image *Image) SetName(name string) {
	image.Name = name
}

// Stage puts imageshape to the model stage
func (imageshape *ImageShape) Stage(stage *Stage) *ImageShape {
	__gong__stage(stage.ImageShapes, stage.ImageShape_stagedOrder, stage.ImageShape_orderStaged, &stage.ImageShapeOrder, stage.ImageShapes_mapString, imageshape, imageshape.Name)
	return imageshape
}

// StagePreserveOrder puts imageshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ImageShapeOrder
// - update stage.ImageShapeOrder accordingly
func (imageshape *ImageShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ImageShapes, stage.ImageShape_stagedOrder, stage.ImageShape_orderStaged, &stage.ImageShapeOrder, stage.ImageShapes_mapString, imageshape, order, imageshape.Name)
}

// Unstage removes imageshape off the model stage
func (imageshape *ImageShape) Unstage(stage *Stage) *ImageShape {
	__gong__unstage(stage.ImageShapes, stage.ImageShapes_mapString, imageshape, imageshape.Name)
	return imageshape
}

// UnstageVoid removes imageshape off the model stage
func (imageshape *ImageShape) UnstageVoid(stage *Stage) {
	imageshape.Unstage(stage)
}

func (imageshape *ImageShape) StageVoid(stage *Stage) {
	imageshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (imageshape *ImageShape) GetName() (res string) {
	if imageshape == nil {
		return ""
	}
	return imageshape.Name
}

// for satisfaction of GongStruct interface
func (imageshape *ImageShape) SetName(name string) {
	imageshape.Name = name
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

// Stage puts paragraph to the model stage
func (paragraph *Paragraph) Stage(stage *Stage) *Paragraph {
	__gong__stage(stage.Paragraphs, stage.Paragraph_stagedOrder, stage.Paragraph_orderStaged, &stage.ParagraphOrder, stage.Paragraphs_mapString, paragraph, paragraph.Name)
	return paragraph
}

// StagePreserveOrder puts paragraph to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ParagraphOrder
// - update stage.ParagraphOrder accordingly
func (paragraph *Paragraph) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Paragraphs, stage.Paragraph_stagedOrder, stage.Paragraph_orderStaged, &stage.ParagraphOrder, stage.Paragraphs_mapString, paragraph, order, paragraph.Name)
}

// Unstage removes paragraph off the model stage
func (paragraph *Paragraph) Unstage(stage *Stage) *Paragraph {
	__gong__unstage(stage.Paragraphs, stage.Paragraphs_mapString, paragraph, paragraph.Name)
	return paragraph
}

// UnstageVoid removes paragraph off the model stage
func (paragraph *Paragraph) UnstageVoid(stage *Stage) {
	paragraph.Unstage(stage)
}

func (paragraph *Paragraph) StageVoid(stage *Stage) {
	paragraph.Stage(stage)
}

// for satisfaction of GongStruct interface
func (paragraph *Paragraph) GetName() (res string) {
	if paragraph == nil {
		return ""
	}
	return paragraph.Name
}

// for satisfaction of GongStruct interface
func (paragraph *Paragraph) SetName(name string) {
	paragraph.Name = name
}

// Stage puts paragraphshape to the model stage
func (paragraphshape *ParagraphShape) Stage(stage *Stage) *ParagraphShape {
	__gong__stage(stage.ParagraphShapes, stage.ParagraphShape_stagedOrder, stage.ParagraphShape_orderStaged, &stage.ParagraphShapeOrder, stage.ParagraphShapes_mapString, paragraphshape, paragraphshape.Name)
	return paragraphshape
}

// StagePreserveOrder puts paragraphshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ParagraphShapeOrder
// - update stage.ParagraphShapeOrder accordingly
func (paragraphshape *ParagraphShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ParagraphShapes, stage.ParagraphShape_stagedOrder, stage.ParagraphShape_orderStaged, &stage.ParagraphShapeOrder, stage.ParagraphShapes_mapString, paragraphshape, order, paragraphshape.Name)
}

// Unstage removes paragraphshape off the model stage
func (paragraphshape *ParagraphShape) Unstage(stage *Stage) *ParagraphShape {
	__gong__unstage(stage.ParagraphShapes, stage.ParagraphShapes_mapString, paragraphshape, paragraphshape.Name)
	return paragraphshape
}

// UnstageVoid removes paragraphshape off the model stage
func (paragraphshape *ParagraphShape) UnstageVoid(stage *Stage) {
	paragraphshape.Unstage(stage)
}

func (paragraphshape *ParagraphShape) StageVoid(stage *Stage) {
	paragraphshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (paragraphshape *ParagraphShape) GetName() (res string) {
	if paragraphshape == nil {
		return ""
	}
	return paragraphshape.Name
}

// for satisfaction of GongStruct interface
func (paragraphshape *ParagraphShape) SetName(name string) {
	paragraphshape.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.Books, &stage.Books_mapString, &stage.Book_stagedOrder, &stage.BookOrder)

	__gong__resetStageType(&stage.BookShapes, &stage.BookShapes_mapString, &stage.BookShape_stagedOrder, &stage.BookShapeOrder)

	__gong__resetStageType(&stage.Chapters, &stage.Chapters_mapString, &stage.Chapter_stagedOrder, &stage.ChapterOrder)

	__gong__resetStageType(&stage.ChapterShapes, &stage.ChapterShapes_mapString, &stage.ChapterShape_stagedOrder, &stage.ChapterShapeOrder)

	__gong__resetStageType(&stage.DiagramBooks, &stage.DiagramBooks_mapString, &stage.DiagramBook_stagedOrder, &stage.DiagramBookOrder)

	__gong__resetStageType(&stage.Images, &stage.Images_mapString, &stage.Image_stagedOrder, &stage.ImageOrder)

	__gong__resetStageType(&stage.ImageShapes, &stage.ImageShapes_mapString, &stage.ImageShape_stagedOrder, &stage.ImageShapeOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.Paragraphs, &stage.Paragraphs_mapString, &stage.Paragraph_stagedOrder, &stage.ParagraphOrder)

	__gong__resetStageType(&stage.ParagraphShapes, &stage.ParagraphShapes_mapString, &stage.ParagraphShape_stagedOrder, &stage.ParagraphShapeOrder)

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
	case *Book:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *BookShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Chapter:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ChapterShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramBook:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Image:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ImageShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Paragraph:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ParagraphShape:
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
func (Book) GongGetAssociationName() any {
	return &Book{
			Chapters: []*Chapter{{Name: "Chapters"}},
			ChaptersWhoseNodeIsExpanded: []*Chapter{{Name: "ChaptersWhoseNodeIsExpanded"}},
	}
}

func (BookShape) GongGetAssociationName() any {
	return &BookShape{
			Book: &Book{Name: "Book"},
	}
}

func (Chapter) GongGetAssociationName() any {
	return &Chapter{
			Paragraphs: []*Paragraph{{Name: "Paragraphs"}},
			Images: []*Image{{Name: "Images"}},
			SubChapters: []*Chapter{{Name: "SubChapters"}},
	}
}

func (ChapterShape) GongGetAssociationName() any {
	return &ChapterShape{
			Chapter: &Chapter{Name: "Chapter"},
	}
}

func (DiagramBook) GongGetAssociationName() any {
	return &DiagramBook{
			Books: []*Book{{Name: "Books"}},
			Book_Shapes: []*BookShape{{Name: "Book_Shapes"}},
			Chapters: []*Chapter{{Name: "Chapters"}},
			Chapter_Shapes: []*ChapterShape{{Name: "Chapter_Shapes"}},
			Paragraphs: []*Paragraph{{Name: "Paragraphs"}},
			Paragraph_Shapes: []*ParagraphShape{{Name: "Paragraph_Shapes"}},
			Images: []*Image{{Name: "Images"}},
			Image_Shapes: []*ImageShape{{Name: "Image_Shapes"}},
	}
}

func (Image) GongGetAssociationName() any {
	return &Image{
	}
}

func (ImageShape) GongGetAssociationName() any {
	return &ImageShape{
			Image: &Image{Name: "Image"},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			Books: []*Book{{Name: "Books"}},
			Images: []*Image{{Name: "Images"}},
			Diagrams: []*DiagramBook{{Name: "Diagrams"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			BooksWhoseNodeIsExpanded: []*Book{{Name: "BooksWhoseNodeIsExpanded"}},
			ImagesWhoseNodeIsExpanded: []*Image{{Name: "ImagesWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*DiagramBook{{Name: "DiagramsWhoseNodeIsExpanded"}},
	}
}

func (Paragraph) GongGetAssociationName() any {
	return &Paragraph{
			Images: []*Image{{Name: "Images"}},
	}
}

func (ParagraphShape) GongGetAssociationName() any {
	return &ParagraphShape{
			Paragraph: &Paragraph{Name: "Paragraph"},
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
	// reverse maps of direct associations of Book
	case Book:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookShape
	case BookShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Book":
			res := make(map[*Book][]*BookShape)
			for bookshape := range stage.BookShapes {
				if bookshape.Book != nil {
					book_ := bookshape.Book
					var bookshapes []*BookShape
					_, ok := res[book_]
					if ok {
						bookshapes = res[book_]
					} else {
						bookshapes = make([]*BookShape, 0)
					}
					bookshapes = append(bookshapes, bookshape)
					res[book_] = bookshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Chapter
	case Chapter:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ChapterShape
	case ChapterShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Chapter":
			res := make(map[*Chapter][]*ChapterShape)
			for chaptershape := range stage.ChapterShapes {
				if chaptershape.Chapter != nil {
					chapter_ := chaptershape.Chapter
					var chaptershapes []*ChapterShape
					_, ok := res[chapter_]
					if ok {
						chaptershapes = res[chapter_]
					} else {
						chaptershapes = make([]*ChapterShape, 0)
					}
					chaptershapes = append(chaptershapes, chaptershape)
					res[chapter_] = chaptershapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramBook
	case DiagramBook:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Image
	case Image:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ImageShape
	case ImageShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Image":
			res := make(map[*Image][]*ImageShape)
			for imageshape := range stage.ImageShapes {
				if imageshape.Image != nil {
					image_ := imageshape.Image
					var imageshapes []*ImageShape
					_, ok := res[image_]
					if ok {
						imageshapes = res[image_]
					} else {
						imageshapes = make([]*ImageShape, 0)
					}
					imageshapes = append(imageshapes, imageshape)
					res[image_] = imageshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Paragraph
	case Paragraph:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ParagraphShape
	case ParagraphShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Paragraph":
			res := make(map[*Paragraph][]*ParagraphShape)
			for paragraphshape := range stage.ParagraphShapes {
				if paragraphshape.Paragraph != nil {
					paragraph_ := paragraphshape.Paragraph
					var paragraphshapes []*ParagraphShape
					_, ok := res[paragraph_]
					if ok {
						paragraphshapes = res[paragraph_]
					} else {
						paragraphshapes = make([]*ParagraphShape, 0)
					}
					paragraphshapes = append(paragraphshapes, paragraphshape)
					res[paragraph_] = paragraphshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	}
	return nil
}

// GetSliceOfPointersReverseMap is the Stage method for backtrack navigation of slice-of-pointers associations.
func (stage *Stage) GetSliceOfPointersReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of Book
	case Book:
		switch fieldname {
		// insertion point for per direct association field
		case "Chapters":
			res := make(map[*Chapter][]*Book)
			for book := range stage.Books {
				for _, chapter_ := range book.Chapters {
					res[chapter_] = append(res[chapter_], book)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ChaptersWhoseNodeIsExpanded":
			res := make(map[*Chapter][]*Book)
			for book := range stage.Books {
				for _, chapter_ := range book.ChaptersWhoseNodeIsExpanded {
					res[chapter_] = append(res[chapter_], book)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of BookShape
	case BookShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Chapter
	case Chapter:
		switch fieldname {
		// insertion point for per direct association field
		case "Paragraphs":
			res := make(map[*Paragraph][]*Chapter)
			for chapter := range stage.Chapters {
				for _, paragraph_ := range chapter.Paragraphs {
					res[paragraph_] = append(res[paragraph_], chapter)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Images":
			res := make(map[*Image][]*Chapter)
			for chapter := range stage.Chapters {
				for _, image_ := range chapter.Images {
					res[image_] = append(res[image_], chapter)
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
	// reverse maps of direct associations of ChapterShape
	case ChapterShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramBook
	case DiagramBook:
		switch fieldname {
		// insertion point for per direct association field
		case "Books":
			res := make(map[*Book][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, book_ := range diagrambook.Books {
					res[book_] = append(res[book_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Book_Shapes":
			res := make(map[*BookShape][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, bookshape_ := range diagrambook.Book_Shapes {
					res[bookshape_] = append(res[bookshape_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Chapters":
			res := make(map[*Chapter][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, chapter_ := range diagrambook.Chapters {
					res[chapter_] = append(res[chapter_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Chapter_Shapes":
			res := make(map[*ChapterShape][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, chaptershape_ := range diagrambook.Chapter_Shapes {
					res[chaptershape_] = append(res[chaptershape_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Paragraphs":
			res := make(map[*Paragraph][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, paragraph_ := range diagrambook.Paragraphs {
					res[paragraph_] = append(res[paragraph_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Paragraph_Shapes":
			res := make(map[*ParagraphShape][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, paragraphshape_ := range diagrambook.Paragraph_Shapes {
					res[paragraphshape_] = append(res[paragraphshape_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Images":
			res := make(map[*Image][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, image_ := range diagrambook.Images {
					res[image_] = append(res[image_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Image_Shapes":
			res := make(map[*ImageShape][]*DiagramBook)
			for diagrambook := range stage.DiagramBooks {
				for _, imageshape_ := range diagrambook.Image_Shapes {
					res[imageshape_] = append(res[imageshape_], diagrambook)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Image
	case Image:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ImageShape
	case ImageShape:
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
		case "Books":
			res := make(map[*Book][]*Library)
			for library := range stage.Librarys {
				for _, book_ := range library.Books {
					res[book_] = append(res[book_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Images":
			res := make(map[*Image][]*Library)
			for library := range stage.Librarys {
				for _, image_ := range library.Images {
					res[image_] = append(res[image_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*DiagramBook][]*Library)
			for library := range stage.Librarys {
				for _, diagrambook_ := range library.Diagrams {
					res[diagrambook_] = append(res[diagrambook_], library)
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
		case "BooksWhoseNodeIsExpanded":
			res := make(map[*Book][]*Library)
			for library := range stage.Librarys {
				for _, book_ := range library.BooksWhoseNodeIsExpanded {
					res[book_] = append(res[book_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ImagesWhoseNodeIsExpanded":
			res := make(map[*Image][]*Library)
			for library := range stage.Librarys {
				for _, image_ := range library.ImagesWhoseNodeIsExpanded {
					res[image_] = append(res[image_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*DiagramBook][]*Library)
			for library := range stage.Librarys {
				for _, diagrambook_ := range library.DiagramsWhoseNodeIsExpanded {
					res[diagrambook_] = append(res[diagrambook_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Paragraph
	case Paragraph:
		switch fieldname {
		// insertion point for per direct association field
		case "Images":
			res := make(map[*Image][]*Paragraph)
			for paragraph := range stage.Paragraphs {
				for _, image_ := range paragraph.Images {
					res[image_] = append(res[image_], paragraph)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ParagraphShape
	case ParagraphShape:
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
func (*Book) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramBook",
			Fieldname: "Books",
		},
		{
			GongstructName: "Library",
			Fieldname: "Books",
		},
		{
			GongstructName: "Library",
			Fieldname: "BooksWhoseNodeIsExpanded",
		},
	}
}

func (*BookShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramBook",
			Fieldname: "Book_Shapes",
		},
	}
}

func (*Chapter) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Book",
			Fieldname: "Chapters",
		},
		{
			GongstructName: "Book",
			Fieldname: "ChaptersWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Chapter",
			Fieldname: "SubChapters",
		},
		{
			GongstructName: "DiagramBook",
			Fieldname: "Chapters",
		},
	}
}

func (*ChapterShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramBook",
			Fieldname: "Chapter_Shapes",
		},
	}
}

func (*DiagramBook) GongGetReverseFields() []GongReverseField {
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

func (*Image) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Chapter",
			Fieldname: "Images",
		},
		{
			GongstructName: "DiagramBook",
			Fieldname: "Images",
		},
		{
			GongstructName: "Library",
			Fieldname: "Images",
		},
		{
			GongstructName: "Library",
			Fieldname: "ImagesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Paragraph",
			Fieldname: "Images",
		},
	}
}

func (*ImageShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramBook",
			Fieldname: "Image_Shapes",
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

func (*Paragraph) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Chapter",
			Fieldname: "Paragraphs",
		},
		{
			GongstructName: "DiagramBook",
			Fieldname: "Paragraphs",
		},
	}
}

func (*ParagraphShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramBook",
			Fieldname: "Paragraph_Shapes",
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
func (book *Book) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Subtitle",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Authors",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "VersionInfo",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Introduction",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "LogoSVG",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Chapters",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
		},
		{
			Name:                 "IF_to_sources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_source",
		},
		{
			Name:               "IsChaptersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ChaptersWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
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
			Name:                 "LayoutDirection",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "LayoutDirection",
		},
	}
	return
}

func (bookshape *BookShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Book",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Book",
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

func (chapter *Chapter) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "PrefixCode",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Summary",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Paragraphs",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Paragraph",
		},
		{
			Name:                 "Images",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Image",
		},
		{
			Name:                 "SubChapters",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
		},
		{
			Name:                 "IF_to_sources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_source",
		},
		{
			Name:               "IsParagraphsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsImagesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsSubChaptersNodeExpanded",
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
			Name:                 "LayoutDirection",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "LayoutDirection",
		},
	}
	return
}

func (chaptershape *ChapterShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Chapter",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Chapter",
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

func (diagrambook *DiagramBook) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:               "IsShowPivotCorrespondences",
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
			Name:                 "Books",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Book",
		},
		{
			Name:                 "Book_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "BookShape",
		},
		{
			Name:                 "Chapters",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Chapter",
		},
		{
			Name:                 "Chapter_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ChapterShape",
		},
		{
			Name:                 "Paragraphs",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Paragraph",
		},
		{
			Name:                 "Paragraph_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ParagraphShape",
		},
		{
			Name:                 "Images",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Image",
		},
		{
			Name:                 "Image_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ImageShape",
		},
		{
			Name:               "IsBooksNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsChaptersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsParagraphsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsImagesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (image *Image) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Caption",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Format",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ImageFormat",
		},
		{
			Name:               "SvgContent",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Base64Content",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "IF_to_sources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_source",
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

func (imageshape *ImageShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Image",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Image",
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
			Name:                 "Books",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Book",
		},
		{
			Name:                 "Images",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Image",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramBook",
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
			Name:               "IsBooksNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "BooksWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Book",
		},
		{
			Name:               "IsImagesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ImagesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Image",
		},
		{
			Name:               "IsDiagramsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramBook",
		},
	}
	return
}

func (paragraph *Paragraph) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsShowNameInMarkdown",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Style",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "ParagraphStyle",
		},
		{
			Name:               "MarkdownText",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Images",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Image",
		},
		{
			Name:                 "IF_to_sources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_source",
		},
		{
			Name:               "IsImagesNodeExpanded",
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
			Name:                 "LayoutDirection",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "LayoutDirection",
		},
	}
	return
}

func (paragraphshape *ParagraphShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Paragraph",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Paragraph",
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
func (book *Book) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = book.Name
	case "Subtitle":
		res.valueString = book.Subtitle
	case "Authors":
		res.valueString = book.Authors
	case "VersionInfo":
		res.valueString = book.VersionInfo
	case "Introduction":
		res.valueString = book.Introduction
	case "LogoSVG":
		res.valueString = book.LogoSVG
	case "Chapters":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range book.Chapters {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_sources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range book.IF_to_sources {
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
	case "IsChaptersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", book.IsChaptersNodeExpanded)
		res.valueBool = book.IsChaptersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ChaptersWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range book.ChaptersWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = book.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", book.IsExpanded)
		res.valueBool = book.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LayoutDirection":
		enum := book.LayoutDirection
		res.valueString = enum.ToCodeString()
	}
	return
}

func (bookshape *BookShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = bookshape.Name
	case "Book":
		res.GongFieldValueType = GongFieldValueTypePointer
		if bookshape.Book != nil {
			res.valueString = bookshape.Book.Name
			res.ids = bookshape.Book.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", bookshape.X)
		res.valueFloat = bookshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", bookshape.Y)
		res.valueFloat = bookshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", bookshape.Width)
		res.valueFloat = bookshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", bookshape.Height)
		res.valueFloat = bookshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", bookshape.IsHidden)
		res.valueBool = bookshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", bookshape.IsPresentationOverridden)
		res.valueBool = bookshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = bookshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", bookshape.FillOpacity)
		res.valueFloat = bookshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = bookshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", bookshape.StrokeWidth)
		res.valueFloat = bookshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", bookshape.StrokeOpacity)
		res.valueFloat = bookshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = bookshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", bookshape.RX)
		res.valueFloat = bookshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = bookshape.FontSize
	case "FontWeight":
		res.valueString = bookshape.FontWeight
	case "FontColor":
		res.valueString = bookshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", bookshape.IsLayoutDirectionDifferent)
		res.valueBool = bookshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (chapter *Chapter) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = chapter.Name
	case "PrefixCode":
		res.valueString = chapter.PrefixCode
	case "Summary":
		res.valueString = chapter.Summary
	case "Paragraphs":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range chapter.Paragraphs {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Images":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range chapter.Images {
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
	case "IF_to_sources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range chapter.IF_to_sources {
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
	case "IsParagraphsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", chapter.IsParagraphsNodeExpanded)
		res.valueBool = chapter.IsParagraphsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsImagesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", chapter.IsImagesNodeExpanded)
		res.valueBool = chapter.IsImagesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsSubChaptersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", chapter.IsSubChaptersNodeExpanded)
		res.valueBool = chapter.IsSubChaptersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = chapter.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", chapter.IsExpanded)
		res.valueBool = chapter.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LayoutDirection":
		enum := chapter.LayoutDirection
		res.valueString = enum.ToCodeString()
	}
	return
}

func (chaptershape *ChapterShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = chaptershape.Name
	case "Chapter":
		res.GongFieldValueType = GongFieldValueTypePointer
		if chaptershape.Chapter != nil {
			res.valueString = chaptershape.Chapter.Name
			res.ids = chaptershape.Chapter.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", chaptershape.X)
		res.valueFloat = chaptershape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", chaptershape.Y)
		res.valueFloat = chaptershape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", chaptershape.Width)
		res.valueFloat = chaptershape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", chaptershape.Height)
		res.valueFloat = chaptershape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", chaptershape.IsHidden)
		res.valueBool = chaptershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", chaptershape.IsPresentationOverridden)
		res.valueBool = chaptershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = chaptershape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", chaptershape.FillOpacity)
		res.valueFloat = chaptershape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = chaptershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", chaptershape.StrokeWidth)
		res.valueFloat = chaptershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", chaptershape.StrokeOpacity)
		res.valueFloat = chaptershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = chaptershape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", chaptershape.RX)
		res.valueFloat = chaptershape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = chaptershape.FontSize
	case "FontWeight":
		res.valueString = chaptershape.FontWeight
	case "FontColor":
		res.valueString = chaptershape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", chaptershape.IsLayoutDirectionDifferent)
		res.valueBool = chaptershape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagrambook *DiagramBook) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagrambook.Name
	case "Description":
		res.valueString = diagrambook.Description
	case "ComputedPrefix":
		res.valueString = diagrambook.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsExpanded)
		res.valueBool = diagrambook.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsChecked)
		res.valueBool = diagrambook.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsEditable_)
		res.valueBool = diagrambook.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsShowPrefix)
		res.valueBool = diagrambook.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPivotCorrespondences":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsShowPivotCorrespondences)
		res.valueBool = diagrambook.IsShowPivotCorrespondences
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInAutoLayoutMode":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsInAutoLayoutMode)
		res.valueBool = diagrambook.IsInAutoLayoutMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagrambook.Width)
		res.valueFloat = diagrambook.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagrambook.Height)
		res.valueFloat = diagrambook.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagrambook.DefaultBoxWidth)
		res.valueFloat = diagrambook.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagrambook.DefaultBoxHeigth)
		res.valueFloat = diagrambook.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Books":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Books {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Book_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Book_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Chapters":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Chapters {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Chapter_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Chapter_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Paragraphs":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Paragraphs {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Paragraph_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Paragraph_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Images":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Images {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Image_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrambook.Image_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsBooksNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsBooksNodeExpanded)
		res.valueBool = diagrambook.IsBooksNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChaptersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsChaptersNodeExpanded)
		res.valueBool = diagrambook.IsChaptersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsParagraphsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsParagraphsNodeExpanded)
		res.valueBool = diagrambook.IsParagraphsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsImagesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrambook.IsImagesNodeExpanded)
		res.valueBool = diagrambook.IsImagesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (image *Image) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = image.Name
	case "Caption":
		res.valueString = image.Caption
	case "Format":
		enum := image.Format
		res.valueString = enum.ToCodeString()
	case "SvgContent":
		res.valueString = image.SvgContent
	case "Base64Content":
		res.valueString = image.Base64Content
	case "IF_to_sources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range image.IF_to_sources {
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
	case "ComputedPrefix":
		res.valueString = image.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", image.IsExpanded)
		res.valueBool = image.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (imageshape *ImageShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = imageshape.Name
	case "Image":
		res.GongFieldValueType = GongFieldValueTypePointer
		if imageshape.Image != nil {
			res.valueString = imageshape.Image.Name
			res.ids = imageshape.Image.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", imageshape.X)
		res.valueFloat = imageshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", imageshape.Y)
		res.valueFloat = imageshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", imageshape.Width)
		res.valueFloat = imageshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", imageshape.Height)
		res.valueFloat = imageshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", imageshape.IsHidden)
		res.valueBool = imageshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", imageshape.IsPresentationOverridden)
		res.valueBool = imageshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = imageshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", imageshape.FillOpacity)
		res.valueFloat = imageshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = imageshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", imageshape.StrokeWidth)
		res.valueFloat = imageshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", imageshape.StrokeOpacity)
		res.valueFloat = imageshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = imageshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", imageshape.RX)
		res.valueFloat = imageshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = imageshape.FontSize
	case "FontWeight":
		res.valueString = imageshape.FontWeight
	case "FontColor":
		res.valueString = imageshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", imageshape.IsLayoutDirectionDifferent)
		res.valueBool = imageshape.IsLayoutDirectionDifferent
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
	case "Books":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Books {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Images":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Images {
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
	case "IsBooksNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsBooksNodeExpanded)
		res.valueBool = library.IsBooksNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "BooksWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.BooksWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsImagesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsImagesNodeExpanded)
		res.valueBool = library.IsImagesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ImagesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ImagesWhoseNodeIsExpanded {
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
	}
	return
}

func (paragraph *Paragraph) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = paragraph.Name
	case "IsShowNameInMarkdown":
		res.valueString = fmt.Sprintf("%t", paragraph.IsShowNameInMarkdown)
		res.valueBool = paragraph.IsShowNameInMarkdown
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Style":
		enum := paragraph.Style
		res.valueString = enum.ToCodeString()
	case "MarkdownText":
		res.valueString = paragraph.MarkdownText
	case "Images":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range paragraph.Images {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_sources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range paragraph.IF_to_sources {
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
	case "IsImagesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", paragraph.IsImagesNodeExpanded)
		res.valueBool = paragraph.IsImagesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = paragraph.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", paragraph.IsExpanded)
		res.valueBool = paragraph.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LayoutDirection":
		enum := paragraph.LayoutDirection
		res.valueString = enum.ToCodeString()
	}
	return
}

func (paragraphshape *ParagraphShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = paragraphshape.Name
	case "Paragraph":
		res.GongFieldValueType = GongFieldValueTypePointer
		if paragraphshape.Paragraph != nil {
			res.valueString = paragraphshape.Paragraph.Name
			res.ids = paragraphshape.Paragraph.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", paragraphshape.X)
		res.valueFloat = paragraphshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", paragraphshape.Y)
		res.valueFloat = paragraphshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", paragraphshape.Width)
		res.valueFloat = paragraphshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", paragraphshape.Height)
		res.valueFloat = paragraphshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", paragraphshape.IsHidden)
		res.valueBool = paragraphshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", paragraphshape.IsPresentationOverridden)
		res.valueBool = paragraphshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = paragraphshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", paragraphshape.FillOpacity)
		res.valueFloat = paragraphshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = paragraphshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", paragraphshape.StrokeWidth)
		res.valueFloat = paragraphshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", paragraphshape.StrokeOpacity)
		res.valueFloat = paragraphshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = paragraphshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", paragraphshape.RX)
		res.valueFloat = paragraphshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = paragraphshape.FontSize
	case "FontWeight":
		res.valueString = paragraphshape.FontWeight
	case "FontColor":
		res.valueString = paragraphshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", paragraphshape.IsLayoutDirectionDifferent)
		res.valueBool = paragraphshape.IsLayoutDirectionDifferent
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
func (book *Book) GongGetGongstructName() string {
	return "Book"
}

func (bookshape *BookShape) GongGetGongstructName() string {
	return "BookShape"
}

func (chapter *Chapter) GongGetGongstructName() string {
	return "Chapter"
}

func (chaptershape *ChapterShape) GongGetGongstructName() string {
	return "ChapterShape"
}

func (diagrambook *DiagramBook) GongGetGongstructName() string {
	return "DiagramBook"
}

func (image *Image) GongGetGongstructName() string {
	return "Image"
}

func (imageshape *ImageShape) GongGetGongstructName() string {
	return "ImageShape"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (paragraph *Paragraph) GongGetGongstructName() string {
	return "Paragraph"
}

func (paragraphshape *ParagraphShape) GongGetGongstructName() string {
	return "ParagraphShape"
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
	__gong__rebuildMapString(stage.Books, &stage.Books_mapString)

	__gong__rebuildMapString(stage.BookShapes, &stage.BookShapes_mapString)

	__gong__rebuildMapString(stage.Chapters, &stage.Chapters_mapString)

	__gong__rebuildMapString(stage.ChapterShapes, &stage.ChapterShapes_mapString)

	__gong__rebuildMapString(stage.DiagramBooks, &stage.DiagramBooks_mapString)

	__gong__rebuildMapString(stage.Images, &stage.Images_mapString)

	__gong__rebuildMapString(stage.ImageShapes, &stage.ImageShapes_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.Paragraphs, &stage.Paragraphs_mapString)

	__gong__rebuildMapString(stage.ParagraphShapes, &stage.ParagraphShapes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

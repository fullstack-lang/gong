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
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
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
	BookTargetBookShapes                map[*BookTargetBookShape]struct{}
	BookTargetBookShapes_instance       map[*BookTargetBookShape]*BookTargetBookShape
	BookTargetBookShapes_mapString      map[string]*BookTargetBookShape
	BookTargetBookShapeOrder            uint
	BookTargetBookShape_stagedOrder     map[*BookTargetBookShape]uint
	BookTargetBookShape_orderStaged     map[uint]*BookTargetBookShape
	BookTargetBookShapes_reference      map[*BookTargetBookShape]*BookTargetBookShape
	BookTargetBookShapes_referenceOrder map[*BookTargetBookShape]uint

	// insertion point for slice of pointers maps
	OnAfterBookTargetBookShapeCreateCallback GongOnAfterCreateInterface[BookTargetBookShape]
	OnAfterBookTargetBookShapeUpdateCallback GongOnAfterUpdateInterface[BookTargetBookShape]
	OnAfterBookTargetBookShapeDeleteCallback GongOnAfterDeleteInterface[BookTargetBookShape]

	BookTargetChapterShapes                map[*BookTargetChapterShape]struct{}
	BookTargetChapterShapes_instance       map[*BookTargetChapterShape]*BookTargetChapterShape
	BookTargetChapterShapes_mapString      map[string]*BookTargetChapterShape
	BookTargetChapterShapeOrder            uint
	BookTargetChapterShape_stagedOrder     map[*BookTargetChapterShape]uint
	BookTargetChapterShape_orderStaged     map[uint]*BookTargetChapterShape
	BookTargetChapterShapes_reference      map[*BookTargetChapterShape]*BookTargetChapterShape
	BookTargetChapterShapes_referenceOrder map[*BookTargetChapterShape]uint

	// insertion point for slice of pointers maps
	OnAfterBookTargetChapterShapeCreateCallback GongOnAfterCreateInterface[BookTargetChapterShape]
	OnAfterBookTargetChapterShapeUpdateCallback GongOnAfterUpdateInterface[BookTargetChapterShape]
	OnAfterBookTargetChapterShapeDeleteCallback GongOnAfterDeleteInterface[BookTargetChapterShape]

	BookTargetImageShapes                map[*BookTargetImageShape]struct{}
	BookTargetImageShapes_instance       map[*BookTargetImageShape]*BookTargetImageShape
	BookTargetImageShapes_mapString      map[string]*BookTargetImageShape
	BookTargetImageShapeOrder            uint
	BookTargetImageShape_stagedOrder     map[*BookTargetImageShape]uint
	BookTargetImageShape_orderStaged     map[uint]*BookTargetImageShape
	BookTargetImageShapes_reference      map[*BookTargetImageShape]*BookTargetImageShape
	BookTargetImageShapes_referenceOrder map[*BookTargetImageShape]uint

	// insertion point for slice of pointers maps
	OnAfterBookTargetImageShapeCreateCallback GongOnAfterCreateInterface[BookTargetImageShape]
	OnAfterBookTargetImageShapeUpdateCallback GongOnAfterUpdateInterface[BookTargetImageShape]
	OnAfterBookTargetImageShapeDeleteCallback GongOnAfterDeleteInterface[BookTargetImageShape]

	BookTargetParagraphShapes                map[*BookTargetParagraphShape]struct{}
	BookTargetParagraphShapes_instance       map[*BookTargetParagraphShape]*BookTargetParagraphShape
	BookTargetParagraphShapes_mapString      map[string]*BookTargetParagraphShape
	BookTargetParagraphShapeOrder            uint
	BookTargetParagraphShape_stagedOrder     map[*BookTargetParagraphShape]uint
	BookTargetParagraphShape_orderStaged     map[uint]*BookTargetParagraphShape
	BookTargetParagraphShapes_reference      map[*BookTargetParagraphShape]*BookTargetParagraphShape
	BookTargetParagraphShapes_referenceOrder map[*BookTargetParagraphShape]uint

	// insertion point for slice of pointers maps
	OnAfterBookTargetParagraphShapeCreateCallback GongOnAfterCreateInterface[BookTargetParagraphShape]
	OnAfterBookTargetParagraphShapeUpdateCallback GongOnAfterUpdateInterface[BookTargetParagraphShape]
	OnAfterBookTargetParagraphShapeDeleteCallback GongOnAfterDeleteInterface[BookTargetParagraphShape]

	CaptureConceptSets                map[*CaptureConceptSet]struct{}
	CaptureConceptSets_instance       map[*CaptureConceptSet]*CaptureConceptSet
	CaptureConceptSets_mapString      map[string]*CaptureConceptSet
	CaptureConceptSetOrder            uint
	CaptureConceptSet_stagedOrder     map[*CaptureConceptSet]uint
	CaptureConceptSet_orderStaged     map[uint]*CaptureConceptSet
	CaptureConceptSets_reference      map[*CaptureConceptSet]*CaptureConceptSet
	CaptureConceptSets_referenceOrder map[*CaptureConceptSet]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureConceptSetCreateCallback GongOnAfterCreateInterface[CaptureConceptSet]
	OnAfterCaptureConceptSetUpdateCallback GongOnAfterUpdateInterface[CaptureConceptSet]
	OnAfterCaptureConceptSetDeleteCallback GongOnAfterDeleteInterface[CaptureConceptSet]

	CaptureConceptSetShapes                map[*CaptureConceptSetShape]struct{}
	CaptureConceptSetShapes_instance       map[*CaptureConceptSetShape]*CaptureConceptSetShape
	CaptureConceptSetShapes_mapString      map[string]*CaptureConceptSetShape
	CaptureConceptSetShapeOrder            uint
	CaptureConceptSetShape_stagedOrder     map[*CaptureConceptSetShape]uint
	CaptureConceptSetShape_orderStaged     map[uint]*CaptureConceptSetShape
	CaptureConceptSetShapes_reference      map[*CaptureConceptSetShape]*CaptureConceptSetShape
	CaptureConceptSetShapes_referenceOrder map[*CaptureConceptSetShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureConceptSetShapeCreateCallback GongOnAfterCreateInterface[CaptureConceptSetShape]
	OnAfterCaptureConceptSetShapeUpdateCallback GongOnAfterUpdateInterface[CaptureConceptSetShape]
	OnAfterCaptureConceptSetShapeDeleteCallback GongOnAfterDeleteInterface[CaptureConceptSetShape]

	CaptureConceptShapes                map[*CaptureConceptShape]struct{}
	CaptureConceptShapes_instance       map[*CaptureConceptShape]*CaptureConceptShape
	CaptureConceptShapes_mapString      map[string]*CaptureConceptShape
	CaptureConceptShapeOrder            uint
	CaptureConceptShape_stagedOrder     map[*CaptureConceptShape]uint
	CaptureConceptShape_orderStaged     map[uint]*CaptureConceptShape
	CaptureConceptShapes_reference      map[*CaptureConceptShape]*CaptureConceptShape
	CaptureConceptShapes_referenceOrder map[*CaptureConceptShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureConceptShapeCreateCallback GongOnAfterCreateInterface[CaptureConceptShape]
	OnAfterCaptureConceptShapeUpdateCallback GongOnAfterUpdateInterface[CaptureConceptShape]
	OnAfterCaptureConceptShapeDeleteCallback GongOnAfterDeleteInterface[CaptureConceptShape]

	CaptureConcernShapes                map[*CaptureConcernShape]struct{}
	CaptureConcernShapes_instance       map[*CaptureConcernShape]*CaptureConcernShape
	CaptureConcernShapes_mapString      map[string]*CaptureConcernShape
	CaptureConcernShapeOrder            uint
	CaptureConcernShape_stagedOrder     map[*CaptureConcernShape]uint
	CaptureConcernShape_orderStaged     map[uint]*CaptureConcernShape
	CaptureConcernShapes_reference      map[*CaptureConcernShape]*CaptureConcernShape
	CaptureConcernShapes_referenceOrder map[*CaptureConcernShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureConcernShapeCreateCallback GongOnAfterCreateInterface[CaptureConcernShape]
	OnAfterCaptureConcernShapeUpdateCallback GongOnAfterUpdateInterface[CaptureConcernShape]
	OnAfterCaptureConcernShapeDeleteCallback GongOnAfterDeleteInterface[CaptureConcernShape]

	CaptureDeliverableShapes                map[*CaptureDeliverableShape]struct{}
	CaptureDeliverableShapes_instance       map[*CaptureDeliverableShape]*CaptureDeliverableShape
	CaptureDeliverableShapes_mapString      map[string]*CaptureDeliverableShape
	CaptureDeliverableShapeOrder            uint
	CaptureDeliverableShape_stagedOrder     map[*CaptureDeliverableShape]uint
	CaptureDeliverableShape_orderStaged     map[uint]*CaptureDeliverableShape
	CaptureDeliverableShapes_reference      map[*CaptureDeliverableShape]*CaptureDeliverableShape
	CaptureDeliverableShapes_referenceOrder map[*CaptureDeliverableShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureDeliverableShapeCreateCallback GongOnAfterCreateInterface[CaptureDeliverableShape]
	OnAfterCaptureDeliverableShapeUpdateCallback GongOnAfterUpdateInterface[CaptureDeliverableShape]
	OnAfterCaptureDeliverableShapeDeleteCallback GongOnAfterDeleteInterface[CaptureDeliverableShape]

	CaptureDiagramShapes                map[*CaptureDiagramShape]struct{}
	CaptureDiagramShapes_instance       map[*CaptureDiagramShape]*CaptureDiagramShape
	CaptureDiagramShapes_mapString      map[string]*CaptureDiagramShape
	CaptureDiagramShapeOrder            uint
	CaptureDiagramShape_stagedOrder     map[*CaptureDiagramShape]uint
	CaptureDiagramShape_orderStaged     map[uint]*CaptureDiagramShape
	CaptureDiagramShapes_reference      map[*CaptureDiagramShape]*CaptureDiagramShape
	CaptureDiagramShapes_referenceOrder map[*CaptureDiagramShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureDiagramShapeCreateCallback GongOnAfterCreateInterface[CaptureDiagramShape]
	OnAfterCaptureDiagramShapeUpdateCallback GongOnAfterUpdateInterface[CaptureDiagramShape]
	OnAfterCaptureDiagramShapeDeleteCallback GongOnAfterDeleteInterface[CaptureDiagramShape]

	CaptureNoteShapes                map[*CaptureNoteShape]struct{}
	CaptureNoteShapes_instance       map[*CaptureNoteShape]*CaptureNoteShape
	CaptureNoteShapes_mapString      map[string]*CaptureNoteShape
	CaptureNoteShapeOrder            uint
	CaptureNoteShape_stagedOrder     map[*CaptureNoteShape]uint
	CaptureNoteShape_orderStaged     map[uint]*CaptureNoteShape
	CaptureNoteShapes_reference      map[*CaptureNoteShape]*CaptureNoteShape
	CaptureNoteShapes_referenceOrder map[*CaptureNoteShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureNoteShapeCreateCallback GongOnAfterCreateInterface[CaptureNoteShape]
	OnAfterCaptureNoteShapeUpdateCallback GongOnAfterUpdateInterface[CaptureNoteShape]
	OnAfterCaptureNoteShapeDeleteCallback GongOnAfterDeleteInterface[CaptureNoteShape]

	CaptureRequirementShapes                map[*CaptureRequirementShape]struct{}
	CaptureRequirementShapes_instance       map[*CaptureRequirementShape]*CaptureRequirementShape
	CaptureRequirementShapes_mapString      map[string]*CaptureRequirementShape
	CaptureRequirementShapeOrder            uint
	CaptureRequirementShape_stagedOrder     map[*CaptureRequirementShape]uint
	CaptureRequirementShape_orderStaged     map[uint]*CaptureRequirementShape
	CaptureRequirementShapes_reference      map[*CaptureRequirementShape]*CaptureRequirementShape
	CaptureRequirementShapes_referenceOrder map[*CaptureRequirementShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureRequirementShapeCreateCallback GongOnAfterCreateInterface[CaptureRequirementShape]
	OnAfterCaptureRequirementShapeUpdateCallback GongOnAfterUpdateInterface[CaptureRequirementShape]
	OnAfterCaptureRequirementShapeDeleteCallback GongOnAfterDeleteInterface[CaptureRequirementShape]

	CaptureStakeholderShapes                map[*CaptureStakeholderShape]struct{}
	CaptureStakeholderShapes_instance       map[*CaptureStakeholderShape]*CaptureStakeholderShape
	CaptureStakeholderShapes_mapString      map[string]*CaptureStakeholderShape
	CaptureStakeholderShapeOrder            uint
	CaptureStakeholderShape_stagedOrder     map[*CaptureStakeholderShape]uint
	CaptureStakeholderShape_orderStaged     map[uint]*CaptureStakeholderShape
	CaptureStakeholderShapes_reference      map[*CaptureStakeholderShape]*CaptureStakeholderShape
	CaptureStakeholderShapes_referenceOrder map[*CaptureStakeholderShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureStakeholderShapeCreateCallback GongOnAfterCreateInterface[CaptureStakeholderShape]
	OnAfterCaptureStakeholderShapeUpdateCallback GongOnAfterUpdateInterface[CaptureStakeholderShape]
	OnAfterCaptureStakeholderShapeDeleteCallback GongOnAfterDeleteInterface[CaptureStakeholderShape]

	CaptureViewShapes                map[*CaptureViewShape]struct{}
	CaptureViewShapes_instance       map[*CaptureViewShape]*CaptureViewShape
	CaptureViewShapes_mapString      map[string]*CaptureViewShape
	CaptureViewShapeOrder            uint
	CaptureViewShape_stagedOrder     map[*CaptureViewShape]uint
	CaptureViewShape_orderStaged     map[uint]*CaptureViewShape
	CaptureViewShapes_reference      map[*CaptureViewShape]*CaptureViewShape
	CaptureViewShapes_referenceOrder map[*CaptureViewShape]uint

	// insertion point for slice of pointers maps
	OnAfterCaptureViewShapeCreateCallback GongOnAfterCreateInterface[CaptureViewShape]
	OnAfterCaptureViewShapeUpdateCallback GongOnAfterUpdateInterface[CaptureViewShape]
	OnAfterCaptureViewShapeDeleteCallback GongOnAfterDeleteInterface[CaptureViewShape]

	ContentCorrespondences                map[*ContentCorrespondence]struct{}
	ContentCorrespondences_instance       map[*ContentCorrespondence]*ContentCorrespondence
	ContentCorrespondences_mapString      map[string]*ContentCorrespondence
	ContentCorrespondenceOrder            uint
	ContentCorrespondence_stagedOrder     map[*ContentCorrespondence]uint
	ContentCorrespondence_orderStaged     map[uint]*ContentCorrespondence
	ContentCorrespondences_reference      map[*ContentCorrespondence]*ContentCorrespondence
	ContentCorrespondences_referenceOrder map[*ContentCorrespondence]uint

	// insertion point for slice of pointers maps
	ContentCorrespondence_CaptureConceptSets_reverseMap map[*CaptureConceptSet]*ContentCorrespondence

	OnAfterContentCorrespondenceCreateCallback GongOnAfterCreateInterface[ContentCorrespondence]
	OnAfterContentCorrespondenceUpdateCallback GongOnAfterUpdateInterface[ContentCorrespondence]
	OnAfterContentCorrespondenceDeleteCallback GongOnAfterDeleteInterface[ContentCorrespondence]

	ContentCorrespondenceShapes                map[*ContentCorrespondenceShape]struct{}
	ContentCorrespondenceShapes_instance       map[*ContentCorrespondenceShape]*ContentCorrespondenceShape
	ContentCorrespondenceShapes_mapString      map[string]*ContentCorrespondenceShape
	ContentCorrespondenceShapeOrder            uint
	ContentCorrespondenceShape_stagedOrder     map[*ContentCorrespondenceShape]uint
	ContentCorrespondenceShape_orderStaged     map[uint]*ContentCorrespondenceShape
	ContentCorrespondenceShapes_reference      map[*ContentCorrespondenceShape]*ContentCorrespondenceShape
	ContentCorrespondenceShapes_referenceOrder map[*ContentCorrespondenceShape]uint

	// insertion point for slice of pointers maps
	OnAfterContentCorrespondenceShapeCreateCallback GongOnAfterCreateInterface[ContentCorrespondenceShape]
	OnAfterContentCorrespondenceShapeUpdateCallback GongOnAfterUpdateInterface[ContentCorrespondenceShape]
	OnAfterContentCorrespondenceShapeDeleteCallback GongOnAfterDeleteInterface[ContentCorrespondenceShape]

	DiagramCorrespondences                map[*DiagramCorrespondence]struct{}
	DiagramCorrespondences_instance       map[*DiagramCorrespondence]*DiagramCorrespondence
	DiagramCorrespondences_mapString      map[string]*DiagramCorrespondence
	DiagramCorrespondenceOrder            uint
	DiagramCorrespondence_stagedOrder     map[*DiagramCorrespondence]uint
	DiagramCorrespondence_orderStaged     map[uint]*DiagramCorrespondence
	DiagramCorrespondences_reference      map[*DiagramCorrespondence]*DiagramCorrespondence
	DiagramCorrespondences_referenceOrder map[*DiagramCorrespondence]uint

	// insertion point for slice of pointers maps
	DiagramCorrespondence_CaptureConceptSets_reverseMap map[*CaptureConceptSet]*DiagramCorrespondence

	OnAfterDiagramCorrespondenceCreateCallback GongOnAfterCreateInterface[DiagramCorrespondence]
	OnAfterDiagramCorrespondenceUpdateCallback GongOnAfterUpdateInterface[DiagramCorrespondence]
	OnAfterDiagramCorrespondenceDeleteCallback GongOnAfterDeleteInterface[DiagramCorrespondence]

	DiagramCorrespondenceShapes                map[*DiagramCorrespondenceShape]struct{}
	DiagramCorrespondenceShapes_instance       map[*DiagramCorrespondenceShape]*DiagramCorrespondenceShape
	DiagramCorrespondenceShapes_mapString      map[string]*DiagramCorrespondenceShape
	DiagramCorrespondenceShapeOrder            uint
	DiagramCorrespondenceShape_stagedOrder     map[*DiagramCorrespondenceShape]uint
	DiagramCorrespondenceShape_orderStaged     map[uint]*DiagramCorrespondenceShape
	DiagramCorrespondenceShapes_reference      map[*DiagramCorrespondenceShape]*DiagramCorrespondenceShape
	DiagramCorrespondenceShapes_referenceOrder map[*DiagramCorrespondenceShape]uint

	// insertion point for slice of pointers maps
	OnAfterDiagramCorrespondenceShapeCreateCallback GongOnAfterCreateInterface[DiagramCorrespondenceShape]
	OnAfterDiagramCorrespondenceShapeUpdateCallback GongOnAfterUpdateInterface[DiagramCorrespondenceShape]
	OnAfterDiagramCorrespondenceShapeDeleteCallback GongOnAfterDeleteInterface[DiagramCorrespondenceShape]

	DiagramMmps                map[*DiagramMmp]struct{}
	DiagramMmps_instance       map[*DiagramMmp]*DiagramMmp
	DiagramMmps_mapString      map[string]*DiagramMmp
	DiagramMmpOrder            uint
	DiagramMmp_stagedOrder     map[*DiagramMmp]uint
	DiagramMmp_orderStaged     map[uint]*DiagramMmp
	DiagramMmps_reference      map[*DiagramMmp]*DiagramMmp
	DiagramMmps_referenceOrder map[*DiagramMmp]uint

	// insertion point for slice of pointers maps
	DiagramMmp_ContentCorrespondences_reverseMap map[*ContentCorrespondence]*DiagramMmp

	DiagramMmp_ContentCorrespondence_Shapes_reverseMap map[*ContentCorrespondenceShape]*DiagramMmp

	DiagramMmp_DiagramCorrespondences_reverseMap map[*DiagramCorrespondence]*DiagramMmp

	DiagramMmp_DiagramCorrespondence_Shapes_reverseMap map[*DiagramCorrespondenceShape]*DiagramMmp

	DiagramMmp_CaptureConceptSet_Shapes_reverseMap map[*CaptureConceptSetShape]*DiagramMmp

	DiagramMmp_CaptureStakeholder_Shapes_reverseMap map[*CaptureStakeholderShape]*DiagramMmp

	DiagramMmp_CaptureConcern_Shapes_reverseMap map[*CaptureConcernShape]*DiagramMmp

	DiagramMmp_CaptureDeliverable_Shapes_reverseMap map[*CaptureDeliverableShape]*DiagramMmp

	DiagramMmp_CaptureRequirement_Shapes_reverseMap map[*CaptureRequirementShape]*DiagramMmp

	DiagramMmp_CaptureView_Shapes_reverseMap map[*CaptureViewShape]*DiagramMmp

	DiagramMmp_CaptureConcept_Shapes_reverseMap map[*CaptureConceptShape]*DiagramMmp

	DiagramMmp_CaptureNote_Shapes_reverseMap map[*CaptureNoteShape]*DiagramMmp

	DiagramMmp_CaptureDiagram_Shapes_reverseMap map[*CaptureDiagramShape]*DiagramMmp

	DiagramMmp_BookTargetBook_Shapes_reverseMap map[*BookTargetBookShape]*DiagramMmp

	DiagramMmp_BookTargetChapter_Shapes_reverseMap map[*BookTargetChapterShape]*DiagramMmp

	DiagramMmp_BookTargetParagraph_Shapes_reverseMap map[*BookTargetParagraphShape]*DiagramMmp

	DiagramMmp_BookTargetImage_Shapes_reverseMap map[*BookTargetImageShape]*DiagramMmp

	OnAfterDiagramMmpCreateCallback GongOnAfterCreateInterface[DiagramMmp]
	OnAfterDiagramMmpUpdateCallback GongOnAfterUpdateInterface[DiagramMmp]
	OnAfterDiagramMmpDeleteCallback GongOnAfterDeleteInterface[DiagramMmp]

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

	Library_CaptureConceptSets_reverseMap map[*CaptureConceptSet]*Library

	Library_ContentCorrespondences_reverseMap map[*ContentCorrespondence]*Library

	Library_DiagramCorrespondences_reverseMap map[*DiagramCorrespondence]*Library

	Library_Diagrams_reverseMap map[*DiagramMmp]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_ContentCorrespondencesWhoseNodeIsExpanded_reverseMap map[*ContentCorrespondence]*Library

	Library_DiagramCorrespondencesWhoseNodeIsExpanded_reverseMap map[*DiagramCorrespondence]*Library

	Library_DiagramsWhoseNodeIsExpanded_reverseMap map[*DiagramMmp]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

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
	CaptureStage *capture.Stage
	BookStage *book.Stage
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
	__gong__clearReferences(&stage.BookTargetBookShapes_reference, &stage.BookTargetBookShapes_instance, &stage.BookTargetBookShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetChapterShapes_reference, &stage.BookTargetChapterShapes_instance, &stage.BookTargetChapterShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetImageShapes_reference, &stage.BookTargetImageShapes_instance, &stage.BookTargetImageShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetParagraphShapes_reference, &stage.BookTargetParagraphShapes_instance, &stage.BookTargetParagraphShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptSets_reference, &stage.CaptureConceptSets_instance, &stage.CaptureConceptSets_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptSetShapes_reference, &stage.CaptureConceptSetShapes_instance, &stage.CaptureConceptSetShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptShapes_reference, &stage.CaptureConceptShapes_instance, &stage.CaptureConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConcernShapes_reference, &stage.CaptureConcernShapes_instance, &stage.CaptureConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureDeliverableShapes_reference, &stage.CaptureDeliverableShapes_instance, &stage.CaptureDeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureDiagramShapes_reference, &stage.CaptureDiagramShapes_instance, &stage.CaptureDiagramShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureNoteShapes_reference, &stage.CaptureNoteShapes_instance, &stage.CaptureNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureRequirementShapes_reference, &stage.CaptureRequirementShapes_instance, &stage.CaptureRequirementShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureStakeholderShapes_reference, &stage.CaptureStakeholderShapes_instance, &stage.CaptureStakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureViewShapes_reference, &stage.CaptureViewShapes_instance, &stage.CaptureViewShapes_referenceOrder)

	__gong__clearReferences(&stage.ContentCorrespondences_reference, &stage.ContentCorrespondences_instance, &stage.ContentCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.ContentCorrespondenceShapes_reference, &stage.ContentCorrespondenceShapes_instance, &stage.ContentCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramCorrespondences_reference, &stage.DiagramCorrespondences_instance, &stage.DiagramCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.DiagramCorrespondenceShapes_reference, &stage.DiagramCorrespondenceShapes_instance, &stage.DiagramCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramMmps_reference, &stage.DiagramMmps_instance, &stage.DiagramMmps_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
			cs.GongSquashSubStage(visited)
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongSquashSubStage(map[any]bool) }); ok {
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
	__gong__clearReferences(&stage.BookTargetBookShapes_reference, &stage.BookTargetBookShapes_instance, &stage.BookTargetBookShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetChapterShapes_reference, &stage.BookTargetChapterShapes_instance, &stage.BookTargetChapterShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetImageShapes_reference, &stage.BookTargetImageShapes_instance, &stage.BookTargetImageShapes_referenceOrder)

	__gong__clearReferences(&stage.BookTargetParagraphShapes_reference, &stage.BookTargetParagraphShapes_instance, &stage.BookTargetParagraphShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptSets_reference, &stage.CaptureConceptSets_instance, &stage.CaptureConceptSets_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptSetShapes_reference, &stage.CaptureConceptSetShapes_instance, &stage.CaptureConceptSetShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConceptShapes_reference, &stage.CaptureConceptShapes_instance, &stage.CaptureConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureConcernShapes_reference, &stage.CaptureConcernShapes_instance, &stage.CaptureConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureDeliverableShapes_reference, &stage.CaptureDeliverableShapes_instance, &stage.CaptureDeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureDiagramShapes_reference, &stage.CaptureDiagramShapes_instance, &stage.CaptureDiagramShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureNoteShapes_reference, &stage.CaptureNoteShapes_instance, &stage.CaptureNoteShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureRequirementShapes_reference, &stage.CaptureRequirementShapes_instance, &stage.CaptureRequirementShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureStakeholderShapes_reference, &stage.CaptureStakeholderShapes_instance, &stage.CaptureStakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.CaptureViewShapes_reference, &stage.CaptureViewShapes_instance, &stage.CaptureViewShapes_referenceOrder)

	__gong__clearReferences(&stage.ContentCorrespondences_reference, &stage.ContentCorrespondences_instance, &stage.ContentCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.ContentCorrespondenceShapes_reference, &stage.ContentCorrespondenceShapes_instance, &stage.ContentCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramCorrespondences_reference, &stage.DiagramCorrespondences_instance, &stage.DiagramCorrespondences_referenceOrder)

	__gong__clearReferences(&stage.DiagramCorrespondenceShapes_reference, &stage.DiagramCorrespondenceShapes_instance, &stage.DiagramCorrespondenceShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramMmps_reference, &stage.DiagramMmps_instance, &stage.DiagramMmps_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {
			cs.GongCompactForSquash(visited, keepExportIdents)
		}
	}
	stage.PruneKnownExports(keepExportIdents)
	// insertion point for compacting orders
	__gong__compactStructOrders(stage, stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder, stage.BookTargetBookShape_orderStaged, &stage.BookTargetBookShapeOrder, "mmp", "BookTargetBookShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder, stage.BookTargetChapterShape_orderStaged, &stage.BookTargetChapterShapeOrder, "mmp", "BookTargetChapterShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder, stage.BookTargetImageShape_orderStaged, &stage.BookTargetImageShapeOrder, "mmp", "BookTargetImageShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder, stage.BookTargetParagraphShape_orderStaged, &stage.BookTargetParagraphShapeOrder, "mmp", "BookTargetParagraphShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder, stage.CaptureConceptSet_orderStaged, &stage.CaptureConceptSetOrder, "mmp", "CaptureConceptSet", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder, stage.CaptureConceptSetShape_orderStaged, &stage.CaptureConceptSetShapeOrder, "mmp", "CaptureConceptSetShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder, stage.CaptureConceptShape_orderStaged, &stage.CaptureConceptShapeOrder, "mmp", "CaptureConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder, stage.CaptureConcernShape_orderStaged, &stage.CaptureConcernShapeOrder, "mmp", "CaptureConcernShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder, stage.CaptureDeliverableShape_orderStaged, &stage.CaptureDeliverableShapeOrder, "mmp", "CaptureDeliverableShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder, stage.CaptureDiagramShape_orderStaged, &stage.CaptureDiagramShapeOrder, "mmp", "CaptureDiagramShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder, stage.CaptureNoteShape_orderStaged, &stage.CaptureNoteShapeOrder, "mmp", "CaptureNoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder, stage.CaptureRequirementShape_orderStaged, &stage.CaptureRequirementShapeOrder, "mmp", "CaptureRequirementShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder, stage.CaptureStakeholderShape_orderStaged, &stage.CaptureStakeholderShapeOrder, "mmp", "CaptureStakeholderShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder, stage.CaptureViewShape_orderStaged, &stage.CaptureViewShapeOrder, "mmp", "CaptureViewShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder, stage.ContentCorrespondence_orderStaged, &stage.ContentCorrespondenceOrder, "mmp", "ContentCorrespondence", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder, stage.ContentCorrespondenceShape_orderStaged, &stage.ContentCorrespondenceShapeOrder, "mmp", "ContentCorrespondenceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder, stage.DiagramCorrespondence_orderStaged, &stage.DiagramCorrespondenceOrder, "mmp", "DiagramCorrespondence", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder, stage.DiagramCorrespondenceShape_orderStaged, &stage.DiagramCorrespondenceShapeOrder, "mmp", "DiagramCorrespondenceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramMmps, stage.DiagramMmp_stagedOrder, stage.DiagramMmp_orderStaged, &stage.DiagramMmpOrder, "mmp", "DiagramMmp", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "mmp", "Library", keepExportIdents)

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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {
			cs.GongSyncReverseInterfacesOnce(visited)
		}
	}
	if stage.BookStage != nil {
		for targetInst := range stage.BookStage.Books {
			targetInst.IF_to_sources = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.TargetBooks {
				if t != nil && stage.BookStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_sources, func(v book.IF_to_source) bool { return any(v) == any(srcInst) }) {
						t.IF_to_sources = append(t.IF_to_sources, srcInst)
					}
				}
			}
		}
	}
	if stage.BookStage != nil {
		for targetInst := range stage.BookStage.Chapters {
			targetInst.IF_to_sources = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.TargetChapters {
				if t != nil && stage.BookStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_sources, func(v book.IF_to_source) bool { return any(v) == any(srcInst) }) {
						t.IF_to_sources = append(t.IF_to_sources, srcInst)
					}
				}
			}
		}
		for _, srcInst := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
			for _, t := range srcInst.TargetChapters {
				if t != nil && stage.BookStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_sources, func(v book.IF_to_source) bool { return any(v) == any(srcInst) }) {
						t.IF_to_sources = append(t.IF_to_sources, srcInst)
					}
				}
			}
		}
	}
	if stage.BookStage != nil {
		for targetInst := range stage.BookStage.Images {
			targetInst.IF_to_sources = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
			for _, t := range srcInst.TargetImages {
				if t != nil && stage.BookStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_sources, func(v book.IF_to_source) bool { return any(v) == any(srcInst) }) {
						t.IF_to_sources = append(t.IF_to_sources, srcInst)
					}
				}
			}
		}
	}
	if stage.BookStage != nil {
		for targetInst := range stage.BookStage.Paragraphs {
			targetInst.IF_to_sources = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.TargetParagraphs {
				if t != nil && stage.BookStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_sources, func(v book.IF_to_source) bool { return any(v) == any(srcInst) }) {
						t.IF_to_sources = append(t.IF_to_sources, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Concepts {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureConcepts {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Concerns {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureConcerns {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Deliverables {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureDeliverables {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Diagrams {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
			for _, t := range srcInst.CaptureDiagrams {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Notes {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureNotes {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Requirements {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureRequirements {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Stakeholders {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureStakeholders {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for targetInst := range stage.CaptureStage.Views {
			targetInst.IF_to_book_correspondences = nil
		}
		for _, srcInst := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for _, t := range srcInst.CaptureViews {
				if t != nil && stage.CaptureStage.IsStaged(t) {
					if !slices.ContainsFunc(t.IF_to_book_correspondences, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(srcInst) }) {
						t.IF_to_book_correspondences = append(t.IF_to_book_correspondences, srcInst)
					}
				}
			}
		}
	}
}

// recomputeOrders recomputes the next order for each struct
// this is necessary because the order might have been incremented
// during the commits that have been discarded
// insertion point for max order recomputation
func (stage *Stage) recomputeOrders() {
	// insertion point for max order recomputation
	stage.BookTargetBookShapeOrder = __gong__recomputeOrder(stage, stage.BookTargetBookShape_stagedOrder)

	stage.BookTargetChapterShapeOrder = __gong__recomputeOrder(stage, stage.BookTargetChapterShape_stagedOrder)

	stage.BookTargetImageShapeOrder = __gong__recomputeOrder(stage, stage.BookTargetImageShape_stagedOrder)

	stage.BookTargetParagraphShapeOrder = __gong__recomputeOrder(stage, stage.BookTargetParagraphShape_stagedOrder)

	stage.CaptureConceptSetOrder = __gong__recomputeOrder(stage, stage.CaptureConceptSet_stagedOrder)

	stage.CaptureConceptSetShapeOrder = __gong__recomputeOrder(stage, stage.CaptureConceptSetShape_stagedOrder)

	stage.CaptureConceptShapeOrder = __gong__recomputeOrder(stage, stage.CaptureConceptShape_stagedOrder)

	stage.CaptureConcernShapeOrder = __gong__recomputeOrder(stage, stage.CaptureConcernShape_stagedOrder)

	stage.CaptureDeliverableShapeOrder = __gong__recomputeOrder(stage, stage.CaptureDeliverableShape_stagedOrder)

	stage.CaptureDiagramShapeOrder = __gong__recomputeOrder(stage, stage.CaptureDiagramShape_stagedOrder)

	stage.CaptureNoteShapeOrder = __gong__recomputeOrder(stage, stage.CaptureNoteShape_stagedOrder)

	stage.CaptureRequirementShapeOrder = __gong__recomputeOrder(stage, stage.CaptureRequirementShape_stagedOrder)

	stage.CaptureStakeholderShapeOrder = __gong__recomputeOrder(stage, stage.CaptureStakeholderShape_stagedOrder)

	stage.CaptureViewShapeOrder = __gong__recomputeOrder(stage, stage.CaptureViewShape_stagedOrder)

	stage.ContentCorrespondenceOrder = __gong__recomputeOrder(stage, stage.ContentCorrespondence_stagedOrder)

	stage.ContentCorrespondenceShapeOrder = __gong__recomputeOrder(stage, stage.ContentCorrespondenceShape_stagedOrder)

	stage.DiagramCorrespondenceOrder = __gong__recomputeOrder(stage, stage.DiagramCorrespondence_stagedOrder)

	stage.DiagramCorrespondenceShapeOrder = __gong__recomputeOrder(stage, stage.DiagramCorrespondenceShape_stagedOrder)

	stage.DiagramMmpOrder = __gong__recomputeOrder(stage, stage.DiagramMmp_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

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
func (*BookTargetBookShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder)
}

func (*BookTargetBookShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.BookTargetBookShape_orderStaged[order]
}

func (*BookTargetBookShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.BookTargetBookShapes_mapString
}

func (*BookTargetBookShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.BookTargetBookShapes
}

func (*BookTargetBookShape) GongNewInstance() any {
	return new(BookTargetBookShape)
}

func (*BookTargetChapterShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder)
}

func (*BookTargetChapterShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.BookTargetChapterShape_orderStaged[order]
}

func (*BookTargetChapterShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.BookTargetChapterShapes_mapString
}

func (*BookTargetChapterShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.BookTargetChapterShapes
}

func (*BookTargetChapterShape) GongNewInstance() any {
	return new(BookTargetChapterShape)
}

func (*BookTargetImageShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder)
}

func (*BookTargetImageShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.BookTargetImageShape_orderStaged[order]
}

func (*BookTargetImageShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.BookTargetImageShapes_mapString
}

func (*BookTargetImageShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.BookTargetImageShapes
}

func (*BookTargetImageShape) GongNewInstance() any {
	return new(BookTargetImageShape)
}

func (*BookTargetParagraphShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder)
}

func (*BookTargetParagraphShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.BookTargetParagraphShape_orderStaged[order]
}

func (*BookTargetParagraphShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.BookTargetParagraphShapes_mapString
}

func (*BookTargetParagraphShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.BookTargetParagraphShapes
}

func (*BookTargetParagraphShape) GongNewInstance() any {
	return new(BookTargetParagraphShape)
}

func (*CaptureConceptSet) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder)
}

func (*CaptureConceptSet) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureConceptSet_orderStaged[order]
}

func (*CaptureConceptSet) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureConceptSets_mapString
}

func (*CaptureConceptSet) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureConceptSets
}

func (*CaptureConceptSet) GongNewInstance() any {
	return new(CaptureConceptSet)
}

func (*CaptureConceptSetShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder)
}

func (*CaptureConceptSetShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureConceptSetShape_orderStaged[order]
}

func (*CaptureConceptSetShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureConceptSetShapes_mapString
}

func (*CaptureConceptSetShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureConceptSetShapes
}

func (*CaptureConceptSetShape) GongNewInstance() any {
	return new(CaptureConceptSetShape)
}

func (*CaptureConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder)
}

func (*CaptureConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureConceptShape_orderStaged[order]
}

func (*CaptureConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureConceptShapes_mapString
}

func (*CaptureConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureConceptShapes
}

func (*CaptureConceptShape) GongNewInstance() any {
	return new(CaptureConceptShape)
}

func (*CaptureConcernShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder)
}

func (*CaptureConcernShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureConcernShape_orderStaged[order]
}

func (*CaptureConcernShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureConcernShapes_mapString
}

func (*CaptureConcernShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureConcernShapes
}

func (*CaptureConcernShape) GongNewInstance() any {
	return new(CaptureConcernShape)
}

func (*CaptureDeliverableShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder)
}

func (*CaptureDeliverableShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureDeliverableShape_orderStaged[order]
}

func (*CaptureDeliverableShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureDeliverableShapes_mapString
}

func (*CaptureDeliverableShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureDeliverableShapes
}

func (*CaptureDeliverableShape) GongNewInstance() any {
	return new(CaptureDeliverableShape)
}

func (*CaptureDiagramShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder)
}

func (*CaptureDiagramShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureDiagramShape_orderStaged[order]
}

func (*CaptureDiagramShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureDiagramShapes_mapString
}

func (*CaptureDiagramShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureDiagramShapes
}

func (*CaptureDiagramShape) GongNewInstance() any {
	return new(CaptureDiagramShape)
}

func (*CaptureNoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder)
}

func (*CaptureNoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureNoteShape_orderStaged[order]
}

func (*CaptureNoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureNoteShapes_mapString
}

func (*CaptureNoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureNoteShapes
}

func (*CaptureNoteShape) GongNewInstance() any {
	return new(CaptureNoteShape)
}

func (*CaptureRequirementShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder)
}

func (*CaptureRequirementShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureRequirementShape_orderStaged[order]
}

func (*CaptureRequirementShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureRequirementShapes_mapString
}

func (*CaptureRequirementShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureRequirementShapes
}

func (*CaptureRequirementShape) GongNewInstance() any {
	return new(CaptureRequirementShape)
}

func (*CaptureStakeholderShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder)
}

func (*CaptureStakeholderShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureStakeholderShape_orderStaged[order]
}

func (*CaptureStakeholderShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureStakeholderShapes_mapString
}

func (*CaptureStakeholderShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureStakeholderShapes
}

func (*CaptureStakeholderShape) GongNewInstance() any {
	return new(CaptureStakeholderShape)
}

func (*CaptureViewShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder)
}

func (*CaptureViewShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.CaptureViewShape_orderStaged[order]
}

func (*CaptureViewShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.CaptureViewShapes_mapString
}

func (*CaptureViewShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.CaptureViewShapes
}

func (*CaptureViewShape) GongNewInstance() any {
	return new(CaptureViewShape)
}

func (*ContentCorrespondence) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder)
}

func (*ContentCorrespondence) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ContentCorrespondence_orderStaged[order]
}

func (*ContentCorrespondence) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ContentCorrespondences_mapString
}

func (*ContentCorrespondence) GongGetInstancesSet(stage *Stage) any {
	return &stage.ContentCorrespondences
}

func (*ContentCorrespondence) GongNewInstance() any {
	return new(ContentCorrespondence)
}

func (*ContentCorrespondenceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder)
}

func (*ContentCorrespondenceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ContentCorrespondenceShape_orderStaged[order]
}

func (*ContentCorrespondenceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ContentCorrespondenceShapes_mapString
}

func (*ContentCorrespondenceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ContentCorrespondenceShapes
}

func (*ContentCorrespondenceShape) GongNewInstance() any {
	return new(ContentCorrespondenceShape)
}

func (*DiagramCorrespondence) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder)
}

func (*DiagramCorrespondence) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramCorrespondence_orderStaged[order]
}

func (*DiagramCorrespondence) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramCorrespondences_mapString
}

func (*DiagramCorrespondence) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramCorrespondences
}

func (*DiagramCorrespondence) GongNewInstance() any {
	return new(DiagramCorrespondence)
}

func (*DiagramCorrespondenceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder)
}

func (*DiagramCorrespondenceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramCorrespondenceShape_orderStaged[order]
}

func (*DiagramCorrespondenceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramCorrespondenceShapes_mapString
}

func (*DiagramCorrespondenceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramCorrespondenceShapes
}

func (*DiagramCorrespondenceShape) GongNewInstance() any {
	return new(DiagramCorrespondenceShape)
}

func (*DiagramMmp) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramMmps, stage.DiagramMmp_stagedOrder)
}

func (*DiagramMmp) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramMmp_orderStaged[order]
}

func (*DiagramMmp) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramMmps_mapString
}

func (*DiagramMmp) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramMmps
}

func (*DiagramMmp) GongNewInstance() any {
	return new(DiagramMmp)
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
	return "github.com/fullstack-lang/gong/dsm/mmp/go/models"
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
		BookTargetBookShapes:           make(map[*BookTargetBookShape]struct{}),
		BookTargetBookShapes_mapString: make(map[string]*BookTargetBookShape),

		BookTargetChapterShapes:           make(map[*BookTargetChapterShape]struct{}),
		BookTargetChapterShapes_mapString: make(map[string]*BookTargetChapterShape),

		BookTargetImageShapes:           make(map[*BookTargetImageShape]struct{}),
		BookTargetImageShapes_mapString: make(map[string]*BookTargetImageShape),

		BookTargetParagraphShapes:           make(map[*BookTargetParagraphShape]struct{}),
		BookTargetParagraphShapes_mapString: make(map[string]*BookTargetParagraphShape),

		CaptureConceptSets:           make(map[*CaptureConceptSet]struct{}),
		CaptureConceptSets_mapString: make(map[string]*CaptureConceptSet),

		CaptureConceptSetShapes:           make(map[*CaptureConceptSetShape]struct{}),
		CaptureConceptSetShapes_mapString: make(map[string]*CaptureConceptSetShape),

		CaptureConceptShapes:           make(map[*CaptureConceptShape]struct{}),
		CaptureConceptShapes_mapString: make(map[string]*CaptureConceptShape),

		CaptureConcernShapes:           make(map[*CaptureConcernShape]struct{}),
		CaptureConcernShapes_mapString: make(map[string]*CaptureConcernShape),

		CaptureDeliverableShapes:           make(map[*CaptureDeliverableShape]struct{}),
		CaptureDeliverableShapes_mapString: make(map[string]*CaptureDeliverableShape),

		CaptureDiagramShapes:           make(map[*CaptureDiagramShape]struct{}),
		CaptureDiagramShapes_mapString: make(map[string]*CaptureDiagramShape),

		CaptureNoteShapes:           make(map[*CaptureNoteShape]struct{}),
		CaptureNoteShapes_mapString: make(map[string]*CaptureNoteShape),

		CaptureRequirementShapes:           make(map[*CaptureRequirementShape]struct{}),
		CaptureRequirementShapes_mapString: make(map[string]*CaptureRequirementShape),

		CaptureStakeholderShapes:           make(map[*CaptureStakeholderShape]struct{}),
		CaptureStakeholderShapes_mapString: make(map[string]*CaptureStakeholderShape),

		CaptureViewShapes:           make(map[*CaptureViewShape]struct{}),
		CaptureViewShapes_mapString: make(map[string]*CaptureViewShape),

		ContentCorrespondences:           make(map[*ContentCorrespondence]struct{}),
		ContentCorrespondences_mapString: make(map[string]*ContentCorrespondence),

		ContentCorrespondenceShapes:           make(map[*ContentCorrespondenceShape]struct{}),
		ContentCorrespondenceShapes_mapString: make(map[string]*ContentCorrespondenceShape),

		DiagramCorrespondences:           make(map[*DiagramCorrespondence]struct{}),
		DiagramCorrespondences_mapString: make(map[string]*DiagramCorrespondence),

		DiagramCorrespondenceShapes:           make(map[*DiagramCorrespondenceShape]struct{}),
		DiagramCorrespondenceShapes_mapString: make(map[string]*DiagramCorrespondenceShape),

		DiagramMmps:           make(map[*DiagramMmp]struct{}),
		DiagramMmps_mapString: make(map[string]*DiagramMmp),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		BookTargetBookShape_stagedOrder: make(map[*BookTargetBookShape]uint),
		BookTargetBookShape_orderStaged: make(map[uint]*BookTargetBookShape),
		BookTargetBookShapes_reference:  make(map[*BookTargetBookShape]*BookTargetBookShape),

		BookTargetChapterShape_stagedOrder: make(map[*BookTargetChapterShape]uint),
		BookTargetChapterShape_orderStaged: make(map[uint]*BookTargetChapterShape),
		BookTargetChapterShapes_reference:  make(map[*BookTargetChapterShape]*BookTargetChapterShape),

		BookTargetImageShape_stagedOrder: make(map[*BookTargetImageShape]uint),
		BookTargetImageShape_orderStaged: make(map[uint]*BookTargetImageShape),
		BookTargetImageShapes_reference:  make(map[*BookTargetImageShape]*BookTargetImageShape),

		BookTargetParagraphShape_stagedOrder: make(map[*BookTargetParagraphShape]uint),
		BookTargetParagraphShape_orderStaged: make(map[uint]*BookTargetParagraphShape),
		BookTargetParagraphShapes_reference:  make(map[*BookTargetParagraphShape]*BookTargetParagraphShape),

		CaptureConceptSet_stagedOrder: make(map[*CaptureConceptSet]uint),
		CaptureConceptSet_orderStaged: make(map[uint]*CaptureConceptSet),
		CaptureConceptSets_reference:  make(map[*CaptureConceptSet]*CaptureConceptSet),

		CaptureConceptSetShape_stagedOrder: make(map[*CaptureConceptSetShape]uint),
		CaptureConceptSetShape_orderStaged: make(map[uint]*CaptureConceptSetShape),
		CaptureConceptSetShapes_reference:  make(map[*CaptureConceptSetShape]*CaptureConceptSetShape),

		CaptureConceptShape_stagedOrder: make(map[*CaptureConceptShape]uint),
		CaptureConceptShape_orderStaged: make(map[uint]*CaptureConceptShape),
		CaptureConceptShapes_reference:  make(map[*CaptureConceptShape]*CaptureConceptShape),

		CaptureConcernShape_stagedOrder: make(map[*CaptureConcernShape]uint),
		CaptureConcernShape_orderStaged: make(map[uint]*CaptureConcernShape),
		CaptureConcernShapes_reference:  make(map[*CaptureConcernShape]*CaptureConcernShape),

		CaptureDeliverableShape_stagedOrder: make(map[*CaptureDeliverableShape]uint),
		CaptureDeliverableShape_orderStaged: make(map[uint]*CaptureDeliverableShape),
		CaptureDeliverableShapes_reference:  make(map[*CaptureDeliverableShape]*CaptureDeliverableShape),

		CaptureDiagramShape_stagedOrder: make(map[*CaptureDiagramShape]uint),
		CaptureDiagramShape_orderStaged: make(map[uint]*CaptureDiagramShape),
		CaptureDiagramShapes_reference:  make(map[*CaptureDiagramShape]*CaptureDiagramShape),

		CaptureNoteShape_stagedOrder: make(map[*CaptureNoteShape]uint),
		CaptureNoteShape_orderStaged: make(map[uint]*CaptureNoteShape),
		CaptureNoteShapes_reference:  make(map[*CaptureNoteShape]*CaptureNoteShape),

		CaptureRequirementShape_stagedOrder: make(map[*CaptureRequirementShape]uint),
		CaptureRequirementShape_orderStaged: make(map[uint]*CaptureRequirementShape),
		CaptureRequirementShapes_reference:  make(map[*CaptureRequirementShape]*CaptureRequirementShape),

		CaptureStakeholderShape_stagedOrder: make(map[*CaptureStakeholderShape]uint),
		CaptureStakeholderShape_orderStaged: make(map[uint]*CaptureStakeholderShape),
		CaptureStakeholderShapes_reference:  make(map[*CaptureStakeholderShape]*CaptureStakeholderShape),

		CaptureViewShape_stagedOrder: make(map[*CaptureViewShape]uint),
		CaptureViewShape_orderStaged: make(map[uint]*CaptureViewShape),
		CaptureViewShapes_reference:  make(map[*CaptureViewShape]*CaptureViewShape),

		ContentCorrespondence_stagedOrder: make(map[*ContentCorrespondence]uint),
		ContentCorrespondence_orderStaged: make(map[uint]*ContentCorrespondence),
		ContentCorrespondences_reference:  make(map[*ContentCorrespondence]*ContentCorrespondence),

		ContentCorrespondenceShape_stagedOrder: make(map[*ContentCorrespondenceShape]uint),
		ContentCorrespondenceShape_orderStaged: make(map[uint]*ContentCorrespondenceShape),
		ContentCorrespondenceShapes_reference:  make(map[*ContentCorrespondenceShape]*ContentCorrespondenceShape),

		DiagramCorrespondence_stagedOrder: make(map[*DiagramCorrespondence]uint),
		DiagramCorrespondence_orderStaged: make(map[uint]*DiagramCorrespondence),
		DiagramCorrespondences_reference:  make(map[*DiagramCorrespondence]*DiagramCorrespondence),

		DiagramCorrespondenceShape_stagedOrder: make(map[*DiagramCorrespondenceShape]uint),
		DiagramCorrespondenceShape_orderStaged: make(map[uint]*DiagramCorrespondenceShape),
		DiagramCorrespondenceShapes_reference:  make(map[*DiagramCorrespondenceShape]*DiagramCorrespondenceShape),

		DiagramMmp_stagedOrder: make(map[*DiagramMmp]uint),
		DiagramMmp_orderStaged: make(map[uint]*DiagramMmp),
		DiagramMmps_reference:  make(map[*DiagramMmp]*DiagramMmp),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"BookTargetBookShape": &BookTargetBookShapeUnmarshaller{},

			"BookTargetChapterShape": &BookTargetChapterShapeUnmarshaller{},

			"BookTargetImageShape": &BookTargetImageShapeUnmarshaller{},

			"BookTargetParagraphShape": &BookTargetParagraphShapeUnmarshaller{},

			"CaptureConceptSet": &CaptureConceptSetUnmarshaller{},

			"CaptureConceptSetShape": &CaptureConceptSetShapeUnmarshaller{},

			"CaptureConceptShape": &CaptureConceptShapeUnmarshaller{},

			"CaptureConcernShape": &CaptureConcernShapeUnmarshaller{},

			"CaptureDeliverableShape": &CaptureDeliverableShapeUnmarshaller{},

			"CaptureDiagramShape": &CaptureDiagramShapeUnmarshaller{},

			"CaptureNoteShape": &CaptureNoteShapeUnmarshaller{},

			"CaptureRequirementShape": &CaptureRequirementShapeUnmarshaller{},

			"CaptureStakeholderShape": &CaptureStakeholderShapeUnmarshaller{},

			"CaptureViewShape": &CaptureViewShapeUnmarshaller{},

			"ContentCorrespondence": &ContentCorrespondenceUnmarshaller{},

			"ContentCorrespondenceShape": &ContentCorrespondenceShapeUnmarshaller{},

			"DiagramCorrespondence": &DiagramCorrespondenceUnmarshaller{},

			"DiagramCorrespondenceShape": &DiagramCorrespondenceShapeUnmarshaller{},

			"DiagramMmp": &DiagramMmpUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			// end of insertion point
		},
	}
	stage.StageCore.SetName(name)
	stage.StageCore.SetNavigationMode(GongNavigationModeNormal)
	subPath_BookStage := "book"
	if name != "" {
		subPath_BookStage = name + "_book"
	}
	stage.BookStage = book.NewStage(subPath_BookStage)
	subPath_CaptureStage := "capture"
	if name != "" {
		subPath_CaptureStage = name + "_capture"
	}
	stage.CaptureStage = capture.NewStage(subPath_CaptureStage)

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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.BookStage.Commit()
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongCommitOnce(map[any]bool) }); ok {
			cs.GongCommitOnce(visited)
		} else {
			stage.CaptureStage.Commit()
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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {
			cs.GongAfterCommitOnce(visited)
		}
	}
	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

func (stage *Stage) ComputeInstancesNb() {
	if stage.BookStage != nil {
		stage.BookStage.ComputeInstancesNb()
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.ComputeInstancesNb()
	}
	// insertion point for computing the map of number of instances per gongstruct
	stage.Map_GongStructName_InstancesNb["BookTargetBookShape"] = len(stage.BookTargetBookShapes)
	stage.Map_GongStructName_InstancesNb["BookTargetChapterShape"] = len(stage.BookTargetChapterShapes)
	stage.Map_GongStructName_InstancesNb["BookTargetImageShape"] = len(stage.BookTargetImageShapes)
	stage.Map_GongStructName_InstancesNb["BookTargetParagraphShape"] = len(stage.BookTargetParagraphShapes)
	stage.Map_GongStructName_InstancesNb["CaptureConceptSet"] = len(stage.CaptureConceptSets)
	stage.Map_GongStructName_InstancesNb["CaptureConceptSetShape"] = len(stage.CaptureConceptSetShapes)
	stage.Map_GongStructName_InstancesNb["CaptureConceptShape"] = len(stage.CaptureConceptShapes)
	stage.Map_GongStructName_InstancesNb["CaptureConcernShape"] = len(stage.CaptureConcernShapes)
	stage.Map_GongStructName_InstancesNb["CaptureDeliverableShape"] = len(stage.CaptureDeliverableShapes)
	stage.Map_GongStructName_InstancesNb["CaptureDiagramShape"] = len(stage.CaptureDiagramShapes)
	stage.Map_GongStructName_InstancesNb["CaptureNoteShape"] = len(stage.CaptureNoteShapes)
	stage.Map_GongStructName_InstancesNb["CaptureRequirementShape"] = len(stage.CaptureRequirementShapes)
	stage.Map_GongStructName_InstancesNb["CaptureStakeholderShape"] = len(stage.CaptureStakeholderShapes)
	stage.Map_GongStructName_InstancesNb["CaptureViewShape"] = len(stage.CaptureViewShapes)
	stage.Map_GongStructName_InstancesNb["ContentCorrespondence"] = len(stage.ContentCorrespondences)
	stage.Map_GongStructName_InstancesNb["ContentCorrespondenceShape"] = len(stage.ContentCorrespondenceShapes)
	stage.Map_GongStructName_InstancesNb["DiagramCorrespondence"] = len(stage.DiagramCorrespondences)
	stage.Map_GongStructName_InstancesNb["DiagramCorrespondenceShape"] = len(stage.DiagramCorrespondenceShapes)
	stage.Map_GongStructName_InstancesNb["DiagramMmp"] = len(stage.DiagramMmps)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
}

func (stage *Stage) Checkout() {
	stage.GongCheckoutOnce(make(map[any]bool))
}

func (stage *Stage) GongCheckoutOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.BookStage.Checkout()
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongCheckoutOnce(map[any]bool) }); ok {
			cs.GongCheckoutOnce(visited)
		} else {
			stage.CaptureStage.Checkout()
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
// Stage puts booktargetbookshape to the model stage
func (booktargetbookshape *BookTargetBookShape) Stage(stage *Stage) *BookTargetBookShape {
	__gong__stage(stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder, stage.BookTargetBookShape_orderStaged, &stage.BookTargetBookShapeOrder, stage.BookTargetBookShapes_mapString, booktargetbookshape, booktargetbookshape.Name)
	return booktargetbookshape
}

// StagePreserveOrder puts booktargetbookshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookTargetBookShapeOrder
// - update stage.BookTargetBookShapeOrder accordingly
func (booktargetbookshape *BookTargetBookShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder, stage.BookTargetBookShape_orderStaged, &stage.BookTargetBookShapeOrder, stage.BookTargetBookShapes_mapString, booktargetbookshape, order, booktargetbookshape.Name)
}

// Unstage removes booktargetbookshape off the model stage
func (booktargetbookshape *BookTargetBookShape) Unstage(stage *Stage) *BookTargetBookShape {
	__gong__unstage(stage.BookTargetBookShapes, stage.BookTargetBookShapes_mapString, booktargetbookshape, booktargetbookshape.Name)
	return booktargetbookshape
}

// UnstageVoid removes booktargetbookshape off the model stage
func (booktargetbookshape *BookTargetBookShape) UnstageVoid(stage *Stage) {
	booktargetbookshape.Unstage(stage)
}

func (booktargetbookshape *BookTargetBookShape) StageVoid(stage *Stage) {
	booktargetbookshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (booktargetbookshape *BookTargetBookShape) GetName() (res string) {
	if booktargetbookshape == nil {
		return ""
	}
	return booktargetbookshape.Name
}

// for satisfaction of GongStruct interface
func (booktargetbookshape *BookTargetBookShape) SetName(name string) {
	booktargetbookshape.Name = name
}

// Stage puts booktargetchaptershape to the model stage
func (booktargetchaptershape *BookTargetChapterShape) Stage(stage *Stage) *BookTargetChapterShape {
	__gong__stage(stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder, stage.BookTargetChapterShape_orderStaged, &stage.BookTargetChapterShapeOrder, stage.BookTargetChapterShapes_mapString, booktargetchaptershape, booktargetchaptershape.Name)
	return booktargetchaptershape
}

// StagePreserveOrder puts booktargetchaptershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookTargetChapterShapeOrder
// - update stage.BookTargetChapterShapeOrder accordingly
func (booktargetchaptershape *BookTargetChapterShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder, stage.BookTargetChapterShape_orderStaged, &stage.BookTargetChapterShapeOrder, stage.BookTargetChapterShapes_mapString, booktargetchaptershape, order, booktargetchaptershape.Name)
}

// Unstage removes booktargetchaptershape off the model stage
func (booktargetchaptershape *BookTargetChapterShape) Unstage(stage *Stage) *BookTargetChapterShape {
	__gong__unstage(stage.BookTargetChapterShapes, stage.BookTargetChapterShapes_mapString, booktargetchaptershape, booktargetchaptershape.Name)
	return booktargetchaptershape
}

// UnstageVoid removes booktargetchaptershape off the model stage
func (booktargetchaptershape *BookTargetChapterShape) UnstageVoid(stage *Stage) {
	booktargetchaptershape.Unstage(stage)
}

func (booktargetchaptershape *BookTargetChapterShape) StageVoid(stage *Stage) {
	booktargetchaptershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (booktargetchaptershape *BookTargetChapterShape) GetName() (res string) {
	if booktargetchaptershape == nil {
		return ""
	}
	return booktargetchaptershape.Name
}

// for satisfaction of GongStruct interface
func (booktargetchaptershape *BookTargetChapterShape) SetName(name string) {
	booktargetchaptershape.Name = name
}

// Stage puts booktargetimageshape to the model stage
func (booktargetimageshape *BookTargetImageShape) Stage(stage *Stage) *BookTargetImageShape {
	__gong__stage(stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder, stage.BookTargetImageShape_orderStaged, &stage.BookTargetImageShapeOrder, stage.BookTargetImageShapes_mapString, booktargetimageshape, booktargetimageshape.Name)
	return booktargetimageshape
}

// StagePreserveOrder puts booktargetimageshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookTargetImageShapeOrder
// - update stage.BookTargetImageShapeOrder accordingly
func (booktargetimageshape *BookTargetImageShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder, stage.BookTargetImageShape_orderStaged, &stage.BookTargetImageShapeOrder, stage.BookTargetImageShapes_mapString, booktargetimageshape, order, booktargetimageshape.Name)
}

// Unstage removes booktargetimageshape off the model stage
func (booktargetimageshape *BookTargetImageShape) Unstage(stage *Stage) *BookTargetImageShape {
	__gong__unstage(stage.BookTargetImageShapes, stage.BookTargetImageShapes_mapString, booktargetimageshape, booktargetimageshape.Name)
	return booktargetimageshape
}

// UnstageVoid removes booktargetimageshape off the model stage
func (booktargetimageshape *BookTargetImageShape) UnstageVoid(stage *Stage) {
	booktargetimageshape.Unstage(stage)
}

func (booktargetimageshape *BookTargetImageShape) StageVoid(stage *Stage) {
	booktargetimageshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (booktargetimageshape *BookTargetImageShape) GetName() (res string) {
	if booktargetimageshape == nil {
		return ""
	}
	return booktargetimageshape.Name
}

// for satisfaction of GongStruct interface
func (booktargetimageshape *BookTargetImageShape) SetName(name string) {
	booktargetimageshape.Name = name
}

// Stage puts booktargetparagraphshape to the model stage
func (booktargetparagraphshape *BookTargetParagraphShape) Stage(stage *Stage) *BookTargetParagraphShape {
	__gong__stage(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder, stage.BookTargetParagraphShape_orderStaged, &stage.BookTargetParagraphShapeOrder, stage.BookTargetParagraphShapes_mapString, booktargetparagraphshape, booktargetparagraphshape.Name)
	return booktargetparagraphshape
}

// StagePreserveOrder puts booktargetparagraphshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.BookTargetParagraphShapeOrder
// - update stage.BookTargetParagraphShapeOrder accordingly
func (booktargetparagraphshape *BookTargetParagraphShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder, stage.BookTargetParagraphShape_orderStaged, &stage.BookTargetParagraphShapeOrder, stage.BookTargetParagraphShapes_mapString, booktargetparagraphshape, order, booktargetparagraphshape.Name)
}

// Unstage removes booktargetparagraphshape off the model stage
func (booktargetparagraphshape *BookTargetParagraphShape) Unstage(stage *Stage) *BookTargetParagraphShape {
	__gong__unstage(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShapes_mapString, booktargetparagraphshape, booktargetparagraphshape.Name)
	return booktargetparagraphshape
}

// UnstageVoid removes booktargetparagraphshape off the model stage
func (booktargetparagraphshape *BookTargetParagraphShape) UnstageVoid(stage *Stage) {
	booktargetparagraphshape.Unstage(stage)
}

func (booktargetparagraphshape *BookTargetParagraphShape) StageVoid(stage *Stage) {
	booktargetparagraphshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (booktargetparagraphshape *BookTargetParagraphShape) GetName() (res string) {
	if booktargetparagraphshape == nil {
		return ""
	}
	return booktargetparagraphshape.Name
}

// for satisfaction of GongStruct interface
func (booktargetparagraphshape *BookTargetParagraphShape) SetName(name string) {
	booktargetparagraphshape.Name = name
}

// Stage puts captureconceptset to the model stage
func (captureconceptset *CaptureConceptSet) Stage(stage *Stage) *CaptureConceptSet {
	__gong__stage(stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder, stage.CaptureConceptSet_orderStaged, &stage.CaptureConceptSetOrder, stage.CaptureConceptSets_mapString, captureconceptset, captureconceptset.Name)
	return captureconceptset
}

// StagePreserveOrder puts captureconceptset to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureConceptSetOrder
// - update stage.CaptureConceptSetOrder accordingly
func (captureconceptset *CaptureConceptSet) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder, stage.CaptureConceptSet_orderStaged, &stage.CaptureConceptSetOrder, stage.CaptureConceptSets_mapString, captureconceptset, order, captureconceptset.Name)
}

// Unstage removes captureconceptset off the model stage
func (captureconceptset *CaptureConceptSet) Unstage(stage *Stage) *CaptureConceptSet {
	__gong__unstage(stage.CaptureConceptSets, stage.CaptureConceptSets_mapString, captureconceptset, captureconceptset.Name)
	return captureconceptset
}

// UnstageVoid removes captureconceptset off the model stage
func (captureconceptset *CaptureConceptSet) UnstageVoid(stage *Stage) {
	captureconceptset.Unstage(stage)
}

func (captureconceptset *CaptureConceptSet) StageVoid(stage *Stage) {
	captureconceptset.Stage(stage)
}

// for satisfaction of GongStruct interface
func (captureconceptset *CaptureConceptSet) GetName() (res string) {
	if captureconceptset == nil {
		return ""
	}
	return captureconceptset.Name
}

// for satisfaction of GongStruct interface
func (captureconceptset *CaptureConceptSet) SetName(name string) {
	captureconceptset.Name = name
}

// Stage puts captureconceptsetshape to the model stage
func (captureconceptsetshape *CaptureConceptSetShape) Stage(stage *Stage) *CaptureConceptSetShape {
	__gong__stage(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder, stage.CaptureConceptSetShape_orderStaged, &stage.CaptureConceptSetShapeOrder, stage.CaptureConceptSetShapes_mapString, captureconceptsetshape, captureconceptsetshape.Name)
	return captureconceptsetshape
}

// StagePreserveOrder puts captureconceptsetshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureConceptSetShapeOrder
// - update stage.CaptureConceptSetShapeOrder accordingly
func (captureconceptsetshape *CaptureConceptSetShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder, stage.CaptureConceptSetShape_orderStaged, &stage.CaptureConceptSetShapeOrder, stage.CaptureConceptSetShapes_mapString, captureconceptsetshape, order, captureconceptsetshape.Name)
}

// Unstage removes captureconceptsetshape off the model stage
func (captureconceptsetshape *CaptureConceptSetShape) Unstage(stage *Stage) *CaptureConceptSetShape {
	__gong__unstage(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShapes_mapString, captureconceptsetshape, captureconceptsetshape.Name)
	return captureconceptsetshape
}

// UnstageVoid removes captureconceptsetshape off the model stage
func (captureconceptsetshape *CaptureConceptSetShape) UnstageVoid(stage *Stage) {
	captureconceptsetshape.Unstage(stage)
}

func (captureconceptsetshape *CaptureConceptSetShape) StageVoid(stage *Stage) {
	captureconceptsetshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (captureconceptsetshape *CaptureConceptSetShape) GetName() (res string) {
	if captureconceptsetshape == nil {
		return ""
	}
	return captureconceptsetshape.Name
}

// for satisfaction of GongStruct interface
func (captureconceptsetshape *CaptureConceptSetShape) SetName(name string) {
	captureconceptsetshape.Name = name
}

// Stage puts captureconceptshape to the model stage
func (captureconceptshape *CaptureConceptShape) Stage(stage *Stage) *CaptureConceptShape {
	__gong__stage(stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder, stage.CaptureConceptShape_orderStaged, &stage.CaptureConceptShapeOrder, stage.CaptureConceptShapes_mapString, captureconceptshape, captureconceptshape.Name)
	return captureconceptshape
}

// StagePreserveOrder puts captureconceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureConceptShapeOrder
// - update stage.CaptureConceptShapeOrder accordingly
func (captureconceptshape *CaptureConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder, stage.CaptureConceptShape_orderStaged, &stage.CaptureConceptShapeOrder, stage.CaptureConceptShapes_mapString, captureconceptshape, order, captureconceptshape.Name)
}

// Unstage removes captureconceptshape off the model stage
func (captureconceptshape *CaptureConceptShape) Unstage(stage *Stage) *CaptureConceptShape {
	__gong__unstage(stage.CaptureConceptShapes, stage.CaptureConceptShapes_mapString, captureconceptshape, captureconceptshape.Name)
	return captureconceptshape
}

// UnstageVoid removes captureconceptshape off the model stage
func (captureconceptshape *CaptureConceptShape) UnstageVoid(stage *Stage) {
	captureconceptshape.Unstage(stage)
}

func (captureconceptshape *CaptureConceptShape) StageVoid(stage *Stage) {
	captureconceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (captureconceptshape *CaptureConceptShape) GetName() (res string) {
	if captureconceptshape == nil {
		return ""
	}
	return captureconceptshape.Name
}

// for satisfaction of GongStruct interface
func (captureconceptshape *CaptureConceptShape) SetName(name string) {
	captureconceptshape.Name = name
}

// Stage puts captureconcernshape to the model stage
func (captureconcernshape *CaptureConcernShape) Stage(stage *Stage) *CaptureConcernShape {
	__gong__stage(stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder, stage.CaptureConcernShape_orderStaged, &stage.CaptureConcernShapeOrder, stage.CaptureConcernShapes_mapString, captureconcernshape, captureconcernshape.Name)
	return captureconcernshape
}

// StagePreserveOrder puts captureconcernshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureConcernShapeOrder
// - update stage.CaptureConcernShapeOrder accordingly
func (captureconcernshape *CaptureConcernShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder, stage.CaptureConcernShape_orderStaged, &stage.CaptureConcernShapeOrder, stage.CaptureConcernShapes_mapString, captureconcernshape, order, captureconcernshape.Name)
}

// Unstage removes captureconcernshape off the model stage
func (captureconcernshape *CaptureConcernShape) Unstage(stage *Stage) *CaptureConcernShape {
	__gong__unstage(stage.CaptureConcernShapes, stage.CaptureConcernShapes_mapString, captureconcernshape, captureconcernshape.Name)
	return captureconcernshape
}

// UnstageVoid removes captureconcernshape off the model stage
func (captureconcernshape *CaptureConcernShape) UnstageVoid(stage *Stage) {
	captureconcernshape.Unstage(stage)
}

func (captureconcernshape *CaptureConcernShape) StageVoid(stage *Stage) {
	captureconcernshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (captureconcernshape *CaptureConcernShape) GetName() (res string) {
	if captureconcernshape == nil {
		return ""
	}
	return captureconcernshape.Name
}

// for satisfaction of GongStruct interface
func (captureconcernshape *CaptureConcernShape) SetName(name string) {
	captureconcernshape.Name = name
}

// Stage puts capturedeliverableshape to the model stage
func (capturedeliverableshape *CaptureDeliverableShape) Stage(stage *Stage) *CaptureDeliverableShape {
	__gong__stage(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder, stage.CaptureDeliverableShape_orderStaged, &stage.CaptureDeliverableShapeOrder, stage.CaptureDeliverableShapes_mapString, capturedeliverableshape, capturedeliverableshape.Name)
	return capturedeliverableshape
}

// StagePreserveOrder puts capturedeliverableshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureDeliverableShapeOrder
// - update stage.CaptureDeliverableShapeOrder accordingly
func (capturedeliverableshape *CaptureDeliverableShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder, stage.CaptureDeliverableShape_orderStaged, &stage.CaptureDeliverableShapeOrder, stage.CaptureDeliverableShapes_mapString, capturedeliverableshape, order, capturedeliverableshape.Name)
}

// Unstage removes capturedeliverableshape off the model stage
func (capturedeliverableshape *CaptureDeliverableShape) Unstage(stage *Stage) *CaptureDeliverableShape {
	__gong__unstage(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShapes_mapString, capturedeliverableshape, capturedeliverableshape.Name)
	return capturedeliverableshape
}

// UnstageVoid removes capturedeliverableshape off the model stage
func (capturedeliverableshape *CaptureDeliverableShape) UnstageVoid(stage *Stage) {
	capturedeliverableshape.Unstage(stage)
}

func (capturedeliverableshape *CaptureDeliverableShape) StageVoid(stage *Stage) {
	capturedeliverableshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (capturedeliverableshape *CaptureDeliverableShape) GetName() (res string) {
	if capturedeliverableshape == nil {
		return ""
	}
	return capturedeliverableshape.Name
}

// for satisfaction of GongStruct interface
func (capturedeliverableshape *CaptureDeliverableShape) SetName(name string) {
	capturedeliverableshape.Name = name
}

// Stage puts capturediagramshape to the model stage
func (capturediagramshape *CaptureDiagramShape) Stage(stage *Stage) *CaptureDiagramShape {
	__gong__stage(stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder, stage.CaptureDiagramShape_orderStaged, &stage.CaptureDiagramShapeOrder, stage.CaptureDiagramShapes_mapString, capturediagramshape, capturediagramshape.Name)
	return capturediagramshape
}

// StagePreserveOrder puts capturediagramshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureDiagramShapeOrder
// - update stage.CaptureDiagramShapeOrder accordingly
func (capturediagramshape *CaptureDiagramShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder, stage.CaptureDiagramShape_orderStaged, &stage.CaptureDiagramShapeOrder, stage.CaptureDiagramShapes_mapString, capturediagramshape, order, capturediagramshape.Name)
}

// Unstage removes capturediagramshape off the model stage
func (capturediagramshape *CaptureDiagramShape) Unstage(stage *Stage) *CaptureDiagramShape {
	__gong__unstage(stage.CaptureDiagramShapes, stage.CaptureDiagramShapes_mapString, capturediagramshape, capturediagramshape.Name)
	return capturediagramshape
}

// UnstageVoid removes capturediagramshape off the model stage
func (capturediagramshape *CaptureDiagramShape) UnstageVoid(stage *Stage) {
	capturediagramshape.Unstage(stage)
}

func (capturediagramshape *CaptureDiagramShape) StageVoid(stage *Stage) {
	capturediagramshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (capturediagramshape *CaptureDiagramShape) GetName() (res string) {
	if capturediagramshape == nil {
		return ""
	}
	return capturediagramshape.Name
}

// for satisfaction of GongStruct interface
func (capturediagramshape *CaptureDiagramShape) SetName(name string) {
	capturediagramshape.Name = name
}

// Stage puts capturenoteshape to the model stage
func (capturenoteshape *CaptureNoteShape) Stage(stage *Stage) *CaptureNoteShape {
	__gong__stage(stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder, stage.CaptureNoteShape_orderStaged, &stage.CaptureNoteShapeOrder, stage.CaptureNoteShapes_mapString, capturenoteshape, capturenoteshape.Name)
	return capturenoteshape
}

// StagePreserveOrder puts capturenoteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureNoteShapeOrder
// - update stage.CaptureNoteShapeOrder accordingly
func (capturenoteshape *CaptureNoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder, stage.CaptureNoteShape_orderStaged, &stage.CaptureNoteShapeOrder, stage.CaptureNoteShapes_mapString, capturenoteshape, order, capturenoteshape.Name)
}

// Unstage removes capturenoteshape off the model stage
func (capturenoteshape *CaptureNoteShape) Unstage(stage *Stage) *CaptureNoteShape {
	__gong__unstage(stage.CaptureNoteShapes, stage.CaptureNoteShapes_mapString, capturenoteshape, capturenoteshape.Name)
	return capturenoteshape
}

// UnstageVoid removes capturenoteshape off the model stage
func (capturenoteshape *CaptureNoteShape) UnstageVoid(stage *Stage) {
	capturenoteshape.Unstage(stage)
}

func (capturenoteshape *CaptureNoteShape) StageVoid(stage *Stage) {
	capturenoteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (capturenoteshape *CaptureNoteShape) GetName() (res string) {
	if capturenoteshape == nil {
		return ""
	}
	return capturenoteshape.Name
}

// for satisfaction of GongStruct interface
func (capturenoteshape *CaptureNoteShape) SetName(name string) {
	capturenoteshape.Name = name
}

// Stage puts capturerequirementshape to the model stage
func (capturerequirementshape *CaptureRequirementShape) Stage(stage *Stage) *CaptureRequirementShape {
	__gong__stage(stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder, stage.CaptureRequirementShape_orderStaged, &stage.CaptureRequirementShapeOrder, stage.CaptureRequirementShapes_mapString, capturerequirementshape, capturerequirementshape.Name)
	return capturerequirementshape
}

// StagePreserveOrder puts capturerequirementshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureRequirementShapeOrder
// - update stage.CaptureRequirementShapeOrder accordingly
func (capturerequirementshape *CaptureRequirementShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder, stage.CaptureRequirementShape_orderStaged, &stage.CaptureRequirementShapeOrder, stage.CaptureRequirementShapes_mapString, capturerequirementshape, order, capturerequirementshape.Name)
}

// Unstage removes capturerequirementshape off the model stage
func (capturerequirementshape *CaptureRequirementShape) Unstage(stage *Stage) *CaptureRequirementShape {
	__gong__unstage(stage.CaptureRequirementShapes, stage.CaptureRequirementShapes_mapString, capturerequirementshape, capturerequirementshape.Name)
	return capturerequirementshape
}

// UnstageVoid removes capturerequirementshape off the model stage
func (capturerequirementshape *CaptureRequirementShape) UnstageVoid(stage *Stage) {
	capturerequirementshape.Unstage(stage)
}

func (capturerequirementshape *CaptureRequirementShape) StageVoid(stage *Stage) {
	capturerequirementshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (capturerequirementshape *CaptureRequirementShape) GetName() (res string) {
	if capturerequirementshape == nil {
		return ""
	}
	return capturerequirementshape.Name
}

// for satisfaction of GongStruct interface
func (capturerequirementshape *CaptureRequirementShape) SetName(name string) {
	capturerequirementshape.Name = name
}

// Stage puts capturestakeholdershape to the model stage
func (capturestakeholdershape *CaptureStakeholderShape) Stage(stage *Stage) *CaptureStakeholderShape {
	__gong__stage(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder, stage.CaptureStakeholderShape_orderStaged, &stage.CaptureStakeholderShapeOrder, stage.CaptureStakeholderShapes_mapString, capturestakeholdershape, capturestakeholdershape.Name)
	return capturestakeholdershape
}

// StagePreserveOrder puts capturestakeholdershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureStakeholderShapeOrder
// - update stage.CaptureStakeholderShapeOrder accordingly
func (capturestakeholdershape *CaptureStakeholderShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder, stage.CaptureStakeholderShape_orderStaged, &stage.CaptureStakeholderShapeOrder, stage.CaptureStakeholderShapes_mapString, capturestakeholdershape, order, capturestakeholdershape.Name)
}

// Unstage removes capturestakeholdershape off the model stage
func (capturestakeholdershape *CaptureStakeholderShape) Unstage(stage *Stage) *CaptureStakeholderShape {
	__gong__unstage(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShapes_mapString, capturestakeholdershape, capturestakeholdershape.Name)
	return capturestakeholdershape
}

// UnstageVoid removes capturestakeholdershape off the model stage
func (capturestakeholdershape *CaptureStakeholderShape) UnstageVoid(stage *Stage) {
	capturestakeholdershape.Unstage(stage)
}

func (capturestakeholdershape *CaptureStakeholderShape) StageVoid(stage *Stage) {
	capturestakeholdershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (capturestakeholdershape *CaptureStakeholderShape) GetName() (res string) {
	if capturestakeholdershape == nil {
		return ""
	}
	return capturestakeholdershape.Name
}

// for satisfaction of GongStruct interface
func (capturestakeholdershape *CaptureStakeholderShape) SetName(name string) {
	capturestakeholdershape.Name = name
}

// Stage puts captureviewshape to the model stage
func (captureviewshape *CaptureViewShape) Stage(stage *Stage) *CaptureViewShape {
	__gong__stage(stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder, stage.CaptureViewShape_orderStaged, &stage.CaptureViewShapeOrder, stage.CaptureViewShapes_mapString, captureviewshape, captureviewshape.Name)
	return captureviewshape
}

// StagePreserveOrder puts captureviewshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.CaptureViewShapeOrder
// - update stage.CaptureViewShapeOrder accordingly
func (captureviewshape *CaptureViewShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder, stage.CaptureViewShape_orderStaged, &stage.CaptureViewShapeOrder, stage.CaptureViewShapes_mapString, captureviewshape, order, captureviewshape.Name)
}

// Unstage removes captureviewshape off the model stage
func (captureviewshape *CaptureViewShape) Unstage(stage *Stage) *CaptureViewShape {
	__gong__unstage(stage.CaptureViewShapes, stage.CaptureViewShapes_mapString, captureviewshape, captureviewshape.Name)
	return captureviewshape
}

// UnstageVoid removes captureviewshape off the model stage
func (captureviewshape *CaptureViewShape) UnstageVoid(stage *Stage) {
	captureviewshape.Unstage(stage)
}

func (captureviewshape *CaptureViewShape) StageVoid(stage *Stage) {
	captureviewshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (captureviewshape *CaptureViewShape) GetName() (res string) {
	if captureviewshape == nil {
		return ""
	}
	return captureviewshape.Name
}

// for satisfaction of GongStruct interface
func (captureviewshape *CaptureViewShape) SetName(name string) {
	captureviewshape.Name = name
}

// Stage puts contentcorrespondence to the model stage
func (contentcorrespondence *ContentCorrespondence) Stage(stage *Stage) *ContentCorrespondence {
	__gong__stage(stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder, stage.ContentCorrespondence_orderStaged, &stage.ContentCorrespondenceOrder, stage.ContentCorrespondences_mapString, contentcorrespondence, contentcorrespondence.Name)
	return contentcorrespondence
}

// StagePreserveOrder puts contentcorrespondence to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ContentCorrespondenceOrder
// - update stage.ContentCorrespondenceOrder accordingly
func (contentcorrespondence *ContentCorrespondence) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder, stage.ContentCorrespondence_orderStaged, &stage.ContentCorrespondenceOrder, stage.ContentCorrespondences_mapString, contentcorrespondence, order, contentcorrespondence.Name)
}

// Unstage removes contentcorrespondence off the model stage
func (contentcorrespondence *ContentCorrespondence) Unstage(stage *Stage) *ContentCorrespondence {
	__gong__unstage(stage.ContentCorrespondences, stage.ContentCorrespondences_mapString, contentcorrespondence, contentcorrespondence.Name)
	return contentcorrespondence
}

// UnstageVoid removes contentcorrespondence off the model stage
func (contentcorrespondence *ContentCorrespondence) UnstageVoid(stage *Stage) {
	contentcorrespondence.Unstage(stage)
}

func (contentcorrespondence *ContentCorrespondence) StageVoid(stage *Stage) {
	contentcorrespondence.Stage(stage)
}

// for satisfaction of GongStruct interface
func (contentcorrespondence *ContentCorrespondence) GetName() (res string) {
	if contentcorrespondence == nil {
		return ""
	}
	return contentcorrespondence.Name
}

// for satisfaction of GongStruct interface
func (contentcorrespondence *ContentCorrespondence) SetName(name string) {
	contentcorrespondence.Name = name
}

// Stage puts contentcorrespondenceshape to the model stage
func (contentcorrespondenceshape *ContentCorrespondenceShape) Stage(stage *Stage) *ContentCorrespondenceShape {
	__gong__stage(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder, stage.ContentCorrespondenceShape_orderStaged, &stage.ContentCorrespondenceShapeOrder, stage.ContentCorrespondenceShapes_mapString, contentcorrespondenceshape, contentcorrespondenceshape.Name)
	return contentcorrespondenceshape
}

// StagePreserveOrder puts contentcorrespondenceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ContentCorrespondenceShapeOrder
// - update stage.ContentCorrespondenceShapeOrder accordingly
func (contentcorrespondenceshape *ContentCorrespondenceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder, stage.ContentCorrespondenceShape_orderStaged, &stage.ContentCorrespondenceShapeOrder, stage.ContentCorrespondenceShapes_mapString, contentcorrespondenceshape, order, contentcorrespondenceshape.Name)
}

// Unstage removes contentcorrespondenceshape off the model stage
func (contentcorrespondenceshape *ContentCorrespondenceShape) Unstage(stage *Stage) *ContentCorrespondenceShape {
	__gong__unstage(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShapes_mapString, contentcorrespondenceshape, contentcorrespondenceshape.Name)
	return contentcorrespondenceshape
}

// UnstageVoid removes contentcorrespondenceshape off the model stage
func (contentcorrespondenceshape *ContentCorrespondenceShape) UnstageVoid(stage *Stage) {
	contentcorrespondenceshape.Unstage(stage)
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) StageVoid(stage *Stage) {
	contentcorrespondenceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (contentcorrespondenceshape *ContentCorrespondenceShape) GetName() (res string) {
	if contentcorrespondenceshape == nil {
		return ""
	}
	return contentcorrespondenceshape.Name
}

// for satisfaction of GongStruct interface
func (contentcorrespondenceshape *ContentCorrespondenceShape) SetName(name string) {
	contentcorrespondenceshape.Name = name
}

// Stage puts diagramcorrespondence to the model stage
func (diagramcorrespondence *DiagramCorrespondence) Stage(stage *Stage) *DiagramCorrespondence {
	__gong__stage(stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder, stage.DiagramCorrespondence_orderStaged, &stage.DiagramCorrespondenceOrder, stage.DiagramCorrespondences_mapString, diagramcorrespondence, diagramcorrespondence.Name)
	return diagramcorrespondence
}

// StagePreserveOrder puts diagramcorrespondence to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramCorrespondenceOrder
// - update stage.DiagramCorrespondenceOrder accordingly
func (diagramcorrespondence *DiagramCorrespondence) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder, stage.DiagramCorrespondence_orderStaged, &stage.DiagramCorrespondenceOrder, stage.DiagramCorrespondences_mapString, diagramcorrespondence, order, diagramcorrespondence.Name)
}

// Unstage removes diagramcorrespondence off the model stage
func (diagramcorrespondence *DiagramCorrespondence) Unstage(stage *Stage) *DiagramCorrespondence {
	__gong__unstage(stage.DiagramCorrespondences, stage.DiagramCorrespondences_mapString, diagramcorrespondence, diagramcorrespondence.Name)
	return diagramcorrespondence
}

// UnstageVoid removes diagramcorrespondence off the model stage
func (diagramcorrespondence *DiagramCorrespondence) UnstageVoid(stage *Stage) {
	diagramcorrespondence.Unstage(stage)
}

func (diagramcorrespondence *DiagramCorrespondence) StageVoid(stage *Stage) {
	diagramcorrespondence.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramcorrespondence *DiagramCorrespondence) GetName() (res string) {
	if diagramcorrespondence == nil {
		return ""
	}
	return diagramcorrespondence.Name
}

// for satisfaction of GongStruct interface
func (diagramcorrespondence *DiagramCorrespondence) SetName(name string) {
	diagramcorrespondence.Name = name
}

// Stage puts diagramcorrespondenceshape to the model stage
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) Stage(stage *Stage) *DiagramCorrespondenceShape {
	__gong__stage(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder, stage.DiagramCorrespondenceShape_orderStaged, &stage.DiagramCorrespondenceShapeOrder, stage.DiagramCorrespondenceShapes_mapString, diagramcorrespondenceshape, diagramcorrespondenceshape.Name)
	return diagramcorrespondenceshape
}

// StagePreserveOrder puts diagramcorrespondenceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramCorrespondenceShapeOrder
// - update stage.DiagramCorrespondenceShapeOrder accordingly
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder, stage.DiagramCorrespondenceShape_orderStaged, &stage.DiagramCorrespondenceShapeOrder, stage.DiagramCorrespondenceShapes_mapString, diagramcorrespondenceshape, order, diagramcorrespondenceshape.Name)
}

// Unstage removes diagramcorrespondenceshape off the model stage
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) Unstage(stage *Stage) *DiagramCorrespondenceShape {
	__gong__unstage(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShapes_mapString, diagramcorrespondenceshape, diagramcorrespondenceshape.Name)
	return diagramcorrespondenceshape
}

// UnstageVoid removes diagramcorrespondenceshape off the model stage
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) UnstageVoid(stage *Stage) {
	diagramcorrespondenceshape.Unstage(stage)
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) StageVoid(stage *Stage) {
	diagramcorrespondenceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GetName() (res string) {
	if diagramcorrespondenceshape == nil {
		return ""
	}
	return diagramcorrespondenceshape.Name
}

// for satisfaction of GongStruct interface
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) SetName(name string) {
	diagramcorrespondenceshape.Name = name
}

// Stage puts diagrammmp to the model stage
func (diagrammmp *DiagramMmp) Stage(stage *Stage) *DiagramMmp {
	__gong__stage(stage.DiagramMmps, stage.DiagramMmp_stagedOrder, stage.DiagramMmp_orderStaged, &stage.DiagramMmpOrder, stage.DiagramMmps_mapString, diagrammmp, diagrammmp.Name)
	return diagrammmp
}

// StagePreserveOrder puts diagrammmp to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramMmpOrder
// - update stage.DiagramMmpOrder accordingly
func (diagrammmp *DiagramMmp) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramMmps, stage.DiagramMmp_stagedOrder, stage.DiagramMmp_orderStaged, &stage.DiagramMmpOrder, stage.DiagramMmps_mapString, diagrammmp, order, diagrammmp.Name)
}

// Unstage removes diagrammmp off the model stage
func (diagrammmp *DiagramMmp) Unstage(stage *Stage) *DiagramMmp {
	__gong__unstage(stage.DiagramMmps, stage.DiagramMmps_mapString, diagrammmp, diagrammmp.Name)
	return diagrammmp
}

// UnstageVoid removes diagrammmp off the model stage
func (diagrammmp *DiagramMmp) UnstageVoid(stage *Stage) {
	diagrammmp.Unstage(stage)
}

func (diagrammmp *DiagramMmp) StageVoid(stage *Stage) {
	diagrammmp.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagrammmp *DiagramMmp) GetName() (res string) {
	if diagrammmp == nil {
		return ""
	}
	return diagrammmp.Name
}

// for satisfaction of GongStruct interface
func (diagrammmp *DiagramMmp) SetName(name string) {
	diagrammmp.Name = name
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

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.BookTargetBookShapes, &stage.BookTargetBookShapes_mapString, &stage.BookTargetBookShape_stagedOrder, &stage.BookTargetBookShapeOrder)

	__gong__resetStageType(&stage.BookTargetChapterShapes, &stage.BookTargetChapterShapes_mapString, &stage.BookTargetChapterShape_stagedOrder, &stage.BookTargetChapterShapeOrder)

	__gong__resetStageType(&stage.BookTargetImageShapes, &stage.BookTargetImageShapes_mapString, &stage.BookTargetImageShape_stagedOrder, &stage.BookTargetImageShapeOrder)

	__gong__resetStageType(&stage.BookTargetParagraphShapes, &stage.BookTargetParagraphShapes_mapString, &stage.BookTargetParagraphShape_stagedOrder, &stage.BookTargetParagraphShapeOrder)

	__gong__resetStageType(&stage.CaptureConceptSets, &stage.CaptureConceptSets_mapString, &stage.CaptureConceptSet_stagedOrder, &stage.CaptureConceptSetOrder)

	__gong__resetStageType(&stage.CaptureConceptSetShapes, &stage.CaptureConceptSetShapes_mapString, &stage.CaptureConceptSetShape_stagedOrder, &stage.CaptureConceptSetShapeOrder)

	__gong__resetStageType(&stage.CaptureConceptShapes, &stage.CaptureConceptShapes_mapString, &stage.CaptureConceptShape_stagedOrder, &stage.CaptureConceptShapeOrder)

	__gong__resetStageType(&stage.CaptureConcernShapes, &stage.CaptureConcernShapes_mapString, &stage.CaptureConcernShape_stagedOrder, &stage.CaptureConcernShapeOrder)

	__gong__resetStageType(&stage.CaptureDeliverableShapes, &stage.CaptureDeliverableShapes_mapString, &stage.CaptureDeliverableShape_stagedOrder, &stage.CaptureDeliverableShapeOrder)

	__gong__resetStageType(&stage.CaptureDiagramShapes, &stage.CaptureDiagramShapes_mapString, &stage.CaptureDiagramShape_stagedOrder, &stage.CaptureDiagramShapeOrder)

	__gong__resetStageType(&stage.CaptureNoteShapes, &stage.CaptureNoteShapes_mapString, &stage.CaptureNoteShape_stagedOrder, &stage.CaptureNoteShapeOrder)

	__gong__resetStageType(&stage.CaptureRequirementShapes, &stage.CaptureRequirementShapes_mapString, &stage.CaptureRequirementShape_stagedOrder, &stage.CaptureRequirementShapeOrder)

	__gong__resetStageType(&stage.CaptureStakeholderShapes, &stage.CaptureStakeholderShapes_mapString, &stage.CaptureStakeholderShape_stagedOrder, &stage.CaptureStakeholderShapeOrder)

	__gong__resetStageType(&stage.CaptureViewShapes, &stage.CaptureViewShapes_mapString, &stage.CaptureViewShape_stagedOrder, &stage.CaptureViewShapeOrder)

	__gong__resetStageType(&stage.ContentCorrespondences, &stage.ContentCorrespondences_mapString, &stage.ContentCorrespondence_stagedOrder, &stage.ContentCorrespondenceOrder)

	__gong__resetStageType(&stage.ContentCorrespondenceShapes, &stage.ContentCorrespondenceShapes_mapString, &stage.ContentCorrespondenceShape_stagedOrder, &stage.ContentCorrespondenceShapeOrder)

	__gong__resetStageType(&stage.DiagramCorrespondences, &stage.DiagramCorrespondences_mapString, &stage.DiagramCorrespondence_stagedOrder, &stage.DiagramCorrespondenceOrder)

	__gong__resetStageType(&stage.DiagramCorrespondenceShapes, &stage.DiagramCorrespondenceShapes_mapString, &stage.DiagramCorrespondenceShape_stagedOrder, &stage.DiagramCorrespondenceShapeOrder)

	__gong__resetStageType(&stage.DiagramMmps, &stage.DiagramMmps_mapString, &stage.DiagramMmp_stagedOrder, &stage.DiagramMmpOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.StageCore.ResetExportState()
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.BookStage.Reset()
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongResetOnce(map[any]bool) }); ok {
			cs.GongResetOnce(visited)
		} else {
			stage.CaptureStage.Reset()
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
	case *BookTargetBookShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *BookTargetChapterShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *BookTargetImageShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *BookTargetParagraphShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureConceptSet:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureConceptSetShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureConcernShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureDeliverableShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureDiagramShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureNoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureRequirementShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureStakeholderShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *CaptureViewShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ContentCorrespondence:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ContentCorrespondenceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramCorrespondence:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramCorrespondenceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramMmp:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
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
func (BookTargetBookShape) GongGetAssociationName() any {
	return &BookTargetBookShape{
	}
}

func (BookTargetChapterShape) GongGetAssociationName() any {
	return &BookTargetChapterShape{
	}
}

func (BookTargetImageShape) GongGetAssociationName() any {
	return &BookTargetImageShape{
	}
}

func (BookTargetParagraphShape) GongGetAssociationName() any {
	return &BookTargetParagraphShape{
	}
}

func (CaptureConceptSet) GongGetAssociationName() any {
	return &CaptureConceptSet{
	}
}

func (CaptureConceptSetShape) GongGetAssociationName() any {
	return &CaptureConceptSetShape{
			CaptureConceptSet: &CaptureConceptSet{Name: "CaptureConceptSet"},
	}
}

func (CaptureConceptShape) GongGetAssociationName() any {
	return &CaptureConceptShape{
	}
}

func (CaptureConcernShape) GongGetAssociationName() any {
	return &CaptureConcernShape{
	}
}

func (CaptureDeliverableShape) GongGetAssociationName() any {
	return &CaptureDeliverableShape{
	}
}

func (CaptureDiagramShape) GongGetAssociationName() any {
	return &CaptureDiagramShape{
	}
}

func (CaptureNoteShape) GongGetAssociationName() any {
	return &CaptureNoteShape{
	}
}

func (CaptureRequirementShape) GongGetAssociationName() any {
	return &CaptureRequirementShape{
	}
}

func (CaptureStakeholderShape) GongGetAssociationName() any {
	return &CaptureStakeholderShape{
	}
}

func (CaptureViewShape) GongGetAssociationName() any {
	return &CaptureViewShape{
	}
}

func (ContentCorrespondence) GongGetAssociationName() any {
	return &ContentCorrespondence{
			CaptureConceptSets: []*CaptureConceptSet{{Name: "CaptureConceptSets"}},
	}
}

func (ContentCorrespondenceShape) GongGetAssociationName() any {
	return &ContentCorrespondenceShape{
			ContentCorrespondence: &ContentCorrespondence{Name: "ContentCorrespondence"},
	}
}

func (DiagramCorrespondence) GongGetAssociationName() any {
	return &DiagramCorrespondence{
			CaptureConceptSets: []*CaptureConceptSet{{Name: "CaptureConceptSets"}},
	}
}

func (DiagramCorrespondenceShape) GongGetAssociationName() any {
	return &DiagramCorrespondenceShape{
			DiagramCorrespondence: &DiagramCorrespondence{Name: "DiagramCorrespondence"},
	}
}

func (DiagramMmp) GongGetAssociationName() any {
	return &DiagramMmp{
			ContentCorrespondences: []*ContentCorrespondence{{Name: "ContentCorrespondences"}},
			ContentCorrespondence_Shapes: []*ContentCorrespondenceShape{{Name: "ContentCorrespondence_Shapes"}},
			DiagramCorrespondences: []*DiagramCorrespondence{{Name: "DiagramCorrespondences"}},
			DiagramCorrespondence_Shapes: []*DiagramCorrespondenceShape{{Name: "DiagramCorrespondence_Shapes"}},
			CaptureConceptSet_Shapes: []*CaptureConceptSetShape{{Name: "CaptureConceptSet_Shapes"}},
			CaptureStakeholder_Shapes: []*CaptureStakeholderShape{{Name: "CaptureStakeholder_Shapes"}},
			CaptureConcern_Shapes: []*CaptureConcernShape{{Name: "CaptureConcern_Shapes"}},
			CaptureDeliverable_Shapes: []*CaptureDeliverableShape{{Name: "CaptureDeliverable_Shapes"}},
			CaptureRequirement_Shapes: []*CaptureRequirementShape{{Name: "CaptureRequirement_Shapes"}},
			CaptureView_Shapes: []*CaptureViewShape{{Name: "CaptureView_Shapes"}},
			CaptureConcept_Shapes: []*CaptureConceptShape{{Name: "CaptureConcept_Shapes"}},
			CaptureNote_Shapes: []*CaptureNoteShape{{Name: "CaptureNote_Shapes"}},
			CaptureDiagram_Shapes: []*CaptureDiagramShape{{Name: "CaptureDiagram_Shapes"}},
			BookTargetBook_Shapes: []*BookTargetBookShape{{Name: "BookTargetBook_Shapes"}},
			BookTargetChapter_Shapes: []*BookTargetChapterShape{{Name: "BookTargetChapter_Shapes"}},
			BookTargetParagraph_Shapes: []*BookTargetParagraphShape{{Name: "BookTargetParagraph_Shapes"}},
			BookTargetImage_Shapes: []*BookTargetImageShape{{Name: "BookTargetImage_Shapes"}},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			CaptureConceptSets: []*CaptureConceptSet{{Name: "CaptureConceptSets"}},
			ContentCorrespondences: []*ContentCorrespondence{{Name: "ContentCorrespondences"}},
			DiagramCorrespondences: []*DiagramCorrespondence{{Name: "DiagramCorrespondences"}},
			Diagrams: []*DiagramMmp{{Name: "Diagrams"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			ContentCorrespondencesWhoseNodeIsExpanded: []*ContentCorrespondence{{Name: "ContentCorrespondencesWhoseNodeIsExpanded"}},
			DiagramCorrespondencesWhoseNodeIsExpanded: []*DiagramCorrespondence{{Name: "DiagramCorrespondencesWhoseNodeIsExpanded"}},
			DiagramsWhoseNodeIsExpanded: []*DiagramMmp{{Name: "DiagramsWhoseNodeIsExpanded"}},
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
	// reverse maps of direct associations of BookTargetBookShape
	case BookTargetBookShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetChapterShape
	case BookTargetChapterShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetImageShape
	case BookTargetImageShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetParagraphShape
	case BookTargetParagraphShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConceptSet
	case CaptureConceptSet:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConceptSetShape
	case CaptureConceptSetShape:
		switch fieldname {
		// insertion point for per direct association field
		case "CaptureConceptSet":
			res := make(map[*CaptureConceptSet][]*CaptureConceptSetShape)
			for captureconceptsetshape := range stage.CaptureConceptSetShapes {
				if captureconceptsetshape.CaptureConceptSet != nil {
					captureconceptset_ := captureconceptsetshape.CaptureConceptSet
					var captureconceptsetshapes []*CaptureConceptSetShape
					_, ok := res[captureconceptset_]
					if ok {
						captureconceptsetshapes = res[captureconceptset_]
					} else {
						captureconceptsetshapes = make([]*CaptureConceptSetShape, 0)
					}
					captureconceptsetshapes = append(captureconceptsetshapes, captureconceptsetshape)
					res[captureconceptset_] = captureconceptsetshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of CaptureConceptShape
	case CaptureConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConcernShape
	case CaptureConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureDeliverableShape
	case CaptureDeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureDiagramShape
	case CaptureDiagramShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureNoteShape
	case CaptureNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureRequirementShape
	case CaptureRequirementShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureStakeholderShape
	case CaptureStakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureViewShape
	case CaptureViewShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ContentCorrespondence
	case ContentCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ContentCorrespondenceShape
	case ContentCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ContentCorrespondence":
			res := make(map[*ContentCorrespondence][]*ContentCorrespondenceShape)
			for contentcorrespondenceshape := range stage.ContentCorrespondenceShapes {
				if contentcorrespondenceshape.ContentCorrespondence != nil {
					contentcorrespondence_ := contentcorrespondenceshape.ContentCorrespondence
					var contentcorrespondenceshapes []*ContentCorrespondenceShape
					_, ok := res[contentcorrespondence_]
					if ok {
						contentcorrespondenceshapes = res[contentcorrespondence_]
					} else {
						contentcorrespondenceshapes = make([]*ContentCorrespondenceShape, 0)
					}
					contentcorrespondenceshapes = append(contentcorrespondenceshapes, contentcorrespondenceshape)
					res[contentcorrespondence_] = contentcorrespondenceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramCorrespondence
	case DiagramCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramCorrespondenceShape
	case DiagramCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "DiagramCorrespondence":
			res := make(map[*DiagramCorrespondence][]*DiagramCorrespondenceShape)
			for diagramcorrespondenceshape := range stage.DiagramCorrespondenceShapes {
				if diagramcorrespondenceshape.DiagramCorrespondence != nil {
					diagramcorrespondence_ := diagramcorrespondenceshape.DiagramCorrespondence
					var diagramcorrespondenceshapes []*DiagramCorrespondenceShape
					_, ok := res[diagramcorrespondence_]
					if ok {
						diagramcorrespondenceshapes = res[diagramcorrespondence_]
					} else {
						diagramcorrespondenceshapes = make([]*DiagramCorrespondenceShape, 0)
					}
					diagramcorrespondenceshapes = append(diagramcorrespondenceshapes, diagramcorrespondenceshape)
					res[diagramcorrespondence_] = diagramcorrespondenceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramMmp
	case DiagramMmp:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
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
	// reverse maps of direct associations of BookTargetBookShape
	case BookTargetBookShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetChapterShape
	case BookTargetChapterShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetImageShape
	case BookTargetImageShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of BookTargetParagraphShape
	case BookTargetParagraphShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConceptSet
	case CaptureConceptSet:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConceptSetShape
	case CaptureConceptSetShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConceptShape
	case CaptureConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureConcernShape
	case CaptureConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureDeliverableShape
	case CaptureDeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureDiagramShape
	case CaptureDiagramShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureNoteShape
	case CaptureNoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureRequirementShape
	case CaptureRequirementShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureStakeholderShape
	case CaptureStakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of CaptureViewShape
	case CaptureViewShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ContentCorrespondence
	case ContentCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		case "CaptureConceptSets":
			res := make(map[*CaptureConceptSet][]*ContentCorrespondence)
			for contentcorrespondence := range stage.ContentCorrespondences {
				for _, captureconceptset_ := range contentcorrespondence.CaptureConceptSets {
					res[captureconceptset_] = append(res[captureconceptset_], contentcorrespondence)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ContentCorrespondenceShape
	case ContentCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramCorrespondence
	case DiagramCorrespondence:
		switch fieldname {
		// insertion point for per direct association field
		case "CaptureConceptSets":
			res := make(map[*CaptureConceptSet][]*DiagramCorrespondence)
			for diagramcorrespondence := range stage.DiagramCorrespondences {
				for _, captureconceptset_ := range diagramcorrespondence.CaptureConceptSets {
					res[captureconceptset_] = append(res[captureconceptset_], diagramcorrespondence)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramCorrespondenceShape
	case DiagramCorrespondenceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramMmp
	case DiagramMmp:
		switch fieldname {
		// insertion point for per direct association field
		case "ContentCorrespondences":
			res := make(map[*ContentCorrespondence][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, contentcorrespondence_ := range diagrammmp.ContentCorrespondences {
					res[contentcorrespondence_] = append(res[contentcorrespondence_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ContentCorrespondence_Shapes":
			res := make(map[*ContentCorrespondenceShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, contentcorrespondenceshape_ := range diagrammmp.ContentCorrespondence_Shapes {
					res[contentcorrespondenceshape_] = append(res[contentcorrespondenceshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramCorrespondences":
			res := make(map[*DiagramCorrespondence][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, diagramcorrespondence_ := range diagrammmp.DiagramCorrespondences {
					res[diagramcorrespondence_] = append(res[diagramcorrespondence_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramCorrespondence_Shapes":
			res := make(map[*DiagramCorrespondenceShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, diagramcorrespondenceshape_ := range diagrammmp.DiagramCorrespondence_Shapes {
					res[diagramcorrespondenceshape_] = append(res[diagramcorrespondenceshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureConceptSet_Shapes":
			res := make(map[*CaptureConceptSetShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, captureconceptsetshape_ := range diagrammmp.CaptureConceptSet_Shapes {
					res[captureconceptsetshape_] = append(res[captureconceptsetshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureStakeholder_Shapes":
			res := make(map[*CaptureStakeholderShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, capturestakeholdershape_ := range diagrammmp.CaptureStakeholder_Shapes {
					res[capturestakeholdershape_] = append(res[capturestakeholdershape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureConcern_Shapes":
			res := make(map[*CaptureConcernShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, captureconcernshape_ := range diagrammmp.CaptureConcern_Shapes {
					res[captureconcernshape_] = append(res[captureconcernshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureDeliverable_Shapes":
			res := make(map[*CaptureDeliverableShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, capturedeliverableshape_ := range diagrammmp.CaptureDeliverable_Shapes {
					res[capturedeliverableshape_] = append(res[capturedeliverableshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureRequirement_Shapes":
			res := make(map[*CaptureRequirementShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, capturerequirementshape_ := range diagrammmp.CaptureRequirement_Shapes {
					res[capturerequirementshape_] = append(res[capturerequirementshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureView_Shapes":
			res := make(map[*CaptureViewShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, captureviewshape_ := range diagrammmp.CaptureView_Shapes {
					res[captureviewshape_] = append(res[captureviewshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureConcept_Shapes":
			res := make(map[*CaptureConceptShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, captureconceptshape_ := range diagrammmp.CaptureConcept_Shapes {
					res[captureconceptshape_] = append(res[captureconceptshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureNote_Shapes":
			res := make(map[*CaptureNoteShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, capturenoteshape_ := range diagrammmp.CaptureNote_Shapes {
					res[capturenoteshape_] = append(res[capturenoteshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "CaptureDiagram_Shapes":
			res := make(map[*CaptureDiagramShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, capturediagramshape_ := range diagrammmp.CaptureDiagram_Shapes {
					res[capturediagramshape_] = append(res[capturediagramshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "BookTargetBook_Shapes":
			res := make(map[*BookTargetBookShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, booktargetbookshape_ := range diagrammmp.BookTargetBook_Shapes {
					res[booktargetbookshape_] = append(res[booktargetbookshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "BookTargetChapter_Shapes":
			res := make(map[*BookTargetChapterShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, booktargetchaptershape_ := range diagrammmp.BookTargetChapter_Shapes {
					res[booktargetchaptershape_] = append(res[booktargetchaptershape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "BookTargetParagraph_Shapes":
			res := make(map[*BookTargetParagraphShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, booktargetparagraphshape_ := range diagrammmp.BookTargetParagraph_Shapes {
					res[booktargetparagraphshape_] = append(res[booktargetparagraphshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
		case "BookTargetImage_Shapes":
			res := make(map[*BookTargetImageShape][]*DiagramMmp)
			for diagrammmp := range stage.DiagramMmps {
				for _, booktargetimageshape_ := range diagrammmp.BookTargetImage_Shapes {
					res[booktargetimageshape_] = append(res[booktargetimageshape_], diagrammmp)
				}
			}
			return any(res).(map[*End][]*Start)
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
		case "CaptureConceptSets":
			res := make(map[*CaptureConceptSet][]*Library)
			for library := range stage.Librarys {
				for _, captureconceptset_ := range library.CaptureConceptSets {
					res[captureconceptset_] = append(res[captureconceptset_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ContentCorrespondences":
			res := make(map[*ContentCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, contentcorrespondence_ := range library.ContentCorrespondences {
					res[contentcorrespondence_] = append(res[contentcorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramCorrespondences":
			res := make(map[*DiagramCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, diagramcorrespondence_ := range library.DiagramCorrespondences {
					res[diagramcorrespondence_] = append(res[diagramcorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*DiagramMmp][]*Library)
			for library := range stage.Librarys {
				for _, diagrammmp_ := range library.Diagrams {
					res[diagrammmp_] = append(res[diagrammmp_], library)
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
		case "ContentCorrespondencesWhoseNodeIsExpanded":
			res := make(map[*ContentCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, contentcorrespondence_ := range library.ContentCorrespondencesWhoseNodeIsExpanded {
					res[contentcorrespondence_] = append(res[contentcorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramCorrespondencesWhoseNodeIsExpanded":
			res := make(map[*DiagramCorrespondence][]*Library)
			for library := range stage.Librarys {
				for _, diagramcorrespondence_ := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
					res[diagramcorrespondence_] = append(res[diagramcorrespondence_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramsWhoseNodeIsExpanded":
			res := make(map[*DiagramMmp][]*Library)
			for library := range stage.Librarys {
				for _, diagrammmp_ := range library.DiagramsWhoseNodeIsExpanded {
					res[diagrammmp_] = append(res[diagrammmp_], library)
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
func (*BookTargetBookShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "BookTargetBook_Shapes",
		},
	}
}

func (*BookTargetChapterShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "BookTargetChapter_Shapes",
		},
	}
}

func (*BookTargetImageShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "BookTargetImage_Shapes",
		},
	}
}

func (*BookTargetParagraphShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "BookTargetParagraph_Shapes",
		},
	}
}

func (*CaptureConceptSet) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "ContentCorrespondence",
			Fieldname: "CaptureConceptSets",
		},
		{
			GongstructName: "DiagramCorrespondence",
			Fieldname: "CaptureConceptSets",
		},
		{
			GongstructName: "Library",
			Fieldname: "CaptureConceptSets",
		},
	}
}

func (*CaptureConceptSetShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureConceptSet_Shapes",
		},
	}
}

func (*CaptureConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureConcept_Shapes",
		},
	}
}

func (*CaptureConcernShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureConcern_Shapes",
		},
	}
}

func (*CaptureDeliverableShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureDeliverable_Shapes",
		},
	}
}

func (*CaptureDiagramShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureDiagram_Shapes",
		},
	}
}

func (*CaptureNoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureNote_Shapes",
		},
	}
}

func (*CaptureRequirementShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureRequirement_Shapes",
		},
	}
}

func (*CaptureStakeholderShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureStakeholder_Shapes",
		},
	}
}

func (*CaptureViewShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "CaptureView_Shapes",
		},
	}
}

func (*ContentCorrespondence) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "ContentCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "ContentCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "ContentCorrespondencesWhoseNodeIsExpanded",
		},
	}
}

func (*ContentCorrespondenceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "ContentCorrespondence_Shapes",
		},
	}
}

func (*DiagramCorrespondence) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "DiagramCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "DiagramCorrespondences",
		},
		{
			GongstructName: "Library",
			Fieldname: "DiagramCorrespondencesWhoseNodeIsExpanded",
		},
	}
}

func (*DiagramCorrespondenceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramMmp",
			Fieldname: "DiagramCorrespondence_Shapes",
		},
	}
}

func (*DiagramMmp) GongGetReverseFields() []GongReverseField {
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
func (booktargetbookshape *BookTargetBookShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (booktargetchaptershape *BookTargetChapterShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (booktargetimageshape *BookTargetImageShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (captureconceptset *CaptureConceptSet) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Kind",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "CaptureConceptKind",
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

func (captureconceptsetshape *CaptureConceptSetShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "CaptureConceptSet",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "CaptureConceptSet",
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

func (captureconceptshape *CaptureConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (captureconcernshape *CaptureConcernShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (capturedeliverableshape *CaptureDeliverableShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (capturediagramshape *CaptureDiagramShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (capturenoteshape *CaptureNoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (capturerequirementshape *CaptureRequirementShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (capturestakeholdershape *CaptureStakeholderShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (captureviewshape *CaptureViewShape) GongGetFieldHeaders() (res []GongFieldHeader) {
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

func (contentcorrespondence *ContentCorrespondence) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Role",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "InclusionRole",
		},
		{
			Name:               "Rationale",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "CaptureConceptSets",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConceptSet",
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

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ContentCorrespondence",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ContentCorrespondence",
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

func (diagramcorrespondence *DiagramCorrespondence) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "CaptionOverride",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "CaptureConceptSets",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConceptSet",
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

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "DiagramCorrespondence",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramCorrespondence",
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

func (diagrammmp *DiagramMmp) GongGetFieldHeaders() (res []GongFieldHeader) {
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
			Name:                 "ContentCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ContentCorrespondence",
		},
		{
			Name:                 "ContentCorrespondence_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ContentCorrespondenceShape",
		},
		{
			Name:                 "DiagramCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramCorrespondence",
		},
		{
			Name:                 "DiagramCorrespondence_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramCorrespondenceShape",
		},
		{
			Name:                 "CaptureConceptSet_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConceptSetShape",
		},
		{
			Name:                 "CaptureStakeholder_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureStakeholderShape",
		},
		{
			Name:                 "CaptureConcern_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConcernShape",
		},
		{
			Name:                 "CaptureDeliverable_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureDeliverableShape",
		},
		{
			Name:                 "CaptureRequirement_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureRequirementShape",
		},
		{
			Name:                 "CaptureView_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureViewShape",
		},
		{
			Name:                 "CaptureConcept_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConceptShape",
		},
		{
			Name:                 "CaptureNote_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureNoteShape",
		},
		{
			Name:                 "CaptureDiagram_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureDiagramShape",
		},
		{
			Name:                 "BookTargetBook_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "BookTargetBookShape",
		},
		{
			Name:                 "BookTargetChapter_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "BookTargetChapterShape",
		},
		{
			Name:                 "BookTargetParagraph_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "BookTargetParagraphShape",
		},
		{
			Name:                 "BookTargetImage_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "BookTargetImageShape",
		},
		{
			Name:               "IsCaptureElementsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsContentCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsDiagramCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsBookElementsNodeExpanded",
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
			Name:                 "Language",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "MmpLanguage",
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
			Name:                 "CaptureConceptSets",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "CaptureConceptSet",
		},
		{
			Name:                 "ContentCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ContentCorrespondence",
		},
		{
			Name:                 "DiagramCorrespondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramCorrespondence",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramMmp",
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
			Name:               "IsConceptSetsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsContentCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ContentCorrespondencesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ContentCorrespondence",
		},
		{
			Name:               "IsDiagramCorrespondencesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramCorrespondencesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramCorrespondence",
		},
		{
			Name:               "IsDiagramsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DiagramsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramMmp",
		},
		{
			Name:               "IsCaptureToBookNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsBookToCaptureNodeExpanded",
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
func (booktargetbookshape *BookTargetBookShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = booktargetbookshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.X)
		res.valueFloat = booktargetbookshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.Y)
		res.valueFloat = booktargetbookshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.Width)
		res.valueFloat = booktargetbookshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.Height)
		res.valueFloat = booktargetbookshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", booktargetbookshape.IsHidden)
		res.valueBool = booktargetbookshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", booktargetbookshape.IsPresentationOverridden)
		res.valueBool = booktargetbookshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = booktargetbookshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.FillOpacity)
		res.valueFloat = booktargetbookshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = booktargetbookshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.StrokeWidth)
		res.valueFloat = booktargetbookshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.StrokeOpacity)
		res.valueFloat = booktargetbookshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = booktargetbookshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", booktargetbookshape.RX)
		res.valueFloat = booktargetbookshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = booktargetbookshape.FontSize
	case "FontWeight":
		res.valueString = booktargetbookshape.FontWeight
	case "FontColor":
		res.valueString = booktargetbookshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", booktargetbookshape.IsLayoutDirectionDifferent)
		res.valueBool = booktargetbookshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (booktargetchaptershape *BookTargetChapterShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = booktargetchaptershape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.X)
		res.valueFloat = booktargetchaptershape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.Y)
		res.valueFloat = booktargetchaptershape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.Width)
		res.valueFloat = booktargetchaptershape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.Height)
		res.valueFloat = booktargetchaptershape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", booktargetchaptershape.IsHidden)
		res.valueBool = booktargetchaptershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", booktargetchaptershape.IsPresentationOverridden)
		res.valueBool = booktargetchaptershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = booktargetchaptershape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.FillOpacity)
		res.valueFloat = booktargetchaptershape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = booktargetchaptershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.StrokeWidth)
		res.valueFloat = booktargetchaptershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.StrokeOpacity)
		res.valueFloat = booktargetchaptershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = booktargetchaptershape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", booktargetchaptershape.RX)
		res.valueFloat = booktargetchaptershape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = booktargetchaptershape.FontSize
	case "FontWeight":
		res.valueString = booktargetchaptershape.FontWeight
	case "FontColor":
		res.valueString = booktargetchaptershape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", booktargetchaptershape.IsLayoutDirectionDifferent)
		res.valueBool = booktargetchaptershape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (booktargetimageshape *BookTargetImageShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = booktargetimageshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.X)
		res.valueFloat = booktargetimageshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.Y)
		res.valueFloat = booktargetimageshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.Width)
		res.valueFloat = booktargetimageshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.Height)
		res.valueFloat = booktargetimageshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", booktargetimageshape.IsHidden)
		res.valueBool = booktargetimageshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", booktargetimageshape.IsPresentationOverridden)
		res.valueBool = booktargetimageshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = booktargetimageshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.FillOpacity)
		res.valueFloat = booktargetimageshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = booktargetimageshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.StrokeWidth)
		res.valueFloat = booktargetimageshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.StrokeOpacity)
		res.valueFloat = booktargetimageshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = booktargetimageshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", booktargetimageshape.RX)
		res.valueFloat = booktargetimageshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = booktargetimageshape.FontSize
	case "FontWeight":
		res.valueString = booktargetimageshape.FontWeight
	case "FontColor":
		res.valueString = booktargetimageshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", booktargetimageshape.IsLayoutDirectionDifferent)
		res.valueBool = booktargetimageshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = booktargetparagraphshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.X)
		res.valueFloat = booktargetparagraphshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.Y)
		res.valueFloat = booktargetparagraphshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.Width)
		res.valueFloat = booktargetparagraphshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.Height)
		res.valueFloat = booktargetparagraphshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", booktargetparagraphshape.IsHidden)
		res.valueBool = booktargetparagraphshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", booktargetparagraphshape.IsPresentationOverridden)
		res.valueBool = booktargetparagraphshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = booktargetparagraphshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.FillOpacity)
		res.valueFloat = booktargetparagraphshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = booktargetparagraphshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.StrokeWidth)
		res.valueFloat = booktargetparagraphshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.StrokeOpacity)
		res.valueFloat = booktargetparagraphshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = booktargetparagraphshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", booktargetparagraphshape.RX)
		res.valueFloat = booktargetparagraphshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = booktargetparagraphshape.FontSize
	case "FontWeight":
		res.valueString = booktargetparagraphshape.FontWeight
	case "FontColor":
		res.valueString = booktargetparagraphshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", booktargetparagraphshape.IsLayoutDirectionDifferent)
		res.valueBool = booktargetparagraphshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (captureconceptset *CaptureConceptSet) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = captureconceptset.Name
	case "Kind":
		enum := captureconceptset.Kind
		res.valueString = enum.ToCodeString()
	case "ComputedPrefix":
		res.valueString = captureconceptset.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", captureconceptset.IsExpanded)
		res.valueBool = captureconceptset.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (captureconceptsetshape *CaptureConceptSetShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = captureconceptsetshape.Name
	case "CaptureConceptSet":
		res.GongFieldValueType = GongFieldValueTypePointer
		if captureconceptsetshape.CaptureConceptSet != nil {
			res.valueString = captureconceptsetshape.CaptureConceptSet.Name
			res.ids = captureconceptsetshape.CaptureConceptSet.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.X)
		res.valueFloat = captureconceptsetshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.Y)
		res.valueFloat = captureconceptsetshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.Width)
		res.valueFloat = captureconceptsetshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.Height)
		res.valueFloat = captureconceptsetshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", captureconceptsetshape.IsHidden)
		res.valueBool = captureconceptsetshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", captureconceptsetshape.IsPresentationOverridden)
		res.valueBool = captureconceptsetshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = captureconceptsetshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.FillOpacity)
		res.valueFloat = captureconceptsetshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = captureconceptsetshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.StrokeWidth)
		res.valueFloat = captureconceptsetshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.StrokeOpacity)
		res.valueFloat = captureconceptsetshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = captureconceptsetshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", captureconceptsetshape.RX)
		res.valueFloat = captureconceptsetshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = captureconceptsetshape.FontSize
	case "FontWeight":
		res.valueString = captureconceptsetshape.FontWeight
	case "FontColor":
		res.valueString = captureconceptsetshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", captureconceptsetshape.IsLayoutDirectionDifferent)
		res.valueBool = captureconceptsetshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (captureconceptshape *CaptureConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = captureconceptshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.X)
		res.valueFloat = captureconceptshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.Y)
		res.valueFloat = captureconceptshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.Width)
		res.valueFloat = captureconceptshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.Height)
		res.valueFloat = captureconceptshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", captureconceptshape.IsHidden)
		res.valueBool = captureconceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", captureconceptshape.IsPresentationOverridden)
		res.valueBool = captureconceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = captureconceptshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.FillOpacity)
		res.valueFloat = captureconceptshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = captureconceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.StrokeWidth)
		res.valueFloat = captureconceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.StrokeOpacity)
		res.valueFloat = captureconceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = captureconceptshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", captureconceptshape.RX)
		res.valueFloat = captureconceptshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = captureconceptshape.FontSize
	case "FontWeight":
		res.valueString = captureconceptshape.FontWeight
	case "FontColor":
		res.valueString = captureconceptshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", captureconceptshape.IsLayoutDirectionDifferent)
		res.valueBool = captureconceptshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (captureconcernshape *CaptureConcernShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = captureconcernshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.X)
		res.valueFloat = captureconcernshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.Y)
		res.valueFloat = captureconcernshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.Width)
		res.valueFloat = captureconcernshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.Height)
		res.valueFloat = captureconcernshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", captureconcernshape.IsHidden)
		res.valueBool = captureconcernshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", captureconcernshape.IsPresentationOverridden)
		res.valueBool = captureconcernshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = captureconcernshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.FillOpacity)
		res.valueFloat = captureconcernshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = captureconcernshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.StrokeWidth)
		res.valueFloat = captureconcernshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.StrokeOpacity)
		res.valueFloat = captureconcernshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = captureconcernshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", captureconcernshape.RX)
		res.valueFloat = captureconcernshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = captureconcernshape.FontSize
	case "FontWeight":
		res.valueString = captureconcernshape.FontWeight
	case "FontColor":
		res.valueString = captureconcernshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", captureconcernshape.IsLayoutDirectionDifferent)
		res.valueBool = captureconcernshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (capturedeliverableshape *CaptureDeliverableShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = capturedeliverableshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.X)
		res.valueFloat = capturedeliverableshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.Y)
		res.valueFloat = capturedeliverableshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.Width)
		res.valueFloat = capturedeliverableshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.Height)
		res.valueFloat = capturedeliverableshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", capturedeliverableshape.IsHidden)
		res.valueBool = capturedeliverableshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", capturedeliverableshape.IsPresentationOverridden)
		res.valueBool = capturedeliverableshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = capturedeliverableshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.FillOpacity)
		res.valueFloat = capturedeliverableshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = capturedeliverableshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.StrokeWidth)
		res.valueFloat = capturedeliverableshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.StrokeOpacity)
		res.valueFloat = capturedeliverableshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = capturedeliverableshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", capturedeliverableshape.RX)
		res.valueFloat = capturedeliverableshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = capturedeliverableshape.FontSize
	case "FontWeight":
		res.valueString = capturedeliverableshape.FontWeight
	case "FontColor":
		res.valueString = capturedeliverableshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", capturedeliverableshape.IsLayoutDirectionDifferent)
		res.valueBool = capturedeliverableshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (capturediagramshape *CaptureDiagramShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = capturediagramshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.X)
		res.valueFloat = capturediagramshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.Y)
		res.valueFloat = capturediagramshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.Width)
		res.valueFloat = capturediagramshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.Height)
		res.valueFloat = capturediagramshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", capturediagramshape.IsHidden)
		res.valueBool = capturediagramshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", capturediagramshape.IsPresentationOverridden)
		res.valueBool = capturediagramshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = capturediagramshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.FillOpacity)
		res.valueFloat = capturediagramshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = capturediagramshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.StrokeWidth)
		res.valueFloat = capturediagramshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.StrokeOpacity)
		res.valueFloat = capturediagramshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = capturediagramshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", capturediagramshape.RX)
		res.valueFloat = capturediagramshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = capturediagramshape.FontSize
	case "FontWeight":
		res.valueString = capturediagramshape.FontWeight
	case "FontColor":
		res.valueString = capturediagramshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", capturediagramshape.IsLayoutDirectionDifferent)
		res.valueBool = capturediagramshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (capturenoteshape *CaptureNoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = capturenoteshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.X)
		res.valueFloat = capturenoteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.Y)
		res.valueFloat = capturenoteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.Width)
		res.valueFloat = capturenoteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.Height)
		res.valueFloat = capturenoteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", capturenoteshape.IsHidden)
		res.valueBool = capturenoteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", capturenoteshape.IsPresentationOverridden)
		res.valueBool = capturenoteshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = capturenoteshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.FillOpacity)
		res.valueFloat = capturenoteshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = capturenoteshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.StrokeWidth)
		res.valueFloat = capturenoteshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.StrokeOpacity)
		res.valueFloat = capturenoteshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = capturenoteshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", capturenoteshape.RX)
		res.valueFloat = capturenoteshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = capturenoteshape.FontSize
	case "FontWeight":
		res.valueString = capturenoteshape.FontWeight
	case "FontColor":
		res.valueString = capturenoteshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", capturenoteshape.IsLayoutDirectionDifferent)
		res.valueBool = capturenoteshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (capturerequirementshape *CaptureRequirementShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = capturerequirementshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.X)
		res.valueFloat = capturerequirementshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.Y)
		res.valueFloat = capturerequirementshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.Width)
		res.valueFloat = capturerequirementshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.Height)
		res.valueFloat = capturerequirementshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", capturerequirementshape.IsHidden)
		res.valueBool = capturerequirementshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", capturerequirementshape.IsPresentationOverridden)
		res.valueBool = capturerequirementshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = capturerequirementshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.FillOpacity)
		res.valueFloat = capturerequirementshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = capturerequirementshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.StrokeWidth)
		res.valueFloat = capturerequirementshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.StrokeOpacity)
		res.valueFloat = capturerequirementshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = capturerequirementshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", capturerequirementshape.RX)
		res.valueFloat = capturerequirementshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = capturerequirementshape.FontSize
	case "FontWeight":
		res.valueString = capturerequirementshape.FontWeight
	case "FontColor":
		res.valueString = capturerequirementshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", capturerequirementshape.IsLayoutDirectionDifferent)
		res.valueBool = capturerequirementshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (capturestakeholdershape *CaptureStakeholderShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = capturestakeholdershape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.X)
		res.valueFloat = capturestakeholdershape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.Y)
		res.valueFloat = capturestakeholdershape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.Width)
		res.valueFloat = capturestakeholdershape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.Height)
		res.valueFloat = capturestakeholdershape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", capturestakeholdershape.IsHidden)
		res.valueBool = capturestakeholdershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", capturestakeholdershape.IsPresentationOverridden)
		res.valueBool = capturestakeholdershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = capturestakeholdershape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.FillOpacity)
		res.valueFloat = capturestakeholdershape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = capturestakeholdershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.StrokeWidth)
		res.valueFloat = capturestakeholdershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.StrokeOpacity)
		res.valueFloat = capturestakeholdershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = capturestakeholdershape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", capturestakeholdershape.RX)
		res.valueFloat = capturestakeholdershape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = capturestakeholdershape.FontSize
	case "FontWeight":
		res.valueString = capturestakeholdershape.FontWeight
	case "FontColor":
		res.valueString = capturestakeholdershape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", capturestakeholdershape.IsLayoutDirectionDifferent)
		res.valueBool = capturestakeholdershape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (captureviewshape *CaptureViewShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = captureviewshape.Name
	case "X":
		res.valueString = fmt.Sprintf("%f", captureviewshape.X)
		res.valueFloat = captureviewshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", captureviewshape.Y)
		res.valueFloat = captureviewshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", captureviewshape.Width)
		res.valueFloat = captureviewshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", captureviewshape.Height)
		res.valueFloat = captureviewshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", captureviewshape.IsHidden)
		res.valueBool = captureviewshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", captureviewshape.IsPresentationOverridden)
		res.valueBool = captureviewshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = captureviewshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", captureviewshape.FillOpacity)
		res.valueFloat = captureviewshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = captureviewshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", captureviewshape.StrokeWidth)
		res.valueFloat = captureviewshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", captureviewshape.StrokeOpacity)
		res.valueFloat = captureviewshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = captureviewshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", captureviewshape.RX)
		res.valueFloat = captureviewshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = captureviewshape.FontSize
	case "FontWeight":
		res.valueString = captureviewshape.FontWeight
	case "FontColor":
		res.valueString = captureviewshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", captureviewshape.IsLayoutDirectionDifferent)
		res.valueBool = captureviewshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (contentcorrespondence *ContentCorrespondence) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = contentcorrespondence.Name
	case "Role":
		enum := contentcorrespondence.Role
		res.valueString = enum.ToCodeString()
	case "Rationale":
		res.valueString = contentcorrespondence.Rationale
	case "CaptureConceptSets":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range contentcorrespondence.CaptureConceptSets {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = contentcorrespondence.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", contentcorrespondence.IsExpanded)
		res.valueBool = contentcorrespondence.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = contentcorrespondenceshape.Name
	case "ContentCorrespondence":
		res.GongFieldValueType = GongFieldValueTypePointer
		if contentcorrespondenceshape.ContentCorrespondence != nil {
			res.valueString = contentcorrespondenceshape.ContentCorrespondence.Name
			res.ids = contentcorrespondenceshape.ContentCorrespondence.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.X)
		res.valueFloat = contentcorrespondenceshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.Y)
		res.valueFloat = contentcorrespondenceshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.Width)
		res.valueFloat = contentcorrespondenceshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.Height)
		res.valueFloat = contentcorrespondenceshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", contentcorrespondenceshape.IsHidden)
		res.valueBool = contentcorrespondenceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", contentcorrespondenceshape.IsPresentationOverridden)
		res.valueBool = contentcorrespondenceshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = contentcorrespondenceshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.FillOpacity)
		res.valueFloat = contentcorrespondenceshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = contentcorrespondenceshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.StrokeWidth)
		res.valueFloat = contentcorrespondenceshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.StrokeOpacity)
		res.valueFloat = contentcorrespondenceshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = contentcorrespondenceshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", contentcorrespondenceshape.RX)
		res.valueFloat = contentcorrespondenceshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = contentcorrespondenceshape.FontSize
	case "FontWeight":
		res.valueString = contentcorrespondenceshape.FontWeight
	case "FontColor":
		res.valueString = contentcorrespondenceshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", contentcorrespondenceshape.IsLayoutDirectionDifferent)
		res.valueBool = contentcorrespondenceshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagramcorrespondence *DiagramCorrespondence) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramcorrespondence.Name
	case "CaptionOverride":
		res.valueString = diagramcorrespondence.CaptionOverride
	case "CaptureConceptSets":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramcorrespondence.CaptureConceptSets {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = diagramcorrespondence.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagramcorrespondence.IsExpanded)
		res.valueBool = diagramcorrespondence.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramcorrespondenceshape.Name
	case "DiagramCorrespondence":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramcorrespondenceshape.DiagramCorrespondence != nil {
			res.valueString = diagramcorrespondenceshape.DiagramCorrespondence.Name
			res.ids = diagramcorrespondenceshape.DiagramCorrespondence.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.X)
		res.valueFloat = diagramcorrespondenceshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.Y)
		res.valueFloat = diagramcorrespondenceshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.Width)
		res.valueFloat = diagramcorrespondenceshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.Height)
		res.valueFloat = diagramcorrespondenceshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", diagramcorrespondenceshape.IsHidden)
		res.valueBool = diagramcorrespondenceshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", diagramcorrespondenceshape.IsPresentationOverridden)
		res.valueBool = diagramcorrespondenceshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = diagramcorrespondenceshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.FillOpacity)
		res.valueFloat = diagramcorrespondenceshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = diagramcorrespondenceshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.StrokeWidth)
		res.valueFloat = diagramcorrespondenceshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.StrokeOpacity)
		res.valueFloat = diagramcorrespondenceshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = diagramcorrespondenceshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", diagramcorrespondenceshape.RX)
		res.valueFloat = diagramcorrespondenceshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = diagramcorrespondenceshape.FontSize
	case "FontWeight":
		res.valueString = diagramcorrespondenceshape.FontWeight
	case "FontColor":
		res.valueString = diagramcorrespondenceshape.FontColor
	case "IsLayoutDirectionDifferent":
		res.valueString = fmt.Sprintf("%t", diagramcorrespondenceshape.IsLayoutDirectionDifferent)
		res.valueBool = diagramcorrespondenceshape.IsLayoutDirectionDifferent
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (diagrammmp *DiagramMmp) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagrammmp.Name
	case "Description":
		res.valueString = diagrammmp.Description
	case "ComputedPrefix":
		res.valueString = diagrammmp.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsExpanded)
		res.valueBool = diagrammmp.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsChecked)
		res.valueBool = diagrammmp.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsEditable_)
		res.valueBool = diagrammmp.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsShowPrefix)
		res.valueBool = diagrammmp.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsInAutoLayoutMode":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsInAutoLayoutMode)
		res.valueBool = diagrammmp.IsInAutoLayoutMode
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagrammmp.Width)
		res.valueFloat = diagrammmp.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagrammmp.Height)
		res.valueFloat = diagrammmp.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagrammmp.DefaultBoxWidth)
		res.valueFloat = diagrammmp.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagrammmp.DefaultBoxHeigth)
		res.valueFloat = diagrammmp.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "ContentCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.ContentCorrespondences {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ContentCorrespondence_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.ContentCorrespondence_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.DiagramCorrespondences {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramCorrespondence_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.DiagramCorrespondence_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureConceptSet_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureConceptSet_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureStakeholder_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureStakeholder_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureConcern_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureConcern_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureDeliverable_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureDeliverable_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureRequirement_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureRequirement_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureView_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureView_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureConcept_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureConcept_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureNote_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureNote_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "CaptureDiagram_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.CaptureDiagram_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "BookTargetBook_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.BookTargetBook_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "BookTargetChapter_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.BookTargetChapter_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "BookTargetParagraph_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.BookTargetParagraph_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "BookTargetImage_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagrammmp.BookTargetImage_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsCaptureElementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsCaptureElementsNodeExpanded)
		res.valueBool = diagrammmp.IsCaptureElementsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsContentCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsContentCorrespondencesNodeExpanded)
		res.valueBool = diagrammmp.IsContentCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsDiagramCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsDiagramCorrespondencesNodeExpanded)
		res.valueBool = diagrammmp.IsDiagramCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsBookElementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagrammmp.IsBookElementsNodeExpanded)
		res.valueBool = diagrammmp.IsBookElementsNodeExpanded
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
	case "Language":
		enum := library.Language
		res.valueString = enum.ToCodeString()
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
	case "CaptureConceptSets":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.CaptureConceptSets {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ContentCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ContentCorrespondences {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramCorrespondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DiagramCorrespondences {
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
	case "IsConceptSetsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsConceptSetsNodeExpanded)
		res.valueBool = library.IsConceptSetsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsContentCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsContentCorrespondencesNodeExpanded)
		res.valueBool = library.IsContentCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ContentCorrespondencesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ContentCorrespondencesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDiagramCorrespondencesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDiagramCorrespondencesNodeExpanded)
		res.valueBool = library.IsDiagramCorrespondencesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DiagramCorrespondencesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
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
	case "IsCaptureToBookNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsCaptureToBookNodeExpanded)
		res.valueBool = library.IsCaptureToBookNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsBookToCaptureNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsBookToCaptureNodeExpanded)
		res.valueBool = library.IsBookToCaptureNodeExpanded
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
func (booktargetbookshape *BookTargetBookShape) GongGetGongstructName() string {
	return "BookTargetBookShape"
}

func (booktargetchaptershape *BookTargetChapterShape) GongGetGongstructName() string {
	return "BookTargetChapterShape"
}

func (booktargetimageshape *BookTargetImageShape) GongGetGongstructName() string {
	return "BookTargetImageShape"
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongGetGongstructName() string {
	return "BookTargetParagraphShape"
}

func (captureconceptset *CaptureConceptSet) GongGetGongstructName() string {
	return "CaptureConceptSet"
}

func (captureconceptsetshape *CaptureConceptSetShape) GongGetGongstructName() string {
	return "CaptureConceptSetShape"
}

func (captureconceptshape *CaptureConceptShape) GongGetGongstructName() string {
	return "CaptureConceptShape"
}

func (captureconcernshape *CaptureConcernShape) GongGetGongstructName() string {
	return "CaptureConcernShape"
}

func (capturedeliverableshape *CaptureDeliverableShape) GongGetGongstructName() string {
	return "CaptureDeliverableShape"
}

func (capturediagramshape *CaptureDiagramShape) GongGetGongstructName() string {
	return "CaptureDiagramShape"
}

func (capturenoteshape *CaptureNoteShape) GongGetGongstructName() string {
	return "CaptureNoteShape"
}

func (capturerequirementshape *CaptureRequirementShape) GongGetGongstructName() string {
	return "CaptureRequirementShape"
}

func (capturestakeholdershape *CaptureStakeholderShape) GongGetGongstructName() string {
	return "CaptureStakeholderShape"
}

func (captureviewshape *CaptureViewShape) GongGetGongstructName() string {
	return "CaptureViewShape"
}

func (contentcorrespondence *ContentCorrespondence) GongGetGongstructName() string {
	return "ContentCorrespondence"
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongGetGongstructName() string {
	return "ContentCorrespondenceShape"
}

func (diagramcorrespondence *DiagramCorrespondence) GongGetGongstructName() string {
	return "DiagramCorrespondence"
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongGetGongstructName() string {
	return "DiagramCorrespondenceShape"
}

func (diagrammmp *DiagramMmp) GongGetGongstructName() string {
	return "DiagramMmp"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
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
	__gong__rebuildMapString(stage.BookTargetBookShapes, &stage.BookTargetBookShapes_mapString)

	__gong__rebuildMapString(stage.BookTargetChapterShapes, &stage.BookTargetChapterShapes_mapString)

	__gong__rebuildMapString(stage.BookTargetImageShapes, &stage.BookTargetImageShapes_mapString)

	__gong__rebuildMapString(stage.BookTargetParagraphShapes, &stage.BookTargetParagraphShapes_mapString)

	__gong__rebuildMapString(stage.CaptureConceptSets, &stage.CaptureConceptSets_mapString)

	__gong__rebuildMapString(stage.CaptureConceptSetShapes, &stage.CaptureConceptSetShapes_mapString)

	__gong__rebuildMapString(stage.CaptureConceptShapes, &stage.CaptureConceptShapes_mapString)

	__gong__rebuildMapString(stage.CaptureConcernShapes, &stage.CaptureConcernShapes_mapString)

	__gong__rebuildMapString(stage.CaptureDeliverableShapes, &stage.CaptureDeliverableShapes_mapString)

	__gong__rebuildMapString(stage.CaptureDiagramShapes, &stage.CaptureDiagramShapes_mapString)

	__gong__rebuildMapString(stage.CaptureNoteShapes, &stage.CaptureNoteShapes_mapString)

	__gong__rebuildMapString(stage.CaptureRequirementShapes, &stage.CaptureRequirementShapes_mapString)

	__gong__rebuildMapString(stage.CaptureStakeholderShapes, &stage.CaptureStakeholderShapes_mapString)

	__gong__rebuildMapString(stage.CaptureViewShapes, &stage.CaptureViewShapes_mapString)

	__gong__rebuildMapString(stage.ContentCorrespondences, &stage.ContentCorrespondences_mapString)

	__gong__rebuildMapString(stage.ContentCorrespondenceShapes, &stage.ContentCorrespondenceShapes_mapString)

	__gong__rebuildMapString(stage.DiagramCorrespondences, &stage.DiagramCorrespondences_mapString)

	__gong__rebuildMapString(stage.DiagramCorrespondenceShapes, &stage.DiagramCorrespondenceShapes_mapString)

	__gong__rebuildMapString(stage.DiagramMmps, &stage.DiagramMmps_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

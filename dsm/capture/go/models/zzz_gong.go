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
	AnalysisNeeds                map[*AnalysisNeed]struct{}
	AnalysisNeeds_instance       map[*AnalysisNeed]*AnalysisNeed
	AnalysisNeeds_mapString      map[string]*AnalysisNeed
	AnalysisNeedOrder            uint
	AnalysisNeed_stagedOrder     map[*AnalysisNeed]uint
	AnalysisNeed_orderStaged     map[uint]*AnalysisNeed
	AnalysisNeeds_reference      map[*AnalysisNeed]*AnalysisNeed
	AnalysisNeeds_referenceOrder map[*AnalysisNeed]uint

	// insertion point for slice of pointers maps
	OnAfterAnalysisNeedCreateCallback GongOnAfterCreateInterface[AnalysisNeed]
	OnAfterAnalysisNeedUpdateCallback GongOnAfterUpdateInterface[AnalysisNeed]
	OnAfterAnalysisNeedDeleteCallback GongOnAfterDeleteInterface[AnalysisNeed]

	Concepts                map[*Concept]struct{}
	Concepts_instance       map[*Concept]*Concept
	Concepts_mapString      map[string]*Concept
	ConceptOrder            uint
	Concept_stagedOrder     map[*Concept]uint
	Concept_orderStaged     map[uint]*Concept
	Concepts_reference      map[*Concept]*Concept
	Concepts_referenceOrder map[*Concept]uint

	// insertion point for slice of pointers maps
	Concept_Tools_reverseMap map[*Tool]*Concept

	OnAfterConceptCreateCallback GongOnAfterCreateInterface[Concept]
	OnAfterConceptUpdateCallback GongOnAfterUpdateInterface[Concept]
	OnAfterConceptDeleteCallback GongOnAfterDeleteInterface[Concept]

	ConceptShapes                map[*ConceptShape]struct{}
	ConceptShapes_instance       map[*ConceptShape]*ConceptShape
	ConceptShapes_mapString      map[string]*ConceptShape
	ConceptShapeOrder            uint
	ConceptShape_stagedOrder     map[*ConceptShape]uint
	ConceptShape_orderStaged     map[uint]*ConceptShape
	ConceptShapes_reference      map[*ConceptShape]*ConceptShape
	ConceptShapes_referenceOrder map[*ConceptShape]uint

	// insertion point for slice of pointers maps
	OnAfterConceptShapeCreateCallback GongOnAfterCreateInterface[ConceptShape]
	OnAfterConceptShapeUpdateCallback GongOnAfterUpdateInterface[ConceptShape]
	OnAfterConceptShapeDeleteCallback GongOnAfterDeleteInterface[ConceptShape]

	Concerns                map[*Concern]struct{}
	Concerns_instance       map[*Concern]*Concern
	Concerns_mapString      map[string]*Concern
	ConcernOrder            uint
	Concern_stagedOrder     map[*Concern]uint
	Concern_orderStaged     map[uint]*Concern
	Concerns_reference      map[*Concern]*Concern
	Concerns_referenceOrder map[*Concern]uint

	// insertion point for slice of pointers maps
	Concern_SubConcerns_reverseMap map[*Concern]*Concern

	Concern_Inputs_reverseMap map[*Deliverable]*Concern

	Concern_Outputs_reverseMap map[*Deliverable]*Concern

	OnAfterConcernCreateCallback GongOnAfterCreateInterface[Concern]
	OnAfterConcernUpdateCallback GongOnAfterUpdateInterface[Concern]
	OnAfterConcernDeleteCallback GongOnAfterDeleteInterface[Concern]

	ConcernCompositionShapes                map[*ConcernCompositionShape]struct{}
	ConcernCompositionShapes_instance       map[*ConcernCompositionShape]*ConcernCompositionShape
	ConcernCompositionShapes_mapString      map[string]*ConcernCompositionShape
	ConcernCompositionShapeOrder            uint
	ConcernCompositionShape_stagedOrder     map[*ConcernCompositionShape]uint
	ConcernCompositionShape_orderStaged     map[uint]*ConcernCompositionShape
	ConcernCompositionShapes_reference      map[*ConcernCompositionShape]*ConcernCompositionShape
	ConcernCompositionShapes_referenceOrder map[*ConcernCompositionShape]uint

	// insertion point for slice of pointers maps
	ConcernCompositionShape_ControlPointShapes_reverseMap map[*ControlPointShape]*ConcernCompositionShape

	OnAfterConcernCompositionShapeCreateCallback GongOnAfterCreateInterface[ConcernCompositionShape]
	OnAfterConcernCompositionShapeUpdateCallback GongOnAfterUpdateInterface[ConcernCompositionShape]
	OnAfterConcernCompositionShapeDeleteCallback GongOnAfterDeleteInterface[ConcernCompositionShape]

	ConcernInputShapes                map[*ConcernInputShape]struct{}
	ConcernInputShapes_instance       map[*ConcernInputShape]*ConcernInputShape
	ConcernInputShapes_mapString      map[string]*ConcernInputShape
	ConcernInputShapeOrder            uint
	ConcernInputShape_stagedOrder     map[*ConcernInputShape]uint
	ConcernInputShape_orderStaged     map[uint]*ConcernInputShape
	ConcernInputShapes_reference      map[*ConcernInputShape]*ConcernInputShape
	ConcernInputShapes_referenceOrder map[*ConcernInputShape]uint

	// insertion point for slice of pointers maps
	ConcernInputShape_ControlPointShapes_reverseMap map[*ControlPointShape]*ConcernInputShape

	OnAfterConcernInputShapeCreateCallback GongOnAfterCreateInterface[ConcernInputShape]
	OnAfterConcernInputShapeUpdateCallback GongOnAfterUpdateInterface[ConcernInputShape]
	OnAfterConcernInputShapeDeleteCallback GongOnAfterDeleteInterface[ConcernInputShape]

	ConcernOutputShapes                map[*ConcernOutputShape]struct{}
	ConcernOutputShapes_instance       map[*ConcernOutputShape]*ConcernOutputShape
	ConcernOutputShapes_mapString      map[string]*ConcernOutputShape
	ConcernOutputShapeOrder            uint
	ConcernOutputShape_stagedOrder     map[*ConcernOutputShape]uint
	ConcernOutputShape_orderStaged     map[uint]*ConcernOutputShape
	ConcernOutputShapes_reference      map[*ConcernOutputShape]*ConcernOutputShape
	ConcernOutputShapes_referenceOrder map[*ConcernOutputShape]uint

	// insertion point for slice of pointers maps
	ConcernOutputShape_ControlPointShapes_reverseMap map[*ControlPointShape]*ConcernOutputShape

	OnAfterConcernOutputShapeCreateCallback GongOnAfterCreateInterface[ConcernOutputShape]
	OnAfterConcernOutputShapeUpdateCallback GongOnAfterUpdateInterface[ConcernOutputShape]
	OnAfterConcernOutputShapeDeleteCallback GongOnAfterDeleteInterface[ConcernOutputShape]

	ConcernShapes                map[*ConcernShape]struct{}
	ConcernShapes_instance       map[*ConcernShape]*ConcernShape
	ConcernShapes_mapString      map[string]*ConcernShape
	ConcernShapeOrder            uint
	ConcernShape_stagedOrder     map[*ConcernShape]uint
	ConcernShape_orderStaged     map[uint]*ConcernShape
	ConcernShapes_reference      map[*ConcernShape]*ConcernShape
	ConcernShapes_referenceOrder map[*ConcernShape]uint

	// insertion point for slice of pointers maps
	OnAfterConcernShapeCreateCallback GongOnAfterCreateInterface[ConcernShape]
	OnAfterConcernShapeUpdateCallback GongOnAfterUpdateInterface[ConcernShape]
	OnAfterConcernShapeDeleteCallback GongOnAfterDeleteInterface[ConcernShape]

	ControlPointShapes                map[*ControlPointShape]struct{}
	ControlPointShapes_instance       map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_mapString      map[string]*ControlPointShape
	ControlPointShapeOrder            uint
	ControlPointShape_stagedOrder     map[*ControlPointShape]uint
	ControlPointShape_orderStaged     map[uint]*ControlPointShape
	ControlPointShapes_reference      map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_referenceOrder map[*ControlPointShape]uint

	// insertion point for slice of pointers maps
	OnAfterControlPointShapeCreateCallback GongOnAfterCreateInterface[ControlPointShape]
	OnAfterControlPointShapeUpdateCallback GongOnAfterUpdateInterface[ControlPointShape]
	OnAfterControlPointShapeDeleteCallback GongOnAfterDeleteInterface[ControlPointShape]

	Deliverables                map[*Deliverable]struct{}
	Deliverables_instance       map[*Deliverable]*Deliverable
	Deliverables_mapString      map[string]*Deliverable
	DeliverableOrder            uint
	Deliverable_stagedOrder     map[*Deliverable]uint
	Deliverable_orderStaged     map[uint]*Deliverable
	Deliverables_reference      map[*Deliverable]*Deliverable
	Deliverables_referenceOrder map[*Deliverable]uint

	// insertion point for slice of pointers maps
	Deliverable_SubDeliverables_reverseMap map[*Deliverable]*Deliverable

	Deliverable_Views_reverseMap map[*View]*Deliverable

	Deliverable_Concepts_reverseMap map[*Concept]*Deliverable

	OnAfterDeliverableCreateCallback GongOnAfterCreateInterface[Deliverable]
	OnAfterDeliverableUpdateCallback GongOnAfterUpdateInterface[Deliverable]
	OnAfterDeliverableDeleteCallback GongOnAfterDeleteInterface[Deliverable]

	DeliverableCompositionShapes                map[*DeliverableCompositionShape]struct{}
	DeliverableCompositionShapes_instance       map[*DeliverableCompositionShape]*DeliverableCompositionShape
	DeliverableCompositionShapes_mapString      map[string]*DeliverableCompositionShape
	DeliverableCompositionShapeOrder            uint
	DeliverableCompositionShape_stagedOrder     map[*DeliverableCompositionShape]uint
	DeliverableCompositionShape_orderStaged     map[uint]*DeliverableCompositionShape
	DeliverableCompositionShapes_reference      map[*DeliverableCompositionShape]*DeliverableCompositionShape
	DeliverableCompositionShapes_referenceOrder map[*DeliverableCompositionShape]uint

	// insertion point for slice of pointers maps
	DeliverableCompositionShape_ControlPointShapes_reverseMap map[*ControlPointShape]*DeliverableCompositionShape

	OnAfterDeliverableCompositionShapeCreateCallback GongOnAfterCreateInterface[DeliverableCompositionShape]
	OnAfterDeliverableCompositionShapeUpdateCallback GongOnAfterUpdateInterface[DeliverableCompositionShape]
	OnAfterDeliverableCompositionShapeDeleteCallback GongOnAfterDeleteInterface[DeliverableCompositionShape]

	DeliverableConceptShapes                map[*DeliverableConceptShape]struct{}
	DeliverableConceptShapes_instance       map[*DeliverableConceptShape]*DeliverableConceptShape
	DeliverableConceptShapes_mapString      map[string]*DeliverableConceptShape
	DeliverableConceptShapeOrder            uint
	DeliverableConceptShape_stagedOrder     map[*DeliverableConceptShape]uint
	DeliverableConceptShape_orderStaged     map[uint]*DeliverableConceptShape
	DeliverableConceptShapes_reference      map[*DeliverableConceptShape]*DeliverableConceptShape
	DeliverableConceptShapes_referenceOrder map[*DeliverableConceptShape]uint

	// insertion point for slice of pointers maps
	DeliverableConceptShape_ControlPointShapes_reverseMap map[*ControlPointShape]*DeliverableConceptShape

	OnAfterDeliverableConceptShapeCreateCallback GongOnAfterCreateInterface[DeliverableConceptShape]
	OnAfterDeliverableConceptShapeUpdateCallback GongOnAfterUpdateInterface[DeliverableConceptShape]
	OnAfterDeliverableConceptShapeDeleteCallback GongOnAfterDeleteInterface[DeliverableConceptShape]

	DeliverableShapes                map[*DeliverableShape]struct{}
	DeliverableShapes_instance       map[*DeliverableShape]*DeliverableShape
	DeliverableShapes_mapString      map[string]*DeliverableShape
	DeliverableShapeOrder            uint
	DeliverableShape_stagedOrder     map[*DeliverableShape]uint
	DeliverableShape_orderStaged     map[uint]*DeliverableShape
	DeliverableShapes_reference      map[*DeliverableShape]*DeliverableShape
	DeliverableShapes_referenceOrder map[*DeliverableShape]uint

	// insertion point for slice of pointers maps
	OnAfterDeliverableShapeCreateCallback GongOnAfterCreateInterface[DeliverableShape]
	OnAfterDeliverableShapeUpdateCallback GongOnAfterUpdateInterface[DeliverableShape]
	OnAfterDeliverableShapeDeleteCallback GongOnAfterDeleteInterface[DeliverableShape]

	DeliverableViewShapes                map[*DeliverableViewShape]struct{}
	DeliverableViewShapes_instance       map[*DeliverableViewShape]*DeliverableViewShape
	DeliverableViewShapes_mapString      map[string]*DeliverableViewShape
	DeliverableViewShapeOrder            uint
	DeliverableViewShape_stagedOrder     map[*DeliverableViewShape]uint
	DeliverableViewShape_orderStaged     map[uint]*DeliverableViewShape
	DeliverableViewShapes_reference      map[*DeliverableViewShape]*DeliverableViewShape
	DeliverableViewShapes_referenceOrder map[*DeliverableViewShape]uint

	// insertion point for slice of pointers maps
	DeliverableViewShape_ControlPointShapes_reverseMap map[*ControlPointShape]*DeliverableViewShape

	OnAfterDeliverableViewShapeCreateCallback GongOnAfterCreateInterface[DeliverableViewShape]
	OnAfterDeliverableViewShapeUpdateCallback GongOnAfterUpdateInterface[DeliverableViewShape]
	OnAfterDeliverableViewShapeDeleteCallback GongOnAfterDeleteInterface[DeliverableViewShape]

	Diagrams                map[*Diagram]struct{}
	Diagrams_instance       map[*Diagram]*Diagram
	Diagrams_mapString      map[string]*Diagram
	DiagramOrder            uint
	Diagram_stagedOrder     map[*Diagram]uint
	Diagram_orderStaged     map[uint]*Diagram
	Diagrams_reference      map[*Diagram]*Diagram
	Diagrams_referenceOrder map[*Diagram]uint

	// insertion point for slice of pointers maps
	Diagram_ConcernsWhoseRequirementsNodeIsExpanded_reverseMap map[*Concern]*Diagram

	Diagram_Deliverable_Shapes_reverseMap map[*DeliverableShape]*Diagram

	Diagram_DeliverablesWhoseNodeIsExpanded_reverseMap map[*Deliverable]*Diagram

	Diagram_DeliverablesWhoseViewsNodeIsExpanded_reverseMap map[*Deliverable]*Diagram

	Diagram_DeliverablesWhoseConceptsNodeIsExpanded_reverseMap map[*Deliverable]*Diagram

	Diagram_DeliverableComposition_Shapes_reverseMap map[*DeliverableCompositionShape]*Diagram

	Diagram_Concern_Shapes_reverseMap map[*ConcernShape]*Diagram

	Diagram_ConcernsWhoseNodeIsExpanded_reverseMap map[*Concern]*Diagram

	Diagram_ConcernsWhoseInputNodeIsExpanded_reverseMap map[*Concern]*Diagram

	Diagram_ConcernsWhoseStakeholderNodeIsExpanded_reverseMap map[*Concern]*Diagram

	Diagram_ConcernssWhoseOutputNodeIsExpanded_reverseMap map[*Concern]*Diagram

	Diagram_ConcernComposition_Shapes_reverseMap map[*ConcernCompositionShape]*Diagram

	Diagram_ConcernInputShapes_reverseMap map[*ConcernInputShape]*Diagram

	Diagram_ConcernOutputShapes_reverseMap map[*ConcernOutputShape]*Diagram

	Diagram_Note_Shapes_reverseMap map[*NoteShape]*Diagram

	Diagram_NotesWhoseNodeIsExpanded_reverseMap map[*Note]*Diagram

	Diagram_NoteDeliverableShapes_reverseMap map[*NoteDeliverableShape]*Diagram

	Diagram_NoteTaskShapes_reverseMap map[*NoteTaskShape]*Diagram

	Diagram_NoteResourceShapes_reverseMap map[*NoteStakeholderShape]*Diagram

	Diagram_NoteViewShapes_reverseMap map[*NoteViewShape]*Diagram

	Diagram_NoteConceptShapes_reverseMap map[*NoteConceptShape]*Diagram

	Diagram_Stakeholder_Shapes_reverseMap map[*StakeholderShape]*Diagram

	Diagram_ResourcesWhoseNodeIsExpanded_reverseMap map[*Stakeholder]*Diagram

	Diagram_ResourceComposition_Shapes_reverseMap map[*StakeholderCompositionShape]*Diagram

	Diagram_StakeholderConcernShapes_reverseMap map[*StakeholderConcernShape]*Diagram

	Diagram_Requirement_Shapes_reverseMap map[*RequirementShape]*Diagram

	Diagram_RequirementsWhoseNodeIsExpanded_reverseMap map[*Requirement]*Diagram

	Diagram_RequirementsWhoseConcernsNodeIsExpanded_reverseMap map[*Requirement]*Diagram

	Diagram_RequirementsWhoseViewsNodeIsExpanded_reverseMap map[*Requirement]*Diagram

	Diagram_RequirementsWhoseConceptsNodeIsExpanded_reverseMap map[*Requirement]*Diagram

	Diagram_RequirementConcernShapes_reverseMap map[*RequirementConcernShape]*Diagram

	Diagram_RequirementViewShapes_reverseMap map[*RequirementViewShape]*Diagram

	Diagram_RequirementConceptShapes_reverseMap map[*RequirementConceptShape]*Diagram

	Diagram_View_Shapes_reverseMap map[*ViewShape]*Diagram

	Diagram_ViewsWhoseNodeIsExpanded_reverseMap map[*View]*Diagram

	Diagram_ViewsWhoseDeliverablesNodeIsExpanded_reverseMap map[*View]*Diagram

	Diagram_ViewsWhoseConceptsNodeIsExpanded_reverseMap map[*View]*Diagram

	Diagram_ViewsWhoseRequirementsNodeIsExpanded_reverseMap map[*View]*Diagram

	Diagram_ViewsWhoseNotesNodeIsExpanded_reverseMap map[*View]*Diagram

	Diagram_DeliverableViewShapes_reverseMap map[*DeliverableViewShape]*Diagram

	Diagram_ViewConceptShapes_reverseMap map[*ViewConceptShape]*Diagram

	Diagram_Concept_Shapes_reverseMap map[*ConceptShape]*Diagram

	Diagram_ConceptsWhoseNodeIsExpanded_reverseMap map[*Concept]*Diagram

	Diagram_ConceptsWhoseViewsNodeIsExpanded_reverseMap map[*Concept]*Diagram

	Diagram_ConceptsWhoseDeliverablesNodeIsExpanded_reverseMap map[*Concept]*Diagram

	Diagram_ConceptsWhoseRequirementsNodeIsExpanded_reverseMap map[*Concept]*Diagram

	Diagram_ConceptsWhoseNotesNodeIsExpanded_reverseMap map[*Concept]*Diagram

	Diagram_DeliverableConceptShapes_reverseMap map[*DeliverableConceptShape]*Diagram

	Diagram_Library_Shapes_reverseMap map[*LibraryShape]*Diagram

	Diagram_LibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Diagram

	OnAfterDiagramCreateCallback GongOnAfterCreateInterface[Diagram]
	OnAfterDiagramUpdateCallback GongOnAfterUpdateInterface[Diagram]
	OnAfterDiagramDeleteCallback GongOnAfterDeleteInterface[Diagram]

	Librarys                map[*Library]struct{}
	Librarys_instance       map[*Library]*Library
	Librarys_mapString      map[string]*Library
	LibraryOrder            uint
	Library_stagedOrder     map[*Library]uint
	Library_orderStaged     map[uint]*Library
	Librarys_reference      map[*Library]*Library
	Librarys_referenceOrder map[*Library]uint

	// insertion point for slice of pointers maps
	Library_RootDeliverables_reverseMap map[*Deliverable]*Library

	Library_RootConcerns_reverseMap map[*Concern]*Library

	Library_RootStakeholders_reverseMap map[*Stakeholder]*Library

	Library_RootRequirements_reverseMap map[*Requirement]*Library

	Library_RootViews_reverseMap map[*View]*Library

	Library_RootConcepts_reverseMap map[*Concept]*Library

	Library_AnalysisNeeds_reverseMap map[*AnalysisNeed]*Library

	Library_Notes_reverseMap map[*Note]*Library

	Library_Diagrams_reverseMap map[*Diagram]*Library

	Library_SubLibraries_reverseMap map[*Library]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	LibraryShapes                map[*LibraryShape]struct{}
	LibraryShapes_instance       map[*LibraryShape]*LibraryShape
	LibraryShapes_mapString      map[string]*LibraryShape
	LibraryShapeOrder            uint
	LibraryShape_stagedOrder     map[*LibraryShape]uint
	LibraryShape_orderStaged     map[uint]*LibraryShape
	LibraryShapes_reference      map[*LibraryShape]*LibraryShape
	LibraryShapes_referenceOrder map[*LibraryShape]uint

	// insertion point for slice of pointers maps
	OnAfterLibraryShapeCreateCallback GongOnAfterCreateInterface[LibraryShape]
	OnAfterLibraryShapeUpdateCallback GongOnAfterUpdateInterface[LibraryShape]
	OnAfterLibraryShapeDeleteCallback GongOnAfterDeleteInterface[LibraryShape]

	Notes                map[*Note]struct{}
	Notes_instance       map[*Note]*Note
	Notes_mapString      map[string]*Note
	NoteOrder            uint
	Note_stagedOrder     map[*Note]uint
	Note_orderStaged     map[uint]*Note
	Notes_reference      map[*Note]*Note
	Notes_referenceOrder map[*Note]uint

	// insertion point for slice of pointers maps
	Note_Deliverables_reverseMap map[*Deliverable]*Note

	Note_Tasks_reverseMap map[*Concern]*Note

	Note_Resources_reverseMap map[*Stakeholder]*Note

	Note_Views_reverseMap map[*View]*Note

	Note_Concepts_reverseMap map[*Concept]*Note

	OnAfterNoteCreateCallback GongOnAfterCreateInterface[Note]
	OnAfterNoteUpdateCallback GongOnAfterUpdateInterface[Note]
	OnAfterNoteDeleteCallback GongOnAfterDeleteInterface[Note]

	NoteConceptShapes                map[*NoteConceptShape]struct{}
	NoteConceptShapes_instance       map[*NoteConceptShape]*NoteConceptShape
	NoteConceptShapes_mapString      map[string]*NoteConceptShape
	NoteConceptShapeOrder            uint
	NoteConceptShape_stagedOrder     map[*NoteConceptShape]uint
	NoteConceptShape_orderStaged     map[uint]*NoteConceptShape
	NoteConceptShapes_reference      map[*NoteConceptShape]*NoteConceptShape
	NoteConceptShapes_referenceOrder map[*NoteConceptShape]uint

	// insertion point for slice of pointers maps
	NoteConceptShape_ControlPointShapes_reverseMap map[*ControlPointShape]*NoteConceptShape

	OnAfterNoteConceptShapeCreateCallback GongOnAfterCreateInterface[NoteConceptShape]
	OnAfterNoteConceptShapeUpdateCallback GongOnAfterUpdateInterface[NoteConceptShape]
	OnAfterNoteConceptShapeDeleteCallback GongOnAfterDeleteInterface[NoteConceptShape]

	NoteDeliverableShapes                map[*NoteDeliverableShape]struct{}
	NoteDeliverableShapes_instance       map[*NoteDeliverableShape]*NoteDeliverableShape
	NoteDeliverableShapes_mapString      map[string]*NoteDeliverableShape
	NoteDeliverableShapeOrder            uint
	NoteDeliverableShape_stagedOrder     map[*NoteDeliverableShape]uint
	NoteDeliverableShape_orderStaged     map[uint]*NoteDeliverableShape
	NoteDeliverableShapes_reference      map[*NoteDeliverableShape]*NoteDeliverableShape
	NoteDeliverableShapes_referenceOrder map[*NoteDeliverableShape]uint

	// insertion point for slice of pointers maps
	NoteDeliverableShape_ControlPointShapes_reverseMap map[*ControlPointShape]*NoteDeliverableShape

	OnAfterNoteDeliverableShapeCreateCallback GongOnAfterCreateInterface[NoteDeliverableShape]
	OnAfterNoteDeliverableShapeUpdateCallback GongOnAfterUpdateInterface[NoteDeliverableShape]
	OnAfterNoteDeliverableShapeDeleteCallback GongOnAfterDeleteInterface[NoteDeliverableShape]

	NoteShapes                map[*NoteShape]struct{}
	NoteShapes_instance       map[*NoteShape]*NoteShape
	NoteShapes_mapString      map[string]*NoteShape
	NoteShapeOrder            uint
	NoteShape_stagedOrder     map[*NoteShape]uint
	NoteShape_orderStaged     map[uint]*NoteShape
	NoteShapes_reference      map[*NoteShape]*NoteShape
	NoteShapes_referenceOrder map[*NoteShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteShapeCreateCallback GongOnAfterCreateInterface[NoteShape]
	OnAfterNoteShapeUpdateCallback GongOnAfterUpdateInterface[NoteShape]
	OnAfterNoteShapeDeleteCallback GongOnAfterDeleteInterface[NoteShape]

	NoteStakeholderShapes                map[*NoteStakeholderShape]struct{}
	NoteStakeholderShapes_instance       map[*NoteStakeholderShape]*NoteStakeholderShape
	NoteStakeholderShapes_mapString      map[string]*NoteStakeholderShape
	NoteStakeholderShapeOrder            uint
	NoteStakeholderShape_stagedOrder     map[*NoteStakeholderShape]uint
	NoteStakeholderShape_orderStaged     map[uint]*NoteStakeholderShape
	NoteStakeholderShapes_reference      map[*NoteStakeholderShape]*NoteStakeholderShape
	NoteStakeholderShapes_referenceOrder map[*NoteStakeholderShape]uint

	// insertion point for slice of pointers maps
	NoteStakeholderShape_ControlPointShapes_reverseMap map[*ControlPointShape]*NoteStakeholderShape

	OnAfterNoteStakeholderShapeCreateCallback GongOnAfterCreateInterface[NoteStakeholderShape]
	OnAfterNoteStakeholderShapeUpdateCallback GongOnAfterUpdateInterface[NoteStakeholderShape]
	OnAfterNoteStakeholderShapeDeleteCallback GongOnAfterDeleteInterface[NoteStakeholderShape]

	NoteTaskShapes                map[*NoteTaskShape]struct{}
	NoteTaskShapes_instance       map[*NoteTaskShape]*NoteTaskShape
	NoteTaskShapes_mapString      map[string]*NoteTaskShape
	NoteTaskShapeOrder            uint
	NoteTaskShape_stagedOrder     map[*NoteTaskShape]uint
	NoteTaskShape_orderStaged     map[uint]*NoteTaskShape
	NoteTaskShapes_reference      map[*NoteTaskShape]*NoteTaskShape
	NoteTaskShapes_referenceOrder map[*NoteTaskShape]uint

	// insertion point for slice of pointers maps
	NoteTaskShape_ControlPointShapes_reverseMap map[*ControlPointShape]*NoteTaskShape

	OnAfterNoteTaskShapeCreateCallback GongOnAfterCreateInterface[NoteTaskShape]
	OnAfterNoteTaskShapeUpdateCallback GongOnAfterUpdateInterface[NoteTaskShape]
	OnAfterNoteTaskShapeDeleteCallback GongOnAfterDeleteInterface[NoteTaskShape]

	NoteViewShapes                map[*NoteViewShape]struct{}
	NoteViewShapes_instance       map[*NoteViewShape]*NoteViewShape
	NoteViewShapes_mapString      map[string]*NoteViewShape
	NoteViewShapeOrder            uint
	NoteViewShape_stagedOrder     map[*NoteViewShape]uint
	NoteViewShape_orderStaged     map[uint]*NoteViewShape
	NoteViewShapes_reference      map[*NoteViewShape]*NoteViewShape
	NoteViewShapes_referenceOrder map[*NoteViewShape]uint

	// insertion point for slice of pointers maps
	NoteViewShape_ControlPointShapes_reverseMap map[*ControlPointShape]*NoteViewShape

	OnAfterNoteViewShapeCreateCallback GongOnAfterCreateInterface[NoteViewShape]
	OnAfterNoteViewShapeUpdateCallback GongOnAfterUpdateInterface[NoteViewShape]
	OnAfterNoteViewShapeDeleteCallback GongOnAfterDeleteInterface[NoteViewShape]

	Requirements                map[*Requirement]struct{}
	Requirements_instance       map[*Requirement]*Requirement
	Requirements_mapString      map[string]*Requirement
	RequirementOrder            uint
	Requirement_stagedOrder     map[*Requirement]uint
	Requirement_orderStaged     map[uint]*Requirement
	Requirements_reference      map[*Requirement]*Requirement
	Requirements_referenceOrder map[*Requirement]uint

	// insertion point for slice of pointers maps
	Requirement_SupportLevels_reverseMap map[*SupportLevel]*Requirement

	Requirement_Concerns_reverseMap map[*Concern]*Requirement

	Requirement_Views_reverseMap map[*View]*Requirement

	Requirement_Concepts_reverseMap map[*Concept]*Requirement

	OnAfterRequirementCreateCallback GongOnAfterCreateInterface[Requirement]
	OnAfterRequirementUpdateCallback GongOnAfterUpdateInterface[Requirement]
	OnAfterRequirementDeleteCallback GongOnAfterDeleteInterface[Requirement]

	RequirementConceptShapes                map[*RequirementConceptShape]struct{}
	RequirementConceptShapes_instance       map[*RequirementConceptShape]*RequirementConceptShape
	RequirementConceptShapes_mapString      map[string]*RequirementConceptShape
	RequirementConceptShapeOrder            uint
	RequirementConceptShape_stagedOrder     map[*RequirementConceptShape]uint
	RequirementConceptShape_orderStaged     map[uint]*RequirementConceptShape
	RequirementConceptShapes_reference      map[*RequirementConceptShape]*RequirementConceptShape
	RequirementConceptShapes_referenceOrder map[*RequirementConceptShape]uint

	// insertion point for slice of pointers maps
	RequirementConceptShape_ControlPointShapes_reverseMap map[*ControlPointShape]*RequirementConceptShape

	OnAfterRequirementConceptShapeCreateCallback GongOnAfterCreateInterface[RequirementConceptShape]
	OnAfterRequirementConceptShapeUpdateCallback GongOnAfterUpdateInterface[RequirementConceptShape]
	OnAfterRequirementConceptShapeDeleteCallback GongOnAfterDeleteInterface[RequirementConceptShape]

	RequirementConcernShapes                map[*RequirementConcernShape]struct{}
	RequirementConcernShapes_instance       map[*RequirementConcernShape]*RequirementConcernShape
	RequirementConcernShapes_mapString      map[string]*RequirementConcernShape
	RequirementConcernShapeOrder            uint
	RequirementConcernShape_stagedOrder     map[*RequirementConcernShape]uint
	RequirementConcernShape_orderStaged     map[uint]*RequirementConcernShape
	RequirementConcernShapes_reference      map[*RequirementConcernShape]*RequirementConcernShape
	RequirementConcernShapes_referenceOrder map[*RequirementConcernShape]uint

	// insertion point for slice of pointers maps
	RequirementConcernShape_ControlPointShapes_reverseMap map[*ControlPointShape]*RequirementConcernShape

	OnAfterRequirementConcernShapeCreateCallback GongOnAfterCreateInterface[RequirementConcernShape]
	OnAfterRequirementConcernShapeUpdateCallback GongOnAfterUpdateInterface[RequirementConcernShape]
	OnAfterRequirementConcernShapeDeleteCallback GongOnAfterDeleteInterface[RequirementConcernShape]

	RequirementShapes                map[*RequirementShape]struct{}
	RequirementShapes_instance       map[*RequirementShape]*RequirementShape
	RequirementShapes_mapString      map[string]*RequirementShape
	RequirementShapeOrder            uint
	RequirementShape_stagedOrder     map[*RequirementShape]uint
	RequirementShape_orderStaged     map[uint]*RequirementShape
	RequirementShapes_reference      map[*RequirementShape]*RequirementShape
	RequirementShapes_referenceOrder map[*RequirementShape]uint

	// insertion point for slice of pointers maps
	OnAfterRequirementShapeCreateCallback GongOnAfterCreateInterface[RequirementShape]
	OnAfterRequirementShapeUpdateCallback GongOnAfterUpdateInterface[RequirementShape]
	OnAfterRequirementShapeDeleteCallback GongOnAfterDeleteInterface[RequirementShape]

	RequirementViewShapes                map[*RequirementViewShape]struct{}
	RequirementViewShapes_instance       map[*RequirementViewShape]*RequirementViewShape
	RequirementViewShapes_mapString      map[string]*RequirementViewShape
	RequirementViewShapeOrder            uint
	RequirementViewShape_stagedOrder     map[*RequirementViewShape]uint
	RequirementViewShape_orderStaged     map[uint]*RequirementViewShape
	RequirementViewShapes_reference      map[*RequirementViewShape]*RequirementViewShape
	RequirementViewShapes_referenceOrder map[*RequirementViewShape]uint

	// insertion point for slice of pointers maps
	RequirementViewShape_ControlPointShapes_reverseMap map[*ControlPointShape]*RequirementViewShape

	OnAfterRequirementViewShapeCreateCallback GongOnAfterCreateInterface[RequirementViewShape]
	OnAfterRequirementViewShapeUpdateCallback GongOnAfterUpdateInterface[RequirementViewShape]
	OnAfterRequirementViewShapeDeleteCallback GongOnAfterDeleteInterface[RequirementViewShape]

	Stakeholders                map[*Stakeholder]struct{}
	Stakeholders_instance       map[*Stakeholder]*Stakeholder
	Stakeholders_mapString      map[string]*Stakeholder
	StakeholderOrder            uint
	Stakeholder_stagedOrder     map[*Stakeholder]uint
	Stakeholder_orderStaged     map[uint]*Stakeholder
	Stakeholders_reference      map[*Stakeholder]*Stakeholder
	Stakeholders_referenceOrder map[*Stakeholder]uint

	// insertion point for slice of pointers maps
	Stakeholder_Concerns_reverseMap map[*Concern]*Stakeholder

	Stakeholder_SubStakeholders_reverseMap map[*Stakeholder]*Stakeholder

	OnAfterStakeholderCreateCallback GongOnAfterCreateInterface[Stakeholder]
	OnAfterStakeholderUpdateCallback GongOnAfterUpdateInterface[Stakeholder]
	OnAfterStakeholderDeleteCallback GongOnAfterDeleteInterface[Stakeholder]

	StakeholderCompositionShapes                map[*StakeholderCompositionShape]struct{}
	StakeholderCompositionShapes_instance       map[*StakeholderCompositionShape]*StakeholderCompositionShape
	StakeholderCompositionShapes_mapString      map[string]*StakeholderCompositionShape
	StakeholderCompositionShapeOrder            uint
	StakeholderCompositionShape_stagedOrder     map[*StakeholderCompositionShape]uint
	StakeholderCompositionShape_orderStaged     map[uint]*StakeholderCompositionShape
	StakeholderCompositionShapes_reference      map[*StakeholderCompositionShape]*StakeholderCompositionShape
	StakeholderCompositionShapes_referenceOrder map[*StakeholderCompositionShape]uint

	// insertion point for slice of pointers maps
	StakeholderCompositionShape_ControlPointShapes_reverseMap map[*ControlPointShape]*StakeholderCompositionShape

	OnAfterStakeholderCompositionShapeCreateCallback GongOnAfterCreateInterface[StakeholderCompositionShape]
	OnAfterStakeholderCompositionShapeUpdateCallback GongOnAfterUpdateInterface[StakeholderCompositionShape]
	OnAfterStakeholderCompositionShapeDeleteCallback GongOnAfterDeleteInterface[StakeholderCompositionShape]

	StakeholderConcernShapes                map[*StakeholderConcernShape]struct{}
	StakeholderConcernShapes_instance       map[*StakeholderConcernShape]*StakeholderConcernShape
	StakeholderConcernShapes_mapString      map[string]*StakeholderConcernShape
	StakeholderConcernShapeOrder            uint
	StakeholderConcernShape_stagedOrder     map[*StakeholderConcernShape]uint
	StakeholderConcernShape_orderStaged     map[uint]*StakeholderConcernShape
	StakeholderConcernShapes_reference      map[*StakeholderConcernShape]*StakeholderConcernShape
	StakeholderConcernShapes_referenceOrder map[*StakeholderConcernShape]uint

	// insertion point for slice of pointers maps
	StakeholderConcernShape_ControlPointShapes_reverseMap map[*ControlPointShape]*StakeholderConcernShape

	OnAfterStakeholderConcernShapeCreateCallback GongOnAfterCreateInterface[StakeholderConcernShape]
	OnAfterStakeholderConcernShapeUpdateCallback GongOnAfterUpdateInterface[StakeholderConcernShape]
	OnAfterStakeholderConcernShapeDeleteCallback GongOnAfterDeleteInterface[StakeholderConcernShape]

	StakeholderShapes                map[*StakeholderShape]struct{}
	StakeholderShapes_instance       map[*StakeholderShape]*StakeholderShape
	StakeholderShapes_mapString      map[string]*StakeholderShape
	StakeholderShapeOrder            uint
	StakeholderShape_stagedOrder     map[*StakeholderShape]uint
	StakeholderShape_orderStaged     map[uint]*StakeholderShape
	StakeholderShapes_reference      map[*StakeholderShape]*StakeholderShape
	StakeholderShapes_referenceOrder map[*StakeholderShape]uint

	// insertion point for slice of pointers maps
	OnAfterStakeholderShapeCreateCallback GongOnAfterCreateInterface[StakeholderShape]
	OnAfterStakeholderShapeUpdateCallback GongOnAfterUpdateInterface[StakeholderShape]
	OnAfterStakeholderShapeDeleteCallback GongOnAfterDeleteInterface[StakeholderShape]

	SupportLevels                map[*SupportLevel]struct{}
	SupportLevels_instance       map[*SupportLevel]*SupportLevel
	SupportLevels_mapString      map[string]*SupportLevel
	SupportLevelOrder            uint
	SupportLevel_stagedOrder     map[*SupportLevel]uint
	SupportLevel_orderStaged     map[uint]*SupportLevel
	SupportLevels_reference      map[*SupportLevel]*SupportLevel
	SupportLevels_referenceOrder map[*SupportLevel]uint

	// insertion point for slice of pointers maps
	OnAfterSupportLevelCreateCallback GongOnAfterCreateInterface[SupportLevel]
	OnAfterSupportLevelUpdateCallback GongOnAfterUpdateInterface[SupportLevel]
	OnAfterSupportLevelDeleteCallback GongOnAfterDeleteInterface[SupportLevel]

	Tools                map[*Tool]struct{}
	Tools_instance       map[*Tool]*Tool
	Tools_mapString      map[string]*Tool
	ToolOrder            uint
	Tool_stagedOrder     map[*Tool]uint
	Tool_orderStaged     map[uint]*Tool
	Tools_reference      map[*Tool]*Tool
	Tools_referenceOrder map[*Tool]uint

	// insertion point for slice of pointers maps
	OnAfterToolCreateCallback GongOnAfterCreateInterface[Tool]
	OnAfterToolUpdateCallback GongOnAfterUpdateInterface[Tool]
	OnAfterToolDeleteCallback GongOnAfterDeleteInterface[Tool]

	Views                map[*View]struct{}
	Views_instance       map[*View]*View
	Views_mapString      map[string]*View
	ViewOrder            uint
	View_stagedOrder     map[*View]uint
	View_orderStaged     map[uint]*View
	Views_reference      map[*View]*View
	Views_referenceOrder map[*View]uint

	// insertion point for slice of pointers maps
	View_Concepts_reverseMap map[*Concept]*View

	OnAfterViewCreateCallback GongOnAfterCreateInterface[View]
	OnAfterViewUpdateCallback GongOnAfterUpdateInterface[View]
	OnAfterViewDeleteCallback GongOnAfterDeleteInterface[View]

	ViewConceptShapes                map[*ViewConceptShape]struct{}
	ViewConceptShapes_instance       map[*ViewConceptShape]*ViewConceptShape
	ViewConceptShapes_mapString      map[string]*ViewConceptShape
	ViewConceptShapeOrder            uint
	ViewConceptShape_stagedOrder     map[*ViewConceptShape]uint
	ViewConceptShape_orderStaged     map[uint]*ViewConceptShape
	ViewConceptShapes_reference      map[*ViewConceptShape]*ViewConceptShape
	ViewConceptShapes_referenceOrder map[*ViewConceptShape]uint

	// insertion point for slice of pointers maps
	ViewConceptShape_ControlPointShapes_reverseMap map[*ControlPointShape]*ViewConceptShape

	OnAfterViewConceptShapeCreateCallback GongOnAfterCreateInterface[ViewConceptShape]
	OnAfterViewConceptShapeUpdateCallback GongOnAfterUpdateInterface[ViewConceptShape]
	OnAfterViewConceptShapeDeleteCallback GongOnAfterDeleteInterface[ViewConceptShape]

	ViewShapes                map[*ViewShape]struct{}
	ViewShapes_instance       map[*ViewShape]*ViewShape
	ViewShapes_mapString      map[string]*ViewShape
	ViewShapeOrder            uint
	ViewShape_stagedOrder     map[*ViewShape]uint
	ViewShape_orderStaged     map[uint]*ViewShape
	ViewShapes_reference      map[*ViewShape]*ViewShape
	ViewShapes_referenceOrder map[*ViewShape]uint

	// insertion point for slice of pointers maps
	OnAfterViewShapeCreateCallback GongOnAfterCreateInterface[ViewShape]
	OnAfterViewShapeUpdateCallback GongOnAfterUpdateInterface[ViewShape]
	OnAfterViewShapeDeleteCallback GongOnAfterDeleteInterface[ViewShape]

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
	__gong__clearReferences(&stage.AnalysisNeeds_reference, &stage.AnalysisNeeds_instance, &stage.AnalysisNeeds_referenceOrder)

	__gong__clearReferences(&stage.Concepts_reference, &stage.Concepts_instance, &stage.Concepts_referenceOrder)

	__gong__clearReferences(&stage.ConceptShapes_reference, &stage.ConceptShapes_instance, &stage.ConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.Concerns_reference, &stage.Concerns_instance, &stage.Concerns_referenceOrder)

	__gong__clearReferences(&stage.ConcernCompositionShapes_reference, &stage.ConcernCompositionShapes_instance, &stage.ConcernCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernInputShapes_reference, &stage.ConcernInputShapes_instance, &stage.ConcernInputShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernOutputShapes_reference, &stage.ConcernOutputShapes_instance, &stage.ConcernOutputShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernShapes_reference, &stage.ConcernShapes_instance, &stage.ConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Deliverables_reference, &stage.Deliverables_instance, &stage.Deliverables_referenceOrder)

	__gong__clearReferences(&stage.DeliverableCompositionShapes_reference, &stage.DeliverableCompositionShapes_instance, &stage.DeliverableCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableConceptShapes_reference, &stage.DeliverableConceptShapes_instance, &stage.DeliverableConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableShapes_reference, &stage.DeliverableShapes_instance, &stage.DeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableViewShapes_reference, &stage.DeliverableViewShapes_instance, &stage.DeliverableViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Diagrams_reference, &stage.Diagrams_instance, &stage.Diagrams_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.LibraryShapes_reference, &stage.LibraryShapes_instance, &stage.LibraryShapes_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteConceptShapes_reference, &stage.NoteConceptShapes_instance, &stage.NoteConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteDeliverableShapes_reference, &stage.NoteDeliverableShapes_instance, &stage.NoteDeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteStakeholderShapes_reference, &stage.NoteStakeholderShapes_instance, &stage.NoteStakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteTaskShapes_reference, &stage.NoteTaskShapes_instance, &stage.NoteTaskShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteViewShapes_reference, &stage.NoteViewShapes_instance, &stage.NoteViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Requirements_reference, &stage.Requirements_instance, &stage.Requirements_referenceOrder)

	__gong__clearReferences(&stage.RequirementConceptShapes_reference, &stage.RequirementConceptShapes_instance, &stage.RequirementConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementConcernShapes_reference, &stage.RequirementConcernShapes_instance, &stage.RequirementConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementShapes_reference, &stage.RequirementShapes_instance, &stage.RequirementShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementViewShapes_reference, &stage.RequirementViewShapes_instance, &stage.RequirementViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Stakeholders_reference, &stage.Stakeholders_instance, &stage.Stakeholders_referenceOrder)

	__gong__clearReferences(&stage.StakeholderCompositionShapes_reference, &stage.StakeholderCompositionShapes_instance, &stage.StakeholderCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.StakeholderConcernShapes_reference, &stage.StakeholderConcernShapes_instance, &stage.StakeholderConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.StakeholderShapes_reference, &stage.StakeholderShapes_instance, &stage.StakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.SupportLevels_reference, &stage.SupportLevels_instance, &stage.SupportLevels_referenceOrder)

	__gong__clearReferences(&stage.Tools_reference, &stage.Tools_instance, &stage.Tools_referenceOrder)

	__gong__clearReferences(&stage.Views_reference, &stage.Views_instance, &stage.Views_referenceOrder)

	__gong__clearReferences(&stage.ViewConceptShapes_reference, &stage.ViewConceptShapes_instance, &stage.ViewConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.ViewShapes_reference, &stage.ViewShapes_instance, &stage.ViewShapes_referenceOrder)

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
	__gong__clearReferences(&stage.AnalysisNeeds_reference, &stage.AnalysisNeeds_instance, &stage.AnalysisNeeds_referenceOrder)

	__gong__clearReferences(&stage.Concepts_reference, &stage.Concepts_instance, &stage.Concepts_referenceOrder)

	__gong__clearReferences(&stage.ConceptShapes_reference, &stage.ConceptShapes_instance, &stage.ConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.Concerns_reference, &stage.Concerns_instance, &stage.Concerns_referenceOrder)

	__gong__clearReferences(&stage.ConcernCompositionShapes_reference, &stage.ConcernCompositionShapes_instance, &stage.ConcernCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernInputShapes_reference, &stage.ConcernInputShapes_instance, &stage.ConcernInputShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernOutputShapes_reference, &stage.ConcernOutputShapes_instance, &stage.ConcernOutputShapes_referenceOrder)

	__gong__clearReferences(&stage.ConcernShapes_reference, &stage.ConcernShapes_instance, &stage.ConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Deliverables_reference, &stage.Deliverables_instance, &stage.Deliverables_referenceOrder)

	__gong__clearReferences(&stage.DeliverableCompositionShapes_reference, &stage.DeliverableCompositionShapes_instance, &stage.DeliverableCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableConceptShapes_reference, &stage.DeliverableConceptShapes_instance, &stage.DeliverableConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableShapes_reference, &stage.DeliverableShapes_instance, &stage.DeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.DeliverableViewShapes_reference, &stage.DeliverableViewShapes_instance, &stage.DeliverableViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Diagrams_reference, &stage.Diagrams_instance, &stage.Diagrams_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.LibraryShapes_reference, &stage.LibraryShapes_instance, &stage.LibraryShapes_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteConceptShapes_reference, &stage.NoteConceptShapes_instance, &stage.NoteConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteDeliverableShapes_reference, &stage.NoteDeliverableShapes_instance, &stage.NoteDeliverableShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteStakeholderShapes_reference, &stage.NoteStakeholderShapes_instance, &stage.NoteStakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteTaskShapes_reference, &stage.NoteTaskShapes_instance, &stage.NoteTaskShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteViewShapes_reference, &stage.NoteViewShapes_instance, &stage.NoteViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Requirements_reference, &stage.Requirements_instance, &stage.Requirements_referenceOrder)

	__gong__clearReferences(&stage.RequirementConceptShapes_reference, &stage.RequirementConceptShapes_instance, &stage.RequirementConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementConcernShapes_reference, &stage.RequirementConcernShapes_instance, &stage.RequirementConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementShapes_reference, &stage.RequirementShapes_instance, &stage.RequirementShapes_referenceOrder)

	__gong__clearReferences(&stage.RequirementViewShapes_reference, &stage.RequirementViewShapes_instance, &stage.RequirementViewShapes_referenceOrder)

	__gong__clearReferences(&stage.Stakeholders_reference, &stage.Stakeholders_instance, &stage.Stakeholders_referenceOrder)

	__gong__clearReferences(&stage.StakeholderCompositionShapes_reference, &stage.StakeholderCompositionShapes_instance, &stage.StakeholderCompositionShapes_referenceOrder)

	__gong__clearReferences(&stage.StakeholderConcernShapes_reference, &stage.StakeholderConcernShapes_instance, &stage.StakeholderConcernShapes_referenceOrder)

	__gong__clearReferences(&stage.StakeholderShapes_reference, &stage.StakeholderShapes_instance, &stage.StakeholderShapes_referenceOrder)

	__gong__clearReferences(&stage.SupportLevels_reference, &stage.SupportLevels_instance, &stage.SupportLevels_referenceOrder)

	__gong__clearReferences(&stage.Tools_reference, &stage.Tools_instance, &stage.Tools_referenceOrder)

	__gong__clearReferences(&stage.Views_reference, &stage.Views_instance, &stage.Views_referenceOrder)

	__gong__clearReferences(&stage.ViewConceptShapes_reference, &stage.ViewConceptShapes_instance, &stage.ViewConceptShapes_referenceOrder)

	__gong__clearReferences(&stage.ViewShapes_reference, &stage.ViewShapes_instance, &stage.ViewShapes_referenceOrder)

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
	__gong__compactStructOrders(stage, stage.AnalysisNeeds, stage.AnalysisNeed_stagedOrder, stage.AnalysisNeed_orderStaged, &stage.AnalysisNeedOrder, "capture", "AnalysisNeed", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Concepts, stage.Concept_stagedOrder, stage.Concept_orderStaged, &stage.ConceptOrder, "capture", "Concept", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConceptShapes, stage.ConceptShape_stagedOrder, stage.ConceptShape_orderStaged, &stage.ConceptShapeOrder, "capture", "ConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Concerns, stage.Concern_stagedOrder, stage.Concern_orderStaged, &stage.ConcernOrder, "capture", "Concern", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConcernCompositionShapes, stage.ConcernCompositionShape_stagedOrder, stage.ConcernCompositionShape_orderStaged, &stage.ConcernCompositionShapeOrder, "capture", "ConcernCompositionShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConcernInputShapes, stage.ConcernInputShape_stagedOrder, stage.ConcernInputShape_orderStaged, &stage.ConcernInputShapeOrder, "capture", "ConcernInputShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConcernOutputShapes, stage.ConcernOutputShape_stagedOrder, stage.ConcernOutputShape_orderStaged, &stage.ConcernOutputShapeOrder, "capture", "ConcernOutputShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ConcernShapes, stage.ConcernShape_stagedOrder, stage.ConcernShape_orderStaged, &stage.ConcernShapeOrder, "capture", "ConcernShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, "capture", "ControlPointShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Deliverables, stage.Deliverable_stagedOrder, stage.Deliverable_orderStaged, &stage.DeliverableOrder, "capture", "Deliverable", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DeliverableCompositionShapes, stage.DeliverableCompositionShape_stagedOrder, stage.DeliverableCompositionShape_orderStaged, &stage.DeliverableCompositionShapeOrder, "capture", "DeliverableCompositionShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DeliverableConceptShapes, stage.DeliverableConceptShape_stagedOrder, stage.DeliverableConceptShape_orderStaged, &stage.DeliverableConceptShapeOrder, "capture", "DeliverableConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DeliverableShapes, stage.DeliverableShape_stagedOrder, stage.DeliverableShape_orderStaged, &stage.DeliverableShapeOrder, "capture", "DeliverableShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DeliverableViewShapes, stage.DeliverableViewShape_stagedOrder, stage.DeliverableViewShape_orderStaged, &stage.DeliverableViewShapeOrder, "capture", "DeliverableViewShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, "capture", "Diagram", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "capture", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.LibraryShapes, stage.LibraryShape_stagedOrder, stage.LibraryShape_orderStaged, &stage.LibraryShapeOrder, "capture", "LibraryShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, "capture", "Note", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteConceptShapes, stage.NoteConceptShape_stagedOrder, stage.NoteConceptShape_orderStaged, &stage.NoteConceptShapeOrder, "capture", "NoteConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteDeliverableShapes, stage.NoteDeliverableShape_stagedOrder, stage.NoteDeliverableShape_orderStaged, &stage.NoteDeliverableShapeOrder, "capture", "NoteDeliverableShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, "capture", "NoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteStakeholderShapes, stage.NoteStakeholderShape_stagedOrder, stage.NoteStakeholderShape_orderStaged, &stage.NoteStakeholderShapeOrder, "capture", "NoteStakeholderShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteTaskShapes, stage.NoteTaskShape_stagedOrder, stage.NoteTaskShape_orderStaged, &stage.NoteTaskShapeOrder, "capture", "NoteTaskShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteViewShapes, stage.NoteViewShape_stagedOrder, stage.NoteViewShape_orderStaged, &stage.NoteViewShapeOrder, "capture", "NoteViewShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Requirements, stage.Requirement_stagedOrder, stage.Requirement_orderStaged, &stage.RequirementOrder, "capture", "Requirement", keepExportIdents)

	__gong__compactStructOrders(stage, stage.RequirementConceptShapes, stage.RequirementConceptShape_stagedOrder, stage.RequirementConceptShape_orderStaged, &stage.RequirementConceptShapeOrder, "capture", "RequirementConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.RequirementConcernShapes, stage.RequirementConcernShape_stagedOrder, stage.RequirementConcernShape_orderStaged, &stage.RequirementConcernShapeOrder, "capture", "RequirementConcernShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.RequirementShapes, stage.RequirementShape_stagedOrder, stage.RequirementShape_orderStaged, &stage.RequirementShapeOrder, "capture", "RequirementShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.RequirementViewShapes, stage.RequirementViewShape_stagedOrder, stage.RequirementViewShape_orderStaged, &stage.RequirementViewShapeOrder, "capture", "RequirementViewShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Stakeholders, stage.Stakeholder_stagedOrder, stage.Stakeholder_orderStaged, &stage.StakeholderOrder, "capture", "Stakeholder", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StakeholderCompositionShapes, stage.StakeholderCompositionShape_stagedOrder, stage.StakeholderCompositionShape_orderStaged, &stage.StakeholderCompositionShapeOrder, "capture", "StakeholderCompositionShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StakeholderConcernShapes, stage.StakeholderConcernShape_stagedOrder, stage.StakeholderConcernShape_orderStaged, &stage.StakeholderConcernShapeOrder, "capture", "StakeholderConcernShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.StakeholderShapes, stage.StakeholderShape_stagedOrder, stage.StakeholderShape_orderStaged, &stage.StakeholderShapeOrder, "capture", "StakeholderShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SupportLevels, stage.SupportLevel_stagedOrder, stage.SupportLevel_orderStaged, &stage.SupportLevelOrder, "capture", "SupportLevel", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Tools, stage.Tool_stagedOrder, stage.Tool_orderStaged, &stage.ToolOrder, "capture", "Tool", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Views, stage.View_stagedOrder, stage.View_orderStaged, &stage.ViewOrder, "capture", "View", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ViewConceptShapes, stage.ViewConceptShape_stagedOrder, stage.ViewConceptShape_orderStaged, &stage.ViewConceptShapeOrder, "capture", "ViewConceptShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ViewShapes, stage.ViewShape_stagedOrder, stage.ViewShape_orderStaged, &stage.ViewShapeOrder, "capture", "ViewShape", keepExportIdents)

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
	stage.AnalysisNeedOrder = __gong__recomputeOrder(stage, stage.AnalysisNeed_stagedOrder)

	stage.ConceptOrder = __gong__recomputeOrder(stage, stage.Concept_stagedOrder)

	stage.ConceptShapeOrder = __gong__recomputeOrder(stage, stage.ConceptShape_stagedOrder)

	stage.ConcernOrder = __gong__recomputeOrder(stage, stage.Concern_stagedOrder)

	stage.ConcernCompositionShapeOrder = __gong__recomputeOrder(stage, stage.ConcernCompositionShape_stagedOrder)

	stage.ConcernInputShapeOrder = __gong__recomputeOrder(stage, stage.ConcernInputShape_stagedOrder)

	stage.ConcernOutputShapeOrder = __gong__recomputeOrder(stage, stage.ConcernOutputShape_stagedOrder)

	stage.ConcernShapeOrder = __gong__recomputeOrder(stage, stage.ConcernShape_stagedOrder)

	stage.ControlPointShapeOrder = __gong__recomputeOrder(stage, stage.ControlPointShape_stagedOrder)

	stage.DeliverableOrder = __gong__recomputeOrder(stage, stage.Deliverable_stagedOrder)

	stage.DeliverableCompositionShapeOrder = __gong__recomputeOrder(stage, stage.DeliverableCompositionShape_stagedOrder)

	stage.DeliverableConceptShapeOrder = __gong__recomputeOrder(stage, stage.DeliverableConceptShape_stagedOrder)

	stage.DeliverableShapeOrder = __gong__recomputeOrder(stage, stage.DeliverableShape_stagedOrder)

	stage.DeliverableViewShapeOrder = __gong__recomputeOrder(stage, stage.DeliverableViewShape_stagedOrder)

	stage.DiagramOrder = __gong__recomputeOrder(stage, stage.Diagram_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.LibraryShapeOrder = __gong__recomputeOrder(stage, stage.LibraryShape_stagedOrder)

	stage.NoteOrder = __gong__recomputeOrder(stage, stage.Note_stagedOrder)

	stage.NoteConceptShapeOrder = __gong__recomputeOrder(stage, stage.NoteConceptShape_stagedOrder)

	stage.NoteDeliverableShapeOrder = __gong__recomputeOrder(stage, stage.NoteDeliverableShape_stagedOrder)

	stage.NoteShapeOrder = __gong__recomputeOrder(stage, stage.NoteShape_stagedOrder)

	stage.NoteStakeholderShapeOrder = __gong__recomputeOrder(stage, stage.NoteStakeholderShape_stagedOrder)

	stage.NoteTaskShapeOrder = __gong__recomputeOrder(stage, stage.NoteTaskShape_stagedOrder)

	stage.NoteViewShapeOrder = __gong__recomputeOrder(stage, stage.NoteViewShape_stagedOrder)

	stage.RequirementOrder = __gong__recomputeOrder(stage, stage.Requirement_stagedOrder)

	stage.RequirementConceptShapeOrder = __gong__recomputeOrder(stage, stage.RequirementConceptShape_stagedOrder)

	stage.RequirementConcernShapeOrder = __gong__recomputeOrder(stage, stage.RequirementConcernShape_stagedOrder)

	stage.RequirementShapeOrder = __gong__recomputeOrder(stage, stage.RequirementShape_stagedOrder)

	stage.RequirementViewShapeOrder = __gong__recomputeOrder(stage, stage.RequirementViewShape_stagedOrder)

	stage.StakeholderOrder = __gong__recomputeOrder(stage, stage.Stakeholder_stagedOrder)

	stage.StakeholderCompositionShapeOrder = __gong__recomputeOrder(stage, stage.StakeholderCompositionShape_stagedOrder)

	stage.StakeholderConcernShapeOrder = __gong__recomputeOrder(stage, stage.StakeholderConcernShape_stagedOrder)

	stage.StakeholderShapeOrder = __gong__recomputeOrder(stage, stage.StakeholderShape_stagedOrder)

	stage.SupportLevelOrder = __gong__recomputeOrder(stage, stage.SupportLevel_stagedOrder)

	stage.ToolOrder = __gong__recomputeOrder(stage, stage.Tool_stagedOrder)

	stage.ViewOrder = __gong__recomputeOrder(stage, stage.View_stagedOrder)

	stage.ViewConceptShapeOrder = __gong__recomputeOrder(stage, stage.ViewConceptShape_stagedOrder)

	stage.ViewShapeOrder = __gong__recomputeOrder(stage, stage.ViewShape_stagedOrder)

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
func (*AnalysisNeed) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AnalysisNeeds, stage.AnalysisNeed_stagedOrder)
}

func (*AnalysisNeed) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AnalysisNeed_orderStaged[order]
}

func (*AnalysisNeed) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AnalysisNeeds_mapString
}

func (*AnalysisNeed) GongGetInstancesSet(stage *Stage) any {
	return &stage.AnalysisNeeds
}

func (*AnalysisNeed) GongNewInstance() any {
	return new(AnalysisNeed)
}

func (*Concept) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Concepts, stage.Concept_stagedOrder)
}

func (*Concept) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Concept_orderStaged[order]
}

func (*Concept) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Concepts_mapString
}

func (*Concept) GongGetInstancesSet(stage *Stage) any {
	return &stage.Concepts
}

func (*Concept) GongNewInstance() any {
	return new(Concept)
}

func (*ConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConceptShapes, stage.ConceptShape_stagedOrder)
}

func (*ConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConceptShape_orderStaged[order]
}

func (*ConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConceptShapes_mapString
}

func (*ConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConceptShapes
}

func (*ConceptShape) GongNewInstance() any {
	return new(ConceptShape)
}

func (*Concern) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Concerns, stage.Concern_stagedOrder)
}

func (*Concern) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Concern_orderStaged[order]
}

func (*Concern) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Concerns_mapString
}

func (*Concern) GongGetInstancesSet(stage *Stage) any {
	return &stage.Concerns
}

func (*Concern) GongNewInstance() any {
	return new(Concern)
}

func (*ConcernCompositionShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConcernCompositionShapes, stage.ConcernCompositionShape_stagedOrder)
}

func (*ConcernCompositionShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConcernCompositionShape_orderStaged[order]
}

func (*ConcernCompositionShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConcernCompositionShapes_mapString
}

func (*ConcernCompositionShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConcernCompositionShapes
}

func (*ConcernCompositionShape) GongNewInstance() any {
	return new(ConcernCompositionShape)
}

func (*ConcernInputShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConcernInputShapes, stage.ConcernInputShape_stagedOrder)
}

func (*ConcernInputShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConcernInputShape_orderStaged[order]
}

func (*ConcernInputShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConcernInputShapes_mapString
}

func (*ConcernInputShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConcernInputShapes
}

func (*ConcernInputShape) GongNewInstance() any {
	return new(ConcernInputShape)
}

func (*ConcernOutputShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConcernOutputShapes, stage.ConcernOutputShape_stagedOrder)
}

func (*ConcernOutputShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConcernOutputShape_orderStaged[order]
}

func (*ConcernOutputShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConcernOutputShapes_mapString
}

func (*ConcernOutputShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConcernOutputShapes
}

func (*ConcernOutputShape) GongNewInstance() any {
	return new(ConcernOutputShape)
}

func (*ConcernShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ConcernShapes, stage.ConcernShape_stagedOrder)
}

func (*ConcernShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ConcernShape_orderStaged[order]
}

func (*ConcernShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ConcernShapes_mapString
}

func (*ConcernShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ConcernShapes
}

func (*ConcernShape) GongNewInstance() any {
	return new(ConcernShape)
}

func (*ControlPointShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder)
}

func (*ControlPointShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ControlPointShape_orderStaged[order]
}

func (*ControlPointShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ControlPointShapes_mapString
}

func (*ControlPointShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ControlPointShapes
}

func (*ControlPointShape) GongNewInstance() any {
	return new(ControlPointShape)
}

func (*Deliverable) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Deliverables, stage.Deliverable_stagedOrder)
}

func (*Deliverable) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Deliverable_orderStaged[order]
}

func (*Deliverable) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Deliverables_mapString
}

func (*Deliverable) GongGetInstancesSet(stage *Stage) any {
	return &stage.Deliverables
}

func (*Deliverable) GongNewInstance() any {
	return new(Deliverable)
}

func (*DeliverableCompositionShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DeliverableCompositionShapes, stage.DeliverableCompositionShape_stagedOrder)
}

func (*DeliverableCompositionShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DeliverableCompositionShape_orderStaged[order]
}

func (*DeliverableCompositionShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DeliverableCompositionShapes_mapString
}

func (*DeliverableCompositionShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DeliverableCompositionShapes
}

func (*DeliverableCompositionShape) GongNewInstance() any {
	return new(DeliverableCompositionShape)
}

func (*DeliverableConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DeliverableConceptShapes, stage.DeliverableConceptShape_stagedOrder)
}

func (*DeliverableConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DeliverableConceptShape_orderStaged[order]
}

func (*DeliverableConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DeliverableConceptShapes_mapString
}

func (*DeliverableConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DeliverableConceptShapes
}

func (*DeliverableConceptShape) GongNewInstance() any {
	return new(DeliverableConceptShape)
}

func (*DeliverableShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DeliverableShapes, stage.DeliverableShape_stagedOrder)
}

func (*DeliverableShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DeliverableShape_orderStaged[order]
}

func (*DeliverableShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DeliverableShapes_mapString
}

func (*DeliverableShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DeliverableShapes
}

func (*DeliverableShape) GongNewInstance() any {
	return new(DeliverableShape)
}

func (*DeliverableViewShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DeliverableViewShapes, stage.DeliverableViewShape_stagedOrder)
}

func (*DeliverableViewShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DeliverableViewShape_orderStaged[order]
}

func (*DeliverableViewShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DeliverableViewShapes_mapString
}

func (*DeliverableViewShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DeliverableViewShapes
}

func (*DeliverableViewShape) GongNewInstance() any {
	return new(DeliverableViewShape)
}

func (*Diagram) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Diagrams, stage.Diagram_stagedOrder)
}

func (*Diagram) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Diagram_orderStaged[order]
}

func (*Diagram) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Diagrams_mapString
}

func (*Diagram) GongGetInstancesSet(stage *Stage) any {
	return &stage.Diagrams
}

func (*Diagram) GongNewInstance() any {
	return new(Diagram)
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

func (*LibraryShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.LibraryShapes, stage.LibraryShape_stagedOrder)
}

func (*LibraryShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.LibraryShape_orderStaged[order]
}

func (*LibraryShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.LibraryShapes_mapString
}

func (*LibraryShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.LibraryShapes
}

func (*LibraryShape) GongNewInstance() any {
	return new(LibraryShape)
}

func (*Note) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Notes, stage.Note_stagedOrder)
}

func (*Note) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Note_orderStaged[order]
}

func (*Note) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Notes_mapString
}

func (*Note) GongGetInstancesSet(stage *Stage) any {
	return &stage.Notes
}

func (*Note) GongNewInstance() any {
	return new(Note)
}

func (*NoteConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteConceptShapes, stage.NoteConceptShape_stagedOrder)
}

func (*NoteConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteConceptShape_orderStaged[order]
}

func (*NoteConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteConceptShapes_mapString
}

func (*NoteConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteConceptShapes
}

func (*NoteConceptShape) GongNewInstance() any {
	return new(NoteConceptShape)
}

func (*NoteDeliverableShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteDeliverableShapes, stage.NoteDeliverableShape_stagedOrder)
}

func (*NoteDeliverableShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteDeliverableShape_orderStaged[order]
}

func (*NoteDeliverableShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteDeliverableShapes_mapString
}

func (*NoteDeliverableShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteDeliverableShapes
}

func (*NoteDeliverableShape) GongNewInstance() any {
	return new(NoteDeliverableShape)
}

func (*NoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteShapes, stage.NoteShape_stagedOrder)
}

func (*NoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteShape_orderStaged[order]
}

func (*NoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteShapes_mapString
}

func (*NoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteShapes
}

func (*NoteShape) GongNewInstance() any {
	return new(NoteShape)
}

func (*NoteStakeholderShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteStakeholderShapes, stage.NoteStakeholderShape_stagedOrder)
}

func (*NoteStakeholderShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteStakeholderShape_orderStaged[order]
}

func (*NoteStakeholderShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteStakeholderShapes_mapString
}

func (*NoteStakeholderShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteStakeholderShapes
}

func (*NoteStakeholderShape) GongNewInstance() any {
	return new(NoteStakeholderShape)
}

func (*NoteTaskShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteTaskShapes, stage.NoteTaskShape_stagedOrder)
}

func (*NoteTaskShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteTaskShape_orderStaged[order]
}

func (*NoteTaskShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteTaskShapes_mapString
}

func (*NoteTaskShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteTaskShapes
}

func (*NoteTaskShape) GongNewInstance() any {
	return new(NoteTaskShape)
}

func (*NoteViewShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteViewShapes, stage.NoteViewShape_stagedOrder)
}

func (*NoteViewShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteViewShape_orderStaged[order]
}

func (*NoteViewShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteViewShapes_mapString
}

func (*NoteViewShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteViewShapes
}

func (*NoteViewShape) GongNewInstance() any {
	return new(NoteViewShape)
}

func (*Requirement) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Requirements, stage.Requirement_stagedOrder)
}

func (*Requirement) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Requirement_orderStaged[order]
}

func (*Requirement) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Requirements_mapString
}

func (*Requirement) GongGetInstancesSet(stage *Stage) any {
	return &stage.Requirements
}

func (*Requirement) GongNewInstance() any {
	return new(Requirement)
}

func (*RequirementConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.RequirementConceptShapes, stage.RequirementConceptShape_stagedOrder)
}

func (*RequirementConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.RequirementConceptShape_orderStaged[order]
}

func (*RequirementConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.RequirementConceptShapes_mapString
}

func (*RequirementConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.RequirementConceptShapes
}

func (*RequirementConceptShape) GongNewInstance() any {
	return new(RequirementConceptShape)
}

func (*RequirementConcernShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.RequirementConcernShapes, stage.RequirementConcernShape_stagedOrder)
}

func (*RequirementConcernShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.RequirementConcernShape_orderStaged[order]
}

func (*RequirementConcernShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.RequirementConcernShapes_mapString
}

func (*RequirementConcernShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.RequirementConcernShapes
}

func (*RequirementConcernShape) GongNewInstance() any {
	return new(RequirementConcernShape)
}

func (*RequirementShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.RequirementShapes, stage.RequirementShape_stagedOrder)
}

func (*RequirementShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.RequirementShape_orderStaged[order]
}

func (*RequirementShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.RequirementShapes_mapString
}

func (*RequirementShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.RequirementShapes
}

func (*RequirementShape) GongNewInstance() any {
	return new(RequirementShape)
}

func (*RequirementViewShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.RequirementViewShapes, stage.RequirementViewShape_stagedOrder)
}

func (*RequirementViewShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.RequirementViewShape_orderStaged[order]
}

func (*RequirementViewShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.RequirementViewShapes_mapString
}

func (*RequirementViewShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.RequirementViewShapes
}

func (*RequirementViewShape) GongNewInstance() any {
	return new(RequirementViewShape)
}

func (*Stakeholder) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Stakeholders, stage.Stakeholder_stagedOrder)
}

func (*Stakeholder) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Stakeholder_orderStaged[order]
}

func (*Stakeholder) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Stakeholders_mapString
}

func (*Stakeholder) GongGetInstancesSet(stage *Stage) any {
	return &stage.Stakeholders
}

func (*Stakeholder) GongNewInstance() any {
	return new(Stakeholder)
}

func (*StakeholderCompositionShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StakeholderCompositionShapes, stage.StakeholderCompositionShape_stagedOrder)
}

func (*StakeholderCompositionShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StakeholderCompositionShape_orderStaged[order]
}

func (*StakeholderCompositionShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StakeholderCompositionShapes_mapString
}

func (*StakeholderCompositionShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StakeholderCompositionShapes
}

func (*StakeholderCompositionShape) GongNewInstance() any {
	return new(StakeholderCompositionShape)
}

func (*StakeholderConcernShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StakeholderConcernShapes, stage.StakeholderConcernShape_stagedOrder)
}

func (*StakeholderConcernShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StakeholderConcernShape_orderStaged[order]
}

func (*StakeholderConcernShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StakeholderConcernShapes_mapString
}

func (*StakeholderConcernShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StakeholderConcernShapes
}

func (*StakeholderConcernShape) GongNewInstance() any {
	return new(StakeholderConcernShape)
}

func (*StakeholderShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.StakeholderShapes, stage.StakeholderShape_stagedOrder)
}

func (*StakeholderShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.StakeholderShape_orderStaged[order]
}

func (*StakeholderShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.StakeholderShapes_mapString
}

func (*StakeholderShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.StakeholderShapes
}

func (*StakeholderShape) GongNewInstance() any {
	return new(StakeholderShape)
}

func (*SupportLevel) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SupportLevels, stage.SupportLevel_stagedOrder)
}

func (*SupportLevel) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SupportLevel_orderStaged[order]
}

func (*SupportLevel) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SupportLevels_mapString
}

func (*SupportLevel) GongGetInstancesSet(stage *Stage) any {
	return &stage.SupportLevels
}

func (*SupportLevel) GongNewInstance() any {
	return new(SupportLevel)
}

func (*Tool) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Tools, stage.Tool_stagedOrder)
}

func (*Tool) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Tool_orderStaged[order]
}

func (*Tool) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Tools_mapString
}

func (*Tool) GongGetInstancesSet(stage *Stage) any {
	return &stage.Tools
}

func (*Tool) GongNewInstance() any {
	return new(Tool)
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

func (*ViewConceptShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ViewConceptShapes, stage.ViewConceptShape_stagedOrder)
}

func (*ViewConceptShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ViewConceptShape_orderStaged[order]
}

func (*ViewConceptShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ViewConceptShapes_mapString
}

func (*ViewConceptShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ViewConceptShapes
}

func (*ViewConceptShape) GongNewInstance() any {
	return new(ViewConceptShape)
}

func (*ViewShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ViewShapes, stage.ViewShape_stagedOrder)
}

func (*ViewShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ViewShape_orderStaged[order]
}

func (*ViewShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ViewShapes_mapString
}

func (*ViewShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ViewShapes
}

func (*ViewShape) GongNewInstance() any {
	return new(ViewShape)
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
	return "github.com/fullstack-lang/gong/dsm/capture/go/models"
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
		AnalysisNeeds:           make(map[*AnalysisNeed]struct{}),
		AnalysisNeeds_mapString: make(map[string]*AnalysisNeed),

		Concepts:           make(map[*Concept]struct{}),
		Concepts_mapString: make(map[string]*Concept),

		ConceptShapes:           make(map[*ConceptShape]struct{}),
		ConceptShapes_mapString: make(map[string]*ConceptShape),

		Concerns:           make(map[*Concern]struct{}),
		Concerns_mapString: make(map[string]*Concern),

		ConcernCompositionShapes:           make(map[*ConcernCompositionShape]struct{}),
		ConcernCompositionShapes_mapString: make(map[string]*ConcernCompositionShape),

		ConcernInputShapes:           make(map[*ConcernInputShape]struct{}),
		ConcernInputShapes_mapString: make(map[string]*ConcernInputShape),

		ConcernOutputShapes:           make(map[*ConcernOutputShape]struct{}),
		ConcernOutputShapes_mapString: make(map[string]*ConcernOutputShape),

		ConcernShapes:           make(map[*ConcernShape]struct{}),
		ConcernShapes_mapString: make(map[string]*ConcernShape),

		ControlPointShapes:           make(map[*ControlPointShape]struct{}),
		ControlPointShapes_mapString: make(map[string]*ControlPointShape),

		Deliverables:           make(map[*Deliverable]struct{}),
		Deliverables_mapString: make(map[string]*Deliverable),

		DeliverableCompositionShapes:           make(map[*DeliverableCompositionShape]struct{}),
		DeliverableCompositionShapes_mapString: make(map[string]*DeliverableCompositionShape),

		DeliverableConceptShapes:           make(map[*DeliverableConceptShape]struct{}),
		DeliverableConceptShapes_mapString: make(map[string]*DeliverableConceptShape),

		DeliverableShapes:           make(map[*DeliverableShape]struct{}),
		DeliverableShapes_mapString: make(map[string]*DeliverableShape),

		DeliverableViewShapes:           make(map[*DeliverableViewShape]struct{}),
		DeliverableViewShapes_mapString: make(map[string]*DeliverableViewShape),

		Diagrams:           make(map[*Diagram]struct{}),
		Diagrams_mapString: make(map[string]*Diagram),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		LibraryShapes:           make(map[*LibraryShape]struct{}),
		LibraryShapes_mapString: make(map[string]*LibraryShape),

		Notes:           make(map[*Note]struct{}),
		Notes_mapString: make(map[string]*Note),

		NoteConceptShapes:           make(map[*NoteConceptShape]struct{}),
		NoteConceptShapes_mapString: make(map[string]*NoteConceptShape),

		NoteDeliverableShapes:           make(map[*NoteDeliverableShape]struct{}),
		NoteDeliverableShapes_mapString: make(map[string]*NoteDeliverableShape),

		NoteShapes:           make(map[*NoteShape]struct{}),
		NoteShapes_mapString: make(map[string]*NoteShape),

		NoteStakeholderShapes:           make(map[*NoteStakeholderShape]struct{}),
		NoteStakeholderShapes_mapString: make(map[string]*NoteStakeholderShape),

		NoteTaskShapes:           make(map[*NoteTaskShape]struct{}),
		NoteTaskShapes_mapString: make(map[string]*NoteTaskShape),

		NoteViewShapes:           make(map[*NoteViewShape]struct{}),
		NoteViewShapes_mapString: make(map[string]*NoteViewShape),

		Requirements:           make(map[*Requirement]struct{}),
		Requirements_mapString: make(map[string]*Requirement),

		RequirementConceptShapes:           make(map[*RequirementConceptShape]struct{}),
		RequirementConceptShapes_mapString: make(map[string]*RequirementConceptShape),

		RequirementConcernShapes:           make(map[*RequirementConcernShape]struct{}),
		RequirementConcernShapes_mapString: make(map[string]*RequirementConcernShape),

		RequirementShapes:           make(map[*RequirementShape]struct{}),
		RequirementShapes_mapString: make(map[string]*RequirementShape),

		RequirementViewShapes:           make(map[*RequirementViewShape]struct{}),
		RequirementViewShapes_mapString: make(map[string]*RequirementViewShape),

		Stakeholders:           make(map[*Stakeholder]struct{}),
		Stakeholders_mapString: make(map[string]*Stakeholder),

		StakeholderCompositionShapes:           make(map[*StakeholderCompositionShape]struct{}),
		StakeholderCompositionShapes_mapString: make(map[string]*StakeholderCompositionShape),

		StakeholderConcernShapes:           make(map[*StakeholderConcernShape]struct{}),
		StakeholderConcernShapes_mapString: make(map[string]*StakeholderConcernShape),

		StakeholderShapes:           make(map[*StakeholderShape]struct{}),
		StakeholderShapes_mapString: make(map[string]*StakeholderShape),

		SupportLevels:           make(map[*SupportLevel]struct{}),
		SupportLevels_mapString: make(map[string]*SupportLevel),

		Tools:           make(map[*Tool]struct{}),
		Tools_mapString: make(map[string]*Tool),

		Views:           make(map[*View]struct{}),
		Views_mapString: make(map[string]*View),

		ViewConceptShapes:           make(map[*ViewConceptShape]struct{}),
		ViewConceptShapes_mapString: make(map[string]*ViewConceptShape),

		ViewShapes:           make(map[*ViewShape]struct{}),
		ViewShapes_mapString: make(map[string]*ViewShape),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		AnalysisNeed_stagedOrder: make(map[*AnalysisNeed]uint),
		AnalysisNeed_orderStaged: make(map[uint]*AnalysisNeed),
		AnalysisNeeds_reference:  make(map[*AnalysisNeed]*AnalysisNeed),

		Concept_stagedOrder: make(map[*Concept]uint),
		Concept_orderStaged: make(map[uint]*Concept),
		Concepts_reference:  make(map[*Concept]*Concept),

		ConceptShape_stagedOrder: make(map[*ConceptShape]uint),
		ConceptShape_orderStaged: make(map[uint]*ConceptShape),
		ConceptShapes_reference:  make(map[*ConceptShape]*ConceptShape),

		Concern_stagedOrder: make(map[*Concern]uint),
		Concern_orderStaged: make(map[uint]*Concern),
		Concerns_reference:  make(map[*Concern]*Concern),

		ConcernCompositionShape_stagedOrder: make(map[*ConcernCompositionShape]uint),
		ConcernCompositionShape_orderStaged: make(map[uint]*ConcernCompositionShape),
		ConcernCompositionShapes_reference:  make(map[*ConcernCompositionShape]*ConcernCompositionShape),

		ConcernInputShape_stagedOrder: make(map[*ConcernInputShape]uint),
		ConcernInputShape_orderStaged: make(map[uint]*ConcernInputShape),
		ConcernInputShapes_reference:  make(map[*ConcernInputShape]*ConcernInputShape),

		ConcernOutputShape_stagedOrder: make(map[*ConcernOutputShape]uint),
		ConcernOutputShape_orderStaged: make(map[uint]*ConcernOutputShape),
		ConcernOutputShapes_reference:  make(map[*ConcernOutputShape]*ConcernOutputShape),

		ConcernShape_stagedOrder: make(map[*ConcernShape]uint),
		ConcernShape_orderStaged: make(map[uint]*ConcernShape),
		ConcernShapes_reference:  make(map[*ConcernShape]*ConcernShape),

		ControlPointShape_stagedOrder: make(map[*ControlPointShape]uint),
		ControlPointShape_orderStaged: make(map[uint]*ControlPointShape),
		ControlPointShapes_reference:  make(map[*ControlPointShape]*ControlPointShape),

		Deliverable_stagedOrder: make(map[*Deliverable]uint),
		Deliverable_orderStaged: make(map[uint]*Deliverable),
		Deliverables_reference:  make(map[*Deliverable]*Deliverable),

		DeliverableCompositionShape_stagedOrder: make(map[*DeliverableCompositionShape]uint),
		DeliverableCompositionShape_orderStaged: make(map[uint]*DeliverableCompositionShape),
		DeliverableCompositionShapes_reference:  make(map[*DeliverableCompositionShape]*DeliverableCompositionShape),

		DeliverableConceptShape_stagedOrder: make(map[*DeliverableConceptShape]uint),
		DeliverableConceptShape_orderStaged: make(map[uint]*DeliverableConceptShape),
		DeliverableConceptShapes_reference:  make(map[*DeliverableConceptShape]*DeliverableConceptShape),

		DeliverableShape_stagedOrder: make(map[*DeliverableShape]uint),
		DeliverableShape_orderStaged: make(map[uint]*DeliverableShape),
		DeliverableShapes_reference:  make(map[*DeliverableShape]*DeliverableShape),

		DeliverableViewShape_stagedOrder: make(map[*DeliverableViewShape]uint),
		DeliverableViewShape_orderStaged: make(map[uint]*DeliverableViewShape),
		DeliverableViewShapes_reference:  make(map[*DeliverableViewShape]*DeliverableViewShape),

		Diagram_stagedOrder: make(map[*Diagram]uint),
		Diagram_orderStaged: make(map[uint]*Diagram),
		Diagrams_reference:  make(map[*Diagram]*Diagram),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		LibraryShape_stagedOrder: make(map[*LibraryShape]uint),
		LibraryShape_orderStaged: make(map[uint]*LibraryShape),
		LibraryShapes_reference:  make(map[*LibraryShape]*LibraryShape),

		Note_stagedOrder: make(map[*Note]uint),
		Note_orderStaged: make(map[uint]*Note),
		Notes_reference:  make(map[*Note]*Note),

		NoteConceptShape_stagedOrder: make(map[*NoteConceptShape]uint),
		NoteConceptShape_orderStaged: make(map[uint]*NoteConceptShape),
		NoteConceptShapes_reference:  make(map[*NoteConceptShape]*NoteConceptShape),

		NoteDeliverableShape_stagedOrder: make(map[*NoteDeliverableShape]uint),
		NoteDeliverableShape_orderStaged: make(map[uint]*NoteDeliverableShape),
		NoteDeliverableShapes_reference:  make(map[*NoteDeliverableShape]*NoteDeliverableShape),

		NoteShape_stagedOrder: make(map[*NoteShape]uint),
		NoteShape_orderStaged: make(map[uint]*NoteShape),
		NoteShapes_reference:  make(map[*NoteShape]*NoteShape),

		NoteStakeholderShape_stagedOrder: make(map[*NoteStakeholderShape]uint),
		NoteStakeholderShape_orderStaged: make(map[uint]*NoteStakeholderShape),
		NoteStakeholderShapes_reference:  make(map[*NoteStakeholderShape]*NoteStakeholderShape),

		NoteTaskShape_stagedOrder: make(map[*NoteTaskShape]uint),
		NoteTaskShape_orderStaged: make(map[uint]*NoteTaskShape),
		NoteTaskShapes_reference:  make(map[*NoteTaskShape]*NoteTaskShape),

		NoteViewShape_stagedOrder: make(map[*NoteViewShape]uint),
		NoteViewShape_orderStaged: make(map[uint]*NoteViewShape),
		NoteViewShapes_reference:  make(map[*NoteViewShape]*NoteViewShape),

		Requirement_stagedOrder: make(map[*Requirement]uint),
		Requirement_orderStaged: make(map[uint]*Requirement),
		Requirements_reference:  make(map[*Requirement]*Requirement),

		RequirementConceptShape_stagedOrder: make(map[*RequirementConceptShape]uint),
		RequirementConceptShape_orderStaged: make(map[uint]*RequirementConceptShape),
		RequirementConceptShapes_reference:  make(map[*RequirementConceptShape]*RequirementConceptShape),

		RequirementConcernShape_stagedOrder: make(map[*RequirementConcernShape]uint),
		RequirementConcernShape_orderStaged: make(map[uint]*RequirementConcernShape),
		RequirementConcernShapes_reference:  make(map[*RequirementConcernShape]*RequirementConcernShape),

		RequirementShape_stagedOrder: make(map[*RequirementShape]uint),
		RequirementShape_orderStaged: make(map[uint]*RequirementShape),
		RequirementShapes_reference:  make(map[*RequirementShape]*RequirementShape),

		RequirementViewShape_stagedOrder: make(map[*RequirementViewShape]uint),
		RequirementViewShape_orderStaged: make(map[uint]*RequirementViewShape),
		RequirementViewShapes_reference:  make(map[*RequirementViewShape]*RequirementViewShape),

		Stakeholder_stagedOrder: make(map[*Stakeholder]uint),
		Stakeholder_orderStaged: make(map[uint]*Stakeholder),
		Stakeholders_reference:  make(map[*Stakeholder]*Stakeholder),

		StakeholderCompositionShape_stagedOrder: make(map[*StakeholderCompositionShape]uint),
		StakeholderCompositionShape_orderStaged: make(map[uint]*StakeholderCompositionShape),
		StakeholderCompositionShapes_reference:  make(map[*StakeholderCompositionShape]*StakeholderCompositionShape),

		StakeholderConcernShape_stagedOrder: make(map[*StakeholderConcernShape]uint),
		StakeholderConcernShape_orderStaged: make(map[uint]*StakeholderConcernShape),
		StakeholderConcernShapes_reference:  make(map[*StakeholderConcernShape]*StakeholderConcernShape),

		StakeholderShape_stagedOrder: make(map[*StakeholderShape]uint),
		StakeholderShape_orderStaged: make(map[uint]*StakeholderShape),
		StakeholderShapes_reference:  make(map[*StakeholderShape]*StakeholderShape),

		SupportLevel_stagedOrder: make(map[*SupportLevel]uint),
		SupportLevel_orderStaged: make(map[uint]*SupportLevel),
		SupportLevels_reference:  make(map[*SupportLevel]*SupportLevel),

		Tool_stagedOrder: make(map[*Tool]uint),
		Tool_orderStaged: make(map[uint]*Tool),
		Tools_reference:  make(map[*Tool]*Tool),

		View_stagedOrder: make(map[*View]uint),
		View_orderStaged: make(map[uint]*View),
		Views_reference:  make(map[*View]*View),

		ViewConceptShape_stagedOrder: make(map[*ViewConceptShape]uint),
		ViewConceptShape_orderStaged: make(map[uint]*ViewConceptShape),
		ViewConceptShapes_reference:  make(map[*ViewConceptShape]*ViewConceptShape),

		ViewShape_stagedOrder: make(map[*ViewShape]uint),
		ViewShape_orderStaged: make(map[uint]*ViewShape),
		ViewShapes_reference:  make(map[*ViewShape]*ViewShape),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"AnalysisNeed": &AnalysisNeedUnmarshaller{},

			"Concept": &ConceptUnmarshaller{},

			"ConceptShape": &ConceptShapeUnmarshaller{},

			"Concern": &ConcernUnmarshaller{},

			"ConcernCompositionShape": &ConcernCompositionShapeUnmarshaller{},

			"ConcernInputShape": &ConcernInputShapeUnmarshaller{},

			"ConcernOutputShape": &ConcernOutputShapeUnmarshaller{},

			"ConcernShape": &ConcernShapeUnmarshaller{},

			"ControlPointShape": &ControlPointShapeUnmarshaller{},

			"Deliverable": &DeliverableUnmarshaller{},

			"DeliverableCompositionShape": &DeliverableCompositionShapeUnmarshaller{},

			"DeliverableConceptShape": &DeliverableConceptShapeUnmarshaller{},

			"DeliverableShape": &DeliverableShapeUnmarshaller{},

			"DeliverableViewShape": &DeliverableViewShapeUnmarshaller{},

			"Diagram": &DiagramUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"LibraryShape": &LibraryShapeUnmarshaller{},

			"Note": &NoteUnmarshaller{},

			"NoteConceptShape": &NoteConceptShapeUnmarshaller{},

			"NoteDeliverableShape": &NoteDeliverableShapeUnmarshaller{},

			"NoteShape": &NoteShapeUnmarshaller{},

			"NoteStakeholderShape": &NoteStakeholderShapeUnmarshaller{},

			"NoteTaskShape": &NoteTaskShapeUnmarshaller{},

			"NoteViewShape": &NoteViewShapeUnmarshaller{},

			"Requirement": &RequirementUnmarshaller{},

			"RequirementConceptShape": &RequirementConceptShapeUnmarshaller{},

			"RequirementConcernShape": &RequirementConcernShapeUnmarshaller{},

			"RequirementShape": &RequirementShapeUnmarshaller{},

			"RequirementViewShape": &RequirementViewShapeUnmarshaller{},

			"Stakeholder": &StakeholderUnmarshaller{},

			"StakeholderCompositionShape": &StakeholderCompositionShapeUnmarshaller{},

			"StakeholderConcernShape": &StakeholderConcernShapeUnmarshaller{},

			"StakeholderShape": &StakeholderShapeUnmarshaller{},

			"SupportLevel": &SupportLevelUnmarshaller{},

			"Tool": &ToolUnmarshaller{},

			"View": &ViewUnmarshaller{},

			"ViewConceptShape": &ViewConceptShapeUnmarshaller{},

			"ViewShape": &ViewShapeUnmarshaller{},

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
	stage.Map_GongStructName_InstancesNb["AnalysisNeed"] = len(stage.AnalysisNeeds)
	stage.Map_GongStructName_InstancesNb["Concept"] = len(stage.Concepts)
	stage.Map_GongStructName_InstancesNb["ConceptShape"] = len(stage.ConceptShapes)
	stage.Map_GongStructName_InstancesNb["Concern"] = len(stage.Concerns)
	stage.Map_GongStructName_InstancesNb["ConcernCompositionShape"] = len(stage.ConcernCompositionShapes)
	stage.Map_GongStructName_InstancesNb["ConcernInputShape"] = len(stage.ConcernInputShapes)
	stage.Map_GongStructName_InstancesNb["ConcernOutputShape"] = len(stage.ConcernOutputShapes)
	stage.Map_GongStructName_InstancesNb["ConcernShape"] = len(stage.ConcernShapes)
	stage.Map_GongStructName_InstancesNb["ControlPointShape"] = len(stage.ControlPointShapes)
	stage.Map_GongStructName_InstancesNb["Deliverable"] = len(stage.Deliverables)
	stage.Map_GongStructName_InstancesNb["DeliverableCompositionShape"] = len(stage.DeliverableCompositionShapes)
	stage.Map_GongStructName_InstancesNb["DeliverableConceptShape"] = len(stage.DeliverableConceptShapes)
	stage.Map_GongStructName_InstancesNb["DeliverableShape"] = len(stage.DeliverableShapes)
	stage.Map_GongStructName_InstancesNb["DeliverableViewShape"] = len(stage.DeliverableViewShapes)
	stage.Map_GongStructName_InstancesNb["Diagram"] = len(stage.Diagrams)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["LibraryShape"] = len(stage.LibraryShapes)
	stage.Map_GongStructName_InstancesNb["Note"] = len(stage.Notes)
	stage.Map_GongStructName_InstancesNb["NoteConceptShape"] = len(stage.NoteConceptShapes)
	stage.Map_GongStructName_InstancesNb["NoteDeliverableShape"] = len(stage.NoteDeliverableShapes)
	stage.Map_GongStructName_InstancesNb["NoteShape"] = len(stage.NoteShapes)
	stage.Map_GongStructName_InstancesNb["NoteStakeholderShape"] = len(stage.NoteStakeholderShapes)
	stage.Map_GongStructName_InstancesNb["NoteTaskShape"] = len(stage.NoteTaskShapes)
	stage.Map_GongStructName_InstancesNb["NoteViewShape"] = len(stage.NoteViewShapes)
	stage.Map_GongStructName_InstancesNb["Requirement"] = len(stage.Requirements)
	stage.Map_GongStructName_InstancesNb["RequirementConceptShape"] = len(stage.RequirementConceptShapes)
	stage.Map_GongStructName_InstancesNb["RequirementConcernShape"] = len(stage.RequirementConcernShapes)
	stage.Map_GongStructName_InstancesNb["RequirementShape"] = len(stage.RequirementShapes)
	stage.Map_GongStructName_InstancesNb["RequirementViewShape"] = len(stage.RequirementViewShapes)
	stage.Map_GongStructName_InstancesNb["Stakeholder"] = len(stage.Stakeholders)
	stage.Map_GongStructName_InstancesNb["StakeholderCompositionShape"] = len(stage.StakeholderCompositionShapes)
	stage.Map_GongStructName_InstancesNb["StakeholderConcernShape"] = len(stage.StakeholderConcernShapes)
	stage.Map_GongStructName_InstancesNb["StakeholderShape"] = len(stage.StakeholderShapes)
	stage.Map_GongStructName_InstancesNb["SupportLevel"] = len(stage.SupportLevels)
	stage.Map_GongStructName_InstancesNb["Tool"] = len(stage.Tools)
	stage.Map_GongStructName_InstancesNb["View"] = len(stage.Views)
	stage.Map_GongStructName_InstancesNb["ViewConceptShape"] = len(stage.ViewConceptShapes)
	stage.Map_GongStructName_InstancesNb["ViewShape"] = len(stage.ViewShapes)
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
// Stage puts analysisneed to the model stage
func (analysisneed *AnalysisNeed) Stage(stage *Stage) *AnalysisNeed {
	__gong__stage(stage.AnalysisNeeds, stage.AnalysisNeed_stagedOrder, stage.AnalysisNeed_orderStaged, &stage.AnalysisNeedOrder, stage.AnalysisNeeds_mapString, analysisneed, analysisneed.Name)
	return analysisneed
}

// StagePreserveOrder puts analysisneed to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AnalysisNeedOrder
// - update stage.AnalysisNeedOrder accordingly
func (analysisneed *AnalysisNeed) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AnalysisNeeds, stage.AnalysisNeed_stagedOrder, stage.AnalysisNeed_orderStaged, &stage.AnalysisNeedOrder, stage.AnalysisNeeds_mapString, analysisneed, order, analysisneed.Name)
}

// Unstage removes analysisneed off the model stage
func (analysisneed *AnalysisNeed) Unstage(stage *Stage) *AnalysisNeed {
	__gong__unstage(stage.AnalysisNeeds, stage.AnalysisNeeds_mapString, analysisneed, analysisneed.Name)
	return analysisneed
}

// UnstageVoid removes analysisneed off the model stage
func (analysisneed *AnalysisNeed) UnstageVoid(stage *Stage) {
	analysisneed.Unstage(stage)
}

func (analysisneed *AnalysisNeed) StageVoid(stage *Stage) {
	analysisneed.Stage(stage)
}

// for satisfaction of GongStruct interface
func (analysisneed *AnalysisNeed) GetName() (res string) {
	if analysisneed == nil {
		return ""
	}
	return analysisneed.Name
}

// for satisfaction of GongStruct interface
func (analysisneed *AnalysisNeed) SetName(name string) {
	analysisneed.Name = name
}

// Stage puts concept to the model stage
func (concept *Concept) Stage(stage *Stage) *Concept {
	__gong__stage(stage.Concepts, stage.Concept_stagedOrder, stage.Concept_orderStaged, &stage.ConceptOrder, stage.Concepts_mapString, concept, concept.Name)
	return concept
}

// StagePreserveOrder puts concept to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConceptOrder
// - update stage.ConceptOrder accordingly
func (concept *Concept) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Concepts, stage.Concept_stagedOrder, stage.Concept_orderStaged, &stage.ConceptOrder, stage.Concepts_mapString, concept, order, concept.Name)
}

// Unstage removes concept off the model stage
func (concept *Concept) Unstage(stage *Stage) *Concept {
	__gong__unstage(stage.Concepts, stage.Concepts_mapString, concept, concept.Name)
	return concept
}

// UnstageVoid removes concept off the model stage
func (concept *Concept) UnstageVoid(stage *Stage) {
	concept.Unstage(stage)
}

func (concept *Concept) StageVoid(stage *Stage) {
	concept.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concept *Concept) GetName() (res string) {
	if concept == nil {
		return ""
	}
	return concept.Name
}

// for satisfaction of GongStruct interface
func (concept *Concept) SetName(name string) {
	concept.Name = name
}

// Stage puts conceptshape to the model stage
func (conceptshape *ConceptShape) Stage(stage *Stage) *ConceptShape {
	__gong__stage(stage.ConceptShapes, stage.ConceptShape_stagedOrder, stage.ConceptShape_orderStaged, &stage.ConceptShapeOrder, stage.ConceptShapes_mapString, conceptshape, conceptshape.Name)
	return conceptshape
}

// StagePreserveOrder puts conceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConceptShapeOrder
// - update stage.ConceptShapeOrder accordingly
func (conceptshape *ConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConceptShapes, stage.ConceptShape_stagedOrder, stage.ConceptShape_orderStaged, &stage.ConceptShapeOrder, stage.ConceptShapes_mapString, conceptshape, order, conceptshape.Name)
}

// Unstage removes conceptshape off the model stage
func (conceptshape *ConceptShape) Unstage(stage *Stage) *ConceptShape {
	__gong__unstage(stage.ConceptShapes, stage.ConceptShapes_mapString, conceptshape, conceptshape.Name)
	return conceptshape
}

// UnstageVoid removes conceptshape off the model stage
func (conceptshape *ConceptShape) UnstageVoid(stage *Stage) {
	conceptshape.Unstage(stage)
}

func (conceptshape *ConceptShape) StageVoid(stage *Stage) {
	conceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (conceptshape *ConceptShape) GetName() (res string) {
	if conceptshape == nil {
		return ""
	}
	return conceptshape.Name
}

// for satisfaction of GongStruct interface
func (conceptshape *ConceptShape) SetName(name string) {
	conceptshape.Name = name
}

// Stage puts concern to the model stage
func (concern *Concern) Stage(stage *Stage) *Concern {
	__gong__stage(stage.Concerns, stage.Concern_stagedOrder, stage.Concern_orderStaged, &stage.ConcernOrder, stage.Concerns_mapString, concern, concern.Name)
	return concern
}

// StagePreserveOrder puts concern to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConcernOrder
// - update stage.ConcernOrder accordingly
func (concern *Concern) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Concerns, stage.Concern_stagedOrder, stage.Concern_orderStaged, &stage.ConcernOrder, stage.Concerns_mapString, concern, order, concern.Name)
}

// Unstage removes concern off the model stage
func (concern *Concern) Unstage(stage *Stage) *Concern {
	__gong__unstage(stage.Concerns, stage.Concerns_mapString, concern, concern.Name)
	return concern
}

// UnstageVoid removes concern off the model stage
func (concern *Concern) UnstageVoid(stage *Stage) {
	concern.Unstage(stage)
}

func (concern *Concern) StageVoid(stage *Stage) {
	concern.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concern *Concern) GetName() (res string) {
	if concern == nil {
		return ""
	}
	return concern.Name
}

// for satisfaction of GongStruct interface
func (concern *Concern) SetName(name string) {
	concern.Name = name
}

// Stage puts concerncompositionshape to the model stage
func (concerncompositionshape *ConcernCompositionShape) Stage(stage *Stage) *ConcernCompositionShape {
	__gong__stage(stage.ConcernCompositionShapes, stage.ConcernCompositionShape_stagedOrder, stage.ConcernCompositionShape_orderStaged, &stage.ConcernCompositionShapeOrder, stage.ConcernCompositionShapes_mapString, concerncompositionshape, concerncompositionshape.Name)
	return concerncompositionshape
}

// StagePreserveOrder puts concerncompositionshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConcernCompositionShapeOrder
// - update stage.ConcernCompositionShapeOrder accordingly
func (concerncompositionshape *ConcernCompositionShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConcernCompositionShapes, stage.ConcernCompositionShape_stagedOrder, stage.ConcernCompositionShape_orderStaged, &stage.ConcernCompositionShapeOrder, stage.ConcernCompositionShapes_mapString, concerncompositionshape, order, concerncompositionshape.Name)
}

// Unstage removes concerncompositionshape off the model stage
func (concerncompositionshape *ConcernCompositionShape) Unstage(stage *Stage) *ConcernCompositionShape {
	__gong__unstage(stage.ConcernCompositionShapes, stage.ConcernCompositionShapes_mapString, concerncompositionshape, concerncompositionshape.Name)
	return concerncompositionshape
}

// UnstageVoid removes concerncompositionshape off the model stage
func (concerncompositionshape *ConcernCompositionShape) UnstageVoid(stage *Stage) {
	concerncompositionshape.Unstage(stage)
}

func (concerncompositionshape *ConcernCompositionShape) StageVoid(stage *Stage) {
	concerncompositionshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concerncompositionshape *ConcernCompositionShape) GetName() (res string) {
	if concerncompositionshape == nil {
		return ""
	}
	return concerncompositionshape.Name
}

// for satisfaction of GongStruct interface
func (concerncompositionshape *ConcernCompositionShape) SetName(name string) {
	concerncompositionshape.Name = name
}

// Stage puts concerninputshape to the model stage
func (concerninputshape *ConcernInputShape) Stage(stage *Stage) *ConcernInputShape {
	__gong__stage(stage.ConcernInputShapes, stage.ConcernInputShape_stagedOrder, stage.ConcernInputShape_orderStaged, &stage.ConcernInputShapeOrder, stage.ConcernInputShapes_mapString, concerninputshape, concerninputshape.Name)
	return concerninputshape
}

// StagePreserveOrder puts concerninputshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConcernInputShapeOrder
// - update stage.ConcernInputShapeOrder accordingly
func (concerninputshape *ConcernInputShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConcernInputShapes, stage.ConcernInputShape_stagedOrder, stage.ConcernInputShape_orderStaged, &stage.ConcernInputShapeOrder, stage.ConcernInputShapes_mapString, concerninputshape, order, concerninputshape.Name)
}

// Unstage removes concerninputshape off the model stage
func (concerninputshape *ConcernInputShape) Unstage(stage *Stage) *ConcernInputShape {
	__gong__unstage(stage.ConcernInputShapes, stage.ConcernInputShapes_mapString, concerninputshape, concerninputshape.Name)
	return concerninputshape
}

// UnstageVoid removes concerninputshape off the model stage
func (concerninputshape *ConcernInputShape) UnstageVoid(stage *Stage) {
	concerninputshape.Unstage(stage)
}

func (concerninputshape *ConcernInputShape) StageVoid(stage *Stage) {
	concerninputshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concerninputshape *ConcernInputShape) GetName() (res string) {
	if concerninputshape == nil {
		return ""
	}
	return concerninputshape.Name
}

// for satisfaction of GongStruct interface
func (concerninputshape *ConcernInputShape) SetName(name string) {
	concerninputshape.Name = name
}

// Stage puts concernoutputshape to the model stage
func (concernoutputshape *ConcernOutputShape) Stage(stage *Stage) *ConcernOutputShape {
	__gong__stage(stage.ConcernOutputShapes, stage.ConcernOutputShape_stagedOrder, stage.ConcernOutputShape_orderStaged, &stage.ConcernOutputShapeOrder, stage.ConcernOutputShapes_mapString, concernoutputshape, concernoutputshape.Name)
	return concernoutputshape
}

// StagePreserveOrder puts concernoutputshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConcernOutputShapeOrder
// - update stage.ConcernOutputShapeOrder accordingly
func (concernoutputshape *ConcernOutputShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConcernOutputShapes, stage.ConcernOutputShape_stagedOrder, stage.ConcernOutputShape_orderStaged, &stage.ConcernOutputShapeOrder, stage.ConcernOutputShapes_mapString, concernoutputshape, order, concernoutputshape.Name)
}

// Unstage removes concernoutputshape off the model stage
func (concernoutputshape *ConcernOutputShape) Unstage(stage *Stage) *ConcernOutputShape {
	__gong__unstage(stage.ConcernOutputShapes, stage.ConcernOutputShapes_mapString, concernoutputshape, concernoutputshape.Name)
	return concernoutputshape
}

// UnstageVoid removes concernoutputshape off the model stage
func (concernoutputshape *ConcernOutputShape) UnstageVoid(stage *Stage) {
	concernoutputshape.Unstage(stage)
}

func (concernoutputshape *ConcernOutputShape) StageVoid(stage *Stage) {
	concernoutputshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concernoutputshape *ConcernOutputShape) GetName() (res string) {
	if concernoutputshape == nil {
		return ""
	}
	return concernoutputshape.Name
}

// for satisfaction of GongStruct interface
func (concernoutputshape *ConcernOutputShape) SetName(name string) {
	concernoutputshape.Name = name
}

// Stage puts concernshape to the model stage
func (concernshape *ConcernShape) Stage(stage *Stage) *ConcernShape {
	__gong__stage(stage.ConcernShapes, stage.ConcernShape_stagedOrder, stage.ConcernShape_orderStaged, &stage.ConcernShapeOrder, stage.ConcernShapes_mapString, concernshape, concernshape.Name)
	return concernshape
}

// StagePreserveOrder puts concernshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ConcernShapeOrder
// - update stage.ConcernShapeOrder accordingly
func (concernshape *ConcernShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ConcernShapes, stage.ConcernShape_stagedOrder, stage.ConcernShape_orderStaged, &stage.ConcernShapeOrder, stage.ConcernShapes_mapString, concernshape, order, concernshape.Name)
}

// Unstage removes concernshape off the model stage
func (concernshape *ConcernShape) Unstage(stage *Stage) *ConcernShape {
	__gong__unstage(stage.ConcernShapes, stage.ConcernShapes_mapString, concernshape, concernshape.Name)
	return concernshape
}

// UnstageVoid removes concernshape off the model stage
func (concernshape *ConcernShape) UnstageVoid(stage *Stage) {
	concernshape.Unstage(stage)
}

func (concernshape *ConcernShape) StageVoid(stage *Stage) {
	concernshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (concernshape *ConcernShape) GetName() (res string) {
	if concernshape == nil {
		return ""
	}
	return concernshape.Name
}

// for satisfaction of GongStruct interface
func (concernshape *ConcernShape) SetName(name string) {
	concernshape.Name = name
}

// Stage puts controlpointshape to the model stage
func (controlpointshape *ControlPointShape) Stage(stage *Stage) *ControlPointShape {
	__gong__stage(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// StagePreserveOrder puts controlpointshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ControlPointShapeOrder
// - update stage.ControlPointShapeOrder accordingly
func (controlpointshape *ControlPointShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, order, controlpointshape.Name)
}

// Unstage removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) Unstage(stage *Stage) *ControlPointShape {
	__gong__unstage(stage.ControlPointShapes, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// UnstageVoid removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) UnstageVoid(stage *Stage) {
	controlpointshape.Unstage(stage)
}

func (controlpointshape *ControlPointShape) StageVoid(stage *Stage) {
	controlpointshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) GetName() (res string) {
	if controlpointshape == nil {
		return ""
	}
	return controlpointshape.Name
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) SetName(name string) {
	controlpointshape.Name = name
}

// Stage puts deliverable to the model stage
func (deliverable *Deliverable) Stage(stage *Stage) *Deliverable {
	__gong__stage(stage.Deliverables, stage.Deliverable_stagedOrder, stage.Deliverable_orderStaged, &stage.DeliverableOrder, stage.Deliverables_mapString, deliverable, deliverable.Name)
	return deliverable
}

// StagePreserveOrder puts deliverable to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DeliverableOrder
// - update stage.DeliverableOrder accordingly
func (deliverable *Deliverable) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Deliverables, stage.Deliverable_stagedOrder, stage.Deliverable_orderStaged, &stage.DeliverableOrder, stage.Deliverables_mapString, deliverable, order, deliverable.Name)
}

// Unstage removes deliverable off the model stage
func (deliverable *Deliverable) Unstage(stage *Stage) *Deliverable {
	__gong__unstage(stage.Deliverables, stage.Deliverables_mapString, deliverable, deliverable.Name)
	return deliverable
}

// UnstageVoid removes deliverable off the model stage
func (deliverable *Deliverable) UnstageVoid(stage *Stage) {
	deliverable.Unstage(stage)
}

func (deliverable *Deliverable) StageVoid(stage *Stage) {
	deliverable.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deliverable *Deliverable) GetName() (res string) {
	if deliverable == nil {
		return ""
	}
	return deliverable.Name
}

// for satisfaction of GongStruct interface
func (deliverable *Deliverable) SetName(name string) {
	deliverable.Name = name
}

// Stage puts deliverablecompositionshape to the model stage
func (deliverablecompositionshape *DeliverableCompositionShape) Stage(stage *Stage) *DeliverableCompositionShape {
	__gong__stage(stage.DeliverableCompositionShapes, stage.DeliverableCompositionShape_stagedOrder, stage.DeliverableCompositionShape_orderStaged, &stage.DeliverableCompositionShapeOrder, stage.DeliverableCompositionShapes_mapString, deliverablecompositionshape, deliverablecompositionshape.Name)
	return deliverablecompositionshape
}

// StagePreserveOrder puts deliverablecompositionshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DeliverableCompositionShapeOrder
// - update stage.DeliverableCompositionShapeOrder accordingly
func (deliverablecompositionshape *DeliverableCompositionShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DeliverableCompositionShapes, stage.DeliverableCompositionShape_stagedOrder, stage.DeliverableCompositionShape_orderStaged, &stage.DeliverableCompositionShapeOrder, stage.DeliverableCompositionShapes_mapString, deliverablecompositionshape, order, deliverablecompositionshape.Name)
}

// Unstage removes deliverablecompositionshape off the model stage
func (deliverablecompositionshape *DeliverableCompositionShape) Unstage(stage *Stage) *DeliverableCompositionShape {
	__gong__unstage(stage.DeliverableCompositionShapes, stage.DeliverableCompositionShapes_mapString, deliverablecompositionshape, deliverablecompositionshape.Name)
	return deliverablecompositionshape
}

// UnstageVoid removes deliverablecompositionshape off the model stage
func (deliverablecompositionshape *DeliverableCompositionShape) UnstageVoid(stage *Stage) {
	deliverablecompositionshape.Unstage(stage)
}

func (deliverablecompositionshape *DeliverableCompositionShape) StageVoid(stage *Stage) {
	deliverablecompositionshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deliverablecompositionshape *DeliverableCompositionShape) GetName() (res string) {
	if deliverablecompositionshape == nil {
		return ""
	}
	return deliverablecompositionshape.Name
}

// for satisfaction of GongStruct interface
func (deliverablecompositionshape *DeliverableCompositionShape) SetName(name string) {
	deliverablecompositionshape.Name = name
}

// Stage puts deliverableconceptshape to the model stage
func (deliverableconceptshape *DeliverableConceptShape) Stage(stage *Stage) *DeliverableConceptShape {
	__gong__stage(stage.DeliverableConceptShapes, stage.DeliverableConceptShape_stagedOrder, stage.DeliverableConceptShape_orderStaged, &stage.DeliverableConceptShapeOrder, stage.DeliverableConceptShapes_mapString, deliverableconceptshape, deliverableconceptshape.Name)
	return deliverableconceptshape
}

// StagePreserveOrder puts deliverableconceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DeliverableConceptShapeOrder
// - update stage.DeliverableConceptShapeOrder accordingly
func (deliverableconceptshape *DeliverableConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DeliverableConceptShapes, stage.DeliverableConceptShape_stagedOrder, stage.DeliverableConceptShape_orderStaged, &stage.DeliverableConceptShapeOrder, stage.DeliverableConceptShapes_mapString, deliverableconceptshape, order, deliverableconceptshape.Name)
}

// Unstage removes deliverableconceptshape off the model stage
func (deliverableconceptshape *DeliverableConceptShape) Unstage(stage *Stage) *DeliverableConceptShape {
	__gong__unstage(stage.DeliverableConceptShapes, stage.DeliverableConceptShapes_mapString, deliverableconceptshape, deliverableconceptshape.Name)
	return deliverableconceptshape
}

// UnstageVoid removes deliverableconceptshape off the model stage
func (deliverableconceptshape *DeliverableConceptShape) UnstageVoid(stage *Stage) {
	deliverableconceptshape.Unstage(stage)
}

func (deliverableconceptshape *DeliverableConceptShape) StageVoid(stage *Stage) {
	deliverableconceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deliverableconceptshape *DeliverableConceptShape) GetName() (res string) {
	if deliverableconceptshape == nil {
		return ""
	}
	return deliverableconceptshape.Name
}

// for satisfaction of GongStruct interface
func (deliverableconceptshape *DeliverableConceptShape) SetName(name string) {
	deliverableconceptshape.Name = name
}

// Stage puts deliverableshape to the model stage
func (deliverableshape *DeliverableShape) Stage(stage *Stage) *DeliverableShape {
	__gong__stage(stage.DeliverableShapes, stage.DeliverableShape_stagedOrder, stage.DeliverableShape_orderStaged, &stage.DeliverableShapeOrder, stage.DeliverableShapes_mapString, deliverableshape, deliverableshape.Name)
	return deliverableshape
}

// StagePreserveOrder puts deliverableshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DeliverableShapeOrder
// - update stage.DeliverableShapeOrder accordingly
func (deliverableshape *DeliverableShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DeliverableShapes, stage.DeliverableShape_stagedOrder, stage.DeliverableShape_orderStaged, &stage.DeliverableShapeOrder, stage.DeliverableShapes_mapString, deliverableshape, order, deliverableshape.Name)
}

// Unstage removes deliverableshape off the model stage
func (deliverableshape *DeliverableShape) Unstage(stage *Stage) *DeliverableShape {
	__gong__unstage(stage.DeliverableShapes, stage.DeliverableShapes_mapString, deliverableshape, deliverableshape.Name)
	return deliverableshape
}

// UnstageVoid removes deliverableshape off the model stage
func (deliverableshape *DeliverableShape) UnstageVoid(stage *Stage) {
	deliverableshape.Unstage(stage)
}

func (deliverableshape *DeliverableShape) StageVoid(stage *Stage) {
	deliverableshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deliverableshape *DeliverableShape) GetName() (res string) {
	if deliverableshape == nil {
		return ""
	}
	return deliverableshape.Name
}

// for satisfaction of GongStruct interface
func (deliverableshape *DeliverableShape) SetName(name string) {
	deliverableshape.Name = name
}

// Stage puts deliverableviewshape to the model stage
func (deliverableviewshape *DeliverableViewShape) Stage(stage *Stage) *DeliverableViewShape {
	__gong__stage(stage.DeliverableViewShapes, stage.DeliverableViewShape_stagedOrder, stage.DeliverableViewShape_orderStaged, &stage.DeliverableViewShapeOrder, stage.DeliverableViewShapes_mapString, deliverableviewshape, deliverableviewshape.Name)
	return deliverableviewshape
}

// StagePreserveOrder puts deliverableviewshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DeliverableViewShapeOrder
// - update stage.DeliverableViewShapeOrder accordingly
func (deliverableviewshape *DeliverableViewShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DeliverableViewShapes, stage.DeliverableViewShape_stagedOrder, stage.DeliverableViewShape_orderStaged, &stage.DeliverableViewShapeOrder, stage.DeliverableViewShapes_mapString, deliverableviewshape, order, deliverableviewshape.Name)
}

// Unstage removes deliverableviewshape off the model stage
func (deliverableviewshape *DeliverableViewShape) Unstage(stage *Stage) *DeliverableViewShape {
	__gong__unstage(stage.DeliverableViewShapes, stage.DeliverableViewShapes_mapString, deliverableviewshape, deliverableviewshape.Name)
	return deliverableviewshape
}

// UnstageVoid removes deliverableviewshape off the model stage
func (deliverableviewshape *DeliverableViewShape) UnstageVoid(stage *Stage) {
	deliverableviewshape.Unstage(stage)
}

func (deliverableviewshape *DeliverableViewShape) StageVoid(stage *Stage) {
	deliverableviewshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (deliverableviewshape *DeliverableViewShape) GetName() (res string) {
	if deliverableviewshape == nil {
		return ""
	}
	return deliverableviewshape.Name
}

// for satisfaction of GongStruct interface
func (deliverableviewshape *DeliverableViewShape) SetName(name string) {
	deliverableviewshape.Name = name
}

// Stage puts diagram to the model stage
func (diagram *Diagram) Stage(stage *Stage) *Diagram {
	__gong__stage(stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, stage.Diagrams_mapString, diagram, diagram.Name)
	return diagram
}

// StagePreserveOrder puts diagram to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramOrder
// - update stage.DiagramOrder accordingly
func (diagram *Diagram) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Diagrams, stage.Diagram_stagedOrder, stage.Diagram_orderStaged, &stage.DiagramOrder, stage.Diagrams_mapString, diagram, order, diagram.Name)
}

// Unstage removes diagram off the model stage
func (diagram *Diagram) Unstage(stage *Stage) *Diagram {
	__gong__unstage(stage.Diagrams, stage.Diagrams_mapString, diagram, diagram.Name)
	return diagram
}

// UnstageVoid removes diagram off the model stage
func (diagram *Diagram) UnstageVoid(stage *Stage) {
	diagram.Unstage(stage)
}

func (diagram *Diagram) StageVoid(stage *Stage) {
	diagram.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagram *Diagram) GetName() (res string) {
	if diagram == nil {
		return ""
	}
	return diagram.Name
}

// for satisfaction of GongStruct interface
func (diagram *Diagram) SetName(name string) {
	diagram.Name = name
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

// Stage puts libraryshape to the model stage
func (libraryshape *LibraryShape) Stage(stage *Stage) *LibraryShape {
	__gong__stage(stage.LibraryShapes, stage.LibraryShape_stagedOrder, stage.LibraryShape_orderStaged, &stage.LibraryShapeOrder, stage.LibraryShapes_mapString, libraryshape, libraryshape.Name)
	return libraryshape
}

// StagePreserveOrder puts libraryshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LibraryShapeOrder
// - update stage.LibraryShapeOrder accordingly
func (libraryshape *LibraryShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.LibraryShapes, stage.LibraryShape_stagedOrder, stage.LibraryShape_orderStaged, &stage.LibraryShapeOrder, stage.LibraryShapes_mapString, libraryshape, order, libraryshape.Name)
}

// Unstage removes libraryshape off the model stage
func (libraryshape *LibraryShape) Unstage(stage *Stage) *LibraryShape {
	__gong__unstage(stage.LibraryShapes, stage.LibraryShapes_mapString, libraryshape, libraryshape.Name)
	return libraryshape
}

// UnstageVoid removes libraryshape off the model stage
func (libraryshape *LibraryShape) UnstageVoid(stage *Stage) {
	libraryshape.Unstage(stage)
}

func (libraryshape *LibraryShape) StageVoid(stage *Stage) {
	libraryshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (libraryshape *LibraryShape) GetName() (res string) {
	if libraryshape == nil {
		return ""
	}
	return libraryshape.Name
}

// for satisfaction of GongStruct interface
func (libraryshape *LibraryShape) SetName(name string) {
	libraryshape.Name = name
}

// Stage puts note to the model stage
func (note *Note) Stage(stage *Stage) *Note {
	__gong__stage(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, note.Name)
	return note
}

// StagePreserveOrder puts note to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteOrder
// - update stage.NoteOrder accordingly
func (note *Note) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, order, note.Name)
}

// Unstage removes note off the model stage
func (note *Note) Unstage(stage *Stage) *Note {
	__gong__unstage(stage.Notes, stage.Notes_mapString, note, note.Name)
	return note
}

// UnstageVoid removes note off the model stage
func (note *Note) UnstageVoid(stage *Stage) {
	note.Unstage(stage)
}

func (note *Note) StageVoid(stage *Stage) {
	note.Stage(stage)
}

// for satisfaction of GongStruct interface
func (note *Note) GetName() (res string) {
	if note == nil {
		return ""
	}
	return note.Name
}

// for satisfaction of GongStruct interface
func (note *Note) SetName(name string) {
	note.Name = name
}

// Stage puts noteconceptshape to the model stage
func (noteconceptshape *NoteConceptShape) Stage(stage *Stage) *NoteConceptShape {
	__gong__stage(stage.NoteConceptShapes, stage.NoteConceptShape_stagedOrder, stage.NoteConceptShape_orderStaged, &stage.NoteConceptShapeOrder, stage.NoteConceptShapes_mapString, noteconceptshape, noteconceptshape.Name)
	return noteconceptshape
}

// StagePreserveOrder puts noteconceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteConceptShapeOrder
// - update stage.NoteConceptShapeOrder accordingly
func (noteconceptshape *NoteConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteConceptShapes, stage.NoteConceptShape_stagedOrder, stage.NoteConceptShape_orderStaged, &stage.NoteConceptShapeOrder, stage.NoteConceptShapes_mapString, noteconceptshape, order, noteconceptshape.Name)
}

// Unstage removes noteconceptshape off the model stage
func (noteconceptshape *NoteConceptShape) Unstage(stage *Stage) *NoteConceptShape {
	__gong__unstage(stage.NoteConceptShapes, stage.NoteConceptShapes_mapString, noteconceptshape, noteconceptshape.Name)
	return noteconceptshape
}

// UnstageVoid removes noteconceptshape off the model stage
func (noteconceptshape *NoteConceptShape) UnstageVoid(stage *Stage) {
	noteconceptshape.Unstage(stage)
}

func (noteconceptshape *NoteConceptShape) StageVoid(stage *Stage) {
	noteconceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteconceptshape *NoteConceptShape) GetName() (res string) {
	if noteconceptshape == nil {
		return ""
	}
	return noteconceptshape.Name
}

// for satisfaction of GongStruct interface
func (noteconceptshape *NoteConceptShape) SetName(name string) {
	noteconceptshape.Name = name
}

// Stage puts notedeliverableshape to the model stage
func (notedeliverableshape *NoteDeliverableShape) Stage(stage *Stage) *NoteDeliverableShape {
	__gong__stage(stage.NoteDeliverableShapes, stage.NoteDeliverableShape_stagedOrder, stage.NoteDeliverableShape_orderStaged, &stage.NoteDeliverableShapeOrder, stage.NoteDeliverableShapes_mapString, notedeliverableshape, notedeliverableshape.Name)
	return notedeliverableshape
}

// StagePreserveOrder puts notedeliverableshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteDeliverableShapeOrder
// - update stage.NoteDeliverableShapeOrder accordingly
func (notedeliverableshape *NoteDeliverableShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteDeliverableShapes, stage.NoteDeliverableShape_stagedOrder, stage.NoteDeliverableShape_orderStaged, &stage.NoteDeliverableShapeOrder, stage.NoteDeliverableShapes_mapString, notedeliverableshape, order, notedeliverableshape.Name)
}

// Unstage removes notedeliverableshape off the model stage
func (notedeliverableshape *NoteDeliverableShape) Unstage(stage *Stage) *NoteDeliverableShape {
	__gong__unstage(stage.NoteDeliverableShapes, stage.NoteDeliverableShapes_mapString, notedeliverableshape, notedeliverableshape.Name)
	return notedeliverableshape
}

// UnstageVoid removes notedeliverableshape off the model stage
func (notedeliverableshape *NoteDeliverableShape) UnstageVoid(stage *Stage) {
	notedeliverableshape.Unstage(stage)
}

func (notedeliverableshape *NoteDeliverableShape) StageVoid(stage *Stage) {
	notedeliverableshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notedeliverableshape *NoteDeliverableShape) GetName() (res string) {
	if notedeliverableshape == nil {
		return ""
	}
	return notedeliverableshape.Name
}

// for satisfaction of GongStruct interface
func (notedeliverableshape *NoteDeliverableShape) SetName(name string) {
	notedeliverableshape.Name = name
}

// Stage puts noteshape to the model stage
func (noteshape *NoteShape) Stage(stage *Stage) *NoteShape {
	__gong__stage(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// StagePreserveOrder puts noteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteShapeOrder
// - update stage.NoteShapeOrder accordingly
func (noteshape *NoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, order, noteshape.Name)
}

// Unstage removes noteshape off the model stage
func (noteshape *NoteShape) Unstage(stage *Stage) *NoteShape {
	__gong__unstage(stage.NoteShapes, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// UnstageVoid removes noteshape off the model stage
func (noteshape *NoteShape) UnstageVoid(stage *Stage) {
	noteshape.Unstage(stage)
}

func (noteshape *NoteShape) StageVoid(stage *Stage) {
	noteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) GetName() (res string) {
	if noteshape == nil {
		return ""
	}
	return noteshape.Name
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) SetName(name string) {
	noteshape.Name = name
}

// Stage puts notestakeholdershape to the model stage
func (notestakeholdershape *NoteStakeholderShape) Stage(stage *Stage) *NoteStakeholderShape {
	__gong__stage(stage.NoteStakeholderShapes, stage.NoteStakeholderShape_stagedOrder, stage.NoteStakeholderShape_orderStaged, &stage.NoteStakeholderShapeOrder, stage.NoteStakeholderShapes_mapString, notestakeholdershape, notestakeholdershape.Name)
	return notestakeholdershape
}

// StagePreserveOrder puts notestakeholdershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteStakeholderShapeOrder
// - update stage.NoteStakeholderShapeOrder accordingly
func (notestakeholdershape *NoteStakeholderShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteStakeholderShapes, stage.NoteStakeholderShape_stagedOrder, stage.NoteStakeholderShape_orderStaged, &stage.NoteStakeholderShapeOrder, stage.NoteStakeholderShapes_mapString, notestakeholdershape, order, notestakeholdershape.Name)
}

// Unstage removes notestakeholdershape off the model stage
func (notestakeholdershape *NoteStakeholderShape) Unstage(stage *Stage) *NoteStakeholderShape {
	__gong__unstage(stage.NoteStakeholderShapes, stage.NoteStakeholderShapes_mapString, notestakeholdershape, notestakeholdershape.Name)
	return notestakeholdershape
}

// UnstageVoid removes notestakeholdershape off the model stage
func (notestakeholdershape *NoteStakeholderShape) UnstageVoid(stage *Stage) {
	notestakeholdershape.Unstage(stage)
}

func (notestakeholdershape *NoteStakeholderShape) StageVoid(stage *Stage) {
	notestakeholdershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notestakeholdershape *NoteStakeholderShape) GetName() (res string) {
	if notestakeholdershape == nil {
		return ""
	}
	return notestakeholdershape.Name
}

// for satisfaction of GongStruct interface
func (notestakeholdershape *NoteStakeholderShape) SetName(name string) {
	notestakeholdershape.Name = name
}

// Stage puts notetaskshape to the model stage
func (notetaskshape *NoteTaskShape) Stage(stage *Stage) *NoteTaskShape {
	__gong__stage(stage.NoteTaskShapes, stage.NoteTaskShape_stagedOrder, stage.NoteTaskShape_orderStaged, &stage.NoteTaskShapeOrder, stage.NoteTaskShapes_mapString, notetaskshape, notetaskshape.Name)
	return notetaskshape
}

// StagePreserveOrder puts notetaskshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteTaskShapeOrder
// - update stage.NoteTaskShapeOrder accordingly
func (notetaskshape *NoteTaskShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteTaskShapes, stage.NoteTaskShape_stagedOrder, stage.NoteTaskShape_orderStaged, &stage.NoteTaskShapeOrder, stage.NoteTaskShapes_mapString, notetaskshape, order, notetaskshape.Name)
}

// Unstage removes notetaskshape off the model stage
func (notetaskshape *NoteTaskShape) Unstage(stage *Stage) *NoteTaskShape {
	__gong__unstage(stage.NoteTaskShapes, stage.NoteTaskShapes_mapString, notetaskshape, notetaskshape.Name)
	return notetaskshape
}

// UnstageVoid removes notetaskshape off the model stage
func (notetaskshape *NoteTaskShape) UnstageVoid(stage *Stage) {
	notetaskshape.Unstage(stage)
}

func (notetaskshape *NoteTaskShape) StageVoid(stage *Stage) {
	notetaskshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notetaskshape *NoteTaskShape) GetName() (res string) {
	if notetaskshape == nil {
		return ""
	}
	return notetaskshape.Name
}

// for satisfaction of GongStruct interface
func (notetaskshape *NoteTaskShape) SetName(name string) {
	notetaskshape.Name = name
}

// Stage puts noteviewshape to the model stage
func (noteviewshape *NoteViewShape) Stage(stage *Stage) *NoteViewShape {
	__gong__stage(stage.NoteViewShapes, stage.NoteViewShape_stagedOrder, stage.NoteViewShape_orderStaged, &stage.NoteViewShapeOrder, stage.NoteViewShapes_mapString, noteviewshape, noteviewshape.Name)
	return noteviewshape
}

// StagePreserveOrder puts noteviewshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteViewShapeOrder
// - update stage.NoteViewShapeOrder accordingly
func (noteviewshape *NoteViewShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteViewShapes, stage.NoteViewShape_stagedOrder, stage.NoteViewShape_orderStaged, &stage.NoteViewShapeOrder, stage.NoteViewShapes_mapString, noteviewshape, order, noteviewshape.Name)
}

// Unstage removes noteviewshape off the model stage
func (noteviewshape *NoteViewShape) Unstage(stage *Stage) *NoteViewShape {
	__gong__unstage(stage.NoteViewShapes, stage.NoteViewShapes_mapString, noteviewshape, noteviewshape.Name)
	return noteviewshape
}

// UnstageVoid removes noteviewshape off the model stage
func (noteviewshape *NoteViewShape) UnstageVoid(stage *Stage) {
	noteviewshape.Unstage(stage)
}

func (noteviewshape *NoteViewShape) StageVoid(stage *Stage) {
	noteviewshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteviewshape *NoteViewShape) GetName() (res string) {
	if noteviewshape == nil {
		return ""
	}
	return noteviewshape.Name
}

// for satisfaction of GongStruct interface
func (noteviewshape *NoteViewShape) SetName(name string) {
	noteviewshape.Name = name
}

// Stage puts requirement to the model stage
func (requirement *Requirement) Stage(stage *Stage) *Requirement {
	__gong__stage(stage.Requirements, stage.Requirement_stagedOrder, stage.Requirement_orderStaged, &stage.RequirementOrder, stage.Requirements_mapString, requirement, requirement.Name)
	return requirement
}

// StagePreserveOrder puts requirement to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RequirementOrder
// - update stage.RequirementOrder accordingly
func (requirement *Requirement) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Requirements, stage.Requirement_stagedOrder, stage.Requirement_orderStaged, &stage.RequirementOrder, stage.Requirements_mapString, requirement, order, requirement.Name)
}

// Unstage removes requirement off the model stage
func (requirement *Requirement) Unstage(stage *Stage) *Requirement {
	__gong__unstage(stage.Requirements, stage.Requirements_mapString, requirement, requirement.Name)
	return requirement
}

// UnstageVoid removes requirement off the model stage
func (requirement *Requirement) UnstageVoid(stage *Stage) {
	requirement.Unstage(stage)
}

func (requirement *Requirement) StageVoid(stage *Stage) {
	requirement.Stage(stage)
}

// for satisfaction of GongStruct interface
func (requirement *Requirement) GetName() (res string) {
	if requirement == nil {
		return ""
	}
	return requirement.Name
}

// for satisfaction of GongStruct interface
func (requirement *Requirement) SetName(name string) {
	requirement.Name = name
}

// Stage puts requirementconceptshape to the model stage
func (requirementconceptshape *RequirementConceptShape) Stage(stage *Stage) *RequirementConceptShape {
	__gong__stage(stage.RequirementConceptShapes, stage.RequirementConceptShape_stagedOrder, stage.RequirementConceptShape_orderStaged, &stage.RequirementConceptShapeOrder, stage.RequirementConceptShapes_mapString, requirementconceptshape, requirementconceptshape.Name)
	return requirementconceptshape
}

// StagePreserveOrder puts requirementconceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RequirementConceptShapeOrder
// - update stage.RequirementConceptShapeOrder accordingly
func (requirementconceptshape *RequirementConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.RequirementConceptShapes, stage.RequirementConceptShape_stagedOrder, stage.RequirementConceptShape_orderStaged, &stage.RequirementConceptShapeOrder, stage.RequirementConceptShapes_mapString, requirementconceptshape, order, requirementconceptshape.Name)
}

// Unstage removes requirementconceptshape off the model stage
func (requirementconceptshape *RequirementConceptShape) Unstage(stage *Stage) *RequirementConceptShape {
	__gong__unstage(stage.RequirementConceptShapes, stage.RequirementConceptShapes_mapString, requirementconceptshape, requirementconceptshape.Name)
	return requirementconceptshape
}

// UnstageVoid removes requirementconceptshape off the model stage
func (requirementconceptshape *RequirementConceptShape) UnstageVoid(stage *Stage) {
	requirementconceptshape.Unstage(stage)
}

func (requirementconceptshape *RequirementConceptShape) StageVoid(stage *Stage) {
	requirementconceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (requirementconceptshape *RequirementConceptShape) GetName() (res string) {
	if requirementconceptshape == nil {
		return ""
	}
	return requirementconceptshape.Name
}

// for satisfaction of GongStruct interface
func (requirementconceptshape *RequirementConceptShape) SetName(name string) {
	requirementconceptshape.Name = name
}

// Stage puts requirementconcernshape to the model stage
func (requirementconcernshape *RequirementConcernShape) Stage(stage *Stage) *RequirementConcernShape {
	__gong__stage(stage.RequirementConcernShapes, stage.RequirementConcernShape_stagedOrder, stage.RequirementConcernShape_orderStaged, &stage.RequirementConcernShapeOrder, stage.RequirementConcernShapes_mapString, requirementconcernshape, requirementconcernshape.Name)
	return requirementconcernshape
}

// StagePreserveOrder puts requirementconcernshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RequirementConcernShapeOrder
// - update stage.RequirementConcernShapeOrder accordingly
func (requirementconcernshape *RequirementConcernShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.RequirementConcernShapes, stage.RequirementConcernShape_stagedOrder, stage.RequirementConcernShape_orderStaged, &stage.RequirementConcernShapeOrder, stage.RequirementConcernShapes_mapString, requirementconcernshape, order, requirementconcernshape.Name)
}

// Unstage removes requirementconcernshape off the model stage
func (requirementconcernshape *RequirementConcernShape) Unstage(stage *Stage) *RequirementConcernShape {
	__gong__unstage(stage.RequirementConcernShapes, stage.RequirementConcernShapes_mapString, requirementconcernshape, requirementconcernshape.Name)
	return requirementconcernshape
}

// UnstageVoid removes requirementconcernshape off the model stage
func (requirementconcernshape *RequirementConcernShape) UnstageVoid(stage *Stage) {
	requirementconcernshape.Unstage(stage)
}

func (requirementconcernshape *RequirementConcernShape) StageVoid(stage *Stage) {
	requirementconcernshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (requirementconcernshape *RequirementConcernShape) GetName() (res string) {
	if requirementconcernshape == nil {
		return ""
	}
	return requirementconcernshape.Name
}

// for satisfaction of GongStruct interface
func (requirementconcernshape *RequirementConcernShape) SetName(name string) {
	requirementconcernshape.Name = name
}

// Stage puts requirementshape to the model stage
func (requirementshape *RequirementShape) Stage(stage *Stage) *RequirementShape {
	__gong__stage(stage.RequirementShapes, stage.RequirementShape_stagedOrder, stage.RequirementShape_orderStaged, &stage.RequirementShapeOrder, stage.RequirementShapes_mapString, requirementshape, requirementshape.Name)
	return requirementshape
}

// StagePreserveOrder puts requirementshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RequirementShapeOrder
// - update stage.RequirementShapeOrder accordingly
func (requirementshape *RequirementShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.RequirementShapes, stage.RequirementShape_stagedOrder, stage.RequirementShape_orderStaged, &stage.RequirementShapeOrder, stage.RequirementShapes_mapString, requirementshape, order, requirementshape.Name)
}

// Unstage removes requirementshape off the model stage
func (requirementshape *RequirementShape) Unstage(stage *Stage) *RequirementShape {
	__gong__unstage(stage.RequirementShapes, stage.RequirementShapes_mapString, requirementshape, requirementshape.Name)
	return requirementshape
}

// UnstageVoid removes requirementshape off the model stage
func (requirementshape *RequirementShape) UnstageVoid(stage *Stage) {
	requirementshape.Unstage(stage)
}

func (requirementshape *RequirementShape) StageVoid(stage *Stage) {
	requirementshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (requirementshape *RequirementShape) GetName() (res string) {
	if requirementshape == nil {
		return ""
	}
	return requirementshape.Name
}

// for satisfaction of GongStruct interface
func (requirementshape *RequirementShape) SetName(name string) {
	requirementshape.Name = name
}

// Stage puts requirementviewshape to the model stage
func (requirementviewshape *RequirementViewShape) Stage(stage *Stage) *RequirementViewShape {
	__gong__stage(stage.RequirementViewShapes, stage.RequirementViewShape_stagedOrder, stage.RequirementViewShape_orderStaged, &stage.RequirementViewShapeOrder, stage.RequirementViewShapes_mapString, requirementviewshape, requirementviewshape.Name)
	return requirementviewshape
}

// StagePreserveOrder puts requirementviewshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.RequirementViewShapeOrder
// - update stage.RequirementViewShapeOrder accordingly
func (requirementviewshape *RequirementViewShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.RequirementViewShapes, stage.RequirementViewShape_stagedOrder, stage.RequirementViewShape_orderStaged, &stage.RequirementViewShapeOrder, stage.RequirementViewShapes_mapString, requirementviewshape, order, requirementviewshape.Name)
}

// Unstage removes requirementviewshape off the model stage
func (requirementviewshape *RequirementViewShape) Unstage(stage *Stage) *RequirementViewShape {
	__gong__unstage(stage.RequirementViewShapes, stage.RequirementViewShapes_mapString, requirementviewshape, requirementviewshape.Name)
	return requirementviewshape
}

// UnstageVoid removes requirementviewshape off the model stage
func (requirementviewshape *RequirementViewShape) UnstageVoid(stage *Stage) {
	requirementviewshape.Unstage(stage)
}

func (requirementviewshape *RequirementViewShape) StageVoid(stage *Stage) {
	requirementviewshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (requirementviewshape *RequirementViewShape) GetName() (res string) {
	if requirementviewshape == nil {
		return ""
	}
	return requirementviewshape.Name
}

// for satisfaction of GongStruct interface
func (requirementviewshape *RequirementViewShape) SetName(name string) {
	requirementviewshape.Name = name
}

// Stage puts stakeholder to the model stage
func (stakeholder *Stakeholder) Stage(stage *Stage) *Stakeholder {
	__gong__stage(stage.Stakeholders, stage.Stakeholder_stagedOrder, stage.Stakeholder_orderStaged, &stage.StakeholderOrder, stage.Stakeholders_mapString, stakeholder, stakeholder.Name)
	return stakeholder
}

// StagePreserveOrder puts stakeholder to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StakeholderOrder
// - update stage.StakeholderOrder accordingly
func (stakeholder *Stakeholder) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Stakeholders, stage.Stakeholder_stagedOrder, stage.Stakeholder_orderStaged, &stage.StakeholderOrder, stage.Stakeholders_mapString, stakeholder, order, stakeholder.Name)
}

// Unstage removes stakeholder off the model stage
func (stakeholder *Stakeholder) Unstage(stage *Stage) *Stakeholder {
	__gong__unstage(stage.Stakeholders, stage.Stakeholders_mapString, stakeholder, stakeholder.Name)
	return stakeholder
}

// UnstageVoid removes stakeholder off the model stage
func (stakeholder *Stakeholder) UnstageVoid(stage *Stage) {
	stakeholder.Unstage(stage)
}

func (stakeholder *Stakeholder) StageVoid(stage *Stage) {
	stakeholder.Stage(stage)
}

// for satisfaction of GongStruct interface
func (stakeholder *Stakeholder) GetName() (res string) {
	if stakeholder == nil {
		return ""
	}
	return stakeholder.Name
}

// for satisfaction of GongStruct interface
func (stakeholder *Stakeholder) SetName(name string) {
	stakeholder.Name = name
}

// Stage puts stakeholdercompositionshape to the model stage
func (stakeholdercompositionshape *StakeholderCompositionShape) Stage(stage *Stage) *StakeholderCompositionShape {
	__gong__stage(stage.StakeholderCompositionShapes, stage.StakeholderCompositionShape_stagedOrder, stage.StakeholderCompositionShape_orderStaged, &stage.StakeholderCompositionShapeOrder, stage.StakeholderCompositionShapes_mapString, stakeholdercompositionshape, stakeholdercompositionshape.Name)
	return stakeholdercompositionshape
}

// StagePreserveOrder puts stakeholdercompositionshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StakeholderCompositionShapeOrder
// - update stage.StakeholderCompositionShapeOrder accordingly
func (stakeholdercompositionshape *StakeholderCompositionShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StakeholderCompositionShapes, stage.StakeholderCompositionShape_stagedOrder, stage.StakeholderCompositionShape_orderStaged, &stage.StakeholderCompositionShapeOrder, stage.StakeholderCompositionShapes_mapString, stakeholdercompositionshape, order, stakeholdercompositionshape.Name)
}

// Unstage removes stakeholdercompositionshape off the model stage
func (stakeholdercompositionshape *StakeholderCompositionShape) Unstage(stage *Stage) *StakeholderCompositionShape {
	__gong__unstage(stage.StakeholderCompositionShapes, stage.StakeholderCompositionShapes_mapString, stakeholdercompositionshape, stakeholdercompositionshape.Name)
	return stakeholdercompositionshape
}

// UnstageVoid removes stakeholdercompositionshape off the model stage
func (stakeholdercompositionshape *StakeholderCompositionShape) UnstageVoid(stage *Stage) {
	stakeholdercompositionshape.Unstage(stage)
}

func (stakeholdercompositionshape *StakeholderCompositionShape) StageVoid(stage *Stage) {
	stakeholdercompositionshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (stakeholdercompositionshape *StakeholderCompositionShape) GetName() (res string) {
	if stakeholdercompositionshape == nil {
		return ""
	}
	return stakeholdercompositionshape.Name
}

// for satisfaction of GongStruct interface
func (stakeholdercompositionshape *StakeholderCompositionShape) SetName(name string) {
	stakeholdercompositionshape.Name = name
}

// Stage puts stakeholderconcernshape to the model stage
func (stakeholderconcernshape *StakeholderConcernShape) Stage(stage *Stage) *StakeholderConcernShape {
	__gong__stage(stage.StakeholderConcernShapes, stage.StakeholderConcernShape_stagedOrder, stage.StakeholderConcernShape_orderStaged, &stage.StakeholderConcernShapeOrder, stage.StakeholderConcernShapes_mapString, stakeholderconcernshape, stakeholderconcernshape.Name)
	return stakeholderconcernshape
}

// StagePreserveOrder puts stakeholderconcernshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StakeholderConcernShapeOrder
// - update stage.StakeholderConcernShapeOrder accordingly
func (stakeholderconcernshape *StakeholderConcernShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StakeholderConcernShapes, stage.StakeholderConcernShape_stagedOrder, stage.StakeholderConcernShape_orderStaged, &stage.StakeholderConcernShapeOrder, stage.StakeholderConcernShapes_mapString, stakeholderconcernshape, order, stakeholderconcernshape.Name)
}

// Unstage removes stakeholderconcernshape off the model stage
func (stakeholderconcernshape *StakeholderConcernShape) Unstage(stage *Stage) *StakeholderConcernShape {
	__gong__unstage(stage.StakeholderConcernShapes, stage.StakeholderConcernShapes_mapString, stakeholderconcernshape, stakeholderconcernshape.Name)
	return stakeholderconcernshape
}

// UnstageVoid removes stakeholderconcernshape off the model stage
func (stakeholderconcernshape *StakeholderConcernShape) UnstageVoid(stage *Stage) {
	stakeholderconcernshape.Unstage(stage)
}

func (stakeholderconcernshape *StakeholderConcernShape) StageVoid(stage *Stage) {
	stakeholderconcernshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (stakeholderconcernshape *StakeholderConcernShape) GetName() (res string) {
	if stakeholderconcernshape == nil {
		return ""
	}
	return stakeholderconcernshape.Name
}

// for satisfaction of GongStruct interface
func (stakeholderconcernshape *StakeholderConcernShape) SetName(name string) {
	stakeholderconcernshape.Name = name
}

// Stage puts stakeholdershape to the model stage
func (stakeholdershape *StakeholderShape) Stage(stage *Stage) *StakeholderShape {
	__gong__stage(stage.StakeholderShapes, stage.StakeholderShape_stagedOrder, stage.StakeholderShape_orderStaged, &stage.StakeholderShapeOrder, stage.StakeholderShapes_mapString, stakeholdershape, stakeholdershape.Name)
	return stakeholdershape
}

// StagePreserveOrder puts stakeholdershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.StakeholderShapeOrder
// - update stage.StakeholderShapeOrder accordingly
func (stakeholdershape *StakeholderShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.StakeholderShapes, stage.StakeholderShape_stagedOrder, stage.StakeholderShape_orderStaged, &stage.StakeholderShapeOrder, stage.StakeholderShapes_mapString, stakeholdershape, order, stakeholdershape.Name)
}

// Unstage removes stakeholdershape off the model stage
func (stakeholdershape *StakeholderShape) Unstage(stage *Stage) *StakeholderShape {
	__gong__unstage(stage.StakeholderShapes, stage.StakeholderShapes_mapString, stakeholdershape, stakeholdershape.Name)
	return stakeholdershape
}

// UnstageVoid removes stakeholdershape off the model stage
func (stakeholdershape *StakeholderShape) UnstageVoid(stage *Stage) {
	stakeholdershape.Unstage(stage)
}

func (stakeholdershape *StakeholderShape) StageVoid(stage *Stage) {
	stakeholdershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (stakeholdershape *StakeholderShape) GetName() (res string) {
	if stakeholdershape == nil {
		return ""
	}
	return stakeholdershape.Name
}

// for satisfaction of GongStruct interface
func (stakeholdershape *StakeholderShape) SetName(name string) {
	stakeholdershape.Name = name
}

// Stage puts supportlevel to the model stage
func (supportlevel *SupportLevel) Stage(stage *Stage) *SupportLevel {
	__gong__stage(stage.SupportLevels, stage.SupportLevel_stagedOrder, stage.SupportLevel_orderStaged, &stage.SupportLevelOrder, stage.SupportLevels_mapString, supportlevel, supportlevel.Name)
	return supportlevel
}

// StagePreserveOrder puts supportlevel to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SupportLevelOrder
// - update stage.SupportLevelOrder accordingly
func (supportlevel *SupportLevel) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SupportLevels, stage.SupportLevel_stagedOrder, stage.SupportLevel_orderStaged, &stage.SupportLevelOrder, stage.SupportLevels_mapString, supportlevel, order, supportlevel.Name)
}

// Unstage removes supportlevel off the model stage
func (supportlevel *SupportLevel) Unstage(stage *Stage) *SupportLevel {
	__gong__unstage(stage.SupportLevels, stage.SupportLevels_mapString, supportlevel, supportlevel.Name)
	return supportlevel
}

// UnstageVoid removes supportlevel off the model stage
func (supportlevel *SupportLevel) UnstageVoid(stage *Stage) {
	supportlevel.Unstage(stage)
}

func (supportlevel *SupportLevel) StageVoid(stage *Stage) {
	supportlevel.Stage(stage)
}

// for satisfaction of GongStruct interface
func (supportlevel *SupportLevel) GetName() (res string) {
	if supportlevel == nil {
		return ""
	}
	return supportlevel.Name
}

// for satisfaction of GongStruct interface
func (supportlevel *SupportLevel) SetName(name string) {
	supportlevel.Name = name
}

// Stage puts tool to the model stage
func (tool *Tool) Stage(stage *Stage) *Tool {
	__gong__stage(stage.Tools, stage.Tool_stagedOrder, stage.Tool_orderStaged, &stage.ToolOrder, stage.Tools_mapString, tool, tool.Name)
	return tool
}

// StagePreserveOrder puts tool to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ToolOrder
// - update stage.ToolOrder accordingly
func (tool *Tool) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Tools, stage.Tool_stagedOrder, stage.Tool_orderStaged, &stage.ToolOrder, stage.Tools_mapString, tool, order, tool.Name)
}

// Unstage removes tool off the model stage
func (tool *Tool) Unstage(stage *Stage) *Tool {
	__gong__unstage(stage.Tools, stage.Tools_mapString, tool, tool.Name)
	return tool
}

// UnstageVoid removes tool off the model stage
func (tool *Tool) UnstageVoid(stage *Stage) {
	tool.Unstage(stage)
}

func (tool *Tool) StageVoid(stage *Stage) {
	tool.Stage(stage)
}

// for satisfaction of GongStruct interface
func (tool *Tool) GetName() (res string) {
	if tool == nil {
		return ""
	}
	return tool.Name
}

// for satisfaction of GongStruct interface
func (tool *Tool) SetName(name string) {
	tool.Name = name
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

// Stage puts viewconceptshape to the model stage
func (viewconceptshape *ViewConceptShape) Stage(stage *Stage) *ViewConceptShape {
	__gong__stage(stage.ViewConceptShapes, stage.ViewConceptShape_stagedOrder, stage.ViewConceptShape_orderStaged, &stage.ViewConceptShapeOrder, stage.ViewConceptShapes_mapString, viewconceptshape, viewconceptshape.Name)
	return viewconceptshape
}

// StagePreserveOrder puts viewconceptshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ViewConceptShapeOrder
// - update stage.ViewConceptShapeOrder accordingly
func (viewconceptshape *ViewConceptShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ViewConceptShapes, stage.ViewConceptShape_stagedOrder, stage.ViewConceptShape_orderStaged, &stage.ViewConceptShapeOrder, stage.ViewConceptShapes_mapString, viewconceptshape, order, viewconceptshape.Name)
}

// Unstage removes viewconceptshape off the model stage
func (viewconceptshape *ViewConceptShape) Unstage(stage *Stage) *ViewConceptShape {
	__gong__unstage(stage.ViewConceptShapes, stage.ViewConceptShapes_mapString, viewconceptshape, viewconceptshape.Name)
	return viewconceptshape
}

// UnstageVoid removes viewconceptshape off the model stage
func (viewconceptshape *ViewConceptShape) UnstageVoid(stage *Stage) {
	viewconceptshape.Unstage(stage)
}

func (viewconceptshape *ViewConceptShape) StageVoid(stage *Stage) {
	viewconceptshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (viewconceptshape *ViewConceptShape) GetName() (res string) {
	if viewconceptshape == nil {
		return ""
	}
	return viewconceptshape.Name
}

// for satisfaction of GongStruct interface
func (viewconceptshape *ViewConceptShape) SetName(name string) {
	viewconceptshape.Name = name
}

// Stage puts viewshape to the model stage
func (viewshape *ViewShape) Stage(stage *Stage) *ViewShape {
	__gong__stage(stage.ViewShapes, stage.ViewShape_stagedOrder, stage.ViewShape_orderStaged, &stage.ViewShapeOrder, stage.ViewShapes_mapString, viewshape, viewshape.Name)
	return viewshape
}

// StagePreserveOrder puts viewshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ViewShapeOrder
// - update stage.ViewShapeOrder accordingly
func (viewshape *ViewShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ViewShapes, stage.ViewShape_stagedOrder, stage.ViewShape_orderStaged, &stage.ViewShapeOrder, stage.ViewShapes_mapString, viewshape, order, viewshape.Name)
}

// Unstage removes viewshape off the model stage
func (viewshape *ViewShape) Unstage(stage *Stage) *ViewShape {
	__gong__unstage(stage.ViewShapes, stage.ViewShapes_mapString, viewshape, viewshape.Name)
	return viewshape
}

// UnstageVoid removes viewshape off the model stage
func (viewshape *ViewShape) UnstageVoid(stage *Stage) {
	viewshape.Unstage(stage)
}

func (viewshape *ViewShape) StageVoid(stage *Stage) {
	viewshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (viewshape *ViewShape) GetName() (res string) {
	if viewshape == nil {
		return ""
	}
	return viewshape.Name
}

// for satisfaction of GongStruct interface
func (viewshape *ViewShape) SetName(name string) {
	viewshape.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.AnalysisNeeds, &stage.AnalysisNeeds_mapString, &stage.AnalysisNeed_stagedOrder, &stage.AnalysisNeedOrder)

	__gong__resetStageType(&stage.Concepts, &stage.Concepts_mapString, &stage.Concept_stagedOrder, &stage.ConceptOrder)

	__gong__resetStageType(&stage.ConceptShapes, &stage.ConceptShapes_mapString, &stage.ConceptShape_stagedOrder, &stage.ConceptShapeOrder)

	__gong__resetStageType(&stage.Concerns, &stage.Concerns_mapString, &stage.Concern_stagedOrder, &stage.ConcernOrder)

	__gong__resetStageType(&stage.ConcernCompositionShapes, &stage.ConcernCompositionShapes_mapString, &stage.ConcernCompositionShape_stagedOrder, &stage.ConcernCompositionShapeOrder)

	__gong__resetStageType(&stage.ConcernInputShapes, &stage.ConcernInputShapes_mapString, &stage.ConcernInputShape_stagedOrder, &stage.ConcernInputShapeOrder)

	__gong__resetStageType(&stage.ConcernOutputShapes, &stage.ConcernOutputShapes_mapString, &stage.ConcernOutputShape_stagedOrder, &stage.ConcernOutputShapeOrder)

	__gong__resetStageType(&stage.ConcernShapes, &stage.ConcernShapes_mapString, &stage.ConcernShape_stagedOrder, &stage.ConcernShapeOrder)

	__gong__resetStageType(&stage.ControlPointShapes, &stage.ControlPointShapes_mapString, &stage.ControlPointShape_stagedOrder, &stage.ControlPointShapeOrder)

	__gong__resetStageType(&stage.Deliverables, &stage.Deliverables_mapString, &stage.Deliverable_stagedOrder, &stage.DeliverableOrder)

	__gong__resetStageType(&stage.DeliverableCompositionShapes, &stage.DeliverableCompositionShapes_mapString, &stage.DeliverableCompositionShape_stagedOrder, &stage.DeliverableCompositionShapeOrder)

	__gong__resetStageType(&stage.DeliverableConceptShapes, &stage.DeliverableConceptShapes_mapString, &stage.DeliverableConceptShape_stagedOrder, &stage.DeliverableConceptShapeOrder)

	__gong__resetStageType(&stage.DeliverableShapes, &stage.DeliverableShapes_mapString, &stage.DeliverableShape_stagedOrder, &stage.DeliverableShapeOrder)

	__gong__resetStageType(&stage.DeliverableViewShapes, &stage.DeliverableViewShapes_mapString, &stage.DeliverableViewShape_stagedOrder, &stage.DeliverableViewShapeOrder)

	__gong__resetStageType(&stage.Diagrams, &stage.Diagrams_mapString, &stage.Diagram_stagedOrder, &stage.DiagramOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.LibraryShapes, &stage.LibraryShapes_mapString, &stage.LibraryShape_stagedOrder, &stage.LibraryShapeOrder)

	__gong__resetStageType(&stage.Notes, &stage.Notes_mapString, &stage.Note_stagedOrder, &stage.NoteOrder)

	__gong__resetStageType(&stage.NoteConceptShapes, &stage.NoteConceptShapes_mapString, &stage.NoteConceptShape_stagedOrder, &stage.NoteConceptShapeOrder)

	__gong__resetStageType(&stage.NoteDeliverableShapes, &stage.NoteDeliverableShapes_mapString, &stage.NoteDeliverableShape_stagedOrder, &stage.NoteDeliverableShapeOrder)

	__gong__resetStageType(&stage.NoteShapes, &stage.NoteShapes_mapString, &stage.NoteShape_stagedOrder, &stage.NoteShapeOrder)

	__gong__resetStageType(&stage.NoteStakeholderShapes, &stage.NoteStakeholderShapes_mapString, &stage.NoteStakeholderShape_stagedOrder, &stage.NoteStakeholderShapeOrder)

	__gong__resetStageType(&stage.NoteTaskShapes, &stage.NoteTaskShapes_mapString, &stage.NoteTaskShape_stagedOrder, &stage.NoteTaskShapeOrder)

	__gong__resetStageType(&stage.NoteViewShapes, &stage.NoteViewShapes_mapString, &stage.NoteViewShape_stagedOrder, &stage.NoteViewShapeOrder)

	__gong__resetStageType(&stage.Requirements, &stage.Requirements_mapString, &stage.Requirement_stagedOrder, &stage.RequirementOrder)

	__gong__resetStageType(&stage.RequirementConceptShapes, &stage.RequirementConceptShapes_mapString, &stage.RequirementConceptShape_stagedOrder, &stage.RequirementConceptShapeOrder)

	__gong__resetStageType(&stage.RequirementConcernShapes, &stage.RequirementConcernShapes_mapString, &stage.RequirementConcernShape_stagedOrder, &stage.RequirementConcernShapeOrder)

	__gong__resetStageType(&stage.RequirementShapes, &stage.RequirementShapes_mapString, &stage.RequirementShape_stagedOrder, &stage.RequirementShapeOrder)

	__gong__resetStageType(&stage.RequirementViewShapes, &stage.RequirementViewShapes_mapString, &stage.RequirementViewShape_stagedOrder, &stage.RequirementViewShapeOrder)

	__gong__resetStageType(&stage.Stakeholders, &stage.Stakeholders_mapString, &stage.Stakeholder_stagedOrder, &stage.StakeholderOrder)

	__gong__resetStageType(&stage.StakeholderCompositionShapes, &stage.StakeholderCompositionShapes_mapString, &stage.StakeholderCompositionShape_stagedOrder, &stage.StakeholderCompositionShapeOrder)

	__gong__resetStageType(&stage.StakeholderConcernShapes, &stage.StakeholderConcernShapes_mapString, &stage.StakeholderConcernShape_stagedOrder, &stage.StakeholderConcernShapeOrder)

	__gong__resetStageType(&stage.StakeholderShapes, &stage.StakeholderShapes_mapString, &stage.StakeholderShape_stagedOrder, &stage.StakeholderShapeOrder)

	__gong__resetStageType(&stage.SupportLevels, &stage.SupportLevels_mapString, &stage.SupportLevel_stagedOrder, &stage.SupportLevelOrder)

	__gong__resetStageType(&stage.Tools, &stage.Tools_mapString, &stage.Tool_stagedOrder, &stage.ToolOrder)

	__gong__resetStageType(&stage.Views, &stage.Views_mapString, &stage.View_stagedOrder, &stage.ViewOrder)

	__gong__resetStageType(&stage.ViewConceptShapes, &stage.ViewConceptShapes_mapString, &stage.ViewConceptShape_stagedOrder, &stage.ViewConceptShapeOrder)

	__gong__resetStageType(&stage.ViewShapes, &stage.ViewShapes_mapString, &stage.ViewShape_stagedOrder, &stage.ViewShapeOrder)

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
	case *AnalysisNeed:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Concept:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Concern:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConcernCompositionShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConcernInputShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConcernOutputShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ConcernShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ControlPointShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Deliverable:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DeliverableCompositionShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DeliverableConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DeliverableShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DeliverableViewShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Diagram:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *LibraryShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Note:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteDeliverableShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteStakeholderShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteTaskShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteViewShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Requirement:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *RequirementConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *RequirementConcernShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *RequirementShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *RequirementViewShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Stakeholder:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StakeholderCompositionShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StakeholderConcernShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *StakeholderShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SupportLevel:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Tool:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *View:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ViewConceptShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ViewShape:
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
func (AnalysisNeed) GongGetAssociationName() any {
	return &AnalysisNeed{
	}
}

func (Concept) GongGetAssociationName() any {
	return &Concept{
			Tools: []*Tool{{Name: "Tools"}},
	}
}

func (ConceptShape) GongGetAssociationName() any {
	return &ConceptShape{
			Concept: &Concept{Name: "Concept"},
	}
}

func (Concern) GongGetAssociationName() any {
	return &Concern{
			SubConcerns: []*Concern{{Name: "SubConcerns"}},
			Inputs: []*Deliverable{{Name: "Inputs"}},
			Outputs: []*Deliverable{{Name: "Outputs"}},
	}
}

func (ConcernCompositionShape) GongGetAssociationName() any {
	return &ConcernCompositionShape{
			Concern: &Concern{Name: "Concern"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (ConcernInputShape) GongGetAssociationName() any {
	return &ConcernInputShape{
			Deliverable: &Deliverable{Name: "Deliverable"},
			Concern: &Concern{Name: "Concern"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (ConcernOutputShape) GongGetAssociationName() any {
	return &ConcernOutputShape{
			Concern: &Concern{Name: "Concern"},
			Deliverable: &Deliverable{Name: "Deliverable"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (ConcernShape) GongGetAssociationName() any {
	return &ConcernShape{
			Concern: &Concern{Name: "Concern"},
	}
}

func (ControlPointShape) GongGetAssociationName() any {
	return &ControlPointShape{
	}
}

func (Deliverable) GongGetAssociationName() any {
	return &Deliverable{
			SubDeliverables: []*Deliverable{{Name: "SubDeliverables"}},
			Views: []*View{{Name: "Views"}},
			Concepts: []*Concept{{Name: "Concepts"}},
	}
}

func (DeliverableCompositionShape) GongGetAssociationName() any {
	return &DeliverableCompositionShape{
			Deliverable: &Deliverable{Name: "Deliverable"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (DeliverableConceptShape) GongGetAssociationName() any {
	return &DeliverableConceptShape{
			Deliverable: &Deliverable{Name: "Deliverable"},
			Concept: &Concept{Name: "Concept"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (DeliverableShape) GongGetAssociationName() any {
	return &DeliverableShape{
			Deliverable: &Deliverable{Name: "Deliverable"},
	}
}

func (DeliverableViewShape) GongGetAssociationName() any {
	return &DeliverableViewShape{
			Deliverable: &Deliverable{Name: "Deliverable"},
			View: &View{Name: "View"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (Diagram) GongGetAssociationName() any {
	return &Diagram{
			ConcernsWhoseRequirementsNodeIsExpanded: []*Concern{{Name: "ConcernsWhoseRequirementsNodeIsExpanded"}},
			Deliverable_Shapes: []*DeliverableShape{{Name: "Deliverable_Shapes"}},
			DeliverablesWhoseNodeIsExpanded: []*Deliverable{{Name: "DeliverablesWhoseNodeIsExpanded"}},
			DeliverablesWhoseViewsNodeIsExpanded: []*Deliverable{{Name: "DeliverablesWhoseViewsNodeIsExpanded"}},
			DeliverablesWhoseConceptsNodeIsExpanded: []*Deliverable{{Name: "DeliverablesWhoseConceptsNodeIsExpanded"}},
			DeliverableComposition_Shapes: []*DeliverableCompositionShape{{Name: "DeliverableComposition_Shapes"}},
			Concern_Shapes: []*ConcernShape{{Name: "Concern_Shapes"}},
			ConcernsWhoseNodeIsExpanded: []*Concern{{Name: "ConcernsWhoseNodeIsExpanded"}},
			ConcernsWhoseInputNodeIsExpanded: []*Concern{{Name: "ConcernsWhoseInputNodeIsExpanded"}},
			ConcernsWhoseStakeholderNodeIsExpanded: []*Concern{{Name: "ConcernsWhoseStakeholderNodeIsExpanded"}},
			ConcernssWhoseOutputNodeIsExpanded: []*Concern{{Name: "ConcernssWhoseOutputNodeIsExpanded"}},
			ConcernComposition_Shapes: []*ConcernCompositionShape{{Name: "ConcernComposition_Shapes"}},
			ConcernInputShapes: []*ConcernInputShape{{Name: "ConcernInputShapes"}},
			ConcernOutputShapes: []*ConcernOutputShape{{Name: "ConcernOutputShapes"}},
			Note_Shapes: []*NoteShape{{Name: "Note_Shapes"}},
			NotesWhoseNodeIsExpanded: []*Note{{Name: "NotesWhoseNodeIsExpanded"}},
			NoteDeliverableShapes: []*NoteDeliverableShape{{Name: "NoteDeliverableShapes"}},
			NoteTaskShapes: []*NoteTaskShape{{Name: "NoteTaskShapes"}},
			NoteResourceShapes: []*NoteStakeholderShape{{Name: "NoteResourceShapes"}},
			NoteViewShapes: []*NoteViewShape{{Name: "NoteViewShapes"}},
			NoteConceptShapes: []*NoteConceptShape{{Name: "NoteConceptShapes"}},
			Stakeholder_Shapes: []*StakeholderShape{{Name: "Stakeholder_Shapes"}},
			ResourcesWhoseNodeIsExpanded: []*Stakeholder{{Name: "ResourcesWhoseNodeIsExpanded"}},
			ResourceComposition_Shapes: []*StakeholderCompositionShape{{Name: "ResourceComposition_Shapes"}},
			StakeholderConcernShapes: []*StakeholderConcernShape{{Name: "StakeholderConcernShapes"}},
			Requirement_Shapes: []*RequirementShape{{Name: "Requirement_Shapes"}},
			RequirementsWhoseNodeIsExpanded: []*Requirement{{Name: "RequirementsWhoseNodeIsExpanded"}},
			RequirementsWhoseConcernsNodeIsExpanded: []*Requirement{{Name: "RequirementsWhoseConcernsNodeIsExpanded"}},
			RequirementsWhoseViewsNodeIsExpanded: []*Requirement{{Name: "RequirementsWhoseViewsNodeIsExpanded"}},
			RequirementsWhoseConceptsNodeIsExpanded: []*Requirement{{Name: "RequirementsWhoseConceptsNodeIsExpanded"}},
			RequirementConcernShapes: []*RequirementConcernShape{{Name: "RequirementConcernShapes"}},
			RequirementViewShapes: []*RequirementViewShape{{Name: "RequirementViewShapes"}},
			RequirementConceptShapes: []*RequirementConceptShape{{Name: "RequirementConceptShapes"}},
			View_Shapes: []*ViewShape{{Name: "View_Shapes"}},
			ViewsWhoseNodeIsExpanded: []*View{{Name: "ViewsWhoseNodeIsExpanded"}},
			ViewsWhoseDeliverablesNodeIsExpanded: []*View{{Name: "ViewsWhoseDeliverablesNodeIsExpanded"}},
			ViewsWhoseConceptsNodeIsExpanded: []*View{{Name: "ViewsWhoseConceptsNodeIsExpanded"}},
			ViewsWhoseRequirementsNodeIsExpanded: []*View{{Name: "ViewsWhoseRequirementsNodeIsExpanded"}},
			ViewsWhoseNotesNodeIsExpanded: []*View{{Name: "ViewsWhoseNotesNodeIsExpanded"}},
			DeliverableViewShapes: []*DeliverableViewShape{{Name: "DeliverableViewShapes"}},
			ViewConceptShapes: []*ViewConceptShape{{Name: "ViewConceptShapes"}},
			Concept_Shapes: []*ConceptShape{{Name: "Concept_Shapes"}},
			ConceptsWhoseNodeIsExpanded: []*Concept{{Name: "ConceptsWhoseNodeIsExpanded"}},
			ConceptsWhoseViewsNodeIsExpanded: []*Concept{{Name: "ConceptsWhoseViewsNodeIsExpanded"}},
			ConceptsWhoseDeliverablesNodeIsExpanded: []*Concept{{Name: "ConceptsWhoseDeliverablesNodeIsExpanded"}},
			ConceptsWhoseRequirementsNodeIsExpanded: []*Concept{{Name: "ConceptsWhoseRequirementsNodeIsExpanded"}},
			ConceptsWhoseNotesNodeIsExpanded: []*Concept{{Name: "ConceptsWhoseNotesNodeIsExpanded"}},
			DeliverableConceptShapes: []*DeliverableConceptShape{{Name: "DeliverableConceptShapes"}},
			Library_Shapes: []*LibraryShape{{Name: "Library_Shapes"}},
			LibrariesWhoseNodeIsExpanded: []*Library{{Name: "LibrariesWhoseNodeIsExpanded"}},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			RootDeliverables: []*Deliverable{{Name: "RootDeliverables"}},
			RootConcerns: []*Concern{{Name: "RootConcerns"}},
			RootStakeholders: []*Stakeholder{{Name: "RootStakeholders"}},
			RootRequirements: []*Requirement{{Name: "RootRequirements"}},
			RootViews: []*View{{Name: "RootViews"}},
			RootConcepts: []*Concept{{Name: "RootConcepts"}},
			AnalysisNeeds: []*AnalysisNeed{{Name: "AnalysisNeeds"}},
			Notes: []*Note{{Name: "Notes"}},
			Diagrams: []*Diagram{{Name: "Diagrams"}},
			SubLibraries: []*Library{{Name: "SubLibraries"}},
	}
}

func (LibraryShape) GongGetAssociationName() any {
	return &LibraryShape{
			Library: &Library{Name: "Library"},
	}
}

func (Note) GongGetAssociationName() any {
	return &Note{
			Deliverables: []*Deliverable{{Name: "Deliverables"}},
			Tasks: []*Concern{{Name: "Tasks"}},
			Resources: []*Stakeholder{{Name: "Resources"}},
			Views: []*View{{Name: "Views"}},
			Concepts: []*Concept{{Name: "Concepts"}},
	}
}

func (NoteConceptShape) GongGetAssociationName() any {
	return &NoteConceptShape{
			Note: &Note{Name: "Note"},
			Concept: &Concept{Name: "Concept"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (NoteDeliverableShape) GongGetAssociationName() any {
	return &NoteDeliverableShape{
			Note: &Note{Name: "Note"},
			Deliverable: &Deliverable{Name: "Deliverable"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (NoteShape) GongGetAssociationName() any {
	return &NoteShape{
			Note: &Note{Name: "Note"},
	}
}

func (NoteStakeholderShape) GongGetAssociationName() any {
	return &NoteStakeholderShape{
			Note: &Note{Name: "Note"},
			Stakeholder: &Stakeholder{Name: "Stakeholder"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (NoteTaskShape) GongGetAssociationName() any {
	return &NoteTaskShape{
			Note: &Note{Name: "Note"},
			Task: &Concern{Name: "Task"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (NoteViewShape) GongGetAssociationName() any {
	return &NoteViewShape{
			Note: &Note{Name: "Note"},
			View: &View{Name: "View"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (Requirement) GongGetAssociationName() any {
	return &Requirement{
			SupportLevels: []*SupportLevel{{Name: "SupportLevels"}},
			Concerns: []*Concern{{Name: "Concerns"}},
			Views: []*View{{Name: "Views"}},
			Concepts: []*Concept{{Name: "Concepts"}},
	}
}

func (RequirementConceptShape) GongGetAssociationName() any {
	return &RequirementConceptShape{
			Requirement: &Requirement{Name: "Requirement"},
			Concept: &Concept{Name: "Concept"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (RequirementConcernShape) GongGetAssociationName() any {
	return &RequirementConcernShape{
			Requirement: &Requirement{Name: "Requirement"},
			Concern: &Concern{Name: "Concern"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (RequirementShape) GongGetAssociationName() any {
	return &RequirementShape{
			Requirement: &Requirement{Name: "Requirement"},
	}
}

func (RequirementViewShape) GongGetAssociationName() any {
	return &RequirementViewShape{
			Requirement: &Requirement{Name: "Requirement"},
			View: &View{Name: "View"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (Stakeholder) GongGetAssociationName() any {
	return &Stakeholder{
			Concerns: []*Concern{{Name: "Concerns"}},
			SubStakeholders: []*Stakeholder{{Name: "SubStakeholders"}},
	}
}

func (StakeholderCompositionShape) GongGetAssociationName() any {
	return &StakeholderCompositionShape{
			Stakeholder: &Stakeholder{Name: "Stakeholder"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (StakeholderConcernShape) GongGetAssociationName() any {
	return &StakeholderConcernShape{
			Stakeholder: &Stakeholder{Name: "Stakeholder"},
			Concern: &Concern{Name: "Concern"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (StakeholderShape) GongGetAssociationName() any {
	return &StakeholderShape{
			Stakeholder: &Stakeholder{Name: "Stakeholder"},
	}
}

func (SupportLevel) GongGetAssociationName() any {
	return &SupportLevel{
			Tool: &Tool{Name: "Tool"},
	}
}

func (Tool) GongGetAssociationName() any {
	return &Tool{
	}
}

func (View) GongGetAssociationName() any {
	return &View{
			Concepts: []*Concept{{Name: "Concepts"}},
	}
}

func (ViewConceptShape) GongGetAssociationName() any {
	return &ViewConceptShape{
			View: &View{Name: "View"},
			Concept: &Concept{Name: "Concept"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (ViewShape) GongGetAssociationName() any {
	return &ViewShape{
			View: &View{Name: "View"},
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
	// reverse maps of direct associations of AnalysisNeed
	case AnalysisNeed:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Concept
	case Concept:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ConceptShape
	case ConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Concept":
			res := make(map[*Concept][]*ConceptShape)
			for conceptshape := range stage.ConceptShapes {
				if conceptshape.Concept != nil {
					concept_ := conceptshape.Concept
					var conceptshapes []*ConceptShape
					_, ok := res[concept_]
					if ok {
						conceptshapes = res[concept_]
					} else {
						conceptshapes = make([]*ConceptShape, 0)
					}
					conceptshapes = append(conceptshapes, conceptshape)
					res[concept_] = conceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Concern
	case Concern:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ConcernCompositionShape
	case ConcernCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Concern":
			res := make(map[*Concern][]*ConcernCompositionShape)
			for concerncompositionshape := range stage.ConcernCompositionShapes {
				if concerncompositionshape.Concern != nil {
					concern_ := concerncompositionshape.Concern
					var concerncompositionshapes []*ConcernCompositionShape
					_, ok := res[concern_]
					if ok {
						concerncompositionshapes = res[concern_]
					} else {
						concerncompositionshapes = make([]*ConcernCompositionShape, 0)
					}
					concerncompositionshapes = append(concerncompositionshapes, concerncompositionshape)
					res[concern_] = concerncompositionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernInputShape
	case ConcernInputShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverable":
			res := make(map[*Deliverable][]*ConcernInputShape)
			for concerninputshape := range stage.ConcernInputShapes {
				if concerninputshape.Deliverable != nil {
					deliverable_ := concerninputshape.Deliverable
					var concerninputshapes []*ConcernInputShape
					_, ok := res[deliverable_]
					if ok {
						concerninputshapes = res[deliverable_]
					} else {
						concerninputshapes = make([]*ConcernInputShape, 0)
					}
					concerninputshapes = append(concerninputshapes, concerninputshape)
					res[deliverable_] = concerninputshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concern":
			res := make(map[*Concern][]*ConcernInputShape)
			for concerninputshape := range stage.ConcernInputShapes {
				if concerninputshape.Concern != nil {
					concern_ := concerninputshape.Concern
					var concerninputshapes []*ConcernInputShape
					_, ok := res[concern_]
					if ok {
						concerninputshapes = res[concern_]
					} else {
						concerninputshapes = make([]*ConcernInputShape, 0)
					}
					concerninputshapes = append(concerninputshapes, concerninputshape)
					res[concern_] = concerninputshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernOutputShape
	case ConcernOutputShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Concern":
			res := make(map[*Concern][]*ConcernOutputShape)
			for concernoutputshape := range stage.ConcernOutputShapes {
				if concernoutputshape.Concern != nil {
					concern_ := concernoutputshape.Concern
					var concernoutputshapes []*ConcernOutputShape
					_, ok := res[concern_]
					if ok {
						concernoutputshapes = res[concern_]
					} else {
						concernoutputshapes = make([]*ConcernOutputShape, 0)
					}
					concernoutputshapes = append(concernoutputshapes, concernoutputshape)
					res[concern_] = concernoutputshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Deliverable":
			res := make(map[*Deliverable][]*ConcernOutputShape)
			for concernoutputshape := range stage.ConcernOutputShapes {
				if concernoutputshape.Deliverable != nil {
					deliverable_ := concernoutputshape.Deliverable
					var concernoutputshapes []*ConcernOutputShape
					_, ok := res[deliverable_]
					if ok {
						concernoutputshapes = res[deliverable_]
					} else {
						concernoutputshapes = make([]*ConcernOutputShape, 0)
					}
					concernoutputshapes = append(concernoutputshapes, concernoutputshape)
					res[deliverable_] = concernoutputshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernShape
	case ConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Concern":
			res := make(map[*Concern][]*ConcernShape)
			for concernshape := range stage.ConcernShapes {
				if concernshape.Concern != nil {
					concern_ := concernshape.Concern
					var concernshapes []*ConcernShape
					_, ok := res[concern_]
					if ok {
						concernshapes = res[concern_]
					} else {
						concernshapes = make([]*ConcernShape, 0)
					}
					concernshapes = append(concernshapes, concernshape)
					res[concern_] = concernshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Deliverable
	case Deliverable:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DeliverableCompositionShape
	case DeliverableCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverable":
			res := make(map[*Deliverable][]*DeliverableCompositionShape)
			for deliverablecompositionshape := range stage.DeliverableCompositionShapes {
				if deliverablecompositionshape.Deliverable != nil {
					deliverable_ := deliverablecompositionshape.Deliverable
					var deliverablecompositionshapes []*DeliverableCompositionShape
					_, ok := res[deliverable_]
					if ok {
						deliverablecompositionshapes = res[deliverable_]
					} else {
						deliverablecompositionshapes = make([]*DeliverableCompositionShape, 0)
					}
					deliverablecompositionshapes = append(deliverablecompositionshapes, deliverablecompositionshape)
					res[deliverable_] = deliverablecompositionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableConceptShape
	case DeliverableConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverable":
			res := make(map[*Deliverable][]*DeliverableConceptShape)
			for deliverableconceptshape := range stage.DeliverableConceptShapes {
				if deliverableconceptshape.Deliverable != nil {
					deliverable_ := deliverableconceptshape.Deliverable
					var deliverableconceptshapes []*DeliverableConceptShape
					_, ok := res[deliverable_]
					if ok {
						deliverableconceptshapes = res[deliverable_]
					} else {
						deliverableconceptshapes = make([]*DeliverableConceptShape, 0)
					}
					deliverableconceptshapes = append(deliverableconceptshapes, deliverableconceptshape)
					res[deliverable_] = deliverableconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concept":
			res := make(map[*Concept][]*DeliverableConceptShape)
			for deliverableconceptshape := range stage.DeliverableConceptShapes {
				if deliverableconceptshape.Concept != nil {
					concept_ := deliverableconceptshape.Concept
					var deliverableconceptshapes []*DeliverableConceptShape
					_, ok := res[concept_]
					if ok {
						deliverableconceptshapes = res[concept_]
					} else {
						deliverableconceptshapes = make([]*DeliverableConceptShape, 0)
					}
					deliverableconceptshapes = append(deliverableconceptshapes, deliverableconceptshape)
					res[concept_] = deliverableconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableShape
	case DeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverable":
			res := make(map[*Deliverable][]*DeliverableShape)
			for deliverableshape := range stage.DeliverableShapes {
				if deliverableshape.Deliverable != nil {
					deliverable_ := deliverableshape.Deliverable
					var deliverableshapes []*DeliverableShape
					_, ok := res[deliverable_]
					if ok {
						deliverableshapes = res[deliverable_]
					} else {
						deliverableshapes = make([]*DeliverableShape, 0)
					}
					deliverableshapes = append(deliverableshapes, deliverableshape)
					res[deliverable_] = deliverableshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableViewShape
	case DeliverableViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverable":
			res := make(map[*Deliverable][]*DeliverableViewShape)
			for deliverableviewshape := range stage.DeliverableViewShapes {
				if deliverableviewshape.Deliverable != nil {
					deliverable_ := deliverableviewshape.Deliverable
					var deliverableviewshapes []*DeliverableViewShape
					_, ok := res[deliverable_]
					if ok {
						deliverableviewshapes = res[deliverable_]
					} else {
						deliverableviewshapes = make([]*DeliverableViewShape, 0)
					}
					deliverableviewshapes = append(deliverableviewshapes, deliverableviewshape)
					res[deliverable_] = deliverableviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "View":
			res := make(map[*View][]*DeliverableViewShape)
			for deliverableviewshape := range stage.DeliverableViewShapes {
				if deliverableviewshape.View != nil {
					view_ := deliverableviewshape.View
					var deliverableviewshapes []*DeliverableViewShape
					_, ok := res[view_]
					if ok {
						deliverableviewshapes = res[view_]
					} else {
						deliverableviewshapes = make([]*DeliverableViewShape, 0)
					}
					deliverableviewshapes = append(deliverableviewshapes, deliverableviewshape)
					res[view_] = deliverableviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Diagram
	case Diagram:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LibraryShape
	case LibraryShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Library":
			res := make(map[*Library][]*LibraryShape)
			for libraryshape := range stage.LibraryShapes {
				if libraryshape.Library != nil {
					library_ := libraryshape.Library
					var libraryshapes []*LibraryShape
					_, ok := res[library_]
					if ok {
						libraryshapes = res[library_]
					} else {
						libraryshapes = make([]*LibraryShape, 0)
					}
					libraryshapes = append(libraryshapes, libraryshape)
					res[library_] = libraryshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteConceptShape
	case NoteConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteConceptShape)
			for noteconceptshape := range stage.NoteConceptShapes {
				if noteconceptshape.Note != nil {
					note_ := noteconceptshape.Note
					var noteconceptshapes []*NoteConceptShape
					_, ok := res[note_]
					if ok {
						noteconceptshapes = res[note_]
					} else {
						noteconceptshapes = make([]*NoteConceptShape, 0)
					}
					noteconceptshapes = append(noteconceptshapes, noteconceptshape)
					res[note_] = noteconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concept":
			res := make(map[*Concept][]*NoteConceptShape)
			for noteconceptshape := range stage.NoteConceptShapes {
				if noteconceptshape.Concept != nil {
					concept_ := noteconceptshape.Concept
					var noteconceptshapes []*NoteConceptShape
					_, ok := res[concept_]
					if ok {
						noteconceptshapes = res[concept_]
					} else {
						noteconceptshapes = make([]*NoteConceptShape, 0)
					}
					noteconceptshapes = append(noteconceptshapes, noteconceptshape)
					res[concept_] = noteconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteDeliverableShape
	case NoteDeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteDeliverableShape)
			for notedeliverableshape := range stage.NoteDeliverableShapes {
				if notedeliverableshape.Note != nil {
					note_ := notedeliverableshape.Note
					var notedeliverableshapes []*NoteDeliverableShape
					_, ok := res[note_]
					if ok {
						notedeliverableshapes = res[note_]
					} else {
						notedeliverableshapes = make([]*NoteDeliverableShape, 0)
					}
					notedeliverableshapes = append(notedeliverableshapes, notedeliverableshape)
					res[note_] = notedeliverableshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Deliverable":
			res := make(map[*Deliverable][]*NoteDeliverableShape)
			for notedeliverableshape := range stage.NoteDeliverableShapes {
				if notedeliverableshape.Deliverable != nil {
					deliverable_ := notedeliverableshape.Deliverable
					var notedeliverableshapes []*NoteDeliverableShape
					_, ok := res[deliverable_]
					if ok {
						notedeliverableshapes = res[deliverable_]
					} else {
						notedeliverableshapes = make([]*NoteDeliverableShape, 0)
					}
					notedeliverableshapes = append(notedeliverableshapes, notedeliverableshape)
					res[deliverable_] = notedeliverableshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteShape)
			for noteshape := range stage.NoteShapes {
				if noteshape.Note != nil {
					note_ := noteshape.Note
					var noteshapes []*NoteShape
					_, ok := res[note_]
					if ok {
						noteshapes = res[note_]
					} else {
						noteshapes = make([]*NoteShape, 0)
					}
					noteshapes = append(noteshapes, noteshape)
					res[note_] = noteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteStakeholderShape
	case NoteStakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteStakeholderShape)
			for notestakeholdershape := range stage.NoteStakeholderShapes {
				if notestakeholdershape.Note != nil {
					note_ := notestakeholdershape.Note
					var notestakeholdershapes []*NoteStakeholderShape
					_, ok := res[note_]
					if ok {
						notestakeholdershapes = res[note_]
					} else {
						notestakeholdershapes = make([]*NoteStakeholderShape, 0)
					}
					notestakeholdershapes = append(notestakeholdershapes, notestakeholdershape)
					res[note_] = notestakeholdershapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Stakeholder":
			res := make(map[*Stakeholder][]*NoteStakeholderShape)
			for notestakeholdershape := range stage.NoteStakeholderShapes {
				if notestakeholdershape.Stakeholder != nil {
					stakeholder_ := notestakeholdershape.Stakeholder
					var notestakeholdershapes []*NoteStakeholderShape
					_, ok := res[stakeholder_]
					if ok {
						notestakeholdershapes = res[stakeholder_]
					} else {
						notestakeholdershapes = make([]*NoteStakeholderShape, 0)
					}
					notestakeholdershapes = append(notestakeholdershapes, notestakeholdershape)
					res[stakeholder_] = notestakeholdershapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteTaskShape
	case NoteTaskShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteTaskShape)
			for notetaskshape := range stage.NoteTaskShapes {
				if notetaskshape.Note != nil {
					note_ := notetaskshape.Note
					var notetaskshapes []*NoteTaskShape
					_, ok := res[note_]
					if ok {
						notetaskshapes = res[note_]
					} else {
						notetaskshapes = make([]*NoteTaskShape, 0)
					}
					notetaskshapes = append(notetaskshapes, notetaskshape)
					res[note_] = notetaskshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Task":
			res := make(map[*Concern][]*NoteTaskShape)
			for notetaskshape := range stage.NoteTaskShapes {
				if notetaskshape.Task != nil {
					concern_ := notetaskshape.Task
					var notetaskshapes []*NoteTaskShape
					_, ok := res[concern_]
					if ok {
						notetaskshapes = res[concern_]
					} else {
						notetaskshapes = make([]*NoteTaskShape, 0)
					}
					notetaskshapes = append(notetaskshapes, notetaskshape)
					res[concern_] = notetaskshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteViewShape
	case NoteViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteViewShape)
			for noteviewshape := range stage.NoteViewShapes {
				if noteviewshape.Note != nil {
					note_ := noteviewshape.Note
					var noteviewshapes []*NoteViewShape
					_, ok := res[note_]
					if ok {
						noteviewshapes = res[note_]
					} else {
						noteviewshapes = make([]*NoteViewShape, 0)
					}
					noteviewshapes = append(noteviewshapes, noteviewshape)
					res[note_] = noteviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "View":
			res := make(map[*View][]*NoteViewShape)
			for noteviewshape := range stage.NoteViewShapes {
				if noteviewshape.View != nil {
					view_ := noteviewshape.View
					var noteviewshapes []*NoteViewShape
					_, ok := res[view_]
					if ok {
						noteviewshapes = res[view_]
					} else {
						noteviewshapes = make([]*NoteViewShape, 0)
					}
					noteviewshapes = append(noteviewshapes, noteviewshape)
					res[view_] = noteviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Requirement
	case Requirement:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of RequirementConceptShape
	case RequirementConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Requirement":
			res := make(map[*Requirement][]*RequirementConceptShape)
			for requirementconceptshape := range stage.RequirementConceptShapes {
				if requirementconceptshape.Requirement != nil {
					requirement_ := requirementconceptshape.Requirement
					var requirementconceptshapes []*RequirementConceptShape
					_, ok := res[requirement_]
					if ok {
						requirementconceptshapes = res[requirement_]
					} else {
						requirementconceptshapes = make([]*RequirementConceptShape, 0)
					}
					requirementconceptshapes = append(requirementconceptshapes, requirementconceptshape)
					res[requirement_] = requirementconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concept":
			res := make(map[*Concept][]*RequirementConceptShape)
			for requirementconceptshape := range stage.RequirementConceptShapes {
				if requirementconceptshape.Concept != nil {
					concept_ := requirementconceptshape.Concept
					var requirementconceptshapes []*RequirementConceptShape
					_, ok := res[concept_]
					if ok {
						requirementconceptshapes = res[concept_]
					} else {
						requirementconceptshapes = make([]*RequirementConceptShape, 0)
					}
					requirementconceptshapes = append(requirementconceptshapes, requirementconceptshape)
					res[concept_] = requirementconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementConcernShape
	case RequirementConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Requirement":
			res := make(map[*Requirement][]*RequirementConcernShape)
			for requirementconcernshape := range stage.RequirementConcernShapes {
				if requirementconcernshape.Requirement != nil {
					requirement_ := requirementconcernshape.Requirement
					var requirementconcernshapes []*RequirementConcernShape
					_, ok := res[requirement_]
					if ok {
						requirementconcernshapes = res[requirement_]
					} else {
						requirementconcernshapes = make([]*RequirementConcernShape, 0)
					}
					requirementconcernshapes = append(requirementconcernshapes, requirementconcernshape)
					res[requirement_] = requirementconcernshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concern":
			res := make(map[*Concern][]*RequirementConcernShape)
			for requirementconcernshape := range stage.RequirementConcernShapes {
				if requirementconcernshape.Concern != nil {
					concern_ := requirementconcernshape.Concern
					var requirementconcernshapes []*RequirementConcernShape
					_, ok := res[concern_]
					if ok {
						requirementconcernshapes = res[concern_]
					} else {
						requirementconcernshapes = make([]*RequirementConcernShape, 0)
					}
					requirementconcernshapes = append(requirementconcernshapes, requirementconcernshape)
					res[concern_] = requirementconcernshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementShape
	case RequirementShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Requirement":
			res := make(map[*Requirement][]*RequirementShape)
			for requirementshape := range stage.RequirementShapes {
				if requirementshape.Requirement != nil {
					requirement_ := requirementshape.Requirement
					var requirementshapes []*RequirementShape
					_, ok := res[requirement_]
					if ok {
						requirementshapes = res[requirement_]
					} else {
						requirementshapes = make([]*RequirementShape, 0)
					}
					requirementshapes = append(requirementshapes, requirementshape)
					res[requirement_] = requirementshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementViewShape
	case RequirementViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Requirement":
			res := make(map[*Requirement][]*RequirementViewShape)
			for requirementviewshape := range stage.RequirementViewShapes {
				if requirementviewshape.Requirement != nil {
					requirement_ := requirementviewshape.Requirement
					var requirementviewshapes []*RequirementViewShape
					_, ok := res[requirement_]
					if ok {
						requirementviewshapes = res[requirement_]
					} else {
						requirementviewshapes = make([]*RequirementViewShape, 0)
					}
					requirementviewshapes = append(requirementviewshapes, requirementviewshape)
					res[requirement_] = requirementviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "View":
			res := make(map[*View][]*RequirementViewShape)
			for requirementviewshape := range stage.RequirementViewShapes {
				if requirementviewshape.View != nil {
					view_ := requirementviewshape.View
					var requirementviewshapes []*RequirementViewShape
					_, ok := res[view_]
					if ok {
						requirementviewshapes = res[view_]
					} else {
						requirementviewshapes = make([]*RequirementViewShape, 0)
					}
					requirementviewshapes = append(requirementviewshapes, requirementviewshape)
					res[view_] = requirementviewshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Stakeholder
	case Stakeholder:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of StakeholderCompositionShape
	case StakeholderCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Stakeholder":
			res := make(map[*Stakeholder][]*StakeholderCompositionShape)
			for stakeholdercompositionshape := range stage.StakeholderCompositionShapes {
				if stakeholdercompositionshape.Stakeholder != nil {
					stakeholder_ := stakeholdercompositionshape.Stakeholder
					var stakeholdercompositionshapes []*StakeholderCompositionShape
					_, ok := res[stakeholder_]
					if ok {
						stakeholdercompositionshapes = res[stakeholder_]
					} else {
						stakeholdercompositionshapes = make([]*StakeholderCompositionShape, 0)
					}
					stakeholdercompositionshapes = append(stakeholdercompositionshapes, stakeholdercompositionshape)
					res[stakeholder_] = stakeholdercompositionshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StakeholderConcernShape
	case StakeholderConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Stakeholder":
			res := make(map[*Stakeholder][]*StakeholderConcernShape)
			for stakeholderconcernshape := range stage.StakeholderConcernShapes {
				if stakeholderconcernshape.Stakeholder != nil {
					stakeholder_ := stakeholderconcernshape.Stakeholder
					var stakeholderconcernshapes []*StakeholderConcernShape
					_, ok := res[stakeholder_]
					if ok {
						stakeholderconcernshapes = res[stakeholder_]
					} else {
						stakeholderconcernshapes = make([]*StakeholderConcernShape, 0)
					}
					stakeholderconcernshapes = append(stakeholderconcernshapes, stakeholderconcernshape)
					res[stakeholder_] = stakeholderconcernshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concern":
			res := make(map[*Concern][]*StakeholderConcernShape)
			for stakeholderconcernshape := range stage.StakeholderConcernShapes {
				if stakeholderconcernshape.Concern != nil {
					concern_ := stakeholderconcernshape.Concern
					var stakeholderconcernshapes []*StakeholderConcernShape
					_, ok := res[concern_]
					if ok {
						stakeholderconcernshapes = res[concern_]
					} else {
						stakeholderconcernshapes = make([]*StakeholderConcernShape, 0)
					}
					stakeholderconcernshapes = append(stakeholderconcernshapes, stakeholderconcernshape)
					res[concern_] = stakeholderconcernshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StakeholderShape
	case StakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Stakeholder":
			res := make(map[*Stakeholder][]*StakeholderShape)
			for stakeholdershape := range stage.StakeholderShapes {
				if stakeholdershape.Stakeholder != nil {
					stakeholder_ := stakeholdershape.Stakeholder
					var stakeholdershapes []*StakeholderShape
					_, ok := res[stakeholder_]
					if ok {
						stakeholdershapes = res[stakeholder_]
					} else {
						stakeholdershapes = make([]*StakeholderShape, 0)
					}
					stakeholdershapes = append(stakeholdershapes, stakeholdershape)
					res[stakeholder_] = stakeholdershapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SupportLevel
	case SupportLevel:
		switch fieldname {
		// insertion point for per direct association field
		case "Tool":
			res := make(map[*Tool][]*SupportLevel)
			for supportlevel := range stage.SupportLevels {
				if supportlevel.Tool != nil {
					tool_ := supportlevel.Tool
					var supportlevels []*SupportLevel
					_, ok := res[tool_]
					if ok {
						supportlevels = res[tool_]
					} else {
						supportlevels = make([]*SupportLevel, 0)
					}
					supportlevels = append(supportlevels, supportlevel)
					res[tool_] = supportlevels
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Tool
	case Tool:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of View
	case View:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ViewConceptShape
	case ViewConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "View":
			res := make(map[*View][]*ViewConceptShape)
			for viewconceptshape := range stage.ViewConceptShapes {
				if viewconceptshape.View != nil {
					view_ := viewconceptshape.View
					var viewconceptshapes []*ViewConceptShape
					_, ok := res[view_]
					if ok {
						viewconceptshapes = res[view_]
					} else {
						viewconceptshapes = make([]*ViewConceptShape, 0)
					}
					viewconceptshapes = append(viewconceptshapes, viewconceptshape)
					res[view_] = viewconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concept":
			res := make(map[*Concept][]*ViewConceptShape)
			for viewconceptshape := range stage.ViewConceptShapes {
				if viewconceptshape.Concept != nil {
					concept_ := viewconceptshape.Concept
					var viewconceptshapes []*ViewConceptShape
					_, ok := res[concept_]
					if ok {
						viewconceptshapes = res[concept_]
					} else {
						viewconceptshapes = make([]*ViewConceptShape, 0)
					}
					viewconceptshapes = append(viewconceptshapes, viewconceptshape)
					res[concept_] = viewconceptshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ViewShape
	case ViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "View":
			res := make(map[*View][]*ViewShape)
			for viewshape := range stage.ViewShapes {
				if viewshape.View != nil {
					view_ := viewshape.View
					var viewshapes []*ViewShape
					_, ok := res[view_]
					if ok {
						viewshapes = res[view_]
					} else {
						viewshapes = make([]*ViewShape, 0)
					}
					viewshapes = append(viewshapes, viewshape)
					res[view_] = viewshapes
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
	// reverse maps of direct associations of AnalysisNeed
	case AnalysisNeed:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Concept
	case Concept:
		switch fieldname {
		// insertion point for per direct association field
		case "Tools":
			res := make(map[*Tool][]*Concept)
			for concept := range stage.Concepts {
				for _, tool_ := range concept.Tools {
					res[tool_] = append(res[tool_], concept)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConceptShape
	case ConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Concern
	case Concern:
		switch fieldname {
		// insertion point for per direct association field
		case "SubConcerns":
			res := make(map[*Concern][]*Concern)
			for concern := range stage.Concerns {
				for _, concern_ := range concern.SubConcerns {
					res[concern_] = append(res[concern_], concern)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Inputs":
			res := make(map[*Deliverable][]*Concern)
			for concern := range stage.Concerns {
				for _, deliverable_ := range concern.Inputs {
					res[deliverable_] = append(res[deliverable_], concern)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Outputs":
			res := make(map[*Deliverable][]*Concern)
			for concern := range stage.Concerns {
				for _, deliverable_ := range concern.Outputs {
					res[deliverable_] = append(res[deliverable_], concern)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernCompositionShape
	case ConcernCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*ConcernCompositionShape)
			for concerncompositionshape := range stage.ConcernCompositionShapes {
				for _, controlpointshape_ := range concerncompositionshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], concerncompositionshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernInputShape
	case ConcernInputShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*ConcernInputShape)
			for concerninputshape := range stage.ConcernInputShapes {
				for _, controlpointshape_ := range concerninputshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], concerninputshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernOutputShape
	case ConcernOutputShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*ConcernOutputShape)
			for concernoutputshape := range stage.ConcernOutputShapes {
				for _, controlpointshape_ := range concernoutputshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], concernoutputshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ConcernShape
	case ConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Deliverable
	case Deliverable:
		switch fieldname {
		// insertion point for per direct association field
		case "SubDeliverables":
			res := make(map[*Deliverable][]*Deliverable)
			for deliverable := range stage.Deliverables {
				for _, deliverable_ := range deliverable.SubDeliverables {
					res[deliverable_] = append(res[deliverable_], deliverable)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Views":
			res := make(map[*View][]*Deliverable)
			for deliverable := range stage.Deliverables {
				for _, view_ := range deliverable.Views {
					res[view_] = append(res[view_], deliverable)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concepts":
			res := make(map[*Concept][]*Deliverable)
			for deliverable := range stage.Deliverables {
				for _, concept_ := range deliverable.Concepts {
					res[concept_] = append(res[concept_], deliverable)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableCompositionShape
	case DeliverableCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*DeliverableCompositionShape)
			for deliverablecompositionshape := range stage.DeliverableCompositionShapes {
				for _, controlpointshape_ := range deliverablecompositionshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], deliverablecompositionshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableConceptShape
	case DeliverableConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*DeliverableConceptShape)
			for deliverableconceptshape := range stage.DeliverableConceptShapes {
				for _, controlpointshape_ := range deliverableconceptshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], deliverableconceptshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DeliverableShape
	case DeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DeliverableViewShape
	case DeliverableViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*DeliverableViewShape)
			for deliverableviewshape := range stage.DeliverableViewShapes {
				for _, controlpointshape_ := range deliverableviewshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], deliverableviewshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Diagram
	case Diagram:
		switch fieldname {
		// insertion point for per direct association field
		case "ConcernsWhoseRequirementsNodeIsExpanded":
			res := make(map[*Concern][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concern_ := range diagram.ConcernsWhoseRequirementsNodeIsExpanded {
					res[concern_] = append(res[concern_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Deliverable_Shapes":
			res := make(map[*DeliverableShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverableshape_ := range diagram.Deliverable_Shapes {
					res[deliverableshape_] = append(res[deliverableshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverablesWhoseNodeIsExpanded":
			res := make(map[*Deliverable][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverable_ := range diagram.DeliverablesWhoseNodeIsExpanded {
					res[deliverable_] = append(res[deliverable_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverablesWhoseViewsNodeIsExpanded":
			res := make(map[*Deliverable][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverable_ := range diagram.DeliverablesWhoseViewsNodeIsExpanded {
					res[deliverable_] = append(res[deliverable_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverablesWhoseConceptsNodeIsExpanded":
			res := make(map[*Deliverable][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverable_ := range diagram.DeliverablesWhoseConceptsNodeIsExpanded {
					res[deliverable_] = append(res[deliverable_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverableComposition_Shapes":
			res := make(map[*DeliverableCompositionShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverablecompositionshape_ := range diagram.DeliverableComposition_Shapes {
					res[deliverablecompositionshape_] = append(res[deliverablecompositionshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concern_Shapes":
			res := make(map[*ConcernShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concernshape_ := range diagram.Concern_Shapes {
					res[concernshape_] = append(res[concernshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernsWhoseNodeIsExpanded":
			res := make(map[*Concern][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concern_ := range diagram.ConcernsWhoseNodeIsExpanded {
					res[concern_] = append(res[concern_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernsWhoseInputNodeIsExpanded":
			res := make(map[*Concern][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concern_ := range diagram.ConcernsWhoseInputNodeIsExpanded {
					res[concern_] = append(res[concern_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernsWhoseStakeholderNodeIsExpanded":
			res := make(map[*Concern][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concern_ := range diagram.ConcernsWhoseStakeholderNodeIsExpanded {
					res[concern_] = append(res[concern_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernssWhoseOutputNodeIsExpanded":
			res := make(map[*Concern][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concern_ := range diagram.ConcernssWhoseOutputNodeIsExpanded {
					res[concern_] = append(res[concern_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernComposition_Shapes":
			res := make(map[*ConcernCompositionShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concerncompositionshape_ := range diagram.ConcernComposition_Shapes {
					res[concerncompositionshape_] = append(res[concerncompositionshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernInputShapes":
			res := make(map[*ConcernInputShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concerninputshape_ := range diagram.ConcernInputShapes {
					res[concerninputshape_] = append(res[concerninputshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConcernOutputShapes":
			res := make(map[*ConcernOutputShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concernoutputshape_ := range diagram.ConcernOutputShapes {
					res[concernoutputshape_] = append(res[concernoutputshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Note_Shapes":
			res := make(map[*NoteShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, noteshape_ := range diagram.Note_Shapes {
					res[noteshape_] = append(res[noteshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotesWhoseNodeIsExpanded":
			res := make(map[*Note][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, note_ := range diagram.NotesWhoseNodeIsExpanded {
					res[note_] = append(res[note_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteDeliverableShapes":
			res := make(map[*NoteDeliverableShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, notedeliverableshape_ := range diagram.NoteDeliverableShapes {
					res[notedeliverableshape_] = append(res[notedeliverableshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteTaskShapes":
			res := make(map[*NoteTaskShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, notetaskshape_ := range diagram.NoteTaskShapes {
					res[notetaskshape_] = append(res[notetaskshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteResourceShapes":
			res := make(map[*NoteStakeholderShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, notestakeholdershape_ := range diagram.NoteResourceShapes {
					res[notestakeholdershape_] = append(res[notestakeholdershape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteViewShapes":
			res := make(map[*NoteViewShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, noteviewshape_ := range diagram.NoteViewShapes {
					res[noteviewshape_] = append(res[noteviewshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteConceptShapes":
			res := make(map[*NoteConceptShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, noteconceptshape_ := range diagram.NoteConceptShapes {
					res[noteconceptshape_] = append(res[noteconceptshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Stakeholder_Shapes":
			res := make(map[*StakeholderShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, stakeholdershape_ := range diagram.Stakeholder_Shapes {
					res[stakeholdershape_] = append(res[stakeholdershape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ResourcesWhoseNodeIsExpanded":
			res := make(map[*Stakeholder][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, stakeholder_ := range diagram.ResourcesWhoseNodeIsExpanded {
					res[stakeholder_] = append(res[stakeholder_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ResourceComposition_Shapes":
			res := make(map[*StakeholderCompositionShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, stakeholdercompositionshape_ := range diagram.ResourceComposition_Shapes {
					res[stakeholdercompositionshape_] = append(res[stakeholdercompositionshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "StakeholderConcernShapes":
			res := make(map[*StakeholderConcernShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, stakeholderconcernshape_ := range diagram.StakeholderConcernShapes {
					res[stakeholderconcernshape_] = append(res[stakeholderconcernshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Requirement_Shapes":
			res := make(map[*RequirementShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirementshape_ := range diagram.Requirement_Shapes {
					res[requirementshape_] = append(res[requirementshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementsWhoseNodeIsExpanded":
			res := make(map[*Requirement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirement_ := range diagram.RequirementsWhoseNodeIsExpanded {
					res[requirement_] = append(res[requirement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementsWhoseConcernsNodeIsExpanded":
			res := make(map[*Requirement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirement_ := range diagram.RequirementsWhoseConcernsNodeIsExpanded {
					res[requirement_] = append(res[requirement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementsWhoseViewsNodeIsExpanded":
			res := make(map[*Requirement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirement_ := range diagram.RequirementsWhoseViewsNodeIsExpanded {
					res[requirement_] = append(res[requirement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementsWhoseConceptsNodeIsExpanded":
			res := make(map[*Requirement][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirement_ := range diagram.RequirementsWhoseConceptsNodeIsExpanded {
					res[requirement_] = append(res[requirement_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementConcernShapes":
			res := make(map[*RequirementConcernShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirementconcernshape_ := range diagram.RequirementConcernShapes {
					res[requirementconcernshape_] = append(res[requirementconcernshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementViewShapes":
			res := make(map[*RequirementViewShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirementviewshape_ := range diagram.RequirementViewShapes {
					res[requirementviewshape_] = append(res[requirementviewshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RequirementConceptShapes":
			res := make(map[*RequirementConceptShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, requirementconceptshape_ := range diagram.RequirementConceptShapes {
					res[requirementconceptshape_] = append(res[requirementconceptshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "View_Shapes":
			res := make(map[*ViewShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, viewshape_ := range diagram.View_Shapes {
					res[viewshape_] = append(res[viewshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewsWhoseNodeIsExpanded":
			res := make(map[*View][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, view_ := range diagram.ViewsWhoseNodeIsExpanded {
					res[view_] = append(res[view_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewsWhoseDeliverablesNodeIsExpanded":
			res := make(map[*View][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, view_ := range diagram.ViewsWhoseDeliverablesNodeIsExpanded {
					res[view_] = append(res[view_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewsWhoseConceptsNodeIsExpanded":
			res := make(map[*View][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, view_ := range diagram.ViewsWhoseConceptsNodeIsExpanded {
					res[view_] = append(res[view_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewsWhoseRequirementsNodeIsExpanded":
			res := make(map[*View][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, view_ := range diagram.ViewsWhoseRequirementsNodeIsExpanded {
					res[view_] = append(res[view_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewsWhoseNotesNodeIsExpanded":
			res := make(map[*View][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, view_ := range diagram.ViewsWhoseNotesNodeIsExpanded {
					res[view_] = append(res[view_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverableViewShapes":
			res := make(map[*DeliverableViewShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverableviewshape_ := range diagram.DeliverableViewShapes {
					res[deliverableviewshape_] = append(res[deliverableviewshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ViewConceptShapes":
			res := make(map[*ViewConceptShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, viewconceptshape_ := range diagram.ViewConceptShapes {
					res[viewconceptshape_] = append(res[viewconceptshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concept_Shapes":
			res := make(map[*ConceptShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, conceptshape_ := range diagram.Concept_Shapes {
					res[conceptshape_] = append(res[conceptshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConceptsWhoseNodeIsExpanded":
			res := make(map[*Concept][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concept_ := range diagram.ConceptsWhoseNodeIsExpanded {
					res[concept_] = append(res[concept_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConceptsWhoseViewsNodeIsExpanded":
			res := make(map[*Concept][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concept_ := range diagram.ConceptsWhoseViewsNodeIsExpanded {
					res[concept_] = append(res[concept_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConceptsWhoseDeliverablesNodeIsExpanded":
			res := make(map[*Concept][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concept_ := range diagram.ConceptsWhoseDeliverablesNodeIsExpanded {
					res[concept_] = append(res[concept_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConceptsWhoseRequirementsNodeIsExpanded":
			res := make(map[*Concept][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concept_ := range diagram.ConceptsWhoseRequirementsNodeIsExpanded {
					res[concept_] = append(res[concept_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ConceptsWhoseNotesNodeIsExpanded":
			res := make(map[*Concept][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, concept_ := range diagram.ConceptsWhoseNotesNodeIsExpanded {
					res[concept_] = append(res[concept_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DeliverableConceptShapes":
			res := make(map[*DeliverableConceptShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, deliverableconceptshape_ := range diagram.DeliverableConceptShapes {
					res[deliverableconceptshape_] = append(res[deliverableconceptshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Library_Shapes":
			res := make(map[*LibraryShape][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, libraryshape_ := range diagram.Library_Shapes {
					res[libraryshape_] = append(res[libraryshape_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		case "LibrariesWhoseNodeIsExpanded":
			res := make(map[*Library][]*Diagram)
			for diagram := range stage.Diagrams {
				for _, library_ := range diagram.LibrariesWhoseNodeIsExpanded {
					res[library_] = append(res[library_], diagram)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		case "RootDeliverables":
			res := make(map[*Deliverable][]*Library)
			for library := range stage.Librarys {
				for _, deliverable_ := range library.RootDeliverables {
					res[deliverable_] = append(res[deliverable_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootConcerns":
			res := make(map[*Concern][]*Library)
			for library := range stage.Librarys {
				for _, concern_ := range library.RootConcerns {
					res[concern_] = append(res[concern_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootStakeholders":
			res := make(map[*Stakeholder][]*Library)
			for library := range stage.Librarys {
				for _, stakeholder_ := range library.RootStakeholders {
					res[stakeholder_] = append(res[stakeholder_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootRequirements":
			res := make(map[*Requirement][]*Library)
			for library := range stage.Librarys {
				for _, requirement_ := range library.RootRequirements {
					res[requirement_] = append(res[requirement_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootViews":
			res := make(map[*View][]*Library)
			for library := range stage.Librarys {
				for _, view_ := range library.RootViews {
					res[view_] = append(res[view_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootConcepts":
			res := make(map[*Concept][]*Library)
			for library := range stage.Librarys {
				for _, concept_ := range library.RootConcepts {
					res[concept_] = append(res[concept_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AnalysisNeeds":
			res := make(map[*AnalysisNeed][]*Library)
			for library := range stage.Librarys {
				for _, analysisneed_ := range library.AnalysisNeeds {
					res[analysisneed_] = append(res[analysisneed_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Notes":
			res := make(map[*Note][]*Library)
			for library := range stage.Librarys {
				for _, note_ := range library.Notes {
					res[note_] = append(res[note_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Diagrams":
			res := make(map[*Diagram][]*Library)
			for library := range stage.Librarys {
				for _, diagram_ := range library.Diagrams {
					res[diagram_] = append(res[diagram_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubLibraries":
			res := make(map[*Library][]*Library)
			for library := range stage.Librarys {
				for _, library_ := range library.SubLibraries {
					res[library_] = append(res[library_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of LibraryShape
	case LibraryShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		case "Deliverables":
			res := make(map[*Deliverable][]*Note)
			for note := range stage.Notes {
				for _, deliverable_ := range note.Deliverables {
					res[deliverable_] = append(res[deliverable_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Tasks":
			res := make(map[*Concern][]*Note)
			for note := range stage.Notes {
				for _, concern_ := range note.Tasks {
					res[concern_] = append(res[concern_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Resources":
			res := make(map[*Stakeholder][]*Note)
			for note := range stage.Notes {
				for _, stakeholder_ := range note.Resources {
					res[stakeholder_] = append(res[stakeholder_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Views":
			res := make(map[*View][]*Note)
			for note := range stage.Notes {
				for _, view_ := range note.Views {
					res[view_] = append(res[view_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concepts":
			res := make(map[*Concept][]*Note)
			for note := range stage.Notes {
				for _, concept_ := range note.Concepts {
					res[concept_] = append(res[concept_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteConceptShape
	case NoteConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*NoteConceptShape)
			for noteconceptshape := range stage.NoteConceptShapes {
				for _, controlpointshape_ := range noteconceptshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], noteconceptshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteDeliverableShape
	case NoteDeliverableShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*NoteDeliverableShape)
			for notedeliverableshape := range stage.NoteDeliverableShapes {
				for _, controlpointshape_ := range notedeliverableshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], notedeliverableshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteStakeholderShape
	case NoteStakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*NoteStakeholderShape)
			for notestakeholdershape := range stage.NoteStakeholderShapes {
				for _, controlpointshape_ := range notestakeholdershape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], notestakeholdershape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteTaskShape
	case NoteTaskShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*NoteTaskShape)
			for notetaskshape := range stage.NoteTaskShapes {
				for _, controlpointshape_ := range notetaskshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], notetaskshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteViewShape
	case NoteViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*NoteViewShape)
			for noteviewshape := range stage.NoteViewShapes {
				for _, controlpointshape_ := range noteviewshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], noteviewshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Requirement
	case Requirement:
		switch fieldname {
		// insertion point for per direct association field
		case "SupportLevels":
			res := make(map[*SupportLevel][]*Requirement)
			for requirement := range stage.Requirements {
				for _, supportlevel_ := range requirement.SupportLevels {
					res[supportlevel_] = append(res[supportlevel_], requirement)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concerns":
			res := make(map[*Concern][]*Requirement)
			for requirement := range stage.Requirements {
				for _, concern_ := range requirement.Concerns {
					res[concern_] = append(res[concern_], requirement)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Views":
			res := make(map[*View][]*Requirement)
			for requirement := range stage.Requirements {
				for _, view_ := range requirement.Views {
					res[view_] = append(res[view_], requirement)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Concepts":
			res := make(map[*Concept][]*Requirement)
			for requirement := range stage.Requirements {
				for _, concept_ := range requirement.Concepts {
					res[concept_] = append(res[concept_], requirement)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementConceptShape
	case RequirementConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*RequirementConceptShape)
			for requirementconceptshape := range stage.RequirementConceptShapes {
				for _, controlpointshape_ := range requirementconceptshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], requirementconceptshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementConcernShape
	case RequirementConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*RequirementConcernShape)
			for requirementconcernshape := range stage.RequirementConcernShapes {
				for _, controlpointshape_ := range requirementconcernshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], requirementconcernshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of RequirementShape
	case RequirementShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of RequirementViewShape
	case RequirementViewShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*RequirementViewShape)
			for requirementviewshape := range stage.RequirementViewShapes {
				for _, controlpointshape_ := range requirementviewshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], requirementviewshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Stakeholder
	case Stakeholder:
		switch fieldname {
		// insertion point for per direct association field
		case "Concerns":
			res := make(map[*Concern][]*Stakeholder)
			for stakeholder := range stage.Stakeholders {
				for _, concern_ := range stakeholder.Concerns {
					res[concern_] = append(res[concern_], stakeholder)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubStakeholders":
			res := make(map[*Stakeholder][]*Stakeholder)
			for stakeholder := range stage.Stakeholders {
				for _, stakeholder_ := range stakeholder.SubStakeholders {
					res[stakeholder_] = append(res[stakeholder_], stakeholder)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StakeholderCompositionShape
	case StakeholderCompositionShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*StakeholderCompositionShape)
			for stakeholdercompositionshape := range stage.StakeholderCompositionShapes {
				for _, controlpointshape_ := range stakeholdercompositionshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], stakeholdercompositionshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StakeholderConcernShape
	case StakeholderConcernShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*StakeholderConcernShape)
			for stakeholderconcernshape := range stage.StakeholderConcernShapes {
				for _, controlpointshape_ := range stakeholderconcernshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], stakeholderconcernshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of StakeholderShape
	case StakeholderShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SupportLevel
	case SupportLevel:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Tool
	case Tool:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of View
	case View:
		switch fieldname {
		// insertion point for per direct association field
		case "Concepts":
			res := make(map[*Concept][]*View)
			for view := range stage.Views {
				for _, concept_ := range view.Concepts {
					res[concept_] = append(res[concept_], view)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ViewConceptShape
	case ViewConceptShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*ViewConceptShape)
			for viewconceptshape := range stage.ViewConceptShapes {
				for _, controlpointshape_ := range viewconceptshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], viewconceptshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ViewShape
	case ViewShape:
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
func (*AnalysisNeed) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "AnalysisNeeds",
		},
	}
}

func (*Concept) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Deliverable",
			Fieldname: "Concepts",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConceptsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConceptsWhoseViewsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConceptsWhoseDeliverablesNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConceptsWhoseRequirementsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConceptsWhoseNotesNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootConcepts",
		},
		{
			GongstructName: "Note",
			Fieldname: "Concepts",
		},
		{
			GongstructName: "Requirement",
			Fieldname: "Concepts",
		},
		{
			GongstructName: "View",
			Fieldname: "Concepts",
		},
	}
}

func (*ConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Concept_Shapes",
		},
	}
}

func (*Concern) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Concern",
			Fieldname: "SubConcerns",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernsWhoseRequirementsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernsWhoseInputNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernsWhoseStakeholderNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernssWhoseOutputNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootConcerns",
		},
		{
			GongstructName: "Note",
			Fieldname: "Tasks",
		},
		{
			GongstructName: "Requirement",
			Fieldname: "Concerns",
		},
		{
			GongstructName: "Stakeholder",
			Fieldname: "Concerns",
		},
	}
}

func (*ConcernCompositionShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernComposition_Shapes",
		},
	}
}

func (*ConcernInputShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernInputShapes",
		},
	}
}

func (*ConcernOutputShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ConcernOutputShapes",
		},
	}
}

func (*ConcernShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Concern_Shapes",
		},
	}
}

func (*ControlPointShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "ConcernCompositionShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "ConcernInputShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "ConcernOutputShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "DeliverableCompositionShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "DeliverableConceptShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "DeliverableViewShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "NoteConceptShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "NoteDeliverableShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "NoteStakeholderShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "NoteTaskShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "NoteViewShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "RequirementConceptShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "RequirementConcernShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "RequirementViewShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "StakeholderCompositionShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "StakeholderConcernShape",
			Fieldname: "ControlPointShapes",
		},
		{
			GongstructName: "ViewConceptShape",
			Fieldname: "ControlPointShapes",
		},
	}
}

func (*Deliverable) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Concern",
			Fieldname: "Inputs",
		},
		{
			GongstructName: "Concern",
			Fieldname: "Outputs",
		},
		{
			GongstructName: "Deliverable",
			Fieldname: "SubDeliverables",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverablesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverablesWhoseViewsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverablesWhoseConceptsNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootDeliverables",
		},
		{
			GongstructName: "Note",
			Fieldname: "Deliverables",
		},
	}
}

func (*DeliverableCompositionShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverableComposition_Shapes",
		},
	}
}

func (*DeliverableConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverableConceptShapes",
		},
	}
}

func (*DeliverableShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Deliverable_Shapes",
		},
	}
}

func (*DeliverableViewShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "DeliverableViewShapes",
		},
	}
}

func (*Diagram) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "Diagrams",
		},
	}
}

func (*Library) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "LibrariesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "SubLibraries",
		},
	}
}

func (*LibraryShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Library_Shapes",
		},
	}
}

func (*Note) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NotesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "Notes",
		},
	}
}

func (*NoteConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NoteConceptShapes",
		},
	}
}

func (*NoteDeliverableShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NoteDeliverableShapes",
		},
	}
}

func (*NoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Note_Shapes",
		},
	}
}

func (*NoteStakeholderShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NoteResourceShapes",
		},
	}
}

func (*NoteTaskShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NoteTaskShapes",
		},
	}
}

func (*NoteViewShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "NoteViewShapes",
		},
	}
}

func (*Requirement) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementsWhoseConcernsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementsWhoseViewsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementsWhoseConceptsNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootRequirements",
		},
	}
}

func (*RequirementConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementConceptShapes",
		},
	}
}

func (*RequirementConcernShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementConcernShapes",
		},
	}
}

func (*RequirementShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Requirement_Shapes",
		},
	}
}

func (*RequirementViewShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "RequirementViewShapes",
		},
	}
}

func (*Stakeholder) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ResourcesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootStakeholders",
		},
		{
			GongstructName: "Note",
			Fieldname: "Resources",
		},
		{
			GongstructName: "Stakeholder",
			Fieldname: "SubStakeholders",
		},
	}
}

func (*StakeholderCompositionShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ResourceComposition_Shapes",
		},
	}
}

func (*StakeholderConcernShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "StakeholderConcernShapes",
		},
	}
}

func (*StakeholderShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "Stakeholder_Shapes",
		},
	}
}

func (*SupportLevel) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Requirement",
			Fieldname: "SupportLevels",
		},
	}
}

func (*Tool) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Concept",
			Fieldname: "Tools",
		},
	}
}

func (*View) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Deliverable",
			Fieldname: "Views",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ViewsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ViewsWhoseDeliverablesNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ViewsWhoseConceptsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ViewsWhoseRequirementsNodeIsExpanded",
		},
		{
			GongstructName: "Diagram",
			Fieldname: "ViewsWhoseNotesNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootViews",
		},
		{
			GongstructName: "Note",
			Fieldname: "Views",
		},
		{
			GongstructName: "Requirement",
			Fieldname: "Views",
		},
	}
}

func (*ViewConceptShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "ViewConceptShapes",
		},
	}
}

func (*ViewShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Diagram",
			Fieldname: "View_Shapes",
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
func (analysisneed *AnalysisNeed) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (concept *Concept) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:                 "Tools",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Tool",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (conceptshape *ConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concept",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concept",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (concern *Concern) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IDAirbus",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Priority",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "Priority",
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
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SubConcerns",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "Inputs",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "IsInputsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Outputs",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "IsOutputsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsWithCompletion",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Completion",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "CompletionEnum",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (concerncompositionshape *ConcernCompositionShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (concerninputshape *ConcernInputShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (concernoutputshape *ConcernOutputShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (concernshape *ConcernShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (controlpointshape *ControlPointShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "X_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsStartShapeTheClosestShape",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (deliverable *Deliverable) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SubDeliverables",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "IsProducersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsConsumersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Views",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "Concepts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (deliverablecompositionshape *DeliverableCompositionShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (deliverableconceptshape *DeliverableConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "Concept",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concept",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (deliverableshape *DeliverableShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (deliverableviewshape *DeliverableViewShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "View",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "View",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (diagram *Diagram) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:               "IsShowPivotCorrespondences",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ShowPrefix",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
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
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "ConcernsWhoseRequirementsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "IsRequirementsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsViewsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsConceptsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Deliverable_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DeliverableShape",
		},
		{
			Name:                 "DeliverablesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "DeliverablesWhoseViewsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "DeliverablesWhoseConceptsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "IsPBSNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DeliverableComposition_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DeliverableCompositionShape",
		},
		{
			Name:               "IsConcernsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Concern_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConcernShape",
		},
		{
			Name:                 "ConcernsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "ConcernsWhoseInputNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "ConcernsWhoseStakeholderNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "ConcernssWhoseOutputNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "ConcernComposition_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConcernCompositionShape",
		},
		{
			Name:                 "ConcernInputShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConcernInputShape",
		},
		{
			Name:                 "ConcernOutputShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConcernOutputShape",
		},
		{
			Name:                 "Note_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteShape",
		},
		{
			Name:                 "NotesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsNotesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "NoteDeliverableShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteDeliverableShape",
		},
		{
			Name:                 "NoteTaskShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteTaskShape",
		},
		{
			Name:                 "NoteResourceShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteStakeholderShape",
		},
		{
			Name:                 "NoteViewShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteViewShape",
		},
		{
			Name:                 "NoteConceptShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteConceptShape",
		},
		{
			Name:                 "Stakeholder_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StakeholderShape",
		},
		{
			Name:                 "ResourcesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:               "IsStakeholdersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ResourceComposition_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StakeholderCompositionShape",
		},
		{
			Name:                 "StakeholderConcernShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "StakeholderConcernShape",
		},
		{
			Name:                 "Requirement_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "RequirementShape",
		},
		{
			Name:                 "RequirementsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "RequirementsWhoseConcernsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "RequirementsWhoseViewsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "RequirementsWhoseConceptsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "RequirementConcernShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "RequirementConcernShape",
		},
		{
			Name:                 "RequirementViewShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "RequirementViewShape",
		},
		{
			Name:                 "RequirementConceptShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "RequirementConceptShape",
		},
		{
			Name:                 "View_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ViewShape",
		},
		{
			Name:                 "ViewsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "ViewsWhoseDeliverablesNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "ViewsWhoseConceptsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "ViewsWhoseRequirementsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "ViewsWhoseNotesNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "DeliverableViewShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DeliverableViewShape",
		},
		{
			Name:                 "ViewConceptShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ViewConceptShape",
		},
		{
			Name:                 "Concept_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ConceptShape",
		},
		{
			Name:                 "ConceptsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "ConceptsWhoseViewsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "ConceptsWhoseDeliverablesNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "ConceptsWhoseRequirementsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "ConceptsWhoseNotesNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "DeliverableConceptShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DeliverableConceptShape",
		},
		{
			Name:                 "Library_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "LibraryShape",
		},
		{
			Name:               "IsLibrariesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "LibrariesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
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
			Name:               "IsRootLibrary",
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
			Name:                 "RootDeliverables",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "RootConcerns",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "RootStakeholders",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:                 "RootRequirements",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "RootViews",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "RootConcepts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "AnalysisNeeds",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AnalysisNeed",
		},
		{
			Name:                 "Notes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Diagrams",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Diagram",
		},
		{
			Name:                 "SubLibraries",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
		},
		{
			Name:               "NbPixPerCharacter",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
	}
	return
}

func (libraryshape *LibraryShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Library",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Library",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (note *Note) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:                 "Deliverables",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:                 "Tasks",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "Resources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:                 "Views",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "Concepts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (noteconceptshape *NoteConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Concept",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concept",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (notedeliverableshape *NoteDeliverableShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Deliverable",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Deliverable",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (noteshape *NoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (notestakeholdershape *NoteStakeholderShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Stakeholder",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (notetaskshape *NoteTaskShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Task",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (noteviewshape *NoteViewShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "View",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "View",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (requirement *Requirement) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:                 "SupportLevels",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SupportLevel",
		},
		{
			Name:                 "Concerns",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "Views",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "View",
		},
		{
			Name:                 "Concepts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (requirementconceptshape *RequirementConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Requirement",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "Concept",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concept",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (requirementconcernshape *RequirementConcernShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Requirement",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (requirementshape *RequirementShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Requirement",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Requirement",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (requirementviewshape *RequirementViewShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Requirement",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Requirement",
		},
		{
			Name:                 "View",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "View",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (stakeholder *Stakeholder) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IDAirbus",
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
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concerns",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concern",
		},
		{
			Name:                 "SubStakeholders",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (stakeholdercompositionshape *StakeholderCompositionShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Stakeholder",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (stakeholderconcernshape *StakeholderConcernShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Stakeholder",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:                 "Concern",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concern",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (stakeholdershape *StakeholderShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Stakeholder",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Stakeholder",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
	}
	return
}

func (supportlevel *SupportLevel) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Tool",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Tool",
		},
	}
	return
}

func (tool *Tool) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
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
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Concepts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Concept",
		},
		{
			Name:                 "IF_to_book_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_book_correspondence",
		},
	}
	return
}

func (viewconceptshape *ViewConceptShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "View",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "View",
		},
		{
			Name:                 "Concept",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Concept",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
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
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (viewshape *ViewShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "View",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "View",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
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
func (analysisneed *AnalysisNeed) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = analysisneed.Name
	case "ComputedPrefix":
		res.valueString = analysisneed.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", analysisneed.IsExpanded)
		res.valueBool = analysisneed.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range analysisneed.IF_to_book_correspondences {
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

func (concept *Concept) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concept.Name
	case "ComputedPrefix":
		res.valueString = concept.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", concept.IsExpanded)
		res.valueBool = concept.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Tools":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concept.Tools {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range concept.IF_to_book_correspondences {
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

func (conceptshape *ConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = conceptshape.Name
	case "Concept":
		res.GongFieldValueType = GongFieldValueTypePointer
		if conceptshape.Concept != nil {
			res.valueString = conceptshape.Concept.Name
			res.ids = conceptshape.Concept.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", conceptshape.IsExpanded)
		res.valueBool = conceptshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", conceptshape.X)
		res.valueFloat = conceptshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", conceptshape.Y)
		res.valueFloat = conceptshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", conceptshape.Width)
		res.valueFloat = conceptshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", conceptshape.Height)
		res.valueFloat = conceptshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", conceptshape.IsHidden)
		res.valueBool = conceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", conceptshape.IsPresentationOverridden)
		res.valueBool = conceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = conceptshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", conceptshape.FillOpacity)
		res.valueFloat = conceptshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = conceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", conceptshape.StrokeWidth)
		res.valueFloat = conceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", conceptshape.StrokeOpacity)
		res.valueFloat = conceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = conceptshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", conceptshape.RX)
		res.valueFloat = conceptshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = conceptshape.FontSize
	case "FontWeight":
		res.valueString = conceptshape.FontWeight
	case "FontColor":
		res.valueString = conceptshape.FontColor
	}
	return
}

func (concern *Concern) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concern.Name
	case "IDAirbus":
		res.valueString = concern.IDAirbus
	case "Priority":
		enum := concern.Priority
		res.valueString = enum.ToCodeString()
	case "ComputedPrefix":
		res.valueString = concern.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", concern.IsExpanded)
		res.valueBool = concern.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Description":
		res.valueString = concern.Description
	case "SubConcerns":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concern.SubConcerns {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Inputs":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concern.Inputs {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsInputsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", concern.IsInputsNodeExpanded)
		res.valueBool = concern.IsInputsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Outputs":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concern.Outputs {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsOutputsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", concern.IsOutputsNodeExpanded)
		res.valueBool = concern.IsOutputsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsWithCompletion":
		res.valueString = fmt.Sprintf("%t", concern.IsWithCompletion)
		res.valueBool = concern.IsWithCompletion
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Completion":
		enum := concern.Completion
		res.valueString = enum.ToCodeString()
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range concern.IF_to_book_correspondences {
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

func (concerncompositionshape *ConcernCompositionShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concerncompositionshape.Name
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concerncompositionshape.Concern != nil {
			res.valueString = concerncompositionshape.Concern.Name
			res.ids = concerncompositionshape.Concern.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", concerncompositionshape.StartRatio)
		res.valueFloat = concerncompositionshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", concerncompositionshape.EndRatio)
		res.valueFloat = concerncompositionshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := concerncompositionshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := concerncompositionshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", concerncompositionshape.CornerOffsetRatio)
		res.valueFloat = concerncompositionshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", concerncompositionshape.IsHidden)
		res.valueBool = concerncompositionshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", concerncompositionshape.IsPresentationOverridden)
		res.valueBool = concerncompositionshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = concerncompositionshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", concerncompositionshape.StrokeWidth)
		res.valueFloat = concerncompositionshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", concerncompositionshape.StrokeOpacity)
		res.valueFloat = concerncompositionshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = concerncompositionshape.StrokeDashArray
	case "FontSize":
		res.valueString = concerncompositionshape.FontSize
	case "FontColor":
		res.valueString = concerncompositionshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concerncompositionshape.ControlPointShapes {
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

func (concerninputshape *ConcernInputShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concerninputshape.Name
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concerninputshape.Deliverable != nil {
			res.valueString = concerninputshape.Deliverable.Name
			res.ids = concerninputshape.Deliverable.GongGetUUID(stage)
		}
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concerninputshape.Concern != nil {
			res.valueString = concerninputshape.Concern.Name
			res.ids = concerninputshape.Concern.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", concerninputshape.StartRatio)
		res.valueFloat = concerninputshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", concerninputshape.EndRatio)
		res.valueFloat = concerninputshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := concerninputshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := concerninputshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", concerninputshape.CornerOffsetRatio)
		res.valueFloat = concerninputshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", concerninputshape.IsHidden)
		res.valueBool = concerninputshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", concerninputshape.IsPresentationOverridden)
		res.valueBool = concerninputshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = concerninputshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", concerninputshape.StrokeWidth)
		res.valueFloat = concerninputshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", concerninputshape.StrokeOpacity)
		res.valueFloat = concerninputshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = concerninputshape.StrokeDashArray
	case "FontSize":
		res.valueString = concerninputshape.FontSize
	case "FontColor":
		res.valueString = concerninputshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concerninputshape.ControlPointShapes {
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

func (concernoutputshape *ConcernOutputShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concernoutputshape.Name
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concernoutputshape.Concern != nil {
			res.valueString = concernoutputshape.Concern.Name
			res.ids = concernoutputshape.Concern.GongGetUUID(stage)
		}
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concernoutputshape.Deliverable != nil {
			res.valueString = concernoutputshape.Deliverable.Name
			res.ids = concernoutputshape.Deliverable.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", concernoutputshape.StartRatio)
		res.valueFloat = concernoutputshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", concernoutputshape.EndRatio)
		res.valueFloat = concernoutputshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := concernoutputshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := concernoutputshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", concernoutputshape.CornerOffsetRatio)
		res.valueFloat = concernoutputshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", concernoutputshape.IsHidden)
		res.valueBool = concernoutputshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", concernoutputshape.IsPresentationOverridden)
		res.valueBool = concernoutputshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = concernoutputshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", concernoutputshape.StrokeWidth)
		res.valueFloat = concernoutputshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", concernoutputshape.StrokeOpacity)
		res.valueFloat = concernoutputshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = concernoutputshape.StrokeDashArray
	case "FontSize":
		res.valueString = concernoutputshape.FontSize
	case "FontColor":
		res.valueString = concernoutputshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range concernoutputshape.ControlPointShapes {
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

func (concernshape *ConcernShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = concernshape.Name
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if concernshape.Concern != nil {
			res.valueString = concernshape.Concern.Name
			res.ids = concernshape.Concern.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", concernshape.IsExpanded)
		res.valueBool = concernshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", concernshape.X)
		res.valueFloat = concernshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", concernshape.Y)
		res.valueFloat = concernshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", concernshape.Width)
		res.valueFloat = concernshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", concernshape.Height)
		res.valueFloat = concernshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", concernshape.IsHidden)
		res.valueBool = concernshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", concernshape.IsPresentationOverridden)
		res.valueBool = concernshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = concernshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", concernshape.FillOpacity)
		res.valueFloat = concernshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = concernshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", concernshape.StrokeWidth)
		res.valueFloat = concernshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", concernshape.StrokeOpacity)
		res.valueFloat = concernshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = concernshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", concernshape.RX)
		res.valueFloat = concernshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = concernshape.FontSize
	case "FontWeight":
		res.valueString = concernshape.FontWeight
	case "FontColor":
		res.valueString = concernshape.FontColor
	}
	return
}

func (controlpointshape *ControlPointShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = controlpointshape.Name
	case "X_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.X_Relative)
		res.valueFloat = controlpointshape.X_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.Y_Relative)
		res.valueFloat = controlpointshape.Y_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsStartShapeTheClosestShape":
		res.valueString = fmt.Sprintf("%t", controlpointshape.IsStartShapeTheClosestShape)
		res.valueBool = controlpointshape.IsStartShapeTheClosestShape
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (deliverable *Deliverable) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deliverable.Name
	case "ComputedPrefix":
		res.valueString = deliverable.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", deliverable.IsExpanded)
		res.valueBool = deliverable.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Description":
		res.valueString = deliverable.Description
	case "SubDeliverables":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverable.SubDeliverables {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsProducersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", deliverable.IsProducersNodeExpanded)
		res.valueBool = deliverable.IsProducersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsConsumersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", deliverable.IsConsumersNodeExpanded)
		res.valueBool = deliverable.IsConsumersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Views":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverable.Views {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Concepts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverable.Concepts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range deliverable.IF_to_book_correspondences {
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

func (deliverablecompositionshape *DeliverableCompositionShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deliverablecompositionshape.Name
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverablecompositionshape.Deliverable != nil {
			res.valueString = deliverablecompositionshape.Deliverable.Name
			res.ids = deliverablecompositionshape.Deliverable.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", deliverablecompositionshape.StartRatio)
		res.valueFloat = deliverablecompositionshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", deliverablecompositionshape.EndRatio)
		res.valueFloat = deliverablecompositionshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := deliverablecompositionshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := deliverablecompositionshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", deliverablecompositionshape.CornerOffsetRatio)
		res.valueFloat = deliverablecompositionshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", deliverablecompositionshape.IsHidden)
		res.valueBool = deliverablecompositionshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", deliverablecompositionshape.IsPresentationOverridden)
		res.valueBool = deliverablecompositionshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = deliverablecompositionshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", deliverablecompositionshape.StrokeWidth)
		res.valueFloat = deliverablecompositionshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", deliverablecompositionshape.StrokeOpacity)
		res.valueFloat = deliverablecompositionshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = deliverablecompositionshape.StrokeDashArray
	case "FontSize":
		res.valueString = deliverablecompositionshape.FontSize
	case "FontColor":
		res.valueString = deliverablecompositionshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverablecompositionshape.ControlPointShapes {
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

func (deliverableconceptshape *DeliverableConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deliverableconceptshape.Name
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverableconceptshape.Deliverable != nil {
			res.valueString = deliverableconceptshape.Deliverable.Name
			res.ids = deliverableconceptshape.Deliverable.GongGetUUID(stage)
		}
	case "Concept":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverableconceptshape.Concept != nil {
			res.valueString = deliverableconceptshape.Concept.Name
			res.ids = deliverableconceptshape.Concept.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", deliverableconceptshape.StartRatio)
		res.valueFloat = deliverableconceptshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", deliverableconceptshape.EndRatio)
		res.valueFloat = deliverableconceptshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := deliverableconceptshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := deliverableconceptshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", deliverableconceptshape.CornerOffsetRatio)
		res.valueFloat = deliverableconceptshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", deliverableconceptshape.IsHidden)
		res.valueBool = deliverableconceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", deliverableconceptshape.IsPresentationOverridden)
		res.valueBool = deliverableconceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = deliverableconceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", deliverableconceptshape.StrokeWidth)
		res.valueFloat = deliverableconceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", deliverableconceptshape.StrokeOpacity)
		res.valueFloat = deliverableconceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = deliverableconceptshape.StrokeDashArray
	case "FontSize":
		res.valueString = deliverableconceptshape.FontSize
	case "FontColor":
		res.valueString = deliverableconceptshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverableconceptshape.ControlPointShapes {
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

func (deliverableshape *DeliverableShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deliverableshape.Name
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverableshape.Deliverable != nil {
			res.valueString = deliverableshape.Deliverable.Name
			res.ids = deliverableshape.Deliverable.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", deliverableshape.IsExpanded)
		res.valueBool = deliverableshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", deliverableshape.X)
		res.valueFloat = deliverableshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", deliverableshape.Y)
		res.valueFloat = deliverableshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", deliverableshape.Width)
		res.valueFloat = deliverableshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", deliverableshape.Height)
		res.valueFloat = deliverableshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", deliverableshape.IsHidden)
		res.valueBool = deliverableshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", deliverableshape.IsPresentationOverridden)
		res.valueBool = deliverableshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = deliverableshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", deliverableshape.FillOpacity)
		res.valueFloat = deliverableshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = deliverableshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", deliverableshape.StrokeWidth)
		res.valueFloat = deliverableshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", deliverableshape.StrokeOpacity)
		res.valueFloat = deliverableshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = deliverableshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", deliverableshape.RX)
		res.valueFloat = deliverableshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = deliverableshape.FontSize
	case "FontWeight":
		res.valueString = deliverableshape.FontWeight
	case "FontColor":
		res.valueString = deliverableshape.FontColor
	}
	return
}

func (deliverableviewshape *DeliverableViewShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = deliverableviewshape.Name
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverableviewshape.Deliverable != nil {
			res.valueString = deliverableviewshape.Deliverable.Name
			res.ids = deliverableviewshape.Deliverable.GongGetUUID(stage)
		}
	case "View":
		res.GongFieldValueType = GongFieldValueTypePointer
		if deliverableviewshape.View != nil {
			res.valueString = deliverableviewshape.View.Name
			res.ids = deliverableviewshape.View.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", deliverableviewshape.StartRatio)
		res.valueFloat = deliverableviewshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", deliverableviewshape.EndRatio)
		res.valueFloat = deliverableviewshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := deliverableviewshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := deliverableviewshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", deliverableviewshape.CornerOffsetRatio)
		res.valueFloat = deliverableviewshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", deliverableviewshape.IsHidden)
		res.valueBool = deliverableviewshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", deliverableviewshape.IsPresentationOverridden)
		res.valueBool = deliverableviewshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = deliverableviewshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", deliverableviewshape.StrokeWidth)
		res.valueFloat = deliverableviewshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", deliverableviewshape.StrokeOpacity)
		res.valueFloat = deliverableviewshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = deliverableviewshape.StrokeDashArray
	case "FontSize":
		res.valueString = deliverableviewshape.FontSize
	case "FontColor":
		res.valueString = deliverableviewshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range deliverableviewshape.ControlPointShapes {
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

func (diagram *Diagram) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagram.Name
	case "ComputedPrefix":
		res.valueString = diagram.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsExpanded)
		res.valueBool = diagram.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagram.IsChecked)
		res.valueBool = diagram.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagram.IsEditable_)
		res.valueBool = diagram.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPivotCorrespondences":
		res.valueString = fmt.Sprintf("%t", diagram.IsShowPivotCorrespondences)
		res.valueBool = diagram.IsShowPivotCorrespondences
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagram.ShowPrefix)
		res.valueBool = diagram.ShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range diagram.IF_to_book_correspondences {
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
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagram.DefaultBoxWidth)
		res.valueFloat = diagram.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagram.DefaultBoxHeigth)
		res.valueFloat = diagram.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagram.Width)
		res.valueFloat = diagram.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagram.Height)
		res.valueFloat = diagram.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "ConcernsWhoseRequirementsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernsWhoseRequirementsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsRequirementsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsRequirementsNodeExpanded)
		res.valueBool = diagram.IsRequirementsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsViewsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsViewsNodeExpanded)
		res.valueBool = diagram.IsViewsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsConceptsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsConceptsNodeExpanded)
		res.valueBool = diagram.IsConceptsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Deliverable_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Deliverable_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DeliverablesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverablesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DeliverablesWhoseViewsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverablesWhoseViewsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DeliverablesWhoseConceptsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverablesWhoseConceptsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPBSNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsPBSNodeExpanded)
		res.valueBool = diagram.IsPBSNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DeliverableComposition_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverableComposition_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsConcernsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsConcernsNodeExpanded)
		res.valueBool = diagram.IsConcernsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Concern_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Concern_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernsWhoseInputNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernsWhoseInputNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernsWhoseStakeholderNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernsWhoseStakeholderNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernssWhoseOutputNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernssWhoseOutputNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernComposition_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernComposition_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernInputShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernInputShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConcernOutputShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConcernOutputShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Note_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Note_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NotesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NotesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNotesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsNotesNodeExpanded)
		res.valueBool = diagram.IsNotesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NoteDeliverableShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NoteDeliverableShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteTaskShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NoteTaskShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteResourceShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NoteResourceShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteViewShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NoteViewShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteConceptShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.NoteConceptShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Stakeholder_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Stakeholder_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ResourcesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ResourcesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsStakeholdersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsStakeholdersNodeExpanded)
		res.valueBool = diagram.IsStakeholdersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ResourceComposition_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ResourceComposition_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "StakeholderConcernShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.StakeholderConcernShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Requirement_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Requirement_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementsWhoseConcernsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementsWhoseConcernsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementsWhoseViewsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementsWhoseViewsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementsWhoseConceptsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementsWhoseConceptsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementConcernShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementConcernShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementViewShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementViewShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RequirementConceptShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.RequirementConceptShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "View_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.View_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewsWhoseDeliverablesNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewsWhoseDeliverablesNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewsWhoseConceptsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewsWhoseConceptsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewsWhoseRequirementsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewsWhoseRequirementsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewsWhoseNotesNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewsWhoseNotesNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DeliverableViewShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverableViewShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ViewConceptShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ViewConceptShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Concept_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Concept_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConceptsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConceptsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConceptsWhoseViewsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConceptsWhoseViewsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConceptsWhoseDeliverablesNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConceptsWhoseDeliverablesNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConceptsWhoseRequirementsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConceptsWhoseRequirementsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ConceptsWhoseNotesNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.ConceptsWhoseNotesNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DeliverableConceptShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.DeliverableConceptShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Library_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.Library_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsLibrariesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagram.IsLibrariesNodeExpanded)
		res.valueBool = diagram.IsLibrariesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "LibrariesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagram.LibrariesWhoseNodeIsExpanded {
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

func (library *Library) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = library.Name
	case "IsRootLibrary":
		res.valueString = fmt.Sprintf("%t", library.IsRootLibrary)
		res.valueBool = library.IsRootLibrary
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = library.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsExpanded)
		res.valueBool = library.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "RootDeliverables":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootDeliverables {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootConcerns":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootConcerns {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootStakeholders":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootStakeholders {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootRequirements":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootRequirements {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootViews":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootViews {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootConcepts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootConcepts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AnalysisNeeds":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.AnalysisNeeds {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Notes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.Notes {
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
	case "NbPixPerCharacter":
		res.valueString = fmt.Sprintf("%f", library.NbPixPerCharacter)
		res.valueFloat = library.NbPixPerCharacter
		res.GongFieldValueType = GongFieldValueTypeFloat
	}
	return
}

func (libraryshape *LibraryShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = libraryshape.Name
	case "Library":
		res.GongFieldValueType = GongFieldValueTypePointer
		if libraryshape.Library != nil {
			res.valueString = libraryshape.Library.Name
			res.ids = libraryshape.Library.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", libraryshape.IsExpanded)
		res.valueBool = libraryshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", libraryshape.X)
		res.valueFloat = libraryshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", libraryshape.Y)
		res.valueFloat = libraryshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", libraryshape.Width)
		res.valueFloat = libraryshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", libraryshape.Height)
		res.valueFloat = libraryshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", libraryshape.IsHidden)
		res.valueBool = libraryshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", libraryshape.IsPresentationOverridden)
		res.valueBool = libraryshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = libraryshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", libraryshape.FillOpacity)
		res.valueFloat = libraryshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = libraryshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", libraryshape.StrokeWidth)
		res.valueFloat = libraryshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", libraryshape.StrokeOpacity)
		res.valueFloat = libraryshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = libraryshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", libraryshape.RX)
		res.valueFloat = libraryshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = libraryshape.FontSize
	case "FontWeight":
		res.valueString = libraryshape.FontWeight
	case "FontColor":
		res.valueString = libraryshape.FontColor
	}
	return
}

func (note *Note) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = note.Name
	case "ComputedPrefix":
		res.valueString = note.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsExpanded)
		res.valueBool = note.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Deliverables":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Deliverables {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Tasks":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Tasks {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Resources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Resources {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Views":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Views {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Concepts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Concepts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range note.IF_to_book_correspondences {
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

func (noteconceptshape *NoteConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteconceptshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteconceptshape.Note != nil {
			res.valueString = noteconceptshape.Note.Name
			res.ids = noteconceptshape.Note.GongGetUUID(stage)
		}
	case "Concept":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteconceptshape.Concept != nil {
			res.valueString = noteconceptshape.Concept.Name
			res.ids = noteconceptshape.Concept.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", noteconceptshape.StartRatio)
		res.valueFloat = noteconceptshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", noteconceptshape.EndRatio)
		res.valueFloat = noteconceptshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := noteconceptshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := noteconceptshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", noteconceptshape.CornerOffsetRatio)
		res.valueFloat = noteconceptshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteconceptshape.IsHidden)
		res.valueBool = noteconceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteconceptshape.IsPresentationOverridden)
		res.valueBool = noteconceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = noteconceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteconceptshape.StrokeWidth)
		res.valueFloat = noteconceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteconceptshape.StrokeOpacity)
		res.valueFloat = noteconceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteconceptshape.StrokeDashArray
	case "FontSize":
		res.valueString = noteconceptshape.FontSize
	case "FontColor":
		res.valueString = noteconceptshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range noteconceptshape.ControlPointShapes {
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

func (notedeliverableshape *NoteDeliverableShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notedeliverableshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notedeliverableshape.Note != nil {
			res.valueString = notedeliverableshape.Note.Name
			res.ids = notedeliverableshape.Note.GongGetUUID(stage)
		}
	case "Deliverable":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notedeliverableshape.Deliverable != nil {
			res.valueString = notedeliverableshape.Deliverable.Name
			res.ids = notedeliverableshape.Deliverable.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notedeliverableshape.StartRatio)
		res.valueFloat = notedeliverableshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notedeliverableshape.EndRatio)
		res.valueFloat = notedeliverableshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notedeliverableshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notedeliverableshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notedeliverableshape.CornerOffsetRatio)
		res.valueFloat = notedeliverableshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notedeliverableshape.IsHidden)
		res.valueBool = notedeliverableshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notedeliverableshape.IsPresentationOverridden)
		res.valueBool = notedeliverableshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notedeliverableshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notedeliverableshape.StrokeWidth)
		res.valueFloat = notedeliverableshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notedeliverableshape.StrokeOpacity)
		res.valueFloat = notedeliverableshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notedeliverableshape.StrokeDashArray
	case "FontSize":
		res.valueString = notedeliverableshape.FontSize
	case "FontColor":
		res.valueString = notedeliverableshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range notedeliverableshape.ControlPointShapes {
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

func (noteshape *NoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteshape.Note != nil {
			res.valueString = noteshape.Note.Name
			res.ids = noteshape.Note.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", noteshape.IsExpanded)
		res.valueBool = noteshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", noteshape.X)
		res.valueFloat = noteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", noteshape.Y)
		res.valueFloat = noteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", noteshape.Width)
		res.valueFloat = noteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", noteshape.Height)
		res.valueFloat = noteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsHidden)
		res.valueBool = noteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsPresentationOverridden)
		res.valueBool = noteshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = noteshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.FillOpacity)
		res.valueFloat = noteshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = noteshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeWidth)
		res.valueFloat = noteshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeOpacity)
		res.valueFloat = noteshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", noteshape.RX)
		res.valueFloat = noteshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = noteshape.FontSize
	case "FontWeight":
		res.valueString = noteshape.FontWeight
	case "FontColor":
		res.valueString = noteshape.FontColor
	}
	return
}

func (notestakeholdershape *NoteStakeholderShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notestakeholdershape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notestakeholdershape.Note != nil {
			res.valueString = notestakeholdershape.Note.Name
			res.ids = notestakeholdershape.Note.GongGetUUID(stage)
		}
	case "Stakeholder":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notestakeholdershape.Stakeholder != nil {
			res.valueString = notestakeholdershape.Stakeholder.Name
			res.ids = notestakeholdershape.Stakeholder.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notestakeholdershape.StartRatio)
		res.valueFloat = notestakeholdershape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notestakeholdershape.EndRatio)
		res.valueFloat = notestakeholdershape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notestakeholdershape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notestakeholdershape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notestakeholdershape.CornerOffsetRatio)
		res.valueFloat = notestakeholdershape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notestakeholdershape.IsHidden)
		res.valueBool = notestakeholdershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notestakeholdershape.IsPresentationOverridden)
		res.valueBool = notestakeholdershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notestakeholdershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notestakeholdershape.StrokeWidth)
		res.valueFloat = notestakeholdershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notestakeholdershape.StrokeOpacity)
		res.valueFloat = notestakeholdershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notestakeholdershape.StrokeDashArray
	case "FontSize":
		res.valueString = notestakeholdershape.FontSize
	case "FontColor":
		res.valueString = notestakeholdershape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range notestakeholdershape.ControlPointShapes {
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

func (notetaskshape *NoteTaskShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notetaskshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notetaskshape.Note != nil {
			res.valueString = notetaskshape.Note.Name
			res.ids = notetaskshape.Note.GongGetUUID(stage)
		}
	case "Task":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notetaskshape.Task != nil {
			res.valueString = notetaskshape.Task.Name
			res.ids = notetaskshape.Task.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notetaskshape.StartRatio)
		res.valueFloat = notetaskshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notetaskshape.EndRatio)
		res.valueFloat = notetaskshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notetaskshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notetaskshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notetaskshape.CornerOffsetRatio)
		res.valueFloat = notetaskshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notetaskshape.IsHidden)
		res.valueBool = notetaskshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notetaskshape.IsPresentationOverridden)
		res.valueBool = notetaskshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notetaskshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notetaskshape.StrokeWidth)
		res.valueFloat = notetaskshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notetaskshape.StrokeOpacity)
		res.valueFloat = notetaskshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notetaskshape.StrokeDashArray
	case "FontSize":
		res.valueString = notetaskshape.FontSize
	case "FontColor":
		res.valueString = notetaskshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range notetaskshape.ControlPointShapes {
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

func (noteviewshape *NoteViewShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteviewshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteviewshape.Note != nil {
			res.valueString = noteviewshape.Note.Name
			res.ids = noteviewshape.Note.GongGetUUID(stage)
		}
	case "View":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteviewshape.View != nil {
			res.valueString = noteviewshape.View.Name
			res.ids = noteviewshape.View.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", noteviewshape.StartRatio)
		res.valueFloat = noteviewshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", noteviewshape.EndRatio)
		res.valueFloat = noteviewshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := noteviewshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := noteviewshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", noteviewshape.CornerOffsetRatio)
		res.valueFloat = noteviewshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteviewshape.IsHidden)
		res.valueBool = noteviewshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteviewshape.IsPresentationOverridden)
		res.valueBool = noteviewshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = noteviewshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteviewshape.StrokeWidth)
		res.valueFloat = noteviewshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteviewshape.StrokeOpacity)
		res.valueFloat = noteviewshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteviewshape.StrokeDashArray
	case "FontSize":
		res.valueString = noteviewshape.FontSize
	case "FontColor":
		res.valueString = noteviewshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range noteviewshape.ControlPointShapes {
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

func (requirement *Requirement) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = requirement.Name
	case "ComputedPrefix":
		res.valueString = requirement.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", requirement.IsExpanded)
		res.valueBool = requirement.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SupportLevels":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirement.SupportLevels {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Concerns":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirement.Concerns {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Views":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirement.Views {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Concepts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirement.Concepts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range requirement.IF_to_book_correspondences {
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

func (requirementconceptshape *RequirementConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = requirementconceptshape.Name
	case "Requirement":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementconceptshape.Requirement != nil {
			res.valueString = requirementconceptshape.Requirement.Name
			res.ids = requirementconceptshape.Requirement.GongGetUUID(stage)
		}
	case "Concept":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementconceptshape.Concept != nil {
			res.valueString = requirementconceptshape.Concept.Name
			res.ids = requirementconceptshape.Concept.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", requirementconceptshape.StartRatio)
		res.valueFloat = requirementconceptshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", requirementconceptshape.EndRatio)
		res.valueFloat = requirementconceptshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := requirementconceptshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := requirementconceptshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", requirementconceptshape.CornerOffsetRatio)
		res.valueFloat = requirementconceptshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", requirementconceptshape.IsHidden)
		res.valueBool = requirementconceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", requirementconceptshape.IsPresentationOverridden)
		res.valueBool = requirementconceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = requirementconceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", requirementconceptshape.StrokeWidth)
		res.valueFloat = requirementconceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", requirementconceptshape.StrokeOpacity)
		res.valueFloat = requirementconceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = requirementconceptshape.StrokeDashArray
	case "FontSize":
		res.valueString = requirementconceptshape.FontSize
	case "FontColor":
		res.valueString = requirementconceptshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirementconceptshape.ControlPointShapes {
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

func (requirementconcernshape *RequirementConcernShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = requirementconcernshape.Name
	case "Requirement":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementconcernshape.Requirement != nil {
			res.valueString = requirementconcernshape.Requirement.Name
			res.ids = requirementconcernshape.Requirement.GongGetUUID(stage)
		}
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementconcernshape.Concern != nil {
			res.valueString = requirementconcernshape.Concern.Name
			res.ids = requirementconcernshape.Concern.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", requirementconcernshape.StartRatio)
		res.valueFloat = requirementconcernshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", requirementconcernshape.EndRatio)
		res.valueFloat = requirementconcernshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := requirementconcernshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := requirementconcernshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", requirementconcernshape.CornerOffsetRatio)
		res.valueFloat = requirementconcernshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", requirementconcernshape.IsHidden)
		res.valueBool = requirementconcernshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", requirementconcernshape.IsPresentationOverridden)
		res.valueBool = requirementconcernshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = requirementconcernshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", requirementconcernshape.StrokeWidth)
		res.valueFloat = requirementconcernshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", requirementconcernshape.StrokeOpacity)
		res.valueFloat = requirementconcernshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = requirementconcernshape.StrokeDashArray
	case "FontSize":
		res.valueString = requirementconcernshape.FontSize
	case "FontColor":
		res.valueString = requirementconcernshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirementconcernshape.ControlPointShapes {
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

func (requirementshape *RequirementShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = requirementshape.Name
	case "Requirement":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementshape.Requirement != nil {
			res.valueString = requirementshape.Requirement.Name
			res.ids = requirementshape.Requirement.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", requirementshape.IsExpanded)
		res.valueBool = requirementshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", requirementshape.X)
		res.valueFloat = requirementshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", requirementshape.Y)
		res.valueFloat = requirementshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", requirementshape.Width)
		res.valueFloat = requirementshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", requirementshape.Height)
		res.valueFloat = requirementshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", requirementshape.IsHidden)
		res.valueBool = requirementshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", requirementshape.IsPresentationOverridden)
		res.valueBool = requirementshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = requirementshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", requirementshape.FillOpacity)
		res.valueFloat = requirementshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = requirementshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", requirementshape.StrokeWidth)
		res.valueFloat = requirementshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", requirementshape.StrokeOpacity)
		res.valueFloat = requirementshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = requirementshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", requirementshape.RX)
		res.valueFloat = requirementshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = requirementshape.FontSize
	case "FontWeight":
		res.valueString = requirementshape.FontWeight
	case "FontColor":
		res.valueString = requirementshape.FontColor
	}
	return
}

func (requirementviewshape *RequirementViewShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = requirementviewshape.Name
	case "Requirement":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementviewshape.Requirement != nil {
			res.valueString = requirementviewshape.Requirement.Name
			res.ids = requirementviewshape.Requirement.GongGetUUID(stage)
		}
	case "View":
		res.GongFieldValueType = GongFieldValueTypePointer
		if requirementviewshape.View != nil {
			res.valueString = requirementviewshape.View.Name
			res.ids = requirementviewshape.View.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", requirementviewshape.StartRatio)
		res.valueFloat = requirementviewshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", requirementviewshape.EndRatio)
		res.valueFloat = requirementviewshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := requirementviewshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := requirementviewshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", requirementviewshape.CornerOffsetRatio)
		res.valueFloat = requirementviewshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", requirementviewshape.IsHidden)
		res.valueBool = requirementviewshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", requirementviewshape.IsPresentationOverridden)
		res.valueBool = requirementviewshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = requirementviewshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", requirementviewshape.StrokeWidth)
		res.valueFloat = requirementviewshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", requirementviewshape.StrokeOpacity)
		res.valueFloat = requirementviewshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = requirementviewshape.StrokeDashArray
	case "FontSize":
		res.valueString = requirementviewshape.FontSize
	case "FontColor":
		res.valueString = requirementviewshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range requirementviewshape.ControlPointShapes {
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

func (stakeholder *Stakeholder) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = stakeholder.Name
	case "IDAirbus":
		res.valueString = stakeholder.IDAirbus
	case "ComputedPrefix":
		res.valueString = stakeholder.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", stakeholder.IsExpanded)
		res.valueBool = stakeholder.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Description":
		res.valueString = stakeholder.Description
	case "Concerns":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range stakeholder.Concerns {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "SubStakeholders":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range stakeholder.SubStakeholders {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range stakeholder.IF_to_book_correspondences {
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

func (stakeholdercompositionshape *StakeholderCompositionShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = stakeholdercompositionshape.Name
	case "Stakeholder":
		res.GongFieldValueType = GongFieldValueTypePointer
		if stakeholdercompositionshape.Stakeholder != nil {
			res.valueString = stakeholdercompositionshape.Stakeholder.Name
			res.ids = stakeholdercompositionshape.Stakeholder.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", stakeholdercompositionshape.StartRatio)
		res.valueFloat = stakeholdercompositionshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", stakeholdercompositionshape.EndRatio)
		res.valueFloat = stakeholdercompositionshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := stakeholdercompositionshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := stakeholdercompositionshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", stakeholdercompositionshape.CornerOffsetRatio)
		res.valueFloat = stakeholdercompositionshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", stakeholdercompositionshape.IsHidden)
		res.valueBool = stakeholdercompositionshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", stakeholdercompositionshape.IsPresentationOverridden)
		res.valueBool = stakeholdercompositionshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = stakeholdercompositionshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", stakeholdercompositionshape.StrokeWidth)
		res.valueFloat = stakeholdercompositionshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", stakeholdercompositionshape.StrokeOpacity)
		res.valueFloat = stakeholdercompositionshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = stakeholdercompositionshape.StrokeDashArray
	case "FontSize":
		res.valueString = stakeholdercompositionshape.FontSize
	case "FontColor":
		res.valueString = stakeholdercompositionshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range stakeholdercompositionshape.ControlPointShapes {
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

func (stakeholderconcernshape *StakeholderConcernShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = stakeholderconcernshape.Name
	case "Stakeholder":
		res.GongFieldValueType = GongFieldValueTypePointer
		if stakeholderconcernshape.Stakeholder != nil {
			res.valueString = stakeholderconcernshape.Stakeholder.Name
			res.ids = stakeholderconcernshape.Stakeholder.GongGetUUID(stage)
		}
	case "Concern":
		res.GongFieldValueType = GongFieldValueTypePointer
		if stakeholderconcernshape.Concern != nil {
			res.valueString = stakeholderconcernshape.Concern.Name
			res.ids = stakeholderconcernshape.Concern.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", stakeholderconcernshape.StartRatio)
		res.valueFloat = stakeholderconcernshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", stakeholderconcernshape.EndRatio)
		res.valueFloat = stakeholderconcernshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := stakeholderconcernshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := stakeholderconcernshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", stakeholderconcernshape.CornerOffsetRatio)
		res.valueFloat = stakeholderconcernshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", stakeholderconcernshape.IsHidden)
		res.valueBool = stakeholderconcernshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", stakeholderconcernshape.IsPresentationOverridden)
		res.valueBool = stakeholderconcernshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = stakeholderconcernshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", stakeholderconcernshape.StrokeWidth)
		res.valueFloat = stakeholderconcernshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", stakeholderconcernshape.StrokeOpacity)
		res.valueFloat = stakeholderconcernshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = stakeholderconcernshape.StrokeDashArray
	case "FontSize":
		res.valueString = stakeholderconcernshape.FontSize
	case "FontColor":
		res.valueString = stakeholderconcernshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range stakeholderconcernshape.ControlPointShapes {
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

func (stakeholdershape *StakeholderShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = stakeholdershape.Name
	case "Stakeholder":
		res.GongFieldValueType = GongFieldValueTypePointer
		if stakeholdershape.Stakeholder != nil {
			res.valueString = stakeholdershape.Stakeholder.Name
			res.ids = stakeholdershape.Stakeholder.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", stakeholdershape.IsExpanded)
		res.valueBool = stakeholdershape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.X)
		res.valueFloat = stakeholdershape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.Y)
		res.valueFloat = stakeholdershape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.Width)
		res.valueFloat = stakeholdershape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.Height)
		res.valueFloat = stakeholdershape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", stakeholdershape.IsHidden)
		res.valueBool = stakeholdershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", stakeholdershape.IsPresentationOverridden)
		res.valueBool = stakeholdershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = stakeholdershape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.FillOpacity)
		res.valueFloat = stakeholdershape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = stakeholdershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.StrokeWidth)
		res.valueFloat = stakeholdershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.StrokeOpacity)
		res.valueFloat = stakeholdershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = stakeholdershape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", stakeholdershape.RX)
		res.valueFloat = stakeholdershape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = stakeholdershape.FontSize
	case "FontWeight":
		res.valueString = stakeholdershape.FontWeight
	case "FontColor":
		res.valueString = stakeholdershape.FontColor
	}
	return
}

func (supportlevel *SupportLevel) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = supportlevel.Name
	case "Tool":
		res.GongFieldValueType = GongFieldValueTypePointer
		if supportlevel.Tool != nil {
			res.valueString = supportlevel.Tool.Name
			res.ids = supportlevel.Tool.GongGetUUID(stage)
		}
	}
	return
}

func (tool *Tool) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = tool.Name
	}
	return
}

func (view *View) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = view.Name
	case "ComputedPrefix":
		res.valueString = view.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", view.IsExpanded)
		res.valueBool = view.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Description":
		res.valueString = view.Description
	case "Concepts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range view.Concepts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_book_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range view.IF_to_book_correspondences {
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

func (viewconceptshape *ViewConceptShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = viewconceptshape.Name
	case "View":
		res.GongFieldValueType = GongFieldValueTypePointer
		if viewconceptshape.View != nil {
			res.valueString = viewconceptshape.View.Name
			res.ids = viewconceptshape.View.GongGetUUID(stage)
		}
	case "Concept":
		res.GongFieldValueType = GongFieldValueTypePointer
		if viewconceptshape.Concept != nil {
			res.valueString = viewconceptshape.Concept.Name
			res.ids = viewconceptshape.Concept.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", viewconceptshape.StartRatio)
		res.valueFloat = viewconceptshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", viewconceptshape.EndRatio)
		res.valueFloat = viewconceptshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := viewconceptshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := viewconceptshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", viewconceptshape.CornerOffsetRatio)
		res.valueFloat = viewconceptshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", viewconceptshape.IsHidden)
		res.valueBool = viewconceptshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", viewconceptshape.IsPresentationOverridden)
		res.valueBool = viewconceptshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = viewconceptshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", viewconceptshape.StrokeWidth)
		res.valueFloat = viewconceptshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", viewconceptshape.StrokeOpacity)
		res.valueFloat = viewconceptshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = viewconceptshape.StrokeDashArray
	case "FontSize":
		res.valueString = viewconceptshape.FontSize
	case "FontColor":
		res.valueString = viewconceptshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range viewconceptshape.ControlPointShapes {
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

func (viewshape *ViewShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = viewshape.Name
	case "View":
		res.GongFieldValueType = GongFieldValueTypePointer
		if viewshape.View != nil {
			res.valueString = viewshape.View.Name
			res.ids = viewshape.View.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", viewshape.IsExpanded)
		res.valueBool = viewshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", viewshape.X)
		res.valueFloat = viewshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", viewshape.Y)
		res.valueFloat = viewshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", viewshape.Width)
		res.valueFloat = viewshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", viewshape.Height)
		res.valueFloat = viewshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", viewshape.IsHidden)
		res.valueBool = viewshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", viewshape.IsPresentationOverridden)
		res.valueBool = viewshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = viewshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", viewshape.FillOpacity)
		res.valueFloat = viewshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = viewshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", viewshape.StrokeWidth)
		res.valueFloat = viewshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", viewshape.StrokeOpacity)
		res.valueFloat = viewshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = viewshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", viewshape.RX)
		res.valueFloat = viewshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = viewshape.FontSize
	case "FontWeight":
		res.valueString = viewshape.FontWeight
	case "FontColor":
		res.valueString = viewshape.FontColor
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
func (analysisneed *AnalysisNeed) GongGetGongstructName() string {
	return "AnalysisNeed"
}

func (concept *Concept) GongGetGongstructName() string {
	return "Concept"
}

func (conceptshape *ConceptShape) GongGetGongstructName() string {
	return "ConceptShape"
}

func (concern *Concern) GongGetGongstructName() string {
	return "Concern"
}

func (concerncompositionshape *ConcernCompositionShape) GongGetGongstructName() string {
	return "ConcernCompositionShape"
}

func (concerninputshape *ConcernInputShape) GongGetGongstructName() string {
	return "ConcernInputShape"
}

func (concernoutputshape *ConcernOutputShape) GongGetGongstructName() string {
	return "ConcernOutputShape"
}

func (concernshape *ConcernShape) GongGetGongstructName() string {
	return "ConcernShape"
}

func (controlpointshape *ControlPointShape) GongGetGongstructName() string {
	return "ControlPointShape"
}

func (deliverable *Deliverable) GongGetGongstructName() string {
	return "Deliverable"
}

func (deliverablecompositionshape *DeliverableCompositionShape) GongGetGongstructName() string {
	return "DeliverableCompositionShape"
}

func (deliverableconceptshape *DeliverableConceptShape) GongGetGongstructName() string {
	return "DeliverableConceptShape"
}

func (deliverableshape *DeliverableShape) GongGetGongstructName() string {
	return "DeliverableShape"
}

func (deliverableviewshape *DeliverableViewShape) GongGetGongstructName() string {
	return "DeliverableViewShape"
}

func (diagram *Diagram) GongGetGongstructName() string {
	return "Diagram"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (libraryshape *LibraryShape) GongGetGongstructName() string {
	return "LibraryShape"
}

func (note *Note) GongGetGongstructName() string {
	return "Note"
}

func (noteconceptshape *NoteConceptShape) GongGetGongstructName() string {
	return "NoteConceptShape"
}

func (notedeliverableshape *NoteDeliverableShape) GongGetGongstructName() string {
	return "NoteDeliverableShape"
}

func (noteshape *NoteShape) GongGetGongstructName() string {
	return "NoteShape"
}

func (notestakeholdershape *NoteStakeholderShape) GongGetGongstructName() string {
	return "NoteStakeholderShape"
}

func (notetaskshape *NoteTaskShape) GongGetGongstructName() string {
	return "NoteTaskShape"
}

func (noteviewshape *NoteViewShape) GongGetGongstructName() string {
	return "NoteViewShape"
}

func (requirement *Requirement) GongGetGongstructName() string {
	return "Requirement"
}

func (requirementconceptshape *RequirementConceptShape) GongGetGongstructName() string {
	return "RequirementConceptShape"
}

func (requirementconcernshape *RequirementConcernShape) GongGetGongstructName() string {
	return "RequirementConcernShape"
}

func (requirementshape *RequirementShape) GongGetGongstructName() string {
	return "RequirementShape"
}

func (requirementviewshape *RequirementViewShape) GongGetGongstructName() string {
	return "RequirementViewShape"
}

func (stakeholder *Stakeholder) GongGetGongstructName() string {
	return "Stakeholder"
}

func (stakeholdercompositionshape *StakeholderCompositionShape) GongGetGongstructName() string {
	return "StakeholderCompositionShape"
}

func (stakeholderconcernshape *StakeholderConcernShape) GongGetGongstructName() string {
	return "StakeholderConcernShape"
}

func (stakeholdershape *StakeholderShape) GongGetGongstructName() string {
	return "StakeholderShape"
}

func (supportlevel *SupportLevel) GongGetGongstructName() string {
	return "SupportLevel"
}

func (tool *Tool) GongGetGongstructName() string {
	return "Tool"
}

func (view *View) GongGetGongstructName() string {
	return "View"
}

func (viewconceptshape *ViewConceptShape) GongGetGongstructName() string {
	return "ViewConceptShape"
}

func (viewshape *ViewShape) GongGetGongstructName() string {
	return "ViewShape"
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
	__gong__rebuildMapString(stage.AnalysisNeeds, &stage.AnalysisNeeds_mapString)

	__gong__rebuildMapString(stage.Concepts, &stage.Concepts_mapString)

	__gong__rebuildMapString(stage.ConceptShapes, &stage.ConceptShapes_mapString)

	__gong__rebuildMapString(stage.Concerns, &stage.Concerns_mapString)

	__gong__rebuildMapString(stage.ConcernCompositionShapes, &stage.ConcernCompositionShapes_mapString)

	__gong__rebuildMapString(stage.ConcernInputShapes, &stage.ConcernInputShapes_mapString)

	__gong__rebuildMapString(stage.ConcernOutputShapes, &stage.ConcernOutputShapes_mapString)

	__gong__rebuildMapString(stage.ConcernShapes, &stage.ConcernShapes_mapString)

	__gong__rebuildMapString(stage.ControlPointShapes, &stage.ControlPointShapes_mapString)

	__gong__rebuildMapString(stage.Deliverables, &stage.Deliverables_mapString)

	__gong__rebuildMapString(stage.DeliverableCompositionShapes, &stage.DeliverableCompositionShapes_mapString)

	__gong__rebuildMapString(stage.DeliverableConceptShapes, &stage.DeliverableConceptShapes_mapString)

	__gong__rebuildMapString(stage.DeliverableShapes, &stage.DeliverableShapes_mapString)

	__gong__rebuildMapString(stage.DeliverableViewShapes, &stage.DeliverableViewShapes_mapString)

	__gong__rebuildMapString(stage.Diagrams, &stage.Diagrams_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.LibraryShapes, &stage.LibraryShapes_mapString)

	__gong__rebuildMapString(stage.Notes, &stage.Notes_mapString)

	__gong__rebuildMapString(stage.NoteConceptShapes, &stage.NoteConceptShapes_mapString)

	__gong__rebuildMapString(stage.NoteDeliverableShapes, &stage.NoteDeliverableShapes_mapString)

	__gong__rebuildMapString(stage.NoteShapes, &stage.NoteShapes_mapString)

	__gong__rebuildMapString(stage.NoteStakeholderShapes, &stage.NoteStakeholderShapes_mapString)

	__gong__rebuildMapString(stage.NoteTaskShapes, &stage.NoteTaskShapes_mapString)

	__gong__rebuildMapString(stage.NoteViewShapes, &stage.NoteViewShapes_mapString)

	__gong__rebuildMapString(stage.Requirements, &stage.Requirements_mapString)

	__gong__rebuildMapString(stage.RequirementConceptShapes, &stage.RequirementConceptShapes_mapString)

	__gong__rebuildMapString(stage.RequirementConcernShapes, &stage.RequirementConcernShapes_mapString)

	__gong__rebuildMapString(stage.RequirementShapes, &stage.RequirementShapes_mapString)

	__gong__rebuildMapString(stage.RequirementViewShapes, &stage.RequirementViewShapes_mapString)

	__gong__rebuildMapString(stage.Stakeholders, &stage.Stakeholders_mapString)

	__gong__rebuildMapString(stage.StakeholderCompositionShapes, &stage.StakeholderCompositionShapes_mapString)

	__gong__rebuildMapString(stage.StakeholderConcernShapes, &stage.StakeholderConcernShapes_mapString)

	__gong__rebuildMapString(stage.StakeholderShapes, &stage.StakeholderShapes_mapString)

	__gong__rebuildMapString(stage.SupportLevels, &stage.SupportLevels_mapString)

	__gong__rebuildMapString(stage.Tools, &stage.Tools_mapString)

	__gong__rebuildMapString(stage.Views, &stage.Views_mapString)

	__gong__rebuildMapString(stage.ViewConceptShapes, &stage.ViewConceptShapes_mapString)

	__gong__rebuildMapString(stage.ViewShapes, &stage.ViewShapes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

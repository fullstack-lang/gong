package models

import svg "github.com/fullstack-lang/gong/lib/svg/go/models"

// gong:export
type Diagram struct {
	//gong:text
	Name string

	LibraryAbstractFields
	AbstractTypeFields

	IsChecked                  bool
	IsEditable_                bool
	IsShowPivotCorrespondences bool

	ShowPrefix bool // display shapes with their prefix

	IF_to_book_correspondences []IF_to_book_correspondence

	DefaultBoxWidth  float64
	DefaultBoxHeigth float64

	Width  float64
	Height float64

	ConcernsWhoseRequirementsNodeIsExpanded []*Concern

	IsRequirementsNodeExpanded bool
	IsViewsNodeExpanded        bool
	IsConceptsNodeExpanded     bool

	Deliverable_Shapes                      []*DeliverableShape
	map_Deliverable_DeliverableShape        map[*Deliverable]*DeliverableShape
	DeliverablesWhoseNodeIsExpanded         []*Deliverable // to be made private once in production (no need to persist)
	DeliverablesWhoseViewsNodeIsExpanded    []*Deliverable
	DeliverablesWhoseConceptsNodeIsExpanded []*Deliverable
	IsPBSNodeExpanded                       bool

	DeliverableComposition_Shapes               []*DeliverableCompositionShape
	map_Deliverable_DeliverableCompositionShape map[*Deliverable]*DeliverableCompositionShape

	IsConcernsNodeExpanded bool

	Concern_Shapes                         []*ConcernShape
	map_Concern_ConcernShape               map[*Concern]*ConcernShape
	ConcernsWhoseNodeIsExpanded            []*Concern // to be made private once in production (no need to persist)ExpandableNodeObject
	ConcernsWhoseInputNodeIsExpanded       []*Concern
	ConcernsWhoseStakeholderNodeIsExpanded []*Concern
	ConcernssWhoseOutputNodeIsExpanded     []*Concern

	ConcernComposition_Shapes           []*ConcernCompositionShape
	map_Concern_ConcernCompositionShape map[*Concern]*ConcernCompositionShape

	ConcernInputShapes         []*ConcernInputShape
	map_Concern_TaskInputShape map[concernDeliverableKey]*ConcernInputShape

	ConcernOutputShapes            []*ConcernOutputShape
	map_Concern_ConcernOutputShape map[concernDeliverableKey]*ConcernOutputShape

	Note_Shapes              []*NoteShape
	map_Note_NoteShape       map[*Note]*NoteShape
	NotesWhoseNodeIsExpanded []*Note
	IsNotesNodeExpanded      bool

	NoteDeliverableShapes         []*NoteDeliverableShape
	map_Note_NoteDeliverableShape map[noteDeliverableKey]*NoteDeliverableShape

	NoteTaskShapes         []*NoteTaskShape
	map_Note_NoteTaskShape map[noteTaskKey]*NoteTaskShape

	NoteResourceShapes         []*NoteStakeholderShape
	map_Note_NoteResourceShape map[noteResourceKey]*NoteStakeholderShape

	NoteViewShapes         []*NoteViewShape
	map_Note_NoteViewShape map[noteViewKey]*NoteViewShape

	NoteConceptShapes         []*NoteConceptShape
	map_Note_NoteConceptShape map[noteConceptKey]*NoteConceptShape

	Stakeholder_Shapes               []*StakeholderShape
	map_Stakeholder_StakeholderShape map[*Stakeholder]*StakeholderShape
	ResourcesWhoseNodeIsExpanded     []*Stakeholder
	IsStakeholdersNodeExpanded       bool

	ResourceComposition_Shapes            []*StakeholderCompositionShape
	map_Resource_ResourceCompositionShape map[*Stakeholder]*StakeholderCompositionShape

	StakeholderConcernShapes                          []*StakeholderConcernShape
	map_StakeholderConcernKey_StakeholderConcernShape map[stakeholderConcernKey]*StakeholderConcernShape

	Requirement_Shapes                      []*RequirementShape
	map_Requirement_RequirementShape        map[*Requirement]*RequirementShape
	RequirementsWhoseNodeIsExpanded         []*Requirement
	RequirementsWhoseConcernsNodeIsExpanded []*Requirement
	RequirementsWhoseViewsNodeIsExpanded    []*Requirement
	RequirementsWhoseConceptsNodeIsExpanded []*Requirement

	RequirementConcernShapes                          []*RequirementConcernShape
	map_RequirementConcernKey_RequirementConcernShape map[requirementConcernKey]*RequirementConcernShape

	RequirementViewShapes                       []*RequirementViewShape
	map_RequirementViewKey_RequirementViewShape map[requirementViewKey]*RequirementViewShape

	RequirementConceptShapes                          []*RequirementConceptShape
	map_RequirementConceptKey_RequirementConceptShape map[requirementConceptKey]*RequirementConceptShape

	View_Shapes                          []*ViewShape
	map_View_ViewShape                   map[*View]*ViewShape
	ViewsWhoseNodeIsExpanded             []*View
	ViewsWhoseDeliverablesNodeIsExpanded []*View
	ViewsWhoseConceptsNodeIsExpanded     []*View
	ViewsWhoseRequirementsNodeIsExpanded []*View
	ViewsWhoseNotesNodeIsExpanded        []*View

	DeliverableViewShapes                       []*DeliverableViewShape
	map_DeliverableViewKey_DeliverableViewShape map[deliverableViewKey]*DeliverableViewShape

	ViewConceptShapes                   []*ViewConceptShape
	map_ViewConceptKey_ViewConceptShape map[viewConceptKey]*ViewConceptShape

	Concept_Shapes                          []*ConceptShape
	map_Concept_ConceptShape                map[*Concept]*ConceptShape
	ConceptsWhoseNodeIsExpanded             []*Concept
	ConceptsWhoseViewsNodeIsExpanded        []*Concept
	ConceptsWhoseDeliverablesNodeIsExpanded []*Concept
	ConceptsWhoseRequirementsNodeIsExpanded []*Concept
	ConceptsWhoseNotesNodeIsExpanded        []*Concept

	DeliverableConceptShapes                          []*DeliverableConceptShape
	map_DeliverableConceptKey_DeliverableConceptShape map[deliverableConceptKey]*DeliverableConceptShape

	map_Deliverable_Rect map[*Deliverable]*svg.Rect
	map_Task_Rect        map[*Concern]*svg.Rect
	map_Note_Rect        map[*Note]*svg.Rect
	map_Stakeholder_Rect map[*Stakeholder]*svg.Rect
	map_Requirement_Rect map[*Requirement]*svg.Rect
	map_View_Rect        map[*View]*svg.Rect
	map_Concept_Rect     map[*Concept]*svg.Rect

	map_SvgRect_DeliverableShape map[*svg.Rect]*DeliverableShape
	map_SvgRect_ConcernShape     map[*svg.Rect]*ConcernShape
	map_SvgRect_NoteShape        map[*svg.Rect]*NoteShape
	map_SvgRect_StakeholderShape map[*svg.Rect]*StakeholderShape
	map_SvgRect_RequirementShape map[*svg.Rect]*RequirementShape
	map_SvgRect_ViewShape        map[*svg.Rect]*ViewShape
	map_SvgRect_ConceptShape     map[*svg.Rect]*ConceptShape
	map_SvgRect_LibraryShape     map[*svg.Rect]*LibraryShape

	Library_Shapes               []*LibraryShape
	map_Library_LibraryShape     map[*Library]*LibraryShape
	map_Library_Rect             map[*Library]*svg.Rect
	IsLibrariesNodeExpanded      bool
	LibrariesWhoseNodeIsExpanded []*Library

	elementWhoseDiagramListIsDisplayed AbstractType
}

func (d *Diagram) IsEditable() bool {
	return d.IsEditable_
}

func (d *Diagram) GetIsChecked() bool                   { return d.IsChecked }
func (d *Diagram) SetIsChecked(b bool)                  { d.IsChecked = b }
func (d *Diagram) GetIsShowPrefix() bool                { return d.ShowPrefix }
func (d *Diagram) SetIsShowPrefix(b bool)               { d.ShowPrefix = b }
func (d *Diagram) GetIsShowPivotCorrespondences() bool  { return d.IsShowPivotCorrespondences }
func (d *Diagram) SetIsShowPivotCorrespondences(b bool) { d.IsShowPivotCorrespondences = b }
func (d *Diagram) GetDefaultBoxWidth() float64          { return d.DefaultBoxWidth }
func (d *Diagram) GetDefaultBoxHeigth() float64         { return d.DefaultBoxHeigth }
func (d *Diagram) GetDiagramListElement() AbstractType  { return d.elementWhoseDiagramListIsDisplayed }
func (d *Diagram) SetDiagramListElement(a AbstractType) { d.elementWhoseDiagramListIsDisplayed = a }
func (d *Diagram) GetIsInAutoLayoutMode() bool          { return false }
func (d *Diagram) SetIsInAutoLayoutMode(b bool)         {}

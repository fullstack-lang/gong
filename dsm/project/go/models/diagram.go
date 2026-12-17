package models

import (
	"time"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

type Diagram struct {
	//gong:text
	Name string

	DefaultBoxWidth  float64
	DefaultBoxHeigth float64

	// date format for task shapes. If "", use "2006-01-02"
	// date format is go date format convention
	DateFormat string

	// computed
	Width  float64
	Height float64

	// The following field are used when the diagram is a time diagram
	//gong:accordion-start "Time Diagram"
	IsTimeDiagram   bool
	TimeDiagramType TimeDiagramTypeEnum

	// dates computed from tasks of the gantt
	ComputedStart    time.Time
	ComputedEnd      time.Time
	ComputedDuration time.Duration

	DrawVerticalTimeLines          bool
	DrawSecondaryVerticalTimeLines bool

	HideWeekendsPeriod bool

	DisplayOverload bool

	// start and end dates if manual setup is true
	UseManualStartAndEndDates bool
	ManualStart               time.Time
	ManualEnd                 time.Time

	// TimeStep is the step between ticks
	TimeStep int

	// TimeStepScale is the scale of the time step
	TimeStepScale TimeStepScaleEnum

	// SecondaryTimeStep is the step between ticks for the secondary time scale
	SecondaryTimeStep int

	// SecondaryTimeStepScale is the scale of the secondary time step (optional)
	SecondaryTimeStepScale TimeStepScaleEnum

	LaneHeight           float64
	RatioBarToLaneHeight float64
	YTopMargin           float64

	XLeftText  float64
	TextHeight float64

	XLeftLanes   float64
	XRightMargin float64

	ArrowLengthToTheRightOfStartBar float64
	ArrowTipLenght                  float64

	TimeLine_Color       string
	TimeLine_FillOpacity float64
	TimeLine_Stroke      string
	TimeLine_StrokeWidth float64

	Group_Stroke          string
	Group_StrokeWidth     float64
	Group_StrokeDashArray string

	DateYOffset float64

	//gong:accordion-end
	AlignOnBeginningOfTimeScale bool

	LibraryAbstractFields
	AbstractTypeFields

	IsChecked   bool
	IsEditable_ bool

	IsShowPrefix bool // display shapes with their prefix

	//gong:accordion-start "Layout"
	IsInAutoLayoutMode    bool
	LayoutIgnoreTasks     bool
	LayoutIgnoreProducts  bool
	//gong:accordion-end
	LayoutIgnoreResources bool

	Product_Shapes              []*ProductShape
	map_Product_ProductShape    map[*Product]*ProductShape
	ProductsWhoseNodeIsExpanded []*Product // to be made private once in production (no need to persist)
	IsPBSNodeExpanded           bool

	ProductComposition_Shapes           []*ProductCompositionShape
	map_Product_ProductCompositionShape map[*Product]*ProductCompositionShape

	ProductReference_Shapes           []*ProductReferenceShape
	map_Product_ProductReferenceShape map[productReferenceKey]*ProductReferenceShape

	IsWBSNodeExpanded bool

	Task_Shapes                         []*TaskShape
	map_Task_TaskShape                  map[*Task]*TaskShape
	TasksWhoseNodeIsExpanded            []*Task // to be made private once in production (no need to persist)ExpandableNodeObject
	TasksWhoseInputNodeIsExpanded       []*Task
	TasksWhoseOutputNodeIsExpanded      []*Task
	TasksWhosePredecessorNodeIsExpanded []*Task
	TasksWhoseResourceNodeIsExpanded    []*Task

	IsTaskGroupsNodeExpanded      bool
	TaskGroupShapes               []*TaskGroupShape
	map_TaskGroup_TaskGroupShape  map[*TaskGroup]*TaskGroupShape
	TaskGroupsWhoseNodeIsExpanded []*TaskGroup

	TaskComposition_Shapes        []*TaskCompositionShape
	map_Task_TaskCompositionShape map[*Task]*TaskCompositionShape

	TaskInputShapes         []*TaskInputShape
	map_Task_TaskInputShape map[taskProductKey]*TaskInputShape

	TaskOutputShapes         []*TaskOutputShape
	map_Task_TaskOutputShape map[taskProductKey]*TaskOutputShape

	TaskPredecessorShapes         []*TaskPredecessorShape
	map_Task_TaskPredecessorShape map[taskPredecessorKey]*TaskPredecessorShape

	Note_Shapes              []*NoteShape
	map_Note_NoteShape       map[*Note]*NoteShape
	NotesWhoseNodeIsExpanded []*Note
	IsNotesNodeExpanded      bool

	NoteProductShapes         []*NoteProductShape
	map_Note_NoteProductShape map[noteProductKey]*NoteProductShape

	NoteTaskShapes         []*NoteTaskShape
	map_Note_NoteTaskShape map[noteTaskKey]*NoteTaskShape

	NoteResourceShapes         []*NoteResourceShape
	map_Note_NoteResourceShape map[noteResourceKey]*NoteResourceShape

	Resource_Shapes                  []*ResourceShape
	map_Resource_ResourceShape       map[*Resource]*ResourceShape
	ResourcesWhoseNodeIsExpanded     []*Resource
	ResourcesWhoseTaskNodeIsExpanded []*Resource
	IsResourcesNodeExpanded          bool

	ResourceComposition_Shapes            []*ResourceCompositionShape
	map_Resource_ResourceCompositionShape map[*Resource]*ResourceCompositionShape

	ResourceTaskShapes                 []*ResourceTaskShape
	map_ResourceTask_ResourceTaskShape map[*ResourceTask]*ResourceTaskShape

	map_Product_Rect  map[*Product]*svg.Rect
	map_Task_Rect     map[*Task]*svg.Rect
	map_Note_Rect     map[*Note]*svg.Rect
	map_Resource_Rect map[*Resource]*svg.Rect

	map_SvgRect_ProductShape  map[*svg.Rect]*ProductShape
	map_SvgRect_TaskShape     map[*svg.Rect]*TaskShape
	map_SvgRect_NoteShape     map[*svg.Rect]*NoteShape
	map_SvgRect_ResourceShape map[*svg.Rect]*ResourceShape

	// within the tree branch of one diagram, when an element is present in more than one diagram,
	// it is possible to access it via a list. Only one element have a list that is available per diagram.
	diagramListElement AbstractType
}

func (d *Diagram) IsEditable() bool {
	return d.IsEditable_
}

func (d *Diagram) SetEditable(v bool) {
	d.IsEditable_ = v
}

func (d *Diagram) GetDefaultBoxHeigth() float64 {
	return d.DefaultBoxHeigth
}

func (d *Diagram) GetDefaultBoxWidth() float64 {
	return d.DefaultBoxWidth
}

func (d *Diagram) GetDiagramListElement() AbstractType {
	return d.diagramListElement
}

func (d *Diagram) GetTaskRect(task *Task) *svg.Rect {
	if d.map_Task_Rect == nil {
		return nil
	}
	return d.map_Task_Rect[task]
}

func (d *Diagram) SetDiagramListElement(v AbstractType) {
	d.diagramListElement = v
}

func (d *Diagram) GetIsChecked() bool {
	return d.IsChecked
}

func (d *Diagram) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *Diagram) GetIsShowPrefix() bool {
	return d.IsShowPrefix
}

func (d *Diagram) SetIsShowPrefix(v bool) {
	d.IsShowPrefix = v
}

func (d *Diagram) GetIsInAutoLayoutMode() bool {
	return d.IsInAutoLayoutMode
}

func (d *Diagram) SetIsInAutoLayoutMode(v bool) {
	d.IsInAutoLayoutMode = v
}

func (d *Diagram) HasSecondaryTimeScale() bool {
	return d.SecondaryTimeStepScale != "" &&
		d.SecondaryTimeStepScale != NONE
}

func (d *Diagram) IsResourceContributionTimeDiagram() bool {
	return d != nil && d.IsTimeDiagram && d.TimeDiagramType == TIME_DIAGRAM_RESOURCE_CONTRIBUTION
}

func (d *Diagram) IsTaskGroupTimeDiagram() bool {
	return d != nil && d.IsTimeDiagram && d.TimeDiagramType != TIME_DIAGRAM_RESOURCE_CONTRIBUTION
}

package models

import (
	"fmt"
	"strings"
	"time"
)

// Note brings information to a diagram
type Note struct {
	//gong:text width:300 height:300
	Name string

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields

	Products  []*Product
	Tasks     []*Task
	Resources []*Resource
}

type Task struct {
	//gong:text width:300 height:300
	Name string

	//gong:text width:300 height:300
	Description string

	//gong:time-form-only
	Start time.Time

	//gong:time-form-only
	End time.Time

	IsAllDay bool

	IsMilestone bool

	TaskGroups []*TaskGroup

	//gong:accordion-start "Predecessors"
	Predecessors []*Task

	DependencyType DependencyTypeEnum

	DependencyDurationYears  float64
	DependencyDurationMonths float64
	DependencyDurationWeeks  float64
	DependencyDurationDays   float64
	DependencyDurationHours  float64
	//gong:accordion-end

	//gong:accordion-start "Duration"
	IsEndDateComputedFromDuration bool
	DurationYears                 float64
	DurationMonths                float64
	DurationWeeks                 float64
	DurationDays                  float64
	//gong:accordion-end
	DurationHours float64

	Inputs []*Product

	Outputs []*Product

	SubTasks []*Task

	// Completion Management
	//gong:accordion-start "Completion Display"
	IsWithCompletion bool
	//gong:accordion-end
	Completion CompletionEnum

	// a red diamond a text anchor will be displayed
	TaskGroupsToDisplay []*TaskGroup

	//gong:accordion-start "Custom positions"
	TextPosition TextPositionEnum
	XOffset      float64
	//gong:accordion-end
	YOffset float64

	IsImport       bool
	ReferencedTask *Task

	IsInputsNodeExpanded    bool
	IsOutputsNodeExpanded   bool
	IsResourcesNodeExpanded bool

	// resourceTasks are computed from [models.ResourceTask]
	// this is a computed field, therefore, not exported
	resourceTasks []*ResourceTask

	// parentTask is a computed field
	// since a Task belongs to at most one WBS,
	// a parentTask is computed at each UX look. It can be null if the
	// task is a root task or an orphaned task
	parentTask *Task

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

// DependencyTypeEnum defines standard task dependency types (PMBOK / PDM)
type DependencyTypeEnum string

const (
	NO_DEPENDENCY    DependencyTypeEnum = "NO_DEPENDENCY"
	FINISH_TO_START  DependencyTypeEnum = "FINISH_TO_START"  // Start from End (FS)
	START_TO_START   DependencyTypeEnum = "START_TO_START"   // Start from Start (SS)
	FINISH_TO_FINISH DependencyTypeEnum = "FINISH_TO_FINISH" // End from End (FF)
	START_TO_FINISH  DependencyTypeEnum = "START_TO_FINISH"  // End from Start (SF)
)

// TextPositionEnum
type TextPositionEnum string

const (
	TEXT_POSITION_TOP    TextPositionEnum = "POSITION_TOP"
	TEXT_POSITION_BOTTOM TextPositionEnum = "POSITION_BOTTOM"
	TEXT_POSITION_LEFT   TextPositionEnum = "POSITION_LEFT"
	TEXT_POSITION_RIGHT  TextPositionEnum = "POSITION_RIGHT"
	TEXT_POSITION_CENTER TextPositionEnum = "POSITION_CENTER"
)

// CompletionEnum
type CompletionEnum string

const (
	PERCENT_100 CompletionEnum = "100 %"
	PERCENT_075 CompletionEnum = "75 %"
	PERCENT_050 CompletionEnum = "50 %"
	PERCENT_025 CompletionEnum = "25 %"
	PERCENT_000 CompletionEnum = "0 %"
)

// TimeStepScaleEnum
type TimeStepScaleEnum string

const (
	NONE   TimeStepScaleEnum = "NONE"
	YEARS  TimeStepScaleEnum = "YEARS"
	MONTHS TimeStepScaleEnum = "MONTHS"
	WEEKS  TimeStepScaleEnum = "WEEKS"
	DAYS   TimeStepScaleEnum = "DAYS"
)

// TimeDiagramTypeEnum defines the layout mode when IsTimeDiagram is true
type TimeDiagramTypeEnum string

const (
	TIME_DIAGRAM_TASK_GROUPS           TimeDiagramTypeEnum = "TASK_GROUPS"
	TIME_DIAGRAM_RESOURCE_CONTRIBUTION TimeDiagramTypeEnum = "RESOURCE_CONTRIBUTION"
)

// A TaskGroup is a set of task.
// A task can belong to multiple task groups.
// A TaskGroup is used to be displayed in a single lane when the diagram is a time diagram.
type TaskGroup struct {
	//gong:text
	Name string

	LibraryAbstractFields
	AbstractTypeFields

	Tasks []*Task
}

// GONGDOC(NoteSemantic): Note on the models semantic
//
// [models.Product] and [models.Task] are in Product Breakdown Structure (PBS)
// and Work Breakdown Structure (WBS)
// PBS/WBS have 2 invariants that are enforced at each UX loop:
// - They are Trees
// - A [models.Product]/[models.Task] belongs to at most one PBS/WBS.
// Those invariants allow prefix and parent to be computed at each UX loop
const NoteSemantic = ""

type Product struct {
	//gong:text width:300 height:300
	Name string

	//gong:text width:300 height:300
	Description string

	SubProducts []*Product

	// producers are computed from [models.Task.Outputs]
	// this is a computed field, therefore, not exported
	producers               []*Task
	IsProducersNodeExpanded bool

	// consumers are computed from [models.Task.Inputs]
	// this is a computed field, therefore, not exported
	consumers               []*Task
	IsConsumersNodeExpanded bool

	// parentProduct is a computed field
	// since a Product belongs to at most one WBS,
	// a parentProduct is computed at each UX look. It can be null if the
	// product is a root product or an orphaned product
	parentProduct *Product

	IsImport          bool
	ReferencedProduct *Product

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields
}

type Resource struct {
	//gong:text width:300 height:300
	Name string

	//gong:text width:300 height:300
	Description string

	SubResources []*Resource

	IsTasksNodeExpanded bool

	// resourceTasks are computed from [models.ResourceTask]
	// this is a computed field, therefore, not exported
	resourceTasks []*ResourceTask

	// parentResource is a computed field
	// since a Resource belongs to at most one RBS,
	// a parentResource is computed at each UX look. It can be null if the
	// resource is a root resource or an orphaned resource
	parentResource *Resource

	LibraryAbstractFields
	AbstractTypeFields
	TreeAbstractTypeFields

	IsImport           bool
	ReferencedResource *Resource
}

// RACIEnum defines standard RACI responsibility assignment roles
type RACIEnum string

const (
	RACI_NONE                    RACIEnum = "NONE"
	RACI_RESPONSIBLE             RACIEnum = "R"
	RACI_ACCOUNTABLE             RACIEnum = "A"
	RACI_RESPONSIBLE_ACCOUNTABLE RACIEnum = "R/A"
	RACI_CONSULTED               RACIEnum = "C"
	RACI_INFORMED                RACIEnum = "I"
)

// ResourceTask represents the association between a Resource and a Task,
// optionally carrying RACI responsibility and contribution percentage.
type ResourceTask struct {
	//gong:text
	Name string

	Resource *Resource
	Task     *Task

	RACI RACIEnum

	// ContributionPercentage is the percentage of the resource's time contributed
	// during the task duration (e.g. 20 for 20%).
	ContributionPercentage float64

	LibraryAbstractFields
	AbstractTypeFields
}

// FormatLabel returns a concise summary of RACI and ContributionPercentage (e.g. "R (20%)"),
// or an empty string if neither is set.
func (rt *ResourceTask) FormatLabel() string {
	if rt == nil {
		return ""
	}
	var parts []string
	if rt.RACI != "" && rt.RACI != RACI_NONE {
		parts = append(parts, string(rt.RACI))
	}
	if rt.ContributionPercentage > 0 {
		parts = append(parts, fmt.Sprintf("%g%%", rt.ContributionPercentage))
	}
	return strings.Join(parts, " - ")
}

var (
	_ AbstractType = (*Product)(nil)
	_ AbstractType = (*Library)(nil)
	_ AbstractType = (*Task)(nil)
	_ AbstractType = (*Note)(nil)
	_ AbstractType = (*Resource)(nil)
	_ AbstractType = (*ResourceTask)(nil)
	_ AbstractType = (*TaskGroup)(nil)
)

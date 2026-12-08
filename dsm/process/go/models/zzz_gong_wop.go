// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type AllocatedProcessShape_WOP struct {
	// insertion point

	Name string
}

func (from *AllocatedProcessShape) GongCopyBasicFields(to *AllocatedProcessShape) {
	// insertion point
	to.Name = from.Name
}

type AllocatedResourceShape_WOP struct {
	// insertion point

	Name string
}

func (from *AllocatedResourceShape) GongCopyBasicFields(to *AllocatedResourceShape) {
	// insertion point
	to.Name = from.Name
}

type ControlFlow_WOP struct {
	// insertion point

	Name string

	Description string

	Guard string

	ComputedPrefix string

	IsExpanded bool

	IsDatasNodeExpanded bool
}

func (from *ControlFlow) GongCopyBasicFields(to *ControlFlow) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.Guard = from.Guard
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsDatasNodeExpanded = from.IsDatasNodeExpanded
}

type ControlFlowShape_WOP struct {
	// insertion point

	Name string

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *ControlFlowShape) GongCopyBasicFields(to *ControlFlowShape) {
	// insertion point
	to.Name = from.Name
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type Data_WOP struct {
	// insertion point

	Name string

	Acronym string

	Description string

	IsSubDatasNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	SVG string

	IsSVG48x48 bool
}

func (from *Data) GongCopyBasicFields(to *Data) {
	// insertion point
	to.Name = from.Name
	to.Acronym = from.Acronym
	to.Description = from.Description
	to.IsSubDatasNodeExpanded = from.IsSubDatasNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
}

type DataFlow_WOP struct {
	// insertion point

	Name string

	Description string

	Direction DataFlowDirection

	ComputedPrefix string

	IsExpanded bool

	Type DataFlowType

	IsDatasNodeExpanded bool
}

func (from *DataFlow) GongCopyBasicFields(to *DataFlow) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.Direction = from.Direction
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.Type = from.Type
	to.IsDatasNodeExpanded = from.IsDatasNodeExpanded
}

type DataFlowShape_WOP struct {
	// insertion point

	Name string

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *DataFlowShape) GongCopyBasicFields(to *DataFlowShape) {
	// insertion point
	to.Name = from.Name
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type DataShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string
}

func (from *DataShape) GongCopyBasicFields(to *DataShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
}

type DataStore_WOP struct {
	// insertion point

	Name string

	Acronym string

	Description string

	IsSubDataStoresNodeExpanded bool

	IsDatasNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	SVG string

	IsSVG48x48 bool
}

func (from *DataStore) GongCopyBasicFields(to *DataStore) {
	// insertion point
	to.Name = from.Name
	to.Acronym = from.Acronym
	to.Description = from.Description
	to.IsSubDataStoresNodeExpanded = from.IsSubDataStoresNodeExpanded
	to.IsDatasNodeExpanded = from.IsDatasNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
}

type DataStoreShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string
}

func (from *DataStoreShape) GongCopyBasicFields(to *DataStoreShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
}

type DiagramProcess_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsChecked bool

	IsEditable_ bool

	IsShowPrefix bool

	IsShowPivotCorrespondences bool

	DefaultBoxWidth float64

	DefaultBoxHeigth float64

	Width float64

	Height float64

	IsProcesssNodeExpanded bool

	IsParticipantsNodeExpanded bool

	IsExternalParticipantsNodeExpanded bool

	IsDataStoresNodeExpanded bool

	IsNotesNodeExpanded bool
}

func (from *DiagramProcess) GongCopyBasicFields(to *DiagramProcess) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsChecked = from.IsChecked
	to.IsEditable_ = from.IsEditable_
	to.IsShowPrefix = from.IsShowPrefix
	to.IsShowPivotCorrespondences = from.IsShowPivotCorrespondences
	to.DefaultBoxWidth = from.DefaultBoxWidth
	to.DefaultBoxHeigth = from.DefaultBoxHeigth
	to.Width = from.Width
	to.Height = from.Height
	to.IsProcesssNodeExpanded = from.IsProcesssNodeExpanded
	to.IsParticipantsNodeExpanded = from.IsParticipantsNodeExpanded
	to.IsExternalParticipantsNodeExpanded = from.IsExternalParticipantsNodeExpanded
	to.IsDataStoresNodeExpanded = from.IsDataStoresNodeExpanded
	to.IsNotesNodeExpanded = from.IsNotesNodeExpanded
}

type ExternalParticipant_WOP struct {
	// insertion point

	Name string

	IsProcessResource bool

	Description string

	SVG string

	IsSVG48x48 bool

	IsResourcesNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	IsProcessesNodeExpanded bool
}

func (from *ExternalParticipant) GongCopyBasicFields(to *ExternalParticipant) {
	// insertion point
	to.Name = from.Name
	to.IsProcessResource = from.IsProcessResource
	to.Description = from.Description
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
	to.IsResourcesNodeExpanded = from.IsResourcesNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsProcessesNodeExpanded = from.IsProcessesNodeExpanded
}

type ExternalParticipantShape_WOP struct {
	// insertion point

	Name string

	IsExpanded bool

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	TailHeigth float64
}

func (from *ExternalParticipantShape) GongCopyBasicFields(to *ExternalParticipantShape) {
	// insertion point
	to.Name = from.Name
	to.IsExpanded = from.IsExpanded
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.TailHeigth = from.TailHeigth
}

type Library_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsRootLibrary bool

	IsSubLibrariesNodeExpanded bool

	NbPixPerCharacter float64

	LogoSVGFile string

	IsProcessesNodeExpanded bool

	IsDataFlowsNodeExpanded bool

	IsDatasNodeExpanded bool

	IsDataStoresNodeExpanded bool

	IsResourcesNodeExpanded bool

	IsNotesNodeExpanded bool

	IsExpandedTmp bool
}

func (from *Library) GongCopyBasicFields(to *Library) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsRootLibrary = from.IsRootLibrary
	to.IsSubLibrariesNodeExpanded = from.IsSubLibrariesNodeExpanded
	to.NbPixPerCharacter = from.NbPixPerCharacter
	to.LogoSVGFile = from.LogoSVGFile
	to.IsProcessesNodeExpanded = from.IsProcessesNodeExpanded
	to.IsDataFlowsNodeExpanded = from.IsDataFlowsNodeExpanded
	to.IsDatasNodeExpanded = from.IsDatasNodeExpanded
	to.IsDataStoresNodeExpanded = from.IsDataStoresNodeExpanded
	to.IsResourcesNodeExpanded = from.IsResourcesNodeExpanded
	to.IsNotesNodeExpanded = from.IsNotesNodeExpanded
	to.IsExpandedTmp = from.IsExpandedTmp
}

type Note_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsTasksNodeExpanded bool

	IsDataFlowsNodeExpanded bool

	IsControlFlowsNodeExpanded bool
}

func (from *Note) GongCopyBasicFields(to *Note) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsTasksNodeExpanded = from.IsTasksNodeExpanded
	to.IsDataFlowsNodeExpanded = from.IsDataFlowsNodeExpanded
	to.IsControlFlowsNodeExpanded = from.IsControlFlowsNodeExpanded
}

type NoteControlFlowShape_WOP struct {
	// insertion point

	Name string

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *NoteControlFlowShape) GongCopyBasicFields(to *NoteControlFlowShape) {
	// insertion point
	to.Name = from.Name
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type NoteDataFlowShape_WOP struct {
	// insertion point

	Name string

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *NoteDataFlowShape) GongCopyBasicFields(to *NoteDataFlowShape) {
	// insertion point
	to.Name = from.Name
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type NoteShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string
}

func (from *NoteShape) GongCopyBasicFields(to *NoteShape) {
	// insertion point
	to.Name = from.Name
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
}

type NoteTaskShape_WOP struct {
	// insertion point

	Name string

	StartRatio float64

	EndRatio float64

	StartOrientation OrientationType

	EndOrientation OrientationType

	CornerOffsetRatio float64

	IsHidden bool

	IsPresentationOverridden bool

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	FontSize string

	FontColor string
}

func (from *NoteTaskShape) GongCopyBasicFields(to *NoteTaskShape) {
	// insertion point
	to.Name = from.Name
	to.StartRatio = from.StartRatio
	to.EndRatio = from.EndRatio
	to.StartOrientation = from.StartOrientation
	to.EndOrientation = from.EndOrientation
	to.CornerOffsetRatio = from.CornerOffsetRatio
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.FontSize = from.FontSize
	to.FontColor = from.FontColor
}

type Participant_WOP struct {
	// insertion point

	Name string

	IsProcessResource bool

	Description string

	SVG string

	IsSVG48x48 bool

	IsResourcesNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	IsTasksNodeExpanded bool

	IsControlFlowsNodeExpanded bool

	IsDataFlowsNodeExpanded bool
}

func (from *Participant) GongCopyBasicFields(to *Participant) {
	// insertion point
	to.Name = from.Name
	to.IsProcessResource = from.IsProcessResource
	to.Description = from.Description
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
	to.IsResourcesNodeExpanded = from.IsResourcesNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsTasksNodeExpanded = from.IsTasksNodeExpanded
	to.IsControlFlowsNodeExpanded = from.IsControlFlowsNodeExpanded
	to.IsDataFlowsNodeExpanded = from.IsDataFlowsNodeExpanded
}

type ParticipantShape_WOP struct {
	// insertion point

	Name string

	IsExpanded bool

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string

	WidthWeight float64
}

func (from *ParticipantShape) GongCopyBasicFields(to *ParticipantShape) {
	// insertion point
	to.Name = from.Name
	to.IsExpanded = from.IsExpanded
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
	to.WidthWeight = from.WidthWeight
}

type Process_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	SVG string

	IsSVG48x48 bool

	IsSubProcessNodeExpanded bool

	IsDataFlowsNodeExpanded bool
}

func (from *Process) GongCopyBasicFields(to *Process) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
	to.IsSubProcessNodeExpanded = from.IsSubProcessNodeExpanded
	to.IsDataFlowsNodeExpanded = from.IsDataFlowsNodeExpanded
}

type ProcessShape_WOP struct {
	// insertion point

	Name string

	IsExpanded bool

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string
}

func (from *ProcessShape) GongCopyBasicFields(to *ProcessShape) {
	// insertion point
	to.Name = from.Name
	to.IsExpanded = from.IsExpanded
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
}

type Resource_WOP struct {
	// insertion point

	Name string

	Acronym string

	Description string

	IsSubResourcesNodeExpanded bool

	ComputedPrefix string

	IsExpanded bool

	SVG string

	IsSVG48x48 bool
}

func (from *Resource) GongCopyBasicFields(to *Resource) {
	// insertion point
	to.Name = from.Name
	to.Acronym = from.Acronym
	to.Description = from.Description
	to.IsSubResourcesNodeExpanded = from.IsSubResourcesNodeExpanded
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.SVG = from.SVG
	to.IsSVG48x48 = from.IsSVG48x48
}

type Task_WOP struct {
	// insertion point

	Name string

	Description string

	ComputedPrefix string

	IsExpanded bool

	IsStartTask bool

	IsEndTask bool

	IsForkJoin bool

	IsDecisionNode bool

	IsTaskNameNotProcessName bool
}

func (from *Task) GongCopyBasicFields(to *Task) {
	// insertion point
	to.Name = from.Name
	to.Description = from.Description
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsStartTask = from.IsStartTask
	to.IsEndTask = from.IsEndTask
	to.IsForkJoin = from.IsForkJoin
	to.IsDecisionNode = from.IsDecisionNode
	to.IsTaskNameNotProcessName = from.IsTaskNameNotProcessName
}

type TaskShape_WOP struct {
	// insertion point

	Name string

	IsExpanded bool

	IsVertical bool

	IsNameDisplayed bool

	X float64

	Y float64

	Width float64

	Height float64

	IsHidden bool

	IsPresentationOverridden bool

	Color string

	FillOpacity float64

	Stroke string

	StrokeWidth float64

	StrokeOpacity float64

	StrokeDashArray string

	RX float64

	FontSize string

	FontWeight string

	FontColor string
}

func (from *TaskShape) GongCopyBasicFields(to *TaskShape) {
	// insertion point
	to.Name = from.Name
	to.IsExpanded = from.IsExpanded
	to.IsVertical = from.IsVertical
	to.IsNameDisplayed = from.IsNameDisplayed
	to.X = from.X
	to.Y = from.Y
	to.Width = from.Width
	to.Height = from.Height
	to.IsHidden = from.IsHidden
	to.IsPresentationOverridden = from.IsPresentationOverridden
	to.Color = from.Color
	to.FillOpacity = from.FillOpacity
	to.Stroke = from.Stroke
	to.StrokeWidth = from.StrokeWidth
	to.StrokeOpacity = from.StrokeOpacity
	to.StrokeDashArray = from.StrokeDashArray
	to.RX = from.RX
	to.FontSize = from.FontSize
	to.FontWeight = from.FontWeight
	to.FontColor = from.FontColor
}

// end of insertion point

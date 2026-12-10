package models

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) generateTimeDiagram(diagram *Diagram, svgObject *svg.SVG) {

	layer := svgObject.Layers[0]

	verticalLinesLayer := (&svg.Layer{Name: "Vertical Line Layers"})
	svgObject.Layers = append(svgObject.Layers, verticalLinesLayer)

	// If no duration, return early to prevent division by zero
	if diagram.HideWeekendsPeriod {
		if diagram.workDurationBetween(diagram.ComputedStart, diagram.ComputedEnd) <= 0 {
			return
		}
	} else if diagram.ComputedDuration == 0 {
		return
	}

	LaneHeight := diagram.LaneHeight
	RatioBarToLaneHeight := diagram.RatioBarToLaneHeight
	barHeigth := LaneHeight * RatioBarToLaneHeight

	var nbVisibleTaskGroups int
	for _, taskGroupShape := range diagram.TaskGroupShapes {
		if !taskGroupShape.IsHidden {
			nbVisibleTaskGroups++
		}
	}

	yTimeLine := LaneHeight*float64(nbVisibleTaskGroups) + diagram.YTopMargin

	// Time Line
	timeLine := new(svg.Line)
	timeLine.Name = "Time Line"
	timeLine.X1 = diagram.XLeftLanes
	timeLine.Y1 = yTimeLine
	timeLine.X2 = diagram.XRightMargin
	timeLine.Y2 = yTimeLine

	timeLine.Color = diagram.TimeLine_Color
	timeLine.FillOpacity = diagram.TimeLine_FillOpacity
	timeLine.Stroke = diagram.TimeLine_Stroke
	timeLine.StrokeWidth = diagram.TimeLine_StrokeWidth

	layer.Lines = append(layer.Lines, timeLine)

	// Dates
	DateYOffset := diagram.DateYOffset

	// put a date for every tick according to scale
	stager.drawTimeLine(diagram, diagram.XLeftLanes, diagram.XRightMargin, yTimeLine, DateYOffset, layer, verticalLinesLayer, diagram.YTopMargin)

	if diagram.HasSecondaryTimeScale() {
		dateYOffset := diagram.DateYOffset
		if dateYOffset <= 0 {
			dateYOffset = 15.0
		}
		textHeight := diagram.TextHeight
		if textHeight <= 0 {
			textHeight = 15.0
		}
		dateMargin := dateYOffset + textHeight + 5.0
		ySecondaryTimeLine := yTimeLine + dateMargin

		secondaryTimeLine := new(svg.Line)
		secondaryTimeLine.Name = "Secondary Time Line"
		secondaryTimeLine.X1 = diagram.XLeftLanes
		secondaryTimeLine.Y1 = ySecondaryTimeLine
		secondaryTimeLine.X2 = diagram.XRightMargin
		secondaryTimeLine.Y2 = ySecondaryTimeLine

		secondaryTimeLine.Color = diagram.TimeLine_Color
		secondaryTimeLine.FillOpacity = diagram.TimeLine_FillOpacity
		secondaryTimeLine.Stroke = diagram.TimeLine_Stroke
		secondaryTimeLine.StrokeWidth = diagram.TimeLine_StrokeWidth

		layer.Lines = append(layer.Lines, secondaryTimeLine)

		stager.drawSecondaryTimeLine(diagram, diagram.XLeftLanes, diagram.XRightMargin, ySecondaryTimeLine, DateYOffset, layer, verticalLinesLayer, diagram.YTopMargin, yTimeLine)
	}

	// Lanes
	currentY := diagram.YTopMargin
	laneIndex := 0

	// vertical separator for lane headers
	headerSeparator := new(svg.Line)
	headerSeparator.Name = "Header Separator"
	layer.Lines = append(layer.Lines, headerSeparator)
	headerSeparator.X1 = diagram.XLeftLanes
	headerSeparator.X2 = diagram.XLeftLanes
	headerSeparator.Y1 = diagram.YTopMargin
	headerSeparator.Y2 = yTimeLine
	headerSeparator.Stroke = "darkgrey"
	headerSeparator.StrokeWidth = 1.0

	mapTaskGroup_TextY := make(map[*TaskGroup]float64, 0)

	for _, taskGroupShape := range diagram.TaskGroupShapes {
		if taskGroupShape.IsHidden {
			continue
		}
		taskGroup := taskGroupShape.TaskGroup

		laneSVG := new(svg.Rect)
		layer.Rects = append(layer.Rects, laneSVG)
		laneSVG.Name = taskGroup.Name
		laneSVG.X = diagram.XLeftLanes
		laneSVG.Y = currentY

		laneSVG.Width = diagram.XRightMargin - diagram.XLeftLanes
		laneSVG.Height = LaneHeight

		laneSVG.Color = "lightgrey"
		laneSVG.FillOpacity = 0.2

		if laneIndex%2 == 0 {
			laneSVG.Color = "white"
			laneSVG.FillOpacity = 0.8
		}
		laneIndex = laneIndex + 1
		laneSVG.StrokeWidth = 1.5

		if taskGroup == nil {
			continue
		}

		taskGroupShape := diagram.map_TaskGroup_TaskGroupShape[taskGroup]

		if taskGroupShape != nil {
			if taskGroupShape.GetIsPresentationOverridden() {
				if taskGroupShape.GetColor() != "" {
					laneSVG.Color = taskGroupShape.GetColor()
				}
				if taskGroupShape.GetFillOpacity() != 0 {
					laneSVG.FillOpacity = taskGroupShape.GetFillOpacity()
				}
				if taskGroupShape.GetStroke() != "" {
					laneSVG.Stroke = taskGroupShape.GetStroke()
				}
				if taskGroupShape.GetStrokeWidth() != 0 {
					laneSVG.StrokeWidth = taskGroupShape.GetStrokeWidth()
				}
				if taskGroupShape.GetStrokeOpacity() != 0 {
					laneSVG.StrokeOpacity = taskGroupShape.GetStrokeOpacity()
				}
				if taskGroupShape.GetStrokeDashArray() != "" && taskGroupShape.GetStrokeDashArray() != "none" {
					laneSVG.StrokeDashArray = taskGroupShape.GetStrokeDashArray()
				}
				laneSVG.RX = taskGroupShape.GetRX()
			} else {
				taskGroupShape.SetColor(laneSVG.Color)
				taskGroupShape.SetFillOpacity(laneSVG.FillOpacity)
				taskGroupShape.SetStroke(laneSVG.Stroke)
				taskGroupShape.SetStrokeWidth(laneSVG.StrokeWidth)
				taskGroupShape.SetStrokeOpacity(laneSVG.StrokeOpacity)
				taskGroupShape.SetStrokeDashArray(laneSVG.StrokeDashArray)
				taskGroupShape.SetRX(laneSVG.RX)
			}
		}

		onSelectTaskGroup := func() {
			clearStagerNavigationHighlight(stager)
			if stager.stage != nil {
				stager.stage.CommitWithSuspendedCallbacks()
			}
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(taskGroup, "TaskGroup")
			}
			if taskGroupShape != nil {
				fillUpShapeAppearanceForm(stager, taskGroupShape)
			} else {
				clearShapeAppearanceForm(stager)
			}
			if stager.treeStage != nil {
				stager.ux_tree()
			}
		}

		laneSVG.IsSelectable = true
		laneSVG.OnSelect = onSelectTaskGroup

		laneHeaderRect := new(svg.Rect)
		laneHeaderRect.Name = taskGroup.Name + " Header"
		laneHeaderRect.X = 0
		laneHeaderRect.Y = currentY
		laneHeaderRect.Width = diagram.XLeftLanes
		laneHeaderRect.Height = LaneHeight
		laneHeaderRect.Color = "white"
		laneHeaderRect.FillOpacity = 0.0001
		laneHeaderRect.Stroke = "none"
		laneHeaderRect.StrokeWidth = 0.0
		laneHeaderRect.StrokeOpacity = 0.0
		laneHeaderRect.IsSelectable = true
		laneHeaderRect.OnSelect = onSelectTaskGroup
		attachTimeDiagramTaskGroupLaneNavigation(stager, diagram, taskGroup, taskGroupShape, laneHeaderRect, laneSVG)
		layer.Rects = append(layer.Rects, laneHeaderRect)

		content := taskGroup.Name
		if diagram != nil && diagram.GetIsShowPrefix() && taskGroup.ComputedPrefix != "" {
			content = taskGroup.ComputedPrefix + " " + content
		}

		margin := 2 * diagram.XLeftText
		if margin <= 0 {
			margin = 20.0
		}
		availableWidth := diagram.XLeftLanes - margin
		if availableWidth <= 0 && diagram.XLeftLanes > diagram.XLeftText {
			availableWidth = diagram.XLeftLanes - diagram.XLeftText
		}

		root := stager.getRootLibrary()
		nbPixPerChar := 8.0
		if root != nil && root.NbPixPerCharacter > 0 {
			nbPixPerChar = root.NbPixPerCharacter
		}
		if availableWidth > 0 && nbPixPerChar > 0 {
			cutoff := int(availableWidth / nbPixPerChar)
			if cutoff > 0 {
				content = strutils.WrapStringPreservingNewlines(content, cutoff)
			}
		}

		laneText := new(svg.RectAnchoredText)
		laneText.Name = taskGroup.Name
		laneText.Content = content
		laneText.RectAnchorType = svg.RECT_LEFT_MIDDLE
		laneText.TextAnchorType = svg.TEXT_ANCHOR_START
		laneText.DominantBaseline = svg.DominantBaselineCentral
		laneText.X_Offset = diagram.XLeftText - diagram.XLeftLanes
		laneText.Y_Offset = 0
		laneText.Color = "black"
		laneText.FillOpacity = 1.0
		if taskGroupShape != nil {
			if taskGroupShape.GetIsPresentationOverridden() {
				if taskGroupShape.GetFontSize() != "" {
					laneText.FontSize = taskGroupShape.GetFontSize()
				}
				if taskGroupShape.GetFontWeight() != "" {
					laneText.FontWeight = taskGroupShape.GetFontWeight()
				}
				if taskGroupShape.GetFontColor() != "" {
					laneText.Color = taskGroupShape.GetFontColor()
					if laneText.StrokeWidth > 0 {
						laneText.Stroke = taskGroupShape.GetFontColor()
					}
				}
			} else {
				taskGroupShape.SetFontSize(laneText.FontSize)
				taskGroupShape.SetFontWeight(laneText.FontWeight)
				taskGroupShape.SetFontColor(laneText.Color)
			}
		}
		laneSVG.RectAnchoredTexts = append(laneSVG.RectAnchoredTexts, laneText)

		mapTaskGroup_TextY[taskGroup] = currentY + LaneHeight/2.0 + diagram.TextHeight/2.0

		// Tasks
		for _, task := range stager.getTasksOfTaskGroup(taskGroup) {
			taskShape, ok := diagram.map_Task_TaskShape[task]
			if !ok {
				log.Println("task has no shape", task.Name)
				continue
			}
			if taskShape.IsHidden {
				log.Println("task", taskShape.Name, "is hidden")
				continue
			}

			if task.IsMilestone {
				// milestone rendering
				stager.displayMilestone(diagram, task, taskShape, verticalLinesLayer, yTimeLine, taskGroup, layer, mapTaskGroup_TextY)
			} else {
				rect4Bar := stager.displayTask(diagram, task, taskShape, layer, currentY, LaneHeight, barHeigth) // rounded corners
				stager.displayTaskCompletion(task, rect4Bar, barHeigth)
				// bar text using RectAnchoredText to ensure it renders on top of the bar
				stager.displayTaskTitle(task, taskShape, diagram, rect4Bar)
			}
		}

		currentY = currentY + LaneHeight
	}

}

func (stager *Stager) displayTask(diagram *Diagram, task *Task, taskShape *TaskShape, layer *svg.Layer, currentY float64, LaneHeight float64, barHeigth float64) *svg.Rect {
	rect4Bar := new(svg.Rect)
	diagram.map_Task_Rect[task] = rect4Bar
	diagram.map_SvgRect_TaskShape[rect4Bar] = taskShape

	layer.Rects = append(layer.Rects, rect4Bar)
	rect4Bar.Name = task.Name
	rect4Bar.IsSelectable = true
	var taskToDisplay = *task

	endToDisplay := taskToDisplay.End
	if taskToDisplay.IsAllDay && !taskToDisplay.IsMilestone {
		endToDisplay = endToDisplay.AddDate(0, 0, 1)
	}

	if diagram.UseManualStartAndEndDates {
		if task.Start.Before(diagram.ManualStart) {
			taskToDisplay.Start = diagram.ManualStart
		}
		if endToDisplay.After(diagram.ManualEnd) {
			endToDisplay = diagram.ManualEnd
		}
	}

	rect4Bar.X = diagram.dateToX(taskToDisplay.Start)
	rect4Bar.Y = currentY + (LaneHeight-barHeigth)/2.0
	rect4Bar.Height = barHeigth
	endX := diagram.dateToX(endToDisplay)
	rect4Bar.Width = endX - rect4Bar.X
	if rect4Bar.Width < 0 {
		rect4Bar.Width = 0
	}

	rect4Bar.Color = "steelblue"
	rect4Bar.FillOpacity = 0.6
	rect4Bar.Stroke = "darkblue"
	rect4Bar.StrokeWidth = 1.0
	rect4Bar.RX = 4.0

	if taskShape != nil {
		if taskShape.GetIsPresentationOverridden() {
			if taskShape.GetColor() != "" {
				rect4Bar.Color = taskShape.GetColor()
			}
			if taskShape.GetFillOpacity() != 0 {
				rect4Bar.FillOpacity = taskShape.GetFillOpacity()
			}
			if taskShape.GetStroke() != "" {
				rect4Bar.Stroke = taskShape.GetStroke()
			}
			if taskShape.GetStrokeWidth() != 0 {
				rect4Bar.StrokeWidth = taskShape.GetStrokeWidth()
			}
			if taskShape.GetStrokeOpacity() != 0 {
				rect4Bar.StrokeOpacity = taskShape.GetStrokeOpacity()
			}
			if taskShape.GetStrokeDashArray() != "" && taskShape.GetStrokeDashArray() != "none" {
				rect4Bar.StrokeDashArray = taskShape.GetStrokeDashArray()
			}
			rect4Bar.RX = taskShape.GetRX()
		} else {
			taskShape.SetColor(rect4Bar.Color)
			taskShape.SetFillOpacity(rect4Bar.FillOpacity)
			taskShape.SetStroke(rect4Bar.Stroke)
			taskShape.SetStrokeWidth(rect4Bar.StrokeWidth)
			taskShape.SetStrokeOpacity(rect4Bar.StrokeOpacity)
			taskShape.SetStrokeDashArray(rect4Bar.StrokeDashArray)
			taskShape.SetRX(rect4Bar.RX)
		}
	}

	rect4Bar.OnSelect = func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		stager.probeForm.FillUpFormFromGongstruct(task, "Task")
		if taskShape != nil {
			fillUpShapeAppearanceForm(stager, taskShape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		stager.ux_tree()
	}
	attachRectNavigationAndContextMenu(stager, diagram, task, taskShape, rect4Bar)

	if !task.IsMilestone {
		rect4Bar.CanHaveRightHandle = true
		rect4Bar.CanHaveLeftHandle = true
		rect4Bar.CanMoveHorizontaly = true

		rect4Bar.OnMove = func(x, y float64) {
			origStartX := rect4Bar.X
			newStartX := x

			if math.Abs(newStartX-origStartX) <= 0.001 {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			rawStart := diagram.XToDate(newStartX)
			newStart := diagram.SnapStartDate(rawStart, task.IsAllDay)

			// Preserve duration in days
			origEffectiveEnd := task.End
			if task.IsAllDay && !task.IsMilestone {
				origEffectiveEnd = origEffectiveEnd.AddDate(0, 0, 1)
			}
			durationDays := int(math.Round(origEffectiveEnd.Sub(task.Start).Hours() / 24.0))

			newEffectiveEnd := newStart.AddDate(0, 0, durationDays)
			newEnd := newEffectiveEnd
			if task.IsAllDay && !task.IsMilestone {
				newEnd = newEffectiveEnd.AddDate(0, 0, -1)
			}
			if diagram.HideWeekendsPeriod {
				if newEnd.Weekday() == time.Saturday {
					newEnd = newEnd.AddDate(0, 0, -1)
				} else if newEnd.Weekday() == time.Sunday {
					newEnd = newEnd.AddDate(0, 0, -2)
				}
			}

			if newStart.Equal(task.Start) && newEnd.Equal(task.End) {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			updateTaskDurationAndPredecessors(task, true, true, newStart, newEnd)
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(task, "Task")
			}
			stager.stage.Commit()
		}

		rect4Bar.OnResize = func(x, y, width, height float64) {
			origStartX := rect4Bar.X
			origEndX := rect4Bar.X + rect4Bar.Width
			newStartX := x
			newEndX := x + width

			startMoved := math.Abs(newStartX-origStartX) > 0.001
			endMoved := math.Abs(newEndX-origEndX) > 0.001

			if !startMoved && !endMoved {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			newStart := task.Start
			newEnd := task.End

			if startMoved {
				rawStart := diagram.XToDate(newStartX)
				newStart = diagram.SnapStartDate(rawStart, task.IsAllDay)
				if newStart.After(newEnd) {
					newStart = newEnd
				}
			}

			if endMoved {
				rawVisualEnd := diagram.XToDate(newEndX)
				newEnd = diagram.SnapEndDate(rawVisualEnd, task.IsAllDay)
				if newEnd.Before(newStart) {
					newEnd = newStart
				}
			}

			if newStart.Equal(task.Start) && newEnd.Equal(task.End) {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			updateTaskDurationAndPredecessors(task, startMoved, endMoved, newStart, newEnd)
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(task, "Task")
			}
			stager.stage.Commit()
		}
	}

	return rect4Bar
}

func (stager *Stager) displayTaskCompletion(task *Task, rect *svg.Rect, barHeight float64) {
	if !task.IsWithCompletion {
		return
	}
	rect.IsScalingProportionally = false
	distanceFromBorder := 10.0
	iconHeight := 54.0
	yOffset := (barHeight - iconHeight) / 2.0
	if yOffset < 0 {
		yOffset = 0
	}
	if path := createCompletionRectAnchoredPath(task.Completion, distanceFromBorder, yOffset); path != nil {
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, path)
	}
}

func (stager *Stager) displayTaskTitle(task *Task, taskShape *TaskShape, diagram *Diagram, rect4Bar *svg.Rect) {
	barText := new(svg.RectAnchoredText)
	barText.Name = task.Name

	content := task.Name
	if diagram != nil && diagram.GetIsShowPrefix() {
		content = task.GetComputedPrefix() + " " + content
	}
	if task.IsImport && task.ReferencedTask != nil {
		content = "🔗 " + task.ReferencedTask.Name
		if diagram != nil && diagram.GetIsShowPrefix() {
			content = task.GetComputedPrefix() + " " + content
		}
	}

	root := stager.getRootLibrary()
	nbPixPerChar := 8.0
	if root != nil && root.NbPixPerCharacter > 0 {
		nbPixPerChar = root.NbPixPerCharacter
	}

	distanceFromBorder := 10.0
	iconWidth := 25.0
	leftPadding := diagram.XLeftText
	if task.IsWithCompletion {
		leftPadding += distanceFromBorder + iconWidth
	}

	switch task.TextPosition {
	case TEXT_POSITION_TOP:
		barText.RectAnchorType = svg.RECT_TOP
		barText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		barText.X_Offset = task.XOffset
	case TEXT_POSITION_BOTTOM:
		barText.RectAnchorType = svg.RECT_BOTTOM
		barText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		barText.X_Offset = task.XOffset
	case TEXT_POSITION_LEFT:
		barText.RectAnchorType = svg.RECT_LEFT
		barText.TextAnchorType = svg.TEXT_ANCHOR_END
		barText.X_Offset = -diagram.XLeftText + task.XOffset
	case TEXT_POSITION_RIGHT:
		barText.RectAnchorType = svg.RECT_RIGHT
		barText.TextAnchorType = svg.TEXT_ANCHOR_START
		barText.X_Offset = diagram.XLeftText + task.XOffset
	case TEXT_POSITION_CENTER:
		barText.RectAnchorType = svg.RECT_CENTER_MIDDLE
		barText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		barText.DominantBaseline = svg.DominantBaselineCentral
		if task.IsWithCompletion {
			barText.X_Offset = (distanceFromBorder+iconWidth)/2.0 + task.XOffset
		} else {
			barText.X_Offset = task.XOffset
		}
	default:
		barText.RectAnchorType = svg.RECT_LEFT_MIDDLE
		barText.TextAnchorType = svg.TEXT_ANCHOR_START
		barText.DominantBaseline = svg.DominantBaselineCentral
		barText.X_Offset = leftPadding + task.XOffset
	}
	barText.Y_Offset = task.YOffset

	// Wrap text for tasks where text is positioned inside or aligned with the bar
	if task.TextPosition != TEXT_POSITION_LEFT && task.TextPosition != TEXT_POSITION_RIGHT {
		margin := 2 * diagram.XLeftText
		if margin <= 0 {
			margin = 20.0
		}
		if task.IsWithCompletion {
			margin += distanceFromBorder + iconWidth
		}
		availableWidth := rect4Bar.Width - margin
		if availableWidth <= 0 && rect4Bar.Width > 0 {
			availableWidth = rect4Bar.Width
		}
		if availableWidth > 0 && nbPixPerChar > 0 {
			cutoff := int(availableWidth / nbPixPerChar)
			if cutoff > 0 {
				content = strutils.WrapStringPreservingNewlines(content, cutoff)
			}
		}
	}

	barText.Content = content
	barText.Color = "black"
	barText.FillOpacity = 1.0

	if taskShape != nil {
		if taskShape.GetIsPresentationOverridden() {
			if taskShape.GetFontSize() != "" {
				barText.FontSize = taskShape.GetFontSize()
			}
			if taskShape.GetFontWeight() != "" {
				barText.FontWeight = taskShape.GetFontWeight()
			}
			if taskShape.GetFontColor() != "" {
				barText.Color = taskShape.GetFontColor()
				if barText.StrokeWidth > 0 {
					barText.Stroke = taskShape.GetFontColor()
				}
			}
		} else {
			taskShape.SetFontSize(barText.FontSize)
			taskShape.SetFontWeight(barText.FontWeight)
			taskShape.SetFontColor(barText.Color)
		}
	}

	rect4Bar.RectAnchoredTexts = append(rect4Bar.RectAnchoredTexts, barText)
}

func (stager *Stager) displayMilestone(diagram *Diagram, task *Task, taskShape *TaskShape, verticalLinesLayer *svg.Layer, yTimeLine float64, taskGroup *TaskGroup, layer *svg.Layer, mapTaskGroup_TextY map[*TaskGroup]float64) {
	defaultLineStroke := "black"
	defaultLineStrokeOpacity := 1.0
	defaultLineStrokeWidth := 0.5
	defaultLineStrokeDashArray := "2 2"

	if taskShape != nil && !taskShape.GetIsPresentationOverridden() {
		taskShape.VerticalBarStroke = defaultLineStroke
		taskShape.VerticalBarStrokeOpacity = defaultLineStrokeOpacity
		taskShape.VerticalBarStrokeWidth = defaultLineStrokeWidth
		taskShape.VerticalBarStrokeDashArray = defaultLineStrokeDashArray
	}

	lineX := diagram.dateToX(task.Start)
	if taskShape != nil && taskShape.DisplayVerticalBar {
		line := new(svg.Line)
		line.Name = task.Name
		verticalLinesLayer.Lines = append(verticalLinesLayer.Lines, line)
		line.X1 = lineX
		line.X2 = line.X1
		line.Y1 = diagram.YTopMargin
		line.Y2 = yTimeLine
		line.Stroke = defaultLineStroke
		line.StrokeOpacity = defaultLineStrokeOpacity
		line.StrokeWidth = defaultLineStrokeWidth
		line.StrokeDashArray = defaultLineStrokeDashArray

		if taskShape.GetIsPresentationOverridden() {
			if taskShape.VerticalBarStroke != "" {
				line.Stroke = taskShape.VerticalBarStroke
			}
			if taskShape.VerticalBarStrokeWidth != 0 {
				line.StrokeWidth = taskShape.VerticalBarStrokeWidth
			}
			if taskShape.VerticalBarStrokeOpacity != 0 {
				line.StrokeOpacity = taskShape.VerticalBarStrokeOpacity
			}
			if taskShape.VerticalBarStrokeDashArray != "" {
				if taskShape.VerticalBarStrokeDashArray == "none" {
					line.StrokeDashArray = ""
				} else {
					line.StrokeDashArray = taskShape.VerticalBarStrokeDashArray
				}
			}
		}
	}

	diamondWidth := 18.0

	// if no specific task group is assigned to display the diamond, we just put it on its own lane
	taskGroupsToDisplay := task.TaskGroupsToDisplay
	if len(taskGroupsToDisplay) == 0 {
		taskGroupsToDisplay = append(taskGroupsToDisplay, taskGroup)
	}

	verticalOffset := 0.0
	if taskShape != nil {
		verticalOffset = taskShape.VerticalOffset
	}

	for _, taskGroupToDisplay := range taskGroupsToDisplay {
		diamond := new(svg.Rect)
		diagram.map_SvgRect_TaskShape[diamond] = taskShape

		layer.Rects = append(layer.Rects, diamond)
		diamond.Name = task.Name
		diamond.IsSelectable = true
		diamond.CanHaveRightHandle = true
		diamond.CanMoveHorizontaly = true

		diamond.OnSelect = func() {
			clearStagerNavigationHighlight(stager)
			stager.stage.CommitWithSuspendedCallbacks()
			stager.probeForm.FillUpFormFromGongstruct(task, "Task")
			if taskShape != nil {
				fillUpShapeAppearanceForm(stager, taskShape)
			} else {
				clearShapeAppearanceForm(stager)
			}
			stager.ux_tree()
		}
		diamond.OnMove = func(x, y float64) {
			origStartX := diamond.X
			newStartX := x

			if math.Abs(newStartX-origStartX) <= 0.001 {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			rawDate := diagram.XToDate(newStartX + diamondWidth/2.0)
			newDate := diagram.SnapStartDate(rawDate, task.IsAllDay)

			if diagram.UseManualStartAndEndDates {
				if newDate.Before(diagram.ManualStart) {
					newDate = diagram.ManualStart
				}
				if newDate.After(diagram.ManualEnd) {
					newDate = diagram.ManualEnd
				}
			}

			if newDate.Equal(task.Start) && newDate.Equal(task.End) {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			updateTaskDurationAndPredecessors(task, true, true, newDate, newDate)
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(task, "Task")
			}
			stager.stage.Commit()
		}
		diamond.OnResize = func(x, y, width, height float64) {
			origStartX := diamond.X
			origEndX := diamond.X + diamond.Width
			newStartX := x
			newEndX := x + width

			startMoved := math.Abs(newStartX-origStartX) > 0.001
			endMoved := math.Abs(newEndX-origEndX) > 0.001

			if !startMoved && !endMoved {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			var newDate time.Time
			if startMoved {
				rawDate := diagram.XToDate(newStartX + diamondWidth/2.0)
				newDate = diagram.SnapStartDate(rawDate, task.IsAllDay)
			} else if endMoved {
				rawDate := diagram.XToDate(newEndX - diamondWidth/2.0)
				newDate = diagram.SnapStartDate(rawDate, task.IsAllDay)
			}

			if diagram.UseManualStartAndEndDates {
				if newDate.Before(diagram.ManualStart) {
					newDate = diagram.ManualStart
				}
				if newDate.After(diagram.ManualEnd) {
					newDate = diagram.ManualEnd
				}
			}

			if newDate.Equal(task.Start) && newDate.Equal(task.End) {
				stager.stage.CommitWithSuspendedCallbacks()
				return
			}

			updateTaskDurationAndPredecessors(task, true, true, newDate, newDate)
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(task, "Task")
			}
			stager.stage.Commit()
		}

		diamond.X = lineX - diamondWidth/2.0
		diamond.Y = mapTaskGroup_TextY[taskGroupToDisplay] - diagram.TextHeight/2.0 - diamondWidth/2.0 + verticalOffset
		diamond.Width = diamondWidth
		diamond.Height = diamondWidth
		diamond.Color = "crimson"
		diamond.FillOpacity = 1.0
		diamond.Stroke = "darkred"
		diamond.StrokeWidth = 1.0

		if taskShape != nil {
			if taskShape.GetIsPresentationOverridden() {
				if taskShape.GetColor() != "" {
					diamond.Color = taskShape.GetColor()
				}
				if taskShape.GetFillOpacity() != 0 {
					diamond.FillOpacity = taskShape.GetFillOpacity()
				}
				if taskShape.GetStroke() != "" {
					diamond.Stroke = taskShape.GetStroke()
				}
				if taskShape.GetStrokeWidth() != 0 {
					diamond.StrokeWidth = taskShape.GetStrokeWidth()
				}
				if taskShape.GetStrokeOpacity() != 0 {
					diamond.StrokeOpacity = taskShape.GetStrokeOpacity()
				}
				if taskShape.GetStrokeDashArray() != "" && taskShape.GetStrokeDashArray() != "none" {
					diamond.StrokeDashArray = taskShape.GetStrokeDashArray()
				}
			} else {
				taskShape.SetColor(diamond.Color)
				taskShape.SetFillOpacity(diamond.FillOpacity)
				taskShape.SetStroke(diamond.Stroke)
				taskShape.SetStrokeWidth(diamond.StrokeWidth)
				taskShape.SetStrokeOpacity(diamond.StrokeOpacity)
				taskShape.SetStrokeDashArray(diamond.StrokeDashArray)
				taskShape.SetRX(diamond.RX)
			}
		}
		diamond.Transform = fmt.Sprintf("rotate(%d %d %d)", 45, int64(diamond.X+diamondWidth/2.0), int64(diamond.Y+diamondWidth/2.0))
		attachRectNavigationAndContextMenu(stager, diagram, task, taskShape, diamond)

		if taskGroupToDisplay == taskGroup || diagram.map_Task_Rect[task] == nil {
			diagram.map_Task_Rect[task] = diamond
		}

		// dummy rect to hold the text so it renders on top of everything
		dummyRect := new(svg.Rect)
		layer.Rects = append(layer.Rects, dummyRect)
		dummyRect.Name = task.Name + " text holder"
		dummyRect.X = diamond.X + diamondWidth
		dummyRect.Y = diamond.Y
		dummyRect.Width = 0
		dummyRect.Height = diamondWidth
		dummyRect.FillOpacity = 0.0
		dummyRect.StrokeOpacity = 0.0

		milestoneText := new(svg.RectAnchoredText)
		milestoneText.Name = task.Name
		milestoneText.Content = task.Name
		milestoneText.X_Offset = diagram.XLeftText + task.XOffset
		milestoneText.Y_Offset = task.YOffset

		switch task.TextPosition {
		case TEXT_POSITION_TOP:
			milestoneText.RectAnchorType = svg.RECT_TOP
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		case TEXT_POSITION_BOTTOM:
			milestoneText.RectAnchorType = svg.RECT_BOTTOM
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		case TEXT_POSITION_LEFT:
			milestoneText.RectAnchorType = svg.RECT_LEFT
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_END
		case TEXT_POSITION_RIGHT:
			milestoneText.RectAnchorType = svg.RECT_RIGHT
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_START
		case TEXT_POSITION_CENTER:
			milestoneText.RectAnchorType = svg.RECT_CENTER_MIDDLE
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
		default:
			milestoneText.RectAnchorType = svg.RECT_LEFT
			milestoneText.TextAnchorType = svg.TEXT_ANCHOR_START
		}

		milestoneText.Color = "black"
		milestoneText.FillOpacity = 1.0

		if taskShape != nil {
			if taskShape.GetIsPresentationOverridden() {
				if taskShape.GetFontSize() != "" {
					milestoneText.FontSize = taskShape.GetFontSize()
				}
				if taskShape.GetFontWeight() != "" {
					milestoneText.FontWeight = taskShape.GetFontWeight()
				}
				if taskShape.GetFontColor() != "" {
					milestoneText.Color = taskShape.GetFontColor()
					if milestoneText.StrokeWidth > 0 {
						milestoneText.Stroke = taskShape.GetFontColor()
					}
				}
			} else {
				taskShape.SetFontSize(milestoneText.FontSize)
				taskShape.SetFontWeight(milestoneText.FontWeight)
				taskShape.SetFontColor(milestoneText.Color)
			}
		}

		dummyRect.RectAnchoredTexts = append(dummyRect.RectAnchoredTexts, milestoneText)
	}
}

// computeTicks returns a slice of tick dates for the given scale and step within diagram.ComputedStart and diagram.ComputedEnd.
func (diagram *Diagram) computeTicks(scale TimeStepScaleEnum, step int) []time.Time {
	if step <= 0 {
		step = 1
	}
	var ticks []time.Time
	start := diagram.ComputedStart
	var currentTick time.Time

	switch scale {
	case YEARS:
		currentTick = time.Date(start.Year(), time.January, 1, 0, 0, 0, 0, start.Location())
	case MONTHS:
		currentTick = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, start.Location())
	case WEEKS:
		offset := int(time.Monday - start.Weekday())
		if offset > 0 {
			offset -= 7
		}
		currentTick = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location()).AddDate(0, 0, offset)
	case DAYS:
		currentTick = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	default:
		currentTick = time.Date(start.Year(), time.January, 1, 0, 0, 0, 0, start.Location())
	}

	for currentTick.Before(diagram.ComputedEnd) || currentTick.Equal(diagram.ComputedEnd) {
		if diagram.HideWeekendsPeriod && scale == DAYS && (currentTick.Weekday() == time.Saturday || currentTick.Weekday() == time.Sunday) {
			// skip weekend ticks when weekends are hidden in day view
		} else {
			ticks = append(ticks, currentTick)
		}

		switch scale {
		case YEARS:
			currentTick = currentTick.AddDate(step, 0, 0)
		case MONTHS:
			currentTick = currentTick.AddDate(0, step, 0)
		case WEEKS:
			currentTick = currentTick.AddDate(0, 0, 7*step)
		case DAYS:
			currentTick = currentTick.AddDate(0, 0, step)
		default:
			currentTick = currentTick.AddDate(step, 0, 0)
		}
	}
	return ticks
}

func (stager *Stager) drawTimeLine(diagram *Diagram, XLeftLanes float64, XRightMargin float64, yTimeLine float64, DateYOffset float64, layer *svg.Layer, verticalLinesLayer *svg.Layer, YTopMargin float64) {
	timeStep := diagram.TimeStep
	if timeStep <= 0 {
		timeStep = 1
	}
	timeStepScale := diagram.TimeStepScale
	if timeStepScale == "" || timeStepScale == NONE {
		timeStepScale = MONTHS
	}

	ticks := diagram.computeTicks(timeStepScale, timeStep)
	ticksToDraw := ticks

	// Ticks text only at this point

	for i := 0; i < len(ticks); i++ {
		tick := ticks[i]

		xOriginal := diagram.dateToX(tick)

		xVisible := xOriginal
		if xVisible < XLeftLanes {
			xVisible = XLeftLanes
		}
		if xVisible > XRightMargin {
			xVisible = XRightMargin
		}

		if i < len(ticks)-1 {
			nextTick := ticks[i+1]
			xNextOriginal := diagram.dateToX(nextTick)

			xNextVisible := xNextOriginal
			if xNextVisible < XLeftLanes {
				xNextVisible = XLeftLanes
			}
			if xNextVisible > XRightMargin {
				xNextVisible = XRightMargin
			}

			if xVisible == xNextVisible {
				continue
			}
		} else {
			if xOriginal < XLeftLanes {
				continue
			}
		}

		tickText := new(svg.Text)

		var tickLabel string
		switch timeStepScale {
		case YEARS:
			tickLabel = fmt.Sprintf("%d", tick.Year())
		case MONTHS:
			tickLabel = tick.Format("Jan '06")
		case WEEKS:
			_, week := tick.ISOWeek()
			tickLabel = fmt.Sprintf("W%02d", week)
		case DAYS:
			tickLabel = tick.Format("02 Jan")
		default:
			tickLabel = fmt.Sprintf("%d", tick.Year())
		}

		tickText.Name = tickLabel
		tickText.X = xVisible - float64(len(tickLabel))*4.0
		tickText.Content = tickText.Name
		tickText.Y = yTimeLine + DateYOffset
		tickText.Color = "black"
		tickText.FillOpacity = 1.0
		layer.Texts = append(layer.Texts, tickText)
	}

	// Draw the vertical grid lines as thin Rects so they overlay the lanes perfectly
	if diagram.DrawVerticalTimeLines {
		for i := range ticksToDraw {
			tick := ticksToDraw[i]

			xOriginal := diagram.dateToX(tick)

			if xOriginal >= XLeftLanes && xOriginal <= XRightMargin {
				gridLine := new(svg.Line)
				gridLine.Name = fmt.Sprintf("grid line for %s", tick.Format("2006-01-02"))
				verticalLinesLayer.Lines = append(verticalLinesLayer.Lines, gridLine)
				gridLine.X1 = xOriginal
				gridLine.Y1 = YTopMargin
				gridLine.X2 = xOriginal
				gridLine.Y2 = yTimeLine

				gridLine.Stroke = "grey"
				gridLine.StrokeOpacity = 1.0
				gridLine.StrokeWidth = 1.0
				gridLine.StrokeDashArray = "5 5"
			}
		}
	}
}

func (stager *Stager) drawSecondaryTimeLine(diagram *Diagram, XLeftLanes float64, XRightMargin float64, ySecondaryTimeLine float64, DateYOffset float64, layer *svg.Layer, verticalLinesLayer *svg.Layer, YTopMargin float64, yTimeLine float64) {
	timeStep := diagram.SecondaryTimeStep
	if timeStep <= 0 {
		timeStep = 1
	}
	timeStepScale := diagram.SecondaryTimeStepScale
	if timeStepScale == "" || timeStepScale == NONE {
		return
	}

	ticks := diagram.computeTicks(timeStepScale, timeStep)

	for i := 0; i < len(ticks); i++ {
		tick := ticks[i]

		xOriginal := diagram.dateToX(tick)

		xVisible := xOriginal
		if xVisible < XLeftLanes {
			xVisible = XLeftLanes
		}
		if xVisible > XRightMargin {
			xVisible = XRightMargin
		}

		if i < len(ticks)-1 {
			nextTick := ticks[i+1]
			xNextOriginal := diagram.dateToX(nextTick)

			xNextVisible := xNextOriginal
			if xNextVisible < XLeftLanes {
				xNextVisible = XLeftLanes
			}
			if xNextVisible > XRightMargin {
				xNextVisible = XRightMargin
			}

			if xVisible == xNextVisible {
				continue
			}
		} else {
			if xOriginal < XLeftLanes {
				continue
			}
		}

		tickText := new(svg.Text)

		var tickLabel string
		switch timeStepScale {
		case YEARS:
			tickLabel = fmt.Sprintf("%d", tick.Year())
		case MONTHS:
			if diagram.TimeStepScale == YEARS {
				tickLabel = tick.Format("Jan")
			} else {
				tickLabel = tick.Format("Jan '06")
			}
		case WEEKS:
			_, week := tick.ISOWeek()
			tickLabel = fmt.Sprintf("W%02d", week)
		case DAYS:
			if diagram.TimeStepScale == MONTHS {
				tickLabel = tick.Format("02")
			} else {
				tickLabel = tick.Format("02 Jan")
			}
		default:
			tickLabel = fmt.Sprintf("%d", tick.Year())
		}

		tickText.Name = tickLabel
		tickText.X = xVisible - float64(len(tickLabel))*4.0
		tickText.Content = tickText.Name
		tickText.Y = ySecondaryTimeLine + DateYOffset
		tickText.Color = "black"
		tickText.FillOpacity = 1.0
		layer.Texts = append(layer.Texts, tickText)
	}

	// Draw the secondary vertical grid lines if enabled
	if diagram.DrawSecondaryVerticalTimeLines {
		for i := range ticks {
			tick := ticks[i]

			xOriginal := diagram.dateToX(tick)

			if xOriginal >= XLeftLanes && xOriginal <= XRightMargin {
				gridLine := new(svg.Line)
				gridLine.Name = fmt.Sprintf("secondary grid line for %s", tick.Format("2006-01-02"))
				verticalLinesLayer.Lines = append(verticalLinesLayer.Lines, gridLine)
				gridLine.X1 = xOriginal
				gridLine.Y1 = YTopMargin
				gridLine.X2 = xOriginal
				gridLine.Y2 = yTimeLine

				gridLine.Stroke = "lightgrey"
				gridLine.StrokeOpacity = 1.0
				gridLine.StrokeWidth = 0.5
				gridLine.StrokeDashArray = "2 2"
			}
		}
	}
}

// workTimeFromEpoch returns the cumulative working duration from a fixed epoch Monday (2000-01-03 00:00:00)
// in the timezone of t up to t. Weekends (Saturday 00:00:00 to Monday 00:00:00) contribute zero working time.
func workTimeFromEpoch(t time.Time) time.Duration {
	loc := t.Location()
	epoch := time.Date(2000, 1, 3, 0, 0, 0, 0, loc)

	dayStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	timeOfDay := t.Sub(dayStart)

	weekday := dayStart.Weekday()
	daysSinceMonday := (int(weekday) + 6) % 7
	monday := dayStart.AddDate(0, 0, -daysSinceMonday)

	diffDays := int(math.Round(monday.Sub(epoch).Hours() / 24.0))
	fullWeeks := diffDays / 7

	workingDuration := time.Duration(fullWeeks) * (5 * 24 * time.Hour)

	var workDaysBeforeToday int
	switch weekday {
	case time.Monday:
		workDaysBeforeToday = 0
	case time.Tuesday:
		workDaysBeforeToday = 1
	case time.Wednesday:
		workDaysBeforeToday = 2
	case time.Thursday:
		workDaysBeforeToday = 3
	case time.Friday:
		workDaysBeforeToday = 4
	case time.Saturday, time.Sunday:
		workDaysBeforeToday = 5
	}
	workingDuration += time.Duration(workDaysBeforeToday) * 24 * time.Hour

	if weekday != time.Saturday && weekday != time.Sunday {
		workingDuration += timeOfDay
	}

	return workingDuration
}

func (diagram *Diagram) workTime(t time.Time) time.Duration {
	loc := diagram.ComputedStart.Location()
	tInLoc := t.In(loc)
	return workTimeFromEpoch(tInLoc)
}

func (diagram *Diagram) workDurationBetween(start, end time.Time) time.Duration {
	return diagram.workTime(end) - diagram.workTime(start)
}

// DateToX converts a date to the horizontal X coordinate within the diagram's lane area.
// If diagram.HideWeekendsPeriod is true, weekends are excluded from the timescale.
func (diagram *Diagram) DateToX(t time.Time) float64 {
	if diagram.ComputedDuration == 0 {
		return diagram.XLeftLanes
	}
	if diagram.HideWeekendsPeriod {
		totalWorkDuration := diagram.workDurationBetween(diagram.ComputedStart, diagram.ComputedEnd)
		if totalWorkDuration <= 0 {
			return diagram.XLeftLanes
		}
		tWorkDuration := diagram.workDurationBetween(diagram.ComputedStart, t)
		fraction := float64(tWorkDuration) / float64(totalWorkDuration)
		return diagram.XLeftLanes + (diagram.XRightMargin-diagram.XLeftLanes)*fraction
	}
	durationFromStart := t.Sub(diagram.ComputedStart)
	fraction := float64(durationFromStart) / float64(diagram.ComputedDuration)
	return diagram.XLeftLanes + (diagram.XRightMargin-diagram.XLeftLanes)*fraction
}

func (diagram *Diagram) dateToX(t time.Time) float64 {
	return diagram.DateToX(t)
}

// XToDate converts a horizontal X coordinate within the diagram's lane area to a date.
// If diagram.HideWeekendsPeriod is true, weekends are excluded from the timescale.
func (diagram *Diagram) XToDate(x float64) time.Time {
	laneWidth := diagram.XRightMargin - diagram.XLeftLanes
	if diagram.ComputedDuration == 0 || laneWidth <= 0 {
		return diagram.ComputedStart
	}

	fraction := (x - diagram.XLeftLanes) / laneWidth

	if diagram.HideWeekendsPeriod {
		totalWorkDuration := diagram.workDurationBetween(diagram.ComputedStart, diagram.ComputedEnd)
		if totalWorkDuration <= 0 {
			return diagram.ComputedStart
		}
		targetWorkDuration := time.Duration(fraction * float64(totalWorkDuration))
		targetWorkTime := diagram.workTime(diagram.ComputedStart) + targetWorkDuration

		// Binary search for t around ComputedStart and ComputedEnd
		low := diagram.ComputedStart.AddDate(-5, 0, 0)
		for diagram.workTime(low) > targetWorkTime {
			low = low.AddDate(-5, 0, 0)
		}
		high := diagram.ComputedEnd.AddDate(5, 0, 0)
		for diagram.workTime(high) < targetWorkTime {
			high = high.AddDate(5, 0, 0)
		}
		for i := 0; i < 60; i++ {
			mid := low.Add(high.Sub(low) / 2)
			if diagram.workTime(mid) < targetWorkTime {
				low = mid
			} else {
				high = mid
			}
		}
		return high
	}

	durationFromStart := time.Duration(fraction * float64(diagram.ComputedDuration))
	return diagram.ComputedStart.Add(durationFromStart)
}

// SnapStartDate snaps a date to a calendar day, taking into account weekends if hidden.
func (diagram *Diagram) SnapStartDate(raw time.Time, isAllDay bool) time.Time {
	loc := diagram.ComputedStart.Location()
	t := raw.In(loc)
	dayStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	if t.Sub(dayStart) >= 12*time.Hour {
		dayStart = dayStart.AddDate(0, 0, 1)
	}

	if diagram.HideWeekendsPeriod {
		if dayStart.Weekday() == time.Saturday {
			dayStart = dayStart.AddDate(0, 0, 2)
		} else if dayStart.Weekday() == time.Sunday {
			dayStart = dayStart.AddDate(0, 0, 1)
		}
	}
	return dayStart
}

// SnapEndDate snaps a visual end date to a task End date.
// For all-day tasks, the visual end is (task.End + 1 day), so 1 day is subtracted.
func (diagram *Diagram) SnapEndDate(rawVisualEnd time.Time, isAllDay bool) time.Time {
	loc := diagram.ComputedStart.Location()
	t := rawVisualEnd.In(loc)
	dayStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	if t.Sub(dayStart) >= 12*time.Hour {
		dayStart = dayStart.AddDate(0, 0, 1)
	}

	newEnd := dayStart
	if isAllDay {
		newEnd = dayStart.AddDate(0, 0, -1)
	}

	if diagram.HideWeekendsPeriod {
		if newEnd.Weekday() == time.Saturday {
			newEnd = newEnd.AddDate(0, 0, -1)
		} else if newEnd.Weekday() == time.Sunday {
			newEnd = newEnd.AddDate(0, 0, -2)
		}
	}
	return newEnd
}

func updateTaskDurationAndPredecessors(task *Task, startMoved, endMoved bool, newStart, newEnd time.Time) {
	effectiveEnd := newEnd
	if task.IsAllDay && !task.IsMilestone {
		effectiveEnd = effectiveEnd.AddDate(0, 0, 1)
	}
	durationDays := math.Round(effectiveEnd.Sub(newStart).Hours() / 24.0)
	if durationDays < 0 {
		durationDays = 0
	}

	task.Start = newStart
	task.End = newEnd

	// Update duration fields so semantic enforcement doesn't revert
	if task.DurationYears == 0 && task.DurationMonths == 0 {
		if task.DurationWeeks > 0 && int(durationDays)%7 == 0 {
			task.DurationWeeks = float64(int(durationDays) / 7)
			task.DurationDays = 0
		} else {
			task.DurationWeeks = 0
			task.DurationDays = durationDays
		}
		task.DurationHours = 0
	} else {
		task.DurationDays = durationDays
	}

	// Update dependency duration if predecessors exist
	if len(task.Predecessors) > 0 {
		var maxDate time.Time
		first := true
		for _, predecessor := range task.Predecessors {
			if predecessor == nil {
				continue
			}
			var predDate time.Time
			switch task.DependencyType {
			case FINISH_TO_START, FINISH_TO_FINISH:
				predDate = predecessor.End
				if predecessor.IsAllDay && !predecessor.IsMilestone {
					predDate = predDate.AddDate(0, 0, 1)
				}
			case START_TO_START, START_TO_FINISH:
				predDate = predecessor.Start
			}
			if first || predDate.After(maxDate) {
				maxDate = predDate
				first = false
			}
		}
		if !first {
			if startMoved && (task.DependencyType == FINISH_TO_START || task.DependencyType == START_TO_START) {
				depDays := math.Round(newStart.Sub(maxDate).Hours() / 24.0)
				task.DependencyDurationYears = 0
				task.DependencyDurationMonths = 0
				task.DependencyDurationWeeks = 0
				task.DependencyDurationHours = 0
				task.DependencyDurationDays = depDays
			} else if endMoved && (task.DependencyType == FINISH_TO_FINISH || task.DependencyType == START_TO_FINISH) {
				depDays := math.Round(effectiveEnd.Sub(maxDate).Hours() / 24.0)
				task.DependencyDurationYears = 0
				task.DependencyDurationMonths = 0
				task.DependencyDurationWeeks = 0
				task.DependencyDurationHours = 0
				task.DependencyDurationDays = depDays
			}
		}
	}
}

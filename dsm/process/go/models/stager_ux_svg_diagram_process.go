package models

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	log.Println("svg")
	stager.processDiagramSvgStage.Reset()

	var diagramProcess *DiagramProcess
	{
		for diagramprocess_ := range *stager.stage.GetInstancesSet[*DiagramProcess]() {
			if diagramprocess_.IsChecked {
				diagramProcess = diagramprocess_
			}
		}
	}

	if diagramProcess == nil {
		stager.processDiagramSvgStage.Commit()
		return
	}
	svgObject := stager.generateSvgObject(diagramProcess)

	stager.processDiagramSvgStage.StageBranch(svgObject)
	stager.svgObjectDiagramProcess = svgObject
	stager.svgObjectDiagramProcess.OnUpdate = stager.onUpdateSVG

	stager.processDiagramSvgStage.Commit()
}

// generateSvgObject creates and returns a new svg.SVG object representing the given diagram.
// It maps all visible domain shapes (Processs, Tasks, Notes, Resources) and their associations
// to SVG elements (Rects, Links, Paths) on a single layer. It also populates the diagram's
// internal maps to link abstract elements with their visual SVG counterparts.
func (stager *Stager) generateSvgObject(diagramProcess *DiagramProcess) *svg.SVG {
	svgObject := (&svg.SVG{Name: `SVG`})
	stager.diagramProcess = diagramProcess

	svgObject.OverrideWidth = true
	svgObject.OverriddenWidth = diagramProcess.Width
	svgObject.OverrideHeight = true
	svgObject.OverriddenHeight = diagramProcess.Height

	diagramProcess.map_SvgRect_TaskShape = make(map[*svg.Rect]*TaskShape)
	diagramProcess.map_SvgRect_ExternalParticipantShape = map[*svg.Rect]*ExternalParticipantShape{}
	diagramProcess.map_SvgRect_Participant = map[*svg.Rect]*Participant{}
	diagramProcess.map_SvgRect_DataStoreShape = make(map[*svg.Rect]*DataStoreShape)
	diagramProcess.map_DataStore_Rect = make(map[*DataStore]*svg.Rect)
	diagramProcess.map_SvgRect_NoteShape = make(map[*svg.Rect]*NoteShape)
	diagramProcess.map_Note_Rect = make(map[*Note]*svg.Rect)

	// // to implement association between abstract elements by mouse drag
	// svgImpl := &svgProxy{
	// 	stager:  stager,
	// 	svg_:
	// 	diagramProcess: diagramProcess,
	// }
	// Impl = svgImpl

	svgObject.Name = diagramProcess.Name
	svgObject.IsEditable = diagramProcess.IsEditable()

	layer := (&svg.Layer{Name: "Layer 1"})
	svgObject.Layers = append(svgObject.Layers, layer)

	stager.drawProcessShapes(diagramProcess, layer)

	rectOfOwningProcess := diagramProcess.map_Process_Rect[diagramProcess.owningProcess]
	if rectOfOwningProcess != nil {
		stager.drawParticipantShapes(diagramProcess, layer, rectOfOwningProcess)
	}
	stager.drawExternalParticipantShapes(diagramProcess, layer)
	stager.drawTaskShapes(diagramProcess, layer)
	stager.drawDataStoreShapes(diagramProcess, layer)
	map_ControlFlow_Link := stager.drawControlFlowShapes(diagramProcess, layer)
	map_DataFlow_Link := stager.drawDataFlowShapes(diagramProcess, layer)
	map_Note_Rect := stager.drawNoteShapes(diagramProcess, layer)
	stager.drawNoteTaskShapes(diagramProcess, layer, map_Note_Rect)
	stager.drawNoteControlFlowShapes(diagramProcess, layer, map_Note_Rect, map_ControlFlow_Link)
	stager.drawNoteDataFlowShapes(diagramProcess, layer, map_Note_Rect, map_DataFlow_Link)

	return svgObject
}

func processHeaderTopMargin(process *Process) float64 {
	if process != nil && strings.TrimSpace(process.SVG) != "" && process.IsSVG48x48 {
		return 60.0
	}
	return 50.0
}

func (stager *Stager) drawProcessShapes(diagramProcess *DiagramProcess, layer *svg.Layer) {
	diagramProcess.map_Process_Rect = make(map[*Process]*svg.Rect)
	for _, processShape := range diagramProcess.Process_Shapes {
		if processShape.IsHidden {
			continue
		}

		rect := svgRect(
			stager,
			diagramProcess,
			processShape,
			layer)
		rect.RX = 3

		rect.Color = "#F8F9FA"
		rect.FillOpacity = 1.0
		rect.Stroke = "#E0E0E0"
		rect.StrokeWidth = 1.5

		processHeaderHeight := processHeaderTopMargin(processShape.Process)
		if len(rect.RectAnchoredTexts) > 0 {
			title := rect.RectAnchoredTexts[0]
			title.RectAnchorType = svg.RECT_TOP
			if processHeaderHeight > 50.0 {
				title.Y_Offset = 36
			} else {
				title.Y_Offset = 30
			}
			title.FontWeight = "500"
			title.FontSize = "18px"
		}
		syncRectPresentation(processShape, rect)
		if processShape.Process != nil && processShape.Process.SVG != "" {
			iconColor := "#333333"
			if len(rect.RectAnchoredTexts) > 0 && rect.RectAnchoredTexts[0].Color != "" {
				iconColor = rect.RectAnchoredTexts[0].Color
			}
			processIconSize := SVGIconSizeDefault
			if processShape.Process.IsSVG48x48 {
				processIconSize = SVGIconSize48
			}
			iconPaths := buildSVGRectAnchoredPaths(
				processShape.Process.GetName(),
				processShape.Process.SVG,
				svg.RECT_TOP_LEFT,
				12.0,
				(processHeaderHeight-processIconSize)/2.0,
				processIconSize,
				iconColor,
			)
			if len(iconPaths) > 0 {
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
				AdjustRectTitleForLeftIcon(stager, diagramProcess, processShape, rect, 12.0+processIconSize+8.0)
			}
		}

		// override default behavior, we need to commit when the rect is moved
		// we need to update the position of the participants shapes and task shapes that are within the process
		rect.OnSelect = onSelectRectShape(stager, processShape.Process, processShape)
		rect.OnMove = func(x, y float64) {
			processShape.SetX(x)
			processShape.SetY(y)

			// no need to update the position of the participant shapes and task shapes that are within the process
			// because they are peers of the process shape, so they will move together
			stager.stage.CommitWithSuspendedCallbacks()
		}
		rect.OnResize = func(x, y, width, height float64) {
			processShape.SetX(x)
			processShape.SetY(y)
			processShape.SetWidth(width)
			processShape.SetHeight(height)

			// when heigth or width is updated, we need to update the position/size of the participants shapes and task shapes that are within the process
			// this is performed in the semantic pass of the commit
			stager.stage.Commit()
		}
		diagramProcess.map_Process_Rect[processShape.Process] = rect
	}
}

func (stager *Stager) drawParticipantShapes(diagramProcess *DiagramProcess, layer *svg.Layer, rectOfOwningProcess *svg.Rect) {
	root := stager.GetRootLibrary()

	diagramProcess.map_Participant_Rect = make(map[*Participant]*svg.Rect)
	horizontalMargin := 10.0
	verticalTopMargin := processHeaderTopMargin(diagramProcess.owningProcess)
	verticalTopMarginForTitle := 60.0
	verticalBottomMargin := 10.0

	participantsWidth := rectOfOwningProcess.Width - 2*horizontalMargin

	var totalWeight float64
	for _, pShape := range diagramProcess.Participant_Shapes {
		weight := pShape.WidthWeight
		if weight == 0 {
			weight = 1.0
		}
		totalWeight += weight
	}

	currentWeight := 0.0

	for idx, participantShape := range diagramProcess.Participant_Shapes {
		shapeWeight := participantShape.WidthWeight
		if shapeWeight == 0 {
			shapeWeight = 1.0
		}
		participantWidth := 0.0
		if totalWeight > 0 {
			participantWidth = shapeWeight * (participantsWidth / totalWeight)
		}

		if participantShape.IsHidden {
			currentWeight += shapeWeight
			continue
		}

		rect := new(svg.Rect)
		layer.Rects = append(layer.Rects, rect)
		diagramProcess.map_SvgRect_Participant[rect] = participantShape.Participant

		rect.Name = participantShape.GetName()
		rect.Stroke = "#E0E0E0"
		rect.StrokeWidth = 1
		rect.StrokeOpacity = 1

		rect.Color = "#FFFFFF"
		rect.FillOpacity = 1.0

		// rect cannot move
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.CanHaveBottomHandle = false
		rect.CanHaveLeftHandle = false
		rect.CanHaveTopHandle = false

		// all but the last participant have right handle
		rect.CanHaveRightHandle = func() bool {
			if idx == len(diagramProcess.Participant_Shapes)-1 {
				return false
			}
			return true
		}()

		// visuals
		rect.RX = 0
		rect.StrokeWidth = 1

		if totalWeight > 0 {
			rect.X = rectOfOwningProcess.X + horizontalMargin + currentWeight*(participantsWidth/totalWeight)
		} else {
			rect.X = rectOfOwningProcess.X + horizontalMargin
		}
		rect.Width = participantWidth

		rect.Y = rectOfOwningProcess.Y + verticalTopMargin + verticalTopMarginForTitle
		rect.Height = rectOfOwningProcess.Height - verticalTopMargin - verticalBottomMargin - verticalTopMarginForTitle

		if participantShape.Participant.IsProcessResource {
			rect.Y = rectOfOwningProcess.Y + verticalTopMargin
			rect.Height = rectOfOwningProcess.Height - verticalTopMargin - verticalBottomMargin
		}

		// make the participant shape peer of the process shape
		rect.Peers = append(rect.Peers, rectOfOwningProcess)
		rectOfOwningProcess.Peers = append(rectOfOwningProcess.Peers, rect)

		// override default behavior, we need to commit when the rect is moved
		rect.OnSelect = onSelectRectShape(stager, participantShape.Participant, participantShape)
		rect.OnMove = func(x, y float64) {}
		rect.OnResize = func(x, y, width, height float64) {
			if width != participantWidth {
				othersWeight := totalWeight - shapeWeight
				if othersWeight > 0 {
					boundedWidth := width
					if boundedWidth > participantsWidth-10 {
						boundedWidth = participantsWidth - 10
					}
					if boundedWidth < 10 {
						boundedWidth = 10
					}
					newWeight := (boundedWidth * othersWeight) / (participantsWidth - boundedWidth)

					participantShape.WidthWeight = newWeight
					stager.stage.Commit()
				}
			}
		}

		diagramProcess.map_Participant_Rect[participantShape.Participant] = rect

		if !participantShape.Participant.IsProcessResource {
			title := new(svg.RectAnchoredText)
			title.Name = participantShape.GetAbstractElement().GetName()

			content := participantShape.GetAbstractElement().GetName()
			if diagramProcess.GetIsShowPrefix() {
				content = participantShape.GetAbstractElement().GetComputedPrefix() + " " + content
			}
			if diagramProcess.GetIsShowPivotCorrespondences() {
				if hook := formatAllocationHooks(participantShape.Participant.IF_to_allocations); hook != "" {
					content += "\n" + hook
				}
			}

			if rect.Width > 0 {
				content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/root.NbPixPerCharacter))
			}
			title.Content = content
			title.StrokeWidth = 0
			title.StrokeOpacity = 1
			title.Color = "#333333"
			title.FillOpacity = 1

			title.FontSize = "16px"
			title.FontWeight = "500"
			title.X_Offset = 0
			title.Y_Offset = -verticalTopMarginForTitle / 2.0
			title.RectAnchorType = svg.RECT_TOP
			title.TextAnchorType = svg.TEXT_ANCHOR_CENTER

			rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, title)
		}
		syncRectPresentation(participantShape, rect)
		if !participantShape.Participant.IsProcessResource && participantShape.Participant.SVG != "" {
			iconColor := "#333333"
			if len(rect.RectAnchoredTexts) > 0 && rect.RectAnchoredTexts[0].Color != "" {
				iconColor = rect.RectAnchoredTexts[0].Color
			}
			participantIconSize := SVGIconSizeDefault
			if participantShape.Participant.IsSVG48x48 {
				participantIconSize = SVGIconSize48
			}
			iconPaths := buildSVGRectAnchoredPaths(
				participantShape.Participant.GetName(),
				participantShape.Participant.SVG,
				svg.RECT_TOP_LEFT,
				12.0,
				-(verticalTopMarginForTitle+participantIconSize)/2.0,
				participantIconSize,
				iconColor,
			)
			if len(iconPaths) > 0 {
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
				AdjustRectTitleForLeftIcon(stager, diagramProcess, participantShape, rect, 12.0+participantIconSize+8.0)
			}
		}
		titleBox := &svg.RectAnchoredRect{
			Name:           participantShape.GetAbstractElement().GetName(),
			Stroke:         "#E0E0E0",
			StrokeWidth:    1,
			StrokeOpacity:  1,
			X_Offset:       0,
			Y_Offset:       -verticalTopMarginForTitle,
			Height:         verticalTopMarginForTitle,
			Width:          rect.Width,
			RectAnchorType: svg.RECT_TOP_LEFT,
		}
		rect.RectAnchoredRects = append(rect.RectAnchoredRects, titleBox)

		boxHeigth, anchoredRect := stager.drawParticipantAllocatedResources(participantShape.Participant, diagramProcess, rect, svg.RECT_TOP)
		_ = boxHeigth
		_ = anchoredRect

		if participantShape.Participant.IsProcessResource {
			if boxHeigth > 0 {
				titleBox.Y_Offset = 0
				titleBox.Height = boxHeigth
			} else {
				titleBox.Height = 0
				titleBox.StrokeWidth = 0
			}
		}

		currentWeight += shapeWeight
	}

	// make all participant shapes peers together, so that if one of them move, all the others move as well
	for _, participantShape := range diagramProcess.Participant_Shapes {
		if participantShape.IsHidden {
			continue
		}
		rect := diagramProcess.map_Participant_Rect[participantShape.Participant]
		if rect == nil {
			continue
		}
		for _, otherParticipantShape := range diagramProcess.Participant_Shapes {
			if participantShape == otherParticipantShape || otherParticipantShape.IsHidden {
				continue
			}
			otherRect := diagramProcess.map_Participant_Rect[otherParticipantShape.Participant]
			if otherRect == nil {
				continue
			}
			rect.Peers = append(rect.Peers, otherRect)
			otherRect.Peers = append(otherRect.Peers, rect)
		}
	}
}

func (stager *Stager) drawExternalParticipantShapes(diagramProcess *DiagramProcess, layer *svg.Layer) {
	root := stager.GetRootLibrary()

	diagramProcess.map_ExternalParticipant_Rect = make(map[*ExternalParticipant]*svg.Rect)
	for _, externalParticipantShape := range diagramProcess.ExternalParticipant_Shapes {
		if externalParticipantShape.IsHidden || externalParticipantShape.ExternalParticipant == nil {
			continue
		}

		rect := new(svg.Rect)
		layer.Rects = append(layer.Rects, rect)

		rect.Name = externalParticipantShape.GetName()
		rect.X = externalParticipantShape.GetX()
		rect.Y = externalParticipantShape.GetY()
		rect.Width = externalParticipantShape.GetWidth()
		rect.Height = externalParticipantShape.GetHeight()

		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.CanHaveBottomHandle = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true

		rect.RX = 0
		rect.StrokeWidth = 1.0
		rect.StrokeOpacity = 1.0

		rect.StrokeWidth = 1
		rect.StrokeOpacity = 1

		rect.FillOpacity = 1.0

		rect.Color = "#F8F9FA"
		rect.FillOpacity = 1.0
		rect.Stroke = "#E0E0E0"

		if !externalParticipantShape.ExternalParticipant.IsProcessResource {
			title := new(svg.RectAnchoredText)
			title.Name = externalParticipantShape.GetAbstractElement().GetName()

			content := externalParticipantShape.GetAbstractElement().GetName()
			if diagramProcess.GetIsShowPrefix() {
				content = externalParticipantShape.GetAbstractElement().GetComputedPrefix() + " " + content
			}

			if rect.Width > 0 && root != nil && root.NbPixPerCharacter > 0 {
				content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/root.NbPixPerCharacter))
			}
			title.Content = content
			title.StrokeWidth = 0
			title.StrokeOpacity = 1
			title.Color = "#333333"
			title.FillOpacity = 1
			title.FontSize = "16px"
			title.FontWeight = "500"
			title.X_Offset = 0
			title.Y_Offset = 0
			title.RectAnchorType = svg.RECT_CENTER_MIDDLE
			title.TextAnchorType = svg.TEXT_ANCHOR_CENTER

			rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, title)
		}
		syncRectPresentation(externalParticipantShape, rect)
		if !externalParticipantShape.ExternalParticipant.IsProcessResource && externalParticipantShape.ExternalParticipant.SVG != "" {
			iconColor := "#333333"
			if len(rect.RectAnchoredTexts) > 0 && rect.RectAnchoredTexts[0].Color != "" {
				iconColor = rect.RectAnchoredTexts[0].Color
			}
			extParticipantIconSize := SVGIconSizeDefault
			if externalParticipantShape.ExternalParticipant.IsSVG48x48 {
				extParticipantIconSize = SVGIconSize48
			}
			iconPaths := buildSVGRectAnchoredPaths(
				externalParticipantShape.ExternalParticipant.GetName(),
				externalParticipantShape.ExternalParticipant.SVG,
				svg.RECT_LEFT,
				10.0,
				-extParticipantIconSize/2.0,
				extParticipantIconSize,
				iconColor,
			)
			if len(iconPaths) > 0 {
				if externalParticipantShape.ExternalParticipant.IsSVG48x48 && rect.Height < SVGIconSize48+8.0 {
					rect.Height = SVGIconSize48 + 8.0
				}
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
				AdjustRectTitleForLeftIcon(stager, diagramProcess, externalParticipantShape, rect, 10.0+extParticipantIconSize+8.0)
			}
		}

		rect.OnSelect = onSelectRectShape(stager, externalParticipantShape.ExternalParticipant, externalParticipantShape)
		rect.OnMove = onMoveRectElement(stager, externalParticipantShape, false)
		rect.OnResize = onResizeRectElement(stager, externalParticipantShape)

		externalParticipantWidth := 5.0
		if externalParticipantShape.TailHeigth == 0 {
			externalParticipantShape.TailHeigth = 100.0
		}

		anchorType := svg.RECT_BOTTOM
		if externalParticipantShape.ExternalParticipant.IsProcessResource {
			anchorType = svg.RECT_TOP
		}

		boxHeight, rectAnchoredRect := stager.drawExternalParticipantAllocatedProcessesAndResources(
			externalParticipantShape.ExternalParticipant,
			diagramProcess,
			rect,
			anchorType)
		_ = rectAnchoredRect

		if externalParticipantShape.ExternalParticipant.IsProcessResource && boxHeight > 0 {
			rect.Height = boxHeight
			boxHeight = 0
		}

		// have the process rect be an obstacle to the rect
		processRect := diagramProcess.map_Process_Rect[diagramProcess.owningProcess]
		if processRect != nil {
			rect.Obstacles = append(rect.Obstacles, processRect)
			processRect.Obstacles = append(processRect.Obstacles, rect)
		}

		tailRect := &svg.Rect{
			Name:                "Tail" + rect.GetName(),
			CanMoveHorizontaly:  true,
			CanMoveVerticaly:    true,
			Stroke:              "#9E9E9E",
			StrokeWidth:         1.5,
			StrokeOpacity:       1,
			StrokeDashArray:     "5 5",
			Color:               "transparent",
			FillOpacity:         0.0,
			Width:               externalParticipantWidth,
			Height:              externalParticipantShape.TailHeigth - boxHeight,
			X:                   rect.X + (rect.Width-externalParticipantWidth)/2.0,
			Y:                   rect.Y + rect.Height + boxHeight,
			CanHaveBottomHandle: true,
		}
		diagramProcess.map_ExternalParticipant_Rect[externalParticipantShape.ExternalParticipant] = tailRect

		// tail rect and rect are moved togethere, therefore they are peers
		rect.Peers = append(rect.Peers, tailRect)
		tailRect.Peers = append(tailRect.Peers, rect)

		// this is the tail rect that is used for drawing links between external participant and task, so we need to keep a reference of it in the diagram process
		diagramProcess.map_SvgRect_ExternalParticipantShape[tailRect] = externalParticipantShape
		// if the tailRect bottom handle is used, the heigth is updated
		tailRect.OnSelect = func() {}
		tailRect.OnMove = func(x, y float64) {}
		tailRect.OnResize = func(x, y, width, height float64) {
			diffSize := externalParticipantShape.TailHeigth != height+boxHeight

			if diffSize {
				externalParticipantShape.TailHeigth = height + boxHeight
				stager.stage.CommitWithSuspendedCallbacks()
			}
		}
		layer.Rects = append(layer.Rects, tailRect)
	}
}

// taskDisplayLabel formats a Task label as "<Task.Name> : <Task.Type.Name>"
// when task.Type is set and its name differs from task.Name, or "<Task.Name>" otherwise.
func taskDisplayLabel(task *Task) string {
	if task == nil {
		return ""
	}
	if task.Type != nil && task.Type.GetName() != "" && task.GetName() != task.Type.GetName() {
		return task.GetName() + " : " + task.Type.GetName()
	}
	return task.GetName()
}

func (stager *Stager) drawTaskShapes(diagramProcess *DiagramProcess, layer *svg.Layer) {
	rm := stager.stage.GetSliceOfPointersReverseMap[Participant, Task](GongGetAssociationName[Participant]().Tasks[0].Name)

	diagramProcess.map_Task_Rect = make(map[*Task]*svg.Rect)
	for _, taskShape := range diagramProcess.Task_Shapes {
		if taskShape.IsHidden {
			continue
		}

		task := taskShape.Task
		participants := rm[task]
		if len(participants) == 0 {
			continue
		}

		participant := participants[0]
		participantRect := diagramProcess.map_Participant_Rect[participant]
		if participantRect == nil {
			continue
		}

		processRect := diagramProcess.map_Process_Rect[diagramProcess.owningProcess]
		if processRect == nil {
			continue
		}

		rect := svgRect(
			stager,
			diagramProcess,
			taskShape,
			layer)
		diagramProcess.map_SvgRect_TaskShape[rect] = taskShape

		if !task.IsForkJoin && !task.IsDecisionNode {
			if task.Type != nil && !task.IsStartTask && !task.IsEndTask {
				rect.URLPath = "../../../References/Processes/" + task.Type.GetReferencePath() + "/index.html"
			} else {
				rect.URLPath = "../../../References/Tasks/" + task.GetReferencePath() + "/index.html"
			}
			rect.URLTarget = svg.LINK_TARGET_BLANK

			rect.RectAnchoredTexts[0].URLPath = rect.URLPath
			rect.RectAnchoredTexts[0].URLTarget = svg.LINK_TARGET_BLANK
		}

		// make the rect of the task move with alls participant rect and the process rect
		// not the opposite !
		processRect.Peers = append(processRect.Peers, rect)

		// we range over the non hidden participants and have the task shape appended as peer
		for _, pShape := range diagramProcess.Participant_Shapes {
			if pShape.IsHidden {
				continue
			}
			participantRect := diagramProcess.map_Participant_Rect[pShape.Participant]
			if participantRect == nil {
				continue
			}
			participantRect.Peers = append(participantRect.Peers, rect)
		}

		rect.EnclosingRect = participantRect

		rect.Color = "#E3F2FD"
		rect.FillOpacity = 1.0
		rect.Stroke = "#90CAF9"
		rect.StrokeWidth = 1.5
		rect.StrokeOpacity = 1.0
		rect.RX = 5.0

		if len(rect.RectAnchoredTexts) > 0 {
			rect.RectAnchoredTexts[0].FontFamily = "sans-serif"
			rect.RectAnchoredTexts[0].Color = "#333333"
		}
		if !task.IsStartTask && !task.IsEndTask && !task.IsForkJoin && !task.IsDecisionNode {
			if task.Type != nil {
				rect.Stroke = "#42A5F5"
				rect.StrokeWidth = 3.0
				rect.StrokeOpacity = 1.0
			}
			syncRectPresentation(taskShape, rect)

			if task.Type != nil {
				if len(rect.RectAnchoredTexts) > 0 {
					title := rect.RectAnchoredTexts[0]
					label := taskDisplayLabel(task)
					if diagramProcess.GetIsShowPrefix() && task.GetComputedPrefix() != "" {
						label = task.GetComputedPrefix() + " " + label
					}
					root := stager.GetRootLibrary()
					if rect.Width > 0 && root != nil && root.NbPixPerCharacter > 0 {
						maxChars := int((rect.Width - 16.0) / root.NbPixPerCharacter)
						if maxChars < 1 {
							maxChars = 1
						}
						label = strutils.WrapStringPreservingNewlines(label, maxChars)
					}
					title.Content = label
					title.Y_Offset = -6.0
				}

				markerStroke := "#1976D2"
				if taskShape.GetIsPresentationOverridden() && rect.Stroke != "" {
					markerStroke = rect.Stroke
				}
				subProcessBox := &svg.RectAnchoredPath{
					Name:           task.GetName() + "_subprocess_box",
					Definition:     "M 2 0 H 12 Q 14 0 14 2 V 12 Q 14 14 12 14 H 2 Q 0 14 0 12 V 2 Q 0 0 2 0 Z",
					RectAnchorType: svg.RECT_BOTTOM,
					X_Offset:       -7.0,
					Y_Offset:       -18.0,
					Presentation: svg.Presentation{
						Color:         "#FFFFFF",
						FillOpacity:   0.95,
						Stroke:        markerStroke,
						StrokeWidth:   1.5,
						StrokeOpacity: 1.0,
					},
				}
				subProcessPlus := &svg.RectAnchoredPath{
					Name:           task.GetName() + "_subprocess_plus",
					Definition:     "M 7 3.5 V 10.5 M 3.5 7 H 10.5",
					RectAnchorType: svg.RECT_BOTTOM,
					X_Offset:       -7.0,
					Y_Offset:       -18.0,
					Presentation: svg.Presentation{
						Color:         "none",
						FillOpacity:   0.0,
						Stroke:        markerStroke,
						StrokeWidth:   1.6,
						StrokeOpacity: 1.0,
					},
				}
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, subProcessBox, subProcessPlus)
			}
		}

		// pick up the title of the rect
		stateTitleText := rect.RectAnchoredTexts[0]
		smallRadius := 10.0
		if task.IsStartTask {
			stateTitleText.TextAnchorType = svg.TEXT_ANCHOR_START
			stateTitleText.RectAnchorType = svg.RECT_TOP_LEFT
			stateTitleText.DominantBaseline = svg.DominantBaselineCentral
			stateTitleText.WhiteSpace = svg.WhiteSpaceEnumPre
			stateTitleText.X_Offset = 0
			stateTitleText.Y_Offset = 0

			circle := new(svg.RectAnchoredPath)
			circle.Stroke = "#90CAF9"
			circle.StrokeWidth = 2
			circle.StrokeOpacity = 1

			circle.Color = "#E3F2FD"
			circle.FillOpacity = 1.0

			// force size
			rect.CanHaveBottomHandle = false
			rect.CanHaveTopHandle = false

			// we allow resizing for the sake of the text width
			if rect.Width < 2*smallRadius {
				rect.Width = 2 * smallRadius
			}
			rect.Height = 2 * smallRadius

			circle.Definition = fmt.Sprintf("M %f 0 A %f %f 0 0 1 %f %f A %f %f 0 0 1 %f 0 Z",
				smallRadius, smallRadius, smallRadius, smallRadius, 2*smallRadius, smallRadius, smallRadius, smallRadius)
			circle.X_Offset = -smallRadius
			circle.Y_Offset = -smallRadius
			circle.RectAnchorType = svg.RECT_RIGHT
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, circle)

			rect.StrokeOpacity = 0.0
			rect.FillOpacity = 0.0
		}

		bigRadius := 18.0
		if task.IsEndTask {
			stateTitleText.TextAnchorType = svg.TEXT_ANCHOR_START
			stateTitleText.RectAnchorType = svg.RECT_TOP_LEFT
			stateTitleText.DominantBaseline = svg.DominantBaselineCentral
			stateTitleText.WhiteSpace = svg.WhiteSpaceEnumPre
			stateTitleText.X_Offset = 0
			stateTitleText.Y_Offset = 0

			rect.CanHaveBottomHandle = false
			rect.CanHaveTopHandle = false
			if rect.Width < 2*bigRadius {
				rect.Width = 2 * bigRadius
			}
			rect.Height = 2 * bigRadius

			{
				circle := new(svg.RectAnchoredPath)

				circle.Stroke = "#90CAF9"
				circle.StrokeWidth = 2
				circle.StrokeOpacity = 1.0

				circle.Definition = fmt.Sprintf("M %f 0 A %f %f 0 0 1 %f %f A %f %f 0 0 1 %f 0 Z",
					bigRadius, bigRadius, bigRadius, bigRadius, 2*bigRadius, bigRadius, bigRadius, bigRadius)
				circle.X_Offset = -2 * bigRadius
				circle.Y_Offset = -bigRadius
				circle.RectAnchorType = svg.RECT_RIGHT
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, circle)
			}

			{
				circle := new(svg.RectAnchoredPath)
				circle.Stroke = "#90CAF9"
				circle.StrokeWidth = 2
				circle.StrokeOpacity = 1

				circle.Color = "#90CAF9"
				circle.FillOpacity = 1.0

				circle.Definition = fmt.Sprintf("M %f 0 A %f %f 0 0 1 %f %f A %f %f 0 0 1 %f 0 Z",
					smallRadius, smallRadius, smallRadius, smallRadius, 2*smallRadius, smallRadius, smallRadius, smallRadius)
				circle.X_Offset = -smallRadius - bigRadius
				circle.Y_Offset = -smallRadius
				circle.RectAnchorType = svg.RECT_RIGHT
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, circle)
			}

			rect.StrokeOpacity = 0.0
			rect.FillOpacity = 0.0

		}

		if task.IsForkJoin {
			rect.Color = "#333333"
			rect.FillOpacity = 1.0
			rect.Stroke = "#333333"
			rect.StrokeWidth = 1.0
			rect.StrokeOpacity = 1.0
			rect.RX = 2.0

			stateTitleText.Stroke = ""
			stateTitleText.StrokeWidth = 0
			stateTitleText.StrokeOpacity = 0
			stateTitleText.Color = "#333333"
			stateTitleText.FillOpacity = 1.0
			stateTitleText.FontSize = "14px"
			stateTitleText.WhiteSpace = svg.WhiteSpaceEnumPre

			content := task.GetName()
			if diagramProcess.GetIsShowPrefix() && task.GetComputedPrefix() != "" {
				content = task.GetComputedPrefix() + " " + content
			}
			stateTitleText.Content = content

			syncRectPresentation(taskShape, rect)

			if taskShape.IsVertical {
				rect.Width = ForkJoinBarThickness
				if rect.Height < ForkJoinMinLength {
					rect.Height = ForkJoinDefaultLength
				}
				if diagramProcess.IsEditable() {
					rect.CanHaveLeftHandle = false
					rect.CanHaveRightHandle = false
					rect.CanHaveTopHandle = true
					rect.CanHaveBottomHandle = true
				}
				stateTitleText.RectAnchorType = svg.RECT_TOP
				stateTitleText.TextAnchorType = svg.TEXT_ANCHOR_CENTER
				stateTitleText.DominantBaseline = svg.DominantBaselineAuto
				stateTitleText.X_Offset = 0
				stateTitleText.Y_Offset = -8
			} else {
				rect.Height = ForkJoinBarThickness
				if rect.Width < ForkJoinMinLength {
					rect.Width = ForkJoinDefaultLength
				}
				if diagramProcess.IsEditable() {
					rect.CanHaveLeftHandle = true
					rect.CanHaveRightHandle = true
					rect.CanHaveTopHandle = false
					rect.CanHaveBottomHandle = false
				}
				stateTitleText.RectAnchorType = svg.RECT_RIGHT
				stateTitleText.TextAnchorType = svg.TEXT_ANCHOR_START
				stateTitleText.DominantBaseline = svg.DominantBaselineCentral
				stateTitleText.X_Offset = 8
				stateTitleText.Y_Offset = 0
			}

			stateTitleText.StrokeWidth = 0
			stateTitleText.StrokeOpacity = 0

			if !taskShape.IsNameDisplayed {
				rect.RectAnchoredTexts = nil
			}
		}

		if task.IsDecisionNode {
			halfSize := DecisionDiamondSize / 2.0

			rect.Width = DecisionDiamondSize
			rect.Height = DecisionDiamondSize
			rect.Color = "#E3F2FD"
			rect.FillOpacity = 1.0
			rect.Stroke = "#90CAF9"
			rect.StrokeWidth = 2.0
			rect.StrokeOpacity = 1.0
			rect.RX = 0.0

			if diagramProcess.IsEditable() {
				rect.CanHaveLeftHandle = false
				rect.CanHaveRightHandle = false
				rect.CanHaveTopHandle = false
				rect.CanHaveBottomHandle = false
			}

			stateTitleText.Stroke = ""
			stateTitleText.StrokeWidth = 0
			stateTitleText.StrokeOpacity = 0
			stateTitleText.Color = "#333333"
			stateTitleText.FillOpacity = 1.0
			stateTitleText.FontSize = "14px"
			stateTitleText.WhiteSpace = svg.WhiteSpaceEnumPre
			stateTitleText.RectAnchorType = svg.RECT_TOP_LEFT
			stateTitleText.TextAnchorType = svg.TEXT_ANCHOR_END
			stateTitleText.DominantBaseline = svg.DominantBaselineAuto
			stateTitleText.X_Offset = 18
			stateTitleText.Y_Offset = -8

			content := task.GetName()
			if diagramProcess.GetIsShowPrefix() && task.GetComputedPrefix() != "" {
				content = task.GetComputedPrefix() + " " + content
			}
			stateTitleText.Content = content

			syncRectPresentation(taskShape, rect)

			diamond := &svg.RectAnchoredPath{
				Name:                task.GetName() + "_diamond",
				Definition:          fmt.Sprintf("M %f 0 L %f %f L %f %f L 0 %f Z", halfSize, DecisionDiamondSize, halfSize, halfSize, DecisionDiamondSize, halfSize),
				RectAnchorType:      svg.RECT_TOP_LEFT,
				X_Offset:            0,
				Y_Offset:            0,
				ScalePropotionnally: true,
				AppliedScaling:      1.0,
				Presentation: svg.Presentation{
					Color:           rect.Color,
					FillOpacity:     rect.FillOpacity,
					Stroke:          rect.Stroke,
					StrokeWidth:     rect.StrokeWidth,
					StrokeOpacity:   rect.StrokeOpacity,
					StrokeDashArray: rect.StrokeDashArray,
				},
			}
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, diamond)

			rect.FillOpacity = 0.0
			rect.StrokeOpacity = 0.0

			stateTitleText.StrokeWidth = 0
			stateTitleText.StrokeOpacity = 0

			if !taskShape.IsNameDisplayed {
				rect.RectAnchoredTexts = nil
			}
		}
		diagramProcess.map_Task_Rect[taskShape.Task] = rect
	}
}

func (stager *Stager) drawDataStoreShapes(diagramProcess *DiagramProcess, layer *svg.Layer) {
	root := stager.GetRootLibrary()
	diagramProcess.map_DataStore_Rect = make(map[*DataStore]*svg.Rect)

	for _, dataStoreShape := range diagramProcess.DataStore_Shapes {
		if dataStoreShape == nil || dataStoreShape.GetIsHidden() || dataStoreShape.DataStore == nil {
			continue
		}
		dataStore := dataStoreShape.DataStore

		minWidth := DataStoreMinWidth
		minHeight := DataStoreMinHeight
		if strings.TrimSpace(dataStore.SVG) != "" && dataStore.IsSVG48x48 {
			minWidth = DataStoreSVG48MinWidth
			minHeight = DataStoreSVG48MinHeight
		}
		if dataStoreShape.Width <= 0 {
			dataStoreShape.Width = DataStoreDefaultWidth
		} else if dataStoreShape.Width < minWidth {
			dataStoreShape.Width = minWidth
		}
		if dataStoreShape.Height <= 0 {
			defaultHeight := DataStoreDefaultHeight
			if defaultHeight < minHeight {
				defaultHeight = minHeight
			}
			dataStoreShape.Height = defaultHeight
		} else if dataStoreShape.Height < minHeight {
			dataStoreShape.Height = minHeight
		}

		rect := svgRect(
			stager,
			diagramProcess,
			dataStoreShape,
			layer)

		diagramProcess.map_DataStore_Rect[dataStore] = rect
		diagramProcess.map_SvgRect_DataStoreShape[rect] = dataStoreShape

		rect.URLPath = "../../../References/DataStores/" + dataStore.GetReferencePath() + "/index.html"
		rect.URLTarget = svg.LINK_TARGET_BLANK

		rect.Color = "#E8F5E9"
		rect.FillOpacity = 1.0
		rect.Stroke = "#66BB6A"
		rect.StrokeWidth = 1.5
		rect.StrokeOpacity = 1.0
		rect.RX = 0.0

		var title *svg.RectAnchoredText
		if len(rect.RectAnchoredTexts) > 0 {
			title = rect.RectAnchoredTexts[0]
			title.FontFamily = "sans-serif"
			title.FontSize = "15px"
			title.FontWeight = "500"
			title.Color = "#333333"
			title.Stroke = ""
			title.StrokeWidth = 0
			title.StrokeOpacity = 0
			title.URLPath = rect.URLPath
			title.URLTarget = svg.LINK_TARGET_BLANK
		}

		syncRectPresentation(dataStoreShape, rect)

		w := rect.Width
		h := rect.Height
		rx := w / 2.0
		ry := math.Min(11.0, math.Max(5.5, h*0.13))
		bandGap := math.Min(4.5, ry*0.42)

		strokeOpacity := rect.StrokeOpacity
		if strokeOpacity == 0 {
			strokeOpacity = 1.0
		}
		fillOpacity := rect.FillOpacity
		if fillOpacity == 0 {
			fillOpacity = 1.0
		}

		// BPMN 2.0 3D Cylinder outer silhouette (top cap + vertical walls + curved bottom)
		cylinderBody := &svg.RectAnchoredPath{
			Name: dataStore.GetName() + "_cylinder_body",
			Definition: fmt.Sprintf(
				"M 0 %g A %g %g 0 0 1 %g %g L %g %g A %g %g 0 0 1 0 %g Z",
				ry, rx, ry, w, ry, w, h-ry, rx, ry, h-ry,
			),
			RectAnchorType:      svg.RECT_TOP_LEFT,
			X_Offset:            0,
			Y_Offset:            0,
			ScalePropotionnally: false,
			Presentation: svg.Presentation{
				Color:           rect.Color,
				FillOpacity:     fillOpacity,
				Stroke:          rect.Stroke,
				StrokeWidth:     rect.StrokeWidth,
				StrokeOpacity:   strokeOpacity,
				StrokeDashArray: rect.StrokeDashArray,
			},
		}
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, cylinderBody)

		// BPMN 2.0 top lid front ellipse arc + two concentric database drum rim lines
		y1 := ry + bandGap
		y2 := ry + 2.0*bandGap
		cylinderRim := &svg.RectAnchoredPath{
			Name: dataStore.GetName() + "_cylinder_rim",
			Definition: fmt.Sprintf(
				"M 0 %g A %g %g 0 0 0 %g %g M 0 %g A %g %g 0 0 0 %g %g M 0 %g A %g %g 0 0 0 %g %g",
				ry, rx, ry, w, ry,
				y1, rx, ry, w, y1,
				y2, rx, ry, w, y2,
			),
			RectAnchorType:      svg.RECT_TOP_LEFT,
			X_Offset:            0,
			Y_Offset:            0,
			ScalePropotionnally: false,
			Presentation: svg.Presentation{
				Color:           "none",
				FillOpacity:     0.0,
				Stroke:          rect.Stroke,
				StrokeWidth:     rect.StrokeWidth,
				StrokeOpacity:   strokeOpacity,
				StrokeDashArray: rect.StrokeDashArray,
			},
		}
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, cylinderRim)

		topFaceY := 2.0*ry + 2.0*bandGap
		bottomFaceY := h - ry*0.3
		faceCenterY := (topFaceY + bottomFaceY) / 2.0

		leftMargin := 10.0
		rightMargin := 10.0
		if dataStore.SVG != "" {
			iconColor := "#333333"
			if title != nil && title.Color != "" {
				iconColor = title.Color
			}
			dataStoreIconSize := 20.0
			if dataStore.IsSVG48x48 {
				dataStoreIconSize *= SVGIconScale2x
			}
			iconPaths := buildSVGRectAnchoredPaths(
				dataStore.GetName(),
				dataStore.SVG,
				svg.RECT_TOP_LEFT,
				10.0,
				faceCenterY-dataStoreIconSize/2.0,
				dataStoreIconSize,
				iconColor,
			)
			if len(iconPaths) > 0 {
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
				leftMargin = 10.0 + dataStoreIconSize + 6.0
			}
		}

		if title != nil {
			content := dataStore.GetName()
			if dataStore.Acronym != "" {
				content = dataStore.Acronym
			}
			if diagramProcess.GetIsShowPrefix() && dataStore.GetComputedPrefix() != "" {
				content = dataStore.GetComputedPrefix() + " " + content
			}
			availableWidth := w - (leftMargin + rightMargin)
			if availableWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
				content = strutils.WrapStringPreservingNewlines(content, int(availableWidth/root.NbPixPerCharacter))
			}
			title.Content = content
			title.RectAnchorType = svg.RECT_CENTER_MIDDLE
			title.TextAnchorType = svg.TEXT_ANCHOR_CENTER
			title.X_Offset = (leftMargin - rightMargin) / 2.0
			title.Y_Offset = faceCenterY - h/2.0
			title.Stroke = ""
			title.StrokeWidth = 0
			title.StrokeOpacity = 0
		}

		// Hide the underlying rectangular hit-box so only the BPMN cylinder is rendered
		rect.FillOpacity = 0.0
		rect.StrokeOpacity = 0.0
	}
}

func (stager *Stager) drawControlFlowShapes(diagramProcess *DiagramProcess, layer *svg.Layer) map[*ControlFlow]*svg.Link {
	map_ControlFlow_Link := make(map[*ControlFlow]*svg.Link)
	for _, controlFlowShape := range diagramProcess.ControlFlow_Shapes {
		if controlFlowShape.GetIsHidden() {
			continue
		}
		cf := controlFlowShape.ControlFlow
		if cf == nil {
			continue
		}
		startTask := cf.Start
		endTask := cf.End

		if startTask == nil || endTask == nil {
			log.Panic("There should be a start task and a end task")
		}

		startRect := diagramProcess.map_Task_Rect[startTask]
		endRect := diagramProcess.map_Task_Rect[endTask]

		if startRect == nil || endRect == nil {
			continue
		}

		link := svgAssociationLinkAsCT[AbstractType](
			stager,
			startRect, endRect,
			controlFlowShape,
			layer,
			false)

		link.Stroke = "#333333"
		link.StrokeWidth = 1.5
		link.StrokeOpacity = 1.0

		if cf.Guard != "" {
			guardText := &svg.LinkAnchoredText{
				Name:            cf.Name + "_guard",
				Content:         "[" + cf.Guard + "]",
				AutomaticLayout: true,
				LinkAnchorType:  svg.LINK_LEFT_OR_TOP,
				Presentation: svg.Presentation{
					Color:         "#333333",
					FillOpacity:   1.0,
					Stroke:        "",
					StrokeWidth:   0,
					StrokeOpacity: 0,
				},
				TextAttributes: svg.TextAttributes{
					FontSize:   "13px",
					FontFamily: "sans-serif",
				},
			}
			if link.StartOrientation == svg.ORIENTATION_HORIZONTAL {
				guardText.Y_Offset = 4
			} else {
				guardText.Y_Offset = -4
			}
			link.TextAtArrowStart = append(link.TextAtArrowStart, guardText)
		}

		syncLinkPresentation(controlFlowShape, link)
		for _, txt := range link.TextAtArrowStart {
			txt.StrokeWidth = 0
			txt.StrokeOpacity = 0
		}
		map_ControlFlow_Link[cf] = link

		stager.drawFlowDataShapes(diagramProcess, layer, controlFlowShape, controlFlowShape.dataShapes, startRect, endRect, true)
	}
	return map_ControlFlow_Link
}

func (stager *Stager) drawDataFlowShapes(diagramProcess *DiagramProcess, layer *svg.Layer) map[*DataFlow]*svg.Link {
	map_DataFlow_Link := make(map[*DataFlow]*svg.Link)

	for _, dataFlowShape := range diagramProcess.DataFlow_Shapes {
		if dataFlowShape.GetIsHidden() {
			continue
		}

		var startRect, endRect *svg.Rect
		df := dataFlowShape.DataFlow

		switch df.Type {
		case DataFlow_Task2Task:
			if df.StartTask == nil || df.EndTask == nil {
				log.Panic("There should be a start task and an end task")
			}
			startRect = diagramProcess.map_Task_Rect[df.StartTask]
			endRect = diagramProcess.map_Task_Rect[df.EndTask]
		case DataFlow_ExternalParticipant2Task:
			if df.StartParticipant == nil || df.EndTask == nil {
				log.Panic("There should be a start external participant and an end task")
			}
			startRect = diagramProcess.map_ExternalParticipant_Rect[df.StartParticipant]
			endRect = diagramProcess.map_Task_Rect[df.EndTask]
		case DataFlow_Task2ExternalParticipant:
			if df.StartTask == nil || df.EndParticipant == nil {
				log.Panic("There should be a start task and an end external participant")
			}
			startRect = diagramProcess.map_Task_Rect[df.StartTask]
			endRect = diagramProcess.map_ExternalParticipant_Rect[df.EndParticipant]
		case DataFlow_DataStore2Task:
			if df.StartDataStore == nil || df.EndTask == nil {
				continue
			}
			startRect = diagramProcess.map_DataStore_Rect[df.StartDataStore]
			endRect = diagramProcess.map_Task_Rect[df.EndTask]
		case DataFlow_Task2DataStore:
			if df.StartTask == nil || df.EndDataStore == nil {
				continue
			}
			startRect = diagramProcess.map_Task_Rect[df.StartTask]
			endRect = diagramProcess.map_DataStore_Rect[df.EndDataStore]
		}

		if startRect == nil || endRect == nil {
			continue
		}

		link := svgAssociationLinkAsCT[AbstractType](
			stager,
			startRect, endRect,
			dataFlowShape,
			layer,
			false)

		link.Presentation.StrokeDashArray = "5,5"
		link.Stroke = "#4CAF50"
		link.StrokeWidth = 1.5
		link.StrokeOpacity = 1.0
		syncLinkPresentation(dataFlowShape, link)

		link.StartArrowSize = link.EndArrowSize
		switch df.Direction {
		case Unspecified:
			link.HasEndArrow = false
		case BothWays:
			link.HasStartArrow = true
		case Backward:
			link.HasEndArrow = false
			link.HasStartArrow = true
		}

		map_DataFlow_Link[df] = link

		stager.drawFlowDataShapes(diagramProcess, layer, dataFlowShape, dataFlowShape.dataShapes, startRect, endRect, false)
	}

	return map_DataFlow_Link
}

func (stager *Stager) drawFlowDataShapes(
	diagramProcess *DiagramProcess,
	layer *svg.Layer,
	linkShape LinkShapeInterface,
	dataShapes []*DataShape,
	startRect *svg.Rect,
	endRect *svg.Rect,
	isControlFlow bool,
) {
	root := stager.GetRootLibrary()

	var visibleDataShapes []*DataShape
	for _, ds := range dataShapes {
		if ds != nil && !ds.GetIsHidden() && ds.Data != nil {
			visibleDataShapes = append(visibleDataShapes, ds)
		}
	}
	if len(visibleDataShapes) == 0 {
		return
	}

	type preparedDataItem struct {
		dataShape        *DataShape
		content          string
		leftMargin       float64
		width            float64
		height           float64
		depth            int
		visibleParentIdx int
		rectY            float64
		iconPaths        []*svg.RectAnchoredPath
	}

	const lineHeight = 18.0
	const subLineHeight = 16.0
	const verticalPadding = 6.0
	const subVerticalPadding = 4.0
	const stackGap = 2.0
	const hierarchyIndent = 16.0
	const minDefaultWidth = 100.0

	visibleIndexByData := make(map[*Data]int, len(visibleDataShapes))
	for idx, ds := range visibleDataShapes {
		visibleIndexByData[ds.Data] = idx
	}

	var items []preparedDataItem
	totalStackHeight := 0.0

	for idx, dataShape := range visibleDataShapes {
		data := dataShape.Data

		depth := 0
		visibleParentIdx := -1
		visitedAnc := make(map[*Data]bool)
		visitedAnc[data] = true
		for anc := data.parentData; anc != nil && !visitedAnc[anc]; anc = anc.parentData {
			visitedAnc[anc] = true
			if pIdx, ok := visibleIndexByData[anc]; ok {
				depth++
				if visibleParentIdx == -1 {
					visibleParentIdx = pIdx
				}
			}
		}

		width := dataShape.GetWidth()
		if width <= 0 {
			if data.SVG != "" {
				if data.IsSVG48x48 {
					width = 215.0
				} else {
					width = 195.0
				}
			} else {
				width = 180.0
			}
			width -= float64(depth) * hierarchyIndent
			if width < minDefaultWidth {
				width = minDefaultWidth
			}
			dataShape.SetWidth(width)
		}

		leftMargin := 6.0
		rightMargin := 6.0
		var iconPaths []*svg.RectAnchoredPath
		const defaultDataIconSize = 16.0
		dataIconSize := defaultDataIconSize
		if data.SVG != "" {
			iconBoxX := 4.0
			iconGap := 4.0
			if data.IsSVG48x48 {
				dataIconSize = defaultDataIconSize * SVGIconScale2x
				iconBoxX = 6.0
				iconGap = 6.0
			}
			iconPaths = buildSVGRectAnchoredPaths(data.GetName(), data.SVG, svg.RECT_LEFT, iconBoxX, -dataIconSize/2.0, dataIconSize, "#555555")
			if len(iconPaths) > 0 {
				leftMargin = iconBoxX + dataIconSize + iconGap
				if data.IsSVG48x48 && width < leftMargin+rightMargin+48.0 {
					width = leftMargin + rightMargin + 48.0
				}
			}
		}

		content := data.Name
		if data.Acronym != "" {
			content = data.Acronym
		}
		if diagramProcess.GetIsShowPrefix() && data.GetComputedPrefix() != "" {
			content = data.GetComputedPrefix() + " " + content
		}
		if diagramProcess.GetIsShowPivotCorrespondences() {
			if hook := formatDataCorrespondenceHooks(data.IF_to_data_correspondences); hook != "" {
				content += "\n" + hook
			}
		}

		availableWidth := width - (leftMargin + rightMargin)
		if availableWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
			content = strutils.WrapStringPreservingNewlines(content, int(availableWidth/root.NbPixPerCharacter))
		}

		itemLineHeight := lineHeight
		itemVerticalPadding := verticalPadding
		if depth > 0 {
			itemLineHeight = subLineHeight
			itemVerticalPadding = subVerticalPadding
		}
		lines := strings.Split(content, "\n")
		height := float64(len(lines))*itemLineHeight + itemVerticalPadding
		if len(iconPaths) > 0 && data.IsSVG48x48 && height < dataIconSize+8.0 {
			height = dataIconSize + 8.0
		}
		dataShape.SetHeight(height)

		items = append(items, preparedDataItem{
			dataShape:        dataShape,
			content:          content,
			leftMargin:       leftMargin,
			width:            width,
			height:           height,
			depth:            depth,
			visibleParentIdx: visibleParentIdx,
			iconPaths:        iconPaths,
		})
		totalStackHeight += height
		if idx > 0 {
			totalStackHeight += stackGap
		}
	}

	var cornerX, cornerY, currentY float64
	startDirection := svg.OrientationType(linkShape.GetStartOrientation())
	endDirection := svg.OrientationType(linkShape.GetEndOrientation())
	startRatio := linkShape.GetStartRatio()
	endRatio := linkShape.GetEndRatio()
	cornerOffsetRatio := linkShape.GetCornerOffsetRatio()

	if !isControlFlow {
		if startDirection == svg.ORIENTATION_HORIZONTAL && endDirection == svg.ORIENTATION_VERTICAL {
			cornerX = endRect.X + endRatio*endRect.Width
			cornerY = startRect.Y + startRatio*startRect.Height
		} else if startDirection == svg.ORIENTATION_VERTICAL && endDirection == svg.ORIENTATION_HORIZONTAL {
			cornerX = startRect.X + startRatio*startRect.Width
			cornerY = endRect.Y + endRatio*endRect.Height
		} else if startDirection == svg.ORIENTATION_HORIZONTAL && endDirection == svg.ORIENTATION_HORIZONTAL {
			cornerX = startRect.X + cornerOffsetRatio*startRect.Width
			cornerY = startRect.Y + startRatio*startRect.Height
		} else if startDirection == svg.ORIENTATION_VERTICAL && endDirection == svg.ORIENTATION_VERTICAL {
			cornerX = startRect.X + startRatio*startRect.Width
			cornerY = startRect.Y + cornerOffsetRatio*startRect.Height
		}
		currentY = cornerY - 4.0 - totalStackHeight
	} else {
		if startDirection == svg.ORIENTATION_HORIZONTAL && endDirection == svg.ORIENTATION_VERTICAL {
			cornerX = endRect.X + endRatio*endRect.Width
			cornerY = startRect.Y + startRatio*startRect.Height
			currentY = cornerY - 4.0 - totalStackHeight
		} else if startDirection == svg.ORIENTATION_VERTICAL && endDirection == svg.ORIENTATION_HORIZONTAL {
			cornerX = startRect.X + startRatio*startRect.Width
			cornerY = endRect.Y + endRatio*endRect.Height
			currentY = cornerY - 4.0 - totalStackHeight
		} else if startDirection == svg.ORIENTATION_HORIZONTAL && endDirection == svg.ORIENTATION_HORIZONTAL {
			effOffset := cornerOffsetRatio
			if effOffset == 0 {
				effOffset = 1.5
			}
			cornerX = startRect.X + effOffset*startRect.Width
			cornerY = startRect.Y + startRatio*startRect.Height
			currentY = cornerY - 4.0 - totalStackHeight
		} else {
			startX := startRect.X + startRatio*startRect.Width
			endX := endRect.X + endRatio*endRect.Width
			cornerX = startX
			startBottom := startRect.Y + startRect.Height
			endTop := endRect.Y
			if math.Abs(startX-endX) <= 10.0 {
				if (cornerOffsetRatio == 0 || cornerOffsetRatio == 1.1) && endTop > startBottom {
					cornerY = (startBottom + endTop) / 2.0
				} else {
					cornerY = startRect.Y + cornerOffsetRatio*startRect.Height
				}
				currentY = cornerY - totalStackHeight/2.0
			} else {
				effOffset := cornerOffsetRatio
				if effOffset == 0 {
					effOffset = 1.5
				}
				cornerY = startRect.Y + effOffset*startRect.Height
				currentY = cornerY - 4.0 - totalStackHeight
			}
		}
	}

	xGap := 4.0
	if isControlFlow {
		xGap = 6.0
	}

	for idx := range items {
		item := &items[idx]
		dataShape := item.dataShape
		data := dataShape.Data

		rectX := cornerX + xGap + float64(item.depth)*hierarchyIndent
		rectY := currentY
		item.rectY = rectY
		currentY += item.height + stackGap

		dataShape.SetX(rectX)
		dataShape.SetY(rectY)

		bgColor := "#FFFFFF"
		strokeColor := "#A5D6A7"
		fontWeight := "600"
		fontSize := "14px"
		if item.depth > 0 {
			bgColor = "#FAFAFA"
			strokeColor = "#C8E6C9"
			fontWeight = "400"
			fontSize = "13px"
		}

		dataRect := &svg.Rect{
			Name:          data.GetName(),
			X:             rectX,
			Y:             rectY,
			Width:         item.width,
			Height:        item.height,
			RX:            3.0,
			Color:         bgColor,
			FillOpacity:   0.85,
			Stroke:        strokeColor,
			StrokeWidth:   1.0,
			StrokeOpacity: 1.0,
			IsSelectable:  true,
		}

		title := &svg.RectAnchoredText{
			Name:             data.GetName(),
			Content:          item.content,
			Color:            "#333333",
			FillOpacity:      1.0,
			Stroke:           "#333333",
			StrokeWidth:      0,
			StrokeOpacity:    1.0,
			FontWeight:       fontWeight,
			FontSize:         fontSize,
			X_Offset:         item.leftMargin,
			Y_Offset:         0,
			RectAnchorType:   svg.RECT_LEFT_MIDDLE,
			TextAnchorType:   svg.TEXT_ANCHOR_START,
			DominantBaseline: svg.DominantBaselineCentral,
		}
		dataRect.RectAnchoredTexts = append(dataRect.RectAnchoredTexts, title)

		if item.depth > 0 && item.visibleParentIdx >= 0 && item.visibleParentIdx < idx {
			parentItem := items[item.visibleParentIdx]
			parentBottomY := parentItem.rectY + parentItem.height
			trunkOffsetX := -hierarchyIndent / 2.0
			topRelY := parentBottomY - rectY
			midRelY := item.height / 2.0
			connectorPath := &svg.RectAnchoredPath{
				Name:                data.GetName() + "_hierarchy_connector",
				Definition:          fmt.Sprintf("M %g %g V %g H 0", trunkOffsetX, topRelY, midRelY),
				X_Offset:            0,
				Y_Offset:            0,
				RectAnchorType:      svg.RECT_TOP_LEFT,
				ScalePropotionnally: false,
				Presentation: svg.Presentation{
					Color:         "none",
					FillOpacity:   0.0,
					Stroke:        "#A5D6A7",
					StrokeWidth:   1.0,
					StrokeOpacity: 1.0,
				},
			}
			dataRect.RectAnchoredPaths = append(dataRect.RectAnchoredPaths, connectorPath)
		}

		if len(item.iconPaths) > 0 {
			dataRect.RectAnchoredPaths = append(dataRect.RectAnchoredPaths, item.iconPaths...)
		}

		syncRectPresentation(dataShape, dataRect)

		dataRect.OnSelect = onSelectRectShape(stager, data, dataShape)
		if diagramProcess.IsEditable() {
			dataRect.CanHaveLeftHandle = true
			dataRect.CanHaveRightHandle = true
			dataRect.CanHaveTopHandle = false
			dataRect.CanHaveBottomHandle = false

			dataRect.CanMoveHorizontaly = true
			dataRect.CanMoveVerticaly = true

			dataShape.SetReceiver(dataShape)
			dataRect.OnMove = func(x, y float64) {
				dataShape.SetX(x)
				dataShape.SetY(y)
				stager.stage.CommitWithSuspendedCallbacks()
			}
			dataRect.OnResize = func(x, y, width, height float64) {
				if width < 30.0 {
					width = 30.0
				}
				dataShape.SetWidth(width)
				stager.stage.Commit()
			}
		}

		// Move with the start rect and any enclosing/peer rects (e.g. process and swimlanes)
		startRect.Peers = append(startRect.Peers, dataRect)
		for _, r := range layer.Rects {
			if slices.Contains(r.Peers, startRect) {
				r.Peers = append(r.Peers, dataRect)
			}
		}

		layer.Rects = append(layer.Rects, dataRect)
	}
}

func (stager *Stager) drawNoteShapes(diagramProcess *DiagramProcess, layer *svg.Layer) map[*Note]*svg.Rect {
	diagramProcess.map_Note_Rect = make(map[*Note]*svg.Rect)
	for _, noteShape := range diagramProcess.Note_Shapes {
		if noteShape.GetIsHidden() {
			continue
		}

		rect := svgRect(
			stager,
			diagramProcess,
			noteShape,
			layer)

		diagramProcess.map_Note_Rect[noteShape.Note] = rect
		diagramProcess.map_SvgRect_NoteShape[rect] = noteShape

		FormatNoteRect(stager, diagramProcess, noteShape, rect)
	}
	return diagramProcess.map_Note_Rect
}

func (stager *Stager) drawNoteTaskShapes(diagramProcess *DiagramProcess, layer *svg.Layer, map_Note_Rect map[*Note]*svg.Rect) {
	for _, noteTaskShape := range diagramProcess.NoteTaskShapes {
		if noteTaskShape.GetIsHidden() {
			continue
		}

		startNote := noteTaskShape.Note
		endTask := noteTaskShape.Task

		if startNote == nil || endTask == nil {
			continue
		}

		startRect := map_Note_Rect[startNote]
		endRect := diagramProcess.map_Task_Rect[endTask]

		if startRect == nil || endRect == nil {
			continue
		}

		link := svgAssociationLink(
			stager,
			startRect, endRect,
			noteTaskShape,
			startNote,
			layer,
			true)

		link.Type = svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS
		link.StartAnchorType = svg.ANCHOR_CENTER
		link.EndAnchorType = svg.ANCHOR_CENTER
		link.HasEndArrow = false

		link.Presentation.StrokeDashArray = "5,5"
		link.Stroke = "#9E9E9E"
		link.StrokeWidth = 1.5
		link.StrokeOpacity = 1.0
		syncLinkPresentation(noteTaskShape, link)
	}
}

func drawNoteFlowRectLinkLink(
	shape LinkShapeInterface,
	startRect *svg.Rect,
	endLink *svg.Link,
	layer *svg.Layer,
) {
	rectLinkLink := new(svg.RectLinkLink)
	rectLinkLink.Name = startRect.Name + " to " + endLink.Name
	rectLinkLink.Start = startRect
	rectLinkLink.End = endLink
	rectLinkLink.TargetAnchorPosition = 0.5

	rectLinkLink.Stroke = "#9E9E9E"
	rectLinkLink.StrokeWidth = 1.5
	rectLinkLink.StrokeOpacity = 1.0
	rectLinkLink.StrokeDashArray = "5,5"

	if shape.GetIsPresentationOverridden() {
		if shape.GetStroke() != "" {
			rectLinkLink.Stroke = shape.GetStroke()
		}
		if shape.GetStrokeWidth() != 0 {
			rectLinkLink.StrokeWidth = shape.GetStrokeWidth()
		}
		if shape.GetStrokeOpacity() != 0 {
			rectLinkLink.StrokeOpacity = shape.GetStrokeOpacity()
		}
		if shape.GetStrokeDashArray() != "" {
			rectLinkLink.StrokeDashArray = shape.GetStrokeDashArray()
		}
	} else {
		shape.SetStroke(rectLinkLink.Stroke)
		shape.SetStrokeWidth(rectLinkLink.StrokeWidth)
		shape.SetStrokeOpacity(rectLinkLink.StrokeOpacity)
		shape.SetStrokeDashArray(rectLinkLink.StrokeDashArray)
	}

	layer.RectLinkLinks = append(layer.RectLinkLinks, rectLinkLink)
}

func (stager *Stager) drawNoteControlFlowShapes(
	diagramProcess *DiagramProcess,
	layer *svg.Layer,
	map_Note_Rect map[*Note]*svg.Rect,
	map_ControlFlow_Link map[*ControlFlow]*svg.Link,
) {
	for _, noteControlFlowShape := range diagramProcess.NoteControlFlowShapes {
		if noteControlFlowShape.GetIsHidden() {
			continue
		}

		startNote := noteControlFlowShape.Note
		endControlFlow := noteControlFlowShape.ControlFlow

		if startNote == nil || endControlFlow == nil {
			continue
		}

		startRect := map_Note_Rect[startNote]
		endLink := map_ControlFlow_Link[endControlFlow]

		if startRect == nil || endLink == nil {
			continue
		}

		drawNoteFlowRectLinkLink(noteControlFlowShape, startRect, endLink, layer)
	}
}

func (stager *Stager) drawNoteDataFlowShapes(
	diagramProcess *DiagramProcess,
	layer *svg.Layer,
	map_Note_Rect map[*Note]*svg.Rect,
	map_DataFlow_Link map[*DataFlow]*svg.Link,
) {
	for _, noteDataFlowShape := range diagramProcess.NoteDataFlowShapes {
		if noteDataFlowShape.GetIsHidden() {
			continue
		}

		startNote := noteDataFlowShape.Note
		endDataFlow := noteDataFlowShape.DataFlow

		if startNote == nil || endDataFlow == nil {
			continue
		}

		startRect := map_Note_Rect[startNote]
		endLink := map_DataFlow_Link[endDataFlow]

		if startRect == nil || endLink == nil {
			continue
		}

		drawNoteFlowRectLinkLink(noteDataFlowShape, startRect, endLink, layer)
	}
}

func (stager *Stager) drawParticipantAllocatedResources(
	participant *Participant,
	diagramProcess *DiagramProcess,
	rect *svg.Rect,
	rectAnchorType svg.RectAnchorType,
) (boxHeight float64, allocatedResourceRect *svg.RectAnchoredRect) {
	if participant == nil {
		return 0, nil
	}
	return stager.drawAllocatedProcessesAndResourcesForOwner(
		participant.Name,
		participant,
		nil,
		nil,
		participant.Resources,
		diagramProcess,
		rect,
		rectAnchorType,
	)
}

func (stager *Stager) drawExternalParticipantAllocatedProcessesAndResources(
	externalParticipant *ExternalParticipant,
	diagramProcess *DiagramProcess,
	rect *svg.Rect,
	rectAnchorType svg.RectAnchorType,
) (boxHeight float64, allocatedResourceRect *svg.RectAnchoredRect) {
	if externalParticipant == nil {
		return 0, nil
	}
	return stager.drawAllocatedProcessesAndResourcesForOwner(
		externalParticipant.Name,
		nil,
		externalParticipant,
		externalParticipant.Processes,
		externalParticipant.Resources,
		diagramProcess,
		rect,
		rectAnchorType,
	)
}

func (stager *Stager) drawAllocatedProcessesAndResourcesForOwner(
	ownerName string,
	participant *Participant,
	externalParticipant *ExternalParticipant,
	processes []*Process,
	resources []*Resource,
	diagramProcess *DiagramProcess,
	rect *svg.Rect,
	rectAnchorType svg.RectAnchorType) (boxHeight float64, allocatedResourceRect *svg.RectAnchoredRect) {
	root := stager.GetRootLibrary()
	const HeightBetween2AttributeShapes = 20.0
	const allocatedIconSize = 18.0
	const largeAllocatedIconSize = allocatedIconSize * SVGIconScale2x
	const largeAllocatedRowMinHeight = largeAllocatedIconSize + 4.0

	type visibleAllocatedResource struct {
		resource *Resource
		shape    *AllocatedResourceShape
	}
	var visibleResources []visibleAllocatedResource
	walkResourcesPreOrder(resources, func(r *Resource) {
		key := allocatedResourceShapeKey{
			participant:         participant,
			externalParticipant: externalParticipant,
			resource:            r,
		}
		if ars := diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape[key]; ars != nil {
			visibleResources = append(visibleResources, visibleAllocatedResource{
				resource: r,
				shape:    ars,
			})
		}
	})

	hasLargeAllocatedIcon := false
	for _, process := range processes {
		if process == nil {
			continue
		}
		key := allocatedProcessShapeKey{
			externalParticipant: externalParticipant,
			process:             process,
		}
		if diagramProcess.map_AllocatedProcessShapeKey_AllocatedProcessShape[key] != nil &&
			strings.TrimSpace(process.SVG) != "" && process.IsSVG48x48 {
			hasLargeAllocatedIcon = true
			break
		}
	}
	if !hasLargeAllocatedIcon {
		for _, vr := range visibleResources {
			if vr.resource != nil && strings.TrimSpace(vr.resource.SVG) != "" && vr.resource.IsSVG48x48 {
				hasLargeAllocatedIcon = true
				break
			}
		}
	}

	X_Offset := 35.0
	cursorY := 10.0
	bottomPadding := 5.0
	if hasLargeAllocatedIcon {
		X_Offset = 10.0 + largeAllocatedIconSize + 8.0
		cursorY = 6.0
		bottomPadding = 6.0
	}
	hasAnyItem := false

	itemAnchorType := svg.RECT_TOP_LEFT
	if rectAnchorType == svg.RECT_BOTTOM {
		itemAnchorType = svg.RECT_BOTTOM_LEFT
	}
	availableTextWidth := rect.Width - X_Offset - 8.0

	// draw allocated process shapes that are within the external participant
	for _, process := range processes {
		key := allocatedProcessShapeKey{
			externalParticipant: externalParticipant,
			process:             process,
		}
		allocatedProcessShape := diagramProcess.map_AllocatedProcessShapeKey_AllocatedProcessShape[key]
		if allocatedProcessShape == nil {
			continue
		}
		hasAnyItem = true

		content := process.Name
		if availableTextWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
			content = strutils.WrapStringPreservingNewlinesScaled(content, availableTextWidth, float64(root.NbPixPerCharacter), 15.0, 16.0)
		}

		lines := strings.Split(content, "\n")
		textHeight := float64(len(lines)) * HeightBetween2AttributeShapes
		iconSize := allocatedIconSize
		minRowHeight := HeightBetween2AttributeShapes
		if strings.TrimSpace(process.SVG) != "" && process.IsSVG48x48 {
			iconSize = largeAllocatedIconSize
			minRowHeight = largeAllocatedRowMinHeight
		}
		rowHeight := math.Max(textHeight, minRowHeight)
		rowCenterY := cursorY + rowHeight/2.0
		firstLineCenterY := rowCenterY - float64(len(lines)-1)*HeightBetween2AttributeShapes/2.0

		allocatedProcessText := &svg.RectAnchoredText{
			Name:          allocatedProcessShape.Name,
			Content:       content,
			StrokeWidth:   0,
			StrokeOpacity: 1.0,
			Color:         "#757575",
			FillOpacity:   1,
			FontStyle:     "italic",
			FontSize:      "15px",

			DominantBaseline: svg.DominantBaselineMiddle,
			X_Offset:         X_Offset,
			Y_Offset:         firstLineCenterY,
			RectAnchorType:   itemAnchorType,
			TextAnchorType:   svg.TEXT_ANCHOR_START,
			URLPath:          "../../../References/Processes/" + process.GetReferencePath() + "/index.html",
			URLTarget:        svg.LINK_TARGET_BLANK,
		}
		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, allocatedProcessText)

		if process.SVG != "" {
			iconPaths := buildSVGRectAnchoredPaths(
				process.GetName(),
				process.SVG,
				itemAnchorType,
				10.0,
				rowCenterY-iconSize/2.0,
				iconSize,
				"#757575",
			)
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
		}

		cursorY += rowHeight
	}

	// draw allocated resource shapes that are within the participant or external participant
	visibleIndexByResource := make(map[*Resource]int, len(visibleResources))
	for idx, vr := range visibleResources {
		visibleIndexByResource[vr.resource] = idx
	}

	type renderedResourceLayout struct {
		depth   int
		bottomY float64
	}
	const resourceHierarchyIndent = 16.0
	renderedLayouts := make([]renderedResourceLayout, len(visibleResources))

	for idx, vr := range visibleResources {
		resource := vr.resource
		allocatedResourceShape := vr.shape
		hasAnyItem = true

		depth := 0
		visibleParentIdx := -1
		visitedAnc := make(map[*Resource]bool)
		visitedAnc[resource] = true
		for anc := resource.parentResource; anc != nil && !visitedAnc[anc]; anc = anc.parentResource {
			visitedAnc[anc] = true
			if pIdx, ok := visibleIndexByResource[anc]; ok {
				depth++
				if visibleParentIdx == -1 {
					visibleParentIdx = pIdx
				}
			}
		}

		isLargeIcon := strings.TrimSpace(resource.SVG) != "" && resource.IsSVG48x48
		iconSize := allocatedIconSize
		minRowHeight := HeightBetween2AttributeShapes
		if isLargeIcon {
			iconSize = largeAllocatedIconSize
			minRowHeight = largeAllocatedRowMinHeight
		}

		itemIconX := 10.0 + float64(depth)*resourceHierarchyIndent
		itemTextX := X_Offset + float64(depth)*resourceHierarchyIndent
		itemAvailableTextWidth := rect.Width - itemTextX - 8.0

		content := resource.Name
		if diagramProcess.GetIsShowPrefix() && resource.GetComputedPrefix() != "" {
			content = resource.GetComputedPrefix() + " " + content
		}
		if diagramProcess.GetIsShowPivotCorrespondences() {
			if hook := formatAllocationHooks(resource.IF_to_allocations); hook != "" {
				content += " [" + hook + "]"
			}
		}
		if itemAvailableTextWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
			content = strutils.WrapStringPreservingNewlinesScaled(content, itemAvailableTextWidth, float64(root.NbPixPerCharacter), 15.0, 16.0)
		}

		lines := strings.Split(content, "\n")
		textHeight := float64(len(lines)) * HeightBetween2AttributeShapes
		rowHeight := math.Max(textHeight, minRowHeight)
		rowCenterY := cursorY + rowHeight/2.0
		firstLineCenterY := rowCenterY - float64(len(lines)-1)*HeightBetween2AttributeShapes/2.0
		lastLineCenterY := firstLineCenterY + float64(len(lines)-1)*HeightBetween2AttributeShapes

		allocatedResourceText := &svg.RectAnchoredText{
			Name:          allocatedResourceShape.Name,
			Content:       content,
			StrokeWidth:   0,
			StrokeOpacity: 1.0,
			Color:         "#757575",
			FillOpacity:   1,
			FontStyle:     "italic",
			FontSize:      "15px",

			DominantBaseline: svg.DominantBaselineMiddle,
			X_Offset:         itemTextX,
			Y_Offset:         firstLineCenterY,
			RectAnchorType:   itemAnchorType,
			TextAnchorType:   svg.TEXT_ANCHOR_START,
			URLPath:          "../../../References/Resources/" + resource.GetReferencePath() + "/index.html",
			URLTarget:        svg.LINK_TARGET_BLANK,
		}
		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, allocatedResourceText)

		var iconPaths []*svg.RectAnchoredPath
		if resource.SVG != "" {
			iconPaths = buildSVGRectAnchoredPaths(
				resource.GetName(),
				resource.SVG,
				itemAnchorType,
				itemIconX,
				rowCenterY-iconSize/2.0,
				iconSize,
				"#757575",
			)
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, iconPaths...)
		}

		bottomY := lastLineCenterY + 8.0
		if len(iconPaths) > 0 && isLargeIcon {
			if iconBottom := rowCenterY + iconSize/2.0 + 1.0; iconBottom > bottomY {
				bottomY = iconBottom
			}
		}
		renderedLayouts[idx] = renderedResourceLayout{
			depth:   depth,
			bottomY: bottomY,
		}

		if depth > 0 && visibleParentIdx >= 0 && visibleParentIdx < idx {
			parentLayout := renderedLayouts[visibleParentIdx]
			trunkX := 19.0 + float64(parentLayout.depth)*resourceHierarchyIndent
			targetX := itemTextX - 5.0
			if len(iconPaths) > 0 {
				targetX = itemIconX - 3.0
			}
			connectorPath := &svg.RectAnchoredPath{
				Name:                resource.GetName() + "_hierarchy_connector",
				Definition:          fmt.Sprintf("M %g %g V %g H %g", trunkX, parentLayout.bottomY, rowCenterY, targetX),
				X_Offset:            0,
				Y_Offset:            0,
				RectAnchorType:      itemAnchorType,
				ScalePropotionnally: false,
				Presentation: svg.Presentation{
					Color:         "none",
					FillOpacity:   0.0,
					Stroke:        "#BDBDBD",
					StrokeWidth:   1.0,
					StrokeOpacity: 1.0,
				},
			}
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, connectorPath)
		}

		cursorY += rowHeight
	}
	// draw a rect around the allocated resource and process shapes if there is at least one
	boxHeight = cursorY + bottomPadding
	if hasAnyItem {
		lineWidth := 1.0
		allocatedResourceRect = &svg.RectAnchoredRect{
			Name:           ownerName + "_allocated_resources_and_processes",
			Stroke:         "#CCCCCC",
			StrokeWidth:    lineWidth,
			StrokeOpacity:  1.0,
			X_Offset:       lineWidth,
			Y_Offset:       lineWidth,
			Height:         boxHeight - 2*lineWidth,
			Width:          rect.Width - 2*lineWidth,
			RectAnchorType: svg.RECT_TOP_LEFT,
		}

		if rectAnchorType == svg.RECT_BOTTOM {
			allocatedResourceRect.RectAnchorType = svg.RECT_BOTTOM_LEFT
		}
		rect.RectAnchoredRects = append(rect.RectAnchoredRects, allocatedResourceRect)
	}
	return
}

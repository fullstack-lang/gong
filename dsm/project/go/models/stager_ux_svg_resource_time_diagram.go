package models

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
)

type resourceTaskAllocationBar struct {
	rt        *ResourceTask
	task      *Task
	taskShape *TaskShape
	start     time.Time
	end       time.Time
	pct       float64
	bottomPct float64
	topPct    float64
}

type resourceOverloadWindow struct {
	start   time.Time
	end     time.Time
	loadPct float64
}

type resourceLaneLayout struct {
	resource        *Resource
	resourceShape   *ResourceShape
	yTop            float64
	laneHeight      float64
	yBottom         float64
	yCapacityTop    float64
	capacityHeight  float64
	peakLoadPct     float64
	bars            []*resourceTaskAllocationBar
	overloadWindows []resourceOverloadWindow
}

// computeResourceLaneLayouts computes the vertical stacking geometry, peak utilization,
// overload windows, and dynamic lane height for each visible Resource on a Resource Contribution Time Diagram.
func (diagram *Diagram) computeResourceLaneLayouts() ([]resourceLaneLayout, float64) {
	baseLaneHeight := diagram.LaneHeight
	if baseLaneHeight <= 0 {
		baseLaneHeight = 100.0
	}
	ratio := diagram.RatioBarToLaneHeight
	if ratio <= 0 {
		ratio = 0.8
	}
	capacityHeight := baseLaneHeight * ratio
	verticalMargin := (baseLaneHeight - capacityHeight) / 2.0
	if verticalMargin < 8.0 {
		verticalMargin = 8.0
	}

	currentY := diagram.YTopMargin
	var layouts []resourceLaneLayout

	for _, resourceShape := range diagram.Resource_Shapes {
		if resourceShape.IsHidden || resourceShape.Resource == nil {
			continue
		}
		resource := resourceShape.Resource

		var bars []*resourceTaskAllocationBar
		for _, rt := range resource.resourceTasks {
			if rt == nil || rt.Task == nil || rt.ContributionPercentage <= 0 {
				continue
			}
			task := rt.Task
			if task.IsMilestone || task.Start.IsZero() {
				continue
			}
			taskShape, ok := diagram.map_Task_TaskShape[task]
			if !ok || taskShape.IsHidden {
				continue
			}
			if rtShape, hasRT := diagram.map_ResourceTask_ResourceTaskShape[rt]; hasRT && rtShape.GetIsHidden() {
				continue
			}

			start := task.Start
			end := task.End
			if end.IsZero() {
				end = start
			}
			if task.IsAllDay && !task.IsMilestone {
				end = end.AddDate(0, 0, 1)
			}
			if diagram.UseManualStartAndEndDates {
				if start.Before(diagram.ManualStart) {
					start = diagram.ManualStart
				}
				if end.After(diagram.ManualEnd) {
					end = diagram.ManualEnd
				}
			}
			if !end.After(start) {
				continue
			}

			bars = append(bars, &resourceTaskAllocationBar{
				rt:        rt,
				task:      task,
				taskShape: taskShape,
				start:     start,
				end:       end,
				pct:       rt.ContributionPercentage,
			})
		}

		// Sort deterministically: earliest start first, then largest contribution % on the baseline,
		// then longest end date, then task name.
		slices.SortFunc(bars, func(a, b *resourceTaskAllocationBar) int {
			if a.start.Before(b.start) {
				return -1
			}
			if b.start.Before(a.start) {
				return 1
			}
			if a.pct > b.pct {
				return -1
			}
			if a.pct < b.pct {
				return 1
			}
			if a.end.After(b.end) {
				return -1
			}
			if b.end.After(a.end) {
				return 1
			}
			return strings.Compare(a.task.Name, b.task.Name)
		})

		maxBarTopPct := 0.0
		for i, bar := range bars {
			var overlapping []*resourceTaskAllocationBar
			for j := 0; j < i; j++ {
				prev := bars[j]
				if bar.start.Before(prev.end) && prev.start.Before(bar.end) {
					overlapping = append(overlapping, prev)
				}
			}
			slices.SortFunc(overlapping, func(a, b *resourceTaskAllocationBar) int {
				if a.bottomPct < b.bottomPct {
					return -1
				}
				if a.bottomPct > b.bottomPct {
					return 1
				}
				return 0
			})

			candidateBottom := 0.0
			for _, ov := range overlapping {
				if candidateBottom+bar.pct <= ov.bottomPct+1e-6 {
					break
				}
				if ov.topPct > candidateBottom {
					candidateBottom = ov.topPct
				}
			}
			bar.bottomPct = candidateBottom
			bar.topPct = candidateBottom + bar.pct
			if bar.topPct > maxBarTopPct {
				maxBarTopPct = bar.topPct
			}
		}

		// Compute time-sliced concurrent contribution load and overload (>100%) intervals
		var rawPts []time.Time
		for _, bar := range bars {
			rawPts = append(rawPts, bar.start, bar.end)
		}
		slices.SortFunc(rawPts, func(a, b time.Time) int {
			if a.Before(b) {
				return -1
			}
			if b.Before(a) {
				return 1
			}
			return 0
		})
		var pts []time.Time
		for _, pt := range rawPts {
			if len(pts) == 0 || !pt.Equal(pts[len(pts)-1]) {
				pts = append(pts, pt)
			}
		}

		peakLoadPct := 0.0
		var overloadWindows []resourceOverloadWindow
		for k := 0; k+1 < len(pts); k++ {
			segStart := pts[k]
			segEnd := pts[k+1]
			if !segEnd.After(segStart) {
				continue
			}
			if diagram.HideWeekendsPeriod && diagram.workDurationBetween(segStart, segEnd) <= 0 {
				continue
			}

			sumPct := 0.0
			for _, bar := range bars {
				if !bar.start.After(segStart) && !bar.end.Before(segEnd) {
					sumPct += bar.pct
				}
			}
			if sumPct > peakLoadPct {
				peakLoadPct = sumPct
			}
			if sumPct > 100.001 {
				merged := false
				if len(overloadWindows) > 0 {
					last := &overloadWindows[len(overloadWindows)-1]
					adjacent := last.end.Equal(segStart) ||
						(diagram.HideWeekendsPeriod && diagram.workDurationBetween(last.end, segStart) <= 0)
					if adjacent && math.Abs(last.loadPct-sumPct) < 1e-6 {
						last.end = segEnd
						merged = true
					}
				}
				if !merged {
					overloadWindows = append(overloadWindows, resourceOverloadWindow{
						start:   segStart,
						end:     segEnd,
						loadPct: sumPct,
					})
				}
			}
		}

		maxVisualPct := math.Max(100.0, math.Max(peakLoadPct, maxBarTopPct))
		laneHeight := baseLaneHeight
		if maxVisualPct > 100.001 {
			extraHeight := ((maxVisualPct - 100.0) / 100.0) * capacityHeight
			headroom := 0.0
			if diagram.DisplayOverload {
				headroom = 20.0
			}
			laneHeight = baseLaneHeight + extraHeight + headroom
		}

		yBottom := currentY + laneHeight - verticalMargin
		yCapacityTop := yBottom - capacityHeight

		layouts = append(layouts, resourceLaneLayout{
			resource:        resource,
			resourceShape:   resourceShape,
			yTop:            currentY,
			laneHeight:      laneHeight,
			yBottom:         yBottom,
			yCapacityTop:    yCapacityTop,
			capacityHeight:  capacityHeight,
			peakLoadPct:     peakLoadPct,
			bars:            bars,
			overloadWindows: overloadWindows,
		})
		currentY += laneHeight
	}

	return layouts, currentY - diagram.YTopMargin
}

func (stager *Stager) generateResourceContributionTimeDiagram(diagram *Diagram, svgObject *svg.SVG) {
	layer := svgObject.Layers[0]

	verticalLinesLayer := (&svg.Layer{Name: "Vertical Line Layers"})
	svgObject.Layers = append(svgObject.Layers, verticalLinesLayer)

	if diagram.HideWeekendsPeriod {
		if diagram.workDurationBetween(diagram.ComputedStart, diagram.ComputedEnd) <= 0 {
			return
		}
	} else if diagram.ComputedDuration <= 0 {
		return
	}

	layouts, totalLanesHeight := diagram.computeResourceLaneLayouts()
	yTimeLine := diagram.YTopMargin + totalLanesHeight

	// Primary Time Line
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
	timeLine.StrokeOpacity = 1.0
	layer.Lines = append(layer.Lines, timeLine)

	DateYOffset := diagram.DateYOffset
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
		secondaryTimeLine.StrokeOpacity = 1.0
		layer.Lines = append(layer.Lines, secondaryTimeLine)

		stager.drawSecondaryTimeLine(diagram, diagram.XLeftLanes, diagram.XRightMargin, ySecondaryTimeLine, DateYOffset, layer, verticalLinesLayer, diagram.YTopMargin, yTimeLine)
	}

	// Vertical separator for lane headers
	headerSeparator := new(svg.Line)
	headerSeparator.Name = "Header Separator"
	headerSeparator.X1 = diagram.XLeftLanes
	headerSeparator.X2 = diagram.XLeftLanes
	headerSeparator.Y1 = diagram.YTopMargin
	headerSeparator.Y2 = yTimeLine
	headerSeparator.Stroke = "darkgrey"
	headerSeparator.StrokeWidth = 1.0
	headerSeparator.StrokeOpacity = 1.0
	layer.Lines = append(layer.Lines, headerSeparator)

	root := stager.getRootLibrary()
	nbPixPerChar := 8.0
	if root != nil && root.NbPixPerCharacter > 0 {
		nbPixPerChar = root.NbPixPerCharacter
	}

	for laneIndex, layout := range layouts {
		resource := layout.resource
		resourceShape := layout.resourceShape

		laneSVG := new(svg.Rect)
		layer.Rects = append(layer.Rects, laneSVG)
		laneSVG.Name = resource.Name
		laneSVG.X = diagram.XLeftLanes
		laneSVG.Y = layout.yTop
		laneSVG.Width = diagram.XRightMargin - diagram.XLeftLanes
		laneSVG.Height = layout.laneHeight

		laneSVG.Color = "lightgrey"
		laneSVG.FillOpacity = 0.2
		if laneIndex%2 == 0 {
			laneSVG.Color = "white"
			laneSVG.FillOpacity = 0.8
		}
		laneSVG.Stroke = "#CFD8DC"
		laneSVG.StrokeWidth = 1.0
		laneSVG.StrokeOpacity = 0.9

		if resourceShape != nil {
			if resourceShape.GetIsPresentationOverridden() {
				if resourceShape.GetColor() != "" {
					laneSVG.Color = resourceShape.GetColor()
				}
				if resourceShape.GetFillOpacity() != 0 {
					laneSVG.FillOpacity = resourceShape.GetFillOpacity()
				}
				if resourceShape.GetStroke() != "" {
					laneSVG.Stroke = resourceShape.GetStroke()
				}
				if resourceShape.GetStrokeWidth() != 0 {
					laneSVG.StrokeWidth = resourceShape.GetStrokeWidth()
				}
				if resourceShape.GetStrokeOpacity() != 0 {
					laneSVG.StrokeOpacity = resourceShape.GetStrokeOpacity()
				}
				if resourceShape.GetStrokeDashArray() != "" && resourceShape.GetStrokeDashArray() != "none" {
					laneSVG.StrokeDashArray = resourceShape.GetStrokeDashArray()
				}
				laneSVG.RX = resourceShape.GetRX()
			}
		}

		onSelectResource := func() {
			clearStagerNavigationHighlight(stager)
			if stager.stage != nil {
				stager.stage.CommitWithSuspendedCallbacks()
			}
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(resource, "Resource")
			}
			if resourceShape != nil {
				fillUpShapeAppearanceForm(stager, resourceShape)
			} else {
				clearShapeAppearanceForm(stager)
			}
			if stager.treeStage != nil {
				stager.ux_tree()
			}
		}
		laneSVG.IsSelectable = true
		laneSVG.OnSelect = onSelectResource

		laneHeaderRect := new(svg.Rect)
		laneHeaderRect.Name = resource.Name + " Header"
		laneHeaderRect.X = 0
		laneHeaderRect.Y = layout.yTop
		laneHeaderRect.Width = diagram.XLeftLanes
		laneHeaderRect.Height = layout.laneHeight
		laneHeaderRect.Color = "white"
		laneHeaderRect.FillOpacity = 0.0001
		laneHeaderRect.Stroke = "none"
		laneHeaderRect.StrokeWidth = 0.0
		laneHeaderRect.StrokeOpacity = 0.0
		laneHeaderRect.IsSelectable = true
		laneHeaderRect.OnSelect = onSelectResource

		diagram.map_Resource_Rect[resource] = laneHeaderRect
		diagram.map_SvgRect_ResourceShape[laneHeaderRect] = resourceShape
		attachTimeDiagramResourceLaneNavigation(stager, diagram, resource, resourceShape, laneHeaderRect, laneSVG)
		layer.Rects = append(layer.Rects, laneHeaderRect)

		// Resource title + Peak utilization subtitle in the left header column
		resTitle := resource.Name
		if resource.IsImport && resource.ReferencedResource != nil {
			resTitle = "🔗 " + resource.ReferencedResource.Name
		}
		if diagram.GetIsShowPrefix() && resource.ComputedPrefix != "" {
			resTitle = resource.ComputedPrefix + " " + resTitle
		}
		margin := 2 * diagram.XLeftText
		if margin <= 0 {
			margin = 20.0
		}
		availableHeaderWidth := diagram.XLeftLanes - margin
		if availableHeaderWidth <= 0 && diagram.XLeftLanes > diagram.XLeftText {
			availableHeaderWidth = diagram.XLeftLanes - diagram.XLeftText
		}
		if availableHeaderWidth > 0 && nbPixPerChar > 0 {
			cutoff := int(availableHeaderWidth / nbPixPerChar)
			if cutoff > 0 {
				resTitle = strutils.WrapStringPreservingNewlines(resTitle, cutoff)
			}
		}

		laneText := new(svg.RectAnchoredText)
		laneText.Name = resource.Name
		laneText.Content = resTitle
		laneText.RectAnchorType = svg.RECT_LEFT_MIDDLE
		laneText.TextAnchorType = svg.TEXT_ANCHOR_START
		laneText.DominantBaseline = svg.DominantBaselineCentral
		laneText.X_Offset = diagram.XLeftText - diagram.XLeftLanes
		laneText.Y_Offset = -10
		laneText.Color = "black"
		laneText.FillOpacity = 1.0
		laneText.FontWeight = "bold"
		laneSVG.RectAnchoredTexts = append(laneSVG.RectAnchoredTexts, laneText)

		peakText := new(svg.RectAnchoredText)
		peakText.Name = resource.Name + " Peak Load"
		peakText.RectAnchorType = svg.RECT_LEFT_MIDDLE
		peakText.TextAnchorType = svg.TEXT_ANCHOR_START
		peakText.DominantBaseline = svg.DominantBaselineCentral
		peakText.X_Offset = diagram.XLeftText - diagram.XLeftLanes
		peakText.Y_Offset = 12
		peakText.FontSize = "12px"
		peakText.FillOpacity = 1.0
		if diagram.DisplayOverload && layout.peakLoadPct > 100.001 {
			peakText.Content = fmt.Sprintf("Peak: %g%% (Overload)", layout.peakLoadPct)
			peakText.Color = "#C62828"
			peakText.FontWeight = "bold"
		} else if layout.peakLoadPct > 0 {
			peakText.Content = fmt.Sprintf("Peak load: %g%%", layout.peakLoadPct)
			peakText.Color = "#455A64"
		} else {
			peakText.Content = "Unallocated (0%)"
			peakText.Color = "#90A4AE"
		}
		laneSVG.RectAnchoredTexts = append(laneSVG.RectAnchoredTexts, peakText)

		// Background shading for overloaded time windows (>100%)
		if diagram.DisplayOverload {
			for idx, ow := range layout.overloadWindows {
				ox1 := math.Max(diagram.XLeftLanes, diagram.dateToX(ow.start))
				ox2 := math.Min(diagram.XRightMargin, diagram.dateToX(ow.end))
				if ox2 <= ox1 {
					continue
				}
				overloadZone := new(svg.Rect)
				overloadZone.Name = fmt.Sprintf("%s Overload Window %d", resource.Name, idx+1)
				overloadZone.X = ox1
				overloadZone.Y = layout.yTop + 2.0
				overloadZone.Width = ox2 - ox1
				overloadZone.Height = layout.laneHeight - 4.0
				overloadZone.Color = "#FFEBEE"
				overloadZone.FillOpacity = 0.7
				overloadZone.Stroke = "#EF5350"
				overloadZone.StrokeWidth = 1.0
				overloadZone.StrokeOpacity = 0.75
				overloadZone.StrokeDashArray = "4 3"
				layer.Rects = append(layer.Rects, overloadZone)
			}
		}

		// 100% Capacity Reference Line across the lane
		capLine := new(svg.Line)
		capLine.Name = resource.Name + " 100% Capacity"
		capLine.X1 = diagram.XLeftLanes
		capLine.X2 = diagram.XRightMargin
		capLine.Y1 = layout.yCapacityTop
		capLine.Y2 = layout.yCapacityTop
		capLine.StrokeWidth = 1.0
		capLine.StrokeDashArray = "4 4"
		if diagram.DisplayOverload && layout.peakLoadPct > 100.001 {
			capLine.Stroke = "#D32F2F"
			capLine.StrokeOpacity = 0.85
		} else {
			capLine.Stroke = "#78909C"
			capLine.StrokeOpacity = 0.7
		}
		layer.Lines = append(layer.Lines, capLine)

		capLabel := new(svg.Text)
		capLabel.Name = resource.Name + " 100% Label"
		capLabel.Content = "100%"
		capLabel.X = diagram.XRightMargin + 6.0
		capLabel.Y = layout.yCapacityTop + 4.0
		capLabel.FontSize = "11px"
		if diagram.DisplayOverload && layout.peakLoadPct > 100.001 {
			capLabel.Color = "#C62828"
		} else {
			capLabel.Color = "#607D8B"
		}
		capLabel.FillOpacity = 1.0
		layer.Texts = append(layer.Texts, capLabel)

		// Vertically stacked Task Contribution Bars
		for barIdx, bar := range layout.bars {
			stager.displayResourceContributionBar(diagram, layout, bar, barIdx, nbPixPerChar, layer)
		}

		// Overload percentage callout above overloaded time windows
		if diagram.DisplayOverload {
			for idx, ow := range layout.overloadWindows {
				ox1 := math.Max(diagram.XLeftLanes, diagram.dateToX(ow.start))
				ox2 := math.Min(diagram.XRightMargin, diagram.dateToX(ow.end))
				if ox2 <= ox1 {
					continue
				}
				label := fmt.Sprintf("OVERLOAD %g%%", ow.loadPct)
				if ox2-ox1 < 110.0 {
					label = fmt.Sprintf("%g%%!", ow.loadPct)
				}
				badgeY := layout.yBottom - (ow.loadPct/100.0)*layout.capacityHeight - 5.0
				if badgeY < layout.yTop+13.0 {
					badgeY = layout.yTop + 13.0
				}
				badgeText := new(svg.Text)
				badgeText.Name = fmt.Sprintf("%s Overload Badge %d", resource.Name, idx+1)
				badgeText.Content = label
				badgeText.X = (ox1+ox2)/2.0 - float64(len(label))*3.5
				badgeText.Y = badgeY
				badgeText.Color = "#B71C1C"
				badgeText.FillOpacity = 1.0
				badgeText.FontSize = "11px"
				badgeText.FontWeight = "bold"
				layer.Texts = append(layer.Texts, badgeText)
			}
		}
	}
}

func (stager *Stager) displayResourceContributionBar(
	diagram *Diagram,
	layout resourceLaneLayout,
	bar *resourceTaskAllocationBar,
	barIdx int,
	nbPixPerChar float64,
	layer *svg.Layer,
) *svg.Rect {
	task := bar.task
	taskShape := bar.taskShape
	rt := bar.rt

	rect4Bar := new(svg.Rect)
	if diagram.map_Task_Rect[task] == nil {
		diagram.map_Task_Rect[task] = rect4Bar
	}
	diagram.map_SvgRect_TaskShape[rect4Bar] = taskShape

	layer.Rects = append(layer.Rects, rect4Bar)
	rect4Bar.Name = fmt.Sprintf("%s - %s (%g%%)", layout.resource.Name, task.Name, bar.pct)
	rect4Bar.IsSelectable = true

	rect4Bar.X = diagram.dateToX(bar.start)
	endX := diagram.dateToX(bar.end)
	rect4Bar.Width = endX - rect4Bar.X
	if rect4Bar.Width < 0 {
		rect4Bar.Width = 0
	}

	rawTopY := layout.yBottom - (bar.topPct/100.0)*layout.capacityHeight
	rawHeight := (bar.pct / 100.0) * layout.capacityHeight
	if bar.bottomPct > 0.001 && rawHeight > 6.0 {
		rawHeight -= 1.5
	}
	rect4Bar.Y = rawTopY
	rect4Bar.Height = rawHeight
	rect4Bar.RX = 4.0

	// Distinct default colors for baseline vs stacked vs overload bars
	if diagram.DisplayOverload && bar.topPct > 100.001 {
		rect4Bar.Color = "#EF5350"
		rect4Bar.FillOpacity = 0.78
		rect4Bar.Stroke = "#B71C1C"
		rect4Bar.StrokeWidth = 1.4
		rect4Bar.StrokeOpacity = 1.0
	} else if bar.bottomPct > 0.001 {
		if barIdx%2 == 1 {
			rect4Bar.Color = "#26A69A"
			rect4Bar.Stroke = "#00695C"
		} else {
			rect4Bar.Color = "#5C6BC0"
			rect4Bar.Stroke = "#283593"
		}
		rect4Bar.FillOpacity = 0.70
		rect4Bar.StrokeWidth = 1.2
		rect4Bar.StrokeOpacity = 1.0
	} else {
		rect4Bar.Color = "steelblue"
		rect4Bar.FillOpacity = 0.68
		rect4Bar.Stroke = "darkblue"
		rect4Bar.StrokeWidth = 1.2
		rect4Bar.StrokeOpacity = 1.0
	}

	if taskShape != nil && taskShape.GetIsPresentationOverridden() {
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
	}

	// Clicking a contribution bar selects the ResourceTask allocation in the Probe Form
	// so the user can directly inspect or change ContributionPercentage / RACI.
	rect4Bar.OnSelect = func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(rt, "ResourceTask")
		}
		if taskShape != nil {
			fillUpShapeAppearanceForm(stager, taskShape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		stager.ux_tree()
	}

	attachRectNavigationAndContextMenu(stager, diagram, task, taskShape, rect4Bar)
	// Also highlight if the ResourceTask itself is the active navigation target
	stagerStateMutex.Lock()
	if st := map_Stager_navState[stager]; st != nil && st.highlightedAssociation == nil && st.highlightedElement == rt {
		rect4Bar.IsHighlighted = true
		if st.focusSVGPending {
			rect4Bar.IsFocused = true
			st.focusSVGPending = false
		}
	}
	stagerStateMutex.Unlock()

	rect4Bar.MenuItems = append([]*svg.MenuItem{
		{
			Name: fmt.Sprintf("Edit Task %q", task.Name),
			Icon: string(buttons.BUTTON_task),
			OnClick: func() {
				clearStagerNavigationHighlight(stager)
				stager.stage.CommitWithSuspendedCallbacks()
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(task, "Task")
				}
				if taskShape != nil {
					fillUpShapeAppearanceForm(stager, taskShape)
				}
				stager.ux_tree()
			},
		},
	}, rect4Bar.MenuItems...)

	// Allow horizontal drag & resize to reschedule the underlying Task directly from the contribution bar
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

	// Format bar text: "<Task Name> (<RACI - Pct%>)" with height-aware line clamping
	taskName := task.Name
	if task.IsImport && task.ReferencedTask != nil {
		taskName = "🔗 " + task.ReferencedTask.Name
	}
	if diagram.GetIsShowPrefix() && task.GetComputedPrefix() != "" {
		taskName = task.GetComputedPrefix() + " " + taskName
	}

	badge := rt.FormatLabel()
	if badge == "" {
		badge = fmt.Sprintf("%g%%", bar.pct)
	}
	suffix := " (" + badge + ")"
	content := taskName + suffix

	leftPad := diagram.XLeftText
	if leftPad <= 0 {
		leftPad = 10.0
	}
	availWidth := rect4Bar.Width - 2*leftPad
	if availWidth <= 0 {
		availWidth = rect4Bar.Width - 8.0
	}

	maxLines := int(rect4Bar.Height / 15.0)
	if maxLines < 1 {
		maxLines = 1
	}

	if availWidth > 0 && nbPixPerChar > 0 {
		cutoff := int(availWidth / nbPixPerChar)
		if cutoff < 6 {
			content = badge
		} else {
			wrapped := strutils.WrapStringPreservingNewlines(content, cutoff)
			lines := strings.Split(wrapped, "\n")
			if len(lines) > maxLines {
				maxChars := maxLines*cutoff - len(suffix) - 2
				if maxChars <= 3 {
					content = badge
				} else {
					runes := []rune(taskName)
					if len(runes) > maxChars {
						taskName = string(runes[:maxChars]) + "…"
					}
					content = strutils.WrapStringPreservingNewlines(taskName+suffix, cutoff)
					clampedLines := strings.Split(content, "\n")
					if len(clampedLines) > maxLines {
						content = strings.Join(clampedLines[:maxLines], "\n")
					}
				}
			} else {
				content = wrapped
			}
		}
	}

	barText := new(svg.RectAnchoredText)
	barText.Name = rect4Bar.Name
	barText.Content = content
	barText.RectAnchorType = svg.RECT_LEFT_MIDDLE
	barText.TextAnchorType = svg.TEXT_ANCHOR_START
	barText.DominantBaseline = svg.DominantBaselineCentral
	barText.X_Offset = leftPad
	barText.Y_Offset = 0
	barText.Color = "black"
	if (diagram.DisplayOverload && bar.topPct > 100.001) || bar.bottomPct > 0.001 {
		barText.Color = "#111111"
	}
	barText.FillOpacity = 1.0
	barText.FontSize = "12px"
	if rect4Bar.Height < 28.0 {
		barText.FontSize = "11px"
	}

	if taskShape != nil && taskShape.GetIsPresentationOverridden() {
		if taskShape.GetFontSize() != "" {
			barText.FontSize = taskShape.GetFontSize()
		}
		if taskShape.GetFontWeight() != "" {
			barText.FontWeight = taskShape.GetFontWeight()
		}
		if taskShape.GetFontColor() != "" {
			barText.Color = taskShape.GetFontColor()
		}
	}

	rect4Bar.RectAnchoredTexts = append(rect4Bar.RectAnchoredTexts, barText)
	return rect4Bar
}

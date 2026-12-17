package models

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	if stager.svgStage == nil {
		return
	}
	stager.svgStage.Reset()
	stager.map_SvgRect_Target = make(map[*svg.Rect]any)

	activeDiag := stager.getCurrentDiagram()
	stager.currentDiagram = activeDiag

	svgObj := &svg.SVG{
		Name:       "ArchiMate Diagram",
		IsEditable: activeDiag != nil && activeDiag.IsEditable(),
		OnUpdate:   stager.onUpdateSVG,
	}
	stager.svgObject = svgObj

	if activeDiag == nil {
		stager.svgStage.StageBranch(svgObj)
		stager.svgStage.Commit()
		return
	}

	svgObj.Name = activeDiag.Name

	canvasW := activeDiag.Width
	if canvasW <= 0 {
		canvasW = 1400
	}
	canvasH := activeDiag.Height
	if canvasH <= 0 {
		canvasH = 900
	}
	svgObj.OverrideWidth = true
	svgObj.OverriddenWidth = canvasW
	svgObj.OverrideHeight = true
	svgObj.OverriddenHeight = canvasH

	bgLayer := &svg.Layer{Name: "Background"}
	groupsLayer := &svg.Layer{Name: "GroupsAndContainers"}
	nodesLayer := &svg.Layer{Name: "ElementsAndNotes"}
	linksLayer := &svg.Layer{Name: "Relationships"}
	svgObj.Layers = append(svgObj.Layers, bgLayer, groupsLayer, nodesLayer, linksLayer)

	stager.drawDiagramHeaderBanner(activeDiag, bgLayer, canvasW)

	// Index parent -> children relationships across ElementShape, DiagramGroupShape, and DiagramNoteShape
	hasNestedChildren := make(map[any]bool)
	for _, es := range activeDiag.Element_Shapes {
		if es == nil || es.GetIsHidden() {
			continue
		}
		if es.ParentElementShape != nil {
			hasNestedChildren[es.ParentElementShape] = true
		}
		if es.ParentGroupShape != nil {
			hasNestedChildren[es.ParentGroupShape] = true
		}
	}
	for _, gs := range activeDiag.Group_Shapes {
		if gs == nil || gs.GetIsHidden() {
			continue
		}
		if gs.ParentGroupShape != nil {
			hasNestedChildren[gs.ParentGroupShape] = true
		}
		if gs.ParentElementShape != nil {
			hasNestedChildren[gs.ParentElementShape] = true
		}
	}
	for _, ns := range activeDiag.Note_Shapes {
		if ns == nil || ns.GetIsHidden() {
			continue
		}
		if ns.ParentGroupShape != nil {
			hasNestedChildren[ns.ParentGroupShape] = true
		}
		if ns.ParentElementShape != nil {
			hasNestedChildren[ns.ParentElementShape] = true
		}
	}

	shapeDepth := func(item any) int {
		depth := 0
		cur := item
		for step := 0; step < 16 && cur != nil; step++ {
			switch x := cur.(type) {
			case *ElementShape:
				if x.ParentElementShape != nil {
					cur = x.ParentElementShape
					depth++
				} else if x.ParentGroupShape != nil {
					cur = x.ParentGroupShape
					depth++
				} else {
					cur = nil
				}
			case *DiagramGroupShape:
				if x.ParentGroupShape != nil {
					cur = x.ParentGroupShape
					depth++
				} else if x.ParentElementShape != nil {
					cur = x.ParentElementShape
					depth++
				} else {
					cur = nil
				}
			case *DiagramNoteShape:
				if x.ParentGroupShape != nil {
					cur = x.ParentGroupShape
					depth++
				} else if x.ParentElementShape != nil {
					cur = x.ParentElementShape
					depth++
				} else {
					cur = nil
				}
			default:
				cur = nil
			}
		}
		return depth
	}

	shapeToRect := make(map[any]*svg.Rect)

	// 1. Render Group_Shapes sorted by nesting depth so outer containers paint before inner groups
	sortedGroups := slices.Clone(activeDiag.Group_Shapes)
	slices.SortStableFunc(sortedGroups, func(a, b *DiagramGroupShape) int {
		return cmp.Compare(shapeDepth(a), shapeDepth(b))
	})
	for _, gs := range sortedGroups {
		if gs == nil || gs.GetIsHidden() {
			continue
		}
		rect := stager.buildGroupSvgRect(activeDiag, gs, groupsLayer)
		shapeToRect[gs] = rect
		stager.map_SvgRect_Target[rect] = gs
	}

	// 2. Render Element_Shapes sorted by nesting depth so container elements paint before nested elements
	sortedElements := slices.Clone(activeDiag.Element_Shapes)
	slices.SortStableFunc(sortedElements, func(a, b *ElementShape) int {
		da, db := shapeDepth(a), shapeDepth(b)
		if da != db {
			return cmp.Compare(da, db)
		}
		// Containers before leaf nodes at the same depth
		ca, cb := hasNestedChildren[a], hasNestedChildren[b]
		if ca && !cb {
			return -1
		}
		if !ca && cb {
			return 1
		}
		return 0
	})
	for _, es := range sortedElements {
		if es == nil || es.Element == nil || es.GetIsHidden() {
			continue
		}
		targetLayer := nodesLayer
		if hasNestedChildren[es] {
			targetLayer = groupsLayer
		}
		rect := stager.buildElementSvgRect(activeDiag, es, hasNestedChildren[es], targetLayer)
		shapeToRect[es] = rect
		stager.map_SvgRect_Target[rect] = es
	}

	// 3. Render Note_Shapes (Notes, DiagramReferences, Sketch Stickies/Actors, Canvas Stickies/Images)
	sortedNotes := slices.Clone(activeDiag.Note_Shapes)
	slices.SortStableFunc(sortedNotes, func(a, b *DiagramNoteShape) int {
		return cmp.Compare(shapeDepth(a), shapeDepth(b))
	})
	for _, ns := range sortedNotes {
		if ns == nil || ns.GetIsHidden() {
			continue
		}
		rect := stager.buildNoteSvgRect(activeDiag, ns, nodesLayer)
		shapeToRect[ns] = rect
		stager.map_SvgRect_Target[rect] = ns
	}

	// 4. Wire Peers on container rects so dragging a container moves all nested descendants in real time
	isDescendantOf := func(cand any, ancestor any) bool {
		cur := cand
		for step := 0; step < 16 && cur != nil; step++ {
			var parent any
			switch x := cur.(type) {
			case *ElementShape:
				if x.ParentElementShape != nil {
					parent = x.ParentElementShape
				} else if x.ParentGroupShape != nil {
					parent = x.ParentGroupShape
				}
			case *DiagramGroupShape:
				if x.ParentGroupShape != nil {
					parent = x.ParentGroupShape
				} else if x.ParentElementShape != nil {
					parent = x.ParentElementShape
				}
			case *DiagramNoteShape:
				if x.ParentGroupShape != nil {
					parent = x.ParentGroupShape
				} else if x.ParentElementShape != nil {
					parent = x.ParentElementShape
				}
			}
			if parent == ancestor && parent != nil {
				return true
			}
			cur = parent
		}
		return false
	}

	allPlaced := make([]any, 0, len(shapeToRect))
	for item := range shapeToRect {
		allPlaced = append(allPlaced, item)
	}
	for _, container := range allPlaced {
		cRect := shapeToRect[container]
		if cRect == nil || !hasNestedChildren[container] {
			continue
		}
		for _, cand := range allPlaced {
			if cand == container {
				continue
			}
			if isDescendantOf(cand, container) {
				if dRect := shapeToRect[cand]; dRect != nil && !slices.Contains(cRect.Peers, dRect) {
					cRect.Peers = append(cRect.Peers, dRect)
				}
			}
		}
	}

	// 5. Render Connection_Shapes
	for _, cs := range activeDiag.Connection_Shapes {
		if cs == nil || cs.GetIsHidden() {
			continue
		}
		srcShape := cs.SourceRectShape()
		dstShape := cs.TargetRectShape()
		if srcShape == nil || dstShape == nil {
			continue
		}
		startRect := shapeToRect[srcShape]
		endRect := shapeToRect[dstShape]
		if startRect == nil || endRect == nil {
			continue
		}
		stager.buildConnectionSvgLink(activeDiag, cs, startRect, endRect, linksLayer)
	}

	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}

func (stager *Stager) drawDiagramHeaderBanner(diag *Diagram, layer *svg.Layer, canvasW float64) {
	badge := "ArchiMate 3.2 View — " + ViewpointLabel(diag.Viewpoint)
	if diag.DiagramKind == DiagramKindSketch {
		badge = "Archi Sketch View"
	} else if diag.DiagramKind == DiagramKindCanvas {
		badge = "Archi Canvas View"
	}

	banner := &svg.Rect{
		Name:   "diagram-header-banner",
		X:      12,
		Y:      10,
		Width:  math.Max(340, math.Min(canvasW-24, 620)),
		Height: 28,
		RX:     6,
		Presentation: svg.Presentation{
			Color:         "#F8FAFC",
			FillOpacity:   0.95,
			Stroke:        "#CBD5E1",
			StrokeWidth:   1.0,
			StrokeOpacity: 1.0,
		},
	}
	banner.RectAnchoredTexts = append(banner.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           "diagram-header-title",
		Content:        fmt.Sprintf("%s  [%s]", diag.Name, badge),
		X_Offset:       12,
		Y_Offset:       18,
		RectAnchorType: svg.RECT_TOP_LEFT,
		TextAnchorType: svg.TEXT_ANCHOR_START,
		FontWeight:     "600",
		FontSize:       "12px",
		Presentation: svg.Presentation{
			Color:         "#334155",
			FillOpacity:   1.0,
			Stroke:        "none",
			StrokeOpacity: 0.0,
		},
	})
	layer.Rects = append(layer.Rects, banner)
}

func (stager *Stager) moveContainerAndDescendants(diag *Diagram, container any, newX, newY float64) {
	var r RectShapeInterface
	switch x := container.(type) {
	case *ElementShape:
		r = x
	case *DiagramGroupShape:
		r = x
	case *DiagramNoteShape:
		r = x
	}
	if r == nil {
		return
	}
	dx := newX - r.GetX()
	dy := newY - r.GetY()
	r.SetX(newX)
	r.SetY(newY)

	if diag == nil || (dx == 0 && dy == 0) {
		return
	}

	movedSet := map[any]bool{container: true}
	for pass := 0; pass < 12; pass++ {
		added := false
		for _, es := range diag.Element_Shapes {
			if es == nil || movedSet[es] {
				continue
			}
			if (es.ParentElementShape != nil && movedSet[es.ParentElementShape]) ||
				(es.ParentGroupShape != nil && movedSet[es.ParentGroupShape]) {
				es.SetX(es.GetX() + dx)
				es.SetY(es.GetY() + dy)
				movedSet[es] = true
				added = true
			}
		}
		for _, gs := range diag.Group_Shapes {
			if gs == nil || movedSet[gs] {
				continue
			}
			if (gs.ParentGroupShape != nil && movedSet[gs.ParentGroupShape]) ||
				(gs.ParentElementShape != nil && movedSet[gs.ParentElementShape]) {
				gs.SetX(gs.GetX() + dx)
				gs.SetY(gs.GetY() + dy)
				movedSet[gs] = true
				added = true
			}
		}
		for _, ns := range diag.Note_Shapes {
			if ns == nil || movedSet[ns] {
				continue
			}
			if (ns.ParentGroupShape != nil && movedSet[ns.ParentGroupShape]) ||
				(ns.ParentElementShape != nil && movedSet[ns.ParentElementShape]) {
				ns.SetX(ns.GetX() + dx)
				ns.SetY(ns.GetY() + dy)
				movedSet[ns] = true
				added = true
			}
		}
		if !added {
			break
		}
	}

	// Shift absolute bendpoints for connections whose endpoints both moved with the container,
	// and resync relative coordinates for connections touching any moved shape.
	for _, cs := range diag.Connection_Shapes {
		if cs == nil {
			continue
		}
		src := cs.SourceRectShape()
		dst := cs.TargetRectShape()
		if src == nil || dst == nil {
			continue
		}
		srcMoved := movedSet[src]
		dstMoved := movedSet[dst]
		for _, cp := range cs.ControlPointShapes {
			if cp == nil {
				continue
			}
			if srcMoved && dstMoved && cp.HasAbsCoords {
				cp.AbsX += dx
				cp.AbsY += dy
			}
			if srcMoved || dstMoved {
				cp.SyncRelativeFromAbs(src, dst)
			}
		}
	}
}

func (stager *Stager) buildElementSvgRect(diag *Diagram, sh *ElementShape, isContainer bool, layer *svg.Layer) *svg.Rect {
	el := sh.Element
	fill, stroke, rx := DefaultStyleForElement(el.ElementType, el.JunctionType)

	dash := ""
	if el.ElementType == ElementGrouping || el.ElementType == ElementGap {
		dash = "5,3"
	}

	rect := &svg.Rect{
		Name:         sh.Name,
		X:            sh.GetX(),
		Y:            sh.GetY(),
		Width:        sh.GetWidth(),
		Height:       sh.GetHeight(),
		RX:           rx,
		IsSelectable: true,
		HasToolTip:   true,
		ToolTipText:  fmt.Sprintf("%s (%s)", el.Name, HumanElementTypeLabel(el.ElementType)),
		Presentation: svg.Presentation{
			Color:           fill,
			FillOpacity:     0.95,
			Stroke:          stroke,
			StrokeWidth:     1.4,
			StrokeOpacity:   1.0,
			StrokeDashArray: dash,
		},
	}
	syncRectPresentation(sh, rect)

	iconStroke := "#333333"
	if sh.GetIsPresentationOverridden() && sh.GetStroke() != "" {
		iconStroke = sh.GetStroke()
	}
	rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, buildArchimateCornerIcon(sh.Name, el.ElementType, iconStroke, rect.Color)...)

	if el.ElementType != ElementJunction || strings.TrimSpace(el.Name) != "" {
		fontColor := "#1E293B"
		if el.ElementType == ElementJunction && el.JunctionType != JunctionOr {
			fontColor = "#FFFFFF"
		}
		if sh.GetIsPresentationOverridden() && sh.GetFontColor() != "" {
			fontColor = sh.GetFontColor()
		}
		fontSize := "12px"
		if sh.GetIsPresentationOverridden() && sh.GetFontSize() != "" {
			fontSize = sh.GetFontSize()
		}
		fontWeight := "500"
		if isContainer {
			fontWeight = "600"
		}
		if sh.GetIsPresentationOverridden() && sh.GetFontWeight() != "" {
			fontWeight = sh.GetFontWeight()
		}

		label := el.Name
		if el.Specialization != "" {
			label = "«" + el.Specialization + "» " + label
		}
		if diag.GetIsShowPrefix() && el.GetComputedPrefix() != "" {
			label = el.GetComputedPrefix() + " " + label
		}

		usableChars := int(math.Max(12, (sh.GetWidth()-28)/7.2))
		wrapped := strutils.WrapStringPreservingNewlines(label, usableChars)
		lineCount := strings.Count(wrapped, "\n") + 1

		if isContainer || el.ElementType == ElementGrouping {
			rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
				Name:           sh.Name + "_txt",
				Content:        wrapped,
				X_Offset:       10,
				Y_Offset:       18,
				RectAnchorType: svg.RECT_TOP_LEFT,
				TextAnchorType: svg.TEXT_ANCHOR_START,
				FontWeight:     fontWeight,
				FontSize:       fontSize,
				Presentation: svg.Presentation{
					Color:         fontColor,
					FillOpacity:   1.0,
					Stroke:        "none",
					StrokeOpacity: 0.0,
				},
			})
		} else {
			yOff := 4.0 - float64(lineCount-1)*7.0
			rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
				Name:           sh.Name + "_txt",
				Content:        wrapped,
				X_Offset:       0,
				Y_Offset:       yOff,
				RectAnchorType: svg.RECT_CENTER,
				TextAnchorType: svg.TEXT_ANCHOR_CENTER,
				FontWeight:     fontWeight,
				FontSize:       fontSize,
				Presentation: svg.Presentation{
					Color:         fontColor,
					FillOpacity:   1.0,
					Stroke:        "none",
					StrokeOpacity: 0.0,
				},
			})
		}
	}

	rect.OnSelect = func() {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(el, "ArchimateElement")
		}
		fillUpShapeAppearanceForm(stager, sh)
	}
	if diag.IsEditable() {
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanHaveBottomHandle = true
		rect.OnMove = func(x, y float64) {
			stager.moveContainerAndDescendants(diag, sh, x, y)
			stager.stage.Commit()
		}
		rect.OnResize = func(x, y, w, h float64) {
			sh.SetX(x)
			sh.SetY(y)
			sh.SetWidth(w)
			sh.SetHeight(h)
			stager.stage.Commit()
		}
	}

	layer.Rects = append(layer.Rects, rect)
	return rect
}

func (stager *Stager) buildGroupSvgRect(diag *Diagram, gs *DiagramGroupShape, layer *svg.Layer) *svg.Rect {
	fill := "#F3F4F6"
	stroke := "#6B7280"
	if diag.DiagramKind == DiagramKindCanvas {
		fill = "#FFFFFF"
		stroke = "#475569"
	}

	rect := &svg.Rect{
		Name:         gs.Name,
		X:            gs.GetX(),
		Y:            gs.GetY(),
		Width:        gs.GetWidth(),
		Height:       gs.GetHeight(),
		RX:           3,
		IsSelectable: true,
		Presentation: svg.Presentation{
			Color:         fill,
			FillOpacity:   0.65,
			Stroke:        stroke,
			StrokeWidth:   1.3,
			StrokeOpacity: 1.0,
		},
	}
	syncRectPresentation(gs, rect)

	// Classic Archi Group top header band line
	if diag.DiagramKind != DiagramKindCanvas && gs.GetHeight() > 30 {
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, &svg.RectAnchoredPath{
			Name:           gs.Name + "_hdr_line",
			Definition:     fmt.Sprintf("M 0 24 L %.1f 24", gs.GetWidth()),
			X_Offset:       0,
			Y_Offset:       0,
			RectAnchorType: svg.RECT_TOP_LEFT,
			Presentation: svg.Presentation{
				Color:         "none",
				FillOpacity:   0.0,
				Stroke:        rect.Stroke,
				StrokeWidth:   1.0,
				StrokeOpacity: 0.7,
			},
		})
	}

	title := gs.Label
	if strings.TrimSpace(title) == "" && strings.TrimSpace(gs.Documentation) != "" {
		title = gs.Documentation
	}
	if strings.TrimSpace(title) != "" {
		fontColor := "#1F2937"
		if gs.GetIsPresentationOverridden() && gs.GetFontColor() != "" {
			fontColor = gs.GetFontColor()
		}
		usableChars := int(math.Max(16, (gs.GetWidth()-20)/7.2))
		wrapped := strutils.WrapStringPreservingNewlines(title, usableChars)
		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
			Name:           gs.Name + "_txt",
			Content:        wrapped,
			X_Offset:       10,
			Y_Offset:       17,
			RectAnchorType: svg.RECT_TOP_LEFT,
			TextAnchorType: svg.TEXT_ANCHOR_START,
			FontWeight:     "600",
			FontSize:       "12px",
			Presentation: svg.Presentation{
				Color:         fontColor,
				FillOpacity:   1.0,
				Stroke:        "none",
				StrokeOpacity: 0.0,
			},
		})
	}

	rect.OnSelect = func() {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(gs, "DiagramGroupShape")
		}
		fillUpShapeAppearanceForm(stager, gs)
	}
	if diag.IsEditable() && !gs.IsLocked {
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanHaveBottomHandle = true
		rect.OnMove = func(x, y float64) {
			stager.moveContainerAndDescendants(diag, gs, x, y)
			stager.stage.Commit()
		}
		rect.OnResize = func(x, y, w, h float64) {
			gs.SetX(x)
			gs.SetY(y)
			gs.SetWidth(w)
			gs.SetHeight(h)
			stager.stage.Commit()
		}
	}

	layer.Rects = append(layer.Rects, rect)
	return rect
}

func (stager *Stager) buildNoteSvgRect(diag *Diagram, ns *DiagramNoteShape, layer *svg.Layer) *svg.Rect {
	fill := "#FFFBEB"
	stroke := "#D97706"
	rx := 2.0

	switch ns.VisualKind {
	case VisualKindDiagramRef:
		fill = "#EFF6FF"
		stroke = "#2563EB"
		rx = 4
	case VisualKindSketchSticky, VisualKindCanvasSticky:
		fill = "#FEF08A"
		stroke = "#CA8A04"
		rx = 3
	case VisualKindSketchActor:
		fill = "#FFF7ED"
		stroke = "#EA580C"
		rx = 6
	case VisualKindCanvasImage:
		fill = "#F8FAFC"
		stroke = "#94A3B8"
		rx = 4
	}

	rect := &svg.Rect{
		Name:         ns.Name,
		X:            ns.GetX(),
		Y:            ns.GetY(),
		Width:        ns.GetWidth(),
		Height:       ns.GetHeight(),
		RX:           rx,
		IsSelectable: true,
		Presentation: svg.Presentation{
			Color:         fill,
			FillOpacity:   0.96,
			Stroke:        stroke,
			StrokeWidth:   1.2,
			StrokeOpacity: 1.0,
		},
	}
	syncRectPresentation(ns, rect)

	// Corner glyph for Note (dog-ear), DiagramRef (view icon), or SketchActor (stick figure)
	switch ns.VisualKind {
	case VisualKindNote:
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, &svg.RectAnchoredPath{
			Name:           ns.Name + "_dogear",
			Definition:     "M 0 0 L 10 10 L 0 10 Z",
			X_Offset:       -12,
			Y_Offset:       2,
			RectAnchorType: svg.RECT_TOP_RIGHT,
			Presentation: svg.Presentation{
				Color:         "none",
				FillOpacity:   0.0,
				Stroke:        rect.Stroke,
				StrokeWidth:   1.1,
				StrokeOpacity: 1.0,
			},
		})
	case VisualKindDiagramRef:
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, &svg.RectAnchoredPath{
			Name:           ns.Name + "_viewref",
			Definition:     "M 1 2 L 9 2 L 9 8 L 1 8 Z M 5 6 L 13 6 L 13 12 L 5 12 Z",
			X_Offset:       -18,
			Y_Offset:       4,
			RectAnchorType: svg.RECT_TOP_RIGHT,
			Presentation: svg.Presentation{
				Color:         "none",
				FillOpacity:   0.0,
				Stroke:        rect.Stroke,
				StrokeWidth:   1.2,
				StrokeOpacity: 1.0,
			},
		})
	case VisualKindSketchActor:
		rect.RectAnchoredPaths = append(rect.RectAnchoredPaths,
			buildArchimateCornerIcon(ns.Name, ElementBusinessActor, rect.Stroke, rect.Color)...,
		)
	}

	displayText := ns.Content
	if ns.VisualKind == VisualKindDiagramRef && ns.ReferencedDiagram != nil && strings.TrimSpace(displayText) == "" {
		displayText = "↗ " + ns.ReferencedDiagram.Name
	}
	if strings.TrimSpace(displayText) == "" {
		displayText = ns.Name
	}

	fontColor := "#1E293B"
	if ns.GetIsPresentationOverridden() && ns.GetFontColor() != "" {
		fontColor = ns.GetFontColor()
	}
	usableChars := int(math.Max(14, (ns.GetWidth()-20)/7.0))
	wrapped := strutils.WrapStringPreservingNewlines(displayText, usableChars)
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           ns.Name + "_txt",
		Content:        wrapped,
		X_Offset:       10,
		Y_Offset:       18,
		RectAnchorType: svg.RECT_TOP_LEFT,
		TextAnchorType: svg.TEXT_ANCHOR_START,
		FontWeight:     "400",
		FontSize:       "11.5px",
		Presentation: svg.Presentation{
			Color:         fontColor,
			FillOpacity:   1.0,
			Stroke:        "none",
			StrokeOpacity: 0.0,
		},
	})

	rect.OnSelect = func() {
		if ns.VisualKind == VisualKindDiagramRef && ns.ReferencedDiagram != nil {
			// Select DiagramNoteShape in probe; user can also jump to ReferencedDiagram in the tree
		}
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(ns, "DiagramNoteShape")
		}
		fillUpShapeAppearanceForm(stager, ns)
	}
	if diag.IsEditable() && !ns.IsLocked {
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanHaveBottomHandle = true
		rect.OnMove = func(x, y float64) {
			stager.moveContainerAndDescendants(diag, ns, x, y)
			stager.stage.Commit()
		}
		rect.OnResize = func(x, y, w, h float64) {
			ns.SetX(x)
			ns.SetY(y)
			ns.SetWidth(w)
			ns.SetHeight(h)
			stager.stage.Commit()
		}
	}

	layer.Rects = append(layer.Rects, rect)
	return rect
}

func (stager *Stager) buildConnectionSvgLink(
	diag *Diagram,
	cs *ConnectionShape,
	startRect, endRect *svg.Rect,
	layer *svg.Layer,
) *svg.Link {
	link := &svg.Link{
		Name:              cs.Name,
		Start:             startRect,
		End:               endRect,
		StartOrientation:  svg.OrientationType(cs.GetStartOrientation()),
		StartRatio:        cs.GetStartRatio(),
		EndOrientation:    svg.OrientationType(cs.GetEndOrientation()),
		EndRatio:          cs.GetEndRatio(),
		CornerOffsetRatio: cs.GetCornerOffsetRatio(),
		EndArrowSize:      8,
		StartArrowSize:    8,
		Presentation: svg.Presentation{
			Stroke:        "#334155",
			StrokeWidth:   1.4,
			StrokeOpacity: 1.0,
		},
	}

	// Default relationship notation according to ArchiMate 3.2
	relLabel := strings.TrimSpace(cs.Label)
	if cs.Relationship != nil {
		rel := cs.Relationship
		if relLabel == "" {
			relLabel = strings.TrimSpace(rel.Name)
		}
		switch rel.RelationshipType {
		case RelComposition:
			link.PathAtArrowStart = append(link.PathAtArrowStart, &svg.LinkAnchoredPath{
				Name:       cs.Name + "_comp_diamond",
				Definition: "M -5 0 L 0 -4 L 5 0 L 0 4 Z",
				Presentation: svg.Presentation{
					Color:         "#334155",
					FillOpacity:   1.0,
					Stroke:        "#334155",
					StrokeWidth:   1.2,
					StrokeOpacity: 1.0,
				},
			})
		case RelAggregation:
			link.PathAtArrowStart = append(link.PathAtArrowStart, &svg.LinkAnchoredPath{
				Name:       cs.Name + "_agg_diamond",
				Definition: "M -5 0 L 0 -4 L 5 0 L 0 4 Z",
				Presentation: svg.Presentation{
					Color:         "#FFFFFF",
					FillOpacity:   1.0,
					Stroke:        "#334155",
					StrokeWidth:   1.2,
					StrokeOpacity: 1.0,
				},
			})
		case RelAssignment:
			link.PathAtArrowStart = append(link.PathAtArrowStart, &svg.LinkAnchoredPath{
				Name:       cs.Name + "_assign_dot",
				Definition: "M -3 0 A 3 3 0 1 1 3 0 A 3 3 0 1 1 -3 0 Z",
				Presentation: svg.Presentation{
					Color:         "#334155",
					FillOpacity:   1.0,
					Stroke:        "#334155",
					StrokeWidth:   1.0,
					StrokeOpacity: 1.0,
				},
			})
			link.HasEndArrow = true
		case RelRealization:
			link.Presentation.StrokeDashArray = "5,4"
			link.HasEndArrow = true
		case RelServing:
			link.HasEndArrow = true
		case RelAccess:
			link.Presentation.StrokeDashArray = "2,3"
			switch rel.AccessType {
			case AccessRead:
				link.HasStartArrow = true
			case AccessReadWrite:
				link.HasStartArrow = true
				link.HasEndArrow = true
			case AccessAccess:
				// undirected dotted line
			default:
				link.HasEndArrow = true
			}
		case RelInfluence:
			link.Presentation.StrokeDashArray = "6,4"
			link.HasEndArrow = true
			if rel.InfluenceStrength != "" {
				if relLabel != "" {
					relLabel = relLabel + " (" + rel.InfluenceStrength + ")"
				} else {
					relLabel = rel.InfluenceStrength
				}
			}
		case RelTriggering:
			link.HasEndArrow = true
		case RelFlow:
			link.Presentation.StrokeDashArray = "6,3"
			link.HasEndArrow = true
		case RelSpecialization:
			link.HasEndArrow = true
		case RelAssociation:
			link.HasEndArrow = rel.IsDirected
		}
	} else {
		// Pure visual connection (Note/Group/Sketch/Canvas)
		link.Presentation.Stroke = "#64748B"
		link.Presentation.StrokeDashArray = "4,4"
		link.Presentation.StrokeOpacity = 1.0
		if cs.LineStyle&4 != 0 {
			link.HasEndArrow = true
		}
	}

	syncLinkPresentation(cs, link)
	if link.Presentation.StrokeOpacity == 0 {
		link.Presentation.StrokeOpacity = 1.0
	}

	if relLabel != "" {
		fontColor := "#334155"
		if cs.GetIsPresentationOverridden() && cs.GetFontColor() != "" {
			fontColor = cs.GetFontColor()
		}
		link.TextAtArrowEnd = append(link.TextAtArrowEnd, &svg.LinkAnchoredText{
			Name:                cs.Name + "_lbl",
			Content:             relLabel,
			X_Offset:            0,
			Y_Offset:            -8,
			LinkAnchorType:      svg.LINK_LEFT_OR_TOP,
			AutomaticLayout:     true,
			FontWeight:          "400",
			FontSize:            "11px",
			Presentation: svg.Presentation{
				Color:         fontColor,
				FillOpacity:   1.0,
				Stroke:        "none",
				StrokeOpacity: 0.0,
			},
		})
	}

	if cs.IsOrthogonal && len(cs.ControlPointShapes) == 0 {
		link.Type = svg.LINK_TYPE_FLOATING_ORTHOGONAL
		if link.StartOrientation == "" {
			link.StartOrientation = svg.ORIENTATION_VERTICAL
		}
		if link.EndOrientation == "" {
			link.EndOrientation = svg.ORIENTATION_VERTICAL
		}
		if link.StartRatio == 0 {
			link.StartRatio = 0.5
		}
		if link.EndRatio == 0 {
			link.EndRatio = 0.5
		}
		if link.CornerOffsetRatio == 0 {
			link.CornerOffsetRatio = 1.4
		}
		link.OnSelect = func() {
			if stager.probeForm != nil {
				if cs.Relationship != nil {
					stager.probeForm.FillUpFormFromGongstruct(cs.Relationship, "Relationship")
				} else {
					stager.probeForm.FillUpFormFromGongstruct(cs, "ConnectionShape")
				}
			}
			fillUpShapeAppearanceForm(stager, cs)
		}
		if diag.IsEditable() {
			link.OnChange = func(updated *svg.Link) {
				cs.SetStartOrientation(OrientationType(updated.StartOrientation))
				cs.SetEndOrientation(OrientationType(updated.EndOrientation))
				cs.SetStartRatio(updated.StartRatio)
				cs.SetEndRatio(updated.EndRatio)
				cs.SetCornerOffsetRatio(updated.CornerOffsetRatio)
				stager.stage.Commit()
			}
		}
	} else {
		link.Type = svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS
		link.StartAnchorType = svg.ANCHOR_CENTER
		link.EndAnchorType = svg.ANCHOR_CENTER

		isEditable := diag.IsEditable()
		for _, cps := range cs.ControlPointShapes {
			if cps == nil {
				continue
			}
			closest := startRect
			if !cps.IsStartShapeTheClosestShape {
				closest = endRect
			}
			cp := &svg.ControlPoint{
				Name:        cps.Name,
				X_Relative:  cps.X_Relative,
				Y_Relative:  cps.Y_Relative,
				ClosestRect: closest,
			}
			if isEditable {
				cp.Impl = &ControlPointShapeProxy{
					stager:            stager,
					connectionShape:   cs,
					controlPointShape: cps,
					startRect:         startRect,
					endRect:           endRect,
				}
			}
			link.ControlPoints = append(link.ControlPoints, cp)
		}
		if isEditable {
			link.OnSelect = nil
			link.OnChange = nil
			link.Impl = &ConnectionLinkProxy{
				stager:          stager,
				connectionShape: cs,
				startRect:       startRect,
				endRect:         endRect,
			}
		} else {
			link.OnSelect = func() {
				if stager.probeForm != nil {
					if cs.Relationship != nil {
						stager.probeForm.FillUpFormFromGongstruct(cs.Relationship, "Relationship")
					} else {
						stager.probeForm.FillUpFormFromGongstruct(cs, "ConnectionShape")
					}
				}
				fillUpShapeAppearanceForm(stager, cs)
			}
		}
	}

	layer.Links = append(layer.Links, link)
	return link
}

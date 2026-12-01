package models

import (
	"fmt"
	"strings"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	stager.svgStage.Reset()
	stager.map_SvgRect_Target = make(map[*svg.Rect]any)

	activeDiag := stager.getCurrentDiagram()
	stager.diagramArchi = activeDiag

	svgObj := &svg.SVG{
		Name:       "Process-Structure Correspondence Diagram",
		IsEditable: activeDiag != nil && activeDiag.IsEditable(),
		OnUpdate:   stager.onUpdateSVG,
	}
	stager.svgObject = svgObj

	if activeDiag == nil {
		stager.svgStage.StageBranch(svgObj)
		stager.svgStage.Commit()
		return
	}

	canvasW := activeDiag.Width
	if canvasW <= 0 {
		canvasW = 1320
	}
	canvasH := activeDiag.Height
	if canvasH <= 0 {
		canvasH = 880
	}
	svgObj.OverrideWidth = true
	svgObj.OverriddenWidth = canvasW
	svgObj.OverrideHeight = true
	svgObj.OverriddenHeight = canvasH

	bgLayer := &svg.Layer{Name: "Background"}
	linksLayer := &svg.Layer{Name: "CorrespondenceLinks"}
	nodesLayer := &svg.Layer{Name: "PivotAndEndpointNodes"}
	svgObj.Layers = append(svgObj.Layers, bgLayer, linksLayer, nodesLayer)

	stager.drawCorrespondenceBackdrop(bgLayer, canvasW, canvasH)

	// 1. Build center ResourceAllocationShapes & DataCorrespondenceShapes
	allocRects := make(map[*ResourceAllocation]*svg.Rect)
	for _, sh := range activeDiag.ResourceAllocation_Shapes {
		if sh == nil || sh.ResourceAllocation == nil || sh.GetIsHidden() {
			continue
		}
		a := sh.ResourceAllocation
		rect := stager.buildResourceAllocationSvgRect(activeDiag, sh, nodesLayer)
		allocRects[a] = rect
		stager.map_SvgRect_Target[rect] = a
	}

	corrRects := make(map[*DataCorrespondence]*svg.Rect)
	for _, sh := range activeDiag.DataCorrespondence_Shapes {
		if sh == nil || sh.DataCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		c := sh.DataCorrespondence
		rect := stager.buildDataCorrespondenceSvgRect(activeDiag, sh, nodesLayer)
		corrRects[c] = rect
		stager.map_SvgRect_Target[rect] = c
	}

	// 2. Render concrete movable Process & Structure endpoint shapes
	endpointRects := make(map[any]*svg.Rect)

	for _, sh := range activeDiag.ProcessParticipant_Shapes {
		if sh == nil || sh.Participant == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.ProcessStage != nil && !stager.stage.ProcessStage.IsStaged(sh.Participant) {
			continue
		}
		p := sh.Participant
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Process Participant", p.Name, "",
			"#FFFBEB", "#D97706",
			p, "Participant",
			nodesLayer,
		)
		endpointRects[p] = rect
		stager.map_SvgRect_Target[rect] = p
	}

	for _, sh := range activeDiag.ProcessResource_Shapes {
		if sh == nil || sh.Resource == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.ProcessStage != nil && !stager.stage.ProcessStage.IsStaged(sh.Resource) {
			continue
		}
		r := sh.Resource
		sub := ""
		if r.Acronym != "" {
			sub = "Acronym: " + r.Acronym
		}
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Process Resource", r.Name, sub,
			"#EFF6FF", "#2563EB",
			r, "Resource",
			nodesLayer,
		)
		endpointRects[r] = rect
		stager.map_SvgRect_Target[rect] = r
	}

	for _, sh := range activeDiag.ProcessData_Shapes {
		if sh == nil || sh.Data == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.ProcessStage != nil && !stager.stage.ProcessStage.IsStaged(sh.Data) {
			continue
		}
		pd := sh.Data
		sub := ""
		if pd.Acronym != "" {
			sub = "Acronym: " + pd.Acronym
		}
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Process Data", pd.Name, sub,
			"#F0FDF4", "#16A34A",
			pd, "Data",
			nodesLayer,
		)
		endpointRects[pd] = rect
		stager.map_SvgRect_Target[rect] = pd
	}

	for _, sh := range activeDiag.StructureSystem_Shapes {
		if sh == nil || sh.System == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.StructureStage != nil && !stager.stage.StructureStage.IsStaged(sh.System) {
			continue
		}
		s := sh.System
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Structure System", s.Name, "",
			"#F3E8FF", "#7C3AED",
			s, "System",
			nodesLayer,
		)
		endpointRects[s] = rect
		stager.map_SvgRect_Target[rect] = s
	}

	for _, sh := range activeDiag.StructurePart_Shapes {
		if sh == nil || sh.Part == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.StructureStage != nil && !stager.stage.StructureStage.IsStaged(sh.Part) {
			continue
		}
		pt := sh.Part
		sub := ""
		if pt.Type != nil && pt.Type.Name != "" {
			sub = "Type: " + pt.Type.Name
		}
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Structure Part", pt.Name, sub,
			"#EEF2FF", "#4338CA",
			pt, "Part",
			nodesLayer,
		)
		endpointRects[pt] = rect
		stager.map_SvgRect_Target[rect] = pt
	}

	for _, sh := range activeDiag.StructureData_Shapes {
		if sh == nil || sh.Data == nil || sh.GetIsHidden() {
			continue
		}
		if stager.stage.StructureStage != nil && !stager.stage.StructureStage.IsStaged(sh.Data) {
			continue
		}
		sd := sh.Data
		sub := ""
		if sd.Acronym != "" {
			sub = "Acronym: " + sd.Acronym
		}
		rect := buildEndpointShapeRect(
			stager, activeDiag, sh,
			"Structure Data", sd.Name, sub,
			"#ECFDF5", "#0D9488",
			sd, "Data",
			nodesLayer,
		)
		endpointRects[sd] = rect
		stager.map_SvgRect_Target[rect] = sd
	}

	// 3. Connect center correspondence cards -> Process and Structure endpoint cards
	// (arrows always originate FROM the correspondence TO its Process and Structure targets)
	linkSeq := 0
	addOrthogonalLink := func(startRect, endRect *svg.Rect, stroke, dash string) {
		if startRect == nil || endRect == nil {
			return
		}
		linkSeq++

		startOrient := svg.ORIENTATION_HORIZONTAL
		endOrient := svg.ORIENTATION_HORIZONTAL
		cornerOffsetRatio := 1.25

		if endRect.X+endRect.Width <= startRect.X {
			// Target endpoint is to the left of the correspondence box
			midX := (endRect.X + endRect.Width + startRect.X) / 2.0
			if startRect.Width > 0 {
				cornerOffsetRatio = (midX - startRect.X) / startRect.Width
			}
		} else if endRect.X >= startRect.X+startRect.Width {
			// Target endpoint is to the right of the correspondence box
			midX := (startRect.X + startRect.Width + endRect.X) / 2.0
			if startRect.Width > 0 {
				cornerOffsetRatio = (midX - startRect.X) / startRect.Width
			}
		} else {
			// Boxes overlap horizontally (e.g. moved vertically above/below one another)
			startOrient = svg.ORIENTATION_VERTICAL
			endOrient = svg.ORIENTATION_VERTICAL
			var midY float64
			if endRect.Y+endRect.Height <= startRect.Y {
				midY = (endRect.Y + endRect.Height + startRect.Y) / 2.0
			} else if endRect.Y >= startRect.Y+startRect.Height {
				midY = (startRect.Y + startRect.Height + endRect.Y) / 2.0
			} else {
				midY = (startRect.Y + startRect.Height/2.0 + endRect.Y + endRect.Height/2.0) / 2.0
			}
			if startRect.Height > 0 {
				cornerOffsetRatio = (midY - startRect.Y) / startRect.Height
			}
		}

		linksLayer.Links = append(linksLayer.Links, &svg.Link{
			Name:              fmt.Sprintf("corr-link-%d-%s-to-%s", linkSeq, startRect.Name, endRect.Name),
			Type:              svg.LINK_TYPE_FLOATING_ORTHOGONAL,
			Start:             startRect,
			StartOrientation:  startOrient,
			StartRatio:        0.5,
			End:               endRect,
			EndOrientation:    endOrient,
			EndRatio:          0.5,
			CornerOffsetRatio: cornerOffsetRatio,
			CornerRadius:      6,
			HasEndArrow:       true,
			EndArrowSize:      8,
			Stroke:            stroke,
			StrokeWidth:       1.6,
			StrokeOpacity:     1.0,
			StrokeDashArray:   dash,
		})
	}

	for _, sh := range activeDiag.ResourceAllocation_Shapes {
		if sh == nil || sh.ResourceAllocation == nil || sh.GetIsHidden() {
			continue
		}
		a := sh.ResourceAllocation
		centerRect := allocRects[a]
		for _, p := range a.ProcessParticipants {
			addOrthogonalLink(centerRect, endpointRects[p], "#4F46E5", "5 4")
		}
		for _, r := range a.ProcessResources {
			addOrthogonalLink(centerRect, endpointRects[r], "#4F46E5", "5 4")
		}
		for _, s := range a.StructureSystems {
			addOrthogonalLink(centerRect, endpointRects[s], "#4F46E5", "5 4")
		}
		for _, pt := range a.StructureParts {
			addOrthogonalLink(centerRect, endpointRects[pt], "#4F46E5", "5 4")
		}
	}

	for _, sh := range activeDiag.DataCorrespondence_Shapes {
		if sh == nil || sh.DataCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		c := sh.DataCorrespondence
		centerRect := corrRects[c]
		for _, pd := range c.ProcessDatas {
			addOrthogonalLink(centerRect, endpointRects[pd], "#059669", "4 3")
		}
		for _, sd := range c.StructureDatas {
			addOrthogonalLink(centerRect, endpointRects[sd], "#059669", "4 3")
		}
	}

	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}

func roundedRectSvgPath(x, y, w, h, r float64) string {
	if r < 0 {
		r = 0
	}
	return fmt.Sprintf(
		"M %.2f,%.2f H %.2f Q %.2f,%.2f %.2f,%.2f V %.2f Q %.2f,%.2f %.2f,%.2f H %.2f Q %.2f,%.2f %.2f,%.2f V %.2f Q %.2f,%.2f %.2f,%.2f Z",
		x+r, y,
		x+w-r, x+w, y, x+w, y+r,
		y+h-r, x+w, y+h, x+w-r, y+h,
		x+r, x, y+h, x, y+h-r,
		y+r, x, y, x+r, y,
	)
}

func (stager *Stager) drawCorrespondenceBackdrop(bgLayer *svg.Layer, canvasW, canvasH float64) {
	// Use click-through SVG Paths & Texts (not Rects) so backdrop frames never intercept
	// canvas clicks, multi-selection, or drag-and-drop on movable nodes.
	framePath := &svg.Path{
		Name:       "correspondence-frame",
		Definition: roundedRectSvgPath(12, 12, canvasW-24, canvasH-24, 10),
	}
	framePath.Color = "#F8FAFC"
	framePath.FillOpacity = 1.0
	framePath.Stroke = "#CBD5E1"
	framePath.StrokeWidth = 1.2
	framePath.StrokeOpacity = 1.0
	bgLayer.Paths = append(bgLayer.Paths, framePath)

	type swimCol struct {
		name  string
		title string
		x     float64
		w     float64
		fill  string
		color string
	}
	rightX := canvasW - 285.0 - 64.0
	if rightX < 884 {
		rightX = 884
	}
	cols := []swimCol{
		{
			name:  "col-process",
			title: "PROCESS VIEWPOINT (Participants, Resources, Data)",
			x:     32,
			w:     318,
			fill:  "#F1F5F9",
			color: "#334155",
		},
		{
			name:  "col-pivot",
			title: "PIVOT CORRESPONDENCE MODEL (Allocations & Data Mappings)",
			x:     430,
			w:     420,
			fill:  "#EEF2FF",
			color: "#3730A3",
		},
		{
			name:  "col-structure",
			title: "STRUCTURE VIEWPOINT (Systems, Parts, Data)",
			x:     rightX,
			w:     318,
			fill:  "#F1F5F9",
			color: "#334155",
		},
	}

	for _, col := range cols {
		bannerPath := &svg.Path{
			Name:       col.name + "-header",
			Definition: roundedRectSvgPath(col.x, 28, col.w, 40, 6),
		}
		bannerPath.Color = col.fill
		bannerPath.FillOpacity = 1.0
		bannerPath.Stroke = "#CBD5E1"
		bannerPath.StrokeWidth = 1.0
		bannerPath.StrokeOpacity = 1.0
		bgLayer.Paths = append(bgLayer.Paths, bannerPath)

		approxTextW := float64(len(col.title)) * 6.5
		textX := col.x + (col.w-approxTextW)/2.0
		if textX < col.x+8 {
			textX = col.x + 8
		}
		bannerTitle := &svg.Text{
			Name:    col.name + "-title",
			X:       textX,
			Y:       53,
			Content: col.title,
		}
		bannerTitle.Color = col.color
		bannerTitle.FillOpacity = 1.0
		bannerTitle.Stroke = col.color
		bannerTitle.StrokeWidth = 0.35
		bannerTitle.StrokeOpacity = 1.0
		bannerTitle.FontSize = "11px"
		bannerTitle.FontWeight = "bold"
		bgLayer.Texts = append(bgLayer.Texts, bannerTitle)
	}
}

func (stager *Stager) buildResourceAllocationSvgRect(
	diag *DiagramArchi,
	sh *ResourceAllocationShape,
	layer *svg.Layer,
) *svg.Rect {
	a := sh.ResourceAllocation
	role := string(a.Role)
	if role == "" {
		role = string(ALLOC_REALIZES)
	}

	rect := &svg.Rect{
		Name:          sh.GetName(),
		X:             sh.GetX(),
		Y:             sh.GetY(),
		Width:         sh.GetWidth(),
		Height:        sh.GetHeight(),
		RX:            8,
		Color:         "#EEF2FF",
		FillOpacity:   1.0,
		Stroke:        "#4F46E5",
		StrokeWidth:   1.8,
		StrokeOpacity: 1.0,
		IsSelectable:  true,
		OnSelect:      onSelectRectShape(stager, a, sh),
	}

	if diag.IsEditable() {
		rect.CanHaveBottomHandle = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.OnMove = onMoveRectElement(stager, sh, true)
		rect.OnResize = onResizeRectElement(stager, sh)
		sh.SetReceiver(sh)
	}

	header := fmt.Sprintf("«%s» %s", role, a.Name)
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           a.Name + "-header",
		Content:        header,
		Color:          "#312E81",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "12px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       20,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	bodyText := strings.TrimSpace(a.Rationale)
	if bodyText == "" {
		bodyText = fmt.Sprintf("%s ⇄ %s", a.GetProcessCounterpartLabel(), a.GetStructureCounterpartLabel())
	}
	maxChars := int((sh.GetWidth() - 24) / 7.0)
	if maxChars < 18 {
		maxChars = 18
	}
	wrapped := strutils.WrapStringPreservingNewlines(bodyText, maxChars)
	lines := strings.Split(wrapped, "\n")
	if len(lines) > 3 {
		lines = append(lines[:2], lines[2]+"...")
	}
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           a.Name + "-body",
		Content:        strings.Join(lines, "\n"),
		Color:          "#1E293B",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "11px",
		X_Offset:       0,
		Y_Offset:       42,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	syncRectPresentation(sh, rect)
	layer.Rects = append(layer.Rects, rect)
	return rect
}

func (stager *Stager) buildDataCorrespondenceSvgRect(
	diag *DiagramArchi,
	sh *DataCorrespondenceShape,
	layer *svg.Layer,
) *svg.Rect {
	c := sh.DataCorrespondence
	kind := string(c.MappingKind)
	if kind == "" {
		kind = string(DATA_EQUIVALENT)
	}

	rect := &svg.Rect{
		Name:          sh.GetName(),
		X:             sh.GetX(),
		Y:             sh.GetY(),
		Width:         sh.GetWidth(),
		Height:        sh.GetHeight(),
		RX:            8,
		Color:         "#ECFDF5",
		FillOpacity:   1.0,
		Stroke:        "#059669",
		StrokeWidth:   1.8,
		StrokeOpacity: 1.0,
		IsSelectable:  true,
		OnSelect:      onSelectRectShape(stager, c, sh),
	}

	if diag.IsEditable() {
		rect.CanHaveBottomHandle = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.OnMove = onMoveRectElement(stager, sh, true)
		rect.OnResize = onResizeRectElement(stager, sh)
		sh.SetReceiver(sh)
	}

	header := fmt.Sprintf("«%s» %s", kind, c.Name)
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           c.Name + "-header",
		Content:        header,
		Color:          "#065F46",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "12px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       20,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	bodyText := strings.TrimSpace(c.TransformationRule)
	if bodyText == "" {
		bodyText = fmt.Sprintf("%s ⇄ %s", c.GetProcessDataCounterpartLabel(), c.GetStructureDataCounterpartLabel())
	}
	maxChars := int((sh.GetWidth() - 24) / 7.0)
	if maxChars < 18 {
		maxChars = 18
	}
	wrapped := strutils.WrapStringPreservingNewlines(bodyText, maxChars)
	lines := strings.Split(wrapped, "\n")
	if len(lines) > 3 {
		lines = append(lines[:2], lines[2]+"...")
	}
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           c.Name + "-body",
		Content:        strings.Join(lines, "\n"),
		Color:          "#1E293B",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "11px",
		X_Offset:       0,
		Y_Offset:       42,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	syncRectPresentation(sh, rect)
	layer.Rects = append(layer.Rects, rect)
	return rect
}

func buildEndpointShapeRect[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	diag *DiagramArchi,
	sh CT,
	badge, title, subtitle string,
	fillColor, strokeColor string,
	targetInst any,
	targetTypeName string,
	layer *svg.Layer,
) *svg.Rect {
	var _ *process.Stage
	var _ *structure.Stage

	rectName := sh.GetName()
	rect := &svg.Rect{
		Name:          rectName,
		X:             sh.GetX(),
		Y:             sh.GetY(),
		Width:         sh.GetWidth(),
		Height:        sh.GetHeight(),
		RX:            6,
		Color:         fillColor,
		FillOpacity:   1.0,
		Stroke:        strokeColor,
		StrokeWidth:   1.5,
		StrokeOpacity: 1.0,
		IsSelectable:  true,
		OnSelect: func() {
			stager.stage.CommitWithSuspendedCallbacks()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(targetInst, targetTypeName)
			}
			fillUpShapeAppearanceForm(stager, sh)
			stager.ux_tree()
		},
	}

	if diag.IsEditable() {
		rect.CanHaveBottomHandle = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true
		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true
		rect.OnMove = onMoveRectElement(stager, sh, true)
		rect.OnResize = onResizeRectElement(stager, sh)
		sh.SetReceiver(sh)
	}

	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           rectName + "-badge",
		Content:        "«" + badge + "»",
		Color:          strokeColor,
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "10px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       16,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	mainLabel := title
	if subtitle != "" {
		mainLabel += "\n" + subtitle
	}
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           rectName + "-title",
		Content:        mainLabel,
		Color:          "#1E293B",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "12px",
		FontWeight:     "500",
		X_Offset:       0,
		Y_Offset:       35,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	syncRectPresentation(sh, rect)
	layer.Rects = append(layer.Rects, rect)
	return rect
}

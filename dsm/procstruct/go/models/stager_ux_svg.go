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

	activeDiag := stager.getCurrentDiagram()
	stager.diagramProcstruct = activeDiag

	svgObj := &svg.SVG{
		Name:       "Process-Structure Correspondence Diagram",
		IsEditable: activeDiag != nil && activeDiag.IsEditable(),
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

	type endpointSpec struct {
		key      any
		badge    string
		title    string
		subtitle string
		fill     string
		stroke   string
		typeName string
	}

	var leftEndpoints []endpointSpec
	seenLeft := make(map[any]bool)
	addLeft := func(spec endpointSpec) {
		if spec.key == nil || seenLeft[spec.key] {
			return
		}
		seenLeft[spec.key] = true
		leftEndpoints = append(leftEndpoints, spec)
	}

	var rightEndpoints []endpointSpec
	seenRight := make(map[any]bool)
	addRight := func(spec endpointSpec) {
		if spec.key == nil || seenRight[spec.key] {
			return
		}
		seenRight[spec.key] = true
		rightEndpoints = append(rightEndpoints, spec)
	}

	// 1. Build center ResourceAllocationShapes & collect referenced Process/Structure endpoints
	allocRects := make(map[*ResourceAllocation]*svg.Rect)
	for _, sh := range activeDiag.ResourceAllocation_Shapes {
		if sh == nil || sh.ResourceAllocation == nil || sh.GetIsHidden() {
			continue
		}
		a := sh.ResourceAllocation
		rect := stager.buildResourceAllocationSvgRect(activeDiag, sh, nodesLayer)
		allocRects[a] = rect

		for _, p := range a.ProcessParticipants {
			if p != nil && (stager.stage.ProcessStage == nil || stager.stage.ProcessStage.IsStaged(p)) {
				addLeft(endpointSpec{
					key:      p,
					badge:    "Process Participant",
					title:    p.Name,
					fill:     "#FFFBEB",
					stroke:   "#D97706",
					typeName: "Participant",
				})
			}
		}
		for _, r := range a.ProcessResources {
			if r != nil && (stager.stage.ProcessStage == nil || stager.stage.ProcessStage.IsStaged(r)) {
				sub := ""
				if r.Acronym != "" {
					sub = "Acronym: " + r.Acronym
				}
				addLeft(endpointSpec{
					key:      r,
					badge:    "Process Resource",
					title:    r.Name,
					subtitle: sub,
					fill:     "#EFF6FF",
					stroke:   "#2563EB",
					typeName: "Resource",
				})
			}
		}
		for _, s := range a.StructureSystems {
			if s != nil && (stager.stage.StructureStage == nil || stager.stage.StructureStage.IsStaged(s)) {
				addRight(endpointSpec{
					key:      s,
					badge:    "Structure System",
					title:    s.Name,
					fill:     "#F3E8FF",
					stroke:   "#7C3AED",
					typeName: "System",
				})
			}
		}
		for _, pt := range a.StructureParts {
			if pt != nil && (stager.stage.StructureStage == nil || stager.stage.StructureStage.IsStaged(pt)) {
				sub := ""
				if pt.Type != nil && pt.Type.Name != "" {
					sub = "Type: " + pt.Type.Name
				}
				addRight(endpointSpec{
					key:      pt,
					badge:    "Structure Part",
					title:    pt.Name,
					subtitle: sub,
					fill:     "#EEF2FF",
					stroke:   "#4338CA",
					typeName: "Part",
				})
			}
		}
	}

	// 2. Build center DataCorrespondenceShapes & collect referenced Process/Structure Data endpoints
	corrRects := make(map[*DataCorrespondence]*svg.Rect)
	for _, sh := range activeDiag.DataCorrespondence_Shapes {
		if sh == nil || sh.DataCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		c := sh.DataCorrespondence
		rect := stager.buildDataCorrespondenceSvgRect(activeDiag, sh, nodesLayer)
		corrRects[c] = rect

		for _, pd := range c.ProcessDatas {
			if pd != nil && (stager.stage.ProcessStage == nil || stager.stage.ProcessStage.IsStaged(pd)) {
				sub := ""
				if pd.Acronym != "" {
					sub = "Acronym: " + pd.Acronym
				}
				addLeft(endpointSpec{
					key:      pd,
					badge:    "Process Data",
					title:    pd.Name,
					subtitle: sub,
					fill:     "#F0FDF4",
					stroke:   "#16A34A",
					typeName: "Data",
				})
			}
		}
		for _, sd := range c.StructureDatas {
			if sd != nil && (stager.stage.StructureStage == nil || stager.stage.StructureStage.IsStaged(sd)) {
				sub := ""
				if sd.Acronym != "" {
					sub = "Acronym: " + sd.Acronym
				}
				addRight(endpointSpec{
					key:      sd,
					badge:    "Structure Data",
					title:    sd.Name,
					subtitle: sub,
					fill:     "#ECFDF5",
					stroke:   "#0D9488",
					typeName: "Data",
				})
			}
		}
	}

	// 3. Render left (Process) and right (Structure) endpoint cards
	endpointRects := make(map[any]*svg.Rect)
	const endpointW = 285.0
	const endpointH = 66.0
	const endpointGap = 18.0
	const leftX = 48.0
	rightX := canvasW - endpointW - 48.0
	if rightX < 900 {
		rightX = 900
	}

	for idx, spec := range leftEndpoints {
		y := 92.0 + float64(idx)*(endpointH+endpointGap)
		endpointRects[spec.key] = stager.buildEndpointCardRect(
			fmt.Sprintf("proc-ep-%d-%s", idx, spec.title),
			leftX, y, endpointW, endpointH,
			spec.badge, spec.title, spec.subtitle,
			spec.fill, spec.stroke,
			spec.key, spec.typeName,
			nodesLayer,
		)
	}

	for idx, spec := range rightEndpoints {
		y := 92.0 + float64(idx)*(endpointH+endpointGap)
		endpointRects[spec.key] = stager.buildEndpointCardRect(
			fmt.Sprintf("struct-ep-%d-%s", idx, spec.title),
			rightX, y, endpointW, endpointH,
			spec.badge, spec.title, spec.subtitle,
			spec.fill, spec.stroke,
			spec.key, spec.typeName,
			nodesLayer,
		)
	}

	// 4. Connect endpoints <-> center pivot cards with orthogonal SVG links
	linkSeq := 0
	addOrthogonalLink := func(startRect, endRect *svg.Rect, stroke, dash string) {
		if startRect == nil || endRect == nil {
			return
		}
		linkSeq++
		linksLayer.Links = append(linksLayer.Links, &svg.Link{
			Name:              fmt.Sprintf("corr-link-%d-%s-to-%s", linkSeq, startRect.Name, endRect.Name),
			Type:              svg.LINK_TYPE_FLOATING_ORTHOGONAL,
			Start:             startRect,
			StartOrientation:  svg.ORIENTATION_HORIZONTAL,
			StartRatio:        0.5,
			End:               endRect,
			EndOrientation:    svg.ORIENTATION_HORIZONTAL,
			EndRatio:          0.5,
			CornerOffsetRatio: 0.5,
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
			addOrthogonalLink(endpointRects[p], centerRect, "#4F46E5", "5 4")
		}
		for _, r := range a.ProcessResources {
			addOrthogonalLink(endpointRects[r], centerRect, "#4F46E5", "5 4")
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
			addOrthogonalLink(endpointRects[pd], centerRect, "#059669", "4 3")
		}
		for _, sd := range c.StructureDatas {
			addOrthogonalLink(centerRect, endpointRects[sd], "#059669", "4 3")
		}
	}

	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}

func (stager *Stager) drawCorrespondenceBackdrop(bgLayer *svg.Layer, canvasW, canvasH float64) {
	frame := &svg.Rect{
		Name:          "correspondence-frame",
		X:             12,
		Y:             12,
		Width:         canvasW - 24,
		Height:        canvasH - 24,
		RX:            10,
		Color:         "#F8FAFC",
		FillOpacity:   1.0,
		Stroke:        "#CBD5E1",
		StrokeWidth:   1.2,
		StrokeOpacity: 1.0,
	}
	bgLayer.Rects = append(bgLayer.Rects, frame)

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
		colBanner := &svg.Rect{
			Name:          col.name + "-header",
			X:             col.x,
			Y:             28,
			Width:         col.w,
			Height:        40,
			RX:            6,
			Color:         col.fill,
			FillOpacity:   1.0,
			Stroke:        "#CBD5E1",
			StrokeWidth:   1.0,
			StrokeOpacity: 1.0,
		}
		colBanner.RectAnchoredTexts = append(colBanner.RectAnchoredTexts, &svg.RectAnchoredText{
			Name:             col.name + "-title",
			Content:          col.title,
			Color:            col.color,
			FillOpacity:      1.0,
			StrokeWidth:      0,
			StrokeOpacity:    1.0,
			FontSize:         "11px",
			FontWeight:       "bold",
			X_Offset:         0,
			Y_Offset:         0,
			RectAnchorType:   svg.RECT_CENTER_MIDDLE,
			TextAnchorType:   svg.TEXT_ANCHOR_CENTER,
			DominantBaseline: svg.DominantBaselineCentral,
		})
		bgLayer.Rects = append(bgLayer.Rects, colBanner)
	}
}

func (stager *Stager) buildResourceAllocationSvgRect(
	diag *DiagramProcstruct,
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
	diag *DiagramProcstruct,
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

func (stager *Stager) buildEndpointCardRect(
	rectName string,
	x, y, w, h float64,
	badge, title, subtitle string,
	fillColor, strokeColor string,
	targetInst any,
	targetTypeName string,
	layer *svg.Layer,
) *svg.Rect {
	// Keep explicit type imports referenced cleanly
	var _ *process.Stage
	var _ *structure.Stage

	rect := &svg.Rect{
		Name:          rectName,
		X:             x,
		Y:             y,
		Width:         w,
		Height:        h,
		RX:            6,
		Color:         fillColor,
		FillOpacity:   1.0,
		Stroke:        strokeColor,
		StrokeWidth:   1.5,
		StrokeOpacity: 1.0,
		IsSelectable:  true,
		OnSelect: func() {
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(targetInst, targetTypeName)
			}
			clearShapeAppearanceForm(stager)
		},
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

	layer.Rects = append(layer.Rects, rect)
	return rect
}

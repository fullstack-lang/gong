package models

import (
	"fmt"
	"strings"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	stager.svgStage.Reset()

	activeDiag := stager.getCurrentDiagram()

	svgObj := &svg.SVG{
		Name:       "ReqIF Diagram",
		IsEditable: activeDiag != nil && activeDiag.IsEditable(),
	}
	stager.svgObject = svgObj

	if activeDiag == nil {
		stager.svgStage.StageBranch(svgObj)
		stager.svgStage.Commit()
		return
	}

	bgLayer := &svg.Layer{Name: "Background"}
	linksLayer := &svg.Layer{Name: "SpecRelations"}
	nodesLayer := &svg.Layer{Name: "SpecObjects"}
	svgObj.Layers = append(svgObj.Layers, bgLayer, linksLayer, nodesLayer)

	canvasW := activeDiag.Width
	if canvasW <= 0 {
		canvasW = 1400
	}
	canvasH := activeDiag.Height
	if canvasH <= 0 {
		canvasH = 900
	}
	svgObj.OverrideWidth = true
	svgObj.OverriddenWidth = canvasW + 20
	svgObj.OverrideHeight = true
	svgObj.OverriddenHeight = canvasH + 20
	frame := &svg.Rect{
		Name:          "diagram-frame",
		X:             10,
		Y:             10,
		Width:         canvasW,
		Height:        canvasH,
		RX:            8,
		Color:         "#fafafa",
		FillOpacity:   1.0,
		Stroke:        "#cbd5e1",
		StrokeWidth:   1.0,
		StrokeOpacity: 1.0,
	}
	bgLayer.Rects = append(bgLayer.Rects, frame)

	objToRect := make(map[*SpecObject]*svg.Rect)
	for _, sh := range activeDiag.SpecObject_Shapes {
		if sh == nil || sh.SpecObject == nil || sh.GetIsHidden() {
			continue
		}
		rect := stager.buildSpecObjectSvgRect(activeDiag, sh, nodesLayer)
		objToRect[sh.SpecObject] = rect
	}

	for _, rsh := range activeDiag.SpecRelation_Shapes {
		if rsh == nil || rsh.SpecRelation == nil || rsh.GetIsHidden() {
			continue
		}
		startRect := objToRect[rsh.SpecRelation.Source]
		endRect := objToRect[rsh.SpecRelation.Target]
		if startRect == nil || endRect == nil {
			continue
		}
		stager.buildSpecRelationSvgLink(rsh, startRect, endRect, linksLayer)
	}

	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}

func (stager *Stager) buildSpecObjectSvgRect(diag *DiagramReq, sh *SpecObjectShape, layer *svg.Layer) *svg.Rect {
	so := sh.SpecObject
	isHeading := so.ChapterName != "" || (so.Type != nil && so.Type.IsHeading)

	fillColor := "#eff6ff"
	strokeColor := "#1d4ed8"
	if isHeading {
		fillColor = "#fef3c7"
		strokeColor = "#b45309"
	}

	rect := &svg.Rect{
		Name:          so.Name,
		X:             sh.GetX(),
		Y:             sh.GetY(),
		Width:         sh.GetWidth(),
		Height:        sh.GetHeight(),
		RX:            8,
		Color:         fillColor,
		FillOpacity:   1.0,
		Stroke:        strokeColor,
		StrokeWidth:   1.8,
		StrokeOpacity: 1.0,
		OnSelect:      onSelectRectShape(stager, so, sh),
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

	typeLabel := "SpecObject"
	if so.Type != nil && so.Type.Name != "" {
		typeLabel = so.Type.Name
	}
	titleName := so.Name
	if diag.IsShowPrefix && so.GetComputedPrefix() != "" {
		titleName = so.GetComputedPrefix() + " " + so.Name
	}
	headerLine := fmt.Sprintf("«%s» %s", typeLabel, titleName)

	headerTxt := &svg.RectAnchoredText{
		Name:           so.Name + "-header",
		Content:        headerLine,
		Color:          strokeColor,
		FillOpacity:    1.0,
		Stroke:         strokeColor,
		StrokeWidth:    0.4,
		StrokeOpacity:  1.0,
		FontSize:       "12px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       18,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	}
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, headerTxt)

	bodySource := so.Text
	if isHeading && bodySource == "" {
		bodySource = so.ChapterName
	}
	lines := wrapSvgCardText(bodySource, int((sh.GetWidth()-24)/6.8), 3)
	if len(so.IF_to_allocations) > 0 || len(so.IF_to_verifications) > 0 {
		var hooks []string
		for _, a := range so.IF_to_allocations {
			if a != nil {
				hooks = append(hooks, "→ "+a.GetName())
			}
		}
		for _, v := range so.IF_to_verifications {
			if v != nil {
				hooks = append(hooks, fmt.Sprintf("✓ %s (%s)", v.GetName(), v.GetVerificationMethod()))
			}
		}
		if len(hooks) > 0 {
			lines = append(lines, strings.Join(hooks, " | "))
		}
	}

	if len(lines) > 0 {
		bodyTxt := &svg.RectAnchoredText{
			Name:           so.Name + "-body",
			Content:        strings.Join(lines, "\n"),
			Color:          "#1e293b",
			FillOpacity:    1.0,
			Stroke:         "#1e293b",
			StrokeWidth:    0.1,
			StrokeOpacity:  1.0,
			FontSize:       "11px",
			X_Offset:       0,
			Y_Offset:       42,
			RectAnchorType: svg.RECT_TOP,
			TextAnchorType: svg.TEXT_ANCHOR_CENTER,
		}
		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, bodyTxt)
	}

	syncRectPresentation(sh, rect)
	layer.Rects = append(layer.Rects, rect)
	return rect
}

func (stager *Stager) buildSpecRelationSvgLink(rsh *SpecRelationShape, startRect, endRect *svg.Rect, layer *svg.Layer) *svg.Link {
	rel := rsh.SpecRelation
	link := &svg.Link{
		Name:              rel.Name,
		Type:              svg.LINK_TYPE_FLOATING_ORTHOGONAL,
		Start:             startRect,
		StartOrientation:  svg.OrientationType(rsh.GetStartOrientation()),
		StartRatio:        rsh.GetStartRatio(),
		End:               endRect,
		EndOrientation:    svg.OrientationType(rsh.GetEndOrientation()),
		EndRatio:          rsh.GetEndRatio(),
		CornerOffsetRatio: rsh.GetCornerOffsetRatio(),
		CornerRadius:      6,
		HasEndArrow:       true,
		EndArrowSize:      10,
		Stroke:            "#334155",
		StrokeWidth:       1.6,
		StrokeOpacity:     1.0,
		StrokeDashArray:   "5 4",
	}

	label := rel.Name
	if rel.Type != nil && rel.Type.Name != "" {
		label = "«" + rel.Type.Name + "»"
	}
	link.TextAtArrowEnd = append(link.TextAtArrowEnd, &svg.LinkAnchoredText{
		Name:            rel.Name + "-label",
		Content:         label,
		X_Offset:        10,
		Y_Offset:        -10,
		FontSize:        "11px",
		Color:           "#334155",
		FillOpacity:     1.0,
		Stroke:          "#334155",
		StrokeWidth:     0.2,
		StrokeOpacity:   1.0,
		LinkAnchorType:  svg.LINK_RIGHT_OR_BOTTOM,
	})

	syncLinkPresentation(rsh, link)

	link.OnSelect = func() {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(rel, "SpecRelation")
		}
		fillUpShapeAppearanceForm(stager, rsh)
		stager.stage.CommitWithSuspendedCallbacks()
	}
	link.OnChange = func(updatedLink *svg.Link) {
		rsh.SetStartRatio(updatedLink.StartRatio)
		rsh.SetEndRatio(updatedLink.EndRatio)
		rsh.SetCornerOffsetRatio(updatedLink.CornerOffsetRatio)
		rsh.SetStartOrientation(OrientationType(updatedLink.StartOrientation))
		rsh.SetEndOrientation(OrientationType(updatedLink.EndOrientation))
		stager.stage.Commit()
	}

	layer.Links = append(layer.Links, link)
	return link
}

func wrapSvgCardText(text string, maxChars int, maxLines int) []string {
	if maxChars < 16 {
		maxChars = 16
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := ""
	for _, w := range words {
		if cur == "" {
			cur = w
			continue
		}
		if len(cur)+1+len(w) <= maxChars {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			if len(lines) >= maxLines {
				lines[len(lines)-1] += "..."
				return lines
			}
			cur = w
		}
	}
	if cur != "" && len(lines) < maxLines {
		lines = append(lines, cur)
	}
	return lines
}

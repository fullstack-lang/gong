package models

import (
	"fmt"
	"strings"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	stager.svgStage.Reset()
	stager.map_SvgRect_Target = make(map[*svg.Rect]any)

	activeDiag := stager.getCurrentDiagram()
	stager.diagramMmp = activeDiag

	svgObj := &svg.SVG{
		Name:       "Capture-Book MMP Correspondence Diagram",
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

	// 1. Center correspondence boxes
	contentRects := make(map[*ContentCorrespondence]*svg.Rect)
	for _, sh := range activeDiag.ContentCorrespondence_Shapes {
		if sh == nil || sh.ContentCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		c := sh.ContentCorrespondence
		rect := stager.buildContentCorrespondenceSvgRect(activeDiag, sh, nodesLayer)
		contentRects[c] = rect
		stager.map_SvgRect_Target[rect] = c
	}

	diagCorrRects := make(map[*DiagramCorrespondence]*svg.Rect)
	for _, sh := range activeDiag.DiagramCorrespondence_Shapes {
		if sh == nil || sh.DiagramCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		d := sh.DiagramCorrespondence
		rect := stager.buildDiagramCorrespondenceSvgRect(activeDiag, sh, nodesLayer)
		diagCorrRects[d] = rect
		stager.map_SvgRect_Target[rect] = d
	}

	// 2. Concrete movable Capture & Book endpoint shapes
	endpointRects := make(map[any]*svg.Rect)

	isCapStaged := func(inst capture.GongstructIF) bool {
		return stager.stage.CaptureStage == nil || stager.stage.CaptureStage.IsStaged(inst)
	}
	isBookStaged := func(inst book.GongstructIF) bool {
		return stager.stage.BookStage == nil || stager.stage.BookStage.IsStaged(inst)
	}

	activeLang := LANG_EN
	if stager.stage != nil {
		activeLang = stager.stage.ActiveLanguage()
	}

	for _, sh := range activeDiag.CaptureConceptSet_Shapes {
		if sh == nil || sh.CaptureConceptSet == nil || sh.GetIsHidden() || !stager.stage.IsStaged(sh.CaptureConceptSet) {
			continue
		}
		cs := sh.CaptureConceptSet
		badge, fill, stroke, sub := conceptSetVisualStyle(cs.Kind, stager.stage.CaptureStage, activeLang)
		rect := buildEndpointShapeRect(stager, activeDiag, sh, badge, cs.Name, sub, fill, stroke, cs, "CaptureConceptSet", nodesLayer)
		endpointRects[cs] = rect
		stager.map_SvgRect_Target[rect] = cs
	}

	for _, sh := range activeDiag.CaptureStakeholder_Shapes {
		if sh == nil || sh.Stakeholder == nil || sh.GetIsHidden() || !isCapStaged(sh.Stakeholder) {
			continue
		}
		x := sh.Stakeholder
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Stakeholder", x.Name, x.IDAirbus, "#FFFBEB", "#D97706", x, "Stakeholder", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureConcern_Shapes {
		if sh == nil || sh.Concern == nil || sh.GetIsHidden() || !isCapStaged(sh.Concern) {
			continue
		}
		x := sh.Concern
		sub := ""
		if x.IDAirbus != "" {
			sub = x.IDAirbus + " · " + string(x.Priority)
		} else if x.Priority != "" {
			sub = "Priority: " + string(x.Priority)
		}
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Concern", x.Name, sub, "#FEF2F2", "#DC2626", x, "Concern", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureDeliverable_Shapes {
		if sh == nil || sh.Deliverable == nil || sh.GetIsHidden() || !isCapStaged(sh.Deliverable) {
			continue
		}
		x := sh.Deliverable
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Deliverable", x.Name, "", "#FAF5FF", "#9333EA", x, "Deliverable", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureRequirement_Shapes {
		if sh == nil || sh.Requirement == nil || sh.GetIsHidden() || !isCapStaged(sh.Requirement) {
			continue
		}
		x := sh.Requirement
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Requirement", x.Name, "", "#F0FDF4", "#16A34A", x, "Requirement", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureView_Shapes {
		if sh == nil || sh.View == nil || sh.GetIsHidden() || !isCapStaged(sh.View) {
			continue
		}
		x := sh.View
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture View", x.Name, "", "#EFF6FF", "#2563EB", x, "View", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureConcept_Shapes {
		if sh == nil || sh.Concept == nil || sh.GetIsHidden() || !isCapStaged(sh.Concept) {
			continue
		}
		x := sh.Concept
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Concept", x.Name, "", "#ECFEFF", "#0891B2", x, "Concept", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureNote_Shapes {
		if sh == nil || sh.Note == nil || sh.GetIsHidden() || !isCapStaged(sh.Note) {
			continue
		}
		x := sh.Note
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Note", x.Name, "", "#FEFCE8", "#CA8A04", x, "Note", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.CaptureDiagram_Shapes {
		if sh == nil || sh.Diagram == nil || sh.GetIsHidden() || !isCapStaged(sh.Diagram) {
			continue
		}
		x := sh.Diagram
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Capture Diagram (SVG)", x.Name, "", "#E0E7FF", "#4338CA", x, "Diagram", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.BookTargetBook_Shapes {
		if sh == nil || sh.Book == nil || sh.GetIsHidden() || !isBookStaged(sh.Book) {
			continue
		}
		x := sh.Book
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Book", x.Name, x.Subtitle, "#EFF6FF", "#1D4ED8", x, "Book", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.BookTargetChapter_Shapes {
		if sh == nil || sh.Chapter == nil || sh.GetIsHidden() || !isBookStaged(sh.Chapter) {
			continue
		}
		x := sh.Chapter
		title := x.Name
		if x.GetComputedPrefix() != "" {
			title = x.GetComputedPrefix() + " " + x.Name
		}
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Book Chapter", title, "", "#F8FAFC", "#334155", x, "Chapter", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.BookTargetParagraph_Shapes {
		if sh == nil || sh.Paragraph == nil || sh.GetIsHidden() || !isBookStaged(sh.Paragraph) {
			continue
		}
		x := sh.Paragraph
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Book Paragraph", x.Name, string(x.Style), "#FFFBEB", "#B45309", x, "Paragraph", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	for _, sh := range activeDiag.BookTargetImage_Shapes {
		if sh == nil || sh.Image == nil || sh.GetIsHidden() || !isBookStaged(sh.Image) {
			continue
		}
		x := sh.Image
		rect := buildEndpointShapeRect(stager, activeDiag, sh, "Book Figure ("+string(x.Format)+")", x.Name, x.Caption, "#ECFDF5", "#047857", x, "Image", nodesLayer)
		endpointRects[x] = rect
		stager.map_SvgRect_Target[rect] = x
	}

	// 3. Connect center correspondence cards -> Capture and Book endpoint cards
	// (arrows always originate FROM the correspondence TO its Capture and Book targets)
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
			midX := (endRect.X + endRect.Width + startRect.X) / 2.0
			if startRect.Width > 0 {
				cornerOffsetRatio = (midX - startRect.X) / startRect.Width
			}
		} else if endRect.X >= startRect.X+startRect.Width {
			midX := (startRect.X + startRect.Width + endRect.X) / 2.0
			if startRect.Width > 0 {
				cornerOffsetRatio = (midX - startRect.X) / startRect.Width
			}
		} else {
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
			Name:              fmt.Sprintf("mmp-link-%d-%s-to-%s", linkSeq, startRect.Name, endRect.Name),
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

	for _, sh := range activeDiag.ContentCorrespondence_Shapes {
		if sh == nil || sh.ContentCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		c := sh.ContentCorrespondence
		center := contentRects[c]
		for _, cs := range c.CaptureConceptSets {
			addOrthogonalLink(center, endpointRects[cs], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureStakeholders {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureConcerns {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureDeliverables {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureRequirements {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureViews {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureConcepts {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.CaptureNotes {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.TargetBooks {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.TargetChapters {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
		for _, x := range c.TargetParagraphs {
			addOrthogonalLink(center, endpointRects[x], "#4F46E5", "5 4")
		}
	}

	for _, sh := range activeDiag.DiagramCorrespondence_Shapes {
		if sh == nil || sh.DiagramCorrespondence == nil || sh.GetIsHidden() {
			continue
		}
		d := sh.DiagramCorrespondence
		center := diagCorrRects[d]
		for _, cs := range d.CaptureConceptSets {
			addOrthogonalLink(center, endpointRects[cs], "#059669", "4 3")
		}
		for _, x := range d.CaptureDiagrams {
			addOrthogonalLink(center, endpointRects[x], "#059669", "4 3")
		}
		for _, x := range d.TargetImages {
			addOrthogonalLink(center, endpointRects[x], "#059669", "4 3")
		}
		for _, x := range d.TargetChapters {
			addOrthogonalLink(center, endpointRects[x], "#059669", "4 3")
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
	isFR := stager.stage != nil && stager.stage.ActiveLanguage() == LANG_FR
	capColTitle := "CAPTURE NEEDS (Stakeholders, Concerns, Views, Diagrams)"
	pivColTitle := "MMP CORRESPONDENCES (Content & Diagram Inclusions)"
	bkColTitle := "BOOK PUBLICATION (Books, Chapters, Paragraphs, Figures)"
	if isFR {
		capColTitle = "BESOINS CAPTURE (Parties prenantes, Préoccupations, Points de vue)"
		pivColTitle = "CORRESPONDANCES PMM (Inclusions Contenu & Diagrammes)"
		bkColTitle = "PUBLICATION BOOK (Livres, Chapitres, Paragraphes, Figures)"
	}
	cols := []swimCol{
		{
			name:  "col-capture",
			title: capColTitle,
			x:     32,
			w:     318,
			fill:  "#F1F5F9",
			color: "#334155",
		},
		{
			name:  "col-pivot",
			title: pivColTitle,
			x:     430,
			w:     420,
			fill:  "#EEF2FF",
			color: "#3730A3",
		},
		{
			name:  "col-book",
			title: bkColTitle,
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

		approxTextW := float64(len(col.title)) * 6.0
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

func (stager *Stager) buildContentCorrespondenceSvgRect(
	diag *DiagramMmp,
	sh *ContentCorrespondenceShape,
	layer *svg.Layer,
) *svg.Rect {
	c := sh.ContentCorrespondence
	role := string(c.Role)
	if role == "" {
		role = string(ROLE_ADDRESSES)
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

	header := fmt.Sprintf("«%s» %s", role, c.Name)
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           c.Name + "-header",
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

	bodyText := strings.TrimSpace(c.Rationale)
	if bodyText == "" {
		bodyText = fmt.Sprintf("%s ⇄ %s", c.GetSourceCounterpartLabel(), c.GetBookCounterpartLabel())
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

func (stager *Stager) buildDiagramCorrespondenceSvgRect(
	diag *DiagramMmp,
	sh *DiagramCorrespondenceShape,
	layer *svg.Layer,
) *svg.Rect {
	d := sh.DiagramCorrespondence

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
		OnSelect:      onSelectRectShape(stager, d, sh),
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

	header := fmt.Sprintf("«SVG Figure» %s", d.Name)
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           d.Name + "-header",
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

	bodyText := strings.TrimSpace(d.CaptionOverride)
	if bodyText == "" {
		bodyText = fmt.Sprintf("%s ⇄ %s", d.GetSourceCounterpartLabel(), d.GetBookCounterpartLabel())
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
		Name:           d.Name + "-body",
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
	diag *DiagramMmp,
	sh CT,
	badge, title, subtitle string,
	fillColor, strokeColor string,
	targetInst any,
	targetTypeName string,
	layer *svg.Layer,
) *svg.Rect {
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

	maxChars := int((sh.GetWidth() - 20) / 7.0)
	if maxChars < 16 {
		maxChars = 16
	}
	mainLabel := strings.TrimSpace(title)
	if strings.TrimSpace(subtitle) != "" {
		mainLabel += "\n" + strings.TrimSpace(subtitle)
	}
	wrapped := strutils.WrapStringPreservingNewlines(mainLabel, maxChars)
	lines := strings.Split(wrapped, "\n")
	if len(lines) > 2 {
		lines = append(lines[:1], lines[1]+"...")
	}

	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           rectName + "-title",
		Content:        strings.Join(lines, "\n"),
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

func conceptSetInstanceCount(kind CaptureConceptKind, capStage *capture.Stage) int {
	if capStage == nil {
		return 0
	}
	switch kind {
	case CONCEPT_STAKEHOLDERS:
		return len(capStage.GetInstancesByOrder[*capture.Stakeholder]())
	case CONCEPT_CONCERNS:
		return len(capStage.GetInstancesByOrder[*capture.Concern]())
	case CONCEPT_DELIVERABLES:
		return len(capStage.GetInstancesByOrder[*capture.Deliverable]())
	case CONCEPT_VIEWS:
		return len(capStage.GetInstancesByOrder[*capture.View]())
	case CONCEPT_CONCEPTS:
		return len(capStage.GetInstancesByOrder[*capture.Concept]())
	case CONCEPT_REQUIREMENTS:
		return len(capStage.GetInstancesByOrder[*capture.Requirement]())
	case CONCEPT_NOTES:
		return len(capStage.GetInstancesByOrder[*capture.Note]())
	case CONCEPT_DIAGRAMS:
		return len(capStage.GetInstancesByOrder[*capture.Diagram]())
	default:
		return 0
	}
}

func conceptSetVisualStyle(kind CaptureConceptKind, capStage *capture.Stage, lang MmpLanguage) (badge, fill, stroke, subtitle string) {
	n := conceptSetInstanceCount(kind, capStage)
	isFR := lang == LANG_FR
	switch kind {
	case CONCEPT_STAKEHOLDERS:
		if isFR {
			return "Ensemble Capture", "#FFFBEB", "#D97706", fmt.Sprintf("%d partie(s) prenante(s)", n)
		}
		return "Capture Concept Set", "#FFFBEB", "#D97706", fmt.Sprintf("%d stakeholder(s)", n)
	case CONCEPT_CONCERNS:
		if isFR {
			return "Ensemble Capture", "#FEF2F2", "#DC2626", fmt.Sprintf("%d préoccupation(s)", n)
		}
		return "Capture Concept Set", "#FEF2F2", "#DC2626", fmt.Sprintf("%d concern(s)", n)
	case CONCEPT_DELIVERABLES:
		if isFR {
			return "Ensemble Capture", "#FAF5FF", "#9333EA", fmt.Sprintf("%d livrable(s)", n)
		}
		return "Capture Concept Set", "#FAF5FF", "#9333EA", fmt.Sprintf("%d deliverable(s)", n)
	case CONCEPT_REQUIREMENTS:
		if isFR {
			return "Ensemble Capture", "#F0FDF4", "#16A34A", fmt.Sprintf("%d exigence(s)", n)
		}
		return "Capture Concept Set", "#F0FDF4", "#16A34A", fmt.Sprintf("%d requirement(s)", n)
	case CONCEPT_VIEWS:
		if isFR {
			return "Ensemble Capture", "#EFF6FF", "#2563EB", fmt.Sprintf("%d point(s) de vue", n)
		}
		return "Capture Concept Set", "#EFF6FF", "#2563EB", fmt.Sprintf("%d view(s)", n)
	case CONCEPT_CONCEPTS:
		if isFR {
			return "Ensemble Capture", "#ECFEFF", "#0891B2", fmt.Sprintf("%d concept(s)", n)
		}
		return "Capture Concept Set", "#ECFEFF", "#0891B2", fmt.Sprintf("%d concept(s)", n)
	case CONCEPT_NOTES:
		if isFR {
			return "Ensemble Capture", "#FEFCE8", "#CA8A04", fmt.Sprintf("%d note(s)", n)
		}
		return "Capture Concept Set", "#FEFCE8", "#CA8A04", fmt.Sprintf("%d note(s)", n)
	case CONCEPT_DIAGRAMS:
		if isFR {
			return "Ensemble Capture (SVG)", "#E0E7FF", "#4338CA", fmt.Sprintf("%d diagramme(s)", n)
		}
		return "Capture Concept Set (SVG)", "#E0E7FF", "#4338CA", fmt.Sprintf("%d diagram(s)", n)
	default:
		if isFR {
			return "Ensemble Capture", "#F8FAFC", "#475569", fmt.Sprintf("%d élément(s)", n)
		}
		return "Capture Concept Set", "#F8FAFC", "#475569", fmt.Sprintf("%d element(s)", n)
	}
}

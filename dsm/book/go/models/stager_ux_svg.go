package models

import (
	"fmt"
	"strings"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func formatSourceHooks(sources []IF_to_source) string {
	if len(sources) == 0 {
		return ""
	}
	var labels []string
	for _, s := range sources {
		if s == nil {
			continue
		}
		lbl := strings.TrimSpace(s.GetSourceCounterpartLabel())
		if lbl == "" {
			lbl = strings.TrimSpace(s.GetName())
		}
		if lbl != "" {
			labels = append(labels, lbl)
		}
	}
	if len(labels) == 0 {
		return ""
	}
	return "⇄ " + strings.Join(labels, ", ")
}

func (stager *Stager) svg() {
	stager.svgStage.Reset()

	activeDiag := stager.getCurrentDiagram()
	stager.diagramBook = activeDiag

	svgObj := &svg.SVG{
		Name:       "Book Structure Diagram",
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
		canvasW = 1240
	}
	canvasH := activeDiag.Height
	if canvasH <= 0 {
		canvasH = 820
	}
	svgObj.OverrideWidth = true
	svgObj.OverriddenWidth = canvasW
	svgObj.OverrideHeight = true
	svgObj.OverriddenHeight = canvasH

	linksLayer := &svg.Layer{Name: "CompositionLinks"}
	nodesLayer := &svg.Layer{Name: "BookNodes"}
	svgObj.Layers = append(svgObj.Layers, linksLayer, nodesLayer)

	bookRects := make(map[*Book]*svg.Rect)
	bookShapes := make(map[*Book]*BookShape)
	for _, sh := range activeDiag.Book_Shapes {
		if sh == nil || sh.Book == nil || sh.GetIsHidden() {
			continue
		}
		b := sh.Book
		sub := strings.TrimSpace(b.Subtitle)
		if activeDiag.IsShowPivotCorrespondences {
			if hook := formatSourceHooks(b.IF_to_sources); hook != "" {
				if sub != "" {
					sub += "\n" + hook
				} else {
					sub = hook
				}
			}
		}
		rect := buildBookNodeRect(stager, activeDiag, sh, b, "Book", b.Name, sub, "#EFF6FF", "#1D4ED8", nodesLayer)
		bookRects[b] = rect
		bookShapes[b] = sh
	}

	chapterRects := make(map[*Chapter]*svg.Rect)
	chapterShapes := make(map[*Chapter]*ChapterShape)
	for _, sh := range activeDiag.Chapter_Shapes {
		if sh == nil || sh.Chapter == nil || sh.GetIsHidden() {
			continue
		}
		ch := sh.Chapter
		title := ch.Name
		if activeDiag.IsShowPrefix && ch.GetComputedPrefix() != "" {
			title = ch.GetComputedPrefix() + " " + ch.Name
		}
		sub := strings.TrimSpace(ch.Summary)
		if activeDiag.IsShowPivotCorrespondences {
			if hook := formatSourceHooks(ch.IF_to_sources); hook != "" {
				sub = hook
			}
		}
		rect := buildBookNodeRect(stager, activeDiag, sh, ch, "Chapter", title, sub, "#F8FAFC", "#334155", nodesLayer)
		chapterRects[ch] = rect
		chapterShapes[ch] = sh
	}

	paraRects := make(map[*Paragraph]*svg.Rect)
	paraShapes := make(map[*Paragraph]*ParagraphShape)
	for _, sh := range activeDiag.Paragraph_Shapes {
		if sh == nil || sh.Paragraph == nil || sh.GetIsHidden() {
			continue
		}
		p := sh.Paragraph
		title := p.Name
		if activeDiag.IsShowPrefix && p.GetComputedPrefix() != "" {
			title = p.GetComputedPrefix() + " " + p.Name
		}
		badge := "Paragraph"
		if p.Style != "" && p.Style != PARA_NORMAL {
			badge = "Paragraph · " + string(p.Style)
		}
		sub := strings.TrimSpace(p.MarkdownText)
		if activeDiag.IsShowPivotCorrespondences {
			if hook := formatSourceHooks(p.IF_to_sources); hook != "" {
				sub = hook
			}
		}
		rect := buildBookNodeRect(stager, activeDiag, sh, p, badge, title, sub, "#FFFBEB", "#B45309", nodesLayer)
		paraRects[p] = rect
		paraShapes[p] = sh
	}

	imageRects := make(map[*Image]*svg.Rect)
	for _, sh := range activeDiag.Image_Shapes {
		if sh == nil || sh.Image == nil || sh.GetIsHidden() {
			continue
		}
		img := sh.Image
		title := img.Name
		if activeDiag.IsShowPrefix && img.GetComputedPrefix() != "" {
			title = img.GetComputedPrefix() + ": " + img.Name
		}
		badge := "Image (" + string(img.Format) + ")"
		sub := strings.TrimSpace(img.Caption)
		if activeDiag.IsShowPivotCorrespondences {
			if hook := formatSourceHooks(img.IF_to_sources); hook != "" {
				sub = hook
			}
		}
		rect := buildBookNodeRect(stager, activeDiag, sh, img, badge, title, sub, "#ECFDF5", "#047857", nodesLayer)
		imageRects[img] = rect
	}

	linkIdx := 0
	addCompositionLink := func(parentShape LayoutConcreteType, parentRect, childRect *svg.Rect, stroke, dash string) {
		if parentRect == nil || childRect == nil {
			return
		}
		linkIdx++
		startOrient := svg.ORIENTATION_VERTICAL
		endOrient := svg.ORIENTATION_VERTICAL
		cornerRatio := 1.5

		if parentShape != nil &&
			GetConcreteLayoutDirection(parentShape) == Horizontal &&
			childRect.Y >= parentRect.Y+parentRect.Height &&
			childRect.X >= parentRect.X+parentRect.Width/2.0 {
			startOrient = svg.ORIENTATION_VERTICAL
			endOrient = svg.ORIENTATION_HORIZONTAL
			cornerRatio = 1.5
		} else if childRect.Y >= parentRect.Y+parentRect.Height {
			midY := (parentRect.Y + parentRect.Height + childRect.Y) / 2.0
			if parentRect.Height > 0 {
				cornerRatio = (midY - parentRect.Y) / parentRect.Height
			}
		} else if childRect.X >= parentRect.X+parentRect.Width {
			startOrient = svg.ORIENTATION_HORIZONTAL
			endOrient = svg.ORIENTATION_HORIZONTAL
			midX := (parentRect.X + parentRect.Width + childRect.X) / 2.0
			if parentRect.Width > 0 {
				cornerRatio = (midX - parentRect.X) / parentRect.Width
			}
		}

		linksLayer.Links = append(linksLayer.Links, &svg.Link{
			Name:              fmt.Sprintf("book-link-%d", linkIdx),
			Type:              svg.LINK_TYPE_FLOATING_ORTHOGONAL,
			Start:             parentRect,
			StartOrientation:  startOrient,
			StartRatio:        0.5,
			End:               childRect,
			EndOrientation:    endOrient,
			EndRatio:          0.5,
			CornerOffsetRatio: cornerRatio,
			CornerRadius:      5,
			HasEndArrow:       true,
			EndArrowSize:      7,
			Stroke:            stroke,
			StrokeWidth:       1.5,
			StrokeOpacity:     1.0,
			StrokeDashArray:   dash,
		})
	}

	for _, b := range stager.stage.GetInstancesByOrder[*Book]() {
		bRect := bookRects[b]
		bShape := bookShapes[b]
		for _, ch := range b.Chapters {
			addCompositionLink(bShape, bRect, chapterRects[ch], "#1D4ED8", "")
		}
	}

	for _, ch := range stager.stage.GetInstancesByOrder[*Chapter]() {
		cRect := chapterRects[ch]
		cShape := chapterShapes[ch]
		for _, sub := range ch.SubChapters {
			addCompositionLink(cShape, cRect, chapterRects[sub], "#334155", "")
		}
		for _, p := range ch.Paragraphs {
			addCompositionLink(cShape, cRect, paraRects[p], "#B45309", "4 3")
		}
		for _, img := range ch.Images {
			addCompositionLink(cShape, cRect, imageRects[img], "#047857", "4 3")
		}
	}

	for _, p := range stager.stage.GetInstancesByOrder[*Paragraph]() {
		pRect := paraRects[p]
		pShape := paraShapes[p]
		for _, img := range p.Images {
			addCompositionLink(pShape, pRect, imageRects[img], "#047857", "3 3")
		}
	}

	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}

func (stager *Stager) onUpdateSVG(frontSVG *svg.SVG) {
	if stager.diagramBook != nil && stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(stager.diagramBook, "DiagramBook")
	}
}

func buildBookNodeRect[
	AT AbstractType,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
](
	stager *Stager,
	diag *DiagramBook,
	sh CT,
	elem AT,
	badge, title, subtitle string,
	fillColor, strokeColor string,
	layer *svg.Layer,
) *svg.Rect {
	rect := &svg.Rect{
		Name:          sh.GetName(),
		X:             sh.GetX(),
		Y:             sh.GetY(),
		Width:         sh.GetWidth(),
		Height:        sh.GetHeight(),
		RX:            6,
		Color:         fillColor,
		FillOpacity:   1.0,
		Stroke:        strokeColor,
		StrokeWidth:   1.6,
		StrokeOpacity: 1.0,
		IsSelectable:  true,
		OnSelect:      onSelectRectShape(stager, elem, sh),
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
		Name:           sh.GetName() + "-badge",
		Content:        "«" + badge + "»",
		Color:          strokeColor,
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "10px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       15,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	maxChars := int((sh.GetWidth() - 20) / 7.0)
	if maxChars < 16 {
		maxChars = 16
	}
	titleWrapped := strutils.WrapStringPreservingNewlines(strings.TrimSpace(title), maxChars)
	titleLines := strings.Split(titleWrapped, "\n")
	if len(titleLines) > 2 {
		titleLines = append(titleLines[:1], titleLines[1]+"...")
	}

	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           sh.GetName() + "-title",
		Content:        strings.Join(titleLines, "\n"),
		Color:          "#0F172A",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "12px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       33,
		RectAnchorType: svg.RECT_TOP,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})

	if strings.TrimSpace(subtitle) != "" {
		subWrapped := strutils.WrapStringPreservingNewlines(strings.TrimSpace(subtitle), maxChars)
		subLines := strings.Split(subWrapped, "\n")
		if len(subLines) > 2 {
			subLines = append(subLines[:1], subLines[1]+"...")
		}
		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
			Name:           sh.GetName() + "-sub",
			Content:        strings.Join(subLines, "\n"),
			Color:          "#475569",
			FillOpacity:    1.0,
			StrokeWidth:    0,
			StrokeOpacity:  1.0,
			FontSize:       "10px",
			X_Offset:       0,
			Y_Offset:       54,
			RectAnchorType: svg.RECT_TOP,
			TextAnchorType: svg.TEXT_ANCHOR_CENTER,
		})
	}

	syncRectPresentation(sh, rect)
	layer.Rects = append(layer.Rects, rect)
	return rect
}

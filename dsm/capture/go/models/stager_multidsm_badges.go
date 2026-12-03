package models

import (
	"fmt"
	"strings"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func formatBookCorrespondenceHooks(corrs []IF_to_book_correspondence) string {
	if len(corrs) == 0 {
		return ""
	}
	var labels []string
	for _, c := range corrs {
		if c == nil {
			continue
		}
		lbl := strings.TrimSpace(c.GetBookCounterpartLabel())
		if lbl == "" {
			lbl = strings.TrimSpace(c.GetName())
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

func appendBadgeToCaptureRect(rect *svg.Rect, corrs []IF_to_book_correspondence) {
	if rect == nil || len(corrs) == 0 {
		return
	}
	hook := formatBookCorrespondenceHooks(corrs)
	if hook == "" {
		return
	}
	rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, &svg.RectAnchoredText{
		Name:           rect.Name + "-book-corr-badge",
		Content:        hook,
		Color:          "#1D4ED8",
		FillOpacity:    1.0,
		StrokeWidth:    0,
		StrokeOpacity:  1.0,
		FontSize:       "10px",
		FontWeight:     "bold",
		X_Offset:       0,
		Y_Offset:       -6,
		RectAnchorType: svg.RECT_BOTTOM,
		TextAnchorType: svg.TEXT_ANCHOR_CENTER,
	})
}

func (stager *Stager) appendBookCorrespondenceBadges(diagram *Diagram) {
	if diagram == nil || !diagram.IsShowPivotCorrespondences {
		return
	}
	for d, rect := range diagram.map_Deliverable_Rect {
		if d != nil {
			appendBadgeToCaptureRect(rect, d.IF_to_book_correspondences)
		}
	}
	for c, rect := range diagram.map_Task_Rect {
		if c != nil {
			appendBadgeToCaptureRect(rect, c.IF_to_book_correspondences)
		}
	}
	for s, rect := range diagram.map_Stakeholder_Rect {
		if s != nil {
			appendBadgeToCaptureRect(rect, s.IF_to_book_correspondences)
		}
	}
	for r, rect := range diagram.map_Requirement_Rect {
		if r != nil {
			appendBadgeToCaptureRect(rect, r.IF_to_book_correspondences)
		}
	}
	for v, rect := range diagram.map_View_Rect {
		if v != nil {
			appendBadgeToCaptureRect(rect, v.IF_to_book_correspondences)
		}
	}
	for cpt, rect := range diagram.map_Concept_Rect {
		if cpt != nil {
			appendBadgeToCaptureRect(rect, cpt.IF_to_book_correspondences)
		}
	}
	for n, rect := range diagram.map_Note_Rect {
		if n != nil {
			appendBadgeToCaptureRect(rect, n.IF_to_book_correspondences)
		}
	}
}

// RenderDiagramSVGString renders a Capture Diagram into a standalone SVG string
// without mutating the interactive svgObject or selected diagram on the Stager.
func (stager *Stager) RenderDiagramSVGString(diagram *Diagram) string {
	if stager == nil || diagram == nil {
		return ""
	}
	prevSvg := stager.svgObject
	prevDiag := stager.diagram

	svgObj := stager.generateSvgObject(diagram)

	stager.svgObject = prevSvg
	stager.diagram = prevDiag

	if svgObj == nil {
		return ""
	}
	svgString, maxX, maxY := svgObj.GenerateString()
	if maxX > 0 {
		svgString = strings.Replace(svgString, `width="100%"`, fmt.Sprintf(`width="%.0f"`, maxX), 1)
	}
	if maxY > 0 {
		svgString = strings.Replace(svgString, `height="100%"`, fmt.Sprintf(`height="%.0f"`, maxY), 1)
	}
	return svgString
}

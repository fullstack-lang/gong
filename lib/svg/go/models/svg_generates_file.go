package models

import (

	// For escaping text and attribute values
	"fmt"
	"math"
	"strconv"
	"strings"
)

func updateMaxx(maxX_, maxY_ float64, maxX, maxY *float64) {
	if maxX_ > *maxX {
		*maxX = maxX_
	}
	if maxY_ > *maxY {
		*maxY = maxY_
	}
}

// the generated svg wifth and Heigth are computed
// but some edge case are not taken into accound (rectAnchoredText & Path)
// therefore, we add some margin
const extraMargin = 10

// GenerateString generates the raw SVG string that represents the content of the SVG object.
// It returns the generated SVG string, as well as the maximum X and Y coordinates (maxX, maxY)
// of the bounding box containing all the SVG elements, which can be used to properly size the SVG viewport.
func (svg *SVG) GenerateString() (result string, maxX, maxY float64) {
	var sb strings.Builder

	maxX_string_to_be_replaced := "__gong__maxX_string_to_be_replaced"
	maxY_string_to_be_replaced := "__gong__maxY_string_to_be_replaced"

	sb.WriteString(
		fmt.Sprintf(`
<svg xmlns="http://www.w3.org/2000/svg" width="100%%" height="100%%" viewBox="-10 -10 %s %s">
`,
			maxX_string_to_be_replaced,
			maxY_string_to_be_replaced))
	sb.WriteString("<style>text { font-family: Roboto, Arial, sans-serif !important; }</style>")

	for _, layer := range svg.Layers {
		// Rects
		for _, rect := range layer.Rects {

			maxX_, maxY_ := rect.WriteSVG(&sb)
			updateMaxx(maxX_, maxY_, &maxX, &maxY)
		}

		for _, link := range layer.Links {
			if link.Start == nil || link.End == nil {
				continue
			}

			var segments []Segment
			if link.Type == LINK_TYPE_LINE_WITH_CONTROL_POINTS {
				segments = generateSegmentsWithControlPoints(link)
			} else {
				segments = link.generateSegments()
			}

			for idx, segment := range segments {
				maxX_, maxY_ := segment.WriteSVG(&sb, link)
				updateMaxx(maxX_, maxY_, &maxX, &maxY)

				// draw the end arrow
				if (segment.Type == EndSegment || idx == len(segments)-1) && link.HasEndArrow {
					link.WriteSVGEndArrow(&sb, &segment)
				}

				// draw the start arrow (yes, that's strange, why start and end ?)
				if (segment.Type == StartSegment || idx == 0) && link.HasStartArrow {
					swapedSegment := swapSegment(segment)
					link.WriteSVGEndArrow(&sb, &swapedSegment)
				}

				// draw arcs between segment
				if idx < len(segments)-1 {
					link.WriteSVGArcPath(&sb, &segment, &segments[idx+1])
				}

				// draw the text at the end of the link
				if segment.Type == EndSegment || idx == len(segments)-1 {
					for _, linkAnchoredPath := range link.PathAtArrowEnd {
						maxX_, maxY_ := linkAnchoredPath.WriteSVG(&sb, link, &segment)
						updateMaxx(maxX_, maxY_, &maxX, &maxY)
					}
					for _, linkAnchoredText := range link.TextAtArrowEnd {
						linkAnchoredText.WriteSVG(&sb, link, &segment)
					}
				}

				if segment.Type == StartSegment || idx == 0 {
					for _, linkAnchoredPath := range link.PathAtArrowStart {
						maxX_, maxY_ := linkAnchoredPath.WriteSVG(&sb, link, &segment)
						updateMaxx(maxX_, maxY_, &maxX, &maxY)
					}
					for _, linkAnchoredPath := range link.PathAtCorner {
						maxX_, maxY_ := linkAnchoredPath.WriteSVGCorner(&sb, link, segments)
						updateMaxx(maxX_, maxY_, &maxX, &maxY)
					}
					for _, linkAnchoredText := range link.TextAtArrowStart {
						linkAnchoredText.WriteSVG(&sb, link, &segment)
					}
					for _, linkAnchoredText := range link.TextAtCorner {
						linkAnchoredText.WriteSVGCorner(&sb, link, segments)
					}
				}
			}

			_ = segments
		}

		/*
			// Circles
			for _, circle := range layer.Circles {
				circlePresentation := circle.Presentation
				sb.WriteString(fmt.Sprintf(`  <circle cx="%s" cy="%s" r="%s"`,
					formatFloat(circle.CX), formatFloat(circle.CY), formatFloat(circle.Radius)))
				appendPresentationAttributes(&sb, &circlePresentation, true)
				sb.WriteString(" />\n")
			}

			// Lines
			for _, line := range layer.Lines {
				linePresentation := line.Presentation
				if linePresentation.Stroke == "" {
					linePresentation.Stroke = "black"
				}
				if linePresentation.StrokeWidth == 0 && (linePresentation.Stroke != "" && strings.ToLower(linePresentation.Stroke) != "none") {
					linePresentation.StrokeWidth = 1
				}
				sb.WriteString(fmt.Sprintf(`  <line x1="%s" y1="%s" x2="%s" y2="%s"`,
					formatFloat(line.X1), formatFloat(line.Y1), formatFloat(line.X2), formatFloat(line.Y2)))
				appendPresentationAttributes(&sb, &linePresentation, false)
				sb.WriteString(" />\n")
			}

			// Ellipses
			for _, ellipse := range layer.Ellipses {
				ellipsePresentation := ellipse.Presentation
				sb.WriteString(fmt.Sprintf(`  <ellipse cx="%s" cy="%s" rx="%s" ry="%s"`,
					formatFloat(ellipse.CX), formatFloat(ellipse.CY), formatFloat(ellipse.RX), formatFloat(ellipse.RY)))
				appendPresentationAttributes(&sb, &ellipsePresentation, true)
				sb.WriteString(" />\n")
			}

			// Paths (general paths, not links or arrows)
			for _, pathElement := range layer.Paths {
				sb.WriteString(fmt.Sprintf(`  <path d="%s"`, html.EscapeString(pathElement.Definition)))
				appendPresentationAttributes(&sb, &pathElement.Presentation, true)
				sb.WriteString(" />\n")
			}

			// Polygones
			for _, polygone := range layer.Polygones {
				sb.WriteString(fmt.Sprintf(`  <polygon points="%s"`, html.EscapeString(polygone.Points)))
				appendPresentationAttributes(&sb, &polygone.Presentation, true)
				sb.WriteString(" />\n")
			}

			// Polylines
			for _, polyline := range layer.Polylines {
				polylinePresentation := polyline.Presentation
				sb.WriteString(fmt.Sprintf(`  <polyline points="%s"`, html.EscapeString(polyline.Points)))
				appendPresentationAttributes(&sb, &polylinePresentation, true)
				sb.WriteString(" />\n")
			}

			// Texts (general texts, not anchored to rects or links)
			for _, text := range layer.Texts {
				// models.Text has FontSize (string) and FontWeight (string). No FontStyle, No TextAnchorType.
				fontSize := text.FontSize // This is a string
				if fontSize != "" {
					// Check if it's a plain number string, if so, append "px"
					if _, errConv := strconv.Atoi(fontSize); errConv == nil {
						fontSize += "px"
					}
				}
				generateTextElement(&sb, text.Content, text.X, text.Y, fontSize, text.FontWeight, "", "", &text.Presentation)
			}

			// Links
			for _, link := range layer.Links {
				if link.Start == nil || link.End == nil {
					continue
				}

				var segments []Segment
				var pathData strings.Builder

				if link.IsBezierCurve {
					startX, startY := getAnchorPoint(link.Start, link.StartAnchorType, link.StartOrientation, link.StartRatio)
					endX, endY := getAnchorPoint(link.End, link.EndAnchorType, link.EndOrientation, link.EndRatio)
					segments = []Segment{
						{StartPoint: createPoint(startX, startY), EndPoint: createPoint(endX, endY)},
					}

					pathData.WriteString(fmt.Sprintf("M %s %s", formatFloat(startX), formatFloat(startY)))
					if len(link.ControlPoints) == 2 {
						cp1, cp2 := link.ControlPoints[0], link.ControlPoints[1]
						pathData.WriteString(fmt.Sprintf(" C %s %s, %s %s, %s %s",
							formatFloat(cp1.X), formatFloat(cp1.Y), formatFloat(cp2.X), formatFloat(cp2.Y), formatFloat(endX), formatFloat(endY)))
					} else if len(link.ControlPoints) == 1 {
						cp1 := link.ControlPoints[0]
						pathData.WriteString(fmt.Sprintf(" Q %s %s, %s %s", formatFloat(cp1.X), formatFloat(cp1.Y), formatFloat(endX), formatFloat(endY)))
					} else {
						pathData.WriteString(fmt.Sprintf(" L %s %s", formatFloat(endX), formatFloat(endY)))
					}
				} else {
					segments = generateSegments(link)
					if len(segments) == 0 {
						continue
					}
					pathData.WriteString(fmt.Sprintf("M %s %s", formatFloat(segments[0].StartPoint.X), formatFloat(segments[0].StartPoint.Y)))
					for _, seg := range segments {
						pathData.WriteString(fmt.Sprintf(" L %s %s", formatFloat(seg.EndPoint.X), formatFloat(seg.EndPoint.Y)))
					}
				}

				sb.WriteString(fmt.Sprintf(`  <path d="%s"`, pathData.String()))
				customLinkPresentation := link.Presentation
				if customLinkPresentation.Stroke == "" {
					customLinkPresentation.Stroke = "black"
				}
				if customLinkPresentation.StrokeWidth == 0 && (customLinkPresentation.Stroke != "" && strings.ToLower(customLinkPresentation.Stroke) != "none") {
					customLinkPresentation.StrokeWidth = 1
				}
				appendPresentationAttributes(&sb, &customLinkPresentation, false)
				sb.WriteString(" />\n")

				if len(segments) > 0 {
					if link.HasStartArrow && link.StartArrowSize > 0 {
						arrowPathDataStart := generateArrowPath(link, segments[0], link.StartArrowSize, true)
						if arrowPathDataStart != "" {
							sb.WriteString(fmt.Sprintf(`  <path d="%s"`, arrowPathDataStart))
							appendPresentationAttributes(&sb, &customLinkPresentation, false)
							sb.WriteString(" />\n")
						}
					}

					if link.HasEndArrow && link.EndArrowSize > 0 {
						arrowPathDataEnd := generateArrowPath(link, segments[len(segments)-1], link.EndArrowSize, false)
						if arrowPathDataEnd != "" {
							sb.WriteString(fmt.Sprintf(`  <path d="%s"`, arrowPathDataEnd))
							appendPresentationAttributes(&sb, &customLinkPresentation, false)
							sb.WriteString(" />\n")
						}
					}
				}

				if len(segments) > 0 {
					firstSegment := segments[0]
					anchorXStart := firstSegment.StartPoint.X
					anchorYStart := firstSegment.StartPoint.Y
					for _, anchoredText := range link.TextAtArrowStart { // anchoredText is *LinkAnchoredText
						textX := anchorXStart + anchoredText.X_Offset
						textY := anchorYStart + anchoredText.Y_Offset

						// LinkAnchoredText embeds TextAttributes: FontSize (string), FontWeight (string), FontStyle (string)
						fontSizeStrLAT := anchoredText.FontSize // Use string directly from TextAttributes
						if fontSizeStrLAT != "" {
							// Append "px" if it's a plain number string
							if _, errConv := strconv.Atoi(fontSizeStrLAT); errConv == nil {
								fontSizeStrLAT += "px"
							}
						}
						// LinkAnchoredText does not have TextAnchorType. Default to "middle".
						generateTextElement(&sb, anchoredText.Content, textX, textY,
							fontSizeStrLAT, anchoredText.FontWeight, anchoredText.FontStyle, // FontStyle is available via TextAttributes
							string(TEXT_ANCHOR_CENTER), // Default for link anchored text (models.TEXT_ANCHOR_MIDDLE)
							&anchoredText.Presentation)
					}

					lastSegment := segments[len(segments)-1]
					anchorXEnd := lastSegment.EndPoint.X
					anchorYEnd := lastSegment.EndPoint.Y
					for _, anchoredText := range link.TextAtArrowEnd { // anchoredText is *LinkAnchoredText
						textX := anchorXEnd + anchoredText.X_Offset
						textY := anchorYEnd + anchoredText.Y_Offset

						fontSizeStrLAT := anchoredText.FontSize // Use string directly from TextAttributes
						if fontSizeStrLAT != "" {
							// Append "px" if it's a plain number string
							if _, errConv := strconv.Atoi(fontSizeStrLAT); errConv == nil {
								fontSizeStrLAT += "px"
							}
						}
						generateTextElement(&sb, anchoredText.Content, textX, textY,
							fontSizeStrLAT, anchoredText.FontWeight, anchoredText.FontStyle, // FontStyle is available via TextAttributes
							string(TEXT_ANCHOR_CENTER), // Default for link anchored text (models.TEXT_ANCHOR_CENTER)
							&anchoredText.Presentation)
					}
				}
			}
		*/
	}

	sb.WriteString("</svg>\n")

	result = sb.String()

	maxX += extraMargin
	maxY += extraMargin
	result = strings.ReplaceAll(result, maxX_string_to_be_replaced, fmt.Sprintf("%f", maxX))
	result = strings.ReplaceAll(result, maxY_string_to_be_replaced, fmt.Sprintf("%f", maxY))

	return
}

type RectContext struct {
	Rect    *RectAnchoredRect
	AnchorX float64
	AnchorY float64
	Width   float64
}

type PathContext struct {
	Path    *RectAnchoredPath
	AnchorX float64
	AnchorY float64
}

type TextContext struct {
	Text    *RectAnchoredText
	AnchorX float64
	AnchorY float64
}

// If you still need the simple version for basic use cases:
func getRectAnchorPoint(rect *Rect, anchorType RectAnchorType) (x, y float64) {
	return getRectAnchorPointWithOffset(rect, anchorType, 0, 0)
}

func getRectAnchorPointWithOffset(rect *Rect, anchorType RectAnchorType, xOffset, yOffset float64) (x, y float64) {
	switch anchorType {
	case RECT_TOP_LEFT:
		return rect.X + xOffset, rect.Y + yOffset
	case RECT_TOP:
		return rect.X + rect.Width/2 + xOffset, rect.Y + yOffset
	case RECT_TOP_RIGHT:
		return rect.X + rect.Width + xOffset, rect.Y + yOffset
	case RECT_LEFT, RECT_LEFT_MIDDLE:
		return rect.X + xOffset, rect.Y + rect.Height/2 + yOffset
	case RECT_CENTER:
		return rect.X + rect.Width/2 + xOffset, rect.Y + rect.Height/2 + yOffset
	case RECT_CENTER_MIDDLE:
		return rect.X + rect.Width/2 + xOffset, rect.Y + rect.Height/2 + yOffset
	case RECT_RIGHT:
		return rect.X + rect.Width + xOffset, rect.Y + rect.Height/2 + yOffset
	case RECT_BOTTOM_LEFT:
		return rect.X + xOffset, rect.Y + rect.Height + yOffset
	case RECT_BOTTOM:
		return rect.X + rect.Width/2 + xOffset, rect.Y + rect.Height + yOffset
	case RECT_BOTTOM_RIGHT:
		return rect.X + rect.Width + xOffset, rect.Y + rect.Height + yOffset
	case RECT_BOTTOM_LEFT_LEFT:
		return rect.X - rect.Height + xOffset, rect.Y + rect.Height + yOffset
	case RECT_BOTTOM_BOTTOM_LEFT:
		return rect.X + xOffset, rect.Y + rect.Height + rect.Height + yOffset
	case RECT_BOTTOM_INSIDE_RIGHT:
		return rect.X + rect.Width - xOffset, rect.Y + rect.Height - yOffset
	default:
		return rect.X + rect.Width/2 + xOffset, rect.Y + rect.Height/2 + yOffset
	}
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}

func isPointInside(x, y float64, rect *Rect) bool {
	return x >= rect.X && x <= rect.X+rect.Width && y >= rect.Y && y <= rect.Y+rect.Height
}

func intersectSegmentRectLast(p1X, p1Y, p2X, p2Y float64, rect *Rect) (float64, float64, bool) {
	rX, rY, rW, rH := rect.X, rect.Y, rect.Width, rect.Height
	var tMax float64 = -1.0
	var ix, iy float64
	var ok bool

	checkT := func(t float64, x, y float64) {
		if t >= 0 && t <= 1 {
			if x >= rX-0.001 && x <= rX+rW+0.001 && y >= rY-0.001 && y <= rY+rH+0.001 {
				if t > tMax {
					tMax = t
					ix = x
					iy = y
					ok = true
				}
			}
		}
	}

	if p1X != p2X {
		t1 := (rX - p1X) / (p2X - p1X)
		checkT(t1, rX, p1Y+t1*(p2Y-p1Y))
		t2 := (rX + rW - p1X) / (p2X - p1X)
		checkT(t2, rX+rW, p1Y+t2*(p2Y-p1Y))
	}
	if p1Y != p2Y {
		t1 := (rY - p1Y) / (p2Y - p1Y)
		checkT(t1, p1X+t1*(p2X-p1X), rY)
		t2 := (rY + rH - p1Y) / (p2Y - p1Y)
		checkT(t2, p1X+t2*(p2X-p1X), rY+rH)
	}
	return ix, iy, ok
}

func intersectSegmentRectFirst(p1X, p1Y, p2X, p2Y float64, rect *Rect) (float64, float64, bool) {
	rX, rY, rW, rH := rect.X, rect.Y, rect.Width, rect.Height
	var tMin float64 = 2.0
	var ix, iy float64
	var ok bool

	checkT := func(t float64, x, y float64) {
		if t >= 0 && t <= 1 {
			if x >= rX-0.001 && x <= rX+rW+0.001 && y >= rY-0.001 && y <= rY+rH+0.001 {
				if t < tMin {
					tMin = t
					ix = x
					iy = y
					ok = true
				}
			}
		}
	}

	if p1X != p2X {
		t1 := (rX - p1X) / (p2X - p1X)
		checkT(t1, rX, p1Y+t1*(p2Y-p1Y))
		t2 := (rX + rW - p1X) / (p2X - p1X)
		checkT(t2, rX+rW, p1Y+t2*(p2Y-p1Y))
	}
	if p1Y != p2Y {
		t1 := (rY - p1Y) / (p2Y - p1Y)
		checkT(t1, p1X+t1*(p2X-p1X), rY)
		t2 := (rY + rH - p1Y) / (p2Y - p1Y)
		checkT(t2, p1X+t2*(p2X-p1X), rY+rH)
	}
	return ix, iy, ok
}

func generateSegmentsWithControlPoints(link *Link) []Segment {
	var pts []Point

	startX := link.Start.X + link.Start.Width/2.0
	startY := link.Start.Y + link.Start.Height/2.0
	pts = append(pts, Point{X: startX, Y: startY})

	for _, cp := range link.ControlPoints {
		x := cp.X_Relative
		y := cp.Y_Relative
		if cp.ClosestRect != nil {
			x = cp.ClosestRect.X + cp.X_Relative*cp.ClosestRect.Width
			y = cp.ClosestRect.Y + cp.Y_Relative*cp.ClosestRect.Height
		}
		pts = append(pts, Point{X: x, Y: y})
	}

	endX := link.End.X + link.End.Width/2.0
	endY := link.End.Y + link.End.Height/2.0
	pts = append(pts, Point{X: endX, Y: endY})

	var startIntersect Point
	startIntersectOk := false
	startIdx := 0
	for i := len(pts) - 2; i >= 0; i-- {
		ix, iy, ok := intersectSegmentRectLast(pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y, link.Start)
		if ok {
			startIntersect = Point{X: ix, Y: iy}
			startIdx = i
			startIntersectOk = true
			break
		}
	}

	var endIntersect Point
	endIntersectOk := false
	endIdx := len(pts) - 1
	for i := 0; i < len(pts)-1; i++ {
		ix, iy, ok := intersectSegmentRectFirst(pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y, link.End)
		if ok {
			endIntersect = Point{X: ix, Y: iy}
			endIdx = i + 1
			endIntersectOk = true
			break
		}
	}

	var trimmed []Point
	if startIntersectOk {
		trimmed = append(trimmed, startIntersect)
	} else {
		trimmed = append(trimmed, pts[0])
	}

	for i := startIdx + 1; i < endIdx; i++ {
		trimmed = append(trimmed, pts[i])
	}

	if endIntersectOk {
		trimmed = append(trimmed, endIntersect)
	} else {
		trimmed = append(trimmed, pts[len(pts)-1])
	}

	if len(trimmed) >= 2 {
		if link.StartArrowOffset > 0 {
			dx := trimmed[1].X - trimmed[0].X
			dy := trimmed[1].Y - trimmed[0].Y
			length := math.Sqrt(dx*dx + dy*dy)
			if length > link.StartArrowOffset {
				ratio := link.StartArrowOffset / length
				trimmed[0].X += dx * ratio
				trimmed[0].Y += dy * ratio
			}
		}
		if link.EndArrowOffset > 0 {
			last := len(trimmed) - 1
			dx := trimmed[last].X - trimmed[last-1].X
			dy := trimmed[last].Y - trimmed[last-1].Y
			length := math.Sqrt(dx*dx + dy*dy)
			if length > link.EndArrowOffset {
				ratio := link.EndArrowOffset / length
				trimmed[last].X -= dx * ratio
				trimmed[last].Y -= dy * ratio
			}
		}
	}

	var segments []Segment
	for i := 0; i < len(trimmed)-1; i++ {
		segType := MiddleSegment
		if i == 0 {
			segType = StartSegment
		}
		if i == len(trimmed)-2 {
			segType = EndSegment
		}

		start := trimmed[i]
		end := trimmed[i+1]
		startWithout := start
		endWithout := end

		if link.CornerRadius > 0 {
			dx := end.X - start.X
			dy := end.Y - start.Y
			length := math.Sqrt(dx*dx + dy*dy)

			if length > 0 {
				// pull back start if not first segment
				if i > 0 {
					pullback := math.Min(link.CornerRadius, length/2.0)
					start.X += (dx / length) * pullback
					start.Y += (dy / length) * pullback
				}
				// pull back end if not last segment
				if i < len(trimmed)-2 {
					pullback := math.Min(link.CornerRadius, length/2.0)
					end.X -= (dx / length) * pullback
					end.Y -= (dy / length) * pullback
				}
			}
		}

		segments = append(segments, Segment{
			StartPoint:              start,
			EndPoint:                end,
			StartPointWithoutRadius: startWithout,
			EndPointWithoutRadius:   endWithout,
			Number:                  i,
			Type:                    segType,
		})
	}

	return segments
}

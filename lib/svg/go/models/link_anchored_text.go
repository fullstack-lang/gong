package models

import (
	"fmt"
	"html"
	"strings"
)

type LinkAnchoredText struct {
	Name string

	//gong:text width:300 height:300
	Content string

	// AutomaticLayout is true will have the front compute the
	// X_Offset / Y_Offset of the anchored text
	AutomaticLayout bool
	LinkAnchorType  LinkAnchorType

	// values if AutomaticLayout is false
	X_Offset float64
	Y_Offset float64

	TextAttributes

	Presentation
	Animates []*Animate

	Impl LinkAnchoredTextImplInterface

	OnUpdate func(updatedAnchoredText *LinkAnchoredText)
}

func (linkAnchoredText *LinkAnchoredText) OnAfterUpdate(stage *Stage, _, frontLinkAnchoredText *LinkAnchoredText) {

	if linkAnchoredText.Impl != nil {
		linkAnchoredText.Impl.AnchoredTextUpdated(frontLinkAnchoredText)
	}
	if linkAnchoredText.OnUpdate != nil {
		linkAnchoredText.OnUpdate(frontLinkAnchoredText)
	}
}

func (linkAnchoredText *LinkAnchoredText) WriteSVG(sb *strings.Builder, link *Link, segment *Segment) {

	segmentOfInterest := *segment
	var positionArrowType PositionOnArrowType

	if segmentOfInterest.Type == StartSegment {
		positionArrowType = POSITION_ON_ARROW_START
		segmentOfInterest = swapSegment(segmentOfInterest)
	} else {
		positionArrowType = POSITION_ON_ARROW_END
	}

	lines := strings.Split(linkAnchoredText.Content, "\n")
	x, y := segmentOfInterest.EndPointWithoutRadius.X, segmentOfInterest.EndPointWithoutRadius.Y

	y += linkAnchoredText.auto_Y_offset(link, segment, positionArrowType)
	y += linkAnchoredText.Y_Offset
	x += linkAnchoredText.X_Offset

	var anchorType string
	switch segmentOfInterest.Orientation {
	case ORIENTATION_HORIZONTAL:

		if segmentOfInterest.EndPoint.X > segmentOfInterest.StartPoint.X {
			anchorType = TEXT_ANCHOR_END.ToString()
		} else {
			anchorType = TEXT_ANCHOR_START.ToString()
		}
	case ORIENTATION_VERTICAL:

		if linkAnchoredText.LinkAnchorType == LINK_LEFT_OR_TOP {
			anchorType = TEXT_ANCHOR_END.ToString()
		} else {
			anchorType = TEXT_ANCHOR_START.ToString()
		}
	}
	sb.WriteString(
		fmt.Sprintf(
			`	<text xml:space="preserve"
			x="%s" 
			y="%s" 
			text-anchor="%s"
			font-family="%s"
			font-weight="%s"
			font-style="%s"
			font-size="%s"
			letter-spacing="%s"`,
			formatFloat(x),
			formatFloat(y),
			anchorType,
			html.EscapeString(linkAnchoredText.FontFamily),
			html.EscapeString(linkAnchoredText.FontWeight),
			html.EscapeString(linkAnchoredText.FontStyle),
			html.EscapeString(linkAnchoredText.FontSize),
			html.EscapeString(linkAnchoredText.LetterSpacing),
		))

	linkAnchoredText.Presentation.WriteSVG(sb)
	sb.WriteString(">\n")

	for i, line := range lines {

		// if line is empty, it is not displayed by SVG
		if line == "" {
			line = " "
		}
		escapedLine := html.EscapeString(line)

		if i == 0 {
			// Preserve leading/trailing spaces and make them non-breaking
			sb.WriteString(fmt.Sprintf("		<tspan xml:space=\"preserve\">\u00A0%s\u00A0</tspan>\n", escapedLine))
		} else {
			// Preserve leading/trailing spaces and make them non-breaking
			sb.WriteString(fmt.Sprintf("		<tspan xml:space=\"preserve\" x=\"%s\" dy=\"1em\">\u00A0%s\u00A0</tspan>\n", formatFloat(x), escapedLine))
		}
	}
	sb.WriteString("	</text>\n")
}

func (linkAnchoredText *LinkAnchoredText) auto_Y_offset(
	link *Link,
	segment *Segment,
	positionType PositionOnArrowType) (res float64) {

	offset := 0.0
	offsetSign := 1.0
	oneEm := 19.0 // this is measured from the console log in the front

	if !linkAnchoredText.AutomaticLayout {
		return offset
	}

	var orientation OrientationType
	if positionType == POSITION_ON_ARROW_END {
		orientation = link.EndOrientation
	} else {
		orientation = link.StartOrientation
	}

	if positionType == POSITION_ON_ARROW_START {
		offsetSign = -offsetSign
	}

	if orientation == ORIENTATION_VERTICAL {
		if segment.EndPoint.Y > segment.StartPoint.Y {
			offsetSign = -offsetSign
		}
	} else {
		if positionType == POSITION_ON_ARROW_END {
			offsetSign = -offsetSign
		}
		if linkAnchoredText.LinkAnchorType == LINK_RIGHT_OR_BOTTOM {
			offsetSign = -offsetSign
		}
	}

	if link.HasEndArrow {
		offset += link.EndArrowSize
	}
	if offsetSign == 1 {
		offset += oneEm
	} else {
		offset += oneEm * 0.4
	}

	lines := strings.Split(linkAnchoredText.Content, "\n")

	res = offset*offsetSign + linkAnchoredText.Y_Offset

	if len(lines) > 1 && linkAnchoredText.LinkAnchorType == LINK_LEFT_OR_TOP {
		res -= float64(len(lines)) * oneEm * 0.4
	}

	return
}

func (linkAnchoredText *LinkAnchoredText) WriteSVGCorner(sb *strings.Builder, link *Link, segments []Segment) {

	if len(segments) < 2 {
		return
	}

	segment0 := segments[0]
	segment1 := segments[1]

	var x, y float64
	var anchorType string

	lines := strings.Split(linkAnchoredText.Content, "\n")
	oneEm := 19.0 // this is measured from the console log in the front

	if !linkAnchoredText.AutomaticLayout {
		x = segment0.EndPoint.X + linkAnchoredText.X_Offset
		y = segment0.EndPoint.Y + linkAnchoredText.Y_Offset
		anchorType = TEXT_ANCHOR_START.ToString()
	} else {
		isSeg0Horizontal := segment0.Orientation == ORIENTATION_HORIZONTAL
		isSeg0Vertical := segment0.Orientation == ORIENTATION_VERTICAL

		if isSeg0Horizontal {
			// Segment 1 is vertical: Center the text exactly on the corner's X coordinate
			x = segment0.EndPoint.X
			anchorType = TEXT_ANCHOR_CENTER.ToString()
		} else {
			// Segment 1 is horizontal: Place text opposite to the horizontal direction
			dirX := segment1.EndPoint.X - segment1.StartPoint.X
			signX := 1.0
			if dirX < 0 {
				signX = -1.0
			}
			paddingX := 12.0
			x = segment0.EndPoint.X - signX*paddingX

			if dirX >= 0 {
				anchorType = TEXT_ANCHOR_END.ToString()
			} else {
				anchorType = TEXT_ANCHOR_START.ToString()
			}
		}

		var dirY float64
		if isSeg0Vertical {
			dirY = segment0.EndPoint.Y - segment0.StartPoint.Y
		} else {
			dirY = segment1.EndPoint.Y - segment1.StartPoint.Y
		}

		signY := 1.0
		if dirY < 0 {
			signY = -1.0
		}
		paddingY := 8.0

		var yOffset float64
		if isSeg0Vertical {
			yOffset = signY * paddingY
		} else {
			yOffset = -signY * paddingY
		}

		if yOffset > 0 {
			yOffset += oneEm * 0.8
		} else {
			if len(lines) > 1 {
				yOffset -= float64(len(lines)-1) * oneEm
			}
		}

		y = segment0.EndPoint.Y + yOffset
	}

	sb.WriteString(
		fmt.Sprintf(
			`	<text xml:space="preserve"
			x="%s" 
			y="%s" 
			text-anchor="%s"
			font-family="%s"
			font-weight="%s"
			font-style="%s"
			font-size="%s"
			letter-spacing="%s"`,
			formatFloat(x),
			formatFloat(y),
			anchorType,
			html.EscapeString(linkAnchoredText.FontFamily),
			html.EscapeString(linkAnchoredText.FontWeight),
			html.EscapeString(linkAnchoredText.FontStyle),
			html.EscapeString(linkAnchoredText.FontSize),
			html.EscapeString(linkAnchoredText.LetterSpacing),
		))

	linkAnchoredText.Presentation.WriteSVG(sb)
	sb.WriteString(">\n")

	for i, line := range lines {

		// if line is empty, it is not displayed by SVG
		if line == "" {
			line = " "
		}
		escapedLine := html.EscapeString(line)

		if i == 0 {
			// Preserve leading/trailing spaces and make them non-breaking
			sb.WriteString(fmt.Sprintf("		<tspan xml:space=\"preserve\">\u00A0%s\u00A0</tspan>\n", escapedLine))
		} else {
			// Preserve leading/trailing spaces and make them non-breaking
			sb.WriteString(fmt.Sprintf("		<tspan xml:space=\"preserve\" x=\"%s\" dy=\"1em\">\u00A0%s\u00A0</tspan>\n", formatFloat(x), escapedLine))
		}
	}
	sb.WriteString("	</text>\n")
}

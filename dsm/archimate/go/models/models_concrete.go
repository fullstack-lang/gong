package models

import (
	"fmt"
	"math"
	"slices"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"
)

const controlPointDeletePixelThreshold = 5.0

// ElementShape represents the visual placement of an ArchimateElement on a Diagram
// (corresponding to archimate:DiagramObject in Archi XML and node xsi:type="Element" in Open Exchange).
// Coordinates on RectShape (X, Y, Width, Height) are stored in absolute diagram canvas space.
type ElementShape struct {
	Name        string
	ArchimateID string

	Element *ArchimateElement

	// Visual nesting parent when an element box is placed inside another ElementShape or DiagramGroupShape.
	ParentElementShape *ElementShape
	ParentGroupShape   *DiagramGroupShape

	TextAlignment int
	TextPosition  int
	FigureType    int

	Properties []*Property

	RectShape
	ConcreteTypeFields
}

func (s *ElementShape) GetAbstractElement() AbstractType {
	if s.Element == nil {
		return nil
	}
	return s.Element
}

func (s *ElementShape) SetAbstractElement(a AbstractType) {
	if a == nil {
		s.Element = nil
		return
	}
	if el, ok := a.(*ArchimateElement); ok {
		s.Element = el
	}
}

var _ LayoutConcreteType = (*ElementShape)(nil)
var _ ConcreteType = (*ElementShape)(nil)
var _ RectShapeInterface = (*ElementShape)(nil)

// DiagramGroupShape represents a visual Group container (archimate:Group in Archi, Container in Open Exchange,
// or CanvasModelBlock in Canvas views). Coordinates are in absolute diagram canvas space.
type DiagramGroupShape struct {
	Name        string
	ArchimateID string

	//gong:text
	Label string

	//gong:text width:360 height:100
	Documentation string

	ParentGroupShape   *DiagramGroupShape
	ParentElementShape *ElementShape

	BorderType    int
	TextAlignment int
	TextPosition  int
	IsLocked      bool

	Properties []*Property

	RectShape
}

var _ RectShapeInterface = (*DiagramGroupShape)(nil)

// DiagramNoteShape represents a visual Note, DiagramModelReference, SketchModelSticky, SketchModelActor,
// CanvasModelSticky, or CanvasModelImage on a Diagram. Coordinates are in absolute diagram canvas space.
type DiagramNoteShape struct {
	Name        string
	ArchimateID string

	VisualKind VisualNoteKind

	//gong:text width:360 height:130
	Content string

	//gong:text width:360 height:90
	Notes string

	ReferencedDiagram *Diagram

	ParentGroupShape   *DiagramGroupShape
	ParentElementShape *ElementShape

	BorderType    int
	TextAlignment int
	TextPosition  int
	IsLocked      bool
	ImagePath     string

	Properties []*Property

	RectShape
}

var _ RectShapeInterface = (*DiagramNoteShape)(nil)

// ControlPointShape stores a bendpoint along a ConnectionShape in both absolute diagram coordinates
// (AbsX, AbsY) and SVG endpoint-relative coordinates (X_Relative, Y_Relative) for interactive editing.
type ControlPointShape struct {
	Name string

	AbsX         float64
	AbsY         float64
	HasAbsCoords bool

	X_Relative                  float64
	Y_Relative                  float64
	IsStartShapeTheClosestShape bool
}

// ConnectionShape represents a visual connection on a Diagram, either realizing an ArchiMate Relationship
// or visually linking notes, groups, or sketch/canvas items.
type ConnectionShape struct {
	Name        string
	ArchimateID string

	//gong:text
	Label string

	//gong:text width:360 height:90
	Documentation string

	Relationship *Relationship

	SourceElementShape *ElementShape
	TargetElementShape *ElementShape

	SourceGroupShape *DiagramGroupShape
	TargetGroupShape *DiagramGroupShape

	SourceNoteShape *DiagramNoteShape
	TargetNoteShape *DiagramNoteShape

	SourceConnectionShape *ConnectionShape
	TargetConnectionShape *ConnectionShape

	IsOrthogonal bool
	LineStyle    int
	TextPosition int

	ControlPointShapes []*ControlPointShape
	Properties         []*Property

	LinkShape
}

var _ LinkShapeInterface = (*ConnectionShape)(nil)

func (s *ConnectionShape) FillUpExtraShapeAppearanceForm(formStage *form.Stage, formGroup *form.FormGroup) {
	gongprobe.BasicFieldtoForm("IsOrthogonal", s.IsOrthogonal, formStage, formGroup, false, false, 0, false, 0, false)
}

func (s *ConnectionShape) SaveExtraShapeAppearanceForm(formDiv *form.FormDiv) {
	switch formDiv.Name {
	case "IsOrthogonal":
		gongprobe.FormDivBasicFieldToField(&s.IsOrthogonal, formDiv)
	}
}

// SourceRectShape returns whichever visual box acts as the start endpoint of s.
func (s *ConnectionShape) SourceRectShape() RectShapeInterface {
	if s == nil {
		return nil
	}
	if s.SourceElementShape != nil {
		return s.SourceElementShape
	}
	if s.SourceGroupShape != nil {
		return s.SourceGroupShape
	}
	if s.SourceNoteShape != nil {
		return s.SourceNoteShape
	}
	return nil
}

// TargetRectShape returns whichever visual box acts as the end endpoint of s.
func (s *ConnectionShape) TargetRectShape() RectShapeInterface {
	if s == nil {
		return nil
	}
	if s.TargetElementShape != nil {
		return s.TargetElementShape
	}
	if s.TargetGroupShape != nil {
		return s.TargetGroupShape
	}
	if s.TargetNoteShape != nil {
		return s.TargetNoteShape
	}
	return nil
}

// SyncRelativeFromAbs updates X_Relative, Y_Relative, and IsStartShapeTheClosestShape from AbsX, AbsY.
func (cp *ControlPointShape) SyncRelativeFromAbs(src, dst RectShapeInterface) {
	if cp == nil || !cp.HasAbsCoords || src == nil || dst == nil {
		return
	}
	scx := src.GetX() + src.GetWidth()/2.0
	scy := src.GetY() + src.GetHeight()/2.0
	tcx := dst.GetX() + dst.GetWidth()/2.0
	tcy := dst.GetY() + dst.GetHeight()/2.0

	dStart := math.Hypot(cp.AbsX-scx, cp.AbsY-scy)
	dEnd := math.Hypot(cp.AbsX-tcx, cp.AbsY-tcy)
	closest := src
	cp.IsStartShapeTheClosestShape = true
	if dStart > dEnd {
		closest = dst
		cp.IsStartShapeTheClosestShape = false
	}
	w := closest.GetWidth()
	if w <= 0 {
		w = 120
	}
	h := closest.GetHeight()
	if h <= 0 {
		h = 55
	}
	cp.X_Relative = (cp.AbsX - closest.GetX()) / w
	cp.Y_Relative = (cp.AbsY - closest.GetY()) / h
}

// ResolvedAbsPoint returns the bendpoint's absolute canvas coordinate given its start and end boxes.
func (cp *ControlPointShape) ResolvedAbsPoint(src, dst RectShapeInterface) (float64, float64) {
	if cp == nil {
		return 0, 0
	}
	if cp.HasAbsCoords {
		return cp.AbsX, cp.AbsY
	}
	closest := src
	if !cp.IsStartShapeTheClosestShape {
		closest = dst
	}
	if closest == nil {
		return cp.X_Relative, cp.Y_Relative
	}
	return closest.GetX() + cp.X_Relative*closest.GetWidth(), closest.GetY() + cp.Y_Relative*closest.GetHeight()
}

type ControlPointShapeProxy struct {
	stager            *Stager
	connectionShape   *ConnectionShape
	controlPointShape *ControlPointShape
	startRect         *svg.Rect
	endRect           *svg.Rect
}

func (p *ControlPointShapeProxy) ControlPointUpdated(controlPoint *svg.ControlPoint) {
	if p.connectionShape == nil || p.controlPointShape == nil {
		return
	}
	oldPt := ControlPointShapeToSVGPoint(p.controlPointShape, p.startRect, p.endRect)
	fallbackRect := p.startRect
	if !p.controlPointShape.IsStartShapeTheClosestShape {
		fallbackRect = p.endRect
	}
	newPt := SVGControlPointToPoint(controlPoint, fallbackRect)

	if math.Hypot(newPt.X-oldPt.X, newPt.Y-oldPt.Y) < controlPointDeletePixelThreshold {
		idx := slices.Index(p.connectionShape.ControlPointShapes, p.controlPointShape)
		if idx != -1 {
			p.connectionShape.ControlPointShapes = slices.Delete(p.connectionShape.ControlPointShapes, idx, idx+1)
		}
		p.controlPointShape.Unstage(p.stager.stage)
	} else {
		p.controlPointShape.X_Relative = controlPoint.X_Relative
		p.controlPointShape.Y_Relative = controlPoint.Y_Relative
		if controlPoint.ClosestRect != nil {
			p.controlPointShape.IsStartShapeTheClosestShape = controlPoint.ClosestRect == p.startRect
		}
		p.controlPointShape.AbsX = newPt.X
		p.controlPointShape.AbsY = newPt.Y
		p.controlPointShape.HasAbsCoords = true
	}
	p.stager.stage.Commit()
}

type ConnectionLinkProxy struct {
	stager          *Stager
	connectionShape *ConnectionShape
	startRect       *svg.Rect
	endRect         *svg.Rect
}

func (p *ConnectionLinkProxy) LinkUpdated(updatedLink *svg.Link) {
	if p.connectionShape == nil || p.startRect == nil || p.endRect == nil {
		return
	}

	// If MouseX/MouseY are zero (plain click selection without bend insertion), just open forms.
	if updatedLink.MouseX == 0 && updatedLink.MouseY == 0 {
		if p.stager.probeForm != nil {
			if p.connectionShape.Relationship != nil {
				p.stager.probeForm.FillUpFormFromGongstruct(p.connectionShape.Relationship, "Relationship")
			} else {
				p.stager.probeForm.FillUpFormFromGongstruct(p.connectionShape, "ConnectionShape")
			}
		}
		fillUpShapeAppearanceForm(p.stager, p.connectionShape)
		return
	}

	point := &svg.Point{X: updatedLink.MouseX, Y: updatedLink.MouseY}
	cp := PointToSVGControlPoint(point, p.startRect, p.endRect)
	isStartClosest := cp.ClosestRect == p.startRect

	controlPointShape := (&ControlPointShape{
		Name: fmt.Sprintf("Bendpoint %s #%d",
			p.connectionShape.Name, len(p.connectionShape.ControlPointShapes)),
		AbsX:                        point.X,
		AbsY:                        point.Y,
		HasAbsCoords:                true,
		X_Relative:                  cp.X_Relative,
		Y_Relative:                  cp.Y_Relative,
		IsStartShapeTheClosestShape: isStartClosest,
	}).Stage(p.stager.stage)

	pathPoints := make([]svg.Point, 0, len(p.connectionShape.ControlPointShapes)+2)
	pathPoints = append(pathPoints, svg.Point{
		X: p.startRect.X + p.startRect.Width/2.0,
		Y: p.startRect.Y + p.startRect.Height/2.0,
	})
	for _, existing := range p.connectionShape.ControlPointShapes {
		pathPoints = append(pathPoints, ControlPointShapeToSVGPoint(existing, p.startRect, p.endRect))
	}
	pathPoints = append(pathPoints, svg.Point{
		X: p.endRect.X + p.endRect.Width/2.0,
		Y: p.endRect.Y + p.endRect.Height/2.0,
	})

	bestIndex := 0
	minDistance := math.MaxFloat64
	for i := 0; i < len(pathPoints)-1; i++ {
		dist := distancePointToSegment(point.X, point.Y, pathPoints[i].X, pathPoints[i].Y, pathPoints[i+1].X, pathPoints[i+1].Y)
		if dist < minDistance {
			minDistance = dist
			bestIndex = i
		}
	}

	p.connectionShape.ControlPointShapes = slices.Insert(p.connectionShape.ControlPointShapes, bestIndex, controlPointShape)
	p.stager.stage.Commit()

	if p.stager.probeForm != nil && p.connectionShape.Relationship != nil {
		p.stager.probeForm.FillUpFormFromGongstruct(p.connectionShape.Relationship, "Relationship")
	}
	fillUpShapeAppearanceForm(p.stager, p.connectionShape)
}

func PointToSVGControlPoint(point *svg.Point, startRect, endRect *svg.Rect) svg.ControlPoint {
	scx := startRect.X + startRect.Width/2.0
	scy := startRect.Y + startRect.Height/2.0
	ecx := endRect.X + endRect.Width/2.0
	ecy := endRect.Y + endRect.Height/2.0

	closest := startRect
	if math.Hypot(point.X-scx, point.Y-scy) > math.Hypot(point.X-ecx, point.Y-ecy) {
		closest = endRect
	}
	return svg.ControlPoint{
		X_Relative:  (point.X - closest.X) / (closest.Width + 0.0001),
		Y_Relative:  (point.Y - closest.Y) / (closest.Height + 0.0001),
		ClosestRect: closest,
	}
}

func ControlPointShapeToSVGPoint(cp *ControlPointShape, startRect, endRect *svg.Rect) svg.Point {
	if cp == nil {
		return svg.Point{}
	}
	closest := startRect
	if !cp.IsStartShapeTheClosestShape {
		closest = endRect
	}
	if closest == nil {
		if cp.HasAbsCoords {
			return svg.Point{X: cp.AbsX, Y: cp.AbsY}
		}
		return svg.Point{}
	}
	return svg.Point{
		X: closest.X + cp.X_Relative*closest.Width,
		Y: closest.Y + cp.Y_Relative*closest.Height,
	}
}

func SVGControlPointToPoint(cp *svg.ControlPoint, fallbackRect *svg.Rect) svg.Point {
	if cp == nil {
		return svg.Point{}
	}
	rect := cp.ClosestRect
	if rect == nil {
		rect = fallbackRect
	}
	if rect == nil {
		return svg.Point{X: cp.X_Relative, Y: cp.Y_Relative}
	}
	return svg.Point{
		X: rect.X + cp.X_Relative*rect.Width,
		Y: rect.Y + cp.Y_Relative*rect.Height,
	}
}

func distancePointToSegment(px, py, ax, ay, bx, by float64) float64 {
	l2 := (ax-bx)*(ax-bx) + (ay-by)*(ay-by)
	if l2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*(bx-ax) + (py-ay)*(by-ay)) / l2
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*(bx-ax)), py-(ay+t*(by-ay)))
}

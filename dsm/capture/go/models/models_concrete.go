package models

import (
	"fmt"
	"math"
	"slices"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

type ControlPointShape struct {
	Name string

	X_Relative, Y_Relative      float64
	IsStartShapeTheClosestShape bool
}

type ControlPointShapeProxy struct {
	stager             *Stager
	controlPointShapes *[]*ControlPointShape
	controlPointShape  *ControlPointShape
	sourceName         string
}

func (p *ControlPointShapeProxy) ControlPointUpdated(controlPoint *svg.ControlPoint) {
	if areClose(p.controlPointShape.X_Relative, controlPoint.X_Relative,
		p.controlPointShape.Y_Relative, controlPoint.Y_Relative, threshold) {
		idx := slices.Index(*p.controlPointShapes, p.controlPointShape)
		if idx != -1 {
			*p.controlPointShapes = slices.Delete(*p.controlPointShapes, idx, idx+1)
		}
	} else {
		p.controlPointShape.X_Relative = controlPoint.X_Relative
		p.controlPointShape.Y_Relative = controlPoint.Y_Relative

		if controlPoint.ClosestRect.GetName() != p.sourceName {
			p.controlPointShape.IsStartShapeTheClosestShape = false
		} else {
			p.controlPointShape.IsStartShapeTheClosestShape = true
		}
	}

	p.stager.stage.Commit()
}

type LinkShapeProxy struct {
	controlPointShapes *[]*ControlPointShape
	stager             *Stager
	linkName           string
	sourceName         string
}

func (p *LinkShapeProxy) LinkUpdated(updatedLink *svg.Link) {
	point := &svg.Point{
		X: updatedLink.MouseX,
		Y: updatedLink.MouseY,
	}
	controlPoint := PointToControlPoint(point, updatedLink)
	startRect := true
	if controlPoint.ClosestRect == updatedLink.End {
		startRect = false
	}
	controlPoint.Name = "Control Point Shape in " + p.linkName + " " + fmt.Sprintf("%d", len(*p.controlPointShapes))

	controlPointShape := (&ControlPointShape{
		Name:                        controlPoint.Name,
		X_Relative:                  controlPoint.X_Relative,
		Y_Relative:                  controlPoint.Y_Relative,
		IsStartShapeTheClosestShape: startRect,
	}).Stage(p.stager.stage)
	*p.controlPointShapes = append(*p.controlPointShapes, controlPointShape)

	p.stager.stage.Commit()
}

const threshold = 0.05

func areClose(x1, x2, y1, y2, threshold float64) bool {
	xDistance := math.Abs(x1 - x2)
	yDistance := math.Abs(y1 - y2)
	return xDistance < threshold && yDistance < threshold
}

func PointToControlPoint(point *svg.Point, link *svg.Link) svg.ControlPoint {
	distToStart := calculateDistance(point.X, point.Y, link.Start.X, link.Start.Y)
	distToEnd := calculateDistance(point.X, point.Y, link.End.X, link.End.Y)

	var closestRect *svg.Rect
	if distToStart > distToEnd {
		closestRect = link.End
	} else {
		closestRect = link.Start
	}

	xRel := (point.X - closestRect.X) / (closestRect.Width + 0.0001)
	yRel := (point.Y - closestRect.Y) / (closestRect.Height + 0.0001)

	return svg.ControlPoint{
		X_Relative:  xRel,
		Y_Relative:  yRel,
		ClosestRect: closestRect,
	}
}

func ControlPointToPoint(controlPoint *svg.ControlPoint) *svg.Point {
	x := controlPoint.ClosestRect.X + controlPoint.X_Relative*controlPoint.ClosestRect.Width
	y := controlPoint.ClosestRect.Y + controlPoint.Y_Relative*controlPoint.ClosestRect.Height

	return &svg.Point{X: x, Y: y}
}

func calculateDistance(x1, y1, x2, y2 float64) float64 {
	return math.Sqrt(math.Pow(x2-x1, 2) + math.Pow(y2-y1, 2))
}

// DeliverableShape
type DeliverableShape struct {
	Name        string
	Deliverable *Deliverable

	IsExpanded bool

	RectShape
}

func (s *DeliverableShape) GetAbstractElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

func (s *DeliverableShape) SetAbstractElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

var _ ConcreteType = (*DeliverableShape)(nil)

// A DeliverableCompositionShape is the link between a deliverable
// and its parent deliverable
type DeliverableCompositionShape struct {
	Name string

	Deliverable *Deliverable

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *DeliverableCompositionShape) GetAbstractEndElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

func (s *DeliverableCompositionShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

func (s *DeliverableCompositionShape) GetAbstractStartElement() AbstractType {
	if s.Deliverable == nil || s.Deliverable.parentDeliverable == nil {
		return nil
	}
	return s.Deliverable.parentDeliverable
}

func (s *DeliverableCompositionShape) SetAbstractStartElement(abstractElement AbstractType) {
	// the parent element shall not be set by the concrete element, because it is computed
	// elsewhere
	// s.Deliverable.parentDeliverable = abstractElement.(*Deliverable)
}

var _ AssociationConcreteType = (*DeliverableCompositionShape)(nil)

// ConcernShape is for both Task
type ConcernShape struct {
	Name    string
	Concern *Concern

	IsExpanded bool

	RectShape
}

func (s *ConcernShape) GetAbstractElement() AbstractType {
	if s.Concern == nil {
		return nil // Explicitly return interface nil, otherwise returns (*Task, nil)
	}
	return s.Concern
}

func (s *ConcernShape) SetAbstractElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

var _ ConcreteType = (*ConcernShape)(nil)

// A ConcernCompositionShape is the link between a task
// and its parent task
type ConcernCompositionShape struct {
	Name string

	Concern *Concern

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *ConcernCompositionShape) GetAbstractEndElement() AbstractType {
	if s.Concern == nil {
		return nil
	}
	return s.Concern
}

func (s *ConcernCompositionShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

func (s *ConcernCompositionShape) GetAbstractStartElement() AbstractType {
	if s.Concern == nil || s.Concern.parentConcern == nil {
		return nil
	}
	return s.Concern.parentConcern
}

func (s *ConcernCompositionShape) SetAbstractStartElement(abstractElement AbstractType) {
	// the parent element shall not be set by the concrete element because it is computed
	// elsewhere
	// s.Task.parentTask = abstractElement.(*Task)
}

var _ AssociationConcreteType = (*ConcernCompositionShape)(nil)

// A concernDeliverableKey allows mapping of [ConcernInputShape] within a diagram
type concernDeliverableKey struct {
	Concern     *Concern
	Deliverable *Deliverable
}

type noteDeliverableKey struct {
	Note        *Note
	Deliverable *Deliverable
}

type noteTaskKey struct {
	Note *Note
	Task *Concern
}

type noteResourceKey struct {
	Note        *Note
	Stakeholder *Stakeholder
}

type noteViewKey struct {
	Note *Note
	View *View
}

type noteConceptKey struct {
	Note    *Note
	Concept *Concept
}

type stakeholderConcernKey struct {
	Stakeholder *Stakeholder
	Concern     *Concern
}

type ConcernInputShape struct {
	Name string

	Deliverable *Deliverable // input deliverable

	Concern *Concern

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *ConcernInputShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

func (s *ConcernInputShape) GetAbstractEndElement() AbstractType {
	if s.Concern == nil {
		return nil
	}
	return s.Concern
}

func (s *ConcernInputShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

func (s *ConcernInputShape) GetAbstractStartElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

var _ AssociationConcreteType = (*ConcernInputShape)(nil)

type ConcernOutputShape struct {
	Name string

	Concern *Concern

	Deliverable *Deliverable

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *ConcernOutputShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

func (s *ConcernOutputShape) GetAbstractEndElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

func (s *ConcernOutputShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

func (s *ConcernOutputShape) GetAbstractStartElement() AbstractType {
	if s.Concern == nil {
		return nil
	}
	return s.Concern
}

var _ AssociationConcreteType = (*ConcernOutputShape)(nil)

// NoteShape
type NoteShape struct {
	Name string
	Note *Note

	IsExpanded bool

	RectShape
}

func (s *NoteShape) GetAbstractElement() AbstractType {
	if s.Note == nil {
		return nil // otherwise returns s.Note returns (*Note, nil), not nil
	}
	return s.Note
}

func (s *NoteShape) SetAbstractElement(abstractElement AbstractType) {
	s.Note = abstractElement.(*Note)
}

var _ ConcreteType = (*NoteShape)(nil)

type NoteDeliverableShape struct {
	Name string

	Note        *Note
	Deliverable *Deliverable

	LinkShape
	ControlPointShapes []*ControlPointShape
}

// GetAbstractEndElement implements [AssociationConcreteType].
func (notedeliverableshape *NoteDeliverableShape) GetAbstractEndElement() AbstractType {
	if notedeliverableshape.Deliverable == nil {
		return nil
	}
	return notedeliverableshape.Deliverable
}

// GetAbstractStartElement implements [AssociationConcreteType].
func (notedeliverableshape *NoteDeliverableShape) GetAbstractStartElement() AbstractType {
	if notedeliverableshape.Note == nil {
		return nil
	}
	return notedeliverableshape.Note
}

// SetAbstractEndElement implements [AssociationConcreteType].
func (notedeliverableshape *NoteDeliverableShape) SetAbstractEndElement(deliverable AbstractType) {
	notedeliverableshape.Deliverable = deliverable.(*Deliverable)
}

// SetAbstractStartElement implements [AssociationConcreteType].
func (notedeliverableshape *NoteDeliverableShape) SetAbstractStartElement(note AbstractType) {
	notedeliverableshape.Note = note.(*Note)
}

var _ AssociationConcreteType = (*NoteDeliverableShape)(nil)

type NoteTaskShape struct {
	Name string

	Note *Note

	Task *Concern

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *NoteTaskShape) GetAbstractEndElement() AbstractType {
	if s.Task == nil {
		return nil
	}
	return s.Task
}

func (s *NoteTaskShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Task = abstractElement.(*Concern)
}

func (s *NoteTaskShape) GetAbstractStartElement() AbstractType {
	if s.Note == nil {
		return nil
	}
	return s.Note
}

func (s *NoteTaskShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Note = abstractElement.(*Note)
}

var _ AssociationConcreteType = (*NoteTaskShape)(nil)

type NoteStakeholderShape struct {
	Name string

	Note *Note

	Stakeholder *Stakeholder

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *NoteStakeholderShape) GetAbstractEndElement() AbstractType {
	if s.Stakeholder == nil {
		return nil
	}
	return s.Stakeholder
}

func (s *NoteStakeholderShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Stakeholder = abstractElement.(*Stakeholder)
}

func (s *NoteStakeholderShape) GetAbstractStartElement() AbstractType {
	if s.Note == nil {
		return nil
	}
	return s.Note
}

func (s *NoteStakeholderShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Note = abstractElement.(*Note)
}

var _ AssociationConcreteType = (*NoteStakeholderShape)(nil)

type NoteViewShape struct {
	Name string

	Note *Note
	View *View

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *NoteViewShape) GetAbstractEndElement() AbstractType {
	if s.View == nil {
		return nil
	}
	return s.View
}

func (s *NoteViewShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.View = abstractElement.(*View)
}

func (s *NoteViewShape) GetAbstractStartElement() AbstractType {
	if s.Note == nil {
		return nil
	}
	return s.Note
}

func (s *NoteViewShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Note = abstractElement.(*Note)
}

var _ AssociationConcreteType = (*NoteViewShape)(nil)

type NoteConceptShape struct {
	Name string

	Note    *Note
	Concept *Concept

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *NoteConceptShape) GetAbstractEndElement() AbstractType {
	if s.Concept == nil {
		return nil
	}
	return s.Concept
}

func (s *NoteConceptShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concept = abstractElement.(*Concept)
}

func (s *NoteConceptShape) GetAbstractStartElement() AbstractType {
	if s.Note == nil {
		return nil
	}
	return s.Note
}

func (s *NoteConceptShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Note = abstractElement.(*Note)
}

var _ AssociationConcreteType = (*NoteConceptShape)(nil)

// StakeholderShape
type StakeholderShape struct {
	Name        string
	Stakeholder *Stakeholder

	IsExpanded bool

	RectShape
}

func (s *StakeholderShape) GetAbstractElement() AbstractType {
	if s.Stakeholder == nil {
		return nil // otherwise returns s.Resource returns (*Resource, nil), not nil
	}
	return s.Stakeholder
}

func (s *StakeholderShape) SetAbstractElement(abstractElement AbstractType) {
	s.Stakeholder = abstractElement.(*Stakeholder)
}

var _ ConcreteType = (*StakeholderShape)(nil)

// A StakeholderCompositionShape is the link between a Resource
// and its parent Resource
type StakeholderCompositionShape struct {
	Name string

	Stakeholder *Stakeholder

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *StakeholderCompositionShape) GetAbstractEndElement() AbstractType {
	if s.Stakeholder == nil {
		return nil
	}
	return s.Stakeholder
}

func (s *StakeholderCompositionShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Stakeholder = abstractElement.(*Stakeholder)
}

func (s *StakeholderCompositionShape) GetAbstractStartElement() AbstractType {
	if s.Stakeholder == nil || s.Stakeholder.parentStakeholder == nil {
		return nil
	}
	return s.Stakeholder.parentStakeholder
}

func (s *StakeholderCompositionShape) SetAbstractStartElement(abstractElement AbstractType) {
	// the parent element shall not be set by the concrete element, because it is computed
	// elsewhere
	// s.Resource.parentResource = abstractElement.(*Resource)
}

var _ AssociationConcreteType = (*DeliverableCompositionShape)(nil)

type StakeholderConcernShape struct {
	Name string

	Stakeholder *Stakeholder

	Concern *Concern

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *StakeholderConcernShape) GetAbstractEndElement() AbstractType {
	if s.Concern == nil {
		return nil
	}
	return s.Concern
}

func (s *StakeholderConcernShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

func (s *StakeholderConcernShape) GetAbstractStartElement() AbstractType {
	if s.Stakeholder == nil {
		return nil
	}
	return s.Stakeholder
}

func (s *StakeholderConcernShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Stakeholder = abstractElement.(*Stakeholder)
}

var _ AssociationConcreteType = (*StakeholderConcernShape)(nil)

// RequirementShape
type RequirementShape struct {
	Name        string
	Requirement *Requirement

	IsExpanded bool

	RectShape
}

func (s *RequirementShape) GetAbstractElement() AbstractType {
	if s.Requirement == nil {
		return nil
	}
	return s.Requirement
}

func (s *RequirementShape) SetAbstractElement(abstractElement AbstractType) {
	s.Requirement = abstractElement.(*Requirement)
}

var _ ConcreteType = (*RequirementShape)(nil)

// ConceptShape
type ConceptShape struct {
	Name    string
	Concept *Concept

	IsExpanded bool

	RectShape
}

func (s *ConceptShape) GetAbstractElement() AbstractType {
	if s.Concept == nil {
		return nil
	}
	return s.Concept
}

func (s *ConceptShape) SetAbstractElement(abstractElement AbstractType) {
	s.Concept = abstractElement.(*Concept)
}

var _ ConcreteType = (*ConceptShape)(nil)

// LibraryShape
type LibraryShape struct {
	Name    string
	Library *Library

	IsExpanded bool

	RectShape
}

func (s *LibraryShape) GetAbstractElement() AbstractType {
	if s.Library == nil {
		return nil
	}
	return s.Library
}

func (s *LibraryShape) SetAbstractElement(abstractElement AbstractType) {
	s.Library = abstractElement.(*Library)
}

var _ ConcreteType = (*LibraryShape)(nil)

type deliverableConceptKey struct {
	Deliverable *Deliverable
	Concept     *Concept
}

type DeliverableConceptShape struct {
	Name string

	Deliverable *Deliverable
	Concept     *Concept

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *DeliverableConceptShape) GetAbstractEndElement() AbstractType {
	if s.Concept == nil {
		return nil
	}
	return s.Concept
}

func (s *DeliverableConceptShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concept = abstractElement.(*Concept)
}

func (s *DeliverableConceptShape) GetAbstractStartElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

func (s *DeliverableConceptShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

var _ AssociationConcreteType = (*DeliverableConceptShape)(nil)

// ViewShape
type ViewShape struct {
	Name string
	View *View

	IsExpanded bool

	RectShape
}

func (s *ViewShape) GetAbstractElement() AbstractType {
	if s.View == nil {
		return nil
	}
	return s.View
}

func (s *ViewShape) SetAbstractElement(abstractElement AbstractType) {
	s.View = abstractElement.(*View)
}

var _ ConcreteType = (*ViewShape)(nil)

type deliverableViewKey struct {
	Deliverable *Deliverable
	View        *View
}

type DeliverableViewShape struct {
	Name string

	Deliverable *Deliverable
	View        *View

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *DeliverableViewShape) GetAbstractEndElement() AbstractType {
	if s.View == nil {
		return nil
	}
	return s.View
}

func (s *DeliverableViewShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.View = abstractElement.(*View)
}

func (s *DeliverableViewShape) GetAbstractStartElement() AbstractType {
	if s.Deliverable == nil {
		return nil
	}
	return s.Deliverable
}

func (s *DeliverableViewShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Deliverable = abstractElement.(*Deliverable)
}

var _ AssociationConcreteType = (*DeliverableViewShape)(nil)

type viewConceptKey struct {
	View    *View
	Concept *Concept
}

type ViewConceptShape struct {
	Name string

	View    *View
	Concept *Concept

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *ViewConceptShape) GetAbstractEndElement() AbstractType {
	if s.Concept == nil {
		return nil
	}
	return s.Concept
}

func (s *ViewConceptShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concept = abstractElement.(*Concept)
}

func (s *ViewConceptShape) GetAbstractStartElement() AbstractType {
	if s.View == nil {
		return nil
	}
	return s.View
}

func (s *ViewConceptShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.View = abstractElement.(*View)
}

var _ AssociationConcreteType = (*ViewConceptShape)(nil)

type requirementConcernKey struct {
	Requirement *Requirement
	Concern     *Concern
}

type RequirementConcernShape struct {
	Name string

	Requirement *Requirement
	Concern     *Concern

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *RequirementConcernShape) GetAbstractEndElement() AbstractType {
	if s.Concern == nil {
		return nil
	}
	return s.Concern
}

func (s *RequirementConcernShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concern = abstractElement.(*Concern)
}

func (s *RequirementConcernShape) GetAbstractStartElement() AbstractType {
	if s.Requirement == nil {
		return nil
	}
	return s.Requirement
}

func (s *RequirementConcernShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Requirement = abstractElement.(*Requirement)
}

var _ AssociationConcreteType = (*RequirementConcernShape)(nil)

type requirementViewKey struct {
	Requirement *Requirement
	View        *View
}

type RequirementViewShape struct {
	Name string

	Requirement *Requirement
	View        *View

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *RequirementViewShape) GetAbstractEndElement() AbstractType {
	if s.View == nil {
		return nil
	}
	return s.View
}

func (s *RequirementViewShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.View = abstractElement.(*View)
}

func (s *RequirementViewShape) GetAbstractStartElement() AbstractType {
	if s.Requirement == nil {
		return nil
	}
	return s.Requirement
}

func (s *RequirementViewShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Requirement = abstractElement.(*Requirement)
}

var _ AssociationConcreteType = (*RequirementViewShape)(nil)

type requirementConceptKey struct {
	Requirement *Requirement
	Concept     *Concept
}

type RequirementConceptShape struct {
	Name string

	Requirement *Requirement
	Concept     *Concept

	LinkShape
	ControlPointShapes []*ControlPointShape
}

func (s *RequirementConceptShape) GetAbstractEndElement() AbstractType {
	if s.Concept == nil {
		return nil
	}
	return s.Concept
}

func (s *RequirementConceptShape) SetAbstractEndElement(abstractElement AbstractType) {
	s.Concept = abstractElement.(*Concept)
}

func (s *RequirementConceptShape) GetAbstractStartElement() AbstractType {
	if s.Requirement == nil {
		return nil
	}
	return s.Requirement
}

func (s *RequirementConceptShape) SetAbstractStartElement(abstractElement AbstractType) {
	s.Requirement = abstractElement.(*Requirement)
}

var _ AssociationConcreteType = (*RequirementConceptShape)(nil)


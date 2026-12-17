package models

import (
	"fmt"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

// inferDefaultRelationshipType picks an idiomatic ArchiMate 3.2 relationship between two elements
// drawn interactively via Alt+drag on the diagram canvas.
func inferDefaultRelationshipType(src, dst *ArchimateElement) RelationshipType {
	if src == nil || dst == nil {
		return RelAssociation
	}
	// Passive objects -> Access
	if dst.ElementType == ElementDataObject || dst.ElementType == ElementBusinessObject ||
		dst.ElementType == ElementArtifact || dst.ElementType == ElementContract || dst.ElementType == ElementMaterial {
		return RelAccess
	}
	// Component / Actor / Node -> Service = Realization; Service -> Higher-layer Process/Component = Serving
	switch dst.ElementType {
	case ElementBusinessService, ElementApplicationService, ElementTechnologyService:
		if src.Layer == dst.Layer {
			return RelRealization
		}
	}
	switch src.ElementType {
	case ElementBusinessService, ElementApplicationService, ElementTechnologyService:
		return RelServing
	}
	// Same behavioral concept -> Triggering
	if (src.ElementType == ElementBusinessProcess && dst.ElementType == ElementBusinessProcess) ||
		(src.ElementType == ElementApplicationProcess && dst.ElementType == ElementApplicationProcess) ||
		(src.ElementType == ElementWorkPackage && dst.ElementType == ElementWorkPackage) {
		return RelTriggering
	}
	// Motivation -> Goal/Requirement = Influence or Realization
	if dst.Layer == LayerMotivation {
		if src.Layer == LayerMotivation {
			return RelInfluence
		}
		return RelRealization
	}
	// Lower layer to higher layer -> Serving
	if (src.Layer == LayerTechnology && dst.Layer == LayerApplication) ||
		(src.Layer == LayerApplication && dst.Layer == LayerBusiness) {
		return RelServing
	}
	return RelAssociation
}

// onUpdateSVG handles interactive Alt+drag link drawing on the SVG canvas.
func (stager *Stager) onUpdateSVG(frontSVG *svg.SVG) {
	if stager.svgObject == nil || stager.currentDiagram == nil || frontSVG == nil {
		return
	}

	if stager.svgObject.DrawingState == frontSVG.DrawingState {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(stager.currentDiagram, "Diagram")
		}
		return
	}

	if frontSVG.DrawingState == svg.DRAWING_LINK {
		return
	}

	startTarget := stager.map_SvgRect_Target[frontSVG.StartRect]
	endTarget := stager.map_SvgRect_Target[frontSVG.EndRect]
	if startTarget == nil || endTarget == nil || startTarget == endTarget {
		return
	}

	diag := stager.currentDiagram

	// Case 1: Both endpoints are ElementShapes -> create (or reuse) an ArchiMate Relationship and ConnectionShape
	srcES, srcIsEl := startTarget.(*ElementShape)
	dstES, dstIsEl := endTarget.(*ElementShape)
	if srcIsEl && dstIsEl && srcES.Element != nil && dstES.Element != nil {
		// Check if a connection already exists between these exact two ElementShapes on this diagram
		for _, existingCS := range diag.Connection_Shapes {
			if existingCS != nil && existingCS.SourceElementShape == srcES && existingCS.TargetElementShape == dstES {
				existingCS.SetIsHidden(false)
				stager.stage.Commit()
				if stager.probeForm != nil && existingCS.Relationship != nil {
					stager.probeForm.FillUpFormFromGongstruct(existingCS.Relationship, "Relationship")
				}
				return
			}
		}

		relType := inferDefaultRelationshipType(srcES.Element, dstES.Element)
		rel := (&Relationship{
			Name:             "",
			RelationshipType: relType,
			Source:           srcES.Element,
			Target:           dstES.Element,
		}).Stage(stager.stage)
		if relType == RelAccess {
			rel.AccessType = AccessWrite
		}

		cs := (&ConnectionShape{
			Name:               fmt.Sprintf("%s-%s-%d", relType, diag.Name, len(diag.Connection_Shapes)+1),
			Relationship:       rel,
			SourceElementShape: srcES,
			TargetElementShape: dstES,
		}).Stage(stager.stage)
		diag.Connection_Shapes = append(diag.Connection_Shapes, cs)

		stager.stage.Commit()
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(rel, "Relationship")
		}
		return
	}

	// Case 2: Visual connection involving a Note, Group, Sketch item, or Canvas item
	cs := (&ConnectionShape{
		Name: fmt.Sprintf("VisualLink-%s-%d", diag.Name, len(diag.Connection_Shapes)+1),
	}).Stage(stager.stage)

	switch s := startTarget.(type) {
	case *ElementShape:
		cs.SourceElementShape = s
	case *DiagramGroupShape:
		cs.SourceGroupShape = s
	case *DiagramNoteShape:
		cs.SourceNoteShape = s
	default:
		cs.Unstage(stager.stage)
		return
	}

	switch t := endTarget.(type) {
	case *ElementShape:
		cs.TargetElementShape = t
	case *DiagramGroupShape:
		cs.TargetGroupShape = t
	case *DiagramNoteShape:
		cs.TargetNoteShape = t
	default:
		cs.Unstage(stager.stage)
		return
	}

	diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
	stager.stage.Commit()
	if stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(cs, "ConnectionShape")
	}
}

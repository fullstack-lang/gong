package models

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/lib/svg/go/linklayout"
)

// LayoutLinks optimizes all visible dependency links in the diagram without moving node shapes
// or modifying PBS/WBS/RBS composition tree spines.
func (diagram *Diagram) LayoutLinks(stager *Stager) bool {
	return layoutDiagramLinks(diagram, stager)
}

func layoutDiagramLinks(diagram *Diagram, stager *Stager) (hasChanged bool) {
	if diagram == nil || diagram.IsTimeDiagram {
		return false
	}
	if stager != nil {
		stager.enforceParentAssociation()
	}

	var boxes []linklayout.Box
	productID := make(map[*Product]string)
	taskID := make(map[*Task]string)
	resourceID := make(map[*Resource]string)

	for i, s := range diagram.Product_Shapes {
		if s == nil || s.IsHidden || s.Product == nil {
			continue
		}
		id := fmt.Sprintf("product:%d:%s", i, s.Product.Name)
		productID[s.Product] = id
		boxes = append(boxes, linklayout.Box{
			ID:     id,
			X:      s.X,
			Y:      s.Y,
			Width:  s.Width,
			Height: s.Height,
		})
	}

	for i, s := range diagram.Task_Shapes {
		if s == nil || s.IsHidden || s.Task == nil {
			continue
		}
		id := fmt.Sprintf("task:%d:%s", i, s.Task.Name)
		taskID[s.Task] = id
		boxes = append(boxes, linklayout.Box{
			ID:     id,
			X:      s.X,
			Y:      s.Y,
			Width:  s.Width,
			Height: s.Height,
		})
	}

	for i, s := range diagram.Resource_Shapes {
		if s == nil || s.IsHidden || s.Resource == nil {
			continue
		}
		id := fmt.Sprintf("resource:%d:%s", i, s.Resource.Name)
		resourceID[s.Resource] = id
		boxes = append(boxes, linklayout.Box{
			ID:     id,
			X:      s.X,
			Y:      s.Y,
			Width:  s.Width,
			Height: s.Height,
		})
	}

	for i, s := range diagram.Note_Shapes {
		if s == nil || s.IsHidden || s.Note == nil {
			continue
		}
		boxes = append(boxes, linklayout.Box{
			ID:     fmt.Sprintf("note:%d:%s", i, s.Note.Name),
			X:      s.X,
			Y:      s.Y,
			Width:  s.Width,
			Height: s.Height,
		})
	}

	// Collect visible PBS/WBS/RBS composition links as fixed spines to avoid
	var fixedLinks []linklayout.LinkSpec

	for i, s := range diagram.ProductComposition_Shapes {
		if s == nil || s.GetIsHidden() || s.Product == nil || s.Product.parentProduct == nil {
			continue
		}
		srcID, okS := productID[s.Product.parentProduct]
		dstID, okD := productID[s.Product]
		if !okS || !okD {
			continue
		}
		fixedLinks = append(fixedLinks, toLinkLayoutSpec(fmt.Sprintf("pcomp:%d", i), srcID, dstID, s, false))
	}

	for i, s := range diagram.TaskComposition_Shapes {
		if s == nil || s.GetIsHidden() || s.Task == nil || s.Task.parentTask == nil {
			continue
		}
		srcID, okS := taskID[s.Task.parentTask]
		dstID, okD := taskID[s.Task]
		if !okS || !okD {
			continue
		}
		fixedLinks = append(fixedLinks, toLinkLayoutSpec(fmt.Sprintf("tcomp:%d", i), srcID, dstID, s, false))
	}

	for i, s := range diagram.ResourceComposition_Shapes {
		if s == nil || s.GetIsHidden() || s.Resource == nil || s.Resource.parentResource == nil {
			continue
		}
		srcID, okS := resourceID[s.Resource.parentResource]
		dstID, okD := resourceID[s.Resource]
		if !okS || !okD {
			continue
		}
		fixedLinks = append(fixedLinks, toLinkLayoutSpec(fmt.Sprintf("rcomp:%d", i), srcID, dstID, s, false))
	}

	// Collect visible dependency links to optimize (matching startRect -> endRect in stager_ux_svg.go)
	var depSpecs []linklayout.LinkSpec
	var depShapes []LinkShapeInterface

	for i, s := range diagram.ProductReference_Shapes {
		if s == nil || s.GetIsHidden() || s.Product == nil || s.ReferencedProduct == nil {
			continue
		}
		srcID, okS := productID[s.Product]
		dstID, okD := productID[s.ReferencedProduct]
		if !okS || !okD {
			continue
		}
		depSpecs = append(depSpecs, toLinkLayoutSpec(fmt.Sprintf("pref:%d:%s", i, s.Name), srcID, dstID, s, false))
		depShapes = append(depShapes, s)
	}

	for i, s := range diagram.TaskInputShapes {
		if s == nil || s.GetIsHidden() || s.Product == nil || s.Task == nil {
			continue
		}
		srcID, okS := productID[s.Product]
		dstID, okD := taskID[s.Task]
		if !okS || !okD {
			continue
		}
		depSpecs = append(depSpecs, toLinkLayoutSpec(fmt.Sprintf("tin:%d:%s", i, s.Name), srcID, dstID, s, false))
		depShapes = append(depShapes, s)
	}

	for i, s := range diagram.TaskOutputShapes {
		if s == nil || s.GetIsHidden() || s.Task == nil || s.Product == nil {
			continue
		}
		srcID, okS := taskID[s.Task]
		dstID, okD := productID[s.Product]
		if !okS || !okD {
			continue
		}
		depSpecs = append(depSpecs, toLinkLayoutSpec(fmt.Sprintf("tout:%d:%s", i, s.Name), srcID, dstID, s, false))
		depShapes = append(depShapes, s)
	}

	for i, s := range diagram.TaskPredecessorShapes {
		if s == nil || s.GetIsHidden() || s.Predecessor == nil || s.Task == nil {
			continue
		}
		srcID, okS := taskID[s.Predecessor]
		dstID, okD := taskID[s.Task]
		if !okS || !okD {
			continue
		}
		depSpecs = append(depSpecs, toLinkLayoutSpec(fmt.Sprintf("tpred:%d:%s", i, s.Name), srcID, dstID, s, false))
		depShapes = append(depShapes, s)
	}

	for i, s := range diagram.ResourceTaskShapes {
		if s == nil || s.GetIsHidden() || s.ResourceTask == nil ||
			s.ResourceTask.Resource == nil || s.ResourceTask.Task == nil {
			continue
		}
		srcID, okS := resourceID[s.ResourceTask.Resource]
		dstID, okD := taskID[s.ResourceTask.Task]
		if !okS || !okD {
			continue
		}
		hasLabel := s.ResourceTask.FormatLabel() != ""
		depSpecs = append(depSpecs, toLinkLayoutSpec(fmt.Sprintf("rtask:%d:%s", i, s.Name), srcID, dstID, s, hasLabel))
		depShapes = append(depShapes, s)
	}

	if len(depSpecs) == 0 {
		return false
	}

	routes := linklayout.OptimizeLinks(linklayout.Problem{
		Boxes:      boxes,
		FixedLinks: fixedLinks,
		Links:      depSpecs,
		Options:    linklayout.DefaultOptions(),
	})

	for i, r := range routes {
		shape := depShapes[i]
		newStartOri := OrientationType(r.StartOrientation)
		newEndOri := OrientationType(r.EndOrientation)

		if shape.GetStartOrientation() != newStartOri {
			shape.SetStartOrientation(newStartOri)
			hasChanged = true
		}
		if shape.GetEndOrientation() != newEndOri {
			shape.SetEndOrientation(newEndOri)
			hasChanged = true
		}
		if math.Abs(shape.GetStartRatio()-r.StartRatio) > 1e-4 {
			shape.SetStartRatio(r.StartRatio)
			hasChanged = true
		}
		if math.Abs(shape.GetEndRatio()-r.EndRatio) > 1e-4 {
			shape.SetEndRatio(r.EndRatio)
			hasChanged = true
		}
		if math.Abs(shape.GetCornerOffsetRatio()-r.CornerOffsetRatio) > 1e-4 {
			shape.SetCornerOffsetRatio(r.CornerOffsetRatio)
			hasChanged = true
		}
	}

	return hasChanged
}

func toLinkLayoutSpec(id, srcID, dstID string, s LinkShapeInterface, hasStartLabel bool) linklayout.LinkSpec {
	return linklayout.LinkSpec{
		ID:                id,
		SourceID:          srcID,
		TargetID:          dstID,
		StartOrientation:  linklayout.Orientation(s.GetStartOrientation()),
		EndOrientation:    linklayout.Orientation(s.GetEndOrientation()),
		StartRatio:        s.GetStartRatio(),
		EndRatio:          s.GetEndRatio(),
		CornerOffsetRatio: s.GetCornerOffsetRatio(),
		HasStartLabel:     hasStartLabel,
	}
}

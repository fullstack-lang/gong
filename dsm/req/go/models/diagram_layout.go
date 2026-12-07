package models

import (
	"fmt"
	"math"
	"slices"

	"github.com/fullstack-lang/gong/lib/svg/go/linklayout"
)

type reqLayoutNode struct {
	obj      *SpecObject
	shape    *SpecObjectShape
	children []*reqLayoutNode
	parent   *reqLayoutNode
}

func createsReqLayoutCycle(parent, candidateChild *reqLayoutNode) bool {
	for cur := parent; cur != nil; cur = cur.parent {
		if cur == candidateChild {
			return true
		}
	}
	return false
}

func (stager *Stager) getCurrentDiagram() *DiagramReq {
	for _, d := range stager.stage.GetInstancesSorted[*DiagramReq]() {
		if d.IsChecked {
			return d
		}
	}
	return nil
}

// Layout arranges all visible SpecObject_Shapes and routes all visible SpecRelation_Shapes
// on the DiagramReq according to the Specification -> SpecHierarchy structure (and traceability
// relations for standalone SpecObjects) and each node's concrete LayoutDirection
// (Vertical: children side-by-side horizontally below parent;
// Horizontal: children stacked vertically and indented below parent).
func (diagram *DiagramReq) Layout(stager *Stager) {
	layoutDiagram(diagram, stager)
}

// LayoutLinks optimizes all visible SpecRelation_Shapes routes on the diagram
// without moving SpecObject_Shapes.
func (diagram *DiagramReq) LayoutLinks() bool {
	return layoutDiagramLinks(diagram)
}

func layoutDiagram(diagram *DiagramReq, stager *Stager) (hasChanged bool) {
	if diagram == nil || stager == nil || stager.stage == nil {
		return false
	}
	stage := stager.stage

	nodeByObj := make(map[*SpecObject]*reqLayoutNode)
	for _, sh := range diagram.SpecObject_Shapes {
		if sh == nil || sh.SpecObject == nil || sh.GetIsHidden() {
			continue
		}
		sh.SetReceiver(sh)
		if sh.GetWidth() <= 0 {
			sh.SetWidth(diagram.GetDefaultBoxWidth())
			hasChanged = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(diagram.GetDefaultBoxHeigth())
			hasChanged = true
		}
		if _, exists := nodeByObj[sh.SpecObject]; !exists {
			nodeByObj[sh.SpecObject] = &reqLayoutNode{
				obj:   sh.SpecObject,
				shape: sh,
			}
		}
	}

	if len(nodeByObj) == 0 {
		return hasChanged
	}

	var owningLibrary *Library
	for _, lib := range stage.GetInstancesSorted[*Library]() {
		if slices.Contains(lib.Diagrams, diagram) {
			owningLibrary = lib
			break
		}
	}
	if owningLibrary == nil {
		owningLibrary = stager.getRootLibrary()
	}

	var orderedSpecs []*Specification
	seenSpecs := make(map[*Specification]bool)
	addSpec := func(sp *Specification) {
		if sp != nil && !seenSpecs[sp] {
			seenSpecs[sp] = true
			orderedSpecs = append(orderedSpecs, sp)
		}
	}
	if owningLibrary != nil {
		for _, sp := range owningLibrary.Specifications {
			addSpec(sp)
		}
	}
	for _, sp := range stage.GetInstancesByOrder[*Specification]() {
		addSpec(sp)
	}

	var orderedObjs []*SpecObject
	seenObjs := make(map[*SpecObject]bool)
	recordObj := func(so *SpecObject) {
		if so != nil && !seenObjs[so] {
			seenObjs[so] = true
			orderedObjs = append(orderedObjs, so)
		}
	}

	attachChild := func(parent, child *reqLayoutNode) {
		if parent == nil || child == nil || child.parent != nil || parent == child || createsReqLayoutCycle(parent, child) {
			return
		}
		parent.children = append(parent.children, child)
		child.parent = parent
	}

	rootSpecOfObj := make(map[*SpecObject]*Specification)

	var visitHierarchy func(spec *Specification, sh *SpecHierarchy, nearestVisibleParent *reqLayoutNode, visited map[*SpecHierarchy]bool)
	visitHierarchy = func(spec *Specification, sh *SpecHierarchy, nearestVisibleParent *reqLayoutNode, visited map[*SpecHierarchy]bool) {
		if sh == nil || visited[sh] {
			return
		}
		visited[sh] = true

		nextParent := nearestVisibleParent
		if sh.Object != nil {
			recordObj(sh.Object)
			if _, ok := rootSpecOfObj[sh.Object]; !ok {
				rootSpecOfObj[sh.Object] = spec
			}
			if node, ok := nodeByObj[sh.Object]; ok {
				if nearestVisibleParent != nil {
					attachChild(nearestVisibleParent, node)
				}
				nextParent = node
			}
		}

		for _, child := range sh.Children {
			visitHierarchy(spec, child, nextParent, visited)
		}
	}

	for _, spec := range orderedSpecs {
		visited := make(map[*SpecHierarchy]bool)
		for _, rootSH := range spec.Children {
			visitHierarchy(spec, rootSH, nil, visited)
		}
	}

	if owningLibrary != nil {
		for _, so := range owningLibrary.SpecObjects {
			recordObj(so)
		}
	}
	for _, so := range stage.GetInstancesByOrder[*SpecObject]() {
		recordObj(so)
	}
	for _, sh := range diagram.SpecObject_Shapes {
		if sh != nil {
			recordObj(sh.SpecObject)
		}
	}

	// Fallback hierarchy for visible SpecObjects without a visible SpecHierarchy parent:
	// in ReqIF traceability, Source (derived/refining requirement) points to Target (upstream parent),
	// so place unparented Source below Target unless both are sibling roots of the same Specification.
	for _, rsh := range diagram.SpecRelation_Shapes {
		if rsh == nil || rsh.GetIsHidden() || rsh.SpecRelation == nil {
			continue
		}
		rel := rsh.SpecRelation
		if rel.Source == nil || rel.Target == nil {
			continue
		}
		srcNode, okS := nodeByObj[rel.Source]
		dstNode, okD := nodeByObj[rel.Target]
		if !okS || !okD || srcNode.parent != nil {
			continue
		}
		srcSpec := rootSpecOfObj[rel.Source]
		dstSpec := rootSpecOfObj[rel.Target]
		if srcSpec != nil && srcSpec == dstSpec {
			continue
		}
		attachChild(dstNode, srcNode)
	}

	var rootNodes []*reqLayoutNode
	for _, so := range orderedObjs {
		if n, ok := nodeByObj[so]; ok && n.parent == nil {
			rootNodes = append(rootNodes, n)
		}
	}

	nextX := 50.0
	startY := 50.0
	margin := 50.0

	for _, root := range rootNodes {
		maxX, _, rootChanged := layoutReqDFS(root, nextX, startY, margin)
		if rootChanged {
			hasChanged = true
		}
		nextX = maxX
	}

	if layoutDiagramLinks(diagram) {
		hasChanged = true
	}

	return hasChanged
}

func layoutReqDFS(node *reqLayoutNode, currentX float64, currentY float64, margin float64) (float64, float64, bool) {
	hasChanged := false
	if math.Abs(node.shape.GetX()-currentX) > 1e-4 {
		node.shape.SetX(currentX)
		hasChanged = true
	}
	if math.Abs(node.shape.GetY()-currentY) > 1e-4 {
		node.shape.SetY(currentY)
		hasChanged = true
	}

	w := node.shape.GetWidth()
	h := node.shape.GetHeight()

	if len(node.children) == 0 {
		return currentX + w + margin, currentY + h + margin, hasChanged
	}

	maxX := currentX + w + margin
	maxY := currentY + h + margin

	layoutDirection := GetConcreteLayoutDirection(node.shape)

	if layoutDirection == Vertical {
		// Children are arranged horizontally side-by-side below the parent.
		childX := currentX

		isParentHorizontal := false
		if node.parent != nil && GetConcreteLayoutDirection(node.parent.shape) == Horizontal {
			isParentHorizontal = true
		}

		if isParentHorizontal {
			childX = currentX + w/2.0 + margin
		}

		verticalGap := 90.0
		childY := currentY + h + verticalGap

		for _, child := range node.children {
			childMaxX, childMaxY, childChanged := layoutReqDFS(child, childX, childY, margin)
			if childChanged {
				hasChanged = true
			}
			childX = childMaxX

			if childMaxX > maxX {
				maxX = childMaxX
			}
			if childMaxY > maxY {
				maxY = childMaxY
			}
		}

		if !isParentHorizontal {
			newParentX := node.children[0].shape.GetX()
			if math.Abs(node.shape.GetX()-newParentX) > 1e-4 {
				node.shape.SetX(newParentX)
				hasChanged = true
			}
		}

		parentRight := node.shape.GetX() + w + margin
		if parentRight > maxX {
			maxX = parentRight
		}
		if childX > maxX {
			maxX = childX
		}
	} else {
		// Children are arranged vertically in an indented tree below the parent.
		verticalMargin := 36.0
		childY := currentY + h + verticalMargin
		for _, child := range node.children {
			childMaxX, childMaxY, childChanged := layoutReqDFS(child, currentX+w/2.0+margin, childY, margin)
			if childChanged {
				hasChanged = true
			}
			childY = (childMaxY - margin) + verticalMargin

			if childMaxX > maxX {
				maxX = childMaxX
			}
			if childMaxY > maxY {
				maxY = childMaxY
			}
		}
		maxY = (childY - verticalMargin) + margin
	}

	return maxX, maxY, hasChanged
}

func layoutDiagramLinks(diagram *DiagramReq) (hasChanged bool) {
	if diagram == nil {
		return false
	}

	var boxes []linklayout.Box
	objID := make(map[*SpecObject]string)

	for i, sh := range diagram.SpecObject_Shapes {
		if sh == nil || sh.GetIsHidden() || sh.SpecObject == nil {
			continue
		}
		if _, exists := objID[sh.SpecObject]; exists {
			continue
		}
		id := fmt.Sprintf("so:%d:%s", i, sh.SpecObject.Name)
		objID[sh.SpecObject] = id
		boxes = append(boxes, linklayout.Box{
			ID:     id,
			X:      sh.GetX(),
			Y:      sh.GetY(),
			Width:  sh.GetWidth(),
			Height: sh.GetHeight(),
		})
	}

	var relSpecs []linklayout.LinkSpec
	var relShapes []*SpecRelationShape

	for i, rsh := range diagram.SpecRelation_Shapes {
		if rsh == nil || rsh.GetIsHidden() || rsh.SpecRelation == nil {
			continue
		}
		rel := rsh.SpecRelation
		if rel.Source == nil || rel.Target == nil {
			continue
		}
		srcID, okS := objID[rel.Source]
		dstID, okD := objID[rel.Target]
		if !okS || !okD {
			continue
		}
		relSpecs = append(relSpecs, linklayout.LinkSpec{
			ID:                fmt.Sprintf("sr:%d:%s", i, rsh.Name),
			SourceID:          srcID,
			TargetID:          dstID,
			StartOrientation:  linklayout.Orientation(rsh.GetStartOrientation()),
			EndOrientation:    linklayout.Orientation(rsh.GetEndOrientation()),
			StartRatio:        rsh.GetStartRatio(),
			EndRatio:          rsh.GetEndRatio(),
			CornerOffsetRatio: rsh.GetCornerOffsetRatio(),
			HasEndLabel:       true,
		})
		relShapes = append(relShapes, rsh)
	}

	if len(relSpecs) == 0 {
		return false
	}

	routes := linklayout.OptimizeLinks(linklayout.Problem{
		Boxes:   boxes,
		Links:   relSpecs,
		Options: linklayout.DefaultOptions(),
	})

	for i, r := range routes {
		shape := relShapes[i]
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

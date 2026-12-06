package models

import (
	"math"
	"slices"
)

type bookLayoutNode struct {
	shape    LayoutConcreteType
	children []*bookLayoutNode
	parent   *bookLayoutNode
}

func createsLayoutCycle(parent, candidateChild *bookLayoutNode) bool {
	for cur := parent; cur != nil; cur = cur.parent {
		if cur == candidateChild {
			return true
		}
	}
	return false
}

// Layout arranges all visible shapes on the DiagramBook according to the
// Book -> Chapter -> Paragraph / Image / SubChapter hierarchy and each node's
// concrete LayoutDirection (Vertical: children side-by-side horizontally below parent;
// Horizontal: children stacked vertically and indented below parent).
func (diagram *DiagramBook) Layout(stager *Stager) {
	layoutDiagram(diagram, stager)
}

func layoutDiagram(diagram *DiagramBook, stager *Stager) (hasChanged bool) {
	if diagram == nil || stager == nil || stager.stage == nil {
		return false
	}
	stage := stager.stage

	bookNodeByElem := make(map[*Book]*bookLayoutNode)
	for _, sh := range diagram.Book_Shapes {
		if sh == nil || sh.Book == nil || sh.GetIsHidden() {
			continue
		}
		if sh.GetWidth() <= 0 {
			sh.SetWidth(diagram.GetDefaultBoxWidth() + 60)
			hasChanged = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(diagram.GetDefaultBoxHeigth())
			hasChanged = true
		}
		if _, exists := bookNodeByElem[sh.Book]; !exists {
			bookNodeByElem[sh.Book] = &bookLayoutNode{shape: sh}
		}
	}

	chapterNodeByElem := make(map[*Chapter]*bookLayoutNode)
	for _, sh := range diagram.Chapter_Shapes {
		if sh == nil || sh.Chapter == nil || sh.GetIsHidden() {
			continue
		}
		if sh.GetWidth() <= 0 {
			sh.SetWidth(diagram.GetDefaultBoxWidth())
			hasChanged = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(diagram.GetDefaultBoxHeigth())
			hasChanged = true
		}
		if _, exists := chapterNodeByElem[sh.Chapter]; !exists {
			chapterNodeByElem[sh.Chapter] = &bookLayoutNode{shape: sh}
		}
	}

	paraNodeByElem := make(map[*Paragraph]*bookLayoutNode)
	for _, sh := range diagram.Paragraph_Shapes {
		if sh == nil || sh.Paragraph == nil || sh.GetIsHidden() {
			continue
		}
		if sh.GetWidth() <= 0 {
			sh.SetWidth(diagram.GetDefaultBoxWidth())
			hasChanged = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(diagram.GetDefaultBoxHeigth())
			hasChanged = true
		}
		if _, exists := paraNodeByElem[sh.Paragraph]; !exists {
			paraNodeByElem[sh.Paragraph] = &bookLayoutNode{shape: sh}
		}
	}

	imageNodeByElem := make(map[*Image]*bookLayoutNode)
	for _, sh := range diagram.Image_Shapes {
		if sh == nil || sh.Image == nil || sh.GetIsHidden() {
			continue
		}
		if sh.GetWidth() <= 0 {
			sh.SetWidth(diagram.GetDefaultBoxWidth())
			hasChanged = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(diagram.GetDefaultBoxHeigth())
			hasChanged = true
		}
		if _, exists := imageNodeByElem[sh.Image]; !exists {
			imageNodeByElem[sh.Image] = &bookLayoutNode{shape: sh}
		}
	}

	if len(bookNodeByElem) == 0 && len(chapterNodeByElem) == 0 && len(paraNodeByElem) == 0 && len(imageNodeByElem) == 0 {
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

	var orderedBooks []*Book
	seenBooks := make(map[*Book]bool)
	addBookOrder := func(b *Book) {
		if b != nil && !seenBooks[b] {
			seenBooks[b] = true
			orderedBooks = append(orderedBooks, b)
		}
	}
	if owningLibrary != nil {
		for _, b := range owningLibrary.Books {
			addBookOrder(b)
		}
	}
	for _, b := range stage.GetInstancesByOrder[*Book]() {
		addBookOrder(b)
	}
	for _, sh := range diagram.Book_Shapes {
		if sh != nil {
			addBookOrder(sh.Book)
		}
	}

	var orderedChapters []*Chapter
	seenChapters := make(map[*Chapter]bool)
	var orderedParagraphs []*Paragraph
	seenParagraphs := make(map[*Paragraph]bool)
	var orderedImages []*Image
	seenImages := make(map[*Image]bool)

	recordImage := func(img *Image) {
		if img != nil && !seenImages[img] {
			seenImages[img] = true
			orderedImages = append(orderedImages, img)
		}
	}

	attachChild := func(parent, child *bookLayoutNode) {
		if parent == nil || child == nil || child.parent != nil || parent == child || createsLayoutCycle(parent, child) {
			return
		}
		parent.children = append(parent.children, child)
		child.parent = parent
	}

	wireParagraphImages := func(p *Paragraph) {
		if p == nil {
			return
		}
		pNode := paraNodeByElem[p]
		for _, img := range p.Images {
			recordImage(img)
			if pNode != nil {
				if imgNode, ok := imageNodeByElem[img]; ok {
					attachChild(pNode, imgNode)
				}
			}
		}
	}

	var visitChapter func(ch *Chapter)
	visitChapter = func(ch *Chapter) {
		if ch == nil || seenChapters[ch] {
			return
		}
		seenChapters[ch] = true
		orderedChapters = append(orderedChapters, ch)

		chNode := chapterNodeByElem[ch]

		for _, p := range ch.Paragraphs {
			if p == nil {
				continue
			}
			if !seenParagraphs[p] {
				seenParagraphs[p] = true
				orderedParagraphs = append(orderedParagraphs, p)
			}
			if chNode != nil {
				if pNode, ok := paraNodeByElem[p]; ok {
					attachChild(chNode, pNode)
				}
			}
		}

		for _, img := range ch.Images {
			recordImage(img)
			if chNode != nil {
				if imgNode, ok := imageNodeByElem[img]; ok {
					attachChild(chNode, imgNode)
				}
			}
		}

		for _, sub := range ch.SubChapters {
			if sub == nil {
				continue
			}
			if chNode != nil {
				if subNode, ok := chapterNodeByElem[sub]; ok {
					attachChild(chNode, subNode)
				}
			}
		}

		for _, p := range ch.Paragraphs {
			wireParagraphImages(p)
		}

		for _, sub := range ch.SubChapters {
			visitChapter(sub)
		}
	}

	for _, b := range orderedBooks {
		bNode := bookNodeByElem[b]
		for _, ch := range b.Chapters {
			if ch == nil {
				continue
			}
			if bNode != nil {
				if chNode, ok := chapterNodeByElem[ch]; ok {
					attachChild(bNode, chNode)
				}
			}
			visitChapter(ch)
		}
	}

	for _, ch := range stage.GetInstancesByOrder[*Chapter]() {
		visitChapter(ch)
	}
	for _, p := range stage.GetInstancesByOrder[*Paragraph]() {
		if !seenParagraphs[p] {
			seenParagraphs[p] = true
			orderedParagraphs = append(orderedParagraphs, p)
		}
		wireParagraphImages(p)
	}
	if owningLibrary != nil {
		for _, img := range owningLibrary.Images {
			recordImage(img)
		}
	}
	for _, img := range stage.GetInstancesByOrder[*Image]() {
		recordImage(img)
	}

	// Collect root layout nodes (visible shapes whose direct parent is not visible on the diagram)
	// in deterministic hierarchical order: Books -> Chapters -> Paragraphs -> Images.
	var rootNodes []*bookLayoutNode
	for _, b := range orderedBooks {
		if n, ok := bookNodeByElem[b]; ok && n.parent == nil {
			rootNodes = append(rootNodes, n)
		}
	}
	for _, ch := range orderedChapters {
		if n, ok := chapterNodeByElem[ch]; ok && n.parent == nil {
			rootNodes = append(rootNodes, n)
		}
	}
	for _, p := range orderedParagraphs {
		if n, ok := paraNodeByElem[p]; ok && n.parent == nil {
			rootNodes = append(rootNodes, n)
		}
	}
	for _, img := range orderedImages {
		if n, ok := imageNodeByElem[img]; ok && n.parent == nil {
			rootNodes = append(rootNodes, n)
		}
	}

	nextX := 50.0
	startY := 50.0
	margin := 50.0

	for _, root := range rootNodes {
		maxX, _, rootChanged := layoutBookDFS(root, nextX, startY, margin)
		if rootChanged {
			hasChanged = true
		}
		nextX = maxX
	}

	return hasChanged
}

func layoutBookDFS(node *bookLayoutNode, currentX float64, currentY float64, margin float64) (float64, float64, bool) {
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
		if node.parent != nil {
			if GetConcreteLayoutDirection(node.parent.shape) == Horizontal {
				isParentHorizontal = true
			}
		}

		if isParentHorizontal {
			childX = currentX + w/2.0 + margin
		}

		for _, child := range node.children {
			childMaxX, childMaxY, childChanged := layoutBookDFS(child, childX, currentY+h*2.0, margin)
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
		verticalMargin := 15.0
		childY := currentY + h + verticalMargin
		for _, child := range node.children {
			childMaxX, childMaxY, childChanged := layoutBookDFS(child, currentX+w/2.0+margin, childY, margin)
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

// generated code (do not edit)
package models

import (
	"log"
	"math/rand/v2"
	"slices"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func addAssociationShapeToDiagram[
	ATstart AbstractType,
	ATend AbstractType,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType // the association concrete type shape
	},
	ACT_ Gongstruct](stager *Stager, start ATstart, end ATend, shapes *[]ACT) {
	stage := stager.stage
	_ = stage

	compositionShape := newConcreteAssociation(start, end, shapes)
	compositionShape.StageVoid(stager.stage)
}

func onAddAssociationShape[
	ATstart AbstractType,
	ATend AbstractType,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct,
](
	stager *Stager, start ATstart, end ATend, shapes *[]ACT,
) func() {
	return func() {
		addAssociationShapeToDiagram(stager, start, end, shapes)
		stager.stage.Commit()
	}
}

func onRemoveAssociationShape[
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct](stager *Stager, compositionShape ACT, shapes *[]ACT) func() {
	return func() {
		compositionShape.UnstageVoid(stager.stage)
		idx := slices.Index(*shapes, compositionShape)
		*shapes = slices.Delete(*shapes, idx, idx+1)
		stager.stage.Commit()
	}
}

func setCallbacksElementInDiagram[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct](
	stager *Stager,
	node *tree.Node,
	diagram DiagramIF,
	element AT,
	parentElement AT,
	elementsWhoseNodeIsExpanded *[]AT,
	shapes *[]CT,
	shapesMap map[AT]CT,
	compositionShape ACT,
	compositionShapes *[]ACT,
) {
	node.OnIsCheckedChanged = func(isChecked bool) {
		shape := shapesMap[element]
		if isChecked {
			if shape != nil {
				log.Panic("adding a shape to an already product shape")
			}
			shape = newShapeToDiagram(element, diagram, shapes, stager, node.ClientOnY)
			shapesMap[element] = shape

			if parentElement != nil {
				if parentShape, ok := shapesMap[parentElement]; ok {
					if compositionShapes != nil {
						addAssociationShapeToDiagram(stager, parentElement, element, compositionShapes)

						if diagram.GetIsInAutoLayoutMode() {
							if autoLayouter, ok := diagram.(interface{ Layout(stager *Stager) }); ok {
								autoLayouter.Layout(stager)
							}
						} else {
							var siblingsCount int
							for _, compShape := range *compositionShapes {
								if compShape.GetAbstractStartElement() == parentElement {
									siblingsCount++
								}
							}

							var isHorizontal bool
							if pShape, ok := any(parentShape).(LayoutConcreteType); ok {
								if GetConcreteLayoutDirection(pShape) == Horizontal {
									isHorizontal = true
								}
							}

							if isHorizontal {
								shape.SetX(parentShape.GetX() + parentShape.GetWidth()/2.0 + 50.0)
								shape.SetY(parentShape.GetY() + parentShape.GetHeight() + 50.0 + float64(siblingsCount-1)*parentShape.GetHeight()*1.2)

								if len(*compositionShapes) > 0 {
									newCompositionShape := (*compositionShapes)[len(*compositionShapes)-1]
									newCompositionShape.SetStartOrientation(ORIENTATION_VERTICAL)
									newCompositionShape.SetEndOrientation(ORIENTATION_HORIZONTAL)
									newCompositionShape.SetCornerOffsetRatio(1.5)
								}
							} else {
								var isGrandParentHorizontal bool
								for _, compShape := range *compositionShapes {
									if compShape.GetAbstractEndElement() == any(parentElement).(AbstractType) {
										grandParentElement := compShape.GetAbstractStartElement()
										if grandParentElement != nil {
											if grandParentShape, ok := shapesMap[grandParentElement.(AT)]; ok {
												if gpShape, ok := any(grandParentShape).(LayoutConcreteType); ok {
													if GetConcreteLayoutDirection(gpShape) == Horizontal {
														isGrandParentHorizontal = true
													}
												}
											}
										}
									}
								}

								if isGrandParentHorizontal {
									shape.SetX(parentShape.GetX() + parentShape.GetWidth()/2.0 + 50.0 + float64(siblingsCount-1)*parentShape.GetWidth()*1.2)
								} else {
									shape.SetX(parentShape.GetX() + float64(siblingsCount-1)*parentShape.GetWidth()*1.2)
								}
								shape.SetY(parentShape.GetY() + parentShape.GetHeight()*2.0)

								if len(*compositionShapes) > 0 {
									newCompositionShape := (*compositionShapes)[len(*compositionShapes)-1]
									newCompositionShape.SetStartOrientation(ORIENTATION_VERTICAL)
									newCompositionShape.SetEndOrientation(ORIENTATION_VERTICAL)
									ratio := (shape.GetY() - parentShape.GetY()) / parentShape.GetHeight()
									newCompositionShape.SetCornerOffsetRatio((ratio-1.0)/2.0 + 1.0)
								}
							}
						}
					}
				}
			} else if diagram.GetIsInAutoLayoutMode() {
				if autoLayouter, ok := diagram.(interface{ Layout(stager *Stager) }); ok {
					autoLayouter.Layout(stager)
				}
			}
			stager.stage.Commit()
		} else {
			if shape == nil {
				log.Panic("remove a non existing shape to product")
			}
			shape.UnstageVoid(stager.stage)
			idx := slices.Index(*shapes, shape)
			*shapes = slices.Delete(*shapes, idx, idx+1)
			stager.stage.Commit()
		}
	}

	node.OnIsExpandedChange = func(isExpanded bool) {
		if isExpanded {
			if slices.Index(*elementsWhoseNodeIsExpanded, element) == -1 {
				*elementsWhoseNodeIsExpanded = append(*elementsWhoseNodeIsExpanded, element)
			}
		} else {
			if idx := slices.Index(*elementsWhoseNodeIsExpanded, element); idx != -1 {
				*elementsWhoseNodeIsExpanded = slices.Delete(*elementsWhoseNodeIsExpanded, idx, idx+1)
			}
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}

	node.OnNameChange = func(newName string) {
		element.SetName(newName)
		element.SetIsInRenameMode(false)
		stager.stage.Commit()
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
		}
	}

	node.OnIsSecondCheckboxCheckedChanged = func(isChecked bool) {
		if isChecked {
			compositionShape := newConcreteAssociation(parentElement, element, compositionShapes)
			if parentShape, ok := shapesMap[parentElement]; ok && shapesMap[element] != nil {
				shape := shapesMap[element]
				ratio := (shape.GetY() - parentShape.GetY()) / parentShape.GetHeight()
				compositionShape.SetCornerOffsetRatio((ratio-1.0)/2.0 + 1.0)
			}
			compositionShape.StageVoid(stager.stage)
			stager.stage.Commit()
		} else {
			compositionShape.UnstageVoid(stager.stage)
			idx := slices.Index(*compositionShapes, compositionShape)
			*compositionShapes = slices.Delete(*compositionShapes, idx, idx+1)
			stager.stage.Commit()
		}
	}

	node.OnClick = func(frontNode *tree.Node) {
		clearStagerNavigationHighlight(stager)
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
		}
		if shape, ok := shapesMap[element]; ok && shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

// setCallbacksElementInDiagramWithoutLink handles the update event for an element in the diagram without a link
func setCallbacksElementInDiagramWithoutLink[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	ParentAT interface {
		*ParentAT_
		AbstractType
	},
	ParentAT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct](
	stager *Stager,
	node *tree.Node,
	diagram DiagramIF,
	element AT,
	parentElement ParentAT,
	elementsWhoseNodeIsExpanded *[]AT,
	shapes *[]CT,
	shapesMap map[AT]CT,
) {
	node.OnIsCheckedChanged = func(isChecked bool) {
		shape := shapesMap[element]
		if isChecked {
			if shape != nil {
				log.Panic("adding a shape to an already existing shape")
			}
			shape = newShapeToDiagram(element, diagram, shapes, stager, node.ClientOnY)
			shapesMap[element] = shape
			if diagram.GetIsInAutoLayoutMode() {
				if autoLayouter, ok := diagram.(interface{ Layout(stager *Stager) }); ok {
					autoLayouter.Layout(stager)
				}
			}
			stager.stage.Commit()
		} else {
			if shape == nil {
				log.Panic("remove a non existing shape to diagram")
			}
			shape.UnstageVoid(stager.stage)
			idx := slices.Index(*shapes, shape)
			*shapes = slices.Delete(*shapes, idx, idx+1)
			stager.stage.Commit()
		}
	}

	node.OnIsExpandedChange = func(isExpanded bool) {
		if isExpanded {
			if slices.Index(*elementsWhoseNodeIsExpanded, element) == -1 {
				*elementsWhoseNodeIsExpanded = append(*elementsWhoseNodeIsExpanded, element)
			}
		} else {
			if idx := slices.Index(*elementsWhoseNodeIsExpanded, element); idx != -1 {
				*elementsWhoseNodeIsExpanded = slices.Delete(*elementsWhoseNodeIsExpanded, idx, idx+1)
			}
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}

	node.OnNameChange = func(newName string) {
		element.SetName(newName)
		element.SetIsInRenameMode(false)
		stager.stage.Commit()
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
		}
	}

	node.OnClick = func(frontNode *tree.Node) {
		clearStagerNavigationHighlight(stager)
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
		}
		if shape, ok := shapesMap[element]; ok && shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

func setCallbacksExpandableNode[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
](
	stager *Stager,
	node *tree.Node,
	element AT,
	elementsWhoseNodeIsExpanded *[]AT,
) {
	node.OnIsExpandedChange = func(isExpanded bool) {
		if isExpanded {
			if slices.Index(*elementsWhoseNodeIsExpanded, element) == -1 {
				*elementsWhoseNodeIsExpanded = append(*elementsWhoseNodeIsExpanded, element)
			}
		} else {
			if idx := slices.Index(*elementsWhoseNodeIsExpanded, element); idx != -1 {
				*elementsWhoseNodeIsExpanded = slices.Delete(*elementsWhoseNodeIsExpanded, idx, idx+1)
			}
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}

	node.OnClick = func(frontNode *tree.Node) {
		clearStagerNavigationHighlight(stager)
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
		}
		clearShapeAppearanceForm(stager)
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

func newShapeToDiagram[AT AbstractType, CT interface {
	*S
	RectShapeInterface
	ConcreteType
}, S Gongstruct](
	abstractElement AT,
	diagram DiagramIF,
	shapes *[]CT,
	stager *Stager,
	clientOnY float64,
) CT {
	shape := CT(new(S))
	shape.StageVoid(stager.stage)
	shape.SetAbstractElement(abstractElement)
	shape.SetName(abstractElement.GetName() + "-" + diagram.GetName())
	shape.SetHeight(diagram.GetDefaultBoxHeigth())
	shape.SetWidth(diagram.GetDefaultBoxWidth())

	zoom := 1.0
	var panX, panY float64
	if svgObj := stager.GetSvgObject(); svgObj != nil {
		if svgObj.Zoom != 0 {
			zoom = svgObj.Zoom
		}
		panX = svgObj.PanX
		panY = svgObj.PanY
	}

	shape.SetX((100+panX)/zoom + rand.Float64()*100.0)

	if clientOnY != 0 {
		shape.SetY((clientOnY + panY) / zoom)
	} else {
		shape.SetY((100+panY)/zoom + rand.Float64()*100.0)
	}
	*shapes = append(*shapes, shape)

	return shape
}

func svgRect[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	diagram DiagramIF, // might be ni
	shape CT,
	layer *svg.Layer,
) *svg.Rect {
	abstractElement := shape.GetAbstractElement()

	rect := new(svg.Rect)
	rect.Name = abstractElement.GetName()
	rect.Stroke = svg.Black.ToString()
	rect.StrokeWidth = 2
	rect.StrokeOpacity = 1
	rect.X = shape.GetX()
	rect.Y = shape.GetY()
	rect.Width = shape.GetWidth()
	rect.Height = shape.GetHeight()
	rect.RX = 15

	// rect is editable if diagram is not null
	rect.OnSelect = onSelectRectShape(stager, abstractElement, shape)

	if diagram.IsEditable() {
		rect.CanHaveBottomHandle = true
		rect.CanHaveLeftHandle = true
		rect.CanHaveRightHandle = true
		rect.CanHaveTopHandle = true

		rect.CanMoveHorizontaly = true
		rect.CanMoveVerticaly = true

		rect.OnMove = onMoveRectElement(stager, shape, true)
		rect.OnResize = onResizeRectElement(stager, shape)
		// for allowing later Stage() on the rect shape
		shape.SetReceiver(shape)
	}

	title := new(svg.RectAnchoredText)
	{
		title.Name = abstractElement.GetName()
		title.Stroke = ""
		title.StrokeWidth = 0
		title.StrokeOpacity = 0
		title.Color = svg.Black.ToString()
		title.FillOpacity = 1

		title.FontSize = "16px"
		title.X_Offset = 0
		title.Y_Offset = 0
		title.RectAnchorType = svg.RECT_CENTER_MIDDLE
		title.TextAnchorType = svg.TEXT_ANCHOR_CENTER

		rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, title)
		FormatRectTitle(stager, diagram, shape, rect, 0, 0)
	}

	syncRectPresentation(shape, rect)
	attachRectNavigationAndContextMenu(stager, diagram, abstractElement, shape, rect)

	layer.Rects = append(layer.Rects, rect)
	return rect
}

func syncRectPresentation(shape RectShapeInterface, rect *svg.Rect) {
	if shape == nil || rect == nil {
		return
	}
	if gs, ok := shape.(GongstructIF); ok {
		if _, valid := GongUnwrapInterface(gs); !valid {
			return
		}
	}
	var title *svg.RectAnchoredText
	if len(rect.RectAnchoredTexts) > 0 {
		title = rect.RectAnchoredTexts[0]
	}
	if shape.GetIsPresentationOverridden() {
		if shape.GetColor() != "" {
			rect.Color = shape.GetColor()
		}
		if shape.GetFillOpacity() != 0 {
			rect.FillOpacity = shape.GetFillOpacity()
		}
		if shape.GetStroke() != "" {
			rect.Stroke = shape.GetStroke()
		}
		if shape.GetStrokeWidth() != 0 {
			rect.StrokeWidth = shape.GetStrokeWidth()
		}
		if shape.GetStrokeOpacity() != 0 {
			rect.StrokeOpacity = shape.GetStrokeOpacity()
		}
		if shape.GetStrokeDashArray() != "" {
			rect.StrokeDashArray = shape.GetStrokeDashArray()
		}
		rect.RX = shape.GetRX()
		if title != nil {
			if shape.GetFontSize() != "" {
				title.FontSize = shape.GetFontSize()
			}
			if shape.GetFontWeight() != "" {
				title.FontWeight = shape.GetFontWeight()
			}
			if shape.GetFontColor() != "" {
				title.Color = shape.GetFontColor()
				if title.StrokeWidth > 0 {
					title.Stroke = shape.GetFontColor()
				}
			}
		}
	} else {
		shape.SetColor(rect.Color)
		shape.SetFillOpacity(rect.FillOpacity)
		shape.SetStroke(rect.Stroke)
		shape.SetStrokeWidth(rect.StrokeWidth)
		shape.SetStrokeOpacity(rect.StrokeOpacity)
		shape.SetStrokeDashArray(rect.StrokeDashArray)
		shape.SetRX(rect.RX)
		if title != nil {
			shape.SetFontSize(title.FontSize)
			shape.SetFontWeight(title.FontWeight)
			shape.SetFontColor(title.Color)
		}
	}
}

// FormatRectTitle sets and wraps the rect title from the original abstract element name
// accounting for any left and right margins (e.g. icons).
func FormatRectTitle[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	diagram DiagramIF,
	shape CT,
	rect *svg.Rect,
	leftMargin float64,
	rightMargin float64,
) {
	if len(rect.RectAnchoredTexts) == 0 {
		return
	}

	root := stager.GetRootLibrary()
	abstractElement := shape.GetAbstractElement()
	title := rect.RectAnchoredTexts[0]

	content := abstractElement.GetName()
	if diagram != nil && diagram.GetIsShowPrefix() {
		content = abstractElement.GetComputedPrefix() + " " + content
	}

	availableWidth := rect.Width - (leftMargin + rightMargin)
	if availableWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
		content = strutils.WrapStringPreservingNewlines(content, int(availableWidth/root.NbPixPerCharacter))
	}

	title.Content = content
	title.X_Offset = (leftMargin - rightMargin) / 2.0
	syncRectPresentation(shape, rect)
}

// AdjustRectTitleForLeftIcon adjusts the title's horizontal position and re-wraps
// the text from the raw abstract element name to account for space occupied by a left-aligned icon.
func AdjustRectTitleForLeftIcon[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	diagram DiagramIF,
	shape CT,
	rect *svg.Rect,
	occupiedLeftWidth float64,
) {
	FormatRectTitle(stager, diagram, shape, rect, occupiedLeftWidth, 0)
}

// FormatNoteRect sets up note styling and wraps the note text
func FormatNoteRect[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	diagram DiagramIF,
	shape CT,
	rect *svg.Rect,
) {
	rect.RX = 0
	rect.Color = "#FFF9C4"
	rect.FillOpacity = 1.0
	rect.Stroke = "#FBC02D"
	rect.StrokeWidth = 1.0

	if len(rect.RectAnchoredTexts) > 0 {
		abstractElement := shape.GetAbstractElement()
		content := abstractElement.GetName()
		if diagram != nil && diagram.GetIsShowPrefix() {
			content = abstractElement.GetComputedPrefix() + " " + content
		}

		margin := 20.0
		wrapWidth := rect.Width - margin
		root := stager.GetRootLibrary()
		if wrapWidth > 0 && root != nil && root.NbPixPerCharacter > 0 {
			content = strutils.WrapStringPreservingNewlines(content, int(wrapWidth/root.NbPixPerCharacter))
		}

		title := rect.RectAnchoredTexts[0]
		title.Content = content
		title.Stroke = ""
		title.StrokeWidth = 0
		title.StrokeOpacity = 0
		title.FontSize = ""
		title.TextAnchorType = svg.TEXT_ANCHOR_START
		title.RectAnchorType = svg.RECT_TOP_LEFT
		title.X_Offset = 10
		title.Y_Offset = 20
	}

	syncRectPresentation(shape, rect)
	if len(rect.RectAnchoredTexts) > 0 {
		rect.RectAnchoredTexts[0].Stroke = ""
		rect.RectAnchoredTexts[0].StrokeWidth = 0
		rect.RectAnchoredTexts[0].StrokeOpacity = 0
	}
}

func onSelectRectElement[AT AbstractType](
	stager *Stager,
	abstractElement AT,
) func() {
	return func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		if unwrapped, ok := GongUnwrapInterface(abstractElement); ok {
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(abstractElement, unwrapped.GongGetGongstructName())
			}
		}
		clearShapeAppearanceForm(stager)
		// update the tree because it contains the undo/redo calls
		stager.ux_tree()
	}
}

func onSelectRectShape[AT AbstractType, CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	abstractElement AT,
	shape CT,
) func() {
	return func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		if unwrapped, ok := GongUnwrapInterface(abstractElement); ok {
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(abstractElement, unwrapped.GongGetGongstructName())
			}
		}
		if shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		// update the tree because it contains the undo/redo calls
		stager.ux_tree()
	}
}

func onMoveRectElement[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	rectShape CT,
	suspendCallbacksOnPositionDiff bool,
) func(x, y float64) {
	return func(x, y float64) {
		rectShape.SetX(x)
		rectShape.SetY(y)

		if suspendCallbacksOnPositionDiff {
			// Issue #7, this will allow multiple rect to be moved together
			stager.stage.CommitWithSuspendedCallbacks()
			// update the tree because it contains the undo/redo calls
			stager.ux_tree()
			stager.button()
		} else {
			// if the position is different, no need to generates
			// the SVG updates with the semantic rules updates.
			stager.stage.CommitWithSuspendedCallbacks()
			stager.button()
		}
	}
}

func onResizeRectElement[CT interface {
	*CT_
	RectShapeInterface
	ConcreteType
}, CT_ Gongstruct](
	stager *Stager,
	rectShape CT,
) func(x, y, width, height float64) {
	return func(x, y, width, height float64) {
		rectShape.SetX(x)
		rectShape.SetY(y)
		rectShape.SetWidth(width)
		rectShape.SetHeight(height)

		stager.stage.Commit()
	}
}

func svgAssociationLink[AT AbstractType,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct](
	stager *Stager,
	startRect *svg.Rect,
	endRect *svg.Rect,
	shape ACT,
	productOfInterest AT,
	layer *svg.Layer,
	isDashed bool,
) (link *svg.Link) {
	if startRect == nil || endRect == nil {
		return
	}

	link = new(svg.Link)

	link.Name = startRect.Name + " to " + endRect.Name
	link.Stroke = svg.Black.ToString()
	link.StrokeWidth = 1.5
	link.StrokeOpacity = 1

	link.Type = svg.LINK_TYPE_FLOATING_ORTHOGONAL

	link.Start = startRect
	link.StartOrientation = svg.OrientationType(shape.GetStartOrientation())
	link.StartRatio = shape.GetStartRatio()

	link.End = endRect
	link.EndOrientation = svg.OrientationType(shape.GetEndOrientation())
	link.EndRatio = shape.GetEndRatio()
	link.HasEndArrow = true
	link.EndArrowSize = 10

	link.CornerOffsetRatio = shape.GetCornerOffsetRatio()
	link.CornerRadius = 5
	if isDashed {
		link.StrokeDashArray = "5 5"
	}

	syncLinkPresentation(shape, link)

	var activeDiagram DiagramIF
	for _, inst := range stager.stage.GetInstances() {
		if d, ok := inst.(DiagramIF); ok && d.GetIsChecked() {
			activeDiagram = d
			break
		}
	}
	attachLinkNavigationAndContextMenu(stager, activeDiagram, shape, link)

	link.OnSelect = func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		if unwrapped, ok := GongUnwrapInterface(productOfInterest); ok {
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(productOfInterest, unwrapped.GongGetGongstructName())
			}
		}
		if shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
	}

	link.OnChange = func(updatedLink *svg.Link) {
		shape.SetStartRatio(updatedLink.StartRatio)
		shape.SetEndRatio(updatedLink.EndRatio)
		shape.SetCornerOffsetRatio(updatedLink.CornerOffsetRatio)
		shape.SetStartOrientation(OrientationType(updatedLink.StartOrientation))
		shape.SetEndOrientation(OrientationType(updatedLink.EndOrientation))

		stager.stage.Commit()
	}

	layer.Links = append(layer.Links, link)

	return
}

func syncLinkPresentation(shape LinkShapeInterface, link *svg.Link) {
	if shape == nil || link == nil {
		return
	}
	if gs, ok := shape.(GongstructIF); ok {
		if _, valid := GongUnwrapInterface(gs); !valid {
			return
		}
	}
	if shape.GetIsPresentationOverridden() {
		if shape.GetStroke() != "" {
			link.Stroke = shape.GetStroke()
		}
		if shape.GetStrokeWidth() != 0 {
			link.StrokeWidth = shape.GetStrokeWidth()
		}
		if shape.GetStrokeOpacity() != 0 {
			link.StrokeOpacity = shape.GetStrokeOpacity()
		}
		if shape.GetStrokeDashArray() != "" {
			link.StrokeDashArray = shape.GetStrokeDashArray()
		}
		for _, txt := range link.TextAtArrowStart {
			if shape.GetFontSize() != "" {
				txt.FontSize = shape.GetFontSize()
			}
			if shape.GetFontColor() != "" {
				txt.Color = shape.GetFontColor()
				if txt.StrokeWidth > 0 {
					txt.Stroke = shape.GetFontColor()
				}
			}
		}
		for _, txt := range link.TextAtArrowEnd {
			if shape.GetFontSize() != "" {
				txt.FontSize = shape.GetFontSize()
			}
			if shape.GetFontColor() != "" {
				txt.Color = shape.GetFontColor()
				if txt.StrokeWidth > 0 {
					txt.Stroke = shape.GetFontColor()
				}
			}
		}
		for _, txt := range link.TextAtCorner {
			if shape.GetFontSize() != "" {
				txt.FontSize = shape.GetFontSize()
			}
			if shape.GetFontColor() != "" {
				txt.Color = shape.GetFontColor()
				if txt.StrokeWidth > 0 {
					txt.Stroke = shape.GetFontColor()
				}
			}
		}
	} else {
		shape.SetStroke(link.Stroke)
		shape.SetStrokeWidth(link.StrokeWidth)
		shape.SetStrokeOpacity(link.StrokeOpacity)
		shape.SetStrokeDashArray(link.StrokeDashArray)
	}
}

func svgAssociationLinkAsCT[AT AbstractType,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
		ConcreteType
	},
	ACT_ Gongstruct](
	stager *Stager,
	startRect *svg.Rect,
	endRect *svg.Rect,
	shape ACT,
	layer *svg.Layer,
	isDashed bool,
) (link *svg.Link) {
	if startRect == nil || endRect == nil {
		return
	}

	link = new(svg.Link)

	link.Name = startRect.Name + " to " + endRect.Name
	link.Stroke = svg.Black.ToString()
	link.StrokeWidth = 1.5
	link.StrokeOpacity = 1

	link.Type = svg.LINK_TYPE_FLOATING_ORTHOGONAL

	link.Start = startRect
	link.StartOrientation = svg.OrientationType(shape.GetStartOrientation())
	link.StartRatio = shape.GetStartRatio()

	link.End = endRect
	link.EndOrientation = svg.OrientationType(shape.GetEndOrientation())
	link.EndRatio = shape.GetEndRatio()
	link.HasEndArrow = true
	link.EndArrowSize = 10

	link.CornerOffsetRatio = shape.GetCornerOffsetRatio()
	link.CornerRadius = 5
	if isDashed {
		link.StrokeDashArray = "5 5"
	}

	syncLinkPresentation(shape, link)

	var activeDiagram DiagramIF
	for _, inst := range stager.stage.GetInstances() {
		if d, ok := inst.(DiagramIF); ok && d.GetIsChecked() {
			activeDiagram = d
			break
		}
	}
	attachLinkNavigationAndContextMenu(stager, activeDiagram, shape, link)

	link.OnSelect = func() {
		clearStagerNavigationHighlight(stager)
		stager.stage.CommitWithSuspendedCallbacks()
		elem := shape.GetAbstractElement()
		if unwrapped, ok := GongUnwrapInterface(elem); ok {
			if elemTyped, ok := unwrapped.(AT); ok && stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(elemTyped, unwrapped.GongGetGongstructName())
			}
		}
		if shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
	}

	link.OnChange = func(updatedLink *svg.Link) {
		shape.SetStartRatio(updatedLink.StartRatio)
		shape.SetEndRatio(updatedLink.EndRatio)
		shape.SetCornerOffsetRatio(updatedLink.CornerOffsetRatio)
		shape.SetStartOrientation(OrientationType(updatedLink.StartOrientation))
		shape.SetEndOrientation(OrientationType(updatedLink.EndOrientation))

		stager.stage.Commit()
	}

	layer.Links = append(layer.Links, link)

	return
}

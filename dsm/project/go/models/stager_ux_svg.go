package models

import (
	"log"

	"github.com/fullstack-lang/gong/lib/strutils"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func (stager *Stager) svg() {
	stager.svgStage.Reset()

	var diagram *Diagram
	{
		for diagram_ := range *stager.stage.GetInstancesSet[*Diagram]() {
			if diagram_.IsChecked {
				diagram = diagram_
			}
		}
	}

	if diagram == nil {
		stager.svgStage.Commit()
		return
	}
	svgObject := stager.generateSvgObject(diagram)

	stager.svgStage.StageBranch(svgObject)
	stager.svgObject = svgObject
	stager.svgObject.OnUpdate = stager.onUpdateSVG

	stager.svgStage.Commit()
}

// generateSvgObject creates and returns a new svg.SVG object representing the given diagram.
// It maps all visible domain shapes (Products, Tasks, Notes, Resources) and their associations
// to SVG elements (Rects, Links, Paths) on a single layer. It also populates the diagram's
// internal maps to link abstract elements with their visual SVG counterparts.
func (stager *Stager) generateSvgObject(diagram *Diagram) *svg.SVG {
	svgObject := (&svg.SVG{Name: `SVG`})
	stager.diagram = diagram

	svgObject.OverrideWidth = true
	svgObject.OverriddenWidth = diagram.Width
	svgObject.OverrideHeight = true
	svgObject.OverriddenHeight = diagram.Height

	diagram.map_Product_Rect = make(map[*Product]*svg.Rect)
	diagram.map_Task_Rect = make(map[*Task]*svg.Rect)
	diagram.map_Note_Rect = make(map[*Note]*svg.Rect)
	diagram.map_Resource_Rect = make(map[*Resource]*svg.Rect)

	diagram.map_SvgRect_ProductShape = make(map[*svg.Rect]*ProductShape)
	diagram.map_SvgRect_TaskShape = make(map[*svg.Rect]*TaskShape)
	diagram.map_SvgRect_NoteShape = make(map[*svg.Rect]*NoteShape)
	diagram.map_SvgRect_ResourceShape = make(map[*svg.Rect]*ResourceShape)

	// // to implement association between abstract elements by mouse drag
	// svgImpl := &svgProxy{
	// 	stager:  stager,
	// 	svg_:
	// 	diagram: diagram,
	// }
	// Impl = svgImpl

	svgObject.Name = diagram.Name
	svgObject.IsEditable = diagram.IsEditable()

	layer := (&svg.Layer{Name: "Layer 1"})
	svgObject.Layers = append(svgObject.Layers, layer)

	var dependencyArrowsLayer *svg.Layer
	if diagram.IsTimeDiagram {
		if diagram.IsResourceContributionTimeDiagram() {
			stager.generateResourceContributionTimeDiagram(diagram, svgObject)
		} else {
			stager.generateTimeDiagram(diagram, svgObject)
		}
		dependencyArrowsLayer = (&svg.Layer{Name: "Dependency Arrows Layer"})
		svgObject.Layers = append(svgObject.Layers, dependencyArrowsLayer)
	}

	notesLayer := (&svg.Layer{Name: "Notes Layer"})
	svgObject.Layers = append(svgObject.Layers, notesLayer)

	for _, productShape := range diagram.Product_Shapes {
		if productShape.IsHidden {
			continue
		}

		rect := svgRect(
			stager,
			diagram,
			productShape,
			layer)
		if !productShape.GetIsPresentationOverridden() {
			rect.RX = 3
			productShape.SetRX(rect.RX)
		}
		diagram.map_Product_Rect[productShape.Product] = rect
		diagram.map_SvgRect_ProductShape[rect] = productShape

		if productShape.Product.IsImport && productShape.Product.ReferencedProduct != nil {
			if len(rect.RectAnchoredTexts) > 0 {
				content := "🔗 " + productShape.Product.ReferencedProduct.Name
				if rect.Width > 0 {
					content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/stager.getRootLibrary().NbPixPerCharacter))
				}
				rect.RectAnchoredTexts[0].Content = content
			}
		} else if productShape.IsShowType && productShape.Product.ReferencedProduct != nil {
			if len(rect.RectAnchoredTexts) > 0 {
				content := productShape.Product.Name + " : " + productShape.Product.ReferencedProduct.Name
				if diagram != nil && diagram.GetIsShowPrefix() {
					content = productShape.Product.GetComputedPrefix() + " " + content
				}
				if rect.Width > 0 && stager.getRootLibrary() != nil && stager.getRootLibrary().NbPixPerCharacter > 0 {
					content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/stager.getRootLibrary().NbPixPerCharacter))
				}
				rect.RectAnchoredTexts[0].Content = content
			}
		}
	}

	for _, productCompositionShape := range diagram.ProductComposition_Shapes {
		if productCompositionShape.GetIsHidden() {
			continue
		}
		_ = productCompositionShape
		subProduct := productCompositionShape.Product
		parentProduct := subProduct.parentProduct

		if subProduct == nil || parentProduct == nil {
			log.Panic("There should be a subProduct and a parentProduct")
		}

		startRect := diagram.map_Product_Rect[parentProduct]
		endRect := diagram.map_Product_Rect[subProduct]

		if startRect == nil || endRect == nil {
			continue
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			productCompositionShape,
			// when one clicks on the link, this is the form of the parent product
			parentProduct,
			layer,
			false)
	}

	for _, productReferenceShape := range diagram.ProductReference_Shapes {
		if productReferenceShape.GetIsHidden() {
			continue
		}
		product := productReferenceShape.Product
		referencedProduct := productReferenceShape.ReferencedProduct

		if product == nil || referencedProduct == nil {
			log.Panic("There should be a product and a referencedProduct")
		}

		startRect := diagram.map_Product_Rect[product]
		endRect := diagram.map_Product_Rect[referencedProduct]

		if startRect == nil || endRect == nil {
			continue
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			productReferenceShape,
			product,
			layer,
			true)
	}

	for _, taskShape := range diagram.Task_Shapes {
		if taskShape.IsHidden {
			continue
		}

		// In a time diagram, task shapes are drawn as Gantt bars in generateTimeDiagram.
		// However, tasks that don't belong to any TaskGroup might not be rendered.
		// We still skip the generic Rect generation for all tasks if it's a Time Diagram.
		if diagram.IsTimeDiagram {
			continue
		}

		rect := svgRect(
			stager,
			diagram,
			taskShape,
			layer)
		diagram.map_Task_Rect[taskShape.Task] = rect
		diagram.map_SvgRect_TaskShape[rect] = taskShape

		if taskShape.Task.IsImport && taskShape.Task.ReferencedTask != nil {
			if len(rect.RectAnchoredTexts) > 0 {
				content := "🔗 " + taskShape.Task.ReferencedTask.Name
				if rect.Width > 0 {
					content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/stager.getRootLibrary().NbPixPerCharacter))
				}
				rect.RectAnchoredTexts[0].Content = content
			}
		}

		if taskShape.IsShowDate {
			dateText := new(svg.RectAnchoredText)
			dateText.Name = "Date"

			dateFormat := "2006-01-02"
			if diagram.DateFormat != "" {
				dateFormat = diagram.DateFormat
			}

			dateText.Content = taskShape.Task.Start.Format(dateFormat)

			if !taskShape.Task.IsMilestone {
				dateText.Content += " - " + taskShape.Task.End.Format(dateFormat)
			}

			dateText.Stroke = ""
			dateText.StrokeWidth = 0
			dateText.StrokeOpacity = 0
			dateText.Color = svg.Black.ToString()
			dateText.FillOpacity = 1
			dateText.FontSize = "12px"
			dateText.X_Offset = 0
			dateText.Y_Offset = 60
			dateText.RectAnchorType = svg.RECT_TOP
			dateText.TextAnchorType = svg.TEXT_ANCHOR_CENTER

			rect.RectAnchoredTexts = append(rect.RectAnchoredTexts, dateText)
		}

		if taskShape.Task.IsWithCompletion {
			rect.IsScalingProportionally = false
			distanceFromBorder := 10.0
			iconWidth := 25.0

			if path := createCompletionRectAnchoredPath(taskShape.Task.Completion, distanceFromBorder, distanceFromBorder); path != nil {
				rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, path)
			}

			// shift the text on the right
			AdjustRectTitleForLeftIcon(stager, diagram, taskShape, rect, distanceFromBorder+iconWidth)
		}
	}

	for _, taskCompositionShape := range diagram.TaskComposition_Shapes {
		if taskCompositionShape.GetIsHidden() {
			continue
		}
		_ = taskCompositionShape
		subTask := taskCompositionShape.Task
		parentTask := subTask.parentTask

		if subTask == nil || parentTask == nil {
			log.Panic("There should be a subTask and a parentTask")
		}

		startRect := diagram.map_Task_Rect[parentTask]
		endRect := diagram.map_Task_Rect[subTask]

		if startRect == nil || endRect == nil {
			continue
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			taskCompositionShape,
			parentTask,
			layer,
			false)
	}

	for _, taskInputShape := range diagram.TaskInputShapes {
		if taskInputShape.GetIsHidden() {
			continue
		}
		task := taskInputShape.Task
		product := taskInputShape.Product

		if task == nil || product == nil {
			log.Panic("There should be a task and a product")
		}

		startRect := diagram.map_Product_Rect[product]
		endRect := diagram.map_Task_Rect[task]

		if startRect == nil || endRect == nil {
			continue
		}

		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			taskInputShape,
			task,
			targetLayer,
			true,
		)
	}

	for _, taskOutputShape := range diagram.TaskOutputShapes {
		if taskOutputShape.GetIsHidden() {
			continue
		}
		task := taskOutputShape.Task
		product := taskOutputShape.Product

		if task == nil || product == nil {
			log.Panic("There should be a task and a product")
		}

		startRect := diagram.map_Task_Rect[task]
		endRect := diagram.map_Product_Rect[product]

		if startRect == nil || endRect == nil {
			continue
		}

		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			taskOutputShape,
			task,
			targetLayer,
			true,
		)
	}

	for _, taskPredecessorShape := range diagram.TaskPredecessorShapes {
		if taskPredecessorShape.GetIsHidden() {
			continue
		}
		task := taskPredecessorShape.Task
		predecessor := taskPredecessorShape.Predecessor

		if task == nil || predecessor == nil {
			log.Panic("There should be a task and a predecessor")
		}

		startRect := diagram.map_Task_Rect[predecessor]
		endRect := diagram.map_Task_Rect[task]

		if startRect == nil || endRect == nil {
			continue
		}

		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}

		svgAssociationLink(
			stager,
			startRect, endRect,
			taskPredecessorShape,
			task,
			targetLayer,
			true,
		)
	}

	for _, noteShape := range diagram.Note_Shapes {
		if noteShape.IsHidden {
			continue
		}

		note := noteShape.Note

		if note == nil {
			log.Println("There should be a note")
			continue
		}

		rect := svgRect(
			stager,
			diagram,
			noteShape,
			notesLayer)
		FormatNoteRect(stager, diagram, noteShape, rect)
		diagram.map_Note_Rect[note] = rect
		diagram.map_SvgRect_NoteShape[rect] = noteShape

		_ = rect
	}

	for _, noteProductShape := range diagram.NoteProductShapes {
		note := noteProductShape.Note
		product := noteProductShape.Product

		startRect := diagram.map_Note_Rect[note]
		endRect := diagram.map_Product_Rect[product]

		if startRect == nil || endRect == nil {
			continue
		}

		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}

		link := svgAssociationLink(
			stager,
			startRect, endRect,
			noteProductShape,
			note,
			targetLayer,
			true,
		)
		link.Type = svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS
		link.StartAnchorType = svg.ANCHOR_CENTER
		link.EndAnchorType = svg.ANCHOR_CENTER
		link.HasEndArrow = false

		if !noteProductShape.GetIsPresentationOverridden() {
			link.Presentation.StrokeDashArray = "5,5"
			link.Stroke = "#9E9E9E"
			link.StrokeWidth = 1.5
			noteProductShape.SetStroke(link.Stroke)
			noteProductShape.SetStrokeWidth(link.StrokeWidth)
			noteProductShape.SetStrokeDashArray(link.Presentation.StrokeDashArray)
		}
	}

	for _, noteTaskShape := range diagram.NoteTaskShapes {
		note := noteTaskShape.Note
		task := noteTaskShape.Task
		startRect := diagram.map_Note_Rect[note]
		endRect := diagram.map_Task_Rect[task]

		if startRect == nil || endRect == nil {
			continue
		}

		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}

		link := svgAssociationLink(
			stager,
			startRect, endRect,
			noteTaskShape,
			note,
			targetLayer,
			true,
		)
		link.Type = svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS
		link.StartAnchorType = svg.ANCHOR_CENTER
		link.EndAnchorType = svg.ANCHOR_CENTER
		link.HasEndArrow = false

		if !noteTaskShape.GetIsPresentationOverridden() {
			link.Presentation.StrokeDashArray = "5,5"
			link.Stroke = "#9E9E9E"
			link.StrokeWidth = 1.5
			noteTaskShape.SetStroke(link.Stroke)
			noteTaskShape.SetStrokeWidth(link.StrokeWidth)
			noteTaskShape.SetStrokeDashArray(link.Presentation.StrokeDashArray)
		}
	}

	for _, resourceShape := range diagram.Resource_Shapes {
		if resourceShape.IsHidden {
			continue
		}
		if diagram.IsResourceContributionTimeDiagram() {
			continue
		}

		rect := svgRect(
			stager,
			diagram,
			resourceShape,
			layer)
		diagram.map_Resource_Rect[resourceShape.Resource] = rect
		diagram.map_SvgRect_ResourceShape[rect] = resourceShape

		if resourceShape.Resource.IsImport && resourceShape.Resource.ReferencedResource != nil {
			if len(rect.RectAnchoredTexts) > 0 {
				content := "🔗 " + resourceShape.Resource.ReferencedResource.Name
				if rect.Width > 0 {
					content = strutils.WrapStringPreservingNewlines(content, int(rect.Width/stager.getRootLibrary().NbPixPerCharacter))
				}
				rect.RectAnchoredTexts[0].Content = content
			}
		}
		{
			rectAnchoredPath := new(svg.RectAnchoredPath)
			rect.IsScalingProportionally = false
			rect.RectAnchoredPaths = append(rect.RectAnchoredPaths, rectAnchoredPath)

			rectAnchoredPath.Definition = "M 30, 11 a 10, 10 0 1, 1 -20, 0 a 10, 10 0 1, 1 20, 0 M 1, 49 h 38 v -9 c 0 -6.6 -5.4 -12 -12 -12 H 13 c -6.6 0 -12 5.4 -12 12 z"

			rectAnchoredPath.Name = "Person"

			rectAnchoredPath.Stroke = svg.Lightgray.ToString()
			rectAnchoredPath.StrokeWidth = 4
			rectAnchoredPath.StrokeOpacity = 1

			rectAnchoredPath.FillOpacity = 0.0

			distanceFromBorder := 10.0
			iconWidth := 40.0

			rectAnchoredPath.X_Offset = distanceFromBorder
			rectAnchoredPath.Y_Offset = distanceFromBorder

			rectAnchoredPath.RectAnchorType = svg.RECT_TOP_LEFT

			// shift the text on the right
			AdjustRectTitleForLeftIcon(stager, diagram, resourceShape, rect, distanceFromBorder+iconWidth)
		}
	}

	for _, noteResourceShape := range diagram.NoteResourceShapes {
		note := noteResourceShape.Note
		resource := noteResourceShape.Resource
		startRect := diagram.map_Note_Rect[note]
		endRect := diagram.map_Resource_Rect[resource]
		if startRect == nil || endRect == nil {
			continue
		}
		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}
		link := svgAssociationLink(
			stager,
			startRect, endRect,
			noteResourceShape,
			note,
			targetLayer,
			true,
		)
		link.Type = svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS
		link.StartAnchorType = svg.ANCHOR_CENTER
		link.EndAnchorType = svg.ANCHOR_CENTER
		link.HasEndArrow = false

		if !noteResourceShape.GetIsPresentationOverridden() {
			link.Presentation.StrokeDashArray = "5,5"
			link.Stroke = "#9E9E9E"
			link.StrokeWidth = 1.5
			noteResourceShape.SetStroke(link.Stroke)
			noteResourceShape.SetStrokeWidth(link.StrokeWidth)
			noteResourceShape.SetStrokeDashArray(link.Presentation.StrokeDashArray)
		}
	}

	for _, resourceCompositionShape := range diagram.ResourceComposition_Shapes {
		if diagram.IsResourceContributionTimeDiagram() {
			continue
		}
		if resourceCompositionShape.GetIsHidden() {
			continue
		}
		subResource := resourceCompositionShape.Resource
		parentResource := subResource.parentResource
		if subResource == nil || parentResource == nil {
			log.Panic("There should be a subResource and a parentResource")
		}
		startRect := diagram.map_Resource_Rect[parentResource]
		endRect := diagram.map_Resource_Rect[subResource]
		if startRect == nil || endRect == nil {
			continue
		}
		svgAssociationLink(
			stager,
			startRect, endRect,
			resourceCompositionShape,
			parentResource,
			layer,
			false,
		)
	}

	for _, resourceTaskShape := range diagram.ResourceTaskShapes {
		if diagram.IsResourceContributionTimeDiagram() {
			continue
		}
		if resourceTaskShape.GetIsHidden() {
			continue
		}
		rt := resourceTaskShape.ResourceTask
		if rt == nil || rt.Resource == nil || rt.Task == nil {
			continue
		}
		resource := rt.Resource
		task := rt.Task
		startRect := diagram.map_Resource_Rect[resource]
		endRect := diagram.map_Task_Rect[task]
		if startRect == nil || endRect == nil {
			continue
		}
		targetLayer := layer
		if diagram.IsTimeDiagram && dependencyArrowsLayer != nil {
			targetLayer = dependencyArrowsLayer
		}
		link := svgAssociationLinkAsCT[AbstractType](
			stager,
			startRect, endRect,
			resourceTaskShape,
			targetLayer,
			true,
		)
		if link != nil {
			if label := rt.FormatLabel(); label != "" {
				labelText := &svg.LinkAnchoredText{
					Name:            rt.Name + "_label",
					Content:         label,
					AutomaticLayout: true,
					LinkAnchorType:  svg.LINK_LEFT_OR_TOP,
					Presentation: svg.Presentation{
						Color:         svg.Black.ToString(),
						FillOpacity:   1.0,
						Stroke:        "",
						StrokeWidth:   0,
						StrokeOpacity: 0,
					},
					TextAttributes: svg.TextAttributes{
						FontSize: "12px",
					},
				}
				if link.StartOrientation == svg.ORIENTATION_HORIZONTAL {
					labelText.Y_Offset = 4
				} else {
					labelText.Y_Offset = -4
				}
				link.TextAtArrowStart = append(link.TextAtArrowStart, labelText)
				syncLinkPresentation(resourceTaskShape, link)
				for _, txt := range link.TextAtArrowStart {
					txt.StrokeWidth = 0
					txt.StrokeOpacity = 0
				}
			}
		}
	}
	return svgObject
}

func getCompletionPathDefinition(completion CompletionEnum) string {
	switch completion {
	case PERCENT_100:
		return "M 5.56,0 c -3.08,0 -5.56,2.48 -5.56,5.56 v 42.97 c 0,3.08 2.48,5.56 5.56,5.56 h 13.89 c 3.08,0 5.56,-2.48 5.56,-5.56 v -42.97 c 0,-3.08 -2.48,-5.56 -5.56,-5.56 z M 5.56,2.70 h 13.89 c 1.54,0 2.78,1.24 2.78,2.78 v 43.06 c 0,1.54 -1.24,2.78 -2.78,2.78 H 5.56 c -1.54,0 -2.78,-1.24 -2.78,-2.78 v -43.06 c 0,-1.54 1.24,-2.78 2.78,-2.78 z m 1.38,4.16 v 6.85 h 11.11 v -6.85 z m 0,11.35 v 6.68 h 11.11 v -6.68 z m 0,11.08 v 6.60 h 11.11 v -6.60 z m 0,11.05 v 6.67 h 11.11 v -6.67 z"
	case PERCENT_075:
		return "M 5.56,0 c -3.08,0 -5.56,2.48 -5.56,5.56 v 42.97 c 0,3.08 2.48,5.56 5.56,5.56 h 13.89 c 3.08,0 5.56,-2.48 5.56,-5.56 v -42.97 c 0,-3.08 -2.48,-5.56 -5.56,-5.56 z M 5.56,2.70 h 13.89 c 1.54,0 2.78,1.24 2.78,2.78 v 43.06 c 0,1.54 -1.24,2.78 -2.78,2.78 H 5.56 c -1.54,0 -2.78,-1.24 -2.78,-2.78 v -43.06 c 0,-1.54 1.24,-2.78 2.78,-2.78 z m 1.38,15.51 v 6.68 h 11.11 v -6.68 z m 0,11.09 v 6.60 h 11.11 v -6.60 z m 0,11.04 v 6.67 h 11.11 v -6.67 z"
	case PERCENT_050:
		return "M 5.56,0 c -3.08,0 -5.56,2.48 -5.56,5.56 v 42.97 c 0,3.08 2.48,5.56 5.56,5.56 h 13.89 c 3.08,0 5.56,-2.48 5.56,-5.56 v -42.97 c 0,-3.08 -2.48,-5.56 -5.56,-5.56 z M 5.56,2.70 h 13.89 c 1.54,0 2.78,1.24 2.78,2.78 v 43.06 c 0,1.54 -1.24,2.78 -2.78,2.78 H 5.56 c -1.54,0 -2.78,-1.24 -2.78,-2.78 v -43.06 c 0,-1.54 1.24,-2.78 2.78,-2.78 z m 1.39,26.6 v 6.6 h 11.11 v -6.6 z m 0,11.05 v 6.67 h 11.11 v -6.67 z"
	case PERCENT_025:
		return "M 5.56,0 c -3.08,0 -5.56,2.48 -5.56,5.56 v 42.97 c 0,3.08 2.48,5.56 5.56,5.56 h 13.89 c 3.08,0 5.56,-2.48 5.56,-5.56 v -42.97 c 0,-3.08 -2.48,-5.56 -5.56,-5.56 z M 5.56,2.70 h 13.89 c 1.54,0 2.78,1.24 2.78,2.78 v 43.06 c 0,1.54 -1.24,2.78 -2.78,2.78 H 5.56 c -1.54,0 -2.78,-1.24 -2.78,-2.78 v -43.06 c 0,-1.54 1.24,-2.78 2.78,-2.78 z M 6.94,40.34 v 6.67 h 11.11 v -6.67 z"
	case PERCENT_000:
		return "M 4.99,0 c -2.81,0.28 -4.99,2.65 -4.99,5.53 v 42.95 c 0,3.08 2.51,5.53 5.59,5.53 h 13.88 c 3.08,0 5.53,-2.45 5.53,-5.53 v -42.95 c 0,-3.08 -2.46,-5.53 -5.53,-5.53 h -13.88 c -0.19,0 -0.41,-0.02 -0.60,0 z m 0.60,2.66 h 13.88 c 1.54,0 2.77,1.23 2.77,2.77 v 43.06 c 0,1.54 -1.23,2.77 -2.77,2.77 h -13.88 c -1.54,0 -2.82,-1.23 -2.82,-2.77 v -43.06 c 0,-1.54 1.28,-2.77 2.82,-2.77 z"
	default:
		return "M 4.99,0 c -2.81,0.28 -4.99,2.65 -4.99,5.53 v 42.95 c 0,3.08 2.51,5.53 5.59,5.53 h 13.88 c 3.08,0 5.53,-2.45 5.53,-5.53 v -42.95 c 0,-3.08 -2.46,-5.53 -5.53,-5.53 h -13.88 c -0.19,0 -0.41,-0.02 -0.60,0 z m 0.60,2.66 h 13.88 c 1.54,0 2.77,1.23 2.77,2.77 v 43.06 c 0,1.54 -1.23,2.77 -2.77,2.77 h -13.88 c -1.54,0 -2.82,-1.23 -2.82,-2.77 v -43.06 c 0,-1.54 1.28,-2.77 2.82,-2.77 z"
	}
}

func createCompletionRectAnchoredPath(completion CompletionEnum, xOffset, yOffset float64) *svg.RectAnchoredPath {
	def := getCompletionPathDefinition(completion)
	if def == "" {
		return nil
	}
	rectAnchoredPath := new(svg.RectAnchoredPath)
	rectAnchoredPath.Definition = def
	rectAnchoredPath.Name = "Percentage"
	rectAnchoredPath.Stroke = svg.Lightgray.ToString()
	rectAnchoredPath.StrokeWidth = 2
	rectAnchoredPath.StrokeOpacity = 1
	rectAnchoredPath.Color = svg.Lightgray.ToString()
	rectAnchoredPath.FillOpacity = 0.8
	rectAnchoredPath.X_Offset = xOffset
	rectAnchoredPath.Y_Offset = yOffset
	rectAnchoredPath.RectAnchorType = svg.RECT_TOP_LEFT
	return rectAnchoredPath
}


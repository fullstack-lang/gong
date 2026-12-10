package models

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeTask(diagram *Diagram, task *Task, parentNode *tree.Node) {
	stage := stager.stage

	/*
		taskNode := addNodeToTree(stager,
			TreeNodeShapeAndLinkConfiguration{
					diagram:                      diagram,
					parentNode:                   parentNode,
					element:                      task,
					parentElement:                task.parentTask,
					elementsWhoseNodeIsExpanded:  &diagram.TasksWhoseNodeIsExpanded,
					shapes:    					  &diagram.Task_Shapes,
					shapesMap: 					  diagram.map_Task_TaskShape,
					map_Element_CompositionShape: diagram.map_Task_TaskCompositionShape,
					compositionShapes:            &diagram.TaskComposition_Shapes,
		})
	*/
	taskNode := addNodeToTree(stager,
		TreeNodeShapeAndLinkConfiguration[
			*Task, Task, // AT, AT_
			*TaskShape, TaskShape, // CT, CT_
			*TaskCompositionShape, TaskCompositionShape, // ACT, ACT_
			*Diagram, // DiagramType
		]{
			TreeNodeAndShapeConfiguration: TreeNodeAndShapeConfiguration[
				*Task, Task, // AT, AT_
				*TaskShape, TaskShape, // CT, CT_
				*Diagram, // DiagramType
			]{
				TreeNodeConfiguration: TreeNodeConfiguration[
					*Task, Task, // AT, AT_
					*Diagram, // DiagramType
				]{
					diagram:                     diagram,
					parentNode:                  parentNode,
					element:                     task,
					parentElement:               task.parentTask,
					elementsWhoseNodeIsExpanded: &diagram.TasksWhoseNodeIsExpanded,
				},
				shapes:    &diagram.Task_Shapes,
				shapesMap: diagram.map_Task_TaskShape,
			},
			map_Element_CompositionShape: diagram.map_Task_TaskCompositionShape,
			compositionShapes:            &diagram.TaskComposition_Shapes,
		})
	taskNode.IsWithPreceedingIcon = true
	taskNode.PreceedingIcon = string(buttons.BUTTON_task)

	if task.IsImport && task.ReferencedTask != nil {
		taskNode.Name = "🔗 " + task.ReferencedTask.Name
		taskNode.CheckboxToolTipText = "Add imported task to diagram"
	}

	var taskShape *TaskShape
	shape, ok := diagram.map_Task_TaskShape[task]
	if ok {
		taskShape = shape
	}
	addLayoutButtons(stager, diagram, taskNode, task, taskShape, ok)

	conf := ItemShapeAndLinkButtonConfiguration[
		Task, *Task, // AT, PAT (Added Element)
		Task, *Task, // ParentAT, PParentAT (Parent Element)
		TaskShape, *TaskShape, // CT, PCT (Concrete Shape)
		TaskCompositionShape, *TaskCompositionShape, // ACT, PACT (Association Shape)
	]{
		ItemAndShapeButtonConfiguration: ItemAndShapeButtonConfiguration[
			Task, *Task, // AT, PAT (Added Element)
			Task, *Task, // ParentAT, PParentAT (Parent Element)
			TaskShape, *TaskShape, // CT, PCT (Concrete Shape)
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Task, *Task, // AT, PAT (Added Element)
				Task, *Task, // ParentAT, PParentAT (Parent Element)
			]{
				parentNode:                         taskNode,
				sliceForNewAddedItem:               &task.SubTasks,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
				parentNodeExpansionSliceEncoding:   &diagram.TasksWhoseNodeIsExpanded,
				parentElement:                      task,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Task_Shapes,
		},
		sliceForNewCompositionShapes: &diagram.TaskComposition_Shapes,
	}
	callbacksSubTask := addCreateItemShapeAndLinkButton(stager, conf)
	callbacksSubTask.OnBeforeCommit = func() {
		if callbacksSubTask.createdItem != nil {
			callbacksSubTask.createdItem.IsAllDay = true
			callbacksSubTask.createdItem.DependencyType = FINISH_TO_START
		}
	}

	owningLib := task.GetOwningLibrary()
	if owningLib == nil {
		owningLib = stager.GetRootLibrary()
	}
	confAssignResource := ItemButtonConfiguration[
		ResourceTask, *ResourceTask,
		Task, *Task,
	]{
		parentNode:                         taskNode,
		sliceForNewAddedItem:               &owningLib.ResourceTasks,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
		parentNodeExpansionSliceEncoding:   &diagram.TasksWhoseNodeIsExpanded,
		parentElement:                      task,
		IsButtonInMenu:                     true,
	}
	cbAssignResource := addCreateItemButton(stager, confAssignResource)
	cbAssignResource.OnBeforeCommit = func() {
		if cbAssignResource.createdItem != nil {
			cbAssignResource.createdItem.Task = task
			cbAssignResource.createdItem.RACI = RACI_NONE
		}
		if !slices.Contains(diagram.TasksWhoseResourceNodeIsExpanded, task) {
			diagram.TasksWhoseResourceNodeIsExpanded = append(diagram.TasksWhoseResourceNodeIsExpanded, task)
		}
	}
	if cbAssignResource.button != nil {
		cbAssignResource.button.Name = "Assign Resource"
		cbAssignResource.button.ToolTipText = "Assign a Resource to \"" + task.Name + "\""
	}

	if taskShape, ok := diagram.map_Task_TaskShape[task]; ok {
		button := &tree.Button{
			Name:            "Show dates on diagram",
			Icon:            string(buttons.BUTTON_calendar_month),
			ToolTipText:     "Show dates on diagram",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				taskShape.IsShowDate = !taskShape.IsShowDate
				stage.Commit()
			},
		}
		if taskShape.IsShowDate {
			button.Name = "Hide dates on diagram"
			button.ToolTipText = "Hide dates on diagram"
			button.Icon = string(buttons.BUTTON_calendar_today)
		}
		if taskNode.Menu == nil {
			taskNode.Menu = &tree.Menu{Name: "Menu"}
		}
		taskNode.Menu.Buttons = append(taskNode.Menu.Buttons, button)

		if task.IsMilestone && diagram.IsTimeDiagram {
			step := diagram.TextHeight
			if step <= 0 {
				step = 15.0
			}
			upButton := &tree.Button{
				Name:            "Move milestone up",
				Icon:            string(buttons.BUTTON_arrow_upward),
				ToolTipText:     "Move milestone up",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					taskShape.VerticalOffset -= step
					stage.Commit()
				},
			}
			downButton := &tree.Button{
				Name:            "Move milestone down",
				Icon:            string(buttons.BUTTON_arrow_downward),
				ToolTipText:     "Move milestone down",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					taskShape.VerticalOffset += step
					stage.Commit()
				},
			}
			verticalBarButton := &tree.Button{
				Name:            "Show vertical bar on diagram",
				Icon:            string(buttons.BUTTON_border_vertical),
				ToolTipText:     "Show vertical bar on diagram",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					taskShape.DisplayVerticalBar = !taskShape.DisplayVerticalBar
					stage.Commit()
				},
			}
			if taskShape.DisplayVerticalBar {
				verticalBarButton.Name = "Hide vertical bar on diagram"
				verticalBarButton.ToolTipText = "Hide vertical bar on diagram"
				verticalBarButton.Icon = string(buttons.BUTTON_border_clear)
			}
			taskNode.Buttons = append(taskNode.Buttons, upButton, downButton, verticalBarButton)

			if taskShape.VerticalOffset != 0 {
				resetOffsetButton := &tree.Button{
					Name:            "Reset milestone vertical offset",
					Icon:            string(buttons.BUTTON_restart_alt),
					ToolTipText:     "Reset milestone vertical offset to 0",
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
					OnClick: func() {
						taskShape.VerticalOffset = 0
						stage.Commit()
					},
				}
				taskNode.Menu.Buttons = append(taskNode.Menu.Buttons, resetOffsetButton)
			}
		}
	}

	for _, task := range task.SubTasks {
		stager.treeTask(diagram, task, taskNode)
	}

	if len(task.Inputs) > 0 {
		inputProductsNode := &tree.Node{
			Name:                 fmt.Sprintf("In (%d)", len(task.Inputs)),
			IsExpanded:           slices.Contains(diagram.TasksWhoseInputNodeIsExpanded, task),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_input),
		}
		taskNode.Children = append(taskNode.Children, inputProductsNode)

		setCallbacksExpandableNode(stager, inputProductsNode, task, &diagram.TasksWhoseInputNodeIsExpanded)

		for _, product := range task.Inputs {
			inputProductNode := &tree.Node{
				Name:                    product.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          string(buttons.BUTTON_category),
				IsInEditMode:            product.GetIsInRenameMode(),
			}
			inputProductsNode.Children = append(inputProductsNode.Children, inputProductNode)
			addRenameButton(product, inputProductNode, stager)
			inputProductNode.OnNameChange = stager.onNameChange(product)
			inputProductNode.OnClick = onNodeClicked(stager, product)

			_, inputProdHasShape := diagram.map_Product_ProductShape[product]
			taskInputShape, hasInputLink := diagram.map_Task_TaskInputShape[taskProductKey{Task: task, Product: product}]
			// if input task is present in diagram as well as the input product
			// display the show/hide input relation button
			if inputProdHasShape {
				if _, ok := diagram.map_Task_TaskShape[task]; ok {

					inputProductNode.HasCheckboxButton = true
					inputProductNode.IsChecked = hasInputLink

					if hasInputLink {
						inputProductNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						inputProductNode.CheckboxToolTipText = "Check to shape to diagram"
					}

					inputProductNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, task, product, &diagram.TaskInputShapes)
							stager.stage.Commit()
						} else {
							if taskInputShape != nil {
								taskInputShape.UnstageVoid(stager.stage)
								stager.stage.Commit()
							}
						}
					}

					inputProductNode.Buttons = []*tree.Button{
						{
							Name: diagram.GetName(),
							Icon: string(buttons.BUTTON_visibility_off),
							// SVGIcon:         svgIconLinkVisibilityOff,
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								if taskInputShape != nil {
									taskInputShape.SetIsHidden(!taskInputShape.GetIsHidden())
									stage.Commit()
								}
							},
						},
					}
					if hasInputLink {
						if taskInputShape.GetIsHidden() {
							inputProductNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							// inputProductNode.Buttons[0].SVGIcon = svgIconLinkVisibilityOn
							inputProductNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						inputProductNode.Buttons[0].IsDisabled = true
					}
				}
			}
			wireAssociationNodeNavigation(stager, diagram, inputProductNode, taskInputShape, taskInputShape, hasInputLink, task, product, inputProdHasShape, "")
			EnsureRenameIsFirst(inputProductNode)
		}

	}
	if len(task.Outputs) > 0 {
		outputProductsNode := &tree.Node{
			Name:                 fmt.Sprintf("Out (%d)", len(task.Outputs)),
			IsExpanded:           slices.Contains(diagram.TasksWhoseOutputNodeIsExpanded, task),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_output),
		}
		taskNode.Children = append(taskNode.Children, outputProductsNode)

		setCallbacksExpandableNode(stager, outputProductsNode, task, &diagram.TasksWhoseOutputNodeIsExpanded)

		for _, product := range task.Outputs {
			outputProductNode := &tree.Node{
				Name:                    product.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          string(buttons.BUTTON_category),
				IsInEditMode:            product.GetIsInRenameMode(),
			}
			outputProductsNode.Children = append(outputProductsNode.Children, outputProductNode)
			addRenameButton(product, outputProductNode, stager)
			outputProductNode.OnNameChange = stager.onNameChange(product)
			outputProductNode.OnClick = onNodeClicked(stager, product)

			_, outputProdHasShape := diagram.map_Product_ProductShape[product]
			taskOutputShape, hasOutputLink := diagram.map_Task_TaskOutputShape[taskProductKey{Task: task, Product: product}]
			// if output task is present in diagram as well as the output product
			// display the show/hide output relation button
			if outputProdHasShape {
				if _, ok := diagram.map_Task_TaskShape[task]; ok {

					outputProductNode.HasCheckboxButton = true
					outputProductNode.IsChecked = hasOutputLink

					if hasOutputLink {
						outputProductNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						outputProductNode.CheckboxToolTipText = "Check to shape to diagram"
					}

					outputProductNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, task, product, &diagram.TaskOutputShapes)
							stager.stage.Commit()
						} else {
							if taskOutputShape != nil {
								taskOutputShape.UnstageVoid(stager.stage)
								stager.stage.Commit()
							}
						}
					}

					outputProductNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								if taskOutputShape != nil {
									taskOutputShape.SetIsHidden(!taskOutputShape.GetIsHidden())
									stage.Commit()
								}
							},
						},
					}
					if hasOutputLink {
						if taskOutputShape.GetIsHidden() {
							outputProductNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							outputProductNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						outputProductNode.Buttons[0].IsDisabled = true
					}
				}
			}
			wireAssociationNodeNavigation(stager, diagram, outputProductNode, taskOutputShape, taskOutputShape, hasOutputLink, task, product, outputProdHasShape, "")
			EnsureRenameIsFirst(outputProductNode)
		}
	}

	if len(task.Predecessors) > 0 {
		predecessorsNode := &tree.Node{
			Name:                 fmt.Sprintf("Predecessors (%d)", len(task.Predecessors)),
			IsExpanded:           slices.Contains(diagram.TasksWhosePredecessorNodeIsExpanded, task),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_arrow_back),
		}
		taskNode.Children = append(taskNode.Children, predecessorsNode)

		setCallbacksExpandableNode(stager, predecessorsNode, task, &diagram.TasksWhosePredecessorNodeIsExpanded)

		for _, predecessor := range task.Predecessors {
			predecessorNode := &tree.Node{
				Name:                    predecessor.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          string(buttons.BUTTON_task),
				IsInEditMode:            predecessor.GetIsInRenameMode(),
			}
			predecessorsNode.Children = append(predecessorsNode.Children, predecessorNode)
			addRenameButton(predecessor, predecessorNode, stager)
			predecessorNode.OnNameChange = stager.onNameChange(predecessor)
			predecessorNode.OnClick = onNodeClicked(stager, predecessor)

			_, predHasShape := diagram.map_Task_TaskShape[predecessor]
			taskPredecessorShape, hasPredLink := diagram.map_Task_TaskPredecessorShape[taskPredecessorKey{Task: task, Predecessor: predecessor}]
			// if predecessor task is present in diagram as well as the task
			// display the show/hide predecessor relation button
			if predHasShape {
				if _, ok := diagram.map_Task_TaskShape[task]; ok {

					predecessorNode.HasCheckboxButton = true
					predecessorNode.IsChecked = hasPredLink

					if hasPredLink {
						predecessorNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						predecessorNode.CheckboxToolTipText = "Check to shape to diagram"
					}

					predecessorNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, predecessor, task, &diagram.TaskPredecessorShapes)
							if diagram.IsTimeDiagram {
								for _, s := range diagram.TaskPredecessorShapes {
									if s.Predecessor == predecessor && s.Task == task {
										s.StartOrientation = ORIENTATION_VERTICAL
										s.EndOrientation = ORIENTATION_HORIZONTAL
										s.StartRatio = 0.9
										s.EndRatio = 0.5
									}
								}
							}
							stager.stage.Commit()
						} else {
							if taskPredecessorShape != nil {
								taskPredecessorShape.UnstageVoid(stager.stage)
								stager.stage.Commit()
							}
						}
					}

					predecessorNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								if taskPredecessorShape != nil {
									taskPredecessorShape.SetIsHidden(!taskPredecessorShape.GetIsHidden())
									stage.Commit()
								}
							},
						},
					}
					if hasPredLink {
						if taskPredecessorShape.GetIsHidden() {
							predecessorNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							predecessorNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						predecessorNode.Buttons[0].IsDisabled = true
					}
				}
			}
			wireAssociationNodeNavigation(stager, diagram, predecessorNode, taskPredecessorShape, taskPredecessorShape, hasPredLink, task, predecessor, predHasShape, "")
			EnsureRenameIsFirst(predecessorNode)
		}
	}

	if len(task.resourceTasks) > 0 {
		resourcesNode := &tree.Node{
			Name:                 fmt.Sprintf("Resources (%d)", len(task.resourceTasks)),
			IsExpanded:           slices.Contains(diagram.TasksWhoseResourceNodeIsExpanded, task),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_engineering),
		}
		taskNode.Children = append(taskNode.Children, resourcesNode)

		setCallbacksExpandableNode(stager, resourcesNode, task, &diagram.TasksWhoseResourceNodeIsExpanded)

		for _, rt := range task.resourceTasks {
			resource := rt.Resource
			displayName := "?"
			if resource != nil {
				displayName = resource.GetName()
			}
			if label := rt.FormatLabel(); label != "" {
				displayName += " [" + label + "]"
			}

			resourceNode := &tree.Node{
				Name:                    displayName,
				IsExpanded:              true,
				IsNodeClickable:         true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          string(buttons.BUTTON_engineering),
			}
			resourcesNode.Children = append(resourcesNode.Children, resourceNode)

			resourceTaskShape, shapePresent := diagram.map_ResourceTask_ResourceTaskShape[rt]
			resourceNode.OnClick = func(frontNode *tree.Node) {
				clearStagerNavigationHighlight(stager)
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(rt, "ResourceTask")
				}
				if shapePresent && resourceTaskShape != nil {
					fillUpShapeAppearanceForm(stager, resourceTaskShape)
				} else {
					clearShapeAppearanceForm(stager)
				}
				stager.stage.CommitWithSuspendedCallbacks()
			}

			var resHasShape bool
			if resource != nil {
				_, resHasShape = diagram.map_Resource_ResourceShape[resource]
				if resHasShape {
					if _, ok := diagram.map_Task_TaskShape[task]; ok {
						resourceNode.HasCheckboxButton = true
						resourceNode.IsChecked = shapePresent

						if shapePresent {
							resourceNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
						} else {
							resourceNode.CheckboxToolTipText = "Check to add shape to diagram"
						}

						resourceNode.OnIsCheckedChanged = func(isChecked bool) {
							if isChecked {
								addResourceTaskShapeToDiagram(stager, rt, diagram)
								stager.stage.Commit()
							} else if resourceTaskShape != nil {
								resourceTaskShape.UnstageVoid(stager.stage)
								stager.stage.Commit()
							}
						}

						resourceNode.Buttons = []*tree.Button{
							{
								Name:            diagram.GetName(),
								Icon:            string(buttons.BUTTON_visibility_off),
								ToolTipText:     "Hide link from diagram",
								HasToolTip:      true,
								ToolTipPosition: tree.Right,
								OnClick: func() {
									if resourceTaskShape != nil {
										resourceTaskShape.SetIsHidden(!resourceTaskShape.GetIsHidden())
										stage.Commit()
									}
								},
							},
						}
						if shapePresent {
							if resourceTaskShape.GetIsHidden() {
								resourceNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
								resourceNode.Buttons[0].ToolTipText = "Show link on diagram"
							}
						} else {
							resourceNode.Buttons[0].IsDisabled = true
						}
					}
				}
			}
			wireAssociationNodeNavigation(stager, diagram, resourceNode, resourceTaskShape, resourceTaskShape, shapePresent, rt, resource, resHasShape, "")
			applyTreeNodeNavigationHighlight(stager, diagram, rt, "", resourceNode)
		}
	}
}

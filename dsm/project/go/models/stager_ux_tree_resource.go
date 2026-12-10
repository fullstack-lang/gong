package models

import (
	"fmt"
	"slices"

	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeResourceinDiagram(diagram *Diagram, resource *Resource, parentNode *tree.Node) {
	resourceNodeConf := TreeNodeShapeAndLinkConfiguration[
		*Resource, Resource, // AT, AT_
		*ResourceShape, ResourceShape, // CT, CT_
		*ResourceCompositionShape, ResourceCompositionShape, // ACT, ACT_
		*Diagram, // DiagramType
	]{
		TreeNodeAndShapeConfiguration: TreeNodeAndShapeConfiguration[
			*Resource, Resource, // AT, AT_
			*ResourceShape, ResourceShape, // CT, CT_
			*Diagram, // DiagramType
		]{
			TreeNodeConfiguration: TreeNodeConfiguration[
				*Resource, Resource, // AT, AT_
				*Diagram, // DiagramType
			]{
				diagram:                     diagram,
				parentNode:                  parentNode,
				element:                     resource,
				parentElement:               resource.parentResource,
				elementsWhoseNodeIsExpanded: &diagram.ResourcesWhoseNodeIsExpanded,
			},
			shapes:    &diagram.Resource_Shapes,
			shapesMap: diagram.map_Resource_ResourceShape,
		},
		map_Element_CompositionShape: diagram.map_Resource_ResourceCompositionShape,
		compositionShapes:            &diagram.ResourceComposition_Shapes,
	}
	resourceNode := addNodeToTree(stager, resourceNodeConf)
	resourceNode.IsWithPreceedingIcon = true
	resourceNode.PreceedingIcon = string(buttons.BUTTON_engineering)

	if resource.IsImport && resource.ReferencedResource != nil {
		resourceNode.Name = "🔗 " + resource.ReferencedResource.Name
		resourceNode.CheckboxToolTipText = "Add imported resource to diagram"
	}

	var resourceShape *ResourceShape
	shape, ok := diagram.map_Resource_ResourceShape[resource]
	if ok {
		resourceShape = shape
	}
	addLayoutButtons(stager, diagram, resourceNode, resource, resourceShape, ok)

	conf := ItemShapeAndLinkButtonConfiguration[
		Resource, *Resource, // AT, PAT (Added Element)
		Resource, *Resource, // ParentAT, PParentAT (Parent Element)
		ResourceShape, *ResourceShape, // CT, PCT (Concrete Shape)
		ResourceCompositionShape, *ResourceCompositionShape, // ACT, PACT (Association Shape)
	]{
		ItemAndShapeButtonConfiguration: ItemAndShapeButtonConfiguration[
			Resource, *Resource, // AT, PAT (Added Element)
			Resource, *Resource, // ParentAT, PParentAT (Parent Element)
			ResourceShape, *ResourceShape, // CT, PCT (Concrete Shape)
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Resource, *Resource, // AT, PAT (Added Element)
				Resource, *Resource, // ParentAT, PParentAT (Parent Element)
			]{
				parentNode:                         resourceNode,
				sliceForNewAddedItem:               &resource.SubResources,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
				parentNodeExpansionSliceEncoding:   &diagram.ResourcesWhoseNodeIsExpanded,
				parentElement:                      resource,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Resource_Shapes,
		},
		sliceForNewCompositionShapes: &diagram.ResourceComposition_Shapes,
	}
	addCreateItemShapeAndLinkButton(stager, conf)

	owningLib := resource.GetOwningLibrary()
	if owningLib == nil {
		owningLib = stager.GetRootLibrary()
	}
	confAssignTask := ItemButtonConfiguration[
		ResourceTask, *ResourceTask,
		Resource, *Resource,
	]{
		parentNode:                         resourceNode,
		sliceForNewAddedItem:               &owningLib.ResourceTasks,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
		parentNodeExpansionSliceEncoding:   &diagram.ResourcesWhoseNodeIsExpanded,
		parentElement:                      resource,
		IsButtonInMenu:                     true,
	}
	cbAssignTask := addCreateItemButton(stager, confAssignTask)
	cbAssignTask.OnBeforeCommit = func() {
		if cbAssignTask.createdItem != nil {
			cbAssignTask.createdItem.Resource = resource
			cbAssignTask.createdItem.RACI = RACI_NONE
		}
		if !slices.Contains(diagram.ResourcesWhoseTaskNodeIsExpanded, resource) {
			diagram.ResourcesWhoseTaskNodeIsExpanded = append(diagram.ResourcesWhoseTaskNodeIsExpanded, resource)
		}
	}
	if cbAssignTask.button != nil {
		cbAssignTask.button.Name = "Assign Task"
		cbAssignTask.button.ToolTipText = "Assign a Task to \"" + resource.Name + "\""
	}

	for _, subResource := range resource.SubResources {
		stager.treeResourceinDiagram(diagram, subResource, resourceNode)
	}

	if len(resource.resourceTasks) > 0 {
		tasksNode := &tree.Node{
			Name:                 fmt.Sprintf("Tasks (%d)", len(resource.resourceTasks)),
			IsNodeClickable:      true,
			IsExpanded:           slices.Contains(diagram.ResourcesWhoseTaskNodeIsExpanded, resource),
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_output),
		}
		resourceNode.Children = append(resourceNode.Children, tasksNode)
		setCallbacksExpandableNode(stager, tasksNode, resource, &diagram.ResourcesWhoseTaskNodeIsExpanded)

		for _, rt := range resource.resourceTasks {
			task := rt.Task
			displayName := "?"
			if task != nil {
				displayName = task.Name
			}
			if label := rt.FormatLabel(); label != "" {
				displayName += " [" + label + "]"
			}

			taskNode := &tree.Node{
				Name:                    displayName,
				IsNodeClickable:         true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
				HasCheckboxButton:       true,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          string(buttons.BUTTON_task),
				IsCheckboxDisabled:      true,
			}
			tasksNode.Children = append(tasksNode.Children, taskNode)

			resourceTaskShape, shapePresent := diagram.map_ResourceTask_ResourceTaskShape[rt]
			taskNode.OnClick = func(frontNode *tree.Node) {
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

			var taskHasShape bool
			if task != nil {
				_, taskHasShape = diagram.map_Task_TaskShape[task]
				if taskHasShape {
					if _, ok := diagram.map_Resource_ResourceShape[resource]; ok {
						taskNode.IsCheckboxDisabled = false
						taskNode.IsChecked = shapePresent

						if shapePresent {
							taskNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
						} else {
							taskNode.CheckboxToolTipText = "Check to add shape to diagram"
						}

						taskNode.OnIsCheckedChanged = func(isChecked bool) {
							if isChecked {
								addResourceTaskShapeToDiagram(stager, rt, diagram)
								stager.stage.Commit()
							} else if resourceTaskShape != nil {
								resourceTaskShape.UnstageVoid(stager.stage)
								stager.stage.Commit()
							}
						}

						taskNode.Buttons = []*tree.Button{
							{
								Name:            diagram.GetName(),
								Icon:            string(buttons.BUTTON_visibility_off),
								ToolTipText:     "Hide link from diagram",
								HasToolTip:      true,
								ToolTipPosition: tree.Right,
								OnClick: func() {
									if resourceTaskShape != nil {
										resourceTaskShape.SetIsHidden(!resourceTaskShape.GetIsHidden())
										stager.stage.Commit()
									}
								},
							},
						}
						if shapePresent {
							if resourceTaskShape.GetIsHidden() {
								taskNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
								taskNode.Buttons[0].ToolTipText = "Show link on diagram"
							}
						} else {
							taskNode.Buttons[0].IsDisabled = true
						}
					}
				}
			}
			wireAssociationNodeNavigation(stager, diagram, taskNode, resourceTaskShape, resourceTaskShape, shapePresent, rt, task, taskHasShape, "resource:"+resource.Name)
		}
	}
}

package models

import (
	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeDiagram(library *Library, diagram *Diagram, libraryNode *tree.Node) {
	diagramNode := &tree.Node{
		Name:              diagram.Name,
		IsExpanded:        diagram.IsExpanded,
		IsNodeClickable:   true,
		HasCheckboxButton: true,
		IsChecked:         diagram.IsChecked,

		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(buttons.BUTTON_schema),

		IsInEditMode: diagram.isInRenameMode,
	}
	libraryNode.Children = append(libraryNode.Children, diagramNode)

	element := diagram
	node := diagramNode

	addRenameButton(element, node, stager)
	diagramNode.OnIsCheckedChanged = func(isChecked bool) {
		if isChecked {
			for diagram_ := range *stager.stage.GetInstancesSet[*Diagram]() {
				diagram_.IsChecked = false
			}
			diagram.IsChecked = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(diagram, "Diagram")
			}
			clearShapeAppearanceForm(stager)
		} else {
			diagram.IsChecked = false
			for diagram_ := range *stager.stage.GetInstancesSet[*Diagram]() {
				diagram_.IsChecked = false
			}
			clearShapeAppearanceForm(stager)
		}
		stager.stage.Commit()
	}
	diagramNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsExpanded)
	diagramNode.OnNameChange = stager.onNameChange(diagram)
	diagramNode.OnClick = onNodeClicked(stager, diagram)
	{
		copyButton := &tree.Button{
			Name:            "Copy Diagram",
			Icon:            string(buttons.BUTTON_copy_all),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Copy Diagram",
			OnClick:         onCopyDiagram(stager, diagram),
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, copyButton)
	}
	{
		showPrefixButton := &tree.Button{
			Name:            "Show Prefix",
			Icon:            string(buttons.BUTTON_show_chart),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,

			OnClick: func() {
				diagram.IsShowPrefix = !diagram.IsShowPrefix
				stager.stage.Commit()
			},
		}
		if !diagram.IsShowPrefix {
			showPrefixButton.Icon = string(buttons.BUTTON_label)
			showPrefixButton.Name = "Show Prefix"
			showPrefixButton.ToolTipText = "Show Prefix"
		} else {
			showPrefixButton.Icon = string(buttons.BUTTON_label_off)
			showPrefixButton.Name = "Hide Prefix"
			showPrefixButton.ToolTipText = "Hide Prefix"
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, showPrefixButton)
	}
	{
		timeDiagramButton := &tree.Button{
			Name:            "Time Diagram",
			Icon:            string(buttons.BUTTON_timer),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
		}
		if !diagram.IsTimeDiagram || diagram.IsResourceContributionTimeDiagram() {
			timeDiagramButton.Icon = string(buttons.BUTTON_timer_off)
			timeDiagramButton.Name = "Set as Time Diagram"
			timeDiagramButton.ToolTipText = "Set as Time Diagram"
			timeDiagramButton.OnClick = func() {
				diagram.IsTimeDiagram = true
				diagram.TimeDiagramType = TIME_DIAGRAM_TASK_GROUPS
				stager.stage.Commit()
			}
		} else {
			timeDiagramButton.Icon = string(buttons.BUTTON_timer)
			timeDiagramButton.Name = "Unset Time Diagram"
			timeDiagramButton.ToolTipText = "Unset Time Diagram"
			timeDiagramButton.OnClick = func() {
				diagram.IsTimeDiagram = false
				stager.stage.Commit()
			}
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, timeDiagramButton)
	}
	{
		resourceTimeDiagramButton := &tree.Button{
			Name:            "Set as Resource Contribution Time Diagram",
			Icon:            string(buttons.BUTTON_stacked_bar_chart),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
		}
		if !diagram.IsResourceContributionTimeDiagram() {
			resourceTimeDiagramButton.Name = "Set as Resource Contribution Time Diagram"
			resourceTimeDiagramButton.ToolTipText = "Display contribution per resource and per task over time"
			resourceTimeDiagramButton.OnClick = func() {
				diagram.IsTimeDiagram = true
				diagram.TimeDiagramType = TIME_DIAGRAM_RESOURCE_CONTRIBUTION
				stager.stage.Commit()
			}
		} else {
			resourceTimeDiagramButton.Name = "Unset Resource Contribution Time Diagram"
			resourceTimeDiagramButton.ToolTipText = "Unset Resource Contribution Time Diagram"
			resourceTimeDiagramButton.OnClick = func() {
				diagram.IsTimeDiagram = false
				stager.stage.Commit()
			}
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, resourceTimeDiagramButton)
	}
	if diagram.IsResourceContributionTimeDiagram() {
		overloadButton := &tree.Button{
			Name:            "Display Overload",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				diagram.DisplayOverload = !diagram.DisplayOverload
				stager.stage.Commit()
			},
		}
		if !diagram.DisplayOverload {
			overloadButton.Icon = string(buttons.BUTTON_report)
			overloadButton.Name = "Display Overload"
			overloadButton.ToolTipText = "Display Overload"
		} else {
			overloadButton.Icon = string(buttons.BUTTON_report_off)
			overloadButton.Name = "Hide Overload"
			overloadButton.ToolTipText = "Hide Overload"
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, overloadButton)
	}
	{
		autoLayoutButton := &tree.Button{
			Name:            "Auto Layout",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				diagram.IsInAutoLayoutMode = !diagram.IsInAutoLayoutMode
				stager.stage.Commit()
			},
		}
		if !diagram.IsInAutoLayoutMode {
			autoLayoutButton.Icon = string(buttons.BUTTON_auto_fix_off)
			autoLayoutButton.Name = "Enable Auto Layout"
			autoLayoutButton.ToolTipText = "Enable Auto Layout"
		} else {
			autoLayoutButton.Icon = string(buttons.BUTTON_auto_mode)
			autoLayoutButton.Name = "Disable Auto Layout"
			autoLayoutButton.ToolTipText = "Disable Auto Layout"
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, autoLayoutButton)
	}
	{
		layoutButton := &tree.Button{
			Name:            "Layout",
			Icon:            string(buttons.BUTTON_format_align_justify),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Layout Diagram",
			OnClick: func() {
				layoutDiagram(diagram, stager)
				stager.stage.Commit()
			},
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, layoutButton)
	}
	if !diagram.IsTimeDiagram {
		layoutLinksButton := &tree.Button{
			Name:            "Layout Links",
			Icon:            string(buttons.BUTTON_route),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Layout Dependency Links (experimental)",
			OnClick: func() {
				layoutDiagramLinks(diagram, stager)
				stager.stage.Commit()
			},
		}
		if diagramNode.Menu == nil {
			diagramNode.Menu = &tree.Menu{Name: "Menu"}
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, layoutLinksButton)
	}

	confNotes := ItemShapeAndLinkButtonConfiguration[
		Note, *Note, // AT, PAT (Added Element)
		Note, *Note, // ParentAT, PParentAT (Parent Element)
		NoteShape, *NoteShape, // CT, PCT (Concrete Shape)
		NoteProductShape, *NoteProductShape, // ACT, PACT (Association Shape)
	]{
		// Promoted fields from ItemButtonConfiguration
		parentNode:                         diagramNode,
		sliceForNewAddedItem:               &library.Notes,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &diagram.IsNotesNodeExpanded,
		IsButtonInMenu:                     true,

		// Promoted fields from ItemAndShapeButtonConfiguration
		receivingDiagram:      diagram,
		sliceForNewAddedShape: &diagram.Note_Shapes,

		// Native field of ItemShapeAndLinkButtonConfiguration
		sliceForNewCompositionShapes: &diagram.NoteProductShapes,
	}

	callbacksNotes := addCreateItemShapeAndLinkButton(stager, confNotes)
	callbacksNotes.OnBeforeCommit = func() {
		diagram.IsNotesNodeExpanded = true
		diagram.IsExpanded = true
	}

	confRBS := ItemShapeAndLinkButtonConfiguration[
		Resource, *Resource, // AT, PAT (Added Element)
		Resource, *Resource, // ParentAT, PParentAT (Parent Element)
		ResourceShape, *ResourceShape, // CT, PCT (Concrete Shape)
		ResourceCompositionShape, *ResourceCompositionShape, // ACT, PACT (Association Shape)
	]{

		parentNode:                         diagramNode,
		sliceForNewAddedItem:               &library.RootResources,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &diagram.IsResourcesNodeExpanded,
		IsButtonInMenu:                     true,
		receivingDiagram:                   diagram,
		sliceForNewAddedShape:              &diagram.Resource_Shapes,
		sliceForNewCompositionShapes:       &diagram.ResourceComposition_Shapes,
	}
	callbacksRBS := addCreateItemShapeAndLinkButton(stager, confRBS)
	callbacksRBS.OnBeforeCommit = func() {
		diagram.IsResourcesNodeExpanded = true
		diagram.IsExpanded = true
	}

	confTaskGroups := ItemAndShapeButtonConfiguration[
		TaskGroup, *TaskGroup, // AT, PAT (Added Element)
		Library, *Library, // ParentAT, PParentAT (Parent Element)
		TaskGroupShape, *TaskGroupShape, // CT, PCT (Concrete Shape)
	]{
		parentNode:                         diagramNode,
		sliceForNewAddedItem:               &library.RootTaskGroups,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &diagram.IsTaskGroupsNodeExpanded,
		IsButtonInMenu:                     true,
		receivingDiagram:                   diagram,
		sliceForNewAddedShape:              &diagram.TaskGroupShapes,
	}
	callbacksTaskGroups := addCreateItemAndShapeButton(stager, confTaskGroups)
	callbacksTaskGroups.OnBeforeCommit = func() {
		diagram.IsTaskGroupsNodeExpanded = true
		diagram.IsWBSNodeExpanded = true
		diagram.IsExpanded = true
	}
	if callbacksTaskGroups.button != nil {
		callbacksTaskGroups.button.Name = "Add Task Group"
		callbacksTaskGroups.button.ToolTipText = "Add a Task Group to \"" + diagram.Name + "\""
	} else if len(diagramNode.Menu.Buttons) > 0 {
		diagramNode.Menu.Buttons[0].Name = "Add Task Group"
		diagramNode.Menu.Buttons[0].ToolTipText = "Add a Task Group to \"" + diagram.Name + "\""
	}

	confWBS := ItemShapeAndLinkButtonConfiguration[
		Task, *Task, // AT, PAT (Added Element)
		Task, *Task, // ParentAT, PParentAT (Parent Element)
		TaskShape, *TaskShape, // CT, PCT (Concrete Shape)
		TaskCompositionShape, *TaskCompositionShape, // ACT, PACT (Association Shape)
	]{

		parentNode:                         diagramNode,
		sliceForNewAddedItem:               &library.RootTasks,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &diagram.IsWBSNodeExpanded,
		IsButtonInMenu:                     true,
		receivingDiagram:                   diagram,
		sliceForNewAddedShape:              &diagram.Task_Shapes,
		sliceForNewCompositionShapes:       &diagram.TaskComposition_Shapes,
	}
	callbacksWBS := addCreateItemShapeAndLinkButton(stager, confWBS)
	callbacksWBS.OnBeforeCommit = func() {
		diagram.IsWBSNodeExpanded = true
		diagram.IsExpanded = true
		if callbacksWBS.createdItem != nil {
			callbacksWBS.createdItem.IsAllDay = true
			callbacksWBS.createdItem.DependencyType = FINISH_TO_START
		}
	}

	confPBS := ItemShapeAndLinkButtonConfiguration[
		Product, *Product, // AT, PAT (Added Element)
		Product, *Product, // ParentAT, PParentAT (Parent Element)
		ProductShape, *ProductShape, // CT, PCT (Concrete Shape)
		ProductCompositionShape, *ProductCompositionShape, // ACT, PACT (Association Shape)
	]{

		parentNode:                         diagramNode,
		sliceForNewAddedItem:               &library.RootProducts,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &diagram.IsPBSNodeExpanded,
		IsButtonInMenu:                     true,
		receivingDiagram:                   diagram,
		sliceForNewAddedShape:              &diagram.Product_Shapes,
		sliceForNewCompositionShapes:       &diagram.ProductComposition_Shapes,
	}
	callbacksPBS := addCreateItemShapeAndLinkButton(stager, confPBS)
	callbacksPBS.OnBeforeCommit = func() {
		diagram.IsPBSNodeExpanded = true
		diagram.IsExpanded = true
	}

	if len(library.RootProducts) > 0 {
		pbsNode := &tree.Node{
			Name:                 "Products",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsPBSNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, pbsNode)
		pbsNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsPBSNodeExpanded)
		pbsNode.OnClick = onNodeClicked(stager, diagram)

		for _, product := range library.RootProducts {
			stager.treeProduct(diagram, product, pbsNode)
		}

		confPBSNode := ItemShapeAndLinkButtonConfiguration[
			Product, *Product, // AT, PAT (Added Element)
			Product, *Product, // ParentAT, PParentAT (Parent Element)
			ProductShape, *ProductShape, // CT, PCT (Concrete Shape)
			ProductCompositionShape, *ProductCompositionShape, // ACT, PACT (Association Shape)
		]{
			parentNode:                         pbsNode,
			sliceForNewAddedItem:               &library.RootProducts,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &diagram.IsPBSNodeExpanded,
			receivingDiagram:                   diagram,
			sliceForNewAddedShape:              &diagram.Product_Shapes,
			sliceForNewCompositionShapes:       &diagram.ProductComposition_Shapes,
		}
		callbacksPBSNode := addCreateItemShapeAndLinkButton(stager, confPBSNode)
		callbacksPBSNode.OnBeforeCommit = func() {
			diagram.IsPBSNodeExpanded = true
			diagram.IsExpanded = true
		}
	}

	diagram.map_Task_TaskCompositionShape = make(map[*Task]*TaskCompositionShape)
	for _, shape := range diagram.TaskComposition_Shapes {
		if shape.Task != nil {
			diagram.map_Task_TaskCompositionShape[shape.Task] = shape
		}
	}

	if len(library.RootTasks) > 0 || len(library.RootTaskGroups) > 0 {
		wbsNode := &tree.Node{
			Name:                 "Tasks",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsWBSNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, wbsNode)
		wbsNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsWBSNodeExpanded)
		wbsNode.OnClick = onNodeClicked(stager, diagram)

		confWBSNode := ItemShapeAndLinkButtonConfiguration[
			Task, *Task, // AT, PAT (Added Element)
			Task, *Task, // ParentAT, PParentAT (Parent Element)
			TaskShape, *TaskShape, // CT, PCT (Concrete Shape)
			TaskCompositionShape, *TaskCompositionShape, // ACT, PACT (Association Shape)
		]{
			parentNode:                         wbsNode,
			sliceForNewAddedItem:               &library.RootTasks,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &diagram.IsWBSNodeExpanded,
			receivingDiagram:                   diagram,
			sliceForNewAddedShape:              &diagram.Task_Shapes,
			sliceForNewCompositionShapes:       &diagram.TaskComposition_Shapes,
		}
		callbacksWBSNode := addCreateItemShapeAndLinkButton(stager, confWBSNode)
		callbacksWBSNode.OnBeforeCommit = func() {
			diagram.IsWBSNodeExpanded = true
			diagram.IsExpanded = true
			if callbacksWBSNode.createdItem != nil {
				callbacksWBSNode.createdItem.IsAllDay = true
				callbacksWBSNode.createdItem.DependencyType = FINISH_TO_START
			}
		}

		if len(library.RootTaskGroups) > 0 {
			taskGroupsNode := &tree.Node{
				Name:                 "TaskGroups",
				FontStyle:            tree.ITALIC,
				IsExpanded:           diagram.IsTaskGroupsNodeExpanded,
				IsNodeClickable:      true,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       string(buttons.BUTTON_folder),
			}
			wbsNode.Children = append(wbsNode.Children, taskGroupsNode)
			taskGroupsNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsTaskGroupsNodeExpanded)
			taskGroupsNode.OnClick = onNodeClicked(stager, diagram)

			confTaskGroupsNode := ItemAndShapeButtonConfiguration[
				TaskGroup, *TaskGroup, // AT, PAT (Added Element)
				Library, *Library, // ParentAT, PParentAT (Parent Element)
				TaskGroupShape, *TaskGroupShape, // CT, PCT (Concrete Shape)
			]{
				parentNode:                         taskGroupsNode,
				sliceForNewAddedItem:               &library.RootTaskGroups,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsTaskGroupsNodeExpanded,
				receivingDiagram:                   diagram,
				sliceForNewAddedShape:              &diagram.TaskGroupShapes,
			}
			callbacksTaskGroupsNode := addCreateItemAndShapeButton(stager, confTaskGroupsNode)
			callbacksTaskGroupsNode.OnBeforeCommit = func() {
				diagram.IsTaskGroupsNodeExpanded = true
				diagram.IsWBSNodeExpanded = true
				diagram.IsExpanded = true
			}
			if len(taskGroupsNode.Buttons) > 0 {
				taskGroupsNode.Buttons[0].Name = "Add Task Group"
				taskGroupsNode.Buttons[0].ToolTipText = "Add a Task Group to \"" + diagram.Name + "\""
			}

			for _, taskGroup := range library.RootTaskGroups {
				taskGroupNodeConf := TreeNodeAndShapeConfigurationWithoutLink[
					*TaskGroup, TaskGroup, // AT, AT_
					*Library, Library, // ParentAT, ParentAT_
					*TaskGroupShape, TaskGroupShape, // CT, CT_
					*Diagram, // DiagramType
				]{
					diagram:                     diagram,
					parentNode:                  taskGroupsNode,
					element:                     taskGroup,
					parentElement:               library,
					elementsWhoseNodeIsExpanded: &diagram.TaskGroupsWhoseNodeIsExpanded,
					shapes:                      &diagram.TaskGroupShapes,
					shapesMap:                   diagram.map_TaskGroup_TaskGroupShape,
				}
				taskGroupNode := addNodeToTreeWithoutLink(stager, taskGroupNodeConf)
				taskGroupNode.IsWithPreceedingIcon = true
				taskGroupNode.PreceedingIcon = string(buttons.BUTTON_folder_open)

				setCurrentBuildingTreeRole(stager, "taskgroup:"+taskGroup.Name)
				for _, task := range stager.getTasksOfTaskGroup(taskGroup) {
					stager.treeTask(diagram, task, taskGroupNode)
				}
				setCurrentBuildingTreeRole(stager, "")
			}
		}

		for _, task := range library.RootTasks {
			stager.treeTask(diagram, task, wbsNode)
		}
	}

	if len(library.RootResources) > 0 {
		resourcesNode := &tree.Node{
			Name:                 "Ressources",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsResourcesNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, resourcesNode)
		resourcesNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsResourcesNodeExpanded)
		resourcesNode.OnClick = onNodeClicked(stager, diagram)

		confRBSNode := ItemShapeAndLinkButtonConfiguration[
			Resource, *Resource, // AT, PAT (Added Element)
			Resource, *Resource, // ParentAT, PParentAT (Parent Element)
			ResourceShape, *ResourceShape, // CT, PCT (Concrete Shape)
			ResourceCompositionShape, *ResourceCompositionShape, // ACT, PACT (Association Shape)
		]{
			parentNode:                         resourcesNode,
			sliceForNewAddedItem:               &library.RootResources,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &diagram.IsResourcesNodeExpanded,
			receivingDiagram:                   diagram,
			sliceForNewAddedShape:              &diagram.Resource_Shapes,
			sliceForNewCompositionShapes:       &diagram.ResourceComposition_Shapes,
		}
		callbacksRBSNode := addCreateItemShapeAndLinkButton(stager, confRBSNode)
		callbacksRBSNode.OnBeforeCommit = func() {
			diagram.IsResourcesNodeExpanded = true
			diagram.IsExpanded = true
		}

		for _, resource := range library.RootResources {
			stager.treeResourceinDiagram(diagram, resource, resourcesNode)
		}
	}

	if len(library.Notes) > 0 {
		notesNode := &tree.Node{
			Name:                 "Notes",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsNotesNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, notesNode)
		notesNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&diagram.IsNotesNodeExpanded)
		notesNode.OnClick = onNodeClicked(stager, diagram)

		confNotesNode := ItemShapeAndLinkButtonConfiguration[
			Note, *Note, // AT, PAT (Added Element)
			Note, *Note, // ParentAT, PParentAT (Parent Element)
			NoteShape, *NoteShape, // CT, PCT (Concrete Shape)
			NoteProductShape, *NoteProductShape, // ACT, PACT (Association Shape)
		]{
			parentNode:                         notesNode,
			sliceForNewAddedItem:               &library.Notes,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &diagram.IsNotesNodeExpanded,
			receivingDiagram:                   diagram,
			sliceForNewAddedShape:              &diagram.Note_Shapes,
			sliceForNewCompositionShapes:       &diagram.NoteProductShapes,
		}
		callbacksNotesNode := addCreateItemShapeAndLinkButton(stager, confNotesNode)
		callbacksNotesNode.OnBeforeCommit = func() {
			diagram.IsNotesNodeExpanded = true
			diagram.IsExpanded = true
		}

		for _, note := range library.Notes {
			var dummyMap map[*Note]*NoteProductShape
			var dummySlice *[]*NoteProductShape

			noteNodeConf := TreeNodeShapeAndLinkConfiguration[
				*Note, Note, // AT, AT_
				*NoteShape, NoteShape, // CT, CT_
				*NoteProductShape, NoteProductShape, // ACT, ACT_
				*Diagram, // DiagramType
			]{

				diagram:                      diagram,
				parentNode:                   notesNode,
				element:                      note,
				parentElement:                (*Note)(nil),
				elementsWhoseNodeIsExpanded:  &diagram.NotesWhoseNodeIsExpanded,
				shapes:                       &diagram.Note_Shapes,
				shapesMap:                    diagram.map_Note_NoteShape,
				map_Element_CompositionShape: dummyMap,
				compositionShapes:            dummySlice,
			}
			noteNode := addNodeToTree(stager, noteNodeConf)
			noteNode.IsWithPreceedingIcon = true
			noteNode.PreceedingIcon = string(buttons.BUTTON_description)

			// allow display of associations note to products
			for _, product := range note.Products {
				nodeProduct := &tree.Node{
					Name:                 product.Name,
					IsNodeClickable:      true,
					IsWithPreceedingIcon: true,
					PreceedingIcon:       string(buttons.BUTTON_category),
					IsInEditMode:         product.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeProduct)
				addRenameButton(product, nodeProduct, stager)
				nodeProduct.OnNameChange = stager.onNameChange(product)
				nodeProduct.OnClick = onNodeClicked(stager, product)

				showHideRelationButton := &tree.Button{
					Name: GetGongstructNameFromPointer(product) + "- showHideRelationButton" + note.Name + " - " + product.Name,

					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeProduct.Buttons = append(nodeProduct.Buttons, showHideRelationButton)

				_, targetHasShape := diagram.map_Product_ProductShape[product]
				noteProductShape, hasLink := diagram.map_Note_NoteProductShape[noteProductKey{Note: note, Product: product}]
				if _, ok := diagram.map_Product_ProductShape[product]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {

						nodeProduct.IsChecked = hasLink

						if hasLink {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to product \"" + product.Name + "\""
							// what to do when the product node is clicked
							showHideRelationButton.OnClick = onRemoveAssociationShape(stager, noteProductShape, &diagram.NoteProductShapes)
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to product \"" + product.Name + "\""
							showHideRelationButton.OnClick = onAddAssociationShape(stager, note, product, &diagram.NoteProductShapes)
						}
					}
				}
				wireAssociationNodeNavigation(stager, diagram, nodeProduct, noteProductShape, noteProductShape, hasLink, note, product, targetHasShape, "")
				EnsureRenameIsFirst(nodeProduct)
			}

			for _, task := range note.Tasks {
				nodeTask := &tree.Node{
					Name:                 task.Name,
					IsNodeClickable:      true,
					IsWithPreceedingIcon: true,
					PreceedingIcon:       string(buttons.BUTTON_task),
					IsInEditMode:         task.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeTask)
				addRenameButton(task, nodeTask, stager)
				nodeTask.OnNameChange = stager.onNameChange(task)
				nodeTask.OnClick = onNodeClicked(stager, task)
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(task),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeTask.Buttons = append(nodeTask.Buttons, showHideRelationButton)
				_, targetHasShape := diagram.map_Task_TaskShape[task]
				noteTaskShape, hasLink := diagram.map_Note_NoteTaskShape[noteTaskKey{Note: note, Task: task}]
				if _, ok := diagram.map_Task_TaskShape[task]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						nodeTask.IsChecked = hasLink

						if hasLink {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to task \"" + task.Name + "\""
							// what to do when the product node is clicked
							showHideRelationButton.OnClick = onRemoveAssociationShape(stager, noteTaskShape, &diagram.NoteTaskShapes)
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to task \"" + task.Name + "\""
							showHideRelationButton.OnClick = onAddAssociationShape(stager, note, task, &diagram.NoteTaskShapes)
						}
					}
				}
				wireAssociationNodeNavigation(stager, diagram, nodeTask, noteTaskShape, noteTaskShape, hasLink, note, task, targetHasShape, "")
				EnsureRenameIsFirst(nodeTask)
			}

			for _, resource := range note.Resources {
				nodeResource := &tree.Node{
					Name:                 resource.Name,
					IsNodeClickable:      true,
					IsWithPreceedingIcon: true,
					PreceedingIcon:       string(buttons.BUTTON_engineering),
					IsInEditMode:         resource.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeResource)
				addRenameButton(resource, nodeResource, stager)
				nodeResource.OnNameChange = stager.onNameChange(resource)
				nodeResource.OnClick = onNodeClicked(stager, resource)
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(resource),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeResource.Buttons = append(nodeResource.Buttons, showHideRelationButton)
				_, targetHasShape := diagram.map_Resource_ResourceShape[resource]
				noteResourceShape, hasLink := diagram.map_Note_NoteResourceShape[noteResourceKey{Note: note, Resource: resource}]
				if _, ok := diagram.map_Resource_ResourceShape[resource]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						nodeResource.IsChecked = hasLink
						if hasLink {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to resource \"" + resource.Name + "\""
							// what to do when the product node is clicked
							showHideRelationButton.OnClick = onRemoveAssociationShape(stager, noteResourceShape, &diagram.NoteResourceShapes)
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to resource \"" + resource.Name + "\""
							showHideRelationButton.OnClick = onAddAssociationShape(stager, note, resource, &diagram.NoteResourceShapes)
						}
					}
				}
				wireAssociationNodeNavigation(stager, diagram, nodeResource, noteResourceShape, noteResourceShape, hasLink, note, resource, targetHasShape, "")
				EnsureRenameIsFirst(nodeResource)
			}
		}
	}
	EnsureRenameIsFirst(diagramNode)
}

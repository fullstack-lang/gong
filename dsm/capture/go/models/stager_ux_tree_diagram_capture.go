package models

import (
	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeDiagramCapture(library *Library, diagram *Diagram, libraryNode *tree.Node) {
	diagramNode := &tree.Node{
		Name:              diagram.Name,
		IsExpanded:        diagram.IsExpanded,
		IsNodeClickable:   true,
		HasCheckboxButton: true,
		IsChecked:         diagram.IsChecked,

		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(buttons.BUTTON_schema),

		IsInEditMode: diagram.GetIsInRenameMode(),
	}
	libraryNode.Children = append(libraryNode.Children, diagramNode)

	addRenameButton(diagram, diagramNode, stager)

	diagramNode.OnIsCheckedChanged = func(isChecked bool) {
		if isChecked {
			// reset all ddiagram selection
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
			// reset all ddiagram selection
			for diagram_ := range *stager.stage.GetInstancesSet[*Diagram]() {
				diagram_.IsChecked = false
			}
			clearShapeAppearanceForm(stager)
		}
		stager.stage.Commit()
	}
	diagramNode.OnIsExpandedChange = func(isExpanded bool) {
		diagram.IsExpanded = isExpanded
		stager.stage.Commit()
	}
	diagramNode.OnNameChange = func(newName string) {
		diagram.Name = newName
		diagram.SetIsInRenameMode(false)
		stager.stage.Commit()
	}
	diagramNode.OnClick = onNodeClicked(stager, diagram)

	{
		editButton := &tree.Button{
			Name:            "Diagram Editability",
			Icon:            string(buttons.BUTTON_edit),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Edit diagram",
			OnClick: func() {
				diagram.IsEditable_ = !diagram.IsEditable_
				stager.stage.Commit()
			},
		}
		if diagram.IsEditable_ {
			editButton.Icon = string(buttons.BUTTON_edit_off)
			editButton.ToolTipText = "Stop editing diagram"
		}
		diagramNode.Buttons = append(diagramNode.Buttons, editButton)
	}
	{
		showCorrespondencesButton := &tree.Button{
			Name:            "Diagram Pivot Correspondences",
			Icon:            string(buttons.BUTTON_compare_arrows),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,

			OnClick: func() {
				diagram.IsShowPivotCorrespondences = !diagram.IsShowPivotCorrespondences
				stager.stage.Commit()
			},
		}
		if !diagram.IsShowPivotCorrespondences {
			showCorrespondencesButton.Icon = string(buttons.BUTTON_compare_arrows)
			showCorrespondencesButton.ToolTipText = "Show Pivot Correspondences"
		} else {
			showCorrespondencesButton.Icon = string(buttons.BUTTON_sync_disabled)
			showCorrespondencesButton.ToolTipText = "Hide Pivot Correspondences"
		}
		diagramNode.Buttons = append(diagramNode.Buttons, showCorrespondencesButton)
	}
	if diagramNode.Menu == nil {
		diagramNode.Menu = &tree.Menu{Name: "Menu"}
	}
	{
		copyButton := &tree.Button{
			Name:            "Diagram Copy",
			Icon:            string(buttons.BUTTON_copy_all),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Copy Diagram",
			OnClick:         onCopyDiagram(stager, diagram),
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, copyButton)
	}
	{
		showAllButton := &tree.Button{
			Name:            "Diagram Show All",
			Icon:            string(buttons.BUTTON_all_out),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Show All Elements in the Diagram",
			OnClick:         onShowAllInDiagram(stager, diagram),
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, showAllButton)
	}
	{
		showAllButton := &tree.Button{
			Name:            "Diagram Prefix",
			Icon:            string(buttons.BUTTON_show_chart),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,

			OnClick: func() {
				diagram.ShowPrefix = !diagram.ShowPrefix
				stager.stage.Commit()
			},
		}
		if !diagram.ShowPrefix {
			showAllButton.Icon = string(buttons.BUTTON_label)
			showAllButton.ToolTipText = "Show Prefix"
		} else {
			showAllButton.Icon = string(buttons.BUTTON_label_off)
			showAllButton.ToolTipText = "Hide Prefix"
		}
		diagramNode.Menu.Buttons = append(diagramNode.Menu.Buttons, showAllButton)
	}

	// Menu buttons on diagramNode to create root items and their shapes in the diagram
	{
		confMenuNotes := ItemAndShapeButtonConfiguration[
			Note, *Note,
			Library, *Library,
			NoteShape, *NoteShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Note, *Note,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.Notes,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsNotesNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Note_Shapes,
		}
		cbMenuNotes := addCreateItemAndShapeButton(stager, confMenuNotes)
		cbMenuNotes.OnBeforeCommit = func() {
			diagram.IsNotesNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuConcepts := ItemAndShapeButtonConfiguration[
			Concept, *Concept,
			Library, *Library,
			ConceptShape, *ConceptShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Concept, *Concept,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootConcepts,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsConceptsNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Concept_Shapes,
		}
		cbMenuConcepts := addCreateItemAndShapeButton(stager, confMenuConcepts)
		cbMenuConcepts.OnBeforeCommit = func() {
			diagram.IsConceptsNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuViews := ItemAndShapeButtonConfiguration[
			View, *View,
			Library, *Library,
			ViewShape, *ViewShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				View, *View,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootViews,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsViewsNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.View_Shapes,
		}
		cbMenuViews := addCreateItemAndShapeButton(stager, confMenuViews)
		cbMenuViews.OnBeforeCommit = func() {
			diagram.IsViewsNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuRequirements := ItemAndShapeButtonConfiguration[
			Requirement, *Requirement,
			Library, *Library,
			RequirementShape, *RequirementShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Requirement, *Requirement,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootRequirements,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsRequirementsNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Requirement_Shapes,
		}
		cbMenuRequirements := addCreateItemAndShapeButton(stager, confMenuRequirements)
		cbMenuRequirements.OnBeforeCommit = func() {
			diagram.IsRequirementsNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuDeliverables := ItemAndShapeButtonConfiguration[
			Deliverable, *Deliverable,
			Library, *Library,
			DeliverableShape, *DeliverableShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Deliverable, *Deliverable,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootDeliverables,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsPBSNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Deliverable_Shapes,
		}
		cbMenuDeliverables := addCreateItemAndShapeButton(stager, confMenuDeliverables)
		cbMenuDeliverables.OnBeforeCommit = func() {
			diagram.IsPBSNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuStakeholders := ItemAndShapeButtonConfiguration[
			Stakeholder, *Stakeholder,
			Library, *Library,
			StakeholderShape, *StakeholderShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Stakeholder, *Stakeholder,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootStakeholders,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsStakeholdersNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Stakeholder_Shapes,
		}
		cbMenuStakeholders := addCreateItemAndShapeButton(stager, confMenuStakeholders)
		cbMenuStakeholders.OnBeforeCommit = func() {
			diagram.IsStakeholdersNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuConcerns := ItemAndShapeButtonConfiguration[
			Concern, *Concern,
			Library, *Library,
			ConcernShape, *ConcernShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Concern, *Concern,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.RootConcerns,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsConcernsNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Concern_Shapes,
		}
		cbMenuConcerns := addCreateItemAndShapeButton(stager, confMenuConcerns)
		cbMenuConcerns.OnBeforeCommit = func() {
			diagram.IsConcernsNodeExpanded = true
			diagram.IsExpanded = true
		}

		confMenuLibraries := ItemAndShapeButtonConfiguration[
			Library, *Library,
			Library, *Library,
			LibraryShape, *LibraryShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Library, *Library,
				Library, *Library,
			]{
				parentNode:                         diagramNode,
				sliceForNewAddedItem:               &library.SubLibraries,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsLibrariesNodeExpanded,
				IsButtonInMenu:                     true,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Library_Shapes,
		}
		cbMenuLibraries := addCreateItemAndShapeButton(stager, confMenuLibraries)
		cbMenuLibraries.OnBeforeCommit = func() {
			diagram.IsLibrariesNodeExpanded = true
			diagram.IsExpanded = true
		}
	}

	if len(stager.stage.GetInstancesSorted[*Library]()) > 1 {
		librariesCategoryNode := &tree.Node{
			Name:                 "Libraries",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsLibrariesNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, librariesCategoryNode)
		librariesCategoryNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsLibrariesNodeExpanded)

		confSubLibraries := ItemAndShapeButtonConfiguration[
			Library, *Library,
			Library, *Library,
			LibraryShape, *LibraryShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Library, *Library,
				Library, *Library,
			]{
				parentNode:                         librariesCategoryNode,
				sliceForNewAddedItem:               &library.SubLibraries,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsLibrariesNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Library_Shapes,
		}
		addCreateItemAndShapeButton(stager, confSubLibraries)

		if diagram.IsLibrariesNodeExpanded {
			stager.treeLibraryBSinDiagram(diagram, stager.GetRootLibrary(), librariesCategoryNode)
		}
	}

	diagram.map_Concern_ConcernCompositionShape = make(map[*Concern]*ConcernCompositionShape)
	for _, shape := range diagram.ConcernComposition_Shapes {
		if shape.Concern != nil {
			diagram.map_Concern_ConcernCompositionShape[shape.Concern] = shape
		}
	}

	if len(library.RootConcerns) > 0 {
		wbsNode := &tree.Node{
			Name:                 "Concerns",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsConcernsNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, wbsNode)
		wbsNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsConcernsNodeExpanded)

		confRootConcerns := ItemAndShapeButtonConfiguration[
			Concern, *Concern,
			Library, *Library,
			ConcernShape, *ConcernShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Concern, *Concern,
				Library, *Library,
			]{
				parentNode:                         wbsNode,
				sliceForNewAddedItem:               &library.RootConcerns,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsConcernsNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Concern_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootConcerns)

		for _, x := range library.RootConcerns {
			stager.treeConcernBSinDiagram(diagram, x, wbsNode)
		}
	}

	if len(library.RootStakeholders) > 0 {
		stakeholderNode := &tree.Node{
			Name:                 "Stakeholders",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsStakeholdersNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, stakeholderNode)
		stakeholderNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsStakeholdersNodeExpanded)

		confRootStakeholders := ItemAndShapeButtonConfiguration[
			Stakeholder, *Stakeholder,
			Library, *Library,
			StakeholderShape, *StakeholderShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Stakeholder, *Stakeholder,
				Library, *Library,
			]{
				parentNode:                         stakeholderNode,
				sliceForNewAddedItem:               &library.RootStakeholders,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsStakeholdersNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Stakeholder_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootStakeholders)

		for _, x := range library.RootStakeholders {
			stager.treeStakeholderBSinDiagram(diagram, x, stakeholderNode)
		}
	}

	if len(library.RootDeliverables) > 0 {
		delivarablesNode := &tree.Node{
			Name:                 "Deliverables",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsPBSNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, delivarablesNode)
		delivarablesNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsPBSNodeExpanded)

		confRootDeliverables := ItemAndShapeButtonConfiguration[
			Deliverable, *Deliverable,
			Library, *Library,
			DeliverableShape, *DeliverableShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Deliverable, *Deliverable,
				Library, *Library,
			]{
				parentNode:                         delivarablesNode,
				sliceForNewAddedItem:               &library.RootDeliverables,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsPBSNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Deliverable_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootDeliverables)

		for _, x := range library.RootDeliverables {
			stager.treeDeliverableRecusriveInDiagram(diagram, x, delivarablesNode)
		}
	}

	if len(library.RootRequirements) > 0 {
		requirementsNode := &tree.Node{
			Name:                 "Requirements",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsRequirementsNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, requirementsNode)
		requirementsNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsRequirementsNodeExpanded)

		confRootRequirements := ItemAndShapeButtonConfiguration[
			Requirement, *Requirement,
			Library, *Library,
			RequirementShape, *RequirementShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Requirement, *Requirement,
				Library, *Library,
			]{
				parentNode:                         requirementsNode,
				sliceForNewAddedItem:               &library.RootRequirements,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsRequirementsNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Requirement_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootRequirements)

		for _, req := range library.RootRequirements {
			stager.treeRequirementBSinDiagram(diagram, req, requirementsNode)
		}
	}

	if len(library.RootViews) > 0 {
		viewsNode := &tree.Node{
			Name:                 "Views",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsViewsNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, viewsNode)
		viewsNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsViewsNodeExpanded)

		confRootViews := ItemAndShapeButtonConfiguration[
			View, *View,
			Library, *Library,
			ViewShape, *ViewShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				View, *View,
				Library, *Library,
			]{
				parentNode:                         viewsNode,
				sliceForNewAddedItem:               &library.RootViews,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsViewsNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.View_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootViews)

		for _, view := range library.RootViews {
			stager.treeViewBSinDiagram(diagram, view, viewsNode)
		}
	}

	if len(library.RootConcepts) > 0 {
		conceptsNode := &tree.Node{
			Name:                 "Concepts",
			FontStyle:            tree.ITALIC,
			IsExpanded:           diagram.IsConceptsNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_folder),
		}
		diagramNode.Children = append(diagramNode.Children, conceptsNode)
		conceptsNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsConceptsNodeExpanded)

		confRootConcepts := ItemAndShapeButtonConfiguration[
			Concept, *Concept,
			Library, *Library,
			ConceptShape, *ConceptShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Concept, *Concept,
				Library, *Library,
			]{
				parentNode:                         conceptsNode,
				sliceForNewAddedItem:               &library.RootConcepts,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsConceptsNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Concept_Shapes,
		}
		addCreateItemAndShapeButton(stager, confRootConcepts)

		for _, concept := range library.RootConcepts {
			stager.treeConceptBSinDiagram(diagram, concept, conceptsNode)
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
		notesNode.OnIsExpandedChange = stager.OnUpdateExpansion(&diagram.IsNotesNodeExpanded)

		confNotes := ItemAndShapeButtonConfiguration[
			Note, *Note,
			Library, *Library,
			NoteShape, *NoteShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
				Note, *Note,
				Library, *Library,
			]{
				parentNode:                         notesNode,
				sliceForNewAddedItem:               &library.Notes,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &diagram.IsNotesNodeExpanded,
			},
			receivingDiagram:      diagram,
			sliceForNewAddedShape: &diagram.Note_Shapes,
		}
		addCreateItemAndShapeButton(stager, confNotes)

		for _, note := range library.Notes {
			confNode := TreeNodeAndShapeConfigurationWithoutLink[
				*Note, Note,
				*Note, Note, // Parent is not used
				*NoteShape, NoteShape,
				*Diagram,
			]{
				diagram:                     diagram,
				parentNode:                  notesNode,
				element:                     note,
				parentElement:               nil,
				elementsWhoseNodeIsExpanded: &diagram.NotesWhoseNodeIsExpanded,
				shapes:                      &diagram.Note_Shapes,
				shapesMap:                   diagram.map_Note_NoteShape,
			}
			noteNode := addNodeToTreeWithoutLink(stager, confNode)

			// allow display of associations note to deliverables
			for _, deliverable := range note.Deliverables {
				nodeDeliverable := &tree.Node{
					Name:            deliverable.Name,
					IsNodeClickable: true,
					IsInEditMode:    deliverable.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeDeliverable)
				addRenameButton(deliverable, nodeDeliverable, stager)
				nodeDeliverable.OnNameChange = func(newName string) {
					deliverable.SetName(newName)
					deliverable.SetIsInRenameMode(false)
					stager.stage.Commit()
				}

				showHideRelationButton := &tree.Button{
					Name: GetGongstructNameFromPointer(deliverable) + "- showHideRelationButton" + note.Name + " - " + deliverable.Name,

					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeDeliverable.Buttons = append(nodeDeliverable.Buttons, showHideRelationButton)

				if _, ok := diagram.map_Deliverable_DeliverableShape[deliverable]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {

						noteDeliverableShape, ok := diagram.map_Note_NoteDeliverableShape[noteDeliverableKey{Note: note, Deliverable: deliverable}]
						nodeDeliverable.IsChecked = ok

						if ok {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to deliverable \"" + deliverable.Name + "\""
							// what to do when the deliverable node is clicked
							showHideRelationButton.OnClick = func() { onRemoveAssociationShape(stager, noteDeliverableShape, &diagram.NoteDeliverableShapes)() }
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to deliverable \"" + deliverable.Name + "\""
							showHideRelationButton.OnClick = func() { onAddAssociationShape(stager, note, deliverable, &diagram.NoteDeliverableShapes)() }
						}
					}
				}
			}

			for _, task := range note.Tasks {
				nodeTask := &tree.Node{
					Name:            task.Name,
					IsNodeClickable: true,
					IsInEditMode:    task.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeTask)
				addRenameButton(task, nodeTask, stager)
				nodeTask.OnNameChange = func(newName string) {
					task.SetName(newName)
					task.SetIsInRenameMode(false)
					stager.stage.Commit()
				}
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(task),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeTask.Buttons = append(nodeTask.Buttons, showHideRelationButton)
				if _, ok := diagram.map_Concern_ConcernShape[task]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						noteTaskShape, ok := diagram.map_Note_NoteTaskShape[noteTaskKey{Note: note, Task: task}]
						nodeTask.IsChecked = ok

						if ok {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to task \"" + task.Name + "\""
							// what to do when the deliverable node is clicked
							showHideRelationButton.OnClick = func() { onRemoveAssociationShape(stager, noteTaskShape, &diagram.NoteTaskShapes)() }
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to task \"" + task.Name + "\""
							showHideRelationButton.OnClick = func() { onAddAssociationShape(stager, note, task, &diagram.NoteTaskShapes)() }
						}
					}
				}
			}

			for _, resource := range note.Resources {
				nodeResource := &tree.Node{
					Name:            resource.Name,
					IsNodeClickable: true,
					IsInEditMode:    resource.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeResource)
				addRenameButton(resource, nodeResource, stager)
				nodeResource.OnNameChange = func(newName string) {
					resource.SetName(newName)
					resource.SetIsInRenameMode(false)
					stager.stage.Commit()
				}
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(resource),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeResource.Buttons = append(nodeResource.Buttons, showHideRelationButton)
				if _, ok := diagram.map_Stakeholder_StakeholderShape[resource]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						noteResourceShape, ok := diagram.map_Note_NoteResourceShape[noteResourceKey{Note: note, Stakeholder: resource}]
						nodeResource.IsChecked = ok
						if ok {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to resource \"" + resource.Name + "\""
							// what to do when the deliverable node is clicked
							showHideRelationButton.OnClick = func() { onRemoveAssociationShape(stager, noteResourceShape, &diagram.NoteResourceShapes)() }
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to resource \"" + resource.Name + "\""
							showHideRelationButton.OnClick = func() { onAddAssociationShape(stager, note, resource, &diagram.NoteResourceShapes)() }
						}
					}
				}
			}

			for _, view := range note.Views {
				nodeView := &tree.Node{
					Name:            view.Name,
					IsNodeClickable: true,
					IsInEditMode:    view.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeView)
				addRenameButton(view, nodeView, stager)
				nodeView.OnNameChange = func(newName string) {
					view.SetName(newName)
					view.SetIsInRenameMode(false)
					stager.stage.Commit()
				}
				nodeView.OnClick = onNodeClicked(stager, view)
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(view),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeView.Buttons = append(nodeView.Buttons, showHideRelationButton)
				if _, ok := diagram.map_View_ViewShape[view]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						noteViewShape, ok := diagram.map_Note_NoteViewShape[noteViewKey{Note: note, View: view}]
						nodeView.IsChecked = ok
						if ok {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to view \"" + view.Name + "\""
							showHideRelationButton.OnClick = func() { onRemoveAssociationShape(stager, noteViewShape, &diagram.NoteViewShapes)() }
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to view \"" + view.Name + "\""
							showHideRelationButton.OnClick = func() { onAddAssociationShape(stager, note, view, &diagram.NoteViewShapes)() }
						}
					}
				}
			}

			for _, concept := range note.Concepts {
				nodeConcept := &tree.Node{
					Name:            concept.Name,
					IsNodeClickable: true,
					IsInEditMode:    concept.GetIsInRenameMode(),
				}
				noteNode.Children = append(noteNode.Children, nodeConcept)
				addRenameButton(concept, nodeConcept, stager)
				nodeConcept.OnNameChange = func(newName string) {
					concept.SetName(newName)
					concept.SetIsInRenameMode(false)
					stager.stage.Commit()
				}
				nodeConcept.OnClick = onNodeClicked(stager, concept)
				showHideRelationButton := &tree.Button{
					Name:            GetGongstructNameFromPointer(concept),
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				nodeConcept.Buttons = append(nodeConcept.Buttons, showHideRelationButton)
				if _, ok := diagram.map_Concept_ConceptShape[concept]; ok {
					if _, ok := diagram.map_Note_NoteShape[note]; ok {
						noteConceptShape, ok := diagram.map_Note_NoteConceptShape[noteConceptKey{Note: note, Concept: concept}]
						nodeConcept.IsChecked = ok
						if ok {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility_off)
							showHideRelationButton.ToolTipText = "Hide link from note \"" + note.Name +
								"\" to concept \"" + concept.Name + "\""
							showHideRelationButton.OnClick = func() { onRemoveAssociationShape(stager, noteConceptShape, &diagram.NoteConceptShapes)() }
						} else {
							showHideRelationButton.Icon = string(buttons.BUTTON_visibility)
							showHideRelationButton.ToolTipText = "Show link from note \"" + note.Name +
								"\" to concept \"" + concept.Name + "\""
							showHideRelationButton.OnClick = func() { onAddAssociationShape(stager, note, concept, &diagram.NoteConceptShapes)() }
						}
					}
				}
			}
		}
	}

	EnsureRenameIsFirst(diagramNode)
}

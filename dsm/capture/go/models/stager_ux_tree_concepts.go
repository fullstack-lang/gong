package models

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeConceptBSinDiagram(diagram *Diagram, concept *Concept, parentNode *tree.Node) {
	confNode := TreeNodeAndShapeConfigurationWithoutLink[
		*Concept, Concept,
		*Concept, Concept, // Parent is not used
		*ConceptShape, ConceptShape,
		*Diagram,
	]{
		diagram:                     diagram,
		parentNode:                  parentNode,
		element:                     concept,
		parentElement:               nil,
		elementsWhoseNodeIsExpanded: &diagram.ConceptsWhoseNodeIsExpanded,
		shapes:                      &diagram.Concept_Shapes,
		shapesMap:                   diagram.map_Concept_ConceptShape,
	}
	conceptNode := addNodeToTreeWithoutLink(stager, confNode)

	var views []*View
	for view := range *stager.stage.GetInstancesSet[*View]() {
		if slices.Contains(view.Concepts, concept) {
			views = append(views, view)
		}
	}

	if len(views) > 0 {
		slices.SortFunc(views, func(a, b *View) int {
			return cmp.Compare(a.Name, b.Name)
		})

		viewsNode := &tree.Node{
			Name:                 fmt.Sprintf("Views (%d)", len(views)),
			IsExpanded:           slices.Index(diagram.ConceptsWhoseViewsNodeIsExpanded, concept) != -1,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_input),
		}
		conceptNode.Children = append(conceptNode.Children, viewsNode)

		setCallbacksExpandableNode(stager, viewsNode, concept, &diagram.ConceptsWhoseViewsNodeIsExpanded)

		for _, view := range views {
			viewNode := &tree.Node{
				Name:                    view.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				IsInEditMode:            view.GetIsInRenameMode(),
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
			}
			viewsNode.Children = append(viewsNode.Children, viewNode)
			addRenameButton(view, viewNode, stager)
			viewNode.OnNameChange = func(newName string) {
				view.SetName(newName)
				view.SetIsInRenameMode(false)
				stager.stage.Commit()
			}

			if _, ok := diagram.map_View_ViewShape[view]; ok {
				if _, ok := diagram.map_Concept_ConceptShape[concept]; ok {

					viewNode.HasCheckboxButton = true

					key := viewConceptKey{
						View:    view,
						Concept: concept,
					}
					associationShape, ok := diagram.map_ViewConceptKey_ViewConceptShape[key]
					viewNode.IsChecked = ok

					if ok {
						viewNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						viewNode.CheckboxToolTipText = "Check to add shape to diagram"
					}

					viewNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, view, concept, &diagram.ViewConceptShapes)
							stager.stage.Commit()
						} else {
							associationShape.UnstageVoid(stager.stage)
							stager.stage.Commit()
						}
					}

					viewNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								associationShape.SetIsHidden(!associationShape.GetIsHidden())
								stager.stage.Commit()
							},
						},
					}
					if ok {
						if associationShape.GetIsHidden() {
							viewNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							viewNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						viewNode.Buttons[0].IsDisabled = true
					}
				}
			}
		}
	}

	var deliverables []*Deliverable
	for deliverable := range *stager.stage.GetInstancesSet[*Deliverable]() {
		if slices.Contains(deliverable.Concepts, concept) {
			deliverables = append(deliverables, deliverable)
		}
	}

	if len(deliverables) > 0 {
		slices.SortFunc(deliverables, func(a, b *Deliverable) int {
			return cmp.Compare(a.Name, b.Name)
		})

		deliverablesNode := &tree.Node{
			Name:                 fmt.Sprintf("Deliverables (%d)", len(deliverables)),
			IsExpanded:           slices.Index(diagram.ConceptsWhoseDeliverablesNodeIsExpanded, concept) != -1,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_input),
		}
		conceptNode.Children = append(conceptNode.Children, deliverablesNode)

		setCallbacksExpandableNode(stager, deliverablesNode, concept, &diagram.ConceptsWhoseDeliverablesNodeIsExpanded)

		for _, deliverable := range deliverables {
			deliverableNode := &tree.Node{
				Name:                    deliverable.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				IsInEditMode:            deliverable.GetIsInRenameMode(),
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
			}
			deliverablesNode.Children = append(deliverablesNode.Children, deliverableNode)
			addRenameButton(deliverable, deliverableNode, stager)
			deliverableNode.OnNameChange = func(newName string) {
				deliverable.SetName(newName)
				deliverable.SetIsInRenameMode(false)
				stager.stage.Commit()
			}

			if _, ok := diagram.map_Deliverable_DeliverableShape[deliverable]; ok {
				if _, ok := diagram.map_Concept_ConceptShape[concept]; ok {

					deliverableNode.HasCheckboxButton = true

					key := deliverableConceptKey{
						Deliverable: deliverable,
						Concept:     concept,
					}
					associationShape, ok := diagram.map_DeliverableConceptKey_DeliverableConceptShape[key]
					deliverableNode.IsChecked = ok

					if ok {
						deliverableNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						deliverableNode.CheckboxToolTipText = "Check to add shape to diagram"
					}

					deliverableNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, deliverable, concept, &diagram.DeliverableConceptShapes)
							stager.stage.Commit()
						} else {
							associationShape.UnstageVoid(stager.stage)
							stager.stage.Commit()
						}
					}

					deliverableNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								associationShape.SetIsHidden(!associationShape.GetIsHidden())
								stager.stage.Commit()
							},
						},
					}
					if ok {
						if associationShape.GetIsHidden() {
							deliverableNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							deliverableNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						deliverableNode.Buttons[0].IsDisabled = true
					}
				}
			}
		}
	}

	var requirements []*Requirement
	for requirement := range *stager.stage.GetInstancesSet[*Requirement]() {
		if slices.Contains(requirement.Concepts, concept) {
			requirements = append(requirements, requirement)
		}
	}

	if len(requirements) > 0 {
		slices.SortFunc(requirements, func(a, b *Requirement) int {
			return cmp.Compare(a.Name, b.Name)
		})

		requirementsNode := &tree.Node{
			Name:                 fmt.Sprintf("Requirements (%d)", len(requirements)),
			IsExpanded:           slices.Index(diagram.ConceptsWhoseRequirementsNodeIsExpanded, concept) != -1,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_input),
		}
		conceptNode.Children = append(conceptNode.Children, requirementsNode)

		setCallbacksExpandableNode(stager, requirementsNode, concept, &diagram.ConceptsWhoseRequirementsNodeIsExpanded)

		for _, requirement := range requirements {
			requirementNode := &tree.Node{
				Name:                    requirement.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				IsInEditMode:            requirement.GetIsInRenameMode(),
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
			}
			requirementsNode.Children = append(requirementsNode.Children, requirementNode)
			addRenameButton(requirement, requirementNode, stager)
			requirementNode.OnNameChange = func(newName string) {
				requirement.SetName(newName)
				requirement.SetIsInRenameMode(false)
				stager.stage.Commit()
			}

			if _, ok := diagram.map_Requirement_RequirementShape[requirement]; ok {
				if _, ok := diagram.map_Concept_ConceptShape[concept]; ok {

					requirementNode.HasCheckboxButton = true

					key := requirementConceptKey{
						Requirement: requirement,
						Concept:     concept,
					}
					associationShape, ok := diagram.map_RequirementConceptKey_RequirementConceptShape[key]
					requirementNode.IsChecked = ok

					if ok {
						requirementNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						requirementNode.CheckboxToolTipText = "Check to add shape to diagram"
					}

					requirementNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, requirement, concept, &diagram.RequirementConceptShapes)
							stager.stage.Commit()
						} else {
							associationShape.UnstageVoid(stager.stage)
							stager.stage.Commit()
						}
					}

					requirementNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								associationShape.SetIsHidden(!associationShape.GetIsHidden())
								stager.stage.Commit()
							},
						},
					}
					if ok {
						if associationShape.GetIsHidden() {
							requirementNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							requirementNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						requirementNode.Buttons[0].IsDisabled = true
					}
				}
			}
		}
	}

	var notes []*Note
	for note := range *stager.stage.GetInstancesSet[*Note]() {
		if slices.Contains(note.Concepts, concept) {
			notes = append(notes, note)
		}
	}

	if len(notes) > 0 {
		slices.SortFunc(notes, func(a, b *Note) int {
			return cmp.Compare(a.Name, b.Name)
		})

		notesNode := &tree.Node{
			Name:                 fmt.Sprintf("Notes (%d)", len(notes)),
			IsExpanded:           slices.Index(diagram.ConceptsWhoseNotesNodeIsExpanded, concept) != -1,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_input),
		}
		conceptNode.Children = append(conceptNode.Children, notesNode)

		setCallbacksExpandableNode(stager, notesNode, concept, &diagram.ConceptsWhoseNotesNodeIsExpanded)

		for _, note := range notes {
			noteNode := &tree.Node{
				Name:                    note.GetName(),
				IsExpanded:              true,
				IsNodeClickable:         true,
				IsInEditMode:            note.GetIsInRenameMode(),
				CheckboxHasToolTip:      true,
				CheckboxToolTipPosition: tree.Right,
			}
			notesNode.Children = append(notesNode.Children, noteNode)
			addRenameButton(note, noteNode, stager)
			noteNode.OnNameChange = func(newName string) {
				note.SetName(newName)
				note.SetIsInRenameMode(false)
				stager.stage.Commit()
			}
			noteNode.OnClick = onNodeClicked(stager, note)

			if _, ok := diagram.map_Note_NoteShape[note]; ok {
				if _, ok := diagram.map_Concept_ConceptShape[concept]; ok {

					noteNode.HasCheckboxButton = true

					key := noteConceptKey{
						Note:    note,
						Concept: concept,
					}
					associationShape, ok := diagram.map_Note_NoteConceptShape[key]
					noteNode.IsChecked = ok

					if ok {
						noteNode.CheckboxToolTipText = "Uncheck to remove shape from diagram"
					} else {
						noteNode.CheckboxToolTipText = "Check to add shape to diagram"
					}

					noteNode.OnIsCheckedChanged = func(isChecked bool) {
						if isChecked {
							addAssociationShapeToDiagram(stager, note, concept, &diagram.NoteConceptShapes)
							stager.stage.Commit()
						} else {
							associationShape.UnstageVoid(stager.stage)
							stager.stage.Commit()
						}
					}

					noteNode.Buttons = []*tree.Button{
						{
							Name:            diagram.GetName(),
							Icon:            string(buttons.BUTTON_visibility_off),
							ToolTipText:     "Hide link from diagram",
							HasToolTip:      true,
							ToolTipPosition: tree.Right,
							OnClick: func() {
								associationShape.SetIsHidden(!associationShape.GetIsHidden())
								stager.stage.Commit()
							},
						},
					}
					if ok {
						if associationShape.GetIsHidden() {
							noteNode.Buttons[0].Icon = string(buttons.BUTTON_visibility)
							noteNode.Buttons[0].ToolTipText = "Show link on diagram"
						}
					} else {
						noteNode.Buttons[0].IsDisabled = true
					}
				}
			}
		}
	}
}

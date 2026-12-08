package models

import (
	"slices"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeAllocatedResourceWithinDiagramWithinParticipant(
	diagramProcess *DiagramProcess,
	resource *Resource,
	participant *Participant,
	parentNode *tree.Node,
) {
	stager.treeAllocatedResourceWithinDiagramForOwnerVisited(
		diagramProcess,
		resource,
		participant,
		nil,
		parentNode,
		make(map[*Resource]bool),
	)
}

func (stager *Stager) treeAllocatedResourceWithinDiagramWithinExternalParticipant(
	diagramProcess *DiagramProcess,
	resource *Resource,
	externalParticipant *ExternalParticipant,
	parentNode *tree.Node,
) {
	stager.treeAllocatedResourceWithinDiagramForOwnerVisited(
		diagramProcess,
		resource,
		nil,
		externalParticipant,
		parentNode,
		make(map[*Resource]bool),
	)
}

func (stager *Stager) treeAllocatedResourceWithinDiagramForOwnerVisited(
	diagramProcess *DiagramProcess,
	resource *Resource,
	participant *Participant,
	externalParticipant *ExternalParticipant,
	parentNode *tree.Node,
	visited map[*Resource]bool,
) {
	if resource == nil || visited[resource] {
		return
	}
	visited[resource] = true
	defer delete(visited, resource)

	stage := stager.stage
	key := allocatedResourceShapeKey{
		participant:         participant,
		externalParticipant: externalParticipant,
		resource:            resource,
	}
	allocatedResourceShape, ok := diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape[key]

	ownerName := ""
	if participant != nil {
		ownerName = participant.GetName()
	} else if externalParticipant != nil {
		ownerName = externalParticipant.GetName()
	}

	var allocHook string
	if diagramProcess.GetIsShowPivotCorrespondences() {
		allocHook = formatAllocationHooks(resource.IF_to_allocations)
	}

	node := &tree.Node{
		Name:                    withReverseIFTreeBadge(resource.GetName(), resource.GetIsInRenameMode(), allocHook),
		IsExpanded:              slices.Contains(diagramProcess.AllocatedResourcesWhoseNodeIsExpanded, resource),
		IsNodeClickable:         true,
		IsInEditMode:            resource.GetIsInRenameMode(),
		IsChecked:               ok,
		HasCheckboxButton:       true,
		CheckboxHasToolTip:      true,
		CheckboxToolTipPosition: tree.Left,
		CheckboxToolTipText: func() string {
			if ok {
				return "Click to remove the allocated resource shape"
			}
			return "Click to display this allocated resource on the diagram"
		}(),
	}
	setResourceNodeAcronymPrefix(resource, node, diagramProcess)
	parentNode.Children = append(parentNode.Children, node)
	addRenameButton(resource, node, stager)

	if len(resource.SubResources) > 0 {
		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		displayAllBtn := &tree.Button{
			Name:            "Display resource & sub-resources",
			Icon:            string(buttons.BUTTON_add_circle),
			ToolTipText:     "Display this resource and all its sub-resources on this participant",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				walkResourcesPreOrder([]*Resource{resource}, func(r *Resource) {
					k := allocatedResourceShapeKey{
						participant:         participant,
						externalParticipant: externalParticipant,
						resource:            r,
					}
					if _, exists := diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape[k]; !exists {
						ars := (&AllocatedResourceShape{
							Name:                diagramProcess.GetName() + "-" + ownerName + "-" + r.GetName(),
							Participant:         participant,
							ExternalParticipant: externalParticipant,
							Resource:            r,
						}).Stage(stage)
						diagramProcess.AllocatedResourceShapes = append(diagramProcess.AllocatedResourceShapes, ars)
						if diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape != nil {
							diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape[k] = ars
						}
					}
					if len(r.SubResources) > 0 && !slices.Contains(diagramProcess.AllocatedResourcesWhoseNodeIsExpanded, r) {
						diagramProcess.AllocatedResourcesWhoseNodeIsExpanded = append(diagramProcess.AllocatedResourcesWhoseNodeIsExpanded, r)
					}
				})
				stage.Commit()
			},
		}
		removeAllBtn := &tree.Button{
			Name:            "Remove resource & sub-resources",
			Icon:            string(buttons.BUTTON_remove_circle),
			ToolTipText:     "Remove this resource and all its sub-resources from this participant",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				walkResourcesPreOrder([]*Resource{resource}, func(r *Resource) {
					k := allocatedResourceShapeKey{
						participant:         participant,
						externalParticipant: externalParticipant,
						resource:            r,
					}
					if ars, exists := diagramProcess.map_AllocatedResourceShapeKey_AllocatedResourceShape[k]; exists && ars != nil {
						ars.UnstageVoid(stage)
					}
				})
				stage.Commit()
			},
		}
		node.Menu.Buttons = append(node.Menu.Buttons, displayAllBtn, removeAllBtn)
		EnsureRenameIsFirst(node)
	}

	node.OnNameChange = stager.onNameChange(resource)
	node.OnIsExpandedChange = onIsExpandedChangeSlice(stager, resource, &diagramProcess.AllocatedResourcesWhoseNodeIsExpanded)
	node.OnClick = onNodeClicked(stager, resource)

	node.OnIsCheckedChanged = func(isChecked bool) {
		if isChecked && !ok {
			allocatedResourceShape = (&AllocatedResourceShape{
				Name:                diagramProcess.GetName() + "-" + ownerName + "-" + resource.GetName(),
				Participant:         participant,
				ExternalParticipant: externalParticipant,
				Resource:            resource,
			}).Stage(stage)
			diagramProcess.AllocatedResourceShapes = append(diagramProcess.AllocatedResourceShapes, allocatedResourceShape)
			stage.Commit()
		} else if !isChecked && ok {
			allocatedResourceShape.Unstage(stage)
			stage.Commit()
		}
	}

	for _, subResource := range resource.SubResources {
		stager.treeAllocatedResourceWithinDiagramForOwnerVisited(
			diagramProcess,
			subResource,
			participant,
			externalParticipant,
			node,
			visited,
		)
	}
}

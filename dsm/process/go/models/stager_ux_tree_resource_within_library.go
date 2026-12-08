package models

import (
	"slices"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func setResourceNodeAcronymPrefix(resource *Resource, node *tree.Node, diagramProcess *DiagramProcess) {
	if resource == nil || node == nil {
		return
	}
	prefix := ""
	if diagramProcess != nil && diagramProcess.GetIsShowPrefix() && resource.GetComputedPrefix() != "" {
		prefix = resource.GetComputedPrefix()
	}
	if resource.Acronym != "" {
		if prefix != "" {
			prefix = prefix + " " + resource.Acronym + " /"
		} else {
			prefix = resource.Acronym + " /"
		}
	}
	if prefix != "" {
		node.IsWithPrefix = true
		node.Prefix = prefix
	}
}

func (stager *Stager) treeResourceWithinLibrary(
	library *Library,
	resource *Resource,
	parentNode *tree.Node,
) {
	stager.treeResourceWithinLibraryVisited(library, resource, parentNode, make(map[*Resource]bool))
}

func (stager *Stager) treeResourceWithinLibraryVisited(
	library *Library,
	resource *Resource,
	parentNode *tree.Node,
	visited map[*Resource]bool,
) {
	if resource == nil || visited[resource] {
		return
	}
	visited[resource] = true
	defer delete(visited, resource)

	resourceNode := &tree.Node{
		Name:            withReverseIFTreeBadge(resource.GetName(), resource.GetIsInRenameMode(), formatAllocationHooks(resource.IF_to_allocations)),
		IsExpanded:      slices.Contains(library.ResourcesWhoseNodeIsExpanded, resource),
		IsNodeClickable: true,
		IsInEditMode:    resource.GetIsInRenameMode(),
	}
	setResourceNodeAcronymPrefix(resource, resourceNode, nil)
	parentNode.Children = append(parentNode.Children, resourceNode)

	addRenameButton(resource, resourceNode, stager)

	resourceNode.OnNameChange = stager.onNameChange(resource)
	resourceNode.OnIsExpandedChange = onIsExpandedChangeSlice(stager, resource, &library.ResourcesWhoseNodeIsExpanded)
	resourceNode.OnClick = onNodeClicked(stager, resource)

	confSubResources := ItemButtonConfiguration[
		Resource, *Resource,
		Resource, *Resource,
	]{
		parentNode:                         resourceNode,
		sliceForNewAddedItem:               &resource.SubResources,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
		parentNodeExpansionSliceEncoding:   &library.ResourcesWhoseNodeIsExpanded,
		parentElement:                      resource,
		IsButtonInMenu:                     true,
	}
	callbacksSubResources := addCreateItemButton(stager, confSubResources)
	callbacksSubResources.button.Name = "Add SubResource"
	callbacksSubResources.button.ToolTipText = "Add a SubResource to \"" + resource.GetName() + "\""
	callbacksSubResources.OnBeforeCommit = func() {
		resource.IsSubResourcesNodeExpanded = true
		if callbacksSubResources.createdItem != nil {
			callbacksSubResources.createdItem.SetOwningLibrary(library)
		}
	}
	EnsureRenameIsFirst(resourceNode)

	// Sub Resources category node (only if items are present)
	if len(resource.SubResources) > 0 {
		subResourcesNode := &tree.Node{
			Name:            "Sub Resources",
			FontStyle:       tree.ITALIC,
			IsExpanded:      resource.IsSubResourcesNodeExpanded,
			IsNodeClickable: true,
		}
		resourceNode.Children = append(resourceNode.Children, subResourcesNode)
		subResourcesNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&resource.IsSubResourcesNodeExpanded)
		subResourcesNode.OnClick = onNodeClicked(stager, resource)

		confSubResourcesNode := ItemButtonConfiguration[
			Resource, *Resource,
			Resource, *Resource,
		]{
			parentNode:                         subResourcesNode,
			sliceForNewAddedItem:               &resource.SubResources,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &resource.IsSubResourcesNodeExpanded,
			parentElement:                      resource,
			IsButtonInMenu:                     true,
		}
		callbacksSubResourcesNode := addCreateItemButton(stager, confSubResourcesNode)
		callbacksSubResourcesNode.button.Name = "Add SubResource"
		callbacksSubResourcesNode.button.ToolTipText = "Add a SubResource to \"" + resource.GetName() + "\""
		callbacksSubResourcesNode.OnBeforeCommit = func() {
			resource.IsSubResourcesNodeExpanded = true
			if callbacksSubResourcesNode.createdItem != nil {
				callbacksSubResourcesNode.createdItem.SetOwningLibrary(library)
			}
		}

		for _, subResource := range resource.SubResources {
			stager.treeResourceWithinLibraryVisited(library, subResource, subResourcesNode, visited)
		}
	}

	for _, participant := range stager.rm_Resource_Participants[resource] {
		stager.treeParticipantWithinLibrary(library, participant, resourceNode)
	}
	for _, externalParticipant := range stager.rm_Resource_ExternalParticipants[resource] {
		stager.treeExternalParticipantWithinLibrary(library, externalParticipant, resourceNode)
	}
}

package models

import (
	"slices"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func setDataNodeAcronymPrefix(data *Data, dataNode *tree.Node, diagramProcess *DiagramProcess) {
	if data == nil || dataNode == nil {
		return
	}
	prefix := ""
	if diagramProcess != nil && diagramProcess.GetIsShowPrefix() && data.GetComputedPrefix() != "" {
		prefix = data.GetComputedPrefix()
	}
	if data.Acronym != "" {
		if prefix != "" {
			prefix = prefix + " " + data.Acronym + " /"
		} else {
			prefix = data.Acronym + " /"
		}
	}
	if prefix != "" {
		dataNode.IsWithPrefix = true
		dataNode.Prefix = prefix
	}
}

func (stager *Stager) treeDataWithinLibrary(
	library *Library,
	data *Data,
	parentNode *tree.Node,
) {
	stager.treeDataWithinLibraryVisited(library, data, parentNode, make(map[*Data]bool))
}

func (stager *Stager) treeDataWithinLibraryVisited(
	library *Library,
	data *Data,
	parentNode *tree.Node,
	visited map[*Data]bool,
) {
	if data == nil || visited[data] {
		return
	}
	visited[data] = true
	defer delete(visited, data)

	dataNode := &tree.Node{
		Name:            withReverseIFTreeBadge(data.GetName(), data.GetIsInRenameMode(), formatDataCorrespondenceHooks(data.IF_to_data_correspondences)),
		IsExpanded:      slices.Contains(library.DatasWhoseNodeIsExpanded, data),
		IsNodeClickable: true,
		IsInEditMode:    data.GetIsInRenameMode(),
	}
	setDataNodeAcronymPrefix(data, dataNode, nil)
	parentNode.Children = append(parentNode.Children, dataNode)

	addRenameButton(data, dataNode, stager)

	dataNode.OnNameChange = stager.onNameChange(data)
	dataNode.OnIsExpandedChange = onIsExpandedChangeSlice(stager, data, &library.DatasWhoseNodeIsExpanded)
	dataNode.OnClick = onNodeClicked(stager, data)

	confSubDatas := ItemButtonConfiguration[
		Data, *Data,
		Data, *Data,
	]{
		parentNode:                         dataNode,
		sliceForNewAddedItem:               &data.SubDatas,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
		parentNodeExpansionSliceEncoding:   &library.DatasWhoseNodeIsExpanded,
		parentElement:                      data,
		IsButtonInMenu:                     true,
	}
	callbacksSubDatas := addCreateItemButton(stager, confSubDatas)
	callbacksSubDatas.button.Name = "Add SubData"
	callbacksSubDatas.button.ToolTipText = "Add a SubData to \"" + data.GetName() + "\""
	callbacksSubDatas.OnBeforeCommit = func() {
		if callbacksSubDatas.createdItem != nil {
			callbacksSubDatas.createdItem.SetOwningLibrary(library)
		}
	}
	EnsureRenameIsFirst(dataNode)

	for _, subData := range data.SubDatas {
		stager.treeDataWithinLibraryVisited(library, subData, dataNode, visited)
	}
}

func (stager *Stager) treeData(
	library *Library,
	data *Data,
	parentNode *tree.Node,
) {
	stager.treeDataVisited(library, data, parentNode, make(map[*Data]bool))
}

func (stager *Stager) treeDataVisited(
	library *Library,
	data *Data,
	parentNode *tree.Node,
	visited map[*Data]bool,
) {
	if data == nil || visited[data] {
		return
	}
	visited[data] = true
	defer delete(visited, data)

	dataNode := &tree.Node{
		Name:            withReverseIFTreeBadge(data.GetName(), data.GetIsInRenameMode(), formatDataCorrespondenceHooks(data.IF_to_data_correspondences)),
		IsExpanded:      slices.Contains(library.DatasWhoseNodeIsExpanded, data),
		IsNodeClickable: true,
		IsInEditMode:    data.GetIsInRenameMode(),
	}
	setDataNodeAcronymPrefix(data, dataNode, nil)
	parentNode.Children = append(parentNode.Children, dataNode)

	addRenameButton(data, dataNode, stager)

	dataNode.OnNameChange = stager.onNameChange(data)
	dataNode.OnIsExpandedChange = onIsExpandedChangeSlice(stager, data, &library.DatasWhoseNodeIsExpanded)
	dataNode.OnClick = onNodeClicked(stager, data)

	for _, subData := range data.SubDatas {
		stager.treeDataVisited(library, subData, dataNode, visited)
	}
}

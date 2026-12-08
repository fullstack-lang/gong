package models

import (
	"slices"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func setDataStoreNodeAcronymPrefix(dataStore *DataStore, node *tree.Node, diagramProcess *DiagramProcess) {
	if dataStore == nil || node == nil {
		return
	}
	prefix := ""
	if diagramProcess != nil && diagramProcess.GetIsShowPrefix() && dataStore.GetComputedPrefix() != "" {
		prefix = dataStore.GetComputedPrefix()
	}
	if dataStore.Acronym != "" {
		if prefix != "" {
			prefix = prefix + " " + dataStore.Acronym + " /"
		} else {
			prefix = dataStore.Acronym + " /"
		}
	}
	if prefix != "" {
		node.IsWithPrefix = true
		node.Prefix = prefix
	}
}

func (stager *Stager) treeDataStoreWithinLibrary(
	library *Library,
	dataStore *DataStore,
	parentNode *tree.Node,
) {
	stager.treeDataStoreWithinLibraryVisited(library, dataStore, parentNode, make(map[*DataStore]bool))
}

func (stager *Stager) treeDataStoreWithinLibraryVisited(
	library *Library,
	dataStore *DataStore,
	parentNode *tree.Node,
	visited map[*DataStore]bool,
) {
	if dataStore == nil || visited[dataStore] {
		return
	}
	visited[dataStore] = true
	defer delete(visited, dataStore)

	dataStoreNode := &tree.Node{
		Name:            dataStore.GetName(),
		IsExpanded:      slices.Contains(library.DataStoresWhoseNodeIsExpanded, dataStore),
		IsNodeClickable: true,
		IsInEditMode:    dataStore.GetIsInRenameMode(),
	}
	setDataStoreNodeAcronymPrefix(dataStore, dataStoreNode, nil)
	parentNode.Children = append(parentNode.Children, dataStoreNode)

	addRenameButton(dataStore, dataStoreNode, stager)

	dataStoreNode.OnNameChange = stager.onNameChange(dataStore)
	dataStoreNode.OnIsExpandedChange = onIsExpandedChangeSlice(stager, dataStore, &library.DataStoresWhoseNodeIsExpanded)
	dataStoreNode.OnClick = onNodeClicked(stager, dataStore)

	confSubDataStores := ItemButtonConfiguration[
		DataStore, *DataStore,
		DataStore, *DataStore,
	]{
		parentNode:                         dataStoreNode,
		sliceForNewAddedItem:               &dataStore.SubDataStores,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
		parentNodeExpansionSliceEncoding:   &library.DataStoresWhoseNodeIsExpanded,
		parentElement:                      dataStore,
		IsButtonInMenu:                     true,
	}
	callbacksSubDataStores := addCreateItemButton(stager, confSubDataStores)
	callbacksSubDataStores.button.Name = "Add SubDataStore"
	callbacksSubDataStores.button.ToolTipText = "Add a SubDataStore to \"" + dataStore.GetName() + "\""
	callbacksSubDataStores.OnBeforeCommit = func() {
		dataStore.IsSubDataStoresNodeExpanded = true
		if callbacksSubDataStores.createdItem != nil {
			callbacksSubDataStores.createdItem.SetOwningLibrary(library)
		}
	}
	EnsureRenameIsFirst(dataStoreNode)

	// Sub Data Stores category node (only if items are present)
	if len(dataStore.SubDataStores) > 0 {
		subDataStoresNode := &tree.Node{
			Name:            "Sub Data Stores",
			FontStyle:       tree.ITALIC,
			IsExpanded:      dataStore.IsSubDataStoresNodeExpanded,
			IsNodeClickable: true,
		}
		dataStoreNode.Children = append(dataStoreNode.Children, subDataStoresNode)
		subDataStoresNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&dataStore.IsSubDataStoresNodeExpanded)
		subDataStoresNode.OnClick = onNodeClicked(stager, dataStore)

		confSubDataStoresNode := ItemButtonConfiguration[
			DataStore, *DataStore,
			DataStore, *DataStore,
		]{
			parentNode:                         subDataStoresNode,
			sliceForNewAddedItem:               &dataStore.SubDataStores,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &dataStore.IsSubDataStoresNodeExpanded,
			parentElement:                      dataStore,
			IsButtonInMenu:                     true,
		}
		callbacksSubDataStoresNode := addCreateItemButton(stager, confSubDataStoresNode)
		callbacksSubDataStoresNode.button.Name = "Add SubDataStore"
		callbacksSubDataStoresNode.button.ToolTipText = "Add a SubDataStore to \"" + dataStore.GetName() + "\""
		callbacksSubDataStoresNode.OnBeforeCommit = func() {
			dataStore.IsSubDataStoresNodeExpanded = true
			if callbacksSubDataStoresNode.createdItem != nil {
				callbacksSubDataStoresNode.createdItem.SetOwningLibrary(library)
			}
		}

		for _, subDataStore := range dataStore.SubDataStores {
			stager.treeDataStoreWithinLibraryVisited(library, subDataStore, subDataStoresNode, visited)
		}
	}

	// Data stored in the DataStore
	datasNode := &tree.Node{
		Name:            "Data",
		FontStyle:       tree.ITALIC,
		IsExpanded:      dataStore.IsDatasNodeExpanded,
		IsNodeClickable: true,
	}
	dataStoreNode.Children = append(dataStoreNode.Children, datasNode)
	datasNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&dataStore.IsDatasNodeExpanded)
	datasNode.OnClick = onNodeClicked(stager, dataStore)

	for _, data := range topLevelDatasInSlice(dataStore.Datas) {
		stager.treeData(library, data, datasNode)
	}
}

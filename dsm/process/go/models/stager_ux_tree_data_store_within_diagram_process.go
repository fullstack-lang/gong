package models

import (
	"math/rand/v2"
	"slices"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func newDataStoreShapeOnDiagram(
	stager *Stager,
	diagramProcess *DiagramProcess,
	dataStore *DataStore,
	clientOnY float64,
) *DataStoreShape {
	shape := (&DataStoreShape{
		Name:      dataStore.GetName() + "-" + diagramProcess.GetName(),
		DataStore: dataStore,
	}).Stage(stager.stage)
	shape.SetWidth(DataStoreDefaultWidth)
	shape.SetHeight(DataStoreDefaultHeight)

	zoom := 1.0
	panX := 0.0
	panY := 0.0
	if svgObj := stager.GetSvgObject(); svgObj != nil {
		if svgObj.Zoom != 0 {
			zoom = svgObj.Zoom
		}
		panX = svgObj.PanX
		panY = svgObj.PanY
	}

	shape.SetX((100+panX)/zoom + rand.Float64()*100.0)
	if clientOnY != 0 {
		shape.SetY((clientOnY + panY) / zoom)
	} else {
		shape.SetY((100+panY)/zoom + rand.Float64()*100.0)
	}

	diagramProcess.DataStore_Shapes = append(diagramProcess.DataStore_Shapes, shape)
	if diagramProcess.map_DataStore_DataStoreShape != nil {
		diagramProcess.map_DataStore_DataStoreShape[dataStore] = shape
	}
	return shape
}

func (stager *Stager) treeDataStoreWithinDiagramProcess(
	diagramProcess *DiagramProcess,
	dataStore *DataStore,
	parentNode *tree.Node,
) {
	stager.treeDataStoreWithinDiagramProcessVisited(diagramProcess, dataStore, parentNode, make(map[*DataStore]bool))
}

func (stager *Stager) treeDataStoreWithinDiagramProcessVisited(
	diagramProcess *DiagramProcess,
	dataStore *DataStore,
	parentNode *tree.Node,
	visited map[*DataStore]bool,
) {
	if dataStore == nil || visited[dataStore] {
		return
	}
	visited[dataStore] = true
	defer delete(visited, dataStore)

	stage := stager.stage
	shape, ok := diagramProcess.map_DataStore_DataStoreShape[dataStore]

	owningLib := dataStore.GetOwningLibrary()
	if owningLib == nil {
		owningLib = stager.GetRootLibrary()
	}

	node := &tree.Node{
		Name:                    dataStore.GetName(),
		IsExpanded:              slices.Contains(diagramProcess.DataStoresWhoseNodeIsExpanded, dataStore),
		IsNodeClickable:         true,
		IsInEditMode:            dataStore.GetIsInRenameMode(),
		HasCheckboxButton:       true,
		IsChecked:               ok,
		CheckboxHasToolTip:      true,
		CheckboxToolTipPosition: tree.Left,
		CheckboxToolTipText: func() string {
			if ok {
				return "Click to remove the data store shape"
			}
			return "Click to create a data store shape for this data store within this diagram"
		}(),
	}
	setDataStoreNodeAcronymPrefix(dataStore, node, diagramProcess)
	parentNode.Children = append(parentNode.Children, node)
	addRenameButton(dataStore, node, stager)

	confSubDataStoresDiagram := ItemAndShapeButtonConfiguration[
		DataStore, *DataStore,
		DataStore, *DataStore,
		DataStoreShape, *DataStoreShape,
	]{
		ItemButtonConfiguration: ItemButtonConfiguration[
			DataStore, *DataStore,
			DataStore, *DataStore,
		]{
			parentNode:                         node,
			sliceForNewAddedItem:               &dataStore.SubDataStores,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeBySlice,
			parentNodeExpansionSliceEncoding:   &diagramProcess.DataStoresWhoseNodeIsExpanded,
			parentElement:                      dataStore,
			IsButtonInMenu:                     true,
		},
		receivingDiagram:      diagramProcess,
		sliceForNewAddedShape: &diagramProcess.DataStore_Shapes,
	}
	callbacksSubDataStoresDiagram := addCreateItemAndShapeButton(stager, confSubDataStoresDiagram)
	callbacksSubDataStoresDiagram.OnBeforeCommit = func() {
		dataStore.IsSubDataStoresNodeExpanded = true
		if callbacksSubDataStoresDiagram.createdItem != nil {
			callbacksSubDataStoresDiagram.createdItem.SetOwningLibrary(owningLib)
		}
		if len(diagramProcess.DataStore_Shapes) > 0 {
			lastShape := diagramProcess.DataStore_Shapes[len(diagramProcess.DataStore_Shapes)-1]
			if lastShape.DataStore == callbacksSubDataStoresDiagram.createdItem {
				lastShape.SetWidth(DataStoreDefaultWidth)
				lastShape.SetHeight(DataStoreDefaultHeight)
			}
		}
	}
	if callbacksSubDataStoresDiagram.button != nil {
		callbacksSubDataStoresDiagram.button.Name = "Add SubDataStore"
		callbacksSubDataStoresDiagram.button.ToolTipText = "Add a SubDataStore to \"" + dataStore.GetName() + "\""
	}

	if len(dataStore.SubDataStores) > 0 {
		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		displayAllBtn := &tree.Button{
			Name:            "Display data store & sub-data stores",
			Icon:            string(buttons.BUTTON_add_circle),
			ToolTipText:     "Display this data store and all its sub-data stores on this diagram",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				walkDataStoresPreOrder([]*DataStore{dataStore}, func(ds *DataStore) {
					if _, exists := diagramProcess.map_DataStore_DataStoreShape[ds]; !exists {
						newDataStoreShapeOnDiagram(stager, diagramProcess, ds, node.ClientOnY)
					}
					if len(ds.SubDataStores) > 0 {
						ds.IsSubDataStoresNodeExpanded = true
						if !slices.Contains(diagramProcess.DataStoresWhoseNodeIsExpanded, ds) {
							diagramProcess.DataStoresWhoseNodeIsExpanded = append(diagramProcess.DataStoresWhoseNodeIsExpanded, ds)
						}
					}
				})
				stage.Commit()
			},
		}
		removeAllBtn := &tree.Button{
			Name:            "Remove data store & sub-data stores",
			Icon:            string(buttons.BUTTON_remove_circle),
			ToolTipText:     "Remove this data store and all its sub-data stores from this diagram",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				walkDataStoresPreOrder([]*DataStore{dataStore}, func(ds *DataStore) {
					if dsShape, exists := diagramProcess.map_DataStore_DataStoreShape[ds]; exists && dsShape != nil {
						if idx := slices.Index(diagramProcess.DataStore_Shapes, dsShape); idx != -1 {
							diagramProcess.DataStore_Shapes = slices.Delete(diagramProcess.DataStore_Shapes, idx, idx+1)
						}
						dsShape.UnstageVoid(stage)
					}
				})
				stage.Commit()
			},
		}
		node.Menu.Buttons = append(node.Menu.Buttons, displayAllBtn, removeAllBtn)
	}
	EnsureRenameIsFirst(node)

	if ok && shape != nil {
		visibilityButton := &tree.Button{
			Name:            diagramProcess.GetName(),
			Icon:            string(buttons.BUTTON_visibility_off),
			ToolTipText:     "Hide from diagram",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				shape.SetIsHidden(!shape.GetIsHidden())
				stage.Commit()
			},
		}
		if shape.GetIsHidden() {
			visibilityButton.Icon = string(buttons.BUTTON_visibility)
			visibilityButton.ToolTipText = "Show on diagram"
		}
		node.Buttons = append(node.Buttons, visibilityButton)
	}

	node.OnNameChange = stager.onNameChange(dataStore)
	node.OnIsExpandedChange = onIsExpandedChangeSlice(stager, dataStore, &diagramProcess.DataStoresWhoseNodeIsExpanded)
	node.OnClick = func(frontNode *tree.Node) {
		stager.probeForm.FillUpFormFromGongstruct(dataStore, "DataStore")
		if ok && shape != nil {
			fillUpShapeAppearanceForm(stager, shape)
		} else {
			clearShapeAppearanceForm(stager)
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}
	node.OnIsCheckedChanged = func(isChecked bool) {
		if isChecked && !ok {
			newDataStoreShapeOnDiagram(stager, diagramProcess, dataStore, node.ClientOnY)
			stage.Commit()
			return
		}
		if !isChecked && ok && shape != nil {
			idx := slices.Index(diagramProcess.DataStore_Shapes, shape)
			if idx != -1 {
				diagramProcess.DataStore_Shapes = slices.Delete(diagramProcess.DataStore_Shapes, idx, idx+1)
			}
			shape.UnstageVoid(stage)
			stage.Commit()
			return
		}
	}

	// Sub Data Stores category node (only if items are present)
	if len(dataStore.SubDataStores) > 0 {
		subDataStoresNode := &tree.Node{
			Name:            "Sub Data Stores",
			FontStyle:       tree.ITALIC,
			IsExpanded:      dataStore.IsSubDataStoresNodeExpanded,
			IsNodeClickable: true,
		}
		node.Children = append(node.Children, subDataStoresNode)
		subDataStoresNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&dataStore.IsSubDataStoresNodeExpanded)
		subDataStoresNode.OnClick = onNodeClicked(stager, dataStore)

		confSubDataStoresNode := ItemAndShapeButtonConfiguration[
			DataStore, *DataStore,
			DataStore, *DataStore,
			DataStoreShape, *DataStoreShape,
		]{
			ItemButtonConfiguration: ItemButtonConfiguration[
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
			},
			receivingDiagram:      diagramProcess,
			sliceForNewAddedShape: &diagramProcess.DataStore_Shapes,
		}
		callbacksSubDataStoresNode := addCreateItemAndShapeButton(stager, confSubDataStoresNode)
		callbacksSubDataStoresNode.OnBeforeCommit = func() {
			dataStore.IsSubDataStoresNodeExpanded = true
			if callbacksSubDataStoresNode.createdItem != nil {
				callbacksSubDataStoresNode.createdItem.SetOwningLibrary(owningLib)
			}
			if len(diagramProcess.DataStore_Shapes) > 0 {
				lastShape := diagramProcess.DataStore_Shapes[len(diagramProcess.DataStore_Shapes)-1]
				if lastShape.DataStore == callbacksSubDataStoresNode.createdItem {
					lastShape.SetWidth(DataStoreDefaultWidth)
					lastShape.SetHeight(DataStoreDefaultHeight)
				}
			}
		}
		if callbacksSubDataStoresNode.button != nil {
			callbacksSubDataStoresNode.button.Name = "Add SubDataStore"
			callbacksSubDataStoresNode.button.ToolTipText = "Add a SubDataStore to \"" + dataStore.GetName() + "\""
		}

		for _, subDataStore := range dataStore.SubDataStores {
			stager.treeDataStoreWithinDiagramProcessVisited(diagramProcess, subDataStore, subDataStoresNode, visited)
		}
	}

	// Data stored in the DataStore
	datasNode := &tree.Node{
		Name:            "Data",
		FontStyle:       tree.ITALIC,
		IsExpanded:      dataStore.IsDatasNodeExpanded,
		IsNodeClickable: true,
	}
	node.Children = append(node.Children, datasNode)
	datasNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&dataStore.IsDatasNodeExpanded)
	datasNode.OnClick = onNodeClicked(stager, dataStore)

	for _, data := range topLevelDatasInSlice(dataStore.Datas) {
		stager.treeData(owningLib, data, datasNode)
	}

	// out data flows and in data flows
	nodeOutDataFlows := &tree.Node{
		Name:            "out data flows",
		IsNodeClickable: true,
		IsExpanded:      slices.Contains(diagramProcess.DataStoresWhoseOutDataFlowsNodeIsExpanded, dataStore),
	}
	node.Children = append(node.Children, nodeOutDataFlows)
	nodeOutDataFlows.OnIsExpandedChange = onIsExpandedChangeSlice(stager, dataStore, &diagramProcess.DataStoresWhoseOutDataFlowsNodeIsExpanded)
	for _, dataFlow := range dataStore.outDataFlows {
		stager.treeDataFlowsWithinDiagramProcessWithinTask(diagramProcess, dataFlow, nodeOutDataFlows)
	}

	nodeInDataFlows := &tree.Node{
		Name:            "in data flows",
		IsNodeClickable: true,
		IsExpanded:      slices.Contains(diagramProcess.DataStoresWhoseInDataFlowsNodeIsExpanded, dataStore),
	}
	node.Children = append(node.Children, nodeInDataFlows)
	nodeInDataFlows.OnIsExpandedChange = onIsExpandedChangeSlice(stager, dataStore, &diagramProcess.DataStoresWhoseInDataFlowsNodeIsExpanded)
	for _, dataFlow := range dataStore.inDataFlows {
		stager.treeDataFlowsWithinDiagramProcessWithinTask(diagramProcess, dataFlow, nodeInDataFlows)
	}
}

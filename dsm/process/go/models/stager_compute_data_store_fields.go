package models

import "slices"

func (stager *Stager) computeDataStoreFields() {
	stage := stager.stage

	dataStores := stage.GetInstancesSorted[*DataStore]()
	for _, dataStore := range dataStores {
		if dataStore.parentDataStore != nil &&
			(dataStore.parentDataStore == dataStore ||
				!dataStore.parentDataStore.GongIsStaged(stage) ||
				!slices.Contains(dataStore.parentDataStore.SubDataStores, dataStore)) {
			dataStore.parentDataStore = nil
		}
		dataStore.inDataFlows = nil
		dataStore.outDataFlows = nil
	}

	for _, dataStore := range dataStores {
		for _, sub := range dataStore.SubDataStores {
			if sub != nil && sub != dataStore && sub.parentDataStore == nil {
				sub.parentDataStore = dataStore
			}
		}
	}

	for _, library := range stage.GetInstancesSorted[*Library]() {
		visited := make(map[*DataStore]bool)
		var setLib func(ds *DataStore)
		setLib = func(ds *DataStore) {
			if ds == nil || visited[ds] {
				return
			}
			visited[ds] = true
			ds.SetOwningLibrary(library)
			for _, sub := range ds.SubDataStores {
				setLib(sub)
			}
		}
		for _, dataStore := range library.RootDataStores {
			setLib(dataStore)
		}
	}

	for _, dataFlow := range stage.GetInstancesSorted[*DataFlow]() {
		if dataFlow.StartDataStore != nil {
			dataFlow.StartDataStore.outDataFlows = append(dataFlow.StartDataStore.outDataFlows, dataFlow)
		}
		if dataFlow.EndDataStore != nil {
			dataFlow.EndDataStore.inDataFlows = append(dataFlow.EndDataStore.inDataFlows, dataFlow)
		}
	}
}

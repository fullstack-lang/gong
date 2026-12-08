package models

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// collectReachableDataStores returns the set of all non-nil DataStore instances reachable
// from roots via SubDataStores (cycle-safe).
func collectReachableDataStores(roots []*DataStore) map[*DataStore]bool {
	reachable := make(map[*DataStore]bool)
	var visit func(ds *DataStore)
	visit = func(ds *DataStore) {
		if ds == nil || reachable[ds] {
			return
		}
		reachable[ds] = true
		for _, sub := range ds.SubDataStores {
			visit(sub)
		}
	}
	for _, root := range roots {
		visit(root)
	}
	return reachable
}

// topLevelDataStoresInSlice filters dataStores to preserve order while omitting elements
// whose ancestor (via parentDataStore) is already present in dataStores.
func topLevelDataStoresInSlice(dataStores []*DataStore) []*DataStore {
	present := make(map[*DataStore]bool, len(dataStores))
	for _, ds := range dataStores {
		if ds != nil {
			present[ds] = true
		}
	}
	seen := make(map[*DataStore]bool, len(dataStores))
	var res []*DataStore
	for _, ds := range dataStores {
		if ds == nil || seen[ds] {
			continue
		}
		hasAnc := false
		visited := make(map[*DataStore]bool)
		visited[ds] = true
		for anc := ds.parentDataStore; anc != nil && !visited[anc]; anc = anc.parentDataStore {
			visited[anc] = true
			if present[anc] {
				hasAnc = true
				break
			}
		}
		if !hasAnc {
			seen[ds] = true
			res = append(res, ds)
		}
	}
	return res
}

// walkDataStoresPreOrder traverses roots and their SubDataStores in pre-order DFS.
// Roots that are already descendants of another root in roots are visited under
// their ancestor so parents always precede descendants.
func walkDataStoresPreOrder(roots []*DataStore, fn func(ds *DataStore)) {
	rootSet := make(map[*DataStore]bool, len(roots))
	for _, r := range roots {
		if r != nil {
			rootSet[r] = true
		}
	}

	hasAncestorInRoots := func(ds *DataStore) bool {
		seen := make(map[*DataStore]bool)
		seen[ds] = true
		for anc := ds.parentDataStore; anc != nil && !seen[anc]; anc = anc.parentDataStore {
			seen[anc] = true
			if rootSet[anc] {
				return true
			}
		}
		return false
	}

	visited := make(map[*DataStore]bool)
	var visit func(ds *DataStore)
	visit = func(ds *DataStore) {
		if ds == nil || visited[ds] {
			return
		}
		visited[ds] = true
		fn(ds)
		for _, sub := range ds.SubDataStores {
			visit(sub)
		}
	}

	for _, root := range roots {
		if root == nil || hasAncestorInRoots(root) {
			continue
		}
		visit(root)
	}
	for _, root := range roots {
		visit(root)
	}
}

func (stager *Stager) enforceDataStoreSemanticRules() (needCommit bool) {
	stage := stager.stage
	dataStores := stage.GetInstancesSorted[*DataStore]()
	libraries := stage.GetInstancesSorted[*Library]()

	// 1. Clean nil, self-references, and duplicate children in SubDataStores
	for _, ds := range dataStores {
		seen := make(map[*DataStore]bool, len(ds.SubDataStores))
		var cleaned []*DataStore
		modified := false
		for _, sub := range ds.SubDataStores {
			if sub == nil {
				modified = true
				continue
			}
			if sub == ds {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("DataStore \"%s\" cannot be a sub-data store of itself, link broken", ds.GetName()))
				}
				continue
			}
			if seen[sub] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Removed duplicate sub-data store \"%s\" from DataStore \"%s\"", sub.GetName(), ds.GetName()))
				}
				continue
			}
			seen[sub] = true
			cleaned = append(cleaned, sub)
		}
		if modified {
			ds.SubDataStores = cleaned
			needCommit = true
		}
	}

	// 2. Ensure at most one parent per DataStore (preserving established parent if still valid)
	parentMap := make(map[*DataStore]*DataStore)
	for _, ds := range dataStores {
		if ds.parentDataStore != nil &&
			ds.parentDataStore != ds &&
			ds.parentDataStore.GongIsStaged(stage) &&
			slices.Contains(ds.parentDataStore.SubDataStores, ds) {
			parentMap[ds] = ds.parentDataStore
		}
	}
	for _, ds := range dataStores {
		childrenCopy := slices.Clone(ds.SubDataStores)
		for _, child := range childrenCopy {
			if existingParent, ok := parentMap[child]; ok && existingParent != ds {
				if idx := slices.Index(ds.SubDataStores, child); idx != -1 {
					ds.SubDataStores = slices.Delete(ds.SubDataStores, idx, idx+1)
				}
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("DataStore \"%s\" has 2 parents: \"%s\" and \"%s\". Link from the latter is deleted",
							child.GetName(), existingParent.GetName(), ds.GetName()))
				}
				needCommit = true
			} else {
				parentMap[child] = ds
			}
		}
	}

	// 3. Ensure no cycles in SubDataStores (3-color DFS)
	whiteSet := make(map[*DataStore]struct{}, len(dataStores))
	graySet := make(map[*DataStore]struct{})
	blackSet := make(map[*DataStore]struct{})
	for _, ds := range dataStores {
		whiteSet[ds] = struct{}{}
	}

	var dfs func(node *DataStore)
	dfs = func(node *DataStore) {
		delete(whiteSet, node)
		graySet[node] = struct{}{}

		childrenCopy := slices.Clone(node.SubDataStores)
		for _, child := range childrenCopy {
			if _, ok := graySet[child]; ok {
				if idx := slices.Index(node.SubDataStores, child); idx != -1 {
					node.SubDataStores = slices.Delete(node.SubDataStores, idx, idx+1)
				}
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Found loop involving DataStore \"%s\", breaking edge with \"%s\"",
							node.GetName(), child.GetName()))
				}
				needCommit = true
				continue
			}
			if _, ok := blackSet[child]; ok {
				continue
			}
			if _, ok := whiteSet[child]; ok {
				dfs(child)
			}
		}

		delete(graySet, node)
		blackSet[node] = struct{}{}
	}
	for _, lib := range libraries {
		for _, ds := range lib.RootDataStores {
			if _, ok := whiteSet[ds]; ok {
				dfs(ds)
			}
		}
	}
	for _, ds := range dataStores {
		if _, ok := whiteSet[ds]; ok {
			dfs(ds)
		}
	}

	// 4. Remove sub-datastores (and duplicates) from Library.RootDataStores
	isSubDataStore := make(map[*DataStore]bool)
	for _, ds := range dataStores {
		for _, sub := range ds.SubDataStores {
			if sub != nil {
				isSubDataStore[sub] = true
			}
		}
	}
	seenRootDataStores := make(map[*DataStore]bool)
	for _, lib := range libraries {
		var filtered []*DataStore
		modified := false
		for _, ds := range lib.RootDataStores {
			if ds == nil {
				modified = true
				continue
			}
			if isSubDataStore[ds] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("DataStore \"%s\" is a sub-data store, removing it from library \"%s\" RootDataStores", ds.GetName(), lib.GetName()))
				}
				continue
			}
			if seenRootDataStores[ds] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("DataStore \"%s\" is duplicated in RootDataStores, removing extra entry from library \"%s\"", ds.GetName(), lib.GetName()))
				}
				continue
			}
			seenRootDataStores[ds] = true
			filtered = append(filtered, ds)
		}
		if modified {
			lib.RootDataStores = filtered
			needCommit = true
		}
	}

	// 5. Clean nil and duplicate Data entries inside DataStore.Datas.
	for _, ds := range dataStores {
		seenData := make(map[*Data]bool, len(ds.Datas))
		var cleaned []*Data
		modified := false
		for _, d := range ds.Datas {
			if d == nil {
				modified = true
				continue
			}
			if seenData[d] {
				modified = true
				continue
			}
			seenData[d] = true
			cleaned = append(cleaned, d)
		}
		if modified {
			ds.Datas = cleaned
			needCommit = true
		}
	}

	stager.computeDataStoreFields()

	return
}

func (stager *Stager) enforceDataStoreShapesRules() (needCommit bool) {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramProcess]() {
		for _, shape := range diagram.DataStore_Shapes {
			if shape == nil || shape.DataStore == nil {
				continue
			}
			minWidth := DataStoreMinWidth
			minHeight := DataStoreMinHeight
			if strings.TrimSpace(shape.DataStore.SVG) != "" && shape.DataStore.IsSVG48x48 {
				minWidth = DataStoreSVG48MinWidth
				minHeight = DataStoreSVG48MinHeight
			}
			if shape.Width <= 0 {
				shape.Width = DataStoreDefaultWidth
				needCommit = true
			} else if shape.Width < minWidth {
				shape.Width = minWidth
				needCommit = true
			}
			if shape.Height <= 0 {
				defaultHeight := DataStoreDefaultHeight
				if defaultHeight < minHeight {
					defaultHeight = minHeight
				}
				shape.Height = defaultHeight
				needCommit = true
			} else if shape.Height < minHeight {
				shape.Height = minHeight
				needCommit = true
			}
			expectedName := shape.DataStore.GetName() + "-" + diagram.GetName()
			if shape.Name != expectedName {
				shape.Name = expectedName
				needCommit = true
			}
		}
	}
	return
}

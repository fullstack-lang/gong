package models

import (
	"fmt"
	"slices"
	"time"
)

// collectReachableResources returns the set of all non-nil Resource instances reachable
// from roots via SubResources (cycle-safe).
func collectReachableResources(roots []*Resource) map[*Resource]bool {
	reachable := make(map[*Resource]bool)
	var visit func(r *Resource)
	visit = func(r *Resource) {
		if r == nil || reachable[r] {
			return
		}
		reachable[r] = true
		for _, sub := range r.SubResources {
			visit(sub)
		}
	}
	for _, root := range roots {
		visit(root)
	}
	return reachable
}

// isResourceReachableFromResources returns true if target is in roots or is
// a descendant of any Resource in roots via SubResources.
func isResourceReachableFromResources(roots []*Resource, target *Resource) bool {
	if target == nil {
		return false
	}
	visited := make(map[*Resource]bool)
	var visit func(r *Resource) bool
	visit = func(r *Resource) bool {
		if r == nil || visited[r] {
			return false
		}
		if r == target {
			return true
		}
		visited[r] = true
		for _, sub := range r.SubResources {
			if visit(sub) {
				return true
			}
		}
		return false
	}
	for _, root := range roots {
		if visit(root) {
			return true
		}
	}
	return false
}

// topLevelResourcesInSlice filters resources to preserve order while omitting elements
// whose ancestor (via parentResource) is already present in resources.
func topLevelResourcesInSlice(resources []*Resource) []*Resource {
	present := make(map[*Resource]bool, len(resources))
	for _, r := range resources {
		if r != nil {
			present[r] = true
		}
	}
	seen := make(map[*Resource]bool, len(resources))
	var res []*Resource
	for _, r := range resources {
		if r == nil || seen[r] {
			continue
		}
		hasAnc := false
		visited := make(map[*Resource]bool)
		visited[r] = true
		for anc := r.parentResource; anc != nil && !visited[anc]; anc = anc.parentResource {
			visited[anc] = true
			if present[anc] {
				hasAnc = true
				break
			}
		}
		if !hasAnc {
			seen[r] = true
			res = append(res, r)
		}
	}
	return res
}

// walkResourcesPreOrder traverses roots and their SubResources in pre-order DFS.
// Roots that are already descendants of another root in roots are visited under
// their ancestor so parents always precede descendants.
func walkResourcesPreOrder(roots []*Resource, fn func(r *Resource)) {
	rootSet := make(map[*Resource]bool, len(roots))
	for _, r := range roots {
		if r != nil {
			rootSet[r] = true
		}
	}

	hasAncestorInRoots := func(r *Resource) bool {
		seen := make(map[*Resource]bool)
		seen[r] = true
		for anc := r.parentResource; anc != nil && !seen[anc]; anc = anc.parentResource {
			seen[anc] = true
			if rootSet[anc] {
				return true
			}
		}
		return false
	}

	visited := make(map[*Resource]bool)
	var visit func(r *Resource)
	visit = func(r *Resource) {
		if r == nil || visited[r] {
			return
		}
		visited[r] = true
		fn(r)
		for _, sub := range r.SubResources {
			visit(sub)
		}
	}

	for _, root := range roots {
		if root == nil || hasAncestorInRoots(root) {
			continue
		}
		visit(root)
	}
	// Fallback pass in case of a cycle or uncomputed parentResource
	for _, root := range roots {
		visit(root)
	}
}

// computeResourceFields computes non-persisted parentResource pointers and propagates
// owningLibrary from Library.RootResources down through SubResources.
func (stager *Stager) computeResourceFields() {
	stage := stager.stage

	resources := stage.GetInstancesSorted[*Resource]()
	for _, r := range resources {
		if r.parentResource != nil &&
			(r.parentResource == r ||
				!r.parentResource.GongIsStaged(stage) ||
				!slices.Contains(r.parentResource.SubResources, r)) {
			r.parentResource = nil
		}
	}
	for _, r := range resources {
		for _, sub := range r.SubResources {
			if sub != nil && sub != r && sub.parentResource == nil {
				sub.parentResource = r
			}
		}
	}

	for _, library := range stage.GetInstancesSorted[*Library]() {
		visited := make(map[*Resource]bool)
		var setLib func(r *Resource)
		setLib = func(r *Resource) {
			if r == nil || visited[r] {
				return
			}
			visited[r] = true
			r.SetOwningLibrary(library)
			for _, sub := range r.SubResources {
				setLib(sub)
			}
		}
		for _, rootRes := range library.RootResources {
			setLib(rootRes)
		}
	}
}

// enforceResourceSemanticRules enforces strict tree (forest) invariants on Resource.SubResources:
// 1. No nil entries, self-references, or duplicate children in SubResources.
// 2. Each Resource has at most one parent Resource.
// 3. No cycles in SubResources.
// 4. A Resource that is a sub-resource of another Resource is removed from Library.RootResources
//    (and duplicate entries across Library.RootResources are cleaned up).
// 5. Clean nil and duplicate Resource entries in Participant.Resources and ExternalParticipant.Resources.
func (stager *Stager) enforceResourceSemanticRules() (needCommit bool) {
	stage := stager.stage
	resources := stage.GetInstancesSorted[*Resource]()
	libraries := stage.GetInstancesSorted[*Library]()

	// 1. Clean nil, self-references, and duplicate children in SubResources
	for _, res := range resources {
		seen := make(map[*Resource]bool, len(res.SubResources))
		var cleaned []*Resource
		modified := false
		for _, sub := range res.SubResources {
			if sub == nil {
				modified = true
				continue
			}
			if sub == res {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Resource \"%s\" cannot be a sub-resource of itself, link broken", res.GetName()))
				}
				continue
			}
			if seen[sub] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Removed duplicate sub-resource \"%s\" from Resource \"%s\"", sub.GetName(), res.GetName()))
				}
				continue
			}
			seen[sub] = true
			cleaned = append(cleaned, sub)
		}
		if modified {
			res.SubResources = cleaned
			needCommit = true
		}
	}

	// 2. Ensure at most one parent per Resource (preserving established parent if still valid)
	parentMap := make(map[*Resource]*Resource)
	for _, res := range resources {
		if res.parentResource != nil &&
			res.parentResource != res &&
			res.parentResource.GongIsStaged(stage) &&
			slices.Contains(res.parentResource.SubResources, res) {
			parentMap[res] = res.parentResource
		}
	}
	for _, res := range resources {
		childrenCopy := slices.Clone(res.SubResources)
		for _, child := range childrenCopy {
			if existingParent, ok := parentMap[child]; ok && existingParent != res {
				if idx := slices.Index(res.SubResources, child); idx != -1 {
					res.SubResources = slices.Delete(res.SubResources, idx, idx+1)
				}
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Resource \"%s\" has 2 parents: \"%s\" and \"%s\". Link from the latter is deleted",
							child.GetName(), existingParent.GetName(), res.GetName()))
				}
				needCommit = true
			} else {
				parentMap[child] = res
			}
		}
	}

	// 3. Ensure no cycles in SubResources (3-color DFS)
	whiteSet := make(map[*Resource]struct{}, len(resources))
	graySet := make(map[*Resource]struct{})
	blackSet := make(map[*Resource]struct{})
	for _, r := range resources {
		whiteSet[r] = struct{}{}
	}

	var dfs func(node *Resource)
	dfs = func(node *Resource) {
		delete(whiteSet, node)
		graySet[node] = struct{}{}

		childrenCopy := slices.Clone(node.SubResources)
		for _, child := range childrenCopy {
			if _, ok := graySet[child]; ok {
				if idx := slices.Index(node.SubResources, child); idx != -1 {
					node.SubResources = slices.Delete(node.SubResources, idx, idx+1)
				}
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Found loop involving Resource \"%s\", breaking edge with \"%s\"",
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
		for _, r := range lib.RootResources {
			if _, ok := whiteSet[r]; ok {
				dfs(r)
			}
		}
	}
	for _, r := range resources {
		if _, ok := whiteSet[r]; ok {
			dfs(r)
		}
	}

	// 4. Remove sub-resources (and duplicates) from Library.RootResources
	isSubResource := make(map[*Resource]bool)
	for _, res := range resources {
		for _, sub := range res.SubResources {
			if sub != nil {
				isSubResource[sub] = true
			}
		}
	}
	seenRootResource := make(map[*Resource]bool)
	for _, lib := range libraries {
		var filtered []*Resource
		modified := false
		for _, r := range lib.RootResources {
			if r == nil {
				modified = true
				continue
			}
			if isSubResource[r] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Resource \"%s\" is a sub-resource, removing it from library \"%s\" RootResources", r.GetName(), lib.GetName()))
				}
				continue
			}
			if seenRootResource[r] {
				modified = true
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(),
						fmt.Sprintf("Resource \"%s\" is duplicated in RootResources, removing extra entry from library \"%s\"", r.GetName(), lib.GetName()))
				}
				continue
			}
			seenRootResource[r] = true
			filtered = append(filtered, r)
		}
		if modified {
			lib.RootResources = filtered
			needCommit = true
		}
	}

	// 5. Clean nil and duplicate entries in Participant.Resources and ExternalParticipant.Resources
	for _, p := range stage.GetInstancesSorted[*Participant]() {
		seenRes := make(map[*Resource]bool, len(p.Resources))
		var cleaned []*Resource
		modified := false
		for _, r := range p.Resources {
			if r == nil || seenRes[r] {
				modified = true
				continue
			}
			seenRes[r] = true
			cleaned = append(cleaned, r)
		}
		if modified {
			p.Resources = cleaned
			needCommit = true
		}
	}
	for _, ep := range stage.GetInstancesSorted[*ExternalParticipant]() {
		seenRes := make(map[*Resource]bool, len(ep.Resources))
		var cleaned []*Resource
		modified := false
		for _, r := range ep.Resources {
			if r == nil || seenRes[r] {
				modified = true
				continue
			}
			seenRes[r] = true
			cleaned = append(cleaned, r)
		}
		if modified {
			ep.Resources = cleaned
			needCommit = true
		}
	}

	stager.computeResourceFields()

	return
}

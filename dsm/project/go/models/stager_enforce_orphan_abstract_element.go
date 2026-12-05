package models

func (stager *Stager) enforceOrphansAbstractElement() (needCommit bool) {
	needCommit = reattachToLibraryRoots(
		stager,
		func() []*Product {
			roots := make([]*Product, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.RootProducts...)
			}
			return roots
		},
		func(product *Product) {
			product.GetOwningLibrary().RootProducts = append(product.GetOwningLibrary().RootProducts, product)
		},
		func(product *Product) []*Product {
			return product.SubProducts
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*Task {
			roots := make([]*Task, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.RootTasks...)
			}
			return roots
		},
		func(task *Task) {
			task.GetOwningLibrary().RootTasks = append(task.GetOwningLibrary().RootTasks, task)
		},
		func(task *Task) []*Task {
			return task.SubTasks
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*Note {
			roots := make([]*Note, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.Notes...)
			}
			return roots
		},
		func(note *Note) {
			note.GetOwningLibrary().Notes = append(note.GetOwningLibrary().Notes, note)
		},
		func(note *Note) []*Note {
			return []*Note{}
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*Resource {
			roots := make([]*Resource, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.RootResources...)
			}
			return roots
		},
		func(resource *Resource) {
			resource.GetOwningLibrary().RootResources = append(resource.GetOwningLibrary().RootResources, resource)
		},
		func(resource *Resource) []*Resource {
			return resource.SubResources
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*ResourceTask {
			roots := make([]*ResourceTask, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.ResourceTasks...)
			}
			return roots
		},
		func(rt *ResourceTask) {
			rt.GetOwningLibrary().ResourceTasks = append(rt.GetOwningLibrary().ResourceTasks, rt)
		},
		func(rt *ResourceTask) []*ResourceTask {
			return []*ResourceTask{}
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*Diagram {
			roots := make([]*Diagram, 0)
			for _, library := range stager.stage.GetInstancesSorted[*Library]() {
				roots = append(roots, library.Diagrams...)
			}
			return roots
		},
		func(diagram *Diagram) {
			diagram.GetOwningLibrary().Diagrams = append(diagram.GetOwningLibrary().Diagrams, diagram)
		},
		func(diagram *Diagram) []*Diagram {
			return []*Diagram{}
		},
	)

	needCommit = needCommit || reattachToLibraryRoots(
		stager,
		func() []*Library {
			return stager.getRootLibrary().SubLibraries
		},
		func(library *Library) {
			// attach to root, only if it is not the root library
			// (which is the only one without an owning library)
			if library != stager.getRootLibrary() {
				stager.getRootLibrary().SubLibraries = append(stager.getRootLibrary().SubLibraries, library)
				library.SetOwningLibrary(stager.getRootLibrary())
			}
		},
		func(library *Library) []*Library {
			return library.SubLibraries
		},
	)

	return
}

// enforceProjectLibraryOwnership propagates each Library as the owning library
// of all abstract elements reachable from that library's root collections
// (including sub-libraries), before enforceOwningLibraryAndObjects assigns
// any remaining orphans to the root library.
func (stager *Stager) enforceProjectLibraryOwnership() {
	var setProductLib func(p *Product, lib *Library, visited map[*Product]bool)
	setProductLib = func(p *Product, lib *Library, visited map[*Product]bool) {
		if p == nil || visited[p] {
			return
		}
		visited[p] = true
		p.SetOwningLibrary(lib)
		for _, sub := range p.SubProducts {
			setProductLib(sub, lib, visited)
		}
	}

	var setTaskLib func(t *Task, lib *Library, visited map[*Task]bool)
	setTaskLib = func(t *Task, lib *Library, visited map[*Task]bool) {
		if t == nil || visited[t] {
			return
		}
		visited[t] = true
		t.SetOwningLibrary(lib)
		for _, sub := range t.SubTasks {
			setTaskLib(sub, lib, visited)
		}
	}

	var setResourceLib func(r *Resource, lib *Library, visited map[*Resource]bool)
	setResourceLib = func(r *Resource, lib *Library, visited map[*Resource]bool) {
		if r == nil || visited[r] {
			return
		}
		visited[r] = true
		r.SetOwningLibrary(lib)
		for _, sub := range r.SubResources {
			setResourceLib(sub, lib, visited)
		}
	}

	visitedProducts := make(map[*Product]bool)
	visitedTasks := make(map[*Task]bool)
	visitedResources := make(map[*Resource]bool)

	for _, library := range stager.stage.GetInstancesSorted[*Library]() {
		for _, subLib := range library.SubLibraries {
			if subLib != nil && subLib != stager.getRootLibrary() {
				subLib.SetOwningLibrary(library)
			}
		}
		for _, p := range library.RootProducts {
			setProductLib(p, library, visitedProducts)
		}
		for _, t := range library.RootTasks {
			setTaskLib(t, library, visitedTasks)
		}
		for _, tg := range library.RootTaskGroups {
			if tg != nil {
				tg.SetOwningLibrary(library)
			}
		}
		for _, r := range library.RootResources {
			setResourceLib(r, library, visitedResources)
		}
		for _, rt := range library.ResourceTasks {
			if rt != nil {
				rt.SetOwningLibrary(library)
			}
		}
		for _, n := range library.Notes {
			if n != nil {
				n.SetOwningLibrary(library)
			}
		}
		for _, d := range library.Diagrams {
			if d != nil {
				d.SetOwningLibrary(library)
			}
		}
	}
}

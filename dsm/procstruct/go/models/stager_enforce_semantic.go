package models

import "slices"

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage

	for pass := 0; pass < 6; pass++ {
		changed := false

		if stager.enforceThereIsARootLibrary() {
			changed = true
		}

		stager.enforceOwningLibraryAndObjects()

		if stager.enforceDefaultMetadataAndCollections() {
			changed = true
		}

		if stager.enforceAtLeastOneDiagram() {
			changed = true
		}

		if stager.enforceDiagramSliceConsistency() {
			changed = true
		}

		if stager.enforceShapeOrphans() {
			changed = true
		}

		if stager.enforceShapeNames() {
			changed = true
		}

		stager.enforceStagerMaps()

		if changed {
			needCommit = true
		} else {
			break
		}
		stage.ComputeReverseMaps()
	}

	return needCommit
}

func (stager *Stager) enforceDefaultMetadataAndCollections() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	if root.Name == "" || root.Name == "Root Library" {
		root.Name = "Process-Structure Correspondence Library"
		changed = true
	}
	if root.NbPixPerCharacter <= 0 {
		root.NbPixPerCharacter = 8.0
		changed = true
	}

	// Collect all Library-owned ResourceAllocations across all libraries
	ownedAllocs := make(map[*ResourceAllocation]bool)
	ownedCorrs := make(map[*DataCorrespondence]bool)
	for _, lib := range stage.GetInstancesSorted[*Library]() {
		validAllocs := lib.ResourceAllocations[:0]
		for _, a := range lib.ResourceAllocations {
			if a != nil && stage.IsStaged(a) {
				validAllocs = append(validAllocs, a)
				ownedAllocs[a] = true
			} else {
				changed = true
			}
		}
		lib.ResourceAllocations = validAllocs

		validCorrs := lib.DataCorrespondences[:0]
		for _, c := range lib.DataCorrespondences {
			if c != nil && stage.IsStaged(c) {
				validCorrs = append(validCorrs, c)
				ownedCorrs[c] = true
			} else {
				changed = true
			}
		}
		lib.DataCorrespondences = validCorrs
	}

	for _, alloc := range stage.GetInstancesByOrder[*ResourceAllocation]() {
		if alloc.Role == "" {
			alloc.Role = ALLOC_REALIZES
			changed = true
		}
		if !ownedAllocs[alloc] {
			root.ResourceAllocations = append(root.ResourceAllocations, alloc)
			ownedAllocs[alloc] = true
			changed = true
		}
	}

	for _, corr := range stage.GetInstancesByOrder[*DataCorrespondence]() {
		if corr.MappingKind == "" {
			corr.MappingKind = DATA_EQUIVALENT
			changed = true
		}
		if !ownedCorrs[corr] {
			root.DataCorrespondences = append(root.DataCorrespondences, corr)
			ownedCorrs[corr] = true
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceAtLeastOneDiagram() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	diagrams := stage.GetInstancesByOrder[*DiagramProcstruct]()
	if len(diagrams) == 0 {
		diag := (&DiagramProcstruct{
			Name:                              "Process-Structure Correspondence View",
			IsChecked:                         true,
			IsEditable_:                       true,
			Width:                             1320,
			Height:                            880,
			DefaultBoxWidth:                   310,
			DefaultBoxHeigth:                  96,
			IsResourceAllocationsNodeExpanded: true,
			IsDataCorrespondencesNodeExpanded: true,
		}).Stage(stage)
		root.Diagrams = append(root.Diagrams, diag)
		return true
	}

	validRootDiags := root.Diagrams[:0]
	inLib := make(map[*DiagramProcstruct]bool)
	for _, d := range root.Diagrams {
		if d != nil && stage.IsStaged(d) {
			validRootDiags = append(validRootDiags, d)
			inLib[d] = true
		} else {
			changed = true
		}
	}
	root.Diagrams = validRootDiags

	anyChecked := false
	for _, d := range diagrams {
		if d.Width <= 0 {
			d.Width = 1320
			changed = true
		}
		if d.Height <= 0 {
			d.Height = 880
			changed = true
		}
		if d.DefaultBoxWidth <= 0 {
			d.DefaultBoxWidth = 310
			changed = true
		}
		if d.DefaultBoxHeigth <= 0 {
			d.DefaultBoxHeigth = 96
			changed = true
		}
		if !inLib[d] {
			root.Diagrams = append(root.Diagrams, d)
			changed = true
		}
		if d.IsChecked {
			anyChecked = true
		}
	}
	if !anyChecked && len(diagrams) > 0 {
		diagrams[0].IsChecked = true
		changed = true
	}

	return changed
}

func (stager *Stager) enforceDiagramSliceConsistency() (changed bool) {
	stage := stager.stage
	stagedAllocShapes := *stage.GetInstancesSet[*ResourceAllocationShape]()
	stagedAllocs := *stage.GetInstancesSet[*ResourceAllocation]()
	stagedCorrShapes := *stage.GetInstancesSet[*DataCorrespondenceShape]()
	stagedCorrs := *stage.GetInstancesSet[*DataCorrespondence]()

	for _, diag := range stage.GetInstancesSorted[*DiagramProcstruct]() {
		validAllocShapes := diag.ResourceAllocation_Shapes[:0]
		for _, sh := range diag.ResourceAllocation_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedAllocShapes[sh]
			_, allocStaged := stagedAllocs[sh.ResourceAllocation]
			if !shStaged || sh.ResourceAllocation == nil || !allocStaged {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validAllocShapes = append(validAllocShapes, sh)
		}
		diag.ResourceAllocation_Shapes = validAllocShapes

		newAllocs := make([]*ResourceAllocation, 0, len(validAllocShapes))
		for _, sh := range validAllocShapes {
			if !slices.Contains(newAllocs, sh.ResourceAllocation) {
				newAllocs = append(newAllocs, sh.ResourceAllocation)
			}
		}
		if !slices.Equal(diag.ResourceAllocations, newAllocs) {
			diag.ResourceAllocations = newAllocs
			changed = true
		}

		validCorrShapes := diag.DataCorrespondence_Shapes[:0]
		for _, sh := range diag.DataCorrespondence_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedCorrShapes[sh]
			_, corrStaged := stagedCorrs[sh.DataCorrespondence]
			if !shStaged || sh.DataCorrespondence == nil || !corrStaged {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validCorrShapes = append(validCorrShapes, sh)
		}
		diag.DataCorrespondence_Shapes = validCorrShapes

		newCorrs := make([]*DataCorrespondence, 0, len(validCorrShapes))
		for _, sh := range validCorrShapes {
			if !slices.Contains(newCorrs, sh.DataCorrespondence) {
				newCorrs = append(newCorrs, sh.DataCorrespondence)
			}
		}
		if !slices.Equal(diag.DataCorrespondences, newCorrs) {
			diag.DataCorrespondences = newCorrs
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramProcstruct]() {
		for _, sh := range diag.ResourceAllocation_Shapes {
			if sh == nil || sh.ResourceAllocation == nil {
				continue
			}
			expected := sh.ResourceAllocation.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.DataCorrespondence_Shapes {
			if sh == nil || sh.DataCorrespondence == nil {
				continue
			}
			expected := sh.DataCorrespondence.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
	}
	return changed
}

func (stager *Stager) enforceStagerMaps() {
	stager.map_Element_Diagrams = make(map[AbstractType][]DiagramIF)
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramProcstruct]() {
		for _, a := range diag.ResourceAllocations {
			stager.map_Element_Diagrams[a] = append(stager.map_Element_Diagrams[a], diag)
		}
		for _, c := range diag.DataCorrespondences {
			stager.map_Element_Diagrams[c] = append(stager.map_Element_Diagrams[c], diag)
		}
	}
}

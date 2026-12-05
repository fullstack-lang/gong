package models

import (
	"slices"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

const (
	defaultEndpointWidth  = 285.0
	defaultEndpointHeight = 66.0
	defaultEndpointGap    = 18.0
	defaultLeftEndpointX  = 48.0
)

func defaultRightEndpointX(canvasW float64) float64 {
	if canvasW <= 0 {
		canvasW = 1320
	}
	rightX := canvasW - defaultEndpointWidth - 48.0
	if rightX < 900 {
		rightX = 900
	}
	return rightX
}

func nextLeftSlotY(diag *DiagramArchi) float64 {
	count := len(diag.ProcessParticipant_Shapes) + len(diag.ProcessResource_Shapes) + len(diag.ProcessData_Shapes)
	return 92.0 + float64(count)*(defaultEndpointHeight+defaultEndpointGap)
}

func nextRightSlotY(diag *DiagramArchi) float64 {
	count := len(diag.StructureSystem_Shapes) + len(diag.StructurePart_Shapes) + len(diag.StructureData_Shapes)
	return 92.0 + float64(count)*(defaultEndpointHeight+defaultEndpointGap)
}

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

	diagrams := stage.GetInstancesByOrder[*DiagramArchi]()
	if len(diagrams) == 0 {
		diagramName := root.Name
		if diagramName == "" {
			diagramName = "Process-Structure Correspondence View"
		}
		diag := (&DiagramArchi{
			Name:                              diagramName,
			IsChecked:                         true,
			IsEditable_:                       true,
			Width:                             1320,
			Height:                            880,
			DefaultBoxWidth:                   310,
			DefaultBoxHeigth:                  96,
			IsProcessElementsNodeExpanded:     true,
			IsResourceAllocationsNodeExpanded: true,
			IsDataCorrespondencesNodeExpanded: true,
			IsStructureElementsNodeExpanded:   true,
		}).Stage(stage)
		root.Diagrams = append(root.Diagrams, diag)
		root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)
		return true
	}

	validRootDiags := root.Diagrams[:0]
	inLib := make(map[*DiagramArchi]bool)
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

	stagedProcPartShapes := *stage.GetInstancesSet[*ProcessParticipantShape]()
	stagedProcResShapes := *stage.GetInstancesSet[*ProcessResourceShape]()
	stagedProcDataShapes := *stage.GetInstancesSet[*ProcessDataShape]()
	stagedStructSysShapes := *stage.GetInstancesSet[*StructureSystemShape]()
	stagedStructPartShapes := *stage.GetInstancesSet[*StructurePartShape]()
	stagedStructDataShapes := *stage.GetInstancesSet[*StructureDataShape]()

	isProcPartValid := func(p *process.Participant) bool {
		return p != nil && (stage.ProcessStage == nil || stage.ProcessStage.IsStaged(p))
	}
	isProcResValid := func(r *process.Resource) bool {
		return r != nil && (stage.ProcessStage == nil || stage.ProcessStage.IsStaged(r))
	}
	isProcDataValid := func(d *process.Data) bool {
		return d != nil && (stage.ProcessStage == nil || stage.ProcessStage.IsStaged(d))
	}
	isStructSysValid := func(s *structure.System) bool {
		return s != nil && (stage.StructureStage == nil || stage.StructureStage.IsStaged(s))
	}
	isStructPartValid := func(p *structure.Part) bool {
		return p != nil && (stage.StructureStage == nil || stage.StructureStage.IsStaged(p))
	}
	isStructDataValid := func(d *structure.Data) bool {
		return d != nil && (stage.StructureStage == nil || stage.StructureStage.IsStaged(d))
	}

	for _, diag := range stage.GetInstancesSorted[*DiagramArchi]() {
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

		// Validate & deduplicate concrete Process & Structure endpoint shapes
		seenProcPart := make(map[*process.Participant]bool)
		validProcPartShapes := diag.ProcessParticipant_Shapes[:0]
		for _, sh := range diag.ProcessParticipant_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedProcPartShapes[sh]
			if !shStaged || !isProcPartValid(sh.Participant) || seenProcPart[sh.Participant] {
				changed = true
				continue
			}
			seenProcPart[sh.Participant] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validProcPartShapes = append(validProcPartShapes, sh)
		}
		diag.ProcessParticipant_Shapes = validProcPartShapes

		seenProcRes := make(map[*process.Resource]bool)
		validProcResShapes := diag.ProcessResource_Shapes[:0]
		for _, sh := range diag.ProcessResource_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedProcResShapes[sh]
			if !shStaged || !isProcResValid(sh.Resource) || seenProcRes[sh.Resource] {
				changed = true
				continue
			}
			seenProcRes[sh.Resource] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validProcResShapes = append(validProcResShapes, sh)
		}
		diag.ProcessResource_Shapes = validProcResShapes

		seenProcData := make(map[*process.Data]bool)
		validProcDataShapes := diag.ProcessData_Shapes[:0]
		for _, sh := range diag.ProcessData_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedProcDataShapes[sh]
			if !shStaged || !isProcDataValid(sh.Data) || seenProcData[sh.Data] {
				changed = true
				continue
			}
			seenProcData[sh.Data] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validProcDataShapes = append(validProcDataShapes, sh)
		}
		diag.ProcessData_Shapes = validProcDataShapes

		seenStructSys := make(map[*structure.System]bool)
		validStructSysShapes := diag.StructureSystem_Shapes[:0]
		for _, sh := range diag.StructureSystem_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedStructSysShapes[sh]
			if !shStaged || !isStructSysValid(sh.System) || seenStructSys[sh.System] {
				changed = true
				continue
			}
			seenStructSys[sh.System] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validStructSysShapes = append(validStructSysShapes, sh)
		}
		diag.StructureSystem_Shapes = validStructSysShapes

		seenStructPart := make(map[*structure.Part]bool)
		validStructPartShapes := diag.StructurePart_Shapes[:0]
		for _, sh := range diag.StructurePart_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedStructPartShapes[sh]
			if !shStaged || !isStructPartValid(sh.Part) || seenStructPart[sh.Part] {
				changed = true
				continue
			}
			seenStructPart[sh.Part] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validStructPartShapes = append(validStructPartShapes, sh)
		}
		diag.StructurePart_Shapes = validStructPartShapes

		seenStructData := make(map[*structure.Data]bool)
		validStructDataShapes := diag.StructureData_Shapes[:0]
		for _, sh := range diag.StructureData_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedStructDataShapes[sh]
			if !shStaged || !isStructDataValid(sh.Data) || seenStructData[sh.Data] {
				changed = true
				continue
			}
			seenStructData[sh.Data] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = defaultEndpointWidth
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = defaultEndpointHeight
				changed = true
			}
			validStructDataShapes = append(validStructDataShapes, sh)
		}
		diag.StructureData_Shapes = validStructDataShapes

		// Auto-materialize concrete endpoint shapes for endpoints referenced by visible correspondences on diag
		rightX := defaultRightEndpointX(diag.Width)
		for _, sh := range diag.ResourceAllocation_Shapes {
			if sh == nil || sh.ResourceAllocation == nil || sh.GetIsHidden() {
				continue
			}
			a := sh.ResourceAllocation
			for _, p := range a.ProcessParticipants {
				if isProcPartValid(p) && !seenProcPart[p] {
					ep := (&ProcessParticipantShape{
						Name:        p.Name + "-" + diag.Name,
						Participant: p,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(defaultLeftEndpointX)
					ep.SetY(nextLeftSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.ProcessParticipant_Shapes = append(diag.ProcessParticipant_Shapes, ep)
					seenProcPart[p] = true
					changed = true
				}
			}
			for _, r := range a.ProcessResources {
				if isProcResValid(r) && !seenProcRes[r] {
					ep := (&ProcessResourceShape{
						Name:     r.Name + "-" + diag.Name,
						Resource: r,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(defaultLeftEndpointX)
					ep.SetY(nextLeftSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.ProcessResource_Shapes = append(diag.ProcessResource_Shapes, ep)
					seenProcRes[r] = true
					changed = true
				}
			}
			for _, s := range a.StructureSystems {
				if isStructSysValid(s) && !seenStructSys[s] {
					ep := (&StructureSystemShape{
						Name:   s.Name + "-" + diag.Name,
						System: s,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(rightX)
					ep.SetY(nextRightSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.StructureSystem_Shapes = append(diag.StructureSystem_Shapes, ep)
					seenStructSys[s] = true
					changed = true
				}
			}
			for _, pt := range a.StructureParts {
				if isStructPartValid(pt) && !seenStructPart[pt] {
					ep := (&StructurePartShape{
						Name: pt.Name + "-" + diag.Name,
						Part: pt,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(rightX)
					ep.SetY(nextRightSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.StructurePart_Shapes = append(diag.StructurePart_Shapes, ep)
					seenStructPart[pt] = true
					changed = true
				}
			}
		}

		for _, sh := range diag.DataCorrespondence_Shapes {
			if sh == nil || sh.DataCorrespondence == nil || sh.GetIsHidden() {
				continue
			}
			c := sh.DataCorrespondence
			for _, pd := range c.ProcessDatas {
				if isProcDataValid(pd) && !seenProcData[pd] {
					ep := (&ProcessDataShape{
						Name: pd.Name + "-" + diag.Name,
						Data: pd,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(defaultLeftEndpointX)
					ep.SetY(nextLeftSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.ProcessData_Shapes = append(diag.ProcessData_Shapes, ep)
					seenProcData[pd] = true
					changed = true
				}
			}
			for _, sd := range c.StructureDatas {
				if isStructDataValid(sd) && !seenStructData[sd] {
					ep := (&StructureDataShape{
						Name: sd.Name + "-" + diag.Name,
						Data: sd,
					}).Stage(stage)
					ep.SetReceiver(ep)
					ep.SetX(rightX)
					ep.SetY(nextRightSlotY(diag))
					ep.SetWidth(defaultEndpointWidth)
					ep.SetHeight(defaultEndpointHeight)
					diag.StructureData_Shapes = append(diag.StructureData_Shapes, ep)
					seenStructData[sd] = true
					changed = true
				}
			}
		}

		// Auto-expand canvas height if endpoint or correspondence shapes extend beyond current height
		maxBottom := 880.0
		for _, sh := range diag.ResourceAllocation_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.DataCorrespondence_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.ProcessParticipant_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.ProcessResource_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.ProcessData_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.StructureSystem_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.StructurePart_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		for _, sh := range diag.StructureData_Shapes {
			if !sh.GetIsHidden() && sh.GetY()+sh.GetHeight()+48 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 48
			}
		}
		if diag.Height < maxBottom {
			diag.Height = maxBottom
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramArchi]() {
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
		for _, sh := range diag.ProcessParticipant_Shapes {
			if sh == nil || sh.Participant == nil {
				continue
			}
			expected := sh.Participant.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.ProcessResource_Shapes {
			if sh == nil || sh.Resource == nil {
				continue
			}
			expected := sh.Resource.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.ProcessData_Shapes {
			if sh == nil || sh.Data == nil {
				continue
			}
			expected := sh.Data.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.StructureSystem_Shapes {
			if sh == nil || sh.System == nil {
				continue
			}
			expected := sh.System.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.StructurePart_Shapes {
			if sh == nil || sh.Part == nil {
				continue
			}
			expected := sh.Part.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, sh := range diag.StructureData_Shapes {
			if sh == nil || sh.Data == nil {
				continue
			}
			expected := sh.Data.Name + "-" + diag.Name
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
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramArchi]() {
		for _, a := range diag.ResourceAllocations {
			stager.map_Element_Diagrams[a] = append(stager.map_Element_Diagrams[a], diag)
		}
		for _, c := range diag.DataCorrespondences {
			stager.map_Element_Diagrams[c] = append(stager.map_Element_Diagrams[c], diag)
		}
	}
}

package models

import (
	"slices"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func isProcessAllocEndpoint(v any) bool {
	switch v.(type) {
	case *process.Participant, *process.Resource:
		return true
	default:
		return false
	}
}

func isStructureAllocEndpoint(v any) bool {
	switch v.(type) {
	case *structure.System, *structure.Part:
		return true
	default:
		return false
	}
}

func endpointDisplayName(v any) string {
	switch x := v.(type) {
	case *process.Participant:
		return x.Name
	case *process.Resource:
		return x.Name
	case *process.Data:
		return x.Name
	case *structure.System:
		return x.Name
	case *structure.Part:
		return x.Name
	case *structure.Data:
		return x.Name
	default:
		return ""
	}
}

func allocContainsEndpoint(a *ResourceAllocation, ep any) bool {
	if a == nil || ep == nil {
		return false
	}
	switch x := ep.(type) {
	case *process.Participant:
		return slices.Contains(a.ProcessParticipants, x)
	case *process.Resource:
		return slices.Contains(a.ProcessResources, x)
	case *structure.System:
		return slices.Contains(a.StructureSystems, x)
	case *structure.Part:
		return slices.Contains(a.StructureParts, x)
	default:
		return false
	}
}

func addEndpointToAllocation(a *ResourceAllocation, ep any) bool {
	if a == nil || ep == nil || allocContainsEndpoint(a, ep) {
		return false
	}
	switch x := ep.(type) {
	case *process.Participant:
		a.ProcessParticipants = append(a.ProcessParticipants, x)
		return true
	case *process.Resource:
		a.ProcessResources = append(a.ProcessResources, x)
		return true
	case *structure.System:
		a.StructureSystems = append(a.StructureSystems, x)
		return true
	case *structure.Part:
		a.StructureParts = append(a.StructureParts, x)
		return true
	default:
		return false
	}
}

func removeEndpointFromAllocation(a *ResourceAllocation, ep any) bool {
	if a == nil || ep == nil || !allocContainsEndpoint(a, ep) {
		return false
	}
	switch x := ep.(type) {
	case *process.Participant:
		a.ProcessParticipants = slices.DeleteFunc(a.ProcessParticipants, func(cand *process.Participant) bool { return cand == x })
		return true
	case *process.Resource:
		a.ProcessResources = slices.DeleteFunc(a.ProcessResources, func(cand *process.Resource) bool { return cand == x })
		return true
	case *structure.System:
		a.StructureSystems = slices.DeleteFunc(a.StructureSystems, func(cand *structure.System) bool { return cand == x })
		return true
	case *structure.Part:
		a.StructureParts = slices.DeleteFunc(a.StructureParts, func(cand *structure.Part) bool { return cand == x })
		return true
	default:
		return false
	}
}

func unhideEndpointShapeOnDiagram(diag *DiagramArchi, ep any) {
	if diag == nil || ep == nil {
		return
	}
	switch x := ep.(type) {
	case *process.Participant:
		for _, sh := range diag.ProcessParticipant_Shapes {
			if sh != nil && sh.Participant == x {
				sh.SetIsHidden(false)
			}
		}
	case *process.Resource:
		for _, sh := range diag.ProcessResource_Shapes {
			if sh != nil && sh.Resource == x {
				sh.SetIsHidden(false)
			}
		}
	case *process.Data:
		for _, sh := range diag.ProcessData_Shapes {
			if sh != nil && sh.Data == x {
				sh.SetIsHidden(false)
			}
		}
	case *structure.System:
		for _, sh := range diag.StructureSystem_Shapes {
			if sh != nil && sh.System == x {
				sh.SetIsHidden(false)
			}
		}
	case *structure.Part:
		for _, sh := range diag.StructurePart_Shapes {
			if sh != nil && sh.Part == x {
				sh.SetIsHidden(false)
			}
		}
	case *structure.Data:
		for _, sh := range diag.StructureData_Shapes {
			if sh != nil && sh.Data == x {
				sh.SetIsHidden(false)
			}
		}
	}
}

func (stager *Stager) ensureAllocationShapeOnActiveDiagram(a *ResourceAllocation, preferredY float64) {
	diag := stager.getCurrentDiagram()
	if diag == nil || a == nil {
		return
	}
	for _, sh := range diag.ResourceAllocation_Shapes {
		if sh != nil && sh.ResourceAllocation == a {
			sh.SetIsHidden(false)
			return
		}
	}
	y := preferredY
	if y <= 0 {
		y = 92.0 + float64(len(diag.ResourceAllocation_Shapes)+len(diag.DataCorrespondence_Shapes))*116.0
	}
	sh := (&ResourceAllocationShape{
		Name:               a.Name + "-" + diag.Name,
		ResourceAllocation: a,
	}).Stage(stager.stage)
	sh.SetReceiver(sh)
	sh.SetX(485)
	sh.SetY(y)
	sh.SetWidth(diag.GetDefaultBoxWidth())
	sh.SetHeight(diag.GetDefaultBoxHeigth())
	diag.ResourceAllocation_Shapes = append(diag.ResourceAllocation_Shapes, sh)
}

func (stager *Stager) ensureDataCorrespondenceShapeOnActiveDiagram(c *DataCorrespondence, preferredY float64) {
	diag := stager.getCurrentDiagram()
	if diag == nil || c == nil {
		return
	}
	for _, sh := range diag.DataCorrespondence_Shapes {
		if sh != nil && sh.DataCorrespondence == c {
			sh.SetIsHidden(false)
			return
		}
	}
	y := preferredY
	if y <= 0 {
		y = 92.0 + float64(len(diag.ResourceAllocation_Shapes)+len(diag.DataCorrespondence_Shapes))*116.0
	}
	sh := (&DataCorrespondenceShape{
		Name:               c.Name + "-" + diag.Name,
		DataCorrespondence: c,
	}).Stage(stager.stage)
	sh.SetReceiver(sh)
	sh.SetX(485)
	sh.SetY(y)
	sh.SetWidth(diag.GetDefaultBoxWidth())
	sh.SetHeight(diag.GetDefaultBoxHeigth())
	diag.DataCorrespondence_Shapes = append(diag.DataCorrespondence_Shapes, sh)
}

func (stager *Stager) mapProcessAndStructureAllocation(procItem any, structItem any, preferredY float64) *ResourceAllocation {
	for _, existing := range stager.stage.GetInstancesByOrder[*ResourceAllocation]() {
		if allocContainsEndpoint(existing, procItem) && allocContainsEndpoint(existing, structItem) {
			stager.ensureAllocationShapeOnActiveDiagram(existing, preferredY)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), procItem)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), structItem)
			return existing
		}
	}

	pName := endpointDisplayName(procItem)
	sName := endpointDisplayName(structItem)
	allocName := pName + " ⇄ " + sName
	if pName != "" && pName == sName {
		allocName = pName
	} else if pName == "" {
		allocName = sName
	} else if sName == "" {
		allocName = pName
	}

	alloc := (&ResourceAllocation{
		Name: allocName,
		Role: ALLOC_REALIZES,
	}).Stage(stager.stage)
	addEndpointToAllocation(alloc, procItem)
	addEndpointToAllocation(alloc, structItem)

	if root := stager.getRootLibrary(); root != nil {
		alloc.SetOwningLibrary(root)
		root.ResourceAllocations = append(root.ResourceAllocations, alloc)
	}

	stager.ensureAllocationShapeOnActiveDiagram(alloc, preferredY)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), procItem)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), structItem)
	return alloc
}

func (stager *Stager) unmapProcessAndStructureAllocation(procItem any, structItem any, removeProcSide bool) {
	for _, a := range stager.stage.GetInstancesByOrder[*ResourceAllocation]() {
		if !allocContainsEndpoint(a, procItem) || !allocContainsEndpoint(a, structItem) {
			continue
		}
		procCount := len(a.ProcessParticipants) + len(a.ProcessResources)
		structCount := len(a.StructureSystems) + len(a.StructureParts)
		if procCount <= 1 && structCount <= 1 {
			if root := stager.getRootLibrary(); root != nil {
				root.ResourceAllocations = slices.DeleteFunc(root.ResourceAllocations, func(cand *ResourceAllocation) bool { return cand == a })
			}
			a.Unstage(stager.stage)
			stager.stage.Clean()
			continue
		}
		if removeProcSide && structCount <= 1 {
			removeEndpointFromAllocation(a, procItem)
		} else if !removeProcSide && procCount <= 1 {
			removeEndpointFromAllocation(a, structItem)
		} else if removeProcSide {
			removeEndpointFromAllocation(a, procItem)
		} else {
			removeEndpointFromAllocation(a, structItem)
		}
	}
}

func (stager *Stager) mapProcessAndStructureData(pd *process.Data, sd *structure.Data, preferredY float64) *DataCorrespondence {
	if pd == nil || sd == nil {
		return nil
	}
	for _, existing := range stager.stage.GetInstancesByOrder[*DataCorrespondence]() {
		if slices.Contains(existing.ProcessDatas, pd) && slices.Contains(existing.StructureDatas, sd) {
			stager.ensureDataCorrespondenceShapeOnActiveDiagram(existing, preferredY)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), pd)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), sd)
			return existing
		}
	}

	corrName := pd.Name + " ⇄ " + sd.Name
	if pd.Name != "" && pd.Name == sd.Name {
		corrName = pd.Name
	}

	corr := (&DataCorrespondence{
		Name:           corrName,
		MappingKind:    DATA_EQUIVALENT,
		ProcessDatas:   []*process.Data{pd},
		StructureDatas: []*structure.Data{sd},
	}).Stage(stager.stage)

	if root := stager.getRootLibrary(); root != nil {
		corr.SetOwningLibrary(root)
		root.DataCorrespondences = append(root.DataCorrespondences, corr)
	}

	stager.ensureDataCorrespondenceShapeOnActiveDiagram(corr, preferredY)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), pd)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), sd)
	return corr
}

func (stager *Stager) unmapProcessAndStructureData(pd *process.Data, sd *structure.Data, removeProcSide bool) {
	for _, c := range stager.stage.GetInstancesByOrder[*DataCorrespondence]() {
		if !slices.Contains(c.ProcessDatas, pd) || !slices.Contains(c.StructureDatas, sd) {
			continue
		}
		if len(c.ProcessDatas) <= 1 && len(c.StructureDatas) <= 1 {
			if root := stager.getRootLibrary(); root != nil {
				root.DataCorrespondences = slices.DeleteFunc(root.DataCorrespondences, func(cand *DataCorrespondence) bool { return cand == c })
			}
			c.Unstage(stager.stage)
			stager.stage.Clean()
			continue
		}
		if removeProcSide {
			c.ProcessDatas = slices.DeleteFunc(c.ProcessDatas, func(cand *process.Data) bool { return cand == pd })
		} else {
			c.StructureDatas = slices.DeleteFunc(c.StructureDatas, func(cand *structure.Data) bool { return cand == sd })
		}
	}
}

// onUpdateSVG handles Alt+drag link drawing in the Correspondence Diagram to map
// Structure <-> Process elements (in either direction) or attach endpoints to correspondences.
func (stager *Stager) onUpdateSVG(frontSVG *svg.SVG) {
	if stager.svgObject == nil || stager.diagramArchi == nil || frontSVG == nil {
		return
	}

	if stager.svgObject.DrawingState == frontSVG.DrawingState {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(stager.diagramArchi, "DiagramArchi")
		}
		return
	}

	if frontSVG.DrawingState == svg.DRAWING_LINK {
		return
	}

	startTarget := stager.map_SvgRect_Target[frontSVG.StartRect]
	endTarget := stager.map_SvgRect_Target[frontSVG.EndRect]
	if startTarget == nil || endTarget == nil || startTarget == endTarget {
		return
	}

	var midY float64
	if frontSVG.StartRect != nil && frontSVG.EndRect != nil {
		midY = (frontSVG.StartRect.Y + frontSVG.EndRect.Y) / 2.0
	}

	// 1. Direct Structure <-> Process resource/system/part/participant mapping (either direction)
	if isProcessAllocEndpoint(startTarget) && isStructureAllocEndpoint(endTarget) {
		alloc := stager.mapProcessAndStructureAllocation(startTarget, endTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && alloc != nil {
			stager.probeForm.FillUpFormFromGongstruct(alloc, "ResourceAllocation")
		}
		return
	}
	if isStructureAllocEndpoint(startTarget) && isProcessAllocEndpoint(endTarget) {
		alloc := stager.mapProcessAndStructureAllocation(endTarget, startTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && alloc != nil {
			stager.probeForm.FillUpFormFromGongstruct(alloc, "ResourceAllocation")
		}
		return
	}

	// 2. Direct Structure Data <-> Process Data mapping (either direction)
	if pd, okP := startTarget.(*process.Data); okP {
		if sd, okS := endTarget.(*structure.Data); okS {
			corr := stager.mapProcessAndStructureData(pd, sd, midY)
			stager.stage.Commit()
			if stager.probeForm != nil && corr != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "DataCorrespondence")
			}
			return
		}
	}
	if sd, okS := startTarget.(*structure.Data); okS {
		if pd, okP := endTarget.(*process.Data); okP {
			corr := stager.mapProcessAndStructureData(pd, sd, midY)
			stager.stage.Commit()
			if stager.probeForm != nil && corr != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "DataCorrespondence")
			}
			return
		}
	}

	// 3. Attach endpoint to existing ResourceAllocation (either direction)
	if alloc, ok := startTarget.(*ResourceAllocation); ok {
		if addEndpointToAllocation(alloc, endTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramArchi, endTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(alloc, "ResourceAllocation")
			}
		}
		return
	}
	if alloc, ok := endTarget.(*ResourceAllocation); ok {
		if addEndpointToAllocation(alloc, startTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramArchi, startTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(alloc, "ResourceAllocation")
			}
		}
		return
	}

	// 4. Attach Data endpoint to existing DataCorrespondence (either direction)
	if corr, ok := startTarget.(*DataCorrespondence); ok {
		changed := false
		if pd, okP := endTarget.(*process.Data); okP && !slices.Contains(corr.ProcessDatas, pd) {
			corr.ProcessDatas = append(corr.ProcessDatas, pd)
			changed = true
		} else if sd, okS := endTarget.(*structure.Data); okS && !slices.Contains(corr.StructureDatas, sd) {
			corr.StructureDatas = append(corr.StructureDatas, sd)
			changed = true
		}
		if changed {
			unhideEndpointShapeOnDiagram(stager.diagramArchi, endTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "DataCorrespondence")
			}
		}
		return
	}
	if corr, ok := endTarget.(*DataCorrespondence); ok {
		changed := false
		if pd, okP := startTarget.(*process.Data); okP && !slices.Contains(corr.ProcessDatas, pd) {
			corr.ProcessDatas = append(corr.ProcessDatas, pd)
			changed = true
		} else if sd, okS := startTarget.(*structure.Data); okS && !slices.Contains(corr.StructureDatas, sd) {
			corr.StructureDatas = append(corr.StructureDatas, sd)
			changed = true
		}
		if changed {
			unhideEndpointShapeOnDiagram(stager.diagramArchi, startTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "DataCorrespondence")
			}
		}
		return
	}
}

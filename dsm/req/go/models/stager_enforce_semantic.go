package models

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

func (stager *Stager) enforceSemantic() {
	stage := stager.stage

	for pass := 0; pass < 6; pass++ {
		changed := false

		if stager.enforceThereIsARootLibrary() {
			changed = true
		}

		stager.enforceOwningLibraryAndObjects()

		if stager.enforceDefaultReqIFMetadata() {
			changed = true
		}

		if stager.enforceSelectedSpecification() {
			changed = true
		}

		if stager.enforceAtLeastOneDiagram() {
			changed = true
		}

		if stager.enforceShapesAbstractConsistency() {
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

		stager.enforceComputedPrefixes()

		if stager.enforceAutoLayout() {
			changed = true
		}

		if stager.enforceDiagramBounds() {
			changed = true
		}

		stager.enforceStagerMaps()

		if !changed {
			break
		}
		stage.ComputeReverseMaps()
	}
}

func sanitizeReqIFID(prefix string, raw string, idx int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fmt.Sprintf("_%s_%04d", prefix, idx)
	}
	var b strings.Builder
	for i, r := range trimmed {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || r == '-':
			if i == 0 && r == '-' {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			if i == 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	res := b.String()
	if res == "" {
		return fmt.Sprintf("_%s_%04d", prefix, idx)
	}
	return res
}

func (stager *Stager) enforceDefaultReqIFMetadata() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	nowISO := "2026-01-01T00:00:00Z"

	if root.Name == "" {
		root.Name = "ReqIF Exchange Document"
		changed = true
	}
	if root.Identifier == "" {
		root.Identifier = "_reqif_header_0001"
		changed = true
	}
	if root.Title == "" {
		root.Title = root.Name
		changed = true
	}
	if root.ReqIFVersion == "" {
		root.ReqIFVersion = "1.0"
		changed = true
	}
	if root.ReqIFToolID == "" {
		root.ReqIFToolID = "Gong ReqIF DSM"
		changed = true
	}
	if root.SourceToolID == "" {
		root.SourceToolID = "Gong ReqIF DSM"
		changed = true
	}
	if root.CreationTime == "" {
		root.CreationTime = nowISO
		changed = true
	}

	for i, dt := range stage.GetInstancesByOrder[*DatatypeDefinition]() {
		if dt.Kind == "" {
			dt.Kind = DATATYPE_STRING
			changed = true
		}
		if dt.Identifier == "" {
			dt.Identifier = sanitizeReqIFID("dt", dt.Name, i)
			changed = true
		}
		if dt.LastChange == "" {
			dt.LastChange = root.CreationTime
			changed = true
		}
	}

	for i, ev := range stage.GetInstancesByOrder[*EnumValue]() {
		if ev.Identifier == "" {
			ev.Identifier = sanitizeReqIFID("enum", ev.Name, i)
			changed = true
		}
		if ev.LastChange == "" {
			ev.LastChange = root.CreationTime
			changed = true
		}
	}

	stageUnconfigured := !hasAnyRenderingConfigured(stage)
	sotAttrSet := collectSpecObjectTypeAttributes(stage)

	for i, ad := range stage.GetInstancesByOrder[*AttributeDefinition]() {
		isNew := ad.Identifier == ""
		if ad.Identifier == "" {
			ad.Identifier = sanitizeReqIFID("attr", ad.Name, i)
			changed = true
		}
		if ad.LastChange == "" {
			ad.LastChange = root.CreationTime
			changed = true
		}
		if isNew || stageUnconfigured {
			onSOT := sotAttrSet[ad] || len(sotAttrSet) == 0
			applyDefaultAttributeDefinitionRendering(ad, onSOT, i+1)
			changed = true
		}
	}

	for i, sot := range stage.GetInstancesByOrder[*SpecObjectType]() {
		isNew := sot.Identifier == ""
		if sot.Identifier == "" {
			sot.Identifier = sanitizeReqIFID("sot", sot.Name, i)
			changed = true
		}
		if sot.LastChange == "" {
			sot.LastChange = root.CreationTime
			changed = true
		}
		if isNew || stageUnconfigured {
			applyDefaultSpecObjectTypeRendering(sot)
			changed = true
		}
	}

	for i, spt := range stage.GetInstancesByOrder[*SpecificationType]() {
		if spt.Identifier == "" {
			spt.Identifier = sanitizeReqIFID("spt", spt.Name, i)
			changed = true
		}
		if spt.LastChange == "" {
			spt.LastChange = root.CreationTime
			changed = true
		}
	}

	for i, srt := range stage.GetInstancesByOrder[*SpecRelationType]() {
		if srt.Identifier == "" {
			srt.Identifier = sanitizeReqIFID("srt", srt.Name, i)
			changed = true
		}
		if srt.LastChange == "" {
			srt.LastChange = root.CreationTime
			changed = true
		}
	}

	// Ensure root library collects top-level SpecObjects, SpecRelations, Specifications, Types, Datatypes
	inSpecObjects := make(map[*SpecObject]bool)
	for _, so := range root.SpecObjects {
		inSpecObjects[so] = true
	}
	for i, so := range stage.GetInstancesByOrder[*SpecObject]() {
		if so.Identifier == "" {
			so.Identifier = sanitizeReqIFID("so", so.Name, i)
			changed = true
		}
		if so.PUID == "" && so.Name != "" {
			so.PUID = so.Name
			changed = true
		}
		if so.LastChange == "" {
			so.LastChange = root.CreationTime
			changed = true
		}
		if !inSpecObjects[so] {
			root.SpecObjects = append(root.SpecObjects, so)
			inSpecObjects[so] = true
			changed = true
		}
	}

	inSpecRelations := make(map[*SpecRelation]bool)
	for _, sr := range root.SpecRelations {
		inSpecRelations[sr] = true
	}
	for i, sr := range stage.GetInstancesByOrder[*SpecRelation]() {
		if sr.Identifier == "" {
			sr.Identifier = sanitizeReqIFID("sr", sr.Name, i)
			changed = true
		}
		if sr.LastChange == "" {
			sr.LastChange = root.CreationTime
			changed = true
		}
		if !inSpecRelations[sr] {
			root.SpecRelations = append(root.SpecRelations, sr)
			inSpecRelations[sr] = true
			changed = true
		}
	}

	inSpecs := make(map[*Specification]bool)
	for _, sp := range root.Specifications {
		inSpecs[sp] = true
	}
	specList := stage.GetInstancesByOrder[*Specification]()
	for i, sp := range specList {
		isNew := sp.Identifier == ""
		if sp.Identifier == "" {
			sp.Identifier = sanitizeReqIFID("spec", sp.Name, i)
			changed = true
		}
		if sp.LastChange == "" {
			sp.LastChange = root.CreationTime
			changed = true
		}
		if isNew || stageUnconfigured {
			applyDefaultSpecificationRendering(sp, i == 0)
			changed = true
		}
		if !inSpecs[sp] {
			root.Specifications = append(root.Specifications, sp)
			inSpecs[sp] = true
			changed = true
		}
	}
	if len(specList) > 0 {
		selectedSeen := false
		for _, sp := range specList {
			if sp.IsSelected {
				if !selectedSeen {
					selectedSeen = true
				} else {
					sp.IsSelected = false
					changed = true
				}
			}
		}
		if !selectedSeen {
			specList[0].IsSelected = true
			changed = true
		}
	}

	for i, sh := range stage.GetInstancesByOrder[*SpecHierarchy]() {
		if sh.Identifier == "" {
			sh.Identifier = sanitizeReqIFID("sh", sh.Name, i)
			changed = true
		}
		if sh.Name == "" && sh.Object != nil && sh.Object.Name != "" {
			sh.Name = sh.Object.Name
			changed = true
		}
		if sh.LastChange == "" {
			sh.LastChange = root.CreationTime
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceSelectedSpecification() (changed bool) {
	stage := stager.stage
	var ordered []*Specification
	seen := make(map[*Specification]bool)
	if root := stager.getRootLibrary(); root != nil {
		for _, sp := range root.Specifications {
			if sp != nil && stage.IsStaged(sp) && !seen[sp] {
				ordered = append(ordered, sp)
				seen[sp] = true
			}
		}
	}
	for _, sp := range stage.GetInstancesByOrder[*Specification]() {
		if sp != nil && stage.IsStaged(sp) && !seen[sp] {
			ordered = append(ordered, sp)
			seen[sp] = true
		}
	}
	if len(ordered) == 0 {
		return false
	}

	var selected *Specification
	for _, sp := range ordered {
		if sp.IsSelected {
			if selected == nil {
				selected = sp
			} else {
				sp.IsSelected = false
				changed = true
			}
		}
	}
	if selected == nil {
		ordered[0].IsSelected = true
		changed = true
	}
	return changed
}

func (stager *Stager) enforceAtLeastOneDiagram() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	diagrams := stage.GetInstancesByOrder[*DiagramReq]()
	if len(diagrams) == 0 {
		diagramName := ""
		if root != nil {
			diagramName = root.Name
		}
		if diagramName == "" {
			diagramName = "ReqIF Traceability Diagram"
		}
		diag := (&DiagramReq{
			Name:               diagramName,
			IsChecked:          true,
			IsEditable_:        true,
			IsInAutoLayoutMode: true,
			Width:              1400,
			Height:             900,
			DefaultBoxWidth:    290,
			DefaultBoxHeigth:   115,
		}).Stage(stage)
		if root != nil {
			root.Diagrams = append(root.Diagrams, diag)
		}
		return true
	}

	inLib := make(map[*DiagramReq]bool)
	for _, d := range root.Diagrams {
		inLib[d] = true
	}
	anyChecked := false
	for _, d := range diagrams {
		if d.Width <= 0 {
			d.Width = 1400
			changed = true
		}
		if d.Height <= 0 {
			d.Height = 900
			changed = true
		}
		if d.DefaultBoxWidth <= 0 {
			d.DefaultBoxWidth = 290
			changed = true
		}
		if d.DefaultBoxHeigth <= 0 {
			d.DefaultBoxHeigth = 115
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
	stagedObjShapes := *stage.GetInstancesSet[*SpecObjectShape]()
	stagedObjs := *stage.GetInstancesSet[*SpecObject]()
	stagedRelShapes := *stage.GetInstancesSet[*SpecRelationShape]()
	stagedRels := *stage.GetInstancesSet[*SpecRelation]()

	for _, diag := range stage.GetInstancesSorted[*DiagramReq]() {
		// Filter unstaged SpecObject_Shapes and sync SpecObjects slice
		validObjShapes := diag.SpecObject_Shapes[:0]
		seenObj := make(map[*SpecObject]bool)
		for _, sh := range diag.SpecObject_Shapes {
			_, shStaged := stagedObjShapes[sh]
			_, objStaged := stagedObjs[sh.SpecObject]
			if sh == nil || !shStaged || sh.SpecObject == nil || !objStaged {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
			}
			validObjShapes = append(validObjShapes, sh)
			seenObj[sh.SpecObject] = true
		}
		diag.SpecObject_Shapes = validObjShapes

		// Ensure abstract SpecObjects in diag matches SpecObject_Shapes
		newObjs := make([]*SpecObject, 0, len(validObjShapes))
		for _, sh := range validObjShapes {
			if !slices.Contains(newObjs, sh.SpecObject) {
				newObjs = append(newObjs, sh.SpecObject)
			}
		}
		if !slices.Equal(diag.SpecObjects, newObjs) {
			diag.SpecObjects = newObjs
			changed = true
		}

		// Filter unstaged SpecRelation_Shapes and keep Start/End synced with SpecRelation
		validRelShapes := diag.SpecRelation_Shapes[:0]
		for _, rsh := range diag.SpecRelation_Shapes {
			_, rshStaged := stagedRelShapes[rsh]
			_, relStaged := stagedRels[rsh.SpecRelation]
			if rsh == nil || !rshStaged || rsh.SpecRelation == nil || !relStaged {
				changed = true
				continue
			}
			if rsh.SpecRelation.Source == nil || rsh.SpecRelation.Target == nil ||
				!seenObj[rsh.SpecRelation.Source] || !seenObj[rsh.SpecRelation.Target] {
				rsh.Unstage(stage)
				changed = true
				continue
			}
			rsh.Start = rsh.SpecRelation.Source
			rsh.End = rsh.SpecRelation.Target
			if rsh.StartOrientation == "" {
				rsh.StartOrientation = ORIENTATION_VERTICAL
			}
			if rsh.EndOrientation == "" {
				rsh.EndOrientation = ORIENTATION_VERTICAL
			}
			if rsh.StartRatio == 0 {
				rsh.StartRatio = 0.5
			}
			if rsh.EndRatio == 0 {
				rsh.EndRatio = 0.5
			}
			if rsh.CornerOffsetRatio == 0 {
				rsh.CornerOffsetRatio = 1.5
			}
			validRelShapes = append(validRelShapes, rsh)
		}
		diag.SpecRelation_Shapes = validRelShapes

		newRels := make([]*SpecRelation, 0, len(validRelShapes))
		for _, rsh := range validRelShapes {
			if !slices.Contains(newRels, rsh.SpecRelation) {
				newRels = append(newRels, rsh.SpecRelation)
			}
		}
		if !slices.Equal(diag.SpecRelations, newRels) {
			diag.SpecRelations = newRels
			changed = true
		}
	}
	return changed
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramReq]() {
		for _, sh := range diag.SpecObject_Shapes {
			if sh.SpecObject == nil {
				continue
			}
			expected := sh.SpecObject.Name + "-" + diag.Name
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for _, rsh := range diag.SpecRelation_Shapes {
			if rsh.SpecRelation == nil {
				continue
			}
			expected := rsh.SpecRelation.Name + "-" + diag.Name
			if rsh.Name != expected {
				rsh.Name = expected
				changed = true
			}
		}
	}
	return changed
}

func (stager *Stager) enforceDiagramBounds() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramReq]() {
		maxBottom := 760.0
		maxRight := 1200.0
		if !diag.IsInAutoLayoutMode {
			if diag.Height > maxBottom {
				maxBottom = diag.Height
			}
			if diag.Width > maxRight {
				maxRight = diag.Width
			}
		}
		for _, sh := range diag.SpecObject_Shapes {
			if sh == nil || sh.GetIsHidden() {
				continue
			}
			if sh.GetY()+sh.GetHeight()+60 > maxBottom {
				maxBottom = sh.GetY() + sh.GetHeight() + 60
			}
			if sh.GetX()+sh.GetWidth()+60 > maxRight {
				maxRight = sh.GetX() + sh.GetWidth() + 60
			}
		}
		if math.Abs(diag.Height-maxBottom) > 1e-4 && (diag.IsInAutoLayoutMode || diag.Height < maxBottom) {
			diag.Height = maxBottom
			changed = true
		}
		if math.Abs(diag.Width-maxRight) > 1e-4 && (diag.IsInAutoLayoutMode || diag.Width < maxRight) {
			diag.Width = maxRight
			changed = true
		}
	}
	return changed
}

func (stager *Stager) enforceComputedPrefixes() {
	for _, so := range stager.stage.GetInstancesByOrder[*SpecObject]() {
		so.SetComputedPrefix("")
	}
	objPrefixed := make(map[*SpecObject]bool)
	var assignHierPrefix func(nodes []*SpecHierarchy, parentPrefix string, visited map[*SpecHierarchy]bool)
	assignHierPrefix = func(nodes []*SpecHierarchy, parentPrefix string, visited map[*SpecHierarchy]bool) {
		for idx, sh := range nodes {
			if sh == nil || visited[sh] {
				continue
			}
			visited[sh] = true
			p := fmt.Sprintf("%d", idx+1)
			if parentPrefix != "" {
				p = parentPrefix + "." + p
			}
			sh.SetComputedPrefix(p)
			if sh.Object != nil && !objPrefixed[sh.Object] {
				sh.Object.SetComputedPrefix(p)
				objPrefixed[sh.Object] = true
			}
			assignHierPrefix(sh.Children, p, visited)
		}
	}
	for _, spec := range stager.stage.GetInstancesSorted[*Specification]() {
		visited := make(map[*SpecHierarchy]bool)
		assignHierPrefix(spec.Children, "", visited)
	}
}

func (stager *Stager) enforceStagerMaps() {
	stager.map_Element_Diagrams = make(map[AbstractType][]DiagramIF)
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramReq]() {
		for _, so := range diag.SpecObjects {
			stager.map_Element_Diagrams[so] = append(stager.map_Element_Diagrams[so], diag)
		}
		for _, sr := range diag.SpecRelations {
			stager.map_Element_Diagrams[sr] = append(stager.map_Element_Diagrams[sr], diag)
		}
	}
}

func hasAnyRenderingConfigured(stage *Stage) bool {
	for _, sot := range stage.GetInstancesByOrder[*SpecObjectType]() {
		if sot.IsNodeExpanded || sot.ShowIdentifier || sot.ShowName || sot.ShowRelations || sot.IsHeading {
			return true
		}
	}
	for _, ad := range stage.GetInstancesByOrder[*AttributeDefinition]() {
		if ad.ShowInTable || ad.ShowInTitle || ad.ShowInSubject || ad.Rank != 0 {
			return true
		}
	}
	for _, sp := range stage.GetInstancesByOrder[*Specification]() {
		if sp.IsNodeExpanded || sp.IsSelected || sp.IsWithHeadingNumbering {
			return true
		}
	}
	return false
}

func collectSpecObjectTypeAttributes(stage *Stage) map[*AttributeDefinition]bool {
	res := make(map[*AttributeDefinition]bool)
	for _, sot := range stage.GetInstancesByOrder[*SpecObjectType]() {
		for _, ad := range sot.SpecAttributes {
			if ad != nil {
				res[ad] = true
			}
		}
	}
	return res
}

func isHeadingSpecObjectTypeName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return strings.Contains(lower, "heading") ||
		strings.Contains(lower, "section") ||
		strings.Contains(lower, "chapter")
}

func applyDefaultSpecObjectTypeRendering(sot *SpecObjectType) {
	if sot == nil {
		return
	}
	isHeading := isHeadingSpecObjectTypeName(sot.Name)
	sot.IsNodeExpanded = true
	sot.IsHeading = isHeading
	sot.ShowIdentifier = false
	sot.ShowName = false
	sot.ShowRelations = !isHeading
}

func applyDefaultAttributeDefinitionRendering(ad *AttributeDefinition, onSpecObjectType bool, defaultRank int) {
	if ad == nil {
		return
	}
	switch strings.TrimSpace(ad.Name) {
	case "ReqIF.ForeignID", "IE PUID", "PUID":
		ad.ShowInTitle = true
		ad.ShowInSubject = false
		ad.ShowInTable = false
		ad.Rank = 1
	case "ReqIF.ChapterName", "ChapterName":
		ad.ShowInTitle = true
		ad.ShowInSubject = false
		ad.ShowInTable = false
		ad.Rank = 1
	case "ReqIF.Text", "Text":
		ad.ShowInTitle = false
		ad.ShowInSubject = true
		ad.ShowInTable = false
		ad.Rank = 2
	default:
		ad.ShowInTitle = false
		ad.ShowInSubject = false
		ad.ShowInTable = onSpecObjectType
		ad.Rank = 2 + defaultRank
	}
}

func applyDefaultSpecificationRendering(sp *Specification, isFirst bool) {
	if sp == nil {
		return
	}
	sp.IsNodeExpanded = true
	sp.IsSelected = isFirst
	sp.IsWithHeadingNumbering = true
}

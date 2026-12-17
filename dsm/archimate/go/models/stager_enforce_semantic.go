package models

import (
	"fmt"
	"slices"
	"strings"
)

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage

	for pass := 0; pass < 6; pass++ {
		changed := false

		if stager.enforceThereIsARootLibrary() {
			changed = true
		}

		stager.enforceOwningLibraryAndObjects()

		if stager.enforceDefaultMetadataAndFolders() {
			changed = true
		}

		if stager.enforceAtLeastOneDiagram() {
			changed = true
		}

		if stager.enforceDiagramSliceConsistency() {
			changed = true
		}

		if stager.enforceShapesAbstractConsistency() {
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

func deterministicArchimateID(prefix string, idx int, name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('-')
		}
		if b.Len() >= 24 {
			break
		}
	}
	clean := strings.Trim(b.String(), "-")
	if clean == "" {
		return fmt.Sprintf("id-%s-%04d", prefix, idx)
	}
	return fmt.Sprintf("id-%s-%04d-%s", prefix, idx, clean)
}

func (stager *Stager) enforceDefaultMetadataAndFolders() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	if root.Name == "" || root.Name == "Root Library" {
		root.Name = "ArchiMate Model"
		changed = true
	}
	if root.ArchimateID == "" {
		root.ArchimateID = "id-model-root"
		changed = true
	}
	if root.Version == "" {
		root.Version = "5.0.0"
		changed = true
	}
	if root.NbPixPerCharacter <= 0 {
		root.NbPixPerCharacter = 7.6
		changed = true
	}

	// Ensure canonical top-level Archi folders exist when needed and index all folders.
	canonicalOrder := []FolderType{
		FolderStrategy,
		FolderBusiness,
		FolderApplication,
		FolderTechnology,
		FolderMotivation,
		FolderImplementationMigration,
		FolderOther,
		FolderRelations,
		FolderDiagrams,
	}

	validRootFolders := root.Folders[:0]
	topFolderByType := make(map[FolderType]*Folder)
	for _, f := range root.Folders {
		if f != nil && stage.IsStaged(f) {
			validRootFolders = append(validRootFolders, f)
			if f.FolderType != "" && f.FolderType != FolderUser && topFolderByType[f.FolderType] == nil {
				topFolderByType[f.FolderType] = f
			}
		} else {
			changed = true
		}
	}
	root.Folders = validRootFolders

	ensureTopFolder := func(ft FolderType) *Folder {
		if existing := topFolderByType[ft]; existing != nil {
			return existing
		}
		f := (&Folder{
			Name:        CanonicalFolderName(ft),
			ArchimateID: "id-folder-" + string(ft),
			FolderType:  ft,
		}).Stage(stage)
		f.SetOwningLibrary(root)
		root.Folders = append(root.Folders, f)
		topFolderByType[ft] = f
		changed = true
		return f
	}

	for _, ft := range canonicalOrder {
		ensureTopFolder(ft)
	}

	// Clean folder slices and record which elements, relationships, and diagrams already reside in a folder.
	elementInFolder := make(map[*ArchimateElement]bool)
	relInFolder := make(map[*Relationship]bool)
	diagInFolder := make(map[*Diagram]bool)

	for idx, f := range stage.GetInstancesByOrder[*Folder]() {
		if f.ArchimateID == "" {
			f.ArchimateID = deterministicArchimateID("folder", idx+1, f.Name)
			changed = true
		}
		if f.FolderType == "" {
			f.FolderType = FolderUser
			changed = true
		}
		if f.Name == "" {
			f.Name = CanonicalFolderName(f.FolderType)
			changed = true
		}

		validSubs := f.SubFolders[:0]
		for _, sf := range f.SubFolders {
			if sf != nil && stage.IsStaged(sf) && sf != f {
				validSubs = append(validSubs, sf)
			} else {
				changed = true
			}
		}
		f.SubFolders = validSubs

		validEls := f.Elements[:0]
		for _, el := range f.Elements {
			if el != nil && stage.IsStaged(el) && !elementInFolder[el] {
				validEls = append(validEls, el)
				elementInFolder[el] = true
			} else {
				changed = true
			}
		}
		f.Elements = validEls

		validRels := f.Relationships[:0]
		for _, rel := range f.Relationships {
			if rel != nil && stage.IsStaged(rel) && !relInFolder[rel] {
				validRels = append(validRels, rel)
				relInFolder[rel] = true
			} else {
				changed = true
			}
		}
		f.Relationships = validRels

		validDiags := f.Diagrams[:0]
		for _, d := range f.Diagrams {
			if d != nil && stage.IsStaged(d) && !diagInFolder[d] {
				validDiags = append(validDiags, d)
				diagInFolder[d] = true
			} else {
				changed = true
			}
		}
		f.Diagrams = validDiags
	}

	// Normalize all ArchimateElements and place unfoldered ones into their canonical layer folder.
	allElements := stage.GetInstancesByOrder[*ArchimateElement]()
	validLibElements := make([]*ArchimateElement, 0, len(allElements))
	for idx, el := range allElements {
		if el.ElementType == "" {
			el.ElementType = ElementApplicationComponent
			changed = true
		}
		expectedLayer := LayerForElementType(el.ElementType)
		if el.Layer != expectedLayer {
			el.Layer = expectedLayer
			changed = true
		}
		if el.ElementType == ElementJunction && el.JunctionType == "" {
			el.JunctionType = JunctionAnd
			changed = true
		}
		if el.Name == "" && el.ElementType != ElementJunction {
			el.Name = HumanElementTypeLabel(el.ElementType)
			changed = true
		}
		if el.ArchimateID == "" {
			el.ArchimateID = deterministicArchimateID("elem", idx+1, el.Name)
			changed = true
		}
		if !elementInFolder[el] {
			ft := DefaultFolderTypeForElement(el.ElementType)
			folder := ensureTopFolder(ft)
			folder.Elements = append(folder.Elements, el)
			elementInFolder[el] = true
			changed = true
		}
		validLibElements = append(validLibElements, el)
	}
	if !slices.Equal(root.Elements, validLibElements) {
		root.Elements = validLibElements
		changed = true
	}

	// Normalize all Relationships and place unfoldered ones into the Relations folder.
	allRels := stage.GetInstancesByOrder[*Relationship]()
	validLibRels := make([]*Relationship, 0, len(allRels))
	for idx, rel := range allRels {
		if rel.RelationshipType == "" {
			rel.RelationshipType = RelAssociation
			changed = true
		}
		if rel.RelationshipType == RelAccess && rel.AccessType == "" {
			rel.AccessType = AccessWrite
			changed = true
		}
		if rel.ArchimateID == "" {
			rel.ArchimateID = deterministicArchimateID("rel", idx+1, rel.Name)
			changed = true
		}
		if !relInFolder[rel] {
			relFolder := ensureTopFolder(FolderRelations)
			relFolder.Relationships = append(relFolder.Relationships, rel)
			relInFolder[rel] = true
			changed = true
		}
		validLibRels = append(validLibRels, rel)
	}
	if !slices.Equal(root.Relationships, validLibRels) {
		root.Relationships = validLibRels
		changed = true
	}

	// Sync Properties IDs/names
	for idx, prop := range stage.GetInstancesByOrder[*Property]() {
		if prop.Name == "" {
			prop.Name = fmt.Sprintf("property_%d", idx+1)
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

	diagrams := stage.GetInstancesByOrder[*Diagram]()
	if len(diagrams) == 0 {
		diagramName := root.Name
		if diagramName == "" || diagramName == "ArchiMate Model" {
			diagramName = "Default View"
		}
		diag := (&Diagram{
			Name:                    diagramName,
			ArchimateID:             "id-view-default",
			DiagramKind:             DiagramKindArchimate,
			Viewpoint:               ViewpointLayered,
			IsChecked:               true,
			IsEditable_:             true,
			Width:                   1400,
			Height:                  900,
			DefaultBoxWidth:         140,
			DefaultBoxHeigth:        60,
			IsBusinessNodeExpanded:  true,
			IsApplicationNodeExpanded: true,
			IsTechnologyNodeExpanded:  true,
		}).Stage(stage)
		diag.SetOwningLibrary(root)
		root.Diagrams = append(root.Diagrams, diag)
		root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)
		for _, f := range root.Folders {
			if f != nil && f.FolderType == FolderDiagrams {
				f.Diagrams = append(f.Diagrams, diag)
				break
			}
		}
		return true
	}

	// Ensure every diagram is in a folder (Views folder by default) and in root.Diagrams.
	diagInFolder := make(map[*Diagram]bool)
	var viewsFolder *Folder
	for _, f := range stage.GetInstancesByOrder[*Folder]() {
		if f.FolderType == FolderDiagrams && viewsFolder == nil {
			viewsFolder = f
		}
		for _, d := range f.Diagrams {
			diagInFolder[d] = true
		}
	}

	anyChecked := false
	validDiags := make([]*Diagram, 0, len(diagrams))
	for idx, d := range diagrams {
		if d.DiagramKind == "" {
			d.DiagramKind = DiagramKindArchimate
			changed = true
		}
		if d.ArchimateID == "" {
			d.ArchimateID = deterministicArchimateID("view", idx+1, d.Name)
			changed = true
		}
		if d.Name == "" {
			d.Name = fmt.Sprintf("View %d", idx+1)
			changed = true
		}
		if d.Width <= 0 {
			d.Width = 1400
			changed = true
		}
		if d.Height <= 0 {
			d.Height = 900
			changed = true
		}
		if d.DefaultBoxWidth <= 0 {
			d.DefaultBoxWidth = 140
			changed = true
		}
		if d.DefaultBoxHeigth <= 0 {
			d.DefaultBoxHeigth = 60
			changed = true
		}
		if !diagInFolder[d] && viewsFolder != nil {
			viewsFolder.Diagrams = append(viewsFolder.Diagrams, d)
			diagInFolder[d] = true
			changed = true
		}
		if d.IsChecked {
			anyChecked = true
		}
		validDiags = append(validDiags, d)
	}

	if !slices.Equal(root.Diagrams, validDiags) {
		root.Diagrams = validDiags
		changed = true
	}

	if !anyChecked && len(diagrams) > 0 {
		diagrams[0].IsChecked = true
		changed = true
	}

	return changed
}

func (stager *Stager) enforceDiagramSliceConsistency() (changed bool) {
	stage := stager.stage
	stagedElements := *stage.GetInstancesSet[*ArchimateElement]()
	stagedRels := *stage.GetInstancesSet[*Relationship]()
	stagedElementShapes := *stage.GetInstancesSet[*ElementShape]()
	stagedGroupShapes := *stage.GetInstancesSet[*DiagramGroupShape]()
	stagedNoteShapes := *stage.GetInstancesSet[*DiagramNoteShape]()
	stagedConnShapes := *stage.GetInstancesSet[*ConnectionShape]()
	stagedCPShapes := *stage.GetInstancesSet[*ControlPointShape]()

	for _, diag := range stage.GetInstancesSorted[*Diagram]() {
		onDiagElements := make(map[*ElementShape]bool)
		onDiagGroups := make(map[*DiagramGroupShape]bool)
		onDiagNotes := make(map[*DiagramNoteShape]bool)

		// 1. Validate Element_Shapes
		validElShapes := diag.Element_Shapes[:0]
		for idx, sh := range diag.Element_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shStaged := stagedElementShapes[sh]
			_, elStaged := stagedElements[sh.Element]
			if !shStaged || sh.Element == nil || !elStaged {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.ArchimateID == "" {
				sh.ArchimateID = deterministicArchimateID("dobj", idx+1, sh.Element.Name)
				changed = true
			}
			if sh.Width <= 0 {
				if sh.Element.ElementType == ElementJunction {
					sh.Width = 18
				} else {
					sh.Width = diag.GetDefaultBoxWidth()
				}
				changed = true
			}
			if sh.Height <= 0 {
				if sh.Element.ElementType == ElementJunction {
					sh.Height = 18
				} else {
					sh.Height = diag.GetDefaultBoxHeigth()
				}
				changed = true
			}
			onDiagElements[sh] = true
			validElShapes = append(validElShapes, sh)
		}
		diag.Element_Shapes = validElShapes

		// 2. Validate Group_Shapes
		validGroupShapes := diag.Group_Shapes[:0]
		for idx, gs := range diag.Group_Shapes {
			if gs == nil {
				changed = true
				continue
			}
			if _, ok := stagedGroupShapes[gs]; !ok {
				changed = true
				continue
			}
			gs.SetReceiver(gs)
			if gs.ArchimateID == "" {
				gs.ArchimateID = deterministicArchimateID("grp", idx+1, gs.Label)
				changed = true
			}
			if gs.Width <= 0 {
				gs.Width = 360
				changed = true
			}
			if gs.Height <= 0 {
				gs.Height = 200
				changed = true
			}
			onDiagGroups[gs] = true
			validGroupShapes = append(validGroupShapes, gs)
		}
		diag.Group_Shapes = validGroupShapes

		// 3. Validate Note_Shapes
		validNoteShapes := diag.Note_Shapes[:0]
		for idx, ns := range diag.Note_Shapes {
			if ns == nil {
				changed = true
				continue
			}
			if _, ok := stagedNoteShapes[ns]; !ok {
				changed = true
				continue
			}
			ns.SetReceiver(ns)
			if ns.VisualKind == "" {
				ns.VisualKind = VisualKindNote
				changed = true
			}
			if ns.ArchimateID == "" {
				ns.ArchimateID = deterministicArchimateID("note", idx+1, ns.Name)
				changed = true
			}
			if ns.Width <= 0 {
				ns.Width = 180
				changed = true
			}
			if ns.Height <= 0 {
				ns.Height = 80
				changed = true
			}
			onDiagNotes[ns] = true
			validNoteShapes = append(validNoteShapes, ns)
		}
		diag.Note_Shapes = validNoteShapes

		// Clean stale parent pointers if a parent was removed from this diagram
		for _, sh := range diag.Element_Shapes {
			if sh.ParentElementShape != nil && (!onDiagElements[sh.ParentElementShape] || sh.ParentElementShape == sh) {
				sh.ParentElementShape = nil
				changed = true
			}
			if sh.ParentGroupShape != nil && !onDiagGroups[sh.ParentGroupShape] {
				sh.ParentGroupShape = nil
				changed = true
			}
		}
		for _, gs := range diag.Group_Shapes {
			if gs.ParentGroupShape != nil && (!onDiagGroups[gs.ParentGroupShape] || gs.ParentGroupShape == gs) {
				gs.ParentGroupShape = nil
				changed = true
			}
			if gs.ParentElementShape != nil && !onDiagElements[gs.ParentElementShape] {
				gs.ParentElementShape = nil
				changed = true
			}
		}
		for _, ns := range diag.Note_Shapes {
			if ns.ParentGroupShape != nil && !onDiagGroups[ns.ParentGroupShape] {
				ns.ParentGroupShape = nil
				changed = true
			}
			if ns.ParentElementShape != nil && !onDiagElements[ns.ParentElementShape] {
				ns.ParentElementShape = nil
				changed = true
			}
		}

		// 4. Validate Connection_Shapes
		validConnShapes := diag.Connection_Shapes[:0]
		for idx, cs := range diag.Connection_Shapes {
			if cs == nil {
				changed = true
				continue
			}
			if _, ok := stagedConnShapes[cs]; !ok {
				changed = true
				continue
			}
			if cs.Relationship != nil {
				if _, ok := stagedRels[cs.Relationship]; !ok {
					changed = true
					continue
				}
			}
			if cs.SourceElementShape != nil && !onDiagElements[cs.SourceElementShape] {
				cs.SourceElementShape = nil
				changed = true
			}
			if cs.TargetElementShape != nil && !onDiagElements[cs.TargetElementShape] {
				cs.TargetElementShape = nil
				changed = true
			}
			if cs.SourceGroupShape != nil && !onDiagGroups[cs.SourceGroupShape] {
				cs.SourceGroupShape = nil
				changed = true
			}
			if cs.TargetGroupShape != nil && !onDiagGroups[cs.TargetGroupShape] {
				cs.TargetGroupShape = nil
				changed = true
			}
			if cs.SourceNoteShape != nil && !onDiagNotes[cs.SourceNoteShape] {
				cs.SourceNoteShape = nil
				changed = true
			}
			if cs.TargetNoteShape != nil && !onDiagNotes[cs.TargetNoteShape] {
				cs.TargetNoteShape = nil
				changed = true
			}

			srcRect := cs.SourceRectShape()
			dstRect := cs.TargetRectShape()
			if srcRect == nil || dstRect == nil {
				// Connection has lost an endpoint on this diagram
				changed = true
				continue
			}

			if cs.ArchimateID == "" {
				cs.ArchimateID = deterministicArchimateID("conn", idx+1, cs.Name)
				changed = true
			}

			validCPs := cs.ControlPointShapes[:0]
			for _, cp := range cs.ControlPointShapes {
				if cp != nil {
					if _, ok := stagedCPShapes[cp]; ok {
						cp.SyncRelativeFromAbs(srcRect, dstRect)
						validCPs = append(validCPs, cp)
						continue
					}
				}
				changed = true
			}
			cs.ControlPointShapes = validCPs

			validConnShapes = append(validConnShapes, cs)
		}
		diag.Connection_Shapes = validConnShapes

		// 5. Sync summary slices diag.Elements and diag.Relationships
		newEls := make([]*ArchimateElement, 0, len(diag.Element_Shapes))
		for _, sh := range diag.Element_Shapes {
			if sh.Element != nil && !slices.Contains(newEls, sh.Element) {
				newEls = append(newEls, sh.Element)
			}
		}
		if !slices.Equal(diag.Elements, newEls) {
			diag.Elements = newEls
			changed = true
		}

		newRels := make([]*Relationship, 0, len(diag.Connection_Shapes))
		for _, cs := range diag.Connection_Shapes {
			if cs.Relationship != nil && !slices.Contains(newRels, cs.Relationship) {
				newRels = append(newRels, cs.Relationship)
			}
		}
		if !slices.Equal(diag.Relationships, newRels) {
			diag.Relationships = newRels
			changed = true
		}

		// 6. Auto-expand diagram Width and Height to fit all placed shapes
		maxRight := 1400.0
		maxBottom := 900.0
		checkBox := func(r RectShapeInterface) {
			if r == nil || r.GetIsHidden() {
				return
			}
			if r.GetX()+r.GetWidth()+64 > maxRight {
				maxRight = r.GetX() + r.GetWidth() + 64
			}
			if r.GetY()+r.GetHeight()+64 > maxBottom {
				maxBottom = r.GetY() + r.GetHeight() + 64
			}
		}
		for _, sh := range diag.Element_Shapes {
			checkBox(sh)
		}
		for _, gs := range diag.Group_Shapes {
			checkBox(gs)
		}
		for _, ns := range diag.Note_Shapes {
			checkBox(ns)
		}
		if diag.Width < maxRight {
			diag.Width = maxRight
			changed = true
		}
		if diag.Height < maxBottom {
			diag.Height = maxBottom
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*Diagram]() {
		for idx, sh := range diag.Element_Shapes {
			if sh == nil || sh.Element == nil {
				continue
			}
			base := sh.Element.Name
			if base == "" {
				base = string(sh.Element.ElementType)
			}
			expected := fmt.Sprintf("%s-%s-%d", base, diag.Name, idx+1)
			if len(diag.Element_Shapes) > 0 {
				// Use clean <ElementName>-<DiagramName> when unique on the diagram
				dup := 0
				for _, other := range diag.Element_Shapes {
					if other != nil && other.Element == sh.Element {
						dup++
					}
				}
				if dup <= 1 {
					expected = base + "-" + diag.Name
				}
			}
			if sh.Name != expected {
				sh.Name = expected
				changed = true
			}
		}
		for idx, gs := range diag.Group_Shapes {
			if gs == nil {
				continue
			}
			lbl := strings.TrimSpace(gs.Label)
			if lbl == "" {
				lbl = fmt.Sprintf("Group %d", idx+1)
			}
			expected := lbl + "-" + diag.Name
			if gs.Name != expected {
				gs.Name = expected
				changed = true
			}
		}
		for idx, ns := range diag.Note_Shapes {
			if ns == nil {
				continue
			}
			if ns.Name == "" {
				ns.Name = fmt.Sprintf("%s-%s-%d", ns.VisualKind, diag.Name, idx+1)
				changed = true
			}
		}
		for idx, cs := range diag.Connection_Shapes {
			if cs == nil {
				continue
			}
			expected := cs.Name
			if cs.Relationship != nil {
				relLbl := string(cs.Relationship.RelationshipType)
				if cs.Relationship.Name != "" {
					relLbl = cs.Relationship.Name
				}
				expected = fmt.Sprintf("%s-%s-%d", relLbl, diag.Name, idx+1)
			} else if expected == "" {
				expected = fmt.Sprintf("Connection-%s-%d", diag.Name, idx+1)
			}
			if cs.Name != expected {
				cs.Name = expected
				changed = true
			}
		}
	}
	return changed
}

func (stager *Stager) enforceStagerMaps() {
	stager.map_Element_Diagrams = make(map[AbstractType][]DiagramIF)
	for _, diag := range stager.stage.GetInstancesSorted[*Diagram]() {
		for _, el := range diag.Elements {
			stager.map_Element_Diagrams[el] = append(stager.map_Element_Diagrams[el], diag)
		}
		for _, rel := range diag.Relationships {
			stager.map_Element_Diagrams[rel] = append(stager.map_Element_Diagrams[rel], diag)
		}
	}
}

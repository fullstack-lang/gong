package models

import (
	"fmt"
	"math"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type partsTypePickerKey struct {
	diagram         *DiagramStructure
	enclosingPart   *Part
	parentPartShape *PartShape
}

func (stager *Stager) isPartsTypePickerOpen(key partsTypePickerKey) bool {
	if stager == nil || stager.openPartsTypePickers == nil {
		return false
	}
	return stager.openPartsTypePickers[key]
}

func (stager *Stager) setPartsTypePickerOpen(key partsTypePickerKey, open bool) {
	if stager == nil {
		return
	}
	if stager.openPartsTypePickers == nil {
		stager.openPartsTypePickers = make(map[partsTypePickerKey]bool)
	}
	if open {
		stager.openPartsTypePickers[key] = true
	} else {
		delete(stager.openPartsTypePickers, key)
	}
}

// eligiblePartTypeSystems returns all staged Systems sorted by Name that can validly
// type a Part owned by targetSystem without introducing a direct or indirect Part.Type cycle.
func eligiblePartTypeSystems(stage *Stage, targetSystem *System) []*System {
	if stage == nil || targetSystem == nil {
		return nil
	}
	var eligible []*System
	for _, cand := range stage.GetInstancesSorted[*System]() {
		if cand == nil {
			continue
		}
		if reachesSystemViaPartTypes(cand, targetSystem) {
			continue
		}
		eligible = append(eligible, cand)
	}
	return eligible
}

// createPartShapeInDiagram stages and positions a top-level or nested PartShape in diagramStructure.
func createPartShapeInDiagram(
	stager *Stager,
	diagramStructure *DiagramStructure,
	part *Part,
	parentPartShape *PartShape,
	clientOnY float64,
) *PartShape {
	partShape := newShapeToDiagram(part, diagramStructure, &diagramStructure.Part_Shapes, stager, clientOnY)
	partShape.ParentPartShape = parentPartShape
	partShape.SetName(partShapeNameInDiagram(diagramStructure, part, parentPartShape))

	if parentPartShape != nil {
		depth := partShapeDepth(partShape)
		if depth < 1 {
			depth = 1
		}
		defaultW := diagramStructure.GetDefaultBoxWidth()
		if defaultW <= 0 {
			defaultW = 250.0
		}
		defaultH := diagramStructure.GetDefaultBoxHeigth()
		if defaultH <= 0 {
			defaultH = 70.0
		}

		const pad = 20.0
		const headerHeight = 40.0
		const gap = 15.0

		siblingCount := 0
		for _, ps := range diagramStructure.Part_Shapes {
			if ps != nil && ps != partShape && ps.ParentPartShape == parentPartShape {
				siblingCount++
			}
		}

		childW := math.Max(120.0, defaultW-float64(depth)*40.0)
		childH := defaultH
		partShape.X = parentPartShape.X + pad
		partShape.Y = parentPartShape.Y + headerHeight + float64(siblingCount)*(childH+gap)
		partShape.Width = childW
		partShape.Height = childH

		// Expand ancestor PartShapes as needed so nested shape fits cleanly below their top header
		childCur := partShape
		for _, anc := range partShapeAncestors(partShape) {
			reqW := (childCur.X - anc.X) + childCur.Width + pad
			reqH := (childCur.Y - anc.Y) + childCur.Height + pad
			if anc.Width < reqW {
				anc.Width = reqW
			}
			if anc.Height < reqH {
				anc.Height = reqH
			}
			childCur = anc
		}
	}

	return partShape
}

// onPartNameChange updates part.Name, exits rename mode, and syncs any auto-named PartShapes
// across diagrams (including shapes created while the new Part was still unnamed).
func (stager *Stager) onPartNameChange(part *Part) func(newName string) {
	return func(newName string) {
		type shapeTarget struct {
			diagram *DiagramStructure
			shape   *PartShape
		}
		var toSync []shapeTarget
		for _, diag := range stager.stage.GetInstancesSorted[*DiagramStructure]() {
			for _, ps := range diag.Part_Shapes {
				if ps == nil || ps.Part == nil {
					continue
				}
				if ps.GetName() == partShapeNameInDiagram(diag, ps.Part, ps.ParentPartShape) {
					toSync = append(toSync, shapeTarget{diagram: diag, shape: ps})
				}
			}
		}

		part.SetName(newName)
		part.SetIsInRenameMode(false)

		for _, item := range toSync {
			item.shape.SetName(partShapeNameInDiagram(item.diagram, item.shape.Part, item.shape.ParentPartShape))
		}

		stager.stage.Commit()
	}
}

// attachTypedPartPickerToPartsNode attaches the toggleable System-type picker button and,
// when toggled open, prepends an expanded "Add Part of Type" branch under partsNode.
// Selecting a System creates both the typed Part (in inline rename mode) and its concrete
// PartShape on diagramStructure (when the enclosing scope is present on the diagram).
func (stager *Stager) attachTypedPartPickerToPartsNode(
	diagramStructure *DiagramStructure,
	targetSystem *System,
	enclosingPart *Part,
	parentPartShape *PartShape,
	isNested bool,
	partsExpandedBool *bool,
	partsNode *tree.Node,
) {
	if stager == nil || diagramStructure == nil || targetSystem == nil || partsNode == nil {
		return
	}

	key := partsTypePickerKey{
		diagram:         diagramStructure,
		enclosingPart:   enclosingPart,
		parentPartShape: parentPartShape,
	}

	eligibleSystems := eligiblePartTypeSystems(stager.stage, targetSystem)
	if len(eligibleSystems) == 0 {
		stager.setPartsTypePickerOpen(key, false)
		disabledBtn := &tree.Button{
			Name:            "Add Typed Part",
			Icon:            string(buttons.BUTTON_playlist_add),
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			ToolTipText:     "No eligible non-cyclic System available to type a Part",
			IsDisabled:      true,
		}
		partsNode.Buttons = append(partsNode.Buttons, disabledBtn)
		return
	}

	isOpen := stager.isPartsTypePickerOpen(key)

	toggleBtn := &tree.Button{
		Name:            "Add Typed Part",
		Icon:            string(buttons.BUTTON_playlist_add),
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
		ToolTipText:     fmt.Sprintf("Show %d system(s) to add a typed Part to %q", len(eligibleSystems), targetSystem.GetName()),
		OnClick: func() {
			nextOpen := !stager.isPartsTypePickerOpen(key)
			stager.setPartsTypePickerOpen(key, nextOpen)
			if nextOpen && partsExpandedBool != nil {
				*partsExpandedBool = true
			}
			stager.stage.Commit()
		},
	}
	if isOpen {
		toggleBtn.Name = "Hide System Types"
		toggleBtn.Icon = string(buttons.BUTTON_playlist_add_check)
		toggleBtn.ToolTipText = "Hide systems list"
	}
	partsNode.Buttons = append(partsNode.Buttons, toggleBtn)

	if !isOpen {
		return
	}

	partsNode.IsExpanded = true
	if partsExpandedBool != nil {
		*partsExpandedBool = true
	}

	pickerFolderNode := &tree.Node{
		Name:            "Add Part of Type",
		FontStyle:       tree.ITALIC,
		BackgroundColor: "#EEF4FB",
		IsExpanded:      true,
		IsNodeClickable: false,
		OnIsExpandedChange: func(expanded bool) {
			if !expanded {
				stager.setPartsTypePickerOpen(key, false)
				stager.stage.Commit()
			}
		},
	}
	closeBtn := &tree.Button{
		Name:            "Close Add Part of Type",
		Icon:            string(buttons.BUTTON_close),
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
		ToolTipText:     "Close systems list",
		OnClick: func() {
			stager.setPartsTypePickerOpen(key, false)
			stager.stage.Commit()
		},
	}
	pickerFolderNode.Buttons = append(pickerFolderNode.Buttons, closeBtn)

	systemToLib, _ := stager.buildSystemAndPartLibraryMaps()
	rootLib := stager.getRootLibrary()

	for _, cand := range eligibleSystems {
		candidateSystem := cand

		instantiateTypedPart := func(clientOnY float64) {
			newPart := (&Part{
				Name: candidateSystem.GetName(),
				Type: candidateSystem,
			}).Stage(stager.stage)
			newPart.SetIsInRenameMode(false)
			if owningLib := stager.findSystemLibrary(targetSystem); owningLib != nil {
				newPart.SetOwningLibrary(owningLib)
			}

			targetSystem.Parts = append(targetSystem.Parts, newPart)
			if partsExpandedBool != nil {
				*partsExpandedBool = true
			}
			stager.setPartsTypePickerOpen(key, false)

			var createdShape *PartShape
			canCreateShape := !isNested || parentPartShape != nil
			if canCreateShape {
				createdShape = createPartShapeInDiagram(
					stager,
					diagramStructure,
					newPart,
					parentPartShape,
					clientOnY,
				)
			}

			stager.stage.ComputeReverseMaps()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(newPart, GetPointerToGongstructName[*Part]())
			}
			if createdShape != nil {
				fillUpShapeAppearanceForm(stager, createdShape)
			} else {
				clearShapeAppearanceForm(stager)
			}

			stager.stage.Commit()
		}

		tooltip := fmt.Sprintf("Create a Part of type %q in %q and add it to diagram %q",
			candidateSystem.GetName(), targetSystem.GetName(), diagramStructure.GetName())
		if isNested && parentPartShape == nil {
			tooltip = fmt.Sprintf("Create a Part of type %q in %q",
				candidateSystem.GetName(), targetSystem.GetName())
		}
		if lib := systemToLib[candidateSystem]; lib != nil && lib != rootLib && lib.GetName() != "" {
			tooltip += fmt.Sprintf(" (from library %q)", lib.GetName())
		}

		sysNode := &tree.Node{
			Name:                 candidateSystem.GetName(),
			BackgroundColor:      "#F5F9FF",
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(buttons.BUTTON_widgets),
			HasToolTip:           true,
			ToolTipPosition:      tree.Right,
			ToolTipText:          tooltip,
			OnClick: func(frontNode *tree.Node) {
				var y float64
				if frontNode != nil {
					y = frontNode.ClientOnY
				}
				instantiateTypedPart(y)
			},
		}

		addTypedBtn := &tree.Button{
			Name:            "Add Part : " + candidateSystem.GetName(),
			Icon:            string(buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			ToolTipText:     tooltip,
		}
		addTypedBtn.OnClick = func() {
			instantiateTypedPart(addTypedBtn.ClientOnY)
		}
		sysNode.Buttons = append(sysNode.Buttons, addTypedBtn)

		pickerFolderNode.Children = append(pickerFolderNode.Children, sysNode)
	}

	// Prepend pickerFolderNode at index 0 so the system list appears directly below Parts
	partsNode.Children = append([]*tree.Node{pickerFolderNode}, partsNode.Children...)
}

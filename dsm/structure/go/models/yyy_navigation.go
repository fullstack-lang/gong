// generated code (do not edit)
package models

import (
	"fmt"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

// checkableNamedDiagramIF is the minimal interface implemented by every DSM diagram
// (including DSMs whose Diagram does not implement the full box-layout DiagramIF).
type checkableNamedDiagramIF interface {
	GetName() string
	GetIsChecked() bool
	SetIsChecked(bool)
}

// TreeRoleTarget describes an alternate tree location for an element that appears
// in multiple branches under the same diagram (e.g. a Task inside a TaskGroup or Resource).
type TreeRoleTarget struct {
	Role  string
	Label string
	Icon  string
}

type stagerNavigationState struct {
	highlightedElement      AbstractType
	highlightedAssociation  GongstructIF
	targetTreeRole          string
	currentBuildingTreeRole string
	focusTreePending        bool
	focusSVGPending         bool
}

var map_Stager_navState = make(map[*Stager]*stagerNavigationState)

func getStagerNavState(stager *Stager) *stagerNavigationState {
	stagerStateMutex.Lock()
	defer stagerStateMutex.Unlock()
	st, ok := map_Stager_navState[stager]
	if !ok {
		st = &stagerNavigationState{}
		map_Stager_navState[stager] = st
	}
	return st
}

func clearStagerNavigationHighlight(stager *Stager) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	if st, ok := map_Stager_navState[stager]; ok {
		st.highlightedElement = nil
		st.highlightedAssociation = nil
		st.targetTreeRole = ""
		st.focusTreePending = false
		st.focusSVGPending = false
	}
	stagerStateMutex.Unlock()
}

func setStagerTreeFocusTarget(stager *Stager, element AbstractType, assoc GongstructIF, role string) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	st, ok := map_Stager_navState[stager]
	if !ok {
		st = &stagerNavigationState{}
		map_Stager_navState[stager] = st
	}
	st.highlightedElement = element
	st.highlightedAssociation = assoc
	st.targetTreeRole = role
	st.focusTreePending = true
	st.focusSVGPending = false
	stagerStateMutex.Unlock()
}

func setStagerSVGFocusTarget(stager *Stager, element AbstractType, assoc GongstructIF) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	st, ok := map_Stager_navState[stager]
	if !ok {
		st = &stagerNavigationState{}
		map_Stager_navState[stager] = st
	}
	st.highlightedElement = element
	st.highlightedAssociation = assoc
	st.targetTreeRole = ""
	st.focusSVGPending = true
	st.focusTreePending = false
	stagerStateMutex.Unlock()
}

func setCurrentBuildingTreeRole(stager *Stager, role string) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	st, ok := map_Stager_navState[stager]
	if !ok {
		st = &stagerNavigationState{}
		map_Stager_navState[stager] = st
	}
	st.currentBuildingTreeRole = role
	stagerStateMutex.Unlock()
}

func getCurrentBuildingTreeRole(stager *Stager) string {
	if stager == nil {
		return ""
	}
	stagerStateMutex.Lock()
	defer stagerStateMutex.Unlock()
	if st, ok := map_Stager_navState[stager]; ok {
		return st.currentBuildingTreeRole
	}
	return ""
}

func refreshNavigationViews(stager *Stager) {
	if stager == nil {
		return
	}
	if s, ok := any(stager).(interface{ svg() }); ok {
		stager.ux_tree()
		s.svg()
		return
	}
	if rv, ok := any(stager).(interface{ RefreshViews() }); ok {
		rv.RefreshViews()
		return
	}
	stager.ux_tree()
}

func expandLibraryChainForDiagram(stager *Stager, diagram DiagramIF, element AbstractType) {
	if stager == nil {
		return
	}
	libraries := stager.stage.GetInstancesByOrder[*Library]()
	parentOf := make(map[*Library]*Library, len(libraries))
	for _, lib := range libraries {
		if lib.IsRootLibrary {
			lib.IsExpanded = true
		}
		for _, sub := range lib.SubLibraries {
			parentOf[sub] = lib
		}
	}

	expandLibAndAncestors := func(target *Library) {
		for cur := target; cur != nil; cur = parentOf[cur] {
			cur.IsExpanded = true
		}
	}

	if diagram != nil {
		if ownedDiag, ok := any(diagram).(LibraryOwnedType); ok {
			expandLibAndAncestors(ownedDiag.GetOwningLibrary())
		}
		if diagAT, ok := any(diagram).(AbstractType); ok {
			diagAT.SetIsExpanded(true)
		}
	}
	if element != nil {
		if ownedElem, ok := any(element).(LibraryOwnedType); ok {
			expandLibAndAncestors(ownedElem.GetOwningLibrary())
		}
	}
}

func revealElementInTreeFromDiagram(stager *Stager, diagram DiagramIF, element AbstractType, shape GongstructIF, role string) {
	if stager == nil || element == nil {
		return
	}
	expandLibraryChainForDiagram(stager, diagram, element)

	if diagram != nil {
		if revealer, ok := any(diagram).(interface {
			RevealElementInTree(stager *Stager, element AbstractType, role string)
		}); ok {
			revealer.RevealElementInTree(stager, element, role)
		}
	}

	setStagerTreeFocusTarget(stager, element, nil, role)

	if unwrapped, ok := GongUnwrapInterface(element); ok && stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(element, unwrapped.GongGetGongstructName())
	}
	if shape != nil {
		fillUpShapeAppearanceForm(stager, shape)
	} else {
		clearShapeAppearanceForm(stager)
	}

	stager.ux_tree()
}

func revealAssociationInTreeFromDiagram(stager *Stager, diagram DiagramIF, assocShape AssociationConcreteType) {
	if stager == nil || assocShape == nil {
		return
	}
	startElem := assocShape.GetAbstractStartElement()
	expandLibraryChainForDiagram(stager, diagram, startElem)

	if diagram != nil {
		if revealer, ok := any(diagram).(interface {
			RevealAssociationInTree(stager *Stager, assocShape AssociationConcreteType)
		}); ok {
			revealer.RevealAssociationInTree(stager, assocShape)
		} else if startElem != nil {
			if elemRevealer, ok := any(diagram).(interface {
				RevealElementInTree(stager *Stager, element AbstractType, role string)
			}); ok {
				elemRevealer.RevealElementInTree(stager, startElem, "")
			}
		}
	}

	setStagerTreeFocusTarget(stager, nil, assocShape, "assoc")

	if startElem != nil {
		if unwrapped, ok := GongUnwrapInterface(startElem); ok && stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(startElem, unwrapped.GongGetGongstructName())
		}
	}
	fillUpShapeAppearanceForm(stager, assocShape)

	stager.ux_tree()
}

func switchToDiagramAndLocateElement(stager *Stager, targetDiag checkableNamedDiagramIF, element AbstractType, shapeToUnhide RectShapeInterface) {
	if stager == nil || targetDiag == nil || element == nil {
		return
	}
	for _, inst := range stager.stage.GetInstances() {
		if d, ok := inst.(checkableNamedDiagramIF); ok {
			d.SetIsChecked(false)
		}
	}
	targetDiag.SetIsChecked(true)
	if shapeToUnhide != nil && shapeToUnhide.GetIsHidden() {
		shapeToUnhide.SetIsHidden(false)
	}

	setStagerSVGFocusTarget(stager, element, nil)

	if unwrapped, ok := GongUnwrapInterface(element); ok && stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(element, unwrapped.GongGetGongstructName())
	}
	stager.stage.Commit()
}

func locateElementOnCurrentDiagram(stager *Stager, element AbstractType, shape GongstructIF) {
	if stager == nil || element == nil {
		return
	}
	setStagerSVGFocusTarget(stager, element, nil)

	if unwrapped, ok := GongUnwrapInterface(element); ok && stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(element, unwrapped.GongGetGongstructName())
	}
	if shape != nil {
		fillUpShapeAppearanceForm(stager, shape)
	} else {
		clearShapeAppearanceForm(stager)
	}
	refreshNavigationViews(stager)
}

func locateAssociationOnDiagram(stager *Stager, diagram DiagramIF, assocShape GongstructIF, linkShape LinkShapeInterface, ownerElement AbstractType) {
	if stager == nil || assocShape == nil {
		return
	}
	needsCommit := false
	if diagram != nil && !diagram.GetIsChecked() {
		for _, inst := range stager.stage.GetInstances() {
			if d, ok := inst.(checkableNamedDiagramIF); ok {
				d.SetIsChecked(false)
			}
		}
		diagram.SetIsChecked(true)
		needsCommit = true
	}
	if linkShape != nil && linkShape.GetIsHidden() {
		linkShape.SetIsHidden(false)
		needsCommit = true
	}

	setStagerSVGFocusTarget(stager, nil, assocShape)

	if ownerElement != nil {
		if unwrapped, ok := GongUnwrapInterface(ownerElement); ok && stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(ownerElement, unwrapped.GongGetGongstructName())
		}
	}
	fillUpShapeAppearanceForm(stager, assocShape)

	if needsCommit {
		stager.stage.Commit()
	} else {
		refreshNavigationViews(stager)
	}
}

// attachRectNavigationAndContextMenu wires the Sonar Halo state (IsHighlighted / IsFocused)
// and RMB context menu ("Show in tree", optional secondary roles, and "Show in other diagram ▸")
// onto an svg.Rect representing abstractElement.
func attachRectNavigationAndContextMenu(
	stager *Stager,
	diagram DiagramIF,
	abstractElement AbstractType,
	shape GongstructIF,
	rect *svg.Rect,
) {
	if stager == nil || abstractElement == nil || rect == nil {
		return
	}

	stagerStateMutex.Lock()
	st := map_Stager_navState[stager]
	if st != nil && st.highlightedAssociation == nil && st.highlightedElement == abstractElement {
		rect.IsHighlighted = true
		if st.focusSVGPending {
			rect.IsFocused = true
			st.focusSVGPending = false
		}
	}
	stagerStateMutex.Unlock()

	showInTreeItem := &svg.MenuItem{
		Name: "Show in tree",
		Icon: string(buttons.BUTTON_account_tree),
		OnClick: func() {
			revealElementInTreeFromDiagram(stager, diagram, abstractElement, shape, "")
		},
	}
	rect.MenuItems = append(rect.MenuItems, showInTreeItem)

	if diagram != nil {
		if roleProvider, ok := any(diagram).(interface {
			SecondaryTreeRolesForElement(stager *Stager, element AbstractType) []TreeRoleTarget
		}); ok {
			secondaryRoles := roleProvider.SecondaryTreeRolesForElement(stager, abstractElement)
			if len(secondaryRoles) > 0 {
				rolesMenu := &svg.MenuItem{
					Name: "Show in tree as",
					Icon: string(buttons.BUTTON_list),
				}
				for _, rt := range secondaryRoles {
					roleCopy := rt
					icon := roleCopy.Icon
					if icon == "" {
						icon = string(buttons.BUTTON_account_tree)
					}
					rolesMenu.SubItems = append(rolesMenu.SubItems, &svg.MenuItem{
						Name: roleCopy.Label,
						Icon: icon,
						OnClick: func() {
							revealElementInTreeFromDiagram(stager, diagram, abstractElement, shape, roleCopy.Role)
						},
					})
				}
				rect.MenuItems = append(rect.MenuItems, rolesMenu)
			}
		}
	}

	var otherDiagrams []checkableNamedDiagramIF
	for _, diag := range stager.map_Element_Diagrams[abstractElement] {
		if any(diag) == any(diagram) {
			continue
		}
		if d, ok := any(diag).(checkableNamedDiagramIF); ok {
			otherDiagrams = append(otherDiagrams, d)
		}
	}
	if len(otherDiagrams) > 0 {
		otherMenu := &svg.MenuItem{
			Name: fmt.Sprintf("Show in other diagram (%d)", len(otherDiagrams)),
			Icon: string(buttons.BUTTON_schema),
		}
		for _, otherDiag := range otherDiagrams {
			targetDiag := otherDiag
			otherMenu.SubItems = append(otherMenu.SubItems, &svg.MenuItem{
				Name: targetDiag.GetName(),
				Icon: string(buttons.BUTTON_schema),
				OnClick: func() {
					switchToDiagramAndLocateElement(stager, targetDiag, abstractElement, nil)
				},
			})
		}
		rect.MenuItems = append(rect.MenuItems, otherMenu)
	}
}

// attachLinkNavigationAndContextMenu wires the Sonar Halo state and RMB context menu
// onto an svg.Link representing an AssociationConcreteType.
func attachLinkNavigationAndContextMenu(
	stager *Stager,
	diagram DiagramIF,
	assocShape AssociationConcreteType,
	link *svg.Link,
) {
	if stager == nil || assocShape == nil || link == nil {
		return
	}

	stagerStateMutex.Lock()
	st := map_Stager_navState[stager]
	if st != nil && st.highlightedAssociation != nil && any(st.highlightedAssociation) == any(assocShape) {
		link.IsHighlighted = true
		if st.focusSVGPending {
			link.IsFocused = true
			st.focusSVGPending = false
		}
	}
	stagerStateMutex.Unlock()

	link.MenuItems = append(link.MenuItems, &svg.MenuItem{
		Name: "Show link in tree",
		Icon: string(buttons.BUTTON_account_tree),
		OnClick: func() {
			revealAssociationInTreeFromDiagram(stager, diagram, assocShape)
		},
	})

	startElem := assocShape.GetAbstractStartElement()
	endElem := assocShape.GetAbstractEndElement()

	if startElem != nil {
		link.MenuItems = append(link.MenuItems, &svg.MenuItem{
			Name: fmt.Sprintf("Show %q in tree", startElem.GetName()),
			Icon: string(buttons.BUTTON_account_tree),
			OnClick: func() {
				revealElementInTreeFromDiagram(stager, diagram, startElem, nil, "")
			},
		})
	}
	if endElem != nil && any(endElem) != any(startElem) {
		link.MenuItems = append(link.MenuItems, &svg.MenuItem{
			Name: fmt.Sprintf("Show %q in tree", endElem.GetName()),
			Icon: string(buttons.BUTTON_account_tree),
			OnClick: func() {
				revealElementInTreeFromDiagram(stager, diagram, endElem, nil, "")
			},
		})
	}
	if startElem != nil {
		link.MenuItems = append(link.MenuItems, &svg.MenuItem{
			Name: fmt.Sprintf("Locate %q on diagram", startElem.GetName()),
			Icon: string(buttons.BUTTON_center_focus_strong),
			OnClick: func() {
				locateElementOnCurrentDiagram(stager, startElem, nil)
			},
		})
	}
	if endElem != nil && any(endElem) != any(startElem) {
		link.MenuItems = append(link.MenuItems, &svg.MenuItem{
			Name: fmt.Sprintf("Locate %q on diagram", endElem.GetName()),
			Icon: string(buttons.BUTTON_center_focus_strong),
			OnClick: func() {
				locateElementOnCurrentDiagram(stager, endElem, nil)
			},
		})
	}
}

// applyTreeNodeNavigationHighlight applies primary/secondary BackgroundColor and one-shot
// IsFocused scroll trigger on a tree.Node representing element under diagram with optional role.
func applyTreeNodeNavigationHighlight(
	stager *Stager,
	diagram DiagramIF,
	element AbstractType,
	role string,
	node *tree.Node,
) {
	if stager == nil || element == nil || node == nil {
		return
	}
	isActiveDiagram := diagram != nil && diagram.GetIsChecked()
	if !isActiveDiagram {
		return
	}

	stagerStateMutex.Lock()
	defer stagerStateMutex.Unlock()
	st := map_Stager_navState[stager]
	if st == nil || st.highlightedAssociation != nil || st.highlightedElement != element {
		return
	}

	if st.targetTreeRole == role {
		node.BackgroundColor = "#E3F2FD"
		if st.focusTreePending {
			node.IsFocused = true
			st.focusTreePending = false
		}
	} else {
		node.BackgroundColor = "#F3F8FE"
	}
}

// applyAssociationTreeNodeHighlight applies BackgroundColor and one-shot IsFocused scroll trigger
// on a tree.Node representing an association link shape under the active diagram.
func applyAssociationTreeNodeHighlight(
	stager *Stager,
	diagram DiagramIF,
	assocShape GongstructIF,
	node *tree.Node,
) {
	if stager == nil || assocShape == nil || node == nil {
		return
	}
	if diagram == nil || !diagram.GetIsChecked() {
		return
	}
	stagerStateMutex.Lock()
	defer stagerStateMutex.Unlock()
	st := map_Stager_navState[stager]
	if st == nil || st.highlightedAssociation == nil || any(st.highlightedAssociation) != any(assocShape) {
		return
	}
	if st.currentBuildingTreeRole == "" {
		node.BackgroundColor = "#E3F2FD"
		if st.focusTreePending {
			node.IsFocused = true
			st.focusTreePending = false
		}
	} else {
		node.BackgroundColor = "#F3F8FE"
	}
}

// prependMenuActionAfterRename inserts btn right after "Rename"/"Cancel rename" if present,
// or at index 0 otherwise, keeping EnsureRenameIsFirst invariant intact.
func insertMenuButtonNearTop(node *tree.Node, btn *tree.Button) {
	if node == nil || btn == nil {
		return
	}
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}
	if len(node.Menu.Buttons) > 0 &&
		(node.Menu.Buttons[0].Name == "Rename" || node.Menu.Buttons[0].Name == "Cancel rename") {
		rest := append([]*tree.Button{btn}, node.Menu.Buttons[1:]...)
		node.Menu.Buttons = append([]*tree.Button{node.Menu.Buttons[0]}, rest...)
		return
	}
	node.Menu.Buttons = append([]*tree.Button{btn}, node.Menu.Buttons...)
}

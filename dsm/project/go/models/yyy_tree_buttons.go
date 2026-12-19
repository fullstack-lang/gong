// generated code (do not edit)
package models

import (
	"encoding/base64"
	"fmt"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

// This file contains the implementation of the "add item" button for tree nodes.
// The main function is addAddItemButton, which is a highly generic function that can be used
// to add any type of item (e.g. Product, Task, Note) to any type of parent item (e.g. Product, Task, Participant).
// It also supports the automatic creation of the corresponding shape on the diagram and an association link to the parent shape.
//
// The implementation relies heavily on Go's generics to achieve maximum reusability and type safety.
// The configuration structs (ItemButtonConfiguration, ItemAndShapeButtonConfiguration, ItemShapeAndLinkButtonConfiguration)
// allow for flexible customization of the button's behavior and the associated diagram updates.
//
// implement is currently quite verbose but go langauages changes will significantly reduce this verbosity:
// https://github.com/golang/go/issues/61731, proposal, spec: support type inference on generic structs
// https://github.com/golang/go/issues/9859 , spec: direct reference to embedded fields in struct literals (in go 1.27)
// https://github.com/golang/go/issues/12854, spec: type inferred composite literals
type itemAdderCallback[PT AbstractType] struct {
	createdItem    PT
	OnBeforeCommit func()
	button         *tree.Button
}

type parentNodeExpansionType string

const (
	parentNodeExpansionTypeNone           parentNodeExpansionType = "parentNodeExpansionTypeNone"
	parentNodeExpansionTypeByBooleanValue parentNodeExpansionType = "parentNodeExpansionTypeByBooleanValue"
	parentNodeExpansionTypeBySlice        parentNodeExpansionType = "parentNodeExpansionTypeBySlice"
)

// ---------------------------------------------------------
// 1. BASE CONFIGURATION (Abstract elements only)
// ---------------------------------------------------------

type ItemButtonConfiguration[
	AT Gongstruct, PAT interface {
		*AT
		AbstractType
	},
	ParentAT Gongstruct, PParentAT interface {
		*ParentAT
		AbstractType
	},
] struct {
	parentNode                         *tree.Node
	sliceForNewAddedItem               *[]PAT
	isParentNodeExpandedByAddOperation bool
	parentNodeExpansionType            parentNodeExpansionType
	parentNodeExpansionBooleanValue    *bool
	parentNodeExpansionSliceEncoding   *[]PParentAT
	parentElement                      PParentAT
	IsButtonInMenu                     bool
}

// ---------------------------------------------------------
// 2. MIDDLE CONFIGURATION (Abstract + Shape)
// ---------------------------------------------------------

type ItemAndShapeButtonConfiguration[
	AT Gongstruct, PAT interface {
		*AT
		AbstractType
	},
	ParentAT Gongstruct, PParentAT interface {
		*ParentAT
		AbstractType
	},
	CT Gongstruct, PCT interface {
		*CT
		RectShapeInterface
		ConcreteType
	},
] struct {
	ItemButtonConfiguration[AT, PAT, ParentAT, PParentAT]

	receivingDiagram      DiagramIF
	sliceForNewAddedShape *[]PCT
}

// ---------------------------------------------------------
// 3. COMPLEX CONFIGURATION (Abstract + Shape + Link)
// ---------------------------------------------------------

type ItemShapeAndLinkButtonConfiguration[
	AT Gongstruct, PAT interface {
		*AT
		AbstractType
	},
	ParentAT Gongstruct, PParentAT interface {
		*ParentAT
		AbstractType
	},
	CT Gongstruct, PCT interface {
		*CT
		RectShapeInterface
		ConcreteType
	},
	ACT Gongstruct, PACT interface {
		*ACT
		LinkShapeInterface
		AssociationConcreteType
	},
] struct {
	ItemAndShapeButtonConfiguration[AT, PAT, ParentAT, PParentAT, CT, PCT]

	sliceForNewCompositionShapes *[]PACT
}

// ---------------------------------------------------------
// 4. SHARED CORE LOGIC
// ---------------------------------------------------------

// processAbstractItemAddition handles the item creation, form updates,
// and tree expansion logic shared by the button types.
func processAbstractItemAddition[
	AT Gongstruct, PAT interface {
		*AT
		AbstractType
	},
	ParentAT Gongstruct, PParentAT interface {
		*ParentAT
		AbstractType
	},
](
	stager *Stager,
	conf ItemButtonConfiguration[AT, PAT, ParentAT, PParentAT],
	callbacks *itemAdderCallback[PAT],
) PAT {
	newAbstractElement := PAT(new(AT))
	callbacks.createdItem = newAbstractElement
	newAbstractElement.SetName("New" + GetGongstructNameFromPointer(newAbstractElement))
	newAbstractElement.SetName("") // easier to rename an item when its name is empty
	newAbstractElement.SetIsInRenameMode(true)
	newAbstractElement.StageVoid(stager.stage)
	*conf.sliceForNewAddedItem = append(*conf.sliceForNewAddedItem, newAbstractElement)
	stager.stage.ComputeReverseMaps() // this is important, otherwise, the form is not correctly initialized

	if stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(newAbstractElement, GetPointerToGongstructName[PAT]())
	}

	// add the parent item to the list of items whose node is expanded
	if conf.isParentNodeExpandedByAddOperation {
		conf.parentNode.IsExpanded = true
		switch conf.parentNodeExpansionType {
		case parentNodeExpansionTypeBySlice:
			if conf.parentNodeExpansionSliceEncoding != nil && conf.parentElement != nil &&
				!slices.Contains(*conf.parentNodeExpansionSliceEncoding, conf.parentElement) {
				*conf.parentNodeExpansionSliceEncoding = append(*conf.parentNodeExpansionSliceEncoding, conf.parentElement)
			}
		case parentNodeExpansionTypeByBooleanValue:
			*conf.parentNodeExpansionBooleanValue = true
		}
	}
	return newAbstractElement
}

// ---------------------------------------------------------
// 5. FUNCTIONS
// ---------------------------------------------------------

// addCreateItemButton appends an "add" button to the given tree node.
// This button instantiates a new abstract element of type PT.
func addCreateItemButton[
	PAT interface {
		*AT
		AbstractType
	},
	AT Gongstruct,
	ParentAT Gongstruct,
	PParentAT interface {
		*ParentAT
		AbstractType
	},
](
	stager *Stager,
	conf ItemButtonConfiguration[AT, PAT, ParentAT, PParentAT],
) (callbacks *itemAdderCallback[PAT]) {
	callbacks = &itemAdderCallback[PAT]{}

	var dummyItem PAT
	addButton := &tree.Button{
		Name: "Add " + GetGongstructNameFromPointer(dummyItem),
		Icon: string(buttons.BUTTON_add),
		ToolTipText: "Add a " + GetGongstructNameFromPointer(dummyItem) + " to \"" +
			conf.parentNode.Name + "\"",
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
	}
	callbacks.button = addButton
	if conf.IsButtonInMenu {
		if conf.parentNode.Menu == nil {
			conf.parentNode.Menu = &tree.Menu{Name: "Add"}
		}
		conf.parentNode.Menu.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Menu.Buttons...)
	} else {
		conf.parentNode.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Buttons...)
	}

	addButton.OnClick = func() {
		processAbstractItemAddition(stager, conf, callbacks)

		if callbacks.OnBeforeCommit != nil {
			callbacks.OnBeforeCommit()
		}
		stager.stage.Commit()
	}
	return
}

// addCreateItemAndShapeButton appends an "add" button to the given tree node.
// This button instantiates a new abstract element and its visual shape.
func addCreateItemAndShapeButton[
	PAT interface {
		*AT
		AbstractType
	},
	AT Gongstruct,
	ParentAT Gongstruct,
	PParentAT interface {
		*ParentAT
		AbstractType
	},
	CT Gongstruct,
	PCT interface {
		*CT
		RectShapeInterface
		ConcreteType
	},
](
	stager *Stager,
	conf ItemAndShapeButtonConfiguration[AT, PAT, ParentAT, PParentAT, CT, PCT],
) (callbacks *itemAdderCallback[PAT]) {
	callbacks = &itemAdderCallback[PAT]{}

	var dummyItem PAT
	addButton := &tree.Button{
		Name: "Add " + GetGongstructNameFromPointer(dummyItem),
		Icon: string(buttons.BUTTON_add),
		ToolTipText: "Add a " + GetGongstructNameFromPointer(dummyItem) + " to \"" +
			conf.parentNode.Name + "\"",
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
	}
	callbacks.button = addButton
	if conf.IsButtonInMenu {
		if conf.parentNode.Menu == nil {
			conf.parentNode.Menu = &tree.Menu{Name: "Add"}
		}
		conf.parentNode.Menu.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Menu.Buttons...)
	} else {
		conf.parentNode.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Buttons...)
	}

	addButton.OnClick = func() {
		newAbstractElement := processAbstractItemAddition(stager, conf.ItemButtonConfiguration, callbacks)

		if conf.receivingDiagram != nil && conf.sliceForNewAddedShape != nil {
			newShapeToDiagram(newAbstractElement, conf.receivingDiagram, conf.sliceForNewAddedShape, stager, addButton.ClientOnY)

			if conf.receivingDiagram.GetIsInAutoLayoutMode() {
				if autoLayouter, ok := conf.receivingDiagram.(interface{ Layout(stager *Stager) }); ok {
					autoLayouter.Layout(stager)
				}
			}
		}

		if callbacks.OnBeforeCommit != nil {
			callbacks.OnBeforeCommit()
		}
		stager.stage.Commit()
	}
	return
}

// addCreateItemShapeAndLinkButton appends an "add" button to the given tree node.
// This button instantiates a new abstract element, its visual shape, and an association link.
func addCreateItemShapeAndLinkButton[
	PAT interface {
		*AT
		AbstractType
	},
	AT Gongstruct,
	ParentAT Gongstruct,
	PParentAT interface {
		*ParentAT
		AbstractType
	},
	CT Gongstruct,
	PCT interface {
		*CT
		RectShapeInterface
		ConcreteType
		LayoutConcreteType
	},
	ACT Gongstruct,
	PACT interface {
		*ACT
		LinkShapeInterface
		AssociationConcreteType
	},
](
	stager *Stager,
	conf ItemShapeAndLinkButtonConfiguration[AT, PAT, ParentAT, PParentAT, CT, PCT, ACT, PACT],
) (callbacks *itemAdderCallback[PAT]) {
	callbacks = &itemAdderCallback[PAT]{}

	var dummyItem PAT
	addButton := &tree.Button{
		Name: "Add " + GetGongstructNameFromPointer(dummyItem),
		Icon: string(buttons.BUTTON_add),
		ToolTipText: "Add a " + GetGongstructNameFromPointer(dummyItem) + " to \"" +
			conf.parentNode.Name + "\"",
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
	}
	callbacks.button = addButton
	if conf.IsButtonInMenu {
		if conf.parentNode.Menu == nil {
			conf.parentNode.Menu = &tree.Menu{Name: "Add"}
		}
		conf.parentNode.Menu.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Menu.Buttons...)
	} else {
		conf.parentNode.Buttons = append([]*tree.Button{addButton}, conf.parentNode.Buttons...)
	}

	addButton.OnClick = func() {
		newAbstractElement := processAbstractItemAddition(stager, conf.ItemButtonConfiguration, callbacks)

		if conf.receivingDiagram != nil && conf.sliceForNewAddedShape != nil {
			newShape := newShapeToDiagram(newAbstractElement, conf.receivingDiagram, conf.sliceForNewAddedShape, stager, addButton.ClientOnY)

			var parentShape PCT
			if conf.parentElement != nil {
				for _, parentShape_ := range *conf.sliceForNewAddedShape {
					if parentShape_.GetAbstractElement() == conf.parentElement {
						parentShape = parentShape_
						break
					}
				}
			}
			if parentShape != nil && conf.parentElement != nil && conf.sliceForNewCompositionShapes != nil {
				addAssociationShapeToDiagram(stager, conf.parentElement, newAbstractElement, conf.sliceForNewCompositionShapes)

				if conf.receivingDiagram.GetIsInAutoLayoutMode() {
					if autoLayouter, ok := conf.receivingDiagram.(interface{ Layout(stager *Stager) }); ok {
						autoLayouter.Layout(stager)
					}
				} else {
					if GetConcreteLayoutDirection(parentShape) == Horizontal {
						newShape.SetX(parentShape.GetX() + parentShape.GetWidth()/2.0 + 50.0)
						newShape.SetY(parentShape.GetY() + parentShape.GetHeight() + 50.0 + float64(len(*conf.sliceForNewAddedItem)-1)*parentShape.GetHeight()*1.2)

						if len(*conf.sliceForNewCompositionShapes) > 0 {
							newCompositionShape := (*conf.sliceForNewCompositionShapes)[len(*conf.sliceForNewCompositionShapes)-1]
							newCompositionShape.SetStartOrientation(ORIENTATION_VERTICAL)
							newCompositionShape.SetEndOrientation(ORIENTATION_HORIZONTAL)
							newCompositionShape.SetCornerOffsetRatio(1.5)
						}
					} else {
						newShape.SetX(parentShape.GetX() + float64(len(*conf.sliceForNewAddedItem)-1)*parentShape.GetWidth()*1.2)
						newShape.SetY(parentShape.GetY() + parentShape.GetHeight()*2.0)

						if len(*conf.sliceForNewCompositionShapes) > 0 {
							newCompositionShape := (*conf.sliceForNewCompositionShapes)[len(*conf.sliceForNewCompositionShapes)-1]
							newCompositionShape.SetStartOrientation(ORIENTATION_VERTICAL)
							newCompositionShape.SetEndOrientation(ORIENTATION_VERTICAL)
							ratio := (newShape.GetY() - parentShape.GetY()) / parentShape.GetHeight()
							newCompositionShape.SetCornerOffsetRatio((ratio-1.0)/2.0 + 1.0)
						}
					}
				}
			} else if conf.receivingDiagram.GetIsInAutoLayoutMode() {
				if autoLayouter, ok := conf.receivingDiagram.(interface{ Layout(stager *Stager) }); ok {
					autoLayouter.Layout(stager)
				}
			}
		}

		if callbacks.OnBeforeCommit != nil {
			callbacks.OnBeforeCommit()
		}
		stager.stage.Commit()
	}
	return
}

// EnsureRenameIsFirst moves the "Rename" or "Cancel rename" button to index 0 of node.Menu.Buttons if present
func EnsureRenameIsFirst(node *tree.Node) {
	if node == nil || node.Menu == nil || len(node.Menu.Buttons) <= 1 {
		return
	}
	for i, b := range node.Menu.Buttons {
		if b.Name == "Rename" || b.Name == "Cancel rename" {
			if i > 0 {
				renameBtn := node.Menu.Buttons[i]
				node.Menu.Buttons = append(node.Menu.Buttons[:i], node.Menu.Buttons[i+1:]...)
				node.Menu.Buttons = append([]*tree.Button{renameBtn}, node.Menu.Buttons...)
			}
			break
		}
	}
}

// EnsureRenameIsFirstOnTree walks all nodes in treeInstance and ensures Rename is first in Menu.Buttons
func EnsureRenameIsFirstOnTree(treeInstance *tree.Tree) {
	if treeInstance == nil {
		return
	}
	var walk func(node *tree.Node)
	walk = func(node *tree.Node) {
		EnsureRenameIsFirst(node)
		for _, child := range node.Children {
			walk(child)
		}
	}
	for _, rootNode := range treeInstance.RootNodes {
		walk(rootNode)
	}
}

func addRenameButton[T AbstractType](at T, node *tree.Node, stager *Stager) {
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}
	if !at.GetIsInRenameMode() {
		node.Menu.Buttons = append(node.Menu.Buttons,
			&tree.Button{
				Name: "Rename",
				Icon: string(buttons.BUTTON_edit_note),
				OnClick: func() {
					at.SetIsInRenameMode(true)
					stager.stage.Commit()
				},
				HasToolTip:      true,
				ToolTipText:     "Rename the " + GetGongstructNameFromPointer(at),
				ToolTipPosition: tree.Above,
			})
	} else {
		node.Menu.Buttons = append(node.Menu.Buttons,
			&tree.Button{
				Name: "Cancel rename",
				Icon: string(buttons.BUTTON_edit_off),
				OnClick: func() {
					at.SetIsInRenameMode(false)
					stager.stage.Commit()
				},
				HasToolTip:      true,
				ToolTipText:     "Cancel renaming",
				ToolTipPosition: tree.Above,
			})
	}

	EnsureRenameIsFirst(node)

	if library, ok := any(at).(*Library); ok && library.IsRootLibrary {
		addResetButton(library, node, stager)
	}
}

func addResetButton(library *Library, node *tree.Node, stager *Stager) {
	if !library.IsRootLibrary {
		return
	}
	for _, b := range node.Buttons {
		if b.Name == "Reset" {
			return
		}
	}
	if node.Menu != nil {
		for _, b := range node.Menu.Buttons {
			if b.Name == "Reset" {
				return
			}
		}
	}

	resetButton := &tree.Button{
		Name:            "Reset",
		Icon:            string(buttons.BUTTON_restart_alt),
		HasToolTip:      true,
		ToolTipText:     "Reset library to start anew",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			stager.stage.Reset()
			stager.enforceThereIsARootLibrary()
			if root := stager.getRootLibrary(); root != nil {
				root.IsExpanded = true
			}
			stagerStateMutex.Lock()
			map_Stager_resetOnNextCommit[stager] = true
			stagerStateMutex.Unlock()
			stager.stage.Commit()
		},
	}
	node.Buttons = append(node.Buttons, resetButton)
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}
	node.Menu.Buttons = append(node.Menu.Buttons, resetButton)
}

// ---------------------------------------------------------
// 1. BASE CONFIGURATION (Abstract elements only)
// ---------------------------------------------------------

type TreeNodeConfiguration[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	},
] struct {
	diagram                     DiagramType
	parentNode                  *tree.Node
	element                     AT
	parentElement               AT
	elementsWhoseNodeIsExpanded *[]AT
}

// ---------------------------------------------------------
// 2. MIDDLE CONFIGURATION (Abstract + Shape)
// ---------------------------------------------------------

type TreeNodeAndShapeConfiguration[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	},
] struct {
	TreeNodeConfiguration[AT, AT_, DiagramType]
	shapes    *[]CT
	shapesMap map[AT]CT
}

// ---------------------------------------------------------
// 3. COMPLEX CONFIGURATION (Abstract + Shape + Link)
// ---------------------------------------------------------

type TreeNodeShapeAndLinkConfiguration[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	},
] struct {
	TreeNodeAndShapeConfiguration[AT, AT_, CT, CT_, DiagramType]
	map_Element_CompositionShape map[AT]ACT
	compositionShapes            *[]ACT
}

// ---------------------------------------------------------
// 4. CONFIGURATION WITHOUT LINK
// ---------------------------------------------------------

type TreeNodeAndShapeConfigurationWithoutLink[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	ParentAT interface {
		*ParentAT_
		AbstractType
	},
	ParentAT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	},
] struct {
	diagram                     DiagramType
	parentNode                  *tree.Node
	element                     AT
	parentElement               ParentAT
	elementsWhoseNodeIsExpanded *[]AT
	shapes                      *[]CT
	shapesMap                   map[AT]CT
}

func createBaseNode[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	}](
	stager *Stager,
	diagram DiagramType,
	element AT,
	parentNode *tree.Node,
	elementsWhoseNodeIsExpanded *[]AT,
	shapesMap map[AT]CT,
) *tree.Node {
	stage := stager.stage
	node := &tree.Node{
		Name: element.GetName(),

		IsExpanded: slices.Contains(*elementsWhoseNodeIsExpanded, element),

		HasCheckboxButton:  true,
		IsCheckboxDisabled: !diagram.GetIsChecked(),

		CheckboxHasToolTip:      true,
		CheckboxToolTipPosition: tree.Above,
		CheckboxToolTipText:     "Add " + GetGongstructNameFromPointer(element) + " to diagram",

		IsNodeClickable: true,

		IsInEditMode: element.GetIsInRenameMode(),
	}
	if diagram.GetIsShowPrefix() {
		node.IsWithPrefix = true
		node.Prefix = element.GetComputedPrefix()
	}
	parentNode.Children = append(parentNode.Children, node)

	// if the element is not in rename mode, then we can add a button to enter rename mode
	addRenameButton(element, node, stager)

	applyTreeNodeNavigationHighlight(stager, diagram, element, getCurrentBuildingTreeRole(stager), node)

	// if the element is in the diagram, then we can add a button to remove it from the diagram
	shape, isElementInDiagram := shapesMap[element]
	if isElementInDiagram {
		node.IsChecked = true
		visibilityButton := &tree.Button{
			Name:            "Hide",
			Icon:            string(buttons.BUTTON_visibility_off),
			ToolTipText:     "Hide from diagram",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				shape.SetIsHidden(!shape.GetIsHidden())
				stage.Commit()
			},
		}
		if shape.GetIsHidden() {
			visibilityButton.Icon = string(buttons.BUTTON_visibility)
			visibilityButton.Name = "Show"
			visibilityButton.ToolTipText = "Show on diagram"
		}
		node.Buttons = append(node.Buttons, visibilityButton)
	}

	// add a button to have the list of other diagrams where the element is present
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}

	diagrams := stager.map_Element_Diagrams[any(element).(AbstractType)]
	var otherDiagrams []checkableNamedDiagramIF
	for _, diag := range diagrams {
		if any(diag) == any(diagram) {
			continue
		}
		if d, ok := any(diag).(checkableNamedDiagramIF); ok {
			otherDiagrams = append(otherDiagrams, d)
		}
	}

	if len(otherDiagrams) > 0 {
		locateOtherBtn := &tree.Button{
			Name:            fmt.Sprintf("Locate in other diagram (%d)", len(otherDiagrams)),
			Icon:            string(buttons.BUTTON_schema),
			HasToolTip:      true,
			ToolTipText:     "Switch to another diagram and highlight \"" + element.GetName() + "\"",
			ToolTipPosition: tree.Right,
		}
		for _, otherDiag := range otherDiagrams {
			targetDiag := otherDiag
			locateOtherBtn.SubButtons = append(locateOtherBtn.SubButtons, &tree.Button{
				Name: targetDiag.GetName(),
				Icon: string(buttons.BUTTON_schema),
				OnClick: func() {
					switchToDiagramAndLocateElement(stager, targetDiag, element, nil)
				},
			})
		}
		insertMenuButtonNearTop(node, locateOtherBtn)
	}

	if isElementInDiagram {
		canLocate := true
		disabledReason := ""
		if checker, ok := any(diagram).(interface {
			CanLocateElementOnDiagram(element AbstractType) (bool, string)
		}); ok {
			canLocate, disabledReason = checker.CanLocateElementOnDiagram(element)
		}

		if diagram.GetIsChecked() && !shape.GetIsHidden() {
			locateBtn := &tree.Button{
				Name:            "Locate on diagram",
				Icon:            string(buttons.BUTTON_center_focus_strong),
				HasToolTip:      true,
				ToolTipText:     "Pan to and highlight \"" + element.GetName() + "\" on diagram",
				ToolTipPosition: tree.Right,
				IsDisabled:      !canLocate,
				OnClick: func() {
					locateElementOnCurrentDiagram(stager, element, shape)
				},
			}
			if !canLocate && disabledReason != "" {
				locateBtn.ToolTipText = disabledReason
			}
			insertMenuButtonNearTop(node, locateBtn)
		} else if diagram.GetIsChecked() && shape.GetIsHidden() {
			unhideAndLocateBtn := &tree.Button{
				Name:            "Unhide & locate on diagram",
				Icon:            string(buttons.BUTTON_visibility),
				HasToolTip:      true,
				ToolTipText:     "Show \"" + element.GetName() + "\" on diagram and highlight it",
				ToolTipPosition: tree.Right,
				OnClick: func() {
					shape.SetIsHidden(false)
					setStagerSVGFocusTarget(stager, element, nil)
					if stager.probeForm != nil {
						stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[AT]())
					}
					fillUpShapeAppearanceForm(stager, shape)
					stage.Commit()
				},
			}
			insertMenuButtonNearTop(node, unhideAndLocateBtn)
		} else {
			switchAndLocateBtn := &tree.Button{
				Name:            "Locate on diagram \"" + diagram.GetName() + "\"",
				Icon:            string(buttons.BUTTON_center_focus_strong),
				HasToolTip:      true,
				ToolTipText:     "Activate diagram \"" + diagram.GetName() + "\" and highlight \"" + element.GetName() + "\"",
				ToolTipPosition: tree.Right,
				OnClick: func() {
					switchToDiagramAndLocateElement(stager, diagram, element, shape)
				},
			}
			insertMenuButtonNearTop(node, switchAndLocateBtn)
		}
	} else if diagram.GetIsChecked() {
		addAndLocateBtn := &tree.Button{
			Name:            "Add & locate on diagram",
			Icon:            string(buttons.BUTTON_add_location_alt),
			HasToolTip:      true,
			ToolTipText:     "Add \"" + element.GetName() + "\" to diagram and highlight it",
			ToolTipPosition: tree.Right,
			OnClick: func() {
				setStagerSVGFocusTarget(stager, element, nil)
				if node.OnIsCheckedChanged != nil {
					node.OnIsCheckedChanged(true)
				}
			},
		}
		insertMenuButtonNearTop(node, addAndLocateBtn)
	}

	addAllChildrenButton := &tree.Button{
		Name:            "Add item & all children to diagram",
		Icon:            string(buttons.BUTTON_add_circle),
		ToolTipText:     "Add element and all children to diagram",
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
		OnClick: func() {
			// Suspend callbacks to avoid multiple commits to the UI
			tmp1 := stager.stage.OnInitCommitFromBackCallback
			tmp2 := stager.stage.GetBeforeCommitHooks()
			tmp3 := stager.stage.GetAfterCommitHooks()
			stager.stage.OnInitCommitFromBackCallback = nil
			stager.stage.ClearBeforeCommitHooks()
			stager.stage.ClearAfterCommitHooks()

			var toggleNodeAndChildren func(n *tree.Node, isChecked bool)
			toggleNodeAndChildren = func(n *tree.Node, isChecked bool) {
				if n.HasCheckboxButton && n.IsChecked != isChecked {
					frontNode := *n
					frontNode.IsChecked = isChecked
					if n.OnIsCheckedChanged != nil {
						n.OnIsCheckedChanged(isChecked)
					}
				}
				for _, child := range n.Children {
					toggleNodeAndChildren(child, isChecked)
				}
			}
			toggleNodeAndChildren(node, true)

			// Restore callbacks and perform final commit
			stager.stage.OnInitCommitFromBackCallback = tmp1
			stager.stage.SetBeforeCommitHooks(tmp2)
			stager.stage.SetAfterCommitHooks(tmp3)
			stager.stage.Commit()
		},
	}

	removeAllChildrenButton := &tree.Button{
		Name:            "Remove item & all children from diagram",
		Icon:            string(buttons.BUTTON_remove_circle),
		ToolTipText:     "Remove element and all children from diagram",
		HasToolTip:      true,
		ToolTipPosition: tree.Right,
		OnClick: func() {
			// Suspend callbacks to avoid multiple commits to the UI
			tmp1 := stager.stage.OnInitCommitFromBackCallback
			tmp2 := stager.stage.GetBeforeCommitHooks()
			tmp3 := stager.stage.GetAfterCommitHooks()
			stager.stage.OnInitCommitFromBackCallback = nil
			stager.stage.ClearBeforeCommitHooks()
			stager.stage.ClearAfterCommitHooks()

			var toggleNodeAndChildren func(n *tree.Node, isChecked bool)
			toggleNodeAndChildren = func(n *tree.Node, isChecked bool) {
				if n.HasCheckboxButton && n.IsChecked != isChecked {
					frontNode := *n
					frontNode.IsChecked = isChecked
					if n.OnIsCheckedChanged != nil {
						n.OnIsCheckedChanged(isChecked)
					}
				}
				for _, child := range n.Children {
					toggleNodeAndChildren(child, isChecked)
				}
			}
			toggleNodeAndChildren(node, false)

			// Restore callbacks and perform final commit
			stager.stage.OnInitCommitFromBackCallback = tmp1
			stager.stage.SetBeforeCommitHooks(tmp2)
			stager.stage.SetAfterCommitHooks(tmp3)
			stager.stage.Commit()
		},
	}

	node.Menu.Buttons = append(node.Menu.Buttons, addAllChildrenButton, removeAllChildrenButton)

	if len(diagrams) > 1 {
		if diagram.GetDiagramListElement() == any(element).(AbstractType) {
			node.IsExpanded = true
			diagramsButton := &tree.Button{
				Name:            "Hide diagrams",
				Icon:            string(buttons.BUTTON_list),
				ToolTipText:     "List of other " + fmt.Sprint(len(diagrams)-1) + " diagrams where element is present",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					diagram.SetDiagramListElement(nil)
					stage.Commit()
				},
			}
			if node.Menu == nil {
				node.Menu = &tree.Menu{Name: "Menu"}
			}
			node.Menu.Buttons = append(node.Menu.Buttons, diagramsButton)

			for _, diag := range diagrams {
				if any(diag) == any(diagram) {
					continue
				}
				targetDiag := diag
				diagramNode := &tree.Node{
					Name:                 targetDiag.GetName(),
					ToolTipText:          "Go to diagram \"" + targetDiag.GetName() + "\"",
					HasToolTip:           true,
					ToolTipPosition:      tree.Right,
					IsNodeClickable:      true,
					IsWithPreceedingIcon: true,
					PreceedingIcon:       string(buttons.BUTTON_schema),
					OnClick: func(frontNode *tree.Node) {
						for diagram_ := range *stager.stage.GetInstancesSet[DiagramType]() {
							diagram_.SetIsChecked(false)
						}
						targetDiag.SetIsChecked(true)
						diagram.SetDiagramListElement(nil)
						setStagerSVGFocusTarget(stager, element, nil)
						stage.Commit()
					},
				}
				node.Children = append(node.Children, diagramNode)
			}
		} else {
			if node.Menu == nil {
				node.Menu = &tree.Menu{Name: "Menu"}
			}
			node.Menu.Buttons = append(node.Menu.Buttons,
				&tree.Button{
					Name:            "Show diagrams",
					Icon:            string(buttons.BUTTON_list),
					ToolTipText:     "Show list of other diagrams where \"" + element.GetName() + "\" is present",
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
					OnClick: func() {
						diagram.SetDiagramListElement(any(element).(AbstractType))
						stage.Commit()
					},
				})
		}
	}

	return node
}

func addNodeToTree[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	ACT interface {
		*ACT_
		LinkShapeInterface
		AssociationConcreteType
	},
	ACT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	}](
	stager *Stager,
	conf TreeNodeShapeAndLinkConfiguration[AT, AT_, CT, CT_, ACT, ACT_, DiagramType],
) *tree.Node {
	stage := stager.stage
	node := createBaseNode(
		stager,
		conf.diagram,
		conf.element,
		conf.parentNode,
		conf.elementsWhoseNodeIsExpanded,
		conf.shapesMap,
	)

	_, isParentInDiagram := conf.shapesMap[conf.parentElement]
	_, isChildInDiagram := conf.shapesMap[conf.element]
	var compositionShape ACT
	compositionShape, _ = conf.map_Element_CompositionShape[conf.element]

	// if the parent element is in the diagram and the child element is in the diagram,
	// then we can add a checkbox to add/remove the link between the parent and child element to/from the diagram
	if conf.parentElement != nil && isParentInDiagram && isChildInDiagram {
		var toggleLinkButton *tree.Button
		if _, ok := conf.map_Element_CompositionShape[conf.element]; ok {
			node.IsSecondCheckboxChecked = true
			toggleLinkButton = &tree.Button{
				Name:            "Remove link shape",
				Icon:            string(buttons.BUTTON_link_off),
				ToolTipText:     "Remove link shape \"" + conf.parentElement.GetName() + "\" to \"" + conf.element.GetName() + "\" to diagram",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					frontNode := *node
					frontNode.IsSecondCheckboxChecked = false
					if node.OnIsSecondCheckboxCheckedChanged != nil {
						node.OnIsSecondCheckboxCheckedChanged(frontNode.IsSecondCheckboxChecked)
					}
				},
			}
		} else {
			toggleLinkButton = &tree.Button{
				Name:            "Add link shape",
				Icon:            string(buttons.BUTTON_link),
				ToolTipText:     "Add link shape \"" + conf.parentElement.GetName() + "\" to \"" + conf.element.GetName() + "\" to diagram",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					frontNode := *node
					frontNode.IsSecondCheckboxChecked = true
					if node.OnIsSecondCheckboxCheckedChanged != nil {
						node.OnIsSecondCheckboxCheckedChanged(frontNode.IsSecondCheckboxChecked)
					}
				},
			}
		}
		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		node.Menu.Buttons = append(node.Menu.Buttons, toggleLinkButton)

		if compositionShape != nil {
			showHideCompositionButton := &tree.Button{
				Name:            "Hide link",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					compositionShape.SetIsHidden(!compositionShape.GetIsHidden())
					stage.Commit()
				},
			}

			if compositionShape.GetIsHidden() {
				_ = compositionShape
				showHideCompositionButton.Name = "Show link"
				showHideCompositionButton.Icon = string(buttons.BUTTON_visibility)
				showHideCompositionButton.ToolTipText = "Show link from \"" + conf.parentElement.GetName() +
					"\" to \"" + conf.element.GetName() + "\""
			} else {
				showHideCompositionButton.Name = "Hide link"
				showHideCompositionButton.Icon = string(buttons.BUTTON_visibility_off)
				showHideCompositionButton.ToolTipText = "Hide link from \"" + conf.parentElement.GetName() +
					"\" to \"" + conf.element.GetName() + "\""
			}
			if node.Menu == nil {
				node.Menu = &tree.Menu{Name: "Menu"}
			}
			node.Menu.Buttons = append(node.Menu.Buttons, showHideCompositionButton)

			applyAssociationTreeNodeHighlight(stager, conf.diagram, compositionShape, node)
			insertMenuButtonNearTop(node, &tree.Button{
				Name:            "Locate parent link on diagram",
				Icon:            string(buttons.BUTTON_linear_scale),
				HasToolTip:      true,
				ToolTipText:     "Highlight composition link from \"" + conf.parentElement.GetName() + "\" to \"" + conf.element.GetName() + "\"",
				ToolTipPosition: tree.Right,
				OnClick: func() {
					locateAssociationOnDiagram(stager, conf.diagram, compositionShape, compositionShape, conf.element)
				},
			})
		}
	}

	//

	// what to do when the node is clicked
	setCallbacksElementInDiagram(
		stager,
		node,
		conf.diagram,
		conf.element,
		conf.parentElement,
		conf.elementsWhoseNodeIsExpanded,
		conf.shapes,
		conf.shapesMap,
		compositionShape,
		conf.compositionShapes,
	)

	EnsureRenameIsFirst(node)
	return node
}

func addNodeToTreeWithoutLink[
	AT interface {
		*AT_
		AbstractType
	},
	AT_ Gongstruct,
	ParentAT interface {
		*ParentAT_
		AbstractType
	},
	ParentAT_ Gongstruct,
	CT interface {
		*CT_
		RectShapeInterface
		ConcreteType
	},
	CT_ Gongstruct,
	DiagramType interface {
		DiagramIF
		AbstractType
		comparable
	}](
	stager *Stager,
	conf TreeNodeAndShapeConfigurationWithoutLink[AT, AT_, ParentAT, ParentAT_, CT, CT_, DiagramType],
) *tree.Node {
	node := createBaseNode(
		stager,
		conf.diagram,
		conf.element,
		conf.parentNode,
		conf.elementsWhoseNodeIsExpanded,
		conf.shapesMap,
	)

	// what to do when the node is clicked
	setCallbacksElementInDiagramWithoutLink(
		stager,
		node,
		conf.diagram,
		conf.element,
		conf.parentElement,
		conf.elementsWhoseNodeIsExpanded,
		conf.shapes,
		conf.shapesMap,
	)

	EnsureRenameIsFirst(node)
	return node
}

func (stager *Stager) GetPkgName() string {
	pkgPath := stager.stage.MetaPackageImportPath
	pkgName := ""
	parts := strings.Split(pkgPath, "/")
	if len(parts) >= 3 {
		pkgName = parts[len(parts)-3]
	}
	return pkgName
}

// probeButtonProxy wraps a GongProbeIF so that RefreshNavigationTree()
// also triggers stager.button(). Since stage.Commit() always calls
// probeIF.RefreshNavigationTree() in delta mode — even when callbacks
// are suspended by CommitWithSuspendedCallbacks() — this guarantees
// the export button visual cue is updated on every commit.
type probeButtonProxy struct {
	GongProbeIF
	stager *Stager
}

func (p *probeButtonProxy) RefreshNavigationTree() {
	if p.GongProbeIF != nil {
		p.GongProbeIF.RefreshNavigationTree()
	}
	p.stager.button()
}

var (
	stagerStateMutex             sync.Mutex
	map_Stager_savedCommit       = make(map[*Stager]int)
	map_Stager_initialized       = make(map[*Stager]bool)
	map_Stager_resetOnNextCommit = make(map[*Stager]bool)
	map_Stager_probeProxied      = make(map[*Stager]bool)
	map_Stager_dirName           = make(map[*Stager]string)
	map_Stager_dirGoMod          = make(map[*Stager][]byte)
	map_Stager_dirSkipGoMod      = make(map[*Stager]bool)
	map_Stager_isDirMode         = make(map[*Stager]bool)
	map_Stager_hasActiveFile     = make(map[*Stager]bool)
)

func (stager *Stager) resolveCleanFileName() string {
	raw := stager.fileName
	if raw == "" {
		if nativeFile := stager.GetActiveNativeFilePath(); nativeFile != "" {
			raw = filepath.Base(nativeFile)
		}
	}
	if raw == "" {
		pkgName := stager.GetPkgName()
		stageName := stager.stage.GetName()
		switch {
		case pkgName != "" && stageName != "":
			raw = pkgName + "-" + stageName + ".go"
		case stageName != "":
			raw = stageName + ".go"
		case pkgName != "":
			raw = pkgName + ".go"
		default:
			raw = "stage.go"
		}
	}
	prefixRegex := regexp.MustCompile("^\\d{8} \\d{4} ")
	return prefixRegex.ReplaceAllString(raw, "")
}

func stageSerializedGoDownload(stager *Stager, downloadName string) bool {
	stageString, err := stager.stage.MarshallToString("", "main")
	if err != nil {
		log.Println("Error serializing multistage: " + err.Error())
		return false
	}

	fileToDownload := &load.FileToDownload{
		Name:                 downloadName,
		Base64EncodedContent: base64.StdEncoding.EncodeToString([]byte(stageString)),
	}

	stager.loadStage.Reset()
	stager.loadStage.StageBranch(fileToDownload)
	stageLoadInputs(stager)
	stager.loadStage.Commit()
	return true
}

func stageLoadInputs(stager *Stager) {
	fileToUpload := &load.FileToUpload{
		Name: "Name of file",
		FileToUploadProxy: &loadProxy{
			stager: stager,
		},
	}
	dirToUpload := &load.DirectoryToUpload{
		Name: "Name of directory",
		DirectoryToUploadProxy: &dirLoadProxy{
			stager: stager,
		},
	}
	stager.loadStage.StageBranch(fileToUpload)
	stager.loadStage.StageBranch(dirToUpload)

	message := &load.Message{
		Name: "Drop .go file or folder here or ",
	}
	message.Stage(stager.loadStage)
}

func (stager *Stager) button() {
	// Install the proxy once so that every Commit (including
	// CommitWithSuspendedCallbacks) automatically calls button().
	stagerStateMutex.Lock()
	if !map_Stager_probeProxied[stager] {
		if !stager.stage.IsInDeltaMode() {
			stager.stage.SetDeltaMode(true)
			stager.stage.ComputeReferenceAndOrders()
		}
		if existing := stager.stage.GetProbeIF(); existing != nil {
			stager.stage.SetProbeIF(&probeButtonProxy{
				GongProbeIF: existing,
				stager:      stager,
			})
		}
		map_Stager_probeProxied[stager] = true
	}
	stagerStateMutex.Unlock()

	buttonStage := stager.buttonStage
	if buttonStage == nil {
		return
	}
	stager.ensureSplitGitHook()
	buttonStage.Reset()

	layout := new(button.Layout)

	hasActiveDir := stager.HasActiveDirectory()

	group1 := new(button.Group)
	group1.Percentage = 100
	group1.NbColumns = 2
	if hasActiveDir {
		group1.NbColumns = 3
	}
	layout.Groups = append(layout.Groups, group1)

	// Auxiliary buttons (Stop, Web, HTML) are hidden by default
	const showAuxiliaryButtons = false
	if showAuxiliaryButtons {
		group1.Buttons = append(group1.Buttons, &button.Button{
			Name:            "Stop",
			Icon:            string(buttons.BUTTON_stop_circle),
			Label:           "Stop",
			ToolTipText:     "Stop application",
			ToolTipPosition: button.Above,
			HasToolTip:      true,
			OnClick: func() {
				log.Println("Stop")
				os.Exit(0)
			},
		})

		group1.Buttons = append(group1.Buttons, &button.Button{
			Name:            "Web",
			Icon:            string(buttons.BUTTON_web),
			Label:           "Web",
			ToolTipText:     "Export documentation website",
			ToolTipPosition: button.Above,
			HasToolTip:      true,
			OnClick:         stager.exportWebsite,
		})
	}

	stagerStateMutex.Lock()
	activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
	if !map_Stager_initialized[stager] || map_Stager_resetOnNextCommit[stager] {
		map_Stager_initialized[stager] = true
		map_Stager_resetOnNextCommit[stager] = false
		map_Stager_savedCommit[stager] = activeCommits
	}
	isModified := (activeCommits != map_Stager_savedCommit[stager])
	isDirMode := map_Stager_isDirMode[stager]
	hasActiveFile := map_Stager_hasActiveFile[stager]
	currentDirName := map_Stager_dirName[stager]
	stagerStateMutex.Unlock()

	nativeFile := stager.GetActiveNativeFilePath()
	hasBoundFile := (nativeFile != "") || (hasActiveFile && !isDirMode)
	activeFileBase := ""
	if nativeFile != "" {
		activeFileBase = filepath.Base(nativeFile)
	} else if hasActiveFile && stager.fileName != "" {
		activeFileBase = stager.resolveCleanFileName()
	}
	shortFile := activeFileBase
	if len(shortFile) > 14 {
		shortFile = shortFile[:12] + "…"
	}

	goSaveButton := &button.Button{
		Name:            "GoSave",
		Icon:            string(buttons.BUTTON_save),
		ToolTipPosition: button.Above,
		HasToolTip:      true,
		MatButtonType:   button.MatButtonTypeBasic,
		OnClick: func() {
			if nf := stager.GetActiveNativeFilePath(); nf != "" {
				log.Println("Saving stage in-place to native Go file:", nf)
				targetPath := nf
				if !filepath.IsAbs(targetPath) && !strings.HasPrefix(targetPath, "./") && !strings.HasPrefix(targetPath, "../") {
					targetPath = "./" + targetPath
				}
				stager.stage.MarshallFile(targetPath, "main")

				stagerStateMutex.Lock()
				activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
				map_Stager_savedCommit[stager] = activeCommits
				map_Stager_isDirMode[stager] = false
				stagerStateMutex.Unlock()
				stager.button()
				return
			}

			cleanFileName := stager.resolveCleanFileName()
			stagerStateMutex.Lock()
			inPlace := map_Stager_hasActiveFile[stager] && !map_Stager_isDirMode[stager]
			stagerStateMutex.Unlock()

			token := fmt.Sprintf("%d", time.Now().UnixNano())
			var downloadName string
			if inPlace {
				log.Println("Saving stage in-place to Go file:", cleanFileName)
				downloadName = "SAVE_FILE_IN_PLACE_" + token + "_" + cleanFileName
			} else {
				log.Println("Prompting Save As for Go file:", cleanFileName)
				downloadName = "PROMPT_SAVE_AS_FILE_" + token + "_" + cleanFileName
			}

			if !stageSerializedGoDownload(stager, downloadName) {
				return
			}

			stagerStateMutex.Lock()
			activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
			map_Stager_savedCommit[stager] = activeCommits
			if inPlace {
				map_Stager_isDirMode[stager] = false
			}
			stagerStateMutex.Unlock()
			stager.syncGitViewPresenceOnSplitStage()
			stager.button()
		},
	}

	if hasBoundFile && activeFileBase != "" {
		if isModified {
			goSaveButton.Label = "* Save " + shortFile
			goSaveButton.ToolTipText = "Save modified stage in-place to \"" + activeFileBase + "\""
			goSaveButton.Color = button.MatButtonPaletteTypeWarn
			goSaveButton.MatButtonAppearance = button.MatButtonAppearanceFilled
		} else {
			goSaveButton.Label = "Save " + shortFile
			goSaveButton.ToolTipText = "\"" + activeFileBase + "\" is up to date — click to save in-place"
			goSaveButton.Color = button.MatButtonPaletteTypePrimary
			goSaveButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
		}
	} else if isModified && !isDirMode {
		goSaveButton.Label = "* Save"
		goSaveButton.ToolTipText = "Save modified stage to a .go file"
		goSaveButton.Color = button.MatButtonPaletteTypeWarn
		goSaveButton.MatButtonAppearance = button.MatButtonAppearanceFilled
	} else if isModified {
		goSaveButton.Label = "* Save"
		goSaveButton.ToolTipText = "Save modified stage to a standalone .go file"
		goSaveButton.Color = button.MatButtonPaletteTypeWarn
		goSaveButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	} else {
		goSaveButton.Label = "Save"
		goSaveButton.ToolTipText = "Save stage to a .go file"
		goSaveButton.Color = button.MatButtonPaletteTypePrimary
		goSaveButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	}

	goSaveAsButton := &button.Button{
		Name:            "GoSaveAs",
		Icon:            string(buttons.BUTTON_save_as),
		ToolTipPosition: button.Above,
		HasToolTip:      true,
		MatButtonType:   button.MatButtonTypeBasic,
		OnClick: func() {
			cleanFileName := stager.resolveCleanFileName()
			log.Println("Save As Go file:", cleanFileName)

			token := fmt.Sprintf("%d", time.Now().UnixNano())
			downloadName := "PROMPT_SAVE_AS_FILE_" + token + "_" + cleanFileName
			if !stageSerializedGoDownload(stager, downloadName) {
				return
			}

			stagerStateMutex.Lock()
			activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
			map_Stager_savedCommit[stager] = activeCommits
			stagerStateMutex.Unlock()
			stager.button()
		},
	}

	if isModified {
		goSaveAsButton.Label = "* Save As…"
		goSaveAsButton.ToolTipText = "Save modified stage under a new .go file name or location"
		goSaveAsButton.Color = button.MatButtonPaletteTypeWarn
		goSaveAsButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	} else {
		goSaveAsButton.Label = "Save As…"
		goSaveAsButton.ToolTipText = "Save stage under a new .go file name or location"
		goSaveAsButton.Color = button.MatButtonPaletteTypePrimary
		goSaveAsButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	}

	goMultistageButton := &button.Button{
		Name:            "GoMulti",
		Icon:            string(buttons.BUTTON_file_download),
		ToolTipPosition: button.Above,
		HasToolTip:      true,
		MatButtonType:   button.MatButtonTypeBasic,
		OnClick: func() {
			log.Println("Exporting stage as timestamped Go file (multistage)")

			cleanFileName := stager.resolveCleanFileName()
			multiFileName := cleanFileName
			if multiFileName == "stage.go" {
				multiFileName = "stageset.go"
			}

			downloadName := "PROMPT_SAVE_FILE_DIALOG_" + time.Now().Format("20060102 1504 ") + multiFileName
			if !stageSerializedGoDownload(stager, downloadName) {
				return
			}

			stagerStateMutex.Lock()
			if !map_Stager_isDirMode[stager] {
				activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
				map_Stager_savedCommit[stager] = activeCommits
			}
			stagerStateMutex.Unlock()
			stager.button()
		},
	}

	if isModified {
		goMultistageButton.Label = "* Timestamp .go"
		goMultistageButton.ToolTipText = "Export modified stage as a new timestamped .go file (YYYYMMDD HHMM)"
		goMultistageButton.Color = button.MatButtonPaletteTypeWarn
		goMultistageButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	} else {
		goMultistageButton.Label = "Timestamp .go"
		goMultistageButton.ToolTipText = "Export stage as a new timestamped .go file (YYYYMMDD HHMM)"
		goMultistageButton.Color = button.MatButtonPaletteTypePrimary
		goMultistageButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
	}

	goDirButton := &button.Button{
		Name:            "GoDir",
		ToolTipPosition: button.Above,
		HasToolTip:      true,
		MatButtonType:   button.MatButtonTypeBasic,
		OnClick: func() {
			stagerStateMutex.Lock()
			dirName := map_Stager_dirName[stager]
			existingGoMod := map_Stager_dirGoMod[stager]
			dirSkipGoMod := map_Stager_dirSkipGoMod[stager]
			stagerStateMutex.Unlock()

			targetDirName := dirName
			if targetDirName == "" {
				pkgName := stager.GetPkgName()
				if pkgName == "" {
					pkgName = "gong"
				}
				targetDirName = pkgName + "_data"
			}

			skipGoMod := stager.stage.GetSkipGoMod() || dirSkipGoMod
			files, err := stager.stage.MarshallDirectoryFiles(targetDirName, existingGoMod, skipGoMod)
			if err != nil {
				log.Println("Error serializing directory files: " + err.Error())
				return
			}

			dirToSync := &load.DirectoryToSync{
				Name:         targetDirName,
				SyncToken:    fmt.Sprintf("%d", time.Now().UnixNano()),
				EncodedFiles: load.EncodeDirectoryFiles(files),
			}

			stager.loadStage.Reset()
			stager.loadStage.StageBranch(dirToSync)
			stageLoadInputs(stager)
			stager.loadStage.Commit()

			stagerStateMutex.Lock()
			if goModBytes, ok := files["go.mod"]; ok {
				map_Stager_dirGoMod[stager] = goModBytes
			}
			if map_Stager_dirName[stager] == "" {
				map_Stager_dirName[stager] = targetDirName
			}
			activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
			map_Stager_savedCommit[stager] = activeCommits
			map_Stager_isDirMode[stager] = true
			map_Stager_hasActiveFile[stager] = false
			stagerStateMutex.Unlock()
			stager.syncGitViewPresenceOnSplitStage()
			stager.SyncGitDirectory()
			stager.button()
		},
	}

	shortDir := currentDirName
	if len(shortDir) > 14 {
		shortDir = shortDir[:12] + "…"
	}
	stageFileLabel := stager.stage.GetDirStageFileName()

	if currentDirName != "" {
		if isModified && isDirMode {
			goDirButton.Icon = string(buttons.BUTTON_save)
			goDirButton.Label = "* Sync " + shortDir + "/"
			goDirButton.ToolTipText = "Synchronize " + stageFileLabel + " in-place into folder \"" + currentDirName + "/\""
			goDirButton.Color = button.MatButtonPaletteTypeWarn
			goDirButton.MatButtonAppearance = button.MatButtonAppearanceFilled
		} else if isModified {
			goDirButton.Icon = string(buttons.BUTTON_folder)
			goDirButton.Label = "* Sync " + shortDir + "/"
			goDirButton.ToolTipText = "Synchronize modified stage (" + stageFileLabel + ") in-place into folder \"" + currentDirName + "/\""
			goDirButton.Color = button.MatButtonPaletteTypeWarn
			goDirButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
		} else {
			goDirButton.Icon = string(buttons.BUTTON_folder_open)
			goDirButton.Label = "Sync " + shortDir + "/"
			goDirButton.ToolTipText = "Folder \"" + currentDirName + "/\" is up to date — click to re-sync " + stageFileLabel + " in-place"
			goDirButton.Color = button.MatButtonPaletteTypePrimary
			goDirButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
		}
	} else {
		if isModified {
			goDirButton.Icon = string(buttons.BUTTON_create_new_folder)
			goDirButton.Label = "* Save Folder"
			goDirButton.ToolTipText = "Synchronize " + stageFileLabel + " (+ go.mod) in-place inside a local folder"
			goDirButton.Color = button.MatButtonPaletteTypeWarn
			goDirButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
		} else {
			goDirButton.Icon = string(buttons.BUTTON_folder_open)
			goDirButton.Label = "Save Folder"
			goDirButton.ToolTipText = "Synchronize " + stageFileLabel + " (+ go.mod) in-place inside a local folder"
			goDirButton.Color = button.MatButtonPaletteTypePrimary
			goDirButton.MatButtonAppearance = button.MatButtonAppearanceOutlined
		}
	}

	group1.Buttons = append(group1.Buttons, goSaveButton, goSaveAsButton, goMultistageButton, goDirButton)

	if hasActiveDir {
		gitDirLabel := stager.ActiveDirectoryDisplayName()
		gitTooltip := "Open Git Explorer for the loaded directory"
		if gitDirLabel != "" {
			gitTooltip = "Open Git Explorer for folder \"" + gitDirLabel + "/\" (status, diffs, history, and commits)"
		}
		gitButton := &button.Button{
			Name:                "Git",
			Icon:                "account_tree",
			Label:               "Git",
			ToolTipText:         gitTooltip,
			ToolTipPosition:     button.Above,
			HasToolTip:          true,
			MatButtonType:       button.MatButtonTypeBasic,
			Color:               button.MatButtonPaletteTypePrimary,
			MatButtonAppearance: button.MatButtonAppearanceOutlined,
			OnClick:             stager.OpenGitView,
		}
		group1.Buttons = append(group1.Buttons, gitButton)
	}

	if showAuxiliaryButtons {
		group1.Buttons = append(group1.Buttons, &button.Button{
			Name:            "HTML",
			Icon:            string(buttons.BUTTON_launch),
			Label:           "HTML",
			ToolTipText:     "Export launcher HTML",
			ToolTipPosition: button.Above,
			HasToolTip:      true,
			OnClick: func() {
				log.Println("Exporting launcher HTML")

				stager.loadStage.Reset()

				fileToDownload := new(load.FileToDownload)

				pkgName := stager.GetPkgName()

				if stager.fileName == "" {
					stager.fileName = pkgName + "-" + stager.stage.GetName() + ".go"
				}

				prefixRegex := regexp.MustCompile("^\\d{8} \\d{4} ")
				cleanFileName := prefixRegex.ReplaceAllString(stager.fileName, "")

				fileToDownload.Name = "PROMPT_SAVE_FILE_DIALOG_" + time.Now().Format("20060102 1504 ") + cleanFileName + ".html"

				stageString, err := stager.stage.MarshallToString(stager.stage.MetaPackageImportPath, "main")
				if err != nil {
					log.Println("Error serializing stage: " + err.Error())
					return
				}

				// Escape the Go string for safe inclusion in a JavaScript template literal
				jsGoCode := strings.ReplaceAll(stageString, "\\", "\\\\")
				jsGoCode = strings.ReplaceAll(jsGoCode, "`", "\\`")
				jsGoCode = strings.ReplaceAll(jsGoCode, "${", "\\${")
				jsGoCode = strings.ReplaceAll(jsGoCode, "</script>", "<\\/script>")

				htmlString := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Launch ` + pkgName + ` App</title>
    <style>
        body { font-family: sans-serif; display: flex; justify-content: center; margin-top: 50px; }
        button { padding: 10px 20px; font-size: 16px; cursor: pointer; }
    </style>
</head>
<body>

    <button id="launchBtn">Open App and Process ` + cleanFileName + `</button>

    <script>
        const rawGoCode = ` + "`" + jsGoCode + "`" + `;
        
        // Base64 encode the UTF-8 string to pass it as fileData
        const utf8Bytes = new TextEncoder().encode(rawGoCode);
        let binary = '';
        for (let i = 0; i < utf8Bytes.length; i++) {
            binary += String.fromCharCode(utf8Bytes[i]);
        }
        const fileXContent = btoa(binary);
        
        const fileXName = "` + cleanFileName + `";
        const targetUrl = "` + pkgName + `-app-portable.html";
        const targetOrigin = "*"; 

        document.getElementById('launchBtn').addEventListener('click', () => {
            const appWindow = window.open(targetUrl, '_blank');
            const payload = {
                action: 'PROCESS_INJECTED_FILE',
                fileName: fileXName,
                fileData: fileXContent
            };

            let ackReceived = false;
            window.addEventListener('message', (event) => {
                if (event.data && event.data.action === 'FILE_PROCESSED') {
                    ackReceived = true;
                    console.log("Application successfully received and processed the file!");
                }
            });

            const sendInterval = setInterval(() => {
                if (ackReceived || appWindow.closed) {
                    clearInterval(sendInterval);
                    return;
                }
                appWindow.postMessage(payload, targetOrigin);
                console.log("File payload sent to application (waiting for ACK)...");
            }, 1000);
        });
    </script>
</body>
</html>`

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(htmlString))

				stager.loadStage.StageBranch(fileToDownload)
				stageLoadInputs(stager)

				stager.loadStage.Commit()
			},
		})
	}

	buttonStage.StageBranch(layout)

	buttonStage.Commit()
}

type FileToUploadProxy struct {
	stager *Stager
}

func (stager *Stager) load() {
	if stager.loadStage == nil {
		return
	}
	stager.loadStage.Reset()

	stageLoadInputs(stager)

	stager.loadStage.Commit()

	if stager.loadStageMultistage != nil {
		stager.loadStageMultistage.Reset()
		stager.loadStageMultistage.Commit()
	}
}

type loadProxy struct {
	stager *Stager
}

func (proxy *loadProxy) OnFileUpload(uploadedFile *load.FileToUpload) error {
	if savedName, ok := strings.CutPrefix(uploadedFile.GetName(), "__GONG_SAVED_FILE_NAME__:"); ok {
		savedName = strings.TrimSpace(savedName)
		if savedName != "" {
			proxy.stager.stage.OnInitCommitCallback = nil
			proxy.stager.fileName = savedName

			stagerStateMutex.Lock()
			activeCommits := len(proxy.stager.stage.GetForwardCommits()) - proxy.stager.stage.GetCommitsBehind()
			map_Stager_savedCommit[proxy.stager] = activeCommits
			map_Stager_hasActiveFile[proxy.stager] = true
			map_Stager_isDirMode[proxy.stager] = false
			map_Stager_dirName[proxy.stager] = ""
			map_Stager_dirGoMod[proxy.stager] = nil
			map_Stager_dirSkipGoMod[proxy.stager] = false
			stagerStateMutex.Unlock()

			proxy.stager.createViews()
			proxy.stager.SyncGitDirectory()
			proxy.stager.button()
		}
		return nil
	}

	fmt.Println("OnFileUpload (multistage): start")
	proxy.stager.fileName = uploadedFile.GetName()

	decodedBytes, err := base64.StdEncoding.DecodeString(uploadedFile.Base64EncodedContent)
	if err != nil {
		return fmt.Errorf("base64.StdEncoding.DecodeString failed: %w", err)
	}

	// if the user loads a second file, we don't want the previous file to be committed
	proxy.stager.stage.OnInitCommitCallback = nil

	proxy.stager.stage.Reset()
	fmt.Println("OnFileUpload (multistage): after reset")
	err = ParseAstFromBytes(proxy.stager.stage, decodedBytes)
	if err != nil {
		return fmt.Errorf("ParseAstFromBytes failed: %w", err)
	}
	fmt.Println("OnFileUpload (multistage): after parse")

	stagerStateMutex.Lock()
	map_Stager_hasActiveFile[proxy.stager] = true
	map_Stager_isDirMode[proxy.stager] = false
	map_Stager_dirName[proxy.stager] = ""
	map_Stager_dirGoMod[proxy.stager] = nil
	map_Stager_dirSkipGoMod[proxy.stager] = false
	map_Stager_resetOnNextCommit[proxy.stager] = true
	stagerStateMutex.Unlock()

	proxy.stager.createViews()
	proxy.stager.SyncGitDirectory()

	proxy.stager.stage.Commit()
	fmt.Println("OnFileUpload (multistage): after commit")

	return nil
}

type dirLoadProxy struct {
	stager *Stager
}

func (proxy *dirLoadProxy) OnDirectoryUpload(uploadedDir *load.DirectoryToUpload) error {
	fmt.Println("OnDirectoryUpload: start for", uploadedDir.GetName())

	files, err := load.DecodeDirectoryFiles(uploadedDir.EncodedFiles)
	if err != nil {
		return fmt.Errorf("DecodeDirectoryFiles failed: %w", err)
	}

	var existingGoMod []byte
	if rawGoMod, hasGoMod := files["go.mod"]; hasGoMod {
		existingGoMod = rawGoMod
	}

	hasAnyStageGo := false
	for name := range files {
		if strings.HasPrefix(name, "stage_") && strings.HasSuffix(name, ".go") {
			hasAnyStageGo = true
			break
		}
	}
	inferredSkipGoMod := existingGoMod == nil && hasAnyStageGo

	proxy.stager.fileName = proxy.stager.stage.GetDirStageFileName()
	proxy.stager.stage.OnInitCommitCallback = nil

	proxy.stager.stage.Reset()
	if err := proxy.stager.stage.ParseAstDirectoryFiles(files, false); err != nil {
		return fmt.Errorf("ParseAstDirectoryFiles failed: %w", err)
	}

	stagerStateMutex.Lock()
	map_Stager_hasActiveFile[proxy.stager] = false
	map_Stager_isDirMode[proxy.stager] = true
	map_Stager_dirName[proxy.stager] = uploadedDir.GetName()
	map_Stager_dirGoMod[proxy.stager] = existingGoMod
	map_Stager_dirSkipGoMod[proxy.stager] = inferredSkipGoMod
	map_Stager_resetOnNextCommit[proxy.stager] = true
	stagerStateMutex.Unlock()

	proxy.stager.createViews()
	proxy.stager.SyncGitDirectory()

	proxy.stager.stage.Commit()
	fmt.Println("OnDirectoryUpload: after commit for", uploadedDir.GetName())

	return nil
}

func ParseAstFromBytes(stage *Stage, input []byte) error {
	fset := token.NewFileSet()
	inFile, errParser := parser.ParseFile(fset, "", input, parser.ParseComments)
	if errParser != nil {
		return fmt.Errorf("Unable to parse: %w", errParser)
	}
	return stage.ParseAstFileFromAst(inFile, fset, false)
}

// onNameChange provides a reusable callback for tree.Node.OnNameChange
func (stager *Stager) onNameChange(element AbstractType) func(newName string) {
	return func(newName string) {
		element.SetName(newName)
		element.SetIsInRenameMode(false)
		stager.stage.Commit()
	}
}

func onNodeClicked[T AbstractType](stager *Stager, element T) func(frontNode *tree.Node) {
	return func(frontNode *tree.Node) {
		clearStagerNavigationHighlight(stager)
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, GetPointerToGongstructName[T]())
		}
		clearShapeAppearanceForm(stager)
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

// onIsExpandedChangeSlice provides a reusable callback for tree.Node.OnIsExpandedChange backed by a slice
func onIsExpandedChangeSlice[T comparable](stager *Stager, element T, expandedSlice *[]T) func(isExpanded bool) {
	return func(isExpanded bool) {
		if isExpanded {
			if slices.Index(*expandedSlice, element) == -1 {
				*expandedSlice = append(*expandedSlice, element)
			}
		} else {
			if idx := slices.Index(*expandedSlice, element); idx != -1 {
				*expandedSlice = slices.Delete(*expandedSlice, idx, idx+1)
			}
		}
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

// onIsExpandedChangeBool provides a reusable callback for tree.Node.OnIsExpandedChange backed by a boolean
func (stager *Stager) onIsExpandedChangeBool(isExpandedPtr *bool) func(isExpanded bool) {
	return func(isExpanded bool) {
		*isExpandedPtr = isExpanded
		log.Println("onIsExpandedChangeBool, New value", *isExpandedPtr)
		stager.stage.CommitWithSuspendedCallbacks() // important otherwise, the front is overwelmed when there is a Search and Jump" node expansion
	}
}

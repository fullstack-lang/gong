package models

import (
	"embed"
	"go/parser"
	"go/token"
	"strings"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var DataFS *embed.FS

func (stager *Stager) ux_tree() {
	stager.treeStage.Reset()

	rootLibrary := stager.getRootLibrary()
	_ = rootLibrary

	treeInstance := &tree.Tree{
		Name:       "Library Tree",
		HaveSearch: true,
	}

	if stager.probeForm != nil && !stager.IsEmbedded() {
		stager.probeForm.AddCommitNavigationNode(func(gni GongNodeIF) {
			treeInstance.RootNodes = append(treeInstance.RootNodes, gni.(*tree.Node))
		})
	}

	stager.treeLibrary(treeInstance, rootLibrary, &treeInstance.RootNodes)

	if !stager.IsEmbedded() {
		examplesNode := &tree.Node{
			Name:            "Examples",
			IsNodeClickable: true,
			IsExpanded:      true,
		}

		examplesNode.Menu = &tree.Menu{
			Name: "Examples Menu",
		}

		if DataFS != nil {
			entries, err := DataFS.ReadDir("data")
			if err == nil {
				for _, entry := range entries {
					if entry.IsDir() {
						continue
					}
					entryName := entry.Name()
					if !strings.HasSuffix(entryName, ".go") || entryName == "stage.go" || entryName == "dummy.go" {
						continue
					}
					examplesNode.Menu.Buttons = append(examplesNode.Menu.Buttons, &tree.Button{
						Name: entryName,
						Icon: string(buttons.BUTTON_file_open),
						OnClick: func() {
							content, err := DataFS.ReadFile("data/" + entryName)
							if err == nil {
								// if the user loads an example file, we don't want the file to be automatically overwritten
								stager.stage.OnInitCommitCallback = nil

								stager.stage.Reset()

								fset := token.NewFileSet()
								file, err := parser.ParseFile(fset, "", string(content), parser.ParseComments)
								if err == nil {
									stager.stage.ParseAstFileFromAst(file, fset, true)
									stager.stage.ComputeReverseMaps()
									stager.stage.ComputeInstancesNb()
									stager.stage.ComputeReferenceAndOrders()
									stager.stage.Commit()
								}
							}
						},
					})
				}
			}
		}
		treeInstance.RootNodes = append(treeInstance.RootNodes, examplesNode)
	}

	EnsureRenameIsFirstOnTree(treeInstance)

	stager.treeStage.StageBranch(treeInstance)

	stager.treeStage.Commit()
}

func addLayoutButtons[AT interface {
	AbstractType
	comparable
}, CT LayoutConcreteType](
	stager *Stager,
	diagram *Diagram,
	node *tree.Node,
	abstractElement AT,
	concreteShape CT,
	hasConcreteShape bool,
) {
	recomputeLayout := func() {
		if diagram != nil {
			diagram.Layout(stager)
		} else if stager.diagram != nil {
			stager.diagram.Layout(stager)
		}
	}

	if treeNode, ok := any(abstractElement).(TreeAbstractType); ok {
		toggleAbstractLayoutButton := &tree.Button{
			Name: "Toggle Abstract Layout Direction to " + func() string {
				if treeNode.GetLayoutDirection() == Vertical {
					return "Horizontal"
				} else {
					return "Vertical"
				}
			}(),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				if treeNode.GetLayoutDirection() == Vertical {
					treeNode.SetLayoutDirection(Horizontal)
				} else {
					treeNode.SetLayoutDirection(Vertical)
				}
				recomputeLayout()
				stager.stage.Commit()
			},
		}

		if treeNode.GetLayoutDirection() == Vertical {
			toggleAbstractLayoutButton.Icon = string(buttons.BUTTON_swap_horiz)
			toggleAbstractLayoutButton.ToolTipText = "Set layout to Horizontal"
		} else {
			toggleAbstractLayoutButton.Icon = string(buttons.BUTTON_swap_vert)
			toggleAbstractLayoutButton.ToolTipText = "Set layout to Vertical"
		}

		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		node.Menu.Buttons = append(node.Menu.Buttons, toggleAbstractLayoutButton)
	}

	if hasConcreteShape {
		isDifferent := concreteShape.GetIsLayoutDirectionDifferent()
		concreteLayout := GetConcreteLayoutDirection(concreteShape)

		targetLayout := "Horizontal"
		if concreteLayout == Horizontal {
			targetLayout = "Vertical"
		}

		toggleDifferentButton := &tree.Button{
			Name:            "Toggle Layout Direction Difference from Abstract",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				concreteShape.SetIsLayoutDirectionDifferent(!concreteShape.GetIsLayoutDirectionDifferent())
				recomputeLayout()
				stager.stage.Commit()
			},
		}

		if isDifferent {
			toggleDifferentButton.Icon = string(buttons.BUTTON_check_box)
			toggleDifferentButton.ToolTipText = "Layout direction differs from abstract (currently " + concreteLayout.String() + "). Click to follow abstract layout (" + targetLayout + ")"
		} else {
			toggleDifferentButton.Icon = string(buttons.BUTTON_check_box_outline_blank)
			toggleDifferentButton.ToolTipText = "Layout direction follows abstract (currently " + concreteLayout.String() + "). Click to invert to " + targetLayout
		}

		node.Menu.Buttons = append(node.Menu.Buttons, toggleDifferentButton)
	}
}

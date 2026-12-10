package models

import (
	"embed"
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"

	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var DataFS *embed.FS

func (stager *Stager) ux_tree() {
	stager.treeStage.Reset()

	treeInstance := &tree.Tree{Name: "Req Tree"}

	if stager.probeForm != nil && !stager.IsEmbedded() {
		stager.probeForm.AddCommitNavigationNode(func(gni GongNodeIF) {
			treeInstance.RootNodes = append(treeInstance.RootNodes, gni.(*tree.Node))
		})
	}

	stager.treeLibrary(stager.GetRootLibrary(), &treeInstance.RootNodes)

	if !stager.IsEmbedded() && DataFS != nil {
		examplesNode := &tree.Node{
			Name:            "Examples",
			IsNodeClickable: true,
			IsExpanded:      true,
			Menu:            &tree.Menu{Name: "Examples Menu"},
		}
		if entries, err := DataFS.ReadDir("data"); err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || entry.Name() == "dummy.go" || entry.Name() == "stage.go" {
					continue
				}
				entryName := entry.Name()
				examplesNode.Menu.Buttons = append(examplesNode.Menu.Buttons, &tree.Button{
					Name: entryName,
					Icon: string(buttons.BUTTON_file_open),
					OnClick: func() {
						content, err := DataFS.ReadFile("data/" + entryName)
						if err != nil {
							return
						}
						stager.stage.OnInitCommitCallback = nil
						stager.stage.Reset()
						fset := token.NewFileSet()
						if file, err := parser.ParseFile(fset, "", string(content), parser.ParseComments); err == nil {
							_ = stager.stage.ParseAstFileFromAst(file, fset, true)
							stager.stage.ComputeReverseMaps()
							stager.stage.ComputeInstancesNb()
							stager.stage.ComputeReferenceAndOrders()
							stager.stage.Commit()
						}
					},
				})
			}
		}
		if len(examplesNode.Menu.Buttons) > 0 {
			treeInstance.RootNodes = append(treeInstance.RootNodes, examplesNode)
		}
	}

	stager.treeStage.StageBranch(treeInstance)
	stager.treeStage.Commit()
}

func (stager *Stager) treeLibrary(library *Library, parentChildren *[]*tree.Node) {
	if library == nil {
		return
	}

	libNode := &tree.Node{
		Name:               library.Name,
		IsExpanded:         true,
		IsNodeClickable:    true,
		IsInEditMode:       library.GetIsInRenameMode(),
		OnClick:            onNodeClicked(stager, library),
		OnNameChange:       stager.onNameChange(library),
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsExpanded),
	}
	addRenameButton(library, libNode, stager)

	// Quick action buttons on the root ReqIF Library node to export .reqif / .reqifz + -renderingConf.go or just -renderingConf.go
	libNode.Buttons = append(libNode.Buttons,
		&tree.Button{
			Name:            library.Name + "-export-reqif",
			Icon:            string(buttons.BUTTON_download),
			HasToolTip:      true,
			ToolTipText:     "Export OMG ReqIF 1.2 (.reqif) and app/reqif rendering configuration (-renderingConf.go)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.ExportReqIF()
			},
		},
		&tree.Button{
			Name:            library.Name + "-export-reqifz",
			Icon:            string(buttons.BUTTON_folder_zip),
			HasToolTip:      true,
			ToolTipText:     "Export OMG ReqIF 1.2 archive (.reqifz) and app/reqif rendering configuration (-renderingConf.go)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.ExportReqIFZ()
			},
		},
		&tree.Button{
			Name:            library.Name + "-export-rendering-conf",
			Icon:            string(buttons.BUTTON_tune),
			HasToolTip:      true,
			ToolTipText:     "Export app/reqif rendering configuration (-renderingConf.go)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.ExportReqIFRenderingConf()
			},
		},
		&tree.Button{
			Name:            library.Name + "-export-spec-md",
			Icon:            string(buttons.BUTTON_description),
			HasToolTip:      true,
			ToolTipText:     "Export selected Specification as Markdown (.md)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				_, _ = stager.ExportMarkdown()
			},
		},
	)

	*parentChildren = append(*parentChildren, libNode)

	stager.treeDiagramsFolder(library, &libNode.Children)
	stager.treeSpecificationsFolder(library, &libNode.Children)
	stager.treeSpecObjectsFolder(library, &libNode.Children)
	stager.treeSpecRelationsFolder(library, &libNode.Children)
	stager.treeSpecTypesFolder(library, &libNode.Children)
	stager.treeDatatypesFolder(library, &libNode.Children)
}

func (stager *Stager) treeDiagramsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Diagrams (%d)", len(library.Diagrams)),
		IsExpanded:         library.IsDiagramsNodeExpanded || len(library.Diagrams) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDiagramsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-diagram",
		Icon:            string(buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add ReqIF Diagram",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			for _, d := range library.Diagrams {
				d.IsChecked = false
			}
			diag := (&DiagramReq{
				Name:               fmt.Sprintf("Diagram %d", len(library.Diagrams)+1),
				IsChecked:          true,
				IsEditable_:        true,
				IsInAutoLayoutMode: true,
				Width:              1400,
				Height:             900,
				DefaultBoxWidth:    290,
				DefaultBoxHeigth:   115,
			}).Stage(stager.stage)
			diag.SetIsInRenameMode(true)
			library.Diagrams = append(library.Diagrams, diag)
			library.IsDiagramsNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(diag, "DiagramReq")
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, diag := range library.Diagrams {
		d := diag
		dNode := &tree.Node{
			Name:               d.Name,
			HasCheckboxButton:  true,
			IsChecked:          d.IsChecked,
			IsExpanded:         slices.Contains(library.DiagramsWhoseNodeIsExpanded, d),
			IsNodeClickable:    true,
			IsInEditMode:       d.GetIsInRenameMode(),
			OnClick:            onNodeClicked(stager, d),
			OnNameChange:       stager.onNameChange(d),
			OnIsExpandedChange: onIsExpandedChangeSlice(stager, d, &library.DiagramsWhoseNodeIsExpanded),
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					for _, other := range library.Diagrams {
						other.IsChecked = (other == d)
					}
				}
				stager.stage.Commit()
			},
		}
		addRenameButton(d, dNode, stager)

		{
			showPrefixButton := &tree.Button{
				Name:            "Show Prefix",
				Icon:            string(buttons.BUTTON_label),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Show Prefix",
				OnClick: func() {
					d.IsShowPrefix = !d.IsShowPrefix
					stager.stage.Commit()
				},
			}
			if d.IsShowPrefix {
				showPrefixButton.Icon = string(buttons.BUTTON_label_off)
				showPrefixButton.Name = "Hide Prefix"
				showPrefixButton.ToolTipText = "Hide Prefix"
			}
			if dNode.Menu == nil {
				dNode.Menu = &tree.Menu{Name: "Menu"}
			}
			dNode.Menu.Buttons = append(dNode.Menu.Buttons, showPrefixButton)
		}
		{
			autoLayoutButton := &tree.Button{
				Name:            "Enable Auto Layout",
				Icon:            string(buttons.BUTTON_auto_fix_off),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Enable Auto Layout",
				OnClick: func() {
					d.IsInAutoLayoutMode = !d.IsInAutoLayoutMode
					stager.stage.Commit()
				},
			}
			if d.IsInAutoLayoutMode {
				autoLayoutButton.Icon = string(buttons.BUTTON_auto_mode)
				autoLayoutButton.Name = "Disable Auto Layout"
				autoLayoutButton.ToolTipText = "Disable Auto Layout"
			}
			if dNode.Menu == nil {
				dNode.Menu = &tree.Menu{Name: "Menu"}
			}
			dNode.Menu.Buttons = append(dNode.Menu.Buttons, autoLayoutButton)
		}
		{
			layoutButton := &tree.Button{
				Name:            "Layout",
				Icon:            string(buttons.BUTTON_format_align_justify),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Layout Diagram",
				OnClick: func() {
					layoutDiagram(d, stager)
					stager.stage.Commit()
				},
			}
			if dNode.Menu == nil {
				dNode.Menu = &tree.Menu{Name: "Menu"}
			}
			dNode.Menu.Buttons = append(dNode.Menu.Buttons, layoutButton)
		}
		{
			layoutLinksButton := &tree.Button{
				Name:            "Layout Links",
				Icon:            string(buttons.BUTTON_route),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Layout SpecRelation Links",
				OnClick: func() {
					layoutDiagramLinks(d)
					stager.stage.Commit()
				},
			}
			if dNode.Menu == nil {
				dNode.Menu = &tree.Menu{Name: "Menu"}
			}
			dNode.Menu.Buttons = append(dNode.Menu.Buttons, layoutLinksButton)
		}
		if len(library.Diagrams) > 1 {
			addReqMenuActionButton(dNode, "Delete Diagram", string(buttons.BUTTON_delete), func() {
				library.Diagrams = slices.DeleteFunc(library.Diagrams, func(cand *DiagramReq) bool { return cand == d })
				d.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			})
		}

		folder.Children = append(folder.Children, dNode)

		// Under each diagram node, list all library SpecObjects & SpecRelations with checkboxes to add/remove shapes
		objsInDiag := make(map[*SpecObject]*SpecObjectShape)
		for _, sh := range d.SpecObject_Shapes {
			if sh != nil && sh.SpecObject != nil {
				objsInDiag[sh.SpecObject] = sh
			}
		}
		objsSub := &tree.Node{
			Name:               fmt.Sprintf("SpecObjects on Diagram (%d/%d)", len(objsInDiag), len(library.SpecObjects)),
			IsExpanded:         d.IsSpecObjectsNodeExpanded,
			OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsSpecObjectsNodeExpanded),
		}
		dNode.Children = append(dNode.Children, objsSub)
		for idx, so := range library.SpecObjects {
			obj := so
			rowIdx := idx
			existingShape := objsInDiag[obj]
			chkNode := &tree.Node{
				Name:              specObjectDisplayLabel(obj),
				HasCheckboxButton: true,
				IsChecked:         existingShape != nil,
				IsNodeClickable:   true,
				OnClick:           onNodeClicked(stager, obj),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && objsInDiag[obj] == nil {
						col := rowIdx % 3
						row := rowIdx / 3
						sh := (&SpecObjectShape{
							Name:       obj.Name + "-" + d.Name,
							SpecObject: obj,
						}).Stage(stager.stage)
						sh.SetReceiver(sh)
						sh.SetX(60 + float64(col)*340)
						sh.SetY(60 + float64(row)*170)
						sh.SetWidth(d.GetDefaultBoxWidth())
						sh.SetHeight(d.GetDefaultBoxHeigth())
						d.SpecObject_Shapes = append(d.SpecObject_Shapes, sh)
					} else if !isChecked && objsInDiag[obj] != nil {
						targetSh := objsInDiag[obj]
						targetSh.Unstage(stager.stage)
						if i := slices.Index(d.SpecObject_Shapes, targetSh); i >= 0 {
							d.SpecObject_Shapes = slices.Delete(d.SpecObject_Shapes, i, i+1)
						}
					}
					stager.stage.Commit()
				},
			}
			addLayoutButtons(stager, d, chkNode, obj, existingShape, existingShape != nil)
			objsSub.Children = append(objsSub.Children, chkNode)
		}

		relsInDiag := make(map[*SpecRelation]*SpecRelationShape)
		for _, rsh := range d.SpecRelation_Shapes {
			if rsh != nil && rsh.SpecRelation != nil {
				relsInDiag[rsh.SpecRelation] = rsh
			}
		}
		relsSub := &tree.Node{
			Name:               fmt.Sprintf("SpecRelations on Diagram (%d/%d)", len(relsInDiag), len(library.SpecRelations)),
			IsExpanded:         d.IsSpecRelationsNodeExpanded,
			OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsSpecRelationsNodeExpanded),
		}
		dNode.Children = append(dNode.Children, relsSub)
		for _, sr := range library.SpecRelations {
			rel := sr
			canPlace := rel.Source != nil && rel.Target != nil && objsInDiag[rel.Source] != nil && objsInDiag[rel.Target] != nil
			existingRelShape := relsInDiag[rel]
			chkRel := &tree.Node{
				Name:               specRelationDisplayLabel(rel),
				HasCheckboxButton:  true,
				IsChecked:          existingRelShape != nil,
				IsCheckboxDisabled: !canPlace && existingRelShape == nil,
				IsNodeClickable:    true,
				OnClick:            onNodeClicked(stager, rel),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && relsInDiag[rel] == nil && rel.Source != nil && rel.Target != nil {
						rsh := (&SpecRelationShape{
							Name:         rel.Name + "-" + d.Name,
							SpecRelation: rel,
							Start:        rel.Source,
							End:          rel.Target,
						}).Stage(stager.stage)
						rsh.SetStartOrientation(ORIENTATION_VERTICAL)
						rsh.SetEndOrientation(ORIENTATION_VERTICAL)
						rsh.SetStartRatio(0.5)
						rsh.SetEndRatio(0.5)
						rsh.SetCornerOffsetRatio(1.5)
						d.SpecRelation_Shapes = append(d.SpecRelation_Shapes, rsh)
					} else if !isChecked && relsInDiag[rel] != nil {
						targetRsh := relsInDiag[rel]
						targetRsh.Unstage(stager.stage)
						if i := slices.Index(d.SpecRelation_Shapes, targetRsh); i >= 0 {
							d.SpecRelation_Shapes = slices.Delete(d.SpecRelation_Shapes, i, i+1)
						}
					}
					stager.stage.Commit()
				},
			}
			relsSub.Children = append(relsSub.Children, chkRel)
		}
	}
}

func (stager *Stager) treeSpecificationsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Specifications (%d)", len(library.Specifications)),
		IsExpanded:         library.IsSpecificationsNodeExpanded || len(library.Specifications) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsSpecificationsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-specification",
		Icon:            string(buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add ReqIF Specification",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			for _, other := range stager.stage.GetInstancesByOrder[*Specification]() {
				if other != nil {
					other.IsSelected = false
				}
			}
			sp := (&Specification{
				Name:                   fmt.Sprintf("SPEC-%03d", len(library.Specifications)+1),
				IsNodeExpanded:         true,
				IsSelected:             true,
				IsWithHeadingNumbering: true,
			}).Stage(stager.stage)
			if len(library.SpecificationTypes) > 0 {
				sp.Type = library.SpecificationTypes[0]
			}
			sp.SetIsInRenameMode(true)
			library.Specifications = append(library.Specifications, sp)
			library.IsSpecificationsNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(sp, "Specification")
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, spec := range library.Specifications {
		sp := spec
		spNode := &tree.Node{
			Name:                    sp.Name,
			HasCheckboxButton:       true,
			IsChecked:               sp.IsSelected,
			CheckboxHasToolTip:      true,
			CheckboxToolTipText:     "Select Specification for Markdown document view",
			CheckboxToolTipPosition: tree.Above,
			IsExpanded:              slices.Contains(library.SpecificationsWhoseNodeIsExpanded, sp) || len(sp.Children) > 0,
			IsNodeClickable:         true,
			IsInEditMode:            sp.GetIsInRenameMode(),
			OnClick:                 onNodeClicked(stager, sp),
			OnNameChange:            stager.onNameChange(sp),
			OnIsExpandedChange:      onIsExpandedChangeSlice(stager, sp, &library.SpecificationsWhoseNodeIsExpanded),
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					stager.SelectSpecification(sp)
				} else {
					sp.IsSelected = false
					stager.enforceSelectedSpecification()
				}
				stager.stage.Commit()
			},
		}
		addRenameButton(sp, spNode, stager)
		spNode.Buttons = append(spNode.Buttons,
			&tree.Button{
				Name:            sp.Name + "-add-req",
				Icon:            string(buttons.BUTTON_post_add),
				HasToolTip:      true,
				ToolTipText:     "Add SpecHierarchy + new SpecObject",
				ToolTipPosition: tree.Above,
				OnClick: func() {
					nextIdx := len(library.SpecObjects) + 1
					newObj := (&SpecObject{
						Name: fmt.Sprintf("REQ-%03d", nextIdx),
						PUID: fmt.Sprintf("REQ-%03d", nextIdx),
						Text: "The system shall ...",
					}).Stage(stager.stage)
					if len(library.SpecObjectTypes) > 0 {
						newObj.Type = library.SpecObjectTypes[0]
					}
					library.SpecObjects = append(library.SpecObjects, newObj)
					sh := (&SpecHierarchy{
						Name:       newObj.Name,
						IsEditable: true,
						Object:     newObj,
					}).Stage(stager.stage)
					sp.Children = append(sp.Children, sh)
					if stager.probeForm != nil {
						stager.probeForm.FillUpFormFromGongstruct(newObj, "SpecObject")
					}
					stager.stage.Commit()
				},
			},
			&tree.Button{
				Name:            sp.Name + "-export-md",
				Icon:            string(buttons.BUTTON_description),
				HasToolTip:      true,
				ToolTipText:     "Export Specification as Markdown (.md)",
				ToolTipPosition: tree.Above,
				OnClick: func() {
					_, _ = stager.ExportSpecificationMarkdown(sp)
				},
			},
		)
		if sp.IsWithHeadingNumbering {
			addReqMenuActionButton(spNode, "Disable Heading Numbering", string(buttons.BUTTON_format_list_numbered), func() {
				sp.IsWithHeadingNumbering = false
				stager.stage.Commit()
			})
		} else {
			addReqMenuActionButton(spNode, "Enable Heading Numbering", string(buttons.BUTTON_format_list_numbered), func() {
				sp.IsWithHeadingNumbering = true
				stager.stage.Commit()
			})
		}
		addReqMenuActionButton(spNode, "Delete Specification", string(buttons.BUTTON_delete), func() {
			if idx := slices.Index(library.Specifications, sp); idx >= 0 {
				library.Specifications = slices.Delete(library.Specifications, idx, idx+1)
			}
			sp.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})
		folder.Children = append(folder.Children, spNode)

		visited := make(map[*SpecHierarchy]bool)
		for idx, child := range sp.Children {
			stager.treeSpecHierarchyNode(library, &sp.Children, child, idx, &spNode.Children, visited)
		}
	}
}

func (stager *Stager) treeSpecHierarchyNode(
	library *Library,
	ownerSlice *[]*SpecHierarchy,
	sh *SpecHierarchy,
	idx int,
	parentChildren *[]*tree.Node,
	visited map[*SpecHierarchy]bool,
) {
	if sh == nil || visited[sh] {
		return
	}
	visited[sh] = true

	label := sh.Name
	if sh.Object != nil {
		label = specObjectDisplayLabel(sh.Object)
	}
	if sh.GetComputedPrefix() != "" {
		label = "[" + sh.GetComputedPrefix() + "] " + label
	}

	shNode := &tree.Node{
		Name:               label,
		IsExpanded:         sh.IsChildrenNodeExpanded || len(sh.Children) > 0,
		IsNodeClickable:    true,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&sh.IsChildrenNodeExpanded),
		OnClick: func(frontNode *tree.Node) {
			if stager.probeForm != nil {
				if sh.Object != nil {
					stager.probeForm.FillUpFormFromGongstruct(sh.Object, "SpecObject")
				} else {
					stager.probeForm.FillUpFormFromGongstruct(sh, "SpecHierarchy")
				}
			}
			clearShapeAppearanceForm(stager)
			stager.stage.CommitWithSuspendedCallbacks()
		},
	}
	if sh.Object != nil {
		addLayoutButtons[*SpecObject, *SpecObjectShape](stager, stager.getCurrentDiagram(), shNode, sh.Object, nil, false)
	}
	if idx > 0 {
		addReqMenuActionButton(shNode, "Move Up", string(buttons.BUTTON_arrow_upward), func() {
			s := *ownerSlice
			if idx > 0 && idx < len(s) {
				s[idx-1], s[idx] = s[idx], s[idx-1]
				stager.stage.Commit()
			}
		})
	}
	if idx < len(*ownerSlice)-1 {
		addReqMenuActionButton(shNode, "Move Down", string(buttons.BUTTON_arrow_downward), func() {
			s := *ownerSlice
			if idx >= 0 && idx < len(s)-1 {
				s[idx], s[idx+1] = s[idx+1], s[idx]
				stager.stage.Commit()
			}
		})
	}
	shNode.Buttons = append(shNode.Buttons, &tree.Button{
		Name:            sh.Identifier + "-add-child",
		Icon:            string(buttons.BUTTON_post_add),
		HasToolTip:      true,
		ToolTipText:     "Add child SpecHierarchy + SpecObject",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			nextIdx := len(library.SpecObjects) + 1
			newObj := (&SpecObject{
				Name: fmt.Sprintf("REQ-%03d", nextIdx),
				PUID: fmt.Sprintf("REQ-%03d", nextIdx),
				Text: "The system shall ...",
			}).Stage(stager.stage)
			if len(library.SpecObjectTypes) > 0 {
				newObj.Type = library.SpecObjectTypes[0]
			}
			library.SpecObjects = append(library.SpecObjects, newObj)
			childSH := (&SpecHierarchy{
				Name:       newObj.Name,
				IsEditable: true,
				Object:     newObj,
			}).Stage(stager.stage)
			sh.Children = append(sh.Children, childSH)
			sh.IsChildrenNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(newObj, "SpecObject")
			}
			stager.stage.Commit()
		},
	})

	*parentChildren = append(*parentChildren, shNode)
	for childIdx, child := range sh.Children {
		stager.treeSpecHierarchyNode(library, &sh.Children, child, childIdx, &shNode.Children, visited)
	}
}

func (stager *Stager) treeSpecObjectsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("SpecObjects (%d)", len(library.SpecObjects)),
		IsExpanded:         library.IsSpecObjectsNodeExpanded || len(library.SpecObjects) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsSpecObjectsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-spec-object",
		Icon:            string(buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add SpecObject",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			nextIdx := len(library.SpecObjects) + 1
			so := (&SpecObject{
				Name: fmt.Sprintf("REQ-%03d", nextIdx),
				PUID: fmt.Sprintf("REQ-%03d", nextIdx),
				Text: "The system shall ...",
			}).Stage(stager.stage)
			if len(library.SpecObjectTypes) > 0 {
				so.Type = library.SpecObjectTypes[0]
			}
			so.SetIsInRenameMode(true)
			library.SpecObjects = append(library.SpecObjects, so)
			library.IsSpecObjectsNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(so, "SpecObject")
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for objIdx, so := range library.SpecObjects {
		obj := so
		idx := objIdx
		node := &tree.Node{
			Name:            specObjectDisplayLabel(obj),
			IsNodeClickable: true,
			IsInEditMode:    obj.GetIsInRenameMode(),
			OnClick:         onNodeClicked(stager, obj),
			OnNameChange:    stager.onNameChange(obj),
		}
		addRenameButton(obj, node, stager)
		addLayoutButtons[*SpecObject, *SpecObjectShape](stager, stager.getCurrentDiagram(), node, obj, nil, false)
		if idx > 0 {
			addReqMenuActionButton(node, "Move Up", string(buttons.BUTTON_arrow_upward), func() {
				if idx > 0 && idx < len(library.SpecObjects) {
					library.SpecObjects[idx-1], library.SpecObjects[idx] = library.SpecObjects[idx], library.SpecObjects[idx-1]
					stager.stage.Commit()
				}
			})
		}
		if idx < len(library.SpecObjects)-1 {
			addReqMenuActionButton(node, "Move Down", string(buttons.BUTTON_arrow_downward), func() {
				if idx >= 0 && idx < len(library.SpecObjects)-1 {
					library.SpecObjects[idx], library.SpecObjects[idx+1] = library.SpecObjects[idx+1], library.SpecObjects[idx]
					stager.stage.Commit()
				}
			})
		}
		node.Buttons = append(node.Buttons, &tree.Button{
			Name:            obj.Identifier + "-delete",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete SpecObject",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				if idx := slices.Index(library.SpecObjects, obj); idx >= 0 {
					library.SpecObjects = slices.Delete(library.SpecObjects, idx, idx+1)
				}
				obj.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		folder.Children = append(folder.Children, node)
	}
}

func (stager *Stager) treeSpecRelationsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("SpecRelations (%d)", len(library.SpecRelations)),
		IsExpanded:         library.IsSpecRelationsNodeExpanded || len(library.SpecRelations) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsSpecRelationsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-spec-relation",
		Icon:            string(buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add SpecRelation",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			sr := (&SpecRelation{
				Name: fmt.Sprintf("REL-%03d", len(library.SpecRelations)+1),
			}).Stage(stager.stage)
			if len(library.SpecRelationTypes) > 0 {
				sr.Type = library.SpecRelationTypes[0]
			}
			if len(library.SpecObjects) >= 2 {
				sr.Source = library.SpecObjects[0]
				sr.Target = library.SpecObjects[1]
			}
			library.SpecRelations = append(library.SpecRelations, sr)
			library.IsSpecRelationsNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(sr, "SpecRelation")
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, sr := range library.SpecRelations {
		rel := sr
		node := &tree.Node{
			Name:            specRelationDisplayLabel(rel),
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, rel),
		}
		node.Buttons = append(node.Buttons, &tree.Button{
			Name:            rel.Identifier + "-delete",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete SpecRelation",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				if idx := slices.Index(library.SpecRelations, rel); idx >= 0 {
					library.SpecRelations = slices.Delete(library.SpecRelations, idx, idx+1)
				}
				rel.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		folder.Children = append(folder.Children, node)
	}
}

func (stager *Stager) treeSpecTypesFolder(library *Library, parentChildren *[]*tree.Node) {
	total := len(library.SpecObjectTypes) + len(library.SpecificationTypes) + len(library.SpecRelationTypes)
	folder := &tree.Node{
		Name:               fmt.Sprintf("SpecTypes (%d)", total),
		IsExpanded:         library.IsSpecTypesNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsSpecTypesNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	for _, sot := range library.SpecObjectTypes {
		t := sot
		n := &tree.Node{
			Name:            "SpecObjectType: " + t.Name,
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, t),
		}
		for _, ad := range t.SpecAttributes {
			attr := ad
			n.Children = append(n.Children, &tree.Node{
				Name:            attr.Name,
				IsNodeClickable: true,
				OnClick:         onNodeClicked(stager, attr),
			})
		}
		folder.Children = append(folder.Children, n)
	}
	for _, spt := range library.SpecificationTypes {
		t := spt
		folder.Children = append(folder.Children, &tree.Node{
			Name:            "SpecificationType: " + t.Name,
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, t),
		})
	}
	for _, srt := range library.SpecRelationTypes {
		t := srt
		folder.Children = append(folder.Children, &tree.Node{
			Name:            "SpecRelationType: " + t.Name,
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, t),
		})
	}
}

func (stager *Stager) treeDatatypesFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Datatypes (%d)", len(library.DatatypeDefinitions)),
		IsExpanded:         library.IsDatatypesNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDatatypesNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	for _, dt := range library.DatatypeDefinitions {
		d := dt
		n := &tree.Node{
			Name:            fmt.Sprintf("%s (%s)", d.Name, d.Kind),
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, d),
		}
		for _, ev := range d.SpecifiedValues {
			v := ev
			n.Children = append(n.Children, &tree.Node{
				Name:            fmt.Sprintf("%d: %s", v.Key, v.Name),
				IsNodeClickable: true,
				OnClick:         onNodeClicked(stager, v),
			})
		}
		folder.Children = append(folder.Children, n)
	}
}

func specObjectDisplayLabel(so *SpecObject) string {
	if so == nil {
		return "(nil)"
	}
	base := so.Name
	if so.ChapterName != "" {
		base = fmt.Sprintf("%s — %s", so.Name, so.ChapterName)
	} else if so.Text != "" {
		snippet := strings.TrimSpace(strings.ReplaceAll(so.Text, "\n", " "))
		if len(snippet) > 48 {
			snippet = snippet[:45] + "..."
		}
		base = fmt.Sprintf("%s: %s", so.Name, snippet)
	}
	var badges []string
	if len(so.IF_to_allocations) > 0 {
		badges = append(badges, fmt.Sprintf("alloc:%d", len(so.IF_to_allocations)))
	}
	if len(so.IF_to_verifications) > 0 {
		badges = append(badges, fmt.Sprintf("verif:%d", len(so.IF_to_verifications)))
	}
	if len(badges) > 0 {
		base += " [" + strings.Join(badges, ", ") + "]"
	}
	return base
}

func specRelationDisplayLabel(sr *SpecRelation) string {
	if sr == nil {
		return "(nil)"
	}
	src := "?"
	if sr.Source != nil {
		src = sr.Source.Name
	}
	dst := "?"
	if sr.Target != nil {
		dst = sr.Target.Name
	}
	stereo := ""
	if sr.Type != nil && sr.Type.Name != "" {
		stereo = "«" + sr.Type.Name + "» "
	}
	return fmt.Sprintf("%s%s (%s -> %s)", stereo, sr.Name, src, dst)
}

func addReqMenuActionButton(node *tree.Node, tooltip, icon string, onClick func()) {
	btn := &tree.Button{
		Name:            tooltip,
		Icon:            icon,
		ToolTipText:     tooltip,
		HasToolTip:      true,
		ToolTipPosition: tree.Above,
		OnClick:         onClick,
	}
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}
	node.Menu.Buttons = append(node.Menu.Buttons, btn)
}

func addLayoutButtons[AT interface {
	AbstractType
	comparable
}, CT LayoutConcreteType](
	stager *Stager,
	diagram *DiagramReq,
	node *tree.Node,
	abstractElement AT,
	concreteShape CT,
	hasConcreteShape bool,
) {
	recomputeLayout := func() {
		if diagram != nil {
			diagram.Layout(stager)
		} else if activeDiag := stager.getCurrentDiagram(); activeDiag != nil {
			activeDiag.Layout(stager)
		}
	}

	if treeNode, ok := any(abstractElement).(TreeAbstractType); ok {
		toggleAbstractLayoutButton := &tree.Button{
			Name: "Toggle Abstract Layout Direction to " + func() string {
				if treeNode.GetLayoutDirection() == Vertical {
					return "Horizontal"
				}
				return "Vertical"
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

		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		node.Menu.Buttons = append(node.Menu.Buttons, toggleDifferentButton)
	}
}

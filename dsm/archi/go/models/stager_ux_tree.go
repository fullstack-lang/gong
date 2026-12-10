package models

import (
	"embed"
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var DataFS *embed.FS

func (stager *Stager) isTreeKeyExpanded(key string, defaultOpen bool) bool {
	if stager.expandedTreeKeys == nil {
		return defaultOpen
	}
	v, exists := stager.expandedTreeKeys[key]
	if !exists {
		return defaultOpen
	}
	return v
}

func (stager *Stager) onTreeKeyExpandedChange(key string) func(bool) {
	return func(isExpanded bool) {
		if stager.expandedTreeKeys == nil {
			stager.expandedTreeKeys = make(map[string]bool)
		}
		stager.expandedTreeKeys[key] = isExpanded
		stager.ux_tree()
	}
}

func (stager *Stager) ux_tree() {
	stager.treeStage.Reset()

	rootLibrary := stager.getRootLibrary()
	if rootLibrary == nil {
		stager.treeStage.Commit()
		return
	}

	treeInstance := &tree.Tree{
		Name:       "Archi Correspondence Tree",
		HaveSearch: true,
	}

	if stager.probeForm != nil && !stager.IsEmbedded() {
		stager.probeForm.AddCommitNavigationNode(func(gni GongNodeIF) {
			treeInstance.RootNodes = append(treeInstance.RootNodes, gni.(*tree.Node))
		})
	}

	stager.treeLibrary(treeInstance, rootLibrary, &treeInstance.RootNodes)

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
					Icon: string(tree_buttons.BUTTON_file_open),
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

	EnsureRenameIsFirstOnTree(treeInstance)

	stager.treeStage.StageBranch(treeInstance)
	stager.treeStage.Commit()
}

func (stager *Stager) treeLibrary(treeInstance *tree.Tree, library *Library, parentNodes *[]*tree.Node) {
	if library == nil {
		return
	}
	name := library.Name
	if name == "" {
		name = "Process-Structure Correspondence Library"
	}
	libraryNode := &tree.Node{
		Name:                 name,
		IsExpanded:           true,
		IsNodeClickable:      true,
		IsInEditMode:         library.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_local_library),
	}
	*parentNodes = append(*parentNodes, libraryNode)

	addRenameButton(library, libraryNode, stager)
	libraryNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&library.IsExpanded)
	libraryNode.OnNameChange = stager.onNameChange(library)
	libraryNode.OnClick = onNodeClicked(stager, library)

	stager.treeDiagramsFolder(library, &libraryNode.Children)
	stager.treeResourceAllocationsFolder(library, &libraryNode.Children)
	stager.treeDataCorrespondencesFolder(library, &libraryNode.Children)
	stager.treeStructureToProcessFolder(library, &libraryNode.Children)
	stager.treeProcessToStructureFolder(library, &libraryNode.Children)

	confSubLibraries := ItemButtonConfiguration[
		Library, *Library,
		Library, *Library,
	]{
		parentNode:                         libraryNode,
		sliceForNewAddedItem:               &library.SubLibraries,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &library.IsExpanded,
		IsButtonInMenu:                     true,
	}
	addCreateItemButton(stager, confSubLibraries)

	for _, subLibrary := range library.SubLibraries {
		stager.treeLibrary(treeInstance, subLibrary, &libraryNode.Children)
	}

	EnsureRenameIsFirst(libraryNode)
}

func isEndpointReferencedOnDiagram(d *DiagramArchi, ep any) bool {
	if d == nil || ep == nil {
		return false
	}
	for _, sh := range d.ResourceAllocation_Shapes {
		if sh != nil && sh.ResourceAllocation != nil && !sh.GetIsHidden() {
			if allocContainsEndpoint(sh.ResourceAllocation, ep) {
				return true
			}
		}
	}
	for _, sh := range d.DataCorrespondence_Shapes {
		if sh != nil && sh.DataCorrespondence != nil && !sh.GetIsHidden() {
			switch x := ep.(type) {
			case *process.Data:
				if slices.Contains(sh.DataCorrespondence.ProcessDatas, x) {
					return true
				}
			case *structure.Data:
				if slices.Contains(sh.DataCorrespondence.StructureDatas, x) {
					return true
				}
			}
		}
	}
	return false
}

func (stager *Stager) treeDiagramsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Diagrams (%d)", len(library.Diagrams)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsDiagramsNodeExpanded || len(library.Diagrams) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDiagramsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-correspondence-diagram",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Correspondence Diagram",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			for _, d := range library.Diagrams {
				d.IsChecked = false
			}
			diag := (&DiagramArchi{
				Name:                              fmt.Sprintf("Correspondence Diagram %d", len(library.Diagrams)+1),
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
			}).Stage(stager.stage)
			diag.SetIsInRenameMode(true)
			library.Diagrams = append(library.Diagrams, diag)
			library.IsDiagramsNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(diag, "DiagramArchi")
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
				} else {
					d.IsChecked = false
				}
				stager.stage.Commit()
			},
		}
		addRenameButton(d, dNode, stager)

		editButton := &tree.Button{
			Name:            "Diagram Editability",
			Icon:            string(tree_buttons.BUTTON_edit),
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			ToolTipText:     "Edit diagram",
			OnClick: func() {
				d.IsEditable_ = !d.IsEditable_
				stager.stage.Commit()
			},
		}
		if d.IsEditable_ {
			editButton.Icon = string(tree_buttons.BUTTON_edit_off)
			editButton.ToolTipText = "Stop editing diagram"
		}
		dNode.Buttons = append(dNode.Buttons, editButton)

		folder.Children = append(folder.Children, dNode)

		// 1. Process Elements on Diagram
		stager.treeDiagramProcessElements(d, &dNode.Children)

		// 2. Resource Allocations on Diagram
		allocsInDiag := make(map[*ResourceAllocation]*ResourceAllocationShape)
		for _, sh := range d.ResourceAllocation_Shapes {
			if sh != nil && sh.ResourceAllocation != nil {
				allocsInDiag[sh.ResourceAllocation] = sh
			}
		}
		allocsSub := &tree.Node{
			Name:               fmt.Sprintf("Resource Allocations on Diagram (%d/%d)", len(allocsInDiag), len(library.ResourceAllocations)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         d.IsResourceAllocationsNodeExpanded,
			OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsResourceAllocationsNodeExpanded),
		}
		dNode.Children = append(dNode.Children, allocsSub)

		for idx, alloc := range library.ResourceAllocations {
			a := alloc
			rowIdx := idx
			existingShape := allocsInDiag[a]
			chkNode := &tree.Node{
				Name:              resourceAllocationDisplayLabel(a, false),
				HasCheckboxButton: true,
				IsChecked:         existingShape != nil && !existingShape.GetIsHidden(),
				IsNodeClickable:   true,
				OnClick: func(frontNode *tree.Node) {
					if stager.probeForm != nil {
						stager.probeForm.FillUpFormFromGongstruct(a, "ResourceAllocation")
					}
					if existingShape != nil {
						fillUpShapeAppearanceForm(stager, existingShape)
					} else {
						clearShapeAppearanceForm(stager)
					}
					stager.stage.CommitWithSuspendedCallbacks()
				},
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						if existingShape != nil {
							existingShape.SetIsHidden(false)
						} else {
							sh := (&ResourceAllocationShape{
								Name:               a.Name + "-" + d.Name,
								ResourceAllocation: a,
							}).Stage(stager.stage)
							sh.SetX(485)
							sh.SetY(90 + float64(rowIdx)*126)
							sh.SetWidth(d.GetDefaultBoxWidth())
							sh.SetHeight(d.GetDefaultBoxHeigth())
							d.ResourceAllocation_Shapes = append(d.ResourceAllocation_Shapes, sh)
						}
						stager.stage.Commit()
					} else if existingShape != nil {
						existingShape.Unstage(stager.stage)
						d.ResourceAllocation_Shapes = slices.DeleteFunc(d.ResourceAllocation_Shapes, func(cand *ResourceAllocationShape) bool {
							return cand == existingShape
						})
						stager.stage.Commit()
					}
				},
			}
			allocsSub.Children = append(allocsSub.Children, chkNode)
		}

		// 3. Data Correspondences on Diagram
		corrsInDiag := make(map[*DataCorrespondence]*DataCorrespondenceShape)
		for _, sh := range d.DataCorrespondence_Shapes {
			if sh != nil && sh.DataCorrespondence != nil {
				corrsInDiag[sh.DataCorrespondence] = sh
			}
		}
		corrsSub := &tree.Node{
			Name:               fmt.Sprintf("Data Correspondences on Diagram (%d/%d)", len(corrsInDiag), len(library.DataCorrespondences)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         d.IsDataCorrespondencesNodeExpanded,
			OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsDataCorrespondencesNodeExpanded),
		}
		dNode.Children = append(dNode.Children, corrsSub)

		baseY := 90 + float64(len(library.ResourceAllocations))*126 + 30
		for idx, corr := range library.DataCorrespondences {
			c := corr
			rowIdx := idx
			existingShape := corrsInDiag[c]
			chkNode := &tree.Node{
				Name:              dataCorrespondenceDisplayLabel(c, false),
				HasCheckboxButton: true,
				IsChecked:         existingShape != nil && !existingShape.GetIsHidden(),
				IsNodeClickable:   true,
				OnClick: func(frontNode *tree.Node) {
					if stager.probeForm != nil {
						stager.probeForm.FillUpFormFromGongstruct(c, "DataCorrespondence")
					}
					if existingShape != nil {
						fillUpShapeAppearanceForm(stager, existingShape)
					} else {
						clearShapeAppearanceForm(stager)
					}
					stager.stage.CommitWithSuspendedCallbacks()
				},
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						if existingShape != nil {
							existingShape.SetIsHidden(false)
						} else {
							sh := (&DataCorrespondenceShape{
								Name:               c.Name + "-" + d.Name,
								DataCorrespondence: c,
							}).Stage(stager.stage)
							sh.SetX(485)
							sh.SetY(baseY + float64(rowIdx)*126)
							sh.SetWidth(d.GetDefaultBoxWidth())
							sh.SetHeight(d.GetDefaultBoxHeigth())
							d.DataCorrespondence_Shapes = append(d.DataCorrespondence_Shapes, sh)
						}
						stager.stage.Commit()
					} else if existingShape != nil {
						existingShape.Unstage(stager.stage)
						d.DataCorrespondence_Shapes = slices.DeleteFunc(d.DataCorrespondence_Shapes, func(cand *DataCorrespondenceShape) bool {
							return cand == existingShape
						})
						stager.stage.Commit()
					}
				},
			}
			corrsSub.Children = append(corrsSub.Children, chkNode)
		}

		// 4. Structure Elements on Diagram
		stager.treeDiagramStructureElements(d, &dNode.Children)
	}
}

func (stager *Stager) treeDiagramProcessElements(d *DiagramArchi, parentChildren *[]*tree.Node) {
	if stager.stage.ProcessStage == nil {
		return
	}
	pStage := stager.stage.ProcessStage
	participants := pStage.GetInstancesByOrder[*process.Participant]()
	resources := pStage.GetInstancesByOrder[*process.Resource]()
	datas := pStage.GetInstancesByOrder[*process.Data]()

	partShapes := make(map[*process.Participant]*ProcessParticipantShape)
	visibleCount := 0
	for _, sh := range d.ProcessParticipant_Shapes {
		if sh != nil && sh.Participant != nil {
			partShapes[sh.Participant] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}
	resShapes := make(map[*process.Resource]*ProcessResourceShape)
	for _, sh := range d.ProcessResource_Shapes {
		if sh != nil && sh.Resource != nil {
			resShapes[sh.Resource] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}
	dataShapes := make(map[*process.Data]*ProcessDataShape)
	for _, sh := range d.ProcessData_Shapes {
		if sh != nil && sh.Data != nil {
			dataShapes[sh.Data] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}

	totalCount := len(participants) + len(resources) + len(datas)
	procSub := &tree.Node{
		Name:               fmt.Sprintf("Process Elements on Diagram (%d/%d)", visibleCount, totalCount),
		FontStyle:          tree.ITALIC,
		IsExpanded:         d.IsProcessElementsNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsProcessElementsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, procSub)

	for _, p := range participants {
		item := p
		existing := partShapes[item]
		procSub.Children = append(procSub.Children, &tree.Node{
			Name:              "Participant: " + item.Name,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "Participant")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&ProcessParticipantShape{
							Name:        item.Name + "-" + d.Name,
							Participant: item,
						}).Stage(stager.stage)
						sh.SetX(defaultLeftEndpointX)
						sh.SetY(nextLeftSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.ProcessParticipant_Shapes = append(d.ProcessParticipant_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.ProcessParticipant_Shapes = slices.DeleteFunc(d.ProcessParticipant_Shapes, func(c *ProcessParticipantShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}

	for _, r := range resources {
		item := r
		existing := resShapes[item]
		procSub.Children = append(procSub.Children, &tree.Node{
			Name:              "Resource: " + item.Name,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "Resource")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&ProcessResourceShape{
							Name:     item.Name + "-" + d.Name,
							Resource: item,
						}).Stage(stager.stage)
						sh.SetX(defaultLeftEndpointX)
						sh.SetY(nextLeftSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.ProcessResource_Shapes = append(d.ProcessResource_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.ProcessResource_Shapes = slices.DeleteFunc(d.ProcessResource_Shapes, func(c *ProcessResourceShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}

	for _, pd := range datas {
		item := pd
		existing := dataShapes[item]
		procSub.Children = append(procSub.Children, &tree.Node{
			Name:              "Data: " + item.Name,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "Data")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&ProcessDataShape{
							Name: item.Name + "-" + d.Name,
							Data: item,
						}).Stage(stager.stage)
						sh.SetX(defaultLeftEndpointX)
						sh.SetY(nextLeftSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.ProcessData_Shapes = append(d.ProcessData_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.ProcessData_Shapes = slices.DeleteFunc(d.ProcessData_Shapes, func(c *ProcessDataShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}
}

func (stager *Stager) treeDiagramStructureElements(d *DiagramArchi, parentChildren *[]*tree.Node) {
	if stager.stage.StructureStage == nil {
		return
	}
	sStage := stager.stage.StructureStage
	systems := sStage.GetInstancesByOrder[*structure.System]()
	parts := sStage.GetInstancesByOrder[*structure.Part]()
	datas := sStage.GetInstancesByOrder[*structure.Data]()

	sysShapes := make(map[*structure.System]*StructureSystemShape)
	visibleCount := 0
	for _, sh := range d.StructureSystem_Shapes {
		if sh != nil && sh.System != nil {
			sysShapes[sh.System] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}
	partShapes := make(map[*structure.Part]*StructurePartShape)
	for _, sh := range d.StructurePart_Shapes {
		if sh != nil && sh.Part != nil {
			partShapes[sh.Part] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}
	dataShapes := make(map[*structure.Data]*StructureDataShape)
	for _, sh := range d.StructureData_Shapes {
		if sh != nil && sh.Data != nil {
			dataShapes[sh.Data] = sh
			if !sh.GetIsHidden() {
				visibleCount++
			}
		}
	}

	totalCount := len(systems) + len(parts) + len(datas)
	structSub := &tree.Node{
		Name:               fmt.Sprintf("Structure Elements on Diagram (%d/%d)", visibleCount, totalCount),
		FontStyle:          tree.ITALIC,
		IsExpanded:         d.IsStructureElementsNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&d.IsStructureElementsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, structSub)

	rightX := defaultRightEndpointX(d.Width)

	for _, s := range systems {
		item := s
		existing := sysShapes[item]
		structSub.Children = append(structSub.Children, &tree.Node{
			Name:              "System: " + item.Name,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "System")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&StructureSystemShape{
							Name:   item.Name + "-" + d.Name,
							System: item,
						}).Stage(stager.stage)
						sh.SetX(rightX)
						sh.SetY(nextRightSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.StructureSystem_Shapes = append(d.StructureSystem_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.StructureSystem_Shapes = slices.DeleteFunc(d.StructureSystem_Shapes, func(c *StructureSystemShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}

	for _, pt := range parts {
		item := pt
		existing := partShapes[item]
		lbl := item.Name
		if item.Type != nil && item.Type.Name != "" {
			lbl += " : " + item.Type.Name
		}
		structSub.Children = append(structSub.Children, &tree.Node{
			Name:              "Part: " + lbl,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "Part")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&StructurePartShape{
							Name: item.Name + "-" + d.Name,
							Part: item,
						}).Stage(stager.stage)
						sh.SetX(rightX)
						sh.SetY(nextRightSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.StructurePart_Shapes = append(d.StructurePart_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.StructurePart_Shapes = slices.DeleteFunc(d.StructurePart_Shapes, func(c *StructurePartShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}

	for _, sd := range datas {
		item := sd
		existing := dataShapes[item]
		structSub.Children = append(structSub.Children, &tree.Node{
			Name:              "Data: " + item.Name,
			HasCheckboxButton: true,
			IsChecked:         existing != nil && !existing.GetIsHidden(),
			IsNodeClickable:   true,
			OnClick: func(*tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(item, "Data")
				}
				if existing != nil {
					fillUpShapeAppearanceForm(stager, existing)
				} else {
					clearShapeAppearanceForm(stager)
				}
			},
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					if existing != nil {
						existing.SetIsHidden(false)
					} else {
						sh := (&StructureDataShape{
							Name: item.Name + "-" + d.Name,
							Data: item,
						}).Stage(stager.stage)
						sh.SetX(rightX)
						sh.SetY(nextRightSlotY(d))
						sh.SetWidth(defaultEndpointWidth)
						sh.SetHeight(defaultEndpointHeight)
						d.StructureData_Shapes = append(d.StructureData_Shapes, sh)
					}
					stager.stage.Commit()
				} else if existing != nil {
					if isEndpointReferencedOnDiagram(d, item) {
						existing.SetIsHidden(true)
					} else {
						existing.Unstage(stager.stage)
						d.StructureData_Shapes = slices.DeleteFunc(d.StructureData_Shapes, func(c *StructureDataShape) bool { return c == existing })
					}
					stager.stage.Commit()
				}
			},
		})
	}
}

func (stager *Stager) treeResourceAllocationsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Resource Allocations (%d)", len(library.ResourceAllocations)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsResourceAllocationsNodeExpanded || len(library.ResourceAllocations) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsResourceAllocationsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	confAlloc := ItemButtonConfiguration[
		ResourceAllocation, *ResourceAllocation,
		Library, *Library,
	]{
		parentNode:                         folder,
		sliceForNewAddedItem:               &library.ResourceAllocations,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &library.IsResourceAllocationsNodeExpanded,
		parentElement:                      library,
	}
	cbAlloc := addCreateItemButton(stager, confAlloc)
	cbAlloc.OnBeforeCommit = func() {
		if cbAlloc.createdItem != nil {
			cbAlloc.createdItem.Role = ALLOC_REALIZES
			cbAlloc.createdItem.SetOwningLibrary(library)
			if diag := stager.getCurrentDiagram(); diag != nil {
				sh := (&ResourceAllocationShape{
					Name:               cbAlloc.createdItem.Name + "-" + diag.Name,
					ResourceAllocation: cbAlloc.createdItem,
				}).Stage(stager.stage)
				sh.SetX(485)
				sh.SetY(90 + float64(len(diag.ResourceAllocation_Shapes))*126)
				sh.SetWidth(diag.GetDefaultBoxWidth())
				sh.SetHeight(diag.GetDefaultBoxHeigth())
				diag.ResourceAllocation_Shapes = append(diag.ResourceAllocation_Shapes, sh)
			}
		}
	}

	var allParticipants []*process.Participant
	var allResources []*process.Resource
	if stager.stage.ProcessStage != nil {
		allParticipants = stager.stage.ProcessStage.GetInstancesByOrder[*process.Participant]()
		allResources = stager.stage.ProcessStage.GetInstancesByOrder[*process.Resource]()
	}
	var allSystems []*structure.System
	var allParts []*structure.Part
	if stager.stage.StructureStage != nil {
		allSystems = stager.stage.StructureStage.GetInstancesByOrder[*structure.System]()
		allParts = stager.stage.StructureStage.GetInstancesByOrder[*structure.Part]()
	}

	for idx, alloc := range library.ResourceAllocations {
		a := alloc
		keyPrefix := fmt.Sprintf("alloc-%d-", idx)
		aNode := &tree.Node{
			Name:               resourceAllocationDisplayLabel(a, a.GetIsInRenameMode()),
			IsExpanded:         slices.Contains(library.ResourceAllocationsWhoseNodeIsExpanded, a),
			IsNodeClickable:    true,
			IsInEditMode:       a.GetIsInRenameMode(),
			OnClick:            onNodeClicked(stager, a),
			OnNameChange:       stager.onNameChange(a),
			OnIsExpandedChange: onIsExpandedChangeSlice(stager, a, &library.ResourceAllocationsWhoseNodeIsExpanded),
		}
		addRenameButton(a, aNode, stager)
		addDeleteElementMenuButton(stager, aNode, "Delete Resource Allocation", func() {
			library.ResourceAllocations = slices.DeleteFunc(library.ResourceAllocations, func(cand *ResourceAllocation) bool { return cand == a })
			a.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})
		folder.Children = append(folder.Children, aNode)

		partSubKey := keyPrefix + "pp"
		partSub := &tree.Node{
			Name:               fmt.Sprintf("Process Participants (%d/%d)", len(a.ProcessParticipants), len(allParticipants)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(partSubKey, len(a.ProcessParticipants) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(partSubKey),
		}
		aNode.Children = append(aNode.Children, partSub)
		for _, p := range allParticipants {
			partInst := p
			checked := slices.Contains(a.ProcessParticipants, partInst)
			partSub.Children = append(partSub.Children, &tree.Node{
				Name:              partInst.Name,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, partInst, "Participant"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(a.ProcessParticipants, partInst) {
						a.ProcessParticipants = append(a.ProcessParticipants, partInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), partInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(a.ProcessParticipants, partInst) {
						a.ProcessParticipants = slices.DeleteFunc(a.ProcessParticipants, func(cand *process.Participant) bool { return cand == partInst })
						stager.stage.Commit()
					}
				},
			})
		}

		resSubKey := keyPrefix + "pr"
		resSub := &tree.Node{
			Name:               fmt.Sprintf("Process Resources (%d/%d)", len(a.ProcessResources), len(allResources)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(resSubKey, len(a.ProcessResources) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(resSubKey),
		}
		aNode.Children = append(aNode.Children, resSub)
		for _, r := range allResources {
			resInst := r
			checked := slices.Contains(a.ProcessResources, resInst)
			resSub.Children = append(resSub.Children, &tree.Node{
				Name:              resInst.Name,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, resInst, "Resource"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(a.ProcessResources, resInst) {
						a.ProcessResources = append(a.ProcessResources, resInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), resInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(a.ProcessResources, resInst) {
						a.ProcessResources = slices.DeleteFunc(a.ProcessResources, func(cand *process.Resource) bool { return cand == resInst })
						stager.stage.Commit()
					}
				},
			})
		}

		sysSubKey := keyPrefix + "ss"
		sysSub := &tree.Node{
			Name:               fmt.Sprintf("Structure Systems (%d/%d)", len(a.StructureSystems), len(allSystems)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(sysSubKey, len(a.StructureSystems) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(sysSubKey),
		}
		aNode.Children = append(aNode.Children, sysSub)
		for _, s := range allSystems {
			sysInst := s
			checked := slices.Contains(a.StructureSystems, sysInst)
			sysSub.Children = append(sysSub.Children, &tree.Node{
				Name:              sysInst.Name,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, sysInst, "System"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(a.StructureSystems, sysInst) {
						a.StructureSystems = append(a.StructureSystems, sysInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), sysInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(a.StructureSystems, sysInst) {
						a.StructureSystems = slices.DeleteFunc(a.StructureSystems, func(cand *structure.System) bool { return cand == sysInst })
						stager.stage.Commit()
					}
				},
			})
		}

		ptSubKey := keyPrefix + "sp"
		ptSub := &tree.Node{
			Name:               fmt.Sprintf("Structure Parts (%d/%d)", len(a.StructureParts), len(allParts)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(ptSubKey, len(a.StructureParts) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(ptSubKey),
		}
		aNode.Children = append(aNode.Children, ptSub)
		for _, pt := range allParts {
			ptInst := pt
			lbl := ptInst.Name
			if ptInst.Type != nil && ptInst.Type.Name != "" {
				lbl += " : " + ptInst.Type.Name
			}
			checked := slices.Contains(a.StructureParts, ptInst)
			ptSub.Children = append(ptSub.Children, &tree.Node{
				Name:              lbl,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, ptInst, "Part"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(a.StructureParts, ptInst) {
						a.StructureParts = append(a.StructureParts, ptInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), ptInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(a.StructureParts, ptInst) {
						a.StructureParts = slices.DeleteFunc(a.StructureParts, func(cand *structure.Part) bool { return cand == ptInst })
						stager.stage.Commit()
					}
				},
			})
		}
	}
}

func (stager *Stager) treeDataCorrespondencesFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Data Correspondences (%d)", len(library.DataCorrespondences)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsDataCorrespondencesNodeExpanded || len(library.DataCorrespondences) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDataCorrespondencesNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	confCorr := ItemButtonConfiguration[
		DataCorrespondence, *DataCorrespondence,
		Library, *Library,
	]{
		parentNode:                         folder,
		sliceForNewAddedItem:               &library.DataCorrespondences,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &library.IsDataCorrespondencesNodeExpanded,
		parentElement:                      library,
	}
	cbCorr := addCreateItemButton(stager, confCorr)
	cbCorr.OnBeforeCommit = func() {
		if cbCorr.createdItem != nil {
			cbCorr.createdItem.MappingKind = DATA_EQUIVALENT
			cbCorr.createdItem.SetOwningLibrary(library)
			if diag := stager.getCurrentDiagram(); diag != nil {
				sh := (&DataCorrespondenceShape{
					Name:               cbCorr.createdItem.Name + "-" + diag.Name,
					DataCorrespondence: cbCorr.createdItem,
				}).Stage(stager.stage)
				sh.SetX(485)
				sh.SetY(90 + float64(len(diag.ResourceAllocation_Shapes)+len(diag.DataCorrespondence_Shapes))*126)
				sh.SetWidth(diag.GetDefaultBoxWidth())
				sh.SetHeight(diag.GetDefaultBoxHeigth())
				diag.DataCorrespondence_Shapes = append(diag.DataCorrespondence_Shapes, sh)
			}
		}
	}

	var allProcDatas []*process.Data
	if stager.stage.ProcessStage != nil {
		allProcDatas = stager.stage.ProcessStage.GetInstancesByOrder[*process.Data]()
	}
	var allStructDatas []*structure.Data
	if stager.stage.StructureStage != nil {
		allStructDatas = stager.stage.StructureStage.GetInstancesByOrder[*structure.Data]()
	}

	for idx, corr := range library.DataCorrespondences {
		c := corr
		keyPrefix := fmt.Sprintf("corr-%d-", idx)
		cNode := &tree.Node{
			Name:               dataCorrespondenceDisplayLabel(c, c.GetIsInRenameMode()),
			IsExpanded:         slices.Contains(library.DataCorrespondencesWhoseNodeIsExpanded, c),
			IsNodeClickable:    true,
			IsInEditMode:       c.GetIsInRenameMode(),
			OnClick:            onNodeClicked(stager, c),
			OnNameChange:       stager.onNameChange(c),
			OnIsExpandedChange: onIsExpandedChangeSlice(stager, c, &library.DataCorrespondencesWhoseNodeIsExpanded),
		}
		addRenameButton(c, cNode, stager)
		addDeleteElementMenuButton(stager, cNode, "Delete Data Correspondence", func() {
			library.DataCorrespondences = slices.DeleteFunc(library.DataCorrespondences, func(cand *DataCorrespondence) bool { return cand == c })
			c.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})
		folder.Children = append(folder.Children, cNode)

		pdSubKey := keyPrefix + "pd"
		pdSub := &tree.Node{
			Name:               fmt.Sprintf("Process Datas (%d/%d)", len(c.ProcessDatas), len(allProcDatas)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(pdSubKey, len(c.ProcessDatas) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(pdSubKey),
		}
		cNode.Children = append(cNode.Children, pdSub)
		for _, pd := range allProcDatas {
			pdInst := pd
			lbl := pdInst.Name
			if pdInst.Acronym != "" {
				lbl = pdInst.Acronym + " (" + pdInst.Name + ")"
			}
			checked := slices.Contains(c.ProcessDatas, pdInst)
			pdSub.Children = append(pdSub.Children, &tree.Node{
				Name:              lbl,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, pdInst, "Data"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(c.ProcessDatas, pdInst) {
						c.ProcessDatas = append(c.ProcessDatas, pdInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), pdInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(c.ProcessDatas, pdInst) {
						c.ProcessDatas = slices.DeleteFunc(c.ProcessDatas, func(cand *process.Data) bool { return cand == pdInst })
						stager.stage.Commit()
					}
				},
			})
		}

		sdSubKey := keyPrefix + "sd"
		sdSub := &tree.Node{
			Name:               fmt.Sprintf("Structure Datas (%d/%d)", len(c.StructureDatas), len(allStructDatas)),
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(sdSubKey, len(c.StructureDatas) > 0),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(sdSubKey),
		}
		cNode.Children = append(cNode.Children, sdSub)
		for _, sd := range allStructDatas {
			sdInst := sd
			lbl := sdInst.Name
			if sdInst.Acronym != "" {
				lbl = sdInst.Acronym + " (" + sdInst.Name + ")"
			}
			checked := slices.Contains(c.StructureDatas, sdInst)
			sdSub.Children = append(sdSub.Children, &tree.Node{
				Name:              lbl,
				HasCheckboxButton: true,
				IsChecked:         checked,
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, sdInst, "Data"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked && !slices.Contains(c.StructureDatas, sdInst) {
						c.StructureDatas = append(c.StructureDatas, sdInst)
						unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), sdInst)
						stager.stage.Commit()
					} else if !isChecked && slices.Contains(c.StructureDatas, sdInst) {
						c.StructureDatas = slices.DeleteFunc(c.StructureDatas, func(cand *structure.Data) bool { return cand == sdInst })
						stager.stage.Commit()
					}
				},
			})
		}
	}
}

func areAllocEndpointsPaired(stage *Stage, procItem any, structItem any) bool {
	for _, a := range stage.GetInstancesByOrder[*ResourceAllocation]() {
		if allocContainsEndpoint(a, procItem) && allocContainsEndpoint(a, structItem) {
			return true
		}
	}
	return false
}

func areDataEndpointsPaired(stage *Stage, pd *process.Data, sd *structure.Data) bool {
	for _, c := range stage.GetInstancesByOrder[*DataCorrespondence]() {
		if slices.Contains(c.ProcessDatas, pd) && slices.Contains(c.StructureDatas, sd) {
			return true
		}
	}
	return false
}

// treeStructureToProcessFolder provides direct Structure -> Process mapping checkboxes in the Archi tree.
func (stager *Stager) treeStructureToProcessFolder(library *Library, parentChildren *[]*tree.Node) {
	if stager.stage.StructureStage == nil || stager.stage.ProcessStage == nil {
		return
	}
	systems := stager.stage.StructureStage.GetInstancesByOrder[*structure.System]()
	parts := stager.stage.StructureStage.GetInstancesByOrder[*structure.Part]()
	sDatas := stager.stage.StructureStage.GetInstancesByOrder[*structure.Data]()

	participants := stager.stage.ProcessStage.GetInstancesByOrder[*process.Participant]()
	resources := stager.stage.ProcessStage.GetInstancesByOrder[*process.Resource]()
	pDatas := stager.stage.ProcessStage.GetInstancesByOrder[*process.Data]()

	folder := &tree.Node{
		Name:               "Structure -> Process Mappings",
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsStructureToProcessNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsStructureToProcessNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	for idx, s := range systems {
		sys := s
		key := fmt.Sprintf("s2p-sys-%d", idx)
		sNode := &tree.Node{
			Name:               "System: " + sys.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, sys, "System"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, sNode)

		for _, p := range participants {
			part := p
			sNode.Children = append(sNode.Children, &tree.Node{
				Name:              "Process Participant: " + part.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, part, sys),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, part, "Participant"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(part, sys, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(part, sys, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, r := range resources {
			res := r
			sNode.Children = append(sNode.Children, &tree.Node{
				Name:              "Process Resource: " + res.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, res, sys),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, res, "Resource"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(res, sys, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(res, sys, true)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	for idx, pt := range parts {
		partStruct := pt
		key := fmt.Sprintf("s2p-part-%d", idx)
		lbl := partStruct.Name
		if partStruct.Type != nil && partStruct.Type.Name != "" {
			lbl += " : " + partStruct.Type.Name
		}
		ptNode := &tree.Node{
			Name:               "Part: " + lbl,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, partStruct, "Part"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, ptNode)

		for _, p := range participants {
			procPart := p
			ptNode.Children = append(ptNode.Children, &tree.Node{
				Name:              "Process Participant: " + procPart.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, procPart, partStruct),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, procPart, "Participant"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(procPart, partStruct, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(procPart, partStruct, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, r := range resources {
			res := r
			ptNode.Children = append(ptNode.Children, &tree.Node{
				Name:              "Process Resource: " + res.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, res, partStruct),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, res, "Resource"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(res, partStruct, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(res, partStruct, true)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	for idx, sd := range sDatas {
		sData := sd
		key := fmt.Sprintf("s2p-data-%d", idx)
		sdNode := &tree.Node{
			Name:               "Data: " + sData.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, sData, "Data"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, sdNode)

		for _, pd := range pDatas {
			pData := pd
			sdNode.Children = append(sdNode.Children, &tree.Node{
				Name:              "Process Data: " + pData.Name,
				HasCheckboxButton: true,
				IsChecked:         areDataEndpointsPaired(stager.stage, pData, sData),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, pData, "Data"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureData(pData, sData, 0)
					} else {
						stager.unmapProcessAndStructureData(pData, sData, true)
					}
					stager.stage.Commit()
				},
			})
		}
	}
}

// treeProcessToStructureFolder provides direct Process -> Structure mapping checkboxes in the Archi tree.
func (stager *Stager) treeProcessToStructureFolder(library *Library, parentChildren *[]*tree.Node) {
	if stager.stage.StructureStage == nil || stager.stage.ProcessStage == nil {
		return
	}
	systems := stager.stage.StructureStage.GetInstancesByOrder[*structure.System]()
	parts := stager.stage.StructureStage.GetInstancesByOrder[*structure.Part]()
	sDatas := stager.stage.StructureStage.GetInstancesByOrder[*structure.Data]()

	participants := stager.stage.ProcessStage.GetInstancesByOrder[*process.Participant]()
	resources := stager.stage.ProcessStage.GetInstancesByOrder[*process.Resource]()
	pDatas := stager.stage.ProcessStage.GetInstancesByOrder[*process.Data]()

	folder := &tree.Node{
		Name:               "Process -> Structure Mappings",
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsProcessToStructureNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsProcessToStructureNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	for idx, p := range participants {
		procPart := p
		key := fmt.Sprintf("p2s-part-%d", idx)
		pNode := &tree.Node{
			Name:               "Participant: " + procPart.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, procPart, "Participant"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, pNode)

		for _, s := range systems {
			sys := s
			pNode.Children = append(pNode.Children, &tree.Node{
				Name:              "Structure System: " + sys.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, procPart, sys),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, sys, "System"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(procPart, sys, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(procPart, sys, false)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, pt := range parts {
			partStruct := pt
			lbl := partStruct.Name
			if partStruct.Type != nil && partStruct.Type.Name != "" {
				lbl += " : " + partStruct.Type.Name
			}
			pNode.Children = append(pNode.Children, &tree.Node{
				Name:              "Structure Part: " + lbl,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, procPart, partStruct),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, partStruct, "Part"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(procPart, partStruct, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(procPart, partStruct, false)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	for idx, r := range resources {
		res := r
		key := fmt.Sprintf("p2s-res-%d", idx)
		rNode := &tree.Node{
			Name:               "Resource: " + res.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, res, "Resource"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, rNode)

		for _, s := range systems {
			sys := s
			rNode.Children = append(rNode.Children, &tree.Node{
				Name:              "Structure System: " + sys.Name,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, res, sys),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, sys, "System"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(res, sys, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(res, sys, false)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, pt := range parts {
			partStruct := pt
			lbl := partStruct.Name
			if partStruct.Type != nil && partStruct.Type.Name != "" {
				lbl += " : " + partStruct.Type.Name
			}
			rNode.Children = append(rNode.Children, &tree.Node{
				Name:              "Structure Part: " + lbl,
				HasCheckboxButton: true,
				IsChecked:         areAllocEndpointsPaired(stager.stage, res, partStruct),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, partStruct, "Part"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureAllocation(res, partStruct, 0)
					} else {
						stager.unmapProcessAndStructureAllocation(res, partStruct, false)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	for idx, pd := range pDatas {
		pData := pd
		key := fmt.Sprintf("p2s-data-%d", idx)
		pdNode := &tree.Node{
			Name:               "Data: " + pData.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, pData, "Data"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		folder.Children = append(folder.Children, pdNode)

		for _, sd := range sDatas {
			sData := sd
			pdNode.Children = append(pdNode.Children, &tree.Node{
				Name:              "Structure Data: " + sData.Name,
				HasCheckboxButton: true,
				IsChecked:         areDataEndpointsPaired(stager.stage, pData, sData),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, sData, "Data"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapProcessAndStructureData(pData, sData, 0)
					} else {
						stager.unmapProcessAndStructureData(pData, sData, false)
					}
					stager.stage.Commit()
				},
			})
		}
	}
}

func onForeignNodeClicked(stager *Stager, element any, typeName string) func(frontNode *tree.Node) {
	return func(frontNode *tree.Node) {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(element, typeName)
		}
		clearShapeAppearanceForm(stager)
	}
}

func addDeleteElementMenuButton(stager *Stager, node *tree.Node, tooltip string, onClick func()) {
	delBtn := &tree.Button{
		Name:            "Delete",
		Icon:            string(tree_buttons.BUTTON_delete),
		ToolTipText:     tooltip,
		HasToolTip:      true,
		ToolTipPosition: tree.Above,
		OnClick:         onClick,
	}
	if node.Menu == nil {
		node.Menu = &tree.Menu{Name: "Menu"}
	}
	node.Menu.Buttons = append(node.Menu.Buttons, delBtn)
}

func resourceAllocationDisplayLabel(a *ResourceAllocation, inRenameMode bool) string {
	if a == nil {
		return "(nil)"
	}
	if inRenameMode {
		return a.Name
	}
	procLbl := a.GetProcessCounterpartLabel()
	structLbl := a.GetStructureCounterpartLabel()
	if procLbl != "" && structLbl != "" && (procLbl != a.Name || structLbl != a.Name) {
		return fmt.Sprintf("%s [%s ⇄ %s]", a.Name, procLbl, structLbl)
	}
	return a.Name
}

func dataCorrespondenceDisplayLabel(c *DataCorrespondence, inRenameMode bool) string {
	if c == nil {
		return "(nil)"
	}
	if inRenameMode {
		return c.Name
	}
	procLbl := c.GetProcessDataCounterpartLabel()
	structLbl := c.GetStructureDataCounterpartLabel()
	if procLbl != "" && structLbl != "" && (procLbl != c.Name || structLbl != c.Name) {
		return fmt.Sprintf("%s [%s ⇄ %s]", c.Name, procLbl, structLbl)
	}
	return c.Name
}

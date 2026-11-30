package models

import (
	"embed"
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"

	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var DataFS *embed.FS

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
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || entry.Name() == "dummy.go" {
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
				IsResourceAllocationsNodeExpanded: true,
				IsDataCorrespondencesNodeExpanded: true,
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
			OnUpdate: func(treeStage *tree.Stage, stagedNode, frontNode *tree.Node) {
				if frontNode.IsChecked {
					for _, other := range library.Diagrams {
						other.IsChecked = (other == d)
					}
				}
				stager.stage.Commit()
			},
		}
		addRenameButton(d, dNode, stager)
		folder.Children = append(folder.Children, dNode)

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
				IsChecked:         existingShape != nil,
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
				OnUpdate: func(treeStage *tree.Stage, stagedNode, frontNode *tree.Node) {
					if frontNode.IsChecked && allocsInDiag[a] == nil {
						sh := (&ResourceAllocationShape{
							Name:               a.Name + "-" + d.Name,
							ResourceAllocation: a,
						}).Stage(stager.stage)
						sh.SetX(495)
						sh.SetY(90 + float64(rowIdx)*126)
						sh.SetWidth(d.GetDefaultBoxWidth())
						sh.SetHeight(d.GetDefaultBoxHeigth())
						d.ResourceAllocation_Shapes = append(d.ResourceAllocation_Shapes, sh)
						stager.stage.Commit()
					} else if !frontNode.IsChecked && allocsInDiag[a] != nil {
						sh := allocsInDiag[a]
						sh.Unstage(stager.stage)
						d.ResourceAllocation_Shapes = slices.DeleteFunc(d.ResourceAllocation_Shapes, func(cand *ResourceAllocationShape) bool {
							return cand == sh
						})
						stager.stage.Commit()
					}
				},
			}
			allocsSub.Children = append(allocsSub.Children, chkNode)
		}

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
				IsChecked:         existingShape != nil,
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
				OnUpdate: func(treeStage *tree.Stage, stagedNode, frontNode *tree.Node) {
					if frontNode.IsChecked && corrsInDiag[c] == nil {
						sh := (&DataCorrespondenceShape{
							Name:               c.Name + "-" + d.Name,
							DataCorrespondence: c,
						}).Stage(stager.stage)
						sh.SetX(495)
						sh.SetY(baseY + float64(rowIdx)*126)
						sh.SetWidth(d.GetDefaultBoxWidth())
						sh.SetHeight(d.GetDefaultBoxHeigth())
						d.DataCorrespondence_Shapes = append(d.DataCorrespondence_Shapes, sh)
						stager.stage.Commit()
					} else if !frontNode.IsChecked && corrsInDiag[c] != nil {
						sh := corrsInDiag[c]
						sh.Unstage(stager.stage)
						d.DataCorrespondence_Shapes = slices.DeleteFunc(d.DataCorrespondence_Shapes, func(cand *DataCorrespondenceShape) bool {
							return cand == sh
						})
						stager.stage.Commit()
					}
				},
			}
			corrsSub.Children = append(corrsSub.Children, chkNode)
		}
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
				sh.SetX(495)
				sh.SetY(90 + float64(len(diag.ResourceAllocation_Shapes))*126)
				sh.SetWidth(diag.GetDefaultBoxWidth())
				sh.SetHeight(diag.GetDefaultBoxHeigth())
				diag.ResourceAllocation_Shapes = append(diag.ResourceAllocation_Shapes, sh)
			}
		}
	}

	for _, alloc := range library.ResourceAllocations {
		a := alloc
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

		for _, p := range a.ProcessParticipants {
			if p == nil {
				continue
			}
			partInst := p
			aNode.Children = append(aNode.Children, &tree.Node{
				Name:            "Process Participant: " + partInst.Name,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, partInst, "Participant"),
			})
		}
		for _, r := range a.ProcessResources {
			if r == nil {
				continue
			}
			resInst := r
			aNode.Children = append(aNode.Children, &tree.Node{
				Name:            "Process Resource: " + resInst.Name,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, resInst, "Resource"),
			})
		}
		for _, s := range a.StructureSystems {
			if s == nil {
				continue
			}
			sysInst := s
			aNode.Children = append(aNode.Children, &tree.Node{
				Name:            "Structure System: " + sysInst.Name,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, sysInst, "System"),
			})
		}
		for _, pt := range a.StructureParts {
			if pt == nil {
				continue
			}
			ptInst := pt
			lbl := ptInst.Name
			if ptInst.Type != nil && ptInst.Type.Name != "" {
				lbl += " : " + ptInst.Type.Name
			}
			aNode.Children = append(aNode.Children, &tree.Node{
				Name:            "Structure Part: " + lbl,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, ptInst, "Part"),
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
				sh.SetX(495)
				sh.SetY(90 + float64(len(diag.ResourceAllocation_Shapes)+len(diag.DataCorrespondence_Shapes))*126)
				sh.SetWidth(diag.GetDefaultBoxWidth())
				sh.SetHeight(diag.GetDefaultBoxHeigth())
				diag.DataCorrespondence_Shapes = append(diag.DataCorrespondence_Shapes, sh)
			}
		}
	}

	for _, corr := range library.DataCorrespondences {
		c := corr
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

		for _, pd := range c.ProcessDatas {
			if pd == nil {
				continue
			}
			pdInst := pd
			lbl := pdInst.Name
			if pdInst.Acronym != "" {
				lbl = pdInst.Acronym + " (" + pdInst.Name + ")"
			}
			cNode.Children = append(cNode.Children, &tree.Node{
				Name:            "Process Data: " + lbl,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, pdInst, "Data"),
			})
		}
		for _, sd := range c.StructureDatas {
			if sd == nil {
				continue
			}
			sdInst := sd
			lbl := sdInst.Name
			if sdInst.Acronym != "" {
				lbl = sdInst.Acronym + " (" + sdInst.Name + ")"
			}
			cNode.Children = append(cNode.Children, &tree.Node{
				Name:            "Structure Data: " + lbl,
				FontStyle:       tree.ITALIC,
				IsNodeClickable: true,
				OnClick:         onForeignNodeClicked(stager, sdInst, "Data"),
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

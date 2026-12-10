package models

import (
	"embed"
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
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
		Name:       "MMP Correspondence Tree",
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
		name = "Modelling Management Plan Correspondences"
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

	if library.IsRootLibrary {
		isFR := library.Language == LANG_FR
		langTooltip := "Language: English — Click to switch to Français"
		genTooltip := "Generate Standard MMP Book & Concept-Set Correspondences (English)"
		if isFR {
			langTooltip = "Langue : Français — Cliquer pour passer en English"
			genTooltip = "Générer le PMM standard et les correspondances par concepts (Français)"
		}

		libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
			Name:            "Switch MMP Language",
			Icon:            string(tree_buttons.BUTTON_translate),
			HasToolTip:      true,
			ToolTipText:     langTooltip,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				if library.Language == LANG_FR {
					library.Language = LANG_EN
				} else {
					library.Language = LANG_FR
				}
				stager.stage.Commit()
			},
		})

		libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
			Name:            "Generate Generic MMP",
			Icon:            string(tree_buttons.BUTTON_auto_awesome),
			HasToolTip:      true,
			ToolTipText:     genTooltip,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.GenerateGenericMMP()
			},
		})
	}

	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-mmp-md",
		Icon:            string(tree_buttons.BUTTON_description),
		HasToolTip:      true,
		ToolTipText:     "Export Modelling Management Plan Markdown (.md via dsm/book)",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportBookMarkdown()
		},
	})

	docxTooltip := "Export Modelling Management Plan Word Document (.docx via dsm/book)"
	if library.Language == LANG_FR {
		docxTooltip = "Exporter le Plan de Management de la Modélisation au format Word (.docx)"
	}
	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-mmp-docx",
		Icon:            string(tree_buttons.BUTTON_article),
		HasToolTip:      true,
		ToolTipText:     docxTooltip,
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportBookDocx()
		},
	})

	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-mmp-ssg",
		Icon:            string(tree_buttons.BUTTON_web),
		HasToolTip:      true,
		ToolTipText:     "Export Modelling Management Plan Website (.zip via dsm/book & lib/ssg)",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportBookWebsite()
		},
	})

	if library.IsRootLibrary {
		if libraryNode.Menu == nil {
			libraryNode.Menu = &tree.Menu{Name: "Menu"}
		}
		libraryNode.Menu.Buttons = append(libraryNode.Menu.Buttons, &tree.Button{
			Name:            "Generate Generic MMP (English)",
			Icon:            string(tree_buttons.BUTTON_auto_awesome),
			HasToolTip:      true,
			ToolTipText:     "Reset Book & MMP correspondences to the standard English MMP template",
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.GenerateGenericMMPWithLanguage(LANG_EN)
			},
		})
		libraryNode.Menu.Buttons = append(libraryNode.Menu.Buttons, &tree.Button{
			Name:            "Générer le PMM générique (Français)",
			Icon:            string(tree_buttons.BUTTON_auto_awesome),
			HasToolTip:      true,
			ToolTipText:     "Réinitialiser le Livre et les correspondances selon le modèle PMM standard en français",
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.GenerateGenericMMPWithLanguage(LANG_FR)
			},
		})
	}

	stager.treeDiagramsFolder(library, &libraryNode.Children)
	if library.IsRootLibrary {
		stager.treeConceptSetsFolder(library, &libraryNode.Children)
	}
	stager.treeContentCorrespondencesFolder(library, &libraryNode.Children)
	stager.treeDiagramCorrespondencesFolder(library, &libraryNode.Children)
	stager.treeCaptureToBookFolder(library, &libraryNode.Children)
	stager.treeBookToCaptureFolder(library, &libraryNode.Children)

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

func (stager *Stager) treeConceptSetsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Capture Concept Sets (%d)", len(library.CaptureConceptSets)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsConceptSetsNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsConceptSetsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	for _, cs := range library.CaptureConceptSets {
		if cs == nil {
			continue
		}
		item := cs
		cnt := conceptSetInstanceCount(item.Kind, stager.stage.CaptureStage)
		folder.Children = append(folder.Children, &tree.Node{
			Name:                 fmt.Sprintf("%s (%d)", item.Name, cnt),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
			OnClick:              onNodeClicked(stager, item),
		})
	}
}

func (stager *Stager) treeDiagramsFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Diagrams (%d)", len(library.Diagrams)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsDiagramsNodeExpanded || len(library.Diagrams) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDiagramsNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-mmp-diagram",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add MMP Correspondence Diagram",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			for _, d := range library.Diagrams {
				d.IsChecked = false
			}
			diag := (&DiagramMmp{
				Name:                                 fmt.Sprintf("MMP Correspondence View %d", len(library.Diagrams)+1),
				IsChecked:                            true,
				IsEditable_:                          true,
				Width:                                1320,
				Height:                               880,
				DefaultBoxWidth:                      310,
				DefaultBoxHeigth:                     92,
				IsCaptureElementsNodeExpanded:        true,
				IsContentCorrespondencesNodeExpanded: true,
				IsDiagramCorrespondencesNodeExpanded: true,
				IsBookElementsNodeExpanded:           true,
			}).Stage(stager.stage)
			library.Diagrams = append(library.Diagrams, diag)
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, d := range library.Diagrams {
		diag := d
		dNode := &tree.Node{
			Name:              diag.Name,
			IsExpanded:        slices.Contains(library.DiagramsWhoseNodeIsExpanded, diag),
			IsNodeClickable:   true,
			IsInEditMode:      diag.GetIsInRenameMode(),
			HasCheckboxButton: true,
			IsChecked:         diag.IsChecked,
			OnClick:           onNodeClicked(stager, diag),
			OnNameChange:      stager.onNameChange(diag),
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					for _, other := range stager.stage.GetInstancesSorted[*DiagramMmp]() {
						other.IsChecked = (other == diag)
					}
				}
				stager.stage.Commit()
			},
		}
		setCallbacksExpandableNode(stager, dNode, diag, &library.DiagramsWhoseNodeIsExpanded)
		addRenameButton(diag, dNode, stager)

		if len(library.Diagrams) > 1 {
			addDeleteElementMenuButton(dNode, "Delete Diagram", func() {
				library.Diagrams = slices.DeleteFunc(library.Diagrams, func(cand *DiagramMmp) bool { return cand == diag })
				diag.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			})
		}

		stager.treeDiagramSubElements(diag, &dNode.Children)
		EnsureRenameIsFirst(dNode)
		folder.Children = append(folder.Children, dNode)
	}
}

func toggleEndpointOnDiagram[
	T comparable,
	S interface {
		*S_
		RectShapeInterface
		ConcreteType
	},
	S_ Gongstruct,
](
	stage *Stage,
	slice *[]S,
	target T,
	getTarget func(S) T,
	makeNew func() S,
	show bool,
	defX, defY float64,
) {
	for _, sh := range *slice {
		if sh != nil && getTarget(sh) == target {
			if show {
				sh.SetIsHidden(false)
			} else {
				*slice = slices.DeleteFunc(*slice, func(cand S) bool { return cand == sh })
				sh.UnstageVoid(stage)
			}
			return
		}
	}
	if show {
		sh := makeNew()
		sh.SetReceiver(sh)
		sh.SetX(defX)
		sh.SetY(defY)
		sh.SetWidth(defaultEndpointWidth)
		sh.SetHeight(defaultEndpointHeight)
		*slice = append(*slice, sh)
	}
}

func isEndpointVisibleOnSlice[
	T comparable,
	S interface {
		RectShapeInterface
		comparable
	},
](slice []S, target T, getTarget func(S) T) bool {
	var zero S
	for _, sh := range slice {
		if sh != zero && getTarget(sh) == target && !sh.GetIsHidden() {
			return true
		}
	}
	return false
}

func (stager *Stager) treeDiagramSubElements(diag *DiagramMmp, parentChildren *[]*tree.Node) {
	// 1. Capture Needs on Diagram
	capFolder := &tree.Node{
		Name:               "Capture Endpoints on Diagram",
		FontStyle:          tree.ITALIC,
		IsExpanded:         diag.IsCaptureElementsNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&diag.IsCaptureElementsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, capFolder)

	csKey := "diag-cs-" + diag.Name
	csGroup := &tree.Node{
		Name:               "Concept Sets (All Elements)",
		FontStyle:          tree.ITALIC,
		IsExpanded:         stager.isTreeKeyExpanded(csKey, true),
		OnIsExpandedChange: stager.onTreeKeyExpandedChange(csKey),
	}
	capFolder.Children = append(capFolder.Children, csGroup)

	for _, cs := range stager.stage.GetInstancesByOrder[*CaptureConceptSet]() {
		if cs == nil {
			continue
		}
		item := cs
		cnt := conceptSetInstanceCount(item.Kind, stager.stage.CaptureStage)
		csGroup.Children = append(csGroup.Children, &tree.Node{
			Name:                 fmt.Sprintf("%s (%d)", item.Name, cnt),
			IsNodeClickable:      true,
			HasCheckboxButton:    true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
			IsChecked:            isEndpointVisibleOnSlice(diag.CaptureConceptSet_Shapes, item, func(s *CaptureConceptSetShape) *CaptureConceptSet { return s.CaptureConceptSet }),
			OnClick:              onNodeClicked(stager, item),
			OnIsCheckedChanged: func(isChecked bool) {
				toggleEndpointOnDiagram(stager.stage, &diag.CaptureConceptSet_Shapes, item, func(s *CaptureConceptSetShape) *CaptureConceptSet { return s.CaptureConceptSet }, func() *CaptureConceptSetShape {
					return (&CaptureConceptSetShape{Name: item.Name + "-" + diag.Name, CaptureConceptSet: item}).Stage(stager.stage)
				}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
				stager.stage.Commit()
			},
		})
	}

	if stager.stage.CaptureStage != nil {
		indKey := "diag-ind-" + diag.Name
		indGroup := &tree.Node{
			Name:               "Individual Capture Elements",
			FontStyle:          tree.ITALIC,
			IsExpanded:         stager.isTreeKeyExpanded(indKey, false),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(indKey),
		}
		capFolder.Children = append(capFolder.Children, indGroup)

		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Stakeholder: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureStakeholder_Shapes, x, func(s *CaptureStakeholderShape) *capture.Stakeholder { return s.Stakeholder }),
				OnClick:           onForeignNodeClicked(stager, x, "Stakeholder"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureStakeholder_Shapes, x, func(s *CaptureStakeholderShape) *capture.Stakeholder { return s.Stakeholder }, func() *CaptureStakeholderShape {
						return (&CaptureStakeholderShape{Name: x.Name + "-" + diag.Name, Stakeholder: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Concern]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Concern: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureConcern_Shapes, x, func(s *CaptureConcernShape) *capture.Concern { return s.Concern }),
				OnClick:           onForeignNodeClicked(stager, x, "Concern"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureConcern_Shapes, x, func(s *CaptureConcernShape) *capture.Concern { return s.Concern }, func() *CaptureConcernShape {
						return (&CaptureConcernShape{Name: x.Name + "-" + diag.Name, Concern: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Deliverable: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureDeliverable_Shapes, x, func(s *CaptureDeliverableShape) *capture.Deliverable { return s.Deliverable }),
				OnClick:           onForeignNodeClicked(stager, x, "Deliverable"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureDeliverable_Shapes, x, func(s *CaptureDeliverableShape) *capture.Deliverable { return s.Deliverable }, func() *CaptureDeliverableShape {
						return (&CaptureDeliverableShape{Name: x.Name + "-" + diag.Name, Deliverable: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.View]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "View: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureView_Shapes, x, func(s *CaptureViewShape) *capture.View { return s.View }),
				OnClick:           onForeignNodeClicked(stager, x, "View"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureView_Shapes, x, func(s *CaptureViewShape) *capture.View { return s.View }, func() *CaptureViewShape {
						return (&CaptureViewShape{Name: x.Name + "-" + diag.Name, View: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Concept]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Concept: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureConcept_Shapes, x, func(s *CaptureConceptShape) *capture.Concept { return s.Concept }),
				OnClick:           onForeignNodeClicked(stager, x, "Concept"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureConcept_Shapes, x, func(s *CaptureConceptShape) *capture.Concept { return s.Concept }, func() *CaptureConceptShape {
						return (&CaptureConceptShape{Name: x.Name + "-" + diag.Name, Concept: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Requirement]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Requirement: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureRequirement_Shapes, x, func(s *CaptureRequirementShape) *capture.Requirement { return s.Requirement }),
				OnClick:           onForeignNodeClicked(stager, x, "Requirement"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureRequirement_Shapes, x, func(s *CaptureRequirementShape) *capture.Requirement { return s.Requirement }, func() *CaptureRequirementShape {
						return (&CaptureRequirementShape{Name: x.Name + "-" + diag.Name, Requirement: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Note]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Note: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureNote_Shapes, x, func(s *CaptureNoteShape) *capture.Note { return s.Note }),
				OnClick:           onForeignNodeClicked(stager, x, "Note"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureNote_Shapes, x, func(s *CaptureNoteShape) *capture.Note { return s.Note }, func() *CaptureNoteShape {
						return (&CaptureNoteShape{Name: x.Name + "-" + diag.Name, Note: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Diagram]() {
			x := item
			indGroup.Children = append(indGroup.Children, &tree.Node{
				Name:              "Diagram: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.CaptureDiagram_Shapes, x, func(s *CaptureDiagramShape) *capture.Diagram { return s.Diagram }),
				OnClick:           onForeignNodeClicked(stager, x, "Diagram"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.CaptureDiagram_Shapes, x, func(s *CaptureDiagramShape) *capture.Diagram { return s.Diagram }, func() *CaptureDiagramShape {
						return (&CaptureDiagramShape{Name: x.Name + "-" + diag.Name, Diagram: x}).Stage(stager.stage)
					}, isChecked, defaultLeftEndpointX, nextLeftSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
	}

	// 2. Correspondences on Diagram
	corrFolder := &tree.Node{
		Name:               "Correspondences on Diagram",
		FontStyle:          tree.ITALIC,
		IsExpanded:         diag.IsContentCorrespondencesNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&diag.IsContentCorrespondencesNodeExpanded),
	}
	*parentChildren = append(*parentChildren, corrFolder)

	for _, item := range stager.stage.GetInstancesByOrder[*ContentCorrespondence]() {
		c := item
		isVis := isEndpointVisibleOnSlice(diag.ContentCorrespondence_Shapes, c, func(s *ContentCorrespondenceShape) *ContentCorrespondence { return s.ContentCorrespondence })
		corrFolder.Children = append(corrFolder.Children, &tree.Node{
			Name:              "Content: " + c.Name,
			IsNodeClickable:   true,
			HasCheckboxButton: true,
			IsChecked:         isVis,
			OnClick:           onNodeClicked(stager, c),
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					for _, sh := range diag.ContentCorrespondence_Shapes {
						if sh != nil && sh.ContentCorrespondence == c {
							sh.SetIsHidden(false)
							stager.stage.Commit()
							return
						}
					}
					y := 92.0 + float64(len(diag.ContentCorrespondence_Shapes)+len(diag.DiagramCorrespondence_Shapes))*112.0
					sh := (&ContentCorrespondenceShape{Name: c.Name + "-" + diag.Name, ContentCorrespondence: c}).Stage(stager.stage)
					sh.SetReceiver(sh)
					sh.SetX(485)
					sh.SetY(y)
					sh.SetWidth(diag.GetDefaultBoxWidth())
					sh.SetHeight(diag.GetDefaultBoxHeigth())
					diag.ContentCorrespondence_Shapes = append(diag.ContentCorrespondence_Shapes, sh)
				} else {
					for _, sh := range diag.ContentCorrespondence_Shapes {
						if sh != nil && sh.ContentCorrespondence == c {
							diag.ContentCorrespondence_Shapes = slices.DeleteFunc(diag.ContentCorrespondence_Shapes, func(cand *ContentCorrespondenceShape) bool { return cand == sh })
							sh.Unstage(stager.stage)
							break
						}
					}
				}
				stager.stage.Commit()
			},
		})
	}

	for _, item := range stager.stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		dc := item
		isVis := isEndpointVisibleOnSlice(diag.DiagramCorrespondence_Shapes, dc, func(s *DiagramCorrespondenceShape) *DiagramCorrespondence { return s.DiagramCorrespondence })
		corrFolder.Children = append(corrFolder.Children, &tree.Node{
			Name:              "Diagram Fig: " + dc.Name,
			IsNodeClickable:   true,
			HasCheckboxButton: true,
			IsChecked:         isVis,
			OnClick:           onNodeClicked(stager, dc),
			OnIsCheckedChanged: func(isChecked bool) {
				if isChecked {
					for _, sh := range diag.DiagramCorrespondence_Shapes {
						if sh != nil && sh.DiagramCorrespondence == dc {
							sh.SetIsHidden(false)
							stager.stage.Commit()
							return
						}
					}
					y := 92.0 + float64(len(diag.ContentCorrespondence_Shapes)+len(diag.DiagramCorrespondence_Shapes))*112.0
					sh := (&DiagramCorrespondenceShape{Name: dc.Name + "-" + diag.Name, DiagramCorrespondence: dc}).Stage(stager.stage)
					sh.SetReceiver(sh)
					sh.SetX(485)
					sh.SetY(y)
					sh.SetWidth(diag.GetDefaultBoxWidth())
					sh.SetHeight(diag.GetDefaultBoxHeigth())
					diag.DiagramCorrespondence_Shapes = append(diag.DiagramCorrespondence_Shapes, sh)
				} else {
					for _, sh := range diag.DiagramCorrespondence_Shapes {
						if sh != nil && sh.DiagramCorrespondence == dc {
							diag.DiagramCorrespondence_Shapes = slices.DeleteFunc(diag.DiagramCorrespondence_Shapes, func(cand *DiagramCorrespondenceShape) bool { return cand == sh })
							sh.Unstage(stager.stage)
							break
						}
					}
				}
				stager.stage.Commit()
			},
		})
	}

	// 3. Book Targets on Diagram
	bookFolder := &tree.Node{
		Name:               "Book Endpoints on Diagram",
		FontStyle:          tree.ITALIC,
		IsExpanded:         diag.IsBookElementsNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&diag.IsBookElementsNodeExpanded),
	}
	*parentChildren = append(*parentChildren, bookFolder)

	rightX := defaultRightEndpointX(diag.Width)
	if stager.stage.BookStage != nil {
		for _, item := range stager.stage.BookStage.GetInstancesByOrder[*book.Book]() {
			x := item
			bookFolder.Children = append(bookFolder.Children, &tree.Node{
				Name:              "Book: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.BookTargetBook_Shapes, x, func(s *BookTargetBookShape) *book.Book { return s.Book }),
				OnClick:           onForeignNodeClicked(stager, x, "Book"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.BookTargetBook_Shapes, x, func(s *BookTargetBookShape) *book.Book { return s.Book }, func() *BookTargetBookShape {
						return (&BookTargetBookShape{Name: x.Name + "-" + diag.Name, Book: x}).Stage(stager.stage)
					}, isChecked, rightX, nextRightSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.BookStage.GetInstancesByOrder[*book.Chapter]() {
			x := item
			bookFolder.Children = append(bookFolder.Children, &tree.Node{
				Name:              "Chapter: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.BookTargetChapter_Shapes, x, func(s *BookTargetChapterShape) *book.Chapter { return s.Chapter }),
				OnClick:           onForeignNodeClicked(stager, x, "Chapter"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.BookTargetChapter_Shapes, x, func(s *BookTargetChapterShape) *book.Chapter { return s.Chapter }, func() *BookTargetChapterShape {
						return (&BookTargetChapterShape{Name: x.Name + "-" + diag.Name, Chapter: x}).Stage(stager.stage)
					}, isChecked, rightX, nextRightSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.BookStage.GetInstancesByOrder[*book.Paragraph]() {
			x := item
			bookFolder.Children = append(bookFolder.Children, &tree.Node{
				Name:              "Paragraph: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.BookTargetParagraph_Shapes, x, func(s *BookTargetParagraphShape) *book.Paragraph { return s.Paragraph }),
				OnClick:           onForeignNodeClicked(stager, x, "Paragraph"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.BookTargetParagraph_Shapes, x, func(s *BookTargetParagraphShape) *book.Paragraph { return s.Paragraph }, func() *BookTargetParagraphShape {
						return (&BookTargetParagraphShape{Name: x.Name + "-" + diag.Name, Paragraph: x}).Stage(stager.stage)
					}, isChecked, rightX, nextRightSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
		for _, item := range stager.stage.BookStage.GetInstancesByOrder[*book.Image]() {
			x := item
			bookFolder.Children = append(bookFolder.Children, &tree.Node{
				Name:              "Figure: " + x.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         isEndpointVisibleOnSlice(diag.BookTargetImage_Shapes, x, func(s *BookTargetImageShape) *book.Image { return s.Image }),
				OnClick:           onForeignNodeClicked(stager, x, "Image"),
				OnIsCheckedChanged: func(isChecked bool) {
					toggleEndpointOnDiagram(stager.stage, &diag.BookTargetImage_Shapes, x, func(s *BookTargetImageShape) *book.Image { return s.Image }, func() *BookTargetImageShape {
						return (&BookTargetImageShape{Name: x.Name + "-" + diag.Name, Image: x}).Stage(stager.stage)
					}, isChecked, rightX, nextRightSlotY(diag))
					stager.stage.Commit()
				},
			})
		}
	}
}

func (stager *Stager) treeContentCorrespondencesFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Content Correspondences (%d)", len(library.ContentCorrespondences)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsContentCorrespondencesNodeExpanded || len(library.ContentCorrespondences) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsContentCorrespondencesNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-content-correspondence",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Content Correspondence",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			c := (&ContentCorrespondence{
				Name: fmt.Sprintf("Correspondence %d", len(library.ContentCorrespondences)+1),
				Role: ROLE_ADDRESSES,
			}).Stage(stager.stage)
			c.SetOwningLibrary(library)
			library.ContentCorrespondences = append(library.ContentCorrespondences, c)
			stager.ensureContentCorrShapeOnActiveDiagram(c, 0)
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, item := range library.ContentCorrespondences {
		c := item
		lbl := c.Name
		if !c.GetIsInRenameMode() {
			src := c.GetSourceCounterpartLabel()
			dst := c.GetBookCounterpartLabel()
			if src != "" && dst != "" && (src != c.Name || dst != c.Name) {
				lbl = fmt.Sprintf("%s [%s ⇄ %s]", c.Name, src, dst)
			}
		}
		node := &tree.Node{
			Name:                 lbl,
			IsExpanded:           slices.Contains(library.ContentCorrespondencesWhoseNodeIsExpanded, c),
			IsNodeClickable:      true,
			IsInEditMode:         c.GetIsInRenameMode(),
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_compare_arrows),
			OnClick:              onNodeClicked(stager, c),
			OnNameChange:         stager.onNameChange(c),
		}
		setCallbacksExpandableNode(stager, node, c, &library.ContentCorrespondencesWhoseNodeIsExpanded)
		addRenameButton(c, node, stager)
		addDeleteElementMenuButton(node, "Delete Content Correspondence", func() {
			library.ContentCorrespondences = slices.DeleteFunc(library.ContentCorrespondences, func(cand *ContentCorrespondence) bool { return cand == c })
			c.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})
		EnsureRenameIsFirst(node)
		folder.Children = append(folder.Children, node)
	}
}

func (stager *Stager) treeDiagramCorrespondencesFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Diagram Figure Correspondences (%d)", len(library.DiagramCorrespondences)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsDiagramCorrespondencesNodeExpanded || len(library.DiagramCorrespondences) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDiagramCorrespondencesNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-diagram-correspondence",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Capture Diagram -> Book Figure Correspondence",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			dc := (&DiagramCorrespondence{
				Name: fmt.Sprintf("Diagram Inclusion %d", len(library.DiagramCorrespondences)+1),
			}).Stage(stager.stage)
			dc.SetOwningLibrary(library)
			library.DiagramCorrespondences = append(library.DiagramCorrespondences, dc)
			stager.ensureDiagramCorrShapeOnActiveDiagram(dc, 0)
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, item := range library.DiagramCorrespondences {
		dc := item
		lbl := dc.Name
		if !dc.GetIsInRenameMode() {
			src := dc.GetSourceCounterpartLabel()
			dst := dc.GetBookCounterpartLabel()
			if src != "" && dst != "" && (src != dc.Name || dst != dc.Name) {
				lbl = fmt.Sprintf("%s [%s ⇄ %s]", dc.Name, src, dst)
			}
		}
		node := &tree.Node{
			Name:                 lbl,
			IsExpanded:           slices.Contains(library.DiagramCorrespondencesWhoseNodeIsExpanded, dc),
			IsNodeClickable:      true,
			IsInEditMode:         dc.GetIsInRenameMode(),
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_image),
			OnClick:              onNodeClicked(stager, dc),
			OnNameChange:         stager.onNameChange(dc),
		}
		setCallbacksExpandableNode(stager, node, dc, &library.DiagramCorrespondencesWhoseNodeIsExpanded)
		addRenameButton(dc, node, stager)
		addDeleteElementMenuButton(node, "Delete Diagram Correspondence", func() {
			library.DiagramCorrespondences = slices.DeleteFunc(library.DiagramCorrespondences, func(cand *DiagramCorrespondence) bool { return cand == dc })
			dc.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})
		EnsureRenameIsFirst(node)
		folder.Children = append(folder.Children, node)
	}
}

func areContentEndpointsPaired(stage *Stage, capItem any, bookItem any) bool {
	for _, c := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
		if contentCorrContainsEndpoint(c, capItem) && contentCorrContainsEndpoint(c, bookItem) {
			return true
		}
	}
	return false
}

func areDiagramEndpointsPaired(stage *Stage, capDiagEp any, bookTarget any) bool {
	for _, dc := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if diagCorrContainsEndpoint(dc, capDiagEp) && diagCorrContainsEndpoint(dc, bookTarget) {
			return true
		}
	}
	return false
}

func (stager *Stager) treeCaptureToBookFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               "Capture -> Book Mapping",
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsCaptureToBookNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsCaptureToBookNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	if stager.stage.CaptureStage == nil || stager.stage.BookStage == nil {
		return
	}

	chapters := stager.stage.BookStage.GetInstancesByOrder[*book.Chapter]()
	paragraphs := stager.stage.BookStage.GetInstancesByOrder[*book.Paragraph]()
	images := stager.stage.BookStage.GetInstancesByOrder[*book.Image]()

	appendBookContentTargets := func(parent *tree.Node, capItem any) {
		for _, ch := range chapters {
			target := ch
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Book Chapter: " + target.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, capItem, target),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, target, "Chapter"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(capItem, target, 0)
					} else {
						stager.unmapCaptureAndBookContent(capItem, target, false)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, p := range paragraphs {
			target := p
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Book Paragraph: " + target.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, capItem, target),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, target, "Paragraph"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(capItem, target, 0)
					} else {
						stager.unmapCaptureAndBookContent(capItem, target, false)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	appendBookDiagramTargets := func(parent *tree.Node, capDiagEp any) {
		for _, img := range images {
			targetImg := img
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Book Figure: " + targetImg.Name,
				HasCheckboxButton: true,
				IsChecked:         areDiagramEndpointsPaired(stager.stage, capDiagEp, targetImg),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, targetImg, "Image"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureDiagramEndpointAndBookTarget(capDiagEp, targetImg, 0)
					} else {
						stager.unmapCaptureDiagramEndpointAndBookTarget(capDiagEp, targetImg, false)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, ch := range chapters {
			targetCh := ch
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Book Chapter: " + targetCh.Name,
				HasCheckboxButton: true,
				IsChecked:         areDiagramEndpointsPaired(stager.stage, capDiagEp, targetCh),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, targetCh, "Chapter"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureDiagramEndpointAndBookTarget(capDiagEp, targetCh, 0)
					} else {
						stager.unmapCaptureDiagramEndpointAndBookTarget(capDiagEp, targetCh, false)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	csFolder := &tree.Node{
		Name:               "Concept Sets (All Elements)",
		FontStyle:          tree.ITALIC,
		IsExpanded:         stager.isTreeKeyExpanded("c2b-cs-root", true),
		OnIsExpandedChange: stager.onTreeKeyExpandedChange("c2b-cs-root"),
	}
	folder.Children = append(folder.Children, csFolder)

	for _, cs := range stager.stage.GetInstancesByOrder[*CaptureConceptSet]() {
		if cs == nil {
			continue
		}
		item := cs
		key := "c2b-cs-" + string(item.Kind)
		cnt := conceptSetInstanceCount(item.Kind, stager.stage.CaptureStage)
		n := &tree.Node{
			Name:                 fmt.Sprintf("%s (%d)", item.Name, cnt),
			IsExpanded:           stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
			OnClick:              onNodeClicked(stager, item),
			OnIsExpandedChange:   stager.onTreeKeyExpandedChange(key),
		}
		if item.Kind == CONCEPT_DIAGRAMS {
			appendBookDiagramTargets(n, item)
		} else {
			appendBookContentTargets(n, item)
		}
		csFolder.Children = append(csFolder.Children, n)
	}

	for idx, s := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() {
		item := s
		key := fmt.Sprintf("c2b-st-%d", idx)
		n := &tree.Node{
			Name:               "Stakeholder: " + item.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, item, "Stakeholder"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendBookContentTargets(n, item)
		folder.Children = append(folder.Children, n)
	}

	for idx, c := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Concern]() {
		item := c
		key := fmt.Sprintf("c2b-cn-%d", idx)
		n := &tree.Node{
			Name:               "Concern: " + item.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, item, "Concern"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendBookContentTargets(n, item)
		folder.Children = append(folder.Children, n)
	}

	for idx, v := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.View]() {
		item := v
		key := fmt.Sprintf("c2b-vw-%d", idx)
		n := &tree.Node{
			Name:               "View: " + item.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, item, "View"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendBookContentTargets(n, item)
		folder.Children = append(folder.Children, n)
	}

	for idx, d := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() {
		item := d
		key := fmt.Sprintf("c2b-dl-%d", idx)
		n := &tree.Node{
			Name:               "Deliverable: " + item.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, item, "Deliverable"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendBookContentTargets(n, item)
		folder.Children = append(folder.Children, n)
	}

	for idx, cd := range stager.stage.CaptureStage.GetInstancesByOrder[*capture.Diagram]() {
		capDiag := cd
		key := fmt.Sprintf("c2b-diag-%d", idx)
		n := &tree.Node{
			Name:               "Diagram (SVG): " + capDiag.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, capDiag, "Diagram"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendBookDiagramTargets(n, capDiag)
		folder.Children = append(folder.Children, n)
	}
}

func (stager *Stager) treeBookToCaptureFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               "Book -> Capture Mapping",
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsBookToCaptureNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsBookToCaptureNodeExpanded),
	}
	*parentChildren = append(*parentChildren, folder)

	if stager.stage.CaptureStage == nil || stager.stage.BookStage == nil {
		return
	}

	conceptSets := stager.stage.GetInstancesByOrder[*CaptureConceptSet]()
	concerns := stager.stage.CaptureStage.GetInstancesByOrder[*capture.Concern]()
	stakeholders := stager.stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]()
	views := stager.stage.CaptureStage.GetInstancesByOrder[*capture.View]()
	deliverables := stager.stage.CaptureStage.GetInstancesByOrder[*capture.Deliverable]()
	capDiagrams := stager.stage.CaptureStage.GetInstancesByOrder[*capture.Diagram]()

	appendCaptureContentSources := func(parent *tree.Node, bookTarget any, allowDiagrams bool) {
		for _, cs := range conceptSets {
			if cs == nil {
				continue
			}
			item := cs
			if item.Kind == CONCEPT_DIAGRAMS {
				if !allowDiagrams {
					continue
				}
				parent.Children = append(parent.Children, &tree.Node{
					Name:                 "Concept Set: " + item.Name,
					HasCheckboxButton:    true,
					IsChecked:            areDiagramEndpointsPaired(stager.stage, item, bookTarget),
					IsNodeClickable:      true,
					IsWithPreceedingIcon: true,
					PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
					OnClick:              onNodeClicked(stager, item),
					OnIsCheckedChanged: func(isChecked bool) {
						if isChecked {
							stager.mapCaptureDiagramEndpointAndBookTarget(item, bookTarget, 0)
						} else {
							stager.unmapCaptureDiagramEndpointAndBookTarget(item, bookTarget, true)
						}
						stager.stage.Commit()
					},
				})
				continue
			}
			parent.Children = append(parent.Children, &tree.Node{
				Name:                 "Concept Set: " + item.Name,
				HasCheckboxButton:    true,
				IsChecked:            areContentEndpointsPaired(stager.stage, item, bookTarget),
				IsNodeClickable:      true,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
				OnClick:              onNodeClicked(stager, item),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(item, bookTarget, 0)
					} else {
						stager.unmapCaptureAndBookContent(item, bookTarget, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, s := range stakeholders {
			item := s
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Capture Stakeholder: " + item.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, item, bookTarget),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, item, "Stakeholder"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(item, bookTarget, 0)
					} else {
						stager.unmapCaptureAndBookContent(item, bookTarget, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, c := range concerns {
			item := c
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Capture Concern: " + item.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, item, bookTarget),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, item, "Concern"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(item, bookTarget, 0)
					} else {
						stager.unmapCaptureAndBookContent(item, bookTarget, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, v := range views {
			item := v
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Capture View: " + item.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, item, bookTarget),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, item, "View"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(item, bookTarget, 0)
					} else {
						stager.unmapCaptureAndBookContent(item, bookTarget, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, d := range deliverables {
			item := d
			parent.Children = append(parent.Children, &tree.Node{
				Name:              "Capture Deliverable: " + item.Name,
				HasCheckboxButton: true,
				IsChecked:         areContentEndpointsPaired(stager.stage, item, bookTarget),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, item, "Deliverable"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureAndBookContent(item, bookTarget, 0)
					} else {
						stager.unmapCaptureAndBookContent(item, bookTarget, true)
					}
					stager.stage.Commit()
				},
			})
		}
	}

	for idx, ch := range stager.stage.BookStage.GetInstancesByOrder[*book.Chapter]() {
		targetCh := ch
		key := fmt.Sprintf("b2c-ch-%d", idx)
		chNode := &tree.Node{
			Name:               "Chapter: " + targetCh.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, targetCh, "Chapter"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendCaptureContentSources(chNode, targetCh, true)
		folder.Children = append(folder.Children, chNode)
	}

	for idx, p := range stager.stage.BookStage.GetInstancesByOrder[*book.Paragraph]() {
		targetPara := p
		key := fmt.Sprintf("b2c-p-%d", idx)
		pNode := &tree.Node{
			Name:               "Paragraph: " + targetPara.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, targetPara, "Paragraph"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		appendCaptureContentSources(pNode, targetPara, false)
		folder.Children = append(folder.Children, pNode)
	}

	for idx, img := range stager.stage.BookStage.GetInstancesByOrder[*book.Image]() {
		targetImg := img
		key := fmt.Sprintf("b2c-img-%d", idx)
		imgNode := &tree.Node{
			Name:               "Figure: " + targetImg.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, false),
			IsNodeClickable:    true,
			OnClick:            onForeignNodeClicked(stager, targetImg, "Image"),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		}
		if csDiag := stager.stage.GetConceptSet(CONCEPT_DIAGRAMS); csDiag != nil {
			imgNode.Children = append(imgNode.Children, &tree.Node{
				Name:                 "Concept Set: " + csDiag.Name,
				HasCheckboxButton:    true,
				IsChecked:            areDiagramEndpointsPaired(stager.stage, csDiag, targetImg),
				IsNodeClickable:      true,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       string(tree_buttons.BUTTON_select_all),
				OnClick:              onNodeClicked(stager, csDiag),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureDiagramEndpointAndBookTarget(csDiag, targetImg, 0)
					} else {
						stager.unmapCaptureDiagramEndpointAndBookTarget(csDiag, targetImg, true)
					}
					stager.stage.Commit()
				},
			})
		}
		for _, cd := range capDiagrams {
			capDiag := cd
			imgNode.Children = append(imgNode.Children, &tree.Node{
				Name:              "Capture Diagram: " + capDiag.Name,
				HasCheckboxButton: true,
				IsChecked:         areDiagramEndpointsPaired(stager.stage, capDiag, targetImg),
				IsNodeClickable:   true,
				OnClick:           onForeignNodeClicked(stager, capDiag, "Diagram"),
				OnIsCheckedChanged: func(isChecked bool) {
					if isChecked {
						stager.mapCaptureDiagramEndpointAndBookTarget(capDiag, targetImg, 0)
					} else {
						stager.unmapCaptureDiagramEndpointAndBookTarget(capDiag, targetImg, true)
					}
					stager.stage.Commit()
				},
			})
		}
		folder.Children = append(folder.Children, imgNode)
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

func addDeleteElementMenuButton(node *tree.Node, tooltip string, onClick func()) {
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

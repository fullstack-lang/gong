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

func (stager *Stager) isTreeKeyExpanded(key string, defaultVal bool) bool {
	if stager.expandedTreeKeys == nil {
		return defaultVal
	}
	if v, ok := stager.expandedTreeKeys[key]; ok {
		return v
	}
	return defaultVal
}

func (stager *Stager) onToggleTreeKey(key string) func(bool) {
	return func(isExpanded bool) {
		if stager.expandedTreeKeys == nil {
			stager.expandedTreeKeys = make(map[string]bool)
		}
		stager.expandedTreeKeys[key] = isExpanded
		stager.stage.CommitWithSuspendedCallbacks()
	}
}

func (stager *Stager) ux_tree() {
	if stager.treeStage == nil {
		return
	}
	stager.treeStage.Reset()

	treeInstance := &tree.Tree{Name: "ArchiMate Tree"}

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
				if entry.IsDir() || entry.Name() == "dummy.go" || entry.Name() == "stage.go" {
					continue
				}
				entryName := entry.Name()
				lower := strings.ToLower(entryName)
				isGo := strings.HasSuffix(lower, ".go")
				isXML := strings.HasSuffix(lower, ".archimate") || strings.HasSuffix(lower, ".xml")
				if !isGo && !isXML {
					continue
				}
				examplesNode.Menu.Buttons = append(examplesNode.Menu.Buttons, &tree.Button{
					Name: entryName,
					Icon: string(buttons.BUTTON_file_open),
					OnClick: func() {
						content, err := DataFS.ReadFile("data/" + entryName)
						if err != nil {
							return
						}
						stager.stage.OnInitCommitCallback = nil
						if isXML {
							if err := ImportArchimateXML(stager.stage, content); err == nil {
								stager.stage.Commit()
							}
							return
						}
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
	addResetButton(library, libNode, stager)

	libNode.Buttons = append(libNode.Buttons,
		&tree.Button{
			Name:            library.Name + "-export-archi",
			Icon:            string(buttons.BUTTON_download),
			HasToolTip:      true,
			ToolTipText:     "Download Archi native XML (.archimate)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.ExportArchiNativeXML()
			},
		},
		&tree.Button{
			Name:            library.Name + "-export-exchange",
			Icon:            string(buttons.BUTTON_code),
			HasToolTip:      true,
			ToolTipText:     "Download Open Group ArchiMate 3.x Exchange XML (.xml)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.ExportOpenExchangeXML()
			},
		},
	)

	*parentChildren = append(*parentChildren, libNode)

	stager.treeViewsSection(library, &libNode.Children)
	stager.treeFoldersSection(library, &libNode.Children)
	stager.treePropertiesSection("Model Properties", "lib-props", &library.Properties, &libNode.Children)
}

func (stager *Stager) createNewDiagram(library *Library, kind DiagramKind, vp ArchimateViewpoint, defaultPrefix string) {
	for _, d := range stager.stage.GetInstancesByOrder[*Diagram]() {
		d.IsChecked = false
	}
	diag := (&Diagram{
		Name:             fmt.Sprintf("%s %d", defaultPrefix, len(library.Diagrams)+1),
		DiagramKind:      kind,
		Viewpoint:        vp,
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1400,
		Height:           900,
		DefaultBoxWidth:  140,
		DefaultBoxHeigth: 60,
	}).Stage(stager.stage)
	diag.SetOwningLibrary(library)
	diag.SetIsInRenameMode(true)
	library.Diagrams = append(library.Diagrams, diag)
	library.DiagramsWhoseNodeIsExpanded = append(library.DiagramsWhoseNodeIsExpanded, diag)
	for _, f := range library.Folders {
		if f != nil && f.FolderType == FolderDiagrams {
			f.Diagrams = append(f.Diagrams, diag)
			break
		}
	}
	stager.stage.Commit()
	if stager.probeForm != nil {
		stager.probeForm.FillUpFormFromGongstruct(diag, "Diagram")
	}
}

func (stager *Stager) treeViewsSection(library *Library, parentChildren *[]*tree.Node) {
	viewsNode := &tree.Node{
		Name:               fmt.Sprintf("Views (%d)", len(library.Diagrams)),
		IsExpanded:         library.IsDiagramsNodeExpanded || len(library.Diagrams) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsDiagramsNodeExpanded),
	}

	viewsNode.Buttons = append(viewsNode.Buttons,
		&tree.Button{
			Name:            "add-archimate-view",
			Icon:            string(buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipText:     "Add ArchiMate View (select Viewpoint in form)",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.createNewDiagram(library, DiagramKindArchimate, ViewpointLayered, "ArchiMate View")
			},
		},
		&tree.Button{
			Name:            "add-sketch-view",
			Icon:            string(buttons.BUTTON_draw),
			HasToolTip:      true,
			ToolTipText:     "Add Archi Sketch View",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.createNewDiagram(library, DiagramKindSketch, ViewpointNone, "Sketch View")
			},
		},
		&tree.Button{
			Name:            "add-canvas-view",
			Icon:            string(buttons.BUTTON_dashboard),
			HasToolTip:      true,
			ToolTipText:     "Add Archi Canvas View",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.createNewDiagram(library, DiagramKindCanvas, ViewpointNone, "Canvas View")
			},
		},
	)

	for _, diag := range library.Diagrams {
		if diag == nil {
			continue
		}
		stager.treeDiagramNode(library, diag, &viewsNode.Children)
	}

	*parentChildren = append(*parentChildren, viewsNode)
}

func diagramBadgeLabel(diag *Diagram) string {
	switch diag.DiagramKind {
	case DiagramKindSketch:
		return fmt.Sprintf("%s [Sketch]", diag.Name)
	case DiagramKindCanvas:
		return fmt.Sprintf("%s [Canvas]", diag.Name)
	default:
		if diag.Viewpoint != "" && diag.Viewpoint != ViewpointNone {
			return fmt.Sprintf("%s [%s]", diag.Name, ViewpointLabel(diag.Viewpoint))
		}
		return diag.Name
	}
}

func (stager *Stager) treeDiagramNode(library *Library, diag *Diagram, parentChildren *[]*tree.Node) {
	isExpanded := slices.Contains(library.DiagramsWhoseNodeIsExpanded, diag)
	dNode := &tree.Node{
		Name:               diagramBadgeLabel(diag),
		HasCheckboxButton:        true,
		IsChecked:          diag.IsChecked,
		IsExpanded:         isExpanded,
		IsNodeClickable:    true,
		IsInEditMode:       diag.GetIsInRenameMode(),
		OnClick:            onNodeClicked(stager, diag),
		OnNameChange:       stager.onNameChange(diag),
		OnIsExpandedChange: onIsExpandedChangeSlice(stager, diag, &library.DiagramsWhoseNodeIsExpanded),
		OnIsCheckedChanged: func(checked bool) {
			if checked {
				for _, other := range stager.stage.GetInstancesByOrder[*Diagram]() {
					other.IsChecked = (other == diag)
				}
			} else {
				diag.IsChecked = false
			}
			stager.stage.Commit()
		},
	}
	if diag.GetIsInRenameMode() {
		dNode.Name = diag.Name
	}

	addRenameButton(diag, dNode, stager)

	editIcon := buttons.BUTTON_edit_off
	editTip := "Enable diagram editing"
	if diag.IsEditable() {
		editIcon = buttons.BUTTON_edit
		editTip = "Lock diagram (read-only)"
	}
	dNode.Buttons = append(dNode.Buttons,
		&tree.Button{
			Name:            diag.Name + "-toggle-edit",
			Icon:            string(editIcon),
			HasToolTip:      true,
			ToolTipText:     editTip,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				diag.SetEditable(!diag.IsEditable())
				stager.stage.Commit()
			},
		},
		&tree.Button{
			Name:            diag.Name + "-delete",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete View",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				for _, es := range diag.Element_Shapes {
					if es != nil {
						es.Unstage(stager.stage)
					}
				}
				for _, gs := range diag.Group_Shapes {
					if gs != nil {
						gs.Unstage(stager.stage)
					}
				}
				for _, ns := range diag.Note_Shapes {
					if ns != nil {
						ns.Unstage(stager.stage)
					}
				}
				for _, cs := range diag.Connection_Shapes {
					if cs != nil {
						for _, cp := range cs.ControlPointShapes {
							if cp != nil {
								cp.Unstage(stager.stage)
							}
						}
						cs.Unstage(stager.stage)
					}
				}
				diag.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		},
	)

	if diag.DiagramKind == DiagramKindArchimate {
		stager.treeDiagramArchimateLayers(diag, &dNode.Children)
	}
	stager.treeDiagramAnnotations(diag, &dNode.Children)

	*parentChildren = append(*parentChildren, dNode)
}

func defaultElementTypeForLayer(layer ArchimateLayer) ElementType {
	switch layer {
	case LayerStrategy:
		return ElementCapability
	case LayerBusiness:
		return ElementBusinessProcess
	case LayerApplication:
		return ElementApplicationComponent
	case LayerTechnology:
		return ElementNode
	case LayerPhysical:
		return ElementEquipment
	case LayerMotivation:
		return ElementGoal
	case LayerImplementation:
		return ElementWorkPackage
	default:
		return ElementLocation
	}
}

func nextDiagramPlacementSlot(diag *Diagram) (float64, float64) {
	idx := len(diag.Element_Shapes) + len(diag.Note_Shapes)
	col := idx % 4
	row := idx / 4
	x := 64.0 + float64(col)*(diag.GetDefaultBoxWidth()+44.0)
	y := 72.0 + float64(row)*(diag.GetDefaultBoxHeigth()+44.0)
	return x, y
}

// autoConnectElementOnDiagram adds ConnectionShapes for any existing model Relationships between es.Element
// and other ElementShapes already present on diag.
func (stager *Stager) autoConnectElementOnDiagram(diag *Diagram, es *ElementShape) {
	if diag == nil || es == nil || es.Element == nil {
		return
	}
	shapeByEl := make(map[*ArchimateElement]*ElementShape)
	for _, other := range diag.Element_Shapes {
		if other != nil && other.Element != nil {
			shapeByEl[other.Element] = other
		}
	}
	existingRelOnDiag := make(map[*Relationship]bool)
	for _, cs := range diag.Connection_Shapes {
		if cs != nil && cs.Relationship != nil {
			existingRelOnDiag[cs.Relationship] = true
		}
	}
	for _, rel := range stager.stage.GetInstancesByOrder[*Relationship]() {
		if rel == nil || existingRelOnDiag[rel] || rel.Source == nil || rel.Target == nil {
			continue
		}
		if rel.Source != es.Element && rel.Target != es.Element {
			continue
		}
		srcShape := shapeByEl[rel.Source]
		dstShape := shapeByEl[rel.Target]
		if srcShape != nil && dstShape != nil {
			cs := (&ConnectionShape{
				Name:               fmt.Sprintf("%s-%s-%d", rel.RelationshipType, diag.Name, len(diag.Connection_Shapes)+1),
				Relationship:       rel,
				SourceElementShape: srcShape,
				TargetElementShape: dstShape,
			}).Stage(stager.stage)
			diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
			existingRelOnDiag[rel] = true
		}
	}
}

func (stager *Stager) treeDiagramArchimateLayers(diag *Diagram, parentChildren *[]*tree.Node) {
	shapeByEl := make(map[*ArchimateElement]*ElementShape)
	for _, es := range diag.Element_Shapes {
		if es != nil && es.Element != nil && shapeByEl[es.Element] == nil {
			shapeByEl[es.Element] = es
		}
	}

	allElements := stager.stage.GetInstancesByOrder[*ArchimateElement]()

	for _, layer := range AllArchimateLayers() {
		var layerEls []*ArchimateElement
		placedCount := 0
		for _, el := range allElements {
			if el != nil && el.Layer == layer {
				layerEls = append(layerEls, el)
				if shapeByEl[el] != nil {
					placedCount++
				}
			}
		}

		inScope := IsLayerAllowedInViewpoint(diag.Viewpoint, layer)
		if !inScope && placedCount == 0 && len(layerEls) == 0 {
			continue
		}

		scopeTag := ""
		if !inScope && diag.Viewpoint != "" && diag.Viewpoint != ViewpointNone {
			scopeTag = " (outside viewpoint)"
		}
		key := fmt.Sprintf("diag:%s:layer:%s", diag.ArchimateID, layer)
		layerNode := &tree.Node{
			Name:               fmt.Sprintf("%s (%d/%d)%s", layer, placedCount, len(layerEls), scopeTag),
			IsExpanded:         stager.isTreeKeyExpanded(key, placedCount > 0),
			OnIsExpandedChange: stager.onToggleTreeKey(key),
		}

		currentLayer := layer
		layerNode.Buttons = append(layerNode.Buttons, &tree.Button{
			Name:            fmt.Sprintf("add-el-%s-%s", diag.ArchimateID, currentLayer),
			Icon:            string(buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipText:     fmt.Sprintf("Create %s element and place on %s", currentLayer, diag.Name),
			ToolTipPosition: tree.Above,
			OnClick: func() {
				et := defaultElementTypeForLayer(currentLayer)
				el := (&ArchimateElement{
					Name:        fmt.Sprintf("New %s", HumanElementTypeLabel(et)),
					Layer:       currentLayer,
					ElementType: et,
				}).Stage(stager.stage)
				el.SetIsInRenameMode(true)
				x, y := nextDiagramPlacementSlot(diag)
				es := (&ElementShape{
					Name:    el.Name + "-" + diag.Name,
					Element: el,
				}).Stage(stager.stage)
				es.SetReceiver(es)
				es.SetX(x)
				es.SetY(y)
				es.SetWidth(diag.GetDefaultBoxWidth())
				es.SetHeight(diag.GetDefaultBoxHeigth())
				diag.Element_Shapes = append(diag.Element_Shapes, es)
				stager.stage.Commit()
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(el, "ArchimateElement")
				}
			},
		})

		for _, el := range layerEls {
			currentEl := el
			placedShape := shapeByEl[currentEl]
			isChecked := placedShape != nil
			elExpanded := slices.Contains(diag.ElementsWhoseNodeIsExpanded, currentEl)

			elLabel := fmt.Sprintf("%s (%s)", currentEl.Name, currentEl.ElementType)
			if currentEl.GetIsInRenameMode() {
				elLabel = currentEl.Name
			}

			elNode := &tree.Node{
				Name:               elLabel,
				HasCheckboxButton:        true,
				IsChecked:          isChecked,
				IsExpanded:         elExpanded,
				IsNodeClickable:    true,
				IsInEditMode:       currentEl.GetIsInRenameMode(),
				OnNameChange:       stager.onNameChange(currentEl),
				OnIsExpandedChange: onIsExpandedChangeSlice(stager, currentEl, &diag.ElementsWhoseNodeIsExpanded),
				OnClick: func(frontNode *tree.Node) {
					if stager.probeForm != nil {
						stager.probeForm.FillUpFormFromGongstruct(currentEl, "ArchimateElement")
					}
					if placedShape != nil {
						fillUpShapeAppearanceForm(stager, placedShape)
					} else {
						clearShapeAppearanceForm(stager)
					}
					stager.stage.CommitWithSuspendedCallbacks()
				},
				OnIsCheckedChanged: func(checked bool) {
					if checked {
						if shapeByEl[currentEl] != nil {
							return
						}
						x, y := nextDiagramPlacementSlot(diag)
						w := diag.GetDefaultBoxWidth()
						h := diag.GetDefaultBoxHeigth()
						if currentEl.ElementType == ElementJunction {
							w, h = 18, 18
						}
						es := (&ElementShape{
							Name:    currentEl.Name + "-" + diag.Name,
							Element: currentEl,
						}).Stage(stager.stage)
						es.SetReceiver(es)
						es.SetX(x)
						es.SetY(y)
						es.SetWidth(w)
						es.SetHeight(h)
						diag.Element_Shapes = append(diag.Element_Shapes, es)
						stager.autoConnectElementOnDiagram(diag, es)
						stager.stage.Commit()
					} else {
						var kept []*ElementShape
						for _, es := range diag.Element_Shapes {
							if es != nil && es.Element == currentEl {
								es.Unstage(stager.stage)
							} else if es != nil {
								kept = append(kept, es)
							}
						}
						diag.Element_Shapes = kept
						stager.stage.Commit()
					}
				},
			}
			addRenameButton(currentEl, elNode, stager)

			if placedShape != nil {
				// Button to add a nested child element inside placedShape
				elNode.Buttons = append(elNode.Buttons, &tree.Button{
					Name:            placedShape.Name + "-add-nested",
					Icon:            string(buttons.BUTTON_add_box),
					HasToolTip:      true,
					ToolTipText:     "Create nested child element inside this container",
					ToolTipPosition: tree.Above,
					OnClick: func() {
						et := currentEl.ElementType
						childEl := (&ArchimateElement{
							Name:        fmt.Sprintf("Sub %s", HumanElementTypeLabel(et)),
							Layer:       currentEl.Layer,
							ElementType: et,
						}).Stage(stager.stage)
						if placedShape.GetWidth() < 260 {
							placedShape.SetWidth(300)
						}
						if placedShape.GetHeight() < 150 {
							placedShape.SetHeight(170)
						}
						childShape := (&ElementShape{
							Name:               childEl.Name + "-" + diag.Name,
							Element:            childEl,
							ParentElementShape: placedShape,
						}).Stage(stager.stage)
						childShape.SetReceiver(childShape)
						childShape.SetX(placedShape.GetX() + 20)
						childShape.SetY(placedShape.GetY() + 36)
						childShape.SetWidth(130)
						childShape.SetHeight(55)
						diag.Element_Shapes = append(diag.Element_Shapes, childShape)

						// Also create a Composition relationship between container and child
						compRel := (&Relationship{
							RelationshipType: RelComposition,
							Source:           currentEl,
							Target:           childEl,
						}).Stage(stager.stage)
						_ = compRel

						stager.stage.Commit()
						if stager.probeForm != nil {
							stager.probeForm.FillUpFormFromGongstruct(childEl, "ArchimateElement")
						}
					},
				})

				// List outgoing relationships whose target is also on this diagram
				stager.treeElementConnectionsInDiagram(diag, placedShape, shapeByEl, &elNode.Children)
			}

			layerNode.Children = append(layerNode.Children, elNode)
		}

		*parentChildren = append(*parentChildren, layerNode)
	}
}

func (stager *Stager) treeElementConnectionsInDiagram(
	diag *Diagram,
	srcShape *ElementShape,
	shapeByEl map[*ArchimateElement]*ElementShape,
	parentChildren *[]*tree.Node,
) {
	connByRel := make(map[*Relationship]*ConnectionShape)
	for _, cs := range diag.Connection_Shapes {
		if cs != nil && cs.Relationship != nil && cs.SourceElementShape == srcShape {
			connByRel[cs.Relationship] = cs
		}
	}

	for _, rel := range stager.stage.GetInstancesByOrder[*Relationship]() {
		if rel == nil || rel.Source != srcShape.Element || rel.Target == nil {
			continue
		}
		dstShape := shapeByEl[rel.Target]
		if dstShape == nil {
			continue
		}
		currentRel := rel
		existingConn := connByRel[currentRel]
		relTitle := fmt.Sprintf("→ %s : %s", currentRel.RelationshipType, currentRel.Target.Name)
		if currentRel.Name != "" {
			relTitle = fmt.Sprintf("→ %s (%s) : %s", currentRel.RelationshipType, currentRel.Name, currentRel.Target.Name)
		}
		relNode := &tree.Node{
			Name:            relTitle,
			HasCheckboxButton:     true,
			IsChecked:       existingConn != nil,
			IsNodeClickable: true,
			OnClick: func(frontNode *tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(currentRel, "Relationship")
				}
				if existingConn != nil {
					fillUpShapeAppearanceForm(stager, existingConn)
				}
				stager.stage.CommitWithSuspendedCallbacks()
			},
			OnIsCheckedChanged: func(checked bool) {
				if checked && existingConn == nil {
					cs := (&ConnectionShape{
						Name:               fmt.Sprintf("%s-%s-%d", currentRel.RelationshipType, diag.Name, len(diag.Connection_Shapes)+1),
						Relationship:       currentRel,
						SourceElementShape: srcShape,
						TargetElementShape: dstShape,
					}).Stage(stager.stage)
					diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
					stager.stage.Commit()
				} else if !checked && existingConn != nil {
					for _, cp := range existingConn.ControlPointShapes {
						if cp != nil {
							cp.Unstage(stager.stage)
						}
					}
					existingConn.Unstage(stager.stage)
					idx := slices.Index(diag.Connection_Shapes, existingConn)
					if idx != -1 {
						diag.Connection_Shapes = slices.Delete(diag.Connection_Shapes, idx, idx+1)
					}
					stager.stage.Commit()
				}
			},
		}
		*parentChildren = append(*parentChildren, relNode)
	}
}

func (stager *Stager) treeDiagramAnnotations(diag *Diagram, parentChildren *[]*tree.Node) {
	total := len(diag.Group_Shapes) + len(diag.Note_Shapes)
	annTitle := fmt.Sprintf("Groups & Notes (%d)", total)
	if diag.DiagramKind == DiagramKindSketch {
		annTitle = fmt.Sprintf("Stickies & Sketch Actors (%d)", total)
	} else if diag.DiagramKind == DiagramKindCanvas {
		annTitle = fmt.Sprintf("Canvas Blocks & Stickies (%d)", total)
	}

	annNode := &tree.Node{
		Name:               annTitle,
		IsExpanded:         diag.IsAnnotationsNodeExpanded || (diag.DiagramKind != DiagramKindArchimate && total > 0),
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&diag.IsAnnotationsNodeExpanded),
	}

	groupTip := "Add Visual Group Container"
	if diag.DiagramKind == DiagramKindCanvas {
		groupTip = "Add Canvas Block"
	}
	annNode.Buttons = append(annNode.Buttons, &tree.Button{
		Name:            diag.Name + "-add-group",
		Icon:            string(buttons.BUTTON_folder),
		HasToolTip:      true,
		ToolTipText:     groupTip,
		ToolTipPosition: tree.Above,
		OnClick: func() {
			lbl := fmt.Sprintf("Group %d", len(diag.Group_Shapes)+1)
			if diag.DiagramKind == DiagramKindCanvas {
				lbl = fmt.Sprintf("Canvas Block %d", len(diag.Group_Shapes)+1)
			}
			gs := (&DiagramGroupShape{
				Name:  lbl + "-" + diag.Name,
				Label: lbl,
			}).Stage(stager.stage)
			gs.SetReceiver(gs)
			gs.SetX(60 + float64(len(diag.Group_Shapes)*30))
			gs.SetY(60 + float64(len(diag.Group_Shapes)*30))
			gs.SetWidth(360)
			gs.SetHeight(220)
			diag.Group_Shapes = append(diag.Group_Shapes, gs)
			diag.IsAnnotationsNodeExpanded = true
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(gs, "DiagramGroupShape")
			}
		},
	})

	noteKind := VisualKindNote
	noteTip := "Add Diagram Note"
	if diag.DiagramKind == DiagramKindSketch {
		noteKind = VisualKindSketchSticky
		noteTip = "Add Sketch Sticky"
	} else if diag.DiagramKind == DiagramKindCanvas {
		noteKind = VisualKindCanvasSticky
		noteTip = "Add Canvas Sticky"
	}
	annNode.Buttons = append(annNode.Buttons, &tree.Button{
		Name:            diag.Name + "-add-note",
		Icon:            string(buttons.BUTTON_note_add),
		HasToolTip:      true,
		ToolTipText:     noteTip,
		ToolTipPosition: tree.Above,
		OnClick: func() {
			x, y := nextDiagramPlacementSlot(diag)
			ns := (&DiagramNoteShape{
				Name:       fmt.Sprintf("%s-%s-%d", noteKind, diag.Name, len(diag.Note_Shapes)+1),
				VisualKind: noteKind,
				Content:    "Note",
			}).Stage(stager.stage)
			ns.SetReceiver(ns)
			ns.SetX(x)
			ns.SetY(y)
			ns.SetWidth(185)
			ns.SetHeight(80)
			diag.Note_Shapes = append(diag.Note_Shapes, ns)
			diag.IsAnnotationsNodeExpanded = true
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(ns, "DiagramNoteShape")
			}
		},
	})

	if diag.DiagramKind == DiagramKindSketch {
		annNode.Buttons = append(annNode.Buttons, &tree.Button{
			Name:            diag.Name + "-add-sketch-actor",
			Icon:            string(buttons.BUTTON_person),
			HasToolTip:      true,
			ToolTipText:     "Add Sketch Actor",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				x, y := nextDiagramPlacementSlot(diag)
				ns := (&DiagramNoteShape{
					Name:       fmt.Sprintf("Actor-%s-%d", diag.Name, len(diag.Note_Shapes)+1),
					VisualKind: VisualKindSketchActor,
					Content:    "Actor",
				}).Stage(stager.stage)
				ns.SetReceiver(ns)
				ns.SetX(x)
				ns.SetY(y)
				ns.SetWidth(110)
				ns.SetHeight(80)
				diag.Note_Shapes = append(diag.Note_Shapes, ns)
				diag.IsAnnotationsNodeExpanded = true
				stager.stage.Commit()
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(ns, "DiagramNoteShape")
				}
			},
		})
	}

	for _, gs := range diag.Group_Shapes {
		if gs == nil {
			continue
		}
		curGS := gs
		gNode := &tree.Node{
			Name:            fmt.Sprintf("[Group] %s", curGS.Label),
			IsNodeClickable: true,
			OnClick: func(frontNode *tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(curGS, "DiagramGroupShape")
				}
				fillUpShapeAppearanceForm(stager, curGS)
				stager.stage.CommitWithSuspendedCallbacks()
			},
		}
		gNode.Buttons = append(gNode.Buttons, &tree.Button{
			Name:            curGS.Name + "-del",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete Group",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				curGS.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		annNode.Children = append(annNode.Children, gNode)
	}

	for _, ns := range diag.Note_Shapes {
		if ns == nil {
			continue
		}
		curNS := ns
		summary := strings.ReplaceAll(strings.TrimSpace(curNS.Content), "\n", " ")
		if len(summary) > 36 {
			summary = summary[:36] + "…"
		}
		if summary == "" && curNS.ReferencedDiagram != nil {
			summary = "↗ " + curNS.ReferencedDiagram.Name
		}
		if summary == "" {
			summary = curNS.Name
		}
		nNode := &tree.Node{
			Name:            fmt.Sprintf("[%s] %s", curNS.VisualKind, summary),
			IsNodeClickable: true,
			OnClick: func(frontNode *tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(curNS, "DiagramNoteShape")
				}
				fillUpShapeAppearanceForm(stager, curNS)
				stager.stage.CommitWithSuspendedCallbacks()
			},
		}
		if curNS.VisualKind == VisualKindDiagramRef && curNS.ReferencedDiagram != nil {
			targetDiag := curNS.ReferencedDiagram
			nNode.Buttons = append(nNode.Buttons, &tree.Button{
				Name:            curNS.Name + "-jump",
				Icon:            string(buttons.BUTTON_open_in_new),
				HasToolTip:      true,
				ToolTipText:     "Switch to referenced view: " + targetDiag.Name,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					for _, d := range stager.stage.GetInstancesByOrder[*Diagram]() {
						d.IsChecked = (d == targetDiag)
					}
					stager.stage.Commit()
				},
			})
		}
		nNode.Buttons = append(nNode.Buttons, &tree.Button{
			Name:            curNS.Name + "-del",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete Note",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				curNS.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		annNode.Children = append(annNode.Children, nNode)
	}

	*parentChildren = append(*parentChildren, annNode)
}

func (stager *Stager) treeFoldersSection(library *Library, parentChildren *[]*tree.Node) {
	foldersRoot := &tree.Node{
		Name:               fmt.Sprintf("Model Folders (%d elements, %d relations)", len(library.Elements), len(library.Relationships)),
		IsExpanded:         library.IsFoldersNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsFoldersNodeExpanded),
	}

	for _, f := range library.Folders {
		if f == nil {
			continue
		}
		stager.treeFolderNode(library, f, &foldersRoot.Children)
	}

	*parentChildren = append(*parentChildren, foldersRoot)
}

func defaultElementTypeForFolder(ft FolderType) (ElementType, bool) {
	switch ft {
	case FolderStrategy:
		return ElementCapability, true
	case FolderBusiness:
		return ElementBusinessActor, true
	case FolderApplication:
		return ElementApplicationComponent, true
	case FolderTechnology:
		return ElementNode, true
	case FolderMotivation:
		return ElementGoal, true
	case FolderImplementationMigration:
		return ElementWorkPackage, true
	case FolderOther:
		return ElementLocation, true
	case FolderUser:
		return ElementApplicationComponent, true
	default:
		return "", false
	}
}

func (stager *Stager) treeFolderNode(library *Library, folder *Folder, parentChildren *[]*tree.Node) {
	count := len(folder.SubFolders) + len(folder.Elements) + len(folder.Relationships) + len(folder.Diagrams)
	key := "folder:" + folder.ArchimateID
	fNode := &tree.Node{
		Name:               fmt.Sprintf("%s (%d)", folder.Name, count),
		IsExpanded:         stager.isTreeKeyExpanded(key, false),
		IsNodeClickable:    true,
		IsInEditMode:       folder.GetIsInRenameMode(),
		OnClick:            onNodeClicked(stager, folder),
		OnNameChange:       stager.onNameChange(folder),
		OnIsExpandedChange: stager.onToggleTreeKey(key),
	}
	if folder.GetIsInRenameMode() {
		fNode.Name = folder.Name
	}
	addRenameButton(folder, fNode, stager)

	// Subfolder creation button
	fNode.Buttons = append(fNode.Buttons, &tree.Button{
		Name:            folder.ArchimateID + "-add-subfolder",
		Icon:            string(buttons.BUTTON_create_new_folder),
		HasToolTip:      true,
		ToolTipText:     "Add Subfolder",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			sf := (&Folder{
				Name:       fmt.Sprintf("Subfolder %d", len(folder.SubFolders)+1),
				FolderType: FolderUser,
			}).Stage(stager.stage)
			sf.SetOwningLibrary(library)
			sf.SetIsInRenameMode(true)
			folder.SubFolders = append(folder.SubFolders, sf)
			if stager.expandedTreeKeys == nil {
				stager.expandedTreeKeys = make(map[string]bool)
			}
			stager.expandedTreeKeys[key] = true
			stager.stage.Commit()
		},
	})

	if et, canAddEl := defaultElementTypeForFolder(folder.FolderType); canAddEl {
		fNode.Buttons = append(fNode.Buttons, &tree.Button{
			Name:            folder.ArchimateID + "-add-el",
			Icon:            string(buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipText:     "Add ArchiMate Element to " + folder.Name,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				el := (&ArchimateElement{
					Name:        fmt.Sprintf("New %s", HumanElementTypeLabel(et)),
					Layer:       LayerForElementType(et),
					ElementType: et,
				}).Stage(stager.stage)
				el.SetOwningLibrary(library)
				el.SetIsInRenameMode(true)
				folder.Elements = append(folder.Elements, el)
				if stager.expandedTreeKeys == nil {
					stager.expandedTreeKeys = make(map[string]bool)
				}
				stager.expandedTreeKeys[key] = true
				stager.stage.Commit()
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(el, "ArchimateElement")
				}
			},
		})
	}

	if folder.FolderType == FolderRelations {
		fNode.Buttons = append(fNode.Buttons, &tree.Button{
			Name:            folder.ArchimateID + "-add-rel",
			Icon:            string(buttons.BUTTON_add_link),
			HasToolTip:      true,
			ToolTipText:     "Add ArchiMate Relationship",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				var src, dst *ArchimateElement
				els := stager.stage.GetInstancesByOrder[*ArchimateElement]()
				if len(els) > 0 {
					src = els[0]
				}
				if len(els) > 1 {
					dst = els[1]
				} else {
					dst = src
				}
				rel := (&Relationship{
					RelationshipType: RelAssociation,
					Source:           src,
					Target:           dst,
				}).Stage(stager.stage)
				rel.SetOwningLibrary(library)
				folder.Relationships = append(folder.Relationships, rel)
				if stager.expandedTreeKeys == nil {
					stager.expandedTreeKeys = make(map[string]bool)
				}
				stager.expandedTreeKeys[key] = true
				stager.stage.Commit()
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(rel, "Relationship")
				}
			},
		})
	}

	if folder.FolderType == FolderUser {
		fNode.Buttons = append(fNode.Buttons, &tree.Button{
			Name:            folder.ArchimateID + "-del-folder",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete User Folder",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				folder.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
	}

	for _, sf := range folder.SubFolders {
		if sf != nil {
			stager.treeFolderNode(library, sf, &fNode.Children)
		}
	}

	for _, el := range folder.Elements {
		if el == nil {
			continue
		}
		curEl := el
		elKey := "repo-el:" + curEl.ArchimateID
		elNode := &tree.Node{
			Name:               fmt.Sprintf("%s [%s]", curEl.Name, curEl.ElementType),
			IsExpanded:         stager.isTreeKeyExpanded(elKey, false),
			IsNodeClickable:    true,
			IsInEditMode:       curEl.GetIsInRenameMode(),
			OnClick:            onNodeClicked(stager, curEl),
			OnNameChange:       stager.onNameChange(curEl),
			OnIsExpandedChange: stager.onToggleTreeKey(elKey),
		}
		if curEl.GetIsInRenameMode() {
			elNode.Name = curEl.Name
		}
		addRenameButton(curEl, elNode, stager)
		elNode.Buttons = append(elNode.Buttons, &tree.Button{
			Name:            curEl.ArchimateID + "-del",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete Element from Model",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				// Also delete relationships pointing to/from curEl
				for _, rel := range stager.stage.GetInstancesByOrder[*Relationship]() {
					if rel != nil && (rel.Source == curEl || rel.Target == curEl) {
						rel.Unstage(stager.stage)
					}
				}
				curEl.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		stager.treePropertiesSection("Properties", "el-props:"+curEl.ArchimateID, &curEl.Properties, &elNode.Children)
		fNode.Children = append(fNode.Children, elNode)
	}

	for _, rel := range folder.Relationships {
		if rel == nil {
			continue
		}
		curRel := rel
		srcName := "?"
		if curRel.Source != nil {
			srcName = curRel.Source.Name
		} else if curRel.SourceRelationship != nil {
			srcName = string(curRel.SourceRelationship.RelationshipType)
		}
		dstName := "?"
		if curRel.Target != nil {
			dstName = curRel.Target.Name
		} else if curRel.TargetRelationship != nil {
			dstName = string(curRel.TargetRelationship.RelationshipType)
		}
		relDesc := fmt.Sprintf("%s: %s → %s", curRel.RelationshipType, srcName, dstName)
		if curRel.Name != "" {
			relDesc = fmt.Sprintf("%s (%s): %s → %s", curRel.RelationshipType, curRel.Name, srcName, dstName)
		}
		rNode := &tree.Node{
			Name:            relDesc,
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, curRel),
		}
		rNode.Buttons = append(rNode.Buttons, &tree.Button{
			Name:            curRel.ArchimateID + "-del",
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete Relationship from Model",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				curRel.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			},
		})
		fNode.Children = append(fNode.Children, rNode)
	}

	for _, d := range folder.Diagrams {
		if d == nil {
			continue
		}
		curD := d
		dRefNode := &tree.Node{
			Name:            diagramBadgeLabel(curD),
			IsNodeClickable: true,
			OnClick: func(frontNode *tree.Node) {
				for _, other := range stager.stage.GetInstancesByOrder[*Diagram]() {
					other.IsChecked = (other == curD)
				}
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(curD, "Diagram")
				}
				stager.stage.Commit()
			},
		}
		fNode.Children = append(fNode.Children, dRefNode)
	}

	*parentChildren = append(*parentChildren, fNode)
}

func (stager *Stager) treePropertiesSection(title string, key string, props *[]*Property, parentChildren *[]*tree.Node) {
	if props == nil {
		return
	}
	pFolder := &tree.Node{
		Name:               fmt.Sprintf("%s (%d)", title, len(*props)),
		IsExpanded:         stager.isTreeKeyExpanded(key, false),
		OnIsExpandedChange: stager.onToggleTreeKey(key),
	}
	pFolder.Buttons = append(pFolder.Buttons, &tree.Button{
		Name:            key + "-add-prop",
		Icon:            string(buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Key/Value Property",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			p := (&Property{
				Name:  fmt.Sprintf("key_%d", len(*props)+1),
				Value: "value",
			}).Stage(stager.stage)
			p.SetOwningLibrary(stager.getRootLibrary())
			*props = append(*props, p)
			if stager.expandedTreeKeys == nil {
				stager.expandedTreeKeys = make(map[string]bool)
			}
			stager.expandedTreeKeys[key] = true
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(p, "Property")
			}
		},
	})
	for _, p := range *props {
		if p == nil {
			continue
		}
		curP := p
		pNode := &tree.Node{
			Name:            fmt.Sprintf("%s = %s", curP.Name, curP.Value),
			IsNodeClickable: true,
			OnClick:         onNodeClicked(stager, curP),
		}
		pNode.Buttons = append(pNode.Buttons, &tree.Button{
			Name:            key + "-del-" + curP.Name,
			Icon:            string(buttons.BUTTON_delete),
			HasToolTip:      true,
			ToolTipText:     "Delete Property",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				idx := slices.Index(*props, curP)
				if idx != -1 {
					*props = slices.Delete(*props, idx, idx+1)
				}
				curP.Unstage(stager.stage)
				stager.stage.Commit()
			},
		})
		pFolder.Children = append(pFolder.Children, pNode)
	}
	*parentChildren = append(*parentChildren, pFolder)
}

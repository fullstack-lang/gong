package models

import (
	"encoding/base64"
	"go/parser"
	"go/token"
	"strings"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func (stager *Stager) treeLibrary(
	treeInstance *tree.Tree,
	library *Library,
	parentNodes *[]*tree.Node,
	currentView ViewType,
) {
	libraryNode := &tree.Node{
		Name:            library.Name,
		IsExpanded:      library.IsExpanded,
		IsNodeClickable: true,
		IsInEditMode:    library.isInRenameMode,
	}
	if stager.selectedLibrary == library {
		libraryNode.BackgroundColor = "lightgrey"
	}
	*parentNodes = append(*parentNodes, libraryNode)

	addRenameButton(library, libraryNode, stager)
	libraryNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&library.IsExpanded)
	libraryNode.OnNameChange = stager.onNameChange(library)
	libraryNode.OnClick = func(frontNode *tree.Node) {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(library, GetPointerToGongstructName[*Library]())
		}
		clearShapeAppearanceForm(stager)
		stager.selectedLibrary = library
		stager.stage.Commit()
	}

	confSubLibraries := ItemButtonConfiguration[
		Library, *Library, // AT, PAT (Added Element)
		Library, *Library, // ParentAT, PParentAT (Parent Element)
	]{
		parentNode:                         libraryNode,
		sliceForNewAddedItem:               &library.SubLibraries,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &library.IsExpanded,
		IsButtonInMenu:                     true,
	}
	addCreateItemButton(stager, confSubLibraries)

	confPlants := ItemButtonConfiguration[
		PlantAbstract, *PlantAbstract, // AT, PAT (Added Element)
		Library, *Library, // ParentAT, PParentAT (Parent Element)
	]{
		parentNode:                         libraryNode,
		sliceForNewAddedItem:               &library.Plants,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &library.IsExpanded,
		IsButtonInMenu:                     true,
	}
	addCreateItemButton(stager, confPlants)

	if library == stager.getRootLibrary() || library.IsRootLibrary {
		triggerGalleryRender := func() {
			stager.StartRaytraceRender(RaytraceSceneGalleryMuseum, nil)
		}

		triggerGalleryExport := func() {
			pyContent := stager.GenerateGalleryMuseumBlenderPy()
			if pyContent == "" {
				return
			}
			stager.loadStage.Reset()
			fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)
			fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
			fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-gallery-museum-blender.py"
			stager.loadStage.Commit()

			time.Sleep(1 * time.Second)
			stager.load()
		}

		galleryRenderInlineBtn := &tree.Button{
			Name:            "render Gallery Museum (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render all objects in a gallery/museum setting inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick:         triggerGalleryRender,
		}
		galleryInlineBtn := &tree.Button{
			Name:            "export Gallery Museum Blender (.py)",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export all objects in a gallery/museum setting (.py for Blender)",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick:         triggerGalleryExport,
		}
		libraryNode.Buttons = append([]*tree.Button{galleryRenderInlineBtn, galleryInlineBtn}, libraryNode.Buttons...)

		if libraryNode.Menu == nil {
			libraryNode.Menu = &tree.Menu{Name: "Menu"}
		}
		galleryRenderMenuBtn := &tree.Button{
			Name:            "render Gallery Museum (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render all objects in a gallery/museum setting inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick:         triggerGalleryRender,
		}
		galleryMenuBtn := &tree.Button{
			Name:            "export Gallery Museum Blender (.py)",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export all objects in a gallery/museum setting (.py for Blender)",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick:         triggerGalleryExport,
		}
		libraryNode.Menu.Buttons = append(libraryNode.Menu.Buttons, galleryRenderMenuBtn, galleryMenuBtn)
	}

	if library == stager.getRootLibrary() && DataFS != nil {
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
				if libraryNode.Menu == nil {
					libraryNode.Menu = &tree.Menu{Name: "Menu"}
				}
				libraryNode.Menu.Buttons = append(libraryNode.Menu.Buttons, &tree.Button{
					Name: entryName,
					Icon: string(buttons.BUTTON_file_open),
					OnClick: func() {
						content, err := DataFS.ReadFile("data/" + entryName)
						if err == nil {
							// if the user loads a data file, we don't want the file to be automatically overwritten
							stager.stage.OnInitCommitCallback = nil

							fset := token.NewFileSet()
							file, err := parser.ParseFile(fset, "", string(content), parser.ParseComments)
							if err == nil {
								stager.selectedLibrary = nil
								stager.stage.Reset()
								stager.stage.ParseAstFileFromAst(file, fset, true)
								stager.stage.ComputeReverseMaps()
								stager.stage.ComputeInstancesNb()
								stager.stage.ComputeReferenceAndOrders()
								stager.stage.Commit()
								stager.probeForm.Refresh()
							}
						}
					},
				})
			}
		}
	}

	for _, subLibrary := range library.SubLibraries {
		if subLibrary != nil {
			subLibrary.SetOwningLibrary(library)
		}
		stager.treeLibrary(treeInstance, subLibrary, &libraryNode.Children, currentView)
	}

	for _, plant := range library.Plants {
		if plant != nil {
			plant.SetOwningLibrary(library)
		}
		stager.treePlant(plant, &libraryNode.Children, currentView)
	}
}

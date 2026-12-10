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

func withBookTreeBadge(base string, isInRenameMode bool, hook string) string {
	if isInRenameMode || hook == "" {
		return base
	}
	return base + " [" + hook + "]"
}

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
		Name:       "Book Tree",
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
		name = "Book Library"
	}

	libraryNode := &tree.Node{
		Name:                 name,
		IsExpanded:           true,
		IsNodeClickable:      true,
		IsInEditMode:         library.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_menu_book),
	}
	*parentNodes = append(*parentNodes, libraryNode)

	addRenameButton(library, libraryNode, stager)
	libraryNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&library.IsExpanded)
	libraryNode.OnNameChange = stager.onNameChange(library)
	libraryNode.OnClick = onNodeClicked(stager, library)

	// Quick-action button to export the Book as a standalone Markdown (.md) document
	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-markdown",
		Icon:            string(tree_buttons.BUTTON_description),
		HasToolTip:      true,
		ToolTipText:     "Export Book as Markdown (.md)",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportMarkdown()
		},
	})

	// Quick-action button to export the Book as a Microsoft Word (.docx) document
	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-docx",
		Icon:            string(tree_buttons.BUTTON_article),
		HasToolTip:      true,
		ToolTipText:     "Export Book as Word Document (.docx)",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportDocx()
		},
	})

	// Quick-action button to export the static HTML website via lib/ssg
	libraryNode.Buttons = append(libraryNode.Buttons, &tree.Button{
		Name:            library.Name + "-export-ssg",
		Icon:            string(tree_buttons.BUTTON_web),
		HasToolTip:      true,
		ToolTipText:     "Export Book as Static Website (.zip via lib/ssg)",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			_, _ = stager.ExportWebsite()
		},
	})

	stager.treeDiagramsFolder(library, &libraryNode.Children)
	stager.treeBooksFolder(library, &libraryNode.Children)
	stager.treeImagesFolder(library, &libraryNode.Children)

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
		Name:            "add-book-diagram",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Book Structure Diagram",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			for _, d := range library.Diagrams {
				d.IsChecked = false
			}
			diag := (&DiagramBook{
				Name:                     fmt.Sprintf("Book Diagram %d", len(library.Diagrams)+1),
				IsChecked:                true,
				IsEditable_:              true,
				IsShowPrefix:             true,
				IsInAutoLayoutMode:       true,
				Width:                    1240,
				Height:                   820,
				DefaultBoxWidth:          250,
				DefaultBoxHeigth:         76,
				IsBooksNodeExpanded:      true,
				IsChaptersNodeExpanded:   true,
				IsParagraphsNodeExpanded: true,
				IsImagesNodeExpanded:     true,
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
					for _, other := range stager.stage.GetInstancesSorted[*DiagramBook]() {
						other.IsChecked = (other == diag)
					}
				}
				stager.stage.Commit()
			},
		}
		setCallbacksExpandableNode(stager, dNode, diag, &library.DiagramsWhoseNodeIsExpanded)
		addRenameButton(diag, dNode, stager)

		dNode.Buttons = append(dNode.Buttons, &tree.Button{
			Name:            diag.Name + "-toggle-pivot",
			Icon:            string(tree_buttons.BUTTON_compare_arrows),
			HasToolTip:      true,
			ToolTipText:     "Toggle Pivot Correspondences Badges",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				diag.IsShowPivotCorrespondences = !diag.IsShowPivotCorrespondences
				stager.stage.Commit()
			},
		})

		{
			showPrefixButton := &tree.Button{
				Name:            "Show Prefix",
				Icon:            string(tree_buttons.BUTTON_label),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Show Prefix",
				OnClick: func() {
					diag.IsShowPrefix = !diag.IsShowPrefix
					stager.stage.Commit()
				},
			}
			if diag.IsShowPrefix {
				showPrefixButton.Icon = string(tree_buttons.BUTTON_label_off)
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
				Icon:            string(tree_buttons.BUTTON_auto_fix_off),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Enable Auto Layout",
				OnClick: func() {
					diag.IsInAutoLayoutMode = !diag.IsInAutoLayoutMode
					stager.stage.Commit()
				},
			}
			if diag.IsInAutoLayoutMode {
				autoLayoutButton.Icon = string(tree_buttons.BUTTON_auto_mode)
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
				Icon:            string(tree_buttons.BUTTON_format_align_justify),
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				ToolTipText:     "Layout Diagram",
				OnClick: func() {
					layoutDiagram(diag, stager)
					stager.stage.Commit()
				},
			}
			if dNode.Menu == nil {
				dNode.Menu = &tree.Menu{Name: "Menu"}
			}
			dNode.Menu.Buttons = append(dNode.Menu.Buttons, layoutButton)
		}

		if len(library.Diagrams) > 1 {
			addDeleteBookMenuButton(dNode, "Delete Diagram", func() {
				library.Diagrams = slices.DeleteFunc(library.Diagrams, func(cand *DiagramBook) bool { return cand == diag })
				diag.Unstage(stager.stage)
				stager.stage.Clean()
				stager.stage.Commit()
			})
		}

		stager.treeDiagramElements(diag, &dNode.Children)
		EnsureRenameIsFirst(dNode)
		folder.Children = append(folder.Children, dNode)
	}
}

func (stager *Stager) treeDiagramElements(diag *DiagramBook, parentChildren *[]*tree.Node) {
	books := stager.stage.GetInstancesByOrder[*Book]()
	for bIdx, b := range books {
		book := b
		var bookShape *BookShape
		for _, sh := range diag.Book_Shapes {
			if sh != nil && sh.Book == book && !sh.GetIsHidden() {
				bookShape = sh
				break
			}
		}
		isBookOnDiag := bookShape != nil
		key := fmt.Sprintf("diag-%s-book-%d", diag.Name, bIdx)
		bNode := &tree.Node{
			Name:               "Book: " + book.Name,
			IsExpanded:         stager.isTreeKeyExpanded(key, true),
			IsNodeClickable:    true,
			HasCheckboxButton:  true,
			IsChecked:          isBookOnDiag,
			OnClick:            onNodeClicked(stager, book),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
			OnIsCheckedChanged: func(isChecked bool) {
				toggleBookShapeOnDiagram(stager.stage, diag, book, isChecked, 460, 36)
				stager.stage.Commit()
			},
		}
		addLayoutButtons(stager, diag, bNode, book, bookShape, isBookOnDiag)
		*parentChildren = append(*parentChildren, bNode)

		for chIdx, ch := range book.Chapters {
			stager.treeDiagramChapterNode(diag, ch, chIdx, 1, &bNode.Children)
		}
	}

	images := stager.stage.GetInstancesByOrder[*Image]()
	imgFolder := &tree.Node{
		Name:               fmt.Sprintf("Images (%d)", len(images)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         diag.IsImagesNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&diag.IsImagesNodeExpanded),
	}
	*parentChildren = append(*parentChildren, imgFolder)

	for imgIdx, img := range images {
		image := img
		imgOnDiag := false
		for _, sh := range diag.Image_Shapes {
			if sh != nil && sh.Image == image && !sh.GetIsHidden() {
				imgOnDiag = true
				break
			}
		}
		imgFolder.Children = append(imgFolder.Children, &tree.Node{
			Name:                 "Image: " + image.Name,
			IsNodeClickable:      true,
			HasCheckboxButton:    true,
			IsChecked:            imgOnDiag,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_image),
			OnClick:              onNodeClicked(stager, image),
			OnIsCheckedChanged: func(isChecked bool) {
				x := 620.0
				y := 305.0 + float64(imgIdx)*100.0
				toggleImageShapeOnDiagram(stager.stage, diag, image, isChecked, x, y)
				stager.stage.Commit()
			},
		})
	}
}

func (stager *Stager) treeDiagramChapterNode(diag *DiagramBook, ch *Chapter, idx int, depth int, parentChildren *[]*tree.Node) {
	if ch == nil {
		return
	}
	var chapterShape *ChapterShape
	for _, sh := range diag.Chapter_Shapes {
		if sh != nil && sh.Chapter == ch && !sh.GetIsHidden() {
			chapterShape = sh
			break
		}
	}
	isOnDiag := chapterShape != nil
	label := ch.Name
	if ch.GetComputedPrefix() != "" {
		label = ch.GetComputedPrefix() + " " + ch.Name
	}
	key := fmt.Sprintf("diag-%s-ch-%s-%d", diag.Name, ch.GetComputedPrefix(), idx)
	chNode := &tree.Node{
		Name:               "Chapter: " + label,
		IsExpanded:         stager.isTreeKeyExpanded(key, false),
		IsNodeClickable:    true,
		HasCheckboxButton:  true,
		IsChecked:          isOnDiag,
		OnClick:            onNodeClicked(stager, ch),
		OnIsExpandedChange: stager.onTreeKeyExpandedChange(key),
		OnIsCheckedChanged: func(isChecked bool) {
			x := 60.0 + float64(idx)*300.0
			y := 160.0 + float64(depth-1)*140.0
			toggleChapterShapeOnDiagram(stager.stage, diag, ch, isChecked, x, y)
			stager.stage.Commit()
		},
	}
	addLayoutButtons(stager, diag, chNode, ch, chapterShape, isOnDiag)
	*parentChildren = append(*parentChildren, chNode)

	for pIdx, p := range ch.Paragraphs {
		para := p
		var paraShape *ParagraphShape
		for _, sh := range diag.Paragraph_Shapes {
			if sh != nil && sh.Paragraph == para && !sh.GetIsHidden() {
				paraShape = sh
				break
			}
		}
		pOnDiag := paraShape != nil
		pKey := fmt.Sprintf("diag-%s-para-%s-%d", diag.Name, para.GetComputedPrefix(), pIdx)
		pNode := &tree.Node{
			Name:               "Paragraph: " + para.Name,
			IsExpanded:         stager.isTreeKeyExpanded(pKey, false),
			IsNodeClickable:    true,
			HasCheckboxButton:  true,
			IsChecked:          pOnDiag,
			OnClick:            onNodeClicked(stager, para),
			OnIsExpandedChange: stager.onTreeKeyExpandedChange(pKey),
			OnIsCheckedChanged: func(isChecked bool) {
				x := 60.0 + float64(idx)*300.0
				y := 300.0 + float64(pIdx)*100.0
				toggleParagraphShapeOnDiagram(stager.stage, diag, para, isChecked, x, y)
				stager.stage.Commit()
			},
		}
		addLayoutButtons(stager, diag, pNode, para, paraShape, pOnDiag)
		for pImgIdx, pImg := range para.Images {
			image := pImg
			imgOnDiag := false
			for _, sh := range diag.Image_Shapes {
				if sh != nil && sh.Image == image && !sh.GetIsHidden() {
					imgOnDiag = true
					break
				}
			}
			pNode.Children = append(pNode.Children, &tree.Node{
				Name:              "Image: " + image.Name,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         imgOnDiag,
				OnClick:           onNodeClicked(stager, image),
				OnIsCheckedChanged: func(isChecked bool) {
					x := 180.0 + float64(idx)*300.0
					y := 420.0 + float64(pImgIdx)*100.0
					toggleImageShapeOnDiagram(stager.stage, diag, image, isChecked, x, y)
					stager.stage.Commit()
				},
			})
		}
		chNode.Children = append(chNode.Children, pNode)
	}

	for imgIdx, img := range ch.Images {
		image := img
		imgOnDiag := false
		for _, sh := range diag.Image_Shapes {
			if sh != nil && sh.Image == image && !sh.GetIsHidden() {
				imgOnDiag = true
				break
			}
		}
		chNode.Children = append(chNode.Children, &tree.Node{
			Name:              "Image: " + image.Name,
			IsNodeClickable:   true,
			HasCheckboxButton: true,
			IsChecked:         imgOnDiag,
			OnClick:           onNodeClicked(stager, image),
			OnIsCheckedChanged: func(isChecked bool) {
				x := 180.0 + float64(idx)*300.0
				y := 420.0 + float64(imgIdx)*100.0
				toggleImageShapeOnDiagram(stager.stage, diag, image, isChecked, x, y)
				stager.stage.Commit()
			},
		})
	}

	for subIdx, sub := range ch.SubChapters {
		stager.treeDiagramChapterNode(diag, sub, subIdx, depth+1, &chNode.Children)
	}
}

func toggleBookShapeOnDiagram(stage *Stage, diag *DiagramBook, b *Book, show bool, defX, defY float64) {
	for _, sh := range diag.Book_Shapes {
		if sh != nil && sh.Book == b {
			if show {
				sh.SetIsHidden(false)
			} else {
				diag.Book_Shapes = slices.DeleteFunc(diag.Book_Shapes, func(c *BookShape) bool { return c == sh })
				sh.Unstage(stage)
			}
			return
		}
	}
	if show {
		sh := (&BookShape{Name: b.Name + "-" + diag.Name, Book: b}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetX(defX)
		sh.SetY(defY)
		sh.SetWidth(diag.GetDefaultBoxWidth() + 60)
		sh.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Book_Shapes = append(diag.Book_Shapes, sh)
	}
}

func toggleChapterShapeOnDiagram(stage *Stage, diag *DiagramBook, ch *Chapter, show bool, defX, defY float64) {
	for _, sh := range diag.Chapter_Shapes {
		if sh != nil && sh.Chapter == ch {
			if show {
				sh.SetIsHidden(false)
			} else {
				diag.Chapter_Shapes = slices.DeleteFunc(diag.Chapter_Shapes, func(c *ChapterShape) bool { return c == sh })
				sh.Unstage(stage)
			}
			return
		}
	}
	if show {
		sh := (&ChapterShape{Name: ch.Name + "-" + diag.Name, Chapter: ch}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetX(defX)
		sh.SetY(defY)
		sh.SetWidth(diag.GetDefaultBoxWidth())
		sh.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Chapter_Shapes = append(diag.Chapter_Shapes, sh)
	}
}

func toggleParagraphShapeOnDiagram(stage *Stage, diag *DiagramBook, p *Paragraph, show bool, defX, defY float64) {
	for _, sh := range diag.Paragraph_Shapes {
		if sh != nil && sh.Paragraph == p {
			if show {
				sh.SetIsHidden(false)
			} else {
				diag.Paragraph_Shapes = slices.DeleteFunc(diag.Paragraph_Shapes, func(c *ParagraphShape) bool { return c == sh })
				sh.Unstage(stage)
			}
			return
		}
	}
	if show {
		sh := (&ParagraphShape{Name: p.Name + "-" + diag.Name, Paragraph: p}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetX(defX)
		sh.SetY(defY)
		sh.SetWidth(diag.GetDefaultBoxWidth())
		sh.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Paragraph_Shapes = append(diag.Paragraph_Shapes, sh)
	}
}

func toggleImageShapeOnDiagram(stage *Stage, diag *DiagramBook, img *Image, show bool, defX, defY float64) {
	for _, sh := range diag.Image_Shapes {
		if sh != nil && sh.Image == img {
			if show {
				sh.SetIsHidden(false)
			} else {
				diag.Image_Shapes = slices.DeleteFunc(diag.Image_Shapes, func(c *ImageShape) bool { return c == sh })
				sh.Unstage(stage)
			}
			return
		}
	}
	if show {
		sh := (&ImageShape{Name: img.Name + "-" + diag.Name, Image: img}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetX(defX)
		sh.SetY(defY)
		sh.SetWidth(diag.GetDefaultBoxWidth())
		sh.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Image_Shapes = append(diag.Image_Shapes, sh)
	}
}

func (stager *Stager) treeBooksFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Books (%d)", len(library.Books)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsBooksNodeExpanded || len(library.Books) > 0,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsBooksNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            "add-book",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Book",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			b := (&Book{
				Name:                   fmt.Sprintf("Book %d", len(library.Books)+1),
				IsChaptersNodeExpanded: true,
			}).Stage(stager.stage)
			b.SetOwningLibrary(library)
			library.Books = append(library.Books, b)
			library.BooksWhoseNodeIsExpanded = append(library.BooksWhoseNodeIsExpanded, b)
			if diag := stager.getCurrentDiagram(); diag != nil {
				toggleBookShapeOnDiagram(stager.stage, diag, b, true, 460, 36)
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for _, b := range library.Books {
		book := b
		bNode := &tree.Node{
			Name:                 withBookTreeBadge(book.Name, book.GetIsInRenameMode(), formatSourceHooks(book.IF_to_sources)),
			IsExpanded:           slices.Contains(library.BooksWhoseNodeIsExpanded, book) || len(library.Books) == 1,
			IsNodeClickable:      true,
			IsInEditMode:         book.GetIsInRenameMode(),
			IsWithPreceedingIcon: true,
			PreceedingIcon:       string(tree_buttons.BUTTON_book),
			OnClick:              onNodeClicked(stager, book),
			OnNameChange:         stager.onNameChange(book),
		}
		setCallbacksExpandableNode(stager, bNode, book, &library.BooksWhoseNodeIsExpanded)
		addRenameButton(book, bNode, stager)
		addLayoutButtons[*Book, *BookShape](stager, stager.getCurrentDiagram(), bNode, book, nil, false)

		bNode.Buttons = append(bNode.Buttons, &tree.Button{
			Name:            book.Name + "-add-chapter",
			Icon:            string(tree_buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipText:     "Add Chapter",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				idx := len(book.Chapters) + 1
				ch := (&Chapter{
					Name:                     fmt.Sprintf("Chapter %d", idx),
					IsParagraphsNodeExpanded: true,
					IsImagesNodeExpanded:     true,
				}).Stage(stager.stage)
				ch.SetOwningLibrary(library)
				book.Chapters = append(book.Chapters, ch)
				if diag := stager.getCurrentDiagram(); diag != nil {
					toggleChapterShapeOnDiagram(stager.stage, diag, ch, true, 60.0+float64(idx-1)*290.0, 160)
				}
				stager.stage.Commit()
			},
		})

		addDeleteBookMenuButton(bNode, "Delete Book", func() {
			library.Books = slices.DeleteFunc(library.Books, func(cand *Book) bool { return cand == book })
			book.Unstage(stager.stage)
			stager.stage.Clean()
			stager.stage.Commit()
		})

		for idx, ch := range book.Chapters {
			stager.treeChapterNode(library, &book.Chapters, ch, idx, &bNode.Children)
		}

		EnsureRenameIsFirst(bNode)
		folder.Children = append(folder.Children, bNode)
	}
}

func (stager *Stager) treeChapterNode(
	library *Library,
	ownerSlice *[]*Chapter,
	ch *Chapter,
	idx int,
	parentChildren *[]*tree.Node,
) {
	if ch == nil {
		return
	}
	chapter := ch
	label := chapter.Name
	if !chapter.GetIsInRenameMode() && chapter.GetComputedPrefix() != "" {
		label = chapter.GetComputedPrefix() + " " + chapter.Name
	}
	label = withBookTreeBadge(label, chapter.GetIsInRenameMode(), formatSourceHooks(chapter.IF_to_sources))

	chNode := &tree.Node{
		Name:                 label,
		IsExpanded:           chapter.GetIsExpanded() || len(chapter.Paragraphs) > 0 || len(chapter.Images) > 0 || len(chapter.SubChapters) > 0,
		IsNodeClickable:      true,
		IsInEditMode:         chapter.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_article),
		OnClick:              onNodeClicked(stager, chapter),
		OnNameChange:         stager.onNameChange(chapter),
		OnIsExpandedChange:   stager.onIsExpandedChangeBool(&chapter.IsExpanded),
	}
	addRenameButton(chapter, chNode, stager)
	addLayoutButtons[*Chapter, *ChapterShape](stager, stager.getCurrentDiagram(), chNode, chapter, nil, false)

	// Quick buttons: Add Paragraph, Add Image, Add SubChapter
	chNode.Buttons = append(chNode.Buttons,
		&tree.Button{
			Name:            chapter.Name + "-add-para",
			Icon:            string(tree_buttons.BUTTON_notes),
			HasToolTip:      true,
			ToolTipText:     "Add Paragraph",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				p := (&Paragraph{
					Name:  fmt.Sprintf("%s - Paragraph %d", chapter.Name, len(chapter.Paragraphs)+1),
					Style: PARA_NORMAL,
				}).Stage(stager.stage)
				p.SetOwningLibrary(library)
				chapter.Paragraphs = append(chapter.Paragraphs, p)
				chapter.IsExpanded = true
				stager.stage.Commit()
			},
		},
		&tree.Button{
			Name:            chapter.Name + "-add-img",
			Icon:            string(tree_buttons.BUTTON_image),
			HasToolTip:      true,
			ToolTipText:     "Add Image / SVG Figure",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				img := (&Image{
					Name:   fmt.Sprintf("%s - Figure %d", chapter.Name, len(chapter.Images)+1),
					Format: IMAGE_SVG,
				}).Stage(stager.stage)
				img.SetOwningLibrary(library)
				library.Images = append(library.Images, img)
				library.IsImagesNodeExpanded = true
				chapter.Images = append(chapter.Images, img)
				chapter.IsExpanded = true
				stager.stage.Commit()
			},
		},
		&tree.Button{
			Name:            chapter.Name + "-add-subch",
			Icon:            string(tree_buttons.BUTTON_add),
			HasToolTip:      true,
			ToolTipText:     "Add Sub-Chapter",
			ToolTipPosition: tree.Above,
			OnClick: func() {
				sub := (&Chapter{
					Name: fmt.Sprintf("Section %s.%d", chapter.GetComputedPrefix(), len(chapter.SubChapters)+1),
				}).Stage(stager.stage)
				sub.SetOwningLibrary(library)
				chapter.SubChapters = append(chapter.SubChapters, sub)
				chapter.IsExpanded = true
				stager.stage.Commit()
			},
		},
	)

	if idx > 0 {
		addMenuActionButton(chNode, "Move Up", string(tree_buttons.BUTTON_arrow_upward), func() {
			s := *ownerSlice
			if idx > 0 && idx < len(s) {
				s[idx-1], s[idx] = s[idx], s[idx-1]
				stager.stage.Commit()
			}
		})
	}
	if idx < len(*ownerSlice)-1 {
		addMenuActionButton(chNode, "Move Down", string(tree_buttons.BUTTON_arrow_downward), func() {
			s := *ownerSlice
			if idx >= 0 && idx < len(s)-1 {
				s[idx], s[idx+1] = s[idx+1], s[idx]
				stager.stage.Commit()
			}
		})
	}

	addDeleteBookMenuButton(chNode, "Delete Chapter", func() {
		*ownerSlice = slices.DeleteFunc(*ownerSlice, func(cand *Chapter) bool { return cand == chapter })
		chapter.Unstage(stager.stage)
		stager.stage.Clean()
		stager.stage.Commit()
	})

	for pIdx, p := range chapter.Paragraphs {
		stager.treeParagraphNode(library, chapter, p, pIdx, &chNode.Children)
	}
	for imgIdx, img := range chapter.Images {
		stager.treeImageNode(&chapter.Images, img, imgIdx, &chNode.Children)
	}
	for subIdx, sub := range chapter.SubChapters {
		stager.treeChapterNode(library, &chapter.SubChapters, sub, subIdx, &chNode.Children)
	}

	EnsureRenameIsFirst(chNode)
	*parentChildren = append(*parentChildren, chNode)
}

func (stager *Stager) treeParagraphNode(
	library *Library,
	chapter *Chapter,
	p *Paragraph,
	idx int,
	parentChildren *[]*tree.Node,
) {
	if p == nil {
		return
	}
	para := p
	label := withBookTreeBadge(para.Name, para.GetIsInRenameMode(), formatSourceHooks(para.IF_to_sources))
	pNode := &tree.Node{
		Name:                 label,
		IsExpanded:           para.GetIsExpanded() || len(para.Images) > 0,
		IsNodeClickable:      true,
		IsInEditMode:         para.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_notes),
		OnClick:              onNodeClicked(stager, para),
		OnNameChange:         stager.onNameChange(para),
		OnIsExpandedChange:   stager.onIsExpandedChangeBool(&para.IsExpanded),
	}
	addRenameButton(para, pNode, stager)
	addLayoutButtons[*Paragraph, *ParagraphShape](stager, stager.getCurrentDiagram(), pNode, para, nil, false)

	pNode.Buttons = append(pNode.Buttons, &tree.Button{
		Name:            para.Name + "-add-img",
		Icon:            string(tree_buttons.BUTTON_image),
		HasToolTip:      true,
		ToolTipText:     "Attach Image to Paragraph",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			img := (&Image{
				Name:   fmt.Sprintf("%s - Figure %d", para.Name, len(para.Images)+1),
				Format: IMAGE_SVG,
			}).Stage(stager.stage)
			img.SetOwningLibrary(library)
			library.Images = append(library.Images, img)
			library.IsImagesNodeExpanded = true
			para.Images = append(para.Images, img)
			para.IsExpanded = true
			stager.stage.Commit()
		},
	})

	toggleNameLabel := "Show Name in Markdown"
	toggleNameIcon := string(tree_buttons.BUTTON_title)
	if para.IsShowNameInMarkdown {
		toggleNameLabel = "Hide Name in Markdown"
		toggleNameIcon = string(tree_buttons.BUTTON_label_off)
	}
	addMenuActionButton(pNode, toggleNameLabel, toggleNameIcon, func() {
		para.IsShowNameInMarkdown = !para.IsShowNameInMarkdown
		stager.stage.Commit()
	})

	if idx > 0 {
		addMenuActionButton(pNode, "Move Up", string(tree_buttons.BUTTON_arrow_upward), func() {
			if idx > 0 && idx < len(chapter.Paragraphs) {
				chapter.Paragraphs[idx-1], chapter.Paragraphs[idx] = chapter.Paragraphs[idx], chapter.Paragraphs[idx-1]
				stager.stage.Commit()
			}
		})
	}
	if idx < len(chapter.Paragraphs)-1 {
		addMenuActionButton(pNode, "Move Down", string(tree_buttons.BUTTON_arrow_downward), func() {
			if idx >= 0 && idx < len(chapter.Paragraphs)-1 {
				chapter.Paragraphs[idx], chapter.Paragraphs[idx+1] = chapter.Paragraphs[idx+1], chapter.Paragraphs[idx]
				stager.stage.Commit()
			}
		})
	}

	addDeleteBookMenuButton(pNode, "Delete Paragraph", func() {
		chapter.Paragraphs = slices.DeleteFunc(chapter.Paragraphs, func(cand *Paragraph) bool { return cand == para })
		para.Unstage(stager.stage)
		stager.stage.Clean()
		stager.stage.Commit()
	})

	for imgIdx, img := range para.Images {
		stager.treeImageNode(&para.Images, img, imgIdx, &pNode.Children)
	}

	EnsureRenameIsFirst(pNode)
	*parentChildren = append(*parentChildren, pNode)
}

func (stager *Stager) treeImageNode(
	ownerSlice *[]*Image,
	img *Image,
	idx int,
	parentChildren *[]*tree.Node,
) {
	if img == nil {
		return
	}
	image := img
	label := withBookTreeBadge(image.Name, image.GetIsInRenameMode(), formatSourceHooks(image.IF_to_sources))
	imgNode := &tree.Node{
		Name:                 label,
		IsNodeClickable:      true,
		IsInEditMode:         image.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_image),
		OnClick:              onNodeClicked(stager, image),
		OnNameChange:         stager.onNameChange(image),
	}
	addRenameButton(image, imgNode, stager)

	if idx > 0 {
		addMenuActionButton(imgNode, "Move Up", string(tree_buttons.BUTTON_arrow_upward), func() {
			s := *ownerSlice
			if idx > 0 && idx < len(s) {
				s[idx-1], s[idx] = s[idx], s[idx-1]
				stager.stage.Commit()
			}
		})
	}
	if idx < len(*ownerSlice)-1 {
		addMenuActionButton(imgNode, "Move Down", string(tree_buttons.BUTTON_arrow_downward), func() {
			s := *ownerSlice
			if idx >= 0 && idx < len(s)-1 {
				s[idx], s[idx+1] = s[idx+1], s[idx]
				stager.stage.Commit()
			}
		})
	}

	addMenuActionButton(imgNode, "Remove Image", string(tree_buttons.BUTTON_link_off), func() {
		*ownerSlice = slices.DeleteFunc(*ownerSlice, func(cand *Image) bool { return cand == image })
		stager.stage.Commit()
	})

	addDeleteBookMenuButton(imgNode, "Delete Image", func() {
		*ownerSlice = slices.DeleteFunc(*ownerSlice, func(cand *Image) bool { return cand == image })
		image.Unstage(stager.stage)
		stager.stage.Clean()
		stager.stage.Commit()
	})

	EnsureRenameIsFirst(imgNode)
	*parentChildren = append(*parentChildren, imgNode)
}

func (stager *Stager) treeImagesFolder(library *Library, parentChildren *[]*tree.Node) {
	folder := &tree.Node{
		Name:               fmt.Sprintf("Images (%d)", len(library.Images)),
		FontStyle:          tree.ITALIC,
		IsExpanded:         library.IsImagesNodeExpanded,
		OnIsExpandedChange: stager.onIsExpandedChangeBool(&library.IsImagesNodeExpanded),
	}
	folder.Buttons = append(folder.Buttons, &tree.Button{
		Name:            library.Name + "-add-image",
		Icon:            string(tree_buttons.BUTTON_add),
		HasToolTip:      true,
		ToolTipText:     "Add Image",
		ToolTipPosition: tree.Above,
		OnClick: func() {
			img := (&Image{
				Name:   fmt.Sprintf("Image %d", len(library.Images)+1),
				Format: IMAGE_SVG,
			}).Stage(stager.stage)
			img.SetOwningLibrary(library)
			library.Images = append(library.Images, img)
			library.IsImagesNodeExpanded = true
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(img, "Image")
			}
			stager.stage.Commit()
		},
	})
	*parentChildren = append(*parentChildren, folder)

	for imgIdx, img := range library.Images {
		stager.treeLibraryImageNode(library, img, imgIdx, &folder.Children)
	}
}

func (stager *Stager) treeLibraryImageNode(
	library *Library,
	img *Image,
	idx int,
	parentChildren *[]*tree.Node,
) {
	if img == nil {
		return
	}
	image := img
	label := withBookTreeBadge(image.Name, image.GetIsInRenameMode(), formatSourceHooks(image.IF_to_sources))
	imgNode := &tree.Node{
		Name:                 label,
		IsNodeClickable:      true,
		IsInEditMode:         image.GetIsInRenameMode(),
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(tree_buttons.BUTTON_image),
		OnClick:              onNodeClicked(stager, image),
		OnNameChange:         stager.onNameChange(image),
	}
	addRenameButton(image, imgNode, stager)

	if idx > 0 {
		addMenuActionButton(imgNode, "Move Up", string(tree_buttons.BUTTON_arrow_upward), func() {
			if idx > 0 && idx < len(library.Images) {
				library.Images[idx-1], library.Images[idx] = library.Images[idx], library.Images[idx-1]
				stager.stage.Commit()
			}
		})
	}
	if idx < len(library.Images)-1 {
		addMenuActionButton(imgNode, "Move Down", string(tree_buttons.BUTTON_arrow_downward), func() {
			if idx >= 0 && idx < len(library.Images)-1 {
				library.Images[idx], library.Images[idx+1] = library.Images[idx+1], library.Images[idx]
				stager.stage.Commit()
			}
		})
	}

	addDeleteBookMenuButton(imgNode, "Delete Image", func() {
		library.Images = slices.DeleteFunc(library.Images, func(cand *Image) bool { return cand == image })
		image.Unstage(stager.stage)
		stager.stage.Clean()
		stager.stage.Commit()
	})

	EnsureRenameIsFirst(imgNode)
	*parentChildren = append(*parentChildren, imgNode)
}

func addMenuActionButton(node *tree.Node, tooltip, icon string, onClick func()) {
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

func addDeleteBookMenuButton(node *tree.Node, tooltip string, onClick func()) {
	addMenuActionButton(node, tooltip, string(tree_buttons.BUTTON_delete), onClick)
}

func addLayoutButtons[AT interface {
	AbstractType
	comparable
}, CT LayoutConcreteType](
	stager *Stager,
	diagram *DiagramBook,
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
			toggleAbstractLayoutButton.Icon = string(tree_buttons.BUTTON_swap_horiz)
			toggleAbstractLayoutButton.ToolTipText = "Set layout to Horizontal"
		} else {
			toggleAbstractLayoutButton.Icon = string(tree_buttons.BUTTON_swap_vert)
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
			toggleDifferentButton.Icon = string(tree_buttons.BUTTON_check_box)
			toggleDifferentButton.ToolTipText = "Layout direction differs from abstract (currently " + concreteLayout.String() + "). Click to follow abstract layout (" + targetLayout + ")"
		} else {
			toggleDifferentButton.Icon = string(tree_buttons.BUTTON_check_box_outline_blank)
			toggleDifferentButton.ToolTipText = "Layout direction follows abstract (currently " + concreteLayout.String() + "). Click to invert to " + targetLayout
		}

		if node.Menu == nil {
			node.Menu = &tree.Menu{Name: "Menu"}
		}
		node.Menu.Buttons = append(node.Menu.Buttons, toggleDifferentButton)
	}
}

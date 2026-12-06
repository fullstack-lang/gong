package models

import (
	"fmt"
	"math"
	"slices"
)

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage

	for pass := 0; pass < 6; pass++ {
		changed := false

		if stager.enforceThereIsARootLibrary() {
			changed = true
		}

		stager.enforceOwningLibraryAndObjects()

		if stager.enforceBookHierarchyAndPrefixes() {
			changed = true
		}

		if stager.enforceAtLeastOneDiagram() {
			changed = true
		}

		if stager.enforceDiagramSliceConsistency() {
			changed = true
		}

		if stager.enforceShapesAbstractConsistency() {
			changed = true
		}

		if stager.enforceShapeOrphans() {
			changed = true
		}

		if stager.enforceShapeNames() {
			changed = true
		}

		if stager.enforceAutoLayout() {
			changed = true
		}

		stager.enforceStagerMaps()

		if changed {
			needCommit = true
		} else {
			break
		}
		stage.ComputeReverseMaps()
	}

	return needCommit
}

func (stager *Stager) enforceBookHierarchyAndPrefixes() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	if root.Name == "" || root.Name == "Root Library" {
		root.Name = "Book Library"
		changed = true
	}
	if root.NbPixPerCharacter <= 0 {
		root.NbPixPerCharacter = 8.0
		changed = true
	}

	ownedBooks := make(map[*Book]bool)
	for _, lib := range stage.GetInstancesSorted[*Library]() {
		validBooks := lib.Books[:0]
		for _, b := range lib.Books {
			if b != nil && stage.IsStaged(b) && !ownedBooks[b] {
				validBooks = append(validBooks, b)
				ownedBooks[b] = true
			} else {
				changed = true
			}
		}
		lib.Books = validBooks
	}

	for _, b := range stage.GetInstancesByOrder[*Book]() {
		if b.Name == "" {
			b.Name = "Untitled Book"
			changed = true
		}
		if !ownedBooks[b] {
			root.Books = append(root.Books, b)
			ownedBooks[b] = true
			changed = true
		}
	}

	ownedImages := make(map[*Image]bool)
	for _, lib := range stage.GetInstancesSorted[*Library]() {
		validLibImages := lib.Images[:0]
		for _, img := range lib.Images {
			if img != nil && stage.IsStaged(img) && !ownedImages[img] {
				validLibImages = append(validLibImages, img)
				ownedImages[img] = true
				if img.GetOwningLibrary() != lib {
					img.SetOwningLibrary(lib)
				}
			} else {
				changed = true
			}
		}
		lib.Images = validLibImages
	}

	for _, img := range stage.GetInstancesByOrder[*Image]() {
		if img.Format == "" {
			img.Format = IMAGE_SVG
			changed = true
		}
		if img.Name == "" {
			img.Name = "Figure"
			changed = true
		}
		if !ownedImages[img] {
			ownerLib := img.GetOwningLibrary()
			if ownerLib == nil || !stage.IsStaged(ownerLib) {
				ownerLib = root
			}
			if len(ownerLib.Images) == 0 {
				ownerLib.IsImagesNodeExpanded = true
			}
			img.SetOwningLibrary(ownerLib)
			ownerLib.Images = append(ownerLib.Images, img)
			ownedImages[img] = true
			changed = true
		}
	}

	stager.map_Chapter_Parent = make(map[*Chapter]*Chapter)
	stager.map_Chapter_Book = make(map[*Chapter]*Book)
	visitedChapters := make(map[*Chapter]bool)
	assignedImgPrefix := make(map[*Image]bool)

	var cleanChapterTree func(book *Book, parent *Chapter, ch *Chapter, prefix string)
	cleanChapterTree = func(book *Book, parent *Chapter, ch *Chapter, prefix string) {
		if ch == nil || !stage.IsStaged(ch) || visitedChapters[ch] {
			return
		}
		visitedChapters[ch] = true
		stager.map_Chapter_Book[ch] = book
		if parent != nil {
			stager.map_Chapter_Parent[ch] = parent
		}

		if ch.Name == "" {
			ch.Name = "Chapter " + prefix
			changed = true
		}
		if ch.GetComputedPrefix() != prefix {
			ch.SetComputedPrefix(prefix)
		}

		validParas := ch.Paragraphs[:0]
		seenPara := make(map[*Paragraph]bool)
		for idx, p := range ch.Paragraphs {
			if p == nil || !stage.IsStaged(p) || seenPara[p] {
				changed = true
				continue
			}
			seenPara[p] = true
			if p.Name == "" {
				p.Name = fmt.Sprintf("Paragraph %s.%d", prefix, idx+1)
				changed = true
			}
			if p.Style == "" {
				p.Style = PARA_NORMAL
				changed = true
			}
			paraPrefix := fmt.Sprintf("%s.P%d", prefix, idx+1)
			if p.GetComputedPrefix() != paraPrefix {
				p.SetComputedPrefix(paraPrefix)
			}

			validPImgs := p.Images[:0]
			seenPImg := make(map[*Image]bool)
			for pImgIdx, img := range p.Images {
				if img == nil || !stage.IsStaged(img) || seenPImg[img] {
					changed = true
					continue
				}
				seenPImg[img] = true
				if img.Format == "" {
					img.Format = IMAGE_SVG
					changed = true
				}
				if img.Name == "" {
					img.Name = "Figure"
					changed = true
				}
				if !assignedImgPrefix[img] {
					pImgPrefix := fmt.Sprintf("Fig %s.%d", paraPrefix, pImgIdx+1)
					if img.GetComputedPrefix() != pImgPrefix {
						img.SetComputedPrefix(pImgPrefix)
					}
					assignedImgPrefix[img] = true
				}
				validPImgs = append(validPImgs, img)
			}
			p.Images = validPImgs
			validParas = append(validParas, p)
		}
		ch.Paragraphs = validParas

		validImgs := ch.Images[:0]
		seenImg := make(map[*Image]bool)
		for idx, img := range ch.Images {
			if img == nil || !stage.IsStaged(img) || seenImg[img] {
				changed = true
				continue
			}
			seenImg[img] = true
			if img.Format == "" {
				img.Format = IMAGE_SVG
				changed = true
			}
			if img.Name == "" {
				img.Name = fmt.Sprintf("Figure %s.%d", prefix, idx+1)
				changed = true
			}
			imgPrefix := fmt.Sprintf("Fig %s.%d", prefix, idx+1)
			if img.GetComputedPrefix() != imgPrefix {
				img.SetComputedPrefix(imgPrefix)
			}
			assignedImgPrefix[img] = true
			validImgs = append(validImgs, img)
		}
		ch.Images = validImgs

		validSubs := ch.SubChapters[:0]
		for idx, sub := range ch.SubChapters {
			if sub == nil || !stage.IsStaged(sub) || visitedChapters[sub] {
				changed = true
				continue
			}
			subPrefix := fmt.Sprintf("%s.%d", prefix, idx+1)
			if sub.PrefixCode != "" {
				subPrefix = sub.PrefixCode
			}
			cleanChapterTree(book, ch, sub, subPrefix)
			validSubs = append(validSubs, sub)
		}
		ch.SubChapters = validSubs
	}

	for _, b := range stage.GetInstancesByOrder[*Book]() {
		validRootChapters := b.Chapters[:0]
		for idx, ch := range b.Chapters {
			if ch == nil || !stage.IsStaged(ch) || visitedChapters[ch] {
				changed = true
				continue
			}
			prefix := fmt.Sprintf("%d", idx+1)
			if ch.PrefixCode != "" {
				prefix = ch.PrefixCode
			}
			cleanChapterTree(b, nil, ch, prefix)
			validRootChapters = append(validRootChapters, ch)
		}
		b.Chapters = validRootChapters
	}

	// Ensure standalone staged Paragraphs and Images have sensible defaults even before attachment
	for _, p := range stage.GetInstancesByOrder[*Paragraph]() {
		if p.Style == "" {
			p.Style = PARA_NORMAL
			changed = true
		}
		if p.Name == "" {
			p.Name = "Paragraph"
			changed = true
		}
	}
	for _, img := range stage.GetInstancesByOrder[*Image]() {
		if !assignedImgPrefix[img] && img.GetComputedPrefix() != "" {
			img.SetComputedPrefix("")
		}
	}

	return changed
}

func (stager *Stager) enforceAtLeastOneDiagram() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	diagrams := stage.GetInstancesByOrder[*DiagramBook]()
	if len(diagrams) == 0 {
		diagramName := root.Name
		if diagramName == "" {
			diagramName = "Book Structure Overview"
		}
		diag := (&DiagramBook{
			Name:                     diagramName,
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
		}).Stage(stage)
		root.Diagrams = append(root.Diagrams, diag)
		root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)
		return true
	}

	validRootDiags := root.Diagrams[:0]
	inLib := make(map[*DiagramBook]bool)
	for _, d := range root.Diagrams {
		if d != nil && stage.IsStaged(d) && !inLib[d] {
			validRootDiags = append(validRootDiags, d)
			inLib[d] = true
		} else {
			changed = true
		}
	}
	root.Diagrams = validRootDiags

	anyChecked := false
	for _, d := range diagrams {
		if d.Width <= 0 {
			d.Width = 1240
			changed = true
		}
		if d.Height <= 0 {
			d.Height = 820
			changed = true
		}
		if d.DefaultBoxWidth <= 0 {
			d.DefaultBoxWidth = 250
			changed = true
		}
		if d.DefaultBoxHeigth <= 0 {
			d.DefaultBoxHeigth = 76
			changed = true
		}
		if !inLib[d] {
			root.Diagrams = append(root.Diagrams, d)
			inLib[d] = true
			changed = true
		}
		if d.IsChecked {
			anyChecked = true
		}
	}
	if !anyChecked && len(diagrams) > 0 {
		diagrams[0].IsChecked = true
		changed = true
	}

	return changed
}

func (stager *Stager) enforceDiagramSliceConsistency() (changed bool) {
	stage := stager.stage
	stagedBookShapes := *stage.GetInstancesSet[*BookShape]()
	stagedBooks := *stage.GetInstancesSet[*Book]()
	stagedChapterShapes := *stage.GetInstancesSet[*ChapterShape]()
	stagedChapters := *stage.GetInstancesSet[*Chapter]()
	stagedParaShapes := *stage.GetInstancesSet[*ParagraphShape]()
	stagedParas := *stage.GetInstancesSet[*Paragraph]()
	stagedImageShapes := *stage.GetInstancesSet[*ImageShape]()
	stagedImages := *stage.GetInstancesSet[*Image]()

	for _, diag := range stage.GetInstancesSorted[*DiagramBook]() {
		seenBook := make(map[*Book]bool)
		validBookShapes := diag.Book_Shapes[:0]
		for _, sh := range diag.Book_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedBookShapes[sh]
			_, bOk := stagedBooks[sh.Book]
			if !shOk || sh.Book == nil || !bOk || seenBook[sh.Book] {
				changed = true
				continue
			}
			seenBook[sh.Book] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validBookShapes = append(validBookShapes, sh)
		}
		diag.Book_Shapes = validBookShapes

		newBooks := make([]*Book, 0, len(validBookShapes))
		for _, sh := range validBookShapes {
			if !slices.Contains(newBooks, sh.Book) {
				newBooks = append(newBooks, sh.Book)
			}
		}
		if !slices.Equal(diag.Books, newBooks) {
			diag.Books = newBooks
			changed = true
		}

		seenCh := make(map[*Chapter]bool)
		validChShapes := diag.Chapter_Shapes[:0]
		for _, sh := range diag.Chapter_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedChapterShapes[sh]
			_, chOk := stagedChapters[sh.Chapter]
			if !shOk || sh.Chapter == nil || !chOk || seenCh[sh.Chapter] {
				changed = true
				continue
			}
			seenCh[sh.Chapter] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validChShapes = append(validChShapes, sh)
		}
		diag.Chapter_Shapes = validChShapes

		newChapters := make([]*Chapter, 0, len(validChShapes))
		for _, sh := range validChShapes {
			if !slices.Contains(newChapters, sh.Chapter) {
				newChapters = append(newChapters, sh.Chapter)
			}
		}
		if !slices.Equal(diag.Chapters, newChapters) {
			diag.Chapters = newChapters
			changed = true
		}

		seenPara := make(map[*Paragraph]bool)
		validParaShapes := diag.Paragraph_Shapes[:0]
		for _, sh := range diag.Paragraph_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedParaShapes[sh]
			_, pOk := stagedParas[sh.Paragraph]
			if !shOk || sh.Paragraph == nil || !pOk || seenPara[sh.Paragraph] {
				changed = true
				continue
			}
			seenPara[sh.Paragraph] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validParaShapes = append(validParaShapes, sh)
		}
		diag.Paragraph_Shapes = validParaShapes

		newParas := make([]*Paragraph, 0, len(validParaShapes))
		for _, sh := range validParaShapes {
			if !slices.Contains(newParas, sh.Paragraph) {
				newParas = append(newParas, sh.Paragraph)
			}
		}
		if !slices.Equal(diag.Paragraphs, newParas) {
			diag.Paragraphs = newParas
			changed = true
		}

		seenImg := make(map[*Image]bool)
		validImgShapes := diag.Image_Shapes[:0]
		for _, sh := range diag.Image_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedImageShapes[sh]
			_, imgOk := stagedImages[sh.Image]
			if !shOk || sh.Image == nil || !imgOk || seenImg[sh.Image] {
				changed = true
				continue
			}
			seenImg[sh.Image] = true
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validImgShapes = append(validImgShapes, sh)
		}
		diag.Image_Shapes = validImgShapes

		newImgs := make([]*Image, 0, len(validImgShapes))
		for _, sh := range validImgShapes {
			if !slices.Contains(newImgs, sh.Image) {
				newImgs = append(newImgs, sh.Image)
			}
		}
		if !slices.Equal(diag.Images, newImgs) {
			diag.Images = newImgs
			changed = true
		}

		maxBottom := 820.0
		maxRight := 1240.0
		checkBounds := func(rs RectShapeInterface) {
			if rs == nil || rs.GetIsHidden() {
				return
			}
			if rs.GetY()+rs.GetHeight()+48 > maxBottom {
				maxBottom = rs.GetY() + rs.GetHeight() + 48
			}
			if rs.GetX()+rs.GetWidth()+48 > maxRight {
				maxRight = rs.GetX() + rs.GetWidth() + 48
			}
		}
		for _, sh := range diag.Book_Shapes {
			checkBounds(sh)
		}
		for _, sh := range diag.Chapter_Shapes {
			checkBounds(sh)
		}
		for _, sh := range diag.Paragraph_Shapes {
			checkBounds(sh)
		}
		for _, sh := range diag.Image_Shapes {
			checkBounds(sh)
		}
		if math.Abs(diag.Height-maxBottom) > 1e-4 && (diag.IsInAutoLayoutMode || diag.Height < maxBottom) {
			diag.Height = maxBottom
			changed = true
		}
		if math.Abs(diag.Width-maxRight) > 1e-4 && (diag.IsInAutoLayoutMode || diag.Width < maxRight) {
			diag.Width = maxRight
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramBook]() {
		for _, sh := range diag.Book_Shapes {
			if sh != nil && sh.Book != nil {
				expected := sh.Book.Name + "-" + diag.Name
				if sh.Name != expected {
					sh.Name = expected
					changed = true
				}
			}
		}
		for _, sh := range diag.Chapter_Shapes {
			if sh != nil && sh.Chapter != nil {
				expected := sh.Chapter.Name + "-" + diag.Name
				if sh.Name != expected {
					sh.Name = expected
					changed = true
				}
			}
		}
		for _, sh := range diag.Paragraph_Shapes {
			if sh != nil && sh.Paragraph != nil {
				expected := sh.Paragraph.Name + "-" + diag.Name
				if sh.Name != expected {
					sh.Name = expected
					changed = true
				}
			}
		}
		for _, sh := range diag.Image_Shapes {
			if sh != nil && sh.Image != nil {
				expected := sh.Image.Name + "-" + diag.Name
				if sh.Name != expected {
					sh.Name = expected
					changed = true
				}
			}
		}
	}
	return changed
}

func (stager *Stager) enforceStagerMaps() {
	stager.map_Element_Diagrams = make(map[AbstractType][]DiagramIF)
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramBook]() {
		for _, b := range diag.Books {
			stager.map_Element_Diagrams[b] = append(stager.map_Element_Diagrams[b], diag)
		}
		for _, ch := range diag.Chapters {
			stager.map_Element_Diagrams[ch] = append(stager.map_Element_Diagrams[ch], diag)
		}
		for _, p := range diag.Paragraphs {
			stager.map_Element_Diagrams[p] = append(stager.map_Element_Diagrams[p], diag)
		}
		for _, img := range diag.Images {
			stager.map_Element_Diagrams[img] = append(stager.map_Element_Diagrams[img], diag)
		}
	}
}

// generated code - do not edit
package models

// AfterCreateFromFront is the Stage method called after a create from front.
func (stage *Stage) AfterCreateFromFront(instance GongstructIF) {
	if instance != nil {
		instance.GongAfterCreateFromFront(stage)
	}
}

type Gong__MouseEvent struct {
	ShiftKey bool
}

// OnAfterUpdateFromFront is the Stage method called after an update from front.
func (stage *Stage) OnAfterUpdateFromFront(old, new GongstructIF) {
	if old != nil {
		old.GongOnAfterUpdateFromFront(stage, new)
	}
}

// AfterDeleteFromFront is the Stage method called after a delete from front.
func (stage *Stage) AfterDeleteFromFront(staged, front GongstructIF) {
	if staged != nil {
		staged.GongAfterDeleteFromFront(stage, front)
	}
}

// insertion point
func (book *Book) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookCreateCallback != nil {
		stage.OnAfterBookCreateCallback.OnAfterCreate(stage, book)
	}
}

func (book *Book) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookUpdateCallback != nil {
		var frontBook *Book
		if front != nil {
			frontBook, _ = front.(*Book)
		}
		stage.OnAfterBookUpdateCallback.OnAfterUpdate(stage, book, frontBook)
	}
}

func (book *Book) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookDeleteCallback != nil {
		var frontBook *Book
		if front != nil {
			frontBook, _ = front.(*Book)
		}
		stage.OnAfterBookDeleteCallback.OnAfterDelete(stage, book, frontBook)
	}
}

func (bookshape *BookShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterBookShapeCreateCallback != nil {
		stage.OnAfterBookShapeCreateCallback.OnAfterCreate(stage, bookshape)
	}
}

func (bookshape *BookShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookShapeUpdateCallback != nil {
		var frontBookShape *BookShape
		if front != nil {
			frontBookShape, _ = front.(*BookShape)
		}
		stage.OnAfterBookShapeUpdateCallback.OnAfterUpdate(stage, bookshape, frontBookShape)
	}
}

func (bookshape *BookShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterBookShapeDeleteCallback != nil {
		var frontBookShape *BookShape
		if front != nil {
			frontBookShape, _ = front.(*BookShape)
		}
		stage.OnAfterBookShapeDeleteCallback.OnAfterDelete(stage, bookshape, frontBookShape)
	}
}

func (chapter *Chapter) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterChapterCreateCallback != nil {
		stage.OnAfterChapterCreateCallback.OnAfterCreate(stage, chapter)
	}
}

func (chapter *Chapter) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterChapterUpdateCallback != nil {
		var frontChapter *Chapter
		if front != nil {
			frontChapter, _ = front.(*Chapter)
		}
		stage.OnAfterChapterUpdateCallback.OnAfterUpdate(stage, chapter, frontChapter)
	}
}

func (chapter *Chapter) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterChapterDeleteCallback != nil {
		var frontChapter *Chapter
		if front != nil {
			frontChapter, _ = front.(*Chapter)
		}
		stage.OnAfterChapterDeleteCallback.OnAfterDelete(stage, chapter, frontChapter)
	}
}

func (chaptershape *ChapterShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterChapterShapeCreateCallback != nil {
		stage.OnAfterChapterShapeCreateCallback.OnAfterCreate(stage, chaptershape)
	}
}

func (chaptershape *ChapterShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterChapterShapeUpdateCallback != nil {
		var frontChapterShape *ChapterShape
		if front != nil {
			frontChapterShape, _ = front.(*ChapterShape)
		}
		stage.OnAfterChapterShapeUpdateCallback.OnAfterUpdate(stage, chaptershape, frontChapterShape)
	}
}

func (chaptershape *ChapterShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterChapterShapeDeleteCallback != nil {
		var frontChapterShape *ChapterShape
		if front != nil {
			frontChapterShape, _ = front.(*ChapterShape)
		}
		stage.OnAfterChapterShapeDeleteCallback.OnAfterDelete(stage, chaptershape, frontChapterShape)
	}
}

func (diagrambook *DiagramBook) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterDiagramBookCreateCallback != nil {
		stage.OnAfterDiagramBookCreateCallback.OnAfterCreate(stage, diagrambook)
	}
}

func (diagrambook *DiagramBook) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramBookUpdateCallback != nil {
		var frontDiagramBook *DiagramBook
		if front != nil {
			frontDiagramBook, _ = front.(*DiagramBook)
		}
		stage.OnAfterDiagramBookUpdateCallback.OnAfterUpdate(stage, diagrambook, frontDiagramBook)
	}
}

func (diagrambook *DiagramBook) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterDiagramBookDeleteCallback != nil {
		var frontDiagramBook *DiagramBook
		if front != nil {
			frontDiagramBook, _ = front.(*DiagramBook)
		}
		stage.OnAfterDiagramBookDeleteCallback.OnAfterDelete(stage, diagrambook, frontDiagramBook)
	}
}

func (image *Image) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterImageCreateCallback != nil {
		stage.OnAfterImageCreateCallback.OnAfterCreate(stage, image)
	}
}

func (image *Image) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterImageUpdateCallback != nil {
		var frontImage *Image
		if front != nil {
			frontImage, _ = front.(*Image)
		}
		stage.OnAfterImageUpdateCallback.OnAfterUpdate(stage, image, frontImage)
	}
}

func (image *Image) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterImageDeleteCallback != nil {
		var frontImage *Image
		if front != nil {
			frontImage, _ = front.(*Image)
		}
		stage.OnAfterImageDeleteCallback.OnAfterDelete(stage, image, frontImage)
	}
}

func (imageshape *ImageShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterImageShapeCreateCallback != nil {
		stage.OnAfterImageShapeCreateCallback.OnAfterCreate(stage, imageshape)
	}
}

func (imageshape *ImageShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterImageShapeUpdateCallback != nil {
		var frontImageShape *ImageShape
		if front != nil {
			frontImageShape, _ = front.(*ImageShape)
		}
		stage.OnAfterImageShapeUpdateCallback.OnAfterUpdate(stage, imageshape, frontImageShape)
	}
}

func (imageshape *ImageShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterImageShapeDeleteCallback != nil {
		var frontImageShape *ImageShape
		if front != nil {
			frontImageShape, _ = front.(*ImageShape)
		}
		stage.OnAfterImageShapeDeleteCallback.OnAfterDelete(stage, imageshape, frontImageShape)
	}
}

func (library *Library) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterLibraryCreateCallback != nil {
		stage.OnAfterLibraryCreateCallback.OnAfterCreate(stage, library)
	}
}

func (library *Library) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterLibraryUpdateCallback != nil {
		var frontLibrary *Library
		if front != nil {
			frontLibrary, _ = front.(*Library)
		}
		stage.OnAfterLibraryUpdateCallback.OnAfterUpdate(stage, library, frontLibrary)
	}
}

func (library *Library) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterLibraryDeleteCallback != nil {
		var frontLibrary *Library
		if front != nil {
			frontLibrary, _ = front.(*Library)
		}
		stage.OnAfterLibraryDeleteCallback.OnAfterDelete(stage, library, frontLibrary)
	}
}

func (paragraph *Paragraph) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterParagraphCreateCallback != nil {
		stage.OnAfterParagraphCreateCallback.OnAfterCreate(stage, paragraph)
	}
}

func (paragraph *Paragraph) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterParagraphUpdateCallback != nil {
		var frontParagraph *Paragraph
		if front != nil {
			frontParagraph, _ = front.(*Paragraph)
		}
		stage.OnAfterParagraphUpdateCallback.OnAfterUpdate(stage, paragraph, frontParagraph)
	}
}

func (paragraph *Paragraph) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterParagraphDeleteCallback != nil {
		var frontParagraph *Paragraph
		if front != nil {
			frontParagraph, _ = front.(*Paragraph)
		}
		stage.OnAfterParagraphDeleteCallback.OnAfterDelete(stage, paragraph, frontParagraph)
	}
}

func (paragraphshape *ParagraphShape) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterParagraphShapeCreateCallback != nil {
		stage.OnAfterParagraphShapeCreateCallback.OnAfterCreate(stage, paragraphshape)
	}
}

func (paragraphshape *ParagraphShape) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterParagraphShapeUpdateCallback != nil {
		var frontParagraphShape *ParagraphShape
		if front != nil {
			frontParagraphShape, _ = front.(*ParagraphShape)
		}
		stage.OnAfterParagraphShapeUpdateCallback.OnAfterUpdate(stage, paragraphshape, frontParagraphShape)
	}
}

func (paragraphshape *ParagraphShape) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterParagraphShapeDeleteCallback != nil {
		var frontParagraphShape *ParagraphShape
		if front != nil {
			frontParagraphShape, _ = front.(*ParagraphShape)
		}
		stage.OnAfterParagraphShapeDeleteCallback.OnAfterDelete(stage, paragraphshape, frontParagraphShape)
	}
}


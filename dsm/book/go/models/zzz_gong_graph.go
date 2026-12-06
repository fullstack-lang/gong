// generated code - do not edit
package models

import (
	"fmt"
	"slices"
)

// IsStaged is the Stage method checking if a gongstruct instance is staged.
func (stage *Stage) IsStaged(instance GongstructIF) (ok bool) {
	if instance != nil {
		return instance.GongIsStaged(stage)
	}
	return false
}

// insertion point for stage per struct
func (book *Book) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Books[book]
	return ok
}

func (bookshape *BookShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.BookShapes[bookshape]
	return ok
}

func (chapter *Chapter) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Chapters[chapter]
	return ok
}

func (chaptershape *ChapterShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ChapterShapes[chaptershape]
	return ok
}

func (diagrambook *DiagramBook) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramBooks[diagrambook]
	return ok
}

func (image *Image) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Images[image]
	return ok
}

func (imageshape *ImageShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ImageShapes[imageshape]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (paragraph *Paragraph) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Paragraphs[paragraph]
	return ok
}

func (paragraphshape *ParagraphShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ParagraphShapes[paragraphshape]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (book *Book) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(book) {
		return
	}

	book.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _chapter := range book.Chapters {
		stage.StageBranch(_chapter)
	}
	for _, _chapter := range book.ChaptersWhoseNodeIsExpanded {
		stage.StageBranch(_chapter)
	}

}

func (bookshape *BookShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(bookshape) {
		return
	}

	bookshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if bookshape.Book != nil {
		stage.StageBranch(bookshape.Book)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (chapter *Chapter) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(chapter) {
		return
	}

	chapter.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _paragraph := range chapter.Paragraphs {
		stage.StageBranch(_paragraph)
	}
	for _, _image := range chapter.Images {
		stage.StageBranch(_image)
	}
	for _, _chapter := range chapter.SubChapters {
		stage.StageBranch(_chapter)
	}

}

func (chaptershape *ChapterShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(chaptershape) {
		return
	}

	chaptershape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if chaptershape.Chapter != nil {
		stage.StageBranch(chaptershape.Chapter)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagrambook *DiagramBook) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagrambook) {
		return
	}

	diagrambook.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _book := range diagrambook.Books {
		stage.StageBranch(_book)
	}
	for _, _bookshape := range diagrambook.Book_Shapes {
		stage.StageBranch(_bookshape)
	}
	for _, _chapter := range diagrambook.Chapters {
		stage.StageBranch(_chapter)
	}
	for _, _chaptershape := range diagrambook.Chapter_Shapes {
		stage.StageBranch(_chaptershape)
	}
	for _, _paragraph := range diagrambook.Paragraphs {
		stage.StageBranch(_paragraph)
	}
	for _, _paragraphshape := range diagrambook.Paragraph_Shapes {
		stage.StageBranch(_paragraphshape)
	}
	for _, _image := range diagrambook.Images {
		stage.StageBranch(_image)
	}
	for _, _imageshape := range diagrambook.Image_Shapes {
		stage.StageBranch(_imageshape)
	}

}

func (image *Image) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(image) {
		return
	}

	image.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (imageshape *ImageShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(imageshape) {
		return
	}

	imageshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if imageshape.Image != nil {
		stage.StageBranch(imageshape.Image)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (library *Library) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(library) {
		return
	}

	library.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.StageBranch(_library)
	}
	for _, _book := range library.Books {
		stage.StageBranch(_book)
	}
	for _, _image := range library.Images {
		stage.StageBranch(_image)
	}
	for _, _diagrambook := range library.Diagrams {
		stage.StageBranch(_diagrambook)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _book := range library.BooksWhoseNodeIsExpanded {
		stage.StageBranch(_book)
	}
	for _, _image := range library.ImagesWhoseNodeIsExpanded {
		stage.StageBranch(_image)
	}
	for _, _diagrambook := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagrambook)
	}

}

func (paragraph *Paragraph) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(paragraph) {
		return
	}

	paragraph.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _image := range paragraph.Images {
		stage.StageBranch(_image)
	}

}

func (paragraphshape *ParagraphShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(paragraphshape) {
		return
	}

	paragraphshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if paragraphshape.Paragraph != nil {
		stage.StageBranch(paragraphshape.Paragraph)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// GongCopyBranch stages instance and apply GongCopyBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the instance
//
// the algorithm stops along the course of graph if a vertex is already staged
func GongCopyBranch[Type Gongstruct](from *Type) (to *Type) {

	mapOrigCopy := make(map[any]any)
	_ = mapOrigCopy

	switch fromT := any(from).(type) {
	// insertion point for stage branch
	case *Book:
		toT := GongCopyBranchBook(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *BookShape:
		toT := GongCopyBranchBookShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Chapter:
		toT := GongCopyBranchChapter(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ChapterShape:
		toT := GongCopyBranchChapterShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramBook:
		toT := GongCopyBranchDiagramBook(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Image:
		toT := GongCopyBranchImage(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ImageShape:
		toT := GongCopyBranchImageShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Paragraph:
		toT := GongCopyBranchParagraph(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ParagraphShape:
		toT := GongCopyBranchParagraphShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchBook(mapOrigCopy map[any]any, bookFrom *Book) (bookTo *Book) {
	var alreadyCopied bool
	bookTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, bookFrom)
	if alreadyCopied {
		return
	}
	bookFrom.GongCopyBasicFields(bookTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _chapter := range bookFrom.Chapters {
		bookTo.Chapters = append(bookTo.Chapters, GongCopyBranchChapter(mapOrigCopy, _chapter))
	}
	for _, _chapter := range bookFrom.ChaptersWhoseNodeIsExpanded {
		bookTo.ChaptersWhoseNodeIsExpanded = append(bookTo.ChaptersWhoseNodeIsExpanded, GongCopyBranchChapter(mapOrigCopy, _chapter))
	}

	return
}

func GongCopyBranchBookShape(mapOrigCopy map[any]any, bookshapeFrom *BookShape) (bookshapeTo *BookShape) {
	var alreadyCopied bool
	bookshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, bookshapeFrom)
	if alreadyCopied {
		return
	}
	bookshapeFrom.GongCopyBasicFields(bookshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if bookshapeFrom.Book != nil {
		bookshapeTo.Book = GongCopyBranchBook(mapOrigCopy, bookshapeFrom.Book)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchChapter(mapOrigCopy map[any]any, chapterFrom *Chapter) (chapterTo *Chapter) {
	var alreadyCopied bool
	chapterTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, chapterFrom)
	if alreadyCopied {
		return
	}
	chapterFrom.GongCopyBasicFields(chapterTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _paragraph := range chapterFrom.Paragraphs {
		chapterTo.Paragraphs = append(chapterTo.Paragraphs, GongCopyBranchParagraph(mapOrigCopy, _paragraph))
	}
	for _, _image := range chapterFrom.Images {
		chapterTo.Images = append(chapterTo.Images, GongCopyBranchImage(mapOrigCopy, _image))
	}
	for _, _chapter := range chapterFrom.SubChapters {
		chapterTo.SubChapters = append(chapterTo.SubChapters, GongCopyBranchChapter(mapOrigCopy, _chapter))
	}

	return
}

func GongCopyBranchChapterShape(mapOrigCopy map[any]any, chaptershapeFrom *ChapterShape) (chaptershapeTo *ChapterShape) {
	var alreadyCopied bool
	chaptershapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, chaptershapeFrom)
	if alreadyCopied {
		return
	}
	chaptershapeFrom.GongCopyBasicFields(chaptershapeTo)

	//insertion point for the staging of instances referenced by pointers
	if chaptershapeFrom.Chapter != nil {
		chaptershapeTo.Chapter = GongCopyBranchChapter(mapOrigCopy, chaptershapeFrom.Chapter)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagramBook(mapOrigCopy map[any]any, diagrambookFrom *DiagramBook) (diagrambookTo *DiagramBook) {
	var alreadyCopied bool
	diagrambookTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagrambookFrom)
	if alreadyCopied {
		return
	}
	diagrambookFrom.GongCopyBasicFields(diagrambookTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _book := range diagrambookFrom.Books {
		diagrambookTo.Books = append(diagrambookTo.Books, GongCopyBranchBook(mapOrigCopy, _book))
	}
	for _, _bookshape := range diagrambookFrom.Book_Shapes {
		diagrambookTo.Book_Shapes = append(diagrambookTo.Book_Shapes, GongCopyBranchBookShape(mapOrigCopy, _bookshape))
	}
	for _, _chapter := range diagrambookFrom.Chapters {
		diagrambookTo.Chapters = append(diagrambookTo.Chapters, GongCopyBranchChapter(mapOrigCopy, _chapter))
	}
	for _, _chaptershape := range diagrambookFrom.Chapter_Shapes {
		diagrambookTo.Chapter_Shapes = append(diagrambookTo.Chapter_Shapes, GongCopyBranchChapterShape(mapOrigCopy, _chaptershape))
	}
	for _, _paragraph := range diagrambookFrom.Paragraphs {
		diagrambookTo.Paragraphs = append(diagrambookTo.Paragraphs, GongCopyBranchParagraph(mapOrigCopy, _paragraph))
	}
	for _, _paragraphshape := range diagrambookFrom.Paragraph_Shapes {
		diagrambookTo.Paragraph_Shapes = append(diagrambookTo.Paragraph_Shapes, GongCopyBranchParagraphShape(mapOrigCopy, _paragraphshape))
	}
	for _, _image := range diagrambookFrom.Images {
		diagrambookTo.Images = append(diagrambookTo.Images, GongCopyBranchImage(mapOrigCopy, _image))
	}
	for _, _imageshape := range diagrambookFrom.Image_Shapes {
		diagrambookTo.Image_Shapes = append(diagrambookTo.Image_Shapes, GongCopyBranchImageShape(mapOrigCopy, _imageshape))
	}

	return
}

func GongCopyBranchImage(mapOrigCopy map[any]any, imageFrom *Image) (imageTo *Image) {
	var alreadyCopied bool
	imageTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, imageFrom)
	if alreadyCopied {
		return
	}
	imageFrom.GongCopyBasicFields(imageTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchImageShape(mapOrigCopy map[any]any, imageshapeFrom *ImageShape) (imageshapeTo *ImageShape) {
	var alreadyCopied bool
	imageshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, imageshapeFrom)
	if alreadyCopied {
		return
	}
	imageshapeFrom.GongCopyBasicFields(imageshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if imageshapeFrom.Image != nil {
		imageshapeTo.Image = GongCopyBranchImage(mapOrigCopy, imageshapeFrom.Image)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchLibrary(mapOrigCopy map[any]any, libraryFrom *Library) (libraryTo *Library) {
	var alreadyCopied bool
	libraryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, libraryFrom)
	if alreadyCopied {
		return
	}
	libraryFrom.GongCopyBasicFields(libraryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range libraryFrom.SubLibraries {
		libraryTo.SubLibraries = append(libraryTo.SubLibraries, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _book := range libraryFrom.Books {
		libraryTo.Books = append(libraryTo.Books, GongCopyBranchBook(mapOrigCopy, _book))
	}
	for _, _image := range libraryFrom.Images {
		libraryTo.Images = append(libraryTo.Images, GongCopyBranchImage(mapOrigCopy, _image))
	}
	for _, _diagrambook := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagramBook(mapOrigCopy, _diagrambook))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _book := range libraryFrom.BooksWhoseNodeIsExpanded {
		libraryTo.BooksWhoseNodeIsExpanded = append(libraryTo.BooksWhoseNodeIsExpanded, GongCopyBranchBook(mapOrigCopy, _book))
	}
	for _, _image := range libraryFrom.ImagesWhoseNodeIsExpanded {
		libraryTo.ImagesWhoseNodeIsExpanded = append(libraryTo.ImagesWhoseNodeIsExpanded, GongCopyBranchImage(mapOrigCopy, _image))
	}
	for _, _diagrambook := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagramBook(mapOrigCopy, _diagrambook))
	}

	return
}

func GongCopyBranchParagraph(mapOrigCopy map[any]any, paragraphFrom *Paragraph) (paragraphTo *Paragraph) {
	var alreadyCopied bool
	paragraphTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, paragraphFrom)
	if alreadyCopied {
		return
	}
	paragraphFrom.GongCopyBasicFields(paragraphTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _image := range paragraphFrom.Images {
		paragraphTo.Images = append(paragraphTo.Images, GongCopyBranchImage(mapOrigCopy, _image))
	}

	return
}

func GongCopyBranchParagraphShape(mapOrigCopy map[any]any, paragraphshapeFrom *ParagraphShape) (paragraphshapeTo *ParagraphShape) {
	var alreadyCopied bool
	paragraphshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, paragraphshapeFrom)
	if alreadyCopied {
		return
	}
	paragraphshapeFrom.GongCopyBasicFields(paragraphshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if paragraphshapeFrom.Paragraph != nil {
		paragraphshapeTo.Paragraph = GongCopyBranchParagraph(mapOrigCopy, paragraphshapeFrom.Paragraph)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

// UnstageBranch stages instance and apply UnstageBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the insance
//
// the algorithm stops along the course of graph if a vertex is already staged
// UnstageBranch is the Stage method that unstages instance and applies UnstageBranch recursively.
func (stage *Stage) UnstageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongUnstageBranch(stage)
	}
}

// insertion point for unstage branch per struct
func (book *Book) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(book) {
		return
	}

	book.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _chapter := range book.Chapters {
		stage.UnstageBranch(_chapter)
	}
	for _, _chapter := range book.ChaptersWhoseNodeIsExpanded {
		stage.UnstageBranch(_chapter)
	}

}

func (bookshape *BookShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(bookshape) {
		return
	}

	bookshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if bookshape.Book != nil {
		stage.UnstageBranch(bookshape.Book)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (chapter *Chapter) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(chapter) {
		return
	}

	chapter.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _paragraph := range chapter.Paragraphs {
		stage.UnstageBranch(_paragraph)
	}
	for _, _image := range chapter.Images {
		stage.UnstageBranch(_image)
	}
	for _, _chapter := range chapter.SubChapters {
		stage.UnstageBranch(_chapter)
	}

}

func (chaptershape *ChapterShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(chaptershape) {
		return
	}

	chaptershape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if chaptershape.Chapter != nil {
		stage.UnstageBranch(chaptershape.Chapter)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagrambook *DiagramBook) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagrambook) {
		return
	}

	diagrambook.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _book := range diagrambook.Books {
		stage.UnstageBranch(_book)
	}
	for _, _bookshape := range diagrambook.Book_Shapes {
		stage.UnstageBranch(_bookshape)
	}
	for _, _chapter := range diagrambook.Chapters {
		stage.UnstageBranch(_chapter)
	}
	for _, _chaptershape := range diagrambook.Chapter_Shapes {
		stage.UnstageBranch(_chaptershape)
	}
	for _, _paragraph := range diagrambook.Paragraphs {
		stage.UnstageBranch(_paragraph)
	}
	for _, _paragraphshape := range diagrambook.Paragraph_Shapes {
		stage.UnstageBranch(_paragraphshape)
	}
	for _, _image := range diagrambook.Images {
		stage.UnstageBranch(_image)
	}
	for _, _imageshape := range diagrambook.Image_Shapes {
		stage.UnstageBranch(_imageshape)
	}

}

func (image *Image) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(image) {
		return
	}

	image.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (imageshape *ImageShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(imageshape) {
		return
	}

	imageshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if imageshape.Image != nil {
		stage.UnstageBranch(imageshape.Image)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (library *Library) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(library) {
		return
	}

	library.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.UnstageBranch(_library)
	}
	for _, _book := range library.Books {
		stage.UnstageBranch(_book)
	}
	for _, _image := range library.Images {
		stage.UnstageBranch(_image)
	}
	for _, _diagrambook := range library.Diagrams {
		stage.UnstageBranch(_diagrambook)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _book := range library.BooksWhoseNodeIsExpanded {
		stage.UnstageBranch(_book)
	}
	for _, _image := range library.ImagesWhoseNodeIsExpanded {
		stage.UnstageBranch(_image)
	}
	for _, _diagrambook := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagrambook)
	}

}

func (paragraph *Paragraph) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(paragraph) {
		return
	}

	paragraph.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _image := range paragraph.Images {
		stage.UnstageBranch(_image)
	}

}

func (paragraphshape *ParagraphShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(paragraphshape) {
		return
	}

	paragraphshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if paragraphshape.Paragraph != nil {
		stage.UnstageBranch(paragraphshape.Paragraph)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *Book) GongReconstructPointersFromReferences(stage *Stage, instance *Book) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Chapters, stage.Chapters_reference, instance.Chapters)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ChaptersWhoseNodeIsExpanded, stage.Chapters_reference, instance.ChaptersWhoseNodeIsExpanded)
}

func (reference *BookShape) GongReconstructPointersFromReferences(stage *Stage, instance *BookShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Book, stage.Books_reference, instance.Book)
	// insertion point for slice of pointers field
}

func (reference *Chapter) GongReconstructPointersFromReferences(stage *Stage, instance *Chapter) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Paragraphs, stage.Paragraphs_reference, instance.Paragraphs)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Images, stage.Images_reference, instance.Images)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubChapters, stage.Chapters_reference, instance.SubChapters)
}

func (reference *ChapterShape) GongReconstructPointersFromReferences(stage *Stage, instance *ChapterShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Chapter, stage.Chapters_reference, instance.Chapter)
	// insertion point for slice of pointers field
}

func (reference *DiagramBook) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramBook) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Books, stage.Books_reference, instance.Books)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Book_Shapes, stage.BookShapes_reference, instance.Book_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Chapters, stage.Chapters_reference, instance.Chapters)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Chapter_Shapes, stage.ChapterShapes_reference, instance.Chapter_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Paragraphs, stage.Paragraphs_reference, instance.Paragraphs)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Paragraph_Shapes, stage.ParagraphShapes_reference, instance.Paragraph_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Images, stage.Images_reference, instance.Images)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Image_Shapes, stage.ImageShapes_reference, instance.Image_Shapes)
}

func (reference *Image) GongReconstructPointersFromReferences(stage *Stage, instance *Image) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *ImageShape) GongReconstructPointersFromReferences(stage *Stage, instance *ImageShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Image, stage.Images_reference, instance.Image)
	// insertion point for slice of pointers field
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Books, stage.Books_reference, instance.Books)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Images, stage.Images_reference, instance.Images)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.DiagramBooks_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.BooksWhoseNodeIsExpanded, stage.Books_reference, instance.BooksWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ImagesWhoseNodeIsExpanded, stage.Images_reference, instance.ImagesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramBooks_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *Paragraph) GongReconstructPointersFromReferences(stage *Stage, instance *Paragraph) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Images, stage.Images_reference, instance.Images)
}

func (reference *ParagraphShape) GongReconstructPointersFromReferences(stage *Stage, instance *ParagraphShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Paragraph, stage.Paragraphs_reference, instance.Paragraph)
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *Book) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Chapters, stage.Chapters_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ChaptersWhoseNodeIsExpanded, stage.Chapters_instance)
}

func (reference *BookShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Book, stage.Books_instance)
	// insertion point for slice of pointers fields
}

func (reference *Chapter) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Paragraphs, stage.Paragraphs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Images, stage.Images_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubChapters, stage.Chapters_instance)
}

func (reference *ChapterShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Chapter, stage.Chapters_instance)
	// insertion point for slice of pointers fields
}

func (reference *DiagramBook) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Books, stage.Books_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Book_Shapes, stage.BookShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Chapters, stage.Chapters_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Chapter_Shapes, stage.ChapterShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Paragraphs, stage.Paragraphs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Paragraph_Shapes, stage.ParagraphShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Images, stage.Images_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Image_Shapes, stage.ImageShapes_instance)
}

func (reference *Image) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *ImageShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Image, stage.Images_instance)
	// insertion point for slice of pointers fields
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Books, stage.Books_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Images, stage.Images_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.DiagramBooks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.BooksWhoseNodeIsExpanded, stage.Books_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ImagesWhoseNodeIsExpanded, stage.Images_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramBooks_instance)
}

func (reference *Paragraph) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Images, stage.Images_instance)
}

func (reference *ParagraphShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Paragraph, stage.Paragraphs_instance)
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (book *Book) GongDiff(stage *Stage, bookOther *Book) (diffs []string) {
	// insertion point for field diffs
	if book.Name != bookOther.Name {
		diffs = append(diffs, book.GongMarshallField(stage, "Name"))
	}
	if book.Subtitle != bookOther.Subtitle {
		diffs = append(diffs, book.GongMarshallField(stage, "Subtitle"))
	}
	if book.Authors != bookOther.Authors {
		diffs = append(diffs, book.GongMarshallField(stage, "Authors"))
	}
	if book.VersionInfo != bookOther.VersionInfo {
		diffs = append(diffs, book.GongMarshallField(stage, "VersionInfo"))
	}
	if book.Introduction != bookOther.Introduction {
		diffs = append(diffs, book.GongMarshallField(stage, "Introduction"))
	}
	if book.LogoSVG != bookOther.LogoSVG {
		diffs = append(diffs, book.GongMarshallField(stage, "LogoSVG"))
	}
	if ops := __gong__diffSliceOfPointers(stage, book, "Chapters", bookOther.Chapters, book.Chapters); ops != "" {
		diffs = append(diffs, ops)
	}
	if book.IsChaptersNodeExpanded != bookOther.IsChaptersNodeExpanded {
		diffs = append(diffs, book.GongMarshallField(stage, "IsChaptersNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, book, "ChaptersWhoseNodeIsExpanded", bookOther.ChaptersWhoseNodeIsExpanded, book.ChaptersWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if book.ComputedPrefix != bookOther.ComputedPrefix {
		diffs = append(diffs, book.GongMarshallField(stage, "ComputedPrefix"))
	}
	if book.IsExpanded != bookOther.IsExpanded {
		diffs = append(diffs, book.GongMarshallField(stage, "IsExpanded"))
	}
	if book.LayoutDirection != bookOther.LayoutDirection {
		diffs = append(diffs, book.GongMarshallField(stage, "LayoutDirection"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (bookshape *BookShape) GongDiff(stage *Stage, bookshapeOther *BookShape) (diffs []string) {
	// insertion point for field diffs
	if bookshape.Name != bookshapeOther.Name {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Name"))
	}
	if bookshape.Book != bookshapeOther.Book {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Book"))
	}
	if bookshape.X != bookshapeOther.X {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "X"))
	}
	if bookshape.Y != bookshapeOther.Y {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Y"))
	}
	if bookshape.Width != bookshapeOther.Width {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Width"))
	}
	if bookshape.Height != bookshapeOther.Height {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Height"))
	}
	if bookshape.IsHidden != bookshapeOther.IsHidden {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "IsHidden"))
	}
	if bookshape.IsPresentationOverridden != bookshapeOther.IsPresentationOverridden {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if bookshape.Color != bookshapeOther.Color {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Color"))
	}
	if bookshape.FillOpacity != bookshapeOther.FillOpacity {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "FillOpacity"))
	}
	if bookshape.Stroke != bookshapeOther.Stroke {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "Stroke"))
	}
	if bookshape.StrokeWidth != bookshapeOther.StrokeWidth {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if bookshape.StrokeOpacity != bookshapeOther.StrokeOpacity {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if bookshape.StrokeDashArray != bookshapeOther.StrokeDashArray {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if bookshape.RX != bookshapeOther.RX {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "RX"))
	}
	if bookshape.FontSize != bookshapeOther.FontSize {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "FontSize"))
	}
	if bookshape.FontWeight != bookshapeOther.FontWeight {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "FontWeight"))
	}
	if bookshape.FontColor != bookshapeOther.FontColor {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "FontColor"))
	}
	if bookshape.IsLayoutDirectionDifferent != bookshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, bookshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (chapter *Chapter) GongDiff(stage *Stage, chapterOther *Chapter) (diffs []string) {
	// insertion point for field diffs
	if chapter.Name != chapterOther.Name {
		diffs = append(diffs, chapter.GongMarshallField(stage, "Name"))
	}
	if chapter.PrefixCode != chapterOther.PrefixCode {
		diffs = append(diffs, chapter.GongMarshallField(stage, "PrefixCode"))
	}
	if chapter.Summary != chapterOther.Summary {
		diffs = append(diffs, chapter.GongMarshallField(stage, "Summary"))
	}
	if ops := __gong__diffSliceOfPointers(stage, chapter, "Paragraphs", chapterOther.Paragraphs, chapter.Paragraphs); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, chapter, "Images", chapterOther.Images, chapter.Images); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, chapter, "SubChapters", chapterOther.SubChapters, chapter.SubChapters); ops != "" {
		diffs = append(diffs, ops)
	}
	if chapter.IsParagraphsNodeExpanded != chapterOther.IsParagraphsNodeExpanded {
		diffs = append(diffs, chapter.GongMarshallField(stage, "IsParagraphsNodeExpanded"))
	}
	if chapter.IsImagesNodeExpanded != chapterOther.IsImagesNodeExpanded {
		diffs = append(diffs, chapter.GongMarshallField(stage, "IsImagesNodeExpanded"))
	}
	if chapter.IsSubChaptersNodeExpanded != chapterOther.IsSubChaptersNodeExpanded {
		diffs = append(diffs, chapter.GongMarshallField(stage, "IsSubChaptersNodeExpanded"))
	}
	if chapter.ComputedPrefix != chapterOther.ComputedPrefix {
		diffs = append(diffs, chapter.GongMarshallField(stage, "ComputedPrefix"))
	}
	if chapter.IsExpanded != chapterOther.IsExpanded {
		diffs = append(diffs, chapter.GongMarshallField(stage, "IsExpanded"))
	}
	if chapter.LayoutDirection != chapterOther.LayoutDirection {
		diffs = append(diffs, chapter.GongMarshallField(stage, "LayoutDirection"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (chaptershape *ChapterShape) GongDiff(stage *Stage, chaptershapeOther *ChapterShape) (diffs []string) {
	// insertion point for field diffs
	if chaptershape.Name != chaptershapeOther.Name {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Name"))
	}
	if chaptershape.Chapter != chaptershapeOther.Chapter {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Chapter"))
	}
	if chaptershape.X != chaptershapeOther.X {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "X"))
	}
	if chaptershape.Y != chaptershapeOther.Y {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Y"))
	}
	if chaptershape.Width != chaptershapeOther.Width {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Width"))
	}
	if chaptershape.Height != chaptershapeOther.Height {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Height"))
	}
	if chaptershape.IsHidden != chaptershapeOther.IsHidden {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "IsHidden"))
	}
	if chaptershape.IsPresentationOverridden != chaptershapeOther.IsPresentationOverridden {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if chaptershape.Color != chaptershapeOther.Color {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Color"))
	}
	if chaptershape.FillOpacity != chaptershapeOther.FillOpacity {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "FillOpacity"))
	}
	if chaptershape.Stroke != chaptershapeOther.Stroke {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "Stroke"))
	}
	if chaptershape.StrokeWidth != chaptershapeOther.StrokeWidth {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "StrokeWidth"))
	}
	if chaptershape.StrokeOpacity != chaptershapeOther.StrokeOpacity {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if chaptershape.StrokeDashArray != chaptershapeOther.StrokeDashArray {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if chaptershape.RX != chaptershapeOther.RX {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "RX"))
	}
	if chaptershape.FontSize != chaptershapeOther.FontSize {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "FontSize"))
	}
	if chaptershape.FontWeight != chaptershapeOther.FontWeight {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "FontWeight"))
	}
	if chaptershape.FontColor != chaptershapeOther.FontColor {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "FontColor"))
	}
	if chaptershape.IsLayoutDirectionDifferent != chaptershapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, chaptershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagrambook *DiagramBook) GongDiff(stage *Stage, diagrambookOther *DiagramBook) (diffs []string) {
	// insertion point for field diffs
	if diagrambook.Name != diagrambookOther.Name {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "Name"))
	}
	if diagrambook.Description != diagrambookOther.Description {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "Description"))
	}
	if diagrambook.ComputedPrefix != diagrambookOther.ComputedPrefix {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagrambook.IsExpanded != diagrambookOther.IsExpanded {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsExpanded"))
	}
	if diagrambook.IsChecked != diagrambookOther.IsChecked {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsChecked"))
	}
	if diagrambook.IsEditable_ != diagrambookOther.IsEditable_ {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsEditable_"))
	}
	if diagrambook.IsShowPrefix != diagrambookOther.IsShowPrefix {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagrambook.IsShowPivotCorrespondences != diagrambookOther.IsShowPivotCorrespondences {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsShowPivotCorrespondences"))
	}
	if diagrambook.IsInAutoLayoutMode != diagrambookOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagrambook.Width != diagrambookOther.Width {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "Width"))
	}
	if diagrambook.Height != diagrambookOther.Height {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "Height"))
	}
	if diagrambook.DefaultBoxWidth != diagrambookOther.DefaultBoxWidth {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagrambook.DefaultBoxHeigth != diagrambookOther.DefaultBoxHeigth {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Books", diagrambookOther.Books, diagrambook.Books); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Book_Shapes", diagrambookOther.Book_Shapes, diagrambook.Book_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Chapters", diagrambookOther.Chapters, diagrambook.Chapters); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Chapter_Shapes", diagrambookOther.Chapter_Shapes, diagrambook.Chapter_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Paragraphs", diagrambookOther.Paragraphs, diagrambook.Paragraphs); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Paragraph_Shapes", diagrambookOther.Paragraph_Shapes, diagrambook.Paragraph_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Images", diagrambookOther.Images, diagrambook.Images); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagrambook, "Image_Shapes", diagrambookOther.Image_Shapes, diagrambook.Image_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagrambook.IsBooksNodeExpanded != diagrambookOther.IsBooksNodeExpanded {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsBooksNodeExpanded"))
	}
	if diagrambook.IsChaptersNodeExpanded != diagrambookOther.IsChaptersNodeExpanded {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsChaptersNodeExpanded"))
	}
	if diagrambook.IsParagraphsNodeExpanded != diagrambookOther.IsParagraphsNodeExpanded {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsParagraphsNodeExpanded"))
	}
	if diagrambook.IsImagesNodeExpanded != diagrambookOther.IsImagesNodeExpanded {
		diffs = append(diffs, diagrambook.GongMarshallField(stage, "IsImagesNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (image *Image) GongDiff(stage *Stage, imageOther *Image) (diffs []string) {
	// insertion point for field diffs
	if image.Name != imageOther.Name {
		diffs = append(diffs, image.GongMarshallField(stage, "Name"))
	}
	if image.Caption != imageOther.Caption {
		diffs = append(diffs, image.GongMarshallField(stage, "Caption"))
	}
	if image.Format != imageOther.Format {
		diffs = append(diffs, image.GongMarshallField(stage, "Format"))
	}
	if image.SvgContent != imageOther.SvgContent {
		diffs = append(diffs, image.GongMarshallField(stage, "SvgContent"))
	}
	if image.Base64Content != imageOther.Base64Content {
		diffs = append(diffs, image.GongMarshallField(stage, "Base64Content"))
	}
	if image.ComputedPrefix != imageOther.ComputedPrefix {
		diffs = append(diffs, image.GongMarshallField(stage, "ComputedPrefix"))
	}
	if image.IsExpanded != imageOther.IsExpanded {
		diffs = append(diffs, image.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (imageshape *ImageShape) GongDiff(stage *Stage, imageshapeOther *ImageShape) (diffs []string) {
	// insertion point for field diffs
	if imageshape.Name != imageshapeOther.Name {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Name"))
	}
	if imageshape.Image != imageshapeOther.Image {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Image"))
	}
	if imageshape.X != imageshapeOther.X {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "X"))
	}
	if imageshape.Y != imageshapeOther.Y {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Y"))
	}
	if imageshape.Width != imageshapeOther.Width {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Width"))
	}
	if imageshape.Height != imageshapeOther.Height {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Height"))
	}
	if imageshape.IsHidden != imageshapeOther.IsHidden {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "IsHidden"))
	}
	if imageshape.IsPresentationOverridden != imageshapeOther.IsPresentationOverridden {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if imageshape.Color != imageshapeOther.Color {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Color"))
	}
	if imageshape.FillOpacity != imageshapeOther.FillOpacity {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "FillOpacity"))
	}
	if imageshape.Stroke != imageshapeOther.Stroke {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "Stroke"))
	}
	if imageshape.StrokeWidth != imageshapeOther.StrokeWidth {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if imageshape.StrokeOpacity != imageshapeOther.StrokeOpacity {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if imageshape.StrokeDashArray != imageshapeOther.StrokeDashArray {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if imageshape.RX != imageshapeOther.RX {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "RX"))
	}
	if imageshape.FontSize != imageshapeOther.FontSize {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "FontSize"))
	}
	if imageshape.FontWeight != imageshapeOther.FontWeight {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "FontWeight"))
	}
	if imageshape.FontColor != imageshapeOther.FontColor {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "FontColor"))
	}
	if imageshape.IsLayoutDirectionDifferent != imageshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, imageshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (library *Library) GongDiff(stage *Stage, libraryOther *Library) (diffs []string) {
	// insertion point for field diffs
	if library.Name != libraryOther.Name {
		diffs = append(diffs, library.GongMarshallField(stage, "Name"))
	}
	if library.Description != libraryOther.Description {
		diffs = append(diffs, library.GongMarshallField(stage, "Description"))
	}
	if library.ComputedPrefix != libraryOther.ComputedPrefix {
		diffs = append(diffs, library.GongMarshallField(stage, "ComputedPrefix"))
	}
	if library.IsExpanded != libraryOther.IsExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibraries", libraryOther.SubLibraries, library.SubLibraries); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Books", libraryOther.Books, library.Books); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Images", libraryOther.Images, library.Images); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Diagrams", libraryOther.Diagrams, library.Diagrams); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsRootLibrary != libraryOther.IsRootLibrary {
		diffs = append(diffs, library.GongMarshallField(stage, "IsRootLibrary"))
	}
	if library.NbPixPerCharacter != libraryOther.NbPixPerCharacter {
		diffs = append(diffs, library.GongMarshallField(stage, "NbPixPerCharacter"))
	}
	if library.LogoSVGFile != libraryOther.LogoSVGFile {
		diffs = append(diffs, library.GongMarshallField(stage, "LogoSVGFile"))
	}
	if library.IsSubLibrariesNodeExpanded != libraryOther.IsSubLibrariesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibrariesWhoseNodeIsExpanded", libraryOther.SubLibrariesWhoseNodeIsExpanded, library.SubLibrariesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsBooksNodeExpanded != libraryOther.IsBooksNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsBooksNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "BooksWhoseNodeIsExpanded", libraryOther.BooksWhoseNodeIsExpanded, library.BooksWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsImagesNodeExpanded != libraryOther.IsImagesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsImagesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ImagesWhoseNodeIsExpanded", libraryOther.ImagesWhoseNodeIsExpanded, library.ImagesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramsNodeExpanded != libraryOther.IsDiagramsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramsWhoseNodeIsExpanded", libraryOther.DiagramsWhoseNodeIsExpanded, library.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (paragraph *Paragraph) GongDiff(stage *Stage, paragraphOther *Paragraph) (diffs []string) {
	// insertion point for field diffs
	if paragraph.Name != paragraphOther.Name {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "Name"))
	}
	if paragraph.IsShowNameInMarkdown != paragraphOther.IsShowNameInMarkdown {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "IsShowNameInMarkdown"))
	}
	if paragraph.Style != paragraphOther.Style {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "Style"))
	}
	if paragraph.MarkdownText != paragraphOther.MarkdownText {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "MarkdownText"))
	}
	if ops := __gong__diffSliceOfPointers(stage, paragraph, "Images", paragraphOther.Images, paragraph.Images); ops != "" {
		diffs = append(diffs, ops)
	}
	if paragraph.IsImagesNodeExpanded != paragraphOther.IsImagesNodeExpanded {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "IsImagesNodeExpanded"))
	}
	if paragraph.ComputedPrefix != paragraphOther.ComputedPrefix {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "ComputedPrefix"))
	}
	if paragraph.IsExpanded != paragraphOther.IsExpanded {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "IsExpanded"))
	}
	if paragraph.LayoutDirection != paragraphOther.LayoutDirection {
		diffs = append(diffs, paragraph.GongMarshallField(stage, "LayoutDirection"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (paragraphshape *ParagraphShape) GongDiff(stage *Stage, paragraphshapeOther *ParagraphShape) (diffs []string) {
	// insertion point for field diffs
	if paragraphshape.Name != paragraphshapeOther.Name {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Name"))
	}
	if paragraphshape.Paragraph != paragraphshapeOther.Paragraph {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Paragraph"))
	}
	if paragraphshape.X != paragraphshapeOther.X {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "X"))
	}
	if paragraphshape.Y != paragraphshapeOther.Y {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Y"))
	}
	if paragraphshape.Width != paragraphshapeOther.Width {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Width"))
	}
	if paragraphshape.Height != paragraphshapeOther.Height {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Height"))
	}
	if paragraphshape.IsHidden != paragraphshapeOther.IsHidden {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "IsHidden"))
	}
	if paragraphshape.IsPresentationOverridden != paragraphshapeOther.IsPresentationOverridden {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if paragraphshape.Color != paragraphshapeOther.Color {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Color"))
	}
	if paragraphshape.FillOpacity != paragraphshapeOther.FillOpacity {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "FillOpacity"))
	}
	if paragraphshape.Stroke != paragraphshapeOther.Stroke {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "Stroke"))
	}
	if paragraphshape.StrokeWidth != paragraphshapeOther.StrokeWidth {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if paragraphshape.StrokeOpacity != paragraphshapeOther.StrokeOpacity {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if paragraphshape.StrokeDashArray != paragraphshapeOther.StrokeDashArray {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if paragraphshape.RX != paragraphshapeOther.RX {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "RX"))
	}
	if paragraphshape.FontSize != paragraphshapeOther.FontSize {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "FontSize"))
	}
	if paragraphshape.FontWeight != paragraphshapeOther.FontWeight {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "FontWeight"))
	}
	if paragraphshape.FontColor != paragraphshapeOther.FontColor {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "FontColor"))
	}
	if paragraphshape.IsLayoutDirectionDifferent != paragraphshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, paragraphshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// Diff is the Stage method that returns the sequence of operations to transform oldSlice into newSlice.
func (stage *Stage) Diff(
	a GongstructIF,
	fieldName string,
	lenOld, lenNew int,
	equal func(i, j int) bool,
	getNewIdentifier func(j int) string,
) (ops string) {
	m, n := lenOld, lenNew

	// 1. Build the LCS (Longest Common Subsequence) Matrix
	// This helps us find the "anchor" elements that shouldn't move.
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if equal(i, j) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				// Take the maximum of previous options
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	// 2. Backtrack to find which indices in oldSlice are part of the LCS
	// We use a map for O(1) lookups.
	keptIndices := make(map[int]bool)
	i, j := m, n
	for i > 0 && j > 0 {
		if equal(i-1, j-1) {
			keptIndices[i-1] = true
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// 3. PHASE 1: Generate Deletions
	// MUST go from High Index -> Low Index to preserve validity of lower indices.
	for k := m - 1; k >= 0; k-- {
		if !keptIndices[k] {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Delete( %s.%s, %d, %d)", a.GongGetReferenceIdentifier(stage), fieldName, a.GongGetReferenceIdentifier(stage), fieldName, k, k+1)
		}
	}

	// 4. PHASE 2: Generate Insertions
	// We simulate the state of the slice after deletions to determine insertion points.
	// The 'current' slice essentially consists of only the kept LCS items.

	// Track kept indices in old slice
	keptOldIndices := make([]int, 0, len(keptIndices))
	for k := range m {
		if keptIndices[k] {
			keptOldIndices = append(keptOldIndices, k)
		}
	}

	lcsIdx := 0
	// Iterate through the NEW slice. If it matches the current LCS head, we keep it.
	// If it doesn't match, it must be inserted here.
	for k := range n {
		if lcsIdx < len(keptOldIndices) && equal(keptOldIndices[lcsIdx], k) {
			lcsIdx++
		} else {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Insert( %s.%s, %d, %s)", a.GongGetIdentifier(stage), fieldName, a.GongGetIdentifier(stage), fieldName, k, getNewIdentifier(k))
		}
	}

	return ops
}

func __gong__copyBranchCheck[T any](mapOrigCopy map[any]any, from *T) (*T, bool) {
	if to, ok := mapOrigCopy[from]; ok {
		return to.(*T), true
	}
	to := new(T)
	mapOrigCopy[from] = to
	return to, false
}

func __gong__reconstructPointer[T comparable](field *T, refMap map[T]T, instanceField T) {
	var zero T
	if instanceField != zero {
		*field = refMap[instanceField]
	}
}

func __gong__reconstructPointerFromInstance[T comparable](field *T, instMap map[T]T) {
	ref := *field
	var zero T
	if ref != zero {
		*field = zero
		if inst, ok := instMap[ref]; ok {
			*field = inst
		}
	}
}

func __gong__reconstructSliceOfPointersFromReferences[T comparable](field *[]T, refMap map[T]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, b := range instanceSlice {
		*field = append(*field, refMap[b])
	}
}

func __gong__reconstructSliceOfPointersFromInstances[T comparable](field *[]T, instMap map[T]T) {
	var res []T
	for _, ref := range *field {
		if inst, ok := instMap[ref]; ok {
			res = append(res, inst)
		}
	}
	*field = res
}

func __gong__diffSliceOfPointers[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	if slices.Equal(oldSlice, newSlice) {
		return ""
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldSlice),
		len(newSlice),
		func(i, j int) bool {
			return oldSlice[i] == newSlice[j]
		},
		func(j int) string {
			return newSlice[j].GongGetIdentifier(stage)
		},
	)
}

func (stage *Stage) __gong__lookupReference(v any) any {
	switch inst := v.(type) { // insertion point for reference lookup
	case *Book:
		if inst != nil {
			return stage.Books_reference[inst]
		}
	case *BookShape:
		if inst != nil {
			return stage.BookShapes_reference[inst]
		}
	case *Chapter:
		if inst != nil {
			return stage.Chapters_reference[inst]
		}
	case *ChapterShape:
		if inst != nil {
			return stage.ChapterShapes_reference[inst]
		}
	case *DiagramBook:
		if inst != nil {
			return stage.DiagramBooks_reference[inst]
		}
	case *Image:
		if inst != nil {
			return stage.Images_reference[inst]
		}
	case *ImageShape:
		if inst != nil {
			return stage.ImageShapes_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *Paragraph:
		if inst != nil {
			return stage.Paragraphs_reference[inst]
		}
	case *ParagraphShape:
		if inst != nil {
			return stage.ParagraphShapes_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *Book:
		if ref != nil {
			if inst, ok := stage.Books_instance[ref]; ok {
				return inst
			}
		}
	case *BookShape:
		if ref != nil {
			if inst, ok := stage.BookShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Chapter:
		if ref != nil {
			if inst, ok := stage.Chapters_instance[ref]; ok {
				return inst
			}
		}
	case *ChapterShape:
		if ref != nil {
			if inst, ok := stage.ChapterShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramBook:
		if ref != nil {
			if inst, ok := stage.DiagramBooks_instance[ref]; ok {
				return inst
			}
		}
	case *Image:
		if ref != nil {
			if inst, ok := stage.Images_instance[ref]; ok {
				return inst
			}
		}
	case *ImageShape:
		if ref != nil {
			if inst, ok := stage.ImageShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *Paragraph:
		if ref != nil {
			if inst, ok := stage.Paragraphs_instance[ref]; ok {
				return inst
			}
		}
	case *ParagraphShape:
		if ref != nil {
			if inst, ok := stage.ParagraphShapes_instance[ref]; ok {
				return inst
			}
		}
	default:
		_ = ref
	}
	return nil
}

func __gong__reconstructInterfaceFromReferences[T any](stage *Stage, field *T, instanceField T) {
	if r := stage.__gong__lookupReference(instanceField); r != nil {
		if typed, ok := r.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructInterfaceFromInstances[T any](stage *Stage, field *T) {
	if inst := stage.__gong__lookupInstance(*field); inst != nil {
		if typed, ok := inst.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructSliceOfInterfacesFromReferences[T any](stage *Stage, field *[]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, elem := range instanceSlice {
		if r := stage.__gong__lookupReference(elem); r != nil {
			if typed, ok := r.(T); ok {
				*field = append(*field, typed)
			}
		}
	}
}

func __gong__reconstructSliceOfInterfacesFromInstances[T any](stage *Stage, field *[]T) {
	var res []T
	for _, ref := range *field {
		if inst := stage.__gong__lookupInstance(ref); inst != nil {
			if typed, ok := inst.(T); ok {
				res = append(res, typed)
			}
		}
	}
	*field = res
}

func __gong__diffSliceOfInterfaces[T any](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	var oldInsts, newInsts []GongstructIF
	for _, e := range oldSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			oldInsts = append(oldInsts, inst)
		}
	}
	for _, e := range newSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			newInsts = append(newInsts, inst)
		}
	}
	if len(oldInsts) == len(newInsts) {
		same := true
		for i := range oldInsts {
			if any(oldInsts[i]) != any(newInsts[i]) {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldInsts),
		len(newInsts),
		func(i, j int) bool {
			return any(oldInsts[i]) == any(newInsts[j])
		},
		func(j int) string {
			return newInsts[j].GongGetIdentifier(stage)
		},
	)
}

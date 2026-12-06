// generated code - do not edit
package models

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

var (
	__GongSliceTemplate_time__dummyDeclaration time.Duration
	_                                          = __GongSliceTemplate_time__dummyDeclaration
)

// ComputeReverseMaps computes the reverse map, for all intances, for all slice to pointers field
// Its complexity is in O(n)O(p) where p is the number of pointers
func (stage *Stage) ComputeReverseMaps() {
	// insertion point per named struct
	// Compute reverse map for named struct Book
	// insertion point per field
	stage.Book_Chapters_reverseMap = make(map[*Chapter]*Book)
	for book := range stage.Books {
		_ = book
		for _, _chapter := range book.Chapters {
			stage.Book_Chapters_reverseMap[_chapter] = book
		}
	}
	stage.Book_ChaptersWhoseNodeIsExpanded_reverseMap = make(map[*Chapter]*Book)
	for book := range stage.Books {
		_ = book
		for _, _chapter := range book.ChaptersWhoseNodeIsExpanded {
			stage.Book_ChaptersWhoseNodeIsExpanded_reverseMap[_chapter] = book
		}
	}

	// Compute reverse map for named struct Chapter
	// insertion point per field
	stage.Chapter_Paragraphs_reverseMap = make(map[*Paragraph]*Chapter)
	for chapter := range stage.Chapters {
		_ = chapter
		for _, _paragraph := range chapter.Paragraphs {
			stage.Chapter_Paragraphs_reverseMap[_paragraph] = chapter
		}
	}
	stage.Chapter_Images_reverseMap = make(map[*Image]*Chapter)
	for chapter := range stage.Chapters {
		_ = chapter
		for _, _image := range chapter.Images {
			stage.Chapter_Images_reverseMap[_image] = chapter
		}
	}
	stage.Chapter_SubChapters_reverseMap = make(map[*Chapter]*Chapter)
	for chapter := range stage.Chapters {
		_ = chapter
		for _, _chapter := range chapter.SubChapters {
			stage.Chapter_SubChapters_reverseMap[_chapter] = chapter
		}
	}

	// Compute reverse map for named struct DiagramBook
	// insertion point per field
	stage.DiagramBook_Books_reverseMap = make(map[*Book]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _book := range diagrambook.Books {
			stage.DiagramBook_Books_reverseMap[_book] = diagrambook
		}
	}
	stage.DiagramBook_Book_Shapes_reverseMap = make(map[*BookShape]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _bookshape := range diagrambook.Book_Shapes {
			stage.DiagramBook_Book_Shapes_reverseMap[_bookshape] = diagrambook
		}
	}
	stage.DiagramBook_Chapters_reverseMap = make(map[*Chapter]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _chapter := range diagrambook.Chapters {
			stage.DiagramBook_Chapters_reverseMap[_chapter] = diagrambook
		}
	}
	stage.DiagramBook_Chapter_Shapes_reverseMap = make(map[*ChapterShape]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _chaptershape := range diagrambook.Chapter_Shapes {
			stage.DiagramBook_Chapter_Shapes_reverseMap[_chaptershape] = diagrambook
		}
	}
	stage.DiagramBook_Paragraphs_reverseMap = make(map[*Paragraph]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _paragraph := range diagrambook.Paragraphs {
			stage.DiagramBook_Paragraphs_reverseMap[_paragraph] = diagrambook
		}
	}
	stage.DiagramBook_Paragraph_Shapes_reverseMap = make(map[*ParagraphShape]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _paragraphshape := range diagrambook.Paragraph_Shapes {
			stage.DiagramBook_Paragraph_Shapes_reverseMap[_paragraphshape] = diagrambook
		}
	}
	stage.DiagramBook_Images_reverseMap = make(map[*Image]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _image := range diagrambook.Images {
			stage.DiagramBook_Images_reverseMap[_image] = diagrambook
		}
	}
	stage.DiagramBook_Image_Shapes_reverseMap = make(map[*ImageShape]*DiagramBook)
	for diagrambook := range stage.DiagramBooks {
		_ = diagrambook
		for _, _imageshape := range diagrambook.Image_Shapes {
			stage.DiagramBook_Image_Shapes_reverseMap[_imageshape] = diagrambook
		}
	}

	// Compute reverse map for named struct Library
	// insertion point per field
	stage.Library_SubLibraries_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibraries {
			stage.Library_SubLibraries_reverseMap[_library] = library
		}
	}
	stage.Library_Books_reverseMap = make(map[*Book]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _book := range library.Books {
			stage.Library_Books_reverseMap[_book] = library
		}
	}
	stage.Library_Images_reverseMap = make(map[*Image]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _image := range library.Images {
			stage.Library_Images_reverseMap[_image] = library
		}
	}
	stage.Library_Diagrams_reverseMap = make(map[*DiagramBook]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagrambook := range library.Diagrams {
			stage.Library_Diagrams_reverseMap[_diagrambook] = library
		}
	}
	stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap = make(map[*Library]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[_library] = library
		}
	}
	stage.Library_BooksWhoseNodeIsExpanded_reverseMap = make(map[*Book]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _book := range library.BooksWhoseNodeIsExpanded {
			stage.Library_BooksWhoseNodeIsExpanded_reverseMap[_book] = library
		}
	}
	stage.Library_ImagesWhoseNodeIsExpanded_reverseMap = make(map[*Image]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _image := range library.ImagesWhoseNodeIsExpanded {
			stage.Library_ImagesWhoseNodeIsExpanded_reverseMap[_image] = library
		}
	}
	stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap = make(map[*DiagramBook]*Library)
	for library := range stage.Librarys {
		_ = library
		for _, _diagrambook := range library.DiagramsWhoseNodeIsExpanded {
			stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[_diagrambook] = library
		}
	}

	// Compute reverse map for named struct Paragraph
	// insertion point per field
	stage.Paragraph_Images_reverseMap = make(map[*Image]*Paragraph)
	for paragraph := range stage.Paragraphs {
		_ = paragraph
		for _, _image := range paragraph.Images {
			stage.Paragraph_Images_reverseMap[_image] = paragraph
		}
	}

	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.Books)

	res = __gong__appendInstances(res, stage.BookShapes)

	res = __gong__appendInstances(res, stage.Chapters)

	res = __gong__appendInstances(res, stage.ChapterShapes)

	res = __gong__appendInstances(res, stage.DiagramBooks)

	res = __gong__appendInstances(res, stage.Images)

	res = __gong__appendInstances(res, stage.ImageShapes)

	res = __gong__appendInstances(res, stage.Librarys)

	res = __gong__appendInstances(res, stage.Paragraphs)

	res = __gong__appendInstances(res, stage.ParagraphShapes)

	return
}

// insertion point per named struct
func (book *Book) GongCopy() GongstructIF {
	newInstance := new(Book)
	book.GongCopyBasicFields(newInstance)
	return newInstance
}

func (bookshape *BookShape) GongCopy() GongstructIF {
	newInstance := new(BookShape)
	bookshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (chapter *Chapter) GongCopy() GongstructIF {
	newInstance := new(Chapter)
	chapter.GongCopyBasicFields(newInstance)
	return newInstance
}

func (chaptershape *ChapterShape) GongCopy() GongstructIF {
	newInstance := new(ChapterShape)
	chaptershape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (diagrambook *DiagramBook) GongCopy() GongstructIF {
	newInstance := new(DiagramBook)
	diagrambook.GongCopyBasicFields(newInstance)
	return newInstance
}

func (image *Image) GongCopy() GongstructIF {
	newInstance := new(Image)
	image.GongCopyBasicFields(newInstance)
	return newInstance
}

func (imageshape *ImageShape) GongCopy() GongstructIF {
	newInstance := new(ImageShape)
	imageshape.GongCopyBasicFields(newInstance)
	return newInstance
}

func (library *Library) GongCopy() GongstructIF {
	newInstance := new(Library)
	library.GongCopyBasicFields(newInstance)
	return newInstance
}

func (paragraph *Paragraph) GongCopy() GongstructIF {
	newInstance := new(Paragraph)
	paragraph.GongCopyBasicFields(newInstance)
	return newInstance
}

func (paragraphshape *ParagraphShape) GongCopy() GongstructIF {
	newInstance := new(ParagraphShape)
	paragraphshape.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (book *Book) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, book)
}

func (bookshape *BookShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, bookshape)
}

func (chapter *Chapter) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, chapter)
}

func (chaptershape *ChapterShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, chaptershape)
}

func (diagrambook *DiagramBook) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, diagrambook)
}

func (image *Image) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, image)
}

func (imageshape *ImageShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, imageshape)
}

func (library *Library) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, library)
}

func (paragraph *Paragraph) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, paragraph)
}

func (paragraphshape *ParagraphShape) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, paragraphshape)
}


type GongstructDiffable[T any] interface {
	GongstructPtr
	GongMarshallIdentifier(stage *Stage) string
	GongMarshallUnstaging(stage *Stage) string
	GongMarshallAllFields(stage *Stage) (string, string)
	GongReconstructPointersFromInstances(stage *Stage)
	GongDiff(stage *Stage, other T) []string
}

func computeCommitsForType[T GongstructDiffable[T]](
	stage *Stage,
	stagedInstances map[T]struct{},
	stagedOrder map[T]uint,
	referenceInstances map[T]T,
	referenceOrder *map[T]uint,
	instancesMap map[T]T,
	newInstancesSlice *[]string,
	fieldsEditSlice *[]string,
	deletedInstancesSlice *[]string,
	newInstancesReverseSlice *[]string,
	fieldsEditReverseSlice *[]string,
	deletedInstancesReverseSlice *[]string,
	lenNewInstances *int,
	lenDeletedInstances *int,
	lenModifiedInstances *int,
) {
	var newInstances []T
	var deletedInstances []T

	// parse all staged instances and check if they have a reference
	for instance := range stagedInstances {
		if ref, ok := referenceInstances[instance]; !ok {
			newInstances = append(newInstances, instance)
			*newInstancesSlice = append(*newInstancesSlice, instance.GongMarshallIdentifier(stage))
			if *referenceOrder == nil {
				*referenceOrder = make(map[T]uint)
			}
			(*referenceOrder)[instance] = stagedOrder[instance]
			*newInstancesReverseSlice = append(*newInstancesReverseSlice, instance.GongMarshallUnstaging(stage))
			fieldInitializers, pointersInitializations := instance.GongMarshallAllFields(stage)
			*fieldsEditSlice = append(*fieldsEditSlice, fieldInitializers+pointersInitializations)
		} else {
			stagedOrder[ref] = stagedOrder[instance]
			ref.GongReconstructPointersFromInstances(stage) // reconstruct ref with pointers from the stage
			diffs := instance.GongDiff(stage, ref)
			reverseDiffs := ref.GongDiff(stage, instance)
			if len(diffs) > 0 {
				var fieldsEdit string
				if instance.GetName() != "" {
					fieldsEdit += fmt.Sprintf("\n\t// %s", instance.GetName())
				} else {
					fieldsEdit += "\n\t//"
				}
				for _, diff := range diffs {
					fieldsEdit += diff
				}
				*fieldsEditSlice = append(*fieldsEditSlice, fieldsEdit)
				for _, reverseDiff := range reverseDiffs {
					*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, reverseDiff)
				}
				*lenModifiedInstances++
			}
		}
	}

	// parse all reference instances and check if they are still staged
	for _, ref := range referenceInstances {
		instance := instancesMap[ref] // get the instance corresponding to the reference
		if _, ok := stagedInstances[instance]; !ok { // if the instance is not staged anymore, it means it has been unstaged
			deletedInstances = append(deletedInstances, ref)
			*deletedInstancesSlice = append(*deletedInstancesSlice, ref.GongMarshallUnstaging(stage))
			*deletedInstancesReverseSlice = append(*deletedInstancesReverseSlice, ref.GongMarshallIdentifier(stage))
			fieldInitializers, pointersInitializations := ref.GongMarshallAllFields(stage)
			*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, fieldInitializers+pointersInitializations)
		}
	}

	*lenNewInstances += len(newInstances)
	*lenDeletedInstances += len(deletedInstances)
}

func (stage *Stage) ComputeForwardAndBackwardCommits() {
	var lenNewInstances int
	var lenModifiedInstances int
	var lenDeletedInstances int

	var newInstancesSlice []string
	var fieldsEditSlice []string
	var deletedInstancesSlice []string

	var newInstancesReverseSlice []string
	var fieldsEditReverseSlice []string
	var deletedInstancesReverseSlice []string

	// first clean the staging area to remove non staged instances
	// from pointers fields and slices of pointers fields
	stage.Clean()

	// insertion point per named struct
	computeCommitsForType(
		stage,
		stage.Books,
		stage.Book_stagedOrder,
		stage.Books_reference,
		&stage.Books_referenceOrder,
		stage.Books_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.BookShapes,
		stage.BookShape_stagedOrder,
		stage.BookShapes_reference,
		&stage.BookShapes_referenceOrder,
		stage.BookShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Chapters,
		stage.Chapter_stagedOrder,
		stage.Chapters_reference,
		&stage.Chapters_referenceOrder,
		stage.Chapters_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ChapterShapes,
		stage.ChapterShape_stagedOrder,
		stage.ChapterShapes_reference,
		&stage.ChapterShapes_referenceOrder,
		stage.ChapterShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DiagramBooks,
		stage.DiagramBook_stagedOrder,
		stage.DiagramBooks_reference,
		&stage.DiagramBooks_referenceOrder,
		stage.DiagramBooks_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Images,
		stage.Image_stagedOrder,
		stage.Images_reference,
		&stage.Images_referenceOrder,
		stage.Images_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ImageShapes,
		stage.ImageShape_stagedOrder,
		stage.ImageShapes_reference,
		&stage.ImageShapes_referenceOrder,
		stage.ImageShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Librarys,
		stage.Library_stagedOrder,
		stage.Librarys_reference,
		&stage.Librarys_referenceOrder,
		stage.Librarys_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Paragraphs,
		stage.Paragraph_stagedOrder,
		stage.Paragraphs_reference,
		&stage.Paragraphs_referenceOrder,
		stage.Paragraphs_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.ParagraphShapes,
		stage.ParagraphShape_stagedOrder,
		stage.ParagraphShapes_reference,
		&stage.ParagraphShapes_referenceOrder,
		stage.ParagraphShapes_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)

	if lenNewInstances > 0 || lenDeletedInstances > 0 || lenModifiedInstances > 0 {

		// sort the stmt to have reproductible forward/backward commit
		sort.Strings(newInstancesSlice)
		newInstancesStmt := strings.Join(newInstancesSlice, "")
		sort.Strings(fieldsEditSlice)
		fieldsEditStmt := strings.Join(fieldsEditSlice, "")
		sort.Strings(deletedInstancesSlice)
		deletedInstancesStmt := strings.Join(deletedInstancesSlice, "")

		sort.Strings(newInstancesReverseSlice)
		newInstancesReverseStmt := strings.Join(newInstancesReverseSlice, "")
		sort.Strings(fieldsEditReverseSlice)
		fieldsEditReverseStmt := strings.Join(fieldsEditReverseSlice, "")
		sort.Strings(deletedInstancesReverseSlice)
		deletedInstancesReverseStmt := strings.Join(deletedInstancesReverseSlice, "")

		forwardCommit := newInstancesStmt + fieldsEditStmt + deletedInstancesStmt
		forwardCommit += "\n\tstage.Commit()"
		stage.AppendForwardCommit(forwardCommit)

		backwardCommit := deletedInstancesReverseStmt + fieldsEditReverseStmt + newInstancesReverseStmt
		backwardCommit += "\n\tstage.Commit()"
		// append to the end of the backward commits slice
		stage.AppendBackwardCommit(backwardCommit)
		stage.SetModified(true)
	} else {
		stage.SetModified(false)
	}
}

// ComputeReferenceAndOrders will creates a deep copy of each of the staged elements
func (stage *Stage) ComputeReferenceAndOrders() {
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.Books, &stage.Books_reference, &stage.Books_referenceOrder, &stage.Books_instance)

	__gong__computeReferencePass1(stage, stage.BookShapes, &stage.BookShapes_reference, &stage.BookShapes_referenceOrder, &stage.BookShapes_instance)

	__gong__computeReferencePass1(stage, stage.Chapters, &stage.Chapters_reference, &stage.Chapters_referenceOrder, &stage.Chapters_instance)

	__gong__computeReferencePass1(stage, stage.ChapterShapes, &stage.ChapterShapes_reference, &stage.ChapterShapes_referenceOrder, &stage.ChapterShapes_instance)

	__gong__computeReferencePass1(stage, stage.DiagramBooks, &stage.DiagramBooks_reference, &stage.DiagramBooks_referenceOrder, &stage.DiagramBooks_instance)

	__gong__computeReferencePass1(stage, stage.Images, &stage.Images_reference, &stage.Images_referenceOrder, &stage.Images_instance)

	__gong__computeReferencePass1(stage, stage.ImageShapes, &stage.ImageShapes_reference, &stage.ImageShapes_referenceOrder, &stage.ImageShapes_instance)

	__gong__computeReferencePass1(stage, stage.Librarys, &stage.Librarys_reference, &stage.Librarys_referenceOrder, &stage.Librarys_instance)

	__gong__computeReferencePass1(stage, stage.Paragraphs, &stage.Paragraphs_reference, &stage.Paragraphs_referenceOrder, &stage.Paragraphs_instance)

	__gong__computeReferencePass1(stage, stage.ParagraphShapes, &stage.ParagraphShapes_reference, &stage.ParagraphShapes_referenceOrder, &stage.ParagraphShapes_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.Books, stage.Books_reference, stage)

	__gong__computeReferencePass2(stage.BookShapes, stage.BookShapes_reference, stage)

	__gong__computeReferencePass2(stage.Chapters, stage.Chapters_reference, stage)

	__gong__computeReferencePass2(stage.ChapterShapes, stage.ChapterShapes_reference, stage)

	__gong__computeReferencePass2(stage.DiagramBooks, stage.DiagramBooks_reference, stage)

	__gong__computeReferencePass2(stage.Images, stage.Images_reference, stage)

	__gong__computeReferencePass2(stage.ImageShapes, stage.ImageShapes_reference, stage)

	__gong__computeReferencePass2(stage.Librarys, stage.Librarys_reference, stage)

	__gong__computeReferencePass2(stage.Paragraphs, stage.Paragraphs_reference, stage)

	__gong__computeReferencePass2(stage.ParagraphShapes, stage.ParagraphShapes_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (book *Book) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Book_stagedOrder, stage.Books_referenceOrder, book, "Book")
}

func (bookshape *BookShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.BookShape_stagedOrder, stage.BookShapes_referenceOrder, bookshape, "BookShape")
}

func (chapter *Chapter) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Chapter_stagedOrder, stage.Chapters_referenceOrder, chapter, "Chapter")
}

func (chaptershape *ChapterShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ChapterShape_stagedOrder, stage.ChapterShapes_referenceOrder, chaptershape, "ChapterShape")
}

func (diagrambook *DiagramBook) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DiagramBook_stagedOrder, stage.DiagramBooks_referenceOrder, diagrambook, "DiagramBook")
}

func (image *Image) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Image_stagedOrder, stage.Images_referenceOrder, image, "Image")
}

func (imageshape *ImageShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ImageShape_stagedOrder, stage.ImageShapes_referenceOrder, imageshape, "ImageShape")
}

func (library *Library) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Library_stagedOrder, stage.Librarys_referenceOrder, library, "Library")
}

func (paragraph *Paragraph) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Paragraph_stagedOrder, stage.Paragraphs_referenceOrder, paragraph, "Paragraph")
}

func (paragraphshape *ParagraphShape) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.ParagraphShape_stagedOrder, stage.ParagraphShapes_referenceOrder, paragraphshape, "ParagraphShape")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (book *Book) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(book, book.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (book *Book) GongGetReferenceIdentifier(stage *Stage) string {
	return book.GongGetIdentifier(stage)
}

func (bookshape *BookShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(bookshape, bookshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (bookshape *BookShape) GongGetReferenceIdentifier(stage *Stage) string {
	return bookshape.GongGetIdentifier(stage)
}

func (chapter *Chapter) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(chapter, chapter.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (chapter *Chapter) GongGetReferenceIdentifier(stage *Stage) string {
	return chapter.GongGetIdentifier(stage)
}

func (chaptershape *ChapterShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(chaptershape, chaptershape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (chaptershape *ChapterShape) GongGetReferenceIdentifier(stage *Stage) string {
	return chaptershape.GongGetIdentifier(stage)
}

func (diagrambook *DiagramBook) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(diagrambook, diagrambook.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (diagrambook *DiagramBook) GongGetReferenceIdentifier(stage *Stage) string {
	return diagrambook.GongGetIdentifier(stage)
}

func (image *Image) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(image, image.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (image *Image) GongGetReferenceIdentifier(stage *Stage) string {
	return image.GongGetIdentifier(stage)
}

func (imageshape *ImageShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(imageshape, imageshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (imageshape *ImageShape) GongGetReferenceIdentifier(stage *Stage) string {
	return imageshape.GongGetIdentifier(stage)
}

func (library *Library) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(library, library.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (library *Library) GongGetReferenceIdentifier(stage *Stage) string {
	return library.GongGetIdentifier(stage)
}

func (paragraph *Paragraph) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(paragraph, paragraph.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (paragraph *Paragraph) GongGetReferenceIdentifier(stage *Stage) string {
	return paragraph.GongGetIdentifier(stage)
}

func (paragraphshape *ParagraphShape) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(paragraphshape, paragraphshape.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (paragraphshape *ParagraphShape) GongGetReferenceIdentifier(stage *Stage) string {
	return paragraphshape.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (book *Book) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(book.GongGetIdentifier(stage), "Book", book.Name)
}

func (bookshape *BookShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(bookshape.GongGetIdentifier(stage), "BookShape", bookshape.Name)
}

func (chapter *Chapter) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(chapter.GongGetIdentifier(stage), "Chapter", chapter.Name)
}

func (chaptershape *ChapterShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(chaptershape.GongGetIdentifier(stage), "ChapterShape", chaptershape.Name)
}

func (diagrambook *DiagramBook) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(diagrambook.GongGetIdentifier(stage), "DiagramBook", diagrambook.Name)
}

func (image *Image) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(image.GongGetIdentifier(stage), "Image", image.Name)
}

func (imageshape *ImageShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(imageshape.GongGetIdentifier(stage), "ImageShape", imageshape.Name)
}

func (library *Library) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(library.GongGetIdentifier(stage), "Library", library.Name)
}

func (paragraph *Paragraph) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(paragraph.GongGetIdentifier(stage), "Paragraph", paragraph.Name)
}

func (paragraphshape *ParagraphShape) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(paragraphshape.GongGetIdentifier(stage), "ParagraphShape", paragraphshape.Name)
}

// insertion point for unstaging
func (book *Book) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(book.GongGetReferenceIdentifier(stage))
}

func (bookshape *BookShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(bookshape.GongGetReferenceIdentifier(stage))
}

func (chapter *Chapter) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(chapter.GongGetReferenceIdentifier(stage))
}

func (chaptershape *ChapterShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(chaptershape.GongGetReferenceIdentifier(stage))
}

func (diagrambook *DiagramBook) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(diagrambook.GongGetReferenceIdentifier(stage))
}

func (image *Image) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(image.GongGetReferenceIdentifier(stage))
}

func (imageshape *ImageShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(imageshape.GongGetReferenceIdentifier(stage))
}

func (library *Library) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(library.GongGetReferenceIdentifier(stage))
}

func (paragraph *Paragraph) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(paragraph.GongGetReferenceIdentifier(stage))
}

func (paragraphshape *ParagraphShape) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(paragraphshape.GongGetReferenceIdentifier(stage))
}

func GongIntToLetters(number int32) (letters string) {
	number--
	if firstLetter := number / 26; firstLetter > 0 {
		letters += GongIntToLetters(firstLetter)
		letters += string('A' + number%26)
	} else {
		letters += string('A' + number)
	}

	return
}

// GongGenerateReproducibleUUIDv4 creates a deterministic UUIDv4 based on a string and a positive integer.
func GongGenerateReproducibleUUIDv4(seedStr string, seedInt uint64) string {
	// 1. Create a deterministic hash from the inputs using SHA-256
	h := sha256.New()

	// Write the string to the hash
	h.Write([]byte(seedStr))

	// Write the integer to the hash (using BigEndian to ensure consistency across architectures)
	intBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(intBytes, seedInt)
	h.Write(intBytes)

	// 2. Extract the first 16 bytes from our resulting hash
	hashBytes := h.Sum(nil)
	uuid := make([]byte, 16)
	copy(uuid, hashBytes[:16])

	// 3. Set the Version to 4 (0100 in binary)
	// We take the 7th byte, clear the top 4 bits with & 0x0f, and set the top bits to 0100 with | 0x40
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// 4. Set the Variant to RFC4122 (10 in binary)
	// We take the 9th byte, clear the top 2 bits with & 0x3f, and set the top bits to 10 with | 0x80
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	// 5. Format and return the byte array as a standard UUID string
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

func __gong__appendInstances[T interface {
	comparable
	GongstructIF
}](res []GongstructIF, m map[T]struct{}) []GongstructIF {
	for instance := range m {
		res = append(res, instance)
	}
	return res
}

func __gong__getUUID(stage *Stage, instance GongstructIF) string {
	if __gong__, ok := any(instance).(interface{ GongGetUUIDCustom(stage *Stage) string }); ok {
		return __gong__.GongGetUUIDCustom(stage)
	}
	return GongGenerateReproducibleUUIDv4(GongGetGongstructNameFromPointer(instance), uint64(stage.GetOrder(instance)))
}

func __gong__computeReferencePass1[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	staged map[T]struct{},
	ref *map[T]T,
	refOrder *map[T]uint,
	inst *map[T]T,
) {
	*ref = make(map[T]T, len(staged))
	*refOrder = make(map[T]uint, len(staged))
	*inst = make(map[T]T, len(staged))
	for instance := range staged {
		_copy := instance.GongCopy().(T)
		(*ref)[instance] = _copy
		(*inst)[_copy] = instance
		(*refOrder)[_copy] = instance.GongGetOrder(stage)
	}
}

func __gong__computeReferencePass2[T interface {
	comparable
	GongstructIF
	GongReconstructPointersFromReferences(*Stage, T)
}](staged map[T]struct{}, reference map[T]T, stage *Stage) {
	for instance := range staged {
		reference[instance].GongReconstructPointersFromReferences(stage, instance)
	}
}

func __gong__getOrder[T comparable](stagedOrder, refOrder map[T]uint, instance T, typeName string) uint {
	if order, ok := stagedOrder[instance]; ok {
		return order
	}
	if order, ok := refOrder[instance]; ok {
		return order
	}
	log.Printf("instance %p of type %s was not staged and does not have a reference order", any(instance), typeName)
	return 0
}

func __gong__formatIdentifier(s GongstructIF, order uint) string {
	return fmt.Sprintf("__models__%s__%08d_", s.GongGetGongstructName(), order)
}

func __gong__marshallIdentifier(identifier, structName, name string) string {
	decl := strings.ReplaceAll(GongIdentifiersDecls, "{{Identifier}}", identifier)
	decl = strings.ReplaceAll(decl, "{{GeneratedStructName}}", structName)
	return strings.ReplaceAll(decl, "{{GeneratedFieldNameValue}}", __gong__toRawStringLiteral(name))
}

func __gong__marshallUnstaging(identifier string) string {
	return strings.ReplaceAll(GongUnstageStmt, "{{Identifier}}", identifier)
}

// end of template
